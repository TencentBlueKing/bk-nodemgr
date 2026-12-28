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

// Package config ...
package config

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"gopkg.in/yaml.v2"
)

const (
	// run mode default values.
	defaultApplicationRunMode = RunModeRelease

	// tenant mode default values.
	defaultApplicationTenantMode = tenant.ModeSingle

	// front config default values.
	defaultApplicationFrontBKSiteURL                         = "/"
	defaultApplicationFrontPasswordVaultSwitch               = false
	defaultApplicationFrontPasswordVaultName                 = "password_vault"
	defaultApplicationFrontBKAppNavOpenSourceURL             = "https://github.com/TencentBlueKing/bk-nodemgr"
	defaultApplicationFrontWindowsInstallMethodDefault       = "wmi"
	defaultApplicationFrontWindowsWMIPortDefault             = 135
	defaultApplicationFrontWindowsSSHPortDefault             = 22
	defaultApplicationFrontUnixSSHPortDefault                = 22
	defaultApplicationFrontOpsOutBandProtocols               = "[]"
	defaultApplicationFrontUnassignedNetworkAreaID     int64 = -1

	defaultApplicationBackendTraceServiceName     = "application-client-backend"
	defaultApplicationUserManagerTraceServiceName = "application-client-usermanager"
	defaultApplicationFileTraceServiceName        = "application-client-file"
	defaultApplicationNoticeTraceServiceName      = "application-client-notice"

	// info server config default values.
	defaultApplicationInfoBindIP                     = "127.0.0.1"
	defaultApplicationInfoBindIPV6                   = "::1"
	defaultApplicationInfoPort                       = 28000
	defaultApplicationInfoGracefulShutdownTimeoutSec = 60
	defaultApplicationInfoIdentity                   = AuthIdentityNone
	defaultApplicationInfoTraceServiceName           = "application-server-info"

	// admin server config default values.
	defaultApplicationAdminBindIP                     = "127.0.0.1"
	defaultApplicationAdminBindIPV6                   = "::1"
	defaultApplicationAdminPort                       = 28001
	defaultApplicationAdminGracefulShutdownTimeoutSec = 60
	defaultApplicationAdminIdentity                   = AuthIdentityRestServer
	defaultApplicationAdminTraceServiceName           = "application-server-admin"

	// basic server config default values.
	defaultApplicationBasicBindIP                     = "127.0.0.1"
	defaultApplicationBasicBindIPV6                   = "::1"
	defaultApplicationBasicPort                       = 28002
	defaultApplicationBasicGracefulShutdownTimeoutSec = 60
	defaultApplicationBasicStaticDir                  = "/bk-nodemgr/static/"
	defaultApplicationBasicIdentity                   = AuthIdentityBKLogin
	defaultApplicationBasicTraceServiceName           = "application-server-basic"

	// log config default values.
	defaultApplicationLogDir       = "/bk-nodemgr/log/"
	defaultApplicationLogMaxNum    = 10
	defaultApplicationLogMaxSizeMB = 200
	defaultApplicationLogLevel     = "INFO"

	defaultApplicationMongoDBAppName          = "bk_nodemgr_application"
	defaultApplicationMongoDBTraceServiceName = "bk_nodemgr_mongo"

	// advertise config default values.
	defaultApplicationAdvertiseIPv4 = "127.0.0.1"
	defaultApplicationAdvertiseIPv6 = "::1"

	defaultApplicationTracingExporterType    = "stdout"
	defaultApplicationGlobalTraceServiceName = "application"

	defaultApplicationBKLoginTraceServiceName = "application-client-bklogin"

	defaultApplicationConfigPolicyOptionFilePath = "/bk-nodemgr/support-files/configpolicy"

	defaultApplicationIAMV3TraceServiceName = "application-client-iam-v3"
)

// ConfigPolicyOption defines config policy option file settings.
// nolint: revive
type ConfigPolicyOption struct {
	FilePath string `yaml:"filePath" usage:"config policy option file path"`
}

// Backend the config of backend gateway config.
type Backend struct {
	APIGatewayClient `yaml:",inline" usage:"api-gateway config of backend"`
}

// Notice the config of notice gateway config.
type Notice struct {
	Enabled          bool `yaml:"enabled" usage:"enable notice feature"`
	APIGatewayClient `yaml:",inline" usage:"api-gateway config of notice"`
}

