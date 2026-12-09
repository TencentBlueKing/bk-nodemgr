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
	managerIface "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/iface"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Config defines the config of dstrategy.
type Config struct {
	DaoProcess              plugin.IDaoProcess
	DaoProcessConfig        plugin.IDaoProcessConfig
	DaoPlugin               plugin.IDaoPlugin
	DaoHost                 topo.IStorageHost
	DaoDomainGse            topo.IStorageDomainGse
	DomainDeployPolicyMgr   deploypolicy.IDomainDeployPolicyMgr
	DaoDeployPolicyWorkflow deploypolicy.IDaoDeployPolicyWorkflow
	CmdbHandler             cmdb.IHandler
	FileHandler             file.IPluginRequirementHandler
	NodeManager             managerIface.INodeManager
	PluginManager           managerIface.IPluginManager
	// RenderPluginSubConfig prepares and renders target config contents without persisting or executing them.
	RenderPluginSubConfig func(contextx.IContext, *types.PluginDeploymentInfo, *types.PluginDeploymentPluginConf) error
}
