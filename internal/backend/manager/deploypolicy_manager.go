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
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/dpmgr"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils/configcontext"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/trigger"
)

// PreviewDeployPolicy computes current policy states without executing changes.
func (mgr *Manager) PreviewDeployPolicy(
	nCtx contextx.IContext, policy *types.DeployPolicy,
) ([]*types.DeployPolicySpecPreview, error) {

	return mgr.newDeployPolicyHandler().Preview(nCtx, policy)
}

func (mgr *Manager) newDeployPolicyHandler() *dpmgr.Handler {
	source := configcontext.NewRenderContextSource(mgr.conf.StorageTopo, mgr.conf.StorageTopo, mgr.conf.StorageTopo,
		mgr.conf.CmdbHandler, mgr.conf.FileHandler, mgr.conf.StoragePlugin)

	return dpmgr.NewHandler(&dpmgr.Config{
		RenderPluginSubConfig: func(ctx contextx.IContext, info *types.PluginDeploymentInfo, conf *types.PluginDeploymentPluginConf) error {
			return plugin.RenderPluginSubConfig(ctx, source, mgr.conf.StorageTopo, info, conf)
		},
		DaoProcess:              mgr.conf.StoragePlugin,
		DaoProcessConfig:        mgr.conf.StoragePlugin,
		DaoPlugin:               mgr.conf.StoragePlugin,
		DaoHost:                 mgr.conf.StorageTopo,
		DaoDomainGse:            mgr.conf.StorageTopo,
		DomainDeployPolicyMgr:   mgr.conf.StorageDeployPolicy,
		DaoDeployPolicyWorkflow: mgr.conf.StorageDeployPolicy,
		CmdbHandler:             mgr.conf.CmdbHandler,
		FileHandler:             mgr.conf.FileHandler,
		NodeManager:             mgr,
		PluginManager:           mgr,
	})
}

// LaunchExecuteDeployPolicy launch execute deploy policy trigger.
func (mgr *Manager) LaunchExecuteDeployPolicy(nCtx contextx.IContext, param types.ExecuteDeployPolicyParam) (string, error) {
	triggerID, _, err := mgr.launchExecuteDeployPolicy(nCtx, param)
	return triggerID, err
}

// LaunchExecuteDeployPolicyWorkflow launches one deploy policy and returns its workflow ID.
func (mgr *Manager) LaunchExecuteDeployPolicyWorkflow(
	nCtx contextx.IContext, param types.ExecuteDeployPolicyParam,
) (string, error) {

	if len(param.DeployPolicyIDs) != 1 {
		return "", fmt.Errorf("exactly one deploy policy ID is required")
	}

	_, workflowIDs, err := mgr.launchExecuteDeployPolicy(nCtx, param)
	if err != nil {
		return "", err
	}

	return workflowIDs[param.DeployPolicyIDs[0]], nil
}

func (mgr *Manager) launchExecuteDeployPolicy(
	nCtx contextx.IContext, param types.ExecuteDeployPolicyParam,
) (string, map[int64]string, error) {

	triggerCtl, err := mgr.workflowMgr.CreateTrigger(nCtx, trigger.CategoryOnce, trigger.NewMetadataOnce())
	if err != nil {
		return "", nil, err
	}
	workflowIDs := make(map[int64]string, len(param.DeployPolicyIDs))
	needRollback := true
	defer func() {
		if !needRollback {
			return
		}
		if err := triggerCtl.InactivateTrigger(nCtx); err != nil {
			logger.G.Biz(nCtx).WithErr(err).With("trigger-id", triggerCtl.GetTriggerID()).
				Error("failed to inactivate trigger after launch failure")
		}
		for _, workflowID := range workflowIDs {
			if err := mgr.conf.StorageDeployPolicy.UpdateDeployPolicyWorkflowStatus(
				nCtx, workflowID, types.DeployPolicyWorkflowStatusFailed); err != nil {
				logger.G.Biz(nCtx).WithErr(err).
					With("workflow-id", workflowID, "trigger-id", triggerCtl.GetTriggerID()).
					Error("failed to mark deploy policy workflow as failed after launch failure")
			}
		}
	}()

	operationDef := deploypolicy.NewOperExecuteDeployPolicy(deploypolicy.OperParamExecuteDeployPolicy{
		TenantID:        nCtx.TenantID(),
		Operator:        param.Operator,
		DeployPolicyIDs: param.DeployPolicyIDs,
	})
	operCtl, err := triggerCtl.CreateOperation(nCtx, operationDef, operationDef.DefaultParameters())
	if err != nil {
		return "", nil, err
	}
	for _, policyID := range param.DeployPolicyIDs {
		workflow, err := mgr.conf.StorageDeployPolicy.EnsureDeployPolicyWorkflow(nCtx,
			operCtl.GetOperationID(), triggerCtl.GetTriggerID(), policyID, param.Operator)
		if err != nil {
			return "", nil, fmt.Errorf("failed to ensure policy %d workflow: %w", policyID, err)
		}
		workflowIDs[policyID] = workflow.WorkflowID
	}

	if err = triggerCtl.ActivateTrigger(nCtx); err != nil {
		return "", nil, err
	}
	needRollback = false

	logger.G.Biz(nCtx).
		With("trigger-id", triggerCtl.GetTriggerID(), "operation-id", operCtl.GetOperationID()).
		Info("launched execute deploy policy")

	return triggerCtl.GetTriggerID(), workflowIDs, nil
}
