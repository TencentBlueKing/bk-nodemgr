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

package cmdb

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/batchexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/pageexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// IScope define the scope interface.
type IScope interface {
	// GetTargetByScopeSetTemplate get target by scope set template.
	GetTargetByScopeSetTemplate(nCtx contextx.IContext, scope *types.ScopeSetTemplate) ([]*types.Target, error)

	// GetTargetByScopeServiceTemplate get target by scope service template.
	GetTargetByScopeServiceTemplate(nCtx contextx.IContext, scope *types.ScopeServiceTemplate) ([]*types.Target, error)

	// GetTargetByScopeInstance get target by scope instance.
	GetTargetByScopeInstance(nCtx contextx.IContext, scope *types.ScopeInstance) ([]*types.Target, error)

	// GetTargetByScopeTopo get target by scope topo.
	GetTargetByScopeTopo(nCtx contextx.IContext, scope *types.ScopeTopo) ([]*types.Target, error)

	// GetTargetByScopeDynamicGroup get target by scope dynamic group.
	GetTargetByScopeDynamicGroup(nCtx contextx.IContext, scope *types.ScopeDynamicGroup) ([]*types.Target, error)
}

var _ IScope = &Handler{}

const (
	ccQueryTimeout = 30 * time.Minute
)

// GetTargetByScopeSetTemplate get target by scope set template.
func (h *Handler) GetTargetByScopeSetTemplate(nCtx contextx.IContext, scope *types.ScopeSetTemplate) ([]*types.Target, error) {
	if nCtx == nil {
		return nil, fmt.Errorf("failed to get target, nCtx is nil")
	}

	if scope == nil {
		return nil, fmt.Errorf("failed to get target, scope is nil")
	}

	if err := scope.Validate(); err != nil {
		return nil, fmt.Errorf("failed to get target by scope set template: %w", err)
	}

	var (
		targets []*types.Target
		err     error
	)
	switch scope.Granularity {
	case types.TargetGranularityHost:
		targets, err = h.getHostTargetByScopeSetTemplate(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope set template: %w", err)
		}
	case types.TargetGranularityServiceInstance:
		targets, err = h.getServiceTargetByScopeSetTemplate(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope set template: %w", err)
		}
	default:
		return nil, fmt.Errorf("failed to get target by scope set template, granularity(%s), not supported", scope.Granularity)
	}

	return targets, nil
}

func (h *Handler) getHostTargetByScopeSetTemplate(nCtx contextx.IContext, scope *types.ScopeSetTemplate) ([]*types.Target, error) {
	hosts, err := h.FindHostBySetTemplate(nCtx, scope.BizID, types.UnlimitedPage(), scope.SetTemplateIDs, scope.SetIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get target by scope set template: %w", err)
	}

	if len(hosts) == 0 || (len(scope.SetTemplateIDs) == 0 && len(scope.SetIDs) == 0) {
		return []*types.Target{}, nil
	}
	if err := h.fillHostTopoRelations(nCtx, hosts); err != nil {
		return nil, fmt.Errorf("failed to fill host topo relations: %w", err)
	}

	targets := convHostToTarget(hosts)
	hostModuleIDs := conv.SliceUnique(collectTargetModuleIDs(targets))
	modules, err := h.findModulesByIDs(nCtx, scope.BizID, hostModuleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to find set template modules: %w", err)
	}
	matchedModuleIDs := filterSetTemplateModuleIDs(modules, scope.SetTemplateIDs, scope.SetIDs)

	return filterTemplateHostTargetsByModuleIDs(targets, matchedModuleIDs), nil
}

func (h *Handler) getServiceTargetByScopeSetTemplate(nCtx contextx.IContext, scope *types.ScopeSetTemplate) ([]*types.Target, error) {
	executor := pageexecutor.NewPageExecutor[*ServiceInstanceDetailInfo](CCPageSizeLimit, ccQueryTimeout)

	moduleIDs, err := h.getModuleIDsBySetTemplateIDs(nCtx, scope.BizID, scope.SetTemplateIDs, scope.SetIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get module IDs by set template IDs: %w", err)
	}

	if len(moduleIDs) == 0 {
		return []*types.Target{}, nil
	}

	var allServiceInstances []*ServiceInstanceDetailInfo
	for _, moduleID := range moduleIDs {
		detailFn := h.buildListServiceInstanceDetailByModuleIDFn(scope.BizID, moduleID)
		result, err := executor.Execute(nCtx, types.UnlimitedPage(), detailFn)
		if err != nil {
			return nil, fmt.Errorf("failed to query service instances by module ID %d: %w", moduleID, err)
		}
		allServiceInstances = append(allServiceInstances, result.Items...)
	}

	if len(allServiceInstances) == 0 {
		return []*types.Target{}, nil
	}

	hostIDs := conv.SliceUnique(conv.SliceToSlice(allServiceInstances, func(inst *ServiceInstanceDetailInfo) int64 {
		return inst.BKHostID
	}))
	hostCond := &types.HostStaticExactCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: hostIDs,
		},
	}
	hosts, err := h.FindHostWithCondition(nCtx, types.UnlimitedPage(), hostCond)
	if err != nil {
		return nil, fmt.Errorf("failed to find hosts: %w", err)
	}

	targets, err := convServiceInstanceDetailToTarget(allServiceInstances, hosts)
	if err != nil {
		return nil, fmt.Errorf("failed to convert service instance detail to target: %w", err)
	}
	assignMatchedTopoRelationsByModuleID(targets, buildModuleMatchedTopoRelationsByModuleID(moduleIDs))

	return targets, nil
}

