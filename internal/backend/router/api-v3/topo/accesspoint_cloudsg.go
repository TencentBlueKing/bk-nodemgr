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
	"fmt"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// ListCloudSecurityGroupPools lists globally configured pools visible to managers.
func (h *handler) ListCloudSecurityGroupPools(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.TopoCloudSecurityGroupPoolListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group pools, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	if err := h.checkCloudSGManage(rCtx); err != nil {
		return nil, err
	}

	resp := new(protoBackend.TopoCloudSecurityGroupPoolListResp)
	resp.ConvertPoolsFromTypes(h.cloudSGRegistry.ListPools())

	return resp.GetData(), nil
}

// ListCloudSecurityGroupBindings lists access point channel bindings for centralized management.
func (h *handler) ListCloudSecurityGroupBindings(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.TopoCloudSecurityGroupBindingListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group bindings, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	if err := h.checkCloudSGManage(rCtx); err != nil {
		return nil, err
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
	bindings, total, err := h.storage.ListCloudSecurityGroupBindings(rCtx, page, req.ConvertConditionsToTypes())
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list cloud security group bindings")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}
	if req.GetOnlyCount() {
		bindings = nil
	}

	resp := new(protoBackend.TopoCloudSecurityGroupBindingListResp)
	resp.ConvertBindingsFromTypes(total, bindings)

	return resp.GetData(), nil
}

// UpdateCloudSecurityGroupBinding replaces all three channel bindings of one access point.
func (h *handler) UpdateCloudSecurityGroupBinding(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.TopoCloudSecurityGroupBindingUpdateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update cloud security group binding, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	if err := h.checkCloudSGManage(rCtx); err != nil {
		return nil, err
	}

	binding := req.ConvertPoolBindingToTypes()
	if err := h.validateCloudSecurityGroupPoolBinding(binding); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update cloud security group binding, invalid pool")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	accessPointID := req.GetAccesspointId()
	existing, _, err := h.storage.ListCloudSecurityGroupBindings(
		rCtx, types.SingleItemPage(), &types.CloudSecurityGroupBindingCondition{AccessPointID: &accessPointID},
	)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update cloud security group binding, failed to get accesspoint")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}
	if len(existing) == 0 {
		err = base.ErrRecordNoFound()
		logger.G.Biz(rCtx).WithErr(err).With("accesspoint-id", accessPointID).
			Error("failed to update cloud security group binding, accesspoint not found")

		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}
	if err := h.storage.UpdateCloudSecurityGroupPoolBinding(rCtx, accessPointID, binding); err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("accesspoint-id", accessPointID).
			Error("failed to update cloud security group binding")

		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	h.recordCloudSecurityGroupBindingUpdateEvent(rCtx, existing[0])
	logger.G.Biz(rCtx).With("accesspoint-id", accessPointID).Info("updated cloud security group binding")
	resp := new(protoBackend.TopoCloudSecurityGroupBindingUpdateResp)
	resp.ConvertBindingUpdateResult(accessPointID)

	return resp.GetData(), nil
}

func (h *handler) validateCloudSecurityGroupPoolBinding(binding types.CloudSecurityGroupPoolBinding) error {
	channels := []struct {
		name   string
		poolID string
	}{
		{name: "cluster", poolID: binding.Cluster},
		{name: "file", poolID: binding.File},
		{name: "data", poolID: binding.Data},
	}
	for _, channel := range channels {
		if channel.poolID != "" && !h.cloudSGRegistry.Has(channel.poolID) {
			return fmt.Errorf("%s: unknown cloud security group pool: %s", channel.name, channel.poolID)
		}
	}

	return nil
}

func (h *handler) checkCloudSGManage(rCtx restserver.IContext) error {
	resources := auth.BuildPlatformResources(types.PlatformResourceCloudSecurityGroup)
	if err := h.authorizer.Check(rCtx, auth.ActionPlatformManage, resources); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to manage cloud security group, permission denied")
		return resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}

	return nil
}

func (h *handler) recordCloudSecurityGroupBindingUpdateEvent(
	rCtx restserver.IContext, binding types.CloudSecurityGroupBinding,
) {

	h.recordTopoEvents(rCtx, &types.TopoEvent{
		TenantID:        rCtx.TenantID(),
		Type:            types.TopoEventAccessPointUpdate,
		NetworkAreaID:   binding.NetworkAreaID,
		NetworkAreaName: binding.NetworkAreaName,
		NetworkUnitID:   binding.NetworkUnitID,
		NetworkUnitName: binding.NetworkUnitName,
		AccessPointID:   binding.AccessPoint.ID,
		AccessPointName: binding.AccessPoint.Name,
		OperateTime:     time.Now(),
		Operator:        rCtx.BKUsername(),
	})
}
