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

package workflow

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/common"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/trigger"
)

type controllerOwnershipStorage struct {
	IStorageOperation
	operations []*operation.Operation
	writes     atomic.Int32
}

func (s *controllerOwnershipStorage) ListOperationByOperationID(_ contextx.IContext, _ ...string) ([]*operation.Operation, int64, error) {
	return s.operations, int64(len(s.operations)), nil
}

func (s *controllerOwnershipStorage) UpsertOperation(_ contextx.IContext, _ *operation.Operation) error {
	s.writes.Add(1)

	return nil
}

func TestController_ListOperationOwnership(t *testing.T) {
	tests := []struct {
		name       string
		triggerIDs []string
		wantDenied bool
	}{
		{name: "same trigger", triggerIDs: []string{"trigger-a", "trigger-a"}},
		{name: "foreign trigger", triggerIDs: []string{"trigger-b"}, wantDenied: true},
		{name: "owned then foreign", triggerIDs: []string{"trigger-a", "trigger-b"}, wantDenied: true},
		{name: "foreign then owned", triggerIDs: []string{"trigger-b", "trigger-a"}, wantDenied: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operations := make([]*operation.Operation, len(tt.triggerIDs))
			ids := make([]string, len(tt.triggerIDs))
			for idx, triggerID := range tt.triggerIDs {
				ids[idx] = []string{"operation-a", "operation-b"}[idx]
				operations[idx] = &operation.Operation{OperationID: ids[idx], TriggerID: triggerID}
			}
			ctl := &controller{
				mgr:  &manager{stgOperation: &controllerOwnershipStorage{operations: operations}},
				trig: &trigger.Trigger{TriggerID: "trigger-a"},
			}

			got, err := ctl.ListOperation(contextx.Background(), ids...)
			if tt.wantDenied {
				if !errors.Is(err, common.ErrInvalidParameters()) {
					t.Fatalf("ListOperation() error = %v, want invalid parameters", err)
				}
				if got != nil {
					t.Fatal("rejected batch returned operation controllers")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(ids) {
				t.Fatalf("ListOperation() count = %d, want %d", len(got), len(ids))
			}
			for idx, operCtl := range got {
				if operCtl.GetOperationID() != ids[idx] {
					t.Fatalf("operation ID = %s, want %s", operCtl.GetOperationID(), ids[idx])
				}
			}
		})
	}
}

func TestController_UpdateOperationRetryFlagRejectsForeignOperations(t *testing.T) {
	tests := []struct {
		name       string
		triggerIDs []string
	}{
		{name: "foreign trigger", triggerIDs: []string{"trigger-b"}},
		{name: "owned then foreign", triggerIDs: []string{"trigger-a", "trigger-b"}},
		{name: "foreign then owned", triggerIDs: []string{"trigger-b", "trigger-a"}},
	}

	for _, mode := range []operation.RetryMode{operation.RetryModeAll, operation.RetryModePartial} {
		t.Run(string(mode), func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					previous := &operation.InstanceBriefData{
						Metadata:  &operation.InstanceMetadata{OperationInstanceID: "previous"},
						Lifecycle: &operation.Lifecycle{State: operation.StateFailed},
					}
					storage := &controllerOwnershipStorage{}
					ids := make([]string, len(tt.triggerIDs))
					for idx, triggerID := range tt.triggerIDs {
						ids[idx] = []string{"operation-a", "operation-b"}[idx]
						storage.operations = append(storage.operations, &operation.Operation{
							OperationID: ids[idx], TriggerID: triggerID,
							InstanceIDs: []string{"previous"}, LatestInstBriefData: previous,
						})
					}
					ctl := &controller{
						mgr: &manager{
							stgOperation: storage, stgOperationInstance: &retrySummaryInstanceStorage{previous: previous},
						},
						trig: &trigger.Trigger{TriggerID: "trigger-a"},
					}

					err := ctl.UpdateOperationRetryFlag(contextx.Background(), mode, ids...)
					if !errors.Is(err, common.ErrInvalidParameters()) {
						t.Fatalf("UpdateOperationRetryFlag() error = %v, want invalid parameters", err)
					}
					if storage.writes.Load() != 0 {
						t.Fatal("rejected batch persisted retry changes")
					}
					for _, oper := range storage.operations {
						if len(oper.RetryFlags) != 0 || oper.LatestInstBriefData != previous {
							t.Fatalf("rejected batch changed operation %s", oper.OperationID)
						}
					}
				})
			}
		})
	}
}

