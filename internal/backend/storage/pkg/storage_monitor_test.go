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
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	packageworkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/package-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	workflowoperation "github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

type packageWorkflowUpdateRecorder struct {
	packageworkflow.IHandler
	updates []packageWorkflowUpdate
}

type packageWorkflowUpdate struct {
	workflowID string
	status     types.PackageWorkflowStatus
	finishTime time.Time
}

func (r *packageWorkflowUpdateRecorder) UpdateResult(
	_ contextx.IContext, workflowID string, status types.PackageWorkflowStatus, finishTime time.Time,
) error {
	r.updates = append(r.updates, packageWorkflowUpdate{workflowID: workflowID, status: status, finishTime: finishTime})
	return nil
}

func newPackageWorkflowMonitorStorage(mt *mtest.T, recorder *packageWorkflowUpdateRecorder) *Storage {
	return &Storage{
		daoOperation:              daoOperation.New(mt.DB),
		daoPackageWorkflow:        recorder,
		monitoredPackageWorkflows: make(map[string]*types.PackageWorkflow),
	}
}

func monitorWorkflow(status types.PackageWorkflowStatus) *types.PackageWorkflow {
	return &types.PackageWorkflow{
		TenantID:    "tenant",
		WorkflowID:  "workflow",
		TriggerID:   "trigger",
		Status:      status,
		OperateTime: time.Now(),
	}
}

func operationDocument(triggerID, operationID string, state workflowoperation.State, endedAt time.Time) bson.D {
	return bson.D{{Key: "data", Value: daoOperation.Operation{
		TriggerID:   triggerID,
		OperationID: operationID,
		LatestInstBriefData: &daoOperation.InstBriefData{
			OperInstID: operationID + "-instance",
			LifeCycle:  &daoOperation.LifeCycle{State: string(state), EndedAt: endedAt},
		},
	}}}
}

func TestMonitorPackageWorkflowStatusUsesCompleteOperationSummaries(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	mt.Run("unfinished operation keeps workflow running", func(mt *mtest.T) {
		recorder := &packageWorkflowUpdateRecorder{}
		s := newPackageWorkflowMonitorStorage(mt, recorder)
		s.monitoredPackageWorkflows["trigger"] = monitorWorkflow(types.PackageWorkflowStatusRunning)
		ns := mt.DB.Name() + "." + daoOperation.TableName
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch,
			operationDocument("trigger", "finished", workflowoperation.StateSuccess, time.Now()),
			bson.D{{Key: "data", Value: daoOperation.Operation{TriggerID: "trigger", OperationID: "unfinished"}}}))

		require.NoError(mt, s.monitorPackageWorkflowStatus(nCtx))
		require.Empty(mt, recorder.updates)
		require.Contains(mt, s.monitoredPackageWorkflows, "trigger")
	})

	for _, tc := range []struct {
		name   string
		states []workflowoperation.State
		want   types.PackageWorkflowStatus
	}{
		{name: "all success", states: []workflowoperation.State{workflowoperation.StateSuccess, workflowoperation.StateSuccess}, want: types.PackageWorkflowStatusSuccess},
		{name: "all failed", states: []workflowoperation.State{workflowoperation.StateFailed, workflowoperation.StateTimeout}, want: types.PackageWorkflowStatusFailed},
		{name: "partial failed", states: []workflowoperation.State{workflowoperation.StateSuccess, workflowoperation.StateFailed}, want: types.PackageWorkflowStatusPartialFailed},
	} {
		mt.Run(tc.name, func(mt *mtest.T) {
			recorder := &packageWorkflowUpdateRecorder{}
			s := newPackageWorkflowMonitorStorage(mt, recorder)
			s.monitoredPackageWorkflows["trigger"] = monitorWorkflow(types.PackageWorkflowStatusRunning)
			ns := mt.DB.Name() + "." + daoOperation.TableName
			firstEndedAt := time.Now().Add(-time.Minute)
			latestEndedAt := time.Now()
			mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch,
				operationDocument("trigger", "first", tc.states[0], firstEndedAt),
				operationDocument("trigger", "second", tc.states[1], latestEndedAt)))

			require.NoError(mt, s.monitorPackageWorkflowStatus(nCtx))
			require.Len(mt, recorder.updates, 1)
			require.Equal(mt, tc.want, recorder.updates[0].status)
			require.Equal(mt, latestEndedAt.UTC().Truncate(time.Millisecond), recorder.updates[0].finishTime)
			require.NotContains(mt, s.monitoredPackageWorkflows, "trigger")
		})
	}
}

