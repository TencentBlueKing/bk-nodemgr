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

package operinstdata

import (
	"strings"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

// privateDataSetOf asserts the next command is a single update that requires the
// action to exist, then returns the keys it writes under the given prefix.
func privateDataSetOf(mt *mtest.T, prefix string) map[string]bool {
	evt := mt.GetStartedEvent()
	require.NotNil(mt, evt)
	require.Equal(mt, "update", evt.CommandName)

	updates, err := evt.Command.Lookup("updates").Array().Values()
	require.NoError(mt, err)
	require.Len(mt, updates, 1)

	update := updates[0].Document()
	filter := update.Lookup("q").Document()
	require.Equal(mt, "oper-1", filter.Lookup("data.oper_inst_id").StringValue())
	_, err = filter.Lookup("data.action_data.install").Document().LookupErr("$exists")
	require.NoError(mt, err, "the write must require the action to exist")

	set := update.Lookup("u").Document().Lookup("$set").Document()
	_, err = set.LookupErr("data.action_data.install")
	require.Error(mt, err, "the complete action must not be replaced")

	written := make(map[string]bool)
	elements, err := set.Elements()
	require.NoError(mt, err)
	for _, elem := range elements {
		if strings.HasPrefix(elem.Key(), prefix) {
			written[elem.Key()] = true
		}
	}

	return written
}

func TestHandlerPushActInstPrivateDataFieldScoped(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("each call writes only its own keys", func(mt *mtest.T) {
		h := &Handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(
			mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}, bson.E{Key: "nModified", Value: 1}),
			mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}, bson.E{Key: "nModified", Value: 1}),
		)

		require.NoError(mt, h.PushActInstPrivateData(
			contextx.Background(), "oper-1", "install", map[string]any{"first": "one"}))
		require.NoError(mt, h.PushActInstPrivateData(
			contextx.Background(), "oper-1", "install", map[string]any{"second": "two"}))

		prefix := FieldKeyActInstPrivateData("install") + "."
		require.Equal(mt, map[string]bool{prefix + "first": true}, privateDataSetOf(mt, prefix))
		require.Equal(mt, map[string]bool{prefix + "second": true}, privateDataSetOf(mt, prefix))
		require.Nil(mt, mt.GetStartedEvent(), "private data updates must not issue reads")
	})

	mt.Run("no matching action returns record-not-found", func(mt *mtest.T) {
		h := &Handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(
			mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 0}, bson.E{Key: "nModified", Value: 0}))

		err := h.PushActInstPrivateData(contextx.Background(), "oper-1", "install", map[string]any{"k": "v"})
		require.ErrorIs(mt, err, base.ErrRecordNoFound(), "a no-op write must not report success")
	})

	mt.Run("field-path keys are rejected before any write", func(mt *mtest.T) {
		h := &Handler{dao: newDao(mt.DB)}

		err := h.PushActInstPrivateData(contextx.Background(), "oper-1", "install", map[string]any{"a.b": "v"})
		require.Error(mt, err)
		require.Nil(mt, mt.GetStartedEvent(), "invalid keys must be rejected without touching mongo")
	})
}

func TestHandlerPushActInstPrivateDataUnsetNil(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("nil values unset private data keys", func(mt *mtest.T) {
		h := &Handler{dao: newDao(mt.DB)}
		mt.AddMockResponses(
			mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}, bson.E{Key: "nModified", Value: 1}))

		require.NoError(mt, h.PushActInstPrivateData(
			contextx.Background(), "oper-1", "install", map[string]any{"first": nil}))

		evt := mt.GetStartedEvent()
		require.NotNil(mt, evt)
		require.Equal(mt, "update", evt.CommandName)
		updates, err := evt.Command.Lookup("updates").Array().Values()
		require.NoError(mt, err)
		require.Len(mt, updates, 1)

		update := updates[0].Document().Lookup("u").Document()
		unset := update.Lookup("$unset").Document()
		_, err = unset.LookupErr(FieldKeyActInstPrivateData("install") + ".first")
		require.NoError(mt, err)

		set := update.Lookup("$set").Document()
		_, err = set.LookupErr(FieldKeyActInstPrivateData("install") + ".first")
		require.Error(mt, err, "unset keys must not also be set")
	})
}
