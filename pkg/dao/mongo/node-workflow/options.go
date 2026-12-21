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

package nodeworkflow

import (
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
)

// OptFn provides filtering options.
type OptFn = base.OptFn

// WithWorkflowID filters by workflow ID.
func WithWorkflowID(workflowIDs ...string) OptFn {
	return base.WithValues(FieldKeyWorkflowID, workflowIDs...)
}

// WithTriggerID filters by trigger ID.
func WithTriggerID(triggerIDs ...string) OptFn {
	return base.WithValues(FieldKeyTriggerID, triggerIDs...)
}

// WithoutWorkflowID filters by not contains workflow ID.
func WithoutWorkflowID(workflowIDs ...string) OptFn {
	return base.WithoutValues(FieldKeyWorkflowID, workflowIDs...)
}

// WithStatus filters by status.
func WithStatus(statuses ...types.NodeWorkflowStatus) OptFn {
	return base.WithValues(FieldKeyStatus, types.NodeWorkflowStatusListToStringList(statuses)...)
}

// WithoutStatus filters by not contains status.
func WithoutStatus(statuses ...types.NodeWorkflowStatus) OptFn {
	return base.WithoutValues(FieldKeyStatus, types.NodeWorkflowStatusListToStringList(statuses)...)
}

// WithType filters by type.
func WithType(nodeWorkflowTypes ...types.NodeWorkflowType) OptFn {
	return base.WithValues(FieldKeyType, types.NodeWorkflowTypeListToStringList(nodeWorkflowTypes)...)
}

// WithoutType filters by not contains type.
func WithoutType(nodeWorkflowTypes ...types.NodeWorkflowType) OptFn {
	return base.WithoutValues(FieldKeyType, types.NodeWorkflowTypeListToStringList(nodeWorkflowTypes)...)
}

// WithBizID filters by biz-id.
func WithBizID(bizIDs ...int64) OptFn {
	return base.WithValues(FieldKeyBizID, bizIDs...)
}

// WithoutBizID filters by not contains biz-id.
func WithoutBizID(bizID ...int64) OptFn {
	return base.WithoutValues(FieldKeyBizID, bizID...)
}

// WithDeployPolicyID filters by deploy policy ID.
func WithDeployPolicyID(deployPolicyIDs ...int64) OptFn {
	return base.WithValues(FieldKeyDeployPolicyIDs, deployPolicyIDs...)
}

// WithoutDeployPolicyID filters by not contains deploy policy ID.
func WithoutDeployPolicyID(deployPolicyIDs ...int64) OptFn {
	return base.WithoutValues(FieldKeyDeployPolicyIDs, deployPolicyIDs...)
}

// WithOperator filters by operator.
func WithOperator(operator ...string) OptFn {
	return base.WithValues(FieldKeyOperator, operator...)
}

// WithoutOperator filters by not contains operator.
func WithoutOperator(operator ...string) OptFn {
	return base.WithoutValues(FieldKeyOperator, operator...)
}

// WithOperateTimeRange filters by operate-time.
func WithOperateTimeRange(timeRange types.TimeRange) OptFn {
	return base.WithTimeRange(FieldKeyOperateTime, timeRange.StartTime, timeRange.EndTime)
}

// WithOperateTimeAtOrBefore includes workflows operated at or before the boundary, including undated legacy records.
func WithOperateTimeAtOrBefore(boundary time.Time) OptFn {
	return func(filter bson.D) bson.D {
		return bson.D{{Key: "$and", Value: bson.A{filter, bson.D{{Key: "$or", Value: bson.A{
			bson.M{FieldKeyOperateTime: bson.M{"$lte": boundary}},
			bson.M{FieldKeyOperateTime: bson.M{"$exists": false}},
		}}}}}}
	}
}

// WithOperateOrUpdateTimeRange includes workflows operated or updated within the inclusive range.
func WithOperateOrUpdateTimeRange(timeRange types.TimeRange) OptFn {
	return func(filter bson.D) bson.D {
		created := WithOperateTimeRange(timeRange)(bson.D{})
		updated := base.WithUpdateAtTimeRange(timeRange)(bson.D{})

		return bson.D{{Key: "$and", Value: bson.A{filter,
			bson.D{{Key: "$or", Value: bson.A{created, updated}}},
		}}}
	}
}

// WithNodeRole filters by node-role.
func WithNodeRole(nodeRoles ...string) OptFn {
	return base.WithValues(FieldKeyNodeRoles, nodeRoles...)
}

// WithoutNodeRole filters by not contains node-role.
func WithoutNodeRole(nodeRoles ...string) OptFn {
	return base.WithoutValues(FieldKeyNodeRoles, nodeRoles...)
}
