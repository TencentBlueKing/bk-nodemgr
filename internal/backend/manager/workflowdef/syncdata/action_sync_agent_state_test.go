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
	"testing"
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

func TestShouldSyncAgentStateHost(t *testing.T) {
	nodeRole := types.NodeRoleAgent
	nodeStatus := types.NodeStatusRunning
	nodeVersion := "2.0.1"
	nodeGeneration := types.Generation2
	agentState := &types.AgentState{
		NodeRole:       nodeRole,
		NodeStatus:     nodeStatus,
		Version:        nodeVersion,
		NodeGeneration: nodeGeneration,
	}

	tests := []struct {
		name                 string
		host                 *HostIDAgentID
		compareCurrentState  bool
		updateNodeStatusOnly bool
		expected             bool
	}{
		{
			name:                "legacy mode always syncs",
			host:                &HostIDAgentID{},
			compareCurrentState: false,
			expected:            true,
		},
		{
			name: "complete equal snapshot only touches sync time",
			host: &HostIDAgentID{
				CurrentNodeRole:       &nodeRole,
				CurrentNodeStatus:     &nodeStatus,
				CurrentNodeVersion:    &nodeVersion,
				CurrentNodeGeneration: &nodeGeneration,
			},
			compareCurrentState: true,
			expected:            false,
		},
		{
			name: "complete changed snapshot syncs state",
			host: &HostIDAgentID{
				CurrentNodeRole:       &nodeRole,
				CurrentNodeStatus:     &nodeStatus,
				CurrentNodeVersion:    ptr("2.0.0"),
				CurrentNodeGeneration: &nodeGeneration,
			},
			compareCurrentState: true,
			expected:            true,
		},
		{
			name: "incomplete snapshot preserves state sync",
			host: &HostIDAgentID{
				CurrentNodeRole:       &nodeRole,
				CurrentNodeStatus:     &nodeStatus,
				CurrentNodeGeneration: &nodeGeneration,
			},
			compareCurrentState: true,
			expected:            true,
		},
		{
			name: "update-status-only mode with matching status only touches sync time",
			host: &HostIDAgentID{
				CurrentNodeRole:       &nodeRole,
				CurrentNodeStatus:     &nodeStatus,
				CurrentNodeVersion:    &nodeVersion,
				CurrentNodeGeneration: &nodeGeneration,
			},
			compareCurrentState:  true,
			updateNodeStatusOnly: true,
			expected:             false,
		},
		{
			name: "update-status-only mode with different status syncs state",
			host: &HostIDAgentID{
				CurrentNodeRole:       &nodeRole,
				CurrentNodeStatus:     ptr(types.NodeStatusDamaged),
				CurrentNodeVersion:    &nodeVersion,
				CurrentNodeGeneration: &nodeGeneration,
			},
			compareCurrentState:  true,
			updateNodeStatusOnly: true,
			expected:             true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := shouldSyncAgentStateHost(tt.host, agentState, tt.compareCurrentState, tt.updateNodeStatusOnly)
			if actual != tt.expected {
				t.Fatalf("shouldSyncAgentStateHost() = %v, want %v", actual, tt.expected)
			}
		})
	}
}

func ptr[T any](value T) *T {
	return &value
}

