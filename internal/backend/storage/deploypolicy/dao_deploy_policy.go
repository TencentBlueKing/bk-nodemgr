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
	"errors"
	"fmt"
	"reflect"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	daoDeployPolicy "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (s *Storage) createDeployPolicy(nCtx contextx.IContext, deployPolicy *types.DeployPolicy) (int64, error) {
	if nCtx == nil {
		return -1, base.ErrInvalidContext()
	}

	if deployPolicy == nil {
		return -1, base.ErrInvalidParam(errors.New("deploy policy is nil"))
	}

	index, err := compositeSpecIndex(deployPolicy.Specs)
	if err != nil {
		return -1, fmt.Errorf("%w: %w", ErrInvalidDeploySpecs, err)
	}
	if index >= 0 && deployPolicy.EnsureAbsent {
		return -1, fmt.Errorf("%w: ensure_absent is not supported for composite specs", ErrInvalidDeploySpecs)
	}

	deployPolicyID, err := s.daoDeployPolicy.Create(nCtx, deployPolicy)
	if err != nil {
		return -1, fmt.Errorf("failed to create deploy policy: %w", err)
	}

	return deployPolicyID, nil
}

func (s *Storage) countDeployPolicies(nCtx contextx.IContext, condition *types.DeployPolicyCondition) (int64, error) {
	if nCtx == nil {
		return 0, base.ErrInvalidContext()
	}

	optFns := make([]daoDeployPolicy.OptFn, 0)
	if condition != nil {
		optFns = append(optFns, convDeployPolicyConditionsToOptions(condition)...)
	}

	total, err := s.daoDeployPolicy.Count(nCtx, optFns...)
	if err != nil {
		return 0, fmt.Errorf("failed to count deploy policies: %w", err)
	}

	return total, nil
}

func (s *Storage) listDeployPolicies(nCtx contextx.IContext, page types.Page, condition *types.DeployPolicyCondition) (
	[]*types.DeployPolicy, int64, error) {

	if nCtx == nil {
		return nil, 0, base.ErrInvalidContext()
	}

	optFns := make([]daoDeployPolicy.OptFn, 0)
	if condition != nil {
		optFns = append(optFns, convDeployPolicyConditionsToOptions(condition)...)
	}

	deployPolicies, total, err := s.daoDeployPolicy.List(nCtx, page, optFns...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list deploy policies: %w", err)
	}

	return deployPolicies, total, nil
}

func (s *Storage) distinctDeployPolicy(nCtx contextx.IContext, request types.DeployPolicyDistinctRequest,
	condition *types.DeployPolicyCondition) (*types.DeployPolicyDistinctResult, error) {

	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	opts := convDeployPolicyConditionsToOptions(condition)
	result := &types.DeployPolicyDistinctResult{
		DsuID: make([]int64, 0), Enabled: make([]bool, 0), Operator: make([]string, 0),
	}
	var err error
	if request.DsuID {
		result.DsuID, err = s.daoDeployPolicy.DistinctDsuID(nCtx, opts...)
		if err != nil {
			return nil, fmt.Errorf("failed to distinct deploy policy dsu IDs: %w", err)
		}
	}
	if request.Enabled {
		result.Enabled, err = s.daoDeployPolicy.DistinctEnabled(nCtx, opts...)
		if err != nil {
			return nil, fmt.Errorf("failed to distinct deploy policy enabled states: %w", err)
		}
	}
	if request.Operator {
		result.Operator, err = s.daoDeployPolicy.DistinctOperator(nCtx, opts...)
		if err != nil {
			return nil, fmt.Errorf("failed to distinct deploy policy operators: %w", err)
		}
	}

	return result, nil
}

func (s *Storage) getDeployPolicyByID(nCtx contextx.IContext, deployPolicyID int64) (*types.DeployPolicy, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	deployPolicy, err := s.daoDeployPolicy.Get(nCtx, daoDeployPolicy.WithDeployPolicyID(deployPolicyID))
	if err != nil {
		return nil, fmt.Errorf("failed to get deploy policy: %w", err)
	}

	return deployPolicy, nil
}

func (s *Storage) updateDeployPolicyFields(nCtx contextx.IContext, fields types.DeployPolicyFields, deployPolicy ...*types.DeployPolicy) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if len(deployPolicy) == 0 {
		return base.ErrInvalidParam(errors.New("deploy policy list is empty"))
	}

	if fields.Specs || fields.Scopes || fields.EnsureAbsent {
		if err := s.validateCompositeUpdates(nCtx, fields, deployPolicy); err != nil {
			return fmt.Errorf("failed to validate deploy policy updates: %w", err)
		}
	}

	if err := s.daoDeployPolicy.UpdateFields(nCtx, fields, deployPolicy...); err != nil {
		return fmt.Errorf("failed to update deploy policy fields: %w", err)
	}

	return nil
}

