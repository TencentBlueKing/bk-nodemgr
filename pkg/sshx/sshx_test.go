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

package sshx

import "testing"

func TestConfig_getAddr(t *testing.T) {
	for _, tt := range []struct {
		name string
		ip   string
		want string
	}{
		{name: "IPv4", ip: "192.0.2.1", want: "192.0.2.1:2222"},
		{name: "IPv6", ip: "2001:db8::1", want: "[2001:db8::1]:2222"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conf := Config{IP: tt.ip, Port: 2222}
			if got := conf.getAddr(); got != tt.want {
				t.Errorf("getAddr() = %q, want %q", got, tt.want)
			}
		})
	}
}
