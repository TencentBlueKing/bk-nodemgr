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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Validate validates the parameter-free request.
func (x *TenantListReq) Validate() error { return nil }

// AutoConvert has no fields to normalize.
func (x *TenantListReq) AutoConvert() {
	// Intentionally empty: the request has no fields.
}

// ConvertFromTypes converts tenant records to the Backend directory response.
func (x *TenantListData) ConvertFromTypes(tenants []*types.Tenant) {
	x.Items = conv.SliceToSlice(tenants, func(item *types.Tenant) *TenantInfo {
		return &TenantInfo{TenantId: item.ID, TenantName: item.Name, Enabled: item.Enabled}
	})
}

// ConvertToTypes converts the Backend directory response to domain tenant records.
func (x *TenantListData) ConvertToTypes() []*types.Tenant {
	return conv.SliceToSlice(x.GetItems(), func(item *TenantInfo) *types.Tenant {
		return &types.Tenant{ID: item.GetTenantId(), Name: item.GetTenantName(), Enabled: item.GetEnabled()}
	})
}
