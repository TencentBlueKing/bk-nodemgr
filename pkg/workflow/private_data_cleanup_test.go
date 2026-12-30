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
	"context"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/common"
)

type privateDataActionStorage struct {
	IStorageActionInstance
	stored map[string]any
}

func (s *privateDataActionStorage) UpsertActionInstancePrivateData(
	_ contextx.IContext, _, _ string, privateData map[string]any) error {

	if s.stored == nil {
		s.stored = make(map[string]any)
	}
	for key, value := range privateData {
		if value == nil {
			delete(s.stored, key)
			continue
		}
		s.stored[key] = value
	}

	return nil
}

func (s *privateDataActionStorage) GetActionInstanceData(
	_ contextx.IContext, _, _ string) (*action.InstanceData, error) {

	return &action.InstanceData{PrivateData: s.stored}, nil
}

func (s *privateDataActionStorage) GetActionInstanceLifecycle(
	_ contextx.IContext, _, _ string) (*action.Lifecycle, error) {

	return &action.Lifecycle{}, nil
}

func (s *privateDataActionStorage) UpdateActionInstanceLifecycle(
	_ contextx.IContext, _, _ string, _ *action.Lifecycle) error {

	return nil
}

func (s *privateDataActionStorage) UpdateActionInstanceContent(
	_ contextx.IContext, _, _ string, _ map[string]any) error {

	return nil
}

func (s *privateDataActionStorage) UpdateOperInstActionStatus(
	_ contextx.IContext, _, _ string, _ action.State) error {

	return nil
}

func (s *privateDataActionStorage) PushActionInstanceMessage(
	_ contextx.IContext, _, _ string, _ ...common.Message) error {

	return nil
}

func (s *privateDataActionStorage) GetActionInstancePrivateData(
	_ contextx.IContext, _, _ string) (map[string]any, error) {

	return s.stored, nil
}

// Clearing the in-memory PrivateData must also clear the persisted pending batch.
func TestUpdateOperationInstancePrivateDataClearsPersistedKey(t *testing.T) {
	stg := &privateDataActionStorage{}
	mgr := &manager{stgActionInstance: stg}
	ctx := contextx.New(context.Background(), contextx.WithTenantID("tenant-1"), contextx.WithBKUsername("operator"))

	if err := mgr.updateOperationInstancePrivateData(ctx, "oper-1", "correct_archived_biz_host",
		nil, map[string]any{"pending_process_batch": map[string]any{"source_biz_id": 10}}); err != nil {
		t.Fatalf("save private data: %v", err)
	}
	// Simulate a callback arriving after this action loaded its pending batch.
	stg.stored["callback"] = "keep"
	if err := mgr.updateOperationInstancePrivateData(ctx, "oper-1", "correct_archived_biz_host",
		[]string{"pending_process_batch"}, map[string]any{}); err != nil {
		t.Fatalf("clear private data: %v", err)
	}

	if stg.stored["callback"] != "keep" {
		t.Fatal("a concurrent callback was deleted with the pending batch")
	}
	if _, ok := stg.stored["pending_process_batch"]; ok {
		t.Fatalf("persisted pending_process_batch was not cleared: %v", stg.stored)
	}
}
