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
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/config"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/ratelimit"
	"github.com/gin-gonic/gin"
)

const (
	// ReportPath is the same-origin endpoint for browser RUM reports.
	ReportPath = "/rum/v1/rum"

	// Bound buffering and upstream work per Application replica, without queuing reports.
	maxReportBytes = 1 << 20
	maxInFlight    = 16
	reportsPerSec  = 100
	reportTimeout  = 5 * time.Second
)

// Proxy accepts only the SDK's JSON trace export, not arbitrary collector requests.
type Proxy struct {
	endpoint   string
	token      string
	client     *http.Client
	limiter    ratelimit.ILimiter
	logLimiter ratelimit.ILimiter
	inFlight   chan struct{}
	origin     http.CrossOriginProtection
}

// NewProxy creates a process-local proxy for a validated collector configuration.
func NewProxy(conf config.ApplicationRUM) (*Proxy, error) {
	limits := ratelimit.NewMemory()
	limiter, err := limits.NewLimiter("rum", ratelimit.TokenBucketRule{
		Limit: reportsPerSec, Interval: time.Second, Burst: reportsPerSec,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create RUM limiter: %w", err)
	}

	// Bound log volume during collector outages independently of report admission.
	logLimiter, err := limits.NewLimiter("rum-log", ratelimit.TokenBucketRule{
		Limit: 1, Interval: time.Second, Burst: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create RUM log limiter: %w", err)
	}

	return &Proxy{
		endpoint:   conf.Endpoint,
		token:      conf.Token,
		limiter:    limiter,
		logLimiter: logLimiter,
		inFlight:   make(chan struct{}, maxInFlight),
		client: &http.Client{
			Timeout: reportTimeout,
			// Never follow a collector redirect with the report or the server credential.
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Load registers the reporting route with the Application's basic server authentication.
func (p *Proxy) Load(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	rg.POST(ReportPath, p.admit, auth, p.report)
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

	start := time.Now()
	resp, err := p.client.Do(req)
	if err != nil {
		p.logForwardFailure(ctx, time.Since(start), 0, err)
		ctx.Status(http.StatusBadGateway)

		return
	}
	defer func() { _ = resp.Body.Close() }()

	// The exporter only needs a success status. Never expose upstream bodies or headers.
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		p.logForwardFailure(ctx, time.Since(start), resp.StatusCode, nil)
		ctx.Status(http.StatusBadGateway)

		return
	}
	ctx.Status(http.StatusNoContent)
}

func (p *Proxy) logForwardFailure(ctx *gin.Context, cost time.Duration, status int, cause error) {
	allowed, err := p.logLimiter.Allow(ctx.Request.Context())
	if err != nil || !allowed {
		return
	}

	rCtx, err := restserver.GenRestContext(ctx)
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to get RUM request context")

		return
	}
	log := logger.G.Biz(rCtx).WithDuration(cost)
	if cause != nil {
		log.WithErr(collectorError(cause)).Error("failed to forward RUM report")

		return
	}
	log.With("upstream-status", status).Error("failed to forward RUM report")
}

// HTTP errors may include the collector URL, query credentials or untrusted response text.
// Only retain known safe diagnostics, never the formatted error chain.
func collectorError(err error) error {
	var (
		dnsErr  *net.DNSError
		certErr *tls.CertificateVerificationError
		netErr  net.Error
		opErr   *net.OpError
		errno   syscall.Errno
	)
	switch {
	case errors.As(err, &dnsErr):
		return errors.New("DNS lookup failed")
	case errors.As(err, &certErr):
		return errors.New("TLS certificate verification failed")
	case errors.As(err, &netErr) && netErr.Timeout():
		return errors.New("collector request timed out")
	case errors.As(err, &errno):
		return errno
	case errors.As(err, &opErr) && opErr.Op == "remote error":
		// crypto/tls wraps the peer's TLS alert in a remote operation error.
		return opErr.Err
	default:
		return fmt.Errorf("collector request failed (%T)", errors.Unwrap(err))
	}
}
