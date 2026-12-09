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
	"errors"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoBackend "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/api/v3"
	resterrf "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/errf"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// RemoveSubConfigNoReload removes plugin sub config without process state check or reload.
func (h *handler) RemoveSubConfigNoReload(rCtx restserver.IContext) (interface{}, error) {
	req := new(protoBackend.PluginRemoveSubConfigNoReloadReq)
	if err := rCtx.BindJSON(req); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to remove plugin subconfig no reload, failed to decode request body.")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}
	if err := req.Validate(); err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to remove plugin subconfig no reload, request validation failed.")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	reqHostIDs := req.GetHostIDs()
	if len(reqHostIDs) == 0 {
		logger.G.Biz(rCtx).Error("failed to remove plugin subconfig no reload, target hosts are empty")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, errEmptyPluginOperateTargets)
	}

	hostTopoMapping, err := h.daoHost.GetHostTopoRelationMapping(rCtx, reqHostIDs...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to remove plugin subconfig no reload, failed to get host topo mapping.")
		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	targets := conv.SliceToSlice(req.GetPlugin(),
		func(item *protoBackend.PluginRemoveSubConfigNoReloadReq_RemoveSubConfigInfo) removeSubConfigTarget {
			return removeSubConfigTarget{
				HostID:             item.GetBkHostId(),
				PluginName:         item.GetPluginName(),
				ConfigTemplateName: item.GetConfigTemplateName(),
				ConfigFileName:     item.GetConfigFileName(),
			}
		})
	if authErr := h.authorizePluginOperate(rCtx, conv.SliceToSlice(targets, func(target removeSubConfigTarget) *types.PluginDeploymentParam {
		return &types.PluginDeploymentParam{
			BizID:      hostTopoMapping[target.HostID].BizID,
			PluginName: target.PluginName,
		}
	})...); authErr != nil {
		logger.G.Biz(rCtx).WithErr(authErr).Error("failed to remove plugin subconfig no reload, permission denied.")
		return nil, resterrf.ErrWrap(resterrf.PermissionDenied, authErr)
	}

	pluginDeploymentParam, err := h.generateDeployParams(rCtx, hostTopoMapping, targets)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).
			Error("failed to remove plugin subconfig no reload, generate deploy params failed.")

		if errors.Is(err, errInvalidRemoveSubConfigTarget) {
			return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
		}

		return nil, resterrf.ErrWrap(resterrf.DBExecCmdFailed, err)
	}

	pluginDeployments, hostIDs, bizIDs, err := types.NewPluginDeploymentsByParams(
		rCtx.TenantID(), types.PluginDeploymentTransferOptionsOnlyTransferInstaller(), pluginDeploymentParam...)
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to remove plugin subconfig no reload, failed to generate plugin deployments.")
		return nil, resterrf.ErrWrap(resterrf.InvalidParameter, err)
	}

	workflowID, err := h.pluginMgrIface.LaunchRemovePluginSubConfigNoReload(rCtx, types.RemovePluginSubConfigParam{
		Type:              types.PluginWorkflowTypeRemovePluginSubConfigNoReload,
		HostIDs:           hostIDs,
		BizIDs:            bizIDs,
		Operator:          rCtx.BKUsername(),
		PluginDeployments: pluginDeployments,
	})
	if err != nil {
		logger.G.Biz(rCtx).WithErr(err).Error("failed to remove plugin subconfig no reload.")
		return nil, resterrf.ErrWrap(resterrf.BackendOperateFailed, err)
	}

	respData := &protoBackend.PluginRemoveSubConfigNoReloadResp_Data{
		WorkflowId: workflowID,
	}

	logger.G.Biz(rCtx).With("workflow-id", workflowID).Info("launched remove plugin subconfig no reload workflow")

	return respData, nil
}
