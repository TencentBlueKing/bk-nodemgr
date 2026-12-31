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

package auth

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// IsPlatformManagementTenant reports whether the caller tenant can request platform permissions.
func IsPlatformManagementTenant(tenantID string) bool {
	switch tenant.GetMode() {
	case tenant.ModeSingle:
		return tenantID == tenant.SingleModeTenantID
	case tenant.ModeMultiple:
		return tenantID == tenant.SystemTenantID
	default:
		return false
	}
}

// VisiblePlatformResources lists IAM candidates in display order, not the caller's grants.
func VisiblePlatformResources(tenantID string) []types.PlatformResource {
	if !IsPlatformManagementTenant(tenantID) {
		return nil
	}

	return []types.PlatformResource{
		types.PlatformResourceSchedulerWorkflow,
		types.PlatformResourceGlobalSettings,
		types.PlatformResourceSystemConfig,
		types.PlatformResourceCloudSecurityGroup,
	}
}

// BuildPlatformResources constructs canonical platform resources for permission checks.
func BuildPlatformResources(platformResources ...types.PlatformResource) []types.AuthResource {
	resources := make([]types.AuthResource, 0, len(platformResources))
	for _, resource := range platformResources {
		resources = append(resources, types.AuthResource{
			SystemID: types.SystemIDNodeMgr,
			Type:     types.AuthResourceTypePlatformResource,
			ID:       string(resource),
		})
	}

	return resources
}

// BuildPackageResources constructs canonical package resources for permission checks.
// For agent/proxy/cert/bintool types, the resource ID is the release type itself.
// For plugin types, the resource ID is the plugin name.
func BuildPackageResources(releaseType ...string) []types.AuthResource {
	resources := make([]types.AuthResource, 0, len(releaseType))
	for _, rt := range releaseType {
		resources = append(resources, types.AuthResource{
			SystemID: types.SystemIDNodeMgr,
			Type:     types.AuthResourceTypePackage,
			ID:       rt,
		})
	}

	return resources
}

// BuildPackageTypeResources constructs canonical package_type resources for permission checks.
func BuildPackageTypeResources(releaseTypes ...types.ReleaseType) []types.AuthResource {
	resources := make([]types.AuthResource, 0, len(releaseTypes))
	for _, rt := range releaseTypes {
		resources = append(resources, types.AuthResource{
			SystemID: types.SystemIDNodeMgr,
			Type:     types.AuthResourceTypePackageType,
			ID:       string(rt),
		})
	}

	return resources
}
