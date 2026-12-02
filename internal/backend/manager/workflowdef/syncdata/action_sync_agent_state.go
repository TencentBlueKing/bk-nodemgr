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
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/batchexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameSyncAgentState defines the action name.
	ActionNameSyncAgentState = "sync_agent_state"
)

// NewActionSyncAgentState creates a new syncAgentState.
func NewActionSyncAgentState(capability *Capability) action.Definition {
	return &actionSyncAgentState{
		gseHandler: capability.GSEHandler,
		topoStg:    capability.StorageTopo,
	}
}

// ActionParamSyncAgentState the action's param.
type ActionParamSyncAgentState struct {
	syncDataUtils.SyncDataActionStandardParam

	Hosts               []*HostIDAgentID `json:"hosts"`
	CompareCurrentState bool             `json:"compare_current_state,omitempty"`
}

type actionSyncAgentState struct {
	gseHandler gse.IHandler
	topoStg    topoStg.IStorageHost
}

// Name returns the name of the action.
func (act *actionSyncAgentState) Name() string {
	return ActionNameSyncAgentState
}

// Version returns the version of the action.
func (act *actionSyncAgentState) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionSyncAgentState) Description() string {
	return "sync agent state from gse"
}

// Timeout returns the timeout of this action.
func (act *actionSyncAgentState) Timeout() time.Duration {
	return 10 * time.Minute // nolint: mnd
}

// MaxRetryCount returns the max retry count of this action.
func (act *actionSyncAgentState) MaxRetryCount() uint {
	return 2 // nolint: mnd
}

// DelayFn returns the delay of this action.
func (act *actionSyncAgentState) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the tags of this action.
func (act *actionSyncAgentState) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionSyncAgentState) Queue() action.Queue {
	return action.QueueDefault
}

// Do the action.
// nolint: gocognit
func (act *actionSyncAgentState) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamSyncAgentState)
	err := conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	// initialize standard data.
	std := syncDataUtils.NewSyncDataActionStandarder()
	if err = std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return err
	}

	agentIDs := conv.SliceToSlice(param.Hosts, func(hostIDAgentID *HostIDAgentID) string {
		return hostIDAgentID.AgentID
	})
	agentIDs = conv.SliceUnique(agentIDs)

	result, err := batchexecutor.Collect(std.Context(), agentIDs,
		func(nCtx contextx.IContext, batchAgentIDs []string) ([]*types.AgentState, error) {
			batchResult, err := act.gseHandler.ListAgentState(nCtx, batchAgentIDs...)
			if err != nil {
				logger.G.Sys().Ctx(nCtx).WithErr(err).With("agent-ids", batchAgentIDs).Error("failed to list agent state")
				return nil, err
			}

			return batchResult, nil
		},
		batchexecutor.WithBatchSize(gse.ListAgentStatePageSize),
		batchexecutor.WithTimeout(act.Timeout()),
	)
	if err != nil {
		return err
	}

	agentStates, err := conv.SliceToMap(result.Items, func(state *types.AgentState) string { return state.AgentID })
	if err != nil {
		return err
	}

	upsertStatuses := make([]*types.Host, 0, len(param.Hosts))
	upsertHosts := make([]*types.Host, 0, len(param.Hosts))
	touchHostIDs := make([]int64, 0, len(param.Hosts))
	lastSyncAt := time.Now()
	for _, host := range param.Hosts {
		agentState, updateNodeStatusOnly := resolveAgentState(host.AgentID, agentStates)

		if !shouldSyncAgentStateHost(host, agentState, param.CompareCurrentState, updateNodeStatusOnly) {
			touchHostIDs = append(touchHostIDs, host.HostID)

			continue
		}

		newHost := newHostWithAgentState(host.HostID, agentState, lastSyncAt)

		if updateNodeStatusOnly {
			upsertStatuses = append(upsertStatuses, newHost)

			continue
		}

		upsertHosts = append(upsertHosts, newHost)
	}

	if len(upsertStatuses) == 0 && len(upsertHosts) == 0 && len(touchHostIDs) == 0 {
		logger.G.Sys().Ctx(std.Context()).Info("no hosts to upsert")

		return nil
	}

	if len(upsertStatuses) > 0 {
		err = batchHandleHosts(std.Context(), upsertStatuses, func(hosts ...*types.Host) error {
			return act.topoStg.UpdateHostDynamicFields(std.Context(), types.HostDynamicFields{
				NodeStatus: true,
				LastSyncAt: true,
			}, hosts...)
		})
		if err != nil {
			logger.G.Sys().Ctx(std.Context()).WithErr(err).Error("failed to update host dynamic")

			return err
		}
	}

	if len(upsertHosts) > 0 {
		err = batchHandleHosts(std.Context(), upsertHosts, func(hosts ...*types.Host) error {
			return act.topoStg.UpdateHostDynamicFields(std.Context(), types.HostDynamicFields{
				NodeRole:       true,
				NodeGeneration: true,
				NodeVersion:    true,
				NodeStatus:     true,
				LastSyncAt:     true,
			}, hosts...)
		})
		if err != nil {
			logger.G.Sys().Ctx(std.Context()).WithErr(err).Error("failed to update host dynamic")

			return err
		}
	}

	if len(touchHostIDs) > 0 {
		err = batchHandleHostIDs(std.Context(), touchHostIDs, func(hostIDs ...int64) error {
			return act.topoStg.TouchHostDynamicLastSyncAt(std.Context(), lastSyncAt, hostIDs...)
		})
		if err != nil {
			logger.G.Sys().Ctx(std.Context()).WithErr(err).Error("failed to update host last sync time")

			return err
		}
	}

	return nil
}

