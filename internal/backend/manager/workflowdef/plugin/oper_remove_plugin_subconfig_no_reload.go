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
	// OperDefNameRemovePluginSubConfigNoReload the name of the operation definition.
	OperDefNameRemovePluginSubConfigNoReload = "remove_plugin_subconfig_no_reload"
)

// NewOperRemovePluginSubConfigNoReload new an operation that removes sub configs
// without checking process state or reloading the process.
func NewOperRemovePluginSubConfigNoReload(param OperParamRemovePluginSubConfigNoReload) operation.Definition {
	return &operRemovePluginSubConfigNoReload{param: param}
}

type operRemovePluginSubConfigNoReload struct {
	param OperParamRemovePluginSubConfigNoReload
}

// OperParamRemovePluginSubConfigNoReload defines the parameters for operRemovePluginSubConfigNoReload.
type OperParamRemovePluginSubConfigNoReload struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
}

// Name returns the name.
func (oper *operRemovePluginSubConfigNoReload) Name() string {
	return OperDefNameRemovePluginSubConfigNoReload
}

// ActionDefNames returns the action def names.
func (oper *operRemovePluginSubConfigNoReload) ActionDefNames() []string {
	return []string{
		ActionNameFetchPluginProcess,
		ActionNameVerifyPluginAvailability,
		ActionNameInjectPluginCustomDeployConfigWithProcessRuntime,
		ActionNameRemovePluginSubConfig,
		ActionNameDeleteProcessConfigRecord,
	}
}

// DefaultParameters returns the default parameters.
func (oper *operRemovePluginSubConfigNoReload) DefaultParameters() operation.Param {
	return operation.Param{
		Timeout:     10 * time.Minute, // nolint: mnd
		InitContent: conv.StructToMapIgnoreError(oper.param),
		RetryStartPoint: map[string]bool{
			ActionNameFetchPluginProcess:                               true,
			ActionNameVerifyPluginAvailability:                         true,
			ActionNameInjectPluginCustomDeployConfigWithProcessRuntime: true,
			ActionNameRemovePluginSubConfig:                            true,
			ActionNameDeleteProcessConfigRecord:                        true,
		},
	}
}

// ExtraExecutionName returns the extra execution definition name.
func (oper *operRemovePluginSubConfigNoReload) ExtraExecutionName() string {
	return ""
}
