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

// Package plugin provide plugin storage.
// nolint: nonamedreturns, revive
package plugin

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/basestorage"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/batchexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/host"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/plugin"
	plugindeployment "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/plugin-deployment"
	pluginworkflow "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/plugin-workflow"
	daoProcess "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/process"
	daoProcessConfig "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/process-config"
	daoProcessV2 "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/process-v2"
	daoProcessV2Config "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/process-v2-config"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/gopool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/scheduler"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	// StorageName the name of storage.
	StorageName = "plugin"

	schedulerTaskObtainMonitoredWorkflows = "obtain_monitored_plugin_workflows"
	schedulerTaskMonitorWorkflowStatus    = "monitor_plugin_workflow_status"
	recentMonitoredTime                   = 5 * time.Minute
	missingOperationGraceTime             = 1 * time.Minute
	// Limit the number of trigger IDs in each monitor operation query condition.
	workflowOperationBatchSize = 100

	metricOperationGetPluginDeploymentInfo                           = "get_plugin_deployment_info"
	metricOperationCreatePluginDeployment                            = "create_plugin_deployment"
	metricOperationListPluginDeployment                              = "list_plugin_deployment"
	metricOperationUpdatePluginDeploymentInfo                        = "update_plugin_deployment_info"
	metricOperationGetPluginDeploymentPluginConf                     = "get_plugin_deployment_plugin_conf"
	metricOperationUpdatePluginDeploymentPluginConf                  = "update_plugin_deployment_plugin_conf"
	metricOperationGetPluginDeploymentPluginConfConfigFilesDetail    = "get_plugin_deployment_plugin_conf_config_files_detail"
	metricOperationUpsertPluginDeploymentPluginConfConfigFilesDetail = "upsert_plugin_deployment_plugin_conf_config_files_detail"

	metricOperationGetPluginWorkflow          = "get_plugin_workflow"
	metricOperationGetPluginWorkflowStatus    = "get_plugin_workflow_status"
	metricOperationCreatePluginWorkflow       = "create_plugin_workflow"
	metricOperationUpdatePluginWorkflowStatus = "update_plugin_workflow_status"
	metricOperationCountPluginWorkflow        = "count_plugin_workflow"
	metricOperationListPluginWorkflow         = "list_plugin_workflow"
	metricOperationDistinctPluginWorkflow     = "distinct_plugin_workflow"

	metricOperationGetPlugin                         = "get_plugin"
	metricOperationCountPlugins                      = "count_plugins"
	metricOperationDistinctPlugin                    = "distinct_plugin"
	metricOperationListPlugins                       = "list_plugins"
	metricOperationExistPluginByPluginName           = "exist_plugin_by_plugin_name"
	metricOperationExistDefaultPluginByPluginPkgName = "exist_default_plugin_by_plugin_pkg_name"
	metricOperationSetPluginMemo                     = "set_plugin_memo"
	metricOperationCreatePlugin                      = "create_plugin"
	metricOperationEnsureDefaultPlugin               = "ensure_default_plugin"
	metricOperationUpsertManyPlugins                 = "upsert_many_plugins"
	metricOperationGetPluginVisibleBizIDs            = "get_plugin_visible_biz_ids"
	metricOperationListVisiblePluginByBizIDs         = "list_visible_plugin_by_biz_ids"

	metricOperationCountProcess                       = "count_process"
	metricOperationListProcess                        = "list_process"
	metricOperationScanProcesses                      = "scan_processes"
	metricOperationCreateProcess                      = "create_process"
	metricOperationUpdateProcess                      = "update_process"
	metricOperationUpdateProcessInfo                  = "update_process_info"
	metricOperationUpdateManyProcessInfo              = "update_many_process_info"
	metricOperationMarkExpiredProcessesUnknown        = "mark_expired_processes_unknown"
	metricOperationMarkExpiredRunningProcessesUnknown = "mark_expired_running_processes_unknown"
	metricOperationUpdateProcessBizID                 = "update_process_biz_id"
	metricOperationDeleteProcess                      = "delete_process"
	metricOperationExistProcess                       = "exist_process"
	metricOperationGetProcess                         = "get_process"
	metricOperationGetProcessDistributionByHostID     = "get_process_distribution_by_host_id"
	metricOperationGetProcessDistributionByPluginName = "get_process_distribution_by_plugin_name"
	metricOperationDistinctProcess                    = "distinct_process"

	metricOperationGetProcessConfig                       = "get_process_config"
	metricOperationCreateProcessConfig                    = "create_process_config"
	metricOperationUpsertManyProcessConfigs               = "upsert_many_process_configs"
	metricOperationDeleteProcessConfigsByProcessUniqueKey = "delete_process_configs_by_process_unique_key"
	metricOperationDeleteProcessConfigs                   = "delete_process_configs"
	metricOperationListProcessConfig                      = "list_process_config"
	metricOperationCountProcessConfig                     = "count_process_config"

	metricOperationCreateProcessV2                      = "create_process_v2"
	metricOperationExistProcessV2                       = "exist_process_v2"
	metricOperationUpdateProcessV2                      = "update_process_v2"
	metricOperationUpdateProcessInfoV2                  = "update_process_info_v2"
	metricOperationGetProcessV2                         = "get_process_v2"
	metricOperationListProcessV2                        = "list_process_v2"
	metricOperationCountProcessV2                       = "count_process_v2"
	metricOperationUpdateManyProcessInfoV2              = "update_many_process_info_v2"
	metricOperationDeleteProcessV2                      = "delete_process_v2"
	metricOperationMarkExpiredRunningProcessesV2Unknown = "mark_expired_running_processes_v2_unknown"

	metricOperationUpsertManyProcessConfigsV2               = "upsert_many_process_configs_v2"
	metricOperationGetProcessConfigV2                       = "get_process_config_v2"
	metricOperationListProcessConfigsV2                     = "list_process_configs_v2"
	metricOperationCountProcessConfigsV2                    = "count_process_configs_v2"
	metricOperationDeleteProcessConfigsByProcessUniqueKeyV2 = "delete_process_configs_by_process_unique_key_v2"
	metricOperationDeleteProcessConfigsV2                   = "delete_process_configs_v2"
)

