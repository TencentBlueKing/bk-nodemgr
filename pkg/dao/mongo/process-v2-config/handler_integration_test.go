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

package processv2config

import (
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/testsuite/support"
	"github.com/stretchr/testify/require"
)

func TestHandlerFileNameRoundTrip(t *testing.T) {
	for _, fileName := range []string{"", "rendered.yaml"} {
		t.Run("file-name-"+fileName, func(t *testing.T) {
			_, db := support.RequireMongoDatabase(t)
			h := New(db)
			nCtx := contextx.From(contextx.Background(), contextx.WithTenantID("file-name"))
			key := &types.ProcessConfigUniqueKey{
				Name: "config-identity", ProcessName: "plugin", HostID: 1, IsMainConfig: true,
			}
			config := &types.ProcessConfig{
				Name: key.Name, ProcessName: key.ProcessName, HostID: key.HostID, IsMainConfig: key.IsMainConfig,
			}
			require.NoError(t, h.UpsertMany(nCtx, config))
			config.FileName = fileName
			require.NoError(t, h.UpsertMany(nCtx, config))
			got, err := h.Get(nCtx, key)
			require.NoError(t, err)
			require.Equal(t, config, got)
			items, count, err := h.List(nCtx, types.UnlimitedPage(), WithProcessConfigUniqueKeys(key))
			require.NoError(t, err)
			require.EqualValues(t, 1, count)
			require.Equal(t, config, items[0])
		})
	}
}
