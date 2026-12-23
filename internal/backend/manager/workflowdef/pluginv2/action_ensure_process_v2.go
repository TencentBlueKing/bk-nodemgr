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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameEnsureProcessV2 identifies the action that ensures a V2 process record exists and matches GSE state.
	ActionNameEnsureProcessV2 = "ensure_process_v2"
)

// NewActionEnsureProcessV2 returns an action that queries GSE and syncs or creates the V2 process record.
func NewActionEnsureProcessV2(capability *Capability) action.Definition {
	return &actionEnsureProcessV2{
		daoPluginDeployment: capability.StoragePlugin,
		daoProcessV2:        capability.StoragePlugin,
		daoHost:             capability.StorageTopo,
		gseHandlerProc:      capability.GSEHandler.NewHandlerProc(gse.WithProcNameSpace(procNameSpaceNodeMan)),
	}
}

// ActParamEnsureProcessV2 defines the parameters for actionEnsureProcessV2.
type ActParamEnsureProcessV2 struct {
	pluginV2Utils.PluginActionStandardParam `json:",inline"`
}

// actionEnsureProcessV2 queries GSE process state first, then updates existing record info or creates a missing record.
type actionEnsureProcessV2 struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoProcessV2        pluginStg.IDaoProcessV2
	daoHost             topoStg.IStorageHost
	gseHandlerProc      gse.IHandlerProc
}

// Name returns the name of the action.
func (act *actionEnsureProcessV2) Name() string {
	return ActionNameEnsureProcessV2
}

// Version returns the version of the action.
func (act *actionEnsureProcessV2) Version() string {
	return "1.0.0"
}

// Description returns the description of the action.
func (act *actionEnsureProcessV2) Description() string {
	return "ensure the V2 process record exists"
}

// Timeout returns the timeout of the action.
func (act *actionEnsureProcessV2) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionEnsureProcessV2) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionEnsureProcessV2) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionEnsureProcessV2) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionEnsureProcessV2) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
func (act *actionEnsureProcessV2) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamEnsureProcessV2)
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
	deployProcess := std.DeployInfo().Process
	host, err := act.daoHost.GetHostByID(nCtx, deployProcess.HostID)
	if err != nil {
		std.InstanceData().Log().
			Zh("获取主机信息失败, 主机id(%d), 错误(%s)", deployProcess.HostID, err).
			En("fetch host info failed, host-id(%d), error(%s)", deployProcess.HostID, err).
			Error()

		return fmt.Errorf("failed to get host by id, host-id(%d): %w", deployProcess.HostID, err)
	}
	if host.Dynamic == nil {
		return fmt.Errorf("host dynamic info is empty, host-id(%d)", deployProcess.HostID)
	}

	// Query GSE first so query failures do not create stale records in process_v2.
	processInfo, err := act.gseHandlerProc.QueryProcessInfo(nCtx, deployProcess.PluginName, deployProcess.PluginName, host.Dynamic.AgentID)
	if err != nil {
		return fmt.Errorf("failed to query process info from gse, host-id(%d), plugin-name(%s): %w",
			deployProcess.HostID, deployProcess.PluginName, err)
	}

	std.InstanceData().Log().
		Zh("查询 GSE V2 进程状态成功, plugin-name(%s), host-id(%d), status(%s), version(%s), pid(%d), autostart(%t)",
			deployProcess.PluginName, deployProcess.HostID, processInfo.Status, processInfo.Version, processInfo.Pid, processInfo.AutoStart).
		En("queried v2 process info from gse, plugin-name(%s), host-id(%d), status(%s), version(%s), pid(%d), autostart(%t)",
			deployProcess.PluginName, deployProcess.HostID, processInfo.Status, processInfo.Version, processInfo.Pid, processInfo.AutoStart).
		Info()

	exist, err := act.daoProcessV2.ExistProcessV2(nCtx, deployProcess.HostID, deployProcess.PluginName)
	if err != nil {
		return fmt.Errorf("failed to check process v2 exist: %w", err)
	}

	if exist {
		// Only refresh runtime info so existing or migrated identity/controller/runtime fields stay intact.
		if err = act.daoProcessV2.UpdateProcessInfoV2(nCtx, deployProcess.HostID, deployProcess.PluginName, processInfo); err != nil {
			return fmt.Errorf("failed to update process v2 info: %w", err)
		}

		std.InstanceData().Log().
			Zh("已按 GSE 状态更新 V2 进程信息, plugin-name(%s), host-id(%d), status(%s), version(%s)",
				deployProcess.PluginName, deployProcess.HostID, processInfo.Status, processInfo.Version).
			En("updated v2 process info from gse, plugin-name(%s), host-id(%d), status(%s), version(%s)",
				deployProcess.PluginName, deployProcess.HostID, processInfo.Status, processInfo.Version).
			Info()

		return nil
	}

	platform := deployProcess.Platform
	platform.OS = conv.NonEmptyOr(platform.OS, host.Dynamic.NodeOsType)
	platform.Arch = conv.NonEmptyOr(platform.Arch, host.Dynamic.NodeCPUArch)
	if platform.OS == "" || platform.Arch == "" {
		return fmt.Errorf("failed to resolve process platform, host-id(%d), plugin-name(%s), os(%s), arch(%s)",
			deployProcess.HostID, deployProcess.PluginName, platform.OS, platform.Arch)
	}

	// For a brand-new install (no DB record and not running in GSE), initialize with init status and target version
	// instead of persisting GSE's stopped/empty observation.
	createInfo := *processInfo
	if processInfo.Status != types.ProcessStatusRunning {
		createInfo = types.ProcessInfo{
			Version: std.DeployInfo().InstallOptions.Version,
			AgentID: host.Dynamic.AgentID,
			Status:  types.ProcessStatusInit,
		}
	}

	process := types.Process{
		TenantID:      nCtx.TenantID(),
		HostID:        deployProcess.HostID,
		BizID:         deployProcess.BizID,
		PluginName:    deployProcess.PluginName,
		PluginGroup:   deployProcess.PluginGroup,
		PluginPkgName: deployProcess.PluginPkgName,
		Generation:    deployProcess.Generation,
		Platform:      platform,
		Info:          createInfo,
	}

	if err = act.daoProcessV2.CreateProcessV2(nCtx, &process); err != nil {
		return fmt.Errorf("failed to create process v2: %w", err)
	}

	std.InstanceData().Log().
		Zh("成功创建 V2 进程记录, plugin-name(%s), host-id(%d), status(%s), version(%s)",
			process.PluginName, process.HostID, createInfo.Status, createInfo.Version).
		En("created v2 process record, plugin-name(%s), host-id(%d), status(%s), version(%s)",
			process.PluginName, process.HostID, createInfo.Status, createInfo.Version).
		Info()

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionEnsureProcessV2) DisplayNameZh() string {
	return "确保并同步 V2 进程记录"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionEnsureProcessV2) DisplayNameEn() string {
	return "Ensure and Sync V2 Process Record"
}
