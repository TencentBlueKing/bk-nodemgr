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

package gse

import (
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
)

func TestResolveOperateUser(t *testing.T) {
	cases := []struct {
		name       string
		osType     criteria.OSType
		configured string
		want       OperateUser
		invalid    bool
	}{
		{name: "unix default", osType: criteria.OSLinux, want: OperateUserUnixRoot},
		{name: "windows default", osType: criteria.OSWindows, want: OperateUserWindowsSystem},
		{name: "configured unix account", osType: criteria.OSLinux, configured: "bk-user_1", want: "bk-user_1"},
		{name: "windows system", osType: criteria.OSWindows, configured: "system", want: OperateUserWindowsSystem},
		{name: "windows named account", osType: criteria.OSWindows, configured: "Administrator", invalid: true},
		{name: "unknown os", osType: "unknown", configured: "root", invalid: true},
		{name: "path separator", osType: criteria.OSLinux, configured: "../root", invalid: true},
		{name: "shell syntax", osType: criteria.OSLinux, configured: "root;id", invalid: true},
		{name: "whitespace", osType: criteria.OSLinux, configured: "root user", invalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user, err := ResolveOperateUser(tc.osType, tc.configured)
			if err != nil {
				if !tc.invalid {
					t.Fatalf("unexpected resolution error: %v", err)
				}

				return
			}
			if tc.invalid {
				t.Fatal("expected invalid operate user to be rejected")
			}
			if user != tc.want {
				t.Fatalf("resolved user = %q, want %q", user, tc.want)
			}
		})
	}
}