// Validate validates the notice config.
// When Enabled is false, validation is skipped to allow graceful degradation.
// When Enabled is true, validates all APIGatewayClient fields.
func (n *Notice) Validate() error {
	if !n.Enabled {
		return nil
	}

	return n.APIGatewayClient.Validate()
}

// ApplicationRUM configures the optional browser reporting proxy.
type ApplicationRUM struct {
	Enabled  bool   `yaml:"enabled" usage:"enable browser RUM reporting"`
	Endpoint string `yaml:"endpoint" usage:"collector base URL without /v1/rum"`
	// Token is supplied separately from the application ConfigMap.
	Token string `yaml:"-" json:"-"`
}

// Validate checks the fixed upstream URL without including sensitive input in errors.
func (rum *ApplicationRUM) Validate() error {
	if !rum.Enabled {
		return nil
	}

	endpoint, err := url.Parse(rum.Endpoint)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || strings.ContainsAny(rum.Endpoint, "?#*") ||
		strings.HasSuffix(endpoint.Host, ":") || criteria.Scheme(endpoint.Scheme).Validate() != nil {

		return errors.New("rum.endpoint must be an HTTP(S) base URL without credentials, query or fragment")
	}
	if strings.HasSuffix(strings.TrimRight(endpoint.Path, "/"), "/v1/rum") {
		return errors.New("rum.endpoint must not include /v1/rum")
	}
	if strings.ContainsAny(rum.Token, " \t\r\n") {
		return errors.New("RUM token must not contain whitespace")
	}

	return nil
}

// ApplicationWiki controls whether application serves the embedded product Wiki; disabled by default.
type ApplicationWiki struct {
	Enabled bool `yaml:"enabled" usage:"enable embedded product Wiki"`
}

// ApplicationWeb configures the application Web entry.
type ApplicationWeb struct {
	// AllowedLoginRedirectOrigins lists HTTP(S) origins allowed in login callbacks.
	// An empty list disables the check and preserves request-derived callbacks.
	AllowedLoginRedirectOrigins []string `yaml:"allowedLoginRedirectOrigins" usage:"allowed login callback origins"`
}

// Validate validates the optional login callback origin allowlist.
func (web *ApplicationWeb) Validate() error {
	for i, origin := range web.AllowedLoginRedirectOrigins {
		parsed, err := url.Parse(origin)
		if err != nil {
			return fmt.Errorf("allowedLoginRedirectOrigins[%d] is invalid: %w", i, err)
		}

		if err := criteria.Scheme(parsed.Scheme).Validate(); err != nil {
			return fmt.Errorf("allowedLoginRedirectOrigins[%d] is invalid: %w", i, err)
		}
		if parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" ||
			(parsed.Path != "" && parsed.Path != "/") || strings.ContainsAny(origin, "?#*") ||
			strings.HasSuffix(parsed.Host, ":") {

			return fmt.Errorf("allowedLoginRedirectOrigins[%d] must be an HTTP(S) origin without credentials, "+
				"path, query, fragment or wildcards", i)
		}

		if port := parsed.Port(); port != "" {
			value, err := strconv.Atoi(port)
			if err != nil {
				return fmt.Errorf("allowedLoginRedirectOrigins[%d] has an invalid port: %w", i, err)
			}
			if value < 1 || value > math.MaxUint16 {
				return fmt.Errorf("allowedLoginRedirectOrigins[%d] port must be between 1 and 65535", i)
			}
		}
	}

	return nil
}

