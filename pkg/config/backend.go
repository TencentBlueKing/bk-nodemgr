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
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/tencentcloud"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"gopkg.in/yaml.v2"
)

const (
	// backend service config default values.
	defaultBackendRunMode                        = RunModeRelease
	defaultBackendTenantMode                     = tenant.ModeSingle
	defaultBackendInfoBindIP                     = "127.0.0.1"
	defaultBackendInfoBindIPV6                   = "::1"
	defaultBackendInfoPort                       = 28100
	defaultBackendInfoGracefulShutdownTimeoutSec = 60
	defaultBackendInfoTraceServiceName           = "backend-server-info"
	defaultBackendInfoAuthIdentity               = AuthIdentityNone

	defaultBackendAdminBindIP                     = "127.0.0.1"
	defaultBackendAdminBindIPV6                   = "::1"
	defaultBackendAdminPort                       = 28101
	defaultBackendAdminGracefulShutdownTimeoutSec = 60
	defaultBackendAdminTraceServiceName           = "backend-server-admin"
	defaultBackendAdminAuthIdentity               = AuthIdentityRestServer
	defaultBackendAdminJWTCryptoType              = JWTCryptoTypeSymmetric

	defaultBackendBasicBindIP                     = "127.0.0.1"
	defaultBackendBasicBindIPV6                   = "::1"
	defaultBackendBasicPort                       = 28102
	defaultBackendBasicGracefulShutdownTimeoutSec = 60
	defaultBackendBasicTraceServiceName           = "backend-server-basic"
	defaultBackendBasicAuthIdentity               = AuthIdentityAPIGW
	defaultBackendBasicJWTCryptoType              = JWTCryptoTypeAsymmetric

	defaultBackendCallbackBindIP                     = "127.0.0.1"
	defaultBackendCallbackBindIPV6                   = "::1"
	defaultBackendCallbackPort                       = 28103
	defaultBackendCallbackGracefulShutdownTimeoutSec = 60
	defaultBackendCallbackTraceServiceName           = "backend-server-callback"
	defaultBackendCallbackAuthIdentity               = AuthIdentityNone

	defaultBackendProxyBindIP                     = "127.0.0.1"
	defaultBackendProxyBindIPV6                   = "::1"
	defaultBackendProxyPort                       = 28104
	defaultBackendProxyGracefulShutdownTimeoutSec = 60
	defaultBackendProxyTraceServiceName           = "backend-server-proxy"
	defaultBackendProxyAuthIdentity               = AuthIdentityNone

	defaultBackendJinja2xServerBindIP                     = "127.0.0.1"
	defaultBackendJinja2xServerPort                       = 28105
	defaultBackendJinja2xServerGracefulShutdownTimeoutSec = 60
	defaultBackendJinja2xServerTraceServiceName           = "backend-server-jinja2x"

	defaultBackendLogDir       = "/bk-nodemgr/log/"
	defaultBackendLogMaxNum    = 10
	defaultBackendLogMaxSizeMB = 200
	defaultBackendLogLevel     = "INFO"

	defaultBackendEncryptKey = "1234567890abcdef"

	// defaultBackendCryptoType defaults to the classic symmetric suite (AES).
	defaultBackendCryptoType = EncryptCryptoTypeClassic

	defaultBackendSystemEnv     = "dev"
	defaultBackendSystemEdition = "ce"

	defaultBackendAdvertiseIPv4 = "127.0.0.1"
	defaultBackendAdvertiseIPv6 = "::1"

	defaultBackendTracingExporterType    = "stdout"
	defaultBackendGlobalTraceServiceName = "backend"
	defaultOTLPProtocolGRPC              = "grpc"
	otlpProtocolHTTP                     = "http"

	defaultBackendRedisTraceServiceName = "bk-nodemgr_redis"

	defaultBackendMongoDBAppName          = "bk_nodemgr_backend"
	defaultBackendMongoDBTraceServiceName = "bk_nodemgr_mongo"

	defaultBackendWMITraceServiceName = "backend-client-wmix"

	defaultBackendJinja2xTraceServiceName = "backend-client-jinja2x"
	defaultBackendJinja2xStartPort        = 28150
	defaultBackendJinja2xEndPort          = 28159

	defaultBackendWorkflowTraceServiceName            = "workflow"
	defaultBackendWorkflowWorkerNum                   = 10
	defaultBackendWorkflowGracefulShutdownTimeoutSecs = 60

	defaultInstallerFileGroup = "/bk-nodemgr/file/tools"

	defaultGseDeployConfLinuxGeneration    = 2
	defaultGseDeployConfLinuxOsType        = string(criteria.OSLinux)
	defaultGseDeployConfLinuxBaseDeployDir = "/usr/local/"
	defaultGseDeployConfLinuxBaseWorkDir   = "/tmp/bknm/"

	defaultGseDeployConfWindowsGeneration    = 2
	defaultGseDeployConfWindowsOsType        = string(criteria.OSWindows)
	defaultGseDeployConfWindowsBaseDeployDir = `c:\`
	defaultGseDeployConfWindowsBaseWorkDir   = `c:\tmp\bknm\`

	defaultBackendFileCacheDir             = "/bk-nodemgr/filecache"
	defaultBackendFileCacheExpirationHours = 72
	defaultBackendFileCacheGCIntervalHours = 1
	defaultBackendFileCacheRestoreOnStart  = false

	defaultBackendFileTraceServiceName        = "backend-client-file"
	defaultBackendCMDBTraceServiceName        = "backend-client-cmdb"
	defaultBackendGSETraceServiceName         = "backend-client-gse"
	defaultBackendUserManagerTraceServiceName = "backend-client-usermanager"
	defaultBackendIEGTJJTraceServiceName      = "backend-client-iegtjj"
	defaultBackendIAMV3TraceServiceName       = "backend-client-iam-v3"
	defaultBackendIAMV4TraceServiceName       = "backend-client-iam-v4"
	defaultBackendMonitorTraceServiceName     = "backend-client-monitor"

	defaultBackendAgentBaseAlarmEventDataID = 1000
	defaultBackendTaskProcEventDataID       = 1100008

	defaultBackendNetworkUnitDefaultDirectUnitEnabled = false
	defaultBackendNetworkUnitDefaultDirectUnitName    = "default"
)

// EncryptCryptoType defines the symmetric crypto suite for credential encryption.
type EncryptCryptoType string

const (
	// EncryptCryptoTypeClassic uses AES-GCM and decrypts legacy AES-CBC (Go standard library).
	EncryptCryptoTypeClassic EncryptCryptoType = "CLASSIC"
	// EncryptCryptoTypeShangmi uses SM4-GCM (emmansun/gmsm, pure Go).
	EncryptCryptoTypeShangmi EncryptCryptoType = "SHANGMI"
)

// CredentialKeyType maps the crypto suite to the asymmetric key type used for
// frontend credential encryption: only one suite is enabled globally, and the
// ciphertexts of the other suite are rejected.
func (t EncryptCryptoType) CredentialKeyType() types.CipherKeyType {
	switch t {
	case EncryptCryptoTypeShangmi:
		return types.CipherKeyTypeSM2
	default:
		return types.CipherKeyTypeRSA4096
	}
}

// BackendService the config of backend service.
type BackendService struct {
	RunMode            RunMode            `yaml:"runMode" usage:"run mode of service"`
	TenantMode         tenant.Mode        `yaml:"tenantMode" usage:"tenant mode of service"`
	KMS                KMS                `yaml:"kms" usage:"kms secret of backend service"`
	CMDB               CMDB               `yaml:"cmdb" usage:"cmdb config of backend service"`
	File               File               `yaml:"file" usage:"file config of backend service"`
	GSE                GSE                `yaml:"gse" usage:"gse config of backend service"`
	UserManager        UserManager        `yaml:"userManager" usage:"user manager config of backend service"`
	IAMV3              IAMV3              `yaml:"iamV3" usage:"IAM v3 gateway config"`
	IAMV4              IAMV4              `yaml:"iamV4" usage:"IAM v4 gateway config"`
	Monitor            Monitor            `yaml:"monitor" usage:"monitor gateway config"`
	NodeEventDataID    NodeEventDataID    `yaml:"nodeEventDataID" usage:"node event data-id config"`
	Jinja2x            Jinja2x            `yaml:"jinja2x" usage:"embedded jinja2 renderer config"`
	WMI                WMI                `yaml:"wmi" usage:"embedded WMI HTTP service config"`
	SSHX               SSHX               `yaml:"sshx" usage:"SSH client algorithm policy"`
	Workflow           Workflow           `yaml:"workflow" usage:"workflow config of backend service"`
	InfoServer         HTTPServer         `yaml:"infoServer" usage:"info server config of backend service"`
	AdminServer        HTTPServer         `yaml:"adminServer" usage:"admin server config of backend service"`
	BasicServer        HTTPServer         `yaml:"basicServer" usage:"basic server config of backend service"`
	CallbackServer     CallbackServer     `yaml:"callbackServer" usage:"callback server config of backend service"`
	ProxyServer        ProxyServer        `yaml:"proxyServer" usage:"proxy server config of backend service"`
	Jinja2xServer      Jinja2xServer      `yaml:"jinja2xServer" usage:"loopback callback server config for the embedded jinja2 renderer"`
	Etcd               Etcd               `yaml:"etcd" usage:"etcd config of backend service"`
	Redis              Redis              `yaml:"redis" usage:"redis config of backend service"`
	MongoDB            MongoDB            `yaml:"mongodb" usage:"mongodb config of backend service"`
	Log                Log                `yaml:"log" usage:"log config of backend service"`
	System             System             `yaml:"system" usage:"system config of backend service"`
	CryptoType         EncryptCryptoType  `yaml:"cryptoType" usage:"crypto suite of credential encryption, CLASSIC or SHANGMI"`
	EncryptKey         string             `yaml:"encryptKey" usage:"encrypt key of backend service"`
	GSEDeployConfs     []GSEDeployConf    `yaml:"gseDeployConfs" usage:"gse deploy config of backend service"`
	InstallerFileGroup FileGroup          `yaml:"installerFileGroup" usage:"tools file group config of backend service"`
	FileCache          BackendFileCache   `yaml:"fileCache" usage:"local file cache config of backend service"`
	CreditVault        CreditVault        `yaml:"creditVault" usage:"credit vault config of backend service"`
	Access             Access             `yaml:"access" usage:"access config of backend service"`
	NetworkUnit        NetworkUnit        `yaml:"networkUnit" usage:"network unit config of backend service"`
	CloudSecurityGroup CloudSecurityGroup `yaml:"cloudSecurityGroup" usage:"global cloud security group pools"`
	Tracing            Tracing            `yaml:"tracing" usage:"tracing config of backend service"`
	Profiling          Profiling          `yaml:"profiling" usage:"profiling config of backend service"`
	Wiki               Wiki               `yaml:"wiki" usage:"product user wiki link config"`
}

// CloudSecurityGroup defines globally shared cloud security group pools.
type CloudSecurityGroup struct {
	Enable bool                     `yaml:"enable" usage:"enable cloud security group management"`
	Pools  []CloudSecurityGroupPool `yaml:"pools" usage:"global cloud security group pools"`
}

// CloudSecurityGroupPool defines one globally configured cloud security group pool.
type CloudSecurityGroupPool struct {
	PoolID           string                           `yaml:"poolID" usage:"stable pool identifier"`
	PoolName         string                           `yaml:"poolName" usage:"pool display name"`
	Vendor           cloudsg.CloudSecurityGroupVendor `yaml:"vendor" usage:"cloud vendor, used to select the provider implementation"`
	PortAll          bool                             `yaml:"portAll" usage:"authorize ALL ports for every rule instead of endpoint ports"`
	SecurityGroupIDs []string                         `yaml:"securityGroupIDs" usage:"cloud security group ids"`
	Tencent          CloudSecurityGroupTencentPool    `yaml:"tencent" usage:"tencent cloud access configuration"`
}

// CloudSecurityGroupTencentPool defines the Tencent Cloud access configuration of one pool.
type CloudSecurityGroupTencentPool struct {
	Region    string `yaml:"region" usage:"tencent cloud region"`
	Endpoint  string `yaml:"endpoint" usage:"tencent cloud api endpoint, empty uses the public default"`
	SecretID  string `yaml:"secretID" usage:"tencent cloud api secret id"`
	SecretKey string `yaml:"secretKey" usage:"tencent cloud api secret key, overridden by kms when enabled"`
}

// Validate validates the global cloud security group pools when management is enabled.
func (conf *CloudSecurityGroup) Validate() error {
	if !conf.Enable {
		return nil
	}

	seen := make(map[string]struct{}, len(conf.Pools))
	for _, pool := range conf.Pools {
		if pool.PoolID == "" {
			return fmt.Errorf("cloud security group pool id is empty")
		}
		if _, ok := seen[pool.PoolID]; ok {
			return fmt.Errorf("cloud security group pool(%s) id is duplicated", pool.PoolID)
		}
		seen[pool.PoolID] = struct{}{}

		if err := pool.validate(); err != nil {
			return err
		}
	}

	return nil
}

func (pool *CloudSecurityGroupPool) validate() error {
	if pool.PoolName == "" {
		return fmt.Errorf("cloud security group pool(%s) name is empty", pool.PoolID)
	}
	if len(pool.SecurityGroupIDs) == 0 {
		return fmt.Errorf("cloud security group pool(%s) security group ids is empty", pool.PoolID)
	}
	for _, securityGroupID := range pool.SecurityGroupIDs {
		if securityGroupID == "" {
			return fmt.Errorf("cloud security group pool(%s) security group id is empty", pool.PoolID)
		}
	}

	switch pool.Vendor {
	case tencentcloud.Vendor:
		if err := pool.Tencent.validate(); err != nil {
			return fmt.Errorf("cloud security group pool(%s) tencent config is invalid: %w", pool.PoolID, err)
		}
	default:
		return fmt.Errorf("cloud security group pool(%s) vendor(%s) is unsupported", pool.PoolID, pool.Vendor)
	}

	return nil
}

func (pool *CloudSecurityGroupTencentPool) validate() error {
	if pool.Region == "" {
		return fmt.Errorf("region is empty")
	}
	if pool.SecretID == "" {
		return fmt.Errorf("secret id is empty")
	}
	if pool.SecretKey == "" {
		return fmt.Errorf("secret key is empty")
	}

	return nil
}

// Jinja2xServer configures the loopback callback server for the embedded Jinja2 renderer.
type Jinja2xServer struct {
	BindIP                     string `yaml:"bindIP" usage:"loopback IPv4 address for the jinja2x callback server"`
	BindIPV6                   string `yaml:"bindIPV6" usage:"loopback IPv6 address for the jinja2x callback server"`
	Port                       int    `yaml:"port" usage:"port of the jinja2x callback server"`
	GracefulShutdownTimeoutSec int    `yaml:"gracefulShutdownTimeoutSec" usage:"graceful shutdown timeout in seconds"`
	TraceService               `yaml:",inline"`
}

// Validate validates the loopback callback server configuration.
func (conf Jinja2xServer) Validate() error {
	if conf.BindIP == "" && conf.BindIPV6 == "" {
		return fmt.Errorf("jinja2xServer bindIP and bindIPV6 are both empty")
	}

	if conf.BindIP != "" {
		addr, err := netip.ParseAddr(conf.BindIP)
		if err != nil || !addr.Is4() || !addr.IsLoopback() {
			return fmt.Errorf("jinja2xServer bindIP(%s) must be an IPv4 loopback address", conf.BindIP)
		}
	}

	if conf.BindIPV6 != "" {
		addr, err := netip.ParseAddr(conf.BindIPV6)
		if err != nil || !addr.Is6() || !addr.IsLoopback() {
			return fmt.Errorf("jinja2xServer bindIPV6(%s) must be an IPv6 loopback address", conf.BindIPV6)
		}
	}

	if conf.Port < 1 || conf.Port > 65535 {
		return fmt.Errorf("jinja2xServer port(%d) must be between 1 and 65535", conf.Port)
	}

	if conf.GracefulShutdownTimeoutSec <= 0 {
		return fmt.Errorf("jinja2xServer gracefulShutdownTimeoutSec(%d) must be greater than 0", conf.GracefulShutdownTimeoutSec)
	}

	if err := conf.TraceService.Validate(); err != nil {
		return err
	}

	return nil
}

// Jinja2x configures the embedded Jinja2 renderer.
type Jinja2x struct {
	TraceService `yaml:",inline"`
	PortRange    Jinja2xPortRange `yaml:"portRange" usage:"local renderer port range"`
	Limits       Jinja2xLimits    `yaml:"limits" usage:"per-render resource limits"`
}

// Jinja2xLimits defines the deployment-wide limits for each render.
type Jinja2xLimits struct {
	MaxTemplateSizeMB    int32 `yaml:"maxTemplateSizeMB" json:"MaxTemplateSizeMB" usage:"maximum template size in MiB"`
	MaxRequestSizeMB     int32 `yaml:"maxRequestSizeMB" json:"MaxRequestSizeMB" usage:"maximum JSON request size in MiB"`
	MaxOutputSizeMB      int32 `yaml:"maxOutputSizeMB" json:"MaxOutputSizeMB" usage:"maximum rendered output size in MiB"`
	MaxNestedDepth       int   `yaml:"maxNestedDepth" json:"MaxNestedDepth" usage:"maximum object and array depth"`
	MaxLoopIterations    int   `yaml:"maxLoopIterations" json:"MaxLoopIterations" usage:"maximum cumulative loop iterations"`
	RenderTimeoutSeconds int32 `yaml:"renderTimeoutSeconds" json:"RenderTimeoutSeconds" usage:"render timeout in seconds"`
}

// DefaultJinja2xLimits provides the same defaults for backend and standalone renderers.
func DefaultJinja2xLimits() Jinja2xLimits {
	const (
		defaultTemplateSizeMB = 1
		defaultRequestSizeMB  = 16
		defaultOutputSizeMB   = 8
		defaultNestedDepth    = 32
		defaultLoopIterations = 10_000
		defaultTimeoutSeconds = 60
	)

	return Jinja2xLimits{
		MaxTemplateSizeMB:    defaultTemplateSizeMB,
		MaxRequestSizeMB:     defaultRequestSizeMB,
		MaxOutputSizeMB:      defaultOutputSizeMB,
		MaxNestedDepth:       defaultNestedDepth,
		MaxLoopIterations:    defaultLoopIterations,
		RenderTimeoutSeconds: defaultTimeoutSeconds,
	}
}

// Validate rejects non-positive limits instead of silently disabling a check.
func (limits Jinja2xLimits) Validate() error {
	switch {
	case limits.MaxTemplateSizeMB <= 0:
		return fmt.Errorf("jinja2x.limits.maxTemplateSizeMB must be greater than 0")
	case limits.MaxRequestSizeMB <= 0:
		return fmt.Errorf("jinja2x.limits.maxRequestSizeMB must be greater than 0")
	case limits.MaxOutputSizeMB <= 0:
		return fmt.Errorf("jinja2x.limits.maxOutputSizeMB must be greater than 0")
	case limits.MaxNestedDepth <= 0:
		return fmt.Errorf("jinja2x.limits.maxNestedDepth must be greater than 0")
	case limits.MaxLoopIterations <= 0:
		return fmt.Errorf("jinja2x.limits.maxLoopIterations must be greater than 0")
	case limits.RenderTimeoutSeconds <= 0:
		return fmt.Errorf("jinja2x.limits.renderTimeoutSeconds must be greater than 0")
	}

	return nil
}

// Jinja2xPortRange defines the inclusive range of loopback ports.
type Jinja2xPortRange struct {
	Start int `yaml:"start" usage:"first renderer port"`
	End   int `yaml:"end" usage:"last renderer port"`
}

// Validate validates the renderer configuration.
func (conf Jinja2x) Validate() error {
	if err := conf.TraceService.Validate(); err != nil {
		return err
	}
	if conf.PortRange.Start < 1 || conf.PortRange.Start > 65535 {
		return fmt.Errorf("jinja2x.portRange.start must be between 1 and 65535")
	}
	if conf.PortRange.End < conf.PortRange.Start || conf.PortRange.End > 65535 {
		return fmt.Errorf("jinja2x.portRange.end must be between start and 65535")
	}

	return conf.Limits.Validate()
}

// BackendFileCache configures the local artifact file cache used by backend SSH install flows.
type BackendFileCache struct {
	// Dir is the absolute path for the local file cache directory.
	// Defaults to /bk-nodemgr/filecache when empty.
	Dir string `yaml:"dir" usage:"absolute path for the local file cache directory"`

	// ExpirationHours is the number of hours after which an unused cache entry is evicted by GC.
	// Defaults to 72 hours.
	ExpirationHours int `yaml:"expirationHours" usage:"number of hours an unused cache entry is retained"`

	// GCIntervalHours is the number of hours between garbage collection runs.
	// Defaults to 1 hour.
	GCIntervalHours int `yaml:"gcIntervalHours" usage:"number of hours between garbage collection runs"`

	// RestoreOnStart controls whether existing cache entries on disk are loaded into
	// the in-memory index at startup. Defaults to false (cache starts empty).
	RestoreOnStart bool `yaml:"restoreOnStart" usage:"restore cache entries from disk on startup"`
}

// NewBackendService generates a new BackendService with default values.
// nolint: funlen
// NOCC: golint/fnsize(default backend configuration is clearer as one initializer).
func NewBackendService() *BackendService {
	return &BackendService{
		RunMode:    defaultBackendRunMode,
		TenantMode: defaultBackendTenantMode,
		Wiki: Wiki{
			Mode: WikiModeGitHub,
			GitHub: WikiGitHub{
				RepositoryURL: "https://github.com/TencentBlueKing/bk-nodemgr",
			},
		},
		CMDB: CMDB{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendCMDBTraceServiceName,
				},
			},
		},
		File: File{
			TraceService: TraceService{
				TraceServiceName: defaultBackendFileTraceServiceName,
			},
		},
		GSE: GSE{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendGSETraceServiceName,
				},
			},
		},
		UserManager: UserManager{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendUserManagerTraceServiceName,
				},
			},
		},
		IAMV3: IAMV3{
			SystemID:     defaultIAMV3SystemID,
			CMDBSystemID: defaultIAMV3CMDBSystemID,
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendIAMV3TraceServiceName,
				},
			},
		},
		IAMV4: IAMV4{
			SystemID: defaultIAMV3SystemID,
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendIAMV4TraceServiceName,
				},
			},
		},
		Monitor: Monitor{
			APIGatewayClient: APIGatewayClient{
				TraceService: TraceService{
					TraceServiceName: defaultBackendMonitorTraceServiceName,
				},
			},
		},
		NodeEventDataID: NodeEventDataID{
			Default: NodeEventDataIDConf{
				AgentBaseAlarmEventDataID: defaultBackendAgentBaseAlarmEventDataID,
				TaskProcEventDataID:       defaultBackendTaskProcEventDataID,
			},
		},
		WMI: WMI{
			TraceService: TraceService{TraceServiceName: defaultBackendWMITraceServiceName},
			PortRange:    WMIPortRange{Start: defaultWMIStartPort, End: defaultWMIEndPort},
		},
		SSHX: SSHX{AllowInsecureAlgorithms: false},
		Jinja2x: Jinja2x{
			TraceService: TraceService{TraceServiceName: defaultBackendJinja2xTraceServiceName},
			PortRange:    Jinja2xPortRange{Start: defaultBackendJinja2xStartPort, End: defaultBackendJinja2xEndPort},
			Limits:       DefaultJinja2xLimits(),
		},
		Workflow: Workflow{
			TraceService: TraceService{
				TraceServiceName: defaultBackendWorkflowTraceServiceName,
			},
			WorkerNum:                      defaultBackendWorkflowWorkerNum,
			GracefulShutdownTimeoutSeconds: defaultBackendWorkflowGracefulShutdownTimeoutSecs,
		},
		InfoServer: HTTPServer{
			BindIP:                     defaultBackendInfoBindIP,
			BindIPV6:                   defaultBackendInfoBindIPV6,
			Port:                       defaultBackendInfoPort,
			GracefulShutdownTimeoutSec: defaultBackendInfoGracefulShutdownTimeoutSec,
			TraceService: TraceService{
				TraceServiceName: defaultBackendInfoTraceServiceName,
			},
			AuthIdentity:  defaultBackendInfoAuthIdentity,
			AdvertiseIPV4: defaultBackendAdvertiseIPv4,
			AdvertiseIPV6: defaultBackendAdvertiseIPv6,
		},
		AdminServer: HTTPServer{
			BindIP:                     defaultBackendAdminBindIP,
			BindIPV6:                   defaultBackendAdminBindIPV6,
			Port:                       defaultBackendAdminPort,
			GracefulShutdownTimeoutSec: defaultBackendAdminGracefulShutdownTimeoutSec,
			TraceService: TraceService{
				TraceServiceName: defaultBackendAdminTraceServiceName,
			},
			AuthIdentity:    defaultBackendAdminAuthIdentity,
			AdvertiseIPV4:   defaultBackendAdvertiseIPv4,
			AdvertiseIPV6:   defaultBackendAdvertiseIPv6,
			JWTServerConfig: JWTServerConfig{CryptoType: defaultBackendAdminJWTCryptoType},
		},
		BasicServer: HTTPServer{
			BindIP:                     defaultBackendBasicBindIP,
			BindIPV6:                   defaultBackendBasicBindIPV6,
			Port:                       defaultBackendBasicPort,
			GracefulShutdownTimeoutSec: defaultBackendBasicGracefulShutdownTimeoutSec,
			TraceService: TraceService{
				TraceServiceName: defaultBackendBasicTraceServiceName,
			},
			AuthIdentity:    defaultBackendBasicAuthIdentity,
			AdvertiseIPV4:   defaultBackendAdvertiseIPv4,
			AdvertiseIPV6:   defaultBackendAdvertiseIPv6,
			JWTServerConfig: JWTServerConfig{CryptoType: defaultBackendBasicJWTCryptoType},
		},
		CallbackServer: CallbackServer{
			HTTPServer: HTTPServer{
				BindIP:                     defaultBackendCallbackBindIP,
				BindIPV6:                   defaultBackendCallbackBindIPV6,
				Port:                       defaultBackendCallbackPort,
				GracefulShutdownTimeoutSec: defaultBackendCallbackGracefulShutdownTimeoutSec,
				TraceService: TraceService{
					TraceServiceName: defaultBackendCallbackTraceServiceName,
				},
				AuthIdentity:  defaultBackendCallbackAuthIdentity,
				AdvertiseIPV4: defaultBackendAdvertiseIPv4,
				AdvertiseIPV6: defaultBackendAdvertiseIPv6,
			},
		},
		ProxyServer: ProxyServer{
			HTTPServer: HTTPServer{
				BindIP:                     defaultBackendProxyBindIP,
				BindIPV6:                   defaultBackendProxyBindIPV6,
				Port:                       defaultBackendProxyPort,
				GracefulShutdownTimeoutSec: defaultBackendProxyGracefulShutdownTimeoutSec,
				TraceService: TraceService{
					TraceServiceName: defaultBackendProxyTraceServiceName,
				},
				AuthIdentity:  defaultBackendProxyAuthIdentity,
				AdvertiseIPV4: defaultBackendAdvertiseIPv4,
				AdvertiseIPV6: defaultBackendAdvertiseIPv6,
			},
		},
		Jinja2xServer: Jinja2xServer{
			BindIP:                     defaultBackendJinja2xServerBindIP,
			Port:                       defaultBackendJinja2xServerPort,
			GracefulShutdownTimeoutSec: defaultBackendJinja2xServerGracefulShutdownTimeoutSec,
			TraceService: TraceService{
				TraceServiceName: defaultBackendJinja2xServerTraceServiceName,
			},
		},
		Etcd: Etcd{},
		Redis: Redis{
			TraceService: TraceService{
				TraceServiceName: defaultBackendRedisTraceServiceName,
			},
		},
		MongoDB: MongoDB{
			AppName: defaultBackendMongoDBAppName,
			TraceService: TraceService{
				TraceServiceName: defaultBackendMongoDBTraceServiceName,
			},
		},
		Log: Log{
			Dir:       defaultBackendLogDir,
			MaxSizeMB: defaultBackendLogMaxSizeMB,
			MaxNum:    defaultBackendLogMaxNum,
			Level:     defaultBackendLogLevel,
		},
		System: System{
			Env:     defaultBackendSystemEnv,
			Edition: defaultBackendSystemEdition,
		},
		CryptoType: defaultBackendCryptoType,
		EncryptKey: defaultBackendEncryptKey,
		GSEDeployConfs: []GSEDeployConf{
			{
				Generation:    defaultGseDeployConfLinuxGeneration,
				OsType:        defaultGseDeployConfLinuxOsType,
				BaseWorkDir:   defaultGseDeployConfLinuxBaseWorkDir,
				BaseDeployDir: defaultGseDeployConfLinuxBaseDeployDir,
			},
			{
				Generation:    defaultGseDeployConfWindowsGeneration,
				OsType:        defaultGseDeployConfWindowsOsType,
				BaseWorkDir:   defaultGseDeployConfWindowsBaseWorkDir,
				BaseDeployDir: defaultGseDeployConfWindowsBaseDeployDir,
			},
		},
		InstallerFileGroup: FileGroup{
			FullPath: defaultInstallerFileGroup,
		},
		FileCache: BackendFileCache{
			Dir:             defaultBackendFileCacheDir,
			ExpirationHours: defaultBackendFileCacheExpirationHours,
			GCIntervalHours: defaultBackendFileCacheGCIntervalHours,
			RestoreOnStart:  defaultBackendFileCacheRestoreOnStart,
		},
		CreditVault: CreditVault{
			HostCreditVault: HostCreditVault{
				IEGTJJ: IEGTJJ{
					APIGatewayClient: APIGatewayClient{
						TraceService: TraceService{
							TraceServiceName: defaultBackendIEGTJJTraceServiceName,
						},
					},
				},
			},
		},
		Access: Access{
			VirtualUser: defaultAccessVirtualUser,
		},
		NetworkUnit: NetworkUnit{
			DefaultDirectUnit: DefaultDirectUnit{
				Enabled: defaultBackendNetworkUnitDefaultDirectUnitEnabled,
				Name:    defaultBackendNetworkUnitDefaultDirectUnitName,
			},
		},
		Tracing: Tracing{
			ExporterType: defaultBackendTracingExporterType,
			GlobalService: TraceService{
				TraceServiceName: defaultBackendGlobalTraceServiceName,
				TraceSampleRate:  0,
			},
		},
	}
}

// LoadFromFile loads config from file.
func (svc *BackendService) LoadFromFile(path string) error {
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

	// an explicitly empty cryptoType (e.g. rendered from an unset env
	// placeholder) falls back to the classic suite.
	if svc.CryptoType == "" {
		svc.CryptoType = defaultBackendCryptoType
	}

	// load kms secret.
	if svc.KMS.Enabled {
		if err = svc.KMS.ParseBackendServiceConfig(svc); err != nil {
			return err
		}
	}

	return nil
}

// Validate validates the config.
// nolint: funlen, gocognit, gocyclo, cyclop
func (svc *BackendService) Validate() error {
	if err := svc.RunMode.Validate(); err != nil {
		return fmt.Errorf("failed to validate run mode config: %w", err)
	}

	if err := svc.TenantMode.Validate(); err != nil {
		return fmt.Errorf("failed to validate tenant mode config: %w", err)
	}

	if err := svc.Wiki.Validate(); err != nil {
		return fmt.Errorf("failed to validate wiki config: %w", err)
	}

	if err := svc.WMI.Validate(); err != nil {
		return fmt.Errorf("failed to validate WMI config: %w", err)
	}

	if err := svc.SSHX.Validate(); err != nil {
		return fmt.Errorf("failed to validate SSH client config: %w", err)
	}

	if err := svc.Jinja2x.Validate(); err != nil {
		return fmt.Errorf("failed to validate jinja2x config: %w", err)
	}

	if err := svc.Workflow.Validate(); err != nil {
		return fmt.Errorf("failed to validate workflow service config: %w", err)
	}

	if err := svc.CreditVault.Validate(); err != nil {
		return fmt.Errorf("failed to validate credit vault service config: %w", err)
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

	if err := svc.CallbackServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate callback service config: %w", err)
	}

	if err := svc.ProxyServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate proxy service config: %w", err)
	}

	if err := svc.Jinja2xServer.Validate(); err != nil {
		return fmt.Errorf("failed to validate jinja2x service config: %w", err)
	}

	if err := svc.Access.Validate(); err != nil {
		return fmt.Errorf("failed to validate access service config: %w", err)
	}

	if err := svc.Log.Validate(); err != nil {
		return fmt.Errorf("failed to validate log config: %w", err)
	}

	if err := svc.MongoDB.Validate(); err != nil {
		return fmt.Errorf("failed to validate mongodb config: %w", err)
	}

	if err := svc.Redis.Validate(); err != nil {
		return fmt.Errorf("failed to validate redis config: %w", err)
	}

	if err := svc.Etcd.Validate(); err != nil {
		return fmt.Errorf("failed to validate etcd config: %w", err)
	}

	if err := svc.System.Validate(); err != nil {
		return fmt.Errorf("failed to validate system config: %w", err)
	}

	if err := svc.File.Validate(); err != nil {
		return fmt.Errorf("failed to validate file config: %w", err)
	}

	if err := svc.CMDB.Validate(); err != nil {
		return fmt.Errorf("failed to validate cmdb config: %w", err)
	}

	if err := svc.GSE.Validate(); err != nil {
		return fmt.Errorf("failed to validate gse service config: %w", err)
	}

	if err := svc.UserManager.ValidateForTenantMode(svc.TenantMode); err != nil {
		return fmt.Errorf("failed to validate user manager config: %w", err)
	}

	if err := svc.IAMV3.Validate(); err != nil {
		return fmt.Errorf("failed to validate IAM v3 config: %w", err)
	}

	if err := svc.IAMV4.Validate(); err != nil {
		return fmt.Errorf("failed to validate IAM v4 config: %w", err)
	}

	if svc.IAMV3.Enable && svc.IAMV4.Enable {
		return fmt.Errorf("iamV3 and iamV4 cannot be enabled at the same time")
	}

	if err := svc.Monitor.Validate(); err != nil {
		return fmt.Errorf("failed to validate monitor config: %w", err)
	}

	if err := svc.NodeEventDataID.Validate(); err != nil {
		return fmt.Errorf("failed to validate node event data-id config: %w", err)
	}

	if svc.EncryptKey == "" {
		return fmt.Errorf("failed to validate encrypt key config: encrypt key is empty")
	}

	switch svc.CryptoType {
	case EncryptCryptoTypeClassic, EncryptCryptoTypeShangmi:
	default:
		return fmt.Errorf("failed to validate crypto type config: crypto type(%s) must be CLASSIC or SHANGMI",
			svc.CryptoType)
	}

	for _, conf := range svc.GSEDeployConfs {
		if err := conf.Validate(); err != nil {
			return fmt.Errorf("failed to validate gse deploy conf: %w", err)
		}
	}

	if err := svc.InstallerFileGroup.Validate(); err != nil {
		return fmt.Errorf("failed to validate installer file group config: %w", err)
	}

	if err := svc.Tracing.Validate(); err != nil {
		return fmt.Errorf("failed to validate tracing config: %w", err)
	}

	if err := svc.Profiling.Validate(); err != nil {
		return fmt.Errorf("failed to validate profiling config: %w", err)
	}

	if err := svc.NetworkUnit.Validate(); err != nil {
		return fmt.Errorf("failed to validate network unit config: %w", err)
	}

	if err := svc.CloudSecurityGroup.Validate(); err != nil {
		return fmt.Errorf("failed to validate cloud security group config: %w", err)
	}

	return nil
}

// NetworkUnit defines the network unit configuration.
type NetworkUnit struct {
	DefaultDirectUnit DefaultDirectUnit `yaml:"defaultDirectUnit" usage:"default direct network unit config"`
}

// Validate validates the config.
func (conf NetworkUnit) Validate() error {
	return conf.DefaultDirectUnit.Validate()
}

// DefaultDirectUnit defines the default direct network unit config.
type DefaultDirectUnit struct {
	Enabled          bool                           `yaml:"enabled" usage:"enable auto-create default direct network unit"`
	Name             string                         `yaml:"name" usage:"name of the default direct network unit"`
	ClusterEndpoints []string                       `yaml:"clusterEndpoints" usage:"cluster endpoints of the default direct network unit"`
	FileEndpoints    []string                       `yaml:"fileEndpoints" usage:"file endpoints of the default direct network unit"`
	DataEndpoints    []string                       `yaml:"dataEndpoints" usage:"data endpoints of the default direct network unit"`
	AccessPoints     []DefaultDirectUnitAccessPoint `yaml:"accessPoints" usage:"downstream access points of the default direct network unit"`
}

// Validate validates the config.
func (conf DefaultDirectUnit) Validate() error {
	if !conf.Enabled {
		return nil
	}

	if conf.Name == "" {
		return fmt.Errorf("name is empty")
	}

	for idx, accessPoint := range conf.AccessPoints {
		if err := accessPoint.Validate(); err != nil {
			return fmt.Errorf("invalid accessPoints[%d]: %w", idx, err)
		}
	}

	return nil
}

// DefaultDirectUnitAccessPoint defines a downstream access point of the default direct network unit.
type DefaultDirectUnitAccessPoint struct {
	Name             string   `yaml:"name" usage:"name of the access point"`
	ClusterEndpoints []string `yaml:"clusterEndpoints" usage:"cluster endpoints of the access point"`
	FileEndpoints    []string `yaml:"fileEndpoints" usage:"file endpoints of the access point"`
	DataEndpoints    []string `yaml:"dataEndpoints" usage:"data endpoints of the access point"`
}

// Validate validates the config: the name is required, and each of the cluster, file and data
// endpoints must contain at least one entry in the form of IP:port.
func (conf DefaultDirectUnitAccessPoint) Validate() error {
	if conf.Name == "" {
		return fmt.Errorf("name is empty")
	}

	channels := []struct {
		field     string
		endpoints []string
	}{
		{"clusterEndpoints", conf.ClusterEndpoints},
		{"fileEndpoints", conf.FileEndpoints},
		{"dataEndpoints", conf.DataEndpoints},
	}
	for _, channel := range channels {
		if len(channel.endpoints) == 0 {
			return fmt.Errorf("%s is empty", channel.field)
		}

		for _, endpoint := range channel.endpoints {
			if _, err := netip.ParseAddrPort(endpoint); err != nil {
				return fmt.Errorf("invalid %s: endpoint %q is not in IP:port form: %w", channel.field, endpoint, err)
			}
		}
	}

	return nil
}

// Monitor defines the monitor gateway configuration.
type Monitor struct {
	Enabled          bool `yaml:"enabled" usage:"enable monitor event data-id integration"`
	APIGatewayClient `yaml:",inline" usage:"api-gateway config of monitor"`
}

// Validate validates the monitor config.
func (conf Monitor) Validate() error {
	if !conf.Enabled {
		return nil
	}

	if err := conf.APIGatewayClient.Validate(); err != nil {
		return fmt.Errorf("failed to validate monitor api gateway config: %w", err)
	}

	return nil
}

// NodeEventDataID defines node event data-id configuration.
type NodeEventDataID struct {
	Default NodeEventDataIDConf `yaml:"default" usage:"global default node event data-id config"`
}

// Validate validates the node event data-id config.
func (conf NodeEventDataID) Validate() error {
	if err := conf.Default.Validate(); err != nil {
		return fmt.Errorf("failed to validate default node event data-id config: %w", err)
	}

	return nil
}

// NodeEventDataIDConf defines a pair of node event data IDs.
type NodeEventDataIDConf struct {
	AgentBaseAlarmEventDataID int64 `yaml:"agentBaseAlarmEventDataID" usage:"agent base alarm event data-id"`
	TaskProcEventDataID       int64 `yaml:"taskProcEventDataID" usage:"task process event data-id"`
}

// Validate validates the node event data-id pair.
func (conf NodeEventDataIDConf) Validate() error {
	if conf.AgentBaseAlarmEventDataID <= 0 {
		return fmt.Errorf("agentBaseAlarmEventDataID must be positive, got %d", conf.AgentBaseAlarmEventDataID)
	}

	if conf.TaskProcEventDataID <= 0 {
		return fmt.Errorf("taskProcEventDataID must be positive, got %d", conf.TaskProcEventDataID)
	}

	return nil
}

// GSEDeployConf defines the deployment configuration for gse node.
type GSEDeployConf struct {
	Generation       int64                 `yaml:"generation" usage:"generation of deploy"`
	OsType           string                `yaml:"osType" usage:"os type"`
	BaseWorkDir      string                `yaml:"baseWorkDir" usage:"base work dir"`
	BaseDeployDir    string                `yaml:"baseDeployDir" usage:"base deploy dir"`
	HTTPProxy        HTTPProxy             `yaml:"httpProxy" usage:"http proxy override settings for the installer"`
	Firewall         Firewall              `yaml:"firewall" usage:"local firewall settings the installer applies before full commands"`
	Custom           GSEDeployCustom       `yaml:"custom" usage:"custom deploy conf"`
	PluginCustom     GSEDeployPluginCustom `yaml:"pluginCustom" usage:"plugin custom deploy conf"`
	ManualScriptPath string                `yaml:"manualScriptPath" usage:"manual script"`
}

// HTTPProxy defines the http proxy override settings for the installer.
type HTTPProxy struct {
	// Override controls whether the installer overrides the target host's env proxy settings.
	Override bool `yaml:"override" usage:"whether to override the http proxy for installer http requests"`
	// Address is the proxy URL applied when Override is true. Empty address means explicitly skipping the proxy.
	Address string `yaml:"address" usage:"http proxy url for installer http requests, empty means skipping the proxy"`
}

// Validate validates the config.
func (conf HTTPProxy) Validate() error {
	if !conf.Override || conf.Address == "" {
		return nil
	}

	parsed, err := url.Parse(conf.Address)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("invalid http proxy url: %q", conf.Address)
	}

	if parsed.User != nil {
		return fmt.Errorf("http proxy url must not contain userinfo")
	}

	// the proxy value is rendered into shell scripts, forbid shell-unsafe characters.
	if strings.ContainsAny(conf.Address, " \t\n\"'`$&;|") {
		return fmt.Errorf("http proxy url contains shell-unsafe characters: %q", conf.Address)
	}

	return nil
}

