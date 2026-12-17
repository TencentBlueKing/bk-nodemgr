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

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

func TestPluginOperationsSelectProcessRuntime(t *testing.T) {
	tests := []struct {
		oper              operation.Definition
		useProcessRuntime bool
	}{
		{NewOperApplyPluginConfig(OperParamApplyPluginConfig{}), true},
		{NewOperApplyPluginSubConfig(OperParamApplyPluginSubConfig{}), true},
		{NewOperApplyPluginSubConfigNoReload(OperParamApplyPluginSubConfigNoReload{}), true},
		{NewOperRemovePluginSubConfig(OperParamRemovePluginSubConfig{}), true},
		{NewOperRemovePluginSubConfigNoReload(OperParamRemovePluginSubConfigNoReload{}), true},
		{NewOperApplyPluginRequirements(OperParamApplyPluginRequirements{}), true},
		{NewOperUninstallPlugin(OperParamUninstallPlugin{}), true},
		{NewOperInstallPlugin(OperParamInstallPlugin{}), false},
		{NewOperInstallPluginNoStart(OperParamInstallPluginNoStart{}), false},
		{NewOperUpgradePlugin(OperParamUpgradePlugin{}), false},
	}

	for _, tt := range tests {
		t.Run(tt.oper.Name(), func(t *testing.T) {
			var param pluginUtils.PluginActionStandardParam
			if err := conv.MapToStruct(tt.oper.DefaultParameters().InitContent, &param); err != nil {
				t.Fatalf("decode default parameters: %v", err)
			}
			if param.UseProcessRuntime != tt.useProcessRuntime {
				t.Fatalf("UseProcessRuntime = %v, want %v", param.UseProcessRuntime, tt.useProcessRuntime)
			}
			writesRuntime := slices.Contains(tt.oper.ActionDefNames(), ActionNameUpdateProcessWithRuntime)
			if writesRuntime != !tt.useProcessRuntime {
				t.Fatalf("writes Runtime = %v, want %v", writesRuntime, !tt.useProcessRuntime)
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
