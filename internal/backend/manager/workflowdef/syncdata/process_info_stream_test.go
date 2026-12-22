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

package syncdata

import (
	"slices"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestGroupPluginProcesses(t *testing.T) {
	hosts := []*types.Host{
		{HostID: 1, Dynamic: &types.HostDynamic{AgentID: "win", NodeOsType: criteria.OSWindows}},
		{HostID: 2, Dynamic: &types.HostDynamic{AgentID: "linux", NodeOsType: criteria.OSLinux}},
		{HostID: 3, Dynamic: &types.HostDynamic{AgentID: "win2", NodeOsType: criteria.OSWindows}},
	}
	processes := []*types.Process{
		{HostID: 1, PluginName: "monitor", PluginPkgName: "bkmonitorbeat"},
		{HostID: 2, PluginName: "monitor", PluginPkgName: "bkmonitorbeat"},
		{HostID: 3, PluginName: "monitor", Identity: types.ProcessIdentity{Name: "bkmonitorbeat.exe"}},
		{HostID: 1, PluginName: "bkmonitorbeat"},
	}
	groups := groupPluginProcesses(processes, hosts)
	want := map[[2]string][]string{
		{"monitor", "bkmonitorbeat.exe"}:       {"win", "win2"},
		{"monitor", "bkmonitorbeat"}:           {"linux"},
		{"bkmonitorbeat", "bkmonitorbeat.exe"}: {"win"},
	}
	for _, group := range groups {
		key := [2]string{group.PluginName, group.ProcessName}
		if !slices.Equal(group.AgentIDList, want[key]) {
			t.Errorf("%v: got agents %v, want %v", key, group.AgentIDList, want[key])
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Errorf("missing groups %v", want)
	}
}
