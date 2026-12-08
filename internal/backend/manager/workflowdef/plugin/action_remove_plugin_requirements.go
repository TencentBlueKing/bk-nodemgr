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
	"path/filepath"
	"strings"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/winpath"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameRemovePluginRequirements removes obsolete or modified dependency files.
	ActionNameRemovePluginRequirements = "remove_plugin_requirements"

	// removePluginRequirementsScriptTimeout bounds the remote file removal script execution.
	removePluginRequirementsScriptTimeout = 60 * time.Second

	// removePluginRequirementsResultPollInterval bounds the interval between script status polls.
	removePluginRequirementsResultPollInterval = 1 * time.Second

	// removeRequirementsScriptCommandsPerTarget bounds the max command lines generated per target path.
	removeRequirementsScriptCommandsPerTarget = 9
)

// NewActionRemovePluginRequirements creates an action to remove obsolete or modified dependency files.
func NewActionRemovePluginRequirements(capability *Capability) action.Definition {
	return &actionRemovePluginRequirements{
		daoPluginDeployment: capability.StoragePlugin,
		gseHandler:          capability.GSEHandler,
	}
}

type actionRemovePluginRequirements struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	gseHandler          gse.IHandler
}

type removeRequirementTarget struct {
	basePrefix string
	fullPath   string
}

// Name returns the action name.
func (act *actionRemovePluginRequirements) Name() string {
	return ActionNameRemovePluginRequirements
}

// Version returns the action version.
func (act *actionRemovePluginRequirements) Version() string {
	return "1.0.0" // nolint: goconst
}

// Description returns the action description.
func (act *actionRemovePluginRequirements) Description() string {
	return "remove plugin dependency files"
}

// Timeout returns the action timeout.
func (act *actionRemovePluginRequirements) Timeout() time.Duration {
	return 3 * time.Minute // nolint: mnd
}

// Tags returns the action tags.
func (act *actionRemovePluginRequirements) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the action queue.
func (act *actionRemovePluginRequirements) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count.
func (act *actionRemovePluginRequirements) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn returns the retry delay.
func (act *actionRemovePluginRequirements) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do removes the selected dependency files from the host and the process requirements.
func (act *actionRemovePluginRequirements) Do(ctx *action.InstanceContext) (err error) {
	param := new(pluginUtils.PluginActionStandardParam)
	if err = conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return fmt.Errorf("failed to parse plugin requirements removal parameters: %w", err)
	}

	std := pluginUtils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, *param); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	deploy := std.DeployInfo()
	process := &deploy.Process
	if len(deploy.RequirementOptions.RemoveRequirementIDs) == 0 {
		std.InstanceData().Log().
			Zh("无待删除依赖文件, 跳过删除, plugin-name(%s), host-id(%d)", process.PluginName, process.HostID).
			En("no dependency files to remove, skip removal, plugin-name(%s), host-id(%d)", process.PluginName, process.HostID).
			Info()

		return nil
	}

	toRemove, remaining := partitionProcessRequirements(process.Requirements, deploy.RequirementOptions.RemoveRequirementIDs)
	if len(toRemove) == 0 {
		std.InstanceData().Log().
			Zh("进程记录中已无待删除依赖文件, 跳过删除, plugin-name(%s), host-id(%d)", process.PluginName, process.HostID).
			En("no recorded dependency files left to remove, skip removal, plugin-name(%s), host-id(%d)",
				process.PluginName, process.HostID).
			Info()

		return nil
	}

	targets, err := buildRemoveRequirementTargets(toRemove, remaining, process.Platform.OS)
	if err != nil {
		return fmt.Errorf("failed to build dependency file removal targets, plugin-name(%s), host-id(%d): %w",
			process.PluginName, process.HostID, err)
	}

	if len(targets) > 0 {
		if err = act.executeRemoveRequirementsScript(std, targets); err != nil {
			return err
		}
	}

	// Staged here; update_process persists the remaining requirements after the plugin starts.
	process.Requirements = remaining

	removedPaths := conv.SliceToSlice(targets, func(target removeRequirementTarget) string {
		return target.fullPath
	})
	std.InstanceData().Log().
		Zh("删除插件依赖文件成功, plugin-name(%s), host-id(%d), 记录数(%d), 文件路径(%v)",
			process.PluginName, process.HostID, len(toRemove), removedPaths).
		En("plugin dependency files removed, plugin-name(%s), host-id(%d), record-count(%d), paths(%v)",
			process.PluginName, process.HostID, len(toRemove), removedPaths).
		Info()

	return nil
}

