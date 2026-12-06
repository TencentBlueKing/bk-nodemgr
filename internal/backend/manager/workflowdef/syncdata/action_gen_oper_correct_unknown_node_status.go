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

package syncdata

import (
	"fmt"
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/batchexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/globalsettings"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/trigger"
)

// ActionNameGenOperCorrectUnknownNodeStatus defines the action name.
const ActionNameGenOperCorrectUnknownNodeStatus = "gen_oper_correct_unknown_node_status"

// correctUnknownNodeStatusMaxPageSize defines the host batch size for node status correction operations.
const correctUnknownNodeStatusMaxPageSize = 1000

// NewActionGenOperCorrectUnknownNodeStatus creates the action that distributes node expiry checks.
func NewActionGenOperCorrectUnknownNodeStatus(capability *Capability) action.Definition {
	return &actionGenOperCorrectUnknownNodeStatus{
		topoStg:     capability.StorageTopo,
		workflowCtl: capability.WorkflowCtl,
	}
}

// ActionParamGenOperCorrectUnknownNodeStatus defines the generation parameters.
type ActionParamGenOperCorrectUnknownNodeStatus struct {
	syncDataUtils.SyncDataActionStandardParam
}

type actionGenOperCorrectUnknownNodeStatus struct {
	topoStg     topoStg.IStorageHost
	workflowCtl workflow.IController
}

// Name returns the action name.
func (act *actionGenOperCorrectUnknownNodeStatus) Name() string {
	return ActionNameGenOperCorrectUnknownNodeStatus
}

// Version returns the action version.
func (act *actionGenOperCorrectUnknownNodeStatus) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the action description.
func (act *actionGenOperCorrectUnknownNodeStatus) Description() string {
	return "create node expiry correction operations for all hosts"
}

// Timeout returns the action timeout.
func (act *actionGenOperCorrectUnknownNodeStatus) Timeout() time.Duration {
	return 10 * time.Minute // nolint: mnd
}

// MaxRetryCount disables retries to avoid creating duplicate child operations.
func (act *actionGenOperCorrectUnknownNodeStatus) MaxRetryCount() uint {
	return 0
}

// DelayFn returns the retry delay function.
func (act *actionGenOperCorrectUnknownNodeStatus) DelayFn(_ int) func() {
	return func() {}
}

// Tags returns the action tags.
func (act *actionGenOperCorrectUnknownNodeStatus) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionGenOperCorrectUnknownNodeStatus) Queue() action.Queue {
	return action.QueueDefault
}

// Do creates one correction operation per host batch, including hosts without an AgentID.
func (act *actionGenOperCorrectUnknownNodeStatus) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamGenOperCorrectUnknownNodeStatus)
	if err := conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return fmt.Errorf("failed to parse correct unknown node status parameters: %w", err)
	}
	std := syncDataUtils.NewSyncDataActionStandarder()
	if err := std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return fmt.Errorf("failed to initialize sync data action context: %w", err)
	}

	concurrencyValue := globalsettings.Get(std.Context(), globalsettings.OperCorrectUnknownNodeStatusMaxConcurrencyNum,
		globalsettings.OperCorrectUnknownNodeStatusMaxConcurrencyNumDefault)
	maxConcurrencyNum, err := conv.ToInt64(concurrencyValue)
	if err != nil {
		return fmt.Errorf("failed to parse %s: %w", globalsettings.OperCorrectUnknownNodeStatusMaxConcurrencyNum, err)
	}
	if maxConcurrencyNum <= 0 {
		return fmt.Errorf("%s must be positive, got %d",
			globalsettings.OperCorrectUnknownNodeStatusMaxConcurrencyNum, maxConcurrencyNum)
	}

	scanCtx, cancel := contextx.WithTimeout(std.Context(), act.Timeout())
	defer cancel()
	hosts, err := act.topoStg.ScanAllHostWithFields(scanCtx, &types.HostFieldSelection{HostID: true}, &types.HostCondition{})
	if err != nil {
		return fmt.Errorf("failed to scan hosts for correct unknown node status operations: %w", err)
	}
	if len(hosts) == 0 {
		return nil
	}

	metadata := trigger.NewMetadataOrdered(int(maxConcurrencyNum))
	metadata.CleanPolicy = trigger.MetadataCleanPolicy{MaxDays: syncDataCleanPolicyMaxDays(act.Timeout())}
	triggerCtl, err := act.workflowCtl.CreateTrigger(scanCtx, trigger.CategoryOrdered, metadata)
	if err != nil {
		return fmt.Errorf("failed to create trigger for handling correct unknown node status operations: %w", err)
	}
	err = batchexecutor.Execute(scanCtx, hosts, func(nCtx contextx.IContext, batchHosts []*types.Host) error {
		hostIDs := conv.SliceToSlice(batchHosts, func(host *types.Host) int64 { return host.HostID })
		operDef := NewOperCorrectUnknownNodeStatus(OperParamCorrectUnknownNodeStatus{
			TenantID: std.TenantID(), Operator: std.Operator(), HostIDs: hostIDs,
		})
		operParam := operDef.DefaultParameters()
		operParam.ParentOperationID = std.InstanceData().OperationID
		operParam.ParentOperInstID = std.InstanceData().OperationInstanceID
		if _, createErr := triggerCtl.CreateOperation(nCtx, operDef, operParam); createErr != nil {
			return fmt.Errorf("failed to create correct unknown node status operation for hosts %v: %w", hostIDs, createErr)
		}

		return nil
	}, batchexecutor.WithBatchSize(correctUnknownNodeStatusMaxPageSize), batchexecutor.WithTimeout(act.Timeout()))
	if err != nil {
		return fmt.Errorf("failed to generate correct unknown node status operations: %w", err)
	}
	if err := triggerCtl.ActivateTrigger(scanCtx); err != nil {
		return fmt.Errorf("failed to activate correct unknown node status trigger %s: %w", triggerCtl.GetTriggerID(), err)
	}

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionGenOperCorrectUnknownNodeStatus) DisplayNameZh() string {
	return "生成修正过期节点状态任务"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionGenOperCorrectUnknownNodeStatus) DisplayNameEn() string {
	return "Generate Correct Expired Node Status Operation"
}
