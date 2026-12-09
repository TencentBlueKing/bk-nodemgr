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
	"strconv"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// OpenDeployPolicyPreview previews one authorized policy without executing changes.
func (h *handler) OpenDeployPolicyPreview(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.OpenDeployPolicyPreviewReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to preview deploy policy, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	if err := req.Validate(); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to preview deploy policy, failed to validate request")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	resources := []types.AuthResource{{
		SystemID: types.SystemIDNodeMgr,
		Type:     types.AuthResourceTypeDeployPolicy,
		ID:       strconv.FormatInt(req.GetDeployPolicyId(), 10),
	}}
	if err := h.authorizer.Check(rCtx, auth.ActionDeployPolicyView, resources); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to preview deploy policy, permission denied")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, err)
	}

	items, err := h.previewDeployPolicy(rCtx, req.GetDeployPolicyId())
	if err != nil {
		return nil, err
	}
	resp := new(protoBackend.OpenDeployPolicyPreviewResp)
	if err := resp.ConvertPreviewFromTypes(items); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to convert deploy policy preview")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	return resp.GetData(), nil
}
