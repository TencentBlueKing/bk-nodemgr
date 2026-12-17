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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestInjectProcessRuntimeV2UsesRecordedSnapshot(t *testing.T) {
	t.Parallel()

	recorded := types.ProcessRuntime{
		BaseDeployDir: "/old", DeployDir: "/old/plugins", PluginHomeDir: "/old/plugins",
		DataDir: "/shared/data", RunDir: "/old/v2-run", LogDir: "/old/log",
		ConfigDir: "/old/plugins/etc", SubConfigDir: "/old/plugins/etc/beat",
	}
	partial := recorded
	partial.SubConfigDir = ""
	for _, tc := range []struct {
		name     string
		runtime  *types.ProcessRuntime
		use      bool
		err      error
		wantOld  bool
		wantGets int
	}{
		{name: "complete snapshot", runtime: &recorded, use: true, wantOld: true, wantGets: 1},
		{name: "nil snapshot", use: true, wantGets: 1},
		{name: "partial snapshot", runtime: &partial, use: true, wantGets: 1},
		{name: "redeploy keeps generated target", runtime: &recorded},
		{name: "legacy record missing", use: true, err: base.ErrRecordNoFound(), wantGets: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			generated := types.PluginDeploymentBaseRuntime{
				BaseDeployDir: "/new", DeployDir: "/new/plugins", PluginHomeDir: "/new/plugins",
				DataDir: "/shared/data", RunDir: "/new/v2-run", LogDir: "/new/log",
				ConfigDir: "/new/plugins/etc", SubConfigDir: "/new/plugins/etc/beat",
				GSEHomeDir: "/agent", DataIPC: "data-ipc", PluginIPC: "plugin-ipc",
			}
			info := &types.PluginDeploymentInfo{
				Process: types.Process{TenantID: "tenant", HostID: 42, PluginName: "beat"}, BaseRuntime: generated,
			}
			std := pluginV2Utils.NewPluginActionStandarder(&stopMismatchDeploymentFake{info: info})
			if err := std.Initialize(&action.InstanceContext{Ctx: contextx.Background()},
				pluginV2Utils.PluginActionStandardParam{Token: "deployment"}); err != nil {
				t.Fatal(err)
			}
			var snapshot *types.ProcessRuntime
			if tc.runtime != nil {
				copyOfRuntime := *tc.runtime
				snapshot = &copyOfRuntime
			}
			dao := &injectRuntimeProcessV2Fake{t: t, process: &types.Process{Runtime: snapshot}, err: tc.err}
			act := &actionInjectPluginBaseRuntimeV2{daoProcessV2: dao}
			if err := act.injectProcessRuntime(std, tc.use); err != nil {
				t.Fatal(err)
			}
			want := generated
			if tc.wantOld {
				want.BaseDeployDir, want.DeployDir, want.PluginHomeDir = recorded.BaseDeployDir, recorded.DeployDir, recorded.PluginHomeDir
				want.LogDir, want.DataDir, want.RunDir = recorded.LogDir, recorded.DataDir, recorded.RunDir
				want.ConfigDir, want.SubConfigDir = recorded.ConfigDir, recorded.SubConfigDir
			}
			if !reflect.DeepEqual(info.BaseRuntime, want) {
				t.Errorf("prepared runtime = %+v, want %+v", info.BaseRuntime, want)
			}
			if dao.gets != tc.wantGets {
				t.Errorf("GetProcessV2 calls = %d, want %d", dao.gets, tc.wantGets)
			}
			if tc.use && tc.err == nil && !reflect.DeepEqual(info.Process.Runtime, tc.runtime) {
				t.Errorf("deployment process did not retain queried runtime: %+v", info.Process.Runtime)
			}
			if (!tc.use || tc.err != nil) && info.Process.Runtime != nil {
				t.Error("unused or missing process changed target runtime")
			}
			if !reflect.DeepEqual(snapshot, tc.runtime) {
				t.Errorf("recorded snapshot changed: %+v", snapshot)
			}
		})
	}
}

// Unused methods intentionally panic through the nil embedded interface.
type injectRuntimeProcessV2Fake struct {
	pluginStg.IDaoProcessV2
	t       *testing.T
	process *types.Process
	err     error
	gets    int
}

func (f *injectRuntimeProcessV2Fake) GetProcessV2(nCtx contextx.IContext, hostID int64, pluginName string) (*types.Process, error) {
	f.t.Helper()
	f.gets++
	if nCtx.TenantID() != "tenant" || hostID != 42 || pluginName != "beat" {
		f.t.Fatalf("GetProcessV2 tenant=%q, host=%d, plugin=%q", nCtx.TenantID(), hostID, pluginName)
	}

	return f.process, f.err
}
