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

package syncdata

import (
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/operation"
)

const (
	// OperDefNameCorrectArchivedBizHost defines the operation def name.
	OperDefNameCorrectArchivedBizHost = "correct_archived_biz_host"

	// OperDefNameCorrectArchivedBizHostTimeout defines the timeout for each archived business host correction operation.
	OperDefNameCorrectArchivedBizHostTimeout = 10 * time.Minute
)

// NewOperCorrectArchivedBizHost creates an operation to reconcile archived business hosts.
func NewOperCorrectArchivedBizHost(param OperParamCorrectArchivedBizHost) operation.Definition {
	return &operCorrectArchivedBizHost{
		param: param,
	}
}

type operCorrectArchivedBizHost struct {
	param OperParamCorrectArchivedBizHost
}

// OperParamCorrectArchivedBizHost defines the parameters for operCorrectArchivedBizHost.
type OperParamCorrectArchivedBizHost struct {
	TenantID string  `json:"tenant_id"`
	Operator string  `json:"operator"`
	BizIDs   []int64 `json:"biz_ids,omitempty"`
	HostIDs  []int64 `json:"host_ids,omitempty"`
}

// Name returns the name.
func (oper *operCorrectArchivedBizHost) Name() string {
	return OperDefNameCorrectArchivedBizHost
}

// ActionDefNames returns the action def names.
func (oper *operCorrectArchivedBizHost) ActionDefNames() []string {
	return []string{
		ActionNameCorrectArchivedBizHost,
	}
}

// DefaultParameters returns the default parameters.
func (oper *operCorrectArchivedBizHost) DefaultParameters() operation.Param {
	return operation.Param{
		Timeout:     OperDefNameCorrectArchivedBizHostTimeout,
		InitContent: conv.StructToMapIgnoreError(oper.param),
	}
}

// ExtraExecutionName returns the extra execution definition name.
func (oper *operCorrectArchivedBizHost) ExtraExecutionName() string {
	return ""
}