// Firewall defines the local firewall settings the installer applies before full commands. Only the windows
// installer applies them, the ports are computed by the installer from the enabled features.
type Firewall struct {
	// RemoteIPs are the CIDRs allowed by the firewall rules, both IPv4 and IPv6 are supported.
	RemoteIPs []string `yaml:"remoteIPs" usage:"CIDRs allowed by the firewall rules"`
	// Features are the enabled port features, supports gse and nodemgr. Empty means no rule is managed.
	Features []types.FirewallFeature `yaml:"features" usage:"enabled firewall port features, supports gse and nodemgr"`
}

// Validate validates the config.
func (conf Firewall) Validate() error {
	_, err := types.DeploymentFirewall{RemoteIPs: conf.RemoteIPs, Features: conf.Features}.Normalize()

	return err
}

// Validate validates the config.
func (conf GSEDeployConf) Validate() error {
	if err := types.Generation(conf.Generation).Validate(); err != nil {
		return fmt.Errorf("failed to validate generation config: %w", err)
	}

	if err := criteria.OSType(conf.OsType).Validate(); err != nil {
		return fmt.Errorf("failed to validate os type config: %w", err)
	}

	if conf.BaseDeployDir == "" {
		return fmt.Errorf("failed to validate base deploy dir config: base deploy dir is empty")
	}

	if err := conf.HTTPProxy.Validate(); err != nil {
		return fmt.Errorf("failed to validate http proxy config: %w", err)
	}

	if err := conf.Firewall.Validate(); err != nil {
		return fmt.Errorf("failed to validate firewall config: %w", err)
	}

	if err := conf.Custom.Validate(); err != nil {
		return fmt.Errorf("failed to validate custom deploy conf: %w", err)
	}

	if err := conf.PluginCustom.Validate(); err != nil {
		return fmt.Errorf("failed to validate plugin custom deploy conf: %w", err)
	}

	if _, err := os.Stat(conf.ManualScriptPath); err != nil {
		return fmt.Errorf("failed to validate manual script path config: %w", err)
	}

	return nil
}

