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

package deploypolicy

import (
	"errors"
	"fmt"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/identifier"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/mongo"
)

func (s *Storage) ensureDeployPolicyWorkflow(nCtx contextx.IContext, operationID, triggerID string,
	policyID int64, operator string) (*types.DeployPolicyWorkflow, error) {

	if operationID == "" || triggerID == "" {
		return nil, base.ErrInvalidParam(errors.New("operation id and trigger id are required"))
	}
	opts := []deploypolicyworkflow.OptFn{
		deploypolicyworkflow.WithOperationID(operationID),
		deploypolicyworkflow.WithDeployPolicyID(policyID),
	}
	workflow, err := s.daoDeployPolicyWorkflow.Get(nCtx, opts...)
	if err != nil {
		if !errors.Is(err, base.ErrRecordNoFound()) {
			return nil, fmt.Errorf("failed to get operation workflow: %w", err)
		}
		workflow, err = s.createDeployPolicyWorkflow(nCtx, operationID, triggerID, policyID, operator)
		if err != nil {
			return nil, fmt.Errorf("failed to ensure operation workflow: %w", err)
		}
	}
	if workflow.TriggerID != triggerID {
		return nil, base.ErrInvalidParam(errors.New("operation trigger id does not match the persisted workflow"))
	}

	return workflow, nil
}

func (s *Storage) createDeployPolicyWorkflow(nCtx contextx.IContext, operationID, triggerID string,
	policyID int64, operator string) (*types.DeployPolicyWorkflow, error) {

	workflow := &types.DeployPolicyWorkflow{
		TenantID: nCtx.TenantID(), WorkflowID: identifier.GenWorkflowID(),
		OperationID: operationID, TriggerID: triggerID, DeployPolicyID: policyID,
		Operator: operator, OperateTime: time.Now(),
		Status:   types.DeployPolicyWorkflowStatusRunning,
		Children: make([]types.DeployPolicyWorkflowChild, 0),
	}
	if err := s.daoDeployPolicyWorkflow.Create(nCtx, workflow); err != nil {
		if !mongo.IsDuplicateKeyError(err) {
			return nil, fmt.Errorf("failed to create operation workflow: %w", err)
		}
		// Concurrent creators must reuse the winner's generated workflow ID.
		existing, getErr := s.daoDeployPolicyWorkflow.Get(nCtx,
			deploypolicyworkflow.WithOperationID(operationID), deploypolicyworkflow.WithDeployPolicyID(policyID))
		if getErr != nil {
			return nil, fmt.Errorf("failed to recover concurrent workflow creation: %w", errors.Join(err, getErr))
		}

		return existing, nil
	}

	return workflow, nil
}

func (s *Storage) updateDeployPolicyWorkflowStatus(nCtx contextx.IContext, workflowID string,
	status types.DeployPolicyWorkflowStatus, finishTime time.Time) error {

	if err := s.daoDeployPolicyWorkflow.UpdateStatus(nCtx, workflowID, status); err != nil {
		return fmt.Errorf("failed to update deploy policy workflow status: %w", err)
	}
	if err := s.daoDeployPolicyWorkflow.UpdateFinishTime(nCtx, workflowID, finishTime); err != nil {
		return fmt.Errorf("failed to update deploy policy workflow finish time: %w", err)
	}

	return nil
}

func (s *Storage) getDeployPolicyWorkflow(nCtx contextx.IContext, workflowID string) (*types.DeployPolicyWorkflow, error) {
	if workflowID == "" {
		return nil, base.ErrInvalidParam(errors.New("workflow id is empty"))
	}
	workflow, err := s.daoDeployPolicyWorkflow.Get(nCtx, deploypolicyworkflow.WithWorkflowID(workflowID))
	if err != nil {
		return nil, fmt.Errorf("failed to get deploy policy workflow: %w", err)
	}

	return workflow, nil
}

func (s *Storage) recordDeployPolicyWorkflowChild(nCtx contextx.IContext, workflowIDs []string,
	child types.DeployPolicyWorkflowChild) error {

	if err := s.daoDeployPolicyWorkflow.RecordChild(nCtx, workflowIDs, child); err != nil {
		return fmt.Errorf("failed to record deploy policy workflow child: %w", err)
	}

	return nil
}

func (s *Storage) listDeployPolicyWorkflows(nCtx contextx.IContext, page types.Page,
	condition *types.DeployPolicyWorkflowCondition) ([]*types.DeployPolicyWorkflow, int64, error) {

	page.Sort = types.WithSortFields(page.Sort, types.WithFieldDesc(deploypolicyworkflow.FieldKeyOperateTime))
	workflows, total, err := s.daoDeployPolicyWorkflow.List(nCtx, page, convertDeployPolicyWorkflowConditionToOptions(condition)...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list deploy policy workflows: %w", err)
	}

	return workflows, total, nil
}

func (s *Storage) countDeployPolicyWorkflows(nCtx contextx.IContext, condition *types.DeployPolicyWorkflowCondition) (int64, error) {
	total, err := s.daoDeployPolicyWorkflow.Count(nCtx, convertDeployPolicyWorkflowConditionToOptions(condition)...)
	if err != nil {
		return 0, fmt.Errorf("failed to count deploy policy workflows: %w", err)
	}

	return total, nil
}

func convertDeployPolicyWorkflowConditionToOptions(condition *types.DeployPolicyWorkflowCondition) []deploypolicyworkflow.OptFn {
	opts := make([]deploypolicyworkflow.OptFn, 0)
	if condition == nil {
		return opts
	}
	if condition.OperateTimeRange != nil {
		opts = append(opts, deploypolicyworkflow.WithOperateTimeRange(*condition.OperateTimeRange))
	}
	if exact := condition.ExactInclude; exact != nil {
		opts = append(opts,
			deploypolicyworkflow.WithWorkflowID(exact.WorkflowID...),
			deploypolicyworkflow.WithDeployPolicyID(exact.DeployPolicyID...),
			deploypolicyworkflow.WithStatus(exact.Status...),
			deploypolicyworkflow.WithOperator(exact.Operator...))
	}
	if exact := condition.ExactExclude; exact != nil {
		opts = append(opts,
			deploypolicyworkflow.WithoutWorkflowID(exact.WorkflowID...),
			deploypolicyworkflow.WithoutDeployPolicyID(exact.DeployPolicyID...),
			deploypolicyworkflow.WithoutStatus(exact.Status...),
			deploypolicyworkflow.WithoutOperator(exact.Operator...))
	}

	return opts
}
