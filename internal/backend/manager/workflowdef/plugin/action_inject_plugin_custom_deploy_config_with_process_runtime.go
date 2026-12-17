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
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameInjectPluginCustomDeployConfigWithProcessRuntime identifies directory preparation for an existing plugin.
const ActionNameInjectPluginCustomDeployConfigWithProcessRuntime = "inject_plugin_custom_deploy_config_with_process_runtime"

// NewActionInjectPluginCustomDeployConfigWithProcessRuntime creates an action that prefers recorded deployment directories.
func NewActionInjectPluginCustomDeployConfigWithProcessRuntime(capability *Capability) action.Definition {
	return &actionInjectPluginCustomDeployConfigWithProcessRuntime{
		daoPluginDeployment: capability.StoragePlugin,
		daoHost:             capability.StorageTopo,
		daoDomainGse:        capability.StorageTopo,
	}
}

type actionInjectPluginCustomDeployConfigWithProcessRuntime struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoHost             topoStg.IStorageHost
	daoDomainGse        topoStg.IStorageDomainGse
}

// Name returns the action name.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Name() string {
	return ActionNameInjectPluginCustomDeployConfigWithProcessRuntime
}

// Version returns the action version.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Version() string { return "1.0.0" }

// Description returns the action description.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Description() string {
	return "inject plugin custom deploy config with process runtime fallback"
}

// Timeout returns the action timeout.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the action tags.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the execution queue.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the retry limit.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) MaxRetryCount() uint { return 1 } // nolint: mnd

// DelayFn returns the retry delay.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do prepares deployment settings and prefers a complete recorded directory snapshot.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) Do(ctx *action.InstanceContext) (err error) {
	param := new(pluginUtils.PluginActionStandardParam)
	if err = conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}

	// initialize standard data.
	std := pluginUtils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, *param); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	if err := injectPluginCustomDeployConfig(std, act.daoHost, act.daoDomainGse); err != nil {
		return err
	}

	info := std.DeployInfo()
	pluginUtils.ApplyProcessRuntime(&info.BaseRuntime, info.Process.Runtime)

	return nil
}

// DisplayNameZh returns the Chinese display name.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) DisplayNameZh() string {
	return "准备存量插件运行目录"
}

// DisplayNameEn returns the English display name.
func (act *actionInjectPluginCustomDeployConfigWithProcessRuntime) DisplayNameEn() string {
	return "Inject Plugin Custom Deploy Config With Process Runtime"
}
