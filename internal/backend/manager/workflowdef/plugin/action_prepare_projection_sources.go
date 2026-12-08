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
	"fmt"
	"time"

	managerIface "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/iface"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNamePrepareProjectionSources identifies batch source preparation.
const ActionNamePrepareProjectionSources = "prepare_projection_sources"

// NewActionPrepareProjectionSources creates the projection source preparation action.
func NewActionPrepareProjectionSources(capability *Capability) action.Definition {
	return &actionPrepareProjectionSources{
		storagePlugin: capability.StoragePlugin, storageAction: capability.StorageWorkflow, pluginManager: capability.PluginIface,
	}
}

type actionPrepareProjectionSources struct {
	storagePlugin pluginStg.IStorage
	storageAction workflow.IStorageActionInstance
	pluginManager managerIface.IPluginManager
}

// Name returns the action name.
func (act *actionPrepareProjectionSources) Name() string { return ActionNamePrepareProjectionSources }

// DisplayNameZh returns the action display name.
func (act *actionPrepareProjectionSources) DisplayNameZh() string { return "准备投射源插件" }

// DisplayNameEn returns the action display name.
func (act *actionPrepareProjectionSources) DisplayNameEn() string {
	return "Prepare Projection Sources"
}

// Version returns the action version.
func (act *actionPrepareProjectionSources) Version() string { return "1.0.0" }

// Description returns the action description.
func (act *actionPrepareProjectionSources) Description() string { return act.DisplayNameEn() }

// Timeout returns the child workflow wait timeout.
func (act *actionPrepareProjectionSources) Timeout() time.Duration { return 10 * time.Minute } // nolint: mnd

// Tags returns action tags.
func (act *actionPrepareProjectionSources) Tags() []action.Tag { return []action.Tag{} }

// Queue returns the queue of the action.
func (act *actionPrepareProjectionSources) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount disables automatic relaunch while children may still be running.
func (act *actionPrepareProjectionSources) MaxRetryCount() uint { return 0 }

// DelayFn returns the standard retry delay.
func (act *actionPrepareProjectionSources) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do prepares source batches by operation and waits for every launched child before returning.
func (act *actionPrepareProjectionSources) Do(ctx *action.InstanceContext) error {
	param, err := parseProjectionParam(ctx)
	if err != nil {
		return err
	}
	groups, order, err := act.prepareSources(ctx, param)
	if err != nil {
		return err
	}
	nCtx := contextx.From(ctx.Ctx, contextx.WithTenantID(param.TenantID), contextx.WithBKUsername(param.Operator))
	refs, launchErr := act.launchSourceGroups(&action.InstanceContext{Ctx: nCtx, Data: ctx.Data}, param, groups, order)
	successCount := 0
	var waitErr error
	for _, ref := range refs {
		if err := waitPluginSubConfigChild(nCtx, act.storagePlugin, ref.WorkflowID, act.Timeout()); err != nil {
			if waitErr != nil {
				continue
			}
			waitErr = err

			continue
		}
		successCount++
	}
	if launchErr != nil {
		return fmt.Errorf("failed to prepare projection sources, expected workflow count(%d), successful workflow count(%d): %w",
			len(order), successCount, launchErr)
	}
	if waitErr != nil {
		return fmt.Errorf("failed to prepare projection sources, expected workflow count(%d), successful workflow count(%d): %w",
			len(order), successCount, waitErr)
	}

	return nil
}