func TestNewHostWithAgentState(t *testing.T) {
	nodeRole := types.NodeRoleAgent
	nodeStatus := types.NodeStatusRunning
	nodeVersion := "2.0.1"
	nodeGeneration := types.Generation2
	lastSyncAt := time.Date(2026, 8, 19, 12, 0, 0, 0, time.Local)
	agentState := &types.AgentState{
		NodeRole:       nodeRole,
		NodeStatus:     nodeStatus,
		Version:        nodeVersion,
		NodeGeneration: nodeGeneration,
	}

	host := newHostWithAgentState(100, agentState, lastSyncAt)
	if host.HostID != 100 {
		t.Fatalf("HostID = %d, want 100", host.HostID)
	}
	if host.Dynamic.NodeRole != nodeRole {
		t.Fatalf("NodeRole = %s, want %s", host.Dynamic.NodeRole, nodeRole)
	}
	if host.Dynamic.NodeStatus != nodeStatus {
		t.Fatalf("NodeStatus = %s, want %s", host.Dynamic.NodeStatus, nodeStatus)
	}
	if host.Dynamic.NodeVersion != nodeVersion {
		t.Fatalf("NodeVersion = %s, want %s", host.Dynamic.NodeVersion, nodeVersion)
	}
	if host.Dynamic.NodeGeneration != nodeGeneration {
		t.Fatalf("NodeGeneration = %d, want %d", host.Dynamic.NodeGeneration, nodeGeneration)
	}
	if !host.Dynamic.LastSyncAt.Equal(lastSyncAt) {
		t.Fatalf("LastSyncAt = %s, want %s", host.Dynamic.LastSyncAt, lastSyncAt)
	}
}

func TestHostIDAgentIDWorkflowPayloadCompatibility(t *testing.T) {
	legacyHost := &HostIDAgentID{
		HostID:  100,
		AgentID: "agent-100",
	}
	legacyPayload, err := conv.StructToMap(legacyHost)
	if err != nil {
		t.Fatalf("failed to convert legacy host to map: %v", err)
	}
	if _, ok := legacyPayload["current_node_role"]; ok {
		t.Fatalf("legacy payload should omit current_node_role")
	}
	if _, ok := legacyPayload["current_node_status"]; ok {
		t.Fatalf("legacy payload should omit current_node_status")
	}
	if _, ok := legacyPayload["current_node_version"]; ok {
		t.Fatalf("legacy payload should omit current_node_version")
	}
	if _, ok := legacyPayload["current_node_generation"]; ok {
		t.Fatalf("legacy payload should omit current_node_generation")
	}

	nodeRole := types.NodeRoleAgent
	nodeStatus := types.NodeStatusRunning
	nodeVersion := "2.0.1"
	nodeGeneration := types.Generation2
	currentHost := &HostIDAgentID{
		HostID:                100,
		AgentID:               "agent-100",
		CurrentNodeRole:       &nodeRole,
		CurrentNodeStatus:     &nodeStatus,
		CurrentNodeVersion:    &nodeVersion,
		CurrentNodeGeneration: &nodeGeneration,
	}
	currentPayload, err := conv.StructToMap(currentHost)
	if err != nil {
		t.Fatalf("failed to convert current host to map: %v", err)
	}

	var decoded HostIDAgentID
	if err = conv.MapToStruct(currentPayload, &decoded); err != nil {
		t.Fatalf("failed to convert current host payload to struct: %v", err)
	}
	if decoded.CurrentNodeRole == nil || *decoded.CurrentNodeRole != nodeRole {
		t.Fatalf("decoded current node role = %v, want %s", decoded.CurrentNodeRole, nodeRole)
	}
	if decoded.CurrentNodeStatus == nil || *decoded.CurrentNodeStatus != nodeStatus {
		t.Fatalf("decoded current node status = %v, want %s", decoded.CurrentNodeStatus, nodeStatus)
	}
	if decoded.CurrentNodeVersion == nil || *decoded.CurrentNodeVersion != nodeVersion {
		t.Fatalf("decoded current node version = %v, want %s", decoded.CurrentNodeVersion, nodeVersion)
	}
	if decoded.CurrentNodeGeneration == nil || *decoded.CurrentNodeGeneration != nodeGeneration {
		t.Fatalf("decoded current node generation = %v, want %d", decoded.CurrentNodeGeneration, nodeGeneration)
	}
}

// fakeGSEHandlerForAgentState is a minimal gse.IHandler fake that only
// overrides ListAgentState; all other methods panic via the nil-embedded
// interface if ever called.
type fakeGSEHandlerForAgentState struct {
	gse.IHandler

	listAgentStateFn func(nCtx contextx.IContext, agentIDList ...string) ([]*types.AgentState, error)
}

func (f *fakeGSEHandlerForAgentState) ListAgentState(nCtx contextx.IContext, agentIDList ...string) (
	[]*types.AgentState, error) {

	return f.listAgentStateFn(nCtx, agentIDList...)
}

