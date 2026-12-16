/*
 * TencentBlueKing is pleased to support the open source community by making 蓝鲸智云-节点管理(BlueKing-BK-NODEMAN) available.
 * Copyright (C) 2017-2022 THL A29 Limited, a Tencent company. All rights reserved.
 * Licensed under the MIT License (the "License"); you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at https://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.
 */

package process

import (
	"reflect"
	"testing"

	platfmt "github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

func TestProcessRuntimeBSONRoundTrip(t *testing.T) {
	runtime := &types.ProcessRuntime{
		BaseDeployDir: "/opt", DeployDir: "/opt/plugin", PluginHomeDir: "/opt/plugin/default/beat",
		LogDir: "/var/log/beat", DataDir: "/var/lib/gse", RunDir: "/run/beat",
		ConfigDir: "/etc/beat", SubConfigDir: "/etc/beat/conf.d",
	}
	stored := convProcessFromTypes(&types.Process{Runtime: runtime})
	loaded := convertProcessToTypes(stored)
	stored.Runtime.DataDir = "/changed"
	require.Equal(t, "/var/lib/gse", runtime.DataDir)
	require.Equal(t, "/var/lib/gse", loaded.Runtime.DataDir)

	encoded, err := bson.Marshal(convProcessFromTypes(loaded))
	require.NoError(t, err)
	require.Equal(t, runtime.DataDir, bson.Raw(encoded).Lookup("runtime", "data_dir").StringValue())

	var data Process
	require.NoError(t, bson.Unmarshal(encoded, &data))
	require.Equal(t, runtime, convertProcessToTypes(&data).Runtime)
	require.Equal(t, data.Runtime, generateProcessUpdates(types.ProcessUpdateFields{Runtime: true}, &data)[FieldKeyRuntime])
	require.NotContains(t, generateProcessUpdates(types.ProcessUpdateFields{Info: true}, &data), FieldKeyRuntime)

	legacy, err := bson.Marshal(convProcessFromTypes(&types.Process{}))
	require.NoError(t, err)
	require.Zero(t, bson.Raw(legacy).Lookup("runtime").Type)
	require.Nil(t, convertProcessToTypes(&Process{}).Runtime)
}

func TestProcessRequirementsBSONRoundTrip(t *testing.T) {
	requirements := []types.ProcessRequirement{{
		RequirementID:  "0b6f0f18-6f1f-4c88-9d3f-2a4f1f3d1a11",
		TargetPath:     "/opt/plugin/conf/extra",
		TargetFileName: "rules.json",
		MD5:            "d41d8cd98f00b204e9800998ecf8427e",
	}}
	encoded, err := bson.Marshal(convProcessFromTypes(&types.Process{Requirements: requirements}))
	require.NoError(t, err)
	requirement := bson.Raw(encoded).Lookup("requirements", "0").Document()
	require.Equal(t, requirements[0].RequirementID, requirement.Lookup("requirement_id").StringValue())

	var data Process
	require.NoError(t, bson.Unmarshal(encoded, &data))
	require.Equal(t, requirements, convertProcessToTypes(&data).Requirements)
	require.Equal(t, []types.ProcessRequirement{}, convertProcessToTypes(&Process{}).Requirements)
	require.Equal(t, []processRequirement{}, convProcessFromTypes(&types.Process{}).Requirements)
}

func TestConvProcessFromTypesKeepsDebugCmd(t *testing.T) {
	process := &types.Process{
		TenantID:      "tenant-id",
		HostID:        1,
		BizID:         2,
		PluginName:    "plugin-name",
		PluginPkgName: "plugin-pkg-name",
		PluginGroup:   "plugin-group",
		Platform:      platfmt.Platform{},
		Generation:    3,
		BindIP:        "127.0.0.1",
		BindPort:      10000,
		Info: types.ProcessInfo{
			Pid:       4,
			Version:   "1.0.0",
			AgentID:   "agent-id",
			AutoStart: true,
			Status:    types.ProcessStatusRunning,
		},
		Identity: types.ProcessIdentity{
			Name:       "proc-name",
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

	got := convProcessFromTypes(process)
	require.Equal(t, "debug.sh", got.Controller.DebugCmd)
	require.Equal(t, "127.0.0.1", got.BindIP)
	require.Equal(t, 10000, got.BindPort)
}

func TestConvertProcessToTypesKeepsDebugCmd(t *testing.T) {
	data := &Process{
		TenantID:      "tenant-id",
		HostID:        1,
		BizID:         2,
		Name:          "plugin-name",
		PluginPkgName: "plugin-pkg-name",
		Group:         "plugin-group",
		Generation:    3,
		Platform: platform{
			OS:   "linux",
			Arch: "amd64",
		},
		BindIP:   "127.0.0.1",
		BindPort: 10000,
		Info: processInfo{
			Pid:         4,
			Version:     "1.0.0",
			AgentID:     "agent-id",
			Trusteeship: true,
			Status:      string(types.ProcessStatusRunning),
		},
		Identity: processIdentity{
			Name:       "proc-name",
			SetupPath:  "/setup",
			PidPath:    "/pid",
			ConfigPath: "/config",
			LogPath:    "/log",
			User:       "root",
		},
		Controller: processController{
			StartCmd:   "start.sh",
			StopCmd:    "stop.sh",
			RestartCmd: "restart.sh",
			ReloadCmd:  "reload.sh",
			DebugCmd:   "debug.sh",
			KillCmd:    "kill.sh",
			VersionCmd: "version.sh",
			HealthCmd:  "health.sh",
		},
		Resource: processResource{
			CPULimitPercent: 1,
			MemLimitPercent: 2,
		},
		MonitorPolicy: processMonitorPolicy{
			RestartType:    string(types.ProcessRestartTypeAuto),
			StartCheckSecs: 5,
			StopCheckSecs:  6,
			OpTimeoutSecs:  7,
		},
		Requirements: []processRequirement{},
	}

	got := convertProcessToTypes(data)
	require.Equal(t, "debug.sh", got.Controller.DebugCmd)
	require.Equal(t, "127.0.0.1", got.BindIP)
	require.Equal(t, 10000, got.BindPort)
	require.True(t, reflect.DeepEqual(data, convProcessFromTypes(got)))
}
