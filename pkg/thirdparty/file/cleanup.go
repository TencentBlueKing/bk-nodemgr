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

package file

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	protoFile "github.com/TencentBlueKing/bk-nodemgr/pkg/proto/file/api/v3"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// ICleanupHandler cleans unbound files for the current tenant.
type ICleanupHandler interface {
	// CleanupUpload cleans expired unbound files in one upload category.
	CleanupUpload(nCtx contextx.IContext, category types.UploadCategory) error

	// CleanupRelease cleans expired unbound files in one release type.
	CleanupRelease(nCtx contextx.IContext, releaseType types.ReleaseType) error

	// CleanupExport cleans expired unbound files in the export group.
	CleanupExport(nCtx contextx.IContext) error
}

// CleanupUpload cleans expired unbound files in one upload category.
func (h *handler) CleanupUpload(nCtx contextx.IContext, category types.UploadCategory) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return err
	}

	req := &protoFile.CleanupUploadReq{Category: string(category)}
	if _, err := h.cli.cleanupUpload(nCtx, req); err != nil {
		return fmt.Errorf("failed to clean uploads, category(%s): %w", category, err)
	}

	return nil
}

// CleanupRelease cleans expired unbound files in one release type.
func (h *handler) CleanupRelease(nCtx contextx.IContext, releaseType types.ReleaseType) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return err
	}

	req := &protoFile.CleanupReleaseReq{ReleaseType: string(releaseType)}
	if _, err := h.cli.cleanupRelease(nCtx, req); err != nil {
		return fmt.Errorf("failed to clean releases, type(%s): %w", releaseType, err)
	}

	return nil
}

// CleanupExport cleans expired unbound files in the export group.
func (h *handler) CleanupExport(nCtx contextx.IContext) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return err
	}

	req := new(protoFile.CleanupExportReq)
	if _, err := h.cli.cleanupExport(nCtx, req); err != nil {
		return fmt.Errorf("failed to clean exports: %w", err)
	}

	return nil
}