// GSEDeployCustom defines the custom deployment configuration for gse node.
type GSEDeployCustom struct {
	LogDir            string `yaml:"logDir" usage:"log dir"`
	ExtraConfigDir    string `yaml:"extraConfigDir" usage:"extra config dir"`
	DataIPC           string `yaml:"dataIPC" usage:"data ipc, in linux is path, in windows is port"`
	PluginIPC         string `yaml:"pluginIPC" usage:"plugin ipc, in linux is path, in windows is port"`
	ProxyFileCacheDir string `yaml:"proxyFileCacheDir" usage:"proxy file cache dir, only for linux and proxy node"`
	ZoneID            string `yaml:"zoneID" usage:"zone id of gse deploy node"`
	CityID            string `yaml:"cityID" usage:"city id of gse deploy node"`

	// Global Linux proxy network defaults. Non-Linux agents do not use these fields.
	// Empty IPs and zero numeric values use the built-in defaults on Linux.
	DataAgentBindIP               string `yaml:"dataAgentBindIP" usage:"default data agent bind ip"`
	DataAgentBindPort             int64  `yaml:"dataAgentBindPort" usage:"default data agent bind port"`
	FileAgentBindIP               string `yaml:"fileAgentBindIP" usage:"default file agent bind ip"`
	FileAgentBindPort             int64  `yaml:"fileAgentBindPort" usage:"default file agent bind port"`
	ProxyBindIP                   string `yaml:"proxyBindIP" usage:"default proxy bind ip"`
	ProxyBindPort                 int64  `yaml:"proxyBindPort" usage:"default proxy bind port"`
	FileBittorrentBindIP          string `yaml:"fileBittorrentBindIP" usage:"default file bittorrent bind ip"`
	FileBittorrentBindPort        int64  `yaml:"fileBittorrentBindPort" usage:"default file bittorrent bind port"`
	FileBittorrentTrackerBindPort int64  `yaml:"fileBittorrentTrackerBindPort" usage:"default file bittorrent tracker bind port"`
	FileTopologyBindIP            string `yaml:"fileTopologyBindIP" usage:"default file topology bind ip"`
	FileTopologyBindPort          int64  `yaml:"fileTopologyBindPort" usage:"default file topology bind port"`
	FileAgentBindPortV1           int64  `yaml:"fileAgentBindPortV1" usage:"default file agent v1 bind port"`
	FileTopologyThriftBindPort    int64  `yaml:"fileTopologyThriftBindPort" usage:"default file topology thrift bind port"`
	FileMetricExporterBindPort    int64  `yaml:"fileMetricExporterBindPort" usage:"default file metric exporter bind port"`
	DataMetricExporterBindPort    int64  `yaml:"dataMetricExporterBindPort" usage:"default data metric exporter bind port"`
}

