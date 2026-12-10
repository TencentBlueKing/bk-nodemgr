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

package pkg

import (
	"errors"
	"fmt"
	"time"

	pkgUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pkg/utils"
	pkgStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/pkg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/gopool"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNamePackageSyncSharedReleases defines the action name of syncing
	// shared releases to all enabled tenants right after package import.
	ActionNamePackageSyncSharedReleases = "package_sync_shared_releases"
)

// NewActionPackageSyncSharedReleases creates the action that syncs shared
// releases to all enabled tenants after import when sync_immediately is enabled.
func NewActionPackageSyncSharedReleases(capability *Capability) action.Definition {
	return &actionPackageSyncSharedReleases{
		fileHandler:    capability.FileHandler,
		storagePackage: capability.StoragePackage,
	}
}

type actionPackageSyncSharedReleases struct {
	fileHandler    file.IHandler
	storagePackage pkgStg.IStorage
}

// ActionParamPackageSyncSharedReleases defines the parameters of the
// package sync shared releases action.
type ActionParamPackageSyncSharedReleases struct {
	pkgUtils.PackageActionStandardParam
}

// Name returns the name.
func (act *actionPackageSyncSharedReleases) Name() string {
	return ActionNamePackageSyncSharedReleases
}

// DisplayNameZh returns the Chinese display name.
func (act *actionPackageSyncSharedReleases) DisplayNameZh() string {
	return "同步共享制品到启用租户"
}

// DisplayNameEn returns the English display name.
func (act *actionPackageSyncSharedReleases) DisplayNameEn() string {
	return "Sync Shared Releases to Enabled Tenants"
}

// Version returns the version.
func (act *actionPackageSyncSharedReleases) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description.
func (act *actionPackageSyncSharedReleases) Description() string {
	return "synchronize shared releases to all enabled tenants after package import"
}

// Timeout returns the timeout.
func (act *actionPackageSyncSharedReleases) Timeout() time.Duration {
	return 10 * time.Minute // nolint: mnd
}

// MaxRetryCount returns the max retry count.
func (act *actionPackageSyncSharedReleases) MaxRetryCount() uint {
	return 3 // nolint:mnd
}

// DelayFn returns the retry delay function.
func (act *actionPackageSyncSharedReleases) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the tags.
func (act *actionPackageSyncSharedReleases) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionPackageSyncSharedReleases) Queue() action.Queue {
	return action.QueueDefault
}

// Do syncs shared releases to all enabled tenants when the import requested
// immediate sync; otherwise it skips without failing the workflow.
func (act *actionPackageSyncSharedReleases) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActionParamPackageSyncSharedReleases)
	if err := conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}

	std := pkgUtils.NewPackageActionStandarder(act.storagePackage)
	if err := std.Initialize(ctx, param.PackageActionStandardParam); err != nil {
		return err
	}

	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	nCtx := std.Context()
	opts := std.DeployInfo().ImportPluginPkgOptions

	// The router only sets SyncImmediately for shared imports of the system
	// tenant; re-check here so replays or forged params cannot trigger sync.
	if !opts.SyncImmediately || !opts.IsShared || nCtx.TenantID() != tenant.SystemTenantID {
		std.InstanceData().Log().
			Zh("未开启立即同步，跳过共享制品同步").
			En("immediate sync not requested, skip syncing shared releases").
			Info()

		return nil
	}

	tenantIDs, err := tenant.ListEnabledTenantIDs(nCtx)
	if err != nil {
		logger.G.Sys().Ctx(nCtx).WithErr(err).Error("failed to list enabled tenant IDs")

		return fmt.Errorf("failed to list enabled tenant IDs: %w", err)
	}

	gp := gopool.NewPool()
	gp.SetLimit(10) // nolint: mnd
	syncedCount := 0
	for _, tenantID := range tenantIDs {
		if tenantID == tenant.SystemTenantID {
			continue
		}

		gp.Go(func() error {
			tenantCtx := contextx.From(nCtx, contextx.WithTenantID(tenantID))
			if err := act.fileHandler.SyncSharedReleases(tenantCtx); err != nil {
				logger.G.Sys().Ctx(nCtx).WithErr(err).With("tenant-id", tenantID).
					Error("failed to sync shared releases")

				return fmt.Errorf("failed to sync shared releases for tenant %s: %w", tenantID, err)
			}

			return nil
		})

		syncedCount++
	}

	if err := gp.Wait(); err != nil {
		return err
	}

	std.InstanceData().Log().
		Zh("共享制品已同步到 %d 个启用租户", syncedCount).
		En("shared releases synced to %d enabled tenants", syncedCount).
		Info()

	return nil
}
