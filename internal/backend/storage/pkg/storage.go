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
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/basestorage"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/batchexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	packagedeployment "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/package-deployment"
	packageexport "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/package-export"
	packageworkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/package-workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/scheduler"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	// StorageName defines the storage name.
	StorageName = "pkg"

	packageWorkflowRecentMonitoredTime       = 5 * time.Minute
	packageWorkflowMissingOperationGraceTime = 1 * time.Minute
	packageWorkflowMonitorPageSize           = 100
	packageWorkflowMonitorPagesPerRun        = 4
	// Limit the number of trigger IDs in each monitor operation query condition.
	packageWorkflowOperationBatchSize = 100

	metricOperationCreatePackageWorkflow       = "create_package_workflow"
	metricOperationGetPackageWorkflow          = "get_package_workflow"
	metricOperationGetPackageExportWorkflow    = "get_package_export_workflow"
	metricOperationUpdatePackageWorkflowStatus = "update_package_workflow_status"

	metricOperationCreatePackageDeployment  = "create_pkg_deployment"
	metricOperationListPackageDeployment    = "list_pkg_deployment"
	metricOperationGetPackageDeploymentInfo = "get_pkg_deployment_info"
	metricOperationUpdatePackageDeployment  = "update_pkg_deployment_info"

	metricOperationListPackageExport   = "list_package_export"
	metricOperationCreatePackageExport = "create_package_export"
	metricOperationGetPackageExport    = "get_package_export"
	metricOperationUpdatePackageExport = "update_package_export"
	metricOperationDeletePackageExport = "delete_package_export"
)

// packageWorkflowMonitorCursor keeps a fixed scan boundary until that sweep completes.
type packageWorkflowMonitorCursor struct {
	runningID     string
	runningBefore time.Time
	recentID      string
	recentRange   types.TimeRange
	nextRecent    bool
}

// NewStorage creates a new package storage.
func NewStorage(client *mongo.Client, database string) (IStorage, error) {
	if client == nil {
		return nil, errors.New("mongo client is nil")
	}

	s := &Storage{
		Storage: basestorage.Storage{
			Name:      StorageName,
			Database:  client.Database(database),
			Scheduler: scheduler.NewScheduler(),
		},
	}
	if err := basestorage.InitStorage(&s.Storage,
		basestorage.WithStartFunc(s.initDao),
		basestorage.WithCheckFunc(s.check)); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to new storage")

		return nil, err
	}

	return s, nil
}

// Storage implements IStorage.
type Storage struct {
	basestorage.Storage

	daoPackageWorkflow   packageworkflow.IHandler
	daoPackageDeployment packagedeployment.IHandler
	daoPackageExport     packageexport.IHandler
	daoOperation         daoOperation.IHandler

	packageWorkflowMonitorCursors map[string]*packageWorkflowMonitorCursor
	packageWorkflowMonitorTenant  string
}

func (s *Storage) initDao() error {
	s.daoPackageWorkflow = packageworkflow.New(s.Database)
	s.daoPackageDeployment = packagedeployment.New(s.Database)
	s.daoPackageExport = packageexport.New(s.Database)
	s.daoOperation = daoOperation.New(s.Database)
	s.packageWorkflowMonitorCursors = make(map[string]*packageWorkflowMonitorCursor)

	if err := s.registerPackageWorkflowScheduler(); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to register package workflow scheduler")

		return fmt.Errorf("failed to register package workflow scheduler: %w", err)
	}

	return nil
}

func (s *Storage) registerPackageWorkflowScheduler() error {
	if s.Scheduler == nil {
		return errors.New("scheduler is not initialized")
	}

	if err := s.Scheduler.RegisterTask(scheduler.NewTask(
		"monitor_package_workflow_status",
		1*time.Second,  // nolint:mnd
		10*time.Second, // nolint:mnd
		s.monitorPackageWorkflowStatus,
	)); err != nil {
		return fmt.Errorf("register monitor package workflow status task failed: %w", err)
	}

	return nil
}

