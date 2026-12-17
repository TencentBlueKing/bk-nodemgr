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

package plugin

import (
	"errors"
	"reflect"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestResolvePluginProcessRuntimeDo(t *testing.T) {
	generated := types.PluginDeploymentBaseRuntime{
		BaseDeployDir: "/generated", DeployDir: "/generated/plugins", PluginHomeDir: "/generated/plugins/example",
		LogDir: "/generated/log", DataDir: "/generated/data", RunDir: "/generated/run",
		ConfigDir: "/generated/etc", SubConfigDir: "/generated/etc/children",
		GSEHomeDir: "/gse", DataIPC: "/gse/data.ipc", PluginIPC: "/gse/plugin.ipc", HostIDPath: "/gse/host.id",
		PluginCommonConstants: map[string]any{"plugin": "example"},
		GlobalCommonConstants: map[string]any{"environment": "production"},
	}
	recorded := types.ProcessRuntime{
		BaseDeployDir: "/recorded", DeployDir: "/recorded/plugins", PluginHomeDir: "/recorded/plugins/example",
		LogDir: "/recorded/log", DataDir: "/recorded/data", RunDir: "/recorded/run",
		ConfigDir: "/recorded/etc", SubConfigDir: "/recorded/etc/children",
	}
	resolved := generated
	resolved.BaseDeployDir = recorded.BaseDeployDir
	resolved.DeployDir = recorded.DeployDir
	resolved.PluginHomeDir = recorded.PluginHomeDir
	resolved.LogDir = recorded.LogDir
	resolved.DataDir = recorded.DataDir
	resolved.RunDir = recorded.RunDir
	resolved.ConfigDir = recorded.ConfigDir
	resolved.SubConfigDir = recorded.SubConfigDir
	partial := recorded
	partial.SubConfigDir = ""
	saveErr := errors.New("save failed")
	tests := []struct {
		name    string
		runtime *types.ProcessRuntime
		want    types.PluginDeploymentBaseRuntime
		saveErr error
	}{
		{"complete snapshot takes priority", &recorded, resolved, nil},
		{"legacy nil snapshot retains generated layout", nil, generated, nil},
		{"partial snapshot retains whole generated layout", &partial, generated, nil},
		{"save failure is returned", &recorded, resolved, saveErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := &types.PluginDeploymentInfo{
				BaseRuntime: generated,
				Process: types.Process{
					TenantID: "tenant-1", PluginName: "example", Runtime: tt.runtime,
					Identity: types.ProcessIdentity{SetupPath: "/identity/home", ConfigPath: "etc/main.conf"},
				},
				InstallOptions:   types.PluginDeploymentInstallOptions{Version: "1.0.0"},
				InstallerRuntime: types.PluginDeploymentInstallerRuntime{BaseWorkDir: "/work"},
			}
			want := *info
			want.BaseRuntime = tt.want
			want.BaseRuntime.PluginCommonConstants = map[string]any{"plugin": "example"}
			want.BaseRuntime.GlobalCommonConstants = map[string]any{"environment": "production"}
			var originalRuntime types.ProcessRuntime
			if tt.runtime != nil {
				originalRuntime = *tt.runtime
			}
			dao := &configTargetDeploymentDAO{info: info, saveErr: tt.saveErr}
			act := &actionResolvePluginProcessRuntime{daoPluginDeployment: dao}
			err := act.Do(&action.InstanceContext{
				Ctx:  contextx.Background(),
				Data: &action.InstanceData{Content: map[string]any{"token": "deployment-1"}},
			})
			if tt.saveErr != nil {
				if !errors.Is(err, tt.saveErr) {
					t.Fatalf("Do() error = %v, want wrapped %v", err, tt.saveErr)
				}
			} else if err != nil {
				t.Fatalf("Do() failed: %v", err)
			}
			if !reflect.DeepEqual(info, &want) {
				t.Fatalf("deployment = %+v, want %+v; only directory fields may change", info, &want)
			}
			if tt.runtime != nil && *tt.runtime != originalRuntime {
				t.Fatalf("recorded Runtime changed: %+v, want %+v", tt.runtime, originalRuntime)
			}
			if !reflect.DeepEqual(dao.saved, &want) {
				t.Fatalf("saved deployment = %+v, want %+v", dao.saved, &want)
			}
		})
	}
}