// NewStorage ...
func NewStorage(client *mongo.Client, database string) (*Storage, error) {
	if client == nil {
		return nil, errors.New("mongo client is nil")
	}

	s := &Storage{
		Storage: basestorage.Storage{
			Name:     StorageName,
			Database: client.Database(database),
		},
		monitoredWorkflows:      make(map[string]*types.PluginWorkflow),
		monitoredWorkflowsMutex: sync.RWMutex{},
	}
	err := basestorage.InitStorage(&s.Storage,
		basestorage.WithStartFunc(s.initDao),
		basestorage.WithCheckFunc(s.check))
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to new storage")

		return nil, err
	}

	err = s.registerScheduler()
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to register scheduler")

		return nil, fmt.Errorf("register scheduler failed: %w", err)
	}

	return s, nil
}

var _ IStorage = &Storage{}

// Storage this is a storage to operate plugin deployment table.
type Storage struct {
	basestorage.Storage

	// dao
	daoPluginDeployment plugindeployment.IHandler
	daoPluginWorkflow   pluginworkflow.IHandler
	daoPlugin           plugin.IHandler
	daoProcess          daoProcess.IHandler
	daoProcessConfig    daoProcessConfig.IHandler
	daoProcessV2        daoProcessV2.IHandler
	daoProcessV2Config  daoProcessV2Config.IHandler
	daoOperation        daoOperation.IHandler
	daoHost             host.IHandler

	monitoredWorkflows      map[string]*types.PluginWorkflow
	monitoredWorkflowsMutex sync.RWMutex
}

func (s *Storage) initDao() error {
	s.daoPluginDeployment = plugindeployment.New(s.Database)
	s.daoPluginWorkflow = pluginworkflow.New(s.Database)
	s.daoPlugin = plugin.New(s.Database)
	s.daoProcess = daoProcess.New(s.Database)
	s.daoProcessConfig = daoProcessConfig.New(s.Database)
	s.daoProcessV2 = daoProcessV2.New(s.Database)
	s.daoProcessV2Config = daoProcessV2Config.New(s.Database)
	s.daoOperation = daoOperation.New(s.Database)
	s.daoHost = host.New(s.Database)

	return nil
}

func (s *Storage) registerScheduler() error {
	s.Scheduler = scheduler.NewScheduler()
	err := s.Scheduler.RegisterTask(scheduler.NewTask(
		schedulerTaskObtainMonitoredWorkflows,
		5*time.Second,  // nolint: mnd
		20*time.Second, // nolint: mnd
		s.obtainMonitoredWorkflows,
	))
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to register obtain monitored plugin workflows task")

		return fmt.Errorf("register obtain monitored plugin workflows task failed: %w", err)
	}

	err = s.Scheduler.RegisterTask(scheduler.NewTask(
		schedulerTaskMonitorWorkflowStatus,
		1*time.Second,  // nolint: mnd
		10*time.Second, // nolint: mnd
		s.monitorWorkflowStatus,
	))
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to register monitor plugin workflow status task")

		return fmt.Errorf("register monitor plugin workflow status task failed: %w", err)
	}

	return nil
}

// obtainMonitoredWorkflows Obtain a list of workflows that need to be listened to.
func (s *Storage) obtainMonitoredWorkflows(nCtx contextx.IContext) error {
	tenantIDs, err := tenant.ListEnabledTenantIDs(nCtx)
	if err != nil {
		return fmt.Errorf("failed to list enabled tenant IDs: %w", err)
	}

	type tenantResult struct {
		running        []*types.PluginWorkflow
		recentFinished []*types.PluginWorkflow
	}
	results := make([]tenantResult, len(tenantIDs))

	gp := gopool.NewPool()
	for i, tenantID := range tenantIDs {
		slot := &results[i]
		tenantCtx := contextx.From(nCtx, contextx.WithTenantID(tenantID))
		fn := func() error {
			runningWorkflows, _, err := s.daoPluginWorkflow.List(
				tenantCtx,
				types.UnlimitedPage(),
				pluginworkflow.WithStatus(types.PluginWorkflowStatusRunning))
			if err != nil {
				return fmt.Errorf("query running workflows failed: %w", err)
			}

			recentFinishedWorkflows, _, err := s.daoPluginWorkflow.List(
				tenantCtx,
				types.UnlimitedPage(),
				pluginworkflow.WithStatus(types.GetFinishedPluginWorkflowStatus()...),
				pluginworkflow.WithOperateTimeRange(types.RecentTimeRange(recentMonitoredTime)),
			)
			if err != nil {
				return fmt.Errorf("query recent finished plugin workflows failed: %w", err)
			}

			slot.running = runningWorkflows
			slot.recentFinished = recentFinishedWorkflows

			return nil
		}

		gp.Go(fn)
	}

	if err := gp.Wait(); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to obtain monitored workflows")
	}

	s.monitoredWorkflowsMutex.Lock()

	s.monitoredWorkflows = make(map[string]*types.PluginWorkflow)
	for i := range results {
		for _, workflow := range results[i].running {
			s.monitoredWorkflows[workflow.TriggerID] = workflow
		}
	}

	// recentFinished has higher priority and overwrites running entries
	for i := range results {
		for _, workflow := range results[i].recentFinished {
			s.monitoredWorkflows[workflow.TriggerID] = workflow
		}
	}

	s.monitoredWorkflowsMutex.Unlock()

	return nil
}

