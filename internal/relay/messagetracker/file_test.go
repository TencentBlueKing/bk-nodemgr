/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
 * WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package messagetracker

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTryMarkProcessed_AcceptsGeneratedMessageID(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	tracker, err := NewFileTracker(ctx, t.TempDir())
	require.NoError(t, err)

	const messageID = "mid:0123456789abcdef0123456789abcdef"

	marked, err := tracker.TryMarkProcessed(ctx, messageID)
	require.NoError(t, err)
	assert.True(t, marked, "the first delivery should be marked as processed")

	marked, err = tracker.TryMarkProcessed(ctx, messageID)
	require.NoError(t, err)
	assert.False(t, marked, "a duplicate delivery should not be marked again")
}

func TestTryMarkProcessed_RejectsUnsafeMessageIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		messageID string
	}{
		{
			name:      "relative path traversal",
			messageID: "x/../../outside",
		},
		{
			name:      "windows path separators",
			messageID: `x\..\..\outside`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)

			rootDir := t.TempDir()
			storagePath := filepath.Join(rootDir, "storage")
			tracker, err := NewFileTracker(ctx, storagePath)
			require.NoError(t, err)

			marked, err := tracker.TryMarkProcessed(ctx, tt.messageID)
			assert.Error(t, err, "unsafe message IDs must be rejected")
			assert.False(t, marked, "a rejected message must not be marked as processed")

			entries, readErr := os.ReadDir(storagePath)
			require.NoError(t, readErr)
			assert.Empty(t, entries, "a rejected message must not create a marker in storage")

			outsidePath := filepath.Join(rootDir, "outside.msg")
			_, statErr := os.Stat(outsidePath)
			assert.True(t, os.IsNotExist(statErr), "message ID escaped storage and created %s", outsidePath)
		})
	}
}
