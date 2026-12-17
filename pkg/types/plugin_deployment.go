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

package types // nolint: revive

import (
	"fmt"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/google/uuid"
)

// PluginDeployment this is the info for plugin deployment.
type PluginDeployment struct {
	Token      string
	Info       *PluginDeploymentInfo
	PluginConf *PluginDeploymentPluginConf
}

// NewPluginDeployment new a plugin deployment.
func NewPluginDeployment(info *PluginDeploymentInfo, conf *PluginDeploymentPluginConf) *PluginDeployment {
	if info.RequirementOptions.ApplyRequirementIDs == nil {
		info.RequirementOptions.ApplyRequirementIDs = []string{}
	}
	if info.RequirementOptions.RemoveRequirementIDs == nil {
		info.RequirementOptions.RemoveRequirementIDs = []string{}
	}

	return &PluginDeployment{
		Token:      strings.ReplaceAll(uuid.New().String(), "-", ""),
		Info:       info,
		PluginConf: conf,
	}
}

// PluginDeploymentPluginConf defines the plugin config.
type PluginDeploymentPluginConf struct {
	// Set is the management set of plugin process configs.
	Set string

	// TemplateRenderer is the template renderer for plugin process.
	TemplateRenderer TemplateRendererType

	// ConfigFilesDetail is the config file detail for plugin process.
	ConfigFilesDetail []*PluginConfigDetail

	// SystemConfigContext is the system config context for plugin process.
	SystemConfigContext map[string]any

	// CustomConfigContext is the custom config context for plugin process.
	CustomConfigContext map[string]any

	// RemoveConfigFileName is the list of config files to be removed.
	RemoveConfigFileName []string

	// RemoveAllConfigs indicates whether all persisted process config records should be removed.
	// When false, only the records named by RemoveConfigFileName are removed.
	RemoveAllConfigs bool
}

// PluginConfigDetail defines the plugin config detail.
type PluginConfigDetail struct {
	// Name identifies the config independently of its destination filename.
	Name string

	// FileName is the destination filename, resolved by the configuration entry point.
	FileName string

	// TemplateName is the original plugin template config name.
	TemplateName string

	// Content is the config file content.
	Content string

	// IsMainConfig indicates whether it is the main configuration file.
	IsMainConfig bool

	// FilePath is the relative path of the config file to the deploydir deployed by the plugin
	FilePath string
}

// PluginDeploymentSnapshot preserves the target host attributes at deployment creation.
type PluginDeploymentSnapshot struct {
	HostID        int64
	BizID         int64
	InnerIPList   []string
	InnerIPV6List []string
	NetworkAreaID int64
	NetworkUnitID int64
}

// NewPluginDeploymentSnapshot builds a snapshot from the target host.
func NewPluginDeploymentSnapshot(host *Host) *PluginDeploymentSnapshot {
	if host == nil {
		return nil
	}

	snapshot := &PluginDeploymentSnapshot{HostID: host.HostID}
	if host.Static != nil {
		snapshot.BizID = host.Static.BizID
		snapshot.InnerIPList = host.Static.InnerIPList
		snapshot.InnerIPV6List = host.Static.InnerIPV6List
		snapshot.NetworkAreaID = host.Static.NetworkAreaID
	}
	if host.Dynamic != nil {
		snapshot.NetworkUnitID = host.Dynamic.NetworkUnitID
	}

	return snapshot
}

// PluginDeploymentInfo defines the plugin deployment info.
type PluginDeploymentInfo struct {
	BlockingActionName string

	// Process is the process info.
	Process Process

	// Snapshot is the read-only target host snapshot captured at deployment creation.
	// A nil snapshot indicates a legacy deployment or a best-effort fill failure.
	Snapshot *PluginDeploymentSnapshot

	// ConfigSource is the object used to render collection config values.
	ConfigSource Target

	// InstallerRuntime is used to store the installer runtime.
	InstallerRuntime PluginDeploymentInstallerRuntime

	// BaseRuntime is used to store the plugin base runtime.
	BaseRuntime PluginDeploymentBaseRuntime

	// InstallOptions is used to control the tools when install plugin.
	InstallOptions PluginDeploymentInstallOptions

	// ApplyPluginSubConfigOptions describes target sub-configs composed from this deployment.
	// These options only store configuration; PluginConf remains the source plugin config.
	ApplyPluginSubConfigOptions PluginDeploymentApplyPluginSubConfigOptions

	// TransferOptions is used to control the tools when transfer plugin.
	TransferOptions PluginDeploymentTransferOptions

	// RequirementOptions selects the dependency files to distribute in this operation.
	RequirementOptions PluginDeploymentRequirementOptions
}