// Validate validates the config.
func (conf *GSEDeployCustom) Validate() error {
	if err := conf.validateBindIPs(); err != nil {
		return err
	}

	return conf.validateBindPorts()
}

func (conf *GSEDeployCustom) validateBindIPs() error {
	if conf.DataAgentBindIP != "" && net.ParseIP(conf.DataAgentBindIP) == nil {
		return fmt.Errorf("invalid dataAgentBindIP: %q", conf.DataAgentBindIP)
	}

	if conf.FileAgentBindIP != "" && net.ParseIP(conf.FileAgentBindIP) == nil {
		return fmt.Errorf("invalid fileAgentBindIP: %q", conf.FileAgentBindIP)
	}

	if conf.ProxyBindIP != "" && net.ParseIP(conf.ProxyBindIP) == nil {
		return fmt.Errorf("invalid proxyBindIP: %q", conf.ProxyBindIP)
	}

	if conf.FileBittorrentBindIP != "" && net.ParseIP(conf.FileBittorrentBindIP) == nil {
		return fmt.Errorf("invalid fileBittorrentBindIP: %q", conf.FileBittorrentBindIP)
	}

	if conf.FileTopologyBindIP != "" && net.ParseIP(conf.FileTopologyBindIP) == nil {
		return fmt.Errorf("invalid fileTopologyBindIP: %q", conf.FileTopologyBindIP)
	}

	return nil
}

