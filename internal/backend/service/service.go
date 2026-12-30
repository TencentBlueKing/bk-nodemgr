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

// Package service provides backend service.
package service

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth/v3"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth/v4"
	cloudsgSvc "github.com/TencentBlueKing/bk-nodemgr/internal/backend/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/options"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/periodictask"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/admin"
	backendapiv3 "github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/api-v3"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/healthz"
	jinja2xRouter "github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/jinja2x"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/bizeventdataidconf"
	cipherStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/cipher"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/configpolicy"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/credit"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/deploypolicy"
	globalsettingsStorage "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/globalsettings"
	nodeStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/node"
	pkgStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/pkg"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	tenantStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/tenant"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/workflow"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/systemconfig"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/access"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/config"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/creditvault"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/discover"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/discover/etcddiscover"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/filecache"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/filex/local"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/globalsettings"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/rediscache"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/redsync"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/relayhandler"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/renderer/jinja2x"
	restclient "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/client"
	restdiscovery "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/discovery"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/cache"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/crypter"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/gopool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/ssl"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/system"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	apigwclient "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/client"
	apigwserver "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/gse"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/iamv3"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/iamv4"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/iegtjj"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/monitor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/tencentcloud"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/usermanager"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tracing"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/version"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/wiki"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/wmix"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	mongoOptions "go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"
)

const (
	clientNameCMDB        = "cmdb"
	clientNameGSE         = "gse"
	clientNameUserManager = "usermanager"
	clientNameIEGTJJ      = "iegtjj"
	clientNameFile        = "file"
	clientNameIAMV3       = "iam-v3"
	clientNameIAMV4       = "iam-v4"
	clientNameMonitor     = "monitor"

	mongoMaxPoolSize     = uint64(500)
	mongoMinPoolSize     = uint64(5)
	mongoMaxConnIdleTime = 3 * time.Minute

	// Limit global setting reads to one refresh per backend every five seconds.
	cmdbTopoTTLRefreshInterval = 5 * time.Second

	serverName        = "backend"
	jinja2xServerName = "backend-jinja2x"
)

// Service defines a apigwserver that provides backend services.
// It manages the configuration, lifecycle, and various capabilities (e.g., cmdb, topo storage).
// The service's capabilities are accessed through its 'cap' field, while 'router' is used to route requests.
type Service struct {
	// conf holds the configuration for the service.
	conf *config.BackendService

	// ctx is used to control the service lifecycle (cancellation and timeouts).
	ctx contextx.IContext

	// cancelFunc is used to cancel the service and all associated operations.
	cancelFunc context.CancelFunc

	// router is the entry point of the service, routing requests to different capabilities.
	servers       []*restserver.Server
	jinja2xServer *restserver.Server

	// Note: Cap is initialized in the Start() and could not be used in other package.
	// Cap is the capability of the service.
	Cap *options.Capability

	// instance is the discover instance of the service.
	instance discover.Instance

	// authIdentityValidMap defines the mapping between auth identity and auth identity handler.
	authIdentityValidMap map[config.AuthIdentity]struct{}
}

// NewService creates a new backend service.
// nolint: funlen,gocognit,gocyclo,cyclop,maintidx
// NOCC: golint/fnsize(func design is not suitable for splitting).
func NewService(conf *config.BackendService) (*Service, error) {
	svc := &Service{
		conf:     conf,
		Cap:      &options.Capability{},
		instance: discover.NewInstance(string(discover.ServiceNameBackend), nil),
	}

	svc.ctx, svc.cancelFunc = contextx.WithCancel(contextx.New(contextx.Background()))

	if err := svc.initialStaticsConfigs(); err != nil {
		return nil, fmt.Errorf("failed to initialize static configs: %w", err)
	}

	if err := svc.initTracing(); err != nil {
		return nil, fmt.Errorf("failed to init tracing: %w", err)
	}

	if err := svc.initWmixTracing(); err != nil {
		return nil, fmt.Errorf("failed to init wmix tracing: %w", err)
	}

	if err := svc.initJinja2xTracing(); err != nil {
		return nil, fmt.Errorf("failed to init jinja2x tracing: %w", err)
	}

	if err := svc.initialCapability(); err != nil {
		return nil, fmt.Errorf("failed to initialize capability: %w", err)
	}

	if err := svc.registerRestServer(); err != nil {
		return nil, fmt.Errorf("failed to register http rest server: %w", err)
	}

	return svc, nil
}

func (svc *Service) initWmixTracing() error {
	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.WMI.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryHTTP,
		SampleRate:      svc.conf.WMI.TraceSampleRate,
	})
	if err != nil {
		return fmt.Errorf("failed to create wmix trace service: %w", err)
	}

	return wmix.SetTraceService(traceSvc)
}

func (svc *Service) initJinja2xTracing() error {
	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.Jinja2x.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryHTTP,
		SampleRate:      svc.conf.Jinja2x.TraceSampleRate,
	})
	if err != nil {
		return fmt.Errorf("failed to create jinja2x trace service: %w", err)
	}

	return jinja2x.SetTraceService(traceSvc)
}

