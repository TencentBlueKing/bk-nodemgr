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

func TestWorkDirCommands(t *testing.T) {
	tests := []struct {
		name     string
		workDir  string
		user     string
		want     string
		wantSudo string
	}{
		{
			name:    "ordinary workspace",
			workDir: "/work/prod/admin",
			user:    "admin",
			want: "mkdir -p '/work/prod/admin'" +
				` && { d='/work'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }` +
				` && { d='/work/prod'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }`,
			wantSudo: "sudo -n mkdir -p '/work/prod/admin' && sudo -n chown 'admin' '/work/prod/admin'" +
				" && sudo -n chmod 1777 '/work' '/work/prod'",
		},
		{
			name:    "single quotes in workspace parents and user",
			workDir: "/wo'rk/pr'od/ad'min",
			user:    "ad'min",
			want: `mkdir -p '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && { d='/wo'\''rk'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }` +
				` && { d='/wo'\''rk/pr'\''od'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }`,
			wantSudo: `sudo -n mkdir -p '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && sudo -n chown 'ad'\''min' '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && sudo -n chmod 1777 '/wo'\''rk' '/wo'\''rk/pr'\''od'`,
		},
		{
			name:    "literal shell metacharacters and whitespace",
			workDir: "/work dir/$ENV/user;name",
			user:    "user;name",
			want: "mkdir -p '/work dir/$ENV/user;name'" +
				` && { d='/work dir'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }` +
				` && { d='/work dir/$ENV'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }`,
			wantSudo: "sudo -n mkdir -p '/work dir/$ENV/user;name'" +
				" && sudo -n chown 'user;name' '/work dir/$ENV/user;name'" +
				" && sudo -n chmod 1777 '/work dir' '/work dir/$ENV'",
		},
		{
			name:    "leading hyphens remain operands",
			workDir: "-work/prod/-user",
			user:    "-user",
			want: "mkdir -p './-work/prod/-user'" +
				` && { d='./-work'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }` +
				` && { d='./-work/prod'; ls -ldnL "$d" | { read -r p l u r && [ "$u" != "$(id -u)" ]; } || chmod 1777 "$d"; }`,
			wantSudo: "sudo -n mkdir -p './-work/prod/-user' && sudo -n chown -- '-user' './-work/prod/-user'" +
				" && sudo -n chmod 1777 './-work' './-work/prod'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if command := EnsureUserWorkDirCmd(tt.workDir); command != tt.want {
				t.Errorf("EnsureUserWorkDirCmd() = %q, want %q", command, tt.want)
			}
			if command := SudoEnsureUserWorkDirCmd(tt.workDir, tt.user); command != tt.wantSudo {
				t.Errorf("SudoEnsureUserWorkDirCmd() = %q, want %q", command, tt.wantSudo)
			}
		})
	}
}

func TestEnsureUserWorkDirCmdExecutesUnderPOSIXShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell execution test only runs on Unix")
	}

	root := t.TempDir()
	workDir := filepath.Join(root, "base 'dir", "env dir", "user")

	cmd := exec.Command("sh", "-c", EnsureUserWorkDirCmd(workDir))
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "output: %s", string(output))

	for _, dir := range []string{filepath.Dir(filepath.Dir(workDir)), filepath.Dir(workDir)} {
		info, statErr := os.Stat(dir)
		require.NoError(t, statErr)
		require.Equal(t, os.ModeSticky|0o777, info.Mode()&(os.ModeSticky|os.ModePerm))
	}
}
