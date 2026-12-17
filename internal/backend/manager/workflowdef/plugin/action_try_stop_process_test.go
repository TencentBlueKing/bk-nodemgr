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
	"reflect"
	"testing"

	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestBuildStopProcessSpecUsesOldRuntimeWithoutChangingTarget(t *testing.T) {
	if err := deployconstant.SetPluginDeployConf(deployconstant.PluginDeployConf{
		DeployConf: deployconstant.DeployConf{
			Generation: types.Generation2, OsType: criteria.OSLinux,
			BaseDeployDir: "/default", BaseWorkDir: "/work",
		},
	}); err != nil {
		t.Fatalf("set plugin deployment defaults: %v", err)
	}

	std := newConfigTargetStandarder(t)
	target := types.PluginDeploymentBaseRuntime{
		BaseDeployDir: "/new", DeployDir: "/new/plugins", PluginHomeDir: "/new/plugins/example",
		LogDir: "/new/log", DataDir: "/shared/data", RunDir: "/new/run",
		ConfigDir: "/new/etc", SubConfigDir: "/new/etc/children",
	}
	std.DeployInfo().BaseRuntime = target
	std.DeployInfo().InstallOptions.Version = "2.0.0"
	oldProcess := std.DeployInfo().Process
	oldProcess.Runtime = &types.ProcessRuntime{
		BaseDeployDir: "/old", DeployDir: "/old/plugins", PluginHomeDir: "/old/plugins/example",
		LogDir: "/old/log", DataDir: "/shared/data", RunDir: "/old/run",
		ConfigDir: "/old/etc", SubConfigDir: "/old/etc/children",
	}
	oldRelease := &types.ReleasePlugin{
		ReleaseAdditionInfoPlugin: types.ReleaseAdditionInfoPlugin{
			ConfigTemplates: []types.PluginPkgConfigTemplate{
				{Name: "old.conf", FilePath: "etc", IsMainConfig: true},
			},
			PluginController: types.ProcessController{StartCmd: "start", StopCmd: "stop"},
		},
	}
	deps := &stopProcessSpecDependencies{t: t, process: &oldProcess, release: oldRelease}
	act := &actTryStopProcess{daoProcess: deps, fileHandler: deps, daoDomainGse: deps}
	host := &types.Host{HostID: 1, Dynamic: &types.HostDynamic{
		AgentID: "agent-1", LoginUser: "root", OperateUser: "root",
		NodeGeneration: types.Generation2, NodeOsType: criteria.OSLinux, NodeCPUArch: criteria.CPUArchAmd64,
	}}
	spec, err := act.buildStopProcessSpec(std, host, &types.Plugin{Name: "example", PkgName: "example"}, "1.0.0")
	if err != nil {
		t.Fatalf("buildStopProcessSpec() failed: %v", err)
	}
	if spec.Identity.SetupPath != "/old/plugins/example" || spec.Identity.PidPath != "/old/run/example.pid" ||
		spec.Identity.ConfigPath != "/old/plugins/example/etc/old.conf" {

		t.Fatalf("stop identity must use old deployment paths, got %+v", spec.Identity)
	}
	if !reflect.DeepEqual(std.DeployInfo().BaseRuntime, target) {
		t.Fatalf("target BaseRuntime changed: %+v", std.DeployInfo().BaseRuntime)
	}
}

// Only these three methods are expected; nil embedded interfaces fail on unexpected calls.
type stopProcessSpecDependencies struct {
	pluginStg.IDaoProcess
	topoStg.IStorageDomainGse
	file.IReleasePluginHandler
	t       *testing.T
	process *types.Process
	release *types.ReleasePlugin
}

func (deps *stopProcessSpecDependencies) GetProcess(_ contextx.IContext, _ int64, _ string) (*types.Process, error) {
	return deps.process, nil
}

func (deps *stopProcessSpecDependencies) GetExistingReleasePlugin(
	_ contextx.IContext, key types.ReleasePluginKey) (*types.ReleasePlugin, bool, error) {

	deps.t.Helper()
	if key.Version != "1.0.0" {
		deps.t.Fatalf("requested release version = %q, want running version 1.0.0", key.Version)
	}

	return deps.release, true, nil
}

func (deps *stopProcessSpecDependencies) GetNetworkUnitCustomDeployConfig(
	_ contextx.IContext, _ int64, _ criteria.OSType) (*types.CustomDeployConfig, error) {

	return &types.CustomDeployConfig{}, nil
}
