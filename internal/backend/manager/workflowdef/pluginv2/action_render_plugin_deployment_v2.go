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
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/configpolicy"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/tool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameRenderPluginDeploymentV2 defines the action name.
	ActionNameRenderPluginDeploymentV2 = "render_plugin_deployment_v2"

	pluginCPULimitConfigKey = "plugin.base.cpu_percent_limit"
	pluginMemLimitConfigKey = "plugin.base.mem_percent_limit"
)

// NewActionRenderPluginDeploymentV2 ...
func NewActionRenderPluginDeploymentV2(capability *Capability) action.Definition {
	return &actionRenderPluginDeploymentV2{
		daoHost:             capability.StorageTopo,
		fileHandler:         capability.FileHandler,
		daoPluginDeployment: capability.StoragePlugin,
		storageConfigPolicy: capability.StorageConfigPolicy,
	}
}

// ActParamRenderPluginDeploymentV2 ...
type ActParamRenderPluginDeploymentV2 struct {
	pluginV2Utils.PluginActionStandardParam `json:",inline"`
}

// actionRenderPluginDeploymentV2 ...
type actionRenderPluginDeploymentV2 struct {
	daoHost             topoStg.IStorageHost
	fileHandler         file.IReleasePluginHandler
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	storageConfigPolicy configpolicy.IDaoConfigPolicyNode
}

// Name returns the name of the action.
func (act *actionRenderPluginDeploymentV2) Name() string {
	return ActionNameRenderPluginDeploymentV2
}

// Version returns the version of the action.
func (act *actionRenderPluginDeploymentV2) Version() string {
	return "1.0.0"
}

// Description returns the description of the action.
func (act *actionRenderPluginDeploymentV2) Description() string {
	return "render plugin deployment v2"
}

// Timeout returns the timeout of the action.
func (act *actionRenderPluginDeploymentV2) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionRenderPluginDeploymentV2) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionRenderPluginDeploymentV2) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionRenderPluginDeploymentV2) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionRenderPluginDeploymentV2) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
// nolint: funlen,gocognit
func (act *actionRenderPluginDeploymentV2) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamRenderPluginDeploymentV2)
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
	host, err := act.daoHost.GetHostByID(nCtx, std.DeployInfo().Process.HostID)
	if err != nil {
		return fmt.Errorf("failed to get host by id, host-id(%d): %w", std.DeployInfo().Process.HostID, err)
	}

	version := std.DeployInfo().InstallOptions.Version
	if version == "" {
		version = std.DeployInfo().Process.Info.Version
	}

	// setting process by plugin.
	std.DeployInfo().Process.Info = types.ProcessInfo{
		Version: version,
		AgentID: host.Dynamic.AgentID,
	}

	// setting process by plugin pkg.

	pluginPkg, err := act.fileHandler.GetReleasePlugin(nCtx, types.ReleasePluginKey{
		Generation: std.DeployInfo().Process.Generation,
		Platform:   std.DeployInfo().Process.Platform,
		Version:    version,
		Name:       std.DeployInfo().Process.PluginPkgName,
	})
	if err != nil {
		return fmt.Errorf("failed to get plugin pkg by name, plugin-pkg-name(%s): %w", std.DeployInfo().Process.PluginPkgName, err)
	}
	if !pluginPkg.Enabled {
		return fmt.Errorf("plugin pkg is not enabled, plugin-pkg-name(%s), version(%s)", std.DeployInfo().Process.PluginPkgName, version)
	}

	std.DeployInfo().Process.Controller = pluginPkg.PluginController

	programName := pluginProgramName(&std.DeployInfo().Process, std.DeployInfo().Process.Platform.OS)

	pidFileName := fmt.Sprintf("%s.pid", std.DeployInfo().Process.PluginPkgName)
	pidFilePath := tool.JoinPath(std.DeployInfo().Process.Platform.OS, std.DeployInfo().BaseRuntime.RunDir, pidFileName)

	var mainConfigPath string
	for _, configTemplate := range pluginPkg.ConfigTemplates {
		if !configTemplate.IsMainConfig {
			continue
		}

		mainConfigPath = tool.JoinPath(std.DeployInfo().Process.Platform.OS, std.DeployInfo().BaseRuntime.PluginHomeDir,
			configTemplate.FilePath, configTemplate.Name)

		break
	}

	// TODO: 接入配置管理
	if err = pluginV2Utils.EnsureHostLoginUser(std, host); err != nil {
		return err
	}
	if err = pluginV2Utils.EnsureHostOperateUser(std, host); err != nil {
		return err
	}

	std.DeployInfo().Process.Identity = types.ProcessIdentity{
		Name:       programName,
		SetupPath:  std.DeployInfo().BaseRuntime.PluginHomeDir,
		PidPath:    pidFilePath,
		ConfigPath: mainConfigPath,
		LogPath:    std.DeployInfo().BaseRuntime.LogDir,
		User:       host.Dynamic.OperateUser,
	}

	// nolint: mnd
	std.DeployInfo().Process.Resource = types.ProcessResource{
		CPULimitPercent: 10,
		MemLimitPercent: 10,
	}

	// TODO: 接入配置管理
	// nolint: mnd
	std.DeployInfo().Process.MonitorPolicy = types.ProcessMonitorPolicy{
		RestartType:    types.ProcessRestartTypeAuto,
		StartCheckSecs: 5,
		StopCheckSecs:  5,
		OpTimeoutSecs:  5,
	}

	if err := act.MatchConfigPolicy(std, host); err != nil {
		return fmt.Errorf("try match plugin config policy failed: %w", err)
	}

	if std.DeployInfo().InstallOptions.CustomSpec != nil {
		std.InstanceData().Log().
			Zh("存在自定义插件Spec，覆盖进程资源及监控策略.").
			En("Custom plugins Spec exist, overriding process resource and monitoring policies.").
			Info()
		std.DeployInfo().Process.Resource = std.DeployInfo().InstallOptions.CustomSpec.Resource
		std.DeployInfo().Process.MonitorPolicy = std.DeployInfo().InstallOptions.CustomSpec.MonitorPolicy
	}

	return nil
}

