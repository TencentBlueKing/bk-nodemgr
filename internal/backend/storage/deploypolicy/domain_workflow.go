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
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/scheduler"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

const (
	recentMonitoredTime       = 5 * time.Minute
	missingOperationGraceTime = time.Minute
	// Bound both operation ID queries and writes within the scheduler's ten-second budget.
	workflowMonitorPageSize    = 100
	workflowMonitorPagesPerRun = 4
	workflowMonitorPageTimeout = 2 * time.Second
)

// workflowMonitorCursor is owned by the monitor task; zero time boundaries start a new sweep.
type workflowMonitorCursor struct {
	runningID     string
	runningBefore time.Time
	recent        *types.DeployPolicyWorkflow
	recentRange   types.TimeRange
	nextRecent    bool
}

func (s *Storage) registerScheduler() error {
	s.Scheduler = scheduler.NewScheduler()
	err := s.Scheduler.RegisterTask(scheduler.NewTask(
		"monitor workflow status",
		time.Second,
		10*time.Second, // nolint: mnd
		s.monitorWorkflowStatus,
	))
	if err != nil {
		return fmt.Errorf("failed to register monitor workflow status task: %w", err)
	}

	return nil
}

func (s *Storage) monitorWorkflowStatus(nCtx contextx.IContext) error {
	tenantIDs, err := tenant.ListEnabledTenantIDs(nCtx)
	if err != nil {
		return fmt.Errorf("failed to list enabled tenant IDs: %w", err)
	}
	sort.Strings(tenantIDs)
	for tenantID := range s.workflowMonitorCursors {
		if _, found := slices.BinarySearch(tenantIDs, tenantID); !found {
			delete(s.workflowMonitorCursors, tenantID)
		}
	}
	if len(tenantIDs) == 0 {
		return nil
	}

	for range workflowMonitorPagesPerRun {
		if err := nCtx.Err(); err != nil {
			return err
		}
		// Rotate before doing I/O so a slow tenant cannot monopolize subsequent runs.
		index := sort.SearchStrings(tenantIDs, s.workflowMonitorTenant)
		if index < len(tenantIDs) && tenantIDs[index] == s.workflowMonitorTenant {
			index++
		}
		tenantID := tenantIDs[index%len(tenantIDs)]
		s.workflowMonitorTenant = tenantID
		cursor := s.workflowMonitorCursors[tenantID]
		if cursor == nil {
			cursor = &workflowMonitorCursor{}
			s.workflowMonitorCursors[tenantID] = cursor
		}
		recent := cursor.nextRecent
		cursor.nextRecent = !recent
		tenantCtx := contextx.From(nCtx, contextx.WithTenantID(tenantID))
		if err := s.monitorWorkflowPage(tenantCtx, cursor, recent); err != nil {
			logger.G.Sys().Ctx(tenantCtx).WithErr(err).With("recent", recent).
				Error("failed to monitor deploy policy workflow page")
		}
	}

	return nil
}

func (s *Storage) monitorWorkflowPage(nCtx contextx.IContext, cursor *workflowMonitorCursor, recent bool) error {
	nCtx, cancel := contextx.WithTimeout(nCtx, workflowMonitorPageTimeout)
	defer cancel()

	workflows, err := s.scanWorkflowMonitorPage(nCtx, cursor, recent)
	if err != nil {
		return fmt.Errorf("failed to query deploy policy workflow page: %w", err)
	}
	if len(workflows) == 0 {
		cursor.advance(nil, recent)

		return nil
	}
	operations, err := s.listWorkflowPageOperations(nCtx, workflows)
	if err != nil {
		if err := nCtx.Err(); err != nil {
			return err
		}
		// Keep the recent window and position on failure; these records may otherwise age out before retry.
		if !recent {
			cursor.advance(workflows[len(workflows)-1], false)
		}

		return err
	}
	for _, workflow := range workflows {
		if err := nCtx.Err(); err != nil {
			return err
		}
		// Running records retry next sweep; recent records retain their position until the write succeeds.
		if !recent {
			cursor.advance(workflow, false)
		}
		if _, err := s.refreshWorkflowResult(nCtx, workflow, operations[workflow.OperationID]); err != nil {
			if recent {
				return fmt.Errorf("failed to update recent workflow %s result: %w", workflow.WorkflowID, err)
			}
			logger.G.Sys().Ctx(nCtx).WithErr(err).
				With("workflow-id", workflow.WorkflowID, "operation-id", workflow.OperationID).
				Error("failed to update deploy policy workflow result")

			continue
		}
		if recent {
			cursor.advance(workflow, true)
		}
	}

	return nil
}

func (s *Storage) scanWorkflowMonitorPage(nCtx contextx.IContext, cursor *workflowMonitorCursor,
	recent bool) ([]*types.DeployPolicyWorkflow, error) {

	if recent {
		if cursor.recentRange.EndTime.IsZero() {
			cursor.recentRange = types.RecentTimeRange(recentMonitoredTime)
		}
		// Include recent running records too, reserving capacity for new tasks while older records rotate.
		return s.daoDeployPolicyWorkflow.ScanRecentWithLimit(nCtx, cursor.recent,
			workflowMonitorPageSize, cursor.recentRange)
	}
	if cursor.runningBefore.IsZero() {
		cursor.runningBefore = time.Now()
	}
	// Freeze the creation boundary so new arrivals cannot indefinitely postpone revisiting old records.
	return s.daoDeployPolicyWorkflow.ScanWithLimit(nCtx, cursor.runningID,
		workflowMonitorPageSize, deploypolicyworkflow.WithRunningOrMissingStatus(),
		deploypolicyworkflow.WithOperateTimeRange(types.BeforeTimeRange(cursor.runningBefore)))
}

