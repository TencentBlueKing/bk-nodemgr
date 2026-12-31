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
	"maps"
	"slices"
	"time"

	syncDataUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/syncdata/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	topoStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/topo"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/cmdb"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameCorrectArchivedBizHost defines the action name.
	ActionNameCorrectArchivedBizHost = "correct_archived_biz_host"

	pendingProcessBatchKey = "pending_process_batch"
)

// NewActionCorrectArchivedBizHost creates a new actionCorrectArchivedBizHost.
func NewActionCorrectArchivedBizHost(capability *Capability) action.Definition {
	return &actionCorrectArchivedBizHost{
		cmdbHandler:    capability.CMDBHandler,
		storageTopo:    capability.StorageTopo,
		storageProcess: capability.StoragePlugin,
	}
}

// ActionParamCorrectArchivedBizHost scopes the correction to a tenant and optional business and host IDs from Watch.
type ActionParamCorrectArchivedBizHost struct {
	syncDataUtils.SyncDataActionStandardParam

	// Empty ID lists select all archived businesses and their local hosts.
	BizIDs  []int64 `json:"biz_ids,omitempty"`
	HostIDs []int64 `json:"host_ids,omitempty"`
}

type actionCorrectArchivedBizHost struct {
	cmdbHandler    cmdb.IHandler
	storageTopo    topoStg.IStorage
	storageProcess pluginStg.IDaoProcess
}

// Name returns the name of the action.
func (act *actionCorrectArchivedBizHost) Name() string {
	return ActionNameCorrectArchivedBizHost
}

// Version returns the version of the action.
func (act *actionCorrectArchivedBizHost) Version() string {
	return "v1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionCorrectArchivedBizHost) Description() string {
	return "Correct host ownership for archived businesses"
}

// Timeout returns the timeout of this action.
func (act *actionCorrectArchivedBizHost) Timeout() time.Duration {
	return OperDefNameCorrectArchivedBizHostTimeout
}

// MaxRetryCount returns the max retry count of this action.
func (act *actionCorrectArchivedBizHost) MaxRetryCount() uint {
	return 2 // nolint: mnd
}

// DelayFn returns the delay of this action.
func (act *actionCorrectArchivedBizHost) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Tags returns the tags of this action.
func (act *actionCorrectArchivedBizHost) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionCorrectArchivedBizHost) Queue() action.Queue {
	return action.QueueDefault
}

type archiveCorrectionStats struct {
	archived, scanned, updates, retained, missing, removed, processHosts, removedProcesses int
}

func (stats *archiveCorrectionStats) log(std *syncDataUtils.SyncDataActionStandarder) {
	std.InstanceData().Log().
		Zh("归档业务 %d，扫描主机 %d，提交拓扑更新 %d，保留待确认 %d，缺少归属 %d，确认主机已移除 %d，校正进程归属涉及主机 %d，清理进程 %d",
			stats.archived, stats.scanned, stats.updates, stats.retained, stats.missing,
			stats.removed, stats.processHosts, stats.removedProcesses).
		En("archived businesses %d, hosts scanned %d, updates submitted %d, retained %d, missing relations %d, "+
			"hosts confirmed removed %d, hosts reconciled for processes %d, processes removed %d",
			stats.archived, stats.scanned, stats.updates, stats.retained, stats.missing,
			stats.removed, stats.processHosts, stats.removedProcesses).
		Info()
}

// Do reconciles local hosts using their current CMDB relations.
func (act *actionCorrectArchivedBizHost) Do(ctx *action.InstanceContext) error {
	param := new(ActionParamCorrectArchivedBizHost)
	if err := conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}
	std := syncDataUtils.NewSyncDataActionStandarder()
	if err := std.Initialize(ctx, param.SyncDataActionStandardParam); err != nil {
		return err
	}
	nCtx := std.Context()
	stats := &archiveCorrectionStats{}
	defer stats.log(std)

	// The worker reuses the instance data for retries. A previous write may
	// have already moved these hosts out of the archived business.
	if err := act.retryProcessBatch(std, stats); err != nil {
		return err
	}

	archived, active, err := act.businessScope(nCtx, param.BizIDs)
	if err != nil {
		return err
	}
	stats.archived = len(archived)
	if len(archived) == 0 {
		return nil
	}

	// Full sync delegates business writes to SyncBusiness. Watch can observe archival earlier.
	if len(param.BizIDs) > 0 {
		if err := deleteArchivedBusinesses(nCtx, act.storageTopo, archived); err != nil {
			return err
		}
	}

	hosts, err := act.listCorrectionHosts(nCtx, archived, param.HostIDs)
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		return nil
	}

	stats.scanned = len(hosts)

	return act.correctHosts(std, hosts, archived, active, stats)
}

