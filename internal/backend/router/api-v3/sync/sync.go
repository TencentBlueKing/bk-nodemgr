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

// Package sync is use to sync data.
// nolint: revive // the package name follows the router layout.
package sync

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/options"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/gin-gonic/gin"
)

type tenantStorage interface {
	IsTenantEnabled(nCtx contextx.IContext, tenantID string) (bool, error)
}

// handler ...
type handler struct {
	rg            *gin.RouterGroup
	manager       manager.IManager
	authorizer    auth.IAuthorizer
	tenantStorage tenantStorage
}

// newHandler ...
func newHandler(rg *gin.RouterGroup, capability *options.Capability) *handler {
	return &handler{
		// this is a sub router, so we can use some special middleware in it and not affect the father router.
		rg:            rg.Group("/sync"),
		manager:       capability.Manager,
		authorizer:    capability.Authorizer,
		tenantStorage: capability.StorageTenant,
	}
}

// Load load sync handler.
func Load(rg *gin.RouterGroup, capability *options.Capability) {
	h := newHandler(rg, capability)

	h.rg.POST("/cmdb/host", restserver.Handler(h.SyncCmdbHost))
	h.rg.POST("/cmdb/networkarea", restserver.Handler(h.SyncCmdbNetworkArea))

	h.rg.POST("/gse/agent/state", restserver.Handler(h.SyncAgentState))
	h.rg.POST("/gse/agent/state/all", restserver.Handler(h.SyncAllAgentState))
	h.rg.POST("/gse/agent/info", restserver.Handler(h.SyncAgentInfo))
	h.rg.POST("/gse/agent/correct_agent_id", restserver.Handler(h.SyncCorrectAgentID))
	h.rg.POST("/gse/agent/info/alive", restserver.Handler(h.SyncAliveHostAgentInfo))
	h.rg.POST("/gse/plugin/process/info/alive", restserver.Handler(h.SyncAlivePluginProcessInfo))
	h.rg.POST("/gse/plugin/process/info/alive/all", restserver.Handler(h.SyncAllAlivePluginProcessInfo))
	h.rg.POST("/gse/plugin/process/info/stopped", restserver.Handler(h.SyncStoppedPluginProcessInfo))
	h.rg.POST("/gse/plugin/process/info/stopped/all", restserver.Handler(h.SyncAllStoppedPluginProcessInfo))
	h.rg.POST("/gse/plugin/process_v2/info/alive", restserver.Handler(h.SyncAlivePluginProcessV2Info))
	h.rg.POST("/gse/plugin/process_v2/info/alive/all", restserver.Handler(h.SyncAllAlivePluginProcessV2Info))
	h.rg.POST("/gse/plugin/process_v2/info/stopped", restserver.Handler(h.SyncStoppedPluginProcessV2Info))
	h.rg.POST("/gse/plugin/process_v2/info/stopped/all", restserver.Handler(h.SyncAllStoppedPluginProcessV2Info))
	h.rg.POST("/gse/plugin/process/correct_unknown_status", restserver.Handler(h.CorrectUnknownProcessStatus))
	h.rg.POST("/gse/plugin/process/correct_unknown_status/all", restserver.Handler(h.CorrectAllUnknownProcessStatus))

	h.rg.POST("/plugin/ensure_default", restserver.Handler(h.EnsureDefaultPlugin))

	h.rg.POST("/release/shared", restserver.Handler(h.SyncSharedReleases))

	h.rg.POST("/process/clean_orphan", restserver.Handler(h.CleanOrphanProcess))

	h.rg.POST("/file/clean_unbound", restserver.Handler(h.CleanUnboundFiles))
}

func (h *handler) syncExecutionContext(rCtx restserver.IContext, tenantID string) (contextx.IContext, error) {
	if err := h.checkSyncManagePermission(rCtx); err != nil {
		return nil, err
	}
	if tenant.GetMode() == tenant.ModeSingle {
		if tenantID != tenant.SingleModeTenantID {
			err := fmt.Errorf("single tenant mode only supports syncing tenant(%s)", tenant.SingleModeTenantID)
			logger.G.Biz(rCtx).WithErr(err).Error("invalid sync target tenant")
			return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
		}
		return rCtx, nil
	}

	enabled, err := h.tenantStorage.IsTenantEnabled(rCtx, tenantID)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("target-tenant-id", tenantID).Error("failed to check sync target tenant")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}
	if !enabled {
		err := fmt.Errorf("target tenant(%s) does not exist or is disabled", tenantID)
		logger.G.Biz(rCtx).WithErr(err).Error("invalid sync target tenant")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	return contextx.From(rCtx, contextx.WithTenantID(tenantID)), nil
}

func (h *handler) checkSyncManagePermission(rCtx restserver.IContext) error {
	platformTenantID := auth.ScheduleManagementTenantID()
	if rCtx.TenantID() != platformTenantID {
		err := fmt.Errorf("only tenant(%s) can manage platform sync", platformTenantID)
		logger.G.Biz(rCtx).WithErr(err).Error("failed to manage platform sync, permission denied")
		return resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}
	resources := auth.BuildPlatformResources(types.PlatformResourceSchedulerWorkflow)
	if err := h.authorizer.Check(rCtx, auth.ActionPlatformManage, resources); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to manage platform sync, permission denied")
		return resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}

	return nil
}
