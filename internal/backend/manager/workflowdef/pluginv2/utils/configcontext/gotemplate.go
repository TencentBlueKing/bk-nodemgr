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

package configcontext

import (
	"sort"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// GoTemplate top-level render context keys, reserved against custom context keys.
const (
	GoTemplateKeyPluginInfo             = "PluginInfo"
	GoTemplateKeyNodeInfo               = "NodeInfo"
	GoTemplateKeyPreDefinitionConstants = "PreDefinitionConstants"
	GoTemplateKeyCustomContext          = "CustomContext"
	GoTemplateKeyScopeInfo              = "ScopeInfo"
	GoTemplateKeyServiceInfo            = "ServiceInfo"
	GoTemplateKeyServiceProcessInfo     = "ServiceProcessInfo"
)

// ContextPluginInfo plugin info for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextPluginInfo struct {
	Name          string `json:"Name"`
	LogPath       string `json:"LogPath"`
	DataPath      string `json:"DataPath"`
	PidPath       string `json:"PidPath"`
	SetupPath     string `json:"SetupPath"`
	ConfigPath    string `json:"ConfigPath"`
	SubConfigPath string `json:"SubConfigPath"`
	HostIDPath    string `json:"HostIDPath"`
	PluginIPC     string `json:"PluginIPC"`
	DataIPC       string `json:"DataIPC"`
	AgentDir      string `json:"AgentDir"`
	GroupID       string `json:"GroupID"`
	IsMultiTenant bool   `json:"IsMultiTenant"`
	BindIP        string `json:"BindIP"`
	BindPort      int    `json:"BindPort"`
	PortRange     string `json:"PortRange"`
	// DeployEnv lets a template isolate its own paths per environment, the way the installer
	// derives deploy/work dirs. Needed by plugins that write outside the env-scoped GSE dirs.
	DeployEnv   string `json:"DeployEnv"`
	StartCmd    string `json:"StartCmd"`
	StopCmd     string `json:"StopCmd"`
	RestartCmd  string `json:"RestartCmd"`
	ReloadCmd   string `json:"ReloadCmd"`
	KillCmd     string `json:"KillCmd"`
	VersionCmd  string `json:"VersionCmd"`
	HealthCmd   string `json:"HealthCmd"`
	DebugCmd    string `json:"DebugCmd"`
	ProcessName string `json:"ProcessName"`
	OS          string `json:"OS"`
}

// ContextPreDefinitionConstants pre-definition constants for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextPreDefinitionConstants struct {
	Global map[string]any `json:"Global"`
	Unique map[string]any `json:"Unique"`
}

// ContextNodeInfoStatic node info static for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextNodeInfoStatic struct {
	BizID           int64             `json:"BizID"`
	NetworkAreaID   int64             `json:"NetworkAreaID"`
	ZoneID          int64             `json:"ZoneID"`
	CityID          string            `json:"CityID"`
	HostName        string            `json:"HostName"`
	DeptName        string            `json:"DeptName"`
	InnerIPList     []string          `json:"InnerIPList"`
	InnerIPV6List   []string          `json:"InnerIPV6List"`
	OuterIPList     []string          `json:"OuterIPList"`
	OuterIPV6List   []string          `json:"OuterIPV6List"`
	Operator        string            `json:"Operator"`
	Mac             string            `json:"Mac"`
	OSTypeCCID      string            `json:"OSTypeCCID"`
	OSType          string            `json:"OSType"`
	Arch            string            `json:"Arch"`
	Addressing      string            `json:"Addressing"`
	CPUNum          float64           `json:"CPUNum"`
	MemCap          float64           `json:"MemCap"`
	BizName         string            `json:"BizName"`
	NetworkAreaName string            `json:"NetworkAreaName"`
	Topo            []ContextNodeTopo `json:"Topo"`
}

