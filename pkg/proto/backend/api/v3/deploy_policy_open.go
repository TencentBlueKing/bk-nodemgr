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

package v3

import (
	"fmt"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Validate checks the request page.
func (x *OpenDeployPolicyListReq) Validate() error {
	return validatePage(x.GetPage())
}

// AutoConvert leaves optional filters unchanged.
func (x *OpenDeployPolicyListReq) AutoConvert() {
	// Intentionally empty: no request defaults are required.
}

// PageLimit returns the backend policy page limit.
func (x *OpenDeployPolicyListReq) PageLimit() int {
	return maxDeployPolicyLimit
}

// ConvertPageToTypes converts the request page.
func (x *OpenDeployPolicyListReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage(), x.PageLimit())
}

// ConvertConditionsToTypes converts all policy query filters.
func (x *OpenDeployPolicyListReq) ConvertConditionsToTypes() (*types.DeployPolicyCondition, error) {
	return convertDeployPolicyConditionsToTypes(x.GetExactIncludeConditions(), x.GetExactExcludeConditions(),
		x.GetFuzzyIncludeConditions(), x.GetFuzzyExcludeConditions(), x.GetExecutedTimeRange())
}

// ConvertDeployPoliciesFromTypes converts the authorized policy results.
func (x *OpenDeployPolicyListResp) ConvertDeployPoliciesFromTypes(total int64, policies []*types.DeployPolicy) error {
	items, err := convDeployPoliciesFromTypes(policies)
	if err != nil {
		return err
	}
	x.Data = &DeployPolicyListResp_Data{Total: total, Items: items}
	return nil
}

// Validate requires an explicit non-negative policy ID.
func (x *OpenDeployPolicyPreviewReq) Validate() error {
	if x.DeployPolicyId == nil || x.GetDeployPolicyId() < 0 {
		return fmt.Errorf("deploy policy id must be non-negative")
	}
	return nil
}

// AutoConvert preserves the preview request's missing-ID default.
func (x *OpenDeployPolicyPreviewReq) AutoConvert() {
	if x.DeployPolicyId == nil {
		x.DeployPolicyId = new(int64)
		*x.DeployPolicyId = -1
	}
}

// ConvertPreviewFromTypes converts the complete read-only calculation result.
func (x *OpenDeployPolicyPreviewResp) ConvertPreviewFromTypes(items []*types.DeployPolicySpecPreview) error {
	converted, err := conv.SliceToSliceWithError(items, convDeployPolicySpecPreviewFromTypes)
	if err != nil {
		return fmt.Errorf("failed to convert deploy policy preview: %w", err)
	}
	x.Data = &DeployPolicyPreviewResp_Data{Items: converted}
	return nil
}

// Validate checks the request page.
func (x *OpenDeployPolicyWorkflowListReq) Validate() error {
	return validatePage(x.GetPage())
}

// AutoConvert leaves optional filters unchanged.
func (x *OpenDeployPolicyWorkflowListReq) AutoConvert() {
	// Intentionally empty: no request defaults are required.
}

// PageLimit returns the backend workflow page limit.
func (x *OpenDeployPolicyWorkflowListReq) PageLimit() int {
	return maxDeployPolicyWorkflowLimit
}

// PageTimeout returns the workflow paging timeout.
func (x *OpenDeployPolicyWorkflowListReq) PageTimeout() time.Duration {
	return backendPagingListTimeout
}

// ConvertPageToTypes converts the request page.
func (x *OpenDeployPolicyWorkflowListReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage(), x.PageLimit())
}

// ConvertConditionsToTypes converts exact filters and the operation time range.
func (x *OpenDeployPolicyWorkflowListReq) ConvertConditionsToTypes() (*types.DeployPolicyWorkflowCondition, error) {
	return convertDeployPolicyWorkflowConditionsToTypes(x.GetExactIncludeConditions(), x.GetOperateTimeRange())
}

// ConvertDeployPolicyWorkflowsFromTypes converts stored parent records without querying children.
func (x *OpenDeployPolicyWorkflowListResp) ConvertDeployPolicyWorkflowsFromTypes(
	total int64, workflows []*types.DeployPolicyWorkflow,
) {
	x.Data = convertDeployPolicyWorkflowsFromTypes(total, workflows)
}
