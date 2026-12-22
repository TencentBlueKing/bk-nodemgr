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
	"errors"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/deploypolicy"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
)

// Update updates the deploy policy.
func (h *handler) Update(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.DeployPolicyUpdateReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update deploy policy, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	fields := req.ConvertFieldsToTypes()
	deployPolicies, err := req.ConvertDeployPoliciesToTypes()
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update deploy policy, failed to convert deploy policies")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	policyIDs := make([]int64, 0, len(deployPolicies))
	for _, policy := range deployPolicies {
		policyIDs = append(policyIDs, policy.DeployPolicyID)
	}
	resources := buildDeployPolicyResources(policyIDs...)
	if authErr := h.authorizer.Check(rCtx, auth.ActionDeployPolicyManage, resources); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to update deploy policy, permission denied")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}

	err = h.daoDeployPolicy.UpdateDeployPolicyFields(rCtx, fields, deployPolicies...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to update deploy policy")
		if errors.Is(err, deploypolicy.ErrInvalidDeploySpecs) {
			return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
		}

		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	resp := new(protoBackend.DeployPolicyUpdateResp)

	return resp.GetData(), nil
}
