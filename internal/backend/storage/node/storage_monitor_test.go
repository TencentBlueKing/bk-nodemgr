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

package node

import (
	"errors"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoNodeWorkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/node-workflow"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/stretchr/testify/require"
)

type monitorOperationStub struct {
	daoOperation.IHandler
	operations []*operation.Operation
	err        error
}

func (h *monitorOperationStub) ListWithLatestInstBriefDataByTriggerID(
	_ contextx.IContext, _ ...string,
) ([]*operation.Operation, error) {
	if h.err != nil {
		return nil, h.err
	}
	return h.operations, nil
}

type monitorWorkflowStub struct {
	daoNodeWorkflow.IHandler
	updates []workflowUpdate
}

type workflowUpdate struct {
	workflowID string
	status     types.NodeWorkflowStatus
	finishTime time.Time
}

func (h *monitorWorkflowStub) UpdateResult(
	_ contextx.IContext, workflowID string, status types.NodeWorkflowStatus, finishTime time.Time,
) error {
	h.updates = append(h.updates, workflowUpdate{workflowID, status, finishTime})
	return nil
}

func newMonitorStorage(
	operations []*operation.Operation, queryErr error, workflow *types.NodeWorkflow,
) (*Storage, *monitorWorkflowStub) {
	workflowHandler := &monitorWorkflowStub{}
	return &Storage{
		daoOperation:       &monitorOperationStub{operations: operations, err: queryErr},
		daoNodeWorkflow:    workflowHandler,
		monitoredWorkflows: map[string]*types.NodeWorkflow{workflow.TriggerID: workflow},
	}, workflowHandler
}

func newOperationSummary(triggerID, operationID string, state operation.State, endedAt time.Time) *operation.Operation {
	return &operation.Operation{
		TriggerID:   triggerID,
		OperationID: operationID,
		LatestInstBriefData: &operation.InstanceBriefData{
			Lifecycle: &operation.Lifecycle{State: state, EndedAt: endedAt},
		},
	}
}

func TestMonitorWorkflowStatusKeepsWorkflowWhenOperationUnfinished(t *testing.T) {
	workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning}
	for _, unfinished := range []*operation.Operation{
		{TriggerID: "trigger"},
		{TriggerID: "trigger", LatestInstBriefData: &operation.InstanceBriefData{}},
	} {
		s, workflowHandler := newMonitorStorage([]*operation.Operation{
			newOperationSummary("trigger", "finished", operation.StateSuccess, time.Now()), unfinished,
		}, nil, workflow)
		require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
		require.Empty(t, workflowHandler.updates)
		require.Contains(t, s.monitoredWorkflows, "trigger")
	}
}

func TestMonitorWorkflowStatusAggregatesFinishedOperations(t *testing.T) {
	latest := time.Now().Add(-time.Minute)
	tests := []struct {
		name       string
		operations []*operation.Operation
		wantStatus types.NodeWorkflowStatus
	}{
		{
			name: "success",
			operations: []*operation.Operation{
				newOperationSummary("trigger", "success-1", operation.StateSuccess, latest.Add(-time.Minute)),
				newOperationSummary("trigger", "success-2", operation.StateSuccess, latest),
			},
			wantStatus: types.NodeWorkflowStatusSuccess,
		},
		{
			name: "failed",
			operations: []*operation.Operation{
				newOperationSummary("trigger", "failed-1", operation.StateFailed, latest.Add(-time.Minute)),
				newOperationSummary("trigger", "failed-2", operation.StateTimeout, latest),
			},
			wantStatus: types.NodeWorkflowStatusFailed,
		},
		{
			name: "partial failed",
			operations: []*operation.Operation{
				newOperationSummary("trigger", "success", operation.StateSuccess, latest.Add(-time.Minute)),
				newOperationSummary("trigger", "failed", operation.StateFailed, latest),
			},
			wantStatus: types.NodeWorkflowStatusPartialFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning}
			s, workflowHandler := newMonitorStorage(tt.operations, nil, workflow)
			require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
			require.Equal(t, []workflowUpdate{{"workflow", tt.wantStatus, latest}}, workflowHandler.updates)
			require.NotContains(t, s.monitoredWorkflows, "trigger")
		})
	}
}

func TestMonitorWorkflowStatusQueryErrorKeepsWorkflow(t *testing.T) {
	workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning}
	for _, queryErr := range []error{errors.New("failed to decode listed document"), errors.New("failed to read listed documents: cursor lost")} {
		s, workflowHandler := newMonitorStorage(nil, queryErr, workflow)
		err := s.monitorWorkflowStatus(contextx.Background())
		require.ErrorContains(t, err, queryErr.Error())
		require.Empty(t, workflowHandler.updates)
		require.Contains(t, s.monitoredWorkflows, "trigger")
	}
}

func TestMonitorWorkflowStatusMissingOperationFallback(t *testing.T) {
	old := time.Now().Add(-missingOperationGraceTime - time.Second)
	for _, workflow := range []*types.NodeWorkflow{
		{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning, OperateTime: old},
		{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusSuccess, OperateTime: old},
	} {
		s, workflowHandler := newMonitorStorage(nil, nil, workflow)
		require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
		if workflow.Status == types.NodeWorkflowStatusRunning {
			require.Len(t, workflowHandler.updates, 1)
			require.Equal(t, types.NodeWorkflowStatusFailed, workflowHandler.updates[0].status)
		} else {
			require.Empty(t, workflowHandler.updates)
		}
		require.NotContains(t, s.monitoredWorkflows, "trigger")
	}
}
