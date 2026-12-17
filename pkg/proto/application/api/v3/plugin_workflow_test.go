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

package v3

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestPluginWorkflowOperationListReqConvertConditionsToTypesHostFilters(t *testing.T) {
	req := &PluginWorkflowOperationListReq{
		ExactIncludeConditions: &PluginWorkflowOperationExactConditions{
			BkHostId:        []int64{1},
			BkBizId:         []int64{2},
			BkNetworkareaId: []int64{3},
			BkNetworkunitId: []int64{4},
			BkHostInnerip:   []string{"127.0.0.1"},
			BkHostInneripV6: []string{"::1"},
		},
	}

	condition := req.ConvertConditionsToTypes()
	require.NotNil(t, condition.ExactInclude)
	assert.Equal(t, []int64{1}, condition.ExactInclude.HostID)
	assert.Equal(t, []int64{2}, condition.ExactInclude.BizID)
	assert.Equal(t, []int64{3}, condition.ExactInclude.NetworkAreaID)
	assert.Equal(t, []int64{4}, condition.ExactInclude.NetworkUnitID)
	assert.Equal(t, []string{"127.0.0.1"}, condition.ExactInclude.HostInnerIP)
	assert.Equal(t, []string{"::1"}, condition.ExactInclude.HostInnerIPV6)
}

func TestPluginWorkflowOperationListReqConvertConditionsFromTypesWithNilExcludes(t *testing.T) {
	req := new(PluginWorkflowOperationListReq)
	condition := &types.ApplicationPluginOperationListCondition{
		ExactInclude: &types.ApplicationPluginOperationListExactFields{
			BizID:         []int64{2},
			NetworkAreaID: []int64{3},
			NetworkUnitID: []int64{4},
			PluginName:    []string{"plugin"},
		},
	}

	var err error
	require.NotPanics(t, func() {
		err = req.ConvertConditionsFromTypes(condition)
	})
	require.NoError(t, err)
	require.NotNil(t, req.ExactIncludeConditions)
	assert.Equal(t, []int64{2}, req.ExactIncludeConditions.BkBizId)
	assert.Equal(t, []int64{3}, req.ExactIncludeConditions.BkNetworkareaId)
	assert.Equal(t, []int64{4}, req.ExactIncludeConditions.BkNetworkunitId)
	assert.Equal(t, []string{"plugin"}, req.ExactIncludeConditions.PluginName)
}