type retrySummaryStorage struct {
	IStorageOperation
	oper *operation.Operation
}

func (s *retrySummaryStorage) ListOperationByOperationID(_ contextx.IContext, _ ...string) ([]*operation.Operation, int64, error) {
	return []*operation.Operation{s.oper}, 1, nil
}

func (s *retrySummaryStorage) UpsertOperation(_ contextx.IContext, oper *operation.Operation) error {
	s.oper = oper

	return nil
}

type retrySummaryInstanceStorage struct {
	IStorageOperationInstance
	previous *operation.InstanceBriefData
}

func (s *retrySummaryInstanceStorage) GetOperationInstanceBriefData(_ contextx.IContext, _ string) (*operation.InstanceBriefData, error) {
	return s.previous, nil
}

func TestUpdateOperationRetryFlagResetsSummary(t *testing.T) {
	for _, mode := range []operation.RetryMode{operation.RetryModeAll, operation.RetryModePartial} {
		t.Run(string(mode), func(t *testing.T) {
			previous := &operation.InstanceBriefData{
				Metadata: &operation.InstanceMetadata{OperationInstanceID: "previous"},
				Lifecycle: &operation.Lifecycle{
					State: operation.StateFailed, CreatedAt: time.Now().Add(-time.Hour),
					StartedAt: time.Now().Add(-time.Minute), EndedAt: time.Now(),
				},
				LatestActionInstBriefData: &action.InstanceBriefData{Name: "failed-action"},
			}
			storage := &retrySummaryStorage{oper: &operation.Operation{
				OperationID: "operation", TriggerID: "trigger-a",
				InstanceIDs: []string{"previous"}, LatestInstBriefData: previous,
			}}
			ctl := &controller{mgr: &manager{
				stgOperation: storage, stgOperationInstance: &retrySummaryInstanceStorage{previous: previous},
			}, trig: &trigger.Trigger{TriggerID: "trigger-a"}}
			before := time.Now()
			if err := ctl.UpdateOperationRetryFlag(contextx.Background(), mode, "operation"); err != nil {
				t.Fatal(err)
			}

			summary := storage.oper.LatestInstBriefData
			if summary.Lifecycle.State != operation.StateInit || summary.Metadata.OperationInstanceID != "" {
				t.Fatalf("retry summary should be init without an instance: %+v", summary)
			}
			if summary.Lifecycle.CreatedAt.Before(before) || !summary.Lifecycle.StartedAt.IsZero() ||
				!summary.Lifecycle.EndedAt.IsZero() || !summary.Lifecycle.StoppedAt.IsZero() || summary.LatestActionInstBriefData != nil {

				t.Fatal("retry summary retained previous execution details")
			}
			if previous.Lifecycle.State != operation.StateFailed || previous.LatestActionInstBriefData.Name != "failed-action" {
				t.Fatal("previous instance was modified")
			}
			if len(storage.oper.RetryFlags) != 1 || storage.oper.GetLastRetryFlag().SourceInstanceID != "previous" {
				t.Fatal("retry source was not preserved")
			}
			if err := ctl.UpdateOperationRetryFlag(contextx.Background(), mode, "operation"); err != nil {
				t.Fatal(err)
			}
			if len(storage.oper.RetryFlags) != 1 || storage.oper.LatestInstBriefData != summary {
				t.Fatal("duplicate retry changed the pending retry")
			}
		})
	}
}

