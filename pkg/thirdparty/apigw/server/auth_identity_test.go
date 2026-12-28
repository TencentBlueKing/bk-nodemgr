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
	"testing"
	"time"

	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	apigwheader "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/header"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestBKGWJWTAuthIdentityAppStateWithoutUser(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	publicKey := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	identity := NewBKGWJWTAuthIdentityAppStateWithoutUser(publicKey)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	sign := func(appCode string, verified bool, ttl time.Duration, signer *rsa.PrivateKey) string {
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
			"app": map[string]any{"app_code": appCode, "verified": verified},
			"exp": time.Now().Add(ttl).Unix(),
		})
		signed, err := token.SignedString(signer)
		require.NoError(t, err)

		return signed
	}

	for _, tc := range []struct {
		name    string
		token   string
		allowed bool
	}{
		{"IAM without user", sign("iam", true, time.Minute, key), true},
		{"audit without user", sign("audit", true, time.Minute, key), true},
		{"missing token", "", false},
		{"unverified", sign("iam", false, time.Minute, key), false},
		{"missing app code", sign("", true, time.Minute, key), false},
		{"another verified application", sign("other", true, time.Minute, key), true},
		{"wrong signer", sign("iam", true, time.Minute, otherKey), false},
		{"expired", sign("iam", true, -time.Minute, key), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/", nil)
			ctx.Request.Header.Set(apigwheader.BKGWJWTTokenKey, tc.token)
			ctx.Request.Header.Set(apigwheader.BKGWTenantIDKey, "tenant-a")
			req := restserver.NewRequest(ctx)
			err := identity.Verify(req)
			if !tc.allowed {
				require.Error(t, err)
				require.Empty(t, req.Data().GetTenantID())
				return
			}
			require.NoError(t, err)
			require.Equal(t, "default", req.Data().GetTenantID())
			require.Empty(t, req.Data().GetBKUsername())
		})
	}
}
