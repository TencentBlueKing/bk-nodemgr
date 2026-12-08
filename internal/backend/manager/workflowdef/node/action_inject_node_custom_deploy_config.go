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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameInjectNodeCustomDeployConfig defines the action name.
	ActionNameInjectNodeCustomDeployConfig = "inject_node_custom_deploy_config"
)

// NewActionInjectNodeCustomDeployConfig get a new action.
func NewActionInjectNodeCustomDeployConfig(capability *Capability) action.Definition {
	return &actionInjectNodeCustomDeployConfig{
		storageNodeDeployment: capability.StorageNode,
		storageHost:           capability.StorageTopo,
		storageDomainGse:      capability.StorageTopo,
	}
}

// ActParamInjectNodeCustomDeployConfig this is the param for render deployment.
type ActParamInjectNodeCustomDeployConfig struct {
	nodeUtils.NodeActionStandardParam `json:",inline"`
}

type actionInjectNodeCustomDeployConfig struct {
	storageNodeDeployment nodeStg.IDaoNodeDeployment
	storageHost           topoStg.IStorageHost
	storageDomainGse      topoStg.IStorageDomainGse
}

// Name returns the name of the action.
func (act *actionInjectNodeCustomDeployConfig) Name() string {
	return ActionNameInjectNodeCustomDeployConfig
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionInjectNodeCustomDeployConfig) DisplayNameZh() string {
	return "注入节点自定义部署配置"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionInjectNodeCustomDeployConfig) DisplayNameEn() string {
	return "Inject Node Custom Deploy Config"
}

// Version returns the version of the action.
func (act *actionInjectNodeCustomDeployConfig) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionInjectNodeCustomDeployConfig) Description() string {
	return "inject node custom deploy config"
}

// Timeout returns the timeout of the action.
func (act *actionInjectNodeCustomDeployConfig) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionInjectNodeCustomDeployConfig) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionInjectNodeCustomDeployConfig) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionInjectNodeCustomDeployConfig) MaxRetryCount() uint {
	return 1 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionInjectNodeCustomDeployConfig) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
