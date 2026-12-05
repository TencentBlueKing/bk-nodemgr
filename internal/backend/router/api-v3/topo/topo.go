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

// Package topo provides the topoStg API handler.
package topo

import (
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/options"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/credit"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/goasync"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/gin-gonic/gin"
)

const (
	asyncPoolNum  = 10
	asyncPoolSize = 100
)

type handler struct {
	rg                 *gin.RouterGroup
	authorizer         auth.IAuthorizer
	managerRoleGranter auth.IManagerRoleGranter
	manager            manager.IManager
	storage            topoStg.IStorage
	storageHostCredit  credit.IStorageHostCredit
	cloudSGRegistry    cloudsg.IRegistry
	cmdbHandler        cmdb.IHandler
	gseHandler         gse.IHandler
	goAsyncPool        goasync.IHandler
}

func newHandler(rg *gin.RouterGroup, capability *options.Capability) *handler {
	goAsyncPool, _ := goasync.NewHandler(goasync.HandlerOption{
		PoolNum:               asyncPoolNum,
		PerPoolSize:           asyncPoolSize,
		LoadBalancingStrategy: goasync.LoadBalancingStrategyLeastFirst,
	})

	return &handler{
		// this is a sub router, so we can use some special middleware in it and not affect the father router.
		rg:                 rg.Group("/topo"),
		authorizer:         capability.Authorizer,
		managerRoleGranter: capability.ManagerRoleGranter,
		manager:            capability.Manager,
		storage:            capability.StorageTopo,
		storageHostCredit:  capability.StorageCredit,
		cloudSGRegistry:    capability.CloudSGRegistry,
		cmdbHandler:        capability.CmdbHandler,
		gseHandler:         capability.GSEHandler,
		goAsyncPool:        goAsyncPool,
	}
}

// Load loads topoStg handler.
func Load(rg *gin.RouterGroup, capability *options.Capability) {
	h := newHandler(rg, capability)

	// business apis.
	h.rg.POST("/business/list", restserver.Handler(h.ListBusiness))
	h.rg.POST("/business/host_count/get", restserver.Handler(h.GetBusinessHostCount))
	h.rg.POST("/business/inst_topo/get", restserver.Handler(h.GetBusinessInstTopo))

	// host apis.
	h.rg.POST("/host/list", restserver.Handler(h.ListHost))
	h.rg.POST("/host/distinct", restserver.Handler(h.DistinctHost))
	h.rg.POST("/host/get_host_distribution_by_node_role", restserver.Handler(h.GetHostDistributionByNodeRole))
	h.rg.POST("/host/get_host_distribution_by_node_version", restserver.Handler(h.GetHostDistributionByNodeVersion))
	h.rg.POST("/host/get_host_distribution_by_networkarea_id", restserver.Handler(h.GetHostDistributionByNetworkAreaID))

	// host scenario apis.
	h.rg.POST("/host/scenario/select_host_id", restserver.Handler(h.SelectHostID))
	h.rg.POST("/host/scenario/select_inner_ip", restserver.Handler(h.SelectInnerIP))
	h.rg.POST("/host/scenario/select_inner_ipv6", restserver.Handler(h.SelectInnerIPV6))
	h.rg.POST("/host/scenario/select_networkarea_id_and_inner_ip", restserver.Handler(h.SelectNetWorkareaIDAndInnerIP))
	h.rg.POST("/host/scenario/select_networkarea_id_and_inner_ipv6", restserver.Handler(h.SelectNetWorkareaIDAndInnerIPV6))

	// networkarea apis.
	h.rg.POST("/networkarea/list", restserver.Handler(h.ListNetworkArea))
	h.rg.POST("/networkarea/get", restserver.Handler(h.GetNetworkArea))
	h.rg.POST("/networkarea/create", restserver.Handler(h.CreateNetworkArea))
	h.rg.POST("/networkarea/update", restserver.Handler(h.UpdateNetworkArea))
	h.rg.POST("/networkarea/delete", restserver.Handler(h.DeleteNetworkArea))

	// networkunit apis.
	h.rg.POST("/networkunit/list", restserver.Handler(h.ListNetworkUnit))
	h.rg.POST("/networkunit/list/brief", restserver.Handler(h.ListNetworkUnitBrief))
	h.rg.POST("/networkunit/get_networkunit_distribution_by_networkarea_id", restserver.Handler(h.GetNetworkUnitDistributionByNetworkAreaID))
	h.rg.POST("/networkunit/recommend_by_network_segment", restserver.Handler(h.RecommendNetworkUnitByNetworkSegment))
	h.rg.POST("/networkunit/get", restserver.Handler(h.GetNetworkUnit))
	h.rg.POST("/networkunit/create", restserver.Handler(h.CreateNetworkUnit))
	h.rg.POST("/networkunit/create_default_multi", restserver.Handler(h.CreateDefaultNetworkUnits))
	h.rg.POST("/networkunit/update", restserver.Handler(h.UpdateNetworkUnit))
	h.rg.POST("/networkunit/delete", restserver.Handler(h.DeleteNetworkUnit))

	// accesspoint apis.
	h.rg.POST("/accesspoint/list", restserver.Handler(h.ListAccessPoint))
	h.rg.POST("/accesspoint/list/brief", restserver.Handler(h.ListAccessPointBrief))
	h.rg.POST("/cloud_security_group_pool/list", restserver.Handler(h.ListCloudSecurityGroupPools))
	h.rg.POST("/cloud_security_group_binding/list", restserver.Handler(h.ListCloudSecurityGroupBindings))
	h.rg.POST("/cloud_security_group_binding/update", restserver.Handler(h.UpdateCloudSecurityGroupBinding))

	// topoStg event apis.
	h.rg.POST("/event/list", restserver.Handler(h.ListEvent))
	h.rg.POST("/event/distinct", restserver.Handler(h.DistinctEvent))

	// constant apis.
	h.rg.POST("/constant/get", restserver.Handler(h.GetConstant))

	// topo graph apis.
	h.rg.POST("/graph_node/get", restserver.Handler(h.GetGraphNode))
}
