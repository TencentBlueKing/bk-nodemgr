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
	"maps"
	"path"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

type compositePluginParam struct {
	pluginPkgName       string
	version             string
	customConfigContext map[string]any
	placementHostIDs    []int64
	apply               *types.DeploySpecApplyPluginSubConfigParam
	projected           bool
}

type compositionTask struct {
	source    pluginPkgTaskParam
	operation types.PluginSubConfigSourceOperation
	options   types.PluginDeploymentApplyPluginSubConfigOptions
}

func getCompositePluginParam(spec *types.DeploySpec) (*compositePluginParam, error) {
	switch spec.Type() {
	case types.DeploySpecTypeSpecifyPluginPkgAndApplySubConfig:
		param, err := spec.GetSpecifyPluginPkgAndApplySubConfigParam()
		if err != nil {
			return nil, fmt.Errorf("failed to get composite plugin param: %w", err)
		}

		return &compositePluginParam{
			pluginPkgName: param.PluginPkgName, version: param.Version,
			customConfigContext: param.CustomConfigContext, apply: param.ApplyPluginSubConfig,
		}, nil
	case types.DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig:
		param, err := spec.GetProjectPluginPkgToHostsAndApplySubConfigParam()
		if err != nil {
			return nil, fmt.Errorf("failed to get projected composite plugin param: %w", err)
		}

		return &compositePluginParam{
			pluginPkgName: param.PluginPkgName, version: param.Version,
			customConfigContext: param.CustomConfigContext, apply: param.ApplyPluginSubConfig,
			placementHostIDs: param.PlacementHostIDs, projected: true,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported composite spec type: %s", spec.Type())
	}
}

func compositeConfigSet(policyID int64) string {
	return genDeployPolicyProcessConfigSet(policyID) + "_composite"
}

func newCompositionTask(params *AnalyzeParams, param *compositePluginParam, source *types.Target) *compositionTask {
	pluginName := genPluginNameForSpecifyPluginPkg(param.pluginPkgName, params.DeployPolicyID, source.ServiceInstance.ModuleID)
	if param.projected {
		pluginName = genPluginNameForProjectPluginPkgToHosts(param.pluginPkgName, params.DeployPolicyID,
			source.ServiceInstance.ModuleID, source.Host.HostID)
	}
	// Spec order is part of the policy contract; runtime ports never participate in identity.
	identity := fmt.Sprintf("%s_%s_%d_%d_%d", compositeConfigSet(params.DeployPolicyID), params.Spec.Type(),
		params.specIndex, source.ServiceInstance.ModuleID, source.Host.HostID)
	details := make([]*types.PluginConfigDetail, 0, len(param.apply.ConfigFilesDetail))
	for _, detail := range param.apply.ConfigFilesDetail {
		copyDetail := *detail
		ext := path.Ext(detail.TemplateName)
		copyDetail.Name = fmt.Sprintf("%s_%s%s", strings.TrimSuffix(detail.TemplateName, ext), identity, ext)
		details = append(details, &copyDetail)
	}

	return &compositionTask{
		source: pluginPkgTaskParam{
			pluginName: pluginName, pluginPkgName: param.pluginPkgName,
			version: param.version, customConfigContext: param.customConfigContext,
		},
		operation: types.PluginSubConfigSourceNone,
		options: types.PluginDeploymentApplyPluginSubConfigOptions{
			PluginName: param.apply.PluginName, Set: compositeConfigSet(params.DeployPolicyID),
			ConfigFilesDetail: details, CustomConfigContext: param.apply.CustomConfigContext,
			PluginInfoFieldMapping: param.apply.PluginInfoFieldMapping,
		},
	}
}

func (analyzer *Analyzer) analyzeCompositePluginSubConfig(nCtx contextx.IContext, params *AnalyzeParams) ([]*ChangeTask, error) {
	param, err := getCompositePluginParam(params.Spec)
	if err != nil {
		return nil, err
	}
	hostIDs := conv.SliceUnique(conv.SliceToSlice(params.Targets, func(target *types.Target) int64 {
		return target.Host.HostID
	}))
	placementHosts := make(map[int64]*types.Host)
	if param.projected {
		hostIDs = param.placementHostIDs
		placementHosts, err = analyzer.listPlacementHostMap(nCtx, hostIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to get composite placement hosts: %w", err)
		}
	}
	processMap := make(map[string]*types.Process)
	if len(hostIDs) > 0 {
		processMap, err = analyzer.listProjectPluginPkgProcessMap(nCtx, param.pluginPkgName, hostIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to get composite source processes: %w", err)
		}
	}
	mainConfigs, err := analyzer.listPluginMainConfigMap(nCtx, processMap)
	if err != nil {
		return nil, err
	}
	configMap := make(map[string]*types.ProcessConfig, len(params.compositeConfigs))
	for _, config := range params.compositeConfigs {
		configMap[compositeConfigKey(config.HostID, config.ProcessName, config.Name)] = config
	}
	targetProcesses, err := analyzer.listProcessMap(nCtx, param.apply.PluginName, hostIDs)
	if err != nil {
		return nil, err
	}
	tasks := make([]*ChangeTask, 0)
	for _, source := range params.Targets {
		targets, err := compositeExecutionTargets(param, source, placementHosts)
		if err != nil {
			return nil, err
		}
		for _, target := range targets {
			changes, err := analyzer.buildCompositeChangeTasks(nCtx, params, param, source, target,
				processMap, mainConfigs, configMap, targetProcesses)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, changes...)
		}
	}

	return tasks, nil
}

