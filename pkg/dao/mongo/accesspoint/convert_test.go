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

package accesspoint

import (
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/stretchr/testify/assert"
)

func TestConvertAccessPoint_OmittedBindingStaysNil(t *testing.T) {
	restored := convertAccessPointToTypes(convertAccessPointFromTypes(&types.AccessPoint{}))
	assert.Nil(t, restored.CloudSecurityGroupPoolBinding)
}

func TestBuildTopologyFieldUpdates_OwnsOnlyTopologyFields(t *testing.T) {
	endpoints := &Endpoints{
		Cluster: []string{"192.0.2.10:28668"},
		File:    []string{"192.0.2.10:28925"},
		Data:    []string{"192.0.2.10:28625"},
	}
	updates := buildTopologyFieldUpdates([]*AccessPoint{{
		TenantID:                      "tenant-a",
		AccessPointID:                 10,
		AccessPointName:               "updated-name",
		NetworkAreaID:                 20,
		Endpoints:                     endpoints,
		CloudSecurityGroupPoolBinding: &CloudSecurityGroupPoolBinding{Cluster: "stale-pool"},
	}})

	if assert.Len(t, updates, 1) {
		assert.Equal(t, map[string]any{
			FieldKeyAccessPointName: "updated-name",
			FieldKeyNetworkAreaID:   int64(20),
			FieldKeyEndpoints:       endpoints,
		}, updates[0].Fields)
	}
}

func TestConvertAccessPoint_RoundTripsCloudSecurityGroupPoolBinding(t *testing.T) {
	binding := &types.CloudSecurityGroupPoolBinding{Cluster: "pool-a", File: "pool-b", Data: ""}
	origin := &types.AccessPoint{
		TenantID:                      "tenant-a",
		ID:                            1,
		Name:                          "ap-1",
		NetworkAreaID:                 types.DefaultNetworkAreaID,
		CloudSecurityGroupPoolBinding: binding,
	}

	stored := convertAccessPointFromTypes(origin)
	if assert.NotNil(t, stored.CloudSecurityGroupPoolBinding) {
		assert.Equal(t, "pool-a", stored.CloudSecurityGroupPoolBinding.Cluster)
		assert.Equal(t, "pool-b", stored.CloudSecurityGroupPoolBinding.File)
		assert.Empty(t, stored.CloudSecurityGroupPoolBinding.Data)
	}

	restored := convertAccessPointToTypes(stored)
	assert.Equal(t, binding, restored.CloudSecurityGroupPoolBinding)
}
