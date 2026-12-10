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

package nodedeployment

import (
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
)

func TestDeploymentInfoOperateUserRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		user string
	}{
		{name: "missing account retains default resolution"},
		{name: "configured account survives task persistence", user: "bkuser"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := &types.DeploymentInfo{
				Host: types.Host{
					Static:  &types.HostStatic{},
					Dynamic: &types.HostDynamic{LoginUser: "sshuser", OperateUser: tc.user},
				},
			}
			stored, err := convertDeploymentInfoFromTypes(info)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := bson.Marshal(stored)
			if err != nil {
				t.Fatal(err)
			}
			var decoded Info
			if err := bson.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			restored, err := convertDeploymentInfoToTypes(&decoded)
			if err != nil {
				t.Fatal(err)
			}
			if restored.Host.Dynamic.OperateUser != tc.user {
				t.Fatalf("restored operate user = %q, want %q", restored.Host.Dynamic.OperateUser, tc.user)
			}
			if restored.Host.Dynamic.LoginUser != "sshuser" {
				t.Fatalf("SSH login identity changed: %q", restored.Host.Dynamic.LoginUser)
			}
		})
	}
}
