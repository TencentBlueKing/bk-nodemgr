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

// Package web is the web router.
package web

import (
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/application/frontsetting"
	"github.com/TencentBlueKing/bk-nodemgr/internal/application/options"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	bksaasbklogin "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/bksaas/bklogin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/version"
	"github.com/gin-gonic/gin"
)

const (
	// webUserInfoTimeout is the timeout for getting web user info from bklogin API.
	webUserInfoTimeout = 3 * time.Second

	// headerXForwardedProto is the standard proxy header carrying the original request scheme.
	headerXForwardedProto = "X-Forwarded-Proto"
)

type handler struct {
	rg                          *gin.RouterGroup
	frontSetting                frontsetting.IFrontSetting
	bkloginHandler              bksaasbklogin.IHandler
	allowedLoginRedirectOrigins []string
}

func newHandler(rg *gin.RouterGroup, capability *options.Capability) *handler {
	return &handler{
		// this is a sub router, so we can use some special middleware in it and not affect the father router.
		rg:                          rg.Group(""),
		frontSetting:                capability.FrontSetting,
		bkloginHandler:              capability.BKLoginHandler,
		allowedLoginRedirectOrigins: capability.AllowedLoginRedirectOrigins,
	}
}

// Load enables web router into gin.Engine.
func Load(rg *gin.RouterGroup, capability *options.Capability, middlewares ...gin.HandlerFunc) {
	h := newHandler(rg, capability)

	h.rg.Use(middlewares...)

	h.rg.GET("", h.Index)
}

// Index return the index page.
func (h *handler) Index(ctx *gin.Context) {
	token, cookieErr := ctx.Cookie(h.bkloginHandler.GetAuthType())

	// Redirect to the bklogin login page when the auth cookie is missing, so the user
	// is guided to login before the index page is rendered. An empty login url keeps
	// the anonymous page rendering.
	if cookieErr != nil || token == "" {
		if loginURL := h.bkloginHandler.GetLoginURL(); loginURL != "" {
			redirectURL := h.buildBKLoginRedirectURL(ctx, loginURL)
			if !h.isAllowedLoginRedirect(redirectURL) {
				http.Error(ctx.Writer, "login callback origin is not allowed", http.StatusForbidden)

				return
			}
			ctx.Redirect(http.StatusFound, redirectURL)

			return
		}
	}

	// Get login name from bklogin API for display purposes only.
	// This is not used for actual authentication logic.
	// Returns empty string if auth cookie is missing or GetWebUserInfo call fails.
	var (
		tenantID     = ""
		bkUsername   = ""
		loginName    = ""
		userTimeZone = ""
		userEmail    = ""
	)
	if token != "" {
		nCtx, cancel := contextx.WithTimeout(contextx.New(ctx.Request.Context()), webUserInfoTimeout)
		defer cancel()

		info, err := h.bkloginHandler.GetWebUserInfo(nCtx, token)
		if err != nil {
			logger.G.Biz(nCtx).Warn("failed to get web user info")
		}

		if info != nil {
			loginName = info.LoginName
			userTimeZone = info.TimeZone
			userEmail = info.Email
			bkUsername = info.BKUsername
			tenantID = info.TenantID
		}
	}

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"BK_SITE_URL":                    h.frontSetting.BKSiteURL(),
		"BK_LOGIN_URL":                   h.frontSetting.BKLoginURL(),
		"BK_REQUEST_ID_HEADER_KEY":       h.frontSetting.BKRequestIDHeaderKey(),
		"BK_PASS_ANALYTICS_SCRIPT":       h.frontSetting.BKPassAnalyticsScript(),
		"BK_USERNAME":                    bkUsername,
		"BK_IAM_SAAS_HOST":               h.frontSetting.BKIamSaaSHost(),
		"BK_USER_SAAS_HOST":              h.frontSetting.BKUserSaaSHost(),
		"USER_TIMEZONE":                  userTimeZone,
		"USER_EMAIL":                     userEmail,
		"PASSWORD_VAULT_SWITCH":          h.frontSetting.PasswordVaultSwitch(),
		"PASSWORD_VAULT_NAME":            h.frontSetting.PasswordVaultName(),
		"BK_USER_WEB_URL":                h.frontSetting.BKUserWebURL(),
		"BK_TENANT":                      tenantID,
		"BK_TENANT_MODE":                 tenant.GetMode(),
		"BK_DOMAIN":                      h.frontSetting.BKDomain(),
		"BK_DOCS_CENTER_URL":             h.frontSetting.BKDocsCenterURL(),
		"BK_SHARED_RES_BASE_JS_URL":      h.frontSetting.BKSharedResBaseJSURL(),
		"BKAPP_NAV_OPEN_SOURCE_URL":      h.frontSetting.BKAppNavOpenSourceURL(),
		"WINDOWS_WMI_PORT_DEFAULT":       h.frontSetting.WindowsWMIPortDefault(),
		"WINDOWS_INSTALL_METHOD_DEFAULT": h.frontSetting.WindowsInstallMethodDefault(),
		"WINDOWS_SSH_PORT_DEFAULT":       h.frontSetting.WindowsSSHPortDefault(),
		"UNIX_SSH_PORT_DEFAULT":          h.frontSetting.UnixSSHPortDefault(),
		"OPS_OUT_BAND_PROTOCOLS":         h.frontSetting.OpsOutBandProtocols(),
		"UNASSIGNED_NETWORK_AREA_ID":     h.frontSetting.UnassignedNetworkAreaID(),
		"ENABLE_NOTICE":                  h.frontSetting.EnableNotice(),
		"ENABLE_RUM":                     h.frontSetting.EnableRUM(),
		"RUM_APP_NAME":                   h.frontSetting.RUMAppName(),
		"RUM_ENVIRONMENT":                h.frontSetting.RUMEnvironment(),
		"APP_VERSION":                    version.VERSION,
		"LOGIN_NAME":                     loginName,
		"BK_IAM_SYSTEM_ID_BK_NODEMGR":    h.frontSetting.BKIamSystemIDBKNodemgr(),
		"BK_IAM_SYSTEM_ID_BK_CMDB":       h.frontSetting.BKIamSystemIDBKCmdb(),
	})
}