func partitionProcessRequirements(requirements []types.ProcessRequirement, removeIDs []string) (
	[]types.ProcessRequirement, []types.ProcessRequirement) {

	removeSet := make(map[string]struct{}, len(removeIDs))
	for _, id := range removeIDs {
		removeSet[id] = struct{}{}
	}

	toRemove := make([]types.ProcessRequirement, 0, len(removeIDs))
	remaining := make([]types.ProcessRequirement, 0, len(requirements))
	for _, item := range requirements {
		if _, ok := removeSet[item.RequirementID]; ok {
			toRemove = append(toRemove, item)
			continue
		}
		remaining = append(remaining, item)
	}

	return toRemove, remaining
}

func buildRemoveRequirementTargets(toRemove, remaining []types.ProcessRequirement, osType criteria.OSType) ([]removeRequirementTarget, error) {
	keptPaths := make(map[string]struct{}, len(remaining))
	for _, item := range remaining {
		_, key, err := buildRemoveRequirementPath(item.TargetPath, item.TargetFileName, osType)
		if err != nil {
			return nil, fmt.Errorf("invalid kept requirement path, requirement-id(%s), target-path(%s), file-name(%s): %w",
				item.RequirementID, item.TargetPath, item.TargetFileName, err)
		}
		keptPaths[key] = struct{}{}
	}

	seenPaths := make(map[string]struct{}, len(toRemove))
	targets := make([]removeRequirementTarget, 0, len(toRemove))
	for _, item := range toRemove {
		target, key, err := buildRemoveRequirementPath(item.TargetPath, item.TargetFileName, osType)
		if err != nil {
			return nil, fmt.Errorf("invalid recorded requirement path, requirement-id(%s), target-path(%s), file-name(%s): %w",
				item.RequirementID, item.TargetPath, item.TargetFileName, err)
		}

		if _, kept := keptPaths[key]; kept {
			continue
		}
		if _, seen := seenPaths[key]; seen {
			continue
		}

		seenPaths[key] = struct{}{}
		targets = append(targets, target)
	}

	return targets, nil
}

func buildRemoveRequirementPath(targetPath, fileName string, osType criteria.OSType) (removeRequirementTarget, string, error) {
	if err := pluginUtils.CheckDirPathSafe(targetPath, osType); err != nil {
		return removeRequirementTarget{}, "", fmt.Errorf("unsafe requirement directory(%s): %w", targetPath, err)
	}
	if err := types.ValidatePluginRequirementFileName(fileName); err != nil {
		return removeRequirementTarget{}, "", fmt.Errorf("invalid requirement filename(%s): %w", fileName, err)
	}

	if osType == criteria.OSWindows {
		basePrefix := ensureTrailingSeparator(winpath.Clean(targetPath), osType)
		fullPath := winpath.Join(targetPath, fileName)
		lowerFullPath := strings.ToLower(fullPath)
		if !strings.HasPrefix(lowerFullPath, strings.ToLower(basePrefix)) {
			return removeRequirementTarget{}, "", fmt.Errorf("computed path escapes requirement directory, path(%s)", fullPath)
		}

		return removeRequirementTarget{basePrefix: basePrefix, fullPath: fullPath}, lowerFullPath, nil
	}

	basePrefix := ensureTrailingSeparator(filepath.Clean(targetPath), osType)
	fullPath := filepath.Join(targetPath, fileName)
	if !strings.HasPrefix(fullPath, basePrefix) {
		return removeRequirementTarget{}, "", fmt.Errorf("computed path escapes requirement directory, path(%s)", fullPath)
	}

	return removeRequirementTarget{basePrefix: basePrefix, fullPath: fullPath}, fullPath, nil
}

func (act *actionRemovePluginRequirements) executeRemoveRequirementsScript(
	std *pluginUtils.PluginActionStandarder, targets []removeRequirementTarget) error {

	nCtx := std.Context()
	process := &std.DeployInfo().Process
	operateUser, err := gse.ResolveOperateUser(process.Platform.OS, process.Identity.User)
	if err != nil {
		return fmt.Errorf("failed to resolve operate user, os-type(%s): %w", process.Platform.OS, err)
	}

	var scriptType types.ScriptType
	var scriptContent string
	if process.Platform.OS == criteria.OSWindows {
		scriptType, scriptContent = buildWindowsRemoveRequirementsScript(targets)
	} else {
		scriptType, scriptContent = buildUnixRemoveRequirementsScript(targets)
	}

	std.InstanceData().Log().
		Zh("删除插件依赖文件脚本内容, 脚本类型(%s), 脚本内容(%s)", scriptType, scriptContent).
		En("remove plugin dependency files script content, script-type(%s), script-content(%s)", scriptType, scriptContent).
		Info()

	endpoint := types.Endpoint{AgentID: process.Info.AgentID}
	taskID, err := act.gseHandler.ExecuteScript(nCtx, scriptType, scriptContent, removePluginRequirementsScriptTimeout,
		&types.EndpointWithAuth{Endpoint: endpoint, User: operateUser.String()})
	if err != nil {
		return fmt.Errorf("failed to execute remove dependency files script: %w", err)
	}

	if err = act.queryScriptResult(nCtx, taskID, endpoint); err != nil {
		return fmt.Errorf("failed to remove plugin dependency files, task-id(%s): %w", taskID, err)
	}

	return nil
}

