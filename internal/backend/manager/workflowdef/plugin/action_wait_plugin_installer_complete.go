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
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/installer"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/winpath"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameWaitPluginInstallerComplete defines the action name.
	ActionNameWaitPluginInstallerComplete = "wait_plugin_installer_complete"

	waitInstallerCompleteInterval = 1 * time.Second
)

// NewActionWaitPluginInstallerComplete get a new action.
func NewActionWaitPluginInstallerComplete(capability *Capability) action.Definition {
	return &actionWaitPluginInstallerComplete{
		daoPluginDeployment:   capability.StoragePlugin,
		gseHandler:            capability.GSEHandler,
		storageActionInstance: capability.StorageWorkflow,
	}
}

// ActionWaitPluginInstallerComplete defines the action param.
type ActionWaitPluginInstallerComplete struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
}

type actionWaitPluginInstallerComplete struct {
	daoPluginDeployment   pluginStg.IDaoPluginDeployment
	gseHandler            gse.IHandler
	storageActionInstance workflow.IStorageActionInstance
}

// Name returns the name of the action.
func (act *actionWaitPluginInstallerComplete) Name() string {
	return ActionNameWaitPluginInstallerComplete
}

// Version returns the version of the action.
func (act *actionWaitPluginInstallerComplete) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionWaitPluginInstallerComplete) Description() string {
	return "Wait for the installer command to complete"
}

// Timeout returns the timeout of the action.
func (act *actionWaitPluginInstallerComplete) Timeout() time.Duration {
	return 30 * time.Minute // nolint:mnd
}

// Tags returns the tags of the action.
func (act *actionWaitPluginInstallerComplete) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionWaitPluginInstallerComplete) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount this func define how many times this action will retry.
func (act *actionWaitPluginInstallerComplete) MaxRetryCount() uint {
	return 0
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionWaitPluginInstallerComplete) DelayFn(_ int) func() {
	return func() {}
}

// Do this func define what the action will do.
func (act *actionWaitPluginInstallerComplete) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActionWaitPluginInstallerComplete)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	// initialize standard data.
	std := pluginUtils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, param.PluginActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	pollingSwitch := conv.ToBoolDefault(
		ctx.Data.PrivateData[types.PDKeyActionWaitInstallerCompletePollingSwitch], false)

	// Check if this is offline mode by reading from deployment info.
	if pollingSwitch {
		std.InstanceData().Log().
			Zh("采用离线轮询模式, 等待插件安装完成").
			En("using offline polling mode to wait for plugin installation to complete").
			Info()

		return act.doOfflinePolling(std)
	}

	std.InstanceData().Log().
		Zh("采用回调模式，等待插件安装完成").
		En("using callback mode to wait for plugin installation to complete").
		Info()

	return act.doCallbackPolling(std)
}

func (act *actionWaitPluginInstallerComplete) doCallbackPolling(std *pluginUtils.PluginActionStandarder) error {
	instanceID := std.InstanceData().OperationInstanceID

	rawInstallerResult, err := act.waitInstallerField(std, types.PDKeyInstallerReportStatus)
	if err != nil {
		return fmt.Errorf("failed to wait for installer result: %w", err)
	}

	installerResult := installer.ProcessState(rawInstallerResult)

	return act.handleInstallerResult(std, instanceID, installerResult, "")
}

// doOfflinePolling waits for the offline installer to complete by polling the status file via GSE.
// Uses a single GSE ExecuteScript call with internal polling logic to minimize API calls.
// The script polls every second and returns when a terminal state is reached (success/failed/timeout).
func (act *actionWaitPluginInstallerComplete) doOfflinePolling(std *pluginUtils.PluginActionStandarder) error {
	instanceID := std.InstanceData().OperationInstanceID

	// Use one-time GSE script execution with internal polling loop
	status, err := act.waitOfflineInstallerStatus(std)
	if err != nil {
		return fmt.Errorf("failed to wait for offline installer result: %w", err)
	}

	return act.handleInstallerResult(std, instanceID, status.Status, status.Error)
}

