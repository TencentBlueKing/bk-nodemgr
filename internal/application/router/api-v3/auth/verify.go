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

package auth

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoApplication "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/application/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/backend"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// CheckSystemAccess checks system access permission through the backend auth API.
func CheckSystemAccess(rCtx restserver.IContext, backendHandler backend.IHandlerAuth) error {
	_, err := backendHandler.VerifyAuth(rCtx, []*types.AuthVerifyItem{{Action: "system_access"}})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to verify system access permission")

		return resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	return nil
}

// CheckPackageTypeUpload checks package upload permission through the backend auth API.
func CheckPackageTypeUpload(rCtx restserver.IContext, backendHandler backend.IHandlerAuth, releaseType types.ReleaseType) error {
	_, err := backendHandler.VerifyAuth(rCtx, []*types.AuthVerifyItem{{
		Action: "package_type_upload",
		Resources: []types.AuthResource{{
			SystemID: types.SystemIDNodeMgr,
			Type:     types.AuthResourceTypePackageType,
			ID:       string(releaseType),
		}},
	}})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("release-type", releaseType).Error("failed to verify package upload permission")

		return resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	return nil
}

// CheckPackageView checks package view permission through the backend auth API.
// packageID is the release type for fixed packages or the name for plugins.
func CheckPackageView(rCtx restserver.IContext, backendHandler backend.IHandlerAuth, packageID string) error {
	_, err := backendHandler.VerifyAuth(rCtx, []*types.AuthVerifyItem{{
		Action: "package_view",
		Resources: []types.AuthResource{{
			SystemID: types.SystemIDNodeMgr,
			Type:     types.AuthResourceTypePackage,
			ID:       packageID,
		}},
	}})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).With("package-id", packageID).Error("failed to verify package view permission")

		return resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	return nil
}

func (h *handler) Verify(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoApplication.AuthVerifyReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to verify auth, failed to decode request body")

		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	results, err := h.backendHandler.VerifyAuth(rCtx, req.ConvertItemsToTypes())
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to verify auth")

		return nil, resterrf.ErrWrap(resterrf.ThirdpartyRequestFailed, err)
	}

	resp := new(protoApplication.AuthVerifyResp)
	resp.ConvertResultsFromTypes(results)

	return resp.GetData(), nil
}