func (conf *GSEDeployCustom) validateBindPorts() error {
	ports := []struct {
		name  string
		value int64
	}{
		{"dataAgentBindPort", conf.DataAgentBindPort},
		{"fileAgentBindPort", conf.FileAgentBindPort},
		{"proxyBindPort", conf.ProxyBindPort},
		{"fileBittorrentBindPort", conf.FileBittorrentBindPort},
		{"fileBittorrentTrackerBindPort", conf.FileBittorrentTrackerBindPort},
		{"fileTopologyBindPort", conf.FileTopologyBindPort},
		{"fileAgentBindPortV1", conf.FileAgentBindPortV1},
		{"fileTopologyThriftBindPort", conf.FileTopologyThriftBindPort},
		{"fileMetricExporterBindPort", conf.FileMetricExporterBindPort},
		{"dataMetricExporterBindPort", conf.DataMetricExporterBindPort},
	}

	for _, port := range ports {
		if port.value < 0 || port.value > 65535 {
			return fmt.Errorf("invalid %s: must be 0 (default) or between 1 and 65535, got %d", port.name, port.value)
		}
	}

	return nil
}

// GSEDeployPluginCustom defines the custom deployment configuration for plugin.
type GSEDeployPluginCustom struct {
	LogDir          string                    `yaml:"logDir" usage:"log dir"`
	HostIDPath      string                    `yaml:"hostIDPath" usage:"host id path"`
	HostIDPushMode  string                    `yaml:"hostIDPushMode" usage:"who pushes the host id file, cmdb or self"`
	CommonConstants map[string]map[string]any `yaml:"commonConstants" usage:"common constants for plugin"`
	V2RunDir        string                    `yaml:"v2RunDir" usage:"run dir of plugin v2 compatibility install"`
	V2DataDir       string                    `yaml:"v2DataDir" usage:"data dir of plugin v2 compatibility install"`
	V3DataDir       string                    `yaml:"v3DataDir" usage:"shared data directory for v3 plugins"`

	PluginOverrides map[string]GSEDeployPluginOverride `yaml:"pluginOverrides" usage:"overrides by plugin name"`
}

