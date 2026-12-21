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

package packageworkflow

import (
	"context"
	"testing"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestScanWithLimitUsesCursorAndLimit(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("bounded scan", func(mt *mtest.T) {
		h := New(mt.DB)
		h.daoMap.Store("tenant", newDao(mt.DB, "tenant"))
		nCtx := contextx.New(context.Background(), contextx.WithTenantID("tenant"))
		ns := mt.DB.Name() + "." + TableName("tenant")
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch,
			bson.D{{Key: "data", Value: bson.D{{Key: "workflow_id", Value: "workflow-2"},
				{Key: "trigger_id", Value: "trigger"}, {Key: "status", Value: string(types.PackageWorkflowStatusRunning)}}}}))

		workflows, err := h.ScanWithLimit(nCtx, "workflow-1", 2, WithStatus(types.PackageWorkflowStatusRunning))
		require.NoError(mt, err)
		require.Len(mt, workflows, 1)
		require.Equal(mt, "workflow-2", workflows[0].WorkflowID)
		event := mt.GetStartedEvent()
		require.NotNil(mt, event)
		require.Equal(mt, int64(2), event.Command.Lookup("limit").Int64())
		require.Equal(mt, int32(1), event.Command.Lookup("sort").Document().Lookup(FieldKeyWorkflowID).Int32())
	})
}

func TestScanWithLimitRejectsInvalidInputs(t *testing.T) {
	h := &Handler{}
	for _, limit := range []int64{0, -1} {
		workflows, err := h.ScanWithLimit(contextx.New(context.Background(), contextx.WithTenantID("tenant")), "", limit)
		require.Error(t, err)
		require.Nil(t, workflows)
	}
	workflows, err := h.ScanWithLimit(nil, "", 1)
	require.Error(t, err)
	require.Nil(t, workflows)
}

func TestPackageWorkflowTimeBoundaryOptions(t *testing.T) {
	boundary := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	filter := WithOperateTimeAtOrBefore(boundary)(base.AliveFilter())
	require.Contains(t, filter, bson.E{Key: "$and", Value: bson.A{
		base.AliveFilter(),
		bson.D{{Key: "$or", Value: bson.A{
			bson.M{FieldKeyOperateTime: bson.M{"$lte": boundary}},
			bson.M{FieldKeyOperateTime: bson.M{"$exists": false}},
		}}},
	}})

	rangeFilter := WithOperateOrUpdateTimeRange(types.TimeRange{
		StartTime: boundary.Add(-time.Minute), EndTime: boundary,
	})(bson.D{})
	require.Len(t, rangeFilter, 1)
	require.Equal(t, "$and", rangeFilter[0].Key)
}
