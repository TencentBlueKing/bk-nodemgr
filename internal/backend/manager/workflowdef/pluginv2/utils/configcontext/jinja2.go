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
	"net"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Jinja2 top-level render context keys, reserved against custom context keys.
const (
	Jinja2KeyPluginPath   = "plugin_path"
	Jinja2KeyNodeMan      = "nodeman"
	Jinja2KeyCmdbInstance = "cmdb_instance"
	Jinja2KeyTarget       = "target"
	Jinja2KeyControlInfo  = "control_info"
)

// Jinja2 render context keys.
const (
	keyNodeManHost   = "host"
	keyIsMultiTenant = "is_multi_tenant"
	keyConstants     = "constants"
	keyGlobal        = "global"

	keyBkHostID  = "bk_host_id"
	keyOsType    = "os_type"
	keyCPUArch   = "cpu_arch"
	keyInnerIP   = "inner_ip"
	keyOuterIP   = "outer_ip"
	keyInnerIPv6 = "inner_ip_v6"
	keyOuterIPv6 = "outer_ip_v6"
	keyLoginIP   = "login_ip"

	keyBkBizID           = "bk_biz_id"
	keyBkBizName         = "bk_biz_name"
	keyBkHostName        = "bk_host_name"
	keyBkAddressing      = "bk_addressing"
	keyBkCloudID         = "bk_cloud_id"
	keyBkCloudName       = "bk_cloud_name"
	keyBkHostInnerIP     = "bk_host_innerip"
	keyBkHostOuterIP     = "bk_host_outerip"
	keyBkHostInnerIPv6   = "bk_host_innerip_v6"
	keyBkHostOuterIPv6   = "bk_host_outerip_v6"
	keyBkOSType          = "bk_os_type"
	keyBkAgentID         = "bk_agent_id"
	keyBkCPUArchitecture = "bk_cpu_architecture"
	keyBkCPU             = "bk_cpu"
	keyBkMem             = "bk_mem"
	keyUserName          = "username"
	keyAccount           = "account"
	keyAuthType          = "auth_type"
	keyHostNodeType      = "host_node_type"
	keyRelations         = "relations"
	keyModule            = "module"
	keyBkSetID           = "bk_set_id"
	keyBkModuleID        = "bk_module_id"

	keyService           = "service"
	keyScope             = "scope"
	keyProcess           = "process"
	keyID                = "id"
	keyName              = "name"
	keyLabels            = "labels"
	keyServiceTemplateID = "service_template_id"
	keyServiceCategoryID = "service_category_id"
	keyServiceInstanceID = "service_instance_id"
	keyProcessTemplateID = "process_template_id"
	keyBkObjID           = "bk_obj_id"
	keyBkInstID          = "bk_inst_id"
	keyIP                = "ip"

	keyAutoStart         = "auto_start"
	keyBkFuncName        = "bk_func_name"
	keyBkProcessID       = "bk_process_id"
	keyBkProcessName     = "bk_process_name"
	keyBkStartParamRegex = "bk_start_param_regex"
	keyBkSupplierAccount = "bk_supplier_account"
	keyCreateTime        = "create_time"
	keyLastTime          = "last_time"
	keyDescription       = "description"
	keyFaceStopCmd       = "face_stop_cmd"
	keyPidFile           = "pid_file"
	keyPriority          = "priority"
	keyProcNum           = "proc_num"
	keyReloadCmd         = "reload_cmd"
	keyRestartCmd        = "restart_cmd"
	keyStartCmd          = "start_cmd"
	keyStopCmd           = "stop_cmd"
	keyTimeout           = "timeout"
	keyUser              = "user"
	keyWorkPath          = "work_path"
	keyBkCreatedAt       = "bk_created_at"
	keyBkCreatedBy       = "bk_created_by"
	keyBkUpdatedAt       = "bk_updated_at"
	keyBkUpdatedBy       = "bk_updated_by"
	keyBindInfo          = "bind_info"
	keyEnable            = "enable"
	keyPort              = "port"
	keyProtocol          = "protocol"
	keyTemplateRowID     = "template_row_id"

	keyLogPath       = "log_path"
	keyDataPath      = "data_path"
	keyPidPath       = "pid_path"
	keySetupPath     = "setup_path"
	keyEndpoint      = "endpoint"
	keyHostID        = "host_id"
	keySubConfigPath = "subconfig_path"
)

