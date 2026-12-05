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

// OperDefNameCorrectAllUnknownNodeStatus defines the tenant-wide node expiry generation operation name.
const OperDefNameCorrectAllUnknownNodeStatus = "correct_all_unknown_node_status"

// NewOperCorrectAllUnknownNodeStatus creates a tenant-wide node expiry generation operation.
func NewOperCorrectAllUnknownNodeStatus(param OperParamCorrectAllUnknownNodeStatus) operation.Definition {
	return &operCorrectAllUnknownNodeStatus{param: param}
}

type operCorrectAllUnknownNodeStatus struct {
	param OperParamCorrectAllUnknownNodeStatus
}

// OperParamCorrectAllUnknownNodeStatus defines the tenant-wide node expiry correction parameters.
type OperParamCorrectAllUnknownNodeStatus struct {
	TenantID string `json:"tenant_id"`
	Operator string `json:"operator"`
}

// Name returns the all-host operation definition name.
func (oper *operCorrectAllUnknownNodeStatus) Name() string {
	return OperDefNameCorrectAllUnknownNodeStatus
}

// ActionDefNames returns the correction action definition.
func (oper *operCorrectAllUnknownNodeStatus) ActionDefNames() []string {
	return []string{
		ActionNameGenOperCorrectUnknownNodeStatus,
	}
}

// DefaultParameters returns the all-host operation parameters.
func (oper *operCorrectAllUnknownNodeStatus) DefaultParameters() operation.Param {
	return operation.Param{
		Timeout:     10 * time.Minute, // nolint: mnd
		InitContent: conv.StructToMapIgnoreError(oper.param),
	}
}

// ExtraExecutionName returns the extra execution definition name.
func (oper *operCorrectAllUnknownNodeStatus) ExtraExecutionName() string {
	return ""
}
