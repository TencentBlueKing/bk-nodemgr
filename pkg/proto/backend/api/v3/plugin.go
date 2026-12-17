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

package v3

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"google.golang.org/protobuf/types/known/structpb"
)

// Validate checks the plugin distinct request.
func (x *PluginDistinctReq) Validate() error { return nil }

// AutoConvert applies plugin distinct request defaults.
func (x *PluginDistinctReq) AutoConvert() {}

// ConvertDistinctFieldToTypes converts the selected plugin fields.
func (x *PluginDistinctReq) ConvertDistinctFieldToTypes() types.PluginDistinctRequest {
	if x.GetDistinctField() == nil {
		return types.PluginDistinctRequest{Group: true}
	}
	return types.PluginDistinctRequest{Group: x.GetDistinctField().GetGroup()}
}

// ConvertDistinctFieldFromTypes converts the selected plugin fields from domain types.
func (x *PluginDistinctReq) ConvertDistinctFieldFromTypes(request types.PluginDistinctRequest) {
	x.DistinctField = &PluginDistinctReq_DistinctField{Group: request.Group}
}

// ConvertConditionsToTypes converts plugin filter conditions.
func (x *PluginDistinctReq) ConvertConditionsToTypes() *types.PluginCondition {
	return convertPluginConditionsToTypes(x.GetExactIncludeConditions(), x.GetFuzzyIncludeConditions())
}

// ConvertConditionsFromTypes converts plugin filter conditions from domain types.
func (x *PluginDistinctReq) ConvertConditionsFromTypes(condition *types.PluginCondition) {
	req := new(PluginListReq)
	req.ConvertConditionFromTypes(condition)
	x.ExactIncludeConditions = req.GetExactIncludeConditions()
	x.FuzzyIncludeConditions = req.GetFuzzyIncludeConditions()
}

// ConvertResultFromTypes converts the plugin distinct result.
func (x *PluginDistinctResp) ConvertResultFromTypes(result *types.PluginDistinctResult) {
	x.Data = &PluginDistinctResp_Data{Group: make([]string, 0)}
	if result != nil {
		x.Data.Group = append(x.Data.Group, result.Group...)
	}
}

// ConvertResultToTypes converts the plugin distinct response to domain types.
func (x *PluginDistinctResp) ConvertResultToTypes() *types.PluginDistinctResult {
	return &types.PluginDistinctResult{Group: x.GetData().GetGroup()}
}

// Validate checks the debug request body.
func (x *PluginStartDebugReq) Validate() error {
	if x.GetDebugInfo() == nil {
		return errors.New("debug_info can not be empty")
	}

	return x.GetDebugInfo().Validate()
}

// AutoConvert auto converts the debug request.
func (x *PluginStartDebugReq) AutoConvert() {}

// Validate checks the debug information.
func (x *PluginStartDebugReq_DebugInfo) Validate() error {
	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	if x.GetVersion() == "" {
		return errors.New("version can not be empty")
	}

	return nil
}

// AutoConvert auto converts the debug information.
func (x *PluginStartDebugReq_DebugInfo) AutoConvert() {}

// ConvertScopeToTypes converts the debug scope to domain types.
func (x *PluginStartDebugReq_DebugInfo) ConvertScopeToTypes() (*types.ScopeInstance, error) {
	scope := x.GetScope()
	if scope == nil {
		return nil, errors.New("scope can not be empty")
	}

	result := &types.ScopeInstance{
		Granularity: types.TargetGranularity(scope.GetGranularity()),
		BizID:       scope.GetBkBizId(),
		InstanceIDs: scope.GetInstanceIds(),
	}
	if err := result.Validate(); err != nil {
		return nil, err
	}

	return result, nil
}

// Validate checks the stop debug request body.
func (x *PluginStopDebugReq) Validate() error {
	if x.GetWorkflowId() == "" {
		return errors.New("workflow_id can not be empty")
	}

	return nil
}

// AutoConvert auto converts the stop debug request.
func (x *PluginStopDebugReq) AutoConvert() {}

// Validate check body.
func (x *PluginListReq) Validate() error {
	return nil
}

// AutoConvert auto convert.
func (x *PluginListReq) AutoConvert() {}

