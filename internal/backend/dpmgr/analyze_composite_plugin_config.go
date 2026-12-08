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
	"fmt"
	"maps"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// compositeRenderedConfigChanged is called only after declaration and source binding equality checks.
func (analyzer *Analyzer) compositeRenderedConfigChanged(nCtx contextx.IContext, source *types.Target,
	composition *compositionTask, sourceProcess, targetProcess *types.Process,
	configs map[string]*types.ProcessConfig) (bool, error) {

	if targetProcess == nil {
		return true, nil
	}
	if analyzer.renderSubConfig == nil {
		return false, fmt.Errorf("composite target config renderer is unavailable")
	}
	options := composition.options
	conf := &types.PluginDeploymentPluginConf{
		Set:                 options.Set,
		ConfigFilesDetail:   make([]*types.PluginConfigDetail, 0, len(options.ConfigFilesDetail)),
		CustomConfigContext: make(map[string]any, len(options.CustomConfigContext)),
	}
	for _, detail := range options.ConfigFilesDetail {
		copyDetail := *detail
		conf.ConfigFilesDetail = append(conf.ConfigFilesDetail, &copyDetail)
	}
	maps.Copy(conf.CustomConfigContext, options.CustomConfigContext)
	mapping := options.PluginInfoFieldMapping
	if mapping.BindIP != "" {
		if sourceProcess.BindIP == "" {
			return false, fmt.Errorf("requested source bind IP is unavailable")
		}
		conf.CustomConfigContext[mapping.BindIP] = sourceProcess.BindIP
	}
	if mapping.BindPort != "" {
		if sourceProcess.BindPort <= 0 {
			return false, fmt.Errorf("requested source bind port is unavailable")
		}
		conf.CustomConfigContext[mapping.BindPort] = sourceProcess.BindPort
	}
	info := &types.PluginDeploymentInfo{Process: *targetProcess, ConfigSource: *source}
	if err := analyzer.renderSubConfig(nCtx, info, conf); err != nil {
		return false, fmt.Errorf("failed to render composite target configs, host-id(%d), plugin-name(%s): %w",
			targetProcess.HostID, targetProcess.PluginName, err)
	}
	for _, detail := range conf.ConfigFilesDetail {
		config := configs[compositeConfigKey(targetProcess.HostID, options.PluginName, detail.Name)]
		if detail.Content != config.Content || detail.FilePath != config.FilePath {
			return true, nil
		}
	}

	return false, nil
}
