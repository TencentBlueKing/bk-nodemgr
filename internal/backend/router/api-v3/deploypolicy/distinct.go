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
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Distinct queries selected policy field values using list conditions.
func (h *handler) Distinct(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.DeployPolicyDistinctReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to distinct deploy policy, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	conditions, err := req.ConvertConditionsToTypes()
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to distinct deploy policy, failed to convert conditions")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	var requestedIDs []int64
	if conditions.ExactInclude != nil {
		requestedIDs = conditions.ExactInclude.DeployPolicyID
	}
	ids, scopeIsAny, err := h.narrowAuthorizedDeployPolicyIDs(rCtx, auth.ActionDeployPolicyView, requestedIDs)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to distinct deploy policy, failed to resolve authorized policies")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}
	if !scopeIsAny && len(ids) > 0 {
		if conditions.ExactInclude == nil {
			conditions.ExactInclude = &types.DeployPolicyExactFields{}
		}
		conditions.ExactInclude.DeployPolicyID = ids
	}

	var result *types.DeployPolicyDistinctResult
	// Empty ID filters are unrestricted in storage.
	if scopeIsAny || len(ids) > 0 {
		result, err = h.daoDeployPolicy.DistinctDeployPolicy(rCtx, req.ConvertDistinctFieldToTypes(), conditions)
		if err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to distinct deploy policy")
			return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
		}
	}

	resp := new(protoBackend.DeployPolicyDistinctResp)
	resp.ConvertResultFromTypes(result)

	return resp.GetData(), nil
}
