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
	"errors"
	"time"

	pluginV2Utils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameUpdateProcessWithRuntimeV2 identifies the v2 process update that includes deployment directories.
const ActionNameUpdateProcessWithRuntimeV2 = "update_process_with_runtime_v2"

// NewActionUpdateProcessWithRuntimeV2 creates an action that updates a v2 process and its deployment directories.
func NewActionUpdateProcessWithRuntimeV2(capability *Capability) action.Definition {
	return &actionUpdateProcessWithRuntimeV2{
		daoPluginDeployment: capability.StoragePlugin,
		daoProcessV2:        capability.StoragePlugin,
	}
}

type actionUpdateProcessWithRuntimeV2 struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoProcessV2        pluginStg.IDaoProcessV2
}

// Name returns the action name.
func (act *actionUpdateProcessWithRuntimeV2) Name() string {
	return ActionNameUpdateProcessWithRuntimeV2
}

// Version returns the action version.
func (act *actionUpdateProcessWithRuntimeV2) Version() string { return "1.0.0" }

// Description returns the action description.
func (act *actionUpdateProcessWithRuntimeV2) Description() string {
	return "update process v2 with runtime"
}

// Timeout returns the action timeout.
func (act *actionUpdateProcessWithRuntimeV2) Timeout() time.Duration { return 1 * time.Minute }

// Tags returns the action tags.
func (act *actionUpdateProcessWithRuntimeV2) Tags() []action.Tag { return []action.Tag{} }

// Queue returns the execution queue.
func (act *actionUpdateProcessWithRuntimeV2) Queue() action.Queue { return action.QueueDefault }

// MaxRetryCount returns the retry limit.
func (act *actionUpdateProcessWithRuntimeV2) MaxRetryCount() uint { return 3 } // nolint: mnd

// DelayFn returns the retry delay.
func (act *actionUpdateProcessWithRuntimeV2) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do updates the v2 process with an independent snapshot of the deployment directories.
func (act *actionUpdateProcessWithRuntimeV2) Do(ctx *action.InstanceContext) (err error) {
	param := new(pluginV2Utils.PluginActionStandardParam)
	if err = conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}

	// initialize standard data.
	std := pluginV2Utils.NewPluginActionStandarder(act.daoPluginDeployment)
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

	return updateProcessV2(std, act.daoProcessV2, runtime)
}

// DisplayNameZh returns the Chinese display name.
func (act *actionUpdateProcessWithRuntimeV2) DisplayNameZh() string {
	return "更新 V2 进程及运行目录"
}

// DisplayNameEn returns the English display name.
func (act *actionUpdateProcessWithRuntimeV2) DisplayNameEn() string {
	return "Update V2 Process With Runtime"
}