func (svc *Service) initialStaticsConfigs() error {
	if err := wmix.SetPortRange(svc.conf.WMI.PortRange.Start, svc.conf.WMI.PortRange.End); err != nil {
		return fmt.Errorf("failed to configure WMI service: %w", err)
	}

	if err := jinja2x.SetPortRange(svc.conf.Jinja2x.PortRange.Start, svc.conf.Jinja2x.PortRange.End); err != nil {
		return fmt.Errorf("failed to configure jinja2 renderer: %w", err)
	}

	if err := jinja2x.SetRenderLimits(svc.conf.Jinja2x.Limits); err != nil {
		return fmt.Errorf("failed to configure jinja2 render limits: %w", err)
	}

	// initial system edition.
	system.SetEnv(svc.conf.System.Env)
	if err := system.SetEdition(system.Edition(svc.conf.System.Edition)); err != nil {
		return fmt.Errorf("failed to set system edition, edition(%s): %w", svc.conf.System.Edition, err)
	}

	// initial access virtual user.
	access.SetVirtualUser(svc.conf.Access.VirtualUser)

	wikiConfig, err := svc.conf.Wiki.ToWikiConfig()
	if err != nil {
		return fmt.Errorf("failed to resolve wiki config: %w", err)
	}
	if err := wiki.SetConfig(wikiConfig); err != nil {
		return fmt.Errorf("failed to initialize wiki config: %w", err)
	}

	// initial gse deploy conf.
	for idx := range svc.conf.GSEDeployConfs {
		deployConf := deployconstant.DeployConf{
			Generation:        types.Generation(svc.conf.GSEDeployConfs[idx].Generation),
			OsType:            criteria.OSType(svc.conf.GSEDeployConfs[idx].OsType),
			BaseDeployDir:     svc.conf.GSEDeployConfs[idx].BaseDeployDir,
			BaseWorkDir:       svc.conf.GSEDeployConfs[idx].BaseWorkDir,
			HTTPProxyOverride: svc.conf.GSEDeployConfs[idx].HTTPProxy.Override,
			HTTPProxyAddress:  svc.conf.GSEDeployConfs[idx].HTTPProxy.Address,
			Firewall: types.DeploymentFirewall{
				RemoteIPs: svc.conf.GSEDeployConfs[idx].Firewall.RemoteIPs,
				Features:  svc.conf.GSEDeployConfs[idx].Firewall.Features,
			},
			ManualScriptPath: svc.conf.GSEDeployConfs[idx].ManualScriptPath,
		}
		if err := deployconstant.SetDeployConf(deployConf); err != nil {
			return fmt.Errorf("failed to set deploy conf: %w", err)
		}

		nodeDeployConf := deployconstant.NodeDeployConf{
			DeployConf:                    deployConf,
			LogDir:                        svc.conf.GSEDeployConfs[idx].Custom.LogDir,
			ExtraConfigDir:                svc.conf.GSEDeployConfs[idx].Custom.ExtraConfigDir,
			DataIPC:                       svc.conf.GSEDeployConfs[idx].Custom.DataIPC,
			PluginIPC:                     svc.conf.GSEDeployConfs[idx].Custom.PluginIPC,
			ProxyFileCacheDir:             svc.conf.GSEDeployConfs[idx].Custom.ProxyFileCacheDir,
			ZoneID:                        svc.conf.GSEDeployConfs[idx].Custom.ZoneID,
			CityID:                        svc.conf.GSEDeployConfs[idx].Custom.CityID,
			DataAgentBindIP:               svc.conf.GSEDeployConfs[idx].Custom.DataAgentBindIP,
			DataAgentBindPort:             svc.conf.GSEDeployConfs[idx].Custom.DataAgentBindPort,
			FileAgentBindIP:               svc.conf.GSEDeployConfs[idx].Custom.FileAgentBindIP,
			FileAgentBindPort:             svc.conf.GSEDeployConfs[idx].Custom.FileAgentBindPort,
			ProxyBindIP:                   svc.conf.GSEDeployConfs[idx].Custom.ProxyBindIP,
			ProxyBindPort:                 svc.conf.GSEDeployConfs[idx].Custom.ProxyBindPort,
			FileBittorrentBindIP:          svc.conf.GSEDeployConfs[idx].Custom.FileBittorrentBindIP,
			FileBittorrentBindPort:        svc.conf.GSEDeployConfs[idx].Custom.FileBittorrentBindPort,
			FileBittorrentTrackerBindPort: svc.conf.GSEDeployConfs[idx].Custom.FileBittorrentTrackerBindPort,
			FileTopologyBindIP:            svc.conf.GSEDeployConfs[idx].Custom.FileTopologyBindIP,
			FileTopologyBindPort:          svc.conf.GSEDeployConfs[idx].Custom.FileTopologyBindPort,
			FileAgentBindPortV1:           svc.conf.GSEDeployConfs[idx].Custom.FileAgentBindPortV1,
			FileTopologyThriftBindPort:    svc.conf.GSEDeployConfs[idx].Custom.FileTopologyThriftBindPort,
			FileMetricExporterBindPort:    svc.conf.GSEDeployConfs[idx].Custom.FileMetricExporterBindPort,
			DataMetricExporterBindPort:    svc.conf.GSEDeployConfs[idx].Custom.DataMetricExporterBindPort,
		}
		if err := deployconstant.SetNodeDeployConf(nodeDeployConf); err != nil {
			return fmt.Errorf("failed to set node deploy conf: %w", err)
		}

		pluginCustom := svc.conf.GSEDeployConfs[idx].PluginCustom
		pluginDeployConf := deployconstant.PluginDeployConf{
			DeployConf:      deployConf,
			LogDir:          pluginCustom.LogDir,
			HostIDPath:      pluginCustom.HostIDPath,
			HostIDPushMode:  deployconstant.HostIDPushMode(pluginCustom.HostIDPushMode),
			CommonConstants: pluginCustom.CommonConstants,
			V2RunDir:        pluginCustom.V2RunDir,
			V2DataDir:       pluginCustom.V2DataDir,
			V3DataDir:       pluginCustom.V3DataDir,
			PluginOverrides: make(map[string]deployconstant.PluginDeployOverride, len(pluginCustom.PluginOverrides)),
		}
		for pluginName, override := range pluginCustom.PluginOverrides {
			pluginDeployConf.PluginOverrides[pluginName] = deployconstant.PluginDeployOverride{
				V2DataDir: override.V2DataDir,
				V3DataDir: override.V3DataDir,
			}
		}
		if err := deployconstant.SetPluginDeployConf(pluginDeployConf); err != nil {
			return fmt.Errorf("failed to set pluginStg deploy conf: %w", err)
		}
	}

	svc.authIdentityValidMap = map[config.AuthIdentity]struct{}{
		config.AuthIdentityNone:       {},
		config.AuthIdentityAPIGW:      {},
		config.AuthIdentityRestServer: {},
	}

	return nil
}

// newSymmetricCrypter builds the storage crypter of the globally configured
// suite: CLASSIC(AES-GCM with legacy AES-CBC decryption) or SHANGMI(SM4-GCM).
// Only the configured suite is accepted for both encryption and decryption;
// ciphertexts of the other suite are explicitly rejected by their version byte.
func newSymmetricCrypter(conf *config.BackendService) (crypter.Crypter, error) {
	switch conf.CryptoType {
	case config.EncryptCryptoTypeShangmi:
		return crypter.NewSM4Crypter([]byte(conf.EncryptKey))
	case config.EncryptCryptoTypeClassic:
		return crypter.NewAESCrypter([]byte(conf.EncryptKey))
	default:
		return nil, fmt.Errorf("unsupported crypto type: %s", conf.CryptoType)
	}
}

// nolint: funlen
func (svc *Service) initialCapability() error {
	var err error

	svc.initialSystemConfig()

	// discover provider watch backend and file service.
	svc.Cap.DiscoverProvider = etcddiscover.NewProviderEtcd(&svc.conf.Etcd,
		etcddiscover.WithWatch(discover.ServiceNameBackend, discover.ServiceNameFile),
	)

	// initial mongo client.
	svc.Cap.MongoClient, err = svc.newMongoClient()
	if err != nil {
		return fmt.Errorf("failed to create mongo client: %w", err)
	}

	// initial tenant storage before systems that enumerate tenant IDs.
	if err = svc.initialTenantStorage(); err != nil {
		return fmt.Errorf("failed to initial tenant storage: %w", err)
	}

	// initial user manager handler.
	svc.Cap.UserManagerHandler, err = svc.newUserManagerHandler()
	if err != nil {
		return fmt.Errorf("failed to create user manager handler: %w", err)
	}

	// initial local installer file group.
	svc.Cap.InstallerFileGroup, err = local.NewLocalDir(svc.conf.InstallerFileGroup.FullPath)
	if err != nil {
		return fmt.Errorf("failed to create installer file group: %w", err)
	}

	// initial local file cache.
	svc.Cap.FileCache, err = filecache.New(svc.ctx, svc.conf.FileCache.Dir, filecache.Options{
		ExpirationTime: time.Duration(svc.conf.FileCache.ExpirationHours) * time.Hour,
		GCInterval:     time.Duration(svc.conf.FileCache.GCIntervalHours) * time.Hour,
		RestoreOnStart: svc.conf.FileCache.RestoreOnStart,
	})
	if err != nil {
		return fmt.Errorf("failed to create file cache: %w", err)
	}

	// initial the symmetric crypter by the configured crypto suite.
	svc.Cap.Crypter, err = newSymmetricCrypter(svc.conf)
	if err != nil {
		return fmt.Errorf("failed to create symmetric crypter: %w", err)
	}

	svc.Cap.CryptoType = svc.conf.CryptoType

	// initial gse handler.
	svc.Cap.GSEHandler, err = svc.newGSEHandler()
	if err != nil {
		return fmt.Errorf("failed to create gse handler: %w", err)
	}

	// initial file handler.
	svc.Cap.FileHandler, err = svc.newFileHandler()
	if err != nil {
		return fmt.Errorf("failed to create file handler: %w", err)
	}

	// initial monitor handler.
	svc.Cap.MonitorHandler, err = svc.newMonitorHandler()
	if err != nil {
		return fmt.Errorf("failed to create monitor handler: %w", err)
	}

	// initial credit vault.
	svc.Cap.CreditVault, err = svc.newCreditVault()
	if err != nil {
		return fmt.Errorf("failed to create credit vault: %w", err)
	}

	// initial redis client.
	svc.Cap.RedisClient, err = svc.newRedisClient()
	if err != nil {
		return fmt.Errorf("failed to create redis client: %w", err)
	}

	// initial cmdb handler.
	svc.Cap.CmdbHandler, err = svc.newCMDBHandler()
	if err != nil {
		return fmt.Errorf("failed to create cmdb handler: %w", err)
	}

	// initial serveral storages.
	if err = svc.initialStorages(); err != nil {
		return fmt.Errorf("failed to initial storages: %w", err)
	}

	// register global setting.
	if err = svc.registerGlobalSetting(); err != nil {
		return fmt.Errorf("failed to register global setting: %w", err)
	}

	// initial locker factory.
	svc.Cap.LockerFactory = redsync.New(svc.Cap.RedisClient)
	// initial global cloud security group pool registry.
	svc.Cap.CloudSGRegistry = cloudsgSvc.NewRegistry(
		svc.conf.CloudSecurityGroup,
		map[cloudsg.CloudSecurityGroupVendor]tencentcloud.ISecurityGroupHandler{
			tencentcloud.Vendor: tencentcloud.NewSecurityGroupHandler(),
		},
		svc.Cap.LockerFactory,
	)

	// initial period task.
	svc.Cap.PeriodicTask = periodictask.NewPeriodicTask(periodictask.Config{
		Locker:      svc.Cap.LockerFactory,
		StgWorkflow: svc.Cap.StorageWorkflow,
		StgTopo:     svc.Cap.StorageTopo,
		CloudSG:     svc.Cap.CloudSGRegistry,
	})

	// initial IAM callback handler.
	svc.Cap.AuthProviderV3Handler = v3.NewProviderHandler(
		svc.Cap.StorageTopo, svc.Cap.FileHandler, svc.Cap.StorageDeployPolicy)
	svc.Cap.AuthProviderV4Handler = v4.NewProviderHandler(
		svc.Cap.StorageTopo, svc.Cap.FileHandler, svc.Cap.StorageDeployPolicy)

	// initial authorizer.
	svc.Cap.Authorizer, err = svc.newAuthorizer()
	if err != nil {
		return fmt.Errorf("failed to create authorizer: %w", err)
	}

	// initial manager after the authorizer wires the manager role granter.
	if err = svc.initialManager(); err != nil {
		return fmt.Errorf("failed to initial manager: %w", err)
	}

	return nil
}

