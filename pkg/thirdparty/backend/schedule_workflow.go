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

package backend

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

// IHandlerScheduleWorkflow provides tenant-scoped, read-only scheduler queries.
type IHandlerScheduleWorkflow interface {
	ListScheduleWorkflow(ctx contextx.IContext, page types.Page, condition *types.ScheduledWorkflowCondition) (
		[]*types.ScheduledWorkflow, int64, error)
	CountScheduleWorkflow(ctx contextx.IContext, condition *types.ScheduledWorkflowCondition) (int64, error)
	ListScheduleWorkflowOperation(ctx contextx.IContext, page types.Page, workflowID, parentInstanceID string) (
		[]*operation.Operation, int64, error)
	CountScheduleWorkflowOperation(ctx contextx.IContext, workflowID, parentInstanceID string) (int64, error)
	ListScheduleWorkflowOperationInstance(ctx contextx.IContext, condition *types.OperInstDataCondition) (
		[]*operation.InstanceBriefData, int64, error)
	CountScheduleWorkflowOperationInstance(ctx contextx.IContext, condition *types.OperInstDataCondition) (int64, error)
	GetScheduleWorkflowOperationInstanceLog(ctx contextx.IContext, instanceID string) (*operation.InstanceData, error)
}

// IHandlerScheduleWorkflowTenant provides scheduler queries with an explicit target tenant.
type IHandlerScheduleWorkflowTenant interface {
	ListScheduleWorkflowForTenant(ctx contextx.IContext, tenantID string, page types.Page, condition *types.ScheduledWorkflowCondition) (
		[]*types.ScheduledWorkflow, int64, error)
	CountScheduleWorkflowForTenant(ctx contextx.IContext, tenantID string, condition *types.ScheduledWorkflowCondition) (int64, error)
	ListScheduleWorkflowOperationForTenant(ctx contextx.IContext, tenantID string, page types.Page, workflowID, parentInstanceID string) (
		[]*operation.Operation, int64, error)
	CountScheduleWorkflowOperationForTenant(ctx contextx.IContext, tenantID, workflowID, parentInstanceID string) (int64, error)
	ListScheduleWorkflowOperationInstanceForTenant(ctx contextx.IContext, tenantID string, condition *types.OperInstDataCondition) (
		[]*operation.InstanceBriefData, int64, error)
	CountScheduleWorkflowOperationInstanceForTenant(ctx contextx.IContext, tenantID string, condition *types.OperInstDataCondition) (int64, error)
	GetScheduleWorkflowOperationInstanceLogForTenant(ctx contextx.IContext, tenantID, instanceID string) (*operation.InstanceData, error)
}

// ListScheduleWorkflow reads one page of schedule configurations.
func (h *Handler) ListScheduleWorkflow(ctx contextx.IContext, page types.Page, condition *types.ScheduledWorkflowCondition) (
	[]*types.ScheduledWorkflow, int64, error) {

	return h.ListScheduleWorkflowForTenant(ctx, ctx.TenantID(), page, condition)
}

// ListScheduleWorkflowForTenant reads one page for a target tenant without changing the caller identity.
func (h *Handler) ListScheduleWorkflowForTenant(
	ctx contextx.IContext, tenantID string, page types.Page, condition *types.ScheduledWorkflowCondition,
) ([]*types.ScheduledWorkflow, int64, error) {

	req := &protoBackend.ListScheduleWorkflowReq{TenantId: tenantID, Page: convertPage(page)}
	if err := req.ConvertConditionsFromTypes(condition); err != nil {
		return nil, 0, fmt.Errorf("failed to convert schedule workflow conditions: %w", err)
	}
	resp, err := h.cli.listScheduleWorkflow(ctx, req)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schedule workflows: %w", err)
	}
	items, total := resp.ConvertScheduleWorkflowsToTypes()

	return items, total, nil
}

// CountScheduleWorkflow counts configurations matching the supplied conditions.
func (h *Handler) CountScheduleWorkflow(ctx contextx.IContext, condition *types.ScheduledWorkflowCondition) (int64, error) {
	return h.CountScheduleWorkflowForTenant(ctx, ctx.TenantID(), condition)
}

// CountScheduleWorkflowForTenant counts configurations for a target tenant.
func (h *Handler) CountScheduleWorkflowForTenant(ctx contextx.IContext, tenantID string, condition *types.ScheduledWorkflowCondition) (int64, error) {
	req := &protoBackend.ListScheduleWorkflowReq{TenantId: tenantID, OnlyCount: true}
	if err := req.ConvertConditionsFromTypes(condition); err != nil {
		return 0, fmt.Errorf("failed to convert schedule workflow conditions: %w", err)
	}
	resp, err := h.cli.listScheduleWorkflow(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to count schedule workflows: %w", err)
	}

	return resp.GetData().GetTotal(), nil
}

// ListScheduleWorkflowOperation reads root operations or direct children of a parent instance.
func (h *Handler) ListScheduleWorkflowOperation(ctx contextx.IContext, page types.Page, workflowID, parentInstanceID string) (
	[]*operation.Operation, int64, error) {

	return h.ListScheduleWorkflowOperationForTenant(ctx, ctx.TenantID(), page, workflowID, parentInstanceID)
}