// ContextNodeInfoDynamic node info dynamic for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextNodeInfoDynamic struct {
	NodeRole                 string   `json:"NodeRole"`
	NodeStatus               string   `json:"NodeStatus"`
	NodeVersion              string   `json:"NodeVersion"`
	NodeGeneration           int64    `json:"NodeGeneration"`
	NodeCPUArch              string   `json:"NodeCPUArch"`
	NodeOsType               string   `json:"NodeOsType"`
	AgentID                  string   `json:"AgentID"`
	NetworkUnitID            int64    `json:"NetworkUnitID"`
	LoginUser                string   `json:"LoginUser"`
	LoginIP                  string   `json:"LoginIP"`
	LoginMode                string   `json:"LoginMode"`
	ExportIP                 string   `json:"ExportIP"`
	ExportIPV6               string   `json:"ExportIPV6"`
	AdvertiseIP              string   `json:"AdvertiseIP"`
	AdvertiseIPV6            string   `json:"AdvertiseIPV6"`
	ProxyAccessDisabled      bool     `json:"ProxyAccessDisabled"`
	ProxyTags                []string `json:"ProxyTags"`
	ProxyClusterPort         int64    `json:"ProxyClusterPort"`
	ProxyDataPort            int64    `json:"ProxyDataPort"`
	ProxyFilePort            int64    `json:"ProxyFilePort"`
	RelayDownloadPort        int64    `json:"RelayDownloadPort"`
	RelayCallbackPort        int64    `json:"RelayCallbackPort"`
	ProxyInstallOriginUnitID int64    `json:"ProxyInstallOriginUnitID"`
}

// ContextNodeInfo node info for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextNodeInfo struct {
	HostID   int64                  `json:"HostID"`
	TenantID string                 `json:"TenantID"`
	Static   ContextNodeInfoStatic  `json:"Static"`
	Dynamic  ContextNodeInfoDynamic `json:"Dynamic"`
}

// ContextNodeTopo host set/module relation for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextNodeTopo struct {
	SetID    int64 `json:"SetID"`
	ModuleID int64 `json:"ModuleID"`
}

// ContextTopoRelation matched scope topo relation for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextTopoRelation struct {
	TopoObjID  string `json:"TopoObjID"`
	TopoInstID int64  `json:"TopoInstID"`
}

// ContextScopeInfo scope info for render context. Instance-granularity identity is carried by
// NodeInfo/ServiceInfo, so only the matched topo relations are exposed here.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextScopeInfo struct {
	TopoRelations []ContextTopoRelation `json:"TopoRelations"`
}

// ContextServiceInfo service instance info for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextServiceInfo struct {
	ID                int64             `json:"ID"`
	Name              string            `json:"Name"`
	Labels            map[string]string `json:"Labels"`
	BizID             int64             `json:"BizID"`
	HostID            int64             `json:"HostID"`
	ModuleID          int64             `json:"ModuleID"`
	ServiceTemplateID int64             `json:"ServiceTemplateID"`
	ServiceCategoryID int64             `json:"ServiceCategoryID"`
}

// ContextProcessBindInfo process bind info for render context.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextProcessBindInfo struct {
	Enable        bool   `json:"Enable"`
	IP            string `json:"IP"`
	Port          string `json:"Port"`
	Protocol      string `json:"Protocol"`
	TemplateRowID int64  `json:"TemplateRowID"`
}

// ContextProcess process info for render context. ServiceInstanceID/HostID/ProcessTemplateID
// carry the relation fields for host-granularity processes.
// Use PascalCase to cure the struct field names to be compatible with Go template rendering.
type ContextProcess struct {
	AutoStart         bool                     `json:"AutoStart"`
	BizID             int64                    `json:"BizID"`
	FuncName          string                   `json:"FuncName"`
	ProcessID         int64                    `json:"ProcessID"`
	ProcessName       string                   `json:"ProcessName"`
	StartParamRegex   string                   `json:"StartParamRegex"`
	SupplierAccount   string                   `json:"SupplierAccount"`
	CreateTime        time.Time                `json:"CreateTime"`
	LastTime          time.Time                `json:"LastTime"`
	Description       string                   `json:"Description"`
	FaceStopCmd       string                   `json:"FaceStopCmd"`
	PidFile           string                   `json:"PidFile"`
	Priority          int64                    `json:"Priority"`
	ProcNum           int64                    `json:"ProcNum"`
	ReloadCmd         string                   `json:"ReloadCmd"`
	RestartCmd        string                   `json:"RestartCmd"`
	StartCmd          string                   `json:"StartCmd"`
	StopCmd           string                   `json:"StopCmd"`
	Timeout           int64                    `json:"Timeout"`
	User              string                   `json:"User"`
	WorkPath          string                   `json:"WorkPath"`
	CreateAt          string                   `json:"CreateAt"`
	CreateBy          string                   `json:"CreateBy"`
	UpdateAt          string                   `json:"UpdateAt"`
	UpdateBy          string                   `json:"UpdateBy"`
	BindInfo          []ContextProcessBindInfo `json:"BindInfo"`
	ServiceInstanceID int64                    `json:"ServiceInstanceID"`
	HostID            int64                    `json:"HostID"`
	ProcessTemplateID int64                    `json:"ProcessTemplateID"`
}