// resolveAgentState resolves the agent state for a host, and reports whether
// only the node status (not the full agent snapshot) should be synced.
//
//   - empty agent id: host has no agent bound, state is unknown.
//   - agent id present but missing from GSE's response: agent is damaged.
func resolveAgentState(agentID string, agentStates map[string]*types.AgentState) (*types.AgentState, bool) {
	if agentID == "" {
		return &types.AgentState{NodeStatus: types.NodeStatusUnknown}, true
	}

	if agentState, ok := agentStates[agentID]; ok {
		return agentState, false
	}

	return &types.AgentState{NodeStatus: types.NodeStatusDamaged}, true
}

func shouldSyncAgentStateHost(host *HostIDAgentID, agentState *types.AgentState, compareCurrentState, updateNodeStatusOnly bool) bool {
	if !compareCurrentState {
		return true
	}
	if host.CurrentNodeRole == nil || host.CurrentNodeStatus == nil || host.CurrentNodeVersion == nil ||
		host.CurrentNodeGeneration == nil {

		return true
	}

	if updateNodeStatusOnly {
		return *host.CurrentNodeStatus != agentState.NodeStatus
	}

	return *host.CurrentNodeRole != agentState.NodeRole ||
		*host.CurrentNodeStatus != agentState.NodeStatus ||
		*host.CurrentNodeVersion != agentState.Version ||
		*host.CurrentNodeGeneration != agentState.NodeGeneration
}

func newHostWithAgentState(hostID int64, agentState *types.AgentState, lastSyncAt time.Time) *types.Host {
	return &types.Host{
		HostID: hostID,
		Dynamic: &types.HostDynamic{
			NodeRole:       agentState.NodeRole,
			NodeGeneration: agentState.NodeGeneration,
			NodeVersion:    agentState.Version,
			NodeStatus:     agentState.NodeStatus,
			LastSyncAt:     lastSyncAt,
		},
	}
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionSyncAgentState) DisplayNameZh() string { return "同步 Agent 状态" }

// DisplayNameEn returns the English display name of the action.
func (act *actionSyncAgentState) DisplayNameEn() string { return "Sync Agent State" }
