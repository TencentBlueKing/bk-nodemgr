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

// Package sync ...
// nolint: revive // the package name follows the router layout.
package sync

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
)

// SyncAgentState start an operation to sync agent state from gse.
func (h *handler) SyncAgentState(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAgentStateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync agent state decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAgentState(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync cmdb host operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAgentStateResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAllAgentState start an operation to sync all agent state from gse.
func (h *handler) SyncAllAgentState(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAllAgentStateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync all agent state decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAllAgentState(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync all agent state operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAllAgentStateResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAgentInfo start an operation to sync agent info from gse.
func (h *handler) SyncAgentInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAgentInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync agent info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAgentInfo(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync cmdb host operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAgentInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncCorrectAgentID start an operation to correct agent id.
func (h *handler) SyncCorrectAgentID(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncCorrectAgentIDReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync correct agent id decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncCorrectAgentID(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync correct agent id operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncCorrectAgentIDResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAliveHostAgentInfo start an operation to sync alive host agent info from gse.
func (h *handler) SyncAliveHostAgentInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAliveHostAgentInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync alive host agent info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAliveHostAgentInfo(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync alive host agent info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAliveHostAgentInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAlivePluginProcessInfo start an operation to sync alive host plugin process info from gse.
func (h *handler) SyncAlivePluginProcessInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAlivePluginProcessInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync alive plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAlivePluginProcessInfo(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync alive plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAlivePluginProcessInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAllAlivePluginProcessInfo start an operation to sync all alive host plugin process info from gse.
func (h *handler) SyncAllAlivePluginProcessInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAllAlivePluginProcessInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync all alive plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAllAlivePluginProcessInfo(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync all alive plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAllAlivePluginProcessInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncStoppedPluginProcessInfo start an operation to sync stopped host plugin process info from gse.
func (h *handler) SyncStoppedPluginProcessInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncStoppedPluginProcessInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync stopped plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncStoppedPluginProcessInfo(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync stopped plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncStoppedPluginProcessInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAllStoppedPluginProcessInfo start an operation to sync all stopped host plugin process info from gse.
func (h *handler) SyncAllStoppedPluginProcessInfo(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAllStoppedPluginProcessInfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync all stopped plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAllStoppedPluginProcessInfo(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync all stopped plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAllStoppedPluginProcessInfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAlivePluginProcessV2Info start an operation to sync alive host v2 plugin process info from gse.
func (h *handler) SyncAlivePluginProcessV2Info(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAlivePluginProcessV2InfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync alive v2 plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAlivePluginProcessV2Info(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync alive v2 plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAlivePluginProcessV2InfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAllAlivePluginProcessV2Info start an operation to sync all alive host v2 plugin process info from gse.
func (h *handler) SyncAllAlivePluginProcessV2Info(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAllAlivePluginProcessV2InfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync all alive v2 plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAllAlivePluginProcessV2Info(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync all alive v2 plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAllAlivePluginProcessV2InfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncStoppedPluginProcessV2Info start an operation to sync stopped host v2 plugin process info from gse.
func (h *handler) SyncStoppedPluginProcessV2Info(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncStoppedPluginProcessV2InfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync stopped v2 plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncStoppedPluginProcessV2Info(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync stopped v2 plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncStoppedPluginProcessV2InfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// SyncAllStoppedPluginProcessV2Info start an operation to sync all stopped host v2 plugin process info from gse.
func (h *handler) SyncAllStoppedPluginProcessV2Info(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.SyncAllStoppedPluginProcessV2InfoReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("sync all stopped v2 plugin process info decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchSyncAllStoppedPluginProcessV2Info(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start sync all stopped v2 plugin process info operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	resp := &protoBackend.SyncAllStoppedPluginProcessV2InfoResp_Data{
		TriggerId: triggerID,
	}

	return resp, nil
}

// CorrectUnknownProcessStatus starts an operation to mark expired plugin process observations unknown.
func (h *handler) CorrectUnknownProcessStatus(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.CorrectUnknownProcessStatusReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("correct unknown process status decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchCorrectUnknownProcessStatus(syncCtx, req.GetHostIds()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start correct unknown process status operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	return &protoBackend.CorrectUnknownProcessStatusResp_Data{TriggerId: triggerID}, nil
}

// CorrectAllUnknownProcessStatus starts an operation to distribute process expiry checks across all hosts.
func (h *handler) CorrectAllUnknownProcessStatus(rCtx restserver.IContext) (any, error) {
	req := new(protoBackend.CorrectAllUnknownProcessStatusReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("correct all unknown process status decode request body failed")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	syncCtx, err := h.syncExecutionContext(rCtx, req.GetTenantId())
	if err != nil {
		return nil, err
	}

	triggerID, err := h.manager.LaunchCorrectAllUnknownProcessStatus(syncCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("trigger-id", triggerID).Error("start correct all unknown process status operation")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	return &protoBackend.CorrectAllUnknownProcessStatusResp_Data{TriggerId: triggerID}, nil
}