// For Watch, defer target validation until the host relations identify the destinations.
func (act *actionCorrectArchivedBizHost) businessScope(nCtx contextx.IContext, bizIDs []int64) ([]int64, map[int64]bool, error) {
	if len(bizIDs) > 0 {
		businesses, err := act.cmdbHandler.ListBusinessesByID(nCtx, bizIDs)
		if err != nil {
			return nil, nil, fmt.Errorf("query source businesses: %w", err)
		}
		requested := make(map[int64]bool, len(bizIDs))
		for _, id := range bizIDs {
			requested[id] = true
		}
		archived := make([]int64, 0, len(businesses))
		for _, biz := range businesses {
			if requested[biz.BizID] && biz.IsArchived {
				archived = append(archived, biz.BizID)
			}
		}

		return archived, nil, nil
	}

	businesses, err := listCMDBBusinesses(nCtx, act.cmdbHandler, act.Timeout())
	if err != nil {
		return nil, nil, err
	}
	archived := make([]int64, 0, len(businesses))
	for _, biz := range businesses {
		if biz.IsArchived {
			archived = append(archived, biz.BizID)
		}
	}

	return archived, activeBusinessIDs(businesses), nil
}

func activeBusinessIDs(businesses []*types.Business) map[int64]bool {
	active := make(map[int64]bool, len(businesses))
	for _, biz := range businesses {
		if !biz.IsArchived {
			active[biz.BizID] = true
		}
	}

	return active
}

func listHostOwners(nCtx contextx.IContext, storage topoStg.IStorageHost, bizIDs, hostIDs []int64) ([]*types.Host, error) {
	selection := &types.HostFieldSelection{HostID: true, BizID: true}
	hosts, err := storage.ScanAllHostWithFields(nCtx, selection, &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{BizID: bizIDs, HostID: hostIDs},
	})
	if err != nil {
		return nil, fmt.Errorf("list local host owners: %w", err)
	}

	return hosts, nil
}

func (act *actionCorrectArchivedBizHost) listCorrectionHosts(nCtx contextx.IContext, archived, hostIDs []int64) ([]*types.Host, error) {
	if len(hostIDs) == 0 {
		return listHostOwners(nCtx, act.storageTopo, archived, nil)
	}

	// Watch may have moved the host already. Read its entire topology by ID.
	selection := &types.HostFieldSelection{HostID: true, BizID: true, Topo: true}
	hosts, err := act.storageTopo.ScanAllHostWithFields(nCtx, selection, &types.HostCondition{
		StaticExactInclude: &types.HostStaticExactFields{HostID: hostIDs},
	})
	if err != nil {
		return nil, fmt.Errorf("list hosts affected by Watch: %w", err)
	}

	return hosts, nil
}

func (act *actionCorrectArchivedBizHost) correctHosts(std *syncDataUtils.SyncDataActionStandarder, hosts []*types.Host,
	archived []int64, active map[int64]bool, stats *archiveCorrectionStats) error {

	nCtx := std.Context()
	ids := conv.SliceToSlice(hosts, func(host *types.Host) int64 { return host.HostID })
	relations, err := act.cmdbHandler.FindHostBizRelations(nCtx, ids)
	if err != nil {
		return fmt.Errorf("query CMDB host ownership: %w", err)
	}
	if relations == nil {
		return fmt.Errorf("missing CMDB host relation response")
	}
	if active == nil {
		active, err = act.activeDestinations(nCtx, relations)
		if err != nil {
			return err
		}
	}

	// Keep the observed business as the conditional write guard even after a Watch transfer.
	archivedSet := make(map[int64]bool, len(archived))
	for _, id := range archived {
		archivedSet[id] = true
	}
	missing := make(map[int64]int64)
	byOwner := make(map[int64][]*types.Host)
	for _, host := range hosts {
		relation, ok := relations[host.HostID]
		owner := host.Static.BizID
		if !ok && archivedSet[owner] {
			missing[host.HostID] = owner
			continue
		}
		if !ok || !active[relation.BizID] || len(relation.Topo) == 0 {
			stats.retained++
			continue
		}
		byOwner[owner] = append(byOwner[owner], host)
	}

	stats.missing = len(missing)
	for owner, group := range byOwner {
		if err := batchHandleHosts(nCtx, group, func(batch ...*types.Host) error {
			return act.applyHostBatch(std, owner, batch, relations, active[owner], stats)
		}); err != nil {
			return fmt.Errorf("correct hosts of business %d: %w", owner, err)
		}
	}

	return act.cleanMissingHosts(std, missing, stats)
}