// ApplicationService the config of application service.
type ApplicationService struct {
	RunMode            RunMode            `yaml:"runMode" usage:"run mode of service"`
	TenantMode         tenant.Mode        `yaml:"tenantMode" usage:"tenant mode of service"`
	KMS                KMS                `yaml:"kms" usage:"kms secret config of application service"`
	BKSaas             BKSaas             `yaml:"bkSaaS" usage:"bk SaaS config of application service"`
	BKPaas             BKPaaS             `yaml:"bkPaaS" usage:"bk paas config of application service"`
	Front              Front              `yaml:"front" usage:"front config of application service"`
	Web                ApplicationWeb     `yaml:"web" usage:"web entry config of application service"`
	Wiki               ApplicationWiki    `yaml:"wiki" usage:"embedded product Wiki settings"`
	RUM                ApplicationRUM     `yaml:"rum" usage:"browser RUM reporting proxy"`
	Backend            Backend            `yaml:"backend" usage:"backend gateway config"`
	UserManager        UserManager        `yaml:"userManager" usage:"user manager config of application service"`
	Access             Access             `yaml:"access" usage:"access config of application service"`
	Notice             Notice             `yaml:"notice" usage:"notice gateway config"`
	File               File               `yaml:"file" usage:"file config of backend service"`
	Etcd               Etcd               `yaml:"etcd" usage:"etcd config of application service"`
	MongoDB            MongoDB            `yaml:"mongodb" usage:"mongodb config of application service"`
	InfoServer         HTTPServer         `yaml:"infoServer" usage:"info server config of application service"`
	AdminServer        HTTPServer         `yaml:"adminServer" usage:"admin server config of application service"`
	BasicServer        HTTPServer         `yaml:"basicServer" usage:"basic server config of application service"`
	Log                Log                `yaml:"log" usage:"log config of application service"`
	Tracing            Tracing            `yaml:"tracing" usage:"tracing config of file service"`
	Profiling          Profiling          `yaml:"profiling" usage:"profiling config of application service"`
	ConfigPolicyOption ConfigPolicyOption `yaml:"configPolicyOption" usage:"config policy option file settings"`
	IAMV3              IAMV3              `yaml:"iamV3" usage:"IAM v3 gateway config"`
}

// NewApplicationService generatea a new ApplicationService with default values.
func NewApplicationService() *ApplicationService {
	return &ApplicationService{
		RunMode:    defaultApplicationRunMode,
		TenantMode: defaultApplicationTenantMode,
		Web:        ApplicationWeb{AllowedLoginRedirectOrigins: make([]string, 0)},
		BKSaas: BKSaas{
			BKLogin: BKLogin{
				APIGatewayClient: APIGatewayClient{
					TraceService: TraceService{TraceServiceName: defaultApplicationBKLoginTraceServiceName},
				},
			},
		},
		IAMV3: IAMV3{
			SystemID:     defaultIAMV3SystemID,
			CMDBSystemID: defaultIAMV3CMDBSystemID,
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{TraceServiceName: defaultApplicationIAMV3TraceServiceName},
			},
		},
		Front: Front{
			BKSiteURL:                   defaultApplicationFrontBKSiteURL,
			PasswordVaultSwitch:         defaultApplicationFrontPasswordVaultSwitch,
			PasswordVaultName:           defaultApplicationFrontPasswordVaultName,
			BKAppNavOpenSourceURL:       defaultApplicationFrontBKAppNavOpenSourceURL,
			WindowsInstallMethodDefault: defaultApplicationFrontWindowsInstallMethodDefault,
			BKDocsCenterNodemgrDocPath:  "/markdown/NodeMgr/UserGuide/Introduce/Overview.md",
			WindowsWMIPortDefault:       defaultApplicationFrontWindowsWMIPortDefault,
			WindowsSSHPortDefault:       defaultApplicationFrontWindowsSSHPortDefault,
			UnixSSHPortDefault:          defaultApplicationFrontUnixSSHPortDefault,
			OpsOutBandProtocols:         defaultApplicationFrontOpsOutBandProtocols,
			UnassignedNetworkAreaID:     defaultApplicationFrontUnassignedNetworkAreaID,
		},
		Backend: Backend{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultApplicationBackendTraceServiceName,
				},
			},
		},
		UserManager: UserManager{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultApplicationUserManagerTraceServiceName,
				},
			},
		},
		Access: Access{
			VirtualUser: defaultAccessVirtualUser,
		},
		Notice: Notice{
			Enabled: false, // Disabled by default, must be explicitly enabled
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultApplicationNoticeTraceServiceName,
				},
			},
		},
		File: File{
			TraceService: TraceService{
				TraceServiceName: defaultApplicationFileTraceServiceName,
			},
		},
		Etcd: Etcd{},
		MongoDB: MongoDB{
			AppName: defaultApplicationMongoDBAppName,
			TraceService: TraceService{
				TraceServiceName: defaultApplicationMongoDBTraceServiceName,
			},
		},
		InfoServer: HTTPServer{
			BindIP:                     defaultApplicationInfoBindIP,
			BindIPV6:                   defaultApplicationInfoBindIPV6,
			Port:                       defaultApplicationInfoPort,
			GracefulShutdownTimeoutSec: defaultApplicationInfoGracefulShutdownTimeoutSec,
			AuthIdentity:               defaultApplicationInfoIdentity,
			AdvertiseIPV4:              defaultApplicationAdvertiseIPv4,
			AdvertiseIPV6:              defaultApplicationAdvertiseIPv6,
			TraceService: TraceService{
				TraceServiceName: defaultApplicationInfoTraceServiceName,
			},
		},
		AdminServer: HTTPServer{
			BindIP:                     defaultApplicationAdminBindIP,
			BindIPV6:                   defaultApplicationAdminBindIPV6,
			Port:                       defaultApplicationAdminPort,
			GracefulShutdownTimeoutSec: defaultApplicationAdminGracefulShutdownTimeoutSec,
			AuthIdentity:               defaultApplicationAdminIdentity,
			AdvertiseIPV4:              defaultApplicationAdvertiseIPv4,
			AdvertiseIPV6:              defaultApplicationAdvertiseIPv6,
			JWTServerConfig:            JWTServerConfig{CryptoType: JWTCryptoTypeSymmetric},
			TraceService: TraceService{
				TraceServiceName: defaultApplicationAdminTraceServiceName,
			},
		},
		BasicServer: HTTPServer{
			BindIP:                     defaultApplicationBasicBindIP,
			BindIPV6:                   defaultApplicationBasicBindIPV6,
			Port:                       defaultApplicationBasicPort,
			GracefulShutdownTimeoutSec: defaultApplicationBasicGracefulShutdownTimeoutSec,
			StaticDir:                  defaultApplicationBasicStaticDir,
			AuthIdentity:               defaultApplicationBasicIdentity,
			TraceService: TraceService{
				TraceServiceName: defaultApplicationBasicTraceServiceName,
			},
		},
		Log: Log{
			Dir:       defaultApplicationLogDir,
			MaxSizeMB: defaultApplicationLogMaxSizeMB,
			MaxNum:    defaultApplicationLogMaxNum,
			Level:     defaultApplicationLogLevel,
		},
		Tracing: Tracing{
			ExporterType: defaultApplicationTracingExporterType,
			GlobalService: TraceService{
				TraceServiceName: defaultApplicationGlobalTraceServiceName,
				TraceSampleRate:  0,
			},
		},
		ConfigPolicyOption: ConfigPolicyOption{
			FilePath: defaultApplicationConfigPolicyOptionFilePath,
		},
	}
}

