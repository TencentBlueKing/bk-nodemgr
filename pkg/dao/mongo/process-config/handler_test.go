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

package processconfig

import (
	"reflect"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestProcessConfigFileNameBSONRoundTrip(t *testing.T) {
	for _, fileName := range []string{"", "rendered.yaml"} {
		t.Run("file-name-"+fileName, func(t *testing.T) {
			want := &types.ProcessConfig{
				Name: "config-identity", FileName: fileName, ProcessName: "plugin", HostID: 1,
			}
			stored := convProcessConfigFromTypes(want)
			encoded, err := bson.Marshal(stored)
			if err != nil {
				t.Fatal(err)
			}
			var decoded ProcessConfig
			if err := bson.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			if got := convProcessConfigToTypes(&decoded); !reflect.DeepEqual(got, want) {
				t.Fatalf("roundtrip = %#v, want %#v", got, want)
			}
			key := stored.UniqueKey()
			stored.FileName = "another.yaml"
			if stored.UniqueKey() != key {
				t.Fatal("file name must not change config identity")
			}
		})
	}

	encoded, err := bson.Marshal(bson.M{"name": "legacy-identity"})
	if err != nil {
		t.Fatal(err)
	}
	var legacy ProcessConfig
	if err := bson.Unmarshal(encoded, &legacy); err != nil {
		t.Fatal(err)
	}
	if got := convProcessConfigToTypes(&legacy); got.FileName != "" || got.Name != "legacy-identity" {
		t.Fatalf("legacy config = %#v, want empty file name and unchanged identity", got)
	}
}

func Test_convProcessConfigCustomConfigContext(t *testing.T) {
	want := map[string]any{
		"env": "prod",
		"nested": map[string]any{
			"enabled": true,
		},
	}

	config := convProcessConfigFromTypes(&types.ProcessConfig{
		Name:                "test-process-config-name",
		TemplateName:        "test-template-name",
		ProcessName:         "test-process-name",
		HostID:              2,
		Set:                 "deploy_policy",
		CustomConfigContext: want,
	})
	if config.TemplateName != "test-template-name" {
		t.Fatalf("convProcessConfigFromTypes() TemplateName = %q, want %q", config.TemplateName, "test-template-name")
	}
	if config.Set != "deploy_policy" {
		t.Fatalf("convProcessConfigFromTypes() Set = %v, want %v", config.Set, "deploy_policy")
	}
	if !reflect.DeepEqual(config.CustomConfigContext, want) {
		t.Fatalf("convProcessConfigFromTypes() CustomConfigContext = %v, want %v", config.CustomConfigContext, want)
	}

	got := convProcessConfigToTypes(config)
	if got.TemplateName != "test-template-name" {
		t.Fatalf("convProcessConfigToTypes() TemplateName = %q, want %q", got.TemplateName, "test-template-name")
	}
	if got.Set != "deploy_policy" {
		t.Fatalf("convProcessConfigToTypes() Set = %v, want %v", got.Set, "deploy_policy")
	}
	if !reflect.DeepEqual(got.CustomConfigContext, want) {
		t.Fatalf("convProcessConfigToTypes() CustomConfigContext = %v, want %v", got.CustomConfigContext, want)
	}
}

func Test_convProcessConfigToTypesCustomConfigContextWithBSONContainers(t *testing.T) {
	config := &ProcessConfig{
		Name:        "test-process-config-name",
		ProcessName: "test-process-name",
		HostID:      2,
		CustomConfigContext: map[string]any{
			"paths": primitive.A{"/tmp/a", "/tmp/b"},
			"items": primitive.A{
				primitive.M{"enabled": true},
				primitive.A{int32(80), int64(443)},
			},
			"nested": map[string]any{
				"listen": []any{"127.0.0.1"},
			},
		},
	}

	got := convProcessConfigToTypes(config)

	want := map[string]any{
		"paths": []any{"/tmp/a", "/tmp/b"},
		"items": []any{
			map[string]any{"enabled": true},
			[]any{int32(80), int64(443)},
		},
		"nested": map[string]any{
			"listen": []any{"127.0.0.1"},
		},
	}
	if !reflect.DeepEqual(got.CustomConfigContext, want) {
		t.Fatalf("CustomConfigContext = %#v, want %#v", got.CustomConfigContext, want)
	}

	// the plugin config file list API passes this map to structpb.NewStruct.
	if _, err := structpb.NewStruct(got.CustomConfigContext); err != nil {
		t.Fatalf("structpb.NewStruct() error = %v", err)
	}
}

func TestProcessConfigIdentityIncludesType(t *testing.T) {
	main := &ProcessConfig{Name: "same.conf", ProcessName: "plugin", HostID: 1, IsMainConfig: true}
	sub := &ProcessConfig{Name: "same.conf", ProcessName: "plugin", HostID: 1, IsMainConfig: false}
	if main.UniqueKey() == sub.UniqueKey() {
		t.Fatal("main and sub configs must have different unique keys")
	}
	wantFields := []string{FieldKeyName, FieldKeyProcessName, FieldKeyHostID, FieldKeyIsMainConfig}
	if !reflect.DeepEqual(main.UniqueFields(), wantFields) {
		t.Fatalf("unique fields = %v, want %v", main.UniqueFields(), wantFields)
	}
	for idx, model := range buildUpsertManyParams(main, sub) {
		update, ok := model.(*mongo.UpdateOneModel)
		if !ok {
			t.Fatalf("unexpected write model %T", model)
		}
		filter, ok := update.Filter.(bson.D)
		if !ok {
			t.Fatalf("unexpected filter %T", update.Filter)
		}
		wantType := idx == 0
		if got := filter.Map()[FieldKeyIsMainConfig]; got != wantType {
			t.Fatalf("upsert type filter = %v, want %t", got, wantType)
		}
	}
}

func TestWithTemplateName(t *testing.T) {
	filter := WithTemplateName("template.conf")(base.AliveFilter())
	if len(filter) != 2 {
		t.Fatalf("WithTemplateName() filter len = %d, want %d", len(filter), 2)
	}
	if filter[1].Key != FieldKeyTemplateName {
		t.Fatalf("WithTemplateName() key = %q, want %q", filter[1].Key, FieldKeyTemplateName)
	}
}

func TestWithProcessConfigUniqueKeys(t *testing.T) {
	keys := []*types.ProcessConfigUniqueKey{
		{Name: "same.conf", ProcessName: "plugin", HostID: 1, IsMainConfig: true},
		nil,
		{Name: "same.conf", ProcessName: "plugin", HostID: 2, IsMainConfig: false},
	}
	filter := WithProcessConfigUniqueKeys(keys...)(base.AliveFilter())
	if len(filter) != 2 {
		t.Fatalf("WithProcessConfigUniqueKeys() filter len = %d, want %d", len(filter), 2)
	}

	conditions, ok := filter[1].Value.(bson.A)
	if !ok {
		t.Fatalf("WithProcessConfigUniqueKeys() conditions type = %T, want bson.A", filter[1].Value)
	}

	// the nil key is skipped, so each remaining key must be mapped to exactly
	// one four-field condition with its own host-id and main-sub marker.
	want := bson.A{
		bson.D{
			{Key: FieldKeyHostID, Value: int64(1)},
			{Key: FieldKeyProcessName, Value: "plugin"},
			{Key: FieldKeyName, Value: "same.conf"},
			{Key: FieldKeyIsMainConfig, Value: true},
		},
		bson.D{
			{Key: FieldKeyHostID, Value: int64(2)},
			{Key: FieldKeyProcessName, Value: "plugin"},
			{Key: FieldKeyName, Value: "same.conf"},
			{Key: FieldKeyIsMainConfig, Value: false},
		},
	}
	if !reflect.DeepEqual(conditions, want) {
		t.Fatalf("WithProcessConfigUniqueKeys() conditions = %v, want %v", conditions, want)
	}
}
