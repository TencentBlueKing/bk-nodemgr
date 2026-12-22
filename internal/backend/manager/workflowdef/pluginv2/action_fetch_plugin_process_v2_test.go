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

package pluginv2

import (
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestBuildPluginV2ProcessSpecProgramName(t *testing.T) {
	for _, tc := range []struct {
		os   criteria.OSType
		want string
	}{
		{criteria.OSWindows, "bkmonitorbeat.exe"},
		{criteria.OSLinux, "bkmonitorbeat"},
	} {
		process := types.Process{PluginName: "monitor", PluginPkgName: "bkmonitorbeat"}
		process.Platform.OS = tc.os
		host := &types.Host{Dynamic: &types.HostDynamic{NodeOsType: tc.os}}
		spec := buildPluginV2ProcessSpec(process, host, &types.ReleasePlugin{}, types.PluginDeploymentBaseRuntime{})
		if spec.PluginName != process.PluginName || spec.Identity.Name != tc.want {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tc.os, spec.PluginName, spec.Identity.Name, process.PluginName, tc.want)
		}
	}
}

func TestPluginProgramNameBeforePackageLookup(t *testing.T) {
	process := &types.Process{PluginName: "bkmonitorbeat"}
	if got := pluginProgramName(process, criteria.OSWindows); got != "bkmonitorbeat.exe" {
		t.Fatalf("unexpected Windows program name %q", got)
	}
}
