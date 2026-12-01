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

package types

import "testing"

func TestNewGSEVersionFormatter(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		wantValid bool
		wantArch  int
		wantMajor int
		wantMinor int
		wantTag   string
		wantPatch int
		wantMark  string
	}{
		{
			name:      "alpha version",
			version:   "v2.1.3-alpha.2",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 3,
			wantTag:   "alpha",
			wantPatch: 2,
		},
		{
			name:      "beta version",
			version:   "v2.1.4-beta.21",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 4,
			wantTag:   "beta",
			wantPatch: 21,
		},
		{
			name:      "rc version",
			version:   "v2.1.5-rc.1",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 5,
			wantTag:   "rc",
			wantPatch: 1,
		},
		{
			name:      "lts version",
			version:   "v2.1.6-lts.2",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 6,
			wantTag:   "lts",
			wantPatch: 2,
		},
		{
			name:      "numeric mark with dash",
			version:   "v2.1.6-alpha.26-2",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 6,
			wantTag:   "alpha",
			wantPatch: 26,
			wantMark:  "2",
		},
		{
			name:      "string mark with dash",
			version:   "v2.1.6-alpha.26-cw.21",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 6,
			wantTag:   "alpha",
			wantPatch: 26,
			wantMark:  "cw.21",
		},
		{
			name:      "string mark with dot",
			version:   "v2.1.6-alpha.26.cw.21",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 6,
			wantTag:   "alpha",
			wantPatch: 26,
			wantMark:  "cw.21",
		},
		{
			name:      "without v prefix",
			version:   "2.1.6-alpha.26-cw.21",
			wantValid: true,
			wantArch:  2,
			wantMajor: 1,
			wantMinor: 6,
			wantTag:   "alpha",
			wantPatch: 26,
			wantMark:  "cw.21",
		},
		{
			name:      "empty version",
			version:   "",
			wantValid: false,
		},
		{
			name:      "missing patch",
			version:   "v2.1.6-alpha",
			wantValid: false,
		},
		{
			name:      "trailing dash without mark",
			version:   "v2.1.6-alpha.26-",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewGSEVersionFormatter(tt.version)
			if got.Valid() != tt.wantValid {
				t.Fatalf("Valid() = %v, want %v", got.Valid(), tt.wantValid)
			}
			if !tt.wantValid {
				return
			}

			if got.ArchVer() != tt.wantArch ||
				got.MajorVer() != tt.wantMajor ||
				got.MinorVer() != tt.wantMinor ||
				got.Tag() != tt.wantTag ||
				got.Patch() != tt.wantPatch ||
				got.Mark() != tt.wantMark {
				t.Fatalf(
					"got (%d, %d, %d, %q, %d, %q), want (%d, %d, %d, %q, %d, %q)",
					got.ArchVer(), got.MajorVer(), got.MinorVer(), got.Tag(), got.Patch(), got.Mark(),
					tt.wantArch, tt.wantMajor, tt.wantMinor, tt.wantTag, tt.wantPatch, tt.wantMark,
				)
			}
		})
	}
}

func TestGSEVersionFormatterGreaterEqualThan(t *testing.T) {
	base := NewGSEVersionFormatter("v2.1.6-any.35")
	if !base.Valid() {
		t.Fatalf("expected base version to be valid")
	}

	tests := []struct {
		name    string
		version string
		want    bool
	}{
		{name: "lower patch with mark", version: "v2.1.6-alpha.26-cw.21", want: false},
		{name: "equal patch with dot mark", version: "v2.1.6-alpha.35.cw.21", want: true},
		{name: "higher patch with dash mark", version: "v2.1.6-beta.36-cw.21", want: true},
		{name: "higher minor", version: "v2.1.7-alpha.1", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cur := NewGSEVersionFormatter(tt.version)
			if !cur.Valid() {
				t.Fatalf("expected version %q to be valid", tt.version)
			}
			if got := cur.GreaterEqualThan(base); got != tt.want {
				t.Fatalf("GreaterEqualThan() = %v, want %v", got, tt.want)
			}
		})
	}
}
