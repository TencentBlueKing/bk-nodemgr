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

	var errs []error
	for _, category := range []types.UploadCategory{
		types.UploadCategoryOriginAgent,
		types.UploadCategoryOriginServer,
		types.UploadCategoryOriginProxy,
		types.UploadCategoryOriginCert,
		types.UploadCategoryOriginBinTool,
		types.UploadCategoryOriginPluginBinTool,
		types.UploadCategoryOriginPluginV2,
		types.UploadCategoryOriginExternalPluginV2,
		types.UploadCategoryOriginPluginV3,
	} {
		if err := act.handler.CleanupUpload(nCtx, category); err != nil {
			errs = append(errs, err)
		}
	}

	for _, releaseType := range []types.ReleaseType{
		types.ReleaseTypeAgent,
		types.ReleaseTypeProxy,
		types.ReleaseTypePlugin,
	} {
		if err := act.handler.CleanupRelease(nCtx, releaseType); err != nil {
			errs = append(errs, err)
		}
	}

	if err := act.handler.CleanupExport(nCtx); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
