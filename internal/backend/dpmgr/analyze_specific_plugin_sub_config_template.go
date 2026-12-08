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

package dpmgr

import (
	"fmt"
	"reflect"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (analyzer *Analyzer) analyzeSpecifyPluginSubConfigTemplate(nCtx contextx.IContext, params *AnalyzeParams) (
	[]*ChangeTask, error) {

	param, err := params.Spec.GetSpecifyPluginSubConfigTemplateParam()
	if err != nil {
		return nil, fmt.Errorf("failed to get specify plugin sub config template param, spec(%+v): %w", params.Spec, err)
	}

	desiredDetails := genDeployPolicySubConfigDetailsByConfigTemplateName(params.DeployPolicyID, param.ConfigFilesDetail)

	hostIDs := conv.SliceToSlice(params.Targets, func(target *types.Target) int64 {
		return target.Host.HostID
	})

	deployPolicyConfigMap, err := analyzer.listDeployPolicySubConfigMap(nCtx, param.PluginName, params.DeployPolicyID)
	if err != nil {
		return nil, err
	}
	hostIDs = append(hostIDs, conv.MapKeyToSlice(deployPolicyConfigMap)...)
	hostIDs = conv.SliceUnique(hostIDs)

	processMap, err := analyzer.listProcessMap(nCtx, param.PluginName, hostIDs)
	if err != nil {
		return nil, err
	}
	desiredDetailMap, err := conv.SliceToMap(
		desiredDetails,
		func(detail *types.PluginConfigDetail) string {
			return genProcessConfigUniqueID(detail.Name, detail.IsMainConfig)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to convert plugin config details to map, count(%d): %w", len(desiredDetails), err)
	}
	targetMap := groupTargetsByHost(params.Targets)
	desiredDetailsByHost := groupDesiredSubConfigDetailsByHost(desiredDetailMap, params.Targets)

	changeTasks := make([]*ChangeTask, 0)

	deleteDetailsByHost := collectSpecifyPluginSubConfigTemplateDeleteDetails(
		desiredDetailsByHost,
		targetMap,
		deployPolicyConfigMap,
		processMap,
		param.PluginName,
	)
	deleteTasks, err := genSpecifyPluginSubConfigTemplateDeleteTasks(
		params.DeployPolicyID,
		param.PluginName,
		param.CustomConfigContext,
		targetMap,
		deleteDetailsByHost,
		processMap,
	)
	if err != nil {
		return nil, err
	}
	changeTasks = append(changeTasks, deleteTasks...)

	applyTasks, err := genSpecifyPluginSubConfigTemplateApplyOrUpdateTasks(
		params.DeployPolicyID,
		param.PluginName,
		param.CustomConfigContext,
		params.Targets,
		desiredDetails,
		deployPolicyConfigMap,
		processMap,
	)
	if err != nil {
		return nil, err
	}
	changeTasks = append(changeTasks, applyTasks...)

	return changeTasks, nil
}

func genSpecifyPluginSubConfigTemplateApplyOrUpdateTasks(
	deployPolicyID int64,
	pluginName string,
	customConfigContext map[string]any,
	targets []*types.Target,
	desiredDetails []*types.PluginConfigDetail,
	deployPolicyConfigMap map[int64]map[string]*types.ProcessConfig,
	processMap map[string]*types.Process,
) ([]*ChangeTask, error) {

	changeTasks := make([]*ChangeTask, 0)
	for _, target := range targets {
		// Targets without a process record are skipped: no sub config workflow is dispatched for them.
		process, ok := processMap[genProcessUniqueID(target.Host.HostID, pluginName)]
		if !ok {
			continue
		}

		targetDetails := genTargetSubConfigDetails(desiredDetails, target)
		applyDetails := findApplyOrUpdateSubConfigDetails(
			targetDetails,
			deployPolicyConfigMap[target.Host.HostID],
			customConfigContext,
		)
		if len(applyDetails) == 0 {
			continue
		}

		applySpec, err := newSpecifyPluginSubConfigSpec(pluginName, applyDetails, customConfigContext)
		if err != nil {
			return nil, fmt.Errorf("failed to create specify plugin sub config template apply spec: %w", err)
		}

		if process.Info.Status == types.ProcessStatusRunning {
			changeTasks = append(changeTasks, newRunningSubConfigApplyTask(deployPolicyID, applySpec, target))
			continue
		}
		changeTasks = append(changeTasks, newNonRunningSubConfigApplyTask(deployPolicyID, applySpec, target))
	}

	return changeTasks, nil
}

func genDeployPolicySubConfigDetailsByConfigTemplateName(deployPolicyID int64, details []*types.PluginConfigDetail) []*types.PluginConfigDetail {
	desiredDetails := make([]*types.PluginConfigDetail, 0, len(details))
	for _, detail := range details {
		if detail == nil {
			continue
		}

		templateName := detail.TemplateName
		if templateName == "" {
			templateName = detail.Name
		}
		if templateName == "" {
			continue
		}

		desiredDetails = append(desiredDetails, &types.PluginConfigDetail{
			Name:         genDeployPolicySubConfigNameByConfigTemplateName(templateName, deployPolicyID),
			FileName:     detail.FileName,
			TemplateName: templateName,
			Content:      detail.Content,
			IsMainConfig: detail.IsMainConfig,
			FilePath:     detail.FilePath,
		})
	}

	return desiredDetails
}

func findApplyOrUpdateSubConfigDetails(
	desiredDetails []*types.PluginConfigDetail,
	currentConfigMap map[string]*types.ProcessConfig,
	customConfigContext map[string]any,
) []*types.PluginConfigDetail {

	applyDetails := make([]*types.PluginConfigDetail, 0)
	for _, detail := range desiredDetails {
		if detail == nil {
			continue
		}

		currentConfig, ok := currentConfigMap[genProcessConfigUniqueID(detail.Name, detail.IsMainConfig)]
		if !ok || isSpecifyPluginSubConfigTemplateDeclarationChanged(detail, currentConfig, customConfigContext) {
			applyDetails = append(applyDetails, detail)
		}
	}

	return applyDetails
}

func isSpecifyPluginSubConfigTemplateDeclarationChanged(
	desiredDetail *types.PluginConfigDetail,
	currentConfig *types.ProcessConfig,
	customConfigContext map[string]any,
) bool {

	if currentConfig == nil {
		return true
	}

	if currentConfig.TemplateName != desiredDetail.TemplateName || currentConfig.EffectiveFileName() != desiredDetail.EffectiveFileName() {
		return true
	}

	return !sameCustomConfigContext(currentConfig.CustomConfigContext, customConfigContext)
}

func sameCustomConfigContext(currentConfigContext, desiredConfigContext map[string]any) bool {
	if len(currentConfigContext) == 0 && len(desiredConfigContext) == 0 {
		return true
	}

	return reflect.DeepEqual(currentConfigContext, desiredConfigContext)
}

func collectSpecifyPluginSubConfigTemplateDeleteDetails(
	desiredDetailsByHost map[int64]map[string]*types.PluginConfigDetail,
	targetMap map[int64]*types.Target,
	deployPolicyConfigMap map[int64]map[string]*types.ProcessConfig,
	processMap map[string]*types.Process,
	pluginName string,
) map[int64][]*types.PluginConfigDetail {

	deleteDetailsByHost := make(map[int64][]*types.PluginConfigDetail)
	seen := make(map[string]struct{})

	for hostID, currentConfigMap := range deployPolicyConfigMap {
		_, inDeployScope := targetMap[hostID]
		_, hasProcess := processMap[genProcessUniqueID(hostID, pluginName)]
		if !inDeployScope || !hasProcess {
			for _, config := range currentConfigMap {
				addDeleteSubConfigDetail(deleteDetailsByHost, seen, hostID, convProcessConfigToPluginConfigDetail(config))
			}

			continue
		}

		staleDetails := findStaleSubConfigDetails(desiredDetailsByHost[hostID], currentConfigMap)
		for _, detail := range staleDetails {
			addDeleteSubConfigDetail(deleteDetailsByHost, seen, hostID, detail)
		}
	}

	return deleteDetailsByHost
}

func genSpecifyPluginSubConfigTemplateDeleteTasks(
	deployPolicyID int64,
	pluginName string,
	customConfigContext map[string]any,
	targetMap map[int64]*types.Target,
	deleteDetailsByHost map[int64][]*types.PluginConfigDetail,
	processMap map[string]*types.Process,
) ([]*ChangeTask, error) {

	changeTasks := make([]*ChangeTask, 0)
	for hostID, details := range deleteDetailsByHost {
		deleteSpec, err := newSpecifyPluginSubConfigSpec(pluginName, details, customConfigContext)
		if err != nil {
			return nil, fmt.Errorf("failed to create specify plugin sub config template delete spec: %w", err)
		}

		target := selectSubConfigTarget(hostID, targetMap)
		process, ok := processMap[genProcessUniqueID(hostID, pluginName)]
		if !ok {
			changeTasks = append(changeTasks, newSubConfigRecordDeleteTask(deployPolicyID, deleteSpec, target))
			continue
		}

		target = selectSubConfigTemplateDeleteTarget(hostID, targetMap, process)
		if process.Info.Status == types.ProcessStatusRunning {
			changeTasks = append(changeTasks, newRunningSubConfigDeleteTask(deployPolicyID, deleteSpec, target))
			continue
		}
		changeTasks = append(changeTasks, newNonRunningSubConfigDeleteTask(deployPolicyID, deleteSpec, target))
	}

	return changeTasks, nil
}

func selectSubConfigTemplateDeleteTarget(hostID int64, targetMap map[int64]*types.Target, process *types.Process) *types.Target {
	if target, ok := targetMap[hostID]; ok {
		return target
	}

	return &types.Target{
		Host: types.Host{
			HostID:   hostID,
			TenantID: process.TenantID,
			Static: &types.HostStatic{
				BizID: process.BizID,
			},
		},
	}
}

// newRunningSubConfigApplyTask builds an apply task for a running process, executed with the reload workflow.
func newRunningSubConfigApplyTask(deployPolicyID int64, spec *types.DeploySpec, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: deployPolicyID,
		Action:         ChangeActionPluginApplySubConfig,
		Spec:           spec,
		Target:         target,
		ConfigSource:   target,
	}
}

// newNonRunningSubConfigApplyTask builds an apply task for a non-running process, executed with the no-reload workflow.
func newNonRunningSubConfigApplyTask(deployPolicyID int64, spec *types.DeploySpec, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: deployPolicyID,
		Action:         ChangeActionPluginApplySubConfigNoReload,
		Spec:           spec,
		Target:         target,
		ConfigSource:   target,
	}
}

