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

package tenant

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	tenantDao "github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (s *Storage) isTenantEnabled(nCtx contextx.IContext, tenantID string) (bool, error) {
	if nCtx == nil {
		return false, base.ErrInvalidContext()
	}

	enabled, err := s.daoTenant.Exist(nCtx, tenantDao.WithID(tenantID), tenantDao.WithStatus(true))
	if err != nil {
		return false, fmt.Errorf("failed to check whether tenant is enabled: %w", err)
	}

	return enabled, nil
}

func (s *Storage) listAllEnabledTenants(nCtx contextx.IContext) ([]*types.Tenant, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	tenants, _, err := s.daoTenant.List(nCtx, types.UnlimitedPage(), tenantDao.WithStatus(true))
	if err != nil {
		return nil, fmt.Errorf("failed to list all enabled tenants: %w", err)
	}

	return tenants, nil
}

func (s *Storage) listEnabledTenantIDs(nCtx contextx.IContext) ([]string, error) {
	tenants, err := s.listAllEnabledTenants(nCtx)
	if err != nil {
		return nil, err
	}

	tenantIDs := make([]string, 0, len(tenants))
	for _, tenant := range tenants {
		if tenant == nil {
			continue
		}

		tenantIDs = append(tenantIDs, tenant.ID)
	}

	return tenantIDs, nil
}

func (s *Storage) listAllTenants(nCtx contextx.IContext) ([]*types.Tenant, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	tenants, _, err := s.daoTenant.List(nCtx, types.UnlimitedPage())
	if err != nil {
		return nil, fmt.Errorf("failed to list all tenants: %w", err)
	}

	return tenants, nil
}

func (s *Storage) createManyTenant(nCtx contextx.IContext, tenants ...*types.Tenant) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if len(tenants) == 0 {
		return base.ErrInvalidParam(fmt.Errorf("tenants is empty"))
	}

	err := s.daoTenant.CreateMany(nCtx, tenants...)
	if err != nil {
		return fmt.Errorf("failed to create many tenants: %w", err)
	}

	return nil
}

func (s *Storage) deleteManyTenant(nCtx contextx.IContext, tenantIDs []string) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if len(tenantIDs) == 0 {
		return base.ErrInvalidParam(fmt.Errorf("tenantIDs is empty"))
	}

	err := s.daoTenant.DeleteMany(nCtx, tenantIDs...)
	if err != nil {
		return fmt.Errorf("failed to delete many tenants: %w", err)
	}

	return nil
}

func (s *Storage) updateManyTenant(nCtx contextx.IContext, tenantMap map[string]*types.Tenant) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if len(tenantMap) == 0 {
		return base.ErrInvalidParam(fmt.Errorf("tenantMap is empty"))
	}

	err := s.daoTenant.UpdateMany(nCtx, tenantMap)
	if err != nil {
		return fmt.Errorf("failed to update many tenants: %w", err)
	}

	return nil
}

func (s *Storage) ensureReservedTenant(nCtx contextx.IContext, reservedTenant *types.Tenant) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if reservedTenant == nil {
		return base.ErrInvalidParam(fmt.Errorf("tenant is nil"))
	}

	if reservedTenant.ID == "" {
		return base.ErrInvalidParam(fmt.Errorf("tenant id is empty"))
	}

	tenants, err := s.listAllTenants(nCtx)
	if err != nil {
		return err
	}

	for _, tenant := range tenants {
		if tenant == nil || tenant.ID != reservedTenant.ID {
			continue
		}

		if tenant.Name == reservedTenant.Name && tenant.Enabled == reservedTenant.Enabled {
			return nil
		}

		if err := s.updateManyTenant(nCtx, map[string]*types.Tenant{reservedTenant.ID: reservedTenant}); err != nil {
			return fmt.Errorf("failed to update reserved tenant: %w", err)
		}

		return nil
	}

	if err := s.createManyTenant(nCtx, reservedTenant); err != nil {
		return fmt.Errorf("failed to create reserved tenant: %w", err)
	}

	return nil
}