func convertHostTypeToContextNodeInfo(hostInfo *types.Host, bizName, networkAreaName string) ContextNodeInfo {
	proxyTags := make([]string, 0, len(hostInfo.Dynamic.ProxyTags))
	for _, tag := range hostInfo.Dynamic.ProxyTags {
		proxyTags = append(proxyTags, string(tag))
	}

	topo := make([]ContextNodeTopo, 0, len(hostInfo.Static.Topo))
	for _, hostTopo := range hostInfo.Static.Topo {
		if hostTopo == nil {
			continue
		}
		topo = append(topo, ContextNodeTopo{SetID: hostTopo.SetID, ModuleID: hostTopo.ModuleID})
	}

	return ContextNodeInfo{
		HostID:   hostInfo.HostID,
		TenantID: hostInfo.TenantID,
		Static: ContextNodeInfoStatic{
			BizID:           hostInfo.Static.BizID,
			NetworkAreaID:   hostInfo.Static.NetworkAreaID,
			ZoneID:          hostInfo.Static.ZoneID,
			CityID:          hostInfo.Static.CityID,
			HostName:        hostInfo.Static.HostName,
			DeptName:        hostInfo.Static.DeptName,
			InnerIPList:     hostInfo.Static.InnerIPList,
			InnerIPV6List:   hostInfo.Static.InnerIPV6List,
			OuterIPList:     hostInfo.Static.OuterIPList,
			OuterIPV6List:   hostInfo.Static.OuterIPV6List,
			Operator:        hostInfo.Static.Operator,
			Mac:             hostInfo.Static.Mac,
			OSTypeCCID:      hostInfo.Static.OSTypeCCID,
			OSType:          hostInfo.Static.OSType,
			Arch:            hostInfo.Static.Arch,
			Addressing:      string(hostInfo.Static.Addressing),
			CPUNum:          hostInfo.Static.CPUNum,
			MemCap:          hostInfo.Static.MemCap,
			BizName:         bizName,
			NetworkAreaName: networkAreaName,
			Topo:            topo,
		},
		Dynamic: ContextNodeInfoDynamic{
			NodeRole:                 string(hostInfo.Dynamic.NodeRole),
			NodeStatus:               string(hostInfo.Dynamic.NodeStatus),
			NodeVersion:              hostInfo.Dynamic.NodeVersion,
			NodeGeneration:           int64(hostInfo.Dynamic.NodeGeneration),
			NodeCPUArch:              hostInfo.Dynamic.NodeCPUArch.String(),
			NodeOsType:               hostInfo.Dynamic.NodeOsType.String(),
			AgentID:                  hostInfo.Static.SyncedAgentID,
			NetworkUnitID:            hostInfo.Dynamic.NetworkUnitID,
			LoginUser:                hostInfo.Dynamic.LoginUser,
			LoginIP:                  hostInfo.Dynamic.LoginIP,
			LoginMode:                string(hostInfo.Dynamic.LoginMode),
			ExportIP:                 hostInfo.Dynamic.ExportIP,
			ExportIPV6:               hostInfo.Dynamic.ExportIPV6,
			AdvertiseIP:              hostInfo.Dynamic.AdvertiseIP,
			AdvertiseIPV6:            hostInfo.Dynamic.AdvertiseIPV6,
			ProxyAccessDisabled:      hostInfo.Dynamic.ProxyAccessDisabled,
			ProxyTags:                proxyTags,
			ProxyClusterPort:         hostInfo.Dynamic.ProxyClusterPort,
			ProxyDataPort:            hostInfo.Dynamic.ProxyDataPort,
			ProxyFilePort:            hostInfo.Dynamic.ProxyFilePort,
			RelayDownloadPort:        hostInfo.Dynamic.RelayDownloadPort,
			RelayCallbackPort:        hostInfo.Dynamic.RelayCallbackPort,
			ProxyInstallOriginUnitID: hostInfo.Dynamic.ProxyInstallOriginUnitID,
		},
	}
}

