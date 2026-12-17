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
	"testing"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestBuildPushFileTaskUsesProcessRuntime(t *testing.T) {
	std := newConfigTargetStandarder(t)
	host := &types.Host{Dynamic: &types.HostDynamic{AgentID: "agent-1", OperateUser: "root"}}
	configs := []*types.PluginConfigDetail{
		{Name: "main.conf", IsMainConfig: true},
		{Name: "child.conf"},
	}

	tests := []struct {
		name              string
		onlyPushSubConfig bool
		wantDirs          []string
	}{
		{"main and sub config", false, []string{"/recorded/etc", "/recorded/etc/children"}},
		{"sub config only", true, []string{"/recorded/etc/children"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			act := &actionPushPluginConfig{}
			tasks, err := act.buildPushFileTask(std, host, configs, tt.onlyPushSubConfig)
			if err != nil {
				t.Fatalf("buildPushFileTask() failed: %v", err)
			}
			if len(tasks) != len(tt.wantDirs) {
				t.Fatalf("got %d tasks, want %d", len(tasks), len(tt.wantDirs))
			}
			for i, wantDir := range tt.wantDirs {
				if tasks[i].StoreDir != wantDir {
					t.Errorf("task[%d].StoreDir = %q, want %q", i, tasks[i].StoreDir, wantDir)
				}
			}
		})
	}
}

// configTargetDeploymentDAO only supports initialization. Other DAO calls are not expected.
// The nil embedded interface makes any unexpected call fail rather than silently succeed.
type configTargetDeploymentDAO struct {
	pluginStg.IDaoPluginDeployment
	info *types.PluginDeploymentInfo
}

func (dao *configTargetDeploymentDAO) GetPluginDeploymentInfo(
	_ contextx.IContext, _ string) (*types.PluginDeploymentInfo, error) {

	return dao.info, nil
}

func newConfigTargetStandarder(t *testing.T) *pluginUtils.PluginActionStandarder {
	t.Helper()
	info := &types.PluginDeploymentInfo{
		BaseRuntime: types.PluginDeploymentBaseRuntime{
			ConfigDir:    "/new-layout/etc",
			SubConfigDir: "/new-layout/etc/children",
		},
		Process: types.Process{
			TenantID: "tenant-1",
			Runtime: &types.ProcessRuntime{
				BaseDeployDir: "/recorded",
				DeployDir:     "/recorded/plugins",
				PluginHomeDir: "/recorded/plugins/example",
				LogDir:        "/recorded/log",
				DataDir:       "/recorded/data",
				RunDir:        "/recorded/run",
				ConfigDir:     "/recorded/etc",
				SubConfigDir:  "/recorded/etc/children",
			},
		},
	}
	info.Process.Platform.OS = criteria.OSLinux
	if !pluginUtils.ApplyProcessRuntime(&info.BaseRuntime, info.Process.Runtime) {
		t.Fatal("complete recorded Runtime was not applied")
	}

	std := pluginUtils.NewPluginActionStandarder(&configTargetDeploymentDAO{info: info})
	if err := std.Initialize(&action.InstanceContext{
		Ctx:  contextx.Background(),
		Data: &action.InstanceData{},
	}, pluginUtils.PluginActionStandardParam{Token: "deployment-1"}); err != nil {
		t.Fatalf("initialize standarder: %v", err)
	}

	return std
}
