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
	"fmt"
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/pageexecutor"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameSyncBusiness defines the action name.
	ActionNameSyncBusiness = "sync_business"
)

// NewActionSyncBusiness creates a new actionSyncBusiness.
func NewActionSyncBusiness(capability *Capability) action.Definition {
	return &actionSyncBusiness{
		cmdbHandler:     capability.CMDBHandler,
		storageBusiness: capability.StorageTopo,
	}
}

// ActionParamSyncBusiness the action's param.
type ActionParamSyncBusiness struct {
	syncDataUtils.SyncDataActionStandardParam
}

type actionSyncBusiness struct {
	cmdbHandler     cmdb.IHandler
	storageBusiness topoStg.IStorageBusiness
}

// Name returns the name of the action.
func (act *actionSyncBusiness) Name() string {
	return ActionNameSyncBusiness
}

// Version returns the version of the action.
func (act *actionSyncBusiness) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionSyncBusiness) Description() string {
	return "sync business info from cmdb and update to storage"
}

// Timeout returns the timeout of this action.
func (act *actionSyncBusiness) Timeout() time.Duration {
	return 10 * time.Minute // nolint: mnd
}

// MaxRetryCount returns the max retry count of this action.
func (act *actionSyncBusiness) MaxRetryCount() uint {
	return 2 // nolint: mnd
}

// DelayFn returns the delay of this action.
func (act *actionSyncBusiness) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the tags of this action.
func (act *actionSyncBusiness) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionSyncBusiness) Queue() action.Queue {
	return action.QueueDefault
}

// Do the action.
func (act *actionSyncBusiness) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamSyncBusiness)
	err := conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	// initialize standard data.
	std := syncDataUtils.NewSyncDataActionStandarder()
	if err = std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return err
	}

	businesses, err := listCMDBBusinesses(std.Context(), act.cmdbHandler, act.Timeout())
	if err != nil {
		return err
	}

	active := make([]*types.Business, 0, len(businesses))
	archived := make([]int64, 0, len(businesses))
	for _, biz := range businesses {
		if biz.IsArchived {
			archived = append(archived, biz.BizID)

			continue
		}
		active = append(active, biz)
	}

	if err := deleteArchivedBusinesses(std.Context(), act.storageBusiness, archived); err != nil {
		return err
	}
	if len(active) == 0 {
		return nil
	}

	return act.storageBusiness.UpsertManyBusiness(std.Context(), active...)
}

func deleteArchivedBusinesses(nCtx contextx.IContext, storage topoStg.IStorageBusiness, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	if err := storage.DeleteManyBusiness(nCtx, ids...); err != nil {
		return fmt.Errorf("delete archived businesses: %w", err)
	}

	return nil
}

func listCMDBBusinesses(nCtx contextx.IContext, handler cmdb.IHandler, timeout time.Duration) ([]*types.Business, error) {
	executor := pageexecutor.NewPageExecutor[*types.Business](cmdb.CCPageSizeLimit, timeout)
	result, err := executor.Execute(nCtx, types.UnlimitedPage(), handler.SearchBusiness)
	if err != nil {
		return nil, fmt.Errorf("list CMDB businesses: %w", err)
	}

	return result.Items, nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionSyncBusiness) DisplayNameZh() string { return "同步业务" }

// DisplayNameEn returns the English display name of the action.
func (act *actionSyncBusiness) DisplayNameEn() string { return "Sync Business" }
