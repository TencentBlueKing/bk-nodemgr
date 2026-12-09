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

package deploypolicy

import (
	"fmt"
	"slices"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
)

// DistinctDsuID returns distinct deployment service unit IDs by conditions.
func (h *Handler) DistinctDsuID(nCtx contextx.IContext, opts ...OptFn) ([]int64, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	values, err := h.tenantDao(nCtx.TenantID()).DistinctInt64(nCtx, FieldKeyDsuID, filter, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to distinct deploy policy dsu IDs: %w", err)
	}
	slices.Sort(values)

	return values, nil
}

// DistinctEnabled returns distinct enabled states by conditions.
func (h *Handler) DistinctEnabled(nCtx contextx.IContext, opts ...OptFn) ([]bool, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	values, err := h.tenantDao(nCtx.TenantID()).GetClient().Distinct(nCtx, FieldKeyEnabled, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to distinct deploy policy enabled states: %w", err)
	}
	result := make([]bool, 0, len(values))
	for _, value := range values {
		if enabled, ok := value.(bool); ok {
			result = append(result, enabled)
		}
	}
	slices.SortFunc(result, func(a, b bool) int {
		if a == b {
			return 0
		}
		if !a {
			return -1
		}

		return 1
	})

	return result, nil
}

// DistinctOperator returns distinct policy operators by conditions.
func (h *Handler) DistinctOperator(nCtx contextx.IContext, opts ...OptFn) ([]string, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	values, err := h.tenantDao(nCtx.TenantID()).DistinctString(nCtx, FieldKeyOperator, filter, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to distinct deploy policy operators: %w", err)
	}
	slices.Sort(values)

	return values, nil
}
