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

// Package deploypolicy provide deploy policy storage.
// nolint: nonamedreturns
package deploypolicy

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/basestorage"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	daoDeployPolicy "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy-workflow"
	daoOperation "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/operation"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/mongo"
)

// StorageName the name of storage.
const StorageName = "deploypolicy"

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
		monitoredWorkflows: make(map[string]*types.DeployPolicyWorkflow),
	}
	err := basestorage.InitStorage(&s.Storage,
		basestorage.WithStartFunc(s.initDao),
		basestorage.WithCheckFunc(s.check))
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to new storage")

		return nil, err
	}

	if err := s.registerScheduler(); err != nil {
		return nil, fmt.Errorf("failed to register deploy policy workflow scheduler: %w", err)
	}

	return s, nil
}

var _ IStorage = &Storage{}

// Storage this is a storage to operate deploy policy table.
type Storage struct {
	basestorage.Storage

	// dao
	daoDeployPolicy         daoDeployPolicy.IHandler
	daoDeployPolicyWorkflow deploypolicyworkflow.IHandler
	daoOperation            daoOperation.IHandler

	// Key by workflow ID because multiple policy workflows can share one operation.
	monitoredWorkflows      map[string]*types.DeployPolicyWorkflow
	monitoredWorkflowsMutex sync.RWMutex
}

func (s *Storage) initDao() error {
	s.daoDeployPolicy = daoDeployPolicy.New(s.Database)
	s.daoDeployPolicyWorkflow = deploypolicyworkflow.New(s.Database)
	s.daoOperation = daoOperation.New(s.Database)

	return nil
}

func (s *Storage) check() error {
	if s.daoDeployPolicy == nil {
		return errors.New("dao deploy policy is nil")
	}
	if s.daoDeployPolicyWorkflow == nil {
		return errors.New("dao deploy policy workflow is nil")
	}
	if s.daoOperation == nil {
		return errors.New("dao operation is nil")
	}

	return nil
}

const (
	metricCreateDeployPolicy                     = "create_deploy_policy"
	metricListDeployPolicies                     = "list_deploy_policies"
	metricCountDeployPolicies                    = "count_deploy_policies"
	metricDistinctDeployPolicy                   = "distinct_deploy_policy"
	metricGetDeployPolicyByID                    = "get_deploy_policy_by_id"
	metricUpdateDeployPolicyFields               = "update_deploy_policy_fields"
	metricDeleteDeployPolicy                     = "delete_deploy_policy"
	metricExistDeployPolicy                      = "exist_deploy_policy"
	metricDiscoverEnabledPoliciesBySpecifyPlugin = "discover_enabled_policies_by_specify_plugin"
	metricRefreshExecuteInfo                     = "refresh_execute_info"
	metricEnsureDeployPolicyWorkflow             = "ensure_deploy_policy_workflow"
	metricUpdateDeployPolicyWorkflowStatus       = "update_deploy_policy_workflow_status"
	metricGetDeployPolicyWorkflow                = "get_deploy_policy_workflow"
	metricRecordDeployPolicyWorkflowChild        = "record_deploy_policy_workflow_child"
	metricListDeployPolicyWorkflows              = "list_deploy_policy_workflows"
	metricCountDeployPolicyWorkflows             = "count_deploy_policy_workflows"
)

// CreateDeployPolicy create deploy policy.
func (s *Storage) CreateDeployPolicy(nCtx contextx.IContext, deployPolicy *types.DeployPolicy) (int64, error) {
	var deployPolicyID int64

	err := s.WrapFn(nCtx, metricCreateDeployPolicy, func(nCtx contextx.IContext) error {
		var err error
		deployPolicyID, err = s.createDeployPolicy(nCtx, deployPolicy)

		return err
	})

	return deployPolicyID, err
}

