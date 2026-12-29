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

// Package deployconstant provides constants and configuration for deployment.
package deployconstant

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/tool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

const (
	// PluginBaseDirName is the base directory name for plugin.
	PluginBaseDirName   = "plugin"
	pluginConfigDirName = "etc"
	pluginRunDirName    = "run"
	pluginDataDirName   = "data"

	pluginUnixLogDirFormat        = "/var/log/%s/plugin/"
	pluginUnixHostIDPathFormat    = "/var/lib/%s/host/hostid"
	pluginWindowsLogDirFormat     = "C:\\%s\\logs\\plugin\\"
	pluginWindowsHostIDPathFormat = "C:\\%s\\data\\host\\hostid"
)

// HostIDPushMode defines who pushes the host id file to the host.
type HostIDPushMode string

const (
	// HostIDPushModeCMDB means the host id file is pushed by CMDB.
	HostIDPushModeCMDB HostIDPushMode = "cmdb"

	// HostIDPushModeSelf means the host id file is generated and pushed by Node Manager itself.
	HostIDPushModeSelf HostIDPushMode = "self"
)

// Validate checks if the host id push mode is valid.
func (mode HostIDPushMode) Validate() error {
	switch mode {
	case HostIDPushModeCMDB, HostIDPushModeSelf:
		return nil
	default:
		return fmt.Errorf("invalid host id push mode(%s), must be %s or %s", mode, HostIDPushModeCMDB, HostIDPushModeSelf)
	}
}

// PluginDeployConf defines the deployment configuration for plugin.
type PluginDeployConf struct {
	DeployConf

	// custom.
	LogDir          string
	HostIDPath      string
	HostIDPushMode  HostIDPushMode
	CommonConstants map[string]map[string]any

	// v2 custom.
	V2RunDir  string
	V2DataDir string

	// V3DataDir is the shared data directory for V3 plugins without an override.
	V3DataDir string

	// PluginOverrides is keyed by plugin name, not package name.
	PluginOverrides map[string]PluginDeployOverride
}

// PluginDeployOverride holds the deployment settings for one plugin.
type PluginDeployOverride struct {
	V2DataDir string
	V3DataDir string
}

// Validate checks if the deployment configuration is valid.
func (conf PluginDeployConf) Validate() error {
	if err := conf.DeployConf.Validate(); err != nil {
		return fmt.Errorf("invalid deploy conf: %w", err)
	}

	if err := conf.HostIDPushMode.Validate(); err != nil {
		return fmt.Errorf("invalid host id push mode: %w", err)
	}

	if err := ValidateDeployDir(conf.OsType, conf.V3DataDir); err != nil {
		return fmt.Errorf("invalid pluginCustom.v3DataDir: %w", err)
	}

	for pluginName, override := range conf.PluginOverrides {
		if err := ValidateDeployDir(conf.OsType, override.V2DataDir); err != nil {
			return fmt.Errorf("invalid pluginCustom.pluginOverrides[%q].v2DataDir: %w", pluginName, err)
		}
		if err := ValidateDeployDir(conf.OsType, override.V3DataDir); err != nil {
			return fmt.Errorf("invalid pluginCustom.pluginOverrides[%q].v3DataDir: %w", pluginName, err)
		}
	}

	return nil
}

// nolint: gochecknoglobals
var pluginDeployConfMap = make(map[types.Generation]map[criteria.OSType]PluginDeployConf)

// GetPluginDeployConf returns the deployment configuration for the specified OS type.
func GetPluginDeployConf(generation types.Generation, osType criteria.OSType) (PluginDeployConf, error) {
	confMap, ok := pluginDeployConfMap[generation]
	if !ok {
		return PluginDeployConf{}, fmt.Errorf("deploy conf not found for generation: %d", generation)
	}

	conf, ok := confMap[osType]
	if !ok {
		return PluginDeployConf{}, fmt.Errorf("deploy conf not found for os type: %s", osType)
	}

	return conf, nil
}

// SetPluginDeployConf sets the deployment configuration for the specified OS type.
// this map only set once, if the osType already exists, it will not be set again.
func SetPluginDeployConf(conf PluginDeployConf) error {
	// Populate default values if not set
	populatePluginDefaultValues(&conf)

	if err := conf.Validate(); err != nil {
		return fmt.Errorf("set deploy conf failed: %w", err)
	}

	if _, ok := pluginDeployConfMap[conf.Generation]; !ok {
		pluginDeployConfMap[conf.Generation] = make(map[criteria.OSType]PluginDeployConf)
	}

	if _, ok := pluginDeployConfMap[conf.Generation][conf.OsType]; !ok {
		pluginDeployConfMap[conf.Generation][conf.OsType] = conf
	}

	return nil
}

