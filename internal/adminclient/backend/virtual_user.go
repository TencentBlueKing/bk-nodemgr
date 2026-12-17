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

	"github.com/TencentBlueKing/bk-nodemgr/pkg/access"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/backendadmin"
)

// VirtualUserInitTenantHandler prepares virtual-user authentication for tenant initialization.
// Other admin operations retain their existing authentication behavior.
type VirtualUserInitTenantHandler struct {
	backendadmin.IHandler
	backendadmin.ISyncUnassignedAgentNetworkUnitHandler
	initTenantHandler backendadmin.IInitTenantHandler
	resolverFactory   func() (access.ITenantVirtualUserResolver, error)
	loginName         string
}

// NewVirtualUserInitTenantHandler composes virtual-user authentication with the admin client.
func NewVirtualUserInitTenantHandler(
	handler *backendadmin.Handler,
	resolverFactory func() (access.ITenantVirtualUserResolver, error),
	loginName string,
) *VirtualUserInitTenantHandler {

	return &VirtualUserInitTenantHandler{
		IHandler:                               handler,
		ISyncUnassignedAgentNetworkUnitHandler: handler,
		initTenantHandler:                      handler,
		resolverFactory:                        resolverFactory,
		loginName:                              loginName,
	}
}

// InitTenant resolves the configured virtual user in the authentication tenant, independently of the target.
func (handler *VirtualUserInitTenantHandler) InitTenant(
	nCtx contextx.IContext,
	tenantID string,
) (*backendadmin.InitTenantResult, error) {

	resolver, err := handler.resolverFactory()
	if err != nil {
		return nil, fmt.Errorf("failed to create admin virtual user resolver: %w", err)
	}

	bkUsername, err := resolver.GetBKUsernameByLoginName(nCtx, handler.loginName)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve admin virtual user: %w", err)
	}

	authCtx := contextx.From(nCtx, contextx.WithLoginName(handler.loginName), contextx.WithBKUsername(bkUsername))

	return handler.initTenantHandler.InitTenant(authCtx, tenantID)
}