// Validate the whole batch against tenant-scoped declarations before writing any selected fields.
func (s *Storage) validateCompositeUpdates(nCtx contextx.IContext, fields types.DeployPolicyFields, policies []*types.DeployPolicy) error {
	ids := make([]int64, 0, len(policies))
	for _, policy := range policies {
		if policy == nil {
			return base.ErrInvalidItemInParamList()
		}
		ids = append(ids, policy.DeployPolicyID)
	}
	stored, _, err := s.daoDeployPolicy.List(nCtx, types.UnlimitedPage(), daoDeployPolicy.WithDeployPolicyID(ids...))
	if err != nil {
		return fmt.Errorf("failed to load current policies: %w", err)
	}
	byID := make(map[int64]*types.DeployPolicy, len(stored))
	for _, policy := range stored {
		byID[policy.DeployPolicyID] = policy
	}
	for _, policy := range policies {
		current := byID[policy.DeployPolicyID]
		if current == nil {
			// Preserve the DAO's no-op for missing policies.
			continue
		}
		if err := validateCompositeUpdate(current, policy, fields); err != nil {
			return fmt.Errorf("%w for deploy_policy_id %d: %w", ErrInvalidDeploySpecs, policy.DeployPolicyID, err)
		}
	}

	return nil
}

// compositeSpecIndex returns -1 for ordinary policies. Only the listed plugin declarations conflict.
func compositeSpecIndex(specs []*types.DeploySpec) (int, error) {
	index, other := -1, -1
	for i, spec := range specs {
		if spec == nil {
			return -1, fmt.Errorf("specs[%d] is required", i)
		}
		switch spec.Type() {
		case types.DeploySpecTypeSpecifyAgent, types.DeploySpecTypeSpecifyProxy:
			continue
		case types.DeploySpecTypeSpecifyPluginPkgAndApplySubConfig:
			if index >= 0 {
				return -1, fmt.Errorf("duplicate composite specs[%d] and specs[%d]", index, i)
			}
			index = i
		case types.DeploySpecTypeSpecifyPlugin, types.DeploySpecTypeSpecifyPluginPkg,
			types.DeploySpecTypeProjectPluginPkgToHosts, types.DeploySpecTypeSpecifyPluginSubConfig,
			types.DeploySpecTypeSpecifyPluginSubConfigTemplate, types.DeploySpecTypeProjectPluginConfigTemplateToHosts:
			other = i
		}
	}
	if index >= 0 && other >= 0 {
		return -1, fmt.Errorf("composite specs[%d] conflicts with specs[%d].type %s", index, other, specs[other].Type())
	}

	return index, nil
}

func validateCompositeUpdate(current, next *types.DeployPolicy, fields types.DeployPolicyFields) error {
	index, err := compositeSpecIndex(current.Specs)
	if err != nil {
		return fmt.Errorf("invalid stored specs: %w", err)
	}
	if fields.Specs {
		after, err := compositeSpecIndex(next.Specs)
		if err != nil {
			return err
		}
		if index != after {
			return fmt.Errorf("cannot add, remove or move a composite spec (type at index %d -> %d)", index, after)
		}
	}
	if index < 0 {
		return nil
	}
	if fields.EnsureAbsent && next.EnsureAbsent {
		return errors.New("ensure_absent is not supported for composite specs")
	}
	if fields.Scopes && !retainsCompositeScopes(current.Scopes, next.Scopes) {
		return errors.New("cannot remove or replace composite scopes before config cleanup is supported")
	}
	if !fields.Specs {
		return nil
	}
	before, err := current.Specs[index].GetSpecifyPluginPkgAndApplySubConfigParam()
	if err != nil {
		return fmt.Errorf("invalid stored specs[%d]: %w", index, err)
	}
	after, err := next.Specs[index].GetSpecifyPluginPkgAndApplySubConfigParam()
	if err != nil {
		return fmt.Errorf("invalid specs[%d]: %w", index, err)
	}

	return validateCompositeParams(*before, *after)
}

// Clear only editable fields on copies so future fields remain immutable by default.
func validateCompositeParams(before, after types.SpecifyPluginPkgAndApplySubConfigParam) error {
	oldTarget, newTarget := *before.ApplyPluginSubConfig, *after.ApplyPluginSubConfig
	before.Version, before.CustomConfigContext, before.ApplyPluginSubConfig = "", nil, nil
	after.Version, after.CustomConfigContext, after.ApplyPluginSubConfig = "", nil, nil
	if !reflect.DeepEqual(before, after) {
		return errors.New("plugin_pkg_name cannot be changed")
	}
	templates := make(map[string]struct{}, len(newTarget.ConfigFilesDetail))
	for _, detail := range newTarget.ConfigFilesDetail {
		templates[detail.TemplateName] = struct{}{}
	}
	for _, detail := range oldTarget.ConfigFilesDetail {
		if _, ok := templates[detail.TemplateName]; !ok {
			return fmt.Errorf("cannot remove config_files_detail template %q before config cleanup is supported", detail.TemplateName)
		}
	}
	oldTarget.ConfigFilesDetail, oldTarget.CustomConfigContext, oldTarget.PluginInfoFieldMapping = nil, nil, types.PluginInfoFieldMapping{}
	newTarget.ConfigFilesDetail, newTarget.CustomConfigContext, newTarget.PluginInfoFieldMapping = nil, nil, types.PluginInfoFieldMapping{}
	if !reflect.DeepEqual(oldTarget, newTarget) {
		return errors.New("apply_plugin_sub_config.plugin_name cannot be changed")
	}

	return nil
}

