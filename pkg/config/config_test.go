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

package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserManagerValidateForTenantMode(t *testing.T) {
	for _, mode := range []tenant.Mode{tenant.ModeSingle, tenant.ModeMultiple} {
		for _, legacy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_legacy_%t", mode, legacy), func(t *testing.T) {
				conf := UserManager{
					APIGatewayClient: APIGatewayClient{
						Endpoints: []string{"https://bk-user.example.com"},
						AppCode:   "bk-nodemgr",
						AppSecret: "app-secret",
						AuthMode:  "un",
					},
					UseLegacyUsername: legacy,
				}
				err := conf.ValidateForTenantMode(mode)
				if legacy && mode == tenant.ModeMultiple {
					require.ErrorContains(t, err, "legacy username only supports single-tenant mode")
					return
				}

				require.NoError(t, err)
			})
		}
	}
}

func TestIAMV4CallbackAuth(t *testing.T) {
	for _, tc := range []struct {
		name         string
		settings     string
		disableAPIGW bool
		disableBasic bool
	}{
		{name: "legacy config", disableAPIGW: true},
		{name: "both required", settings: "  disableAPIGWAuth: false"},
		{name: "gateway only", settings: "  disableAPIGWAuth: false\n  disableBasicAuth: true", disableBasic: true},
		{name: "neither", settings: "  disableBasicAuth: true", disableAPIGW: true, disableBasic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "backend.yaml")
			content := `iamV4:
  enable: true
  endpoints: ["https://iam.example.com"]
  appCode: bk_nodemgr
  appSecret: app-secret
  authMode: un
  callbackPath: /api/v3/iam/v4/resource
` + tc.settings
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			svc := NewBackendService()
			require.NoError(t, svc.LoadFromFile(path))
			assert.Equal(t, tc.disableAPIGW, svc.IAMV4.DisableAPIGWAuth)
			assert.Equal(t, tc.disableBasic, svc.IAMV4.DisableBasicAuth)
			if tc.disableAPIGW && tc.disableBasic {
				require.ErrorContains(t, svc.IAMV4.Validate(), "cannot both be true")
				return
			}
			require.NoError(t, svc.IAMV4.Validate())
		})
	}
}

func TestServicesLoadLegacyUsername(t *testing.T) {
	assert.False(t, NewBackendService().UserManager.UseLegacyUsername)
	assert.False(t, NewApplicationService().UserManager.UseLegacyUsername)

	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy_%t", legacy), func(t *testing.T) {
			configPath := filepath.Join(t.TempDir(), "config.yaml")
			content := []byte(fmt.Sprintf("userManager:\n  useLegacyUsername: %t\n", legacy))
			require.NoError(t, os.WriteFile(configPath, content, 0o600))

			backend := NewBackendService()
			require.NoError(t, backend.LoadFromFile(configPath))
			assert.Equal(t, legacy, backend.UserManager.UseLegacyUsername)

			application := NewApplicationService()
			require.NoError(t, application.LoadFromFile(configPath))
			assert.Equal(t, legacy, application.UserManager.UseLegacyUsername)
		})
	}
}

func TestApplicationService_LoadFromFileReadsHelmRenderedKeys(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "application_conf.yaml")
	configContent := []byte(`runMode: debug
tenantMode: single
bkPaaS:
  analysisScript: "<script>window.bkAnalytics=true</script>"
access:
  virtualUser: "bk-nodemgr-app"
`)
	require.NoError(t, os.WriteFile(configPath, configContent, 0o600))

	svc := NewApplicationService()
	require.NoError(t, svc.LoadFromFile(configPath))

	assert.Equal(t, RunModeDebug, svc.RunMode)
	assert.Equal(t, "<script>window.bkAnalytics=true</script>", svc.BKPaas.AnalysisScript)
	assert.Equal(t, "bk-nodemgr-app", svc.Access.VirtualUser)
	assert.Equal(t, int64(-1), svc.Front.UnassignedNetworkAreaID)
	assert.Equal(t, "[]", svc.Front.OpsOutBandProtocols)
	assert.Equal(t, "/markdown/NodeMgr/UserGuide/Introduce/Overview.md", svc.Front.BKDocsCenterNodemgrDocPath)
}

