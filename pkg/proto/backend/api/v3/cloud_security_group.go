/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package v3

import (
	"fmt"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Validate validates the pool list request.
func (x *TopoCloudSecurityGroupPoolListReq) Validate() error {
	return nil
}

// AutoConvert converts request defaults.
func (x *TopoCloudSecurityGroupPoolListReq) AutoConvert() {}

// ConvertPoolsFromTypes converts public pool summaries to proto.
func (x *TopoCloudSecurityGroupPoolListResp) ConvertPoolsFromTypes(pools []cloudsg.CloudSecurityGroupPoolSummary) {
	items := make([]*CloudSecurityGroupPool, len(pools))
	for idx, pool := range pools {
		items[idx] = &CloudSecurityGroupPool{
			PoolId:           new(string),
			PoolName:         new(string),
			Vendor:           new(string),
			SecurityGroupIds: append([]string(nil), pool.SecurityGroupIDs...),
		}
		*items[idx].PoolId = pool.PoolID
		*items[idx].PoolName = pool.PoolName
		*items[idx].Vendor = string(pool.Vendor)
	}

	x.Data = &TopoCloudSecurityGroupPoolListResp_Data{Items: items}
}

// ConvertPoolsToTypes converts proto pool summaries to types.
func (x *TopoCloudSecurityGroupPoolListResp) ConvertPoolsToTypes() []cloudsg.CloudSecurityGroupPoolSummary {
	items := x.GetData().GetItems()
	pools := make([]cloudsg.CloudSecurityGroupPoolSummary, len(items))
	for idx, item := range items {
		pools[idx] = cloudsg.CloudSecurityGroupPoolSummary{
			PoolID:           item.GetPoolId(),
			PoolName:         item.GetPoolName(),
			Vendor:           cloudsg.CloudSecurityGroupVendor(item.GetVendor()),
			SecurityGroupIDs: append([]string(nil), item.GetSecurityGroupIds()...),
		}
	}

	return pools
}

// Validate validates the binding list request.
func (x *TopoCloudSecurityGroupBindingListReq) Validate() error {
	return validatePage(x.GetPage())
}

// AutoConvert converts request defaults.
func (x *TopoCloudSecurityGroupBindingListReq) AutoConvert() {}

// PageTimeout returns the binding list paging timeout.
func (x *TopoCloudSecurityGroupBindingListReq) PageTimeout() time.Duration {
	return backendPagingListTimeout
}

// PageLimit returns the maximum binding list page size.
func (x *TopoCloudSecurityGroupBindingListReq) PageLimit() int {
	return maxAccessPointLimit
}

// ConvertPageToTypes converts the binding list page to types.
func (x *TopoCloudSecurityGroupBindingListReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage(), x.PageLimit())
}

// ConvertConditionsToTypes converts exact topology filters to types.
func (x *TopoCloudSecurityGroupBindingListReq) ConvertConditionsToTypes() *types.CloudSecurityGroupBindingCondition {
	condition := new(types.CloudSecurityGroupBindingCondition)
	if exact := x.GetExactIncludeConditions(); exact != nil {
		condition.NetworkAreaID = exact.BkNetworkareaId
		condition.NetworkUnitID = exact.BkNetworkunitId
		condition.AccessPointID = exact.AccesspointId
	}

	return condition
}

// ConvertConditionsFromTypes converts exact topology filters from types.
func (x *TopoCloudSecurityGroupBindingListReq) ConvertConditionsFromTypes(
	condition *types.CloudSecurityGroupBindingCondition,
) {
	if condition == nil {
		return
	}

	x.ExactIncludeConditions = &TopoCloudSecurityGroupBindingListReq_ExactConditions{
		BkNetworkareaId: condition.NetworkAreaID,
		BkNetworkunitId: condition.NetworkUnitID,
		AccesspointId:   condition.AccessPointID,
	}
}

// ConvertBindingsFromTypes converts access point binding rows to proto.
func (x *TopoCloudSecurityGroupBindingListResp) ConvertBindingsFromTypes(total int64, bindings []types.CloudSecurityGroupBinding) {
	items := make([]*CloudSecurityGroupBinding, len(bindings))
	for idx, binding := range bindings {
		item := &CloudSecurityGroupBinding{
			BkNetworkareaId:   new(int64),
			BkNetworkareaName: new(string),
			BkNetworkunitId:   new(int64),
			BkNetworkunitName: new(string),
			Accesspoint:       convertAccessPointFromTypes(binding.AccessPoint),
		}
		*item.BkNetworkareaId = binding.NetworkAreaID
		*item.BkNetworkareaName = binding.NetworkAreaName
		*item.BkNetworkunitId = binding.NetworkUnitID
		*item.BkNetworkunitName = binding.NetworkUnitName
		items[idx] = item
	}

	x.Data = &TopoCloudSecurityGroupBindingListResp_Data{Total: total, Items: items}
}

// ConvertBindingsToTypes converts access point binding rows to types.
func (x *TopoCloudSecurityGroupBindingListResp) ConvertBindingsToTypes() (int64, []types.CloudSecurityGroupBinding) {
	items := x.GetData().GetItems()
	bindings := make([]types.CloudSecurityGroupBinding, len(items))
	for idx, item := range items {
		bindings[idx] = types.CloudSecurityGroupBinding{
			NetworkAreaID:   item.GetBkNetworkareaId(),
			NetworkAreaName: item.GetBkNetworkareaName(),
			NetworkUnitID:   item.GetBkNetworkunitId(),
			NetworkUnitName: item.GetBkNetworkunitName(),
			AccessPoint:     convertAccessPointToTypes(item.GetAccesspoint()),
		}
	}

	return x.GetData().GetTotal(), bindings
}

// Validate validates the binding update request.
func (x *TopoCloudSecurityGroupBindingUpdateReq) Validate() error {
	if x.AccesspointId == nil || x.GetAccesspointId() < 0 {
		return fmt.Errorf("accesspoint_id is required")
	}
	if x.PoolBinding == nil {
		return fmt.Errorf("pool_binding is required")
	}

	return nil
}

// AutoConvert converts request defaults.
func (x *TopoCloudSecurityGroupBindingUpdateReq) AutoConvert() {}

// ConvertPoolBindingToTypes converts the complete channel binding to types.
func (x *TopoCloudSecurityGroupBindingUpdateReq) ConvertPoolBindingToTypes() types.CloudSecurityGroupPoolBinding {
	return types.CloudSecurityGroupPoolBinding{
		Cluster: x.PoolBinding.GetCluster(),
		File:    x.PoolBinding.GetFile(),
		Data:    x.PoolBinding.GetData(),
	}
}

// ConvertBindingUpdateResult converts the updated access point ID to proto.
func (x *TopoCloudSecurityGroupBindingUpdateResp) ConvertBindingUpdateResult(accessPointID int64) {
	x.Data = &TopoCloudSecurityGroupBindingUpdateResp_Data{AccesspointId: new(int64)}
	*x.Data.AccesspointId = accessPointID
}
