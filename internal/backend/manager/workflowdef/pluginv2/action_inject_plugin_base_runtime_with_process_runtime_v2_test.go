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
	"errors"
	"reflect"
	"strings"
	"testing"

	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestInjectPluginBaseRuntimeWithProcessRuntimeV2UsesRecordedSnapshot(t *testing.T) {
	prepareRuntimeDefaultsV2(t)
	recorded := types.ProcessRuntime{
		BaseDeployDir: "/old", DeployDir: "/old/plugins", PluginHomeDir: "/old/plugins",
		DataDir: "/shared/data", RunDir: "/old/v2-run", LogDir: "/old/log",
		ConfigDir: "/old/plugins/etc", SubConfigDir: "/old/plugins/etc/beat",
	}
	partial := recorded
	partial.SubConfigDir = ""
	for _, tc := range []struct {
		name    string
		runtime *types.ProcessRuntime
		err     error
		wantOld bool
	}{
		{name: "complete snapshot", runtime: &recorded, wantOld: true},
		{name: "nil snapshot"},
		{name: "partial snapshot", runtime: &partial},
		{name: "legacy record missing", err: base.ErrRecordNoFound()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var snapshot *types.ProcessRuntime
			if tc.runtime != nil {
				copyOfRuntime := *tc.runtime
				snapshot = &copyOfRuntime
			}
			deps := newRuntimeInjectionV2Fake(t)
			deps.process = &types.Process{Runtime: snapshot}
			deps.processErr = tc.err
			act := &actionInjectPluginBaseRuntimeWithProcessRuntimeV2{
				daoPluginDeployment: deps, daoProcessV2: deps, daoHost: deps, daoDomainGse: deps,
			}
			if err := act.Do(runtimeInjectionV2Context()); err != nil {
				t.Fatal(err)
			}
			if deps.gets != 1 || deps.saves != 1 {
				t.Fatalf("process reads = %d, saves = %d, want one each", deps.gets, deps.saves)
			}
			if !reflect.DeepEqual(deps.info.Process.Runtime, tc.runtime) || !reflect.DeepEqual(snapshot, tc.runtime) {
				t.Fatalf("recorded Runtime changed: deployment=%+v, record=%+v", deps.info.Process.Runtime, snapshot)
			}

			// The pure-generation entry uses the same host/config fixtures, even with an old Runtime present.
			generated := newRuntimeInjectionV2Fake(t)
			generated.info.Process.Runtime = &recorded
			pure := &actionInjectPluginBaseRuntimeV2{daoPluginDeployment: generated, daoHost: generated, daoDomainGse: generated}
			if err := pure.Do(runtimeInjectionV2Context()); err != nil {
				t.Fatal(err)
			}
			if generated.saves != 1 || generated.gets != 0 || generated.info.BaseRuntime.BaseDeployDir != "/new" ||
				!strings.HasPrefix(generated.info.BaseRuntime.PluginHomeDir, "/new/") {
				t.Fatalf("pure Inject did not generate new directories: %+v", generated.info)
			}
			want := generated.info.BaseRuntime
			if tc.wantOld {
				want.BaseDeployDir, want.DeployDir, want.PluginHomeDir = recorded.BaseDeployDir, recorded.DeployDir, recorded.PluginHomeDir
				want.LogDir, want.DataDir, want.RunDir = recorded.LogDir, recorded.DataDir, recorded.RunDir
				want.ConfigDir, want.SubConfigDir = recorded.ConfigDir, recorded.SubConfigDir
			}
			if !reflect.DeepEqual(deps.info.BaseRuntime, want) ||
				!reflect.DeepEqual(deps.info.InstallerRuntime, generated.info.InstallerRuntime) {
				t.Fatalf("runtime = %+v, want %+v", deps.info.BaseRuntime, want)
			}
			if want.GSEHomeDir == "" || want.DataIPC != "data-ipc" || want.PluginIPC != "plugin-ipc" ||
				deps.info.InstallerRuntime.BaseWorkDir != "/work" || deps.info.InstallerRuntime.OperateWorkDir == "" {
				t.Fatalf("non-directory runtime was not generated: %+v", deps.info)
			}
		})
	}
}

