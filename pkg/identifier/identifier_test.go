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

package identifier

import (
	"testing"
)

// Test_GenID test severail generating id funcs.
func Test_GenID(t *testing.T) {
	for i := 0; i < 10000; i++ {
		GenTriggerID()
	}

	for i := 0; i < 10000; i++ {
		GenRequestID()
	}

	for i := 0; i < 10000; i++ {
		GenOperationID()
	}

	for i := 0; i < 10000; i++ {
		GenOperationInstanceID()
	}

	for i := 0; i < 10000; i++ {
		GenActionInstanceID()
	}

	for i := 0; i < 10000; i++ {
		GenServiceID()
	}
}

func TestIsValidID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tag      string
		generate func() string
		validate func(string) bool
	}{
		{tag: tagRequestID, generate: GenRequestID, validate: IsValidRequestID},
		{tag: tagMessageID, generate: GenMessageID, validate: IsValidMessageID},
		{tag: tagWorkflowID, generate: GenWorkflowID, validate: IsValidWorkflowID},
		{tag: tagTriggerID, generate: GenTriggerID, validate: IsValidTriggerID},
		{tag: tagOperationID, generate: GenOperationID, validate: IsValidOperationID},
		{tag: tagOperationInstanceID, generate: GenOperationInstanceID, validate: IsValidOperationInstanceID},
		{tag: tagActionInstanceID, generate: GenActionInstanceID, validate: IsValidActionInstanceID},
		{tag: tagServiceID, generate: GenServiceID, validate: IsValidServiceID},
		{tag: tagUploadID, generate: GenUploadID, validate: IsValidUploadID},
		{tag: tagExportID, generate: GenExportID, validate: IsValidExportID},
		{tag: tagOpsOperateID, generate: GenOpsOperateID, validate: IsValidOpsOperateID},
	}

	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			t.Parallel()

			id := tt.generate()
			if !tt.validate(id) {
				t.Fatalf("generated ID %q did not pass its validator", id)
			}

			wrongTagID := "invalid:" + id[len(tt.tag)+1:]
			if tt.validate(wrongTagID) {
				t.Fatalf("ID %q with the wrong tag passed its validator", wrongTagID)
			}
		})
	}
}

func TestIsValidMessageID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{
			name: "generated message id",
			id:   GenMessageID(),
			want: true,
		},
		{
			name: "wrong tag",
			id:   "rid:0123456789abcdef0123456789abcdef",
			want: false,
		},
		{
			name: "incorrect length",
			id:   "mid:0123456789abcdef",
			want: false,
		},
		{
			name: "non-hex suffix",
			id:   "mid:0123456789abcdef0123456789abcdeg",
			want: false,
		},
		{
			name: "relative path traversal",
			id:   "x/../../outside",
			want: false,
		},
		{
			name: "windows path separators",
			id:   `x\..\..\outside`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := IsValidMessageID(tt.id); got != tt.want {
				t.Fatalf("IsValidMessageID(%q) = %t, want %t", tt.id, got, tt.want)
			}
		})
	}
}