// ListScheduleWorkflowOperationForTenant reads operations in a target tenant's scheduled workflow chain.
func (h *Handler) ListScheduleWorkflowOperationForTenant(
	ctx contextx.IContext, tenantID string, page types.Page, workflowID, parentInstanceID string,
) ([]*operation.Operation, int64, error) {

	req := &protoBackend.ScheduleWorkflowOperationListReq{
		TenantId: tenantID, Page: convertPage(page), WorkflowId: workflowID, ParentOperInstId: parentInstanceID,
	}
	resp, err := h.cli.listScheduleWorkflowOperation(ctx, req)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schedule workflow operations: %w", err)
	}
	items, total := resp.ConvertResultToTypes()

	return items, total, nil
}

// CountScheduleWorkflowOperation counts root operations or direct children of a parent instance.
func (h *Handler) CountScheduleWorkflowOperation(ctx contextx.IContext, workflowID, parentInstanceID string) (int64, error) {
	return h.CountScheduleWorkflowOperationForTenant(ctx, ctx.TenantID(), workflowID, parentInstanceID)
}

// CountScheduleWorkflowOperationForTenant counts operations in a target tenant's scheduled workflow chain.
func (h *Handler) CountScheduleWorkflowOperationForTenant(ctx contextx.IContext, tenantID, workflowID, parentInstanceID string) (int64, error) {
	req := &protoBackend.ScheduleWorkflowOperationListReq{
		TenantId: tenantID, OnlyCount: true, WorkflowId: workflowID, ParentOperInstId: parentInstanceID,
	}
	resp, err := h.cli.listScheduleWorkflowOperation(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to count schedule workflow operations: %w", err)
	}

	return resp.GetData().GetTotal(), nil
}

// ListScheduleWorkflowOperationInstance reads execution summaries matching operation or instance IDs.
func (h *Handler) ListScheduleWorkflowOperationInstance(ctx contextx.IContext, condition *types.OperInstDataCondition) (
	[]*operation.InstanceBriefData, int64, error) {

	return h.ListScheduleWorkflowOperationInstanceForTenant(ctx, ctx.TenantID(), condition)
}

// ListScheduleWorkflowOperationInstanceForTenant reads instances belonging to a target tenant's scheduled workflows.
func (h *Handler) ListScheduleWorkflowOperationInstanceForTenant(ctx contextx.IContext, tenantID string, condition *types.OperInstDataCondition) (
	[]*operation.InstanceBriefData, int64, error) {

	req := &protoBackend.ScheduleWorkflowOperationInstanceListReq{TenantId: tenantID}
	req.ConvertConditionsFromTypes(condition)
	resp, err := h.cli.listScheduleWorkflowOperationInstance(ctx, req)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schedule workflow instances: %w", err)
	}
	items, total := resp.ConvertResultToTypes()

	return items, total, nil
}

// CountScheduleWorkflowOperationInstance counts matching execution instances.
func (h *Handler) CountScheduleWorkflowOperationInstance(ctx contextx.IContext, condition *types.OperInstDataCondition) (int64, error) {
	return h.CountScheduleWorkflowOperationInstanceForTenant(ctx, ctx.TenantID(), condition)
}

// CountScheduleWorkflowOperationInstanceForTenant counts instances belonging to a target tenant's scheduled workflows.
func (h *Handler) CountScheduleWorkflowOperationInstanceForTenant(
	ctx contextx.IContext, tenantID string, condition *types.OperInstDataCondition,
) (int64, error) {

	req := &protoBackend.ScheduleWorkflowOperationInstanceListReq{TenantId: tenantID, OnlyCount: true}
	req.ConvertConditionsFromTypes(condition)
	resp, err := h.cli.listScheduleWorkflowOperationInstance(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to count schedule workflow instances: %w", err)
	}

	return resp.GetData().GetTotal(), nil
}

// GetScheduleWorkflowOperationInstanceLog reads bilingual step logs and child workflow references.
func (h *Handler) GetScheduleWorkflowOperationInstanceLog(ctx contextx.IContext, instanceID string) (*operation.InstanceData, error) {
	return h.GetScheduleWorkflowOperationInstanceLogForTenant(ctx, ctx.TenantID(), instanceID)
}

// GetScheduleWorkflowOperationInstanceLogForTenant reads logs after verifying the target tenant's scheduled workflow chain.
func (h *Handler) GetScheduleWorkflowOperationInstanceLogForTenant(
	ctx contextx.IContext, tenantID, instanceID string,
) (*operation.InstanceData, error) {

	resp, err := h.cli.getScheduleWorkflowOperationInstanceLog(ctx,
		&protoBackend.ScheduleWorkflowOperationInstanceLogGetReq{TenantId: tenantID, OperInstId: instanceID})
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule workflow instance logs: %w", err)
	}

	return resp.ConvertResultToTypes(), nil
}