// GetTargetByScopeServiceTemplate get target by scope service template.
func (h *Handler) GetTargetByScopeServiceTemplate(nCtx contextx.IContext, scope *types.ScopeServiceTemplate) ([]*types.Target, error) {
	if nCtx == nil {
		return nil, fmt.Errorf("failed to get target by scope service template, nCtx is nil")
	}

	if scope == nil {
		return nil, fmt.Errorf("failed to get target by scope service template, scope is nil")
	}

	if err := scope.Validate(); err != nil {
		return nil, fmt.Errorf("failed to get target by scope service template: %w", err)
	}

	var (
		targets []*types.Target
		err     error
	)
	switch scope.Granularity {
	case types.TargetGranularityHost:
		targets, err = h.getHostTargetByScopeServiceTemplate(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope service template: %w", err)
		}
	case types.TargetGranularityServiceInstance:
		targets, err = h.getServiceTargetByScopeServiceTemplate(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope service template: %w", err)
		}
	default:
		return nil, fmt.Errorf("failed to get target by scope service template, granularity(%s), not supported", scope.Granularity)
	}

	return targets, nil
}

func (h *Handler) getHostTargetByScopeServiceTemplate(nCtx contextx.IContext, scope *types.ScopeServiceTemplate) ([]*types.Target, error) {
	hosts, err := h.FindHostByServiceTemplate(nCtx, scope.BizID, types.UnlimitedPage(), scope.ServiceTemplateIDs, scope.ModuleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get target by scope service template: %w", err)
	}

	if len(hosts) == 0 || (len(scope.ServiceTemplateIDs) == 0 && len(scope.ModuleIDs) == 0) {
		return []*types.Target{}, nil
	}
	if err := h.fillHostTopoRelations(nCtx, hosts); err != nil {
		return nil, fmt.Errorf("failed to fill host topo relations: %w", err)
	}

	targets := convHostToTarget(hosts)
	var matchedModuleIDs []int64
	if len(scope.ServiceTemplateIDs) == 0 {
		matchedModuleIDs = conv.SliceUnique(scope.ModuleIDs)
	} else {
		hostModuleIDs := conv.SliceUnique(collectTargetModuleIDs(targets))
		if len(scope.ModuleIDs) > 0 {
			hostModuleIDs = conv.SliceIntersect(hostModuleIDs, scope.ModuleIDs)
		}
		modules, err := h.findModulesByIDs(nCtx, scope.BizID, hostModuleIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to find service template modules: %w", err)
		}
		matchedModuleIDs = filterServiceTemplateModuleIDs(modules, scope.ServiceTemplateIDs, scope.ModuleIDs)
	}

	return filterTemplateHostTargetsByModuleIDs(targets, matchedModuleIDs), nil
}

func (h *Handler) getServiceTargetByScopeServiceTemplate(nCtx contextx.IContext, scope *types.ScopeServiceTemplate) ([]*types.Target, error) {
	executor := pageexecutor.NewPageExecutor[*ServiceInstanceDetailInfo](CCPageSizeLimit, ccQueryTimeout)

	moduleIDs, err := h.getModuleIDsByServiceTemplateIDs(nCtx, scope.BizID, scope.ServiceTemplateIDs, scope.ModuleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get module IDs by service template IDs: %w", err)
	}

	if len(moduleIDs) == 0 {
		return []*types.Target{}, nil
	}

	var allServiceInstances []*ServiceInstanceDetailInfo
	for _, moduleID := range moduleIDs {
		detailFn := h.buildListServiceInstanceDetailByModuleIDFn(scope.BizID, moduleID)
		result, err := executor.Execute(nCtx, types.UnlimitedPage(), detailFn)
		if err != nil {
			return nil, fmt.Errorf("failed to query service instances by module ID %d: %w", moduleID, err)
		}
		allServiceInstances = append(allServiceInstances, result.Items...)
	}

	if len(allServiceInstances) == 0 {
		return []*types.Target{}, nil
	}

	hostIDs := conv.SliceUnique(conv.SliceToSlice(allServiceInstances, func(inst *ServiceInstanceDetailInfo) int64 {
		return inst.BKHostID
	}))
	hostCond := &types.HostStaticExactCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: hostIDs,
		},
	}
	hosts, err := h.FindHostWithCondition(nCtx, types.UnlimitedPage(), hostCond)
	if err != nil {
		return nil, fmt.Errorf("failed to find hosts: %w", err)
	}

	targets, err := convServiceInstanceDetailToTarget(allServiceInstances, hosts)
	if err != nil {
		return nil, fmt.Errorf("failed to convert service instance detail to target: %w", err)
	}
	assignMatchedTopoRelationsByModuleID(targets, buildModuleMatchedTopoRelationsByModuleID(moduleIDs))

	return targets, nil
}

