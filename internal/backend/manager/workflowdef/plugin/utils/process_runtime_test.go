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

package utils

import (
	"reflect"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestApplyProcessRuntimeUsesRecordedLayout(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		home string
		run  string
	}{
		{name: "v2 shared data", home: "/opt/gse/plugins", run: "/var/run/gse"},
		{name: "v3 shared data", home: "/opt/gse/plugin/default/bkmonitorbeat", run: "/opt/gse/plugin/default/bkmonitorbeat/run"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runtime := recordedProcessRuntime()
			runtime.PluginHomeDir = tc.home
			runtime.RunDir = tc.run
			before := runtime
			base := generatedProcessRuntime()
			want := types.PluginDeploymentBaseRuntime{
				BaseDeployDir: "/opt/gse", DeployDir: "/opt/gse/plugin",
				PluginHomeDir: tc.home, RunDir: tc.run, DataDir: "/var/lib/gse",
				LogDir: "/var/log/gse", ConfigDir: "/etc/gse", SubConfigDir: "/etc/gse/bkmonitorbeat",
				GSEHomeDir: base.GSEHomeDir, DataIPC: base.DataIPC, PluginIPC: base.PluginIPC,
				HostIDPath:            base.HostIDPath,
				PluginCommonConstants: base.PluginCommonConstants, GlobalCommonConstants: base.GlobalCommonConstants,
			}

			if !ApplyProcessRuntime(&base, &runtime) {
				t.Fatal("complete snapshot was not applied")
			}
			if !reflect.DeepEqual(base, want) {
				t.Fatalf("deployment runtime = %+v, want %+v", base, want)
			}
			if runtime != before {
				t.Fatalf("applying snapshot changed recorded runtime: %+v", runtime)
			}

			base.PluginHomeDir = "/temporary/operation"
			if runtime != before {
				t.Fatal("deployment changes leaked into recorded runtime")
			}
			runtime.RunDir = "/temporary/process"
			if base.RunDir != tc.run {
				t.Fatal("recorded runtime changes leaked into deployment")
			}
		})
	}
}

func TestApplyProcessRuntimeFallsBackAsAGroup(t *testing.T) {
	t.Parallel()

	partial := recordedProcessRuntime()
	partial.SubConfigDir = ""
	for _, tc := range []struct {
		name    string
		runtime *types.ProcessRuntime
	}{
		{name: "legacy without snapshot"},
		{name: "partial snapshot", runtime: &partial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			base := generatedProcessRuntime()
			want := generatedProcessRuntime()
			if ApplyProcessRuntime(&base, tc.runtime) {
				t.Fatal("incomplete snapshot was applied")
			}
			if !reflect.DeepEqual(base, want) {
				t.Fatalf("fallback mixed generated and recorded paths: %+v", base)
			}
		})
	}
}

func TestApplyProcessRuntimeToIdentityKeepsRecordedPaths(t *testing.T) {
	t.Parallel()

	runtime := recordedProcessRuntime()
	before := runtime
	process := types.Process{
		PluginPkgName: "bkmonitorbeat",
		Platform:      platform.Platform{OS: criteria.OSLinux},
		Runtime:       &runtime,
		Identity: types.ProcessIdentity{
			Name: "bkmonitorbeat", User: "root",
			SetupPath: "/new/plugin", PidPath: "/new/run/bkmonitorbeat.pid", LogPath: "/new/log",
			ConfigPath: "/new/plugin/etc/custom/production.yaml",
		},
	}
	want := types.ProcessIdentity{
		Name: "bkmonitorbeat", User: "root",
		SetupPath:  "/opt/gse/plugin/default/bkmonitorbeat",
		PidPath:    "/opt/gse/plugin/default/bkmonitorbeat/run/bkmonitorbeat.pid",
		LogPath:    "/var/log/gse",
		ConfigPath: "/opt/gse/plugin/default/bkmonitorbeat/etc/custom/production.yaml",
	}

	if err := ApplyProcessRuntimeToIdentity(&process); err != nil {
		t.Fatal(err)
	}
	if process.Identity != want {
		t.Fatalf("identity = %+v, want %+v", process.Identity, want)
	}
	if process.Runtime != &runtime || runtime != before {
		t.Fatal("aligning identity replaced or changed recorded runtime")
	}
}

