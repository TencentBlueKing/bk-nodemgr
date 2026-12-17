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

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestDeployPolicyPluginConfigFileName(t *testing.T) {
	for _, fileName := range []string{"", "rendered.yaml"} {
		t.Run("file-name-"+fileName, func(t *testing.T) {
			got := convPluginConfigDetailsFromTypes([]*types.PluginConfigDetail{{
				Name: "config-identity", FileName: fileName,
			}})
			if len(got) != 1 {
				t.Fatalf("config count = %d, want 1", len(got))
			}
			if got[0].GetName() != "config-identity" || got[0].GetFileName() != fileName {
				t.Fatalf("config = %#v, want independent identity and file name %q", got[0], fileName)
			}
		})
	}
}