func (act *actionPrepareProjectionSources) prepareSources(ctx *action.InstanceContext,
	param *OperParamComposeProjectedPluginSubConfigs,
) (map[types.PluginSubConfigSourceOperation][]*types.PluginDeployment, []types.PluginSubConfigSourceOperation, error) {

	groups := make(map[types.PluginSubConfigSourceOperation][]*types.PluginDeployment)
	order := make([]types.PluginSubConfigSourceOperation, 0)
	sources := make(map[string]types.PluginSubConfigSourceOperation, len(param.SourceTokens))
	for index, token := range param.SourceTokens {
		std, err := projectionSource(ctx, act.storagePlugin, param, token)
		if err != nil {
			return nil, nil, err
		}
		oper := param.SourceOperation
		if len(param.SourceOperations) > 0 {
			oper = param.SourceOperations[index]
		}
		if oper == types.PluginSubConfigSourceNone {
			continue
		}
		pluginName := std.DeployInfo().Process.PluginName
		if previous, exists := sources[pluginName]; exists {
			if previous != oper {
				return nil, nil, fmt.Errorf("conflicting projection source operations for plugin(%s): %s and %s", pluginName, previous, oper)
			}

			continue
		}
		sources[pluginName] = oper
		if oper == types.PluginSubConfigSourceUninstall {
			continue
		}
		info := *std.DeployInfo()
		info.ApplyPluginSubConfigOptions = types.PluginDeploymentApplyPluginSubConfigOptions{}
		conf, err := act.storagePlugin.GetPluginDeploymentPluginConf(std.Context(), token)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get projection source config: %w", err)
		}
		if len(groups[oper]) == 0 {
			order = append(order, oper)
		}
		groups[oper] = append(groups[oper], types.NewPluginDeployment(&info, conf))
	}

	return groups, order, nil
}

func (act *actionPrepareProjectionSources) launchSourceGroups(ctx *action.InstanceContext,
	param *OperParamComposeProjectedPluginSubConfigs, groups map[types.PluginSubConfigSourceOperation][]*types.PluginDeployment,
	order []types.PluginSubConfigSourceOperation,
) ([]types.SubWorkflowRef, error) {

	refs := make([]types.SubWorkflowRef, 0, len(order))
	for _, oper := range order {
		workflowID, err := act.launchSources(ctx.Ctx, param, oper, groups[oper])
		if err != nil {
			return refs, fmt.Errorf("failed to launch projection sources(%s): %w", oper, err)
		}
		if workflowID == "" {
			return refs, fmt.Errorf("projection source workflow id is empty, operation(%s)", oper)
		}
		refs = append(refs, types.SubWorkflowRef{WorkflowID: workflowID, WorkflowDomain: types.WorkflowDomainPlugin})
		if err := saveProjectionChildren(act.storageAction, ctx, act.Name(), refs); err != nil {
			return refs, err
		}
	}

	return refs, nil
}

func (act *actionPrepareProjectionSources) launchSources(nCtx contextx.IContext,
	param *OperParamComposeProjectedPluginSubConfigs, oper types.PluginSubConfigSourceOperation,
	deployments []*types.PluginDeployment,
) (string, error) {

	bizIDs := make([]int64, 0, len(deployments))
	for _, deploy := range deployments {
		bizIDs = append(bizIDs, deploy.Info.Process.BizID)
	}
	bizIDs = conv.SliceUnique(bizIDs)
	switch oper {
	case types.PluginSubConfigSourceInstall:
		return act.pluginManager.LaunchInstallPlugin(nCtx, types.InstallPluginParam{
			Type: types.PluginWorkflowTypeInstall, HostIDs: []int64{param.HostID}, BizIDs: bizIDs,
			Operator: param.Operator, PluginDeployments: deployments,
		})
	case types.PluginSubConfigSourceUpgrade:
		return act.pluginManager.LaunchUpgradePlugin(nCtx, types.UpgradePluginParam{
			Type: types.PluginWorkflowTypeUpgrade, HostIDs: []int64{param.HostID}, BizIDs: bizIDs,
			Operator: param.Operator, PluginDeployments: deployments,
		})
	case types.PluginSubConfigSourceApplyConfig:
		return act.pluginManager.LaunchApplyPluginConfig(nCtx, types.ApplyPluginConfigParam{
			Type: types.PluginWorkflowTypeApplyPluginConfig, HostIDs: []int64{param.HostID}, BizIDs: bizIDs,
			Operator: param.Operator, PluginDeployments: deployments,
		})
	default:
		return "", fmt.Errorf("unsupported source operation: %s", oper)
	}
}
