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

package topo

import (
	"context"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/testsuite/support"
)

// testClient ...
func testClient(t *testing.T) IStorage {
	client, db := support.RequireMongoDatabase(t)
	nCtx := contextx.New(context.Background())

	s, err := NewStorage(client, db.Name())
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Start(nCtx); err != nil {
		t.Fatal(err)
	}

	return s
}

// Test_storage_UpsertManyHost ...
func Test_storage_UpsertManyHost(t *testing.T) {
	nCtx := contextx.New(context.Background(), contextx.WithTenantID("single"))

	type args struct {
		nCtx  contextx.IContext
		hosts []*types.Host
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "nil nCtx",
			args: args{
				nCtx:  nil,
				hosts: nil,
			},
			wantErr: true,
		},
		{
			name: "normal",
			args: args{
				nCtx: nCtx,
				hosts: []*types.Host{
					{
						TenantID: "single",
					},
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := testClient(t)
			if err := ds.UpsertManyHost(tt.args.nCtx, tt.args.hosts...); (err != nil) != tt.wantErr {
				t.Errorf("UpsertManyHost() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
