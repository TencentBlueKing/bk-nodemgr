/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package functions

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// GetHostsByNode returns hosts resolved from nodes, ordered by IP.
func (h *handler) GetHostsByNode(rCtx restserver.IContext) (interface{}, error) {
	req := new(getHostsByNodeReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to get hosts by node, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	hosts, err := h.resolveHosts(rCtx, req)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to get hosts by node")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	result := toHosts(hosts)
	logger.G.Biz(rCtx).With("node-count", len(req.Nodes)).With("host-count", len(result)).
		Info("succeed to get hosts by node")

	return result, nil
}

func (h *handler) resolveHosts(nCtx contextx.IContext, req *getHostsByNodeReq) ([]*types.Host, error) {
	if len(req.Nodes) == 0 {
		return nil, nil
	}

	kind, err := req.kind()
	if err != nil {
		return nil, err
	}

	bizID := req.Nodes[0].BKBizID
	switch kind {
	case nodeKindHost:
		hostIDs := conv.SliceUnique(conv.SliceToSlice(req.Nodes, func(n node) int64 { return n.BKHostID }))
		hosts := make([]*types.Host, 0, len(hostIDs))
		for start := 0; start < len(hostIDs); start += cmdb.CCHostIDBatchSize {
			end := min(start+cmdb.CCHostIDBatchSize, len(hostIDs))
			batch, err := h.cmdbHandler.FindHostWithCondition(nCtx, types.UnlimitedPage(), &types.HostStaticExactCondition{
				StaticExactInclude: &types.HostStaticExactFields{HostID: hostIDs[start:end]},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to find hosts by host id: %w", err)
			}
			hosts = append(hosts, batch...)
		}

		return hosts, nil
	case nodeKindServiceTemplate:
		instIDs := conv.SliceUnique(conv.SliceToSlice(req.Nodes, func(n node) int64 { return n.BKInstID }))
		hosts, err := h.cmdbHandler.FindHostByServiceTemplate(nCtx, bizID, types.UnlimitedPage(), instIDs, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to find hosts by service template: %w", err)
		}

		return hosts, nil
	case nodeKindSetTemplate:
		instIDs := conv.SliceUnique(conv.SliceToSlice(req.Nodes, func(n node) int64 { return n.BKInstID }))
		hosts, err := h.cmdbHandler.FindHostBySetTemplate(nCtx, bizID, types.UnlimitedPage(), instIDs, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to find hosts by set template: %w", err)
		}

		return hosts, nil
	case nodeKindTopo:
		paths := conv.SliceUnique(conv.SliceToSlice(req.Nodes, func(n node) types.ScopeTopoNode {
			instID := n.BKInstID
			if n.BKObjID == nodeObjBiz && instID == 0 {
				instID = bizID
			}

			return types.ScopeTopoNode{TopoObjID: n.BKObjID, TopoInstID: instID}
		}))
		topoNodes := conv.SliceToSlice(paths, func(p types.ScopeTopoNode) *types.ScopeTopoNode { return &p })
		hosts, err := h.cmdbHandler.FindHostByTopo(nCtx, bizID, topoNodes...)
		if err != nil {
			return nil, fmt.Errorf("failed to find hosts by topo: %w", err)
		}

		return hosts, nil
	default:
		return nil, fmt.Errorf("unsupported node kind(%d)", kind)
	}
}

func toHosts(hosts []*types.Host) []host {
	seen := make(map[int64]struct{}, len(hosts))
	result := make([]host, 0, len(hosts))
	for _, item := range hosts {
		if item == nil || item.Static == nil {
			continue
		}

		if _, ok := seen[item.HostID]; ok {
			continue
		}

		seen[item.HostID] = struct{}{}

		innerIP := strings.Join(item.Static.InnerIPList, types.IPSeparator)
		innerIPV6 := strings.Join(item.Static.InnerIPV6List, types.IPSeparator)
		ip := innerIP
		if ip == "" {
			ip = innerIPV6
		}

		result = append(result, host{
			IP:         ip,
			BKHostID:   item.HostID,
			BKBizID:    item.Static.BizID,
			BKCloudID:  item.Static.NetworkAreaID,
			BKHostName: item.Static.HostName,
			InnerIP:    innerIP,
			InnerIPV6:  innerIPV6,
			OuterIP:    strings.Join(item.Static.OuterIPList, types.IPSeparator),
			OuterIPV6:  strings.Join(item.Static.OuterIPV6List, types.IPSeparator),
		})
	}

	slices.SortFunc(result, func(a, b host) int {
		if c := strings.Compare(a.IP, b.IP); c != 0 {
			return c
		}

		return cmp.Compare(a.BKHostID, b.BKHostID)
	})

	return result
}
