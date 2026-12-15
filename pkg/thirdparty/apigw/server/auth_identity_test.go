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

package server

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	apigwheader "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/header"
)

func TestGatewayAuthIdentityTenant(t *testing.T) {
	mode, configured := configureGatewayTestTenantMode(t)
	if !configured {
		return
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
	})

	cases := []struct {
		name         string
		headerTenant string
		appMode      string
		appTenant    string
		userTenant   string
		userVerified bool
		wantMultiple bool
	}{
		{name: "legacy_missing_tenant_claims", headerTenant: "tenant-a"},
		{name: "legacy_verified_user_missing_tenant_claims", userVerified: true},
		{name: "single_app_same_tenant", headerTenant: "tenant-a", appMode: appTenantModeSingle, appTenant: "tenant-a", wantMultiple: true},
		{name: "single_app_other_tenant", headerTenant: "tenant-b", appMode: appTenantModeSingle, appTenant: "tenant-a"},
		{name: "single_app_missing_tenant", headerTenant: "tenant-a", appMode: appTenantModeSingle},
		{name: "missing_app_mode", headerTenant: "tenant-a", appTenant: "tenant-a"},
		{name: "unknown_app_mode", headerTenant: "tenant-a", appMode: "unknown", appTenant: "tenant-a"},
		{name: "global_app_selects_target", headerTenant: "tenant-b", appMode: appTenantModeGlobal, appTenant: "system", wantMultiple: true},
		{name: "missing_header", appMode: appTenantModeGlobal},
		{name: "invalid_header", headerTenant: "INVALID", appMode: appTenantModeGlobal},
		{
			name: "verified_user_same_tenant", headerTenant: "tenant-a", appMode: appTenantModeSingle, appTenant: "tenant-a",
			userTenant: "tenant-a", userVerified: true, wantMultiple: true,
		},
		{
			name: "verified_user_other_tenant", headerTenant: "tenant-a", appMode: appTenantModeSingle, appTenant: "tenant-a",
			userTenant: "tenant-b", userVerified: true,
		},
		{
			name: "global_app_verified_user_same_tenant", headerTenant: "tenant-b", appMode: appTenantModeGlobal, appTenant: "system",
			userTenant: "tenant-b", userVerified: true, wantMultiple: true,
		},
		{
			name: "global_app_cannot_override_verified_user", headerTenant: "tenant-b", appMode: appTenantModeGlobal, appTenant: "system",
			userTenant: "tenant-a", userVerified: true,
		},
		{
			name: "verified_user_missing_tenant", headerTenant: "tenant-a", appMode: appTenantModeGlobal, userVerified: true,
		},
		{
			name: "unverified_user_tenant_is_not_authoritative", headerTenant: "tenant-a", appMode: appTenantModeSingle, appTenant: "tenant-a",
			userTenant: "tenant-b", wantMultiple: true,
		},
	}
	identities := []struct {
		name         string
		identity     restserver.IAuthIdentity
		requiresUser bool
	}{
		{name: "application", identity: NewBKGWJWTAuthIdentity(publicKey)},
		{name: "user", identity: NewBKGWJWTAuthIdentityUserState(publicKey), requiresUser: true},
	}

	for _, identity := range identities {
		t.Run(identity.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					appClaims := map[string]any{"app_code": "test-app", "verified": true}
					if tc.appMode != "" {
						appClaims["tenant_mode"] = tc.appMode
					}
					if tc.appTenant != "" {
						appClaims["tenant_id"] = tc.appTenant
					}
					userClaims := map[string]any{"username": "test-user", "verified": tc.userVerified}
					if tc.userTenant != "" {
						userClaims["tenant_id"] = tc.userTenant
					}
					token, err := jwt.NewWithClaims(jwt.SigningMethodRS512, jwt.MapClaims{
						"app": appClaims, "user": userClaims,
					}).SignedString(privateKey)
					if err != nil {
						t.Fatal(err)
					}
					request := newGatewayTestRequest(token, tc.headerTenant)
					err = identity.identity.Verify(request)
					wantSuccess := mode == tenant.ModeSingle || tc.wantMultiple
					if identity.requiresUser && !tc.userVerified {
						wantSuccess = false
					}
					if !wantSuccess {
						if err != nil {
							if got := request.Data().GetTenantID(); got != "" {
								t.Fatalf("rejected request acquired tenant %q", got)
							}
							return
						}
						t.Fatal("expected authentication to reject the request")
					}
					if err != nil {
						t.Fatal(err)
					}
					wantTenant := tc.headerTenant
					if mode == tenant.ModeSingle {
						wantTenant = tenant.SingleModeTenantID
					}
					if got := request.Data().GetTenantID(); got != wantTenant {
						t.Errorf("tenant = %q, want %q", got, wantTenant)
					}
					if got := request.Data().GetBKUsername(); got != "test-user" {
						t.Errorf("username = %q, want test-user", got)
					}
				})
			}
			testGatewayRejectedTokens(t, identity.identity, privateKey)
		})
	}
}

func testGatewayRejectedTokens(t *testing.T, identity restserver.IAuthIdentity, privateKey *rsa.PrivateKey) {
	t.Helper()
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		key         *rsa.PrivateKey
		appVerified bool
	}{
		{name: "wrong_signing_key", key: otherKey, appVerified: true},
		{name: "unverified_application", key: privateKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, err := jwt.NewWithClaims(jwt.SigningMethodRS512, jwt.MapClaims{
				"app": map[string]any{
					"app_code": "test-app", "verified": tc.appVerified, "tenant_mode": appTenantModeSingle, "tenant_id": "tenant-a",
				},
				"user": map[string]any{"username": "test-user", "verified": true, "tenant_id": "tenant-a"},
			}).SignedString(tc.key)
			if err != nil {
				t.Fatal(err)
			}
			request := newGatewayTestRequest(token, "tenant-a")
			if err := identity.Verify(request); err != nil {
				if got := request.Data().GetTenantID(); got != "" {
					t.Fatalf("rejected request acquired tenant %q", got)
				}
				return
			}
			t.Fatal("expected authentication to reject the token")
		})
	}
}

func configureGatewayTestTenantMode(t *testing.T) (tenant.Mode, bool) {
	t.Helper()
	const modeEnv = "NODEMGR_APIGW_TEST_TENANT_MODE"
	mode := tenant.Mode(os.Getenv(modeEnv))
	if mode != "" {
		if err := mode.Validate(); err != nil {
			t.Fatal(err)
		}
		tenant.SetMode(mode)
		return mode, true
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []tenant.Mode{tenant.ModeSingle, tenant.ModeMultiple} {
		t.Run(string(mode), func(t *testing.T) {
			// Tenant mode is a once-only startup setting; isolate each mode in its own process.
			cmd := exec.Command(executable, "-test.run=^TestGatewayAuthIdentityTenant$", "-test.v")
			cmd.Env = append(os.Environ(), modeEnv+"="+string(mode))
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("tenant mode test failed: %v\n%s", err, output)
			}
		})
	}
	return "", false
}

func newGatewayTestRequest(token, tenantID string) *restserver.Request {
	gCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	gCtx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	gCtx.Request.Header.Set(apigwheader.BKGWJWTTokenKey, token)
	gCtx.Request.Header.Set(apigwheader.BKGWTenantIDKey, tenantID)
	return restserver.NewRequest(gCtx)
}