// nolint: gocognit
func (s *Storage) monitorWorkflowStatus(nCtx contextx.IContext) error {
	// Phase 1: RLock → deep copy snapshot → RUnlock
	s.monitoredWorkflowsMutex.RLock()
	if len(s.monitoredWorkflows) == 0 {
		s.monitoredWorkflowsMutex.RUnlock()
		return nil
	}
	snapshot := make(map[string]*types.PluginWorkflow, len(s.monitoredWorkflows))
	for k, v := range s.monitoredWorkflows {
		snapshot[k] = v
	}
	s.monitoredWorkflowsMutex.RUnlock()

	// Phase 2: work with snapshot, no lock held
	result, err := batchexecutor.Collect(nCtx, conv.MapKeyToSlice(snapshot),
		func(nCtx contextx.IContext, batch []string) ([]*operation.Operation, error) {
			opers, _, err := s.daoOperation.List(nCtx,
				types.UnlimitedPage(),
				daoOperation.WithTriggerID(batch...))

			return opers, err
		}, batchexecutor.WithBatchSize(workflowOperationBatchSize))
	if err != nil {
		return fmt.Errorf("query operations failed: %w", err)
	}

	unfinishedTriggerMap := make(map[string]struct{})
	triggerOpers := make(map[string][]*operation.Operation)
	for _, oper := range result.Items {
		triggerOpers[oper.TriggerID] = append(triggerOpers[oper.TriggerID], oper)
		if oper.LatestInstBriefData == nil || !operation.CheckStateFinished(oper.LatestInstBriefData.Lifecycle.State) {
			unfinishedTriggerMap[oper.TriggerID] = struct{}{}
		}
	}

	triggersToDelete := make([]string, 0)
	for triggerID, pluginWorkflow := range snapshot {
		opers, hasOperations := triggerOpers[triggerID]
		if !hasOperations || len(opers) == 0 {
			// If the workflow is already in a finished state, its operations may have been cleaned
			// up by a scheduled purge job. Do not overwrite a legitimate terminal status.
			if pluginWorkflow.Status != types.PluginWorkflowStatusRunning {
				triggersToDelete = append(triggersToDelete, triggerID)
				continue
			}

			if !pluginWorkflow.OperateTime.IsZero() && time.Since(pluginWorkflow.OperateTime) < missingOperationGraceTime {
				continue
			}

			if err := s.updatePluginWorkflowResult(nCtx, pluginWorkflow, types.PluginWorkflowStatusFailed, time.Now()); err != nil {
				logger.G.Sys().WithErr(err).
					With("trigger-id", triggerID, "workflow-id", pluginWorkflow.WorkflowID).
					Error("failed to fallback update plugin workflow status when operation is missing")

				continue
			}

			logger.G.Sys().With("trigger-id", triggerID, "workflow-id", pluginWorkflow.WorkflowID).
				Warn("plugin workflow has no operation after grace time, fallback status to failed")

			triggersToDelete = append(triggersToDelete, triggerID)

			continue
		}

		if _, unfinished := unfinishedTriggerMap[triggerID]; unfinished {
			continue
		}
		status, finishTime, zeroEndTime := calWorkflowStatusAndTime(opers)
		if zeroEndTime {
			logger.G.Sys().With("trigger-id", triggerID).
				Warn("all operation instances have zero end time, using current time as fallback")
		}

		if err := s.updatePluginWorkflowResult(nCtx, pluginWorkflow, status, finishTime); err != nil {
			logger.G.Sys().WithErr(err).
				With("trigger-id", triggerID, "workflow-id", pluginWorkflow.WorkflowID).
				Error("failed to update plugin workflow status and finish time")

			continue
		}

		triggersToDelete = append(triggersToDelete, triggerID)
	}

	// Phase 3: Lock → batch delete → Unlock (only if needed)
	if len(triggersToDelete) > 0 {
		s.monitoredWorkflowsMutex.Lock()
		for _, triggerID := range triggersToDelete {
			delete(s.monitoredWorkflows, triggerID)
		}
		s.monitoredWorkflowsMutex.Unlock()
	}

	return nil
}

func (s *Storage) updatePluginWorkflowResult(
	nCtx contextx.IContext, pluginWorkflow *types.PluginWorkflow, status types.PluginWorkflowStatus, finishTime time.Time) error {

	updateCtx, cancel := contextx.WithTimeout(
		contextx.From(nCtx, contextx.WithTenantID(pluginWorkflow.TenantID)),
		30*time.Second, // nolint: mnd
	)
	defer cancel()

	if err := s.daoPluginWorkflow.UpdateResult(updateCtx, pluginWorkflow.WorkflowID, status, finishTime); err != nil {
		return fmt.Errorf("failed to update plugin workflow result: %w", err)
	}

	return nil
}

func calWorkflowStatusAndTime(opers []*operation.Operation) (types.PluginWorkflowStatus, time.Time, bool) {
	successCount := 0
	failedCount := 0
	var latestEndTime time.Time

	for _, oper := range opers {
		if oper.LatestInstBriefData == nil || oper.LatestInstBriefData.Lifecycle == nil {
			continue
		}
		lc := oper.LatestInstBriefData.Lifecycle
		if lc.EndedAt.After(latestEndTime) {
			latestEndTime = lc.EndedAt
		}

		switch lc.State {
		case operation.StateSuccess:
			successCount++
		case operation.StateFailed, operation.StateTimeout:
			failedCount++
		default:
		}
	}

	zeroEndTime := latestEndTime.IsZero()
	if zeroEndTime {
		latestEndTime = time.Now()
	}

	total := len(opers)
	switch {
	case successCount == total:
		return types.PluginWorkflowStatusSuccess, latestEndTime, zeroEndTime
	case failedCount == total:
		return types.PluginWorkflowStatusFailed, latestEndTime, zeroEndTime
	default:
		return types.PluginWorkflowStatusPartialFailed, latestEndTime, zeroEndTime
	}
}

func (s *Storage) check() error {
	if s.daoPluginDeployment == nil {
		return errors.New("dao plugin deployment is nil")
	}

	if s.daoPluginWorkflow == nil {
		return errors.New("dao plugin workflow is nil")
	}

	if s.daoPlugin == nil {
		return errors.New("dao plugin is nil")
	}

	if s.daoProcess == nil {
		return errors.New("dao process is nil")
	}

	if s.daoProcessConfig == nil {
		return errors.New("dao process config is nil")
	}

	if s.daoProcessV2 == nil {
		return errors.New("dao process v2 is nil")
	}

	if s.daoProcessV2Config == nil {
		return errors.New("dao process v2 config is nil")
	}

	if s.daoOperation == nil {
		return errors.New("dao operation is nil")
	}

	if s.daoHost == nil {
		return errors.New("dao host is nil")
	}

	return nil
}

