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
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/format/tool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// DeployConf defines the deployment configuration for node.
type DeployConf struct {
	Generation    types.Generation
	OsType        criteria.OSType
	BaseDeployDir string
	BaseWorkDir   string

	// HTTPProxyOverride whether the installer overrides the target host's env proxy settings.
	HTTPProxyOverride bool

	// HTTPProxyAddress is the proxy URL applied when HTTPProxyOverride is true.
	// Empty address means explicitly skipping the proxy.
	HTTPProxyAddress string

	Firewall types.DeploymentFirewall

	ManualScriptPath string
}

// Validate checks if the deployment configuration is valid.
func (conf DeployConf) Validate() error {
	if err := conf.Generation.Validate(); err != nil {
		return fmt.Errorf("invalid generation: %w", err)
	}

	if err := conf.OsType.Validate(); err != nil {
		return err
	}

	if conf.BaseWorkDir == "" {
		return errors.New("baseWorkDir is empty")
	}

	if conf.BaseDeployDir == "" {
		return errors.New("baseDeployDir is empty")
	}

	return nil
}

// nolint: gochecknoglobals
var deployConfMap = make(map[types.Generation]map[criteria.OSType]DeployConf)

// GetDeployConf returns the deployment configuration for the specified OS type.
func GetDeployConf(generation types.Generation, osType criteria.OSType) (DeployConf, error) {
	confMap, ok := deployConfMap[generation]
	if !ok {
		return DeployConf{}, fmt.Errorf("deploy conf not found for generation: %d", generation)
	}

	conf, ok := confMap[osType]
	if !ok {
		return DeployConf{}, fmt.Errorf("deploy conf not found for os type: %s", osType)
	}

	return conf, nil
}

// SetDeployConf sets the deployment configuration for the specified OS type.
// this map only set once, if the osType already exists, it will not be set again.
func SetDeployConf(conf DeployConf) error {
	if err := conf.Validate(); err != nil {
		return fmt.Errorf("set deploy conf failed: %w", err)
	}

	if _, ok := deployConfMap[conf.Generation]; !ok {
		deployConfMap[conf.Generation] = make(map[criteria.OSType]DeployConf)
	}

	if _, ok := deployConfMap[conf.Generation][conf.OsType]; !ok {
		deployConfMap[conf.Generation][conf.OsType] = conf
	}

	return nil
}

// GenerateDeployDir generates the deploy dir for the deployment configuration.
func (conf DeployConf) GenerateDeployDir() string {
	return tool.JoinPath(conf.OsType, conf.BaseDeployDir, system.GetEnv())
}

// GenerateWorkDir generates the work dir for the deployment configuration. workDirKey is the
// per-user isolation segment appended under the env dir (the login or operate user); an empty
// key keeps the legacy {base}/{env} layout.
func (conf DeployConf) GenerateWorkDir(workDirKey string) string {
	if workDirKey == "" {
		return tool.JoinPath(conf.OsType, conf.BaseWorkDir, system.GetEnv())
	}

	return tool.JoinPath(conf.OsType, conf.BaseWorkDir, system.GetEnv(), workDirKey)
}

const deployDirMaxLen = 255

var (
	// unixDeployDirPattern allows absolute Unix paths using shell-safe characters.
	unixDeployDirPattern = regexp.MustCompile(`^/[A-Za-z0-9._/-]*$`)
	// windowsDeployDirPattern allows Windows drive-absolute paths using shell-safe characters.
	windowsDeployDirPattern = regexp.MustCompile(`^[A-Za-z]:[/\\][A-Za-z0-9._/\\-]*$`)
	// windowsReservedNamePattern matches Windows reserved device names, bare or before a dot extension.
	windowsReservedNamePattern = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)`)
)

// ValidateDeployDir checks a custom deploy directory for the target OS before persistence; empty inherits defaults.
func ValidateDeployDir(osType criteria.OSType, dir string) error {
	if dir == "" {
		return nil
	}

	if len(dir) > deployDirMaxLen {
		return fmt.Errorf("length exceeds %d characters", deployDirMaxLen)
	}

	if osType == criteria.OSWindows {
		if !windowsDeployDirPattern.MatchString(dir) {
			return errors.New(`must be a windows drive-absolute path using only [A-Za-z0-9._/\\-] characters`)
		}

		return validateWindowsDeployDirSegments(dir[2:])
	}

	if !unixDeployDirPattern.MatchString(dir) {
		return errors.New("must be an absolute path starting with / using only [A-Za-z0-9._/-] characters")
	}

	if hasParentTraversal(dir) {
		return errors.New(`path traversal segment ".." is not allowed`)
	}

	if path.Clean(dir) == "/" {
		return errors.New(`root directory "/" is not allowed`)
	}

	return nil
}

func validateWindowsDeployDirSegments(pathWithoutDrive string) error {
	for _, segment := range strings.FieldsFunc(pathWithoutDrive, func(r rune) bool { return r == '/' || r == '\\' }) {
		if segment == ".." {
			return errors.New(`path traversal segment ".." is not allowed`)
		}
		if segment == "." {
			continue
		}
		if strings.HasSuffix(segment, ".") {
			return errors.New("windows path segment must not end with a dot")
		}
		if windowsReservedNamePattern.MatchString(segment) {
			return errors.New("windows reserved device name is not allowed")
		}
	}

	return nil
}

func hasParentTraversal(dir string) bool {
	for _, segment := range strings.FieldsFunc(dir, func(r rune) bool { return r == '/' || r == '\\' }) {
		if segment == ".." {
			return true
		}
	}

	return false
}