// DistinctDeployPolicy queries selected policy field values using list conditions.
func (s *Storage) DistinctDeployPolicy(nCtx contextx.IContext, request types.DeployPolicyDistinctRequest,
	condition *types.DeployPolicyCondition) (*types.DeployPolicyDistinctResult, error) {

	var result *types.DeployPolicyDistinctResult
	err := s.WrapFn(nCtx, metricDistinctDeployPolicy, func(nCtx contextx.IContext) error {
		var err error
		result, err = s.distinctDeployPolicy(nCtx, request, condition)

		return err
	})

	return result, err
}

// CountDeployPolicies count deploy policies.
func (s *Storage) CountDeployPolicies(nCtx contextx.IContext, condition *types.DeployPolicyCondition) (int64, error) {
	var total int64

	err := s.WrapFn(nCtx, metricCountDeployPolicies, func(nCtx contextx.IContext) error {
		var err error
		total, err = s.countDeployPolicies(nCtx, condition)

		return err
	})

	return total, err
}

// ListDeployPolicies list deploy policies.
func (s *Storage) ListDeployPolicies(nCtx contextx.IContext, page types.Page, condition *types.DeployPolicyCondition) (
	[]*types.DeployPolicy, int64, error) {

	var (
		deployPolicies []*types.DeployPolicy
		total          int64
	)

	err := s.WrapFn(nCtx, metricListDeployPolicies, func(nCtx contextx.IContext) error {
		var err error
		deployPolicies, total, err = s.listDeployPolicies(nCtx, page, condition)

		return err
	})

	return deployPolicies, total, err
}

// GetDeployPolicyByID get deploy policy by id.
func (s *Storage) GetDeployPolicyByID(nCtx contextx.IContext, deployPolicyID int64) (
	*types.DeployPolicy, error) {

	var deployPolicy *types.DeployPolicy

	err := s.WrapFn(nCtx, metricGetDeployPolicyByID, func(nCtx contextx.IContext) error {
		var err error
		deployPolicy, err = s.getDeployPolicyByID(nCtx, deployPolicyID)

		return err
	})

	return deployPolicy, err
}

// UpdateDeployPolicyFields update deploy policy fields.
func (s *Storage) UpdateDeployPolicyFields(nCtx contextx.IContext, fields types.DeployPolicyFields, deployPolicy ...*types.DeployPolicy) error {
	return s.WrapFn(nCtx, metricUpdateDeployPolicyFields, func(nCtx contextx.IContext) error {
		var err error
		err = s.updateDeployPolicyFields(nCtx, fields, deployPolicy...)

		return err
	})
}

// DeleteDeployPolicy delete deploy policy.
func (s *Storage) DeleteDeployPolicy(nCtx contextx.IContext, deployPolicyID int64) error {
	return s.WrapFn(nCtx, metricDeleteDeployPolicy, func(nCtx contextx.IContext) error {
		var err error
		err = s.deleteDeployPolicy(nCtx, deployPolicyID)

		return err
	})
}

// ExistDeployPolicy check deploy policy exist.
func (s *Storage) ExistDeployPolicy(nCtx contextx.IContext, condition *types.DeployPolicyCondition) (bool, error) {
	var exist bool

	err := s.WrapFn(nCtx, metricExistDeployPolicy, func(nCtx contextx.IContext) error {
		var err error
		exist, err = s.existDeployPolicy(nCtx, condition)

		return err
	})

	return exist, err
}

// ==================== IDomainDeployPolicyMgr Functions ====================

// DiscoverEnabledPoliciesBySpecifyPlugin discover enabled policies by specify plugin.
func (s *Storage) DiscoverEnabledPoliciesBySpecifyPlugin(nCtx contextx.IContext, param *types.SpecifyPluginParam) ([]*types.DeployPolicy, error) {
	var policies []*types.DeployPolicy

	err := s.WrapFn(nCtx, metricDiscoverEnabledPoliciesBySpecifyPlugin, func(nCtx contextx.IContext) error {
		var err error
		policies, err = s.discoverEnabledPoliciesBySpecifyPlugin(nCtx, param)

		return err
	})

	return policies, err
}