// ===============================================================================
// PluginDeploymentInfo Related Interface
// ===============================================================================

// GetPluginDeploymentInfo get plugin deployment info.
func (s *Storage) GetPluginDeploymentInfo(nCtx contextx.IContext, token string) (*types.PluginDeploymentInfo, error) {
	var (
		info *types.PluginDeploymentInfo
		err  error
	)

	err = s.WrapFn(nCtx, metricOperationGetPluginDeploymentInfo, func(nCtx contextx.IContext) error {
		var err error
		info, err = s.getPluginDeploymentInfo(nCtx, token)

		return err
	})

	return info, err
}

// CreatePluginDeployment plugin deployment.
func (s *Storage) CreatePluginDeployment(nCtx contextx.IContext, pluginDeployment *types.PluginDeployment) error {
	err := s.WrapFn(nCtx, metricOperationCreatePluginDeployment, func(nCtx contextx.IContext) error {
		return s.createPluginDeployment(nCtx, pluginDeployment)
	})

	return err
}

// ListPluginDeployment list plugin deployment.
func (s *Storage) ListPluginDeployment(nCtx contextx.IContext, page types.Page, conditions ...*types.PluginDeploymentCondition) (
	[]*types.PluginDeployment, int64, error) {

	var (
		pluginDeployments []*types.PluginDeployment
		total             int64
		err               error
	)

	err = s.WrapFn(nCtx, metricOperationListPluginDeployment, func(nCtx contextx.IContext) error {
		var err error
		pluginDeployments, total, err = s.listPluginDeployment(nCtx, page, conditions...)

		return err
	})

	return pluginDeployments, total, err
}

// UpdatePluginDeploymentInfo update a plugin deployment info.
func (s *Storage) UpdatePluginDeploymentInfo(nCtx contextx.IContext, token string, pluginDeploymentInfo *types.PluginDeploymentInfo) error {
	err := s.WrapFn(nCtx, metricOperationUpdatePluginDeploymentInfo, func(nCtx contextx.IContext) error {
		return s.updatePluginDeploymentInfo(nCtx, token, pluginDeploymentInfo)
	})

	return err
}

// GetPluginDeploymentPluginConf get plugin deployment plugin conf.
func (s *Storage) GetPluginDeploymentPluginConf(ctx contextx.IContext, token string) (*types.PluginDeploymentPluginConf, error) {
	var (
		pluginConf *types.PluginDeploymentPluginConf
		err        error
	)

	err = s.WrapFn(ctx, metricOperationGetPluginDeploymentPluginConf, func(ctx contextx.IContext) error {
		var err error
		pluginConf, err = s.getPluginDeploymentPluginConf(ctx, token)

		return err
	})

	return pluginConf, err
}

// UpdatePluginDeploymentPluginConf set plugin deployment plugin conf.
func (s *Storage) UpdatePluginDeploymentPluginConf(ctx contextx.IContext, token string, pluginConf *types.PluginDeploymentPluginConf) error {
	err := s.WrapFn(ctx, metricOperationUpdatePluginDeploymentPluginConf, func(ctx contextx.IContext) error {
		return s.updatePluginDeploymentPluginConf(ctx, token, pluginConf)
	})

	return err
}

// GetPluginDeploymentPluginConfConfigFilesDetail get plugin deployment plugin conf config files detail.
func (s *Storage) GetPluginDeploymentPluginConfConfigFilesDetail(ctx contextx.IContext, token string) ([]*types.PluginConfigDetail, error) {
	var (
		config []*types.PluginConfigDetail
		err    error
	)

	err = s.WrapFn(ctx, metricOperationGetPluginDeploymentPluginConfConfigFilesDetail, func(ctx contextx.IContext) error {
		var err error
		config, err = s.getPluginDeploymentPluginConfConfigFilesDetail(ctx, token)

		return err
	})

	return config, err
}

// UpsertPluginDeploymentPluginConfConfigFilesDetail update plugin deployment plugin conf config files detail.
func (s *Storage) UpsertPluginDeploymentPluginConfConfigFilesDetail(
	ctx contextx.IContext, token string, configDetails ...*types.PluginConfigDetail) error {

	err := s.WrapFn(ctx, metricOperationUpsertPluginDeploymentPluginConfConfigFilesDetail, func(ctx contextx.IContext) error {
		return s.upsertPluginDeploymentPluginConfConfigFilesDetail(ctx, token, configDetails...)
	})

	return err
}

// ===============================================================================
// PluginWorkflow Related Interface
// ===============================================================================

// GetPluginWorkflow get plugin workflow.
func (s *Storage) GetPluginWorkflow(nCtx contextx.IContext, workflowID string) (*types.PluginWorkflow, error) {
	var (
		pluginWorkflow *types.PluginWorkflow
		err            error
	)

	err = s.WrapFn(nCtx, metricOperationGetPluginWorkflow, func(nCtx contextx.IContext) error {
		var err error
		pluginWorkflow, err = s.getPluginWorkflow(nCtx, workflowID)

		return err
	})

	return pluginWorkflow, err
}

// GetPluginWorkflowStatus get plugin workflow status.
func (s *Storage) GetPluginWorkflowStatus(nCtx contextx.IContext, workflowID string) (types.PluginWorkflowStatus, error) {
	var (
		status types.PluginWorkflowStatus
		err    error
	)

	err = s.WrapFn(nCtx, metricOperationGetPluginWorkflowStatus, func(nCtx contextx.IContext) error {
		var err error
		status, err = s.getPluginWorkflowStatus(nCtx, workflowID)

		return err
	})

	return status, err
}

// CreatePluginWorkflow createPluginDeployment plugin workflow.
func (s *Storage) CreatePluginWorkflow(nCtx contextx.IContext, workflow *types.PluginWorkflow) error {
	err := s.WrapFn(nCtx, metricOperationCreatePluginWorkflow, func(nCtx contextx.IContext) error {
		return s.createPluginWorkflow(nCtx, workflow)
	})

	return err
}

