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

type compositionTask struct {
	source    pluginPkgTaskParam
	operation types.PluginSubConfigSourceOperation
	options   types.PluginDeploymentApplyPluginSubConfigOptions
}

func (analyzer *Analyzer) analyzeCompositePluginSubConfig(nCtx contextx.IContext, params *AnalyzeParams) ([]*ChangeTask, error) {
	param, err := params.Spec.GetSpecifyPluginPkgAndApplySubConfigParam()
	if err != nil {
		return nil, fmt.Errorf("failed to get composite plugin param: %w", err)
	}

	targets := groupTargetsByHost(params.Targets)
	configs, err := analyzer.listCompositeConfigs(nCtx, params.DeployPolicyID, targets)
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return []*ChangeTask{}, nil
	}

	hostIDs := conv.MapKeyToSlice(targets)
	targetName := param.ApplyPluginSubConfig.PluginName
	targetProcesses, err := analyzer.listProcessMap(nCtx, targetName, hostIDs)
	if err != nil {
		return nil, err
	}
	processes, err := analyzer.listProjectPluginPkgProcessMap(nCtx, param.PluginPkgName, hostIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get composite source processes: %w", err)
	}
	mainConfigs, err := analyzer.listPluginMainConfigMap(nCtx, processes)
	if err != nil {
		return nil, err
	}

	tasks := make([]*ChangeTask, 0, len(params.Targets))
	for _, target := range params.Targets {
		hostID := target.Host.HostID
		targetProcess := targetProcesses[genProcessUniqueID(hostID, targetName)]
		if targetProcess == nil {
			return nil, fmt.Errorf("composite target plugin(%s) is not installed on host(%d)", targetName, hostID)
		}

		composition := newCompositionTask(params, param, target)
		key := genProcessUniqueID(hostID, composition.source.pluginName)
		composition.operation = compositeSourceOperation(processes[key], mainConfigs[key], param)
		task := &ChangeTask{
			DeployPolicyID: params.DeployPolicyID,
			Action:         ChangeActionComposePluginSubConfig,
			Spec:           params.Spec,
			Target:         target,
			ConfigSource:   target,
			composition:    composition,
		}
		// Source changes may assign a new binding. Only compare rendered files for an unchanged source.
		changed := composition.operation != types.PluginSubConfigSourceNone
		if !changed {
			changed, err = analyzer.compositeTargetChanged(nCtx, task, processes[key], targetProcess, configs[hostID])
			if err != nil {
				return nil, fmt.Errorf("failed to compare composite target configs, host-id(%d), plugin-name(%s): %w", hostID, targetName, err)
			}
		}
		if changed {
			tasks = append(tasks, task)
		}

		// A host can stay in scope while one of its source modules disappears.
		for _, detail := range composition.options.ConfigFilesDetail {
			delete(configs[hostID], genProcessConfigUniqueID(detail.Name, false))
		}
	}
	if err := checkRemainingCompositeConfigs(configs); err != nil {
		return nil, err
	}

	return tasks, nil
}

func checkRemainingCompositeConfigs(configs map[int64]map[string]*types.ProcessConfig) error {
	for hostID, remaining := range configs {
		if len(remaining) > 0 {
			return fmt.Errorf("host(%d) has out-of-scope composite configs: cleanup is not supported yet", hostID)
		}
	}

	return nil
}

func compositeConfigSet(policyID int64) string {
	return genDeployPolicyProcessConfigSet(policyID) + "_composite"
}

func (analyzer *Analyzer) listCompositeConfigs(nCtx contextx.IContext, policyID int64, targets map[int64]*types.Target) (
	map[int64]map[string]*types.ProcessConfig, error) {

	// Do not filter by current hosts: a dynamic scope can shrink to zero between runs.
	cond := &types.ProcessConfigCondition{
		ExactInclude: &types.ProcessConfigExactFields{
			Set:          []string{compositeConfigSet(policyID)},
			IsMainConfig: []bool{false},
		},
	}
	configs, _, err := analyzer.daoProcessConfig.ListProcessConfigs(nCtx, types.UnlimitedPage(), cond)
	if err != nil {
		return nil, fmt.Errorf("failed to list composite target configs for deploy policy(%d): %w", policyID, err)
	}
	byHost := groupProcessConfigsByHost(configs)
	for hostID := range byHost {
		if _, ok := targets[hostID]; !ok {
			return nil, fmt.Errorf("host(%d) is outside the current scope of deploy policy(%d): composite scope cleanup is not supported yet",
				hostID, policyID)
		}
	}

	return byHost, nil
}