// GetTargetByScopeInstance get target by scope instance.
func (h *Handler) GetTargetByScopeInstance(nCtx contextx.IContext, scope *types.ScopeInstance) ([]*types.Target, error) {
	if nCtx == nil {
		return nil, fmt.Errorf("failed to get target by scope instance, nCtx is nil")
	}

	if scope == nil {
		return nil, fmt.Errorf("failed to get target by scope instance, scope is nil")
	}

	if err := scope.Validate(); err != nil {
		return nil, fmt.Errorf("failed to get target by scope instance: %w", err)
	}

	var (
		targets []*types.Target
		err     error
	)
	switch scope.Granularity {
	case types.TargetGranularityHost:
		targets, err = h.getHostTargetByScopeInstance(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope instance: %w", err)
		}
	case types.TargetGranularityServiceInstance:
		targets, err = h.getServiceTargetByScopeInstance(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope instance: %w", err)
		}
	default:
		return nil, fmt.Errorf("failed to get target by scope instance, granularity(%s), not supported", scope.Granularity)
	}

	return targets, nil
}

func (h *Handler) getServiceTargetByScopeInstance(nCtx contextx.IContext, scope *types.ScopeInstance) ([]*types.Target, error) {
	executor := pageexecutor.NewPageExecutor[*ServiceInstanceDetailInfo](CCPageSizeLimit, ccQueryTimeout)

	detailFn := h.buildListServiceInstanceDetailByServiceInstanceIDFn(scope.BizID, scope.InstanceIDs)

	detailResult, err := executor.Execute(nCtx, types.UnlimitedPage(), detailFn)
	if err != nil {
		return nil, fmt.Errorf("failed to list service instance detail: %w", err)
	}

	if len(detailResult.Items) == 0 {
		return []*types.Target{}, nil
	}

	hostIDs := conv.SliceUnique(conv.SliceToSlice(detailResult.Items, func(detail *ServiceInstanceDetailInfo) int64 {
		return detail.BKHostID
	}))

	hostCond := &types.HostStaticExactCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: hostIDs,
		},
	}

	if scope.BizID != CCNoBusinessID {
		hostCond.StaticExactInclude.BizID = append(hostCond.StaticExactInclude.BizID, scope.BizID)
	}

	hosts, err := h.FindHostWithCondition(nCtx, types.UnlimitedPage(), hostCond)
	if err != nil {
		return nil, fmt.Errorf("failed to find hosts: %w", err)
	}

	// Convert service instance details and hosts to targets
	targets, err := convServiceInstanceDetailToTarget(detailResult.Items, hosts)
	if err != nil {
		return nil, fmt.Errorf("failed to convert service instance detail to target: %w", err)
	}

	return targets, nil
}

func (h *Handler) getHostTargetByScopeInstance(nCtx contextx.IContext, scope *types.ScopeInstance) ([]*types.Target, error) {
	cond := &types.HostStaticExactCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			HostID: scope.InstanceIDs,
		},
	}

	if scope.BizID != CCNoBusinessID {
		cond.StaticExactInclude.BizID = append(cond.StaticExactInclude.BizID, scope.BizID)
	}

	hosts, err := h.FindHostWithCondition(nCtx, types.UnlimitedPage(), cond)
	if err != nil {
		return nil, fmt.Errorf("failed to get target by scope instance: %w", err)
	}

	targets := convHostToTarget(hosts)

	return targets, nil
}

// GetTargetByScopeTopo get target by scope topo.
func (h *Handler) GetTargetByScopeTopo(nCtx contextx.IContext, scope *types.ScopeTopo) ([]*types.Target, error) {
	if nCtx == nil {
		return nil, fmt.Errorf("failed to get target by scope topo, nCtx is nil")
	}

	if scope == nil {
		return nil, fmt.Errorf("failed to get target by scope topo, scope is nil")
	}

	if err := scope.Validate(); err != nil {
		return nil, fmt.Errorf("failed to get target by scope topo: %w", err)
	}

	var (
		targets []*types.Target
		err     error
	)
	switch scope.Granularity {
	case types.TargetGranularityHost:
		targets, err = h.getHostTargetByScopeTopo(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope topo: %w", err)
		}
	case types.TargetGranularityServiceInstance:
		targets, err = h.getServiceTargetByScopeTopo(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope topo: %w", err)
		}
	default:
		return nil, fmt.Errorf("failed to get target by scope topo, granularity(%s), not supported", scope.Granularity)
	}

	return targets, nil
}

func (h *Handler) getHostTargetByScopeTopo(nCtx contextx.IContext, scope *types.ScopeTopo) ([]*types.Target, error) {
	hosts, err := h.FindHostByTopo(nCtx, scope.BizID, scope.Paths...)
	if err != nil {
		return nil, fmt.Errorf("failed to get target by scope topo: %w", err)
	}

	// notice: hosts from FindHostByTopo carry no topo relations; fill them so the matched
	// scope nodes can be derived from the host modules, same semantics as the service path.
	if err := h.fillHostTopoRelations(nCtx, hosts); err != nil {
		return nil, fmt.Errorf("failed to fill host topo relations: %w", err)
	}

	targets := convHostToTarget(hosts)

	moduleIDs := collectTargetModuleIDs(targets)
	relationsByModuleID, err := h.getMatchedTopoRelationsByModuleID(nCtx, scope.BizID, moduleIDs, scope.Paths)
	if err != nil {
		return nil, fmt.Errorf("failed to get matched topo relations by module ID: %w", err)
	}

	return withMatchedTopoRelationsByHostTopo(targets, relationsByModuleID), nil
}