// PluginDeploymentInstallerRuntime this is the installer runtime for plugin deployment.
type PluginDeploymentInstallerRuntime struct {
	BaseWorkDir string
	// OperateWorkDir is the installer workspace of the GSE channel, isolated under the
	// operate user; plugin operations only run through the GSE channel, so there is no
	// login workdir here. Named after the node deployment's OperateWorkDir for alignment.
	OperateWorkDir string
	// HTTPProxyOverride whether the installer overrides the target host's env proxy settings.
	HTTPProxyOverride bool
	// HTTPProxyAddress is the proxy URL applied when HTTPProxyOverride is true.
	// Empty address means explicitly skipping the proxy.
	HTTPProxyAddress string
}

// PluginDeploymentBaseRuntime this is the base runtime for plugin deployment.
type PluginDeploymentBaseRuntime struct {
	BaseDeployDir         string
	DeployDir             string
	GSEHomeDir            string
	PluginHomeDir         string
	DataIPC               string
	PluginIPC             string
	HostIDPath            string
	LogDir                string
	DataDir               string
	RunDir                string
	ConfigDir             string
	SubConfigDir          string
	PluginCommonConstants map[string]any
	GlobalCommonConstants map[string]any
}

// PluginDeploymentInstallOptions defines the options for plugin deployment.
type PluginDeploymentInstallOptions struct {
	Version                 string
	IsOffline               bool
	EnableCompatibilityMode bool
	CustomSpec              *PluginSpec
	RenewSubConfig          bool
}

// PluginDeploymentApplyPluginSubConfigOptions defines target sub-configs on the source deployment's host.
type PluginDeploymentApplyPluginSubConfigOptions struct {
	// PluginName identifies the target plugin, independently of the source process plugin.
	PluginName string
	// Set is the stable management set of the target configs, reused across retries and redeployments.
	Set string
	// ConfigFilesDetail describes target config files and their plugin templates.
	ConfigFilesDetail []*PluginConfigDetail
	// CustomConfigContext contains target template values, independently of the source PluginConf.
	CustomConfigContext map[string]any
	// PluginInfoFieldMapping names target custom config variables for controlled source plugin fields.
	PluginInfoFieldMapping PluginInfoFieldMapping
}

// PluginInfoFieldMapping maps source plugin information to target custom config variable names.
// Each empty field means that source value is not mapped. Additional source fields require code changes.
type PluginInfoFieldMapping struct {
	// BindIP names the target variable for the source plugin's bind IP.
	BindIP string
	// BindPort names the target variable for the source plugin's bind port.
	BindPort string
}

// PluginDeploymentTransferOptions defines the options for plugin deployment.
type PluginDeploymentTransferOptions struct {
	// means disable transfer release package.
	DisableReleasePackage bool
	// means disable transfer installer.
	DisableInstaller bool
}

// PluginDeploymentRequirementOptions selects the dependency files to apply or remove.
type PluginDeploymentRequirementOptions struct {
	// ApplyRequirementIDs are the dependency file IDs to distribute.
	ApplyRequirementIDs []string
	// RemoveRequirementIDs are the dependency file IDs to remove from the host.
	RemoveRequirementIDs []string
	// ApplyAll distributes every applicable dependency file without comparing against
	// the applied process records. It defaults to false.
	ApplyAll bool
}

// PluginSpec defines the specification for plugin deployment.
type PluginSpec struct {
	// Resource limits for the plugin process.
	Resource ProcessResource

	// MonitorPolicy for the plugin process.
	MonitorPolicy ProcessMonitorPolicy
}