// control_info render context keys. Keys shared with the Jinja2 sub-builders (module, commands,
// paths) are reused from the render keys above.
const (
	keyPluginIPC    = "pluginipc"
	keyDataIPC      = "dataipc"
	keyGSEAgentHome = "gse_agent_home"
	keyListenIP     = "listen_ip"
	keyListenPort   = "listen_port"
	keyGroupID      = "group_id"
	keyProject      = "project"
	keyInstallPath  = "install_path"
	keyKillCmd      = "kill_cmd"
	keyVersionCmd   = "version_cmd"
	keyHealthCmd    = "health_cmd"
	keyDebugCmd     = "debug_cmd"
	keyOS           = "os"
	keyProcessName  = "process_name"
	keyPortRange    = "port_range"

	controlInfoModuleGSEPlugin = "gse_plugin"
)

// Jinja2SystemContext assembles the top-level jinja2 render context.
func Jinja2SystemContext(pluginPath, nodeManInfo, cmdbInstance, controlInfo map[string]any) map[string]any {
	return map[string]any{
		Jinja2KeyPluginPath:   pluginPath,
		Jinja2KeyNodeMan:      nodeManInfo,
		Jinja2KeyCmdbInstance: cmdbInstance,
		Jinja2KeyTarget:       cmdbInstance,
		Jinja2KeyControlInfo:  controlInfo,
	}
}

// Jinja2NodeManInfo builds the nodeman render context from the runtime host and plugin constants.
func Jinja2NodeManInfo(runtimeHost *types.Host, pluginConstants, globalConstants map[string]any) map[string]any {
	constants := make(map[string]any, len(pluginConstants)+1)
	for key, value := range pluginConstants {
		constants[key] = value
	}
	constants[keyGlobal] = globalConstants

	return map[string]any{
		keyNodeManHost: map[string]any{
			keyBkHostID:  runtimeHost.HostID,
			keyOsType:    runtimeHost.Static.OSType,
			keyCPUArch:   runtimeHost.Static.Arch,
			keyInnerIP:   strings.Join(runtimeHost.Static.InnerIPList, types.IPSeparator),
			keyOuterIP:   strings.Join(runtimeHost.Static.OuterIPList, types.IPSeparator),
			keyInnerIPv6: strings.Join(runtimeHost.Static.InnerIPV6List, types.IPSeparator),
			keyOuterIPv6: strings.Join(runtimeHost.Static.OuterIPV6List, types.IPSeparator),
			keyLoginIP:   runtimeHost.Dynamic.LoginIP,
		},
		keyIsMultiTenant: conv.ToStringDefault(tenant.GetMode() == tenant.ModeMultiple, "false"),
		keyConstants:     constants,
	}
}

// Jinja2CmdbInstance builds the cmdb_instance render context. hostProcessInstances is non-nil
// only when the caller performed the host-granularity process query.
func Jinja2CmdbInstance(
	configSource types.Target,
	host *types.Host,
	networkAreaName string,
	bizName string,
	hostProcessInstances []*types.ServiceInstance,
) map[string]any {

	processContext := Jinja2ServiceProcessContext(configSource.ServiceInstance.Processes)
	if configSource.ServiceInstance.ID == 0 && hostProcessInstances != nil {
		processContext = Jinja2HostProcessContext(hostProcessInstances)
	}

	cmdbInstance := map[string]any{
		keyNodeManHost: Jinja2HostContext(host, networkAreaName, bizName),
		keyScope:       Jinja2ScopeContext(configSource, host),
		keyProcess:     processContext,
		// notice: keep the service key present with a None-equivalent value when absent,
		// matching the bk-nodeman service=None fallback so templates can check it safely.
		keyService: nil,
	}
	if configSource.ServiceInstance.ID > 0 {
		cmdbInstance[keyService] = Jinja2ServiceContext(configSource.ServiceInstance)
	}

	return cmdbInstance
}

