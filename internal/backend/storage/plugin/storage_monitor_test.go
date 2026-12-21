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

package plugin

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	pluginworkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/plugin-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/stretchr/testify/require"
)

type monitorOperationStub struct {
	daoOperation.IHandler
	operations []*operation.Operation
	err        error
}

func (s *monitorOperationStub) ListWithLatestInstBriefDataByTriggerID(
	_ contextx.IContext, _ ...string,
) ([]*operation.Operation, error) {
	return s.operations, s.err
}

type monitorWorkflowStub struct {
	pluginworkflow.IHandler
	updates []workflowUpdate
}

type workflowUpdate struct {
	workflowID string
	status     types.PluginWorkflowStatus
	finishTime time.Time
}

func (s *monitorWorkflowStub) UpdateResult(
	_ contextx.IContext, workflowID string, status types.PluginWorkflowStatus, finishTime time.Time,
) error {
	s.updates = append(s.updates, workflowUpdate{workflowID: workflowID, status: status, finishTime: finishTime})
	return nil
}

func newMonitorStorage(
	operations []*operation.Operation, queryErr error, workflows map[string]*types.PluginWorkflow,
) (*Storage, *monitorWorkflowStub) {
	workflowDAO := &monitorWorkflowStub{}
	return &Storage{
		daoOperation:            &monitorOperationStub{operations: operations, err: queryErr},
		daoPluginWorkflow:       workflowDAO,
		monitoredWorkflows:      workflows,
		monitoredWorkflowsMutex: sync.RWMutex{},
	}, workflowDAO
}

func finishedOperation(triggerID string, state operation.State, endedAt time.Time) *operation.Operation {
	return &operation.Operation{
		TriggerID: triggerID,
		LatestInstBriefData: &operation.InstanceBriefData{
			Lifecycle: &operation.Lifecycle{State: state, EndedAt: endedAt},
		},
	}
}

func TestMonitorWorkflowStatusKeepsWorkflowWhenAnyOperationIsUnfinished(t *testing.T) {
	workflows := map[string]*types.PluginWorkflow{
		"trigger": {WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning},
	}
	for _, unfinished := range []*operation.Operation{
		{TriggerID: "trigger"},
		{TriggerID: "trigger", LatestInstBriefData: &operation.InstanceBriefData{}},
		finishedOperation("trigger", operation.StateRunning, time.Time{}),
	} {
		s, workflowDAO := newMonitorStorage([]*operation.Operation{
			finishedOperation("trigger", operation.StateSuccess, time.Now()), unfinished,
		}, nil, workflows)

		require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
		require.Empty(t, workflowDAO.updates)
		require.Contains(t, s.monitoredWorkflows, "trigger")
	}
}

func TestMonitorWorkflowStatusAggregatesFinishedOperations(t *testing.T) {
	firstEnd := time.Now().Add(-time.Minute)
	latestEnd := time.Now()
	tests := []struct {
		name       string
		operations []*operation.Operation
		status     types.PluginWorkflowStatus
	}{
		{
			name: "success",
			operations: []*operation.Operation{
				finishedOperation("trigger", operation.StateSuccess, firstEnd),
				finishedOperation("trigger", operation.StateSuccess, latestEnd),
			},
			status: types.PluginWorkflowStatusSuccess,
		},
		{
			name: "failed",
			operations: []*operation.Operation{
				finishedOperation("trigger", operation.StateFailed, firstEnd),
				finishedOperation("trigger", operation.StateTimeout, latestEnd),
			},
			status: types.PluginWorkflowStatusFailed,
		},
		{
			name: "partial failed",
			operations: []*operation.Operation{
				finishedOperation("trigger", operation.StateSuccess, firstEnd),
				finishedOperation("trigger", operation.StateFailed, latestEnd),
			},
			status: types.PluginWorkflowStatusPartialFailed,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s, workflowDAO := newMonitorStorage(test.operations, nil, map[string]*types.PluginWorkflow{
				"trigger": {WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning},
			})

			require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
			require.Len(t, workflowDAO.updates, 1)
			require.Equal(t, test.status, workflowDAO.updates[0].status)
			require.Equal(t, latestEnd, workflowDAO.updates[0].finishTime)
			require.NotContains(t, s.monitoredWorkflows, "trigger")
		})
	}
}

func TestMonitorWorkflowStatusQueryErrorKeepsWorkflowAndSkipsFallback(t *testing.T) {
	for _, queryErr := range []error{errors.New("decode failed"), errors.New("getMore failed")} {
		s, workflowDAO := newMonitorStorage(nil, queryErr, map[string]*types.PluginWorkflow{
			"trigger": {
				WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning,
				OperateTime: time.Now().Add(-2 * time.Minute),
			},
		})

		require.Error(t, s.monitorWorkflowStatus(contextx.Background()))
		require.Empty(t, workflowDAO.updates)
		require.Contains(t, s.monitoredWorkflows, "trigger")
	}
}

func TestMonitorWorkflowStatusEmptyResultUsesMissingOperationFallback(t *testing.T) {
	s, workflowDAO := newMonitorStorage(nil, nil, map[string]*types.PluginWorkflow{
		"trigger": {
			WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning,
			OperateTime: time.Now().Add(-2 * time.Minute),
		},
		"finished-trigger": {
			WorkflowID: "finished-workflow", TriggerID: "finished-trigger", Status: types.PluginWorkflowStatusSuccess,
		},
	})

	require.NoError(t, s.monitorWorkflowStatus(contextx.Background()))
	require.Len(t, workflowDAO.updates, 1)
	require.Equal(t, "workflow", workflowDAO.updates[0].workflowID)
	require.Equal(t, types.PluginWorkflowStatusFailed, workflowDAO.updates[0].status)
	require.False(t, workflowDAO.updates[0].finishTime.IsZero())
	require.NotContains(t, s.monitoredWorkflows, "trigger")
	require.NotContains(t, s.monitoredWorkflows, "finished-trigger")
}
