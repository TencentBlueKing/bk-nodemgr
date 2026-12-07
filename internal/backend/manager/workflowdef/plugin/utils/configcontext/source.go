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
	"fmt"

	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// RenderContextSource acquires the raw domain data needed to render plugin config contexts.
// It is read-only and returns unmodified domain models; callers shape the data into their own
// render structures.
type RenderContextSource struct {
	host             topoStg.IStorageHost
	networkArea      topoStg.IStorageNetworkArea
	business         topoStg.IStorageBusiness
	serviceInstances cmdb.IServiceInstances
	release          file.IReleasePluginHandler
	pluginConf       pluginStg.IDaoPluginDeployment
}

// NewRenderContextSource creates a render context data source from the required capabilities.
func NewRenderContextSource(
	host topoStg.IStorageHost,
	networkArea topoStg.IStorageNetworkArea,
	business topoStg.IStorageBusiness,
	serviceInstances cmdb.IServiceInstances,
	release file.IReleasePluginHandler,
	pluginConf pluginStg.IDaoPluginDeployment,
) *RenderContextSource {

	return &RenderContextSource{
		host:             host,
		networkArea:      networkArea,
		business:         business,
		serviceInstances: serviceInstances,
		release:          release,
		pluginConf:       pluginConf,
	}
}

// Host gets the host by id.
func (s *RenderContextSource) Host(nCtx contextx.IContext, hostID int64) (*types.Host, error) {
	host, err := s.host.GetHostByID(nCtx, hostID)
	if err != nil {
		return nil, fmt.Errorf("failed to get host by id, host-id(%d): %w", hostID, err)
	}

	return host, nil
}

// NetworkArea gets the network area by id.
func (s *RenderContextSource) NetworkArea(nCtx contextx.IContext, networkAreaID int64) (*types.NetworkArea, error) {
	networkArea, err := s.networkArea.GetNetworkArea(nCtx, networkAreaID)
	if err != nil {
		return nil, fmt.Errorf("failed to get network area, networkarea-id(%d): %w", networkAreaID, err)
	}

	return networkArea, nil
}

// BizName gets the business name by biz id, returning empty when the business is absent.
func (s *RenderContextSource) BizName(nCtx contextx.IContext, bizID int64) (string, error) {
	if bizID <= 0 {
		return "", nil
	}

	businesses, _, err := s.business.ListBusinesses(nCtx, types.UnlimitedPage(), &types.BusinessCondition{
		ExactInclude: &types.BusinessExactFields{BizID: []int64{bizID}},
	})
	if err != nil {
		return "", fmt.Errorf("failed to list businesses, biz-id(%d): %w", bizID, err)
	}
	if len(businesses) == 0 {
		return "", nil
	}

	return businesses[0].BizName, nil
}

// HostProcesses lists the service instances with processes of the host.
func (s *RenderContextSource) HostProcesses(nCtx contextx.IContext, bizID int64, hostID int64) ([]*types.ServiceInstance, error) {
	instances, err := s.serviceInstances.ListServiceInstancesByHost(nCtx, bizID, []int64{hostID})
	if err != nil {
		return nil, fmt.Errorf("failed to list service instances by host, host-id(%d): %w", hostID, err)
	}

	return instances, nil
}

// Release gets the release plugin by key.
func (s *RenderContextSource) Release(nCtx contextx.IContext, key types.ReleasePluginKey) (*types.ReleasePlugin, error) {
	release, err := s.release.GetReleasePlugin(nCtx, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get plugin release info, plugin-name(%s), version(%s): %w", key.Name, key.Version, err)
	}

	return release, nil
}

// PluginConf gets the plugin conf of the plugin deployment.
func (s *RenderContextSource) PluginConf(nCtx contextx.IContext, token string) (*types.PluginDeploymentPluginConf, error) {
	pluginConf, err := s.pluginConf.GetPluginDeploymentPluginConf(nCtx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get plugin deployment plugin conf: %w", err)
	}

	return pluginConf, nil
}
