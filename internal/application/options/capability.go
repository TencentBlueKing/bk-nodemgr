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

// Package options provides the various capabilities the service supports.
package options

import (
	"github.com/TencentBlueKing/bk-nodemgr/internal/application/distinctcache"
	"github.com/TencentBlueKing/bk-nodemgr/internal/application/frontsetting"
	"github.com/TencentBlueKing/bk-nodemgr/internal/application/storage/cptemplate"
	tenantStorage "github.com/TencentBlueKing/bk-nodemgr/internal/application/storage/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/discover"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/backend"
	bksaasbklogin "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/bksaas/bklogin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/notice"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/usermanager"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tracing"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/mongo"
)

// Capability encapsulates the various capabilities the service supports.
type Capability struct {
	// MongoClient mongo client.
	MongoClient *mongo.Client

	// BackendHandler the backend api hanler.
	BackendHandler backend.IHandler

	// UserManagerHandler the user manager handler.
	UserManagerHandler usermanager.IHandler

	// FileHandler the file handler.
	FileHandler file.IHandler

	// NoticeHandler the notice api handler.
	NoticeHandler notice.IHandler

	// StorageConfigPolicyTemplate the storage of config policy template.
	StorageConfigPolicyTemplate cptemplate.IStorage

	// StorageTenant tenant storage.
	StorageTenant tenantStorage.IStorage

	// Discover provides discover handler.
	DiscoverProvider discover.IProvider

	// FrontSetting front setting
	FrontSetting frontsetting.IFrontSetting

	// BKLoginHandler the bklogin handler.
	BKLoginHandler bksaasbklogin.IHandler

	// AllowedLoginRedirectOrigins restricts login callbacks; an empty list disables the check.
	AllowedLoginRedirectOrigins []string

	// ConfigPolicyOptionSet is the config policy option set.
	ConfigPolicyOptionSet types.ConfigPolicyOptionSet

	// DistinctCache holds the in-memory host and process distinct results
	// synced from the backend, used to serve distinct queries without hitting
	// the DB per request.
	DistinctCache *distinctcache.Cache
}

// Start starts all services in capability.
func (capability *Capability) Start(nCtx contextx.IContext) error {
	if err := capability.DiscoverProvider.Start(nCtx); err != nil {
		return err
	}

	if err := capability.StorageConfigPolicyTemplate.Start(nCtx); err != nil {
		return err
	}

	if capability.DistinctCache != nil {
		if err := capability.DistinctCache.Start(nCtx); err != nil {
			return err
		}
	}

	return nil
}

// GracefulShutdown graceful shutdown all services in capability.
func (capability *Capability) GracefulShutdown() error {
	if err := tracing.G().ShutdownAll(contextx.Background()); err != nil {
		return err
	}

	return nil
}