// nolint: gocognit
func (h *Handler) getServiceTargetByScopeTopo(nCtx contextx.IContext, scope *types.ScopeTopo) ([]*types.Target, error) {
	executor := pageexecutor.NewPageExecutor[*ServiceInstanceDetailInfo](CCPageSizeLimit, ccQueryTimeout)

	// Separate module nodes from other nodes
	moduleNodes := make([]*types.ScopeTopoNode, 0)
	otherNodes := make([]*types.ScopeTopoNode, 0)
	for _, path := range scope.Paths {
		if path.TopoObjID == TopoNodeObjIDModule {
			moduleNodes = append(moduleNodes, path)
		} else {
			otherNodes = append(otherNodes, path)
		}
	}

	var allServiceInstances []*ServiceInstanceDetailInfo
	var allHosts []*types.Host

	// Strategy 1: Query service instances directly by module ID (more efficient)
	if len(moduleNodes) > 0 {
		moduleIDs := conv.SliceToSlice(moduleNodes, func(node *types.ScopeTopoNode) int64 {
			return node.TopoInstID
		})
		moduleIDs = conv.SliceUnique(moduleIDs)

		// Query each module separately
		for _, moduleID := range moduleIDs {
			detailFn := h.buildListServiceInstanceDetailByModuleIDFn(scope.BizID, moduleID)
			result, err := executor.Execute(nCtx, types.UnlimitedPage(), detailFn)
			if err != nil {
				return nil, fmt.Errorf("failed to query service instances by module ID %d: %w", moduleID, err)
			}
			allServiceInstances = append(allServiceInstances, result.Items...)
		}

		// Get hosts for these service instances
		if len(allServiceInstances) > 0 {
			hostIDs := conv.SliceUnique(conv.SliceToSlice(allServiceInstances, func(inst *ServiceInstanceDetailInfo) int64 {
				return inst.BKHostID
			}))
			hostCond := &types.HostStaticExactCondition{
				StaticExactInclude: &types.HostStaticExactFields{
					HostID: hostIDs,
				},
			}
			hosts, err := h.FindHostWithCondition(nCtx, types.UnlimitedPage(), hostCond)
			if err != nil {
				return nil, fmt.Errorf("failed to find hosts: %w", err)
			}
			allHosts = append(allHosts, hosts...)
		}
	}

	// Strategy 2: Query service instances by host IDs (for non-module nodes)
	if len(otherNodes) > 0 {
		hosts, err := h.FindHostByTopo(nCtx, scope.BizID, otherNodes...)
		if err != nil {
			return nil, fmt.Errorf("failed to find hosts by topo: %w", err)
		}

		if len(hosts) > 0 {
			hostIDs := conv.SliceUnique(conv.SliceToSlice(hosts, func(host *types.Host) int64 {
				return host.HostID
			}))

			detailFn := h.buildListServiceInstanceDetailByHostFn(scope.BizID, hostIDs)
			result, err := executor.Execute(nCtx, types.UnlimitedPage(), detailFn)
			if err != nil {
				return nil, fmt.Errorf("failed to list service instance detail: %w", err)
			}
			allServiceInstances = append(allServiceInstances, result.Items...)
			allHosts = append(allHosts, hosts...)
		}
	}

	if len(allServiceInstances) == 0 {
		return []*types.Target{}, nil
	}

	// Deduplicate hosts by host ID using conv package
	// Extract unique host IDs first
	uniqueHostIDs := conv.SliceUnique(conv.SliceToSlice(allHosts, func(host *types.Host) int64 {
		return host.HostID
	}))

	// Build host map for fast lookup (keep first occurrence)
	hostMap := make(map[int64]*types.Host, len(uniqueHostIDs))
	for _, host := range allHosts {
		if _, exists := hostMap[host.HostID]; !exists {
			hostMap[host.HostID] = host
		}
	}

	// Filter hosts by unique host IDs using conv package
	uniqueHosts := conv.SliceToSlice(uniqueHostIDs, func(hostID int64) *types.Host {
		return hostMap[hostID]
	})

	// Convert service instance details and hosts to targets
	targets, err := convServiceInstanceDetailToTarget(allServiceInstances, uniqueHosts)
	if err != nil {
		return nil, fmt.Errorf("failed to convert service instance detail to target: %w", err)
	}
	moduleIDs := conv.SliceUnique(conv.SliceToSlice(allServiceInstances, func(inst *ServiceInstanceDetailInfo) int64 {
		return inst.BKModuleID
	}))
	relationsByModuleID, err := h.getMatchedTopoRelationsByModuleID(nCtx, scope.BizID, moduleIDs, scope.Paths)
	if err != nil {
		return nil, fmt.Errorf("failed to get matched topo relations by module ID: %w", err)
	}
	assignMatchedTopoRelationsByModuleID(targets, relationsByModuleID)
	if !scopeTopoHasHostNode(scope.Paths) {
		targets = filterTargetsWithMatchedTopoRelations(targets)
	}

	return targets, nil
}