func (svc *Service) initialSystemConfig() {
	deployConfigs := make([]types.SystemConfigGSEDeploy, 0, len(svc.conf.GSEDeployConfs))
	for _, conf := range svc.conf.GSEDeployConfs {
		var proxyMode types.SystemConfigHTTPProxyMode
		switch {
		case !conf.HTTPProxy.Override:
			proxyMode = types.SystemConfigHTTPProxyModeInherit
		case conf.HTTPProxy.Address == "":
			proxyMode = types.SystemConfigHTTPProxyModeDirect
		default:
			proxyMode = types.SystemConfigHTTPProxyModeSpecified
		}

		pluginOverrides := make(map[string]types.SystemConfigPluginOverride, len(conf.PluginCustom.PluginOverrides))
		for pluginName, override := range conf.PluginCustom.PluginOverrides {
			pluginOverrides[pluginName] = types.SystemConfigPluginOverride{
				V2DataDir: override.V2DataDir,
				V3DataDir: override.V3DataDir,
			}
		}

		deployConfigs = append(deployConfigs, types.SystemConfigGSEDeploy{
			Generation:       conf.Generation,
			OSType:           conf.OsType,
			BaseWorkDir:      conf.BaseWorkDir,
			BaseDeployDir:    conf.BaseDeployDir,
			ExtraConfigDir:   conf.Custom.ExtraConfigDir,
			HostIDPath:       conf.PluginCustom.HostIDPath,
			V2RunDir:         conf.PluginCustom.V2RunDir,
			V2DataDir:        conf.PluginCustom.V2DataDir,
			V3DataDir:        conf.PluginCustom.V3DataDir,
			PluginOverrides:  pluginOverrides,
			ZoneID:           conf.Custom.ZoneID,
			CityID:           conf.Custom.CityID,
			HTTPProxyMode:    proxyMode,
			FirewallFeatures: conf.Firewall.Features,
		})
	}

	svc.Cap.SystemConfig = systemconfig.New(types.SystemConfig{
		TenantMode: string(svc.conf.TenantMode),
		System: types.SystemConfigSystem{
			Env:     svc.conf.System.Env,
			Edition: svc.conf.System.Edition,
		},
		IAM: types.SystemConfigIAM{
			V3Enabled: svc.conf.IAMV3.Enable,
			V4Enabled: svc.conf.IAMV4.Enable,
		},
		NodeEventDataID: types.SystemConfigNodeEventDataID{
			AgentBaseAlarmEventDataID: svc.conf.NodeEventDataID.Default.AgentBaseAlarmEventDataID,
			TaskProcEventDataID:       svc.conf.NodeEventDataID.Default.TaskProcEventDataID,
		},
		DefaultDirectNetworkUnit: types.SystemConfigDefaultDirectNetworkUnit{
			Enabled: svc.conf.NetworkUnit.DefaultDirectUnit.Enabled,
			Name:    svc.conf.NetworkUnit.DefaultDirectUnit.Name,
		},
		CloudSecurityGroup: types.SystemConfigCloudSecurityGroup{
			Enabled: svc.conf.CloudSecurityGroup.Enable,
		},
		GSEDeployConfigs: deployConfigs,
	})
}

func (svc *Service) newCMDBHandler() (cmdb.IHandler, error) {
	apiGWAPPConfig := newAPIGWAppConfig(&svc.conf.CMDB.APIGatewayClient)
	virtualUserConfig := apigwclient.VirtualUserConfig{
		AppConfig:   apiGWAPPConfig,
		AuthMode:    apigwclient.AuthMode(svc.conf.CMDB.AuthMode),
		LoginName:   svc.conf.CMDB.User,
		AccessToken: svc.conf.CMDB.AccessToken,
	}
	apiGwClientCapability, err := newAPIGwClientCapability(clientNameCMDB, &svc.conf.CMDB.APIGatewayClient)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for cmdb: %w", err)
	}

	ttlCache := cache.NewMemoryCache(cmdbTopoTTLRefreshInterval)
	cmdbHandler, err := cmdb.New(
		apiGwClientCapability,
		&cmdb.Config{
			SupplierAccount:   svc.conf.CMDB.SupplierAccount,
			VirtualUserConfig: virtualUserConfig,
		},
		cmdb.WithCache(rediscache.NewRedisCache(svc.Cap.RedisClient, rediscache.DefaultTimeout)),
		cmdb.WithTopoCacheTTL(func(nCtx contextx.IContext) (time.Duration, error) {
			data, err := ttlCache.GetOrLoad(nCtx, globalsettings.CMDBTopoCacheTTLSeconds, loadCMDBTopoCacheTTL)
			if err != nil {
				return 0, fmt.Errorf("failed to load CMDB topology cache TTL: %w", err)
			}

			seconds, err := conv.ToInt64(string(data))
			if err != nil {
				return 0, fmt.Errorf("failed to parse CMDB topology cache TTL: %w", err)
			}

			return time.Duration(seconds) * time.Second, nil
		}),
	)
	if err != nil {
		return nil, err
	}

	return cmdbHandler, nil
}

func loadCMDBTopoCacheTTL(ctx context.Context) ([]byte, error) {
	// Bound the shared refresh independently of the initiating request's lifetime.
	refreshCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()

	const settingName = globalsettings.CMDBTopoCacheTTLSeconds
	value := globalsettings.Get(contextx.FromContext(refreshCtx), settingName, "")
	seconds, err := conv.ToInt64(value)
	if err != nil || seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		logger.G.Sys().With("setting", settingName).Warn("missing or invalid CMDB topology cache TTL, using default")
		value = globalsettings.CMDBTopoCacheTTLSecondsDefault
	}

	return []byte(value), nil
}

func (svc *Service) newGSEHandler() (gse.IHandler, error) {
	virtualUserConfig := newVirtualUserConfig(&svc.conf.GSE.APIGatewayClient)
	apiGwClientCapability, err := newAPIGwClientCapability(clientNameGSE, &svc.conf.GSE.APIGatewayClient)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for gse: %w", err)
	}

	gseHandler, err := gse.New(
		apiGwClientCapability,
		&gse.Config{
			VirtualUserConfig: virtualUserConfig,
		},
	)
	if err != nil {
		return nil, err
	}

	return gseHandler, nil
}

