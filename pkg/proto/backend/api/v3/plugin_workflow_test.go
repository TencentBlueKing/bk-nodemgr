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

func TestPluginWorkflowOperationListReqConvertConditionsToDeploymentTypes(t *testing.T) {
	tests := []struct {
		name  string
		exact *types.ApplicationPluginOperationListExactFields
		want  *types.PluginDeploymentExactFields
	}{
		{
			name: "all host filters",
			exact: &types.ApplicationPluginOperationListExactFields{
				HostID:        []int64{1},
				BizID:         []int64{2},
				NetworkAreaID: []int64{3},
				NetworkUnitID: []int64{4},
				HostInnerIP:   []string{"127.0.0.1"},
				HostInnerIPV6: []string{"::1"},
			},
			want: &types.PluginDeploymentExactFields{
				Token:         []string{"token"},
				HostID:        []int64{1},
				BizID:         []int64{2},
				NetworkAreaID: []int64{3},
				NetworkUnitID: []int64{4},
				InnerIP:       []string{"127.0.0.1"},
				InnerIPv6:     []string{"::1"},
			},
		},
		{
			name:  "business only",
			exact: &types.ApplicationPluginOperationListExactFields{BizID: []int64{2}},
			want:  &types.PluginDeploymentExactFields{Token: []string{"token"}, BizID: []int64{2}},
		},
		{
			name:  "network area only",
			exact: &types.ApplicationPluginOperationListExactFields{NetworkAreaID: []int64{3}},
			want:  &types.PluginDeploymentExactFields{Token: []string{"token"}, NetworkAreaID: []int64{3}},
		},
		{
			name:  "network unit only",
			exact: &types.ApplicationPluginOperationListExactFields{NetworkUnitID: []int64{4}},
			want:  &types.PluginDeploymentExactFields{Token: []string{"token"}, NetworkUnitID: []int64{4}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := new(PluginWorkflowOperationListReq)
			condition := &types.ApplicationPluginOperationListCondition{ExactInclude: tt.exact}
			require.NoError(t, req.ConvertConditionsFromTypes(condition))

			deploymentCondition := req.ConvertConditionsToDeploymentTypes([]string{"token"})
			require.NotNil(t, deploymentCondition)
			assert.Equal(t, tt.want, deploymentCondition.ExactInclude)
		})
	}
}

func TestPluginWorkflowOperationListReqConvertConditionsToDeploymentTypesWithoutHostFilters(t *testing.T) {
	req := &PluginWorkflowOperationListReq{
		ExactIncludeConditions: &PluginWorkflowOperationListReq_ExactConditions{
			PluginName: []string{"plugin"},
		},
	}

	condition := req.ConvertConditionsToDeploymentTypes([]string{"token"})
	require.NotNil(t, condition.ExactInclude)
	assert.Equal(t, []string{"token"}, condition.ExactInclude.Token)
	assert.Equal(t, []string{"plugin"}, condition.ExactInclude.PluginName)
	assert.Empty(t, condition.ExactInclude.HostID)
	assert.Empty(t, condition.ExactInclude.BizID)
	assert.Empty(t, condition.ExactInclude.InnerIP)
	assert.Empty(t, condition.ExactInclude.InnerIPv6)
	assert.Empty(t, condition.ExactInclude.NetworkAreaID)
	assert.Empty(t, condition.ExactInclude.NetworkUnitID)
}