func TestApplicationService_LoadFromFileReadsDocsCenterURLParts(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "application_conf.yaml")
	configContent := []byte(`front:
  bkDocsCenterURL: "https://docs.example.com"
  bkDocsCenterNodemgrDocPath: "/custom/Overview.md"
`)
	require.NoError(t, os.WriteFile(configPath, configContent, 0o600))

	svc := NewApplicationService()
	require.NoError(t, svc.LoadFromFile(configPath))

	assert.Equal(t, "https://docs.example.com", svc.Front.BKDocsCenterURL)
	assert.Equal(t, "/custom/Overview.md", svc.Front.BKDocsCenterNodemgrDocPath)
}

func TestApplicationService_LoadFromFileReadsUnassignedNetworkAreaID(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "application_conf.yaml")
	configContent := []byte(`front:
  unassignedNetworkAreaID: 100
`)
	require.NoError(t, os.WriteFile(configPath, configContent, 0o600))

	svc := NewApplicationService()
	require.NoError(t, svc.LoadFromFile(configPath))

	assert.Equal(t, int64(100), svc.Front.UnassignedNetworkAreaID)
}

func TestApplicationService_LoadFromFileDefaultsRunMode(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "application_conf.yaml")
	configContent := []byte(`tenantMode: single
`)
	require.NoError(t, os.WriteFile(configPath, configContent, 0o600))

	svc := NewApplicationService()
	require.NoError(t, svc.LoadFromFile(configPath))

	assert.Equal(t, RunModeRelease, svc.RunMode)
}

func TestApplicationService_LoadFromFileReadsRunMode(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "application_conf.yaml")
	configContent := []byte(`runMode: release
tenantMode: single
`)
	require.NoError(t, os.WriteFile(configPath, configContent, 0o600))

	svc := NewApplicationService()
	require.NoError(t, svc.LoadFromFile(configPath))

	assert.Equal(t, RunModeRelease, svc.RunMode)
}

func TestBKLogin_ValidateRequiresBackendEndpoints(t *testing.T) {
	conf := BKLogin{
		LoginURL: "https://login.example.com",
		AuthType: LoginAuthTypeBKToken,
	}

	err := conf.Validate()

	require.ErrorContains(t, err, "endpoints of bkLogin is empty")
}

func TestFront_Validate(t *testing.T) {
	t.Parallel()

	const pathErrMsg = "front.bkSiteURL must be an absolute path without a host, query, fragment or empty segments"
	cases := []struct {
		name    string
		siteURL string
		errMsg  string
	}{
		{name: "empty keeps root deployment", siteURL: ""},
		{name: "root", siteURL: "/"},
		{name: "single segment", siteURL: "/nodemgr"},
		{name: "trailing slash", siteURL: "/nodemgr/"},
		{name: "nested segments", siteURL: "/ops/nodemgr"},
		{name: "relative path", siteURL: "nodemgr", errMsg: `front.bkSiteURL must be a site root path: parse "nodemgr": invalid URI for request`},
		{name: "absolute url", siteURL: "https://paas.example.com/nodemgr", errMsg: pathErrMsg},
		{name: "query", siteURL: "/nodemgr?x=1", errMsg: pathErrMsg},
		{name: "fragment", siteURL: "/nodemgr#top", errMsg: pathErrMsg},
		{name: "empty segment", siteURL: "/nodemgr//ops", errMsg: pathErrMsg},
		{name: "space", siteURL: "/node mgr", errMsg: pathErrMsg},
		{name: "backslash", siteURL: "/node\\mgr", errMsg: pathErrMsg},
		{name: "dot segment", siteURL: "/nodemgr/./ops", errMsg: "front.bkSiteURL must not contain dot segments"},
		{name: "double dot segment", siteURL: "/nodemgr/../ops", errMsg: "front.bkSiteURL must not contain dot segments"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			front := Front{BKSiteURL: tc.siteURL, WindowsInstallMethodDefault: "wmi"}
			err := front.Validate()
			if tc.errMsg == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.errMsg)
		})
	}
}

