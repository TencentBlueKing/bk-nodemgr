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

// Package tenant provides read-only access to the tenant directory.
package tenant

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/options"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/gin-gonic/gin"
)

type tenantDirectory interface {
	ListAllTenants(nCtx contextx.IContext) ([]*types.Tenant, error)
}

type handler struct {
	rg      *gin.RouterGroup
	storage tenantDirectory
}

func newHandler(rg *gin.RouterGroup, capability *options.Capability) *handler {
	return &handler{rg: rg.Group("/tenant"), storage: capability.StorageTenant}
}

// Load registers the tenant directory under the caller mode's existing authentication middleware.
func Load(rg *gin.RouterGroup, capability *options.Capability) {
	h := newHandler(rg, capability)
	h.rg.POST("/list", restserver.Handler(h.List))
}

// List returns the directory to callers in the deployment's platform tenant.
func (h *handler) List(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.TenantListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list tenants, invalid request")

		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	isSingle := tenant.GetMode() == tenant.ModeSingle
	callerTenantID := tenant.SystemTenantID
	if isSingle {
		callerTenantID = tenant.SingleModeTenantID
	}
	if rCtx.TenantID() != callerTenantID {
		err := fmt.Errorf("only tenant(%s) can list tenants", callerTenantID)
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list tenants, permission denied")

		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}

	resp := new(protoBackend.TenantListData)
	if isSingle {
		resp.ConvertFromTypes([]*types.Tenant{{ID: tenant.SingleModeTenantID, Name: tenant.SingleModeTenantName, Enabled: true}})

		return resp, nil
	}

	tenants, err := h.storage.ListAllTenants(rCtx)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list tenants from storage")

		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}
	resp.ConvertFromTypes(tenants)

	return resp, nil
}