func buildWindowsRemoveRequirementsScript(targets []removeRequirementTarget) (types.ScriptType, string) {
	commands := make([]string, 0, 3+removeRequirementsScriptCommandsPerTarget*len(targets)) // nolint: mnd
	commands = append(commands, "@echo off", "setlocal")
	for _, target := range targets {
		label := fmt.Sprintf("skip%d", len(commands))
		commands = append(commands,
			fmt.Sprintf(`set "BASE=%s"`, escapeBatPath(target.basePrefix)),
			fmt.Sprintf(`set "TARGET=%s"`, escapeBatPath(target.fullPath)),
			fmt.Sprintf(`if /I not "%%TARGET:~0,%d%%"=="%%BASE%%" exit /b 1`, len(target.basePrefix)),
			`if exist "%TARGET%\" exit /b 1`,
			fmt.Sprintf(`if not exist "%%TARGET%%" goto %s`, label),
			`del /F /Q "%TARGET%"`,
			`if errorlevel 1 exit /b 1`,
			`if exist "%TARGET%" exit /b 1`,
			fmt.Sprintf(":%s", label),
		)
	}
	commands = append(commands, "endlocal")

	return types.ScriptTypeBat, strings.Join(commands, "\r\n") + "\r\n"
}

func buildUnixRemoveRequirementsScript(targets []removeRequirementTarget) (types.ScriptType, string) {
	commands := make([]string, 0, 2+removeRequirementsScriptCommandsPerTarget*len(targets)) // nolint: mnd
	commands = append(commands, "#!/bin/bash", "set -e")
	for _, target := range targets {
		commands = append(commands,
			fmt.Sprintf("base=%s", quoteShellArg(target.basePrefix)),
			fmt.Sprintf("target=%s", quoteShellArg(target.fullPath)),
			`case "$target" in`,
			`  "$base"*) ;;`,
			`  *) exit 1 ;;`,
			`esac`,
			`if [ -d "$target" ]; then exit 1; fi`,
			`if [ -e "$target" ] || [ -L "$target" ]; then rm -f -- "$target"; fi`,
		)
	}

	return types.ScriptTypeBash, strings.Join(commands, "\n") + "\n"
}

func (act *actionRemovePluginRequirements) queryScriptResult(nCtx contextx.IContext, taskID string, endpoint types.Endpoint) error {
	ticker := time.NewTicker(removePluginRequirementsResultPollInterval)
	defer ticker.Stop()

	for {
		results, err := act.gseHandler.QueryScriptExecutionResult(nCtx, taskID, &types.EndpointWithRestrict{Endpoint: endpoint})
		if err != nil {
			return fmt.Errorf("failed to query script execution result, task-id(%s): %w", taskID, err)
		}
		if len(results) > 1 {
			return fmt.Errorf("script execution result count is not 1, task-id(%s), count(%d)", taskID, len(results))
		}
		if len(results) == 1 {
			result := results[0]
			switch result.Status {
			case types.ScriptStatusFinished:
				if result.ErrorCode != 0 || result.ExitCode != 0 {
					return fmt.Errorf(
						"script execution failed, task-id(%s), status(%s), err-code(%d), err-msg(%s), exit-code(%d), screen(%s)",
						taskID, result.Status, result.ErrorCode, result.ErrorMessage, result.ExitCode, result.ScreenLog)
				}

				return nil
			case types.ScriptStatusFailed, types.ScriptStatusTimeout, types.ScriptStatusAgentRestarted, types.ScriptStatusStopped:
				return fmt.Errorf(
					"script execution failed, task-id(%s), status(%s), err-code(%d), err-msg(%s), exit-code(%d), screen(%s)",
					taskID, result.Status, result.ErrorCode, result.ErrorMessage, result.ExitCode, result.ScreenLog)
			default:
				// Still running (or status not reported yet): keep polling until cancelled.
			}
		}

		select {
		case <-nCtx.Done():
			return fmt.Errorf("script execution interrupted: %w", nCtx.Err())
		case <-ticker.C:
		}
	}
}

// DisplayNameZh returns the Chinese display name.
func (act *actionRemovePluginRequirements) DisplayNameZh() string {
	return "删除插件依赖文件"
}

// DisplayNameEn returns the English display name.
func (act *actionRemovePluginRequirements) DisplayNameEn() string {
	return "Remove Plugin Requirements"
}