func (svc *Service) newFileHandler() (file.IHandler, error) {
	httpClient, err := restclient.NewHTTPClient(&ssl.TLSConfig{InsecureSkipVerify: true})
	if err != nil {
		return nil, fmt.Errorf("failed to create http client for file service: %w", err)
	}

	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.File.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryHTTP,
		SampleRate:      svc.conf.File.TraceSampleRate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to new trace service: %w", err)
	}

	clientCap := &restclient.Capability{
		Name:       clientNameFile,
		TraceSvc:   traceSvc,
		HTTPClient: httpClient,
		Discover: restdiscovery.NewServiceDiscovery(
			svc.Cap.DiscoverProvider,
			discover.ServiceNameFile,
			discover.EndpointNameFileBasic,
		),
		ToleranceLatencyTime: restclient.ToleranceLatencyTimeDefault,
		MetricOpts:           restclient.MetricOption{},
	}

	return file.New(clientCap, &file.Config{
		RestJwtSecret:          svc.conf.File.JWTClientConfig.SymmetricKey,
		RestJwtTokenExpiration: time.Duration(svc.conf.File.JWTClientConfig.TokenExpirationHour) * time.Hour,
	})
}

func (svc *Service) newUserManagerHandler() (usermanager.IHandler, error) {
	virtualUserConfig := newVirtualUserConfig(&svc.conf.UserManager.APIGatewayClient)
	apiGwClientCapability, err := newAPIGwClientCapability(clientNameUserManager, &svc.conf.UserManager.APIGatewayClient)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for gse: %w", err)
	}

	var (
		usermgrHandler usermanager.IHandler
	)

	if tenant.GetMode() == tenant.ModeSingle {
		usermgrHandler, err = usermanager.NewHandlerSingle(
			apiGwClientCapability,
			&usermanager.Config{
				VirtualUserConfig: virtualUserConfig,
				UseLegacyUsername: svc.conf.UserManager.UseLegacyUsername,
			},
		)
		if err != nil {
			return nil, err
		}
	} else {
		usermgrHandler, err = usermanager.NewHandlerMultiTenant(
			apiGwClientCapability,
			&usermanager.Config{
				VirtualUserConfig: virtualUserConfig,
				UseLegacyUsername: svc.conf.UserManager.UseLegacyUsername,
			},
		)
		if err != nil {
			return nil, err
		}
	}

	access.SetTenantVirtualUserResolver(usermgrHandler)

	return usermgrHandler, nil
}

func (svc *Service) newAuthorizer() (auth.IAuthorizer, error) {
	svc.Cap.ManagerRoleGranter = auth.NewNoOpManagerRoleGranter()

	switch {
	case svc.conf.IAMV3.Enable && svc.conf.IAMV4.Enable:
		return nil, fmt.Errorf("iamV3 and iamV4 cannot be enabled at the same time")
	case svc.conf.IAMV3.Enable:
		iamHandler, err := svc.newIAMV3Handler()
		if err != nil {
			return nil, fmt.Errorf("failed to create IAM v3 handler: %w", err)
		}
		svc.Cap.IAMV3Handler = iamHandler
		svc.Cap.IAMV4Handler = iamv4.NewDisabledHandler()
		svc.Cap.ManagerRoleGranter = v3.NewManagerRoleGranter()

		return v3.NewIAMV3Authorizer(
			svc.conf.IAMV3.SystemID,
			svc.Cap.IAMV3Handler,
			svc.Cap.AuthProviderV3Handler, // IAttributeEnricher
			svc.Cap.AuthProviderV3Handler, // IResolver
			svc.Cap.AuthProviderV3Handler, // IDispatcher
		), nil
	case svc.conf.IAMV4.Enable:
		iamHandler, err := svc.newIAMV4Handler()
		if err != nil {
			return nil, fmt.Errorf("failed to create IAM v4 handler: %w", err)
		}
		svc.Cap.IAMV3Handler = iamv3.NewDisabledHandler()
		svc.Cap.IAMV4Handler = iamHandler
		svc.Cap.ManagerRoleGranter = v4.NewManagerRoleGranter(iamHandler)

		return v4.NewIAMV4Authorizer(
			svc.conf.IAMV4.SystemID,
			svc.Cap.IAMV4Handler,
			svc.Cap.AuthProviderV4Handler,
			svc.Cap.AuthProviderV4Handler,
			svc.Cap.AuthProviderV4Handler,
		), nil
	default:
		// Disabled handlers reject direct IAM calls; only the authorizer may bypass checks.
		svc.Cap.IAMV3Handler = iamv3.NewDisabledHandler()
		svc.Cap.IAMV4Handler = iamv4.NewDisabledHandler()

		return auth.NewNoOpAuthorizer(), nil
	}
}

// newIAMV3Handler creates a new IAM v3 handler.
func (svc *Service) newIAMV3Handler() (iamv3.IHandler, error) {
	if !svc.conf.IAMV3.Enable {
		return nil, iamv3.ErrDisabled
	}

	apiGwAppConfig := newAPIGWAppConfig(&svc.conf.IAMV3.APIGatewayClient)
	virtualUserConfig := apigwclient.VirtualUserConfig{
		AppConfig:   apiGwAppConfig,
		AuthMode:    apigwclient.AuthMode(svc.conf.IAMV3.AuthMode),
		LoginName:   svc.conf.IAMV3.User,
		AccessToken: svc.conf.IAMV3.AccessToken,
	}

	apiGwClientCapability, err := newAPIGwClientCapability(
		clientNameIAMV3,
		&svc.conf.IAMV3.APIGatewayClient,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for IAM v3: %w", err)
	}

	iamHandler, err := iamv3.New(apiGwClientCapability, &iamv3.Config{
		VirtualUserConfig: virtualUserConfig,
		SystemID:          svc.conf.IAMV3.SystemID,
		CallbackPath:      svc.conf.IAMV3.CallbackPath,
	})
	if err != nil {
		return nil, err
	}

	return iamHandler, nil
}

// newIAMV4Handler creates a new IAM v4 handler.
func (svc *Service) newIAMV4Handler() (iamv4.IHandler, error) {
	if !svc.conf.IAMV4.Enable {
		return nil, iamv4.ErrDisabled
	}

	virtualUserConfig := newVirtualUserConfig(&svc.conf.IAMV4.APIGatewayClient)
	apiGwClientCapability, err := newAPIGwClientCapability(
		clientNameIAMV4,
		&svc.conf.IAMV4.APIGatewayClient,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for IAM v4: %w", err)
	}

	iamHandler, err := iamv4.New(apiGwClientCapability, &iamv4.Config{
		VirtualUserConfig: virtualUserConfig,
		SystemID:          svc.conf.IAMV4.SystemID,
		CallbackPath:      svc.conf.IAMV4.CallbackPath,
	})
	if err != nil {
		return nil, err
	}

	return iamHandler, nil
}

func (svc *Service) newMonitorHandler() (monitor.IHandler, error) {
	if !svc.conf.Monitor.Enabled {
		return monitor.NewNoOpHandler(), nil
	}

	virtualUserConfig := newVirtualUserConfig(&svc.conf.Monitor.APIGatewayClient)
	apiGwClientCapability, err := newAPIGwClientCapability(
		clientNameMonitor,
		&svc.conf.Monitor.APIGatewayClient,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to new apigw client for monitor: %w", err)
	}

	monitorHandler, err := monitor.New(apiGwClientCapability, &monitor.Config{
		VirtualUserConfig: virtualUserConfig,
	})
	if err != nil {
		return nil, err
	}

	return monitorHandler, nil
}

func (svc *Service) newCreditVault() (creditvault.ICreditVault, error) {
	if !svc.conf.CreditVault.HostCreditVault.Enable {
		return creditvault.New(creditvault.WithHostPasswordVault(&creditvault.DisabledHostPasswordVault{})), nil
	}

	switch svc.conf.CreditVault.HostCreditVault.Type {
	case "iegtjj":
		iegtjjHandler, err := newIEGTJJHandler(svc.conf.CreditVault.HostCreditVault.IEGTJJ)
		if err != nil {
			return nil, fmt.Errorf("failed to create IEG TJJ vault: %w", err)
		}

		return creditvault.New(creditvault.WithHostPasswordVault(iegtjjHandler)), nil

	default:
		return nil, fmt.Errorf("unsupported host password vault type: %s", svc.conf.CreditVault.HostCreditVault.Type)
	}
}

