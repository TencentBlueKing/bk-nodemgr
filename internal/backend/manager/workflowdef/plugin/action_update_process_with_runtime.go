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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameUpdateProcessWithRuntime identifies the process update that includes deployment directories.
const ActionNameUpdateProcessWithRuntime = "update_process_with_runtime"

// NewActionUpdateProcessWithRuntime creates an action that updates a process and its deployment directories.
func NewActionUpdateProcessWithRuntime(capability *Capability) action.Definition {
	return &actionUpdateProcessWithRuntime{
		daoPluginDeployment: capability.StoragePlugin,
		daoProcess:          capability.StoragePlugin,
	}
}

type actionUpdateProcessWithRuntime struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoProcess          pluginStg.IDaoProcess
}

// Name returns the action name.
func (act *actionUpdateProcessWithRuntime) Name() string {
	return ActionNameUpdateProcessWithRuntime
}

// Version returns the action version.
func (act *actionUpdateProcessWithRuntime) Version() string { return "1.0.0" }

// Description returns the action description.
func (act *actionUpdateProcessWithRuntime) Description() string {
	return "update process with runtime"
}

// Timeout returns the action timeout.
func (act *actionUpdateProcessWithRuntime) Timeout() time.Duration { return 1 * time.Minute }

// Tags returns the action tags.
func (act *actionUpdateProcessWithRuntime) Tags() []action.Tag { return []action.Tag{} }

// Queue returns the execution queue.
func (act *actionUpdateProcessWithRuntime) Queue() action.Queue { return action.QueueDefault }

// MaxRetryCount returns the retry limit.
func (act *actionUpdateProcessWithRuntime) MaxRetryCount() uint { return 3 } // nolint: mnd

// DelayFn returns the retry delay.
func (act *actionUpdateProcessWithRuntime) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do updates the process with an independent snapshot of the deployment directories.
func (act *actionUpdateProcessWithRuntime) Do(ctx *action.InstanceContext) (err error) {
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

	base := std.DeployInfo().BaseRuntime
	runtime := &types.ProcessRuntime{
		BaseDeployDir: base.BaseDeployDir,
		DeployDir:     base.DeployDir,
		PluginHomeDir: base.PluginHomeDir,
		LogDir:        base.LogDir,
		DataDir:       base.DataDir,
		RunDir:        base.RunDir,
		ConfigDir:     base.ConfigDir,
		SubConfigDir:  base.SubConfigDir,
	}

	return updateProcess(std, act.daoProcess, runtime)
}

// DisplayNameZh returns the Chinese display name.
func (act *actionUpdateProcessWithRuntime) DisplayNameZh() string {
	return "更新进程及运行目录"
}

// DisplayNameEn returns the English display name.
func (act *actionUpdateProcessWithRuntime) DisplayNameEn() string {
	return "Update Process With Runtime"
}