func convertProcessToContextProcess(process types.ServiceInstanceProcess, serviceInstanceID, hostID int64) ContextProcess {
	return ContextProcess{
		AutoStart:       process.AutoStart,
		BizID:           process.BizID,
		FuncName:        process.FuncName,
		ProcessID:       process.ProcessID,
		ProcessName:     process.ProcessName,
		StartParamRegex: process.StartParamRegex,
		SupplierAccount: process.SupplierAccount,
		CreateTime:      process.CreateTime,
		LastTime:        process.LastTime,
		Description:     process.Description,
		FaceStopCmd:     process.FaceStopCmd,
		PidFile:         process.PidFile,
		Priority:        process.Priority,
		ProcNum:         process.ProcNum,
		ReloadCmd:       process.ReloadCmd,
		RestartCmd:      process.RestartCmd,
		StartCmd:        process.StartCmd,
		StopCmd:         process.StopCmd,
		Timeout:         process.Timeout,
		User:            process.User,
		WorkPath:        process.WorkPath,
		CreateAt:        process.CreateAt,
		CreateBy:        process.CreateBy,
		UpdateAt:        process.UpdateAt,
		UpdateBy:        process.UpdateBy,
		BindInfo: conv.SliceToSlice(process.BindInfo, func(info types.ServiceInstanceProcessBindInfo) ContextProcessBindInfo {
			return ContextProcessBindInfo{
				Enable:        info.Enable,
				IP:            info.IP,
				Port:          info.Port,
				Protocol:      info.Protocol,
				TemplateRowID: info.TemplateRowID,
			}
		}),
		ServiceInstanceID: serviceInstanceID,
		HostID:            hostID,
		ProcessTemplateID: process.ProcessTemplateID,
	}
}

// templatesReferenceServiceProcessInfo reports whether any config template references the GoTemplate
// ServiceProcessInfo context, mirroring the jinja lazy process query gate.
func templatesReferenceServiceProcessInfo(templates []types.PluginPkgConfigTemplate) bool {
	for _, template := range templates {
		if strings.Contains(template.SourceContent, "ServiceProcessInfo") {
			return true
		}
	}

	return false
}