func (act *actionRenderPluginDeploymentV2) MatchConfigPolicy(std *pluginV2Utils.PluginActionStandarder, host *types.Host) error {
	std.InstanceData().Log().
		Zh("匹配配置策略. "+
			"biz-id(%d), networkarea-id(%d), networkunit-id(%d), os-type(%s), cpu-arch(%s), role(%s), host-id(%d), plugin-name(%s)",
			host.Static.BizID,
			host.Static.NetworkAreaID,
			host.Dynamic.NetworkUnitID,
			host.Dynamic.NodeOsType,
			host.Dynamic.NodeCPUArch,
			host.Dynamic.NodeRole,
			host.HostID,
			std.DeployInfo().Process.PluginName).
		En("match config policy. "+
			"biz-id(%d), networkarea-id(%d), networkunit-id(%d), os-type(%s), cpu-arch(%s), role(%s), host-id(%d), plugin-name(%s)",
			host.Static.BizID,
			host.Static.NetworkAreaID,
			host.Dynamic.NetworkUnitID,
			host.Dynamic.NodeOsType,
			host.Dynamic.NodeCPUArch,
			host.Dynamic.NodeRole,
			host.HostID,
			std.DeployInfo().Process.PluginName).
		Info()

	matchResult, err := act.storageConfigPolicy.MatchConfigPolicyPlugin(std.Context(),
		host.Static.BizID, host.Static.NetworkAreaID, host.Dynamic.NetworkUnitID,
		host.Dynamic.NodeOsType, host.Dynamic.NodeCPUArch,
		std.DeployInfo().Process.PluginName, host.HostID)
	if err != nil {
		return fmt.Errorf("failed to match plugin config policy, plugin-name(%s), host-id(%d): %w",
			std.DeployInfo().Process.PluginName, host.HostID, err)
	}
	if matchResult != nil {
		for _, p := range matchResult.MatchedPolicies {
			std.InstanceData().Log().
				Zh("命中原始策略. configpolicy-id(%d), configpolicy-name(%s)", p.PolicyID, p.PolicyName).
				En("matched original policy. configpolicy-id(%d), configpolicy-name(%s)", p.PolicyID, p.PolicyName).
				Info()
		}

		if err = overridePluginResource(matchResult.MergedConfig, &std.DeployInfo().Process.Resource); err != nil {
			return fmt.Errorf("failed to override plugin resource: %w", err)
		}
	}

	return nil
}

func overridePluginResource(config map[string]any, resource *types.ProcessResource) error {
	for key, value := range config {
		switch key {
		case pluginCPULimitConfigKey:
			limit, err := conv.ToInt64(value)
			if err != nil {
				return fmt.Errorf("invalid plugin CPU limit: %w", err)
			}

			if limit < 0 {
				return fmt.Errorf("cpu_percent_limit in policy can not be negative, limit: %d", limit)
			}

			resource.CPULimitPercent = float64(limit)
		case pluginMemLimitConfigKey:
			limit, err := conv.ToInt64(value)
			if err != nil {
				return fmt.Errorf("invalid plugin memory limit: %w", err)
			}

			if limit < 0 {
				return fmt.Errorf("mem_percent_limit in policy can not be negative, limit: %d", limit)
			}

			resource.MemLimitPercent = float64(limit)
		}
	}

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionRenderPluginDeploymentV2) DisplayNameZh() string {
	return "渲染 V2 插件部署"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionRenderPluginDeploymentV2) DisplayNameEn() string {
	return "Render V2 Plugin Deployment"
}

func pluginProgramName(process *types.Process, osType criteria.OSType) string {
	// Prechecks can run before the release package is resolved.
	name := conv.NonEmptyOr(process.PluginPkgName, process.PluginName)
	if osType == criteria.OSWindows {
		return name + ".exe"
	}

	return name
}
