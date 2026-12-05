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

package backend

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// IHandlerTenant provides read-only access to the tenant directory.
type IHandlerTenant interface {
	ListTenants(nCtx contextx.IContext) ([]*types.Tenant, error)
}

// ListTenants reads the tenant directory as the original caller.
func (h *Handler) ListTenants(nCtx contextx.IContext) ([]*types.Tenant, error) {
	resp, err := h.cli.listTenants(nCtx, new(protoBackend.TenantListReq))
	if err != nil {
		return nil, fmt.Errorf("failed to list tenants: %w", err)
	}

	return resp.GetData().ConvertToTypes(), nil
}

func (c *cli) listTenants(nCtx contextx.IContext, req *protoBackend.TenantListReq) (*protoBackend.TenantListResp, error) {
	resp := new(protoBackend.TenantListResp)
	err := c.client.Post().SubResourcef("/tenant/list").
		WithContext(nCtx).WithHeaders(c.getHeader(nCtx)).Body(req).Do().Into(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to request the tenant directory: %w", err)
	}
	if resp.GetCode() != CodeOK {
		return nil, buildBackendResponseError("list tenants", resp, resp.GetError())
	}
	if resp.GetData() == nil {
		return nil, fmt.Errorf("list tenants returned empty data, request-id(%s)", resp.GetRequestId())
	}

	return resp, nil
}