// Jinja2HostContext builds the cmdb_instance.host render context.
func Jinja2HostContext(host *types.Host, networkAreaName, bizName string) map[string]any {
	relations := make([]map[string]any, 0, len(host.Static.Topo))
	moduleIDs := make([]int64, 0, len(host.Static.Topo))
	seenModuleID := make(map[int64]struct{}, len(host.Static.Topo))
	for _, topo := range host.Static.Topo {
		if topo == nil {
			continue
		}
		// notice: bk-nodeman relations also carry set/module names, which the local host
		// record does not store; only the IDs are rendered.
		relations = append(relations, map[string]any{
			keyBkSetID:    topo.SetID,
			keyBkModuleID: topo.ModuleID,
		})
		if _, ok := seenModuleID[topo.ModuleID]; !ok {
			seenModuleID[topo.ModuleID] = struct{}{}
			moduleIDs = append(moduleIDs, topo.ModuleID)
		}
	}

	return map[string]any{
		keyBkBizID:           host.Static.BizID,
		keyBkBizName:         bizName,
		keyBkHostID:          host.HostID,
		keyOsType:            host.Static.OSType,
		keyBkOSType:          host.Static.OSTypeCCID,
		keyBkAgentID:         host.Static.SyncedAgentID,
		keyBkCloudID:         host.Static.NetworkAreaID,
		keyBkCloudName:       networkAreaName,
		keyBkHostName:        host.Static.HostName,
		keyBkAddressing:      host.Static.Addressing,
		keyBkHostInnerIP:     strings.Join(host.Static.InnerIPList, types.IPSeparator),
		keyBkHostOuterIP:     strings.Join(host.Static.OuterIPList, types.IPSeparator),
		keyBkHostInnerIPv6:   strings.Join(host.Static.InnerIPV6List, types.IPSeparator),
		keyBkHostOuterIPv6:   strings.Join(host.Static.OuterIPV6List, types.IPSeparator),
		keyBkCPUArchitecture: host.Static.Arch,
		keyBkCPU:             host.Static.CPUNum,
		keyBkMem:             host.Static.MemCap,
		keyUserName:          host.Static.Operator,
		// TODO: the account may not be the operate user, since the operate user is SYSTEM
		// by default, but in some plugin cases the account should be Administrator.
		keyAccount:      host.Dynamic.LoginUser,
		keyAuthType:     strings.ToUpper(string(host.Dynamic.LoginMode)),
		keyHostNodeType: strings.ToUpper(string(host.Dynamic.NodeRole)),
		keyRelations:    relations,
		keyModule:       moduleIDs,
	}
}

// Jinja2ScopeContext shapes the persisted config source into cmdb_instance.scope nodes.
// When no topo relation is matched, it falls back to the bk-nodeman instance form so templates
// keep working for instance-granularity deployments.
func Jinja2ScopeContext(configSource types.Target, host *types.Host) []map[string]any {
	if len(configSource.MatchedTopoRelations) > 0 {
		return conv.SliceToSlice(configSource.MatchedTopoRelations, func(relation types.TargetMatchedTopoRelation) map[string]any {
			return map[string]any{
				keyBkObjID:  relation.TopoObjID,
				keyBkInstID: relation.TopoInstID,
			}
		})
	}
	if configSource.ServiceInstance.ID > 0 {
		return []map[string]any{{keyServiceInstanceID: configSource.ServiceInstance.ID}}
	}

	return []map[string]any{{
		keyIP:        strings.Join(host.Static.InnerIPList, types.IPSeparator),
		keyBkCloudID: host.Static.NetworkAreaID,
	}}
}

// Jinja2ServiceContext builds the cmdb_instance.service render context.
func Jinja2ServiceContext(serviceInstance types.ServiceInstance) map[string]any {
	return map[string]any{
		keyID:                serviceInstance.ID,
		keyName:              serviceInstance.Name,
		keyLabels:            serviceInstance.Labels,
		keyProcess:           Jinja2ServiceProcessContext(serviceInstance.Processes),
		keyBkBizID:           serviceInstance.BizID,
		keyBkHostID:          serviceInstance.HostID,
		keyBkModuleID:        serviceInstance.ModuleID,
		keyServiceTemplateID: serviceInstance.ServiceTemplateID,
		keyServiceCategoryID: serviceInstance.ServiceCategoryID,
	}
}

