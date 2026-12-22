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

package deploypolicy

import (
	"errors"
	"fmt"
	"time"

	deployPolicyUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/deploypolicy/utils"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/retrier"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameWaitPluginCompositions waits for compositions launched by the dispatch action.
const ActionNameWaitPluginCompositions = "wait_plugin_compositions"

// NewActionWaitPluginCompositions creates the completion step for composite policies.
func NewActionWaitPluginCompositions(capability *Capability) action.Definition {
	return &actionWaitPluginCompositions{workflows: capability.StoragePlugin}
}

type actionWaitPluginCompositions struct {
	workflows plugin.IDaoPluginWorkflow
}

func (act *actionWaitPluginCompositions) Name() string { return ActionNameWaitPluginCompositions }
func (act *actionWaitPluginCompositions) DisplayNameZh() string {
	return "等待组合插件部署完成"
}
func (act *actionWaitPluginCompositions) DisplayNameEn() string {
	return "Wait for Plugin Compositions"
}
func (act *actionWaitPluginCompositions) Version() string     { return "1.0.0" }
func (act *actionWaitPluginCompositions) Description() string { return act.DisplayNameEn() }
func (act *actionWaitPluginCompositions) Tags() []action.Tag  { return []action.Tag{} }
func (act *actionWaitPluginCompositions) Queue() action.Queue { return action.QueueDefault }
func (act *actionWaitPluginCompositions) MaxRetryCount() uint { return 0 }
func (act *actionWaitPluginCompositions) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

func (act *actionWaitPluginCompositions) Timeout() time.Duration {
	// Leave room for dispatch within the policy operation's 30-minute deadline.
	return 28 * time.Minute // nolint: mnd
}

func (act *actionWaitPluginCompositions) Do(ctx *action.InstanceContext) error {
	var param struct {
		deployPolicyUtils.DeployPolicyActionStandardParam
		WorkflowIDs    []string `json:"composition_workflow_ids"`
		DispatchFailed bool     `json:"composition_dispatch_failed"`
	}
	if err := conv.MapToStruct(ctx.Data.Content, &param); err != nil {
		return fmt.Errorf("failed to decode composition results: %w", err)
	}
	if len(param.WorkflowIDs) == 0 {
		return nil
	}
	std := deployPolicyUtils.NewDeployPolicyActionStandarder()
	if err := std.Initialize(ctx, param.DeployPolicyActionStandardParam); err != nil {
		return err
	}
	var result error
	if param.DispatchFailed {
		result = errors.New("deploy policy dispatch failed")
	}
	// Wait for every independent batch even when another one has failed.
	pending := make(map[string]struct{}, len(param.WorkflowIDs))
	for _, id := range param.WorkflowIDs {
		pending[id] = struct{}{}
	}
	polling := retrier.NewPolling(retrier.PollingOpts{Timeout: act.Timeout(), Interval: 10 * time.Second}) // nolint: mnd
	err := polling.Do(std.Context(), func(_ int) error {
		cond := &types.PluginWorkflowCondition{ExactInclude: &types.PluginWorkflowExactFields{WorkflowID: conv.MapKeyToSlice(pending)}}
		workflows, _, err := act.workflows.ListPluginWorkflow(std.Context(), types.UnlimitedPage(), cond)
		if err != nil {
			return fmt.Errorf("failed to list composition workflows: %w", err)
		}
		for _, child := range workflows {
			if !child.Status.IsFinished() {
				continue
			}
			delete(pending, child.WorkflowID)
			if child.Status != types.PluginWorkflowStatusSuccess {
				result = errors.Join(result, fmt.Errorf("composition workflow %s ended with status %s", child.WorkflowID, child.Status))
			}
		}
		if len(pending) > 0 {
			return errors.New("composition workflows still pending")
		}

		return nil
	})
	if err != nil {
		return errors.Join(result, fmt.Errorf("failed to wait for composition workflows %v: %w", conv.MapKeyToSlice(pending), err))
	}

	return result
}
