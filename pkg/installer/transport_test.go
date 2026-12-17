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

package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnixMakeExecutableCommand(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "ordinary path", path: "/work/installer",
			want: "chmod +x '/work/installer'",
		},
		{
			name: "space", path: "/work dir/installer",
			want: "chmod +x '/work dir/installer'",
		},
		{
			name: "single quote", path: "/work/it's/installer",
			want: `chmod +x '/work/it'\''s/installer'`,
		},
		{
			name: "shell metacharacters", path: "/work/$(id);`id`&$TOKEN/installer",
			want: "chmod +x '/work/$(id);`id`&$TOKEN/installer'",
		},
		{
			name: "option-like path", path: "-R",
			want: "chmod +x './-R'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, err := UnixMakeExecutableCommand(tt.path)
			require.NoError(t, err)
			require.Equal(t, tt.want, command)
		})
	}
}

func TestUnixEnsureDirectoryCommand(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "ordinary path", path: "/work/config",
			want: "mkdir -p '/work/config'",
		},
		{
			name: "space", path: "/work dir/config",
			want: "mkdir -p '/work dir/config'",
		},
		{
			name: "single quote", path: "/work/it's/config",
			want: `mkdir -p '/work/it'\''s/config'`,
		},
		{
			name: "shell metacharacters", path: "/work/$(id);`id`&$TOKEN/config",
			want: "mkdir -p '/work/$(id);`id`&$TOKEN/config'",
		},
		{
			name: "option-like path", path: "--help",
			want: "mkdir -p './--help'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, err := UnixEnsureDirectoryCommand(tt.path)
			require.NoError(t, err)
			require.Equal(t, tt.want, command)
		})
	}
}

func TestUnixMakeExecutableCommandExecutesUnderPOSIXShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell execution test only runs on Unix")
	}

	dir := t.TempDir()
	installerPath := filepath.Join(dir, "installer_aix_ppc64")
	require.NoError(t, os.WriteFile(installerPath, []byte("#!/bin/sh\n"), 0o600))

	command, err := UnixMakeExecutableCommand(installerPath)
	require.NoError(t, err)

	output, err := exec.Command("sh", "-c", command).CombinedOutput()
	require.NoError(t, err, "output: %s", string(output))

	info, err := os.Stat(installerPath)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&0o100)
}