func (analyzer *Analyzer) buildCompositeChangeTasks(nCtx contextx.IContext, params *AnalyzeParams,
	param *compositePluginParam, source, target *types.Target, processes map[string]*types.Process,
	mainConfigs map[string][]*types.ProcessConfig, configs map[string]*types.ProcessConfig,
	targetProcesses map[string]*types.Process) ([]*ChangeTask, error) {

	composition := newCompositionTask(params, param, source)
	key := genProcessUniqueID(target.Host.HostID, composition.source.pluginName)
	process := processes[key]
	composition.operation = compositeSourceOperation(process, mainConfigs[key], param)
	if composition.operation == types.PluginSubConfigSourceNone &&
		!compositeTargetChanged(target.Host.HostID, composition.options, configs, process) {

		targetProcess := targetProcesses[genProcessUniqueID(target.Host.HostID, composition.options.PluginName)]
		changed, err := analyzer.compositeRenderedConfigChanged(nCtx, source, composition, process, targetProcess, configs)
		if err != nil {
			return nil, err
		}
		if !changed {
			return []*ChangeTask{}, nil
		}
	}

	return []*ChangeTask{{
		DeployPolicyID: params.DeployPolicyID, Action: ChangeActionComposePluginSubConfig,
		Spec: params.Spec, Target: target, ConfigSource: source, composition: composition,
	}}, nil
}

func compositeExecutionTargets(param *compositePluginParam, source *types.Target, hosts map[int64]*types.Host) ([]*types.Target, error) {
	if !param.projected {
		return []*types.Target{source}, nil
	}
	if source.Host.HostID <= 0 {
		return nil, fmt.Errorf("composite source host id is required")
	}
	targets := make([]*types.Target, 0, len(param.placementHostIDs))
	for _, hostID := range param.placementHostIDs {
		targets = append(targets, newProjectPluginPkgTarget(hosts[hostID], source.ServiceInstance))
	}

	return targets, nil
}

func compositeSourceOperation(process *types.Process, configs []*types.ProcessConfig,
	param *compositePluginParam) types.PluginSubConfigSourceOperation {

	if process == nil {
		return types.PluginSubConfigSourceInstall
	}
	if process.Info.Version != param.version {
		return types.PluginSubConfigSourceUpgrade
	}
	if pluginMainConfigContextChanged(configs, param.customConfigContext) {
		return types.PluginSubConfigSourceApplyConfig
	}

	return types.PluginSubConfigSourceNone
}

func compositeConfigKey(hostID int64, pluginName, name string) string {
	return fmt.Sprintf("%d/%s/%s", hostID, pluginName, name)
}