func TestInjectPluginBaseRuntimeWithProcessRuntimeV2PreservesErrors(t *testing.T) {
	prepareRuntimeDefaultsV2(t)
	readErr, saveErr := errors.New("process read failed"), errors.New("save failed")
	for _, tc := range []struct {
		name       string
		processErr error
	}{
		{name: "save failure"},
		{name: "process and save failure", processErr: readErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps := newRuntimeInjectionV2Fake(t)
			deps.processErr, deps.saveErr = tc.processErr, saveErr
			act := &actionInjectPluginBaseRuntimeWithProcessRuntimeV2{
				daoPluginDeployment: deps, daoProcessV2: deps, daoHost: deps, daoDomainGse: deps,
			}
			err := act.Do(runtimeInjectionV2Context())
			if !errors.Is(err, saveErr) || (tc.processErr != nil && !errors.Is(err, readErr)) || deps.saves != 1 {
				t.Fatalf("Do() = %v, saves = %d", err, deps.saves)
			}
		})
	}
}

func prepareRuntimeDefaultsV2(t *testing.T) {
	t.Helper()
	conf := deployconstant.DeployConf{
		Generation: types.Generation2, OsType: criteria.OSLinux, BaseDeployDir: "/default", BaseWorkDir: "/default-work",
	}
	if err := deployconstant.SetNodeDeployConf(deployconstant.NodeDeployConf{DeployConf: conf}); err != nil {
		t.Fatal(err)
	}
	if err := deployconstant.SetPluginDeployConf(deployconstant.PluginDeployConf{DeployConf: conf}); err != nil {
		t.Fatal(err)
	}
}

func runtimeInjectionV2Context() *action.InstanceContext {
	return &action.InstanceContext{
		Ctx: contextx.Background(), Data: &action.InstanceData{Content: map[string]any{"token": "deployment"}},
	}
}

// Only the methods below are expected; unused methods panic through nil embedded interfaces.
type runtimeInjectionV2Fake struct {
	pluginStg.IDaoPluginDeployment
	pluginStg.IDaoProcessV2
	topoStg.IStorageHost
	topoStg.IStorageDomainGse
	t          *testing.T
	info       *types.PluginDeploymentInfo
	process    *types.Process
	processErr error
	saveErr    error
	gets       int
	saves      int
}

func newRuntimeInjectionV2Fake(t *testing.T) *runtimeInjectionV2Fake {
	t.Helper()
	return &runtimeInjectionV2Fake{
		t: t, process: &types.Process{}, info: &types.PluginDeploymentInfo{
			Process: types.Process{TenantID: "tenant", HostID: 42, PluginName: "beat", PluginPkgName: "beat"},
		},
	}
}

func (f *runtimeInjectionV2Fake) GetPluginDeploymentInfo(_ contextx.IContext, _ string) (*types.PluginDeploymentInfo, error) {
	return f.info, nil
}

func (f *runtimeInjectionV2Fake) UpdatePluginDeploymentInfo(_ contextx.IContext, _ string, info *types.PluginDeploymentInfo) error {
	f.info = info
	f.saves++
	return f.saveErr
}

func (f *runtimeInjectionV2Fake) GetProcessV2(nCtx contextx.IContext, hostID int64, pluginName string) (*types.Process, error) {
	f.t.Helper()
	f.gets++
	if nCtx.TenantID() != "tenant" || hostID != 42 || pluginName != "beat" {
		f.t.Fatalf("GetProcessV2 tenant=%q, host=%d, plugin=%q", nCtx.TenantID(), hostID, pluginName)
	}
	return f.process, f.processErr
}

func (f *runtimeInjectionV2Fake) GetHostByID(_ contextx.IContext, _ int64) (*types.Host, error) {
	return &types.Host{HostID: 42, Dynamic: &types.HostDynamic{
		NetworkUnitID: 7, NodeGeneration: types.Generation2, NodeOsType: criteria.OSLinux,
		NodeRole: types.NodeRole("agent"), OperateUser: "root",
	}}, nil
}

func (f *runtimeInjectionV2Fake) GetNetworkUnitCustomDeployConfig(
	_ contextx.IContext, _ int64, _ criteria.OSType) (*types.CustomDeployConfig, error) {

	return &types.CustomDeployConfig{
		PluginRuntime:    types.PluginRuntime{BaseDeployDir: "/new"},
		NodeRuntime:      types.NodeRuntime{BaseDeployDir: "/node", DataIPC: "data-ipc", PluginIPC: "plugin-ipc"},
		InstallerRuntime: types.InstallerRuntime{BaseWorkDir: "/work"},
	}, nil
}
