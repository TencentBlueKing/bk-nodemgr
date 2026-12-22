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
	"context"
	"errors"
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
	page    []*types.PluginWorkflow
	err     error
	ctx     contextx.IContext
}

type workflowUpdate struct {
	workflowID string
	status     types.PluginWorkflowStatus
	finishTime time.Time
}

func (s *monitorWorkflowStub) ScanWithLimit(
	_ contextx.IContext, _ string, _ int64, _ ...pluginworkflow.OptFn,
) ([]*types.PluginWorkflow, error) {
	return s.page, s.err
}

func (s *monitorWorkflowStub) UpdateResult(
	ctx contextx.IContext, workflowID string, status types.PluginWorkflowStatus, finishTime time.Time,
) error {
	s.ctx = ctx
	s.updates = append(s.updates, workflowUpdate{workflowID: workflowID, status: status, finishTime: finishTime})
	return nil
}

func newMonitorStorage(operations []*operation.Operation, queryErr error,
	workflows []*types.PluginWorkflow) (*Storage, *monitorWorkflowStub) {
	workflowDAO := &monitorWorkflowStub{page: workflows}
	return &Storage{
		daoOperation:      &monitorOperationStub{operations: operations, err: queryErr},
		daoPluginWorkflow: workflowDAO,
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

func TestMonitorWorkflowPageKeepsUnfinishedOperation(t *testing.T) {
	s, workflowDAO := newMonitorStorage([]*operation.Operation{
		finishedOperation("trigger", operation.StateSuccess, time.Now()),
		{TriggerID: "trigger"},
	}, nil, []*types.PluginWorkflow{{WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning}})

	require.NoError(t, s.monitorWorkflowPage(contextx.Background(), &workflowMonitorCursor{}, false))
	require.Empty(t, workflowDAO.updates)
}

func TestMonitorWorkflowPageAggregatesAllOperations(t *testing.T) {
	latestEnd := time.Now()
	s, workflowDAO := newMonitorStorage([]*operation.Operation{
		finishedOperation("trigger", operation.StateSuccess, latestEnd.Add(-time.Minute)),
		finishedOperation("trigger", operation.StateFailed, latestEnd),
	}, nil, []*types.PluginWorkflow{{WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning}})

	require.NoError(t, s.monitorWorkflowPage(contextx.Background(), &workflowMonitorCursor{}, false))
	require.Len(t, workflowDAO.updates, 1)
	require.Equal(t, types.PluginWorkflowStatusPartialFailed, workflowDAO.updates[0].status)
	require.Equal(t, latestEnd, workflowDAO.updates[0].finishTime)
}

func TestMonitorWorkflowPageQueryFailureAdvancesRunningOnly(t *testing.T) {
	s, workflowDAO := newMonitorStorage(nil, errors.New("query failed"), []*types.PluginWorkflow{
		{WorkflowID: "workflow", TriggerID: "trigger", Status: types.PluginWorkflowStatusRunning},
	})
	cursor := &workflowMonitorCursor{recentID: "before"}
	require.Error(t, s.monitorWorkflowPage(contextx.Background(), cursor, false))
	require.Equal(t, "workflow", cursor.runningID)
	require.Empty(t, workflowDAO.updates)

	require.Error(t, s.monitorWorkflowPage(contextx.Background(), cursor, true))
	require.Equal(t, "before", cursor.recentID)
	require.Empty(t, workflowDAO.updates)
}

func TestMonitorWorkflowPageMissingOperationGraceAndTerminalPreservation(t *testing.T) {
	workflows := []*types.PluginWorkflow{
		{WorkflowID: "running", TriggerID: "missing", Status: types.PluginWorkflowStatusRunning,
			OperateTime: time.Now().Add(-2 * time.Minute)},
		{WorkflowID: "finished", TriggerID: "finished-trigger", Status: types.PluginWorkflowStatusSuccess},
	}
	s, workflowDAO := newMonitorStorage(nil, nil, workflows)
	require.NoError(t, s.monitorWorkflowPage(contextx.Background(), &workflowMonitorCursor{}, false))
	require.Len(t, workflowDAO.updates, 1)
	require.Equal(t, "running", workflowDAO.updates[0].workflowID)
	require.Equal(t, types.PluginWorkflowStatusFailed, workflowDAO.updates[0].status)
}

func TestMonitorWorkflowPageStableZeroEndTimeAndTenantIsolation(t *testing.T) {
	workflow := &types.PluginWorkflow{TenantID: "tenant-b", WorkflowID: "workflow", TriggerID: "trigger",
		Status: types.PluginWorkflowStatusSuccess, FinishTime: time.Unix(10, 0)}
	s, workflowDAO := newMonitorStorage([]*operation.Operation{
		finishedOperation("trigger", operation.StateSuccess, time.Time{}),
	}, nil, []*types.PluginWorkflow{workflow})
	tenantCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant-a"))
	require.NoError(t, s.monitorWorkflowPage(tenantCtx, &workflowMonitorCursor{}, true))
	require.Empty(t, workflowDAO.updates)

	workflow.Status = types.PluginWorkflowStatusRunning
	require.NoError(t, s.monitorWorkflowPage(tenantCtx, &workflowMonitorCursor{}, false))
	require.Len(t, workflowDAO.updates, 1)
	require.Equal(t, "tenant-b", workflowDAO.ctx.TenantID())
	require.False(t, workflowDAO.updates[0].finishTime.IsZero())
}
