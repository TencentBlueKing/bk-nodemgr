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
	"slices"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
)

func TestDeploymentInfoHostIPsRoundTrip(t *testing.T) {
	const loginIP = "2001:db8::99"
	ipv4 := []string{"192.0.2.1"}
	ipv6 := []string{"2001:db8::1", "2001:db8::2"}
	cases := []struct {
		name string
		v4   []string
		v6   []string
	}{
		{name: "IPv4 only", v4: ipv4},
		{name: "IPv6 only", v6: ipv6},
		{name: "dual stack", v4: ipv4, v6: ipv6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := &types.DeploymentInfo{
				Host: types.Host{
					Static:  &types.HostStatic{InnerIPList: tc.v4, InnerIPV6List: tc.v6},
					Dynamic: &types.HostDynamic{LoginIP: loginIP},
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
			if got := restored.Host.Static.InnerIPList; !slices.Equal(got, tc.v4) {
				t.Errorf("inner IPv4 = %q, want %q", got, tc.v4)
			}
			if got := restored.Host.Static.InnerIPV6List; !slices.Equal(got, tc.v6) {
				t.Errorf("inner IPv6 = %q, want %q", got, tc.v6)
			}
			if got := restored.Host.Dynamic.LoginIP; got != loginIP {
				t.Errorf("login IP = %q, want %q", got, loginIP)
			}
		})
	}
}

func TestDeploymentInfoInstallFieldsRoundTrip(t *testing.T) {
	cases := []struct {
		name              string
		user              string
		actual, requested types.NodeInstallMethod
	}{
		{name: "missing account retains default resolution"},
		{name: "configured account survives task persistence", user: "bkuser", actual: types.NodeInstallMethodSSH, requested: types.NodeInstallMethodSSH},
		{name: "automatic install used WMI", actual: types.NodeInstallMethodWMI},
		{name: "pending install has only the request", requested: types.NodeInstallMethodWMI},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := &types.DeploymentInfo{
				Host: types.Host{
					Static:  &types.HostStatic{},
					Dynamic: &types.HostDynamic{LoginUser: "sshuser", OperateUser: tc.user},
				},
			}
			info.Host.Dynamic.InstallMethod = tc.actual
			info.InstallOptions.InstallMethod = tc.requested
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
			if restored.Host.Dynamic.InstallMethod != info.Host.Dynamic.InstallMethod ||
				restored.InstallOptions.InstallMethod != info.InstallOptions.InstallMethod {
				t.Fatalf("restored host method %q, requested method %q", restored.Host.Dynamic.InstallMethod, restored.InstallOptions.InstallMethod)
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
