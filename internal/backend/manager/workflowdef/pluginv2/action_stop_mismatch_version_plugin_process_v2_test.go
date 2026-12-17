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

package pluginv2

import (
	"reflect"
	"testing"

	pluginV2Utils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestStopMismatchVersionV2BuildSpecKeepsRunningIdentity(t *testing.T) {
	t.Parallel()

	runtime := types.ProcessRuntime{
		BaseDeployDir: "/old", DeployDir: "/old/plugins", PluginHomeDir: "/old/plugins",
		DataDir: "/old/data", RunDir: "/old/run", LogDir: "/old/log",
		ConfigDir: "/old/plugins/etc", SubConfigDir: "/old/plugins/etc/beat",
	}
	partial := runtime
	partial.SubConfigDir = ""
	oldIdentity := types.ProcessIdentity{
		Name: "old-beat", User: "old-user", SetupPath: "/recorded/plugins",
		PidPath: "/recorded/run/beat.pid", LogPath: "/recorded/log",
		ConfigPath: "/recorded/plugins/etc/custom.conf",
	}
	targetIdentity := types.ProcessIdentity{
		Name: "beat", User: "target-user", SetupPath: "/target/plugins",
		PidPath: "/target/run/beat.pid", LogPath: "/target/log",
		ConfigPath: "/target/plugins/etc/target.conf",
	}
	wantRecordedRuntime := oldIdentity
	wantRecordedRuntime.SetupPath = runtime.PluginHomeDir
	wantRecordedRuntime.PidPath = "/old/run/beat.pid"
	wantRecordedRuntime.LogPath = runtime.LogDir
	wantRecordedRuntime.ConfigPath = "/old/plugins/etc/running.conf"
	wantLegacyFallback := targetIdentity
	wantLegacyFallback.ConfigPath = "/target/plugins/etc/running.conf"

	for _, tc := range []struct {
		name     string
		runtime  *types.ProcessRuntime
		identity types.ProcessIdentity
		want     types.ProcessIdentity
	}{
		{name: "complete runtime keeps old user", runtime: &runtime, identity: oldIdentity, want: wantRecordedRuntime},
		{name: "nil runtime keeps valid old identity", identity: oldIdentity, want: oldIdentity},
		{name: "partial runtime keeps valid old identity", runtime: &partial, identity: oldIdentity, want: oldIdentity},
		{name: "nil runtime rebuilds missing identity", want: wantLegacyFallback},
		{name: "partial runtime rebuilds missing identity", runtime: &partial, want: wantLegacyFallback},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			info := &types.PluginDeploymentInfo{
				Process: types.Process{
					TenantID: "tenant", PluginName: "beat", PluginPkgName: "beat", Generation: types.Generation2,
					Platform: platform.Platform{OS: criteria.OSLinux}, Identity: targetIdentity,
				},
				BaseRuntime: types.PluginDeploymentBaseRuntime{
					BaseDeployDir: "/target", DeployDir: "/target/plugins", PluginHomeDir: "/target/plugins",
					DataDir: "/target/data", RunDir: "/target/run", LogDir: "/target/log",
					ConfigDir: "/target/plugins/etc", SubConfigDir: "/target/plugins/etc/beat",
					GSEHomeDir: "/target/agent", DataIPC: "target-data-ipc", PluginIPC: "target-plugin-ipc",
				},
				InstallOptions: types.PluginDeploymentInstallOptions{Version: "2.0"},
			}
			targetBefore := *info
			running := &types.Process{
				Info: types.ProcessInfo{AgentID: "old-agent", Version: "1.0"}, Identity: tc.identity,
			}
			if tc.runtime != nil {
				snapshot := *tc.runtime
				running.Runtime = &snapshot
			}
			runningBefore := *running
			std := pluginV2Utils.NewPluginActionStandarder(&stopMismatchDeploymentFake{info: info})
			if err := std.Initialize(&action.InstanceContext{Ctx: contextx.Background()},
				pluginV2Utils.PluginActionStandardParam{Token: "deployment"}); err != nil {
				t.Fatal(err)
			}
			controller := types.ProcessController{StartCmd: "old-start", StopCmd: "old-stop"}
			act := &actionStopMismatchVersionPluginProcessV2{fileHandler: &stopMismatchReleaseFake{
				t: t, want: types.ReleasePluginKey{
					Generation: types.Generation2, Platform: info.Process.Platform, Version: "1.0", Name: "beat",
				},
				release: &types.ReleasePlugin{ReleaseAdditionInfoPlugin: types.ReleaseAdditionInfoPlugin{
					PluginController: controller,
					ConfigTemplates: []types.PluginPkgConfigTemplate{
						{Name: "running.conf", FilePath: "etc", IsMainConfig: true},
					},
				}},
			}}

			got, err := act.buildStopProcessSpec(std, running)
			if err != nil {
				t.Fatal(err)
			}
			if got.Identity != tc.want {
				t.Errorf("stop identity = %+v, want %+v", got.Identity, tc.want)
			}
			if got.AgentID != "old-agent" || got.Controller != controller {
				t.Errorf("stop spec does not use running agent/controller: %+v", got)
			}
			if !reflect.DeepEqual(*info, targetBefore) {
				t.Errorf("building stop spec changed target deployment: %+v", info)
			}
			if !reflect.DeepEqual(*running, runningBefore) {
				t.Errorf("building stop spec changed running process: %+v", running)
			}
			if tc.runtime != nil && *running.Runtime != *tc.runtime {
				t.Errorf("building stop spec changed recorded runtime: %+v", running.Runtime)
			}
		})
	}
}

// Unused interface methods intentionally panic through the nil embedded interfaces.
type stopMismatchDeploymentFake struct {
	pluginStg.IDaoPluginDeployment
	info *types.PluginDeploymentInfo
}

func (f *stopMismatchDeploymentFake) GetPluginDeploymentInfo(_ contextx.IContext, _ string) (*types.PluginDeploymentInfo, error) {
	return f.info, nil
}

type stopMismatchReleaseFake struct {
	file.IReleasePluginHandler
	t       *testing.T
	want    types.ReleasePluginKey
	release *types.ReleasePlugin
}

func (f *stopMismatchReleaseFake) GetExistingReleasePlugin(nCtx contextx.IContext, key types.ReleasePluginKey) (
	*types.ReleasePlugin, bool, error) {

	f.t.Helper()
	if nCtx.TenantID() != "tenant" || key != f.want {
		f.t.Fatalf("running release lookup tenant=%q, key=%+v, want tenant and key=%+v", nCtx.TenantID(), key, f.want)
	}

	return f.release, true, nil
}