// Load loads config from file or environment variables.
func (svc *ApplicationService) Load(filePath string) error {
	// default options.
	svc.RunMode = RunModeRelease

	if filePath == "" {
		return fmt.Errorf("failed to load config: file path is empty")
	}

	err := svc.LoadFromFile(filePath)
	if err != nil {
		return err
	}

	// Set default values for front config if not set.
	if svc.Front.BKAppNavOpenSourceURL == "" {
		svc.Front.BKAppNavOpenSourceURL = defaultApplicationFrontBKAppNavOpenSourceURL
	}
	if svc.Front.WindowsInstallMethodDefault == "" {
		svc.Front.WindowsInstallMethodDefault = defaultApplicationFrontWindowsInstallMethodDefault
	}

	return nil
}

// LoadFromFile loads config from file.
func (svc *ApplicationService) LoadFromFile(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	absPath = filepath.Clean(absPath)
	configContent, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}

	if err = yaml.Unmarshal(configContent, svc); err != nil {
		return err
	}

	// legacy config files may still carry the old `mode` key; it applies only
	// when the current `runMode` key is absent.
	legacy := struct {
		RunMode    *RunMode `yaml:"runMode"`
		LegacyMode *RunMode `yaml:"mode"`
	}{}
	if err = yaml.Unmarshal(configContent, &legacy); err != nil {
		return err
	}
	if legacy.RunMode == nil && legacy.LegacyMode != nil {
		svc.RunMode = *legacy.LegacyMode
	}

	// Only the reporting proxy needs the optional collector credential.
	if svc.RUM.Enabled {
		svc.RUM.Token = os.Getenv("BK_NODEMGR_APPLICATION_RUM_TOKEN")
	}

	// load kms secret.
	if svc.KMS.Enabled {
		if err := svc.KMS.ParseApplicationServiceConfig(svc); err != nil {
			return err
		}
	}

	return nil
}

