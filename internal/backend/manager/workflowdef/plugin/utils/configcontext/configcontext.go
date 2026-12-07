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

// Package configcontext builds the plugin config render context (GoTemplate and Jinja2) shared by
// the plugin and pluginv2 install workflows: it acquires raw domain data and returns finished
// render contexts, keeping the actions thin. It has no plugin-action-specific dependency, so both
// plugin and pluginv2 import it.
package configcontext

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// configSourceHostOf returns the config source host when set, otherwise the runtime host.
func configSourceHostOf(deployInfo *types.PluginDeploymentInfo, runtimeHost *types.Host) *types.Host {
	if deployInfo.ConfigSource.Host.HostID <= 0 {
		return runtimeHost
	}

	return &deployInfo.ConfigSource.Host
}

// ValidateCustomContextBlacklist rejects custom context keys that collide with reserved
// top-level render context keys (both GoTemplate and Jinja2).
func ValidateCustomContextBlacklist(customContext map[string]any) error {
	blacklistKeys := map[string]struct{}{
		GoTemplateKeyPluginInfo:             {},
		GoTemplateKeyNodeInfo:               {},
		GoTemplateKeyPreDefinitionConstants: {},
		GoTemplateKeyCustomContext:          {},
		GoTemplateKeyScopeInfo:              {},
		GoTemplateKeyServiceInfo:            {},
		GoTemplateKeyServiceProcessInfo:     {},

		Jinja2KeyPluginPath:   {},
		Jinja2KeyNodeMan:      {},
		Jinja2KeyCmdbInstance: {},
		Jinja2KeyTarget:       {},
		Jinja2KeyControlInfo:  {},
	}

	for customKey := range customContext {
		if _, exists := blacklistKeys[customKey]; exists {
			return fmt.Errorf("the key is reserved, cannot be used, custom-context-key(%s)", customKey)
		}
	}

	return nil
}