// UpdatePluginWorkflowStatus update plugin workflow status.
func (s *Storage) UpdatePluginWorkflowStatus(nCtx contextx.IContext, workflowID string, status types.PluginWorkflowStatus) error {
	err := s.WrapFn(nCtx, metricOperationUpdatePluginWorkflowStatus, func(nCtx contextx.IContext) error {
		return s.updatePluginWorkflowStatus(nCtx, workflowID, status)
	})

	return err
}

// CountPluginWorkflow count plugin workflow.
func (s *Storage) CountPluginWorkflow(nCtx contextx.IContext, conditions ...*types.PluginWorkflowCondition) (int64, error) {
	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountPluginWorkflow, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countPluginWorkflow(nCtx, conditions...)

		return err
	})

	return count, err
}

// ListPluginWorkflow list plugin workflow.
func (s *Storage) ListPluginWorkflow(nCtx contextx.IContext, page types.Page, conditions ...*types.PluginWorkflowCondition) (
	[]*types.PluginWorkflow, int64, error) {

	var (
		workflows []*types.PluginWorkflow
		total     int64
		err       error
	)

	err = s.WrapFn(nCtx, metricOperationListPluginWorkflow, func(nCtx contextx.IContext) error {
		var err error
		workflows, total, err = s.listPluginWorkflow(nCtx, page, conditions...)

		return err
	})

	return workflows, total, err
}

// DistinctPluginWorkflow distinct plugin workflow fields.
func (s *Storage) DistinctPluginWorkflow(
	nCtx contextx.IContext, request types.PluginWorkflowDistinctRequest, conditions ...*types.PluginWorkflowCondition) (
	*types.PluginWorkflowDistinctResult, error) {

	var (
		result *types.PluginWorkflowDistinctResult
		err    error
	)

	err = s.WrapFn(nCtx, metricOperationDistinctPluginWorkflow, func(nCtx contextx.IContext) error {
		var err error
		result, err = s.distinctPluginWorkflow(nCtx, request, conditions...)

		return err
	})

	return result, err
}

// ===============================================================================
// Plugin Related Interface
// ===============================================================================

// GetPlugin get plugin by id.
func (s *Storage) GetPlugin(nCtx contextx.IContext, pluginName string) (*types.Plugin, error) {
	var (
		plugin *types.Plugin
		err    error
	)

	err = s.WrapFn(nCtx, metricOperationGetPlugin, func(nCtx contextx.IContext) error {
		var err error
		plugin, err = s.getPlugin(nCtx, pluginName)

		return err
	})

	return plugin, err
}

// DistinctPlugin queries distinct plugin fields by conditions.
func (s *Storage) DistinctPlugin(nCtx contextx.IContext, request types.PluginDistinctRequest,
	conditions ...*types.PluginCondition) (*types.PluginDistinctResult, error) {

	var result *types.PluginDistinctResult
	err := s.WrapFn(nCtx, metricOperationDistinctPlugin, func(nCtx contextx.IContext) error {
		var err error
		result, err = s.distinctPlugin(nCtx, request, conditions...)

		return err
	})

	return result, err
}

// CountPlugins count plugins.
func (s *Storage) CountPlugins(nCtx contextx.IContext, conditions ...*types.PluginCondition) (int64, error) {
	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountPlugins, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countPlugins(nCtx, conditions...)

		return err
	})

	return count, err
}

// ListPlugins list plugins.
func (s *Storage) ListPlugins(nCtx contextx.IContext, page types.Page, conditions ...*types.PluginCondition) ([]*types.Plugin, int64, error) {
	var (
		plugins []*types.Plugin
		cnt     int64
		err     error
	)

	err = s.WrapFn(nCtx, metricOperationListPlugins, func(nCtx contextx.IContext) error {
		var err error
		plugins, cnt, err = s.listPlugins(nCtx, page, conditions...)

		return err
	})

	return plugins, cnt, err
}

// ExistPluginByPluginName check plugin exist by plugin name.
func (s *Storage) ExistPluginByPluginName(nCtx contextx.IContext, pluginName string) (bool, error) {
	var (
		exist bool
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationExistPluginByPluginName, func(nCtx contextx.IContext) error {
		var err error
		exist, err = s.existPluginByPluginName(nCtx, pluginName)

		return err
	})

	return exist, err
}

// ExistDefaultPluginByPluginPkgName check default plugin exist by plugin package name.
func (s *Storage) ExistDefaultPluginByPluginPkgName(nCtx contextx.IContext, pluginPkgName string) (bool, error) {
	var (
		exist bool
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationExistDefaultPluginByPluginPkgName, func(nCtx contextx.IContext) error {
		var err error
		exist, err = s.existPluginByPluginPkgName(nCtx, pluginPkgName)

		return err
	})

	return exist, err
}

// SetPluginMemo set plugin memo by plugin name.
func (s *Storage) SetPluginMemo(nCtx contextx.IContext, pluginName string, memo string) error {
	err := s.WrapFn(nCtx, metricOperationSetPluginMemo, func(nCtx contextx.IContext) error {
		return s.setPluginMemo(nCtx, pluginName, memo)
	})

	return err
}

// CreatePlugin create plugin.
func (s *Storage) CreatePlugin(nCtx contextx.IContext, plugin *types.Plugin) error {
	err := s.WrapFn(nCtx, metricOperationCreatePlugin, func(nCtx contextx.IContext) error {
		return s.createPlugin(nCtx, plugin)
	})

	return err
}

// EnsureDefaultPlugin creates a missing default plugin from the release without changing existing plugins.
func (s *Storage) EnsureDefaultPlugin(nCtx contextx.IContext, release *types.ReleasePlugin) error {
	err := s.WrapFn(nCtx, metricOperationEnsureDefaultPlugin, func(nCtx contextx.IContext) error {
		return s.ensureDefaultPlugin(nCtx, release)
	})

	return err
}

// UpsertManyPlugins upsert many plugins.
func (s *Storage) UpsertManyPlugins(nCtx contextx.IContext, plugins ...*types.Plugin) error {
	err := s.WrapFn(nCtx, metricOperationUpsertManyPlugins, func(nCtx contextx.IContext) error {
		return s.upsertManyPlugins(nCtx, plugins...)
	})

	return err
}

