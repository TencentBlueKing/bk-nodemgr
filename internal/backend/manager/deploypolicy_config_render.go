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

package manager

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils/configcontext"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (mgr *Manager) renderDeployPolicySubConfig(nCtx contextx.IContext,
	info *types.PluginDeploymentInfo, conf *types.PluginDeploymentPluginConf) error {

	host, err := mgr.conf.StorageTopo.GetHostByID(nCtx, info.Process.HostID)
	if err != nil {
		return fmt.Errorf("failed to get config render host: %w", err)
	}
	if host == nil || host.Static == nil || host.Dynamic == nil {
		return fmt.Errorf("config render host static and dynamic information are required")
	}
	// User defaults are local to rendering; storage may return shared host objects.
	runtimeHost := *host
	static, dynamic := *host.Static, *host.Dynamic
	runtimeHost.Static, runtimeHost.Dynamic = &static, &dynamic
	if dynamic.LoginUser == "" {
		loginUser, err := criteria.DefaultAdminUser(dynamic.NodeOsType)
		if err != nil {
			return fmt.Errorf("failed to get config render login user: %w", err)
		}
		dynamic.LoginUser = string(loginUser)
	}
	operateUser, err := gse.DefaultOperateUser(dynamic.NodeOsType)
	if err != nil {
		return fmt.Errorf("failed to get config render operate user: %w", err)
	}
	dynamic.OperateUser = operateUser.String()

	release, err := mgr.conf.FileHandler.GetReleasePlugin(nCtx, types.ReleasePluginKey{
		Generation: info.Process.Generation, Platform: info.Process.Platform,
		Version: info.Process.Info.Version, Name: info.Process.PluginPkgName,
	})
	if err != nil {
		return fmt.Errorf("failed to get config render target release: %w", err)
	}
	if release == nil {
		return fmt.Errorf("config render target release is missing")
	}
	if !release.Enabled {
		return fmt.Errorf("plugin pkg is not enabled, plugin-pkg-name(%s), version(%s)",
			info.Process.PluginPkgName, info.Process.Info.Version)
	}
	if err := plugin.PreparePluginRuntime(nCtx, mgr.conf.StorageTopo, &runtimeHost, info); err != nil {
		return fmt.Errorf("failed to prepare config render runtime: %w", err)
	}
	// Match the apply workflow's process identity and controller before building template context.
	processSpec := plugin.BuildPluginProcessSpec(info.Process, &runtimeHost, release, info.BaseRuntime)
	info.Process.Identity = processSpec.Identity
	info.Process.Controller = processSpec.Controller
	source := configcontext.NewRenderContextSource(mgr.conf.StorageTopo, mgr.conf.StorageTopo,
		mgr.conf.StorageTopo, mgr.conf.CmdbHandler, mgr.conf.FileHandler, mgr.conf.StoragePlugin)
	if err := plugin.PreparePluginConfig(nCtx, source, info, &runtimeHost, release, conf); err != nil {
		return fmt.Errorf("failed to prepare config render details: %w", err)
	}
	if err := plugin.RenderPluginConfig(nCtx, conf); err != nil {
		return fmt.Errorf("failed to render deploy policy sub config: %w", err)
	}

	return nil
}
