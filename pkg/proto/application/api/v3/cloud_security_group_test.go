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
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/stretchr/testify/assert"
)

func TestConvertAccessPoint_OmittedBindingStaysNil(t *testing.T) {
	restored := convertAccessPointToTypes(convertAccessPointFromTypes(&types.AccessPoint{}))
	assert.Nil(t, restored.CloudSecurityGroupPoolBinding)
}

func TestConvertAccessPoint_CloudSecurityGroupPoolBinding(t *testing.T) {
	binding := &types.CloudSecurityGroupPoolBinding{Cluster: "pool-a", File: "pool-b", Data: ""}
	origin := &types.AccessPoint{CloudSecurityGroupPoolBinding: binding}

	restored := convertAccessPointToTypes(convertAccessPointFromTypes(origin))
	assert.Equal(t, binding, restored.CloudSecurityGroupPoolBinding)
}

func TestTopoCloudSecurityGroupPoolListResp_PoolsRoundTrip(t *testing.T) {
	pools := []cloudsg.CloudSecurityGroupPoolSummary{
		{
			PoolID: "pool-a", PoolName: "Pool A", Vendor: "tencentcloud",
			SecurityGroupIDs: []string{"sg-a", "sg-b"},
		},
		{PoolID: "pool-b", PoolName: "Pool B"},
	}

	resp := &TopoCloudSecurityGroupPoolListResp{}
	resp.ConvertPoolsFromTypes(pools)

	assert.Equal(t, pools, resp.ConvertPoolsToTypes())
}

func TestTopoCloudSecurityGroupBindingListResp_RoundTrip(t *testing.T) {
	resp := new(TopoCloudSecurityGroupBindingListResp)
	resp.ConvertBindingsFromTypes(2, []types.CloudSecurityGroupBinding{
		{
			NetworkAreaID:   0,
			NetworkAreaName: "default",
			NetworkUnitID:   10,
			NetworkUnitName: "unit-a",
			AccessPoint: &types.AccessPoint{
				ID:   20,
				Name: "ap-a",
			},
		},
		{
			NetworkAreaID:   1,
			NetworkAreaName: "area-b",
			NetworkUnitID:   11,
			NetworkUnitName: "unit-b",
			AccessPoint: &types.AccessPoint{
				ID:   21,
				Name: "ap-b",
				CloudSecurityGroupPoolBinding: &types.CloudSecurityGroupPoolBinding{
					Cluster: "pool-a",
					File:    "",
					Data:    "pool-b",
				},
			},
		},
	})

	total, bindings := resp.ConvertBindingsToTypes()
	assert.Equal(t, int64(2), total)
	if assert.Len(t, bindings, 2) {
		assert.Equal(t, int64(0), bindings[0].NetworkAreaID)
		assert.Equal(t, "unit-a", bindings[0].NetworkUnitName)
		assert.Nil(t, bindings[0].AccessPoint.CloudSecurityGroupPoolBinding)
		assert.Equal(t, types.CloudSecurityGroupPoolBinding{
			Cluster: "pool-a", File: "", Data: "pool-b",
		}, *bindings[1].AccessPoint.CloudSecurityGroupPoolBinding)
	}
}

func TestTopoCloudSecurityGroupBindingListReq_ConditionsPreserveZeroArea(t *testing.T) {
	areaID := int64(0)
	unitID := int64(10)
	accessPointID := int64(20)
	req := &TopoCloudSecurityGroupBindingListReq{
		ExactIncludeConditions: &TopoCloudSecurityGroupBindingListReq_ExactConditions{
			BkNetworkareaId: &areaID,
			BkNetworkunitId: &unitID,
			AccesspointId:   &accessPointID,
		},
	}

	assert.Equal(t, &types.CloudSecurityGroupBindingCondition{
		NetworkAreaID: &areaID,
		NetworkUnitID: &unitID,
		AccessPointID: &accessPointID,
	}, req.ConvertConditionsToTypes())
}

func TestTopoCloudSecurityGroupBindingUpdateReq_ValidateAndConvert(t *testing.T) {
	accessPointID := int64(20)
	req := &TopoCloudSecurityGroupBindingUpdateReq{
		AccesspointId: &accessPointID,
		PoolBinding: &CloudSecurityGroupPoolBinding{
			Cluster: new(string),
			File:    new(string),
			Data:    new(string),
		},
	}
	*req.PoolBinding.Cluster = "pool-a"
	*req.PoolBinding.Data = "pool-b"

	assert.NoError(t, req.Validate())
	assert.Equal(t, types.CloudSecurityGroupPoolBinding{
		Cluster: "pool-a", File: "", Data: "pool-b",
	}, req.ConvertPoolBindingToTypes())

	req.PoolBinding = nil
	assert.Error(t, req.Validate())
}