// PluginDeploymentParam defines the parameters for plugin deployment.
type PluginDeploymentParam struct {
	HostID                  int64
	BizID                   int64
	PluginName              string
	Version                 string
	ConfigTemplateName      []string
	CustomConfigContext     map[string]any
	IsOffline               bool
	EnableCompatibilityMode bool
	CustomSpec              *PluginSpec
	RemoveSubConfigFileName []string
	RenewSubConfig          bool
}

// PluginInstallParam defines the request-level parameters for plugin install.
type PluginInstallParam struct {
	Plugins                 []*PluginDeploymentParam
	EnableCompatibilityMode bool
}

// Validate validates the plugin deployment param.
func (p *PluginDeploymentParam) Validate() error {
	if p.HostID <= 0 {
		return fmt.Errorf("invalid HostID: %d", p.HostID)
	}

	if p.PluginName == "" {
		return fmt.Errorf("empty PluginName: %s", p.PluginName)
	}

	if len(p.ConfigTemplateName) != 0 && len(p.RemoveSubConfigFileName) != 0 {
		return fmt.Errorf("config_template_name and remove_subconfig_file_name are mutually exclusive")
	}

	return nil
}

// NewPluginDeploymentsByParams create base plugin deployments by params.
func NewPluginDeploymentsByParams(tenantID string, transferOption PluginDeploymentTransferOptions, params ...*PluginDeploymentParam) (
	[]*PluginDeployment, []int64, []int64, error) {

	pluginDeployments := make([]*PluginDeployment, 0, len(params))
	for _, param := range params {
		if err := param.Validate(); err != nil {
			return nil, nil, nil, err
		}

		conf := &PluginDeploymentPluginConf{
			ConfigFilesDetail:    make([]*PluginConfigDetail, 0, len(param.ConfigTemplateName)),
			CustomConfigContext:  param.CustomConfigContext,
			RemoveConfigFileName: param.RemoveSubConfigFileName,
		}
		for _, item := range param.ConfigTemplateName {
			conf.ConfigFilesDetail = append(conf.ConfigFilesDetail, &PluginConfigDetail{
				TemplateName: item,
			})
		}

		deploymentInfo := &PluginDeploymentInfo{
			Process: Process{
				TenantID:   tenantID,
				HostID:     param.HostID,
				BizID:      param.BizID,
				PluginName: param.PluginName,
			},
			InstallOptions: PluginDeploymentInstallOptions{
				Version:                 param.Version,
				IsOffline:               param.IsOffline,
				EnableCompatibilityMode: param.EnableCompatibilityMode,
				CustomSpec:              param.CustomSpec,
				RenewSubConfig:          param.RenewSubConfig,
			},
			TransferOptions: transferOption,
		}

		pluginDeployments = append(pluginDeployments, NewPluginDeployment(deploymentInfo, conf))
	}

	hostIDMap := make(map[int64]struct{})
	for _, host := range params {
		hostIDMap[host.HostID] = struct{}{}
	}
	hostIDs := conv.MapKeyToSlice(hostIDMap)

	bizIDMap := make(map[int64]struct{})
	for _, param := range params {
		bizIDMap[param.BizID] = struct{}{}
	}
	bizIDs := conv.MapKeyToSlice(bizIDMap)

	return pluginDeployments, hostIDs, bizIDs, nil
}

// PluginDeploymentTransferOptionsOnlyTransferInstaller return the plugin deployment transfer options only transfer installer.
func PluginDeploymentTransferOptionsOnlyTransferInstaller() PluginDeploymentTransferOptions {
	return PluginDeploymentTransferOptions{
		DisableReleasePackage: true,
		DisableInstaller:      false,
	}
}

// PluginDeploymentTransferOptionsAll return the plugin deployment transfer options all.
func PluginDeploymentTransferOptionsAll() PluginDeploymentTransferOptions {
	return PluginDeploymentTransferOptions{
		DisableReleasePackage: false,
		DisableInstaller:      false,
	}
}
