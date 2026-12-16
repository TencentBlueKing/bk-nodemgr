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

package agent

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	authRouter "github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/api-v3/auth"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// AgentUpdate saves the editable persistent properties without remote operations.
func (h *handler) AgentUpdate(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.NodeAgentUpdateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update agent, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	hostIDs, groups := req.ConvertHostToTypes()
	hosts, err := h.getUpdateNodeHosts(rCtx, hostIDs)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update agent, failed to get host list")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	bizIDs := conv.SliceUnique(conv.SliceToSlice(hosts, func(host *types.Host) int64 {
		return host.Static.BizID
	}))
	if authErr := h.authorizer.Check(rCtx, auth.ActionAgentOperate, authRouter.BuildBizResources(bizIDs...)); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to update agent, permission denied")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}

	if err := resolveOperateUsers(hosts, groups); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update agent, invalid operate user")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	for fields, updates := range groups {
		if err := h.storageHost.UpdateHostDynamicFields(rCtx, fields, updates...); err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to update agent, failed to update host")
			return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
		}
	}
	if err := h.storageHost.TouchHostOperationTime(rCtx, hostIDs...); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Warn("failed to touch host operation time after agent update")
	}
	logger.G.Biz(rCtx).With("host-id", hostIDs).Info("updated agent properties")

	resp := &protoBackend.NodeAgentUpdateResp{Data: &protoBackend.NodeAgentUpdateResp_Data{}}

	return resp.GetData(), nil
}

// Resolve every requested identity against the stored OS before writing any group.
func resolveOperateUsers(hosts []*types.Host, groups map[types.HostDynamicFields][]*types.Host) error {
	hostByID := make(map[int64]*types.Host, len(hosts))
	for _, host := range hosts {
		hostByID[host.HostID] = host
	}
	for fields, updates := range groups {
		if !fields.OperateUser {
			continue
		}
		for _, update := range updates {
			host, ok := hostByID[update.HostID]
			if !ok {
				return fmt.Errorf("agent host not found: %d", update.HostID)
			}
			user, err := gse.ResolveOperateUser(host.Dynamic.NodeOsType, update.Dynamic.OperateUser)
			if err != nil {
				return fmt.Errorf("invalid operate user for host(%d): %w", update.HostID, err)
			}
			update.Dynamic.OperateUser = user.String()
		}
	}

	return nil
}

func (h *handler) getUpdateNodeHosts(nCtx contextx.IContext, hostIDs []int64) ([]*types.Host, error) {
	hosts, _, err := h.storageHost.ListHost(nCtx, types.UnlimitedPage(), &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{HostID: hostIDs},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list agent hosts: %w", err)
	}
	if len(hosts) != len(hostIDs) {
		return nil, fmt.Errorf("agent host not found: requested %d, found %d", len(hostIDs), len(hosts))
	}
	for _, host := range hosts {
		if host.Dynamic.NodeRole != types.NodeRoleAgent {
			return nil, fmt.Errorf("node role is not agent, host-id(%d), node-role(%s)", host.HostID, host.Dynamic.NodeRole)
		}
	}

	return hosts, nil
}
