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

package node

import (
	"errors"
	"fmt"
	"time"

	nodeUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/node/utils"
	nodeStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/node"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/discover"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/tool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/installer"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameUninstallPagent defines the action name.
	ActionNameUninstallPagent = "uninstall_pagent"

	uninstallPagentScriptTimeout = 10 * time.Minute
)

// NewActionUninstallPagent get a new action.
func NewActionUninstallPagent(capability *Capability) action.Definition {
	return &actionUninstallPagent{
		storageNodeDeployment: capability.StorageNode,
		storageHost:           capability.StorageTopo,
		storageNetworkUnit:    capability.StorageTopo,
		provider:              capability.DiscoverProvider,
		gseHandler:            capability.GSEHandler,
		storageActionInstance: capability.StorageWorkflow,
	}
}

// ActionParamUninstallPagent defines the action param.
type ActionParamUninstallPagent struct {
	nodeUtils.NodeActionStandardParam `json:",inline"`
}

type actionUninstallPagent struct {
	storageNodeDeployment nodeStg.IDaoNodeDeployment
	storageHost           topoStg.IStorageHost
	storageNetworkUnit    topoStg.IStorageNetworkUnit
	provider              discover.IProvider
	gseHandler            gse.IHandler
	storageActionInstance workflow.IStorageActionInstance
}

// Name returns the name of the action.
func (act *actionUninstallPagent) Name() string {
	return ActionNameUninstallPagent
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionUninstallPagent) DisplayNameZh() string {
	return "卸载 P-Agent"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionUninstallPagent) DisplayNameEn() string {
	return "Uninstall P-Agent"
}

// Version returns the version of the action.
func (act *actionUninstallPagent) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionUninstallPagent) Description() string {
	return "uninstall pagent through relay callback"
}

// Timeout returns the timeout of the action.
func (act *actionUninstallPagent) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionUninstallPagent) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionUninstallPagent) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionUninstallPagent) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionUninstallPagent) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
// nolint: funlen,nonamedreturns
// NOCC: golint/fnsize(func design is not suitable for splitting).
func (act *actionUninstallPagent) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActionParamUninstallPagent)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	// initialize standard data.
	std := nodeUtils.NewNodeActionStandarder(act.storageNodeDeployment, act.storageHost)
	if err = std.Initialize(ctx, param.NodeActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	// let the callback server known which action to mark and log.
	if err := std.SaveBlockingActionName(ActionNameWaitInstallerComplete); err != nil {
		return fmt.Errorf("failed to save blocking action name: %w", err)
	}

	// select matching tools.
	toolName, err := tool.FormatInstallerName(std.DeployInfo().Host.Dynamic.NodeOsType, std.DeployInfo().Host.Dynamic.NodeCPUArch)
	if err != nil {
		return err
	}

	callbackEndpoints, _, err := nodeUtils.GenerateNodeInstallerServerEndpoints(
		std, act.provider, nodeUtils.NodeInstallerEndpointSourceRelay)
	if err != nil {
		return fmt.Errorf("failed to generate node installer server endpoints: %w", err)
	}

	uninstallParams := &installer.NodeUninstallParams{
		NodeCommonParams: installer.NodeCommonParams{
			DeployEnv:         system.GetEnv(),
			Generation:        int(std.DeployInfo().Host.Dynamic.NodeGeneration),
			NodeRole:          string(std.DeployInfo().Host.Dynamic.NodeRole),
			BaseWorkDir:       std.DeployInfo().InstallerRuntime.BaseWorkDir,
			InstallerWorkDir:  std.DeployInfo().InstallerRuntime.OperateWorkDir,
			BaseDeployDir:     std.DeployInfo().BaseRuntime.BaseDeployDir,
			HTTPProxyOverride: std.DeployInfo().InstallerRuntime.HTTPProxyOverride,
			HTTPProxyAddress:  std.DeployInfo().InstallerRuntime.HTTPProxyAddress,
		},
		InstallerFileName: toolName,
		CallbackSvrAddr:   nodeUtils.BuildServerURLs(callbackEndpoints...),
		DeployToken:       std.Token(),
		OperInstID:        std.InstanceData().OperationInstanceID,
	}
	uninstallParams.FirewallFeatures, uninstallParams.FirewallRemoteIPs = installer.NodeFirewallFlagValues(
		std.DeployInfo().InstallerRuntime.Firewall)

	std.InstanceData().Log().
		Zh("relay 回调服务地址(%s)", uninstallParams.CallbackSvrAddr).
		En("relay callback svr addr(%s)", uninstallParams.CallbackSvrAddr).
		Info()

	err = saveWaitInstallerPrivateData(
		std.Context(), act.storageActionInstance, std.InstanceData().OperationInstanceID,
		false, false)
	if err != nil {
		return err
	}

	// Execute the pagent uninstall script.
	if std.DeployInfo().Host.Dynamic.NodeOsType == criteria.OSWindows {
		return act.doUninstallWindows(std, uninstallParams)
	}

	return act.doUninstallUnix(std, uninstallParams)
}