func TestFindPartialRetryStartIndex(t *testing.T) {
	actionNames := []string{"a1", "a2", "a3", "a4"}

	newAction := func(name string, index int, state action.State) *action.InstanceData {
		return &action.InstanceData{
			Name:      name,
			Index:     index,
			Lifecycle: &action.Lifecycle{State: state},
		}
	}

	newPrevInstance := func(state operation.State, actions map[string]*action.InstanceData) *operation.InstanceData {
		return &operation.InstanceData{
			InstanceBriefData: operation.InstanceBriefData{
				Metadata: &operation.InstanceMetadata{
					OperationInstanceID: "oper-inst:prev",
				},
				Lifecycle: &operation.Lifecycle{State: state},
			},
			ActionInstanceDataMap: actions,
		}
	}

	tests := []struct {
		name       string
		operState  operation.State
		actions    map[string]*action.InstanceData
		retryStart map[string]bool
		wantIndex  int
		wantErr    string
	}{
		{
			// operation-level failure (e.g. extra execution) before any action runs.
			name:      "operation failed with all actions pending falls back to 0",
			operState: operation.StateFailed,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StatePending),
				"a2": newAction("a2", 1, action.StatePending),
				"a3": newAction("a3", 2, action.StatePending),
				"a4": newAction("a4", 3, action.StatePending),
			},
			wantIndex: 0,
		},
		{
			// regression: action-level failure still resolves a normal retry start point.
			name:      "operation failed with failed action resolves start point",
			operState: operation.StateFailed,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StatePending),
				"a2": newAction("a2", 1, action.StateFailed),
				"a3": newAction("a3", 2, action.StatePending),
				"a4": newAction("a4", 3, action.StatePending),
			},
			retryStart: map[string]bool{"a2": true},
			wantIndex:  1,
		},
		{
			// operation-level failure after some actions already succeeded.
			name:      "operation failed with partial success falls back to 0",
			operState: operation.StateFailed,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StateSuccess),
				"a2": newAction("a2", 1, action.StateSuccess),
				"a3": newAction("a3", 2, action.StatePending),
				"a4": newAction("a4", 3, action.StatePending),
			},
			wantIndex: 0,
		},
		{
			// regression: genuinely successful instance still errors.
			name:      "operation succeeded with all actions succeeded errors",
			operState: operation.StateSuccess,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StateSuccess),
				"a2": newAction("a2", 1, action.StateSuccess),
				"a3": newAction("a3", 2, action.StateSuccess),
				"a4": newAction("a4", 3, action.StateSuccess),
			},
			wantErr: "all actions succeeded, nothing to retry",
		},
		{
			// regression: terminated action is a hard error and not retryable.
			name:      "operation failed with terminated action errors",
			operState: operation.StateFailed,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StatePending),
				"a2": newAction("a2", 1, action.StateTerminated),
				"a3": newAction("a3", 2, action.StatePending),
				"a4": newAction("a4", 3, action.StatePending),
			},
			wantErr: "is terminated, can not partial retry",
		},
		{
			// timeout operation without any action anchor falls back to 0.
			name:      "operation timeout with no failed action falls back to 0",
			operState: operation.StateTimeout,
			actions: map[string]*action.InstanceData{
				"a1": newAction("a1", 0, action.StatePending),
				"a2": newAction("a2", 1, action.StatePending),
				"a3": newAction("a3", 2, action.StatePending),
				"a4": newAction("a4", 3, action.StatePending),
			},
			wantIndex: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &controller{
				oper: &operation.Operation{
					InstanceIDs: []string{"oper-inst:prev"},
					Definition: &operation.DefinitionSnapshot{
						SnapshotName:           "test-operation",
						SnapshotActionDefNames: actionNames,
					},
					Param: operation.Param{
						RetryStartPoint: tt.retryStart,
					},
				},
			}

			gotIndex, err := ctl.findPartialRetryStartIndex(newPrevInstance(tt.operState, tt.actions))
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("findPartialRetryStartIndex() error = nil, want error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("findPartialRetryStartIndex() error = %q, want containing %q", err.Error(), tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("findPartialRetryStartIndex() error = %v, want nil", err)
			}
			if gotIndex != tt.wantIndex {
				t.Fatalf("findPartialRetryStartIndex() index = %d, want %d", gotIndex, tt.wantIndex)
			}
		})
	}
}
