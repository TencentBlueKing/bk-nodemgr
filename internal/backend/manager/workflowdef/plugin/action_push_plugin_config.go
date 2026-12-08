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
	"fmt"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNamePushPluginConfig the name of the action definition.
	ActionNamePushPluginConfig = "push_plugin_config"
)

// NewActionPushPluginConfig new an action.
func NewActionPushPluginConfig(capability *Capability) action.Definition {
	return &actionPushPluginConfig{
		daoPluginDeployment: capability.StoragePlugin,
		daoHost:             capability.StorageTopo,
		gseHandler:          capability.GSEHandler,
	}
}

// ActParamPushPluginConfig defines the parameters for actionPushPluginConfig.
type ActParamPushPluginConfig struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
	OnlyPushSubConfig                     bool `json:"only_push_sub_config"` // only push sub config files, not main config file
}

type actionPushPluginConfig struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoHost             topoStg.IStorageHost
	gseHandler          gse.IHandler
}

// Name returns the name of the action.
func (act *actionPushPluginConfig) Name() string {
	return ActionNamePushPluginConfig
}

// Version returns the version of the action.
func (act *actionPushPluginConfig) Version() string {
	return "1.0.0"
}

// Description returns the description of the action.
func (act *actionPushPluginConfig) Description() string {
	return "push plugin config by gse"
}

// Timeout returns the timeout of the action.
func (act *actionPushPluginConfig) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionPushPluginConfig) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionPushPluginConfig) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionPushPluginConfig) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionPushPluginConfig) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
func (act *actionPushPluginConfig) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamPushPluginConfig)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	std := pluginUtils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, param.PluginActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	host, err := act.daoHost.GetHostByID(std.Context(), std.DeployInfo().Process.HostID)
	if err != nil {
		return err
	}

	if err = pluginUtils.EnsureHostLoginUser(std, host); err != nil {
		return err
	}
	if err = pluginUtils.EnsureHostOperateUser(std, host); err != nil {
		return err
	}

	pluginConf, err := act.daoPluginDeployment.GetPluginDeploymentPluginConfConfigFilesDetail(std.Context(), std.Token())
	if err != nil {
		return err
	}

	tasks, err := act.buildPushFileTask(std, host, pluginConf, param.OnlyPushSubConfig)
	if err != nil {
		std.InstanceData().Log().
			Zh("构建推送插件配置文件任务失败, 主机(%d), 错误: %s", host.HostID, err).
			En("build push plugin config file task failed, host(%d), error: %s", host.HostID, err).
			Error()

		return err
	}

	if len(tasks) == 0 {
		std.InstanceData().Log().
			Zh("无需推送插件配置").
			En("no plugin config need to push").
			Info()

		return nil
	}

	std.InstanceData().Log().
		Zh("开始推送 %d 个插件配置文件到主机(%d)", len(tasks), host.HostID).
		En("start to push %d plugin config files to host(%d)", len(tasks), host.HostID).
		Info()

	taskID, err := act.gseHandler.PushFile(std.Context(), tasks...)
	if err != nil {
		return err
	}

	result, err := act.gseHandler.QueryPushFileFinalResult(std.Context(), taskID)
	if err != nil {
		return err
	}

	for _, r := range result {
		if r.ErrorCode != 0 {
			return fmt.Errorf("push config file(%s) failed, task-id(%s), err-code(%d), err-msg(%s)",
				r.FileName, taskID, r.ErrorCode, r.ErrorMessage)
		}
	}

	std.InstanceData().Log().
		Zh("推送插件配置全部完成, task-id(%s)", taskID).
		En("push plugin config all done, task-id(%s).", taskID).
		Info()

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionPushPluginConfig) DisplayNameZh() string {
	return "推送插件配置"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionPushPluginConfig) DisplayNameEn() string {
	return "Push Plugin Config"
}

func (act *actionPushPluginConfig) buildPushFileTask(
	std *pluginUtils.PluginActionStandarder, host *types.Host, pluginConf []*types.PluginConfigDetail, onlyPushSubConfig bool) (
	[]*types.PushFileDetail, error) {

	tasks := make([]*types.PushFileDetail, 0, len(pluginConf))
	for _, pluginConfDetail := range pluginConf {
		if pluginConfDetail == nil || (onlyPushSubConfig && pluginConfDetail.IsMainConfig) {
			continue
		}

		storeDir := std.DeployInfo().BaseRuntime.ConfigDir
		if !pluginConfDetail.IsMainConfig {
			storeDir = std.DeployInfo().BaseRuntime.SubConfigDir
		}

		if err := pluginUtils.CheckDirPathSafe(storeDir, std.DeployInfo().Process.Platform.OS); err != nil {
			std.InstanceData().Log().
				Zh("检查配置文件目标目录安全失败, 目录(%s)", storeDir).
				En("check config target dir safe failed, dir(%s)", storeDir).
				Info()

			return tasks, fmt.Errorf("check config target dir safe failed, dir(%s): %w", storeDir, err)
		}

		tasks = append(tasks, &types.PushFileDetail{
			FileName:    pluginConfDetail.EffectiveFileName(),
			FileContent: pluginConfDetail.Content,
			StoreDir:    storeDir,
			Owner:       host.Dynamic.OperateUser,
			Endpoints:   []*types.Endpoint{{AgentID: host.Dynamic.AgentID}},
		})

		std.InstanceData().Log().
			Zh("准备推送插件配置文件(%s)到主机(%d), 目录(%s)", pluginConfDetail.EffectiveFileName(), host.HostID, storeDir).
			En("prepare to push plugin config file(%s) to host(%d) in dir(%s)", pluginConfDetail.EffectiveFileName(), host.HostID, storeDir).
			Info()
	}

	return tasks, nil
}
