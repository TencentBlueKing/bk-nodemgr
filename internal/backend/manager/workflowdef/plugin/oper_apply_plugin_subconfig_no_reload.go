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
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

const (
	// OperDefNameApplyPluginSubConfigNoReload the name of the operation definition.
	OperDefNameApplyPluginSubConfigNoReload = "apply_plugin_subconfig_no_reload"
)

// NewOperApplyPluginSubConfigNoReload new an operation that applies sub configs
// without checking process state or reloading the process.
func NewOperApplyPluginSubConfigNoReload(param OperParamApplyPluginSubConfigNoReload) operation.Definition {
	return &operApplyPluginSubConfigNoReload{param: param}
}

type operApplyPluginSubConfigNoReload struct {
	param OperParamApplyPluginSubConfigNoReload
}

// OperParamApplyPluginSubConfigNoReload defines the parameters for operApplyPluginSubConfigNoReload.
type OperParamApplyPluginSubConfigNoReload struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
	OnlyPushSubConfig                     bool `json:"only_push_sub_config"`
}

// Name returns the name.
func (oper *operApplyPluginSubConfigNoReload) Name() string {
	return OperDefNameApplyPluginSubConfigNoReload
}

// ActionDefNames returns the action def names.
func (oper *operApplyPluginSubConfigNoReload) ActionDefNames() []string {
	return []string{
		ActionNameFetchPluginProcess,
		ActionNameVerifyPluginAvailability,
		ActionNameInjectPluginCustomDeployConfig,
		ActionNameRenderPluginDeployment,
		ActionNameEnsureAndUpdatePluginConfigDetails,
		ActionNameRenderPluginConfig,
		ActionNamePushPluginConfig,
		ActionNameRemovePluginSubConfig,
		ActionNameUpdateProcessConfigRecord,
	}
}

// DefaultParameters returns the default parameters.
func (oper *operApplyPluginSubConfigNoReload) DefaultParameters() operation.Param {
	content := conv.StructToMapIgnoreError(oper.param)
	content["only_remove_renamed"] = true
	content["defer_process_config_update"] = true

	return operation.Param{
		Timeout:     10 * time.Minute, // nolint: mnd
		InitContent: content,
		RetryStartPoint: map[string]bool{
			ActionNameFetchPluginProcess:                 true,
			ActionNameVerifyPluginAvailability:           true,
			ActionNameInjectPluginCustomDeployConfig:     true,
			ActionNameRenderPluginDeployment:             true,
			ActionNameEnsureAndUpdatePluginConfigDetails: true,
			ActionNameRenderPluginConfig:                 true,
			ActionNamePushPluginConfig:                   true,
			ActionNameRemovePluginSubConfig:              true,
			ActionNameUpdateProcessConfigRecord:          true,
		},
	}
}

// ExtraExecutionName returns the extra execution definition name.
func (oper *operApplyPluginSubConfigNoReload) ExtraExecutionName() string {
	return ""
}