func newCompositionTask(params *AnalyzeParams, param *types.SpecifyPluginPkgAndApplySubConfigParam, target *types.Target) *compositionTask {
	moduleID := target.ServiceInstance.ModuleID
	set := compositeConfigSet(params.DeployPolicyID)
	// Keep the file identity stable across source version, binding and spec order changes.
	identity := fmt.Sprintf("%s_%s_%s_%d_%d", set, params.Spec.Type(), param.PluginPkgName, moduleID, target.Host.HostID)
	apply := param.ApplyPluginSubConfig
	details := make([]*types.PluginConfigDetail, 0, len(apply.ConfigFilesDetail))
	for _, detail := range apply.ConfigFilesDetail {
		copyDetail := *detail
		ext := path.Ext(detail.TemplateName)
		copyDetail.Name = fmt.Sprintf("%s_%s%s", strings.TrimSuffix(detail.TemplateName, ext), identity, ext)
		details = append(details, &copyDetail)
	}

	return &compositionTask{
		source: pluginPkgTaskParam{
			pluginName:          genPluginNameForSpecifyPluginPkg(param.PluginPkgName, params.DeployPolicyID, moduleID),
			pluginPkgName:       param.PluginPkgName,
			version:             param.Version,
			customConfigContext: param.CustomConfigContext,
		},
		options: types.PluginDeploymentApplyPluginSubConfigOptions{
			PluginName:             apply.PluginName,
			Set:                    set,
			ConfigFilesDetail:      details,
			CustomConfigContext:    apply.CustomConfigContext,
			PluginInfoFieldMapping: apply.PluginInfoFieldMapping,
		},
	}
}

func compositeSourceOperation(process *types.Process, configs []*types.ProcessConfig,
	param *types.SpecifyPluginPkgAndApplySubConfigParam) types.PluginSubConfigSourceOperation {

	if process == nil {
		return types.PluginSubConfigSourceInstall
	}
	if process.Info.Version != param.Version {
		return types.PluginSubConfigSourceUpgrade
	}
	if pluginMainConfigContextChanged(configs, param.CustomConfigContext) {
		return types.PluginSubConfigSourceApplyConfig
	}

	return types.PluginSubConfigSourceNone
}

func (analyzer *Analyzer) compositeTargetChanged(nCtx contextx.IContext, task *ChangeTask,
	sourceProcess, targetProcess *types.Process, configs map[string]*types.ProcessConfig) (bool, error) {

	options := task.composition.options
	for _, detail := range options.ConfigFilesDetail {
		config := configs[genProcessConfigUniqueID(detail.Name, false)]
		if config == nil || config.ProcessName != options.PluginName || config.TemplateName != detail.TemplateName {
			return true, nil
		}
		if compositeContextChanged(config.CustomConfigContext, options, sourceProcess) {
			return true, nil
		}
	}

	if analyzer.renderSubConfig == nil {
		return false, fmt.Errorf("composite target config renderer is unavailable")
	}
	// The execution renderer fills the details in place. Keep the task's declarations intact.
	conf := &types.PluginDeploymentPluginConf{
		Set:                 options.Set,
		ConfigFilesDetail:   make([]*types.PluginConfigDetail, 0, len(options.ConfigFilesDetail)),
		CustomConfigContext: make(map[string]any, len(options.CustomConfigContext)),
	}
	for _, detail := range options.ConfigFilesDetail {
		copyDetail := *detail
		conf.ConfigFilesDetail = append(conf.ConfigFilesDetail, &copyDetail)
	}
	maps.Copy(conf.CustomConfigContext, options.CustomConfigContext)
	mapping := options.PluginInfoFieldMapping
	if mapping.BindIP != "" {
		if sourceProcess.BindIP == "" {
			return false, fmt.Errorf("requested source bind IP is unavailable")
		}
		conf.CustomConfigContext[mapping.BindIP] = sourceProcess.BindIP
	}
	if mapping.BindPort != "" {
		if sourceProcess.BindPort <= 0 {
			return false, fmt.Errorf("requested source bind port is unavailable")
		}
		conf.CustomConfigContext[mapping.BindPort] = sourceProcess.BindPort
	}
	info := &types.PluginDeploymentInfo{Process: *targetProcess, ConfigSource: getTaskConfigSource(task)}
	if err := analyzer.renderSubConfig(nCtx, info, conf); err != nil {
		return false, fmt.Errorf("failed to render composite target configs: %w", err)
	}
	for _, detail := range conf.ConfigFilesDetail {
		config := configs[genProcessConfigUniqueID(detail.Name, false)]
		if config == nil || detail.Content != config.Content || detail.FilePath != config.FilePath {
			return true, nil
		}
	}

	return false, nil
}

func compositeContextChanged(current map[string]any, options types.PluginDeploymentApplyPluginSubConfigOptions,
	source *types.Process) bool {

	context := maps.Clone(current)
	mapping := options.PluginInfoFieldMapping
	if mapping.BindIP != "" {
		if context[mapping.BindIP] != source.BindIP {
			return true
		}
		delete(context, mapping.BindIP)
	}
	if mapping.BindPort != "" {
		port, err := conv.ToInt64(context[mapping.BindPort])
		if err != nil || port != int64(source.BindPort) {
			return true
		}
		delete(context, mapping.BindPort)
	}

	return !sameCustomConfigContext(context, options.CustomConfigContext)
}
