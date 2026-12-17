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

package utils

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/tool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/winpath"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// ApplyProcessRuntime replaces deployment directories only when the entire process snapshot is available.
// Missing or incomplete snapshots leave the generated compatibility layout unchanged.
func ApplyProcessRuntime(base *types.PluginDeploymentBaseRuntime, runtime *types.ProcessRuntime) bool {
	if runtime == nil || runtime.BaseDeployDir == "" || runtime.DeployDir == "" ||
		runtime.PluginHomeDir == "" || runtime.LogDir == "" || runtime.DataDir == "" ||
		runtime.RunDir == "" || runtime.ConfigDir == "" || runtime.SubConfigDir == "" {

		return false
	}

	base.BaseDeployDir = runtime.BaseDeployDir
	base.DeployDir = runtime.DeployDir
	base.PluginHomeDir = runtime.PluginHomeDir
	base.LogDir = runtime.LogDir
	base.DataDir = runtime.DataDir
	base.RunDir = runtime.RunDir
	base.ConfigDir = runtime.ConfigDir
	base.SubConfigDir = runtime.SubConfigDir

	return true
}

// ApplyProcessRuntimeToIdentity keeps control paths aligned with a complete directory snapshot.
// The config filename is retained from the recorded identity, not inferred from the current release.
func ApplyProcessRuntimeToIdentity(process *types.Process) error {
	var base types.PluginDeploymentBaseRuntime
	if !ApplyProcessRuntime(&base, process.Runtime) {
		return nil
	}

	identity := &process.Identity
	configPath := identity.ConfigPath
	if configPath != "" && identity.SetupPath != base.PluginHomeDir {
		var relative string
		var err error
		if process.Platform.OS == criteria.OSWindows {
			relative, err = winpath.Rel(identity.SetupPath, configPath)
		} else {
			relative, err = filepath.Rel(identity.SetupPath, configPath)
		}
		if err != nil {
			return fmt.Errorf("failed to resolve process config path: %w", err)
		}
		if relative == ".." || strings.HasPrefix(strings.ReplaceAll(relative, "\\", "/"), "../") {
			return fmt.Errorf("process config path(%s) is outside setup path(%s)", configPath, identity.SetupPath)
		}
		configPath = tool.JoinPath(process.Platform.OS, base.PluginHomeDir, relative)
	}

	identity.SetupPath = base.PluginHomeDir
	identity.PidPath = tool.JoinPath(process.Platform.OS, base.RunDir, process.PluginPkgName+".pid")
	identity.LogPath = base.LogDir
	identity.ConfigPath = configPath

	return nil
}
