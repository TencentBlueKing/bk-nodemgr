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
	"errors"
	"strings"
)

func validateSyncTenantID(tenantID string) error {
	if strings.TrimSpace(tenantID) == "" {
		return errors.New("tenant_id is required")
	}
	return nil
}

// Validate check body.
func (x *SyncCmdbHostReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncCmdbHostReq) AutoConvert() {
}

// Validate check body.
func (req *SyncCmdbNetworkAreaReq) Validate() error {
	return validateSyncTenantID(req.GetTenantId())
}

// AutoConvert auto convert.
func (req *SyncCmdbNetworkAreaReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAgentStateReq) Validate() error {
	if len(x.HostIds) == 0 {
		return errors.New("host_ids is required")
	}
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAgentStateReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAllAgentStateReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAllAgentStateReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAgentInfoReq) Validate() error {
	if len(x.HostIds) == 0 {
		return errors.New("host_ids is required")
	}
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAgentInfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncCorrectAgentIDReq) Validate() error {
	if len(x.HostIds) == 0 {
		return errors.New("host_ids is required")
	}
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncCorrectAgentIDReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAliveHostAgentInfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAliveHostAgentInfoReq) AutoConvert() {
}

// AutoConvert auto convert.
func (x *SyncAlivePluginProcessInfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAlivePluginProcessInfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAllAlivePluginProcessInfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAllAlivePluginProcessInfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncStoppedPluginProcessInfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncStoppedPluginProcessInfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAllStoppedPluginProcessInfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAllStoppedPluginProcessInfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAlivePluginProcessV2InfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAlivePluginProcessV2InfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAllAlivePluginProcessV2InfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAllAlivePluginProcessV2InfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncStoppedPluginProcessV2InfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncStoppedPluginProcessV2InfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncAllStoppedPluginProcessV2InfoReq) AutoConvert() {
}

// Validate check body.
func (x *SyncAllStoppedPluginProcessV2InfoReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *CorrectUnknownProcessStatusReq) AutoConvert() {}

// Validate check body.
func (x *CorrectUnknownProcessStatusReq) Validate() error {
	if len(x.HostIds) == 0 {
		return errors.New("host_ids is required")
	}
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *CorrectAllUnknownProcessStatusReq) AutoConvert() {}

// Validate check body.
func (x *CorrectAllUnknownProcessStatusReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// Validate check body.
func (x *EnsureDefaultPluginReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *EnsureDefaultPluginReq) AutoConvert() {
	// Intentionally empty: this request has no fields to convert.
}

// Validate check body.
func (x *SyncSharedReleasesReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert auto convert.
func (x *SyncSharedReleasesReq) AutoConvert() {
	// Intentionally empty: this request has no fields to convert.
}

// AutoConvert auto convert.
func (x *CleanOrphanProcessReq) AutoConvert() {
}

// Validate check body.
func (x *CleanOrphanProcessReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}

// AutoConvert applies request defaults.
func (x *CleanUnboundFilesReq) AutoConvert() {
	// Intentionally empty: the target tenant has no default.
}

// Validate checks the cleanup target tenant ID.
func (x *CleanUnboundFilesReq) Validate() error {
	return validateSyncTenantID(x.GetTenantId())
}