// Jinja2ServiceProcessContext renders service-instance processes keyed by process name.
func Jinja2ServiceProcessContext(processes map[string]types.ServiceInstanceProcess) map[string]any {
	renderProcesses := make(map[string]any, len(processes))
	for name, process := range processes {
		renderProcesses[name] = jinja2ProcessContext(process)
	}

	return renderProcesses
}

// Jinja2HostProcessContext renders host processes keyed by bk_func_name with the relation fields
// merged in, mirroring bk-nodeman get_process_by_biz_id; the last process wins on name collision.
func Jinja2HostProcessContext(instances []*types.ServiceInstance) map[string]any {
	renderProcesses := make(map[string]any)
	for _, instance := range instances {
		if instance == nil {
			continue
		}
		for _, process := range instance.Processes {
			processContext := jinja2ProcessContext(process)
			processContext[keyServiceInstanceID] = instance.ID
			processContext[keyBkHostID] = instance.HostID
			processContext[keyProcessTemplateID] = process.ProcessTemplateID
			renderProcesses[process.FuncName] = processContext
		}
	}

	return renderProcesses
}

func jinja2ProcessContext(process types.ServiceInstanceProcess) map[string]any {
	return map[string]any{
		keyAutoStart:         process.AutoStart,
		keyBkBizID:           process.BizID,
		keyBkFuncName:        process.FuncName,
		keyBkProcessID:       process.ProcessID,
		keyBkProcessName:     process.ProcessName,
		keyBkStartParamRegex: process.StartParamRegex,
		keyBkSupplierAccount: process.SupplierAccount,
		keyCreateTime:        process.CreateTime,
		keyLastTime:          process.LastTime,
		keyDescription:       process.Description,
		keyFaceStopCmd:       process.FaceStopCmd,
		keyPidFile:           process.PidFile,
		keyPriority:          process.Priority,
		keyProcNum:           process.ProcNum,
		keyReloadCmd:         process.ReloadCmd,
		keyRestartCmd:        process.RestartCmd,
		keyStartCmd:          process.StartCmd,
		keyStopCmd:           process.StopCmd,
		keyTimeout:           process.Timeout,
		keyUser:              process.User,
		keyWorkPath:          process.WorkPath,
		keyBkCreatedAt:       process.CreateAt,
		keyBkCreatedBy:       process.CreateBy,
		keyBkUpdatedAt:       process.UpdateAt,
		keyBkUpdatedBy:       process.UpdateBy,
		keyBindInfo:          jinja2ProcessBindInfoContext(process.BindInfo),
	}
}

func jinja2ProcessBindInfoContext(bindInfo []types.ServiceInstanceProcessBindInfo) []map[string]any {
	return conv.SliceToSlice(bindInfo, func(info types.ServiceInstanceProcessBindInfo) map[string]any {
		return map[string]any{
			keyEnable:        info.Enable,
			keyIP:            info.IP,
			keyPort:          info.Port,
			keyProtocol:      info.Protocol,
			keyTemplateRowID: info.TemplateRowID,
		}
	})
}

// Jinja2PluginPath builds the plugin_path render context.
func Jinja2PluginPath(baseRuntime types.PluginDeploymentBaseRuntime, dataEndpoint string) map[string]any {
	return map[string]any{
		keyLogPath:       baseRuntime.LogDir,
		keyDataPath:      baseRuntime.DataDir,
		keyPidPath:       baseRuntime.RunDir,
		keySetupPath:     baseRuntime.PluginHomeDir,
		keyEndpoint:      dataEndpoint,
		keyHostID:        baseRuntime.HostIDPath,
		keySubConfigPath: baseRuntime.SubConfigDir,
	}
}

// Jinja2IPCEndpoint renders the IPC endpoint, adapting to the windows loopback form.
func Jinja2IPCEndpoint(osType criteria.OSType, ipc string, innerIPs, innerIPv6s []string) string {
	if osType != criteria.OSWindows {
		return ipc
	}

	host := "127.0.0.1"
	if len(innerIPs) == 0 && len(innerIPv6s) > 0 {
		host = "::1"
	}

	return net.JoinHostPort(host, ipc)
}