// ConvertConditionsToTypes converts conditions to types.
func (x *PluginListReq) ConvertConditionsToTypes() *types.PluginCondition {
	return convertPluginConditionsToTypes(x.GetExactIncludeConditions(), x.GetFuzzyIncludeConditions())
}

func convertPluginConditionsToTypes(
	exactCond *PluginListReq_ExactConditions, fuzzyCond *PluginListReq_FuzzyConditions) *types.PluginCondition {

	condition := &types.PluginCondition{}

	// exact conditions.
	if exactCond != nil {
		condition.ExactInclude = &types.PluginExactFields{
			Name:          exactCond.GetName(),
			Group:         exactCond.GetGroup(),
			VisibleBizIDs: exactCond.GetVisibleBizIds(),
		}
	}

	// fuzzy conditions.
	if fuzzyCond != nil {
		condition.FuzzyInclude = &types.PluginFuzzyFields{
			Name:    fuzzyCond.GetName(),
			PkgName: fuzzyCond.GetPkgName(),
		}
	}

	return condition
}

// ConvertConditionFromTypes converts condition from types.
func (x *PluginListReq) ConvertConditionFromTypes(condition *types.PluginCondition) {
	if condition == nil {
		return
	}

	// exact conditions.
	if condition.ExactInclude != nil {
		x.ExactIncludeConditions = &PluginListReq_ExactConditions{
			Name:          condition.ExactInclude.Name,
			Group:         condition.ExactInclude.Group,
			VisibleBizIds: condition.ExactInclude.VisibleBizIDs,
		}
	}

	// fuzzy conditions.
	if condition.FuzzyInclude != nil {
		x.FuzzyIncludeConditions = &PluginListReq_FuzzyConditions{
			Name:    condition.FuzzyInclude.Name,
			PkgName: condition.FuzzyInclude.PkgName,
		}
	}
}

const (
	// plugin list max limit
	maxPluginLimit = 500
)

// PageLimit returns page limit.
func (x *PluginListReq) PageLimit() int {
	return maxPluginLimit
}

// ConvertPageToTypes converts page to types.
func (x *PluginListReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage(), x.PageLimit())
}

// ConvertPluginFromTypes converts plugin from types.
func (x *PluginListResp) ConvertPluginFromTypes(total int64, plugins []*types.Plugin) {
	x.Data = &PluginListResp_Data{
		Total: total,
		Items: conv.SliceToSlice(plugins, func(plugin *types.Plugin) *PluginListResp_Plugin {
			item := newEmptyPlugin()
			*item.TenantId = plugin.TenantID
			*item.Name = plugin.Name
			*item.Group = plugin.Group
			*item.PkgName = plugin.PkgName
			*item.Memo = plugin.Memo

			return item
		}),
	}
}

func newEmptyPlugin() *PluginListResp_Plugin {
	return &PluginListResp_Plugin{
		TenantId: new(string),
		Name:     new(string),
		Group:    new(string),
		PkgName:  new(string),
		Memo:     new(string),
	}
}

// ConvertPluginToTypes converts plugin to types.
func (x *PluginListResp) ConvertPluginToTypes() ([]*types.Plugin, int64) {
	return conv.SliceToSlice(x.GetData().GetItems(), func(plugin *PluginListResp_Plugin) *types.Plugin {
		return &types.Plugin{
			TenantID: plugin.GetTenantId(),
			Name:     plugin.GetName(),
			Group:    plugin.GetGroup(),
			PkgName:  plugin.GetPkgName(),
			Memo:     plugin.GetMemo(),
		}
	}), x.GetData().GetTotal()
}