func (s *Storage) monitorPackageWorkflowStatus(nCtx contextx.IContext) error {
	tenantIDs, err := tenant.ListEnabledTenantIDs(nCtx)
	if err != nil {
		return fmt.Errorf("failed to list enabled tenant IDs: %w", err)
	}
	if s.packageWorkflowMonitorCursors == nil {
		s.packageWorkflowMonitorCursors = make(map[string]*packageWorkflowMonitorCursor)
	}
	sort.Strings(tenantIDs)
	for tenantID := range s.packageWorkflowMonitorCursors {
		if _, found := slices.BinarySearch(tenantIDs, tenantID); !found {
			delete(s.packageWorkflowMonitorCursors, tenantID)
		}
	}
	if len(tenantIDs) == 0 {
		return nil
	}

	for range packageWorkflowMonitorPagesPerRun {
		if err := nCtx.Err(); err != nil {
			return err
		}
		index := sort.SearchStrings(tenantIDs, s.packageWorkflowMonitorTenant)
		if index < len(tenantIDs) && tenantIDs[index] == s.packageWorkflowMonitorTenant {
			index++
		}
		tenantID := tenantIDs[index%len(tenantIDs)]
		s.packageWorkflowMonitorTenant = tenantID
		cursor := s.packageWorkflowMonitorCursors[tenantID]
		if cursor == nil {
			cursor = &packageWorkflowMonitorCursor{}
			s.packageWorkflowMonitorCursors[tenantID] = cursor
		}
		recent := cursor.nextRecent
		cursor.nextRecent = !recent
		tenantCtx := contextx.From(nCtx, contextx.WithTenantID(tenantID))
		if err := s.monitorPackageWorkflowPage(tenantCtx, cursor, recent); err != nil {
			logger.G.Sys().Ctx(tenantCtx).WithErr(err).With("recent", recent).
				Error("failed to monitor package workflow page")
		}
	}

	return nCtx.Err()
}

func (s *Storage) monitorPackageWorkflowPage(nCtx contextx.IContext, cursor *packageWorkflowMonitorCursor, recent bool) error {
	workflows, err := s.scanPackageWorkflowMonitorPage(nCtx, cursor, recent)
	if err != nil {
		return fmt.Errorf("failed to query package workflow page: %w", err)
	}
	if len(workflows) == 0 {
		cursor.complete(recent, time.Now())

		return nil
	}
	operations, err := s.listPackageWorkflowPageOperations(nCtx, workflows)
	if err != nil {
		if !recent {
			cursor.advance(workflows[len(workflows)-1].WorkflowID, false)
		}

		return err
	}
	for _, workflow := range workflows {
		if err := nCtx.Err(); err != nil {
			return err
		}
		if !recent {
			cursor.advance(workflow.WorkflowID, false)
		}
		if err := s.refreshPackageWorkflowResult(nCtx, workflow, operations[workflow.TriggerID]); err != nil {
			if recent {
				return fmt.Errorf("failed to update recent package workflow %s result: %w", workflow.WorkflowID, err)
			}
			logger.G.Sys().Ctx(nCtx).WithErr(err).
				With("workflow-id", workflow.WorkflowID, "trigger-id", workflow.TriggerID).
				Error("failed to update package workflow result")

			continue
		}
		if recent {
			cursor.advance(workflow.WorkflowID, true)
		}
	}

	return nil
}

func (s *Storage) scanPackageWorkflowMonitorPage(
	nCtx contextx.IContext, cursor *packageWorkflowMonitorCursor, recent bool,
) (
	[]*types.PackageWorkflow, error,
) {

	if recent {
		if cursor.recentRange.EndTime.IsZero() {
			cursor.recentRange = types.RecentTimeRange(packageWorkflowRecentMonitoredTime)
		}

		return s.daoPackageWorkflow.ScanWithLimit(nCtx, cursor.recentID, packageWorkflowMonitorPageSize,
			packageworkflow.WithOperateOrUpdateTimeRange(cursor.recentRange))
	}
	if cursor.runningBefore.IsZero() {
		cursor.runningBefore = time.Now()
	}

	return s.daoPackageWorkflow.ScanWithLimit(nCtx, cursor.runningID, packageWorkflowMonitorPageSize,
		packageworkflow.WithStatus(types.PackageWorkflowStatusRunning),
		packageworkflow.WithOperateTimeAtOrBefore(cursor.runningBefore))
}

func (cursor *packageWorkflowMonitorCursor) advance(workflowID string, recent bool) {
	if recent {
		cursor.recentID = workflowID

		return
	}
	cursor.runningID = workflowID
}

func (cursor *packageWorkflowMonitorCursor) complete(recent bool, now time.Time) {
	if !recent {
		cursor.runningID = ""
		cursor.runningBefore = time.Time{}

		return
	}
	start := now.Add(-packageWorkflowRecentMonitoredTime)
	if cursor.recentRange.EndTime.Before(start) {
		start = cursor.recentRange.EndTime
	}
	cursor.recentID = ""
	cursor.recentRange = types.TimeRange{StartTime: start, EndTime: now}
}

