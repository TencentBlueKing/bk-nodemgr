//go:build integration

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

package base

import (
	"context"
	"reflect"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

// TestOrm_ScanAll tests the ScanAll method
func TestOrm_ScanAll(t *testing.T) {
	orm, _ := testClient(t)
	nCtx := contextx.New(context.Background())

	_, err := orm.ScanAll(nil, bson.D{})
	require.Error(t, err, "ScanAll() expected error with nil context")

	const total = 505
	datas := make([]*TestData, 0, total+1)
	for i := range total {
		datas = append(datas, &TestData{
			ID:      uuid.NewString(),
			Name:    "scan-all-enabled",
			Value:   i,
			Enabled: true,
		})
	}
	datas = append(datas, &TestData{
		ID:      uuid.NewString(),
		Name:    "scan-all-disabled",
		Value:   total,
		Enabled: false,
	})

	if err := orm.CreateMany(nCtx, datas); err != nil {
		t.Fatalf("Failed to create scan all test data: %v", err)
	}

	filter := bson.D{{
		Key: "$and",
		Value: bson.A{
			bson.D{{Key: FieldKeyTestDataEnabled, Value: true}},
		},
	}}
	wantFilter := bson.D{{
		Key: "$and",
		Value: bson.A{
			bson.D{{Key: FieldKeyTestDataEnabled, Value: true}},
		},
	}}

	got, err := orm.ScanAll(nCtx, filter)
	if err != nil {
		t.Fatalf("ScanAll() error = %v", err)
	}
	if len(got) != total {
		t.Fatalf("ScanAll() got count = %v, want %v", len(got), total)
	}
	if !reflect.DeepEqual(filter, wantFilter) {
		t.Fatalf("ScanAll() mutated filter = %#v, want %#v", filter, wantFilter)
	}

	seen := make(map[string]struct{}, len(got))
	for _, data := range got {
		if !data.Enabled {
			t.Fatalf("ScanAll() returned disabled data: %#v", data)
		}
		if _, ok := seen[data.ID]; ok {
			t.Fatalf("ScanAll() returned duplicate ID: %s", data.ID)
		}
		seen[data.ID] = struct{}{}
	}

	projected, err := orm.ScanAll(nCtx, filter, FieldKeyTestDataName)
	if err != nil {
		t.Fatalf("ScanAll() with projection error = %v", err)
	}
	if len(projected) != total {
		t.Fatalf("ScanAll() with projection got count = %v, want %v", len(projected), total)
	}
	for _, data := range projected {
		if data.Name == "" {
			t.Fatal("ScanAll() with projection returned empty name")
		}
	}
}