// nolint: perfsprint
func (act *actionUninstallPagent) doUninstallUnix(std *nodeUtils.NodeActionStandarder, param *installer.NodeUninstallParams) error {
	uninstallScript, err := installer.RenderUnixLaunchScript(param.InstallerWorkDir, param.ToUnixScript)
	if err != nil {
		return fmt.Errorf("failed to render node uninstall script: %w", err)
	}
	std.InstanceData().Log().
		Zh("卸载节点脚本: %s", uninstallScript).
		En("uninstall node script: %s", uninstallScript).
		Info()

	operateUser, err := gse.ResolveOperateUser(std.DeployInfo().Host.Dynamic.NodeOsType, std.DeployInfo().Host.Dynamic.OperateUser)
	if err != nil {
		return fmt.Errorf("failed to resolve operate user: %w", err)
	}

	taskID, err := act.gseHandler.ExecuteScript(std.Context(),
		types.ScriptTypeBash,
		uninstallScript,
		uninstallPagentScriptTimeout,
		&types.EndpointWithAuth{
			User: operateUser.String(),
			Endpoint: types.Endpoint{
				AgentID: std.DeployInfo().Host.Dynamic.AgentID,
			},
		})
	if err != nil {
		return fmt.Errorf("failed to execute uninstall script: %w", err)
	}
	std.InstanceData().Log().
		Zh("卸载节点 task-id: %s", taskID).
		En("uninstall node task-id: %s", taskID).
		Info()

	return nil
}

// nolint: perfsprint
func (act *actionUninstallPagent) doUninstallWindows(std *nodeUtils.NodeActionStandarder, param *installer.NodeUninstallParams) error {
	uninstallScript, err := installer.RenderWindowsCommand(param.InstallerWorkDir, param.ToWindowsScript)
	if err != nil {
		return fmt.Errorf("failed to render node uninstall script: %w", err)
	}
	std.InstanceData().Log().
		Zh("卸载节点脚本: %s", uninstallScript).
		En("uninstall node script: %s", uninstallScript).
		Info()

	operateUser, err := gse.ResolveOperateUser(std.DeployInfo().Host.Dynamic.NodeOsType, std.DeployInfo().Host.Dynamic.OperateUser)
	if err != nil {
		return fmt.Errorf("failed to resolve operate user: %w", err)
	}

	taskID, err := act.gseHandler.ExecuteScript(std.Context(),
		types.ScriptTypeBat,
		uninstallScript,
		uninstallPagentScriptTimeout,
		&types.EndpointWithAuth{
			User: operateUser.String(),
			Endpoint: types.Endpoint{
				AgentID: std.DeployInfo().Host.Dynamic.AgentID,
			},
		})
	if err != nil {
		return fmt.Errorf("failed to execute uninstall script: %w", err)
	}
	std.InstanceData().Log().
		Zh("卸载节点 task-id: %s", taskID).
		En("uninstall node task-id: %s", taskID).
		Info()

	return nil
}