// GetTargetByScopeDynamicGroup get target by scope dynamic group.
func (h *Handler) GetTargetByScopeDynamicGroup(nCtx contextx.IContext, scope *types.ScopeDynamicGroup) ([]*types.Target, error) {
	if nCtx == nil {
		return nil, fmt.Errorf("failed to get target by scope dynamic group, nCtx is nil")
	}

	if scope == nil {
		return nil, fmt.Errorf("failed to get target by scope dynamic group, scope is nil")
	}

	if err := scope.Validate(); err != nil {
		return nil, fmt.Errorf("failed to get target by scope dynamic group: %w", err)
	}

	var (
		targets []*types.Target
		err     error
	)

	switch scope.Granularity {
	case types.TargetGranularityHost:
		targets, err = h.getHostTargetByScopeDynamicGroup(nCtx, scope)
		if err != nil {
			return nil, fmt.Errorf("failed to get target by scope dynamic group: %w", err)
		}
	default:
		return nil, fmt.Errorf("failed to get target by scope dynamic group, granularity(%s), not supported", scope.Granularity)
	}

	return targets, nil
}

func (h *Handler) getHostTargetByScopeDynamicGroup(nCtx contextx.IContext, scope *types.ScopeDynamicGroup) ([]*types.Target, error) {
	hosts, err := h.FindHostByDynamicGroup(nCtx, scope.BizID, scope.DynamicGroupIDs, types.UnlimitedPage())
	if err != nil {
		return nil, fmt.Errorf("failed to get target by scope dynamic group: %w", err)
	}

	if err := h.fillHostTopoRelations(nCtx, hosts); err != nil {
		return nil, fmt.Errorf("failed to fill host topo relations: %w", err)
	}

	targets := convHostToTarget(hosts)
	moduleIDs := collectTargetModuleIDs(targets)
	relationsByModuleID := buildModuleMatchedTopoRelationsByModuleID(moduleIDs)

	return withMatchedTopoRelationsByHostTopo(targets, relationsByModuleID), nil
}

// collectTargetModuleIDs collects the module IDs of host targets.
func collectTargetModuleIDs(targets []*types.Target) []int64 {
	moduleIDs := make([]int64, 0, len(targets))
	for _, target := range targets {
		if target == nil || target.Host.Static == nil {
			continue
		}
		for _, topo := range target.Host.Static.Topo {
			if topo == nil {
				continue
			}
			moduleIDs = append(moduleIDs, topo.ModuleID)
		}
	}

	return moduleIDs
}

func (h *Handler) buildListServiceInstanceDetailByHostFn(bizID int64, hostIDs []int64,
) func(contextx.IContext, types.Page) ([]*ServiceInstanceDetailInfo, error) {

	return func(nCtx contextx.IContext, p types.Page) ([]*ServiceInstanceDetailInfo, error) {
		req := &ListServiceInstanceDetailReq{
			BKBizID:    bizID,
			BKHostList: hostIDs,
			Page: Page{
				Start: p.Offset,
				Limit: p.Limit,
				Sort:  p.Sort,
			},
		}

		detailResp, err := h.cli.listServiceInstanceDetail(nCtx, req)
		if err != nil {
			return nil, err
		}

		return detailResp.Info, nil
	}
}

func (h *Handler) buildListServiceInstanceDetailByServiceInstanceIDFn(bizID int64, serviceInstanceIDs []int64,
) func(contextx.IContext, types.Page) ([]*ServiceInstanceDetailInfo, error) {

	return func(nCtx contextx.IContext, p types.Page) ([]*ServiceInstanceDetailInfo, error) {
		req := &ListServiceInstanceDetailReq{
			BKBizID:            bizID,
			ServiceInstanceIDs: serviceInstanceIDs,
			Page: Page{
				Start: p.Offset,
				Limit: p.Limit,
				Sort:  p.Sort,
			},
		}

		detailResp, err := h.cli.listServiceInstanceDetail(nCtx, req)
		if err != nil {
			return nil, err
		}

		return detailResp.Info, nil
	}
}

// buildListServiceInstanceDetailByModuleIDFn builds a function to query service instances by module ID.
func (h *Handler) buildListServiceInstanceDetailByModuleIDFn(bizID int64, moduleID int64,
) func(contextx.IContext, types.Page) ([]*ServiceInstanceDetailInfo, error) {

	return func(nCtx contextx.IContext, p types.Page) ([]*ServiceInstanceDetailInfo, error) {
		req := &ListServiceInstanceDetailReq{
			BKBizID:    bizID,
			BKModuleID: moduleID,
			Page: Page{
				Start: p.Offset,
				Limit: p.Limit,
				Sort:  p.Sort,
			},
		}

		detailResp, err := h.cli.listServiceInstanceDetail(nCtx, req)
		if err != nil {
			return nil, err
		}

		return detailResp.Info, nil
	}
}

