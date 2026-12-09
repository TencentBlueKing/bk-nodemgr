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

// nolint: revive
package plugin

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// InstallNoStart defines the handler that delivers the plugin package and configs to hosts
// without starting the plugin process. It does not involve the plugin compatibility mode.
func (h *handler) InstallNoStart(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.PluginInstallNoStartReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to install plugin without start, failed to decode request body.")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	reqHostIDs := req.GetHostIDs()
	if len(reqHostIDs) == 0 {
		logger.G.Biz(rCtx).Error("failed to install plugin without start, target hosts are empty")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, errEmptyPluginOperateTargets)
	}

	hostTopoMapping, err := h.daoHost.GetHostTopoRelationMapping(rCtx, reqHostIDs...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).
			Error("failed to install plugin without start, failed to get host topo mapping.")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	pluginDeploymentParam := req.ConvertParamToTypesWithHostTopoMapping(hostTopoMapping)
	if authErr := h.authorizePluginOperate(rCtx, pluginDeploymentParam...); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to install plugin without start, permission denied.")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}
	// The compatibility mode is not involved: neither the compatibility mode policy is applied,
	// nor the v2 plugin is ensured.
	if err = h.preparePluginDeploymentParams(rCtx, pluginDeploymentParam...); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to install plugin without start, failed to prepare plugin deployments.")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	pluginDeployments, hostIDs, bizIDs, err := types.NewPluginDeploymentsByParams(
		rCtx.TenantID(), types.PluginDeploymentTransferOptionsAll(), pluginDeploymentParam...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).
			Error("failed to install plugin without start, failed to generate plugin deployments.")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	workflowID, err := h.pluginMgrIface.LaunchInstallPluginNoStart(rCtx, types.InstallPluginParam{
		Type:              types.PluginWorkflowTypeInstallNoStart,
		HostIDs:           hostIDs,
		BizIDs:            bizIDs,
		Operator:          rCtx.BKUsername(),
		PluginDeployments: pluginDeployments,
	})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to install plugin without start.")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	logger.G.Biz(rCtx).With("workflow-id", workflowID).Info("launched install plugin without start workflow")

	return &protoBackend.PluginInstallNoStartResp_Data{WorkflowId: workflowID}, nil
}
