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

// Package topo ...
package topo

import (
	"reflect"
	"testing"

	mongohost "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/host"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
)

func Test_convertHostConditionsToOptions_MatchesSetAndModuleInSameTopo(t *testing.T) {
	opts := convertHostConditionsToOptions(&types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{
			SetID:    []int64{1, 2},
			ModuleID: []int64{10, 20},
		},
	})

	filter := bson.D{}
	for _, opt := range opts {
		filter = opt(filter)
	}

	if len(filter) != 1 {
		t.Fatalf("filter length = %d, want 1: %#v", len(filter), filter)
	}

	orElem := filter[0]
	if orElem.Key != "$or" {
		t.Fatalf("filter key = %s, want $or: %#v", orElem.Key, filter)
	}

	conditions, ok := orElem.Value.(bson.A)
	if !ok {
		t.Fatalf("$or value type = %T, want bson.A", orElem.Value)
	}
	if len(conditions) != 4 {
		t.Fatalf("$or condition length = %d, want 4: %#v", len(conditions), conditions)
	}

	for _, condition := range conditions {
		conditionDoc, ok := condition.(bson.D)
		if !ok {
			t.Fatalf("$or condition type = %T, want bson.D", condition)
		}
		if len(conditionDoc) != 1 || conditionDoc[0].Key != mongohost.FieldKeyStaticTopo {
			t.Fatalf("condition = %#v, want single topo elemMatch", conditionDoc)
		}
		elemMatch, ok := conditionDoc[0].Value.(bson.M)["$elemMatch"].(bson.D)
		if !ok {
			t.Fatalf("topo condition value = %#v, want $elemMatch bson.D", conditionDoc[0].Value)
		}
		if len(elemMatch) != 2 {
			t.Fatalf("elemMatch length = %d, want set_id and module_id: %#v", len(elemMatch), elemMatch)
		}
	}
}

func Test_convertHostConditionsToOptions_DynamicAgentIDNotEmpty(t *testing.T) {
	opts := convertHostConditionsToOptions(&types.HostCondition{
		DynamicAgentIDNotEmpty: true,
	})

	filter := bson.D{}
	for _, opt := range opts {
		filter = opt(filter)
	}

	expected := bson.D{{Key: mongohost.FieldKeyDynamicAgentID, Value: bson.M{"$gt": ""}}}
	if !reflect.DeepEqual(filter, expected) {
		t.Fatalf("filter = %#v, want %#v", filter, expected)
	}
}