// Validate check body.
// nolint: protogetter
func (x *PluginUpgradeReq_UpgradeInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	if x.GetVersion() == "" {
		return errors.New("version can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginUpgradeReq_UpgradeInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginApplySubConfigReq_ApplySubConfigInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginApplySubConfigReq_ApplySubConfigInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginUninstallReq_UninstallInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginUninstallReq_UninstallInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginStartReq_StartInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStartReq_StartInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginRestartReq_RestartInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginRestartReq_RestartInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginStopReq_StopInfo) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStopReq_StopInfo) AutoConvert() {}

// Validate check body.
// nolint: protogetter
func (x *PluginMigrateFromV2Req_MigrateFromV2Info) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginMigrateFromV2Req_MigrateFromV2Info) AutoConvert() {}

// Validate check body.
func (x *PluginInstallReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for _, plugin := range plugins {
		if plugin.GetBkHostId() <= 0 {
			return errors.New("bk_host_id can not be negative")
		}

		if plugin.GetPluginName() == "" {
			return errors.New("plugin_name can not be empty")
		}

	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginInstallReq) AutoConvert() {}

// ConvertParamFromTypes converts param from types.
func (x *PluginInstallReq) ConvertParamFromTypes(installParam *types.PluginInstallParam) error {
	var err error
	x.Plugin, err = conv.SliceToSliceWithError(installParam.Plugins, func(param *types.PluginDeploymentParam) (*PluginInstallReq_InstallInfo, error) {
		item := &PluginInstallReq_InstallInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName
		item.Version = param.Version
		item.CustomConfigContext, err = structpb.NewStruct(param.CustomConfigContext)
		if err != nil {
			return nil, err
		}

		if param.CustomSpec != nil {
			item.CustomSpec = &PluginInstallReq_DeploymentSpec{}
			item.CustomSpec.Resource = &ProcessResource{
				CpuLimitPercent: &param.CustomSpec.Resource.CPULimitPercent,
				MemLimitPercent: &param.CustomSpec.Resource.MemLimitPercent,
			}

			restartType := param.CustomSpec.MonitorPolicy.RestartType.String()
			item.CustomSpec.MonitorPolicy = &ProcessMonitorPolicy{
				RestartType:           &restartType,
				StartCheckSeconds:     &param.CustomSpec.MonitorPolicy.StartCheckSecs,
				StopCheckSeconds:      &param.CustomSpec.MonitorPolicy.StopCheckSecs,
				OperateTimeoutSeconds: &param.CustomSpec.MonitorPolicy.OpTimeoutSecs,
			}
		}

		return item, nil
	})
	if err != nil {
		return err
	}

	return nil
}

// Validate checks the uniform plugin installation request.
func (x *PluginInstallUniformReq) Validate() error {
	if len(x.GetBkHostId()) == 0 {
		return errors.New("bk_host_id can not be empty")
	}
	for _, hostID := range x.GetBkHostId() {
		if hostID <= 0 {
			return errors.New("bk_host_id must contain only positive integers")
		}
	}
	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto converts the uniform plugin installation request.
func (x *PluginInstallUniformReq) AutoConvert() {}

// ConvertParamToTypesWithHostTopoMapping expands the shared installation parameters for each host.
func (x *PluginInstallUniformReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {

	return conv.SliceToSlice(x.GetBkHostId(), func(hostID int64) *types.PluginDeploymentParam {
		item := &PluginInstallReq_InstallInfo{
			BkHostId:            hostID,
			PluginName:          x.GetPluginName(),
			Version:             x.GetVersion(),
			CustomConfigContext: x.GetCustomConfigContext(),
			CustomSpec:          x.GetCustomSpec(),
		}
		return item.ConvertParamToTypesWithHostTopoMapping(hostTopoMapping)
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginInstallReq) ConvertParamToTypesWithHostTopoMapping(hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(proc *PluginInstallReq_InstallInfo) *types.PluginDeploymentParam {
		return proc.ConvertParamToTypesWithHostTopoMapping(hostTopoMapping)
	})
}

// ConvertParamToTypesWithHostTopoMapping converts one installation item to domain parameters.
func (proc *PluginInstallReq_InstallInfo) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) *types.PluginDeploymentParam {

	var customSpec *types.PluginSpec
	if proc.GetCustomSpec() != nil {
		customSpec = &types.PluginSpec{
			Resource: types.ProcessResource{
				CPULimitPercent: proc.GetCustomSpec().GetResource().GetCpuLimitPercent(),
				MemLimitPercent: proc.GetCustomSpec().GetResource().GetMemLimitPercent(),
			},
			MonitorPolicy: types.ProcessMonitorPolicy{
				RestartType:    types.ProcessRestartType(proc.GetCustomSpec().GetMonitorPolicy().GetRestartType()),
				StartCheckSecs: proc.GetCustomSpec().GetMonitorPolicy().GetStartCheckSeconds(),
				StopCheckSecs:  proc.GetCustomSpec().GetMonitorPolicy().GetStopCheckSeconds(),
				OpTimeoutSecs:  proc.GetCustomSpec().GetMonitorPolicy().GetOperateTimeoutSeconds(),
			},
		}
	}

	return &types.PluginDeploymentParam{
		HostID:              proc.GetBkHostId(),
		BizID:               hostTopoMapping[proc.GetBkHostId()].BizID,
		PluginName:          proc.GetPluginName(),
		Version:             proc.GetVersion(),
		CustomConfigContext: proc.GetCustomConfigContext().AsMap(),
		CustomSpec:          customSpec,
		// A v3 install renders the sub configs from scratch, so the installer must not restore the sub configs of a previous installation.
		RenewSubConfig: true,
	}
}

// GetHostIDs returns host ids.
func (x *PluginInstallReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginInstallReq_InstallInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginUpgradeReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginUpgradeReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginUpgradeReq) ConvertParamFromTypes(upgradeParam ...*types.PluginDeploymentParam) error {
	var err error
	x.Plugin, err = conv.SliceToSliceWithError(upgradeParam, func(param *types.PluginDeploymentParam) (*PluginUpgradeReq_UpgradeInfo, error) {
		item := &PluginUpgradeReq_UpgradeInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName
		item.Version = param.Version
		item.CustomConfigContext, err = structpb.NewStruct(param.CustomConfigContext)
		if err != nil {
			return nil, err
		}

		return item, nil
	})
	if err != nil {
		return err
	}

	return nil
}

// ConvertParamToTypes converts param to types.
func (x *PluginUpgradeReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginUpgradeReq_UpgradeInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:              plugin.GetBkHostId(),
			PluginName:          plugin.GetPluginName(),
			Version:             plugin.GetVersion(),
			CustomConfigContext: plugin.GetCustomConfigContext().AsMap(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginUpgradeReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {

	return conv.SliceToSlice(x.GetPlugin(), func(proc *PluginUpgradeReq_UpgradeInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:              proc.GetBkHostId(),
			BizID:               hostTopoMapping[proc.GetBkHostId()].BizID,
			PluginName:          proc.GetPluginName(),
			Version:             proc.GetVersion(),
			CustomConfigContext: proc.GetCustomConfigContext().AsMap(),
			// A v3 upgrade renders the sub configs from scratch, so the installer must not restore
			// the sub configs of the previous version.
			RenewSubConfig: true,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginUpgradeReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginUpgradeReq_UpgradeInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginUninstallReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginUninstallReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginUninstallReq) ConvertParamFromTypes(uninstallParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(uninstallParam, func(param *types.PluginDeploymentParam) *PluginUninstallReq_UninstallInfo {
		item := &PluginUninstallReq_UninstallInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginUninstallReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginUninstallReq_UninstallInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginUninstallReq) ConvertParamToTypesWithHostTopoMapping(hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginUninstallReq_UninstallInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:         plugin.GetBkHostId(),
			PluginName:     plugin.GetPluginName(),
			BizID:          hostTopoMapping[plugin.GetBkHostId()].BizID,
			RenewSubConfig: true,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginUninstallReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginUninstallReq_UninstallInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginListConfigFilesReq) Validate() error {
	if x.GetBkHostId() == 0 {
		return errors.New("bk_host_id can not be empty")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginListConfigFilesReq) AutoConvert() {}

// ConvertConfigFilesFromTypes converts plugin config files from types.
func (x *PluginListConfigFilesResp) ConvertConfigFilesFromTypes(configFiles []*types.ProcessConfig) error {
	var err error
	x.Data = &PluginListConfigFilesResp_Data{}
	x.Data.Items, err = conv.SliceToSliceWithError(configFiles, func(config *types.ProcessConfig) (*PluginListConfigFilesResp_ConfigFile, error) {
		item := &PluginListConfigFilesResp_ConfigFile{
			Name:         config.Name,
			FileName:     config.FileName,
			TemplateName: config.TemplateName,
			ProcessName:  config.ProcessName,
			BkHostId:     config.HostID,
			Set:          config.Set,
			IsMainConfig: config.IsMainConfig,
			Content:      config.Content,
			Md5:          config.MD5,
			FilePath:     config.FilePath,
		}
		if config.CustomConfigContext == nil {
			return item, nil
		}

		item.CustomConfigContext, err = structpb.NewStruct(config.CustomConfigContext)
		if err != nil {
			return nil, err
		}

		return item, nil
	})
	if err != nil {
		return err
	}

	return nil
}

// ConvertConfigFilesToTypes converts plugin config files to types.
func (x *PluginListConfigFilesResp) ConvertConfigFilesToTypes() []*types.ProcessConfig {
	return conv.SliceToSlice(x.GetData().GetItems(), func(item *PluginListConfigFilesResp_ConfigFile) *types.ProcessConfig {
		config := &types.ProcessConfig{
			Name:         item.GetName(),
			FileName:     item.GetFileName(),
			TemplateName: item.GetTemplateName(),
			ProcessName:  item.GetProcessName(),
			HostID:       item.GetBkHostId(),
			Set:          item.GetSet(),
			IsMainConfig: item.GetIsMainConfig(),
			Content:      item.GetContent(),
			MD5:          item.GetMd5(),
			FilePath:     item.GetFilePath(),
		}
		if item.GetCustomConfigContext() != nil {
			config.CustomConfigContext = item.GetCustomConfigContext().AsMap()
		}

		return config
	})
}

// Validate check body.
func (x *PluginApplySubConfigReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginApplySubConfigReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginApplySubConfigReq) ConvertParamFromTypes(installParam ...*types.PluginDeploymentParam) error {
	var err error
	x.Plugin, err = conv.SliceToSliceWithError(installParam, func(param *types.PluginDeploymentParam) (*PluginApplySubConfigReq_ApplySubConfigInfo, error) {
		item := &PluginApplySubConfigReq_ApplySubConfigInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName
		item.ConfigTemplateName = param.ConfigTemplateName
		item.CustomConfigContext, err = structpb.NewStruct(param.CustomConfigContext)
		if err != nil {
			return nil, err
		}

		return item, nil
	})
	if err != nil {
		return err
	}

	return nil
}

// ConvertParamToTypes converts param to types.
func (x *PluginApplySubConfigReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(proc *PluginApplySubConfigReq_ApplySubConfigInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:              proc.GetBkHostId(),
			PluginName:          proc.GetPluginName(),
			ConfigTemplateName:  proc.GetConfigTemplateName(),
			CustomConfigContext: proc.GetCustomConfigContext().AsMap(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginApplySubConfigReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {

	return conv.SliceToSlice(x.GetPlugin(), func(proc *PluginApplySubConfigReq_ApplySubConfigInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:              proc.GetBkHostId(),
			BizID:               hostTopoMapping[proc.GetBkHostId()].BizID,
			PluginName:          proc.GetPluginName(),
			ConfigTemplateName:  proc.GetConfigTemplateName(),
			CustomConfigContext: proc.GetCustomConfigContext().AsMap(),
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginApplySubConfigReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginApplySubConfigReq_ApplySubConfigInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate validates the remove sub-config info item.
func (x *PluginRemoveSubConfigReq_RemoveSubConfigInfo) Validate() error {
	if x.GetBkHostId() <= 0 {
		return fmt.Errorf("bk_host_id is required")
	}
	if x.GetPluginName() == "" {
		return fmt.Errorf("plugin_name is required")
	}

	x.ConfigTemplateName = conv.SliceUnique(x.GetConfigTemplateName())
	x.ConfigFileName = conv.SliceUnique(x.GetConfigFileName())

	templateNames := x.GetConfigTemplateName()
	fileNames := x.GetConfigFileName()

	hasTemplate := len(templateNames) > 0
	hasFile := len(fileNames) > 0

	if hasTemplate && hasFile {
		return fmt.Errorf("config_template_name and config_file_name are mutually exclusive")
	}

	if !hasTemplate && !hasFile {
		return fmt.Errorf("either config_template_name or config_file_name is required")
	}

	for _, target := range x.GetConfigTemplateName() {
		if target == "" {
			return fmt.Errorf("config_template_name is required")
		}
	}

	for _, target := range x.GetConfigFileName() {
		if target == "" {
			return fmt.Errorf("config_file_name is required")
		}
	}

	return nil
}

// Validate validates the remove sub-config request.
func (x *PluginRemoveSubConfigReq) Validate() error {
	if len(x.GetPlugin()) == 0 {
		return fmt.Errorf("plugin is required")
	}
	for i, item := range x.GetPlugin() {
		if item == nil {
			return fmt.Errorf("plugin[%d] is required", i)
		}
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// AutoConvert is a no-op for PluginRemoveSubConfigReq.
func (x *PluginRemoveSubConfigReq) AutoConvert() {}

// GetHostIDs returns host ids.
func (x *PluginRemoveSubConfigReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginRemoveSubConfigReq_RemoveSubConfigInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate validates the apply sub-config no-reload info item.
func (x *PluginApplySubConfigNoReloadReq_ApplySubConfigInfo) Validate() error {
	if x.GetBkHostId() <= 0 {
		return fmt.Errorf("bk_host_id is required")
	}
	if x.GetPluginName() == "" {
		return fmt.Errorf("plugin_name is required")
	}

	x.ConfigTemplateName = conv.SliceUnique(x.GetConfigTemplateName())
	if len(x.GetConfigTemplateName()) == 0 {
		return fmt.Errorf("config_template_name is required")
	}
	for _, target := range x.GetConfigTemplateName() {
		if target == "" {
			return fmt.Errorf("config_template_name is required")
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginApplySubConfigNoReloadReq_ApplySubConfigInfo) AutoConvert() {}

// Validate check body.
func (x *PluginApplySubConfigNoReloadReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginApplySubConfigNoReloadReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginApplySubConfigNoReloadReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {

	return conv.SliceToSlice(x.GetPlugin(), func(proc *PluginApplySubConfigNoReloadReq_ApplySubConfigInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:              proc.GetBkHostId(),
			BizID:               hostTopoMapping[proc.GetBkHostId()].BizID,
			PluginName:          proc.GetPluginName(),
			ConfigTemplateName:  proc.GetConfigTemplateName(),
			CustomConfigContext: proc.GetCustomConfigContext().AsMap(),
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginApplySubConfigNoReloadReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginApplySubConfigNoReloadReq_ApplySubConfigInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate validates the remove sub-config no-reload info item.
func (x *PluginRemoveSubConfigNoReloadReq_RemoveSubConfigInfo) Validate() error {
	if x.GetBkHostId() <= 0 {
		return fmt.Errorf("bk_host_id is required")
	}
	if x.GetPluginName() == "" {
		return fmt.Errorf("plugin_name is required")
	}

	x.ConfigTemplateName = conv.SliceUnique(x.GetConfigTemplateName())
	x.ConfigFileName = conv.SliceUnique(x.GetConfigFileName())

	templateNames := x.GetConfigTemplateName()
	fileNames := x.GetConfigFileName()

	hasTemplate := len(templateNames) > 0
	hasFile := len(fileNames) > 0

	if hasTemplate && hasFile {
		return fmt.Errorf("config_template_name and config_file_name are mutually exclusive")
	}

	if !hasTemplate && !hasFile {
		return fmt.Errorf("either config_template_name or config_file_name is required")
	}

	for _, target := range x.GetConfigTemplateName() {
		if target == "" {
			return fmt.Errorf("config_template_name is required")
		}
	}

	for _, target := range x.GetConfigFileName() {
		if target == "" {
			return fmt.Errorf("config_file_name is required")
		}
	}

	return nil
}

// Validate validates the remove sub-config no-reload request.
func (x *PluginRemoveSubConfigNoReloadReq) Validate() error {
	if len(x.GetPlugin()) == 0 {
		return fmt.Errorf("plugin is required")
	}
	for i, item := range x.GetPlugin() {
		if item == nil {
			return fmt.Errorf("plugin[%d] is required", i)
		}
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// AutoConvert is a no-op for PluginRemoveSubConfigNoReloadReq.
func (x *PluginRemoveSubConfigNoReloadReq) AutoConvert() {}

// GetHostIDs returns host ids.
func (x *PluginRemoveSubConfigNoReloadReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginRemoveSubConfigNoReloadReq_RemoveSubConfigInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginSetMemoReq) Validate() error {
	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginSetMemoReq) AutoConvert() {}

// Validate check body.
func (x *PluginStartReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStartReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginStartReq) ConvertParamFromTypes(startParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(startParam, func(param *types.PluginDeploymentParam) *PluginStartReq_StartInfo {
		item := &PluginStartReq_StartInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginStartReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStartReq_StartInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginStartReq) ConvertParamToTypesWithHostTopoMapping(hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStartReq_StartInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
			BizID:      hostTopoMapping[plugin.GetBkHostId()].BizID,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginStartReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginStartReq_StartInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginRestartReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginRestartReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginRestartReq) ConvertParamFromTypes(restartParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(restartParam, func(param *types.PluginDeploymentParam) *PluginRestartReq_RestartInfo {
		item := &PluginRestartReq_RestartInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginRestartReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginRestartReq_RestartInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginRestartReq) ConvertParamToTypesWithHostTopoMapping(hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginRestartReq_RestartInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
			BizID:      hostTopoMapping[plugin.GetBkHostId()].BizID,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginRestartReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginRestartReq_RestartInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate checks every apply-requirements target.
func (x *PluginApplyRequirementsReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return fmt.Errorf("plugins[%d]: %w", idx, err)
		}
	}

	return nil
}

// Validate checks one apply-requirements target.
func (x *PluginApplyRequirementsReq_ApplyInfo) Validate() error {
	if x.GetBkHostId() <= 0 {
		return errors.New("bk_host_id must be positive")
	}
	if strings.TrimSpace(x.GetPluginName()) == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert preserves the supplied target.
func (x *PluginApplyRequirementsReq_ApplyInfo) AutoConvert() {}

// AutoConvert converts all apply-requirements targets.
func (x *PluginApplyRequirementsReq) AutoConvert() {
	plugins := x.GetPlugin()
	for idx := range plugins {
		plugins[idx].AutoConvert()
	}
}

// ConvertParamToTypesWithHostTopoMapping converts distinct targets to plugin deployment parameters.
func (x *PluginApplyRequirementsReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {

	targets := conv.SliceUnique(conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginApplyRequirementsReq_ApplyInfo) types.ProcessUniqueKey {
		return types.ProcessUniqueKey{
			HostID: plugin.GetBkHostId(),
			Name:   plugin.GetPluginName(),
		}
	}))
	return conv.SliceToSlice(targets, func(target types.ProcessUniqueKey) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     target.HostID,
			PluginName: target.Name,
			BizID:      hostTopoMapping[target.HostID].BizID,
		}
	})
}

// GetHostIDs returns target host IDs.
func (x *PluginApplyRequirementsReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginApplyRequirementsReq_ApplyInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginMigrateFromV2Req) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginMigrateFromV2Req) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginMigrateFromV2Req) ConvertParamFromTypes(migrateParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(migrateParam, func(param *types.PluginDeploymentParam) *PluginMigrateFromV2Req_MigrateFromV2Info {
		item := &PluginMigrateFromV2Req_MigrateFromV2Info{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginMigrateFromV2Req) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginMigrateFromV2Req_MigrateFromV2Info) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginMigrateFromV2Req) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation,
) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginMigrateFromV2Req_MigrateFromV2Info) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
			BizID:      hostTopoMapping[plugin.GetBkHostId()].BizID,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginMigrateFromV2Req) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginMigrateFromV2Req_MigrateFromV2Info) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
func (x *PluginStopReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStopReq) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginStopReq) ConvertParamFromTypes(stopParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(stopParam, func(param *types.PluginDeploymentParam) *PluginStopReq_StopInfo {
		item := &PluginStopReq_StopInfo{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginStopReq) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStopReq_StopInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginStopReq) ConvertParamToTypesWithHostTopoMapping(hostTopoMapping map[int64]types.HostTopoRelation) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStopReq_StopInfo) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
			BizID:      hostTopoMapping[plugin.GetBkHostId()].BizID,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginStopReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginStopReq_StopInfo) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
// nolint: protogetter
func (x *PluginStopV2Req_StopV2Info) Validate() error {
	if x.GetBkHostId() < 0 {
		return errors.New("bk_host_id can not be negative")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStopV2Req_StopV2Info) AutoConvert() {}

// Validate check body.
func (x *PluginStopV2Req) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginStopV2Req) AutoConvert() {
	plugin := x.GetPlugin()
	for idx := range plugin {
		plugin[idx].AutoConvert()
	}
}

// ConvertParamFromTypes converts param from types.
func (x *PluginStopV2Req) ConvertParamFromTypes(stopParam ...*types.PluginDeploymentParam) {
	x.Plugin = conv.SliceToSlice(stopParam, func(param *types.PluginDeploymentParam) *PluginStopV2Req_StopV2Info {
		item := &PluginStopV2Req_StopV2Info{}
		item.BkHostId = param.HostID
		item.PluginName = param.PluginName

		return item
	})
}

// ConvertParamToTypes converts param to types.
func (x *PluginStopV2Req) ConvertParamToTypes() []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStopV2Req_StopV2Info) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
		}
	})
}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginStopV2Req) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation,
) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginStopV2Req_StopV2Info) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			HostID:     plugin.GetBkHostId(),
			PluginName: plugin.GetPluginName(),
			BizID:      hostTopoMapping[plugin.GetBkHostId()].BizID,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginStopV2Req) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginStopV2Req_StopV2Info) int64 {
		return item.GetBkHostId()
	})
}

// Validate check body.
// nolint: protogetter
func (x *PluginInstallNoStartReq_InstallInfo) Validate() error {
	if x.GetBkHostId() <= 0 {
		return errors.New("bk_host_id must be positive")
	}

	if x.GetPluginName() == "" {
		return errors.New("plugin_name can not be empty")
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginInstallNoStartReq_InstallInfo) AutoConvert() {}

// Validate check body.
func (x *PluginInstallNoStartReq) Validate() error {
	plugins := x.GetPlugin()
	if len(plugins) == 0 {
		return errors.New("plugins can not be empty")
	}

	for idx := range plugins {
		if err := plugins[idx].Validate(); err != nil {
			return err
		}
	}

	return nil
}

// AutoConvert auto convert.
func (x *PluginInstallNoStartReq) AutoConvert() {}

// ConvertParamToTypesWithHostTopoMapping converts param to types with host topology mapping.
func (x *PluginInstallNoStartReq) ConvertParamToTypesWithHostTopoMapping(
	hostTopoMapping map[int64]types.HostTopoRelation,
) []*types.PluginDeploymentParam {
	return conv.SliceToSlice(x.GetPlugin(), func(plugin *PluginInstallNoStartReq_InstallInfo) *types.PluginDeploymentParam {
		var customSpec *types.PluginSpec
		if plugin.GetCustomSpec() != nil {
			customSpec = &types.PluginSpec{
				Resource: types.ProcessResource{
					CPULimitPercent: plugin.GetCustomSpec().GetResource().GetCpuLimitPercent(),
					MemLimitPercent: plugin.GetCustomSpec().GetResource().GetMemLimitPercent(),
				},
				MonitorPolicy: types.ProcessMonitorPolicy{
					RestartType:    types.ProcessRestartType(plugin.GetCustomSpec().GetMonitorPolicy().GetRestartType()),
					StartCheckSecs: plugin.GetCustomSpec().GetMonitorPolicy().GetStartCheckSeconds(),
					StopCheckSecs:  plugin.GetCustomSpec().GetMonitorPolicy().GetStopCheckSeconds(),
					OpTimeoutSecs:  plugin.GetCustomSpec().GetMonitorPolicy().GetOperateTimeoutSeconds(),
				},
			}
		}

		return &types.PluginDeploymentParam{
			HostID:              plugin.GetBkHostId(),
			BizID:               hostTopoMapping[plugin.GetBkHostId()].BizID,
			PluginName:          plugin.GetPluginName(),
			Version:             plugin.GetVersion(),
			CustomConfigContext: plugin.GetCustomConfigContext().AsMap(),
			CustomSpec:          customSpec,
			// The plugin is installed from scratch, so the installer must not restore the sub configs of a previous installation.
			RenewSubConfig: true,
		}
	})
}

// GetHostIDs returns host ids.
func (x *PluginInstallNoStartReq) GetHostIDs() []int64 {
	return conv.SliceToSlice(x.GetPlugin(), func(item *PluginInstallNoStartReq_InstallInfo) int64 {
		return item.GetBkHostId()
	})
}
