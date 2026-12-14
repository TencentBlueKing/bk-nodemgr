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

// List lists the deploy policies.
func (h *handler) List(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.DeployPolicyListReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	conditions, err := req.ConvertConditionsToTypes()
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to convert conditions")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	// Validate pagination before an empty authorized scope can short-circuit the query.
	var page types.Page
	if !req.GetOnlyCount() {
		page, err = req.ConvertPageToTypes()
		if err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to convert page")
			return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
		}
	}

	requestedIDs := req.GetExactIncludeConditions().GetDeployPolicyId()
	ids, scopeIsAny, err := h.narrowAuthorizedDeployPolicyIDs(rCtx, auth.ActionDeployPolicyView, requestedIDs)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to resolve authorized policies")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}

	resp := new(protoBackend.DeployPolicyListResp)
	// An empty ID filter means unrestricted in storage, so never query with an empty restricted scope.
	if !scopeIsAny && len(ids) == 0 {
		if err := resp.ConvertDeployPoliciesFromTypes(0, nil); err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to convert deploy policies")
			return nil, resterrf.ErrWrap(resterrf.Aborted, err)
		}

		return resp.GetData(), nil
	}

	if !scopeIsAny {
		if conditions.ExactInclude == nil {
			conditions.ExactInclude = &types.DeployPolicyExactFields{}
		}
		conditions.ExactInclude.DeployPolicyID = ids
	}

	if req.GetOnlyCount() {
		total, err := h.daoDeployPolicy.CountDeployPolicies(rCtx, conditions)
		if err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies")
			return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
		}
		if err := resp.ConvertDeployPoliciesFromTypes(total, nil); err != nil {
			logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to convert deploy policies")
			return nil, resterrf.ErrWrap(resterrf.Aborted, err)
		}

		return resp.GetData(), nil
	}

	policies, total, err := h.daoDeployPolicy.ListDeployPolicies(rCtx, page, conditions)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	if err := resp.ConvertDeployPoliciesFromTypes(total, policies); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to list deploy policies, failed to convert deploy policies")
		return nil, resterrf.ErrWrap(resterrf.Aborted, err)
	}

	return resp.GetData(), nil
}
