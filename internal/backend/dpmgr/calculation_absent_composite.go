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

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (calculation *absentCalculation) calculateAbsentCompositeConfigs(
	nCtx contextx.IContext, policyID int64, targets map[int64]*types.Target,
) ([]*ChangeTask, error) {

	cond := &types.ProcessConfigCondition{ExactInclude: &types.ProcessConfigExactFields{
		Set: []string{compositeConfigSet(policyID)}, IsMainConfig: []bool{false},
	}}
	configs, _, err := calculation.daoProcessConfig.ListProcessConfigs(nCtx, types.UnlimitedPage(), cond)
	if err != nil {
		return nil, fmt.Errorf("failed to list absent composite configs: %w", err)
	}

	tasks := make([]*ChangeTask, 0)
	for _, config := range configs {
		target, err := calculation.absentCompositeTarget(nCtx, config.HostID, targets)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, newCompositeCleanupTask(policyID, config, target))
	}

	return tasks, nil
}

func (calculation *absentCalculation) calculateAbsentCompositeSources(
	nCtx contextx.IContext, policyID int64, spec *types.DeploySpec, targets map[int64]*types.Target,
) ([]*ChangeTask, error) {

	param, err := getCompositePluginParam(spec)
	if err != nil {
		return nil, err
	}
	cond := &types.ProcessCondition{ExactInclude: &types.ProcessExactFields{
		PluginGroup: []string{fmt.Sprintf("%d", policyID)}, PluginPkgName: []string{param.pluginPkgName},
	}}
	processes, _, err := calculation.daoProcess.ListProcesses(nCtx, types.UnlimitedPage(), cond)
	if err != nil {
		return nil, fmt.Errorf("failed to list absent composite source plugins: %w", err)
	}
	tasks := make([]*ChangeTask, 0, len(processes))
	for _, process := range processes {
		target, err := calculation.absentCompositeTarget(nCtx, process.HostID, targets)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &ChangeTask{
			DeployPolicyID: policyID, Action: ChangeActionComposePluginSubConfig, Spec: spec, Target: target,
			composition: &compositionTask{
				source: pluginPkgTaskParam{
					pluginName: process.PluginName, pluginPkgName: param.pluginPkgName, version: param.version,
				},
				operation: types.PluginSubConfigSourceUninstall,
				options: types.PluginDeploymentApplyPluginSubConfigOptions{
					PluginName: param.apply.PluginName, Set: compositeConfigSet(policyID),
				},
			},
		})
	}

	return tasks, nil
}

func (calculation *absentCalculation) absentCompositeTarget(
	nCtx contextx.IContext, hostID int64, targets map[int64]*types.Target,
) (*types.Target, error) {

	if target, ok := targets[hostID]; ok {
		return target, nil
	}
	target, err := calculation.absentTarget(nCtx, hostID)
	if err != nil {
		return nil, err
	}
	targets[hostID] = target

	return target, nil
}

func absentCompositeTaskKey(task *ChangeTask) (string, error) {
	composition := task.composition
	if composition == nil {
		return "", fmt.Errorf("absent composition declaration is missing")
	}
	if len(composition.options.RemoveConfigFileName) > 0 {
		return fmt.Sprintf("composite/config/%d/%q/%q/%q", task.Target.Host.HostID,
			composition.options.PluginName, composition.options.Set, composition.options.RemoveConfigFileName), nil
	}
	if composition.operation == types.PluginSubConfigSourceUninstall {
		return fmt.Sprintf("composite/uninstall/%d/%q", task.Target.Host.HostID, composition.source.pluginName), nil
	}

	return "", fmt.Errorf("unsupported absent composition operation (%s)", composition.operation)
}
