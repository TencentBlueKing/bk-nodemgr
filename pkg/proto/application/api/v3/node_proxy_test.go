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
	"encoding/json"
	"testing"
)

func TestNodeProxyUpdateOperateUserPresence(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		present bool
		value   string
	}{
		{name: "omitted preserves existing account", body: `{"host":[{"bk_host_id":1}]}`},
		{name: "empty restores default account", body: `{"host":[{"bk_host_id":1,"operate_user":""}]}`, present: true},
		{name: "configured account", body: `{"host":[{"bk_host_id":1,"operate_user":"bkuser"}]}`, present: true, value: "bkuser"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := new(NodeProxyUpdateReq)
			if err := json.Unmarshal([]byte(tc.body), request); err != nil {
				t.Fatal(err)
			}
			field := request.ConvertParamToTypes().Hosts[0].OperateUser
			if (field != nil) != tc.present {
				t.Fatalf("operate_user presence = %t, want %t", field != nil, tc.present)
			}
			if field != nil && *field != tc.value {
				t.Fatalf("operate_user = %q, want %q", *field, tc.value)
			}
		})
	}
}