func (s *Storage) listPackageWorkflowPageOperations(nCtx contextx.IContext, workflows []*types.PackageWorkflow) (
	map[string][]*operation.Operation, error,
) {

	triggerIDs := make([]string, 0, len(workflows))
	seen := make(map[string]struct{}, len(workflows))
	for _, workflow := range workflows {
		if workflow.TriggerID == "" {
			continue
		}
		if _, found := seen[workflow.TriggerID]; found {
			continue
		}
		seen[workflow.TriggerID] = struct{}{}
		triggerIDs = append(triggerIDs, workflow.TriggerID)
	}
	if len(triggerIDs) == 0 {
		return map[string][]*operation.Operation{}, nil
	}
	result, err := batchexecutor.Collect(nCtx, triggerIDs,
		func(nCtx contextx.IContext, batch []string) ([]*operation.Operation, error) {
			return s.daoOperation.ListWithLatestInstBriefDataByTriggerID(nCtx, batch...)
		}, batchexecutor.WithBatchSize(packageWorkflowOperationBatchSize))
	if err != nil {
		return nil, fmt.Errorf("failed to query package workflow operations: %w", err)
	}
	operations := make(map[string][]*operation.Operation, len(triggerIDs))
	for _, oper := range result.Items {
		operations[oper.TriggerID] = append(operations[oper.TriggerID], oper)
	}

	return operations, nil
}

func (s *Storage) refreshPackageWorkflowResult(nCtx contextx.IContext, workflow *types.PackageWorkflow,
	opers []*operation.Operation,
) error {

	if len(opers) == 0 {
		return s.refreshPackageWorkflowWithoutOperations(nCtx, workflow)
	}
	for _, oper := range opers {
		if oper.LatestInstBriefData == nil || oper.LatestInstBriefData.Lifecycle == nil ||
			!operation.CheckStateFinished(oper.LatestInstBriefData.Lifecycle.State) {

			return nil
		}
	}
	status, finishTime, zeroEndTime := calPackageWorkflowStatusAndTime(opers)
	if zeroEndTime && workflow.Status == status && !workflow.FinishTime.IsZero() {
		finishTime = workflow.FinishTime
	} else if zeroEndTime {
		finishTime = time.Now()
		logger.G.Sys().Ctx(nCtx).With("trigger-id", workflow.TriggerID).
			Warn("all operation instances have zero end time, using current time as fallback")
	}
	if workflow.Status == status && workflow.FinishTime.Equal(finishTime) {
		return nil
	}

	return s.updatePackageWorkflowResult(nCtx, workflow, status, finishTime)
}

func (s *Storage) refreshPackageWorkflowWithoutOperations(
	nCtx contextx.IContext, workflow *types.PackageWorkflow,
) error {

	if workflow.Status != types.PackageWorkflowStatusRunning {
		return nil
	}
	if !workflow.OperateTime.IsZero() && time.Since(workflow.OperateTime) < packageWorkflowMissingOperationGraceTime {
		return nil
	}
	logger.G.Sys().Ctx(nCtx).With("workflow-id", workflow.WorkflowID, "trigger-id", workflow.TriggerID).
		Warn("package workflow has no operation after grace time, fallback status to failed")

	return s.updatePackageWorkflowResult(nCtx, workflow, types.PackageWorkflowStatusFailed, time.Now())
}

func (s *Storage) updatePackageWorkflowResult(nCtx contextx.IContext, workflow *types.PackageWorkflow,
	status types.PackageWorkflowStatus, finishTime time.Time,
) error {

	tenantID := workflow.TenantID
	if tenantID == "" {
		tenantID = nCtx.TenantID()
	}
	updateCtx, cancel := contextx.WithTimeout(contextx.From(nCtx, contextx.WithTenantID(tenantID)), 30*time.Second) // nolint:mnd
	defer cancel()

	return s.updatePackageWorkflowStatus(updateCtx, workflow.WorkflowID, status, finishTime)
}

