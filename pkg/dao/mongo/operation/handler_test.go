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

// Package operation ...
package operation

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// testClient ...
func testClient(t *testing.T) IHandler {
	err := godotenv.Load(".env")
	if err != nil {
		t.Fatal(err)
	}

	nCtx := context.Background()
	mongoClient, err := mongo.Connect(
		nCtx,
		&options.ClientOptions{
			Hosts: []string{
				os.Getenv("MONGO_ADDRESS"),
			},
			Auth: &options.Credential{
				Username:      os.Getenv("MONGO_USER"),
				Password:      os.Getenv("MONGO_PASSWORD"),
				AuthSource:    os.Getenv("MONGO_AUTH_SOURCE"),
				AuthMechanism: os.Getenv("MONGO_AUTH_MECHANISM"),
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return New(mongoClient.Database(os.Getenv("MONGO_DATABASE")))
}

func TestUpdateLatestInstBriefDataMatchesCurrentInstance(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("instance update is conditional", func(mt *mtest.T) {
		h := &handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 0}, bson.E{Key: "nModified", Value: 0}))
		if err := h.UpdateLatestInstBriefData(contextx.Background(), "operation", &operation.InstanceBriefData{
			Metadata:  &operation.InstanceMetadata{OperationInstanceID: "previous"},
			Lifecycle: &operation.Lifecycle{State: operation.StateFailed},
		}); err != nil {
			mt.Fatal(err)
		}

		command := mt.GetStartedEvent().Command
		updates, err := command.Lookup("updates").Array().Values()
		if err != nil {
			mt.Fatal(err)
		}
		query := updates[0].Document().Lookup("q").Document()
		if query.Lookup(FieldKeyOperationID).StringValue() != "operation" ||
			query.Lookup(FieldKeyLatestInstBriefData+".oper_inst_id").StringValue() != "previous" {

			mt.Fatalf("missing current instance constraint: %s", query)
		}
	})
}

func TestListWithLatestInstBriefDataByTriggerID(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	nCtx := contextx.Background()
	running := bson.D{{Key: "data", Value: Operation{
		TriggerID: "trigger", OperationID: "first",
		LatestInstBriefData: &InstBriefData{OperInstID: "instance", LifeCycle: &LifeCycle{State: string(operation.StateRunning)}},
	}}}
	pending := bson.D{{Key: "data", Value: Operation{
		TriggerID: "trigger", OperationID: "second",
		LatestInstBriefData: &InstBriefData{OperInstID: "pending"},
	}}}

	mt.Run("empty input skips find", func(mt *mtest.T) {
		h := &handler{dao: newDao(mt.DB)}
		ops, err := h.ListWithLatestInstBriefDataByTriggerID(nCtx)
		require.NoError(mt, err)
		require.Nil(mt, ops)
		require.Empty(mt, mt.GetAllStartedEvents())
	})

	mt.Run("all summaries across batches without counting", func(mt *mtest.T) {
		h := &handler{dao: newDao(mt.DB)}
		ns := mt.DB.Name() + "." + TableName
		mt.AddMockResponses(mtest.CreateCursorResponse(1, ns, mtest.FirstBatch, running),
			mtest.CreateCursorResponse(0, ns, mtest.NextBatch, pending))

		ops, err := h.ListWithLatestInstBriefDataByTriggerID(nCtx, "trigger", "other")
		require.NoError(mt, err)
		require.Len(mt, ops, 2)
		require.Equal(mt, "trigger", ops[0].TriggerID)
		require.Equal(mt, "first", ops[0].OperationID)
		require.Equal(mt, "instance", ops[0].LatestInstBriefData.Metadata.OperationInstanceID)
		require.Equal(mt, operation.StateRunning, ops[0].LatestInstBriefData.Lifecycle.State)
		require.Equal(mt, "trigger", ops[1].TriggerID)
		require.Equal(mt, "second", ops[1].OperationID)
		require.Equal(mt, "pending", ops[1].LatestInstBriefData.Metadata.OperationInstanceID)
		require.Nil(mt, ops[1].LatestInstBriefData.Lifecycle)

		events := mt.GetAllStartedEvents()
		require.Len(mt, events, 2)
		require.Equal(mt, "find", events[0].CommandName)
		require.Equal(mt, "getMore", events[1].CommandName)
		var filter, projection bson.M
		require.NoError(mt, events[0].Command.Lookup("filter").Unmarshal(&filter))
		require.Equal(mt, bson.M{"basic.is_deleted": false, FieldKeyTriggerID: bson.M{"$in": bson.A{"trigger", "other"}}}, filter)
		require.NoError(mt, events[0].Command.Lookup("projection").Unmarshal(&projection))
		require.Equal(mt, bson.M{
			"_id": int32(0), FieldKeyTriggerID: int32(1), FieldKeyOperationID: int32(1), FieldKeyLatestInstBriefData: int32(1),
		}, projection)
	})

	mt.Run("complete empty cursor", func(mt *mtest.T) {
		h := &handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+"."+TableName, mtest.FirstBatch))
		ops, err := h.ListWithLatestInstBriefDataByTriggerID(nCtx, "trigger")
		require.NoError(mt, err)
		require.NotNil(mt, ops)
		require.Empty(mt, ops)
	})

	mt.Run("getMore failure discards first batch", func(mt *mtest.T) {
		h := &handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(mtest.CreateCursorResponse(1, mt.DB.Name()+"."+TableName, mtest.FirstBatch, running),
			mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 43, Message: "cursor lost"}))
		ops, err := h.ListWithLatestInstBriefDataByTriggerID(nCtx, "trigger")
		require.ErrorContains(mt, err, "cursor lost")
		require.Nil(mt, ops)
	})

	for _, tc := range []struct {
		name    string
		doc     bson.D
		wantErr string
	}{
		{"decode failure", bson.D{{Key: "data", Value: "invalid"}}, "failed to decode listed document"},
		{"missing data", bson.D{}, "operation instance summary document data is missing"},
	} {
		mt.Run(tc.name, func(mt *mtest.T) {
			h := &handler{dao: newDao(mt.DB)}
			mt.AddMockResponses(mtest.CreateCursorResponse(0, mt.DB.Name()+"."+TableName, mtest.FirstBatch, running, tc.doc))
			ops, err := h.ListWithLatestInstBriefDataByTriggerID(nCtx, "trigger")
			require.ErrorContains(mt, err, tc.wantErr)
			require.Nil(mt, ops)
		})
	}
}

