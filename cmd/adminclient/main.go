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

// Package main of adminclient.
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/adminclient/backend"
	"github.com/TencentBlueKing/bk-nodemgr/internal/adminclient/bkapp"
	"github.com/TencentBlueKing/bk-nodemgr/internal/adminclient/database"
	"github.com/TencentBlueKing/bk-nodemgr/internal/adminclient/jwttoken"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/access"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/config"
	restclient "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/client"
	restdiscovery "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/discovery"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/ssl"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	apigwclient "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/client"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/backendadmin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/usermanager"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/version"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func main() {
	rootCMD := &cobra.Command{
		Use:     "bk-nodemgr-adminclient",
		Short:   "bk-nodemgr admin client",
		Version: version.FormatVersion(),
		PreRun: func(_ *cobra.Command, _ []string) {
			fmt.Println(version.GetStartInfo())
		},
	}

	rootCMD.AddCommand(backend.NewBackendCMD(newBackendAdminHandler))
	rootCMD.AddCommand(database.NewDatabaseCMD())
	rootCMD.AddCommand(bkapp.NewBkappCMD())
	rootCMD.AddCommand(jwttoken.NewJWTTokenCMD())

	if err := rootCMD.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to execute cmd: %v\n", err)
		os.Exit(1)
	}
}

const (
	jwtTokenExpiration = 24 * time.Hour
)

func newBackendAdminHandler(configPath string) (backendadmin.IHandler, tenant.Mode, error) {
	conf := config.NewBackendService()
	if err := conf.LoadFromFile(configPath); err != nil {
		return nil, "", fmt.Errorf("failed to load config file(%s): %w", configPath, err)
	}
	if err := conf.Validate(); err != nil {
		return nil, "", fmt.Errorf("failed to validate config: %w", err)
	}

	httpClient, err := restclient.NewHTTPClient(&ssl.TLSConfig{InsecureSkipVerify: true})
	if err != nil {
		return nil, "", fmt.Errorf("failed to create http client: %w", err)
	}

	endpoint := "http://" + net.JoinHostPort(conf.AdminServer.AdvertiseIPV4, strconv.Itoa(conf.AdminServer.Port))
	handler, err := backendadmin.New(&restclient.Capability{
		Name:                 "backend-adminclient",
		HTTPClient:           httpClient,
		Discover:             restdiscovery.NewDiscovery("backendadmin", []string{endpoint}),
		ToleranceLatencyTime: restclient.ToleranceLatencyTimeDefault,
		MetricOpts:           restclient.MetricOption{},
		TraceSvc:             noopTraceService{},
	}, &backendadmin.Config{
		RestJWTSecret:          conf.AdminServer.JWTServerConfig.SymmetricKey,
		RestJWTTokenExpiration: jwtTokenExpiration,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to create backendadmin handler: %w", err)
	}

	resolverFactory := func() (access.ITenantVirtualUserResolver, error) {
		return newUserManagerHandler(conf)
	}

	return backend.NewVirtualUserInitTenantHandler(handler, resolverFactory, conf.Access.VirtualUser), conf.TenantMode, nil
}

func newUserManagerHandler(conf *config.BackendService) (usermanager.IHandler, error) {
	sslConf, err := conf.UserManager.TLS.ToSSLConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve user manager tls config: %w", err)
	}

	httpClient, err := restclient.NewHTTPClient(sslConf)
	if err != nil {
		return nil, fmt.Errorf("failed to create user manager http client: %w", err)
	}

	clientCap := &restclient.Capability{
		Name:                 "adminclient-usermanager",
		HTTPClient:           httpClient,
		Discover:             restdiscovery.NewDiscovery("usermanager", conf.UserManager.Endpoints),
		ToleranceLatencyTime: restclient.ToleranceLatencyTimeDefault,
		MetricOpts:           restclient.MetricOption{},
		TraceSvc:             noopTraceService{},
	}
	userConfig := &usermanager.Config{
		VirtualUserConfig: apigwclient.VirtualUserConfig{
			AppConfig: apigwclient.NewAppConfig(
				conf.UserManager.Endpoints, conf.UserManager.AppCode, conf.UserManager.AppSecret,
			),
			AuthMode:    apigwclient.AuthMode(conf.UserManager.AuthMode),
			LoginName:   conf.UserManager.User,
			AccessToken: conf.UserManager.AccessToken,
		},
		UseLegacyUsername: conf.UserManager.UseLegacyUsername,
	}
	if conf.TenantMode == tenant.ModeSingle {
		return usermanager.NewHandlerSingle(clientCap, userConfig)
	}

	return usermanager.NewHandlerMultiTenant(clientCap, userConfig)
}

type noopTraceService struct{}

func (noopTraceService) TracerProvider() trace.TracerProvider { return noop.NewTracerProvider() }
func (noopTraceService) ServiceName() string                  { return "adminclient" }
func (noopTraceService) Shutdown(_ context.Context) error     { return nil }
func (noopTraceService) TracerPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})
}