// updateHostDynamicFieldsCall records a single UpdateHostDynamicFields invocation.
type updateHostDynamicFieldsCall struct {
	fields types.HostDynamicFields
	hosts  []*types.Host
}

// fakeStorageHostForAgentState is a minimal topoStg.IStorageHost fake that only
// overrides UpdateHostDynamicFields; all other methods panic via the
// nil-embedded interface if ever called.
type fakeStorageHostForAgentState struct {
	topoStg.IStorageHost

	calls []updateHostDynamicFieldsCall
}

func (f *fakeStorageHostForAgentState) UpdateHostDynamicFields(
	_ contextx.IContext, fields types.HostDynamicFields, hosts ...*types.Host) error {

	f.calls = append(f.calls, updateHostDynamicFieldsCall{
		fields: fields,
		hosts:  append([]*types.Host{}, hosts...),
	})

	return nil
}

// TestActionSyncAgentStateDoMarksMissingAgentStateAsDamaged covers the regression
// scenario: 2 hosts are given to Do(), but GSE's ListAgentState only returns a
// result for 1 of them. The host missing from GSE's response must be persisted
// as NodeStatusDamaged with a refreshed LastSyncAt, guarding against the early
// return accidentally skipping the missing-agent-state write path.
func TestActionSyncAgentStateDoMarksMissingAgentStateAsDamaged(t *testing.T) {
	agentState := &types.AgentState{
		AgentID:        "agent-1",
		NodeRole:       types.NodeRoleAgent,
		NodeStatus:     types.NodeStatusRunning,
		Version:        "2.0.1",
		NodeGeneration: types.Generation2,
	}

	gseHandler := &fakeGSEHandlerForAgentState{
		listAgentStateFn: func(_ contextx.IContext, agentIDList ...string) ([]*types.AgentState, error) {
			states := make([]*types.AgentState, 0, len(agentIDList))
			for _, agentID := range agentIDList {
				if agentID == agentState.AgentID {
					states = append(states, agentState)
				}
			}

			return states, nil
		},
	}
	topo := &fakeStorageHostForAgentState{}

	act := &actionSyncAgentState{
		gseHandler: gseHandler,
		topoStg:    topo,
	}

	param := &ActionParamSyncAgentState{
		SyncDataActionStandardParam: syncDataUtils.SyncDataActionStandardParam{
			TenantID: "tenant-1",
			Operator: "tester",
		},
		Hosts: []*HostIDAgentID{
			{HostID: 1, AgentID: "agent-1"},
			{HostID: 2, AgentID: "agent-2"},
		},
	}
	content, err := conv.StructToMap(param)
	if err != nil {
		t.Fatalf("failed to convert param to map: %v", err)
	}

	beforeDo := time.Now()
	err = act.Do(&action.InstanceContext{
		Ctx:  contextx.Background(),
		Data: &action.InstanceData{Content: content},
	})
	if err != nil {
		t.Fatalf("Do() returned error: %v", err)
	}

	missingFields := types.HostDynamicFields{NodeStatus: true, LastSyncAt: true}
	var missingHost *types.Host
	for _, call := range topo.calls {
		if call.fields != missingFields {
			continue
		}
		for _, host := range call.hosts {
			if host.HostID == 2 {
				missingHost = host
			}
		}
	}

	if missingHost == nil {
		t.Fatalf("expected UpdateHostDynamicFields to be called with host(2) under fields(%+v), calls(%+v)",
			missingFields, topo.calls)
	}
	if missingHost.Dynamic.NodeStatus != types.NodeStatusDamaged {
		t.Fatalf("missing-agent-state host NodeStatus = %s, want %s", missingHost.Dynamic.NodeStatus, types.NodeStatusDamaged)
	}
	if missingHost.Dynamic.LastSyncAt.Before(beforeDo) {
		t.Fatalf("missing-agent-state host LastSyncAt = %s, want refreshed after %s", missingHost.Dynamic.LastSyncAt, beforeDo)
	}
}