// waitOfflineInstallerStatus executes a single GSE script that polls internally until status file is ready.
// nolint: gocognit
func (act *actionWaitPluginInstallerComplete) waitOfflineInstallerStatus(
	std *pluginUtils.PluginActionStandarder,
) (*installer.OfflineStatus, error) {

	osType := std.DeployInfo().Process.Platform.OS
	switch osType {
	case criteria.OSLinux, criteria.OSWindows:
	default:
		return nil, fmt.Errorf("offline wait status script only supports linux and windows, os(%s)", osType)
	}

	authEndpoint, restrictEndpoint, err := act.buildOfflineInstallerReadEndpoints(osType, std)

	if err != nil {
		return nil, fmt.Errorf("failed to build offline installer read endpoints: %w", err)
	}
	// Build script with internal polling loop
	scriptType, script, err := act.buildWaitStatusScript(osType, std)
	if err != nil {
		return nil, fmt.Errorf("failed to build wait status script: %w", err)
	}

	// Timeout = action timeout + 30s buffer for script execution overhead
	timeout := act.Timeout() + 30*time.Second // nolint: mnd

	std.InstanceData().Log().
		Zh("开始等待离线安装器状态文件, 超时: %s", timeout.String()).
		En("waiting for offline installer status file, timeout: %s", timeout.String()).
		Info()

	taskID, err := act.gseHandler.ExecuteScript(
		std.Context(),
		scriptType,
		script,
		timeout,
		authEndpoint,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute wait status script: %w", err)
	}

	std.InstanceData().Log().
		Zh("轮询等待离线安装器状态文件任务执行中, 任务ID: %s", taskID).
		En("polling for offline installer status file task execution, task-id: %s", taskID).
		Info()

	instanceID := std.InstanceData().OperationInstanceID

	// Poll script execution result until finished or timeout
	pollingInterval := 5 * time.Second // nolint: mnd
	pollingDeadline := time.Now().Add(timeout)

	var result *types.ScriptResult
	for {
		results, err := act.gseHandler.QueryScriptExecutionResult(std.Context(), taskID, restrictEndpoint)
		if err != nil {
			return nil, fmt.Errorf("failed to query wait status result: %w", err)
		}
		if len(results) != 1 {
			return nil, fmt.Errorf("wait status result count is not 1, count(%d)", len(results))
		}

		result = results[0]

		// The script reports a timeout as a normal payload with exit code 0, so a non-finished
		// status means gse interrupted the script itself and no payload can be expected.
		if result.Status == types.ScriptStatusFinished {
			break
		}

		// A non-zero exit code is never expected: both the terminal payload and the timeout
		// payload are printed with exit code 0, so a failed script lost whatever it printed.
		if result.Status == types.ScriptStatusFailed {
			return nil, fmt.Errorf(
				"wait status script failed, exit-code(%d), err-code(%d), err-msg(%s), screen(%s)",
				result.ExitCode, result.ErrorCode, result.ErrorMessage, result.ScreenLog,
			)
		}

		if time.Now().After(pollingDeadline) {
			// The script has not produced a payload within the wait window, the installer
			// outcome is unknown rather than malformed, so it is reported as a timeout.
			return installer.NewOfflineStatusTimeout(
				instanceID,
				fmt.Sprintf("wait status script did not finish, status(%s), elapsed(%v)", result.Status, timeout),
			), nil
		}

		time.Sleep(pollingInterval)
	}

	installerStatus, err := installer.ParseOfflineStatus(result.ScreenLog, instanceID)
	if err != nil {
		return nil, err
	}

	switch installerStatus.Status {
	case installer.ProcessStateSuccess, installer.ProcessStateFailed, installer.ProcessStateTimeout:
		std.InstanceData().Log().
			Zh("收到离线安装器状态: %s", installerStatus.Status).
			En("received offline installer status: %s", installerStatus.Status).
			Info()

		return installerStatus, nil
	default:
		return nil, fmt.Errorf("installer status is not terminal, status(%s)", installerStatus.Status)
	}
}

// buildWaitStatusScript renders the wait-status script for the target os.
// The status file path follows the os path convention, and the script type decides the interpreter
// used by gse on the target host.
func (act *actionWaitPluginInstallerComplete) buildWaitStatusScript(
	osType criteria.OSType,
	std *pluginUtils.PluginActionStandarder,
) (types.ScriptType, string, error) {

	statusFile := act.buildStatusFilePath(osType, std)

	params := &installer.OfflineStatusScriptParams{
		StatusFilePath: statusFile,
		OperInstID:     std.InstanceData().OperationInstanceID,
		// Script timeout follows the action timeout, which already covers the whole install wait.
		TimeoutSeconds: int64(act.Timeout().Seconds()),
	}

	// The caller has already rejected any other os, so windows is the only special case here.
	if osType == criteria.OSWindows {
		script, err := params.ToWindowsScript()

		return types.ScriptTypePowershell, script, err
	}

	script, err := params.ToUnixScript()

	return types.ScriptTypeBash, script, err
}

