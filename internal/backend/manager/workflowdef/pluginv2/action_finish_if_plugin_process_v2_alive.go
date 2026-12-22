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

	pluginV2Utils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameFinishIfPluginProcessV2Alive finish if plugin process v2 alive.
	ActionNameFinishIfPluginProcessV2Alive = "finish_if_plugin_process_running_v2"
)

// NewActionFinishIfPluginProcessV2Alive finish if plugin process v2 alive.
func NewActionFinishIfPluginProcessV2Alive(capability *Capability) action.Definition {
	return &actionFinishIfPluginProcessV2Alive{
		daoPluginDeployment:  capability.StoragePlugin,
		daoProcessV2:         capability.StoragePlugin,
		daoOperationInstance: capability.StorageWorkflow,
		daoActionInstance:    capability.StorageWorkflow,
		daoHost:              capability.StorageTopo,
		gseHandlerProc:       capability.GSEHandler.NewHandlerProc(gse.WithProcNameSpace(procNameSpaceNodeMan)),
	}
}

// ActParamFinishIfPluginProcessV2Alive defines the parameters for actionFinishIfPluginProcessV2Alive.
type ActParamFinishIfPluginProcessV2Alive struct {
	pluginV2Utils.PluginActionStandardParam `json:",inline"`
}

type actionFinishIfPluginProcessV2Alive struct {
	daoPluginDeployment  pluginStg.IDaoPluginDeployment
	daoProcessV2         pluginStg.IDaoProcessV2
	daoOperationInstance workflow.IStorageOperationInstance
	daoActionInstance    workflow.IStorageActionInstance
	daoHost              topoStg.IStorageHost
	gseHandlerProc       gse.IHandlerProc
}

// Name returns the name of the action.
func (act *actionFinishIfPluginProcessV2Alive) Name() string {
	return ActionNameFinishIfPluginProcessV2Alive
}

// Version returns the version of the action.
func (act *actionFinishIfPluginProcessV2Alive) Version() string {
	return "1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionFinishIfPluginProcessV2Alive) Description() string {
	return "finish if plugin process v2 alive"
}

// Timeout returns the timeout of the action.
func (act *actionFinishIfPluginProcessV2Alive) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionFinishIfPluginProcessV2Alive) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionFinishIfPluginProcessV2Alive) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionFinishIfPluginProcessV2Alive) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionFinishIfPluginProcessV2Alive) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
func (act *actionFinishIfPluginProcessV2Alive) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamFinishIfPluginProcessV2Alive)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	// initialize standard data.
	std := pluginV2Utils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, param.PluginActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	nCtx := std.Context()
	deployInfo := std.DeployInfo()
	host, err := act.daoHost.GetHostByID(nCtx, deployInfo.Process.HostID)
	if err != nil {
		std.InstanceData().Log().
			Zh("获取主机信息失败, 主机id(%d), 错误(%s)", deployInfo.Process.HostID, err).
			En("fetch host info failed, host-id(%d), error(%s)", deployInfo.Process.HostID, err).
			Error()

		return err
	}

	pluginName := deployInfo.Process.PluginName
	programName := pluginProgramName(&deployInfo.Process, host.Dynamic.NodeOsType)
	processInfo, err := act.gseHandlerProc.QueryProcessInfo(nCtx, pluginName, programName, host.Dynamic.AgentID)
	if err != nil {
		return fmt.Errorf("failed to query process info: %w", err)
	}

	if err := act.daoProcessV2.UpdateProcessInfoV2(nCtx, deployInfo.Process.HostID, pluginName, processInfo); err != nil {
		return fmt.Errorf("failed to update process v2 info: %w", err)
	}

	if processInfo.Status == types.ProcessStatusRunning {
		targetVersion := deployInfo.InstallOptions.Version
		if processInfo.Version == "" || (targetVersion != "" && processInfo.Version != targetVersion) {
			std.InstanceData().Log().
				Zh("V2 插件进程已运行但运行版本为空或与目标版本不一致, 需继续安装目标版本, 主机id(%d), 插件名(%s), 运行版本(%s), 目标版本(%s)",
					host.HostID, pluginName, processInfo.Version, targetVersion).
				En("v2 plugin process is running with an empty or different version, continue to install the target version, "+
					"host-id(%d), plugin-name(%s), running-version(%s), target-version(%s)",
					host.HostID, pluginName, processInfo.Version, targetVersion).
				Info()

			return nil
		}

		std.InstanceData().Log().
			Zh("V2 插件进程已正常运行, 跳过后续流程, 主机id(%d), 插件名(%s), 进程状态(%s)",
				host.HostID, pluginName, processInfo.Status).
			En("v2 plugin process is already running, host-id(%d), plugin-name(%s), process-status(%s)",
				host.HostID, pluginName, processInfo.Status).
			Info()

		std.InstanceData().Content = conv.StructToMapIgnoreError(param)

		if err := pluginV2Utils.FinishOperationInstance(std, act.daoOperationInstance, act.daoActionInstance); err != nil {
			return fmt.Errorf("failed to finish operation instance: %w", err)
		}
	}

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionFinishIfPluginProcessV2Alive) DisplayNameZh() string {
	return "检测 V2 插件进程是否已经存活且版本一致，如果是则结束"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionFinishIfPluginProcessV2Alive) DisplayNameEn() string {
	return "check if plugin process is alive with the target version, if so then finish"
}
