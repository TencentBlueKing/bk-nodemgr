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
	"slices"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

func TestPluginV2OperationsSelectProcessRuntime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		oper    operation.Definition
		resolve bool
	}{
		{NewOperApplyPluginSubConfigV2(OperParamApplyPluginSubConfigV2{}), true},
		{NewOperStopPluginV2(OperParamStopPluginV2{}), true},
		{NewOperUninstallPluginV2(OperParamUninstallPluginV2{}), true},
		{NewOperPluginEnsurePluginV2(OperParamPluginEnsurePluginV2{}), false},
	}

	for _, tt := range tests {
		t.Run(tt.oper.Name(), func(t *testing.T) {
			t.Parallel()
			actions := tt.oper.ActionDefNames()
			inject := slices.Index(actions, ActionNameInjectPluginBaseRuntimeV2)
			withRuntime := slices.Index(actions, ActionNameInjectPluginBaseRuntimeWithProcessRuntimeV2)
			selected := ActionNameInjectPluginBaseRuntimeV2
			if tt.resolve {
				selected = ActionNameInjectPluginBaseRuntimeWithProcessRuntimeV2
				fetch := slices.Index(actions, ActionNameFetchPluginProcessV2)
				if inject >= 0 || withRuntime != 0 || fetch <= withRuntime {
					t.Fatalf("expected only WithProcessRuntime before Fetch, got %v", actions)
				}
			} else if inject < 0 || withRuntime >= 0 {
				t.Fatalf("ensure must use only pure Inject, got %v", actions)
			}
			retryPoints := tt.oper.DefaultParameters().RetryStartPoint
			if !retryPoints[selected] {
				t.Errorf("%s is not a retry start point", selected)
			}
			if _, exists := retryPoints["resolve_plugin_process_runtime_v2"]; exists {
				t.Fatal("removed Resolve is still a retry start point")
			}
			unselected := ActionNameInjectPluginBaseRuntimeWithProcessRuntimeV2
			if tt.resolve {
				unselected = ActionNameInjectPluginBaseRuntimeV2
			}
			if _, exists := retryPoints[unselected]; exists {
				t.Errorf("unselected %s is still a retry start point", unselected)
			}
			for _, name := range actions {
				if name == "resolve_plugin_process_runtime_v2" {
					t.Fatal("operation still chains the removed Resolve action")
				}
			}
			writesRuntime := slices.Contains(actions, ActionNameUpdateProcessWithRuntimeV2)
			if writesRuntime != !tt.resolve {
				t.Fatalf("writes Runtime = %v, want %v", writesRuntime, !tt.resolve)
			}
		})
	}
}