// buildBKLoginRedirectURL appends the app_code and c_url query params to the bklogin
// login url, where c_url points to the externally visible site root, so bklogin
// redirects the browser back after a successful login even when a proxy strips the prefix.
func (h *handler) buildBKLoginRedirectURL(ctx *gin.Context, loginURL string) string {
	loginURLObj, err := url.Parse(loginURL)
	if err != nil {
		// loginURL is already validated when the bklogin handler is created.
		return loginURL
	}

	// Reuse the parsed request url and fill in the absolute scheme and host to
	// build the c_url, since the server sits behind a proxy or gateway.
	cURL := *ctx.Request.URL
	cURL.Scheme = forwardedProto(ctx)
	cURL.Host = ctx.Request.Host
	cURL.Path = ""
	cURL.RawPath = ""
	cURL = *cURL.JoinPath(h.frontSetting.BKSiteURL())

	query := loginURLObj.Query()
	if appCode := h.bkloginHandler.GetAppCode(); appCode != "" {
		query.Set("app_code", appCode)
	}
	query.Set("c_url", cURL.String())
	loginURLObj.RawQuery = query.Encode()

	return loginURLObj.String()
}

// isAllowedLoginRedirect checks the final callback URL without changing its path or query.
func (h *handler) isAllowedLoginRedirect(redirectURL string) bool {
	if len(h.allowedLoginRedirectOrigins) == 0 {
		return true
	}

	loginURL, err := url.Parse(redirectURL)
	if err != nil {
		return false
	}
	callback, err := url.Parse(loginURL.Query().Get("c_url"))
	if err != nil {
		return false
	}
	if callback.Hostname() == "" || callback.User != nil || callback.Opaque != "" {
		return false
	}

	for _, raw := range h.allowedLoginRedirectOrigins {
		origin, err := url.Parse(raw)
		if err != nil {
			// Invalid entries are rejected at startup; never allow them here either.
			continue
		}
		if callback.Scheme == origin.Scheme && strings.EqualFold(callback.Hostname(), origin.Hostname()) &&
			loginRedirectPort(callback) == loginRedirectPort(origin) {

			return true
		}
	}

	return false
}

// loginRedirectPort resolves the default HTTP(S) port for origin comparisons.
func loginRedirectPort(value *url.URL) int {
	if port := value.Port(); port != "" {
		parsed, err := strconv.Atoi(port)
		if err != nil {
			return -1
		}
		if parsed < 1 || parsed > math.MaxUint16 {
			return -1
		}

		return parsed
	}

	port, err := criteria.Scheme(value.Scheme).DefaultPort()
	if err != nil {
		return -1
	}

	return port
}

// forwardedProto returns the request scheme. It checks the direct TLS connection first
// (e.g. direct https access or TLS passthrough without a proxy), then falls back to the
// standard X-Forwarded-Proto proxy header, taking the first value when multiple proxies
// are chained. It falls back to http when the header is absent or its first value is blank.
func forwardedProto(ctx *gin.Context) string {
	if ctx.Request.TLS != nil {
		return criteria.SchemeHTTPS.String()
	}

	proto := ctx.GetHeader(headerXForwardedProto)

	first, _, _ := strings.Cut(proto, ",")
	if first = strings.TrimSpace(first); first == "" {
		return criteria.SchemeHTTP.String()
	}

	return first
}