// RefreshExecuteInfo refresh execute info.
func (s *Storage) RefreshExecuteInfo(nCtx contextx.IContext, deployPolicy ...*types.DeployPolicy) error {
	return s.WrapFn(nCtx, metricRefreshExecuteInfo, func(nCtx contextx.IContext) error {
		var err error
		err = s.refreshExecuteInfo(nCtx, deployPolicy...)

		return err
	})
}

// EnsureDeployPolicyWorkflow preserves the first record for an operation and policy.
func (s *Storage) EnsureDeployPolicyWorkflow(nCtx contextx.IContext, operationID, triggerID string,
	policyID int64, operator string) (*types.DeployPolicyWorkflow, error) {

	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}
	var workflow *types.DeployPolicyWorkflow
	err := s.WrapFn(nCtx, metricEnsureDeployPolicyWorkflow, func(ctx contextx.IContext) error {
		var err error
		workflow, err = s.ensureDeployPolicyWorkflow(ctx, operationID, triggerID, policyID, operator)

		return err
	})

	return workflow, err
}

// UpdateDeployPolicyWorkflowStatus updates the status and finish time of a tenant-scoped workflow.
func (s *Storage) UpdateDeployPolicyWorkflowStatus(nCtx contextx.IContext, workflowID string,
	status types.DeployPolicyWorkflowStatus) error {

	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	return s.WrapFn(nCtx, metricUpdateDeployPolicyWorkflowStatus, func(ctx contextx.IContext) error {
		var finishTime time.Time // Running workflows have no finish time.
		if status != types.DeployPolicyWorkflowStatusRunning {
			finishTime = time.Now()
		}

		return s.updateDeployPolicyWorkflowStatus(ctx, workflowID, status, finishTime)
	})
}

// GetDeployPolicyWorkflow gets one tenant-scoped workflow by its stable ID.
func (s *Storage) GetDeployPolicyWorkflow(nCtx contextx.IContext, workflowID string) (*types.DeployPolicyWorkflow, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}
	var workflow *types.DeployPolicyWorkflow
	err := s.WrapFn(nCtx, metricGetDeployPolicyWorkflow, func(ctx contextx.IContext) error {
		var err error
		workflow, err = s.getDeployPolicyWorkflow(ctx, workflowID)

		return err
	})

	return workflow, err
}

// RecordDeployPolicyWorkflowChild records child workflow associations without duplicates.
func (s *Storage) RecordDeployPolicyWorkflowChild(nCtx contextx.IContext, workflowIDs []string,
	child types.DeployPolicyWorkflowChild) error {

	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	return s.WrapFn(nCtx, metricRecordDeployPolicyWorkflowChild, func(ctx contextx.IContext) error {
		return s.recordDeployPolicyWorkflowChild(ctx, workflowIDs, child)
	})
}

// ListDeployPolicyWorkflows lists tenant-scoped workflows with their total count.
func (s *Storage) ListDeployPolicyWorkflows(nCtx contextx.IContext, page types.Page,
	condition *types.DeployPolicyWorkflowCondition) ([]*types.DeployPolicyWorkflow, int64, error) {

	if nCtx == nil {
		return nil, 0, base.ErrInvalidContext()
	}
	var workflows []*types.DeployPolicyWorkflow
	var total int64
	err := s.WrapFn(nCtx, metricListDeployPolicyWorkflows, func(ctx contextx.IContext) error {
		var err error
		workflows, total, err = s.listDeployPolicyWorkflows(ctx, page, condition)

		return err
	})

	return workflows, total, err
}

// CountDeployPolicyWorkflows counts tenant-scoped workflows matching the condition.
func (s *Storage) CountDeployPolicyWorkflows(nCtx contextx.IContext, condition *types.DeployPolicyWorkflowCondition) (int64, error) {
	if nCtx == nil {
		return 0, base.ErrInvalidContext()
	}
	var total int64
	err := s.WrapFn(nCtx, metricCountDeployPolicyWorkflows, func(ctx contextx.IContext) error {
		var err error
		total, err = s.countDeployPolicyWorkflows(ctx, condition)

		return err
	})

	return total, err
}
