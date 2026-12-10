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

import "testing"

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
			want: "mkdir -p -- '/work/prod/admin' && { [ ! -O '/work' ] || chmod 1777 -- '/work'; }" +
				" && { [ ! -O '/work/prod' ] || chmod 1777 -- '/work/prod'; }",
			wantSudo: "sudo -n mkdir -p -- '/work/prod/admin' && sudo -n chown -- 'admin' '/work/prod/admin'" +
				" && sudo -n chmod 1777 -- '/work' '/work/prod'",
		},
		{
			name:    "single quotes in workspace parents and user",
			workDir: "/wo'rk/pr'od/ad'min",
			user:    "ad'min",
			want: `mkdir -p -- '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && { [ ! -O '/wo'\''rk' ] || chmod 1777 -- '/wo'\''rk'; }` +
				` && { [ ! -O '/wo'\''rk/pr'\''od' ] || chmod 1777 -- '/wo'\''rk/pr'\''od'; }`,
			wantSudo: `sudo -n mkdir -p -- '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && sudo -n chown -- 'ad'\''min' '/wo'\''rk/pr'\''od/ad'\''min'` +
				` && sudo -n chmod 1777 -- '/wo'\''rk' '/wo'\''rk/pr'\''od'`,
		},
		{
			name:    "literal shell metacharacters and whitespace",
			workDir: "/work dir/$ENV/user;name",
			user:    "user;name",
			want: "mkdir -p -- '/work dir/$ENV/user;name'" +
				" && { [ ! -O '/work dir' ] || chmod 1777 -- '/work dir'; }" +
				" && { [ ! -O '/work dir/$ENV' ] || chmod 1777 -- '/work dir/$ENV'; }",
			wantSudo: "sudo -n mkdir -p -- '/work dir/$ENV/user;name'" +
				" && sudo -n chown -- 'user;name' '/work dir/$ENV/user;name'" +
				" && sudo -n chmod 1777 -- '/work dir' '/work dir/$ENV'",
		},
		{
			name:    "leading hyphens remain operands",
			workDir: "-work/prod/-user",
			user:    "-user",
			want: "mkdir -p -- '-work/prod/-user' && { [ ! -O '-work' ] || chmod 1777 -- '-work'; }" +
				" && { [ ! -O '-work/prod' ] || chmod 1777 -- '-work/prod'; }",
			wantSudo: "sudo -n mkdir -p -- '-work/prod/-user' && sudo -n chown -- '-user' '-work/prod/-user'" +
				" && sudo -n chmod 1777 -- '-work' '-work/prod'",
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
