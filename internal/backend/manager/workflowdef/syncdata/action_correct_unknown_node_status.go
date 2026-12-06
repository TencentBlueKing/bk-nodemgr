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
	"errors"
	"fmt"
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameCorrectUnknownNodeStatus defines the action name.
const ActionNameCorrectUnknownNodeStatus = "correct_unknown_node_status"

// Node observations older than two days no longer establish the current status.
const nodeStatusSyncTimeout = 48 * time.Hour

// NewActionCorrectUnknownNodeStatus creates an action that marks stale node observations unknown.
func NewActionCorrectUnknownNodeStatus(capability *Capability) action.Definition {
	return &actionCorrectUnknownNodeStatus{
		hostStg: capability.StorageTopo,
	}
}

// ActionParamCorrectUnknownNodeStatus defines the node expiry check scope.
type ActionParamCorrectUnknownNodeStatus struct {
	syncDataUtils.SyncDataActionStandardParam

	HostIDs []int64 `json:"host_ids"`
}

type actionCorrectUnknownNodeStatus struct {
	hostStg topoStg.IStorageHost
}

// Name returns the action name.
func (act *actionCorrectUnknownNodeStatus) Name() string {
	return ActionNameCorrectUnknownNodeStatus
}

// Version returns the action version.
func (act *actionCorrectUnknownNodeStatus) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the action description.
func (act *actionCorrectUnknownNodeStatus) Description() string {
	return "mark expired node status unknown for a host batch"
}

// Timeout returns the action timeout.
func (act *actionCorrectUnknownNodeStatus) Timeout() time.Duration {
	return 10 * time.Minute // nolint: mnd
}

// MaxRetryCount returns the retry count.
func (act *actionCorrectUnknownNodeStatus) MaxRetryCount() uint {
	return 2 // nolint: mnd
}

// DelayFn returns the retry delay function.
func (act *actionCorrectUnknownNodeStatus) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the action tags.
func (act *actionCorrectUnknownNodeStatus) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionCorrectUnknownNodeStatus) Queue() action.Queue {
	return action.QueueDefault
}

// Do marks expired nodes unknown and records the correction time as their last sync time.
func (act *actionCorrectUnknownNodeStatus) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamCorrectUnknownNodeStatus)
	if err := conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return fmt.Errorf("failed to parse node status correction parameters: %w", err)
	}
	if len(param.HostIDs) == 0 {
		return errors.New("host IDs are required for node status correction")
	}
	std := syncDataUtils.NewSyncDataActionStandarder()
	if err := std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return fmt.Errorf("failed to initialize sync data action context: %w", err)
	}

	deadline := time.Now().Add(-nodeStatusSyncTimeout)
	if err := act.hostStg.MarkExpiredNodesUnknown(std.Context(), param.HostIDs, deadline); err != nil {
		return fmt.Errorf("failed to mark expired nodes unknown: %w", err)
	}

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionCorrectUnknownNodeStatus) DisplayNameZh() string {
	return "修正过期节点状态"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionCorrectUnknownNodeStatus) DisplayNameEn() string {
	return "Correct Expired Node Status"
}