// Test_handler_List tests the List method of the handler
func Test_handler_List(t *testing.T) {
	// prepare test data
	h := testClient(t)
	baseOp1 := &operation.Operation{
		TriggerID:   "trigger_base",
		OperationID: "operation_base1",
		InstanceIDs: []string{},
		Definition: &operation.DefinitionSnapshot{
			SnapshotName:               "order_processing1",
			SnapshotActionDefNames:     []string{"validate1", "charge1"},
			SnapshotDefaultParameters:  operation.Param{Timeout: 10 * time.Second},
			SnapshotExtraExecutionName: "extra_execution1",
		},
		Param: operation.Param{
			ParentOperationID: "parent_operation1",
			Timeout:           1 * time.Second,
			InitContent:       map[string]any{"key": "value1"},
		},
	}

	baseOp2 := &operation.Operation{
		TriggerID:   "trigger_base",
		OperationID: "operation_base2",
		InstanceIDs: []string{"instance_3", "instance_4"},
		Definition: &operation.DefinitionSnapshot{
			SnapshotName:               "order_processing2",
			SnapshotActionDefNames:     []string{"validate2", "charge2"},
			SnapshotDefaultParameters:  operation.Param{Timeout: 20 * time.Second},
			SnapshotExtraExecutionName: "extra_execution2",
		},
		Param: operation.Param{
			ParentOperationID: "parent_operation2",
			Timeout:           2 * time.Second,
			InitContent:       map[string]any{"key": "value2"},
		},
	}

	if err := h.Upsert(contextx.Background(), baseOp1); err != nil {
		t.Fatalf("prepare data failed: %v", err)
	}

	if err := h.Upsert(contextx.Background(), baseOp2); err != nil {
		t.Fatalf("prepare data failed: %v", err)
	}
	tests := []struct {
		nCtx      contextx.IContext
		name      string
		page      types.Page
		opts      []OptFn
		wantCount int
		wantErr   bool
	}{
		{
			name:      "normal list",
			page:      types.Page{Offset: 0, Limit: 10},
			opts:      nil,
			wantCount: 2,
			wantErr:   false,
			nCtx:      contextx.Background(),
		},
		{
			name:      "filter by non-existent trigger",
			page:      types.Page{Offset: 0, Limit: 10},
			opts:      []OptFn{WithTriggerID("invalid_trigger")},
			wantCount: 0,
			wantErr:   false,
			nCtx:      contextx.Background(),
		},
		{
			name:      "invalid page params",
			page:      types.Page{Offset: -1, Limit: 0},
			wantCount: 0,
			wantErr:   true,
			nCtx:      contextx.Background(),
		},
		{
			name:      "nil nCtx",
			page:      types.Page{Offset: -1, Limit: 0},
			wantCount: 0,
			wantErr:   true,
			nCtx:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ops, total, err := h.List(tt.nCtx, tt.page, tt.opts...)

			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if int64(tt.wantCount) != total {
					t.Errorf("List() total = %v, want %v", total, tt.wantCount)
				}

				if len(ops) != tt.wantCount {
					t.Errorf("List() result count = %v, want %v", len(ops), tt.wantCount)
				}
			}
		})
	}
}

// InvalidFilterFn provides an invalid filter function for testing purposes.
func InvalidFilterFn() OptFn {
	return func(filter bson.D) bson.D {
		return append(filter, bson.E{
			Key: "$and",
			Value: []bson.D{
				{{Key: FieldKeyTriggerID, Value: "non_existent_value_1"}},
				{{Key: FieldKeyTriggerID, Value: "non_existent_value_2"}},
			},
		})
	}
}
