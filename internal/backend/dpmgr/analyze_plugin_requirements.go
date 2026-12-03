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

package dpmgr

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/pageexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

const (
	pluginRequirementListPageSize = 500
	pluginRequirementListTimeout  = 1 * time.Minute
)

type networkUnitOSKey struct {
	networkUnitID int64
	osType        criteria.OSType
}

// pluginRequirementsCandidate is a running process that passed the install, upgrade and main config
// checks and therefore may need an independent requirements change task.
type pluginRequirementsCandidate struct {
	processKey   string
	process      *types.Process
	target       *types.Target
	configSource *types.Target
}

// buildPluginRequirementsChangeTasks checks requirements only for candidate processes, so a file query
// failure cannot block the install, upgrade or main config tasks decided before this check.
func (analyzer *Analyzer) buildPluginRequirementsChangeTasks(
	nCtx contextx.IContext, params *AnalyzeParams, candidates []*pluginRequirementsCandidate) (
	[]*ChangeTask, error) {

	if len(candidates) == 0 {
		return nil, nil
	}

	candidateProcessMap := make(map[string]*types.Process, len(candidates))
	for _, candidate := range candidates {
		candidateProcessMap[candidate.processKey] = candidate.process
	}

	changedMap, err := analyzer.listPluginRequirementsChangedMap(nCtx, candidateProcessMap)
	if err != nil {
		return nil, err
	}

	changeTasks := make([]*ChangeTask, 0)
	for _, candidate := range candidates {
		if !changedMap[candidate.processKey] {
			continue
		}
		changeTasks = append(changeTasks, &ChangeTask{
			DeployPolicyID: params.DeployPolicyID,
			Action:         ChangeActionPluginApplyRequirements,
			Spec:           params.Spec,
			Target:         candidate.target,
			ConfigSource:   candidate.configSource,
		})
	}

	return changeTasks, nil
}

func (analyzer *Analyzer) listPluginRequirementsChangedMap(nCtx contextx.IContext, processMap map[string]*types.Process) (
	map[string]bool, error) {

	changedMap := make(map[string]bool)
	if len(processMap) == 0 {
		return changedMap, nil
	}
	if analyzer.fileHandler == nil {
		return nil, errors.New("plugin requirement file handler is nil")
	}

	recordsByPlugin, totalRecords, err := analyzer.fetchPluginRequirementRecordsByPlugin(nCtx, processMap)
	if err != nil {
		return nil, err
	}
	if totalRecords == 0 && !anyProcessHasRequirements(processMap) {
		return changedMap, nil
	}

	applicableByProcess, hostIDs := collectApplicablePluginRequirements(processMap, recordsByPlugin)
	if len(applicableByProcess) == 0 {
		return changedMap, nil
	}

	hostMap, err := analyzer.listRequirementHostsByID(nCtx, hostIDs)
	if err != nil {
		return nil, err
	}

	customDeployConfigCache := make(map[networkUnitOSKey]*types.CustomDeployConfig)
	for key, applicable := range applicableByProcess {
		changed, err := analyzer.processRequirementsChanged(nCtx, processMap[key], applicable, hostMap, customDeployConfigCache)
		if err != nil {
			return nil, err
		}
		if changed {
			changedMap[key] = true
		}
	}

	return changedMap, nil
}

func anyProcessHasRequirements(processMap map[string]*types.Process) bool {
	for _, process := range processMap {
		if len(process.Requirements) > 0 {
			return true
		}
	}

	return false
}

func (analyzer *Analyzer) fetchPluginRequirementRecordsByPlugin(nCtx contextx.IContext, processMap map[string]*types.Process) (
	map[string][]*types.PluginRequirementFileRecord, int, error) {

	pluginNames := make([]string, 0, len(processMap))
	for _, process := range processMap {
		pluginNames = append(pluginNames, process.PluginName)
	}

	cond := &types.PluginRequirementFileCondition{
		ExactInclude: &types.PluginRequirementFileExactFields{
			PluginName: conv.SliceUnique(pluginNames),
		},
	}
	executor := pageexecutor.NewPageExecutor[*types.PluginRequirementFileRecord](
		pluginRequirementListPageSize, pluginRequirementListTimeout,
	)
	fn := func(nCtx contextx.IContext, page types.Page) ([]*types.PluginRequirementFileRecord, error) {
		records, _, err := analyzer.fileHandler.ListPluginRequirements(nCtx, page, cond)

		return records, err
	}
	pageResult, err := executor.Execute(nCtx, types.UnlimitedPage(), fn)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list plugin requirement files: %w", err)
	}

	recordsByPlugin := make(map[string][]*types.PluginRequirementFileRecord)
	for _, record := range pageResult.Items {
		if record == nil {
			return nil, 0, fmt.Errorf("plugin requirement list contains nil record")
		}
		recordsByPlugin[record.PluginName] = append(recordsByPlugin[record.PluginName], record)
	}

	return recordsByPlugin, len(pageResult.Items), nil
}