func (h *Handler) findModulesByIDs(nCtx contextx.IContext, bizID int64, moduleIDs []int64) ([]*ModuleInfo, error) {
	result, err := batchexecutor.Collect(nCtx, moduleIDs,
		func(nCtx contextx.IContext, ids []int64) ([]*ModuleInfo, error) {
			resp, err := h.cli.findModuleBatch(nCtx, &FindModuleBatchReq{
				BKBizID: bizID,
				BKIDs:   ids,
				Fields: []string{
					string(ccFieldBKModuleID), string(ccFieldBKSetID),
					string(ccFieldServiceTemplateID), string(ccFieldSetTemplateID),
				},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to find module batch: %w", err)
			}
			if resp == nil {
				return []*ModuleInfo{}, nil
			}

			return *resp, nil
		},
		batchexecutor.WithBatchSize(CCModuleIDBatchSize),
		batchexecutor.WithTimeout(ccQueryTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to collect modules: %w", err)
	}

	return result.Items, nil
}

func filterTemplateHostTargetsByModuleIDs(targets []*types.Target, matchedModuleIDs []int64) []*types.Target {
	if len(matchedModuleIDs) == 0 {
		return []*types.Target{}
	}

	relationsByModuleID := buildModuleMatchedTopoRelationsByModuleID(matchedModuleIDs)
	matchedTargets := filterTargetsWithMatchedTopoRelations(withMatchedTopoRelationsByHostTopo(targets, relationsByModuleID))
	for _, target := range matchedTargets {
		slices.SortFunc(target.MatchedTopoRelations, func(a, b types.TargetMatchedTopoRelation) int {
			return cmp.Compare(a.TopoInstID, b.TopoInstID)
		})
	}

	return matchedTargets
}

// getModuleIDsByServiceTemplateIDs gets module IDs by service template IDs.
func (h *Handler) getModuleIDsByServiceTemplateIDs(
	nCtx contextx.IContext,
	bizID int64,
	serviceTemplateIDs []int64,
	moduleIDs []int64,
) ([]int64, error) {

	if len(serviceTemplateIDs) == 0 {
		if len(moduleIDs) == 0 {
			return []int64{}, nil
		}

		return conv.SliceUnique(moduleIDs), nil
	}

	allModules, err := h.searchAllModules(nCtx, bizID)
	if err != nil {
		return nil, fmt.Errorf("failed to search all modules: %w", err)
	}

	return filterServiceTemplateModuleIDs(allModules, serviceTemplateIDs, moduleIDs), nil
}

func filterServiceTemplateModuleIDs(modules []*ModuleInfo, serviceTemplateIDs, moduleIDs []int64) []int64 {
	templateIDSet := buildInt64Set(serviceTemplateIDs)
	matched := make([]int64, 0)
	for _, module := range modules {
		if module == nil || module.ServiceTemplateID <= CCInvalidID {
			continue
		}
		if _, ok := templateIDSet[module.ServiceTemplateID]; ok {
			matched = append(matched, module.BKModuleID)
		}
	}
	if len(moduleIDs) > 0 {
		return conv.SliceIntersect(matched, moduleIDs)
	}

	return conv.SliceUnique(matched)
}

// getModuleIDsBySetTemplateIDs gets module IDs by set template IDs.
func (h *Handler) getModuleIDsBySetTemplateIDs(
	nCtx contextx.IContext,
	bizID int64,
	setTemplateIDs []int64,
	setIDs []int64,
) ([]int64, error) {

	if len(setTemplateIDs) == 0 && len(setIDs) == 0 {
		return []int64{}, nil
	}

	allModules, err := h.searchAllModules(nCtx, bizID)
	if err != nil {
		return nil, fmt.Errorf("failed to search all modules: %w", err)
	}

	return filterSetTemplateModuleIDs(allModules, setTemplateIDs, setIDs), nil
}

func filterSetTemplateModuleIDs(modules []*ModuleInfo, setTemplateIDs, setIDs []int64) []int64 {
	templateIDSet := buildInt64Set(setTemplateIDs)
	setIDSet := buildInt64Set(setIDs)

	// Filter modules matching set_template_id
	moduleIDs := make([]int64, 0)
	for _, module := range modules {
		if module == nil {
			continue
		}
		if len(templateIDSet) > 0 {
			if module.SetTemplateID <= CCInvalidID {
				continue
			}
			if _, exists := templateIDSet[module.SetTemplateID]; !exists {
				continue
			}
		}
		if len(setIDSet) > 0 {
			if _, exists := setIDSet[module.BKSetID]; !exists {
				continue
			}
		}

		moduleIDs = append(moduleIDs, module.BKModuleID)
	}

	return conv.SliceUnique(moduleIDs)
}

// searchAllModules searches all modules in a business.
func (h *Handler) searchAllModules(nCtx contextx.IContext, bizID int64) ([]*ModuleInfo, error) {
	// Create executors at function start for reuse
	setExecutor := pageexecutor.NewPageExecutor[*SetInfo](CCPageSizeLimit, ccQueryTimeout)

	setFn := func(nCtx contextx.IContext, p types.Page) ([]*SetInfo, error) {
		req := &SearchSetReq{
			BKBizID: bizID,
			Page: Page{
				Start: p.Offset,
				Limit: p.Limit,
				Sort:  p.Sort,
			},
		}
		resp, err := h.cli.searchSet(nCtx, req)
		if err != nil {
			return nil, err
		}

		return resp.Info, nil
	}

	setResult, err := setExecutor.Execute(nCtx, types.UnlimitedPage(), setFn)
	if err != nil {
		return nil, fmt.Errorf("failed to search sets: %w", err)
	}

	if len(setResult.Items) == 0 {
		return []*ModuleInfo{}, nil
	}

	allModules := make([]*ModuleInfo, 0)
	moduleExecutor := pageexecutor.NewPageExecutor[*ModuleInfo](CCPageSizeLimit, ccQueryTimeout)
	for _, set := range setResult.Items {
		moduleFn := func(nCtx contextx.IContext, p types.Page) ([]*ModuleInfo, error) {
			req := &SearchModuleReq{
				BKBizID: bizID,
				BKSetID: set.BKSetID,
				Page: Page{
					Start: p.Offset,
					Limit: p.Limit,
					Sort:  p.Sort,
				},
			}
			resp, err := h.cli.searchModule(nCtx, req)
			if err != nil {
				return nil, err
			}

			return resp.Info, nil
		}

		moduleResult, err := moduleExecutor.Execute(nCtx, types.UnlimitedPage(), moduleFn)
		if err != nil {
			return nil, fmt.Errorf("failed to search modules for set %d: %w", set.BKSetID, err)
		}
		allModules = append(allModules, moduleResult.Items...)
	}

	return allModules, nil
}

func buildInt64Set(values []int64) map[int64]struct{} {
	set := make(map[int64]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}

	return set
}

func buildModuleMatchedTopoRelationsByModuleID(moduleIDs []int64) map[int64][]types.TargetMatchedTopoRelation {
	uniqueModuleIDs := conv.SliceUnique(moduleIDs)
	relationsByModuleID := make(map[int64][]types.TargetMatchedTopoRelation, len(uniqueModuleIDs))
	for _, moduleID := range uniqueModuleIDs {
		relationsByModuleID[moduleID] = []types.TargetMatchedTopoRelation{
			{TopoObjID: TopoNodeObjIDModule, TopoInstID: moduleID},
		}
	}

	return relationsByModuleID
}

func (h *Handler) getMatchedTopoRelationsByModuleID(
	nCtx contextx.IContext,
	bizID int64,
	moduleIDs []int64,
	topoNodes []*types.ScopeTopoNode,
) (map[int64][]types.TargetMatchedTopoRelation, error) {

	uniqueModuleIDs := conv.SliceUnique(moduleIDs)
	relationsByModuleID := make(map[int64][]types.TargetMatchedTopoRelation, len(uniqueModuleIDs))
	if len(uniqueModuleIDs) == 0 || len(topoNodes) == 0 {
		return relationsByModuleID, nil
	}

	pathReqNodes := conv.SliceToSlice(uniqueModuleIDs, func(moduleID int64) *Node {
		return &Node{BKObjID: TopoNodeObjIDModule, BKInstID: moduleID}
	})
	pathResp, err := h.cli.findTopoNodePaths(nCtx, &FindTopoNodePathsReq{
		BKBizID: bizID,
		BKNodes: pathReqNodes,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find topo node paths: %w", err)
	}

	pathsByModuleID := make(map[int64][][]*Node, len(uniqueModuleIDs))
	if pathResp == nil {
		return relationsByModuleID, nil
	}
	for _, nodePaths := range *pathResp {
		if nodePaths == nil || nodePaths.BKObjID != TopoNodeObjIDModule {
			continue
		}
		pathsByModuleID[nodePaths.BKInstID] = nodePaths.BKPaths
	}

	for _, moduleID := range uniqueModuleIDs {
		for _, topoNode := range topoNodes {
			if !topoNodeMatchesModulePaths(bizID, moduleID, pathsByModuleID[moduleID], topoNode) {
				continue
			}

			relationsByModuleID[moduleID] = append(relationsByModuleID[moduleID], types.TargetMatchedTopoRelation{
				TopoObjID:  topoNode.TopoObjID,
				TopoInstID: topoNode.TopoInstID,
			})
		}
	}

	return relationsByModuleID, nil
}

func topoNodeMatchesModulePaths(
	bizID int64,
	moduleID int64,
	modulePaths [][]*Node,
	topoNode *types.ScopeTopoNode,
) bool {

	if topoNode == nil {
		return false
	}

	if topoNode.TopoObjID == TopoNodeObjIDBiz {
		return topoNode.TopoInstID == bizID
	}
	if topoNode.TopoObjID == TopoNodeObjIDModule {
		return topoNode.TopoInstID == moduleID
	}

	for _, modulePath := range modulePaths {
		for _, pathNode := range modulePath {
			if pathNode == nil {
				continue
			}
			if pathNode.BKObjID == topoNode.TopoObjID && pathNode.BKInstID == topoNode.TopoInstID {
				return true
			}
		}
	}

	return false
}

func assignMatchedTopoRelationsByModuleID(
	targets []*types.Target,
	relationsByModuleID map[int64][]types.TargetMatchedTopoRelation,
) {

	for _, target := range targets {
		if target == nil {
			continue
		}

		relations := relationsByModuleID[target.ServiceInstance.ModuleID]
		if len(relations) == 0 {
			continue
		}

		target.MatchedTopoRelations = append([]types.TargetMatchedTopoRelation(nil), relations...)
	}
}

// withMatchedTopoRelationsByHostTopo returns copies of the host targets carrying the matched
// topo relations unioned from every module the host belongs to. The input targets are not modified.
func withMatchedTopoRelationsByHostTopo(targets []*types.Target, relationsByModuleID map[int64][]types.TargetMatchedTopoRelation) []*types.Target {
	matchedTargets := make([]*types.Target, 0, len(targets))
	for _, target := range targets {
		if target == nil {
			continue
		}

		matchedTarget := *target
		matchedTargets = append(matchedTargets, &matchedTarget)
		if target.Host.Static == nil {
			continue
		}

		var relations []types.TargetMatchedTopoRelation
		// notice: dedup via seen+append instead of a map flatten to keep first-seen order deterministic.
		seen := make(map[types.TargetMatchedTopoRelation]struct{})
		for _, topo := range target.Host.Static.Topo {
			if topo == nil {
				continue
			}
			for _, relation := range relationsByModuleID[topo.ModuleID] {
				if _, ok := seen[relation]; ok {
					continue
				}
				seen[relation] = struct{}{}
				relations = append(relations, relation)
			}
		}
		if len(relations) > 0 {
			matchedTarget.MatchedTopoRelations = relations
		}
	}

	return matchedTargets
}

func scopeTopoHasHostNode(topoNodes []*types.ScopeTopoNode) bool {
	for _, topoNode := range topoNodes {
		if topoNode != nil && topoNode.TopoObjID == TopoNodeObjIDHost {
			return true
		}
	}

	return false
}

func filterTargetsWithMatchedTopoRelations(targets []*types.Target) []*types.Target {
	filteredTargets := make([]*types.Target, 0, len(targets))
	for _, target := range targets {
		if target == nil || len(target.MatchedTopoRelations) == 0 {
			continue
		}

		filteredTargets = append(filteredTargets, target)
	}

	return filteredTargets
}

func convHostToTarget(hosts []*types.Host) []*types.Target {
	targets := make([]*types.Target, len(hosts))
	for idx := range hosts {
		targets[idx] = &types.Target{
			Host: *hosts[idx],
		}
	}

	return targets
}

// convServiceInstanceDetailToTypes converts a service instance detail to the domain service instance.
func convServiceInstanceDetailToTypes(detail *ServiceInstanceDetailInfo) *types.ServiceInstance {
	return &types.ServiceInstance{
		ID:                detail.ID,
		Name:              detail.Name,
		Labels:            detail.Labels,
		Processes:         convServiceInstanceProcessesToTypes(detail),
		BizID:             detail.BKBizID,
		HostID:            detail.BKHostID,
		ModuleID:          detail.BKModuleID,
		ServiceTemplateID: detail.ServiceTemplateID,
		ServiceCategoryID: detail.ServiceCategoryID,
	}
}

func convServiceInstanceDetailToTarget(
	serviceInstanceDetails []*ServiceInstanceDetailInfo,
	hosts []*types.Host,
) ([]*types.Target, error) {

	hostMap, err := conv.SliceToMap(hosts, func(host *types.Host) int64 {
		return host.HostID
	})
	if err != nil {
		return nil, fmt.Errorf("failed to build host map: %w", err)
	}

	targets := make([]*types.Target, 0, len(serviceInstanceDetails))
	for _, detail := range serviceInstanceDetails {
		host, ok := hostMap[detail.BKHostID]
		if !ok {
			return nil, fmt.Errorf("host not found for service instance detail, host_id(%d), service_instance_id(%d)",
				detail.BKHostID, detail.ID)
		}

		targets = append(targets, &types.Target{
			Host:            *host,
			ServiceInstance: *convServiceInstanceDetailToTypes(detail),
		})
	}

	return targets, nil
}

func convServiceInstanceProcessesToTypes(detail *ServiceInstanceDetailInfo) map[string]types.ServiceInstanceProcess {
	processes := make(map[string]types.ServiceInstanceProcess, len(detail.ProcessInstances))
	for _, processInstance := range detail.ProcessInstances {
		process := processInstance.Process
		processes[process.BKProcessName] = types.ServiceInstanceProcess{
			AutoStart:         process.AutoStart,
			BizID:             process.BKBizID,
			FuncName:          process.BKFuncName,
			ProcessID:         process.BKProcessID,
			ProcessTemplateID: processInstance.Relation.ProcessTemplateID,
			ProcessName:       process.BKProcessName,
			StartParamRegex:   process.BKStartParamRegex,
			SupplierAccount:   process.BKSupplierAccount,
			CreateTime:        process.CreateTime,
			LastTime:          process.LastTime,
			Description:       process.Description,
			FaceStopCmd:       process.FaceStopCMD,
			PidFile:           process.PidFile,
			Priority:          process.Priority,
			ProcNum:           process.ProcNum,
			ReloadCmd:         process.ReloadCMD,
			RestartCmd:        process.RestartCMD,
			StartCmd:          process.StartCMD,
			StopCmd:           process.StopCMD,
			Timeout:           process.Timeout,
			User:              process.User,
			WorkPath:          process.WorkPath,
			CreateAt:          process.BKCreateAt,
			CreateBy:          process.BKCreateBy,
			UpdateAt:          process.BKUpdateAt,
			UpdateBy:          process.BKUpdateBy,
			BindInfo:          convServiceInstanceProcessBindInfoToTypes(process.BindInfo),
		}
	}

	return processes
}

func convServiceInstanceProcessBindInfoToTypes(
	bindInfo []struct {
		Enable        bool   `json:"enable"`
		IP            string `json:"ip"`
		Port          string `json:"port"`
		Protocol      string `json:"protocol"`
		TemplateRowID int64  `json:"template_row_id"`
	},
) []types.ServiceInstanceProcessBindInfo {

	return conv.SliceToSlice(bindInfo, func(info struct {
		Enable        bool   `json:"enable"`
		IP            string `json:"ip"`
		Port          string `json:"port"`
		Protocol      string `json:"protocol"`
		TemplateRowID int64  `json:"template_row_id"`
	}) types.ServiceInstanceProcessBindInfo {

		return types.ServiceInstanceProcessBindInfo{
			Enable:        info.Enable,
			IP:            info.IP,
			Port:          info.Port,
			Protocol:      info.Protocol,
			TemplateRowID: info.TemplateRowID,
		}
	})
}