func (analyzer *Analyzer) listCompositeConfigs(nCtx contextx.IContext, policyID int64) ([]*types.ProcessConfig, error) {
	cond := &types.ProcessConfigCondition{ExactInclude: &types.ProcessConfigExactFields{
		Set: []string{compositeConfigSet(policyID)}, IsMainConfig: []bool{false},
	}}
	configs, _, err := analyzer.daoProcessConfig.ListProcessConfigs(nCtx, types.UnlimitedPage(), cond)
	if err != nil {
		return nil, fmt.Errorf("failed to list composite target configs: %w", err)
	}

	return configs, nil
}

func compositeTargetChanged(hostID int64, options types.PluginDeploymentApplyPluginSubConfigOptions,
	configs map[string]*types.ProcessConfig, process *types.Process) bool {

	for _, detail := range options.ConfigFilesDetail {
		config := configs[compositeConfigKey(hostID, options.PluginName, detail.Name)]
		if config == nil || config.Set != options.Set || config.TemplateName != detail.TemplateName {
			return true
		}
		if compositeContextChanged(config.CustomConfigContext, options, process) {
			return true
		}
	}

	return false
}

func compositeContextChanged(current map[string]any, options types.PluginDeploymentApplyPluginSubConfigOptions,
	process *types.Process) bool {

	context := maps.Clone(current)
	mapping := options.PluginInfoFieldMapping
	if mapping.BindIP != "" {
		if process == nil || context[mapping.BindIP] != process.BindIP {
			return true
		}
		delete(context, mapping.BindIP)
	}
	if mapping.BindPort != "" {
		port, err := conv.ToInt64(context[mapping.BindPort])
		if err != nil {
			return true
		}
		if process == nil || port != int64(process.BindPort) {
			return true
		}
		delete(context, mapping.BindPort)
	}

	return !sameCustomConfigContext(context, options.CustomConfigContext)
}

func analyzeCompositeCleanup(unit *DeployUnit, configs []*types.ProcessConfig) ([]*ChangeTask, error) {
	if len(configs) == 0 {
		return []*ChangeTask{}, nil
	}
	desired := make(map[string]struct{})
	for index, spec := range unit.Specs {
		if spec.Type() != types.DeploySpecTypeSpecifyPluginPkgAndApplySubConfig &&
			spec.Type() != types.DeploySpecTypeProjectPluginPkgToHostsAndApplySubConfig {

			continue
		}
		param, err := getCompositePluginParam(spec)
		if err != nil {
			return nil, err
		}
		params := &AnalyzeParams{DeployPolicyID: unit.DeployPolicyID, Spec: spec, specIndex: index}
		collectDesiredCompositeConfigs(desired, params, param, unit.Targets)
	}
	tasks := make([]*ChangeTask, 0)
	hosts := groupTargetsByHost(unit.Targets)
	for _, config := range configs {
		if _, ok := desired[compositeConfigKey(config.HostID, config.ProcessName, config.Name)]; ok {
			continue
		}
		tasks = append(tasks, newCompositeCleanupTask(unit.DeployPolicyID, config, selectSubConfigTarget(config.HostID, hosts)))
	}

	return tasks, nil
}

func collectDesiredCompositeConfigs(desired map[string]struct{}, params *AnalyzeParams,
	param *compositePluginParam, sources []*types.Target) {

	for _, source := range sources {
		composition := newCompositionTask(params, param, source)
		hostIDs := []int64{source.Host.HostID}
		if param.projected {
			hostIDs = param.placementHostIDs
		}
		for _, hostID := range hostIDs {
			for _, detail := range composition.options.ConfigFilesDetail {
				desired[compositeConfigKey(hostID, param.apply.PluginName, detail.Name)] = struct{}{}
			}
		}
	}
}

func newCompositeCleanupTask(policyID int64, config *types.ProcessConfig, target *types.Target) *ChangeTask {
	return &ChangeTask{
		DeployPolicyID: policyID, Action: ChangeActionComposePluginSubConfig, Target: target,
		composition: &compositionTask{
			source:    pluginPkgTaskParam{pluginName: config.ProcessName},
			operation: types.PluginSubConfigSourceNone,
			options: types.PluginDeploymentApplyPluginSubConfigOptions{
				PluginName: config.ProcessName, Set: config.Set, RemoveConfigFileName: []string{config.Name},
			},
		},
	}
}