func (svc *Service) newRedisClient() (redis.UniversalClient, error) {
	var tlsConfig *tls.Config
	if svc.conf.Redis.TLS.IsEnabled() {
		sslConf, err := svc.conf.Redis.TLS.ToSSLConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to resolve redis tls config: %w", err)
		}

		tlsConfig, err = sslConf.NewClientTLSConf()
		if err != nil {
			return nil, fmt.Errorf("failed to create tls config: %w", err)
		}
	}

	logger.G.Sys().With("addrs", svc.conf.Redis.Addrs, "master-name", svc.conf.Redis.MasterName).
		Info("initializing redis universal client")

	client := redis.NewUniversalClient(&redis.UniversalOptions{
		IsClusterMode:    svc.conf.Redis.Type == config.RedisTypeCluster,
		Addrs:            svc.conf.Redis.Addrs,
		MasterName:       svc.conf.Redis.MasterName,
		Password:         svc.conf.Redis.Password,
		SentinelPassword: svc.conf.Redis.SentinelPassword,
		DB:               svc.conf.Redis.DB,
		TLSConfig:        tlsConfig,
	})

	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.Redis.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryCache,
		SampleRate:      svc.conf.Redis.TraceSampleRate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create tracing service: %w", err)
	}

	err = redisotel.InstrumentTracing(client,
		redisotel.WithTracerProvider(traceSvc.TracerProvider()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to instrument tracing for redis client: %w", err)
	}

	_, err = client.Ping(contextx.Background()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to ping redis after creating redis client: %w", err)
	}

	return client, nil
}

func (svc *Service) newMongoClient() (*mongo.Client, error) {
	mongoSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.MongoDB.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryDB,
		SampleRate:      svc.conf.MongoDB.TraceSampleRate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create mongo service: %w", err)
	}

	var tlsConfig *tls.Config
	if svc.conf.MongoDB.TLS.IsEnabled() {
		sslConf, err := svc.conf.MongoDB.TLS.ToSSLConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to resolve mongodb tls config: %w", err)
		}

		tlsConfig, err = sslConf.NewClientTLSConf()
		if err != nil {
			return nil, fmt.Errorf("failed to create tls config: %w", err)
		}
	}

	maxConnIdleTime := mongoMaxConnIdleTime
	maxPoolSize := mongoMaxPoolSize
	minPoolSize := mongoMinPoolSize
	var replicaSet *string
	if svc.conf.MongoDB.ReplicaSet != "" {
		replicaSet = &svc.conf.MongoDB.ReplicaSet
	}
	mongoClient, err := mongo.Connect(
		contextx.Background(),
		&mongoOptions.ClientOptions{
			AppName: &svc.conf.MongoDB.AppName,
			Auth: &mongoOptions.Credential{
				AuthMechanism: svc.conf.MongoDB.AuthMechanism,
				AuthSource:    svc.conf.MongoDB.AuthSource,
				Username:      svc.conf.MongoDB.Username,
				Password:      svc.conf.MongoDB.Password,
				PasswordSet:   true,
			},
			ReplicaSet:     replicaSet,
			Hosts:          svc.conf.MongoDB.Hosts,
			TLSConfig:      tlsConfig,
			ReadPreference: readpref.Primary(),
			// All reads go to the primary (ReadPreference=primary), so w:1 writes are
			// immediately readable. The majority replication ack (~190ms/command) is
			// unnecessary for retried sync operations that are reconciled by the next cycle.
			WriteConcern:    writeconcern.W1(),
			Monitor:         otelmongo.NewMonitor(otelmongo.WithTracerProvider(mongoSvc.TracerProvider())),
			MaxConnIdleTime: &maxConnIdleTime,
			MaxPoolSize:     &maxPoolSize,
			MinPoolSize:     &minPoolSize,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongo client: %w", err)
	}

	return mongoClient, nil
}

// nolint: funlen
func (svc *Service) initialStorages() error {
	var err error

	svc.Cap.StorageTopo, err = topoStg.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create topo storage: %w", err)
	}

	svc.Cap.StorageNode, err = nodeStg.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create node storage: %w", err)
	}

	svc.Cap.StoragePlugin, err = pluginStg.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create pluginStg storage: %w", err)
	}

	svc.Cap.StorageWorkflow, err = workflow.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create workflow storage: %w", err)
	}

	svc.Cap.StoragePackage, err = pkgStg.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create pkg storage: %w", err)
	}

	svc.Cap.StorageCredit, err = credit.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database,
		svc.Cap.Crypter)
	if err != nil {
		return fmt.Errorf("failed to create credit storage: %w", err)
	}

	svc.Cap.StorageConfigPolicy, err = configpolicy.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create config policy storage: %w", err)
	}

	svc.Cap.StorageDeployPolicy, err = deploypolicy.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create deploy policy storage: %w", err)
	}

	svc.Cap.StorageGlobalSettings, err = globalsettingsStorage.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create global settings storage: %w", err)
	}

	svc.Cap.StorageBizEventDataIDConf, err = bizeventdataidconf.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create biz event data-id conf storage: %w", err)
	}

	svc.Cap.StorageCipher, err = cipherStg.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database,
	)
	if err != nil {
		return fmt.Errorf("failed to create asymmetric encryption storage: %w", err)
	}

	return nil
}

func (svc *Service) initialTenantStorage() error {
	storageTenant, err := tenantStg.NewStorage(svc.Cap.MongoClient, svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create tenant storage: %w", err)
	}

	if err := storageTenant.Start(svc.ctx); err != nil {
		return fmt.Errorf("failed to start tenant storage: %w", err)
	}

	reservedTenant, err := reservedTenant()
	if err != nil {
		return err
	}

	if err := storageTenant.EnsureReservedTenant(svc.ctx, reservedTenant); err != nil {
		return fmt.Errorf("failed to ensure reserved tenant: %w", err)
	}

	if err := tenant.SetTenantIDProvider(storageTenant); err != nil {
		return fmt.Errorf("failed to set tenant id provider: %w", err)
	}

	svc.Cap.StorageTenant = storageTenant

	return nil
}

func reservedTenant() (*types.Tenant, error) {
	switch tenant.GetMode() {
	case tenant.ModeSingle:
		return &types.Tenant{
			ID:      tenant.SingleModeTenantID,
			Name:    tenant.SingleModeTenantName,
			Enabled: true,
		}, nil
	case tenant.ModeMultiple:
		return &types.Tenant{
			ID:      tenant.SystemTenantID,
			Name:    tenant.SystemTenantName,
			Enabled: true,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported tenant mode: %s", tenant.GetMode())
	}
}

func (svc *Service) registerGlobalSetting() error {
	storageGlobalSettings, err := globalsettingsStorage.NewStorage(
		svc.Cap.MongoClient,
		svc.conf.MongoDB.Database)
	if err != nil {
		return fmt.Errorf("failed to create global settings storage: %w", err)
	}

	if err := storageGlobalSettings.Start(svc.ctx); err != nil {
		return fmt.Errorf("failed to start the storage of globalsetting: %w", err)
	}

	// initial global settings.
	if err := globalsettings.Register(svc.ctx, storageGlobalSettings); err != nil {
		return fmt.Errorf("failed to initial global settings: %w", err)
	}

	return nil
}

func (svc *Service) initialManager() error {
	gseTLS, err := svc.conf.GSE.TLS.ToSSLConfig()
	if err != nil {
		return fmt.Errorf("failed to resolve gse tls config: %w", err)
	}

	svc.Cap.ProxyMessager = relayhandler.NewServerMessager(relayhandler.ServerMessagerConfig{
		SlotID:      svc.conf.GSE.PluginSlotID,
		Token:       svc.conf.GSE.PluginSlotToken,
		AppCode:     svc.conf.GSE.AppCode,
		AppSecret:   svc.conf.GSE.AppSecret,
		GSEBaseURL:  svc.conf.GSE.Endpoints[0],
		TLSConfig:   gseTLS,
		RedisClient: svc.Cap.RedisClient,
	})

	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     svc.conf.Workflow.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryAsyncBackend,
		SampleRate:      svc.conf.Workflow.TraceSampleRate,
	})
	if err != nil {
		return fmt.Errorf("failed to create tracing service: %w", err)
	}

	svc.Cap.Manager, err = manager.NewManager(manager.Config{
		ManagerRoleGranter:        svc.Cap.ManagerRoleGranter,
		CmdbHandler:               svc.Cap.CmdbHandler,
		GSEHandler:                svc.Cap.GSEHandler,
		FileHandler:               svc.Cap.FileHandler,
		UserManagerHandler:        svc.Cap.UserManagerHandler,
		MonitorHandler:            svc.Cap.MonitorHandler,
		Provider:                  svc.Cap.DiscoverProvider,
		InstallerFileGroup:        svc.Cap.InstallerFileGroup,
		FileCache:                 svc.Cap.FileCache,
		LockerFactory:             svc.Cap.LockerFactory,
		CloudSGRegistry:           svc.Cap.CloudSGRegistry,
		StorageTopo:               svc.Cap.StorageTopo,
		StorageNode:               svc.Cap.StorageNode,
		StorageWorkflow:           svc.Cap.StorageWorkflow,
		StoragePackage:            svc.Cap.StoragePackage,
		StoragePlugin:             svc.Cap.StoragePlugin,
		StorageHostCredit:         svc.Cap.StorageCredit,
		StorageConfigPolicy:       svc.Cap.StorageConfigPolicy,
		StorageTenant:             svc.Cap.StorageTenant,
		StorageDeployPolicy:       svc.Cap.StorageDeployPolicy,
		StorageBizEventDataIDConf: svc.Cap.StorageBizEventDataIDConf,
		NodeEventDataIDConf: deployconstant.NodeEventDataIDConf{
			AgentBaseAlarmEventDataID: svc.conf.NodeEventDataID.Default.AgentBaseAlarmEventDataID,
			TaskProcEventDataID:       svc.conf.NodeEventDataID.Default.TaskProcEventDataID,
		},
		NetworkUnitConfig: svc.conf.NetworkUnit,
		HostPasswordVault: svc.Cap.CreditVault,
		ProxyMessager:     svc.Cap.ProxyMessager,
		Cache:             rediscache.NewRedisCache(svc.Cap.RedisClient, rediscache.DefaultTimeout),
		WorkflowConfig: manager.WorkflowConfig{
			WorkNodeNum:             svc.conf.Workflow.WorkerNum,
			GracefulShutdownTimeout: time.Duration(svc.conf.Workflow.GracefulShutdownTimeoutSeconds) * time.Second,
			Redis:                   svc.conf.Redis,
			ConsumeQueues:           svc.conf.Workflow.ConsumeQueues,
		},
		TraceService: traceSvc,
	})
	if err != nil {
		return fmt.Errorf("failed to create manager: %w", err)
	}

	return nil
}