func (cursor *workflowMonitorCursor) advance(workflow *types.DeployPolicyWorkflow, recent bool) {
	if recent {
		cursor.recent = workflow
		if workflow == nil {
			cursor.recentRange = types.TimeRange{}
		}

		return
	}
	cursor.runningID = ""
	if workflow != nil {
		cursor.runningID = workflow.WorkflowID

		return
	}
	cursor.runningBefore = time.Time{}
}

func (s *Storage) listWorkflowPageOperations(nCtx contextx.IContext, workflows []*types.DeployPolicyWorkflow) (
	map[string]*operation.Operation, error) {

	seen := make(map[string]struct{}, len(workflows))
	operationIDs := make([]string, 0, len(workflows))
	for _, workflow := range workflows {
		if _, ok := seen[workflow.OperationID]; ok {
			continue
		}
		seen[workflow.OperationID] = struct{}{}
		operationIDs = append(operationIDs, workflow.OperationID)
	}
	opers, err := s.daoOperation.ListWithLatestInstBriefData(nCtx, operationIDs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query deploy policy workflow operations: %w", err)
	}
	operations := make(map[string]*operation.Operation, len(opers))
	for _, oper := range opers {
		operations[oper.OperationID] = oper
	}

	return operations, nil
}

func (s *Storage) refreshWorkflowResult(nCtx contextx.IContext, workflow *types.DeployPolicyWorkflow,
	oper *operation.Operation) (bool, error) {

	status := types.DeployPolicyWorkflowStatusRunning
	var finishTime time.Time // Running workflows have no finish time.
	if oper == nil {
		// An empty status identifies a legacy record, not a terminal workflow.
		if workflow.Status != "" && workflow.Status != types.DeployPolicyWorkflowStatusRunning {
			return true, nil
		}
		if workflow.OperateTime.IsZero() || time.Since(workflow.OperateTime) >= missingOperationGraceTime {
			status = types.DeployPolicyWorkflowStatusFailed
			finishTime = time.Now()
			logger.G.Sys().Ctx(nCtx).With("workflow-id", workflow.WorkflowID, "operation-id", workflow.OperationID).
				Warn("deploy policy workflow has no operation after grace time, fallback status to failed")
		}
	} else {
		status, finishTime = calWorkflowStatusAndTime(oper)
		if status == types.DeployPolicyWorkflowStatusRunning {
			// An unfinished operation must not overwrite launch-failure cleanup, even from an older snapshot.
			return workflow.Status != "" && workflow.Status != types.DeployPolicyWorkflowStatusRunning, nil
		}
	}
	if workflow.Status == status && workflow.FinishTime.Equal(finishTime) {
		return status != types.DeployPolicyWorkflowStatusRunning, nil
	}
	if err := s.updateDeployPolicyWorkflowResult(nCtx, workflow, status, finishTime); err != nil {
		return false, fmt.Errorf("failed to update deploy policy workflow result: %w", err)
	}

	return status != types.DeployPolicyWorkflowStatusRunning, nil
}

func calWorkflowStatusAndTime(oper *operation.Operation) (types.DeployPolicyWorkflowStatus, time.Time) {
	if oper.LatestInstBriefData == nil || oper.LatestInstBriefData.Lifecycle == nil ||
		!operation.CheckStateFinished(oper.LatestInstBriefData.Lifecycle.State) {

		return types.DeployPolicyWorkflowStatusRunning, time.Time{}
	}
	lifecycle := oper.LatestInstBriefData.Lifecycle
	finishTime := lifecycle.EndedAt
	if finishTime.IsZero() {
		finishTime = time.Now()
		logger.G.Sys().With("operation-id", oper.OperationID).
			Warn("operation instance has zero end time, using current time as fallback")
	}
	switch lifecycle.State {
	case operation.StateSuccess:
		return types.DeployPolicyWorkflowStatusSuccess, finishTime
	case operation.StateFailed, operation.StateTimeout:
		return types.DeployPolicyWorkflowStatusFailed, finishTime
	default:
		return types.DeployPolicyWorkflowStatusPartialFailed, finishTime
	}
}

func (s *Storage) updateDeployPolicyWorkflowResult(nCtx contextx.IContext, workflow *types.DeployPolicyWorkflow,
	status types.DeployPolicyWorkflowStatus, finishTime time.Time) error {

	updateCtx, cancel := contextx.WithTimeout(contextx.From(nCtx, contextx.WithTenantID(workflow.TenantID)),
		30*time.Second) // nolint: mnd
	defer cancel()

	return s.updateDeployPolicyWorkflowStatus(updateCtx, workflow.WorkflowID, status, finishTime)
}