func (act *actionCorrectArchivedBizHost) activeDestinations(nCtx contextx.IContext,
	relations map[int64]types.HostTopoRelation) (map[int64]bool, error) {

	ids := make([]int64, 0, len(relations))
	for _, rel := range relations {
		if rel.BizID > 0 && len(rel.Topo) > 0 {
			ids = append(ids, rel.BizID)
		}
	}
	if len(ids) == 0 {
		return map[int64]bool{}, nil
	}
	businesses, err := act.cmdbHandler.ListBusinessesByID(nCtx, conv.SliceUnique(ids))
	if err != nil {
		return nil, fmt.Errorf("query destination businesses: %w", err)
	}

	return activeBusinessIDs(businesses), nil
}

// A missing module relation alone never authorizes deletion.
func (act *actionCorrectArchivedBizHost) cleanMissingHosts(std *syncDataUtils.SyncDataActionStandarder,
	missing map[int64]int64, stats *archiveCorrectionStats) error {

	if len(missing) == 0 {
		return nil
	}
	nCtx := std.Context()
	existing, err := act.cmdbHandler.ListExistingHostIDs(nCtx, slices.Collect(maps.Keys(missing)))
	if err != nil {
		return fmt.Errorf("confirm missing hosts in CMDB: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("missing CMDB host inventory")
	}

	byOwner := make(map[int64][]int64)
	for id, owner := range missing {
		if existing[id] {
			stats.retained++
			continue
		}
		byOwner[owner] = append(byOwner[owner], id)
	}
	for owner, ids := range byOwner {
		if err := batchHandleHostIDs(nCtx, ids, func(batch ...int64) error {
			pending := pendingProcessBatch{SourceBizID: owner, HostIDs: batch, Cleanup: true}
			saveProcessBatch(std, pending)
			if err := act.storageTopo.DeleteManyHostByBizID(nCtx, owner, batch...); err != nil {
				return fmt.Errorf("delete confirmed missing hosts in business %d: %w", owner, err)
			}

			return act.finishProcessBatch(std, pending, stats)
		}); err != nil {
			return err
		}
	}

	return nil
}

func (act *actionCorrectArchivedBizHost) deleteOrphanProcesses(nCtx contextx.IContext, ids []int64,
	live []*types.Host, stats *archiveCorrectionStats) error {
	// The conditional delete may have skipped a transferred host, or a retry may see a restored host.
	missing := make(map[int64]bool, len(ids))
	for _, id := range ids {
		missing[id] = true
	}
	for _, host := range live {
		delete(missing, host.HostID)
	}
	stats.retained += len(live)
	stats.removed += len(missing)
	if len(missing) == 0 {
		return nil
	}

	processes, _, err := act.storageProcess.ListProcesses(nCtx, types.UnlimitedPage(), &types.ProcessCondition{
		ExactInclude: &types.ProcessExactFields{HostID: slices.Collect(maps.Keys(missing))},
	})
	if err != nil {
		return fmt.Errorf("list processes of deleted hosts: %w", err)
	}
	for _, process := range processes {
		if !missing[process.HostID] {
			continue
		}
		if err := act.storageProcess.DeleteProcess(nCtx, process.HostID, process.PluginName); err != nil {
			return fmt.Errorf("delete orphan process %s on host %d: %w", process.PluginName, process.HostID, err)
		}
		stats.removedProcesses++
	}

	return nil
}

type pendingProcessBatch struct {
	Cleanup        bool    `json:"cleanup,omitempty" bson:"cleanup,omitempty"`
	SourceBizID    int64   `json:"source_biz_id" bson:"source_biz_id"`
	SourceIsActive bool    `json:"source_is_active" bson:"source_is_active"`
	HostIDs        []int64 `json:"host_ids" bson:"host_ids"`
}

func (act *actionCorrectArchivedBizHost) applyHostBatch(std *syncDataUtils.SyncDataActionStandarder, owner int64,
	hosts []*types.Host, relations map[int64]types.HostTopoRelation, ownerIsActive bool, stats *archiveCorrectionStats) error {

	pending := pendingProcessBatch{
		SourceBizID:    owner,
		SourceIsActive: ownerIsActive,
		HostIDs:        make([]int64, 0, len(hosts)),
	}
	updates := make([]*types.Host, 0, len(hosts))
	for _, host := range hosts {
		rel := relations[host.HostID]
		target := &types.Host{
			HostID:   host.HostID,
			TenantID: std.TenantID(),
			Static:   &types.HostStatic{BizID: rel.BizID, Topo: rel.Topo},
		}
		if len(host.Static.Topo) != len(rel.Topo) || hasHostTopoChanged(host, target) {
			updates = append(updates, target)
		}
		// Watch can succeed on the host but fail on the associated processes.
		pending.HostIDs = append(pending.HostIDs, host.HostID)
	}

	saveProcessBatch(std, pending)
	if len(updates) > 0 {
		if err := act.storageTopo.UpdateHostBizAndTopo(std.Context(), owner, updates...); err != nil {
			return err
		}
	}

	stats.updates += len(updates)

	return act.finishProcessBatch(std, pending, stats)
}

func saveProcessBatch(std *syncDataUtils.SyncDataActionStandarder, pending pendingProcessBatch) {
	data := std.InstanceData()
	if data.PrivateData == nil {
		data.PrivateData = make(map[string]any)
	}
	// Record the batch before the conditional write, which may succeed only partially.
	data.PrivateData[pendingProcessBatchKey] = pending
}

func (act *actionCorrectArchivedBizHost) retryProcessBatch(std *syncDataUtils.SyncDataActionStandarder, stats *archiveCorrectionStats) error {
	data := std.InstanceData().PrivateData
	if _, ok := data[pendingProcessBatchKey]; !ok {
		return nil
	}
	var saved struct {
		Batch pendingProcessBatch `json:"pending_process_batch"`
	}
	if err := conv.MapToStruct(data, &saved); err != nil {
		return fmt.Errorf("decode pending process batch: %w", err)
	}
	if saved.Batch.SourceBizID <= 0 || len(saved.Batch.HostIDs) == 0 {
		return fmt.Errorf("invalid pending process batch")
	}

	return act.finishProcessBatch(std, saved.Batch, stats)
}

func (act *actionCorrectArchivedBizHost) finishProcessBatch(std *syncDataUtils.SyncDataActionStandarder,
	pending pendingProcessBatch, stats *archiveCorrectionStats) error {

	nCtx := std.Context()
	// Re-read live hosts so retries follow later transfers and skip unsuccessful writes.
	persisted, err := listHostOwners(nCtx, act.storageTopo, nil, pending.HostIDs)
	if err != nil {
		return err
	}
	if pending.Cleanup {
		if err := act.deleteOrphanProcesses(nCtx, pending.HostIDs, persisted, stats); err != nil {
			return err
		}
		delete(std.InstanceData().PrivateData, pendingProcessBatchKey)

		return nil
	}
	byBiz := make(map[int64][]int64)
	for _, host := range persisted {
		id := host.Static.BizID
		if id > 0 && (id != pending.SourceBizID || pending.SourceIsActive) {
			byBiz[id] = append(byBiz[id], host.HostID)
		}
	}
	if len(byBiz) == 0 {
		delete(std.InstanceData().PrivateData, pendingProcessBatchKey)

		return nil
	}
	businesses, err := act.cmdbHandler.ListBusinessesByID(nCtx, slices.Collect(maps.Keys(byBiz)))
	if err != nil {
		return fmt.Errorf("query process destination businesses: %w", err)
	}
	active := activeBusinessIDs(businesses)
	for id, hostIDs := range byBiz {
		if !active[id] {
			continue
		}
		if err := act.storageProcess.UpdateProcessManyHostBizID(nCtx, id, hostIDs...); err != nil {
			return fmt.Errorf("update process business %d: %w", id, err)
		}
		stats.processHosts += len(hostIDs)
	}
	delete(std.InstanceData().PrivateData, pendingProcessBatchKey)

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionCorrectArchivedBizHost) DisplayNameZh() string {
	return "校正归档业务主机归属"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionCorrectArchivedBizHost) DisplayNameEn() string {
	return "Correct Archived Business Host Ownership"
}