// Validate validates the config.
func (svc *ApplicationService) Validate() error {
	if err := svc.RunMode.Validate(); err != nil {
		return fmt.Errorf("failed to validate run mode config: %w", err)
	}

	if err := svc.TenantMode.Validate(); err != nil {
		return fmt.Errorf("failed to validate tenant mode config: %w", err)
	}

	if err := svc.validateBKLogin(); err != nil {
		return err
	}

	if err := svc.BKPaas.Validate(); err != nil {
		return fmt.Errorf("failed to validate bkpaas config: %w", err)
	}

	if err := svc.Backend.Validate(); err != nil {
		return fmt.Errorf("failed to validate backend config: %w", err)
	}

	if err := svc.UserManager.ValidateForTenantMode(svc.TenantMode); err != nil {
		return fmt.Errorf("failed to validate user manager config: %w", err)
	}

	if err := svc.Access.Validate(); err != nil {
		return fmt.Errorf("failed to validate access config: %w", err)
	}

	if err := svc.Notice.Validate(); err != nil {
		return fmt.Errorf("failed to validate notice config: %w", err)
	}

	if err := svc.File.Validate(); err != nil {
		return fmt.Errorf("failed to validate file config: %w", err)
	}

	if err := svc.Etcd.Validate(); err != nil {
		return fmt.Errorf("failed to validate etcd config: %w", err)
	}

	if err := svc.MongoDB.Validate(); err != nil {
		return fmt.Errorf("failed to validate mongodb config: %w", err)
	}

	if err := svc.InfoServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate info service config: %w", err)
	}

	if err := svc.AdminServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate admin service config: %w", err)
	}

	if err := svc.BasicServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate basic service config: %w", err)
	}

	if err := svc.Log.Validate(); err != nil {
		return fmt.Errorf("failed to validate log config: %w", err)
	}

	if err := svc.validateWebEntry(); err != nil {
		return err
	}

	if err := svc.Tracing.Validate(); err != nil {
		return fmt.Errorf("failed to validate tracing config: %w", err)
	}

	if err := svc.Profiling.Validate(); err != nil {
		return fmt.Errorf("failed to validate profiling config: %w", err)
	}

	if strings.TrimSpace(svc.ConfigPolicyOption.FilePath) == "" {
		return errors.New("configPolicyOption.filePath is empty")
	}

	return nil
}

func (svc *ApplicationService) validateWebEntry() error {
	if err := svc.Front.Validate(); err != nil {
		return fmt.Errorf("failed to validate front config: %w", err)
	}

	if err := svc.RUM.Validate(); err != nil {
		return fmt.Errorf("failed to validate RUM config: %w", err)
	}

	if err := svc.Web.Validate(); err != nil {
		return fmt.Errorf("failed to validate web config: %w", err)
	}

	return nil
}

func (svc *ApplicationService) validateBKLogin() error {
	if err := svc.BKSaas.Validate(); err != nil {
		return fmt.Errorf("failed to validate bksaas config: %w", err)
	}

	if svc.BKSaas.BKLogin.AuthType != LoginAuthTypeBKToken {
		return nil
	}

	if svc.BKSaas.BKLogin.UseLegacyAPI {
		if svc.TenantMode != tenant.ModeSingle {
			return errors.New("failed to validate bklogin config: legacy bk_token API only supports single-tenant mode")
		}

		return nil
	}

	if err := svc.BKSaas.BKLogin.APIGatewayClient.Validate(); err != nil {
		return fmt.Errorf("failed to validate bklogin api-gateway config: %w", err)
	}

	switch svc.BKSaas.BKLogin.AuthMode {
	case "un":
		if svc.BKSaas.BKLogin.User == "" {
			return errors.New("failed to validate bklogin api-gateway config: user is empty in un auth mode")
		}
	case "at":
		if svc.BKSaas.BKLogin.AccessToken == "" {
			return errors.New("failed to validate bklogin api-gateway config: access token is empty in at auth mode")
		}
	default:
		return fmt.Errorf(
			"failed to validate bklogin api-gateway config: unsupported auth mode: %s",
			svc.BKSaas.BKLogin.AuthMode,
		)
	}

	return nil
}

// EnvGet read env, supports default value.
func EnvGet(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}
