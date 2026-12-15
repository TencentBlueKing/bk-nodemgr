/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package topo

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoApplication "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/application/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// ListCloudSecurityGroupPools lists globally configured pool summaries through backend.
func (h *handler) ListCloudSecurityGroupPools(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoApplication.TopoCloudSecurityGroupPoolListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group pools, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	pools, err := h.backendHandler.ListCloudSecurityGroupPools(rCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group pools")
		return nil, resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	resp := new(protoApplication.TopoCloudSecurityGroupPoolListResp)
	resp.ConvertPoolsFromTypes(pools)

	return resp.GetData(), nil
}

// ListCloudSecurityGroupBindings lists access point channel bindings through backend.
func (h *handler) ListCloudSecurityGroupBindings(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoApplication.TopoCloudSecurityGroupBindingListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group bindings, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	page := types.SingleItemPage()
	if !req.GetOnlyCount() {
		var err error
		page, err = req.ConvertPageToTypes()
		if err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group bindings, invalid page info")
			return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
		}
	}
	bindings, total, err := h.backendHandler.ListCloudSecurityGroupBindings(
		rCtx, page, req.ConvertConditionsToTypes(),
	)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group bindings")
		return nil, resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}
	if req.GetOnlyCount() {
		bindings = nil
	}

	resp := new(protoApplication.TopoCloudSecurityGroupBindingListResp)
	resp.ConvertBindingsFromTypes(total, bindings)

	return resp.GetData(), nil
}

// UpdateCloudSecurityGroupBinding replaces all three channel bindings through backend.
func (h *handler) UpdateCloudSecurityGroupBinding(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoApplication.TopoCloudSecurityGroupBindingUpdateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update cloud security group binding, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	accessPointID := req.GetAccesspointId()
	if err := h.backendHandler.UpdateCloudSecurityGroupBinding(
		rCtx, accessPointID, req.ConvertPoolBindingToTypes(),
	); err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("accesspoint-id", accessPointID).
			Error("failed to update cloud security group binding")

		return nil, resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	resp := new(protoApplication.TopoCloudSecurityGroupBindingUpdateResp)
	resp.ConvertBindingUpdateResult(accessPointID)

	return resp.GetData(), nil
}
