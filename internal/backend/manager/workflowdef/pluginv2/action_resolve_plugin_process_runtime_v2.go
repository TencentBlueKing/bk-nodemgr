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
	"fmt"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginV2Utils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameResolvePluginProcessRuntimeV2 identifies the v2 process runtime resolution action.
const ActionNameResolvePluginProcessRuntimeV2 = "resolve_plugin_process_runtime_v2"

// NewActionResolvePluginProcessRuntimeV2 creates an action that resolves recorded v2 process directories.
func NewActionResolvePluginProcessRuntimeV2(capability *Capability) action.Definition {
	return &actionResolvePluginProcessRuntimeV2{
		daoPluginDeployment: capability.StoragePlugin,
		daoProcessV2:        capability.StoragePlugin,
	}
}

type actionResolvePluginProcessRuntimeV2 struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoProcessV2        pluginStg.IDaoProcessV2
}

// Name returns the action name.
func (act *actionResolvePluginProcessRuntimeV2) Name() string {
	return ActionNameResolvePluginProcessRuntimeV2
}

// Version returns the action version.
func (act *actionResolvePluginProcessRuntimeV2) Version() string { return "1.0.0" }

// Description returns the action description.
func (act *actionResolvePluginProcessRuntimeV2) Description() string {
	return "resolve plugin process runtime v2"
}

// Timeout returns the action timeout.
func (act *actionResolvePluginProcessRuntimeV2) Timeout() time.Duration { return 1 * time.Minute }

// Tags returns the action tags.
func (act *actionResolvePluginProcessRuntimeV2) Tags() []action.Tag { return []action.Tag{} }

// Queue returns the execution queue.
func (act *actionResolvePluginProcessRuntimeV2) Queue() action.Queue { return action.QueueDefault }

// MaxRetryCount returns the retry limit.
func (act *actionResolvePluginProcessRuntimeV2) MaxRetryCount() uint { return 3 } // nolint: mnd

// DelayFn returns the retry delay.
func (act *actionResolvePluginProcessRuntimeV2) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do resolves recorded process directories while retaining the generated fallback layout.
func (act *actionResolvePluginProcessRuntimeV2) Do(ctx *action.InstanceContext) (err error) {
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

	info := std.DeployInfo()
	process, err := act.daoProcessV2.GetProcessV2(std.Context(), info.Process.HostID, info.Process.PluginName)
	if errors.Is(err, base.ErrRecordNoFound()) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to get process v2 runtime: %w", err)
	}

	info.Process.Runtime = process.Runtime
	pluginUtils.ApplyProcessRuntime(&info.BaseRuntime, process.Runtime)

	return nil
}

// DisplayNameZh returns the Chinese display name.
func (act *actionResolvePluginProcessRuntimeV2) DisplayNameZh() string {
	return "解析 V2 插件进程运行时"
}

// DisplayNameEn returns the English display name.
func (act *actionResolvePluginProcessRuntimeV2) DisplayNameEn() string {
	return "Resolve V2 Plugin Process Runtime"
}
