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

// Package callback handles the callback request.
package callback

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/relay/options"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/relayhandler"
	"github.com/gin-gonic/gin"
)

const (
	defaultRequestTimeout      = 5 * time.Second
	maxCallbackRequestBodySize = 1 << 20
)

type handler struct {
	rg     *gin.RouterGroup
	client relayhandler.ICallbackClient
}

func (h *handler) request(gCtx *gin.Context) {
	gCtx.Request.Body = http.MaxBytesReader(gCtx.Writer, gCtx.Request.Body, maxCallbackRequestBodySize)
	content, err := io.ReadAll(gCtx.Request.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			gCtx.JSON(http.StatusRequestEntityTooLarge, gin.H{"message": "request body too large"})

			return
		}

		gCtx.JSON(http.StatusInternalServerError, err)

		return
	}

	// create a new context with timeout
	nCtx, cancel := contextx.WithTimeout(contextx.New(gCtx), defaultRequestTimeout)
	defer cancel()

	logger.G.Biz(nCtx).With("url", gCtx.Request.URL.Path).Info("request to callback")
	resp, statusCode, err := h.client.RequestCallback(nCtx, gCtx.Request.Method, gCtx.Request.URL.EscapedPath(), gCtx.Request.URL.RawQuery, content)
	if err != nil {
		logger.G.Biz(nCtx).WithErr(err).With("url", gCtx.Request.URL.Path).Error("failed to request to callback")
		gCtx.JSON(statusCode, err)

		return
	}

	logger.G.Biz(nCtx).With("url", gCtx.Request.URL.Path).Info("response from callback")
	gCtx.Data(statusCode, "application/json; charset=utf-8", resp)
}

func newHandler(rg *gin.RouterGroup, capability *options.Capability) *handler {
	return &handler{
		// this is a sub router, so we can use some special middleware in it and not affect the father router.
		rg:     rg.Group("/callback"),
		client: capability.Messager,
	}
}

// Load register the callback router.
func Load(rg *gin.RouterGroup, capability *options.Capability) {
	h := newHandler(rg, capability)

	h.rg.POST("/*path", h.request)
	h.rg.GET("/*path", h.request)
}