// GetPluginVisibleBizIDs get plugin visible biz ids.
func (s *Storage) GetPluginVisibleBizIDs(nCtx contextx.IContext, pluginName string) ([]int64, error) {
	var (
		err    error
		bizIDs []int64
	)

	err = s.WrapFn(nCtx, metricOperationGetPluginVisibleBizIDs, func(nCtx contextx.IContext) error {
		var err error
		bizIDs, err = s.getPluginVisibleBizIDs(nCtx, pluginName)

		return err
	})

	return bizIDs, err
}

// ListVisiblePluginByBizIDs list visible plugin by biz ids.
func (s *Storage) ListVisiblePluginByBizIDs(nCtx contextx.IContext, bizIDs []int64) ([]*types.Plugin, error) {
	var (
		err     error
		plugins []*types.Plugin
	)

	err = s.WrapFn(nCtx, metricOperationListVisiblePluginByBizIDs, func(nCtx contextx.IContext) error {
		var err error
		plugins, err = s.listVisiblePluginByBizIDs(nCtx, bizIDs)

		return err
	})

	return plugins, err
}

// ===============================================================================
// Process Related Interface
// ===============================================================================

// CountProcesses count processes.
func (s *Storage) CountProcesses(nCtx contextx.IContext, conditions ...*types.ProcessCondition) (int64, error) {
	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountProcess, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countProcesses(nCtx, conditions...)

		return err
	})

	return count, err
}

// ListProcesses list processes.
func (s *Storage) ListProcesses(nCtx contextx.IContext, page types.Page, conditions ...*types.ProcessCondition) ([]*types.Process, int64, error) {
	var (
		processes []*types.Process
		total     int64
		err       error
	)

	err = s.WrapFn(nCtx, metricOperationListProcess, func(nCtx contextx.IContext) error {
		var err error
		processes, total, err = s.listProcesses(nCtx, page, conditions...)

		return err
	})

	return processes, total, err
}

// ScanProcesses scans at most limit processes by conditions.
func (s *Storage) ScanProcesses(nCtx contextx.IContext, limit int64, conditions ...*types.ProcessCondition) ([]*types.Process, error) {
	var processes []*types.Process

	err := s.WrapFn(nCtx, metricOperationScanProcesses, func(nCtx contextx.IContext) error {
		var err error
		processes, err = s.scanProcesses(nCtx, limit, conditions...)

		return err
	})

	return processes, err
}

// CreateProcess create process.
func (s *Storage) CreateProcess(nCtx contextx.IContext, process *types.Process) error {
	err := s.WrapFn(nCtx, metricOperationCreateProcess, func(nCtx contextx.IContext) error {
		return s.createProcess(nCtx, process)
	})

	return err
}

// UpdateProcess writes the selected fields of a process.
func (s *Storage) UpdateProcess(
	nCtx contextx.IContext, hostID int64, pluginName string, fields types.ProcessUpdateFields, process *types.Process) error {

	err := s.WrapFn(nCtx, metricOperationUpdateProcess, func(nCtx contextx.IContext) error {
		return s.updateProcess(nCtx, hostID, pluginName, fields, process)
	})

	return err
}

// UpdateProcessInfo update process info.
func (s *Storage) UpdateProcessInfo(nCtx contextx.IContext, hostID int64, pluginName string, processInfo *types.ProcessInfo) error {
	err := s.WrapFn(nCtx, metricOperationUpdateProcessInfo, func(nCtx contextx.IContext) error {
		return s.updateProcessInfo(nCtx, hostID, pluginName, processInfo)
	})

	return err
}

// UpdateManyProcessInfo batch update process info by process ID.
func (s *Storage) UpdateManyProcessInfo(nCtx contextx.IContext, processInfoDeltas []*types.ProcessInfoDelta) error {
	err := s.WrapFn(nCtx, metricOperationUpdateManyProcessInfo, func(nCtx contextx.IContext) error {
		return s.updateManyProcessInfo(nCtx, processInfoDeltas)
	})

	return err
}

// UpdateProcessManyHostBizID update process biz id for many host.
func (s *Storage) UpdateProcessManyHostBizID(nCtx contextx.IContext, bizID int64, hostID ...int64) error {
	err := s.WrapFn(nCtx, metricOperationUpdateProcessBizID, func(nCtx contextx.IContext) error {
		return s.updateProcessManyHostBizID(nCtx, bizID, hostID...)
	})

	return err
}

// DeleteProcess delete process.
func (s *Storage) DeleteProcess(nCtx contextx.IContext, hostID int64, pluginName string) error {
	err := s.WrapFn(nCtx, metricOperationDeleteProcess, func(nCtx contextx.IContext) error {
		return s.deleteProcess(nCtx, hostID, pluginName)
	})

	return err
}

// ExistProcess exist process id.
func (s *Storage) ExistProcess(nCtx contextx.IContext, hostID int64, pluginName string) (bool, error) {
	var (
		exist bool
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationExistProcess, func(nCtx contextx.IContext) error {
		var err error
		exist, err = s.existProcess(nCtx, hostID, pluginName)

		return err
	})

	return exist, err
}

// GetProcess get process.
func (s *Storage) GetProcess(nCtx contextx.IContext, hostID int64, pluginName string) (*types.Process, error) {
	var (
		process *types.Process
		err     error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcess, func(nCtx contextx.IContext) error {
		var err error
		process, err = s.getProcess(nCtx, hostID, pluginName)

		return err
	})

	return process, err
}

// GetProcessDistributionByHostID get process distribution by host id.
func (s *Storage) GetProcessDistributionByHostID(nCtx contextx.IContext, condition ...*types.ProcessCondition) (map[int64]int64, error) {
	var (
		dist map[int64]int64
		err  error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcessDistributionByHostID, func(nCtx contextx.IContext) error {
		var err error
		dist, err = s.getProcessDistributionByHostID(nCtx, condition...)

		return err
	})

	return dist, err
}

// GetProcessDistributionByPluginName get process distribution by plugin name.
func (s *Storage) GetProcessDistributionByPluginName(nCtx contextx.IContext, condition ...*types.ProcessCondition) (map[string]int64, error) {
	var (
		dist map[string]int64
		err  error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcessDistributionByPluginName, func(nCtx contextx.IContext) error {
		var err error
		dist, err = s.getProcessDistributionByPluginName(nCtx, condition...)

		return err
	})

	return dist, err
}

