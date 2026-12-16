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

package processv2

import (
	"testing"

	platfmt "github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

func TestProcessRuntimeBSONRoundTrip(t *testing.T) {
	runtime := &types.ProcessRuntime{
		BaseDeployDir: "/opt", DeployDir: "/opt/plugin", PluginHomeDir: "/opt/plugins",
		LogDir: "/var/log/gse", DataDir: "/var/lib/gse", RunDir: "/run/gse",
		ConfigDir: "/etc/gse", SubConfigDir: "/etc/gse/beat",
	}
	stored := convProcessFromTypes(&types.Process{Runtime: runtime})
	loaded := convertProcessToTypes(stored)
	stored.Runtime.DataDir = "/changed"
	require.Equal(t, "/var/lib/gse", runtime.DataDir)
	require.Equal(t, "/var/lib/gse", loaded.Runtime.DataDir)

	encoded, err := bson.Marshal(convProcessFromTypes(loaded))
	require.NoError(t, err)
	require.Equal(t, runtime.RunDir, bson.Raw(encoded).Lookup("runtime", "run_dir").StringValue())

	var data Process
	require.NoError(t, bson.Unmarshal(encoded, &data))
	require.Equal(t, runtime, convertProcessToTypes(&data).Runtime)
	require.Equal(t, data.Runtime, generateProcessUpdates(&data)[FieldKeyRuntime])

	legacy := convProcessFromTypes(&types.Process{})
	encoded, err = bson.Marshal(legacy)
	require.NoError(t, err)
	require.Zero(t, bson.Raw(encoded).Lookup("runtime").Type)
	require.Nil(t, convertProcessToTypes(legacy).Runtime)
	require.NotContains(t, generateProcessUpdates(legacy), FieldKeyRuntime)
}

func TestConvProcessKeepsRuntimeFields(t *testing.T) {
	process := &types.Process{
		TenantID:      "tenant-id",
		HostID:        1,
		BizID:         2,
		PluginName:    "bkmonitorbeat",
		PluginPkgName: "bkmonitorbeat",
		PluginGroup:   "bkmonitorbeat",
		Platform:      platfmt.Platform{OS: criteria.OSLinux, Arch: criteria.CPUArchAmd64},
		Generation:    types.Generation2,
		Info: types.ProcessInfo{
			Pid:       4,
			Version:   "1.0.0",
			AgentID:   "agent-id",
			AutoStart: true,
			Status:    types.ProcessStatusRunning,
		},
		Identity: types.ProcessIdentity{
			Name:       "bkmonitorbeat",
			SetupPath:  "/setup",
			PidPath:    "/pid",
			ConfigPath: "/config",
			LogPath:    "/log",
			User:       "root",
		},
		Controller: types.ProcessController{
			StartCmd:   "start.sh",
			StopCmd:    "stop.sh",
			RestartCmd: "restart.sh",
			ReloadCmd:  "reload.sh",
			DebugCmd:   "debug.sh",
			KillCmd:    "kill.sh",
			VersionCmd: "version.sh",
			HealthCmd:  "health.sh",
		},
		Resource: types.ProcessResource{
			CPULimitPercent: 1,
			MemLimitPercent: 2,
		},
		MonitorPolicy: types.ProcessMonitorPolicy{
			RestartType:    types.ProcessRestartTypeAuto,
			StartCheckSecs: 5,
			StopCheckSecs:  6,
			OpTimeoutSecs:  7,
		},
	}

	got := convertProcessToTypes(convProcessFromTypes(process))

	require.Equal(t, process, got)
}

func TestConvProcessInfoFromTypesKeepsTrusteeship(t *testing.T) {
	info := convProcessInfoFromTypes(types.ProcessInfo{
		Pid:       1,
		Version:   "1.0.0",
		AgentID:   "agent-id",
		AutoStart: true,
		Status:    types.ProcessStatusUnknown,
	})

	require.True(t, info.Trusteeship)
	require.Equal(t, string(types.ProcessStatusUnknown), info.Status)
}

func TestProcessUniqueKey(t *testing.T) {
	process := &Process{HostID: 1, Name: "bkmonitorbeat"}

	require.Equal(t, "1:bkmonitorbeat", process.UniqueKey())
	require.Equal(t, []string{FieldKeyHostID, FieldKeyPluginName}, process.UniqueFields())
}
