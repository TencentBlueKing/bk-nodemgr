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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/iam-go-sdk/expression"
)

// packageTypeDisplayNames maps ReleaseType to Chinese display names.
func packageTypeDisplayNames() map[types.ReleaseType]string {
	return map[types.ReleaseType]string{
		types.ReleaseTypeAgent:         "Agent 包",
		types.ReleaseTypeProxy:         "Proxy 包",
		types.ReleaseTypeCert:          "证书包",
		types.ReleaseTypeBinTool:       "工具包",
		types.ReleaseTypePluginBinTool: "插件工具包",
		types.ReleaseTypePlugin:        "插件包",
	}
}

// allPackageTypes returns the ordered list of all package types.
func allPackageTypes() []types.ReleaseType {
	return []types.ReleaseType{
		types.ReleaseTypeAgent,
		types.ReleaseTypeProxy,
		types.ReleaseTypeCert,
		types.ReleaseTypeBinTool,
		types.ReleaseTypePluginBinTool,
		types.ReleaseTypePlugin,
	}
}

// platformResourceDisplayNames maps platform capabilities to their display names.
func platformResourceDisplayNames() map[types.PlatformResource]string {
	return map[types.PlatformResource]string{
		types.PlatformResourceSchedulerWorkflow:  "定时任务调度",
		types.PlatformResourceGlobalSettings:     "全局配置",
		types.PlatformResourceSystemConfig:       "系统配置",
		types.PlatformResourceCloudSecurityGroup: "云安全组",
	}
}

// allPlatformResources returns the ordered platform capabilities.
func allPlatformResources() []types.PlatformResource {
	return []types.PlatformResource{
		types.PlatformResourceSchedulerWorkflow,
		types.PlatformResourceGlobalSettings,
		types.PlatformResourceSystemConfig,
		types.PlatformResourceCloudSecurityGroup,
	}
}

// IAM special attribute keys for resource instance info.
const (
	// AttrID represents the resource id.
	AttrID = "id"

	// AttrIAMPath represents the resource topology path attribute.
	// Reuses expression.KeywordBKIAMPath from iam-go-sdk for consistency.
	// Format: []/parent_type,parent_id/"].
	// This attribute is used by IAM for hierarchical authorization checks.
	AttrIAMPath = expression.KeywordBKIAMPath

	// AttrIAMApprover represents the resource approver attribute.
	// Format: ["user1", "user2"].
	AttrIAMApprover = "_bk_iam_approver_"
)
