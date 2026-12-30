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

package cmdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
)

type hostInventoryClient struct {
	data any
	req  ListHostsWithoutBusinessReq
}

func (c *hostInventoryClient) Do(r *http.Request) (*http.Response, error) {
	if r.URL.Path != "/api/v3/hosts/list_hosts_without_app" {
		return nil, fmt.Errorf("unexpected request %s", r.URL.Path)
	}
	if err := json.NewDecoder(r.Body).Decode(&c.req); err != nil {
		return nil, fmt.Errorf("decode list_hosts_without_app request: %w", err)
	}
	body, err := json.Marshal(BaseBroker[any]{RespCommon: RespCommon{Result: true}, Data: c.data})
	if err != nil {
		return nil, fmt.Errorf("encode cmdb response: %w", err)
	}

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader(body)),
		Header:     http.Header{"Content-Type": {"application/json"}},
	}, nil
}

func newHostInventoryHandler(t *testing.T, data any) (*Handler, *hostInventoryClient) {
	t.Helper()
	transport := &hostInventoryClient{data: data}
	return newTestCMDBHandler(t, transport), transport
}

func TestListExistingHostIDsInventoryGuards(t *testing.T) {
	ctx := contextx.New(t.Context(), contextx.WithTenantID("0"), contextx.WithBKUsername("test"))
	count := func(value int) *int { return &value }

	tests := []struct {
		name        string
		data        any
		wantErr     bool
		wantPresent map[int64]bool
	}{
		{
			name: "complete single page confirms existing hosts",
			data: ListHostsWithoutBusinessResp{
				Count: count(2),
				Info:  []*HostInfo{{BKHostID: 10}, {BKHostID: 11}},
			},
			wantPresent: map[int64]bool{10: true, 11: true},
		},
		{
			name: "host with business but no module relation is still present",
			data: ListHostsWithoutBusinessResp{
				Count: count(1),
				Info:  []*HostInfo{{BKHostID: 10}},
			},
			wantPresent: map[int64]bool{10: true},
		},
		{
			name: "missing count cannot prove absence",
			data: map[string]any{
				"info": []map[string]any{{"bk_host_id": 10}},
			},
			wantErr: true,
		},
		{
			name: "partial page cannot prove absence",
			data: ListHostsWithoutBusinessResp{
				Count: count(2),
				Info:  []*HostInfo{{BKHostID: 10}},
			},
			wantErr: true,
		},
		{
			name: "host outside requested batch is rejected",
			data: ListHostsWithoutBusinessResp{
				Count: count(1),
				Info:  []*HostInfo{{BKHostID: 99}},
			},
			wantErr: true,
		},
		{
			name: "absent from without-app inventory is reported as missing",
			data: ListHostsWithoutBusinessResp{
				Count: count(0),
				Info:  []*HostInfo{},
			},
			wantPresent: map[int64]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, transport := newHostInventoryHandler(t, tt.data)
			got, err := h.ListExistingHostIDs(ctx, []int64{10, 11})
			if (err != nil) != tt.wantErr {
				t.Fatalf("ListExistingHostIDs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if transport.req.HostPropertyFilter == nil || len(transport.req.HostPropertyFilter.Rules) == 0 {
				t.Fatalf("host_property_filter must carry the host ID condition: %+v", transport.req.HostPropertyFilter)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.wantPresent) {
				t.Fatalf("ListExistingHostIDs() = %v, want %v", got, tt.wantPresent)
			}
			for id, present := range tt.wantPresent {
				if got[id] != present {
					t.Fatalf("ListExistingHostIDs()[%d] = %v, want %v", id, got[id], present)
				}
			}
		})
	}
}