// newRunningSubConfigDeleteTask builds a delete task for a running process, executed with the reload workflow.
func newRunningSubConfigDeleteTask(deployPolicyID int64, spec *types.DeploySpec, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: deployPolicyID,
		Action:         ChangeActionPluginDeleteSubConfig,
		Spec:           spec,
		Target:         target,
		ConfigSource:   target,
	}
}

// newNonRunningSubConfigDeleteTask builds a delete task for a non-running process, executed with the no-reload workflow.
func newNonRunningSubConfigDeleteTask(deployPolicyID int64, spec *types.DeploySpec, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: deployPolicyID,
		Action:         ChangeActionPluginDeleteSubConfigNoReload,
		Spec:           spec,
		Target:         target,
		ConfigSource:   target,
	}
}

// newSubConfigRecordDeleteTask builds a record-only delete task for hosts without a process record.
func newSubConfigRecordDeleteTask(deployPolicyID int64, spec *types.DeploySpec, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: deployPolicyID,
		Action:         ChangeActionPluginDeleteSubConfigRecord,
		Spec:           spec,
		Target:         target,
		ConfigSource:   target,
	}
}

func findSubConfigDetailsToApply(
	desiredDetails []*types.PluginConfigDetail,
	currentConfigMap map[string]*types.ProcessConfig,
	customConfigContext map[string]any,
) []*types.PluginConfigDetail {

	applyDetails := make([]*types.PluginConfigDetail, 0)
	for _, detail := range desiredDetails {
		if detail == nil {
			continue
		}

		currentConfig := currentConfigMap[genProcessConfigUniqueID(detail.Name, detail.IsMainConfig)]
		if currentConfig != nil && currentConfig.EffectiveFileName() == detail.EffectiveFileName() &&
			sameCustomConfigContext(currentConfig.CustomConfigContext, customConfigContext) {

			continue
		}

		applyDetails = append(applyDetails, detail)
	}

	return applyDetails
}
