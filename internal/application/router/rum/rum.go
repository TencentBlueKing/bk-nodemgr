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

// Package rum forwards browser reports to the configured BlueKing RUM collector.
package rum

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/config"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/ratelimit"
	"github.com/gin-gonic/gin"
)

const (
	// Bound buffering and upstream work per Application replica, without queuing reports.
	maxReportBytes = 1 << 20
	maxInFlight    = 16
	reportsPerSec  = 100
	reportTimeout  = 5 * time.Second
)

// Proxy accepts only the SDK's JSON trace export, not arbitrary collector requests.
type Proxy struct {
	endpoint string
	token    string
	client   *http.Client
	limiter  ratelimit.ILimiter
	inFlight chan struct{}
	origin   http.CrossOriginProtection
}

// NewProxy creates a process-local proxy for a validated collector configuration.
func NewProxy(conf config.ApplicationRUM) (*Proxy, error) {
	limiter, err := ratelimit.NewMemory().NewLimiter("rum", ratelimit.TokenBucketRule{
		Limit: reportsPerSec, Interval: time.Second, Burst: reportsPerSec,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create RUM limiter: %w", err)
	}

	return &Proxy{
		endpoint: strings.TrimRight(conf.Endpoint, "/") + "/v1/rum",
		token:    conf.Token,
		limiter:  limiter,
		inFlight: make(chan struct{}, maxInFlight),
		client: &http.Client{
			Timeout: reportTimeout,
			// Never follow a collector redirect with the report or the server credential.
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Load registers the reporting route with the Application's basic server authentication.
func (p *Proxy) Load(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	rg.POST("/rum/v1/rum", p.admit, auth, p.report)
}

func (p *Proxy) admit(ctx *gin.Context) {
	if err := p.origin.Check(ctx.Request); err != nil {
		ctx.AbortWithStatus(http.StatusForbidden)

		return
	}
	if ctx.ContentType() != gin.MIMEJSON || ctx.GetHeader("Content-Encoding") != "" {
		ctx.AbortWithStatus(http.StatusUnsupportedMediaType)

		return
	}
	if ctx.Request.ContentLength > maxReportBytes {
		ctx.AbortWithStatus(http.StatusRequestEntityTooLarge)

		return
	}

	allowed, err := p.limiter.Allow(ctx.Request.Context())
	if err != nil || !allowed {
		ctx.AbortWithStatus(http.StatusTooManyRequests)

		return
	}
	select {
	case p.inFlight <- struct{}{}:
		defer func() { <-p.inFlight }()
		ctx.Next()
	default:
		ctx.AbortWithStatus(http.StatusTooManyRequests)
	}
}

func (p *Proxy) report(ctx *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxReportBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			ctx.Status(http.StatusRequestEntityTooLarge)

			return
		}
		ctx.Status(http.StatusBadRequest)

		return
	}
	if !json.Valid(body) {
		ctx.Status(http.StatusBadRequest)

		return
	}

	// Build a fresh request: browser cookies, authorization, query and forwarding headers stay local.
	req, err := http.NewRequestWithContext(ctx.Request.Context(), http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		ctx.Status(http.StatusInternalServerError)

		return
	}
	req.Header.Set("Content-Type", gin.MIMEJSON)
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		ctx.Status(http.StatusBadGateway)

		return
	}
	defer func() { _ = resp.Body.Close() }()

	// The exporter only needs a success status. Never expose upstream bodies or headers.
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		ctx.Status(http.StatusBadGateway)

		return
	}
	ctx.Status(http.StatusNoContent)
}
