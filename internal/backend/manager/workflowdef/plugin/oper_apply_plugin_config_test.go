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
	"slices"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

func TestPluginOperationsSelectProcessRuntime(t *testing.T) {
	tests := []struct {
		oper     operation.Definition
		consumer string // Empty for install and upgrade, which use the generated layout.
	}{
		{NewOperApplyPluginConfig(OperParamApplyPluginConfig{}), ActionNameInjectMainConfigDetail},
		{NewOperApplyPluginSubConfig(OperParamApplyPluginSubConfig{}), ActionNameRenderPluginDeployment},
		{NewOperApplyPluginSubConfigNoReload(OperParamApplyPluginSubConfigNoReload{}), ActionNameRenderPluginDeployment},
		{NewOperRemovePluginSubConfig(OperParamRemovePluginSubConfig{}), ActionNameRemovePluginSubConfig},
		{NewOperRemovePluginSubConfigNoReload(OperParamRemovePluginSubConfigNoReload{}), ActionNameRemovePluginSubConfig},
		{NewOperApplyPluginRequirements(OperParamApplyPluginRequirements{}), ActionNameCheckPluginRequirements},
		{NewOperUninstallPlugin(OperParamUninstallPlugin{}), ActionNameTransferPluginPkgToNode},
		{NewOperInstallPlugin(OperParamInstallPlugin{}), ""},
		{NewOperInstallPluginNoStart(OperParamInstallPluginNoStart{}), ""},
		{NewOperUpgradePlugin(OperParamUpgradePlugin{}), ""},
	}

	for _, tt := range tests {
		t.Run(tt.oper.Name(), func(t *testing.T) {
			actions := tt.oper.ActionDefNames()
			injectIndex := slices.Index(actions, ActionNameInjectPluginCustomDeployConfig)
			runtimeIndex := slices.Index(actions, ActionNameInjectPluginCustomDeployConfigWithProcessRuntime)
			if tt.consumer != "" {
				consumerIndex := slices.Index(actions, tt.consumer)
				if injectIndex >= 0 || runtimeIndex < 0 || consumerIndex <= runtimeIndex ||
					slices.Contains(actions[runtimeIndex+1:], ActionNameInjectPluginCustomDeployConfigWithProcessRuntime) {

					t.Fatalf("expected one runtime-aware Inject before %s and no generation-only Inject, got %v", tt.consumer, actions)
				}
				if !tt.oper.DefaultParameters().RetryStartPoint[ActionNameInjectPluginCustomDeployConfigWithProcessRuntime] {
					t.Fatal("runtime-aware Inject must be a retry start point")
				}
			} else if injectIndex < 0 || runtimeIndex >= 0 {
				t.Fatal("install and upgrade must use generation-only Inject without runtime-aware Inject")
			}
			writesRuntime := slices.Contains(actions, ActionNameUpdateProcessWithRuntime)
			if writesRuntime != (tt.consumer == "") {
				t.Fatalf("writes Runtime = %v, want %v", writesRuntime, tt.consumer == "")
			}
		})
	}
}

func TestProcessControlOperationsDoNotWriteRuntime(t *testing.T) {
	operations := []operation.Definition{
		NewOperStartProcess(OperParamStartProcess{}),
		NewOperStopProcess(OperParamStopProcess{}),
		NewOperRestartProcess(OperParamRestartProcess{}),
	}

	for _, oper := range operations {
		t.Run(oper.Name(), func(t *testing.T) {
			if slices.Contains(oper.ActionDefNames(), ActionNameUpdateProcessWithRuntime) {
				t.Fatal("process control must not overwrite the recorded Runtime")
			}
		})
	}
}
