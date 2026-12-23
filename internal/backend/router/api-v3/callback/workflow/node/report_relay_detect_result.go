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

// Package node ...
package node

import (
	"net/http"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/internal/relay/relayconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	protoCallback "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/backend/callback"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/gin-gonic/gin"
)

// RelayReportDetectResult report relay detect info.
func (h *handler) RelayReportDetectResult(gCtx *gin.Context) {
	nCtx := contextx.New(gCtx)

	req := new(protoCallback.ReportDetectResultReq)
	if err := gCtx.BindJSON(req); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to report detect result, failed to decode request")
		gCtx.JSON(http.StatusBadRequest, err)

		return
	}

	if err := req.Validate(); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to report detect result, failed to validate request")
		gCtx.JSON(http.StatusBadRequest, err)

		return
	}

	logger.G.Biz(nCtx).With("oper-inst-id", req.GetOperInstId(), "action", req.GetActionName()).Info("report detect info")

	detectInfo := map[string]string{
		relayconstant.DetectResultCPUArchKey:       req.GetCpuArch(),
		relayconstant.DetectResultOsTypeKey:        req.GetOsType(),
		relayconstant.DetectResultConnectionDirKey: req.GetConnectionDir(),
		relayconstant.DetectResultErrMsgKey:        req.GetErrMsg(),
	}

	actionName, resultKey, ok := parseRelayDetectTarget(req.GetActionName())
	if !ok {
		gCtx.JSON(http.StatusBadRequest, "invalid relay action name or install method")

		return
	}
	dataMap := map[string]any{
		resultKey: detectInfo,
	}

	if err := h.UpsertActionInstancePrivateData(nCtx,
		req.GetOperInstId(), actionName, dataMap); err != nil {
		logger.G.Biz(nCtx).WithErr(err).Error("failed to report detect result, failed to update action private data")
		gCtx.JSON(http.StatusInternalServerError, err)

		return
	}

	gCtx.JSON(http.StatusOK, nil)
}

// parseRelayDetectTarget splits "<actionName>:<method>" into the action name and private_data key.
// Plain action names without ":" keep using relayconstant.DetectResultKey for compatibility.
// Keep in sync with pagentRelayDetectTarget in
// internal/backend/manager/workflowdef/node/action_pagent_detect_info_by_windows_auto.go.
func parseRelayDetectTarget(callbackActionName string) (string, string, bool) {
	actionName, method, found := strings.Cut(callbackActionName, ":")
	if !found {
		return callbackActionName, relayconstant.DetectResultKey, callbackActionName != ""
	}
	if actionName == "" {
		return "", "", false
	}

	switch types.NodeInstallMethod(method) {
	case types.NodeInstallMethodSSH, types.NodeInstallMethodWMI:
		return actionName, relayconstant.DetectResultKey + "_" + method, true
	default:
		return "", "", false
	}
}
