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

package pkg

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	packageworkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/package-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	workflowoperation "github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/stretchr/testify/require"
)

type packageWorkflowUpdate struct {
	tenantID   string
	workflowID string
	status     types.PackageWorkflowStatus
	finishTime time.Time
}

type packageWorkflowMonitorDAO struct {
	packageworkflow.IHandler
	pages   func(contextx.IContext, string, []packageworkflow.OptFn) []*types.PackageWorkflow
	updates []packageWorkflowUpdate
}

func (d *packageWorkflowMonitorDAO) ScanWithLimit(
	nCtx contextx.IContext, after string, _ int64, opts ...packageworkflow.OptFn,
) ([]*types.PackageWorkflow, error) {
	return d.pages(nCtx, after, opts), nil
}

func (d *packageWorkflowMonitorDAO) UpdateResult(
	nCtx contextx.IContext, workflowID string, status types.PackageWorkflowStatus, finishTime time.Time,
) error {
	d.updates = append(d.updates, packageWorkflowUpdate{
		tenantID: nCtx.TenantID(), workflowID: workflowID, status: status, finishTime: finishTime,
	})
	return nil
}

type packageOperationDAO struct {
	daoOperation.IHandler
	operations map[string][]*workflowoperation.Operation
	err        error
}

func (d *packageOperationDAO) ListWithLatestInstBriefDataByTriggerID(
	_ contextx.IContext, triggerIDs ...string,
) ([]*workflowoperation.Operation, error) {
	if d.err != nil {
		return nil, d.err
	}
	var result []*workflowoperation.Operation
	for _, triggerID := range triggerIDs {
		result = append(result, d.operations[triggerID]...)
	}
	return result, nil
}

func newMonitorStorage(workflowDAO *packageWorkflowMonitorDAO, operationDAO *packageOperationDAO) *Storage {
	return &Storage{daoPackageWorkflow: workflowDAO, daoOperation: operationDAO}
}

func packageWorkflow(id, trigger string, status types.PackageWorkflowStatus) *types.PackageWorkflow {
	return &types.PackageWorkflow{
		TenantID: "tenant", WorkflowID: id, TriggerID: trigger, Status: status,
		OperateTime: time.Now().Add(-2 * time.Minute),
	}
}

func finishedOperation(trigger, id string, state workflowoperation.State, endedAt time.Time) *workflowoperation.Operation {
	return &workflowoperation.Operation{
		TriggerID: trigger, OperationID: id,
		LatestInstBriefData: &workflowoperation.InstanceBriefData{
			Lifecycle: &workflowoperation.Lifecycle{State: state, EndedAt: endedAt},
		},
	}
}

func TestPackageWorkflowMonitorAggregatesAllOperationsForOneTrigger(t *testing.T) {
	endedAt := time.Now().Add(-time.Second)
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)}
	}}
	operationDAO := &packageOperationDAO{operations: map[string][]*workflowoperation.Operation{
		"trigger": {
			finishedOperation("trigger", "success", workflowoperation.StateSuccess, endedAt),
			finishedOperation("trigger", "failed", workflowoperation.StateFailed, endedAt.Add(time.Second)),
		},
	}}
	s := newMonitorStorage(workflowDAO, operationDAO)
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, false))
	require.Len(t, workflowDAO.updates, 1)
	require.Equal(t, types.PackageWorkflowStatusPartialFailed, workflowDAO.updates[0].status)
	require.True(t, endedAt.Add(time.Second).Equal(workflowDAO.updates[0].finishTime))
}

func TestPackageWorkflowMonitorKeepsUnfinishedOperationRunning(t *testing.T) {
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)}
	}}
	operationDAO := &packageOperationDAO{operations: map[string][]*workflowoperation.Operation{
		"trigger": {finishedOperation("trigger", "unfinished", workflowoperation.StateRunning, time.Time{})},
	}}
	s := newMonitorStorage(workflowDAO, operationDAO)
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, false))
	require.Empty(t, workflowDAO.updates)
}

func TestPackageWorkflowMonitorIsolatesOperationQueryFailure(t *testing.T) {
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, after string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		if after == "" {
			return []*types.PackageWorkflow{packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)}
		}
		return nil
	}}
	operationDAO := &packageOperationDAO{err: errors.New("query failed"), operations: map[string][]*workflowoperation.Operation{}}
	s := newMonitorStorage(workflowDAO, operationDAO)
	cursor := &packageWorkflowMonitorCursor{}
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	require.Error(t, s.monitorPackageWorkflowPage(nCtx, cursor, false))
	require.Equal(t, "workflow", cursor.runningID)
	require.Empty(t, workflowDAO.updates)

	operationDAO.err = nil
	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, cursor, false))
	require.Empty(t, workflowDAO.updates)
}

func TestPackageWorkflowMonitorMissingOperationGraceAndTerminalPreservation(t *testing.T) {
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)}
	}}
	s := newMonitorStorage(workflowDAO, &packageOperationDAO{operations: map[string][]*workflowoperation.Operation{}})
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))
	workflow := packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)
	workflow.OperateTime = time.Now().Add(-packageWorkflowMissingOperationGraceTime - time.Second)
	workflowDAO.pages = func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{workflow}
	}

	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, false))
	require.Equal(t, types.PackageWorkflowStatusFailed, workflowDAO.updates[0].status)

	workflowDAO.updates = nil
	workflow.Status = types.PackageWorkflowStatusSuccess
	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, false))
	require.Empty(t, workflowDAO.updates)
}

func TestPackageWorkflowMonitorUsesWorkflowTenantForUpdates(t *testing.T) {
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusRunning)}
	}}
	operationDAO := &packageOperationDAO{operations: map[string][]*workflowoperation.Operation{
		"trigger": {finishedOperation("trigger", "success", workflowoperation.StateSuccess, time.Now())},
	}}
	s := newMonitorStorage(workflowDAO, operationDAO)
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("caller-tenant"))

	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, false))
	require.Equal(t, "tenant", workflowDAO.updates[0].tenantID)
}

func TestPackageWorkflowMonitorSkipsStableResults(t *testing.T) {
	finishTime := time.Now().Add(-time.Minute)
	workflow := packageWorkflow("workflow", "trigger", types.PackageWorkflowStatusSuccess)
	workflow.FinishTime = finishTime
	workflowDAO := &packageWorkflowMonitorDAO{pages: func(_ contextx.IContext, _ string, _ []packageworkflow.OptFn) []*types.PackageWorkflow {
		return []*types.PackageWorkflow{workflow}
	}}
	operationDAO := &packageOperationDAO{operations: map[string][]*workflowoperation.Operation{
		"trigger": {finishedOperation("trigger", "success", workflowoperation.StateSuccess, time.Time{})},
	}}
	s := newMonitorStorage(workflowDAO, operationDAO)
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	require.NoError(t, s.monitorPackageWorkflowPage(nCtx, &packageWorkflowMonitorCursor{}, true))
	require.Empty(t, workflowDAO.updates)
}
