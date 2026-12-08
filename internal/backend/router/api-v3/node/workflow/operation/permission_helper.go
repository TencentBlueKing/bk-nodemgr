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

package operation

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	authRouter "github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/api-v3/auth"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	workoper "github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

func (h *handler) checkWorkflowHistoryViewPermission(rCtx restserver.IContext, workflowID string) error {
	nodeWorkflow, err := h.daoNodeWorkflow.GetNodeWorkflow(rCtx, workflowID)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check workflow history view permission, failed to get the target node workflow")
		return resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	return h.checkNodeWorkflowHistoryViewPermission(rCtx, nodeWorkflow)
}

func (h *handler) checkNodeWorkflowHistoryViewPermission(rCtx restserver.IContext, nodeWorkflow *types.NodeWorkflow) error {
	actionResources := authRouter.BuildNodeWorkflowHistoryResources(nodeWorkflow)

	if authErr := h.authorizer.CheckMany(rCtx, actionResources); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to check workflow history view permission, permission denied")
		return resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}

	return nil
}

func (h *handler) checkOperationHistoryViewPermission(rCtx restserver.IContext, operationIDs []string) error {
	operations, _, err := h.storageWorkflow.ListOperationByOperationID(rCtx, operationIDs...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check operation history view permission, failed to list operations")
		return resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	triggerByOperationID := make(map[string]string, len(operations))
	for _, op := range operations {
		triggerByOperationID[op.OperationID] = op.TriggerID
	}
	triggerIDs := make([]string, 0, len(operationIDs))
	for _, operationID := range operationIDs {
		triggerID, exists := triggerByOperationID[operationID]
		if !exists {
			logger.G.Biz(rCtx).With("operation-id", operationID).Error("failed to check operation history view permission, operation not found")
			return resterrf.ErrWrap(resterrf.DBExecCmdFailed, fmt.Errorf("operation not found for operation_id: %s", operationID))
		}
		triggerIDs = append(triggerIDs, triggerID)
	}
	triggerIDs = conv.SliceUnique(triggerIDs)

	// Workflow collections are tenant-scoped, unlike the operation collection.
	workflows, _, err := h.daoNodeWorkflow.ListNodeWorkflow(rCtx, types.UnlimitedPage(),
		&types.NodeWorkflowCondition{ExactInclude: &types.NodeWorkflowExactFields{TriggerID: triggerIDs}})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check operation history view permission, failed to list workflows")
		return resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	workflowByTriggerID := make(map[string]*types.NodeWorkflow, len(workflows))
	for _, workflow := range workflows {
		if workflow.TriggerID == "" {
			continue
		}
		workflowByTriggerID[workflow.TriggerID] = workflow
	}

	checkedWorkflowIDs := make(map[string]struct{}, len(operationIDs))
	for _, operationID := range operationIDs {
		triggerID := triggerByOperationID[operationID]
		workflow, exists := workflowByTriggerID[triggerID]
		if !exists {
			logger.G.Biz(rCtx).With("trigger-id", triggerID).Error("failed to check operation history view permission, workflow not found")
			return resterrf.ErrWrap(resterrf.DBExecCmdFailed, fmt.Errorf("workflow not found for trigger_id: %s", triggerID))
		}
		if _, checked := checkedWorkflowIDs[workflow.WorkflowID]; checked {
			continue
		}
		if err := h.checkNodeWorkflowHistoryViewPermission(rCtx, workflow); err != nil {
			return err
		}
		checkedWorkflowIDs[workflow.WorkflowID] = struct{}{}
	}

	return nil
}

func (h *handler) checkWorkflowOperatePermission(rCtx restserver.IContext, workflowID string) error {
	nodeWorkflow, err := h.daoNodeWorkflow.GetNodeWorkflow(rCtx, workflowID)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check workflow operate permission, failed to get the target node workflow")
		return resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	return h.checkNodeWorkflowOperatePermission(rCtx, nodeWorkflow)
}

func (h *handler) checkWorkflowOperatePermissionForOperation(
	rCtx restserver.IContext, workflowID string, oper *workoper.Operation,
) error {

	nodeWorkflow, err := h.daoNodeWorkflow.GetNodeWorkflow(rCtx, workflowID)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check workflow operate permission, failed to get the target node workflow")
		return resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	if nodeWorkflow.TriggerID != oper.TriggerID {
		err = fmt.Errorf("workflow(%s) trigger_id(%s) does not match operation(%s) trigger_id(%s)",
			workflowID, nodeWorkflow.TriggerID, oper.OperationID, oper.TriggerID)
		logger.G.Biz(rCtx).WithErr(err).Error("failed to check workflow operate permission, workflow and operation mismatch")

		return resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	return h.checkNodeWorkflowOperatePermission(rCtx, nodeWorkflow)
}

func (h *handler) checkNodeWorkflowOperatePermission(rCtx restserver.IContext, nodeWorkflow *types.NodeWorkflow) error {
	resources := authRouter.BuildBizResources(nodeWorkflow.BizIDs...)
	actions := workflowOperateActions(nodeWorkflow.NodeRoles)

	actionResources := make(map[auth.Action][]types.AuthResource, len(actions))
	for _, action := range actions {
		actionResources[action] = resources
	}

	if authErr := h.authorizer.CheckMany(rCtx, actionResources); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to check workflow operate permission, permission denied")
		return resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}

	return nil
}

// workflowOperateActions determines which operate actions are required based on node roles.
// Returns ActionAgentOperate, ActionProxyOperate, or both depending on the roles present.
func workflowOperateActions(nodeRoles []types.NodeRole) []auth.Action {
	if len(nodeRoles) == 0 {
		return []auth.Action{auth.ActionAgentOperate, auth.ActionProxyOperate}
	}

	// Pre-allocate for at most 2 actions: AgentOperate and ProxyOperate
	const maxActions = 2
	actions := make([]auth.Action, 0, maxActions)
	needAgentOperate := false
	needProxyOperate := false

	for _, nodeRole := range nodeRoles {
		switch nodeRole {
		case types.NodeRoleBlank, types.NodeRoleAgent:
			needAgentOperate = true
		case types.NodeRoleProxy:
			needProxyOperate = true
		default:
			// Unknown role: require both permissions to be safe
			needAgentOperate = true
			needProxyOperate = true
		}
	}

	if needAgentOperate {
		actions = append(actions, auth.ActionAgentOperate)
	}
	if needProxyOperate {
		actions = append(actions, auth.ActionProxyOperate)
	}

	if len(actions) == 0 {
		return []auth.Action{auth.ActionAgentOperate, auth.ActionProxyOperate}
	}

	return actions
}