// BuildGoTemplateContext builds the full GoTemplate render context. It provides the same content
// as the Jinja2 context with an independent PascalCase structure.
// nolint: funlen
func BuildGoTemplateContext(
	nCtx contextx.IContext, source *RenderContextSource,
	deployInfo *types.PluginDeploymentInfo, runtimeHost *types.Host,
	release *types.ReleasePlugin,
) (map[string]any, error) {

	hostInfo := configSourceHostOf(deployInfo, runtimeHost)
	networkArea, err := source.NetworkArea(nCtx, hostInfo.Static.NetworkAreaID)
	if err != nil {
		return nil, err
	}
	bizName, err := source.BizName(nCtx, hostInfo.Static.BizID)
	if err != nil {
		return nil, err
	}

	pluginInfo := ContextPluginInfo{
		Name:          deployInfo.Process.PluginName,
		LogPath:       deployInfo.BaseRuntime.LogDir,
		DataPath:      deployInfo.BaseRuntime.DataDir,
		PidPath:       deployInfo.BaseRuntime.RunDir,
		SetupPath:     deployInfo.BaseRuntime.PluginHomeDir,
		ConfigPath:    deployInfo.BaseRuntime.ConfigDir,
		SubConfigPath: deployInfo.BaseRuntime.SubConfigDir,
		HostIDPath:    deployInfo.BaseRuntime.HostIDPath,
		PluginIPC:     deployInfo.BaseRuntime.PluginIPC,
		DataIPC:       deployInfo.BaseRuntime.DataIPC,
		AgentDir:      deployInfo.BaseRuntime.GSEHomeDir,
		GroupID:       deployInfo.Process.PluginGroup,
		IsMultiTenant: tenant.GetMode() == tenant.ModeMultiple,
		BindIP:        deployInfo.Process.BindIP,
		BindPort:      deployInfo.Process.BindPort,
		PortRange:     string(release.BindAddressAllocated.BindPortAvailableRange),
		DeployEnv:     system.GetEnv(),
		StartCmd:      deployInfo.Process.Controller.StartCmd,
		StopCmd:       deployInfo.Process.Controller.StopCmd,
		RestartCmd:    deployInfo.Process.Controller.RestartCmd,
		ReloadCmd:     deployInfo.Process.Controller.ReloadCmd,
		KillCmd:       deployInfo.Process.Controller.KillCmd,
		VersionCmd:    deployInfo.Process.Controller.VersionCmd,
		HealthCmd:     deployInfo.Process.Controller.HealthCmd,
		DebugCmd:      deployInfo.Process.Controller.DebugCmd,
		ProcessName:   deployInfo.Process.Identity.Name,
		OS:            deployInfo.Process.Platform.OS.String(),
	}

	preDefinitionConstants := ContextPreDefinitionConstants{
		Unique: deployInfo.BaseRuntime.PluginCommonConstants,
		Global: deployInfo.BaseRuntime.GlobalCommonConstants,
	}

	nodeInfo := convertHostTypeToContextNodeInfo(hostInfo, bizName, networkArea.Name)

	configSource := deployInfo.ConfigSource
	scopeInfo := ContextScopeInfo{
		TopoRelations: conv.SliceToSlice(configSource.MatchedTopoRelations, func(relation types.TargetMatchedTopoRelation) ContextTopoRelation {
			return ContextTopoRelation{TopoObjID: relation.TopoObjID, TopoInstID: relation.TopoInstID}
		}),
	}

	var serviceInfoContext any
	processes := make([]ContextProcess, 0)
	if configSource.ServiceInstance.ID > 0 {
		serviceInfoContext = conv.StructToMapIgnoreError(ContextServiceInfo{
			ID:                configSource.ServiceInstance.ID,
			Name:              configSource.ServiceInstance.Name,
			Labels:            configSource.ServiceInstance.Labels,
			BizID:             configSource.ServiceInstance.BizID,
			HostID:            configSource.ServiceInstance.HostID,
			ModuleID:          configSource.ServiceInstance.ModuleID,
			ServiceTemplateID: configSource.ServiceInstance.ServiceTemplateID,
			ServiceCategoryID: configSource.ServiceInstance.ServiceCategoryID,
		})
		for _, process := range configSource.ServiceInstance.Processes {
			processes = append(processes, convertProcessToContextProcess(process, 0, 0))
		}
	} else if templatesReferenceServiceProcessInfo(release.ConfigTemplates) {
		instances, err := source.HostProcesses(nCtx, hostInfo.Static.BizID, hostInfo.HostID)
		if err != nil {
			return nil, err
		}
		for _, instance := range instances {
			if instance == nil {
				continue
			}
			for _, process := range instance.Processes {
				processes = append(processes, convertProcessToContextProcess(process, instance.ID, instance.HostID))
			}
		}
	}
	// notice: sort for deterministic rendering so the config content stays stable across renders.
	sort.Slice(processes, func(i, j int) bool {
		if processes[i].ProcessName != processes[j].ProcessName {
			return processes[i].ProcessName < processes[j].ProcessName
		}

		return processes[i].ProcessID < processes[j].ProcessID
	})
	serviceProcessInfo := make([]map[string]any, 0, len(processes))
	for _, process := range processes {
		serviceProcessInfo = append(serviceProcessInfo, conv.StructToMapIgnoreError(process))
	}

	return map[string]any{
		GoTemplateKeyPluginInfo:             conv.StructToMapIgnoreError(pluginInfo),
		GoTemplateKeyNodeInfo:               conv.StructToMapIgnoreError(nodeInfo),
		GoTemplateKeyPreDefinitionConstants: conv.StructToMapIgnoreError(preDefinitionConstants),
		GoTemplateKeyScopeInfo:              conv.StructToMapIgnoreError(scopeInfo),
		GoTemplateKeyServiceInfo:            serviceInfoContext,
		GoTemplateKeyServiceProcessInfo:     serviceProcessInfo,
	}, nil
}
