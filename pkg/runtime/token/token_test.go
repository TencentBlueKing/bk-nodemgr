/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package token

import (
	"bytes"
	"testing"
)

// TestNewKeyLength checks empty-key rejection and non-empty key compatibility.
func TestNewKeyLength(t *testing.T) {
	tests := []struct {
		name    string
		key     []byte
		wantErr bool
	}{
		{name: "nil", key: nil, wantErr: true},
		{name: "empty", key: []byte{}, wantErr: true},
		{name: "1 byte", key: bytes.Repeat([]byte("k"), 1)},
		{name: "31 bytes", key: bytes.Repeat([]byte("k"), 31)},
		{name: "32 bytes", key: bytes.Repeat([]byte("k"), 32)},
		{name: "33 bytes", key: bytes.Repeat([]byte("k"), 33)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator, err := New(tt.key)
			if (err != nil) != tt.wantErr {
				t.Fatalf("New() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			payload := []byte("ep:0123456789abcdef0123456789abcdef")
			value, _, err := generator.Generate(payload)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			parsed, err := generator.Parse(value)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if !bytes.Equal(parsed, payload) {
				t.Errorf("Parse() got = %q, want %q", parsed, payload)
			}
		})
	}
}