// nolint: lll
func (act *actionInjectNodeCustomDeployConfig) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamInjectNodeCustomDeployConfig)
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

	osType := std.DeployInfo().Host.Dynamic.NodeOsType
	deployConstant, err := deployconstant.GetNodeDeployConf(std.DeployInfo().Host.Dynamic.NodeGeneration, osType)
	if err != nil {
		return fmt.Errorf("failed to get node deploy conf: %w", err)
	}

	customDeployConfig, err := act.storageDomainGse.GetNetworkUnitCustomDeployConfig(
		std.Context(), std.DeployInfo().Host.Dynamic.NetworkUnitID, std.DeployInfo().Host.Dynamic.NodeOsType)
	if err != nil {
		return fmt.Errorf("failed to get network unit custom deploy config: %w", err)
	}

	nodeRole := std.DeployInfo().Host.Dynamic.NodeRole

	// update deploy constant with custom deploy config if custom deploy config exists
	if customDeployConfig != nil {
		// override BaseDeployDir and generate corresponding configuration
		if customDeployConfig.NodeRuntime.BaseDeployDir != "" {
			deployConstant.BaseDeployDir = customDeployConfig.NodeRuntime.BaseDeployDir
		}

		// override BaseWorkDir and generate corresponding configuration
		if customDeployConfig.InstallerRuntime.BaseWorkDir != "" {
			deployConstant.BaseWorkDir = customDeployConfig.InstallerRuntime.BaseWorkDir
		}
	}

	if std.DeployInfo().InstallerRuntime.BaseWorkDir != "" {
		deployConstant.BaseWorkDir = std.DeployInfo().InstallerRuntime.BaseWorkDir
	}

	if err := deployconstant.ValidateDeployDir(osType, deployConstant.BaseWorkDir); err != nil {
		return fmt.Errorf("invalid installer base_work_dir: %w", err)
	}
	if err := deployconstant.ValidateDeployDir(osType, deployConstant.BaseDeployDir); err != nil {
		return fmt.Errorf("invalid node base_deploy_dir: %w", err)
	}

	// installer workdir priority: user specified in info > network unit custom deploy config > deploy constant default.
	std.DeployInfo().InstallerRuntime.BaseWorkDir = deployConstant.BaseWorkDir
	loginWorkDir, operateWorkDir, err := nodeWorkDirs(std, deployConstant)
	if err != nil {
		return err
	}
	std.DeployInfo().InstallerRuntime.LoginWorkDir = loginWorkDir
	std.DeployInfo().InstallerRuntime.OperateWorkDir = operateWorkDir
	std.DeployInfo().InstallerRuntime.HTTPProxyOverride = deployConstant.HTTPProxyOverride
	std.DeployInfo().InstallerRuntime.HTTPProxyAddress = deployConstant.HTTPProxyAddress

	firewall, err := effectiveFirewall(deployConstant.Firewall, customDeployConfig)
	if err != nil {
		return fmt.Errorf("failed to resolve firewall config: %w", err)
	}
	std.DeployInfo().InstallerRuntime.Firewall = firewall

	std.DeployInfo().BaseRuntime = types.DeploymentBaseRuntime{
		BaseDeployDir:     deployConstant.BaseDeployDir,
		DeployDir:         deployConstant.GenerateDeployDir(),
		HomeDir:           deployConstant.GenerateNodeHomeDir(nodeRole),
		DataIPC:           conv.NonEmptyOr(customDeployConfig.NodeRuntime.DataIPC, deployConstant.GenerateDataIPC(nodeRole)),
		PluginIPC:         conv.NonEmptyOr(customDeployConfig.NodeRuntime.PluginIPC, deployConstant.GeneratePluginIPC(nodeRole)),
		ExtraConfigDir:    deployConstant.ExtraConfigDir,
		LogDir:            conv.NonEmptyOr(customDeployConfig.NodeRuntime.LogDir, deployConstant.LogDir),
		ProxyFileCacheDir: deployConstant.ProxyFileCacheDir,
		ZoneID:            conv.NonEmptyOr(customDeployConfig.NodeRuntime.ZoneID, deployConstant.ZoneID),
		CityID:            conv.NonEmptyOr(customDeployConfig.NodeRuntime.CityID, deployConstant.CityID),
	}

	std.InstanceData().Log().
		Zh("注入节点自定义部署配置成功, 当前部署配置为(%+v), Installer部署配置为(%+v)", std.DeployInfo().BaseRuntime, std.DeployInfo().InstallerRuntime).
		En("inject node custom deploy config successfully, current deploy config(%+v), Installer deploy config(%+v)", std.DeployInfo().BaseRuntime, std.DeployInfo().InstallerRuntime).
		Info()

	return nil
}

// effectiveFirewall resolves the firewall snapshot of a deployment: a unit firewall, including an explicit
// empty one that disables firewall setup, replaces the deployment default as a whole.
func effectiveFirewall(
	deployDefault types.DeploymentFirewall, customDeployConfig *types.CustomDeployConfig,
) (*types.DeploymentFirewall, error) {

	firewall := deployDefault
	if customDeployConfig != nil && customDeployConfig.InstallerRuntime.Firewall != nil {
		firewall = *customDeployConfig.InstallerRuntime.Firewall
	}

	normalized, err := firewall.Normalize()
	if err != nil {
		return nil, err
	}

	return &normalized, nil
}

// nodeWorkDirs returns the two installer workspaces of a deployment, one per operation
// channel: the login workdir for login-channel actions (SSH/WMI/manual installs), isolated
// under the host login user, and the operate workdir for GSE-channel actions, isolated
// under the operate user. Each action picks the one matching the channel it physically
// uses, so file ownership never crosses between channels. The login workspace carries a
// "_sudo" suffix when the install escalates through sudo, since its artifacts differ from
// a sudo-less install.
func nodeWorkDirs(std *nodeUtils.NodeActionStandarder, deployConf deployconstant.NodeDeployConf) (string, string, error) {
	host := std.DeployInfo().Host.Dynamic
	loginKey := host.LoginUser
	if std.DeployInfo().InstallOptions.IsSudo {
		loginKey += "_sudo"
	}

	operateUser, err := gse.ResolveOperateUser(host.NodeOsType, host.OperateUser)
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve operate user, os-type(%s): %w", host.NodeOsType, err)
	}

	return deployConf.GenerateWorkDir(loginKey), deployConf.GenerateWorkDir(operateUser.String()), nil
}