func collectApplicablePluginRequirements(processMap map[string]*types.Process, recordsByPlugin map[string][]*types.PluginRequirementFileRecord) (
	map[string][]*types.PluginRequirementFileRecord, []int64) {

	applicableByProcess := make(map[string][]*types.PluginRequirementFileRecord)
	hostIDs := make([]int64, 0, len(processMap))
	for key, process := range processMap {
		applicable := make([]*types.PluginRequirementFileRecord, 0)
		for _, record := range recordsByPlugin[process.PluginName] {
			if record.AppliesTo(process.Platform, process.Info.Version) {
				applicable = append(applicable, record)
			}
		}
		if len(applicable) == 0 && len(process.Requirements) == 0 {
			continue
		}
		applicableByProcess[key] = applicable
		hostIDs = append(hostIDs, process.HostID)
	}

	return applicableByProcess, hostIDs
}

func (analyzer *Analyzer) listRequirementHostsByID(nCtx contextx.IContext, hostIDs []int64) (map[int64]*types.Host, error) {
	hostCond := &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{HostID: conv.SliceUnique(hostIDs)},
	}
	hosts, _, err := analyzer.daoHost.ListHost(nCtx, types.UnlimitedPage(), hostCond)
	if err != nil {
		return nil, fmt.Errorf("failed to list hosts for plugin requirements, cond(%+v): %w", hostCond, err)
	}

	hostMap, err := conv.SliceToMap(hosts, func(host *types.Host) int64 { return host.HostID })
	if err != nil {
		return nil, fmt.Errorf("failed to convert hosts to map: %w", err)
	}

	return hostMap, nil
}

func (analyzer *Analyzer) processRequirementsChanged(
	nCtx contextx.IContext, process *types.Process, applicable []*types.PluginRequirementFileRecord, hostMap map[int64]*types.Host,
	customDeployConfigCache map[networkUnitOSKey]*types.CustomDeployConfig) (
	bool, error) {

	host, ok := hostMap[process.HostID]
	if !ok || host.Dynamic == nil {
		return false, fmt.Errorf("host dynamic info not found, host-id(%d)", process.HostID)
	}

	configDir, err := analyzer.resolvePluginConfigDir(nCtx, process, host, customDeployConfigCache)
	if err != nil {
		return false, err
	}
	if configDir == "" {
		return false, fmt.Errorf("plugin configuration directory is empty, host-id(%d), plugin-name(%s)",
			process.HostID, process.PluginName)
	}

	return pluginRequirementsChanged(applicable, process.Requirements, configDir), nil
}

func pluginRequirementsChanged(applicable []*types.PluginRequirementFileRecord, applied []types.ProcessRequirement, targetDir string) bool {
	if len(applied) != len(applicable) {
		return true
	}

	appliedByID := make(map[string]types.ProcessRequirement, len(applied))
	for _, item := range applied {
		if _, dup := appliedByID[item.RequirementID]; dup {
			return true
		}
		appliedByID[item.RequirementID] = item
	}

	for _, record := range applicable {
		item, exists := appliedByID[record.RequirementFileID]
		if !exists {
			return true
		}
		if !strings.EqualFold(item.MD5, record.MD5) ||
			item.TargetFileName != record.TargetFileName ||
			item.TargetPath != targetDir {

			return true
		}
	}

	return false
}

func (analyzer *Analyzer) resolvePluginConfigDir(
	nCtx contextx.IContext, process *types.Process, host *types.Host, cache map[networkUnitOSKey]*types.CustomDeployConfig) (
	string, error) {

	pluginConstant, err := deployconstant.GetPluginDeployConf(host.Dynamic.NodeGeneration, host.Dynamic.NodeOsType)
	if err != nil {
		return "", fmt.Errorf("failed to get plugin deploy conf: %w", err)
	}

	cacheKey := networkUnitOSKey{
		networkUnitID: host.Dynamic.NetworkUnitID,
		osType:        host.Dynamic.NodeOsType,
	}
	customDeployConfig, cached := cache[cacheKey]
	if !cached {
		if analyzer.daoDomainGse == nil {
			return "", errors.New("domain gse storage is nil")
		}
		customDeployConfig, err = analyzer.daoDomainGse.GetNetworkUnitCustomDeployConfig(
			nCtx, host.Dynamic.NetworkUnitID, host.Dynamic.NodeOsType,
		)
		if err != nil {
			return "", fmt.Errorf("failed to get network unit custom deploy config: %w", err)
		}
		cache[cacheKey] = customDeployConfig
	}

	if customDeployConfig != nil && customDeployConfig.PluginRuntime.BaseDeployDir != "" {
		pluginConstant.BaseDeployDir = customDeployConfig.PluginRuntime.BaseDeployDir
	}

	return pluginConstant.GeneratePluginConfigDir(process.PluginGroup, process.PluginName), nil
}
