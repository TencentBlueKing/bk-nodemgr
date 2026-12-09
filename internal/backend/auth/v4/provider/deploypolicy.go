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

package provider

import (
	"fmt"
	"strconv"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	daoDeployPolicy "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// ResourceTypeDeployPolicy is the IAM resource type for deploy policies.
const ResourceTypeDeployPolicy = "deploy_policy"

var _ IProvider = (*DeployPolicyProvider)(nil)

// DeployPolicyProvider queries root deploy policy resources in the current tenant.
type DeployPolicyProvider struct{ storage deploypolicy.IDaoDeployPolicy }

// NewDeployPolicyProvider creates a deploy policy provider.
func NewDeployPolicyProvider(storage deploypolicy.IDaoDeployPolicy) *DeployPolicyProvider {
	return &DeployPolicyProvider{storage: storage}
}

// ListInstance lists deploy policies with display-name filtering and stable ID ordering.
func (p *DeployPolicyProvider) ListInstance(ctx contextx.IContext, req *Request[ListInstanceFilter]) (*ListInstanceData, error) {
	if req.Filter.Parent != nil {
		return nil, ErrInvalidArgument
	}
	condition := &types.DeployPolicyCondition{}
	if req.Filter.Keyword != "" {
		condition.FuzzyInclude = &types.DeployPolicyFuzzyFields{DeployPolicyName: []string{req.Filter.Keyword}}
	}
	page := req.Page
	page.Sort = daoDeployPolicy.FieldKeyDeployPolicyID
	policies, total, err := p.storage.ListDeployPolicies(ctx, page, condition)
	if err != nil {
		logger.G.Biz(ctx).WithErr(err).Error("failed to list deploy policies")
		return nil, fmt.Errorf("failed to list deploy policies: %w", err)
	}
	results := make([]ResourceInstance, 0, len(policies))
	for _, policy := range policies {
		results = append(results, ResourceInstance{
			ID: strconv.FormatInt(policy.DeployPolicyID, 10), DisplayName: policy.Meta.Name,
		})
	}

	return &ListInstanceData{Count: total, Results: results}, nil
}

// FetchInstanceInfo fetches existing deploy policies by canonical ID.
func (p *DeployPolicyProvider) FetchInstanceInfo(ctx contextx.IContext, req *Request[FetchInstanceFilter]) (*FetchInstanceInfoData, error) {
	ids := make([]int64, 0, len(req.Filter.IDs))
	for _, raw := range req.Filter.IDs {
		id, err := conv.ToInt64(raw)
		if err != nil {
			continue
		}
		if strconv.FormatInt(id, 10) != raw {
			continue
		}
		ids = append(ids, id)
	}
	data := FetchInstanceInfoData{}
	if len(ids) == 0 {
		return &data, nil
	}
	condition := &types.DeployPolicyCondition{ExactInclude: &types.DeployPolicyExactFields{DeployPolicyID: ids}}
	page := types.Page{Limit: len(ids), Sort: daoDeployPolicy.FieldKeyDeployPolicyID}
	policies, _, err := p.storage.ListDeployPolicies(ctx, page, condition)
	if err != nil {
		logger.G.Biz(ctx).WithErr(err).Error("failed to fetch deploy policy info")
		return nil, fmt.Errorf("failed to fetch deploy policy info: %w", err)
	}
	for _, policy := range policies {
		data = append(data, InstanceInfo{ID: strconv.FormatInt(policy.DeployPolicyID, 10), DisplayName: policy.Meta.Name})
	}

	return &data, nil
}