func (svc *Service) registerRestServer() error {
	if err := svc.registerInfoServer(); err != nil {
		return fmt.Errorf("failed to register info server: %w", err)
	}

	if err := svc.registerAdminServer(); err != nil {
		return fmt.Errorf("failed to register admin server: %w", err)
	}

	if err := svc.registerBasicServer(); err != nil {
		return fmt.Errorf("failed to register basic server: %w", err)
	}

	if err := svc.registerCallbackServer(); err != nil {
		return fmt.Errorf("failed to register callback server: %w", err)
	}

	if err := svc.registerProxyServer(); err != nil {
		return fmt.Errorf("failed to register proxy server: %w", err)
	}

	if err := svc.registerJinja2xServer(); err != nil {
		return fmt.Errorf("failed to register jinja2x server: %w", err)
	}

	return nil
}

// nolint: unparam
func (svc *Service) registerInfoServer() error {
	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             string(discover.EndpointNameBackendInfo),
			IP:               svc.conf.InfoServer.BindIP,
			IPV6:             svc.conf.InfoServer.BindIPV6,
			Port:             svc.conf.InfoServer.Port,
			TLSConfig:        svc.conf.InfoServer.TLSConfig,
			ShutdownTimeout:  time.Duration(svc.conf.InfoServer.GracefulShutdownTimeoutSec) * time.Second,
			RequestIDSetter:  restserver.NewRequestIDSetter(),
			TraceServiceName: svc.conf.InfoServer.TraceServiceName,
			TraceSampleRate:  svc.conf.InfoServer.TraceSampleRate,
		},
		restserver.WithPing(),
		withHealthz(svc.Cap),
		withMetrics(svc.Cap),
	)
	if err != nil {
		return fmt.Errorf("failed to register info server: %w", err)
	}

	svc.servers = append(svc.servers, server)
	svc.instance.Update(discover.EndpointNameBackendInfo, discover.Endpoint{
		IPV4: svc.conf.InfoServer.AdvertiseIPV4,
		IPV6: svc.conf.InfoServer.AdvertiseIPV6,
		Port: svc.conf.InfoServer.Port,
	})

	return nil
}

func newSystemAuthIdentity(conf config.HTTPServer) (restserver.IAuthIdentity, error) {
	switch conf.AuthIdentity {
	case config.AuthIdentityNone:
		return restserver.NewNoneAuthIdentity(), nil

	case config.AuthIdentityAPIGW:
		publickeyPem, err := base64.StdEncoding.DecodeString(conf.JWTServerConfig.PublicKeyPem)
		if err != nil {
			return nil, fmt.Errorf("failed to decode publickey: %w", err)
		}

		return apigwserver.NewBKGWJWTAuthIdentity(publickeyPem), nil

	case config.AuthIdentityRestServer:
		return restserver.NewRestServerAuthIdentity(conf.JWTServerConfig.SymmetricKey), nil

	default:
		return nil, fmt.Errorf("no support this auth identity, auth-identity(%s)", conf.AuthIdentity)
	}
}

func newSystemAuthIdentityWithoutUser(conf config.HTTPServer) (restserver.IAuthIdentity, error) {
	if conf.AuthIdentity != config.AuthIdentityAPIGW {
		return newSystemAuthIdentity(conf)
	}

	publickeyPem, err := base64.StdEncoding.DecodeString(conf.JWTServerConfig.PublicKeyPem)
	if err != nil {
		return nil, fmt.Errorf("failed to decode publickey: %w", err)
	}

	return apigwserver.NewBKGWJWTAuthIdentityAppStateWithoutUser(publickeyPem), nil
}

func newOpenAuthIdentity(conf config.HTTPServer) (restserver.IAuthIdentity, error) {
	switch conf.AuthIdentity {
	case config.AuthIdentityNone:
		return restserver.NewNoneAuthIdentity(), nil

	case config.AuthIdentityAPIGW:
		publickeyPem, err := base64.StdEncoding.DecodeString(conf.JWTServerConfig.PublicKeyPem)
		if err != nil {
			return nil, fmt.Errorf("failed to decode publickey: %w", err)
		}

		return apigwserver.NewBKGWJWTAuthIdentityUserState(publickeyPem), nil

	case config.AuthIdentityRestServer:
		return restserver.NewRestServerAuthIdentity(conf.JWTServerConfig.SymmetricKey), nil

	default:
		return nil, fmt.Errorf("no support this auth identity, auth-identity(%s)", conf.AuthIdentity)
	}
}

func (svc *Service) registerAdminServer() error {
	if svc.conf.AdminServer.AuthIdentity != config.AuthIdentityNone &&
		svc.conf.AdminServer.AuthIdentity != config.AuthIdentityRestServer {

		return fmt.Errorf("no support this auth identity, auth-identity(%s), support auth-identity(%v, %v)",
			svc.conf.AdminServer.AuthIdentity, config.AuthIdentityNone, config.AuthIdentityRestServer)
	}

	authIdentity, err := newSystemAuthIdentity(svc.conf.AdminServer)
	if err != nil {
		return fmt.Errorf("failed to new auth identity: %w", err)
	}

	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             string(discover.EndpointNameBackendAdmin),
			IP:               svc.conf.AdminServer.BindIP,
			IPV6:             svc.conf.AdminServer.BindIPV6,
			Port:             svc.conf.AdminServer.Port,
			TLSConfig:        svc.conf.AdminServer.TLSConfig,
			ShutdownTimeout:  time.Duration(svc.conf.AdminServer.GracefulShutdownTimeoutSec) * time.Second,
			RequestIDSetter:  restserver.NewRequestIDSetter(),
			TraceServiceName: svc.conf.AdminServer.TraceServiceName,
			TraceSampleRate:  svc.conf.AdminServer.TraceSampleRate,
		},
		restserver.WithPing(),
		withAdmin(svc.Cap,
			restserver.MiddlewareAuth(authIdentity),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to register admin server: %w", err)
	}

	svc.servers = append(svc.servers, server)
	svc.instance.Update(discover.EndpointNameBackendAdmin, discover.Endpoint{
		IPV4: svc.conf.AdminServer.AdvertiseIPV4,
		IPV6: svc.conf.AdminServer.AdvertiseIPV6,
		Port: svc.conf.AdminServer.Port,
	})

	return nil
}