// DistinctProcess distinct process.
func (s *Storage) DistinctProcess(nCtx contextx.IContext, request types.ProcessDistinctSelector, condition ...*types.ProcessCondition) (
	*types.ProcessDistinctResult, error) {

	var (
		result *types.ProcessDistinctResult
		err    error
	)

	err = s.WrapFn(nCtx, metricOperationDistinctProcess, func(nCtx contextx.IContext) error {
		var err error
		result, err = s.distinctProcess(nCtx, request, condition...)

		return err
	})

	return result, err
}

// MarkExpiredProcessesUnknown marks stale processes unknown and refreshes their last sync time for the specified hosts.
func (s *Storage) MarkExpiredProcessesUnknown(nCtx contextx.IContext, hostIDs []int64, deadline time.Time) error {
	err := s.WrapFn(nCtx, metricOperationMarkExpiredProcessesUnknown, func(nCtx contextx.IContext) error {
		return s.markExpiredProcessesUnknown(nCtx, hostIDs, deadline)
	})

	return err
}

// MarkExpiredRunningProcessesUnknown marks stale running processes unknown and refreshes their last sync time for the specified hosts.
func (s *Storage) MarkExpiredRunningProcessesUnknown(nCtx contextx.IContext, hostIDs []int64, deadline time.Time) error {
	err := s.WrapFn(nCtx, metricOperationMarkExpiredRunningProcessesUnknown, func(ctx contextx.IContext) error {
		return s.markExpiredRunningProcessesUnknown(ctx, hostIDs, deadline)
	})

	return err
}

// MarkExpiredRunningProcessesV2Unknown marks stale running v2 processes unknown and refreshes their last sync time for the specified hosts.
func (s *Storage) MarkExpiredRunningProcessesV2Unknown(nCtx contextx.IContext, hostIDs []int64, deadline time.Time) error {
	err := s.WrapFn(nCtx, metricOperationMarkExpiredRunningProcessesV2Unknown, func(ctx contextx.IContext) error {
		return s.markExpiredRunningProcessesV2Unknown(ctx, hostIDs, deadline)
	})

	return err
}

// ===============================================================================
// ProcessConfig Related Interface
// ===============================================================================

// GetProcessConfig get process config.
func (s *Storage) GetProcessConfig(nCtx contextx.IContext, processConfigKey *types.ProcessConfigUniqueKey) (
	*types.ProcessConfig, error) {

	var (
		processConfig *types.ProcessConfig
		err           error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcessConfig, func(nCtx contextx.IContext) error {
		var err error
		processConfig, err = s.getProcessConfig(nCtx, processConfigKey)

		return err
	})

	return processConfig, err
}

// CreateProcessConfig create process config.
func (s *Storage) CreateProcessConfig(nCtx contextx.IContext, processConfig *types.ProcessConfig) error {
	err := s.WrapFn(nCtx, metricOperationCreateProcessConfig, func(nCtx contextx.IContext) error {
		return s.createProcessConfig(nCtx, processConfig)
	})

	return err
}

// UpsertProcessConfigs upsert many process configs.
func (s *Storage) UpsertProcessConfigs(nCtx contextx.IContext, processConfigs ...*types.ProcessConfig) error {
	err := s.WrapFn(nCtx, metricOperationUpsertManyProcessConfigs, func(nCtx contextx.IContext) error {
		return s.upsertProcessConfigs(nCtx, processConfigs...)
	})

	return err
}

// DeleteProcessConfigsByProcessUniqueKey delete process configs by process unique key.
func (s *Storage) DeleteProcessConfigsByProcessUniqueKey(nCtx contextx.IContext, processUniqueKeys ...*types.ProcessUniqueKey) error {
	err := s.WrapFn(nCtx, metricOperationDeleteProcessConfigsByProcessUniqueKey, func(nCtx contextx.IContext) error {
		return s.deleteProcessConfigsByProcessUniqueKey(nCtx, processUniqueKeys...)
	})

	return err
}

// DeleteProcessConfigs deletes process configs by their unique keys.
func (s *Storage) DeleteProcessConfigs(nCtx contextx.IContext, processConfigKeys ...*types.ProcessConfigUniqueKey) error {
	err := s.WrapFn(nCtx, metricOperationDeleteProcessConfigs, func(nCtx contextx.IContext) error {
		return s.deleteProcessConfigs(nCtx, processConfigKeys...)
	})

	return err
}

// CreateProcessV2 create a v2 compatible process.
func (s *Storage) CreateProcessV2(nCtx contextx.IContext, process *types.Process) error {
	return s.WrapFn(nCtx, metricOperationCreateProcessV2, func(nCtx contextx.IContext) error {
		return s.createProcessV2(nCtx, process)
	})
}

// ExistProcessV2 check if the v2 compatible process exist.
func (s *Storage) ExistProcessV2(nCtx contextx.IContext, hostID int64, pluginName string) (bool, error) {
	var (
		exist bool
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationExistProcessV2, func(nCtx contextx.IContext) error {
		exist, err = s.existProcessV2(nCtx, hostID, pluginName)

		return err
	})

	return exist, err
}

// UpdateProcessV2 update a v2 compatible process.
func (s *Storage) UpdateProcessV2(nCtx contextx.IContext, process *types.Process) error {
	return s.WrapFn(nCtx, metricOperationUpdateProcessV2, func(nCtx contextx.IContext) error {
		return s.updateProcessV2(nCtx, process)
	})
}

// UpdateProcessInfoV2 update the process info of a v2 compatible process.
func (s *Storage) UpdateProcessInfoV2(
	nCtx contextx.IContext, hostID int64, pluginName string, processInfo *types.ProcessInfo) error {

	return s.WrapFn(nCtx, metricOperationUpdateProcessInfoV2, func(nCtx contextx.IContext) error {
		return s.updateProcessInfoV2(nCtx, hostID, pluginName, processInfo)
	})
}