func populatePluginDefaultValues(conf *PluginDeployConf) {
	conf.LogDir = conv.NonEmptyOr(conf.LogDir, conf.generateDefaultPluginLogDir())
	conf.HostIDPath = conv.NonEmptyOr(conf.HostIDPath, conf.generateDefaultHostIDPath())
	conf.HostIDPushMode = conv.NonEmptyOr(conf.HostIDPushMode, HostIDPushModeCMDB)
}

// generateDefaultPluginLogDir generates the default log directory for the deployment configuration.
func (conf PluginDeployConf) generateDefaultPluginLogDir() string {
	if conf.OsType == criteria.OSWindows {
		return fmt.Sprintf(pluginWindowsLogDirFormat, system.GetEnv())
	}

	return fmt.Sprintf(pluginUnixLogDirFormat, system.GetEnv())
}

// GenerateDefaultHostIDPath generates the default host ID path for the deployment configuration.
// HostIDPath is a special logic of CMDB that cannot be modified, so we need to provide a default value for it.
func (conf PluginDeployConf) generateDefaultHostIDPath() string {
	if conf.OsType == criteria.OSWindows {
		return fmt.Sprintf(pluginWindowsHostIDPathFormat, system.GetEnv())
	}

	return fmt.Sprintf(pluginUnixHostIDPathFormat, system.GetEnv())
}

// GeneratePluginDeployDir generates the deploy dir for the deployment configuration.
func (conf PluginDeployConf) GeneratePluginDeployDir() string {
	return tool.JoinPath(conf.OsType, conf.BaseDeployDir, system.GetEnv(), PluginBaseDirName)
}

// GeneratePluginHomeDir generates the plugin home directory based on plugin group and plugin name.
func (conf PluginDeployConf) GeneratePluginHomeDir(pluginGroup, pluginName string) string {
	return tool.JoinPath(conf.OsType, conf.GeneratePluginDeployDir(), pluginGroup, pluginName)
}

// GeneratePluginRunDir generates the run directory based on plugin group and plugin name.
func (conf PluginDeployConf) GeneratePluginRunDir(pluginGroup, pluginName string) string {
	return tool.JoinPath(conf.OsType, conf.GeneratePluginHomeDir(pluginGroup, pluginName), pluginRunDirName)
}

// GeneratePluginDataDir prefers the plugin override, then the shared V3 directory, then the plugin's own data directory.
func (conf PluginDeployConf) GeneratePluginDataDir(pluginGroup, pluginName string) string {
	if dir := conf.PluginOverrides[pluginName].V3DataDir; dir != "" {
		return dir
	}
	if conf.V3DataDir != "" {
		return conf.V3DataDir
	}

	return tool.JoinPath(conf.OsType, conf.GeneratePluginHomeDir(pluginGroup, pluginName), pluginDataDirName)
}

// GeneratePluginConfigDir generates the configuration directory based on plugin group and plugin name.
func (conf PluginDeployConf) GeneratePluginConfigDir(pluginGroup, pluginName string) string {
	return tool.JoinPath(conf.OsType, conf.GeneratePluginHomeDir(pluginGroup, pluginName), pluginConfigDirName)
}

// GeneratePluginSubConfigDir generates the sub-configuration directory based on plugin group and plugin name.
func (conf PluginDeployConf) GeneratePluginSubConfigDir(pluginGroup, pluginName string) string {
	return tool.JoinPath(conf.OsType, conf.GeneratePluginConfigDir(pluginGroup, pluginName), pluginName)
}

// CommonConstants structure:
//
//	{
//	    "plugin_name_1": {
//	        "constant_key_1": "constant_value_1",
//	        "constant_key_2": "constant_value_2"
//	    },
//	    "plugin_name_2": {
//	        "constant_key_3": "constant_value_3",
//	        "constant_key_4": "constant_value_4"
//	    },
//	    "global": {
//	        "constant_key_5": "constant_value_5"
//	    }
//	}.

// GetPluginCommonConstants returns the common constants by target plugin name.
func (conf PluginDeployConf) GetPluginCommonConstants(targetPluginName string) map[string]any {
	if conf.CommonConstants == nil {
		return map[string]any{}
	}

	pluginConstants, ok := conf.CommonConstants[targetPluginName]
	if !ok {
		return map[string]any{}
	}

	return pluginConstants
}

// GetGlobalCommonConstants returns the global common constants.
func (conf PluginDeployConf) GetGlobalCommonConstants() map[string]any {
	if conf.CommonConstants == nil {
		return map[string]any{}
	}

	globalConstants, ok := conf.CommonConstants["global"]
	if !ok {
		return map[string]any{}
	}

	return globalConstants
}
