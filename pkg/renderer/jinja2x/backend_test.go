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

package jinja2x

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	restheader "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/header"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetBackendConfig(t *testing.T) {
	savedBackend := defaultServer.backend
	savedProcess := defaultServer.process
	t.Cleanup(func() {
		defaultServer.mu.Lock()
		defaultServer.backend = savedBackend
		defaultServer.process = savedProcess
		defaultServer.mu.Unlock()
	})

	require.ErrorContains(t, SetBackendConfig(BackendConfig{BaseURL: "http://127.0.0.1:28105"}), "token is required")
	require.ErrorContains(t, SetBackendConfig(BackendConfig{BaseURL: "ftp://127.0.0.1:28105", Token: "t"}), "invalid jinja2 backend base url")
	require.ErrorContains(t, SetBackendConfig(BackendConfig{BaseURL: "127.0.0.1:28105", Token: "t"}), "invalid jinja2 backend base url")

	defaultServer.mu.Lock()
	defaultServer.process = nil
	defaultServer.mu.Unlock()
	require.NoError(t, SetBackendConfig(BackendConfig{BaseURL: "http://127.0.0.1:28105/", Token: "secret-token"}))
	assert.Equal(t, "http://127.0.0.1:28105", defaultServer.backend.BaseURL)
	assert.Equal(t, "secret-token", defaultServer.backend.Token)

	defaultServer.mu.Lock()
	defaultServer.process = &serverProcess{}
	defaultServer.mu.Unlock()
	require.ErrorContains(t, SetBackendConfig(BackendConfig{BaseURL: "http://127.0.0.1:28105", Token: "other"}), "already started")
}

func TestClientRender_HeadersAndBackendErrorMessage(t *testing.T) {
	var (
		gotAuth      string
		gotTenantID  string
		gotRequestID string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotTenantID = r.Header.Get(restheader.BKTenantIDKey)
		gotRequestID = r.Header.Get(restheader.RequestIDKey)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "get_hosts_by_node backend error"})
	}))
	defer srv.Close()

	parsed, err := url.Parse(srv.URL)
	require.NoError(t, err)
	port := parsed.Port()
	require.NotEmpty(t, port)

	cli, err := newClient(0, "shared-token", defaultServer.renderLimits())
	require.NoError(t, err)
	cli.url = *parsed

	nCtx := contextx.New(
		context.Background(),
		contextx.WithTenantID("tenant-xyz"),
		contextx.WithMessageID("req-12345"),
	)
	_, err = cli.render(nCtx, "{{ get_hosts_by_node([]) }}", map[string]any{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 502")
	assert.Contains(t, err.Error(), "get_hosts_by_node backend error")
	assert.Equal(t, "shared-token", gotAuth)
	assert.Equal(t, "tenant-xyz", gotTenantID)
	assert.Equal(t, "req-12345", gotRequestID)

	srvPlain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(strings.Repeat("x", 32)))
	}))
	defer srvPlain.Close()
	parsedPlain, err := url.Parse(srvPlain.URL)
	require.NoError(t, err)
	cli.url = *parsedPlain
	_, err = cli.render(nCtx, "hi", map[string]any{})
	require.Error(t, err)
	assert.Equal(t, "jinja2 server returned HTTP 500", err.Error())
}