// TemplatesReferenceProcess reports whether any config template references the process context,
// mirroring the bk-nodeman lazy process query gate.
func TemplatesReferenceProcess(templates []types.PluginPkgConfigTemplate) bool {
	for _, template := range templates {
		if strings.Contains(template.SourceContent, "cmdb_instance.process") ||
			strings.Contains(template.SourceContent, "target.process") {

			return true
		}
	}

	return false
}

// BuildJinja2Context builds the full Jinja2 render context, including control_info.
// nolint: funlen
func BuildJinja2Context(
	nCtx contextx.IContext, source *RenderContextSource,
	deployInfo *types.PluginDeploymentInfo, runtimeHost *types.Host,
	release *types.ReleasePlugin,
) (map[string]any, error) {

	configSourceHost := configSourceHostOf(deployInfo, runtimeHost)
	networkArea, err := source.NetworkArea(nCtx, configSourceHost.Static.NetworkAreaID)
	if err != nil {
		return nil, err
	}
	bizName, err := source.BizName(nCtx, configSourceHost.Static.BizID)
	if err != nil {
		return nil, err
	}

	var hostProcessInstances []*types.ServiceInstance
	if deployInfo.ConfigSource.ServiceInstance.ID == 0 && TemplatesReferenceProcess(release.ConfigTemplates) {
		hostProcessInstances, err = source.HostProcesses(nCtx, configSourceHost.Static.BizID, configSourceHost.HostID)
		if err != nil {
			return nil, err
		}
	}

	cmdbInstance := Jinja2CmdbInstance(deployInfo.ConfigSource, configSourceHost, networkArea.Name, bizName, hostProcessInstances)
	nodeManInfo := Jinja2NodeManInfo(runtimeHost, deployInfo.BaseRuntime.PluginCommonConstants, deployInfo.BaseRuntime.GlobalCommonConstants)

	dataEndpoint := Jinja2IPCEndpoint(
		deployInfo.Process.Platform.OS,
		deployInfo.BaseRuntime.DataIPC,
		runtimeHost.Static.InnerIPList,
		runtimeHost.Static.InnerIPV6List,
	)
	pluginEndpoint := Jinja2IPCEndpoint(
		deployInfo.Process.Platform.OS,
		deployInfo.BaseRuntime.PluginIPC,
		runtimeHost.Static.InnerIPList,
		runtimeHost.Static.InnerIPV6List,
	)
	pluginPath := Jinja2PluginPath(deployInfo.BaseRuntime, dataEndpoint)

	controlInfo := map[string]any{
		keyPluginIPC:    pluginEndpoint,
		keyDataIPC:      dataEndpoint,
		keyModule:       controlInfoModuleGSEPlugin,
		keyProject:      deployInfo.Process.PluginPkgName,
		keyInstallPath:  deployInfo.BaseRuntime.GSEHomeDir,
		keyStartCmd:     deployInfo.Process.Controller.StartCmd,
		keyStopCmd:      deployInfo.Process.Controller.StopCmd,
		keyRestartCmd:   deployInfo.Process.Controller.RestartCmd,
		keyReloadCmd:    deployInfo.Process.Controller.ReloadCmd,
		keyKillCmd:      deployInfo.Process.Controller.KillCmd,
		keyVersionCmd:   deployInfo.Process.Controller.VersionCmd,
		keyHealthCmd:    deployInfo.Process.Controller.HealthCmd,
		keyDebugCmd:     deployInfo.Process.Controller.DebugCmd,
		keyOS:           deployInfo.Process.Platform.OS.String(),
		keyProcessName:  deployInfo.Process.Identity.Name,
		keyPortRange:    string(release.BindAddressAllocated.BindPortAvailableRange),
		keyGSEAgentHome: deployInfo.BaseRuntime.GSEHomeDir,
		keyGroupID:      deployInfo.Process.PluginGroup,
		keyLogPath:      deployInfo.BaseRuntime.LogDir,
		keyDataPath:     deployInfo.BaseRuntime.DataDir,
		keyPidPath:      deployInfo.BaseRuntime.RunDir,
		keySetupPath:    deployInfo.BaseRuntime.PluginHomeDir,
		keyListenIP:     deployInfo.Process.BindIP,
		keyListenPort:   deployInfo.Process.BindPort,
	}

	return Jinja2SystemContext(pluginPath, nodeManInfo, cmdbInstance, controlInfo), nil
}