func TestApplyProcessRuntimeToIdentityKeepsWindowsPaths(t *testing.T) {
	t.Parallel()

	runtime := types.ProcessRuntime{
		BaseDeployDir: `C:\old`, DeployDir: `C:\old\plugin`, PluginHomeDir: `C:\old\plugin\beat`,
		LogDir: `C:\old\log`, DataDir: `D:\shared`, RunDir: `C:\old\run`,
		ConfigDir: `C:\old\plugin\beat\etc`, SubConfigDir: `C:\old\plugin\beat\etc\beat`,
	}
	process := types.Process{
		PluginPkgName: "beat", Platform: platform.Platform{OS: criteria.OSWindows}, Runtime: &runtime,
		Identity: types.ProcessIdentity{
			Name: "beat.exe", User: "Administrator", SetupPath: `C:\new\plugin\beat`,
			ConfigPath: `C:\new\plugin\beat\etc\production.conf`,
		},
	}
	if err := ApplyProcessRuntimeToIdentity(&process); err != nil {
		t.Fatal(err)
	}
	want := types.ProcessIdentity{
		Name: "beat.exe", User: "Administrator", SetupPath: runtime.PluginHomeDir,
		PidPath: `C:\old\run\beat.pid`, LogPath: runtime.LogDir,
		ConfigPath: `C:\old\plugin\beat\etc\production.conf`,
	}
	if process.Identity != want {
		t.Fatalf("identity = %+v, want %+v", process.Identity, want)
	}
}

func TestApplyProcessRuntimeToIdentityLeavesLegacyUnchanged(t *testing.T) {
	t.Parallel()

	partial := recordedProcessRuntime()
	partial.RunDir = ""
	for _, tc := range []struct {
		name    string
		runtime *types.ProcessRuntime
	}{
		{name: "legacy without snapshot"},
		{name: "partial snapshot", runtime: &partial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			identity := types.ProcessIdentity{
				Name: "bkmonitorbeat", User: "root", SetupPath: "/legacy/plugins",
				PidPath: "/legacy/run/bkmonitorbeat.pid", LogPath: "/legacy/log",
				ConfigPath: "/legacy/plugins/etc/custom.yaml",
			}
			process := types.Process{Identity: identity, Runtime: tc.runtime}
			var before types.ProcessRuntime
			if tc.runtime != nil {
				before = *tc.runtime
			}
			if err := ApplyProcessRuntimeToIdentity(&process); err != nil {
				t.Fatal(err)
			}
			if process.Identity != identity || process.Runtime != tc.runtime {
				t.Fatalf("legacy process changed: %+v", process)
			}
			if tc.runtime != nil && *tc.runtime != before {
				t.Fatal("legacy fallback changed recorded runtime")
			}
		})
	}
}

func recordedProcessRuntime() types.ProcessRuntime {
	return types.ProcessRuntime{
		BaseDeployDir: "/opt/gse", DeployDir: "/opt/gse/plugin",
		PluginHomeDir: "/opt/gse/plugin/default/bkmonitorbeat",
		LogDir:        "/var/log/gse", DataDir: "/var/lib/gse",
		RunDir:    "/opt/gse/plugin/default/bkmonitorbeat/run",
		ConfigDir: "/etc/gse", SubConfigDir: "/etc/gse/bkmonitorbeat",
	}
}

func generatedProcessRuntime() types.PluginDeploymentBaseRuntime {
	return types.PluginDeploymentBaseRuntime{
		BaseDeployDir: "/new", DeployDir: "/new/plugin", PluginHomeDir: "/new/plugin/default/bkmonitorbeat",
		LogDir: "/new/log", DataDir: "/new/data", RunDir: "/new/run",
		ConfigDir: "/new/etc", SubConfigDir: "/new/etc/bkmonitorbeat",
		GSEHomeDir: "/new/agent", DataIPC: "/new/ipc/data.sock", PluginIPC: "/new/ipc/plugin.sock",
		HostIDPath:            "/new/hostid",
		PluginCommonConstants: map[string]any{"port": 10205},
		GlobalCommonConstants: map[string]any{"data_endpoint": "127.0.0.1:10206"},
	}
}
