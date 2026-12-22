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
	queries    [][]string
}

func (h *monitorOperationStub) ListWithLatestInstBriefDataByTriggerID(
	_ contextx.IContext, triggerIDs ...string,
) ([]*operation.Operation, error) {
	h.queries = append(h.queries, append([]string(nil), triggerIDs...))
	if h.err != nil {
		return nil, h.err
	}
	return h.operations, nil
}

type monitorWorkflowStub struct {
	daoNodeWorkflow.IHandler
	pages   [][]*types.NodeWorkflow
	updates []workflowUpdate
	calls   int
	ctxs    []contextx.IContext
}

type workflowUpdate struct {
	workflowID string
	status     types.NodeWorkflowStatus
	finishTime time.Time
	tenantID   string
}

func (h *monitorWorkflowStub) ScanWithLimit(
	nCtx contextx.IContext, _ string, _ int64, _ ...daoNodeWorkflow.OptFn,
) ([]*types.NodeWorkflow, error) {
	h.ctxs = append(h.ctxs, nCtx)
	if h.calls >= len(h.pages) {
		return nil, nil
	}
	page := h.pages[h.calls]
	h.calls++
	return page, nil
}

func (h *monitorWorkflowStub) UpdateResult(
	nCtx contextx.IContext, workflowID string, status types.NodeWorkflowStatus, finishTime time.Time,
) error {
	h.updates = append(h.updates, workflowUpdate{workflowID, status, finishTime, nCtx.TenantID()})
	return nil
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

func newMonitorStorage(operations []*operation.Operation, queryErr error, pages ...[]*types.NodeWorkflow) (*Storage, *monitorWorkflowStub, *monitorOperationStub) {
	workflowHandler := &monitorWorkflowStub{pages: pages}
	operationHandler := &monitorOperationStub{operations: operations, err: queryErr}
	return &Storage{
		daoOperation:           operationHandler,
		daoNodeWorkflow:        workflowHandler,
		workflowMonitorCursors: map[string]*workflowMonitorCursor{"tenant": {}},
	}, workflowHandler, operationHandler
}

func TestMonitorWorkflowPageKeepsRunningWorkflowWhenOperationUnfinished(t *testing.T) {
	workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning}
	for _, unfinished := range []*operation.Operation{{TriggerID: "trigger"}, {TriggerID: "trigger", LatestInstBriefData: &operation.InstanceBriefData{}}} {
		s, workflowHandler, _ := newMonitorStorage([]*operation.Operation{
			newOperationSummary("trigger", "finished", operation.StateSuccess, time.Now()), unfinished,
		}, nil, []*types.NodeWorkflow{workflow})
		cursor := s.workflowMonitorCursors["tenant"]
		require.NoError(t, s.monitorWorkflowPage(contextx.From(contextx.Background(), contextx.WithTenantID("tenant")), cursor, false))
		require.Empty(t, workflowHandler.updates)
		require.Equal(t, "workflow", cursor.runningID)
	}
}

func TestMonitorWorkflowPageAggregatesAllOperations(t *testing.T) {
	latest := time.Now().Add(-time.Minute)
	cases := []struct {
		name       string
		operations []*operation.Operation
		status     types.NodeWorkflowStatus
	}{
		{"success", []*operation.Operation{newOperationSummary("trigger", "one", operation.StateSuccess, latest.Add(-time.Minute)), newOperationSummary("trigger", "two", operation.StateSuccess, latest)}, types.NodeWorkflowStatusSuccess},
		{"failed", []*operation.Operation{newOperationSummary("trigger", "one", operation.StateFailed, latest.Add(-time.Minute)), newOperationSummary("trigger", "two", operation.StateTimeout, latest)}, types.NodeWorkflowStatusFailed},
		{"partial", []*operation.Operation{newOperationSummary("trigger", "one", operation.StateSuccess, latest.Add(-time.Minute)), newOperationSummary("trigger", "two", operation.StateFailed, latest)}, types.NodeWorkflowStatusPartialFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning}
			s, handler, operationHandler := newMonitorStorage(tc.operations, nil, []*types.NodeWorkflow{workflow})
			cursor := s.workflowMonitorCursors["tenant"]
			require.NoError(t, s.monitorWorkflowPage(contextx.From(contextx.Background(), contextx.WithTenantID("tenant")), cursor, false))
			require.Len(t, handler.updates, 1)
			require.Equal(t, tc.status, handler.updates[0].status)
			require.Equal(t, latest, handler.updates[0].finishTime)
			require.Equal(t, [][]string{{"trigger"}}, operationHandler.queries)
		})
	}
}

func TestMonitorWorkflowPageQueryFailureAdvancesRunningOnly(t *testing.T) {
	workflow := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "workflow", Status: types.NodeWorkflowStatusRunning, OperateTime: time.Now().Add(-2 * time.Minute)}
	s, handler, _ := newMonitorStorage(
		nil, errors.New("operation query failed"),
		[]*types.NodeWorkflow{workflow}, []*types.NodeWorkflow{workflow},
	)
	cursor := s.workflowMonitorCursors["tenant"]
	require.Error(t, s.monitorWorkflowPage(contextx.From(contextx.Background(), contextx.WithTenantID("tenant")), cursor, false))
	require.Empty(t, handler.updates)
	require.Equal(t, workflow.WorkflowID, cursor.runningID)

	cursor.recentRange = types.RecentTimeRange(time.Hour)
	cursor.recentID = "before"
	require.Error(t, s.monitorWorkflowPage(contextx.From(contextx.Background(), contextx.WithTenantID("tenant")), cursor, true))
	require.Equal(t, "before", cursor.recentID)
}

func TestMonitorWorkflowPageMissingOperationGraceAndTerminalPreservation(t *testing.T) {
	old := time.Now().Add(-missingOperationGraceTime - time.Second)
	running := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "running", Status: types.NodeWorkflowStatusRunning, OperateTime: old}
	terminal := &types.NodeWorkflow{TriggerID: "trigger", WorkflowID: "terminal", Status: types.NodeWorkflowStatusSuccess, OperateTime: old}
	s, handler, _ := newMonitorStorage(nil, nil, []*types.NodeWorkflow{running, terminal})
	cursor := s.workflowMonitorCursors["tenant"]
	require.NoError(t, s.monitorWorkflowPage(contextx.From(contextx.Background(), contextx.WithTenantID("tenant")), cursor, false))
	require.Len(t, handler.updates, 1)
	require.Equal(t, types.NodeWorkflowStatusFailed, handler.updates[0].status)
}

func TestRefreshNodeWorkflowResultStableZeroEndTimeAndIdempotentSkip(t *testing.T) {
	workflow := &types.NodeWorkflow{TenantID: "tenant", WorkflowID: "workflow", Status: types.NodeWorkflowStatusSuccess, FinishTime: time.Unix(100, 0)}
	operationSummary := newOperationSummary("trigger", "operation", operation.StateSuccess, time.Time{})
	s, handler, _ := newMonitorStorage([]*operation.Operation{operationSummary}, nil)
	require.NoError(t, s.refreshNodeWorkflowResult(contextx.From(contextx.Background(), contextx.WithTenantID("other")), workflow, []*operation.Operation{operationSummary}))
	require.Empty(t, handler.updates)
}
