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
	"path"
	"reflect"
	"testing"

	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestInjectPluginCustomDeployConfigWithProcessRuntimeDo(t *testing.T) {
	recorded := configTargetProcessRuntime()
	partial := *recorded
	partial.SubConfigDir = ""
	saveErr := errors.New("save failed")
	tests := []struct {
		name    string
		runtime *types.ProcessRuntime
		saveErr error
	}{
		{"complete snapshot takes priority", recorded, nil},
		{"legacy nil snapshot generates layout", nil, nil},
		{"partial snapshot generates whole layout", &partial, nil},
		{"save failure is returned", recorded, saveErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dao, deps, ctx := newPluginRuntimeFixture(t, tt.runtime)
			dao.saveErr = tt.saveErr
			want := *dao.info
			want.BaseRuntime, want.InstallerRuntime = generatedPluginRuntime(t)
			if tt.runtime == recorded {
				want.BaseRuntime.BaseDeployDir = recorded.BaseDeployDir
				want.BaseRuntime.DeployDir = recorded.DeployDir
				want.BaseRuntime.PluginHomeDir = recorded.PluginHomeDir
				want.BaseRuntime.LogDir = recorded.LogDir
				want.BaseRuntime.DataDir = recorded.DataDir
				want.BaseRuntime.RunDir = recorded.RunDir
				want.BaseRuntime.ConfigDir = recorded.ConfigDir
				want.BaseRuntime.SubConfigDir = recorded.SubConfigDir
			}
			var originalRuntime types.ProcessRuntime
			if tt.runtime != nil {
				originalRuntime = *tt.runtime
			}
			act := &actionInjectPluginCustomDeployConfigWithProcessRuntime{
				daoPluginDeployment: dao, daoHost: deps, daoDomainGse: deps,
			}
			err := act.Do(ctx)
			if tt.saveErr != nil {
				if !errors.Is(err, tt.saveErr) {
					t.Fatalf("Do() error = %v, want wrapped %v", err, tt.saveErr)
				}
			} else if err != nil {
				t.Fatalf("Do() failed: %v", err)
			}
			if !reflect.DeepEqual(dao.info, &want) {
				t.Fatalf("deployment = %+v, want %+v", dao.info, &want)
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

func TestInjectPluginCustomDeployConfigIgnoresProcessRuntime(t *testing.T) {
	recorded := configTargetProcessRuntime()
	originalRuntime := *recorded
	dao, deps, ctx := newPluginRuntimeFixture(t, recorded)
	want := *dao.info
	want.BaseRuntime, want.InstallerRuntime = generatedPluginRuntime(t)
	act := &actionInjectPluginCustomDeployConfig{
		daoPluginDeployment: dao, daoHost: deps, daoDomainGse: deps,
	}
	if err := act.Do(ctx); err != nil {
		t.Fatalf("Do() failed: %v", err)
	}
	if !reflect.DeepEqual(dao.info, &want) || !reflect.DeepEqual(dao.saved, &want) {
		t.Fatalf("deployment = %+v, saved = %+v, want generated layout %+v", dao.info, dao.saved, &want)
	}
	if *recorded != originalRuntime {
		t.Fatalf("recorded Runtime changed: %+v, want %+v", recorded, originalRuntime)
	}
}

func newPluginRuntimeFixture(t *testing.T, runtime *types.ProcessRuntime) (
	*configTargetDeploymentDAO, *pluginRuntimeDependencies, *action.InstanceContext) {

	t.Helper()
	defaults := deployconstant.DeployConf{
		Generation: types.Generation2, OsType: criteria.OSLinux,
		BaseDeployDir: "/default", BaseWorkDir: "/work",
	}
	if err := deployconstant.SetNodeDeployConf(deployconstant.NodeDeployConf{DeployConf: defaults}); err != nil {
		t.Fatalf("set node deployment defaults: %v", err)
	}
	if err := deployconstant.SetPluginDeployConf(deployconstant.PluginDeployConf{DeployConf: defaults}); err != nil {
		t.Fatalf("set plugin deployment defaults: %v", err)
	}
	dao := &configTargetDeploymentDAO{info: &types.PluginDeploymentInfo{
		Process: types.Process{
			TenantID: "tenant-1", HostID: 1, PluginName: "example", PluginPkgName: "example",
			Runtime: runtime, Identity: types.ProcessIdentity{SetupPath: "/identity/home", ConfigPath: "etc/main.conf"},
		},
		InstallOptions: types.PluginDeploymentInstallOptions{Version: "1.0.0"},
	}}
	dao.info.Process.Platform.OS = criteria.OSLinux
	ctx := &action.InstanceContext{
		Ctx:  contextx.Background(),
		Data: &action.InstanceData{Content: map[string]any{"token": "deployment-1"}},
	}

	return dao, &pluginRuntimeDependencies{}, ctx
}

func generatedPluginRuntime(t *testing.T) (types.PluginDeploymentBaseRuntime, types.PluginDeploymentInstallerRuntime) {
	t.Helper()
	conf, err := deployconstant.GetPluginDeployConf(types.Generation2, criteria.OSLinux)
	if err != nil {
		t.Fatalf("get plugin deployment defaults: %v", err)
	}
	home := path.Join("/new", system.GetEnv(), "plugin", "example")
	gseHome := path.Join("/agent", system.GetEnv(), "agent")
	return types.PluginDeploymentBaseRuntime{
			BaseDeployDir: "/new", DeployDir: path.Dir(home), PluginHomeDir: home,
			LogDir: conf.LogDir, DataDir: path.Join(home, "data"), RunDir: path.Join(home, "run"),
			ConfigDir: path.Join(home, "etc"), SubConfigDir: path.Join(home, "etc", "example"),
			GSEHomeDir: gseHome, DataIPC: path.Join(gseHome, "lib", "ipc.state.report"),
			PluginIPC: path.Join(gseHome, "lib", "ipc.state.message"), HostIDPath: conf.HostIDPath,
			PluginCommonConstants: conf.GetPluginCommonConstants("example"),
			GlobalCommonConstants: conf.GetGlobalCommonConstants(),
		}, types.PluginDeploymentInstallerRuntime{
			BaseWorkDir: "/work", OperateWorkDir: path.Join("/work", system.GetEnv(), "root"),
			HTTPProxyOverride: conf.HTTPProxyOverride, HTTPProxyAddress: conf.HTTPProxyAddress,
		}
}

func configTargetProcessRuntime() *types.ProcessRuntime {
	return &types.ProcessRuntime{
		BaseDeployDir: "/recorded", DeployDir: "/recorded/plugins", PluginHomeDir: "/recorded/plugins/example",
		LogDir: "/recorded/log", DataDir: "/recorded/data", RunDir: "/recorded/run",
		ConfigDir: "/recorded/etc", SubConfigDir: "/recorded/etc/children",
	}
}

// Only host and network-unit lookups are expected; nil embedded interfaces fail on other calls.
type pluginRuntimeDependencies struct {
	topoStg.IStorageHost
	topoStg.IStorageDomainGse
}

func (*pluginRuntimeDependencies) GetHostByID(_ contextx.IContext, _ int64) (*types.Host, error) {
	return &types.Host{HostID: 1, Dynamic: &types.HostDynamic{
		NodeGeneration: types.Generation2, NodeOsType: criteria.OSLinux,
		NodeRole: types.NodeRoleAgent, OperateUser: "root",
	}}, nil
}

func (*pluginRuntimeDependencies) GetNetworkUnitCustomDeployConfig(
	_ contextx.IContext, _ int64, _ criteria.OSType) (*types.CustomDeployConfig, error) {

	return &types.CustomDeployConfig{
		PluginRuntime:    types.PluginRuntime{BaseDeployDir: "/new"},
		NodeRuntime:      types.NodeRuntime{BaseDeployDir: "/agent"},
		InstallerRuntime: types.InstallerRuntime{BaseWorkDir: "/work"},
	}, nil
}
