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
	"errors"
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/access"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// CompositionResult identifies the children the policy must wait for after dispatch.
type CompositionResult struct {
	WorkflowIDs    []string `json:"workflow_ids"`
	DispatchFailed bool     `json:"dispatch_failed"`
}

func (executor *Executor) executeCompositePluginSubConfig(nCtx contextx.IContext, execution ExecutionParam, tasks []*ChangeTask) error {
	if execution.Composition == nil {
		return errors.New("composition workflow tracking is required")
	}
	operator, err := access.GetVirtualUserBKUsername(nCtx)
	if err != nil {
		return fmt.Errorf("failed to get composition operator: %w", err)
	}
	// A policy can require different source operations on different hosts.
	batches := make(map[types.PluginSubConfigSourceOperation][]*ChangeTask)
	for _, task := range tasks {
		if task.composition == nil || task.Target == nil || task.Target.Host.Static == nil {
			return errors.New("composition and target host are required")
		}
		op := task.composition.operation
		batches[op] = append(batches[op], task)
	}
	var dispatchErr error
	for op, batch := range batches {
		workflowID, err := executor.launchComposition(nCtx, operator, op, batch)
		if err != nil {
			dispatchErr = errors.Join(dispatchErr, fmt.Errorf("failed to launch composition (%s): %w", op, err))
			continue
		}
		execution.Composition.WorkflowIDs = append(execution.Composition.WorkflowIDs, workflowID)
		if err := executor.recordWorkflowChild(nCtx, execution, batch, types.WorkflowDomainPlugin, workflowID); err != nil {
			dispatchErr = errors.Join(dispatchErr, err)
		}
	}

	return dispatchErr
}

func (executor *Executor) launchComposition(nCtx contextx.IContext, operator string,
	op types.PluginSubConfigSourceOperation, tasks []*ChangeTask) (string, error) {

	param := types.ComposePluginSubConfigParam{
		Operator: operator, SourceOperation: op, DeployPolicyIDs: collectDeployPolicyIDs(tasks), BizIDs: collectTargetBizIDs(tasks),
		HostIDs: make([]int64, 0, len(tasks)), PluginDeployments: make([]*types.PluginDeployment, 0, len(tasks)),
	}
	plugins := make(map[string]*types.Plugin)
	hosts := make(map[int64]struct{})
	for _, task := range tasks {
		source := task.composition.source
		host := task.Target.Host
		hosts[host.HostID] = struct{}{}
		if op == types.PluginSubConfigSourceInstall {
			plugins[source.pluginName] = &types.Plugin{
				TenantID: nCtx.TenantID(), Name: source.pluginName, PkgName: source.pluginPkgName,
				Group: fmt.Sprintf("%d", task.DeployPolicyID), Memo: fmt.Sprintf("this plugin is created by deploy policy %d", task.DeployPolicyID),
			}
		}
		param.PluginDeployments = append(param.PluginDeployments, types.NewPluginDeployment(&types.PluginDeploymentInfo{
			Process: types.Process{
				TenantID: nCtx.TenantID(), HostID: host.HostID, BizID: host.Static.BizID, PluginName: source.pluginName,
			},
			ConfigSource:                getTaskConfigSource(task),
			InstallOptions:              types.PluginDeploymentInstallOptions{Version: source.version, RenewSubConfig: true},
			ApplyPluginSubConfigOptions: task.composition.options,
		}, &types.PluginDeploymentPluginConf{CustomConfigContext: source.customConfigContext}))
	}
	param.HostIDs = conv.MapKeyToSlice(hosts)
	if len(plugins) > 0 {
		if err := executor.daoPlugin.UpsertManyPlugins(nCtx, conv.MapValueToSlice(plugins)...); err != nil {
			return "", fmt.Errorf("failed to upsert composition source: %w", err)
		}
	}

	return executor.pluginManager.LaunchComposePluginSubConfig(nCtx, param)
}
