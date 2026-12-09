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

package plugin

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
)

// InstallUniform installs one plugin on multiple hosts with shared installation parameters.
func (h *handler) InstallUniform(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.PluginInstallUniformReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to install plugin uniformly, failed to decode request body")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	if len(req.GetBkHostId()) == 0 {
		logger.G.Biz(rCtx).Error("failed to install plugin uniformly, target hosts are empty")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, errEmptyPluginOperateTargets)
	}

	hostTopoMapping, err := h.daoHost.GetHostTopoRelationMapping(rCtx, req.GetBkHostId()...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to install plugin uniformly, failed to get host topo mapping")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	params := req.ConvertParamToTypesWithHostTopoMapping(hostTopoMapping)
	if authErr := h.authorizePluginOperate(rCtx, params...); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).With("plugin-name", req.GetPluginName()).
			Error("failed to install plugin uniformly, permission denied")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}
	policy := h.resolvePluginCompatibilityModePolicy(rCtx)
	applyPluginCompatibilityModePolicy(policy, rCtx.TenantID(), params...)

	workflowID, err := h.installPlugin(rCtx, params)
	if err != nil {
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	if err := h.ensurePluginV2(rCtx, true, params); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to ensure plugin v2")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	logger.G.Biz(rCtx).With("workflow-id", workflowID).Info("launched uniform install plugin workflow")

	return &protoBackend.PluginInstallUniformResp_Data{WorkflowId: workflowID}, nil
}