// GetProcessV2 gets a v2 compatible process by host id and plugin name.
func (s *Storage) GetProcessV2(nCtx contextx.IContext, hostID int64, pluginName string) (*types.Process, error) {
	var (
		process *types.Process
		err     error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcessV2, func(nCtx contextx.IContext) error {
		process, err = s.getProcessV2(nCtx, hostID, pluginName)

		return err
	})

	return process, err
}

// ListProcessesV2 lists the v2 compatible processes by page and conditions.
func (s *Storage) ListProcessesV2(nCtx contextx.IContext, page types.Page, conditions ...*types.ProcessCondition) ([]*types.Process, int64, error) {
	var (
		processes []*types.Process
		total     int64
		err       error
	)

	err = s.WrapFn(nCtx, metricOperationListProcessV2, func(nCtx contextx.IContext) error {
		processes, total, err = s.listProcessesV2(nCtx, page, conditions...)

		return err
	})

	return processes, total, err
}

// CountProcessesV2 counts the v2 compatible processes by conditions.
func (s *Storage) CountProcessesV2(nCtx contextx.IContext, conditions ...*types.ProcessCondition) (int64, error) {
	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountProcessV2, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countProcessesV2(nCtx, conditions...)

		return err
	})

	return count, err
}

// UpdateManyProcessInfoV2 batch update the process info of v2 compatible processes.
func (s *Storage) UpdateManyProcessInfoV2(nCtx contextx.IContext, processInfoDeltas []*types.ProcessInfoDelta) error {
	return s.WrapFn(nCtx, metricOperationUpdateManyProcessInfoV2, func(nCtx contextx.IContext) error {
		return s.updateManyProcessInfoV2(nCtx, processInfoDeltas)
	})
}

// DeleteProcessV2 delete a v2 compatible process.
func (s *Storage) DeleteProcessV2(nCtx contextx.IContext, hostID int64, pluginName string) error {
	return s.WrapFn(nCtx, metricOperationDeleteProcessV2, func(nCtx contextx.IContext) error {
		return s.deleteProcessV2(nCtx, hostID, pluginName)
	})
}

// GetProcessConfigV2 gets a v2 compatible process config by unique key.
func (s *Storage) GetProcessConfigV2(nCtx contextx.IContext, processConfigKey *types.ProcessConfigUniqueKey) (
	*types.ProcessConfig, error) {

	var (
		processConfig *types.ProcessConfig
		err           error
	)

	err = s.WrapFn(nCtx, metricOperationGetProcessConfigV2, func(nCtx contextx.IContext) error {
		var err error
		processConfig, err = s.getProcessConfigV2(nCtx, processConfigKey)

		return err
	})

	return processConfig, err
}

// ListProcessConfigsV2 lists the v2 compatible process configs by conditions.
func (s *Storage) ListProcessConfigsV2(nCtx contextx.IContext, page types.Page,
	conditions ...*types.ProcessConfigCondition) ([]*types.ProcessConfig, int64, error) {

	var (
		processConfigs []*types.ProcessConfig
		total          int64
		err            error
	)

	err = s.WrapFn(nCtx, metricOperationListProcessConfigsV2, func(nCtx contextx.IContext) error {
		var err error
		processConfigs, total, err = s.listProcessConfigsV2(nCtx, page, conditions...)

		return err
	})

	return processConfigs, total, err
}

// CountProcessConfigsV2 counts the v2 compatible process configs by conditions.
func (s *Storage) CountProcessConfigsV2(nCtx contextx.IContext, conditions ...*types.ProcessConfigCondition) (
	int64, error) {

	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountProcessConfigsV2, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countProcessConfigsV2(nCtx, conditions...)

		return err
	})

	return count, err
}

// UpsertProcessConfigsV2 upsert many v2 compatible process configs.
func (s *Storage) UpsertProcessConfigsV2(nCtx contextx.IContext, processConfigs ...*types.ProcessConfig) error {
	return s.WrapFn(nCtx, metricOperationUpsertManyProcessConfigsV2, func(nCtx contextx.IContext) error {
		return s.upsertProcessConfigsV2(nCtx, processConfigs...)
	})
}

// DeleteProcessConfigsV2ByProcessUniqueKey delete v2 compatible process configs by process unique key.
func (s *Storage) DeleteProcessConfigsV2ByProcessUniqueKey(
	nCtx contextx.IContext, processUniqueKeys ...*types.ProcessUniqueKey) error {

	return s.WrapFn(nCtx, metricOperationDeleteProcessConfigsByProcessUniqueKeyV2, func(nCtx contextx.IContext) error {
		return s.deleteProcessConfigsV2ByProcessUniqueKey(nCtx, processUniqueKeys...)
	})
}

// DeleteProcessConfigsV2 deletes v2 compatible process configs by their unique keys.
func (s *Storage) DeleteProcessConfigsV2(nCtx contextx.IContext, processConfigKeys ...*types.ProcessConfigUniqueKey) error {
	return s.WrapFn(nCtx, metricOperationDeleteProcessConfigsV2, func(nCtx contextx.IContext) error {
		return s.deleteProcessConfigsV2(nCtx, processConfigKeys...)
	})
}

// ListProcessConfigs list process configs.
func (s *Storage) ListProcessConfigs(nCtx contextx.IContext, page types.Page, conditions ...*types.ProcessConfigCondition) (
	[]*types.ProcessConfig, int64, error) {

	var (
		processConfigs []*types.ProcessConfig
		total          int64
		err            error
	)

	err = s.WrapFn(nCtx, metricOperationListProcessConfig, func(nCtx contextx.IContext) error {
		var err error
		processConfigs, total, err = s.listProcessConfigs(nCtx, page, conditions...)

		return err
	})

	return processConfigs, total, err
}

// CountProcessConfigs count process configs.
func (s *Storage) CountProcessConfigs(nCtx contextx.IContext, conditions ...*types.ProcessConfigCondition) (int64, error) {
	var (
		count int64
		err   error
	)

	err = s.WrapFn(nCtx, metricOperationCountProcessConfig, func(nCtx contextx.IContext) error {
		var err error
		count, err = s.countProcessConfigs(nCtx, conditions...)

		return err
	})

	return count, err
}