func calPackageWorkflowStatusAndTime(opers []*operation.Operation) (types.PackageWorkflowStatus, time.Time, bool) {
	successCount := 0
	failedCount := 0
	var latestEndTime time.Time
	for _, oper := range opers {
		if oper.LatestInstBriefData == nil || oper.LatestInstBriefData.Lifecycle == nil {
			continue
		}
		lifecycle := oper.LatestInstBriefData.Lifecycle
		if lifecycle.EndedAt.After(latestEndTime) {
			latestEndTime = lifecycle.EndedAt
		}
		switch lifecycle.State {
		case operation.StateSuccess:
			successCount++
		case operation.StateFailed, operation.StateTimeout:
			failedCount++
		case operation.StateInit, operation.StateLaunched, operation.StateRunning, operation.StateTerminated:
		}
	}
	zeroEndTime := latestEndTime.IsZero()
	if zeroEndTime {
		latestEndTime = time.Now()
	}
	total := len(opers)
	switch {
	case successCount == total:
		return types.PackageWorkflowStatusSuccess, latestEndTime, zeroEndTime
	case failedCount == total:
		return types.PackageWorkflowStatusFailed, latestEndTime, zeroEndTime
	default:
		return types.PackageWorkflowStatusPartialFailed, latestEndTime, zeroEndTime
	}
}

func (s *Storage) check() error {
	if s.daoPackageWorkflow == nil {
		return errors.New("dao package workflow is nil")
	}

	if s.daoPackageDeployment == nil {
		return errors.New("dao package deployment is nil")
	}

	if s.daoPackageExport == nil {
		return errors.New("dao package export is nil")
	}

	if s.daoOperation == nil {
		return errors.New("dao operation is nil")
	}

	return nil
}

// CreatePackageWorkflow creates a package workflow record.
func (s *Storage) CreatePackageWorkflow(nCtx contextx.IContext, workflow *types.PackageWorkflow) error {
	workflowID := ""
	if workflow != nil {
		workflowID = workflow.WorkflowID
	}

	return s.WrapFn(nCtx, metricOperationCreatePackageWorkflow, func(nCtx contextx.IContext) error {
		if err := s.createPackageWorkflow(nCtx, workflow); err != nil {
			logger.G.Sys().WithErr(err).With("workflow-id", workflowID).Error("failed to create package workflow")

			return fmt.Errorf("failed to create package workflow, workflow-id(%s): %w", workflowID, err)
		}

		return nil
	})
}

// GetPackageWorkflow gets a package workflow by workflow ID.
func (s *Storage) GetPackageWorkflow(nCtx contextx.IContext, workflowID string) (*types.PackageWorkflow, error) {
	var workflow *types.PackageWorkflow
	err := s.WrapFn(nCtx, metricOperationGetPackageWorkflow, func(nCtx contextx.IContext) error {
		var err error
		workflow, err = s.getPackageWorkflow(nCtx, workflowID)
		if err != nil {
			logger.G.Sys().WithErr(err).With("workflow-id", workflowID).Error("failed to get package workflow")

			return fmt.Errorf("failed to get package workflow, workflow-id(%s): %w", workflowID, err)
		}

		return nil
	})

	return workflow, err
}

// UpdatePackageWorkflowStatus updates the status and finish time of a package workflow.
func (s *Storage) UpdatePackageWorkflowStatus(nCtx contextx.IContext, workflowID string, status types.PackageWorkflowStatus) error {
	return s.WrapFn(nCtx, metricOperationUpdatePackageWorkflowStatus, func(ctx contextx.IContext) error {
		var finishTime time.Time // Running workflows have no finish time.
		if status != types.PackageWorkflowStatusRunning {
			finishTime = time.Now()
		}

		return s.updatePackageWorkflowStatus(ctx, workflowID, status, finishTime)
	})
}

// GetPackageExportWorkflowByTriggerID gets the unique export workflow by trigger ID.
func (s *Storage) GetPackageExportWorkflowByTriggerID(nCtx contextx.IContext, triggerID string) (*types.PackageWorkflow, error) {
	var workflow *types.PackageWorkflow
	err := s.WrapFn(nCtx, metricOperationGetPackageExportWorkflow, func(nCtx contextx.IContext) error {
		var err error
		workflow, err = s.getPackageExportWorkflowByTriggerID(nCtx, triggerID)
		if err != nil {
			logger.G.Sys().WithErr(err).With("trigger-id", triggerID).
				Error("failed to get package export workflow")

			return fmt.Errorf("failed to get package export workflow, trigger-id(%s): %w", triggerID, err)
		}

		return nil
	})

	return workflow, err
}