// GSEDeployPluginOverride defines per-plugin settings. Empty fields inherit the corresponding pluginCustom values.
type GSEDeployPluginOverride struct {
	V2DataDir string `yaml:"v2DataDir" usage:"data dir of plugin v2 compatibility install"`
	V3DataDir string `yaml:"v3DataDir" usage:"data dir of plugin v3 install"`
}

// Validate validates the config.
func (conf GSEDeployPluginCustom) Validate() error {
	return nil
}

// Tracing defines the tracing configuration for nodemgr system.
type Tracing struct {
	InstanceID    string            `yaml:"instanceID" usage:"instance id of tracing system"`
	ExporterType  string            `yaml:"exporterType" usage:"exporter type of tracing system"`
	OTLPEndpoint  string            `yaml:"otlpEndpoint" usage:"otlp endpoint of tracing system"`
	OTLPInsecure  bool              `yaml:"otlpInsecure" usage:"otlp insecure of tracing system"`
	OTLPHeaders   map[string]string `yaml:"otlpHeaders" usage:"otlp headers of tracing system"`
	OTLPProtocol  string            `yaml:"otlpProtocol" usage:"otlp protocol of tracing system: grpc or http"`
	GlobalService TraceService      `yaml:"globalService" usage:"global fallback trace service config"`
}

