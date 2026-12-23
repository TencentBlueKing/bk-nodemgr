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
	"github.com/TencentBlueKing/bk-nodemgr/internal/relay/relayconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNamePagentDetectInfoByWindowsAuto identifies automatic Windows P-Agent detect.
const ActionNamePagentDetectInfoByWindowsAuto = "pagent_detect_info_by_windows_auto"

// NewActionPagentDetectInfoByWindowsAuto creates the automatic Windows P-Agent detect action.
func NewActionPagentDetectInfoByWindowsAuto(capability *Capability) action.Definition {
	return &actionPagentDetectInfoByWindowsAuto{
		ssh:                   newActionPagentDetectInfoByWindowsSSH(capability),
		wmi:                   newActionPagentDetectInfoByWMI(capability),
		storageNodeDeployment: capability.StorageNode,
		storageHost:           capability.StorageTopo,
		storageActionInstance: capability.StorageWorkflow,
		fileHandler:           capability.FileHandler,
	}
}

// ActParamPagentDetectInfoByWindowsAuto defines the action parameter.
type ActParamPagentDetectInfoByWindowsAuto struct {
	nodeUtils.NodeActionStandardParam `json:",inline"`
}

type actionPagentDetectInfoByWindowsAuto struct {
	ssh *actionPagentDetectInfoByWindowsSSH
	wmi *actionPagentDetectInfoByWMI

	storageNodeDeployment nodeStg.IDaoNodeDeployment
	storageHost           topoStg.IStorageHost
	storageActionInstance workflow.IStorageActionInstance
	fileHandler           file.IPkgReleaseHandler
}

// Name returns the name of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Name() string {
	return ActionNamePagentDetectInfoByWindowsAuto
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionPagentDetectInfoByWindowsAuto) DisplayNameZh() string {
	return "自动探测 Windows P-Agent 信息"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionPagentDetectInfoByWindowsAuto) DisplayNameEn() string {
	return "Detect Windows P-Agent Automatically"
}

// Version returns the version of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Description() string {
	return "Try Windows SSH before WMI via relay"
}

// Timeout returns the timeout of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Timeout() time.Duration {
	return 3 * time.Minute // nolint: mnd
}

// Tags returns the tags of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionPagentDetectInfoByWindowsAuto) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns zero because automatic detection does not retry in-place;
// manual retry creates a new operation instance with clean private_data.
func (act *actionPagentDetectInfoByWindowsAuto) MaxRetryCount() uint {
	return 0
}

// DelayFn returns a no-op because detection is not retried automatically.
func (act *actionPagentDetectInfoByWindowsAuto) DelayFn(_ int) func() {
	return func() {}
}

// Do detects the Windows host and selects the relay install method.
func (act *actionPagentDetectInfoByWindowsAuto) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamPagentDetectInfoByWindowsAuto)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	std := nodeUtils.NewNodeActionStandarder(act.storageNodeDeployment, act.storageHost)
	if err = std.Initialize(ctx, param.NodeActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	method, err := detectPagentWindowsMethod(std.DeployInfo().Host.Dynamic.LoginMode, func() error {
		name, key := pagentRelayDetectTarget(act.Name(), types.NodeInstallMethodSSH)

		return act.ssh.detect(std, name, key)
	}, func(sshErr error) error {
		std.InstanceData().Log().
			Zh("Windows SSH 探测失败，切换到 WMI: %s", sshErr.Error()).
			En("Windows SSH detection failed, falling back to WMI: %s", sshErr.Error()).
			Warn()
		name, key := pagentRelayDetectTarget(act.Name(), types.NodeInstallMethodWMI)

		return act.wmi.detect(std, name, key)
	})
	if err != nil {
		return err
	}
	if err := selectPagentWindowsVersion(std, act.fileHandler); err != nil {
		return err
	}

	if err := act.storageActionInstance.UpsertActionInstancePrivateData(
		std.Context(), ctx.Data.OperationInstanceID, ActionNameInstallPagentByWindowsAuto,
		map[string]any{types.PDKeyPagentWindowsInstallMethod: string(method)},
	); err != nil {
		return fmt.Errorf("failed to save Windows P-Agent install method: %w", err)
	}

	return nil
}

func detectPagentWindowsMethod(mode types.LoginMode, ssh func() error, wmi func(error) error) (types.NodeInstallMethod, error) {
	if sshErr := ssh(); sshErr != nil {
		if mode == types.LoginModeKeyFile {
			return "", fmt.Errorf("windows ssh detection with key file failed: %w", sshErr)
		}
		if err := wmi(sshErr); err != nil {
			return "", fmt.Errorf("windows ssh detection failed: %w, wmi detection failed: %w", sshErr, err)
		}

		return types.NodeInstallMethodWMI, nil
	}

	return types.NodeInstallMethodSSH, nil
}

// pagentRelayDetectTarget encodes the install method into ActionName ("<actionName>:<method>")
// so Relay's echoed callback isolates SSH and WMI results under separate private_data keys
// within the same auto action without changing the Relay protocol.
// Keep in sync with parseRelayDetectTarget in
// internal/backend/router/api-v3/callback/workflow/node/report_relay_detect_result.go.
func pagentRelayDetectTarget(actionName string, method types.NodeInstallMethod) (string, string) {
	return actionName + ":" + string(method), relayconstant.DetectResultKey + "_" + string(method)
}