// CreatePackageDeployment creates a package deployment record.
func (s *Storage) CreatePackageDeployment(nCtx contextx.IContext, deployment *types.PackageDeployment) error {
	if deployment == nil {
		return errors.New("package deployment is nil")
	}

	return s.WrapFn(nCtx, metricOperationCreatePackageDeployment, func(nCtx contextx.IContext) error {
		if err := s.createPackageDeployment(nCtx, deployment); err != nil {
			logger.G.Sys().WithErr(err).With("token", deployment.Token).Error("failed to create package deployment")

			return err
		}

		return nil
	})
}

// ListPackageDeployment lists package deployment records.
func (s *Storage) ListPackageDeployment(nCtx contextx.IContext, page types.Page, conditions ...*types.PackageDeploymentCondition) (
	[]*types.PackageDeployment, int64, error) {

	var deployments []*types.PackageDeployment
	var count int64
	err := s.WrapFn(nCtx, metricOperationListPackageDeployment, func(nCtx contextx.IContext) error {
		var err error
		deployments, count, err = s.listPackageDeployment(nCtx, page, conditions...)
		if err != nil {
			logger.G.Sys().WithErr(err).Error("failed to list package deployments")

			return err
		}

		return nil
	})

	return deployments, count, err
}

// GetPackageDeploymentInfo gets package deployment info by token.
func (s *Storage) GetPackageDeploymentInfo(nCtx contextx.IContext, token string) (*types.PackageDeploymentInfo, error) {
	var info *types.PackageDeploymentInfo
	err := s.WrapFn(nCtx, metricOperationGetPackageDeploymentInfo, func(nCtx contextx.IContext) error {
		var err error
		info, err = s.getPackageDeploymentInfo(nCtx, token)
		if err != nil {
			logger.G.Sys().WithErr(err).With("token", token).Error("failed to get package deployment info")

			return err
		}

		return nil
	})

	return info, err
}

// UpdatePackageDeploymentInfo updates package deployment info by token.
func (s *Storage) UpdatePackageDeploymentInfo(nCtx contextx.IContext, token string, info *types.PackageDeploymentInfo) error {
	return s.WrapFn(nCtx, metricOperationUpdatePackageDeployment, func(nCtx contextx.IContext) error {
		if err := s.updatePackageDeploymentInfo(nCtx, token, info); err != nil {
			logger.G.Sys().WithErr(err).With("token", token).Error("failed to update package deployment info")

			return err
		}

		return nil
	})
}

// ListPackageExport lists package export records.
func (s *Storage) ListPackageExport(nCtx contextx.IContext, page types.Page, conditions ...*types.PackageExportCondition) (
	[]*types.PackageExport, int64, error) {

	var exports []*types.PackageExport
	var count int64
	err := s.WrapFn(nCtx, metricOperationListPackageExport, func(nCtx contextx.IContext) error {
		var err error
		exports, count, err = s.listPackageExport(nCtx, page, conditions...)

		return err
	})

	return exports, count, err
}

// CreatePackageExport creates a package export record.
func (s *Storage) CreatePackageExport(nCtx contextx.IContext, exportData *types.PackageExport) error {
	return s.WrapFn(nCtx, metricOperationCreatePackageExport, func(nCtx contextx.IContext) error {
		return s.createPackageExport(nCtx, exportData)
	})
}

// GetPackageExport gets a package export by export ID.
func (s *Storage) GetPackageExport(nCtx contextx.IContext, exportID string) (*types.PackageExport, error) {
	var exportData *types.PackageExport
	err := s.WrapFn(nCtx, metricOperationGetPackageExport, func(nCtx contextx.IContext) error {
		var err error
		exportData, err = s.getPackageExport(nCtx, exportID)

		return err
	})

	return exportData, err
}

// UpdatePackageExport updates a specified field of a package export record.
func (s *Storage) UpdatePackageExport(nCtx contextx.IContext, fields types.PackageExportFields, exportData ...*types.PackageExport) error {
	return s.WrapFn(nCtx, metricOperationUpdatePackageExport, func(nCtx contextx.IContext) error {
		return s.updatePackageExport(nCtx, fields, exportData...)
	})
}

// DeletePackageExport deletes a package export by export ID.
func (s *Storage) DeletePackageExport(nCtx contextx.IContext, exportID string) error {
	return s.WrapFn(nCtx, metricOperationDeletePackageExport, func(nCtx contextx.IContext) error {
		return s.deletePackageExport(nCtx, exportID)
	})
}
