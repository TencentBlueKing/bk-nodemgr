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

package manager

import (
	"errors"
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/trigger"
)

// LaunchSyncAllAgentState launch a task to sync all agent state.
func (mgr *Manager) LaunchSyncAllAgentState(nCtx contextx.IContext) (string, error) {
	tenantID := nCtx.TenantID()
	operator := nCtx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(nCtx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAllAgentState(syncdata.OperParamSyncAllAgentState{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(nCtx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(nCtx); err != nil {
		return "", err
	}

	logger.G.Biz(nCtx).
		With("trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync all agent state task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAgentState launch a task to sync agent state.
func (mgr *Manager) LaunchSyncAgentState(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	hosts, err := mgr.conf.StorageTopo.FindHostWithDynamic(ctx, types.UnlimitedPage(), &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: hostIDs,
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to find hosts with dynamic info: %w", err)
	}

	hostAgentID := make([]*syncdata.HostIDAgentID, 0, len(hosts))
	for _, host := range hosts {
		hostAgentID = append(hostAgentID, &syncdata.HostIDAgentID{
			HostID:  host.HostID,
			AgentID: host.Dynamic.AgentID,
		})
	}

	operationDef := syncdata.NewOperSyncAgentState(syncdata.OperParamSyncAgentState{
		TenantID: tenantID,
		Hosts:    hostAgentID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync agent state task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncBizAndHost launch a task to sync biz and host.
func (mgr *Manager) LaunchSyncBizAndHost(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncBizAndHost(syncdata.OperParamSyncBizAndHost{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync biz and host task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncHostByBizID launch a task to sync host.
func (mgr *Manager) LaunchSyncHostByBizID(ctx contextx.IContext, bizID int64) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncHost(syncdata.OperParamSyncHost{
		TenantID: tenantID,
		BizID:    bizID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync host task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncNetworkArea launch a task to sync networkarea.
func (mgr *Manager) LaunchSyncNetworkArea(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncNetworkArea(syncdata.OperParamSyncNetworkArea{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync networkarea task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAliveHostAgentInfo launch a task to sync all agent state.
func (mgr *Manager) LaunchSyncAliveHostAgentInfo(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAliveHostAgentInfo(syncdata.OperParamSyncAliveHostAgentInfo{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync alive host agent info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAgentInfo launch a task to sync agent info.
func (mgr *Manager) LaunchSyncAgentInfo(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	hosts, err := mgr.conf.StorageTopo.FindHostWithDynamic(ctx, types.UnlimitedPage(), &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: hostIDs,
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to find hosts with dynamic info: %w", err)
	}

	hostAgentID := make([]*syncdata.HostIDAgentID, 0, len(hosts))
	for _, host := range hosts {
		hostAgentID = append(hostAgentID, &syncdata.HostIDAgentID{
			HostID:  host.HostID,
			AgentID: host.Dynamic.AgentID,
		})
	}

	operationDef := syncdata.NewOperSyncAgentInfo(syncdata.OperParamSyncAgentInfo{
		TenantID: tenantID,
		Hosts:    hostAgentID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync agent info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchCorrectArchivedBizHost schedules a full scan when both ID lists are empty.
func (mgr *Manager) LaunchCorrectArchivedBizHost(ctx contextx.IContext, bizIDs, hostIDs []int64) (string, error) {
	if (len(bizIDs) == 0) != (len(hostIDs) == 0) {
		return "", errors.New("archived business correction requires both business and host IDs or neither")
	}
	for _, ids := range [][]int64{bizIDs, hostIDs} {
		for _, id := range ids {
			if id <= 0 {
				return "", errors.New("business and host IDs must be positive")
			}
		}
	}

	bizIDs = conv.SliceUnique(bizIDs)
	hostIDs = conv.SliceUnique(hostIDs)
	ctl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	def := syncdata.NewOperCorrectArchivedBizHost(syncdata.OperParamCorrectArchivedBizHost{
		TenantID: ctx.TenantID(),
		Operator: ctx.BKUsername(),
		BizIDs:   bizIDs,
		HostIDs:  hostIDs,
	})
	if _, err := ctl.CreateOperation(ctx, def, def.DefaultParameters()); err != nil {
		return "", err
	}
	if err := ctl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().Ctx(ctx).
		With("tenant-id", ctx.TenantID(), "trigger-id", ctl.GetTriggerID(), "business-count", len(bizIDs), "host-count", len(hostIDs)).
		Info("launched archived business host correction")

	return ctl.GetTriggerID(), nil
}

// LaunchSyncCorrectAgentID launch a task to correct agent id.
func (mgr *Manager) LaunchSyncCorrectAgentID(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncCorrectAgentID(syncdata.OperParamSyncCorrectAgentID{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync correct agent id task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAlivePluginProcessInfo launch a task to sync alive plugin process info.
func (mgr *Manager) LaunchSyncAlivePluginProcessInfo(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAlivePluginProcessInfo(syncdata.OperParamSyncAlivePluginProcessInfo{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync alive plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAllAlivePluginProcessInfo launch a task to sync all alive plugin process info.
func (mgr *Manager) LaunchSyncAllAlivePluginProcessInfo(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAllAlivePluginProcessInfo(syncdata.OperParamSyncAllAlivePluginProcessInfo{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync all alive plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncStoppedPluginProcessInfo launch a task to sync stopped plugin process info.
func (mgr *Manager) LaunchSyncStoppedPluginProcessInfo(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncStoppedPluginProcessInfo(syncdata.OperParamSyncStoppedPluginProcessInfo{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync stopped plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAllStoppedPluginProcessInfo launch a task to sync all stopped plugin process info.
func (mgr *Manager) LaunchSyncAllStoppedPluginProcessInfo(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAllStoppedPluginProcessInfo(syncdata.OperParamSyncAllStoppedPluginProcessInfo{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync all stopped plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAlivePluginProcessV2Info launch a task to sync alive v2 plugin process info.
func (mgr *Manager) LaunchSyncAlivePluginProcessV2Info(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAlivePluginProcessV2Info(syncdata.OperParamSyncAlivePluginProcessV2Info{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync alive v2 plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAllAlivePluginProcessV2Info launch a task to sync all alive v2 plugin process info.
func (mgr *Manager) LaunchSyncAllAlivePluginProcessV2Info(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAllAlivePluginProcessV2Info(
		syncdata.OperParamSyncAllAlivePluginProcessV2Info{
			TenantID: tenantID,
			Operator: operator,
		})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync all alive v2 plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncStoppedPluginProcessV2Info launch a task to sync stopped v2 plugin process info.
func (mgr *Manager) LaunchSyncStoppedPluginProcessV2Info(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncStoppedPluginProcessV2Info(syncdata.OperParamSyncStoppedPluginProcessV2Info{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync stopped v2 plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncAllStoppedPluginProcessV2Info launch a task to sync all stopped v2 plugin process info.
func (mgr *Manager) LaunchSyncAllStoppedPluginProcessV2Info(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncAllStoppedPluginProcessV2Info(
		syncdata.OperParamSyncAllStoppedPluginProcessV2Info{
			TenantID: tenantID,
			Operator: operator,
		})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync all stopped v2 plugin process info task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchCorrectUnknownProcessStatus launches a task to correct unknown process status.
func (mgr *Manager) LaunchCorrectUnknownProcessStatus(ctx contextx.IContext, hostIDs ...int64) (string, error) {
	if len(hostIDs) == 0 {
		return "", errors.New("hostIDs cannot be empty")
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperCorrectUnknownProcessStatus(syncdata.OperParamCorrectUnknownProcessStatus{
		TenantID: tenantID,
		Operator: operator,
		HostIDs:  hostIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err := triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched correct unknown process status task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchCorrectAllUnknownProcessStatus launches a task to correct all unknown process status.
func (mgr *Manager) LaunchCorrectAllUnknownProcessStatus(ctx contextx.IContext) (string, error) {
	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperCorrectAllUnknownProcessStatus(syncdata.OperParamCorrectAllUnknownProcessStatus{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err := triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched correct all unknown process status task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchEnsureDefaultPlugin launches a one-time workflow to ensure default plugins and returns its trigger ID.
func (mgr *Manager) LaunchEnsureDefaultPlugin(ctx contextx.IContext) (string, error) {
	if err := ctx.CheckTenantID(); err != nil {
		return "", err
	}
	if err := ctx.CheckBKUsername(); err != nil {
		return "", err
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperEnsureDefaultPlugin(syncdata.OperParamEnsureDefaultPlugin{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched ensure default plugin task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchSyncSharedReleases launches a one-time workflow to sync shared releases and returns its trigger ID.
func (mgr *Manager) LaunchSyncSharedReleases(ctx contextx.IContext) (string, error) {
	if err := ctx.CheckTenantID(); err != nil {
		return "", err
	}
	if err := ctx.CheckBKUsername(); err != nil {
		return "", err
	}

	tenantID := ctx.TenantID()
	if tenantID == tenant.SystemTenantID {
		return "", errors.New("system tenant cannot sync shared releases")
	}
	operator := ctx.BKUsername()

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperSyncSharedReleases(syncdata.OperParamSyncSharedReleases{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched sync shared release task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchCleanOrphanProcess launch a task to clean the processes whose host no longer exists.
func (mgr *Manager) LaunchCleanOrphanProcess(ctx contextx.IContext) (string, error) {
	if err := ctx.CheckTenantID(); err != nil {
		return "", err
	}
	if err := ctx.CheckBKUsername(); err != nil {
		return "", err
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()
	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperGenCleanOrphanProcess(syncdata.OperParamGenCleanOrphanProcess{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched clean orphan process task")

	return triggerCtl.GetTriggerID(), nil
}

// LaunchCleanUnboundFiles launches a one-time cleanup for the current tenant and returns its trigger ID.
func (mgr *Manager) LaunchCleanUnboundFiles(ctx contextx.IContext) (string, error) {
	if err := ctx.CheckTenantID(); err != nil {
		return "", err
	}
	if err := ctx.CheckBKUsername(); err != nil {
		return "", err
	}

	tenantID := ctx.TenantID()
	operator := ctx.BKUsername()
	triggerCtl, err := mgr.workflowMgr.CreateTrigger(ctx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", err
	}

	operationDef := syncdata.NewOperCleanUnboundFiles(syncdata.OperParamCleanUnboundFiles{
		TenantID: tenantID,
		Operator: operator,
	})
	operCtl, err := triggerCtl.CreateOperation(ctx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", err
	}

	if err = triggerCtl.ActivateTrigger(ctx); err != nil {
		return "", err
	}

	logger.G.Sys().
		With("tenant-id", tenantID, "trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched clean unbound files task")

	return triggerCtl.GetTriggerID(), nil
}