func TestMonitorPackageWorkflowStatusQueryErrorsKeepWorkflowMonitored(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	mt.Run("decode failure", func(mt *mtest.T) {
		recorder := &packageWorkflowUpdateRecorder{}
		s := newPackageWorkflowMonitorStorage(mt, recorder)
		s.monitoredPackageWorkflows["trigger"] = monitorWorkflow(types.PackageWorkflowStatusRunning)
		ns := mt.DB.Name() + "." + daoOperation.TableName
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch, bson.D{{Key: "data", Value: "invalid"}}))

		require.Error(mt, s.monitorPackageWorkflowStatus(nCtx))
		require.Empty(mt, recorder.updates)
		require.Contains(mt, s.monitoredPackageWorkflows, "trigger")
	})

	mt.Run("getMore failure", func(mt *mtest.T) {
		recorder := &packageWorkflowUpdateRecorder{}
		s := newPackageWorkflowMonitorStorage(mt, recorder)
		s.monitoredPackageWorkflows["trigger"] = monitorWorkflow(types.PackageWorkflowStatusRunning)
		ns := mt.DB.Name() + "." + daoOperation.TableName
		mt.AddMockResponses(
			mtest.CreateCursorResponse(1, ns, mtest.FirstBatch,
				operationDocument("trigger", "first", workflowoperation.StateSuccess, time.Now())),
			mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 43, Message: "cursor lost"}),
		)

		require.ErrorContains(mt, s.monitorPackageWorkflowStatus(nCtx), "cursor lost")
		require.Empty(mt, recorder.updates)
		require.Contains(mt, s.monitoredPackageWorkflows, "trigger")
	})
}

func TestMonitorPackageWorkflowStatusEmptyOperationFallback(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))

	mt.Run("running workflow falls back after grace time", func(mt *mtest.T) {
		recorder := &packageWorkflowUpdateRecorder{}
		s := newPackageWorkflowMonitorStorage(mt, recorder)
		workflow := monitorWorkflow(types.PackageWorkflowStatusRunning)
		workflow.OperateTime = time.Now().Add(-packageWorkflowMissingOperationGraceTime - time.Second)
		s.monitoredPackageWorkflows["trigger"] = workflow
		ns := mt.DB.Name() + "." + daoOperation.TableName
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))

		require.NoError(mt, s.monitorPackageWorkflowStatus(nCtx))
		require.Len(mt, recorder.updates, 1)
		require.Equal(mt, types.PackageWorkflowStatusFailed, recorder.updates[0].status)
		require.NotContains(mt, s.monitoredPackageWorkflows, "trigger")
	})

	mt.Run("finished workflow is not overwritten", func(mt *mtest.T) {
		recorder := &packageWorkflowUpdateRecorder{}
		s := newPackageWorkflowMonitorStorage(mt, recorder)
		s.monitoredPackageWorkflows["trigger"] = monitorWorkflow(types.PackageWorkflowStatusSuccess)
		ns := mt.DB.Name() + "." + daoOperation.TableName
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))

		require.NoError(mt, s.monitorPackageWorkflowStatus(nCtx))
		require.Empty(mt, recorder.updates)
		require.NotContains(mt, s.monitoredPackageWorkflows, "trigger")
	})
}
