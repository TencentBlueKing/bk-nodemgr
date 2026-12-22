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
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameInstallPagentByWindowsAuto identifies automatic Windows P-Agent install.
const ActionNameInstallPagentByWindowsAuto = "install_pagent_by_windows_auto"

// NewActionInstallPagentByWindowsAuto creates the automatic Windows P-Agent install action.
func NewActionInstallPagentByWindowsAuto(capability *Capability) action.Definition {
	return &actionInstallPagentByWindowsAuto{
		ssh:                   newActionInstallPagentByWindowsSSH(capability),
		wmi:                   newActionInstallPagentByWMI(capability),
		storageNodeDeployment: capability.StorageNode,
		storageHost:           capability.StorageTopo,
	}
}

// ActParamInstallPagentByWindowsAuto defines the action parameter.
type ActParamInstallPagentByWindowsAuto struct {
	nodeUtils.NodeActionStandardParam `json:",inline"`
}

type actionInstallPagentByWindowsAuto struct {
	ssh *actionInstallPagentByWindowsSSH
	wmi *actionInstallPagentByWMI

	storageNodeDeployment nodeStg.IDaoNodeDeployment
	storageHost           topoStg.IStorageHost
}

// Name returns the name of the action.
func (act *actionInstallPagentByWindowsAuto) Name() string {
	return ActionNameInstallPagentByWindowsAuto
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionInstallPagentByWindowsAuto) DisplayNameZh() string {
	return "自动安装 Windows P-Agent"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionInstallPagentByWindowsAuto) DisplayNameEn() string {
	return "Install Windows P-Agent Automatically"
}

// Version returns the version of the action.
func (act *actionInstallPagentByWindowsAuto) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionInstallPagentByWindowsAuto) Description() string {
	return "Install via the Windows channel selected by relay detection"
}

// Timeout returns the timeout of the action.
func (act *actionInstallPagentByWindowsAuto) Timeout() time.Duration {
	return 3 * time.Minute // nolint: mnd
}

// Tags returns the tags of the action.
func (act *actionInstallPagentByWindowsAuto) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionInstallPagentByWindowsAuto) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns zero because the installer may already be running when the relay callback times out.
func (act *actionInstallPagentByWindowsAuto) MaxRetryCount() uint {
	return 0
}

// DelayFn returns a no-op because installation is never retried automatically.
func (act *actionInstallPagentByWindowsAuto) DelayFn(_ int) func() {
	return func() {}
}

// Do installs the P-Agent using the method selected by relay detection.
func (act *actionInstallPagentByWindowsAuto) Do(ctx *action.InstanceContext) (err error) {
	selected, ok := ctx.Data.PrivateData[types.PDKeyPagentWindowsInstallMethod].(string)
	if !ok {
		return errors.New("missing or invalid Windows P-Agent install method")
	}
	method := types.NodeInstallMethod(selected)
	var install func(*nodeUtils.NodeActionStandarder) error
	switch method {
	case types.NodeInstallMethodSSH:
		install = act.ssh.install
	case types.NodeInstallMethodWMI:
		install = act.wmi.install
	default:
		return fmt.Errorf("unsupported Windows P-Agent install method: %q", method)
	}

	param := new(ActParamInstallPagentByWindowsAuto)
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

	if err := std.SaveBlockingActionName(ActionNameWaitInstallerComplete); err != nil {
		return fmt.Errorf("failed to save blocking action name: %w", err)
	}

	if err := install(std); err != nil {
		return err
	}
	std.DeployInfo().Host.Dynamic.InstallMethod = method

	return nil
}