// Keep existing selectors until cleanup is available. Explicit instance scopes may grow in place.
func retainsCompositeScopes(current, next []*types.Scope) bool {
	if len(next) < len(current) {
		return false
	}
	for i, scope := range current {
		if reflect.DeepEqual(scope, next[i]) {
			continue
		}
		if scope == nil || next[i] == nil || scope.Type() != types.ScopeTypeInstance || next[i].Type() != types.ScopeTypeInstance {
			return false
		}
		before, err := scope.GetInstanceScope()
		if err != nil {
			return false
		}
		after, err := next[i].GetInstanceScope()
		if err != nil || before.BizID != after.BizID || before.Granularity != after.Granularity || !reflect.DeepEqual(before.Filter, after.Filter) {
			return false
		}
		ids := make(map[int64]struct{}, len(after.InstanceIDs))
		for _, id := range after.InstanceIDs {
			ids[id] = struct{}{}
		}
		for _, id := range before.InstanceIDs {
			if _, ok := ids[id]; !ok {
				return false
			}
		}
	}

	return true
}

func (s *Storage) deleteDeployPolicy(nCtx contextx.IContext, deployPolicyID int64) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if err := s.daoDeployPolicy.Delete(nCtx, deployPolicyID); err != nil {
		return fmt.Errorf("failed to delete deploy policy: %w", err)
	}

	return nil
}

func (s *Storage) existDeployPolicy(nCtx contextx.IContext, condition *types.DeployPolicyCondition) (bool, error) {
	if nCtx == nil {
		return false, base.ErrInvalidContext()
	}

	optFns := make([]daoDeployPolicy.OptFn, 0)
	if condition != nil {
		optFns = append(optFns, convDeployPolicyConditionsToOptions(condition)...)
	}

	exist, err := s.daoDeployPolicy.Exist(nCtx, optFns...)
	if err != nil {
		return false, fmt.Errorf("failed to check deploy policy exist: %w", err)
	}

	return exist, nil
}

// convDeployPolicyConditionsToOptions converts deploy policy conditions to options.
func convDeployPolicyConditionsToOptions(condition *types.DeployPolicyCondition) []daoDeployPolicy.OptFn {
	opts := make([]daoDeployPolicy.OptFn, 0)

	if condition == nil {
		return opts
	}

	if condition.ExecutedTimeRange != nil {
		opts = append(opts, daoDeployPolicy.WithExecutedAtTimeRange(*condition.ExecutedTimeRange))
	}

	if condition.ExactInclude != nil {
		opts = append(opts, daoDeployPolicy.WithDeployPolicyID(condition.ExactInclude.DeployPolicyID...))
		opts = append(opts, daoDeployPolicy.WithDsuID(condition.ExactInclude.DsuID...))
		opts = append(opts, daoDeployPolicy.WithEnabled(condition.ExactInclude.Enabled...))
		opts = append(opts, daoDeployPolicy.WithMetaName(condition.ExactInclude.DeployPolicyName...))
		opts = append(opts, daoDeployPolicy.WithOperator(condition.ExactInclude.Operator...))
	}

	if condition.ExactExclude != nil {
		opts = append(opts, daoDeployPolicy.WithoutDeployPolicyID(condition.ExactExclude.DeployPolicyID...))
		opts = append(opts, daoDeployPolicy.WithoutDsuID(condition.ExactExclude.DsuID...))
		opts = append(opts, daoDeployPolicy.WithoutEnabled(condition.ExactExclude.Enabled...))
		opts = append(opts, daoDeployPolicy.WithoutMetaName(condition.ExactExclude.DeployPolicyName...))
		opts = append(opts, daoDeployPolicy.WithoutOperator(condition.ExactExclude.Operator...))
	}

	if condition.FuzzyInclude != nil {
		opts = append(opts, daoDeployPolicy.WithFuzzyMetaName(condition.FuzzyInclude.DeployPolicyName...))
		opts = append(opts, daoDeployPolicy.WithFuzzyOperator(condition.FuzzyInclude.Operator...))
	}

	if condition.FuzzyExclude != nil {
		opts = append(opts, daoDeployPolicy.WithoutFuzzyMetaName(condition.FuzzyExclude.DeployPolicyName...))
		opts = append(opts, daoDeployPolicy.WithoutFuzzyOperator(condition.FuzzyExclude.Operator...))
	}

	return opts
}