// buildStatusFilePath returns the status file path written by the installer tool on the target host.
func (act *actionWaitPluginInstallerComplete) buildStatusFilePath(
	osType criteria.OSType,
	std *pluginUtils.PluginActionStandarder,
) string {
	workDir := std.DeployInfo().InstallerRuntime.OperateWorkDir
	pluginName := std.DeployInfo().Process.PluginName

	if osType == criteria.OSWindows {
		return winpath.Join(workDir, "data", "plugin", "v3", pluginName, installer.StatusFileName)
	}

	return filepath.Join(workDir, "data", "plugin", "v3", pluginName, installer.StatusFileName)
}

func (act *actionWaitPluginInstallerComplete) handleInstallerResult(
	std *pluginUtils.PluginActionStandarder,
	instanceID string,
	installerResult installer.ProcessState,
	installerError string,
) error {

	switch installerResult {
	case installer.ProcessStateSuccess:
		std.InstanceData().Log().
			Zh("收到安装器结果成功").
			En("received installer result is success").
			Info()

		return nil

	case installer.ProcessStateFailed, installer.ProcessStateTimeout:
		std.InstanceData().Log().
			Zh("收到安装器结果不成功, installer-result(%s)", installerResult).
			En("received installer result is not success. installer-result(%s)", installerResult).
			Info()

		if installerError != "" {
			return fmt.Errorf("installer failed. oper-inst-id(%s), action-name(%s), installer-result(%s), err(%s)",
				instanceID, ActionNameWaitPluginInstallerComplete, installerResult, installerError)
		}

		return fmt.Errorf("installer failed. oper-inst-id(%s), action-name(%s), installer-result(%s)",
			instanceID, ActionNameWaitPluginInstallerComplete, installerResult)

	default:
		logger.G.Sys().With("oper-inst-id", instanceID, "state", installerResult).Warn("installer state is not supported")

		return fmt.Errorf("unexpected installer state. state(%s)", installerResult)
	}
}

func (act *actionWaitPluginInstallerComplete) buildOfflineInstallerReadEndpoints(
	osType criteria.OSType,
	std *pluginUtils.PluginActionStandarder,
) (*types.EndpointWithAuth, *types.EndpointWithRestrict, error) {

	agentID := std.DeployInfo().Process.Info.AgentID
	if agentID == "" {
		return nil, nil, errors.New("plugin process agent id is empty")
	}

	// The script reads the status file under the operate user workspace, so it must run as the
	// same operate user carried by the deployment. Legacy deployments may not carry it, fall back
	// to the os default in that case, the same way the install and upgrade actions resolve it.
	operateUser := std.DeployInfo().Process.Identity.User
	if operateUser == "" {
		defaultUser, err := gse.DefaultOperateUser(osType)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get default operate user by os type(%s): %w", osType, err)
		}

		operateUser = defaultUser.String()
	}

	return &types.EndpointWithAuth{
			Endpoint: types.Endpoint{AgentID: agentID},
			User:     operateUser,
		}, &types.EndpointWithRestrict{
			Endpoint: types.Endpoint{AgentID: agentID},
			Offset:   0,
			Limit:    0,
		}, nil
}

func (act *actionWaitPluginInstallerComplete) waitInstallerField(std *pluginUtils.PluginActionStandarder, key string) (string, error) {
	ticker := time.NewTicker(waitInstallerCompleteInterval)
	defer ticker.Stop()

	for {
		select {
		case <-std.Context().Done():

			return "", std.Context().Err()
		case <-ticker.C:
			value, err := act.tryFetchValue(std, key)
			if err != nil {
				return "", err
			}

			if value != "" {
				return value, nil
			}
		}
	}
}

func (act *actionWaitPluginInstallerComplete) tryFetchValue(std *pluginUtils.PluginActionStandarder, key string) (string, error) {
	privateData, err := act.storageActionInstance.GetActionInstancePrivateData(
		std.Context(),
		std.InstanceData().OperationInstanceID,
		ActionNameWaitPluginInstallerComplete)
	if err != nil {
		logger.G.Sys().Ctx(std.Context()).WithErr(err).Error("failed to get action private data")

		return "", err
	}

	rawValue, exists := privateData[key]
	if !exists {
		logger.G.Sys().Ctx(std.Context()).With("oper-inst-id", std.InstanceData().OperationInstanceID, "key", key).Debug("no receive data")

		return "", nil
	}

	value, err := conv.ToString(rawValue)
	if err != nil {
		logger.G.Sys().Ctx(std.Context()).With("oper-inst-id", std.InstanceData().OperationInstanceID, "key", key, "raw-value", rawValue).
			Error("unexpected type for fetched value")

		return "", fmt.Errorf("failed to get value for key. key(%s)", key)
	}

	return value, nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionWaitPluginInstallerComplete) DisplayNameZh() string {
	return "等待插件安装完成"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionWaitPluginInstallerComplete) DisplayNameEn() string {
	return "Wait Plugin Installer Complete"
}