func TestTracing_ValidateTraceSampleRate(t *testing.T) {
	tests := []struct {
		name            string
		traceSampleRate float64
		wantErr         bool
	}{
		{
			name:            "zero sample rate",
			traceSampleRate: 0,
		},
		{
			name:            "full sample rate",
			traceSampleRate: 1,
		},
		{
			name:            "negative sample rate",
			traceSampleRate: -0.1,
			wantErr:         true,
		},
		{
			name:            "sample rate greater than one",
			traceSampleRate: 1.1,
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := Tracing{
				ExporterType: "stdout",
				GlobalService: TraceService{
					TraceSampleRate: tt.traceSampleRate,
				},
			}

			err := conf.Validate()
			if tt.wantErr {
				assert.ErrorContains(t, err, "failed to validate global service trace config")
				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestTracing_ValidateOTLPProtocol(t *testing.T) {
	tests := []struct {
		name         string
		otlpProtocol string
		wantErr      bool
	}{
		{
			name: "empty protocol",
		},
		{
			name:         "grpc protocol",
			otlpProtocol: "grpc",
		},
		{
			name:         "http protocol",
			otlpProtocol: "http",
		},
		{
			name:         "invalid protocol",
			otlpProtocol: "invalid",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := Tracing{
				ExporterType:  "otlp",
				OTLPProtocol:  tt.otlpProtocol,
				GlobalService: TraceService{},
			}

			err := conf.Validate()
			if tt.wantErr {
				assert.ErrorContains(t, err, "otlp protocol is invalid")
				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestRedisType_Validate(t *testing.T) {
	tests := []struct {
		name    string
		t       RedisType
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid standalone type",
			t:       RedisTypeStandalone,
			wantErr: false,
		},
		{
			name:    "valid sentinel type",
			t:       RedisTypeSentinel,
			wantErr: false,
		},
		{
			name:    "valid cluster type",
			t:       RedisTypeCluster,
			wantErr: false,
		},
		{
			name:    "empty type",
			t:       "",
			wantErr: true,
			errMsg:  "invalid redis type",
		},
		{
			name:    "invalid type",
			t:       "invalid",
			wantErr: true,
			errMsg:  "invalid redis type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.t.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRedis_Validate_StandaloneMode(t *testing.T) {
	tests := []struct {
		name    string
		config  Redis
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid standalone config",
			config: Redis{
				Type:     RedisTypeStandalone,
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "password",
				DB:       0,
			},
			wantErr: false,
		},
		{
			name: "empty type is rejected",
			config: Redis{
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "password",
				DB:       0,
			},
			wantErr: true,
			errMsg:  "invalid redis type",
		},
		{
			name: "missing addrs in standalone mode",
			config: Redis{
				Type:     RedisTypeStandalone,
				Addrs:    []string{},
				Password: "password",
				DB:       0,
			},
			wantErr: true,
			errMsg:  "addrs is required",
		},
		{
			name: "missing password in standalone mode",
			config: Redis{
				Type:     RedisTypeStandalone,
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "",
				DB:       0,
			},
			wantErr: true,
			errMsg:  "password of redis is empty",
		},
		{
			name: "negative db in standalone mode",
			config: Redis{
				Type:     RedisTypeStandalone,
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "password",
				DB:       -1,
			},
			wantErr: true,
			errMsg:  "db of redis must be greater than or equal to 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRedis_Validate_ClusterMode(t *testing.T) {
	tests := []struct {
		name    string
		config  Redis
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid cluster config",
			config: Redis{
				Type:     RedisTypeCluster,
				Addrs:    []string{"127.0.0.1:6379", "127.0.0.2:6379"},
				Password: "password",
			},
			wantErr: false,
		},
		{
			name: "missing addrs in cluster mode",
			config: Redis{
				Type:     RedisTypeCluster,
				Addrs:    []string{},
				Password: "password",
			},
			wantErr: true,
			errMsg:  "addrs is required in cluster mode",
		},
		{
			name: "missing password in cluster mode",
			config: Redis{
				Type:     RedisTypeCluster,
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "",
			},
			wantErr: true,
			errMsg:  "password of redis is empty",
		},
		{
			name: "cluster mode ignores db parameter",
			config: Redis{
				Type:     RedisTypeCluster,
				Addrs:    []string{"127.0.0.1:6379"},
				Password: "password",
				DB:       5, // Should be ignored in cluster mode
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRedis_Validate_SentinelMode(t *testing.T) {
	tests := []struct {
		name    string
		config  Redis
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid sentinel config",
			config: Redis{
				Type:       RedisTypeSentinel,
				Addrs:      []string{"sentinel1:26379", "sentinel2:26379", "sentinel3:26379"},
				Password:   "password",
				MasterName: "mymaster",
				DB:         0,
			},
			wantErr: false,
		},
		{
			name: "missing addrs in sentinel mode",
			config: Redis{
				Type:       RedisTypeSentinel,
				Addrs:      []string{},
				Password:   "password",
				MasterName: "mymaster",
			},
			wantErr: true,
			errMsg:  "addrs is required in sentinel mode",
		},
		{
			name: "missing master name in sentinel mode",
			config: Redis{
				Type:       RedisTypeSentinel,
				Addrs:      []string{"sentinel1:26379"},
				Password:   "password",
				MasterName: "",
			},
			wantErr: true,
			errMsg:  "masterName is required in sentinel mode",
		},
		{
			name: "missing password in sentinel mode",
			config: Redis{
				Type:       RedisTypeSentinel,
				Addrs:      []string{"sentinel1:26379"},
				Password:   "",
				MasterName: "mymaster",
			},
			wantErr: true,
			errMsg:  "password of redis is empty",
		},
		{
			name: "sentinel with db parameter",
			config: Redis{
				Type:       RedisTypeSentinel,
				Addrs:      []string{"sentinel1:26379"},
				Password:   "password",
				MasterName: "mymaster",
				DB:         1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRedis_Validate_InvalidType(t *testing.T) {
	config := Redis{
		Type:     "invalid",
		Addrs:    []string{"127.0.0.1:6379"},
		Password: "password",
	}

	err := config.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid redis type")
}

func TestDownloader_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Downloader
		wantErr bool
	}{
		{
			name:    "empty allow hosts",
			config:  Downloader{},
			wantErr: false,
		},
		{
			name:    "valid allow hosts",
			config:  Downloader{AllowHosts: []string{"github.com"}},
			wantErr: false,
		},
		{
			name:    "invalid allow hosts",
			config:  Downloader{AllowHosts: []string{""}},
			wantErr: true,
		},
		{
			name:    "invalid block hosts",
			config:  Downloader{BlockHosts: []string{" "}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTLSConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  TLSConfig
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty config",
			config:  TLSConfig{},
			wantErr: false,
		},
		{
			name: "paired inline cert and key",
			config: TLSConfig{
				Cert: "cert-content",
				Key:  "key-content",
			},
			wantErr: false,
		},
		{
			name: "paired cert and key files",
			config: TLSConfig{
				CertFile: "/tmp/cert.pem",
				KeyFile:  "/tmp/key.pem",
			},
			wantErr: false,
		},
		{
			name: "cert without key",
			config: TLSConfig{
				Cert: "cert-content",
			},
			wantErr: true,
			errMsg:  "cert and key must be both provided or both empty",
		},
		{
			name: "key file without cert",
			config: TLSConfig{
				KeyFile: "/tmp/key.pem",
			},
			wantErr: true,
			errMsg:  "cert and key must be both provided or both empty",
		},
		{
			name: "password without key",
			config: TLSConfig{
				Password: "secret",
			},
			wantErr: true,
			errMsg:  "password provided but no key specified",
		},
		{
			name: "password with key",
			config: TLSConfig{
				Cert:     "cert-content",
				Key:      "key-content",
				Password: "secret",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.ErrorContains(t, err, tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTLSConfig_ToSSLConfigPrefersInlineOverFile(t *testing.T) {
	conf := TLSConfig{
		CA:       "inline-ca",
		Cert:     "inline-cert",
		Key:      "inline-key",
		CAFile:   "/nonexistent/ca.pem",
		CertFile: "/nonexistent/cert.pem",
		KeyFile:  "/nonexistent/key.pem",
	}

	sslConf, err := conf.ToSSLConfig()

	require.NoError(t, err)
	assert.Equal(t, []byte("inline-ca"), sslConf.CA)
	assert.Equal(t, []byte("inline-cert"), sslConf.Cert)
	assert.Equal(t, []byte("inline-key"), sslConf.Key)
}

func TestTLSConfig_ToSSLConfigReadsFromFiles(t *testing.T) {
	dir := t.TempDir()
	caFile := filepath.Join(dir, "ca.pem")
	certFile := filepath.Join(dir, "cert.pem")
	keyFile := filepath.Join(dir, "key.pem")
	require.NoError(t, os.WriteFile(caFile, []byte("file-ca"), 0o600))
	require.NoError(t, os.WriteFile(certFile, []byte("file-cert"), 0o600))
	require.NoError(t, os.WriteFile(keyFile, []byte("file-key"), 0o600))

	conf := TLSConfig{
		CAFile:   caFile,
		CertFile: certFile,
		KeyFile:  keyFile,
		Password: "secret",
	}

	sslConf, err := conf.ToSSLConfig()

	require.NoError(t, err)
	assert.Equal(t, []byte("file-ca"), sslConf.CA)
	assert.Equal(t, []byte("file-cert"), sslConf.Cert)
	assert.Equal(t, []byte("file-key"), sslConf.Key)
	assert.Equal(t, "secret", sslConf.Password)
}

func TestTLSConfig_ToSSLConfigFileErrors(t *testing.T) {
	dir := t.TempDir()
	caFile := filepath.Join(dir, "ca.pem")
	keyFile := filepath.Join(dir, "key.pem")
	require.NoError(t, os.WriteFile(caFile, []byte("file-ca"), 0o600))
	require.NoError(t, os.WriteFile(keyFile, []byte("file-key"), 0o600))

	t.Run("missing cert file", func(t *testing.T) {
		conf := TLSConfig{
			CAFile:   caFile,
			CertFile: filepath.Join(dir, "missing.pem"),
			KeyFile:  keyFile,
		}

		_, err := conf.ToSSLConfig()
		assert.ErrorContains(t, err, "failed to read file")
	})

	t.Run("empty cert file", func(t *testing.T) {
		emptyFile := filepath.Join(dir, "empty.pem")
		require.NoError(t, os.WriteFile(emptyFile, nil, 0o600))
		conf := TLSConfig{
			CAFile:   caFile,
			CertFile: emptyFile,
			KeyFile:  keyFile,
		}

		_, err := conf.ToSSLConfig()
		assert.ErrorContains(t, err, "is empty")
	})
}

func TestTLSConfig_ToSSLConfigIgnoresResidualSourcesWhenDisabled(t *testing.T) {
	// CA is missing, so TLS is not enabled; residual cert/key files must not
	// be read, keeping backward compatibility with stale configs.
	conf := TLSConfig{
		InsecureSkipVerify: true,
		CertFile:           "/nonexistent/cert.pem",
		KeyFile:            "/nonexistent/key.pem",
	}

	sslConf, err := conf.ToSSLConfig()

	require.NoError(t, err)
	assert.False(t, sslConf.IsEnabled())
	assert.True(t, sslConf.InsecureSkipVerify)
	assert.Empty(t, sslConf.CA)
	assert.Empty(t, sslConf.Cert)
	assert.Empty(t, sslConf.Key)
}

func TestParseTLSConfigFromBase64(t *testing.T) {
	t.Run("valid base64", func(t *testing.T) {
		conf, err := parseTLSConfigFromBase64(
			base64.StdEncoding.EncodeToString([]byte("ca-content")),
			base64.StdEncoding.EncodeToString([]byte("cert-content")),
			base64.StdEncoding.EncodeToString([]byte("key-content")),
			"secret",
		)

		require.NoError(t, err)
		assert.Equal(t, "ca-content", conf.CA)
		assert.Equal(t, "cert-content", conf.Cert)
		assert.Equal(t, "key-content", conf.Key)
		assert.Equal(t, "secret", conf.Password)
	})

	t.Run("invalid base64", func(t *testing.T) {
		_, err := parseTLSConfigFromBase64(
			"not-valid-base64!!!",
			base64.StdEncoding.EncodeToString([]byte("cert-content")),
			base64.StdEncoding.EncodeToString([]byte("key-content")),
			"",
		)

		assert.ErrorContains(t, err, "failed to decode tls ca")
	})
}

func TestBackendService_Jinja2xLimits(t *testing.T) {
	svc := NewBackendService()
	require.NoError(t, svc.Jinja2x.Validate())
	configPath := filepath.Join(t.TempDir(), "backend.yaml")
	data := []byte("jinja2x:\n  limits:\n    maxNestedDepth: 12\n    renderTimeoutSeconds: 3\n")
	require.NoError(t, os.WriteFile(configPath, data, 0o600))
	require.NoError(t, svc.LoadFromFile(configPath))
	assert.Equal(t, Jinja2xLimits{
		MaxTemplateSizeMB: 1, MaxRequestSizeMB: 16, MaxOutputSizeMB: 8,
		MaxNestedDepth: 12, MaxLoopIterations: 10000, RenderTimeoutSeconds: 3,
	}, svc.Jinja2x.Limits)
	svc.Jinja2x.Limits.MaxLoopIterations = 0
	assert.ErrorContains(t, svc.Jinja2x.Validate(), "jinja2x.limits.maxLoopIterations")
}

func TestBackendService_Jinja2xServerDefaultsAndOverride(t *testing.T) {
	svc := NewBackendService()
	assert.Equal(t, "127.0.0.1", svc.Jinja2xServer.BindIP)
	assert.Empty(t, svc.Jinja2xServer.BindIPV6)
	assert.Equal(t, 28105, svc.Jinja2xServer.Port)
	assert.Equal(t, "backend-server-jinja2x", svc.Jinja2xServer.TraceServiceName)
	require.NoError(t, svc.Jinja2xServer.Validate())

	configPath := filepath.Join(t.TempDir(), "backend.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte("jinja2xServer:\n  port: 29105\n"), 0o600))

	loaded := NewBackendService()
	require.NoError(t, loaded.LoadFromFile(configPath))
	assert.Equal(t, 29105, loaded.Jinja2xServer.Port)
	assert.Equal(t, "127.0.0.1", loaded.Jinja2xServer.BindIP)
	require.NoError(t, loaded.Jinja2xServer.Validate())

	t.Run("ipv6 loopback only", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.BindIP = ""
		conf.BindIPV6 = "::1"
		require.NoError(t, conf.Validate())
	})

	t.Run("reject empty bind addresses", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.BindIP = ""
		conf.BindIPV6 = ""
		assert.ErrorContains(t, conf.Validate(), "bindIP and bindIPV6 are both empty")
	})

	t.Run("reject non-loopback ipv4", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.BindIP = "0.0.0.0"
		assert.ErrorContains(t, conf.Validate(), "must be an IPv4 loopback address")
	})

	t.Run("reject non-loopback ipv6", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.BindIPV6 = "::"
		assert.ErrorContains(t, conf.Validate(), "must be an IPv6 loopback address")
	})

	t.Run("reject invalid port", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.Port = 70000
		assert.ErrorContains(t, conf.Validate(), "must be between 1 and 65535")
	})

	t.Run("reject invalid shutdown timeout", func(t *testing.T) {
		conf := NewBackendService().Jinja2xServer
		conf.GracefulShutdownTimeoutSec = 0
		assert.ErrorContains(t, conf.Validate(), "gracefulShutdownTimeoutSec")
	})
}

func TestFileService_DownloaderUseEnvProxyDefaultsAndOverride(t *testing.T) {
	svc := NewFileService()
	assert.False(t, svc.Downloader.UseEnvProxy)

	configPath := filepath.Join(t.TempDir(), "file.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte("downloader:\n  useEnvProxy: true\n"), 0o600))

	loaded := NewFileService()
	require.NoError(t, loaded.LoadFromFile(configPath))
	assert.True(t, loaded.Downloader.UseEnvProxy)
}

func TestWindowsInstallMethodDefault(t *testing.T) {
	svc := NewApplicationService()
	require.Equal(t, "wmi", svc.Front.WindowsInstallMethodDefault)
	path := filepath.Join(t.TempDir(), "application.yaml")
	require.NoError(t, os.WriteFile(path, []byte("front:\n  windowsInstallMethodDefault: ''\n"), 0o600))
	require.NoError(t, svc.Load(path))
	require.Equal(t, "wmi", svc.Front.WindowsInstallMethodDefault)
	for _, method := range []string{"auto", "wmi", "ssh"} {
		svc.Front.WindowsInstallMethodDefault = method
		require.NoError(t, svc.Front.Validate())
	}
	for _, method := range []string{"", "SSH", "other"} {
		svc.Front.WindowsInstallMethodDefault = method
		require.ErrorContains(t, svc.Front.Validate(), "windowsInstallMethodDefault")
	}
}