// Validate validates the config.
func (conf Tracing) Validate() error {
	if conf.ExporterType == "" {
		return fmt.Errorf("exporter type is empty")
	}
	if conf.OTLPProtocol != "" && conf.OTLPProtocol != defaultOTLPProtocolGRPC && conf.OTLPProtocol != otlpProtocolHTTP {
		return fmt.Errorf("otlp protocol is invalid")
	}

	if err := conf.GlobalService.Validate(); err != nil {
		return fmt.Errorf("failed to validate global service trace config: %w", err)
	}

	return nil
}

// Validate validates the config.
func (conf IAMV3) Validate() error {
	// Skip validation if IAM v3 is disabled
	if !conf.Enable {
		return nil
	}

	if err := conf.APIGatewayClient.Validate(); err != nil {
		return fmt.Errorf("failed to validate IAM v3 client config: %w", err)
	}

	if conf.SystemID == "" {
		return fmt.Errorf("system ID is required for IAM v3")
	}

	if conf.CallbackPath == "" {
		return fmt.Errorf("callback path is required for IAM v3")
	}

	return nil
}

// Validate validates the config.
func (conf IAMV4) Validate() error {
	if !conf.Enable {
		return nil
	}

	if err := conf.APIGatewayClient.Validate(); err != nil {
		return fmt.Errorf("failed to validate IAM v4 client config: %w", err)
	}

	if conf.SystemID == "" {
		return fmt.Errorf("system ID is required for IAM v4")
	}

	if conf.CallbackPath == "" {
		return fmt.Errorf("callback path is required for IAM v4")
	}

	return nil
}
