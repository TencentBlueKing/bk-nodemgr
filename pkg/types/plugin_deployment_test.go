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

package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPluginDeploymentSnapshot(t *testing.T) {
	host := &Host{
		HostID: 1,
		Static: &HostStatic{
			BizID:         2,
			InnerIPList:   []string{"127.0.0.1"},
			InnerIPV6List: []string{"::1"},
			NetworkAreaID: 3,
		},
		Dynamic: &HostDynamic{NetworkUnitID: 4},
	}

	snapshot := NewPluginDeploymentSnapshot(host)
	assert.Equal(t, int64(1), snapshot.HostID)
	assert.Equal(t, int64(2), snapshot.BizID)
	assert.Equal(t, []string{"127.0.0.1"}, snapshot.InnerIPList)
	assert.Equal(t, []string{"::1"}, snapshot.InnerIPV6List)
	assert.Equal(t, int64(3), snapshot.NetworkAreaID)
	assert.Equal(t, int64(4), snapshot.NetworkUnitID)
}

func TestNewPluginDeploymentSnapshotEmptyHost(t *testing.T) {
	assert.Nil(t, NewPluginDeploymentSnapshot(nil))
	assert.Equal(t, &PluginDeploymentSnapshot{HostID: 1}, NewPluginDeploymentSnapshot(&Host{HostID: 1}))
}