func (svc *Service) registerBasicServer() error {
	_, valid := svc.authIdentityValidMap[svc.conf.BasicServer.AuthIdentity]
	if !valid {
		return fmt.Errorf("no support this auth identity, auth-identity(%s), use-one-of(%v)",
			svc.conf.BasicServer.AuthIdentity, conv.MapKeyToSlice(svc.authIdentityValidMap))
	}

	systemAuthIdentity, err := newSystemAuthIdentity(svc.conf.BasicServer)
	if err != nil {
		return fmt.Errorf("failed to new system auth identity: %w", err)
	}

	openAuthIdentity, err := newOpenAuthIdentity(svc.conf.BasicServer)
	if err != nil {
		return fmt.Errorf("failed to new open auth identity: %w", err)
	}

	if svc.conf.IAMV4.Enable {
		svc.Cap.IAMV4CallbackAuthIdentity, err = newSystemAuthIdentityWithoutUser(svc.conf.BasicServer)
		if err != nil {
			return fmt.Errorf("failed to create IAM v4 callback auth identity: %w", err)
		}
	}

	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             string(discover.EndpointNameBackendBasic),
			IP:               svc.conf.BasicServer.BindIP,
			IPV6:             svc.conf.BasicServer.BindIPV6,
			Port:             svc.conf.BasicServer.Port,
			TLSConfig:        svc.conf.BasicServer.TLSConfig,
			ShutdownTimeout:  time.Duration(svc.conf.BasicServer.GracefulShutdownTimeoutSec) * time.Second,
			RequestIDSetter:  apigwserver.NewBKAPIRequestIDSetter(),
			TraceServiceName: svc.conf.BasicServer.TraceServiceName,
			TraceSampleRate:  svc.conf.BasicServer.TraceSampleRate,
		},
		restserver.WithPing(),
		withAPIV3BasicSystem(svc.Cap,
			restserver.MiddlewareAuth(systemAuthIdentity, restserver.WithSkipPathPrefixes("/api/v3/iam")),
		),
		withAPIV3BasicOpen(svc.Cap,
			restserver.MiddlewareAuth(openAuthIdentity),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to register basic server: %w", err)
	}

	svc.servers = append(svc.servers, server)
	svc.instance.Update(discover.EndpointNameBackendBasic, discover.Endpoint{
		IPV4: svc.conf.BasicServer.AdvertiseIPV4,
		IPV6: svc.conf.BasicServer.AdvertiseIPV6,
		Port: svc.conf.BasicServer.Port,
	})

	return nil
}

// nolint: unparam
func (svc *Service) registerCallbackServer() error {
	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             string(discover.EndpointNameBackendCallback),
			IP:               svc.conf.CallbackServer.BindIP,
			IPV6:             svc.conf.CallbackServer.BindIPV6,
			Port:             svc.conf.CallbackServer.Port,
			TLSConfig:        svc.conf.CallbackServer.TLSConfig,
			ShutdownTimeout:  time.Duration(svc.conf.CallbackServer.GracefulShutdownTimeoutSec) * time.Second,
			RequestIDSetter:  restserver.NewRequestIDSetter(),
			TraceServiceName: svc.conf.CallbackServer.TraceServiceName,
			TraceSampleRate:  svc.conf.CallbackServer.TraceSampleRate,
		},
		restserver.WithPing(),
		withAPIV3Callback(svc.Cap),
	)
	if err != nil {
		return fmt.Errorf("failed to register callback server: %w", err)
	}

	svc.servers = append(svc.servers, server)
	svc.instance.Update(discover.EndpointNameBackendCallback, discover.Endpoint{
		IPV4: svc.conf.CallbackServer.AdvertiseIPV4,
		IPV6: svc.conf.CallbackServer.AdvertiseIPV6,
		Port: svc.conf.CallbackServer.Port,
	})

	return nil
}

// nolint: unparam
func (svc *Service) registerProxyServer() error {
	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             string(discover.EndpointNameBackendPorxy),
			IP:               svc.conf.ProxyServer.BindIP,
			IPV6:             svc.conf.ProxyServer.BindIPV6,
			Port:             svc.conf.ProxyServer.Port,
			TLSConfig:        svc.conf.ProxyServer.TLSConfig,
			ShutdownTimeout:  time.Duration(svc.conf.ProxyServer.GracefulShutdownTimeoutSec) * time.Second,
			TraceServiceName: svc.conf.ProxyServer.TraceServiceName,
			TraceSampleRate:  svc.conf.ProxyServer.TraceSampleRate,
			RequestIDSetter:  restserver.NewRequestIDSetter(),
		},
		restserver.WithPing(),
		withAPIV3Proxy(svc.Cap),
	)
	if err != nil {
		return fmt.Errorf("failed to register proxy server: %w", err)
	}

	svc.servers = append(svc.servers, server)
	svc.instance.Update(discover.EndpointNameBackendPorxy, discover.Endpoint{
		IPV4: svc.conf.ProxyServer.AdvertiseIPV4,
		IPV6: svc.conf.ProxyServer.AdvertiseIPV6,
		Port: svc.conf.ProxyServer.Port,
	})

	return nil
}

func (svc *Service) registerJinja2xServer() error {
	conf := svc.conf.Jinja2xServer
	if err := conf.Validate(); err != nil {
		return fmt.Errorf("invalid jinja2xServer config: %w", err)
	}

	host := conf.BindIP
	if host == "" {
		host = conf.BindIPV6
	}

	baseURL := "http://" + net.JoinHostPort(host, strconv.Itoa(conf.Port))
	token := rand.Text()

	server, err := restserver.NewServer(
		svc.ctx,
		restserver.Options{
			Name:             jinja2xServerName,
			IP:               conf.BindIP,
			IPV6:             conf.BindIPV6,
			Port:             conf.Port,
			ShutdownTimeout:  time.Duration(conf.GracefulShutdownTimeoutSec) * time.Second,
			RequestIDSetter:  restserver.NewRequestIDSetter(),
			TraceServiceName: conf.TraceServiceName,
			TraceSampleRate:  conf.TraceSampleRate,
		},
		restserver.WithPing(),
		func(rg *gin.RouterGroup) {
			jinja2xRouter.Load(rg, svc.Cap, restserver.MiddlewareAuth(jinja2xRouter.NewTokenAuthIdentity(token)))
		},
	)
	if err != nil {
		return fmt.Errorf("failed to register jinja2x server: %w", err)
	}

	if err := jinja2x.SetBackendConfig(jinja2x.BackendConfig{BaseURL: baseURL, Token: token}); err != nil {
		return fmt.Errorf("failed to set jinja2x backend config: %w", err)
	}

	svc.jinja2xServer = server

	return nil
}

// withHealthz load healthz.
func withHealthz(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		healthz.Load(rg, capability, middleware...)
	}
}

// withMetrics load metrics.
func withMetrics(_ *options.Capability) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		rg.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}
}

// withAPIV3BasicSystem load api v3 basic.
func withAPIV3BasicSystem(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		backendapiv3.LoadBasicSystemAPIs(rg, capability, middleware...)
	}
}

// withAPIV3BasicOpen load api v3 basic.
func withAPIV3BasicOpen(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		backendapiv3.LoadBasicOpenAPIs(rg, capability, middleware...)
	}
}

// withAPIV3Callback load api v3 callback.
func withAPIV3Callback(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		backendapiv3.LoadCallbackAPIs(rg, capability, middleware...)
	}
}

// withAPIV3Proxy load api v3 basic.
func withAPIV3Proxy(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		backendapiv3.LoadProxyAPIs(rg, capability, middleware...)
	}
}

// withAdmin load admin.
func withAdmin(capability *options.Capability, middleware ...gin.HandlerFunc) restserver.OptionFunc {
	return func(rg *gin.RouterGroup) {
		admin.Load(rg, capability, middleware...)
	}
}

