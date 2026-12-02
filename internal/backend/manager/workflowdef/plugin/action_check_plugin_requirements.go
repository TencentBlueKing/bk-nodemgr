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
 * either express or implied. See the License for the specific
 * language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package plugin

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameCheckPluginRequirements selects the dependency files to apply or remove.
	ActionNameCheckPluginRequirements = "check_plugin_requirements"
)

// NewActionCheckPluginRequirements creates an action to select dependency files to apply or remove.
func NewActionCheckPluginRequirements(capability *Capability) action.Definition {
	return &actionCheckPluginRequirements{
		daoPluginDeployment: capability.StoragePlugin,
		fileHandler:         capability.FileHandler,
	}
}

type actionCheckPluginRequirements struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	fileHandler         file.IPluginRequirementHandler
}

// Name returns the action name.
func (act *actionCheckPluginRequirements) Name() string {
	return ActionNameCheckPluginRequirements
}

// Version returns the action version.
func (act *actionCheckPluginRequirements) Version() string {
	return "1.0.0"
}

// Description returns the action description.
func (act *actionCheckPluginRequirements) Description() string {
	return "select plugin dependency files to apply or remove"
}

// Timeout returns the dependency file check timeout.
func (act *actionCheckPluginRequirements) Timeout() time.Duration {
	return 2 * time.Minute // nolint: mnd
}

// Tags returns the action tags.
func (act *actionCheckPluginRequirements) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the action queue.
func (act *actionCheckPluginRequirements) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the action retry count.
func (act *actionCheckPluginRequirements) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn returns the retry delay.
func (act *actionCheckPluginRequirements) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do selects the dependency files to apply and remove into the deployment requirement options.
func (act *actionCheckPluginRequirements) Do(ctx *action.InstanceContext) (err error) {
	param := new(pluginUtils.PluginActionStandardParam)
	if err = conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return fmt.Errorf("failed to parse plugin requirements check action parameters: %w", err)
	}

	// initialize standard data.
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
	requirements, err := act.applicableRequirements(std)
	if err != nil {
		return err
	}

	if (len(requirements) > 0 || len(deploy.Process.Requirements) > 0) && deploy.BaseRuntime.ConfigDir == "" {
		return fmt.Errorf("plugin configuration directory is empty, host-id(%d), plugin-name(%s)", deploy.Process.HostID, deploy.Process.PluginName)
	}

	applyIDs, removeIDs := diffPluginRequirements(
		requirements, deploy.Process.Requirements,
		deploy.BaseRuntime.ConfigDir,
		deploy.RequirementOptions.ApplyAll,
	)
	deploy.RequirementOptions.ApplyRequirementIDs = applyIDs
	deploy.RequirementOptions.RemoveRequirementIDs = removeIDs

	std.InstanceData().Log().
		Zh("依赖文件检查完成, plugin-name(%s), host-id(%d), 适用(%d), 待下发(%d), 待删除(%d)",
			deploy.Process.PluginName, deploy.Process.HostID, len(requirements), len(applyIDs), len(removeIDs)).
		En("dependency files checked, plugin-name(%s), host-id(%d), applicable(%d), to-apply(%d), to-remove(%d)",
			deploy.Process.PluginName, deploy.Process.HostID, len(requirements), len(applyIDs), len(removeIDs)).
		Info()

	return nil
}

func (act *actionCheckPluginRequirements) applicableRequirements(std *pluginUtils.PluginActionStandarder) (
	[]*types.PluginRequirementFileRecord, error) {

	requirements, err := act.fileHandler.ListApplicablePluginRequirements(std.Context(), &std.DeployInfo().Process)
	if err != nil {
		return nil, err
	}

	process := &std.DeployInfo().Process
	slices.SortFunc(requirements, func(left, right *types.PluginRequirementFileRecord) int {
		return cmp.Or(cmp.Compare(left.TargetFileName, right.TargetFileName), cmp.Compare(left.RequirementFileID, right.RequirementFileID))
	})
	destinations := make(map[string]struct{}, len(requirements))
	for _, record := range requirements {
		if err := types.ValidatePluginRequirementFileName(record.TargetFileName); err != nil {
			return nil, fmt.Errorf("failed to validate dependency file name, requirement-file-id(%s): %w",
				record.RequirementFileID, err)
		}
		destination := strings.ToLower(record.TargetFileName)
		if _, exists := destinations[destination]; exists {
			return nil, fmt.Errorf("duplicate dependency file destination, plugin-name(%s), target-file-name(%s)", process.PluginName, destination)
		}
		destinations[destination] = struct{}{}
	}

	std.InstanceData().Log().
		Zh("筛选适用依赖文件完成, plugin-name(%s), host-id(%d), 文件数(%d)",
			process.PluginName, process.HostID, len(requirements)).
		En("applicable dependency files selected, plugin-name(%s), host-id(%d), file-count(%d)",
			process.PluginName, process.HostID, len(requirements)).
		Info()

	return requirements, nil
}

// diffPluginRequirements returns the dependency file IDs to apply and to remove.
func diffPluginRequirements(requirements []*types.PluginRequirementFileRecord, applied []types.ProcessRequirement, targetDir string, applyAll bool) (
	[]string, []string) {

	applicableByID := make(map[string]*types.PluginRequirementFileRecord, len(requirements))
	for _, record := range requirements {
		applicableByID[record.RequirementFileID] = record
	}

	appliedByID := make(map[string]types.ProcessRequirement, len(applied))
	appliedCount := make(map[string]int, len(applied))
	for _, item := range applied {
		appliedByID[item.RequirementID] = item
		appliedCount[item.RequirementID]++
	}

	applyIDs := make([]string, 0, len(requirements))
	removeIDs := make([]string, 0, len(applied))
	removeSet := make(map[string]struct{}, len(applied))

	for _, item := range applied {
		if _, exists := applicableByID[item.RequirementID]; exists {
			continue
		}
		if _, added := removeSet[item.RequirementID]; added {
			continue
		}
		removeSet[item.RequirementID] = struct{}{}
		removeIDs = append(removeIDs, item.RequirementID)
	}

	for _, record := range requirements {
		item, exists := appliedByID[record.RequirementFileID]
		if !exists {
			applyIDs = append(applyIDs, record.RequirementFileID)
			continue
		}

		if !applyAll &&
			appliedCount[record.RequirementFileID] == 1 &&
			strings.EqualFold(item.MD5, record.MD5) &&
			item.TargetFileName == record.TargetFileName &&
			item.TargetPath == targetDir {

			continue
		}

		if _, added := removeSet[record.RequirementFileID]; !added {
			removeSet[record.RequirementFileID] = struct{}{}
			removeIDs = append(removeIDs, record.RequirementFileID)
		}
		applyIDs = append(applyIDs, record.RequirementFileID)
	}

	return applyIDs, removeIDs
}

// DisplayNameZh returns the Chinese display name.
func (act *actionCheckPluginRequirements) DisplayNameZh() string {
	return "检查插件依赖文件"
}

// DisplayNameEn returns the English display name.
func (act *actionCheckPluginRequirements) DisplayNameEn() string {
	return "Check Plugin Requirements"
}
