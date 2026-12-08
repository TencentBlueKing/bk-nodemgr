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
	"errors"
	"fmt"
)

const (
	nodeObjBiz             = "biz"
	nodeObjServiceTemplate = "SERVICE_TEMPLATE"
	nodeObjSetTemplate     = "SET_TEMPLATE"
)

type nodeKind int

const (
	nodeKindHost nodeKind = iota + 1
	nodeKindServiceTemplate
	nodeKindSetTemplate
	nodeKindTopo
)

type node struct {
	BKHostID int64  `json:"bk_host_id"`
	BKBizID  int64  `json:"bk_biz_id"`
	BKObjID  string `json:"bk_obj_id"`
	BKInstID int64  `json:"bk_inst_id"`
	IP       string `json:"ip"`
}

type getHostsByNodeReq struct {
	Nodes []node `json:"nodes"`
}

// AutoConvert implements restserver.RequestBody.
func (r *getHostsByNodeReq) AutoConvert() {}

// Validate implements restserver.RequestBody.
func (r *getHostsByNodeReq) Validate() error {
	if len(r.Nodes) == 0 {
		return nil
	}

	kind, err := r.kind()
	if err != nil {
		return err
	}

	bizID := r.Nodes[0].BKBizID
	if kind != nodeKindHost && bizID <= 0 {
		return errors.New("bk_biz_id of the first node must be greater than 0")
	}

	wantObjID := r.Nodes[0].BKObjID
	for idx, n := range r.Nodes {
		if err := n.validate(kind, bizID, wantObjID); err != nil {
			return fmt.Errorf("invalid node[%d]: %w", idx, err)
		}
	}

	return nil
}

func (r *getHostsByNodeReq) kind() (nodeKind, error) {
	first := r.Nodes[0]
	switch {
	case first.BKHostID != 0:
		return nodeKindHost, nil
	case first.IP != "":
		return 0, errors.New("ip nodes are not resolved by backend")
	case first.BKObjID == nodeObjServiceTemplate:
		return nodeKindServiceTemplate, nil
	case first.BKObjID == nodeObjSetTemplate:
		return nodeKindSetTemplate, nil
	default:
		return nodeKindTopo, nil
	}
}

func (n node) validate(kind nodeKind, bizID int64, wantObjID string) error {
	if kind == nodeKindHost {
		if n.BKHostID <= 0 {
			return errors.New("bk_host_id must be greater than 0")
		}

		return nil
	}
	if n.BKHostID != 0 || n.IP != "" {
		return errors.New("host or ip nodes cannot be mixed with other node types")
	}
	if n.BKBizID != bizID {
		return fmt.Errorf("bk_biz_id(%d) must be %d, mixed businesses are not supported", n.BKBizID, bizID)
	}
	if kind == nodeKindServiceTemplate || kind == nodeKindSetTemplate {
		if n.BKObjID != wantObjID {
			return fmt.Errorf("bk_obj_id(%s) must be %s, mixed node types are not supported", n.BKObjID, wantObjID)
		}
		if n.BKInstID <= 0 {
			return errors.New("bk_inst_id must be greater than 0")
		}

		return nil
	}
	if n.BKObjID == "" {
		return errors.New("bk_obj_id is required")
	}
	if n.BKObjID == nodeObjServiceTemplate || n.BKObjID == nodeObjSetTemplate {
		return fmt.Errorf("bk_obj_id(%s) cannot be mixed with topo nodes", n.BKObjID)
	}
	if n.BKObjID == nodeObjBiz && n.BKInstID != 0 && n.BKInstID != bizID {
		return fmt.Errorf("bk_inst_id(%d) must match bk_biz_id(%d) for biz node", n.BKInstID, bizID)
	}
	if n.BKObjID != nodeObjBiz && n.BKInstID <= 0 {
		return errors.New("bk_inst_id must be greater than 0")
	}

	return nil
}

type host struct {
	IP         string `json:"ip"`
	BKHostID   int64  `json:"bk_host_id"`
	BKBizID    int64  `json:"bk_biz_id"`
	BKCloudID  int64  `json:"bk_cloud_id"`
	BKHostName string `json:"bk_host_name"`
	InnerIP    string `json:"bk_host_innerip"`
	InnerIPV6  string `json:"bk_host_innerip_v6"`
	OuterIP    string `json:"bk_host_outerip"`
	OuterIPV6  string `json:"bk_host_outerip_v6"`
}