func newIEGTJJHandler(conf config.IEGTJJ) (iegtjj.IHandler, error) {
	// apiGwClientConfig := newAPIGwClientConfig(&conf.APIGatewayClient)
	// TODO: 等待 iegtjj 迁移到 apigw, 将此处替换为 apigwclient.VirtualUserConfig
	apiGwClientCapability, err := newAPIGwClientCapability(clientNameIEGTJJ, &conf.APIGatewayClient)
	if err != nil {
		return nil, err
	}

	iegtjjHandler, err := iegtjj.New(apiGwClientCapability, &iegtjj.Config{
		Key:       conf.Key,
		SecretKey: conf.SecretKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to new iegtjj handler: %w", err)
	}

	return iegtjjHandler, nil
}

// newAPIGwClientCapability creates a new api-gateway client capability.
func newAPIGwClientCapability(name string, conf *config.APIGatewayClient) (*restclient.Capability, error) {
	sslConf, err := conf.TLS.ToSSLConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve client tls config: %w", err)
	}

	httpClient, err := restclient.NewHTTPClient(sslConf)
	if err != nil {
		return nil, err
	}

	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{
		ServiceName:     conf.TraceServiceName,
		ServiceCategory: tracing.ServiceCategoryHTTP,
		SampleRate:      conf.TraceSampleRate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to new trace service: %w", err)
	}

	clientCap := &restclient.Capability{
		Name:                 name,
		HTTPClient:           httpClient,
		Discover:             restdiscovery.NewDiscovery(name, conf.Endpoints),
		ToleranceLatencyTime: restclient.ToleranceLatencyTimeDefault,
		MetricOpts:           restclient.MetricOption{},
		TraceSvc:             traceSvc,
	}

	return clientCap, nil
}

// newAPIGWAppConfig creates a new api-gateway client config.
func newAPIGWAppConfig(conf *config.APIGatewayClient) apigwclient.AppConfig {
	return apigwclient.NewAppConfig(conf.Endpoints, conf.AppCode, conf.AppSecret)
}

// newVirtualUserConfig creates a new api-gateway client config.
func newVirtualUserConfig(conf *config.APIGatewayClient) apigwclient.VirtualUserConfig {
	return apigwclient.VirtualUserConfig{
		AppConfig:   apigwclient.NewAppConfig(conf.Endpoints, conf.AppCode, conf.AppSecret),
		AuthMode:    apigwclient.AuthMode(conf.AuthMode),
		LoginName:   conf.User,
		AccessToken: conf.AccessToken,
	}
}

// Start starts the backend service.
func (svc *Service) Start() error {
	logger.G.Sys().Info("try to start backend service")

	runtime.GOMAXPROCS(runtime.NumCPU())

	gp := gopool.NewPool()
	// Start the loopback callback server before workflow workers can render templates.
	if svc.jinja2xServer != nil {
		gp.Go(svc.jinja2xServer.Start)
	}

	if err := svc.Cap.Start(svc.ctx); err != nil {
		if svc.jinja2xServer != nil {
			_ = svc.jinja2xServer.Shutdown(context.Background())
		}

		return err
	}

	// start servers
	for idx := range svc.servers {
		server := svc.servers[idx]

		// http server start will block until http server stop, so we need to run it in a goroutine.
		fn := func() error {
			if err := server.Start(); err != nil {
				return err
			}

			return nil
		}
		gp.Go(fn)
	}

	// after all servers brings up, register the instance into discover provider.
	if err := svc.Cap.DiscoverProvider.Register(discover.ServiceNameBackend, svc.instance); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to register backend server")
		return err
	}

	// after all servers brings up, initial default cipher.
	if err := svc.initialCipher(); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to initial default cipher")
		return err
	}

	// wait until all servers stopped or backend error.
	if err := gp.Wait(); err != nil {
		logger.G.Sys().WithErr(err).Error("failed to start servers")
		return err
	}

	logger.G.Sys().Info("backend service started")

	return nil
}

// GracefulShutdown gracefully shuts down the backend service.
func (svc *Service) GracefulShutdown() error {
	logger.G.Sys().Info("try to gracefully shutdown backend service")

	if svc.ctx == nil || svc.cancelFunc == nil {
		return errors.New("service is not running")
	}

	defer svc.cancelFunc()
	defer wmix.Close()

	serverErr := svc.shutdownRestServers(context.Background())
	if serverErr != nil {
		logger.G.Sys().WithErr(serverErr).Error("failed to gracefully shutdown rest servers")
	}

	capErr := svc.Cap.GracefulShutdown()
	if capErr != nil {
		logger.G.Sys().WithErr(capErr).Error("failed to gracefully shutdown capability")
	}

	// Keep jinja2xServer alive until workflows drain and the embedded renderer stops.
	jinja2x.Close()

	var jinja2xServerErr error
	if svc.jinja2xServer != nil {
		if err := svc.jinja2xServer.Shutdown(context.Background()); err != nil {
			jinja2xServerErr = fmt.Errorf("failed to shutdown rest server %s: %w", svc.jinja2xServer.Name(), err)
			logger.G.Sys().WithErr(jinja2xServerErr).Error("failed to gracefully shutdown jinja2x server")
		}
	}

	if err := errors.Join(serverErr, capErr, jinja2xServerErr); err != nil {
		return err
	}

	logger.G.Sys().Info("backend service gracefully shutdown")

	return nil
}

func (svc *Service) shutdownRestServers(ctx context.Context) error {
	errCh := make(chan error, len(svc.servers))
	var wg sync.WaitGroup
	for _, server := range svc.servers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := server.Shutdown(ctx); err != nil {
				errCh <- fmt.Errorf("failed to shutdown rest server %s: %w", server.Name(), err)
			}
		}()
	}
	wg.Wait()
	close(errCh)

	errs := make([]error, 0, len(svc.servers))
	for err := range errCh {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

func (svc *Service) initTracing() error {
	tracingConf := tracing.Config{
		Exporter: tracing.ExporterConfig{
			ExporterType: tracing.ExporterType(svc.conf.Tracing.ExporterType),
		},
		GlobalService: tracing.ServiceConfig{
			ServiceName: svc.conf.Tracing.GlobalService.TraceServiceName,
			SampleRate:  svc.conf.Tracing.GlobalService.TraceSampleRate,
		},
		Environment: system.GetEnv(),
		Namespace:   serverName,
		InstanceID:  svc.conf.Tracing.InstanceID,
		Version:     version.Version().Version,
	}

	if tracingConf.Exporter.ExporterType == tracing.ExporterTypeOTLP {
		tracingConf.Exporter.OTLPConfig = &tracing.OTLPConfig{
			Endpoint: svc.conf.Tracing.OTLPEndpoint,
			Insecure: svc.conf.Tracing.OTLPInsecure,
			Headers:  svc.conf.Tracing.OTLPHeaders,
			Protocol: tracing.OTLPProtocol(svc.conf.Tracing.OTLPProtocol),
		}
	}

	if err := tracing.Init(tracingConf); err != nil {
		return fmt.Errorf("failed to init tracing: %w", err)
	}

	return nil
}

func (svc *Service) initialCipher() error {
	tenantIDs := make([]string, 0)
	switch tenant.GetMode() {
	case tenant.ModeSingle:
		tenantIDs = append(tenantIDs, tenant.SingleModeTenantID)
	case tenant.ModeMultiple:
		allTenant, err := svc.Cap.UserManagerHandler.ListALLTenants(svc.ctx)
		if err != nil {
			logger.G.Sys().WithErr(err).Error("failed to get rsa public key, failed to list all tenants")
			return err
		}

		tenantIDs = conv.SliceToSlice(allTenant, func(tenantInfo *types.Tenant) string {
			return tenantInfo.ID
		})
	default:
		return fmt.Errorf("unsupported tenant mode: %s", tenant.GetMode())
	}

	keyType := svc.conf.CryptoType.CredentialKeyType()

	for _, tenantID := range tenantIDs {
		nCtx := contextx.From(svc.ctx, contextx.WithTenantID(tenantID))
		if err := svc.Cap.StorageCipher.EnsureDefaultCipher(nCtx, keyType); err != nil {
			logger.G.Sys().WithErr(err).Error("failed to ensure default cipher")
			return err
		}
	}

	return nil
}
