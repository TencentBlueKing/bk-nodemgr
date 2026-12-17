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

package syncdata

import (
	"errors"
	"fmt"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/file"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameCleanUnboundFiles defines the unbound file cleanup action name.
	ActionNameCleanUnboundFiles = "clean_unbound_files"
)

// NewActionCleanUnboundFiles creates the unbound file cleanup action.
func NewActionCleanUnboundFiles(capability *Capability) action.Definition {
	return &actionCleanUnboundFiles{handler: capability.FileHandler}
}

type actionCleanUnboundFiles struct {
	handler file.ICleanupHandler
}

// ActionParamCleanUnboundFiles defines the unbound file cleanup action parameters.
type ActionParamCleanUnboundFiles struct {
	utils.SyncDataActionStandardParam
}

// Name returns the name.
func (act *actionCleanUnboundFiles) Name() string {
	return ActionNameCleanUnboundFiles
}

// DisplayNameZh returns the Chinese display name.
func (act *actionCleanUnboundFiles) DisplayNameZh() string {
	return "清理无绑定文件制品"
}

// DisplayNameEn returns the English display name.
func (act *actionCleanUnboundFiles) DisplayNameEn() string {
	return "Clean Unbound Files"
}

// Version returns the version.
func (act *actionCleanUnboundFiles) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description.
func (act *actionCleanUnboundFiles) Description() string {
	return "clean expired files without database bindings"
}

// Timeout returns the timeout.
func (act *actionCleanUnboundFiles) Timeout() time.Duration {
	return 90 * time.Minute // nolint:mnd
}

// MaxRetryCount returns the max retry count.
func (act *actionCleanUnboundFiles) MaxRetryCount() uint {
	return 0
}

// DelayFn returns the retry delay function.
func (act *actionCleanUnboundFiles) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the tags.
func (act *actionCleanUnboundFiles) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionCleanUnboundFiles) Queue() action.Queue {
	return action.QueueDefault
}

// Do cleans unbound files for the workflow tenant.
func (act *actionCleanUnboundFiles) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamCleanUnboundFiles)
	if err := conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}

	std := utils.NewSyncDataActionStandarder()
	if err := std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return err
	}

	nCtx := std.Context()
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("check tenant id failed: %w", err)
	}

	categories := []types.UploadCategory{
		types.UploadCategoryOriginAgent,
		types.UploadCategoryOriginServer,
		types.UploadCategoryOriginProxy,
		types.UploadCategoryOriginCert,
		types.UploadCategoryOriginBinTool,
		types.UploadCategoryOriginPluginBinTool,
		types.UploadCategoryOriginPluginV2,
		types.UploadCategoryOriginExternalPluginV2,
		types.UploadCategoryOriginPluginV3,
	}
	releaseTypes := []types.ReleaseType{
		types.ReleaseTypeAgent,
		types.ReleaseTypeProxy,
		types.ReleaseTypePlugin,
	}

	data := std.InstanceData()
	data.Log().
		Zh("开始清理租户 %s 的无绑定文件制品，范围包括 %d 类上传文件、%d 类安装包和导出文件",
			nCtx.TenantID(), len(categories), len(releaseTypes)).
		En("Starting cleanup of unbound files for tenant %s across %d upload categories, %d release types and exported files",
			nCtx.TenantID(), len(categories), len(releaseTypes)).
		Info()

	var errs []error
	for _, category := range categories {
		if err := act.handler.CleanupUpload(nCtx, category); err != nil {
			data.Log().
				Zh("上传文件清理失败，类别为 %s", category).
				En("Failed to clean uploaded files in category %s", category).
				Warn()
			errs = append(errs, err)
		}
	}

	for _, releaseType := range releaseTypes {
		if err := act.handler.CleanupRelease(nCtx, releaseType); err != nil {
			data.Log().
				Zh("安装包清理失败，类型为 %s", releaseType).
				En("Failed to clean release packages of type %s", releaseType).
				Warn()
			errs = append(errs, err)
		}
	}

	if err := act.handler.CleanupExport(nCtx); err != nil {
		data.Log().Zh("导出文件清理失败").En("Failed to clean exported files").Warn()
		errs = append(errs, err)
	}

	total := len(categories) + len(releaseTypes) + 1 // Exports use a single file group.
	data.Log().
		Zh("共处理 %d 个文件组，清理成功 %d 组，失败 %d 组", total, total-len(errs), len(errs)).
		En("Processed %d file groups. Cleanup succeeded for %d and failed for %d", total, total-len(errs), len(errs)).
		Info()

	return errors.Join(errs...)
}
