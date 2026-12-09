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

package types

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

// ===============================================================================
// Node Manager Params
// ===============================================================================

// InstallNodeParam install node param.
type InstallNodeParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	DeployPolicyIDs []int64
	NodeDeployments []*NodeDeployment
}

// UpgradeNodeParam upgrade node param.
type UpgradeNodeParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	DeployPolicyIDs []int64
	NodeDeployments []*NodeDeployment
}

// ReconfigNodeParam reconfig node param.
type ReconfigNodeParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	NodeDeployments []*NodeDeployment
}

// RestartNodeParam restart node param.
type RestartNodeParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	NodeDeployments []*NodeDeployment
}

// UninstallNodeParam uninstall node param.
type UninstallNodeParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	DeployPolicyIDs []int64
	NodeDeployments []*NodeDeployment
}

// AssignProxyUnitParam assign proxy unit param.
type AssignProxyUnitParam struct {
	Type            NodeWorkflowType
	BizIDs          []int64
	Operator        string
	NodeDeployments []*NodeDeployment
}

// RetryNodeWorkflowOperationParam retry node workflow operation param.
type RetryNodeWorkflowOperationParam struct {
	WorkflowID   string
	RetryMod     operation.RetryMode
	OperationIDs []string
}

// TerminateNodeWorkflowOperationParam terminate node workflow operation param.
type TerminateNodeWorkflowOperationParam struct {
	WorkflowID   string
	OperationIDs []string
}

// GetNodeWorklfowOperationManualInfoParam get node workflow operation manual info param.
type GetNodeWorklfowOperationManualInfoParam struct {
	WorkflowID  string
	OperationID string
}

// ===============================================================================
// Plugin Manager Params
// ===============================================================================

// InstallPluginParam define the param of LaunchInstallPlugin.
type InstallPluginParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// UpgradePluginParam define the param of LaunchUpgradePlugin.
type UpgradePluginParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// UninstallPluginParam define the param of LaunchUninstallPlugin.
type UninstallPluginParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// StartProcessParam define the param of LaunchStartProcess.
type StartProcessParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	PluginDeployments []*PluginDeployment
}

// RestartProcessParam define the param of LaunchRestartProcess.
type RestartProcessParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	PluginDeployments []*PluginDeployment
}

// ApplyPluginRequirementsParam defines the params for applying dependency files and restarting processes.
type ApplyPluginRequirementsParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// MigrateFromV2Param define the param of LaunchMigrateFromV2.
type MigrateFromV2Param struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	PluginDeployments []*PluginDeployment
}

// StopProcessParam define the param of LaunchStopProcess.
type StopProcessParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	PluginDeployments []*PluginDeployment
}

// StartDebugPluginParam define the param of LaunchDebugPlugin.
type StartDebugPluginParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	PluginDeployments []*PluginDeployment
}

// StopDebugPluginParam defines the param of StopDebugPlugin.
type StopDebugPluginParam struct {
	WorkflowID string
}

// ApplyPluginConfigParam defines the param of LaunchApplyPluginConfig.
type ApplyPluginConfigParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// ApplyPluginSubConfigParam define the param of LaunchApplyPluginSubConfig.
type ApplyPluginSubConfigParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// PluginSubConfigSourceOperation selects the source preparation or post-cleanup operation.
type PluginSubConfigSourceOperation string

const (
	// PluginSubConfigSourceNone uses the current source process without installing or upgrading it.
	PluginSubConfigSourceNone PluginSubConfigSourceOperation = "none"
	// PluginSubConfigSourceInstall installs the source plugin before applying target configs.
	PluginSubConfigSourceInstall PluginSubConfigSourceOperation = "install"
	// PluginSubConfigSourceUpgrade upgrades the source plugin before applying target configs.
	PluginSubConfigSourceUpgrade PluginSubConfigSourceOperation = "upgrade"
	// PluginSubConfigSourceApplyConfig applies the source main config before applying target configs.
	PluginSubConfigSourceApplyConfig PluginSubConfigSourceOperation = "apply_config"
	// PluginSubConfigSourceUninstall removes the source plugin after all target configs are cleaned up.
	PluginSubConfigSourceUninstall PluginSubConfigSourceOperation = "uninstall"
)

// Validate checks the source operation.
func (oper PluginSubConfigSourceOperation) Validate() error {
	switch oper {
	case PluginSubConfigSourceNone, PluginSubConfigSourceInstall, PluginSubConfigSourceUpgrade,
		PluginSubConfigSourceApplyConfig, PluginSubConfigSourceUninstall:
		return nil
	default:
		return fmt.Errorf("invalid plugin sub-config source operation: %s", oper)
	}
}

// ComposePluginSubConfigParam defines inputs for source-to-target config composition.
type ComposePluginSubConfigParam struct {
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
	// SourceOperation is independent of the source deployment's install options.
	SourceOperation PluginSubConfigSourceOperation
}

// ComposeProjectedPluginSubConfigsParam defines a remote projection batch on one execution host.
// Sources are prepared together; each source's target is applied in input order.
type ComposeProjectedPluginSubConfigsParam struct {
	HostID            int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
	// SourceOperation applies to all sources when SourceOperations is empty.
	SourceOperation PluginSubConfigSourceOperation
	// SourceOperations follows PluginDeployments order and is mutually exclusive with SourceOperation.
	// When provided, every source must have an explicit operation, including none.
	SourceOperations []PluginSubConfigSourceOperation
}

// ValidatePluginSubConfigSourceOperations checks unified or per-source operation selection.
func ValidatePluginSubConfigSourceOperations(unified PluginSubConfigSourceOperation,
	operations []PluginSubConfigSourceOperation, sourceCount int) error {

	if len(operations) == 0 {
		return unified.Validate()
	}
	if unified != "" {
		return fmt.Errorf("source_operation and source_operations are mutually exclusive")
	}
	if len(operations) != sourceCount {
		return fmt.Errorf("source_operations count(%d) does not match source count(%d)", len(operations), sourceCount)
	}
	for index, oper := range operations {
		if err := oper.Validate(); err != nil {
			return fmt.Errorf("invalid source operation at index(%d): %w", index, err)
		}
	}

	return nil
}

// RemovePluginSubConfigParam define the param of LaunchRemovePluginSubConfig.
type RemovePluginSubConfigParam struct {
	Type              PluginWorkflowType
	HostIDs           []int64
	BizIDs            []int64
	Operator          string
	DeployPolicyIDs   []int64
	PluginDeployments []*PluginDeployment
}

// RetryPluginWorkflowOperationParam retry node workflow operation param.
type RetryPluginWorkflowOperationParam struct {
	WorkflowID   string
	RetryMod     operation.RetryMode
	OperationIDs []string
}

// TerminatePluginWorkflowOperationParam terminate node workflow operation param.
type TerminatePluginWorkflowOperationParam struct {
	WorkflowID   string
	OperationIDs []string
}

// ===============================================================================
// DeployPolicy Manager Params
// ===============================================================================

// ExecuteDeployPolicyParam execute deploy policy param.
type ExecuteDeployPolicyParam struct {
	DeployPolicyIDs []int64
	Operator        string
}

// ===============================================================================
// Package Manager Params
// ===============================================================================

// PackageImportParam defines the input for launching a package import workflow.
type PackageImportParam struct {
	Type               PackageWorkflowType
	Operator           string
	PackageDeployments []*PackageDeployment
}

// PackageExportParam defines the parameters for exporting a published plugin package.
type PackageExportParam struct {
	Type               PackageWorkflowType
	Operator           string
	PackageDeployments []*PackageDeployment
}
