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

package process

import (
	"fmt"
	"sync"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	platfmt "github.com/TencentBlueKing/bk-nodemgr/pkg/format/platform"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"go.mongodb.org/mongo-driver/mongo"
)

// IHandler process handler interface.
type IHandler interface {
	// Create create a new process.
	Create(nCtx contextx.IContext, process *types.Process) error

	// Count count process by conditions.
	Count(nCtx contextx.IContext, opts ...OptFn) (int64, error)

	// List lists process by page and conditions.
	List(nCtx contextx.IContext, page types.Page, opts ...OptFn) ([]*types.Process, int64, error)

	// ScanWithLimit scans at most limit processes by conditions.
	ScanWithLimit(nCtx contextx.IContext, limit int64, opts ...OptFn) ([]*types.Process, error)

	// Get gets a process by conditions.
	Get(nCtx contextx.IContext, opts ...OptFn) (*types.Process, error)

	// Delete delete a process by conditions.
	Delete(nCtx contextx.IContext, hostID int64, pluginName string) error

	// Exist check a process exist by conditions.
	Exist(nCtx contextx.IContext, hostID int64, pluginName string) (bool, error)

	IUpdater
	IDistribution
	IDistinctor
}

// IUpdater process updater interface.
type IUpdater interface {
	// Update writes the selected fields of a process. Selecting Requirements with an empty slice clears them.
	Update(nCtx contextx.IContext, hostID int64, pluginName string, fields types.ProcessUpdateFields, process *types.Process) error

	// UpdateInfo update a process info by conditions.
	UpdateInfo(nCtx contextx.IContext, hostID int64, pluginName string, processInfo *types.ProcessInfo) error

	// UpdateManyInfo batch update process info by process ID.
	UpdateManyInfo(nCtx contextx.IContext, processInfosDeltas []*types.ProcessInfoDelta) error

	// UpdateInfoStatusAndLastSyncAt atomically updates process status and last sync time by conditions.
	UpdateInfoStatusAndLastSyncAt(nCtx contextx.IContext, status types.ProcessStatus, lastSyncAt time.Time, opts ...OptFn) error

	// UpdateManyHostBizID update process biz id for host ids.
	UpdateManyHostBizID(nCtx contextx.IContext, bizID int64, hostID ...int64) error
}

// IDistribution process distribution interface.
type IDistribution interface {
	// GetProcessDistributionByHostID get process distribution by host ID.
	GetProcessDistributionByHostID(nCtx contextx.IContext, opts ...OptFn) (map[int64]int64, error)

	// GetProcessDistributionByPluginName get process distribution by plugin name.
	GetProcessDistributionByPluginName(nCtx contextx.IContext, opts ...OptFn) (map[string]int64, error)
}

// IDistinctor process distinct interface.
type IDistinctor interface {
	// DistinctCPUArch distinct with field cpu-arch.
	DistinctCPUArch(nCtx contextx.IContext, opts ...OptFn) ([]criteria.CPUArch, error)

	// DistinctInfoVersion distinct with field info-version.
	DistinctInfoVersion(nCtx contextx.IContext, opts ...OptFn) ([]string, error)

	// DistinctInfoStatus distinct with field info-status.
	DistinctInfoStatus(nCtx contextx.IContext, opts ...OptFn) ([]types.ProcessStatus, error)

	// DistinctPlatformOS distinct with field platform-os.
	DistinctPlatformOS(nCtx contextx.IContext, opts ...OptFn) ([]criteria.OSType, error)

	// DistinctPluginName distinct with field plugin-name.
	DistinctPluginName(nCtx contextx.IContext, opts ...OptFn) ([]string, error)

	// DistinctGroup distinct with field group.
	DistinctGroup(nCtx contextx.IContext, opts ...OptFn) ([]string, error)

	// DistinctPkgName distinct with field pkg-name.
	DistinctPkgName(nCtx contextx.IContext, opts ...OptFn) ([]string, error)
}

var _ IHandler = &Handler{}

// Handler this is a Handler to operate process table.
type Handler struct {
	client *mongo.Database
	// daoMap stores dao's containing tenant information.
	// Do not edit the daoMap except with the tenantDao func.
	daoMap sync.Map
}

func (h *Handler) tenantDao(tenantID string) *dao {
	tableName := TableName(tenantID)

	if d, ok := h.daoMap.Load(tableName); ok {
		return d.(*dao) // nolint: forcetypeassert
	}

	newDaoClient := newDao(h.client, tableName)
	if err := newDaoClient.EnsureIndexes(); err != nil {
		logger.G.Sys().WithErr(err).With("table-name", tableName).Warn("failed to ensure process indexes")
	}

	d, _ := h.daoMap.LoadOrStore(tableName, newDaoClient)

	// note: we can be sure that only the tenantDao func edit the daoMap,
	// so we can just use the type assertion here.
	return d.(*dao) // nolint: forcetypeassert
}

// New create a new process handler.
func New(client *mongo.Database) *Handler {
	return &Handler{
		client: client,
		daoMap: sync.Map{},
	}
}

// Create create a new process.
func (h *Handler) Create(nCtx contextx.IContext, process *types.Process) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return err
	}

	data := convProcessFromTypes(process)

	if err := h.tenantDao(nCtx.TenantID()).Create(nCtx, data); err != nil {
		return fmt.Errorf("failed to create process, err: %w", err)
	}

	return nil
}

// Count count host by conditions.
func (h *Handler) Count(nCtx contextx.IContext, opts ...OptFn) (int64, error) {
	if err := nCtx.CheckTenantID(); err != nil {
		return 0, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	return h.tenantDao(nCtx.TenantID()).Count(nCtx, filter)
}

// List list process by page and conditions.
func (h *Handler) List(nCtx contextx.IContext, page types.Page, opts ...OptFn) ([]*types.Process, int64, error) {
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, 0, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	num, err := h.tenantDao(nCtx.TenantID()).Count(nCtx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOpt := base.ParsePage(page)

	data, err := h.tenantDao(nCtx.TenantID()).List(nCtx, filter, findOpt)
	if err != nil {
		return nil, 0, err
	}

	process := make([]*types.Process, len(data))
	for idx, host := range data {
		process[idx] = convertProcessToTypes(host)
	}

	return process, num, nil
}

// ScanWithLimit scans at most limit processes by conditions.
func (h *Handler) ScanWithLimit(nCtx contextx.IContext, limit int64, opts ...OptFn) ([]*types.Process, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	if err := nCtx.CheckTenantID(); err != nil {
		return nil, fmt.Errorf("failed to scan processes: %w", err)
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	data, err := h.tenantDao(nCtx.TenantID()).ScanWithLimit(nCtx, filter, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to scan processes: %w", err)
	}

	processes := make([]*types.Process, len(data))
	for idx, process := range data {
		processes[idx] = convertProcessToTypes(process)
	}

	return processes, nil
}

// Get get a process.
func (h *Handler) Get(nCtx contextx.IContext, opts ...OptFn) (*types.Process, error) {
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	data, err := h.tenantDao(nCtx.TenantID()).Get(nCtx, filter)
	if err != nil {
		return nil, err
	}

	return convertProcessToTypes(data), nil
}

// Update writes the selected fields of a process. Selecting Requirements with an empty slice clears them.
func (h *Handler) Update(nCtx contextx.IContext, hostID int64, pluginName string, fields types.ProcessUpdateFields, process *types.Process) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %v", err)
	}

	if process == nil {
		return fmt.Errorf("process is nil")
	}

	data := convProcessFromTypes(process)
	updates := generateProcessUpdates(fields, data)
	if len(updates) == 0 {
		return base.ErrInvalidParam(fmt.Errorf("no fields to update"))
	}

	filter := base.AliveFilter()
	filter = WithHostID(hostID)(filter)
	filter = WithPluginName(pluginName)(filter)
	docs := []*base.DocumentFieldUpdate{{Filter: filter, Fields: updates}}
	if err := h.tenantDao(nCtx.TenantID()).UpdateOneFieldBulk(nCtx, docs); err != nil {
		return fmt.Errorf("failed to update process: %w", err)
	}

	return nil
}

func generateProcessUpdates(fields types.ProcessUpdateFields, data *Process) map[string]any {
	updates := make(map[string]any)
	if fields.HostID {
		updates[FieldKeyHostID] = data.HostID
	}
	if fields.BizID {
		updates[FieldKeyBizID] = data.BizID
	}
	if fields.PluginName {
		updates[FieldKeyPluginName] = data.Name
	}
	if fields.PluginGroup {
		updates[FieldKeyGroup] = data.Group
	}
	if fields.PluginPkgName {
		updates[FieldKeyPkgName] = data.PluginPkgName
	}
	if fields.Generation {
		updates[FieldKeyGeneration] = data.Generation
	}
	if fields.Platform {
		updates[FieldKeyPlatform] = data.Platform
	}
	if fields.BindIP {
		updates[FieldKeyBindIP] = data.BindIP
	}
	if fields.BindPort {
		updates[FieldKeyBindPort] = data.BindPort
	}
	if fields.Info {
		updates[FieldKeyInfo] = data.Info
	}
	if fields.Identity {
		updates[FieldKeyIdentity] = data.Identity
	}
	if fields.Controller {
		updates[FieldKeyController] = data.Controller
	}
	if fields.Resource {
		updates[FieldKeyResource] = data.Resource
	}
	if fields.MonitorPolicy {
		updates[FieldKeyMonitorPolicy] = data.MonitorPolicy
	}
	if fields.Runtime && data.Runtime != nil {
		updates[FieldKeyRuntime] = data.Runtime
	}
	if fields.Requirements {
		updates[FieldKeyRequirements] = data.Requirements
	}

	return updates
}

// UpdateInfo update process info.
func (h *Handler) UpdateInfo(nCtx contextx.IContext, hostID int64, pluginName string, processInfo *types.ProcessInfo) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %v", err)
	}

	filter := base.AliveFilter()
	opts := []base.OptFn{
		WithHostID(hostID),
		WithPluginName(pluginName),
	}
	for _, opt := range opts {
		filter = opt(filter)
	}

	data := convProcessInfoFromTypes(*processInfo)
	err := h.tenantDao(nCtx.TenantID()).UpdateField(nCtx, filter, FieldKeyInfo, data)
	if err != nil {
		logger.G.Sys().With("host-id", hostID).With("plugin-name", pluginName).WithErr(err).Error("failed to update process info")

		return fmt.Errorf("failed to update process info: %v", err)
	}

	return nil
}

// UpdateManyInfo batch update process info by process ID.
func (h *Handler) UpdateManyInfo(nCtx contextx.IContext, processInfosDeltas []*types.ProcessInfoDelta) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %v", err)
	}

	processUpdates := make([]*base.DocumentFieldUpdate, len(processInfosDeltas))
	for idx, processInfosDelta := range processInfosDeltas {
		filter := base.AliveFilter()
		opts := []base.OptFn{
			WithHostID(processInfosDelta.HostID),
			WithPluginName(processInfosDelta.PluginName),
		}
		for _, opt := range opts {
			filter = opt(filter)
		}

		processUpdates[idx] = &base.DocumentFieldUpdate{
			Filter: filter,
			Fields: map[string]any{
				FieldKeyInfo: convProcessInfoFromTypes(processInfosDelta.ProcessInfo),
			},
		}
	}

	err := h.tenantDao(nCtx.TenantID()).UpdateOneFieldBulk(nCtx, processUpdates)
	if err != nil {
		logger.G.Sys().WithErr(err).Error("failed to batch update process info")

		return fmt.Errorf("failed to batch update process info: %v", err)
	}

	return nil
}

// UpdateInfoStatusAndLastSyncAt atomically updates process status and last sync time by conditions.
func (h *Handler) UpdateInfoStatusAndLastSyncAt(nCtx contextx.IContext, status types.ProcessStatus, lastSyncAt time.Time, opts ...OptFn) error {
	if nCtx == nil {
		return base.ErrInvalidContext()
	}

	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %w", err)
	}

	if err := status.Validate(); err != nil {
		return err
	}

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	updates := []*base.DocumentFieldUpdate{{
		Filter: filter,
		Fields: map[string]any{
			FieldKeyInfoStatus:     string(status),
			FieldKeyInfoLastSyncAt: lastSyncAt,
		},
	}}
	if err := h.tenantDao(nCtx.TenantID()).UpdateManyFieldsBulk(nCtx, updates); err != nil {
		return fmt.Errorf("failed to update process info status and last sync time: %w", err)
	}

	return nil
}

// UpdateManyHostBizID update process biz id for host ids.
func (h *Handler) UpdateManyHostBizID(nCtx contextx.IContext, bizID int64, hostID ...int64) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %w", err)
	}

	if len(hostID) == 0 {
		return nil
	}

	filter := base.AliveFilter()
	filter = WithHostID(hostID...)(filter)

	err := h.tenantDao(nCtx.TenantID()).UpdateField(nCtx, filter, FieldKeyBizID, bizID)
	if err != nil {
		logger.G.Sys().With("host-id", hostID).With("biz-id", bizID).WithErr(err).Error("failed to update process biz id")

		return fmt.Errorf("failed to update process biz id, host-id(%v): %w", hostID, err)
	}

	return nil
}

// Delete delete process.
func (h *Handler) Delete(nCtx contextx.IContext, hostID int64, pluginName string) error {
	if err := nCtx.CheckTenantID(); err != nil {
		return fmt.Errorf("failed to check tenant id: %v", err)
	}

	filter := base.AliveFilter()
	opts := []base.OptFn{
		WithHostID(hostID),
		WithPluginName(pluginName),
	}

	for _, opt := range opts {
		filter = opt(filter)
	}

	err := h.tenantDao(nCtx.TenantID()).HardDelete(nCtx, filter)

	if err != nil {
		logger.G.Sys().With("host-id", hostID).With("plugin-name", pluginName).WithErr(err).Error("failed to delete process")

		return fmt.Errorf("failed to delete process: %v", err)
	}

	return nil
}

// Exist check process exist.
func (h *Handler) Exist(nCtx contextx.IContext, hostID int64, pluginName string) (bool, error) {
	if err := nCtx.CheckTenantID(); err != nil {
		return false, fmt.Errorf("failed to check tenant id: %v", err)
	}

	filter := base.AliveFilter()
	opts := []base.OptFn{
		WithHostID(hostID),
		WithPluginName(pluginName),
	}
	for _, opt := range opts {
		filter = opt(filter)
	}

	exist, err := h.tenantDao(nCtx.TenantID()).Exist(nCtx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to check process exist: %v", err)
	}

	return exist, nil
}

// GetProcessDistributionByHostID gets the process distribution by host id.
func (h *Handler) GetProcessDistributionByHostID(nCtx contextx.IContext, opts ...OptFn) (map[int64]int64, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	if err := nCtx.CheckTenantID(); err != nil {
		return nil, fmt.Errorf("failed to get process distribution by host id: %w", err)
	}

	tenantID := nCtx.TenantID()

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	results, err := h.tenantDao(tenantID).getProcessDistributionByHostID(nCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get process distribution by host id: %w", err)
	}

	hostIDDistribution := make(map[int64]int64)
	for _, result := range results {
		hostIDDistribution[result.HostID] = result.ProcessCount
	}

	return hostIDDistribution, nil
}

// GetProcessDistributionByPluginName gets the process distribution by plugin name.
func (h *Handler) GetProcessDistributionByPluginName(nCtx contextx.IContext, opts ...OptFn) (map[string]int64, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	if err := nCtx.CheckTenantID(); err != nil {
		return nil, fmt.Errorf("failed to get process distribution by plugin name: %w", err)
	}

	tenantID := nCtx.TenantID()

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	results, err := h.tenantDao(tenantID).getProcessDistributionByPluginName(nCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get process distribution by plugin name: %w", err)
	}

	pluginNameDistribution := make(map[string]int64)
	for _, result := range results {
		pluginNameDistribution[result.PluginName] = result.ProcessCount
	}

	return pluginNameDistribution, nil
}

// DistinctCPUArch distincts with field node-role.
func (h *Handler) DistinctCPUArch(nCtx contextx.IContext, opts ...OptFn) ([]criteria.CPUArch, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyPlatformArch, opts...)
	if err != nil {
		return nil, err
	}

	archList, err := conv.SliceToSliceWithError[string, criteria.CPUArch](result, func(s string) (criteria.CPUArch, error) {
		arch := criteria.CPUArch(s)
		if err := arch.Validate(); err != nil {
			return "", err
		}

		return arch, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get distinct cpu arch: %w", err)
	}

	return archList, nil
}

func (h *Handler) distinctString(nCtx contextx.IContext, key string, opts ...OptFn) ([]string, error) {
	if err := nCtx.CheckTenantID(); err != nil {
		return nil, err
	}

	tenantID := nCtx.TenantID()

	filter := base.AliveFilter()
	for _, opt := range opts {
		filter = opt(filter)
	}

	return h.tenantDao(tenantID).DistinctString(nCtx, key, filter, nil)
}

// DistinctInfoVersion distincts with field info version.
func (h *Handler) DistinctInfoVersion(nCtx contextx.IContext, opts ...OptFn) ([]string, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyInfoVersion, opts...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DistinctPluginName distincts with field plugin name.
func (h *Handler) DistinctPluginName(nCtx contextx.IContext, opts ...OptFn) ([]string, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyPluginName, opts...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DistinctGroup distincts with field group.
func (h *Handler) DistinctGroup(nCtx contextx.IContext, opts ...OptFn) ([]string, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyGroup, opts...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DistinctPkgName distincts with field plugin package name.
func (h *Handler) DistinctPkgName(nCtx contextx.IContext, opts ...OptFn) ([]string, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyPkgName, opts...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// DistinctInfoStatus distincts with field info status.
func (h *Handler) DistinctInfoStatus(nCtx contextx.IContext, opts ...OptFn) ([]types.ProcessStatus, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyInfoStatus, opts...)
	if err != nil {
		return nil, err
	}

	statusList, err := conv.SliceToSliceWithError[string, types.ProcessStatus](result, func(s string) (types.ProcessStatus, error) {
		status := types.ProcessStatus(s)
		if err := status.Validate(); err != nil {
			return "", err
		}

		return status, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get distinct info status: %w", err)
	}

	return statusList, nil
}

// DistinctPlatformOS distincts with field platform os.
func (h *Handler) DistinctPlatformOS(nCtx contextx.IContext, opts ...OptFn) ([]criteria.OSType, error) {
	if nCtx == nil {
		return nil, base.ErrInvalidContext()
	}

	result, err := h.distinctString(nCtx, FieldKeyPlatformOS, opts...)
	if err != nil {
		return nil, err
	}

	osList, err := conv.SliceToSliceWithError[string, criteria.OSType](result, func(s string) (criteria.OSType, error) {
		osType := criteria.OSType(s)
		if err := osType.Validate(); err != nil {
			return "", err
		}

		return osType, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get distinct platform os: %w", err)
	}

	return osList, nil
}

func convertProcessToTypes(data *Process) *types.Process {
	process := &types.Process{
		TenantID:      data.TenantID,
		HostID:        data.HostID,
		BizID:         data.BizID,
		PluginName:    data.Name,
		PluginPkgName: data.PluginPkgName,
		PluginGroup:   data.Group,
		Platform: platfmt.Platform{
			OS:   criteria.OSType(data.Platform.OS),
			Arch: criteria.CPUArch(data.Platform.Arch),
		},
		Generation: types.Generation(data.Generation),
		BindIP:     data.BindIP,
		BindPort:   data.BindPort,
		Info: types.ProcessInfo{
			Pid:        data.Info.Pid,
			Version:    data.Info.Version,
			AgentID:    data.Info.AgentID,
			AutoStart:  data.Info.Trusteeship,
			Status:     types.ProcessStatus(data.Info.Status),
			LastSyncAt: data.Info.LastSyncAt,
		},
		Identity: types.ProcessIdentity{

			Name:       data.Identity.Name,
			SetupPath:  data.Identity.SetupPath,
			PidPath:    data.Identity.PidPath,
			ConfigPath: data.Identity.ConfigPath,
			LogPath:    data.Identity.LogPath,
			User:       data.Identity.User,
		},
		Controller: types.ProcessController{
			StartCmd:   data.Controller.StartCmd,
			StopCmd:    data.Controller.StopCmd,
			RestartCmd: data.Controller.RestartCmd,
			ReloadCmd:  data.Controller.ReloadCmd,
			DebugCmd:   data.Controller.DebugCmd,
			KillCmd:    data.Controller.KillCmd,
			VersionCmd: data.Controller.VersionCmd,
			HealthCmd:  data.Controller.HealthCmd,
		},
		Resource: types.ProcessResource{
			CPULimitPercent: data.Resource.CPULimitPercent,
			MemLimitPercent: data.Resource.MemLimitPercent,
		},
		Runtime: convertProcessRuntimeToTypes(data.Runtime),
		MonitorPolicy: types.ProcessMonitorPolicy{
			RestartType:    types.ProcessRestartType(data.MonitorPolicy.RestartType),
			StartCheckSecs: data.MonitorPolicy.StartCheckSecs,
			StopCheckSecs:  data.MonitorPolicy.StopCheckSecs,
			OpTimeoutSecs:  data.MonitorPolicy.OpTimeoutSecs,
		},
		Requirements: conv.SliceToSlice(data.Requirements, func(requirement processRequirement) types.ProcessRequirement {
			return types.ProcessRequirement{
				RequirementID:  requirement.RequirementID,
				TargetPath:     requirement.TargetPath,
				TargetFileName: requirement.TargetFileName,
				MD5:            requirement.MD5,
			}
		}),
	}

	return process
}

func convProcessFromTypes(process *types.Process) *Process {
	data := &Process{
		TenantID:      process.TenantID,
		HostID:        process.HostID,
		BizID:         process.BizID,
		Name:          process.PluginName,
		Group:         process.PluginGroup,
		PluginPkgName: process.PluginPkgName,
		Generation:    int64(process.Generation),
		Platform:      convPlatformFromTypes(process.Platform),
		BindIP:        process.BindIP,
		BindPort:      process.BindPort,
		Info:          convProcessInfoFromTypes(process.Info),
		Identity:      convProcessIdentityFromTypes(process.Identity),
		Controller: processController{
			StartCmd:   process.Controller.StartCmd,
			StopCmd:    process.Controller.StopCmd,
			RestartCmd: process.Controller.RestartCmd,
			ReloadCmd:  process.Controller.ReloadCmd,
			DebugCmd:   process.Controller.DebugCmd,
			KillCmd:    process.Controller.KillCmd,
			VersionCmd: process.Controller.VersionCmd,
			HealthCmd:  process.Controller.HealthCmd,
		},
		Resource: processResource{
			CPULimitPercent: process.Resource.CPULimitPercent,
			MemLimitPercent: process.Resource.MemLimitPercent,
		},
		Runtime: convProcessRuntimeFromTypes(process.Runtime),
		MonitorPolicy: processMonitorPolicy{
			RestartType:    string(process.MonitorPolicy.RestartType),
			StartCheckSecs: process.MonitorPolicy.StartCheckSecs,
			StopCheckSecs:  process.MonitorPolicy.StopCheckSecs,
			OpTimeoutSecs:  process.MonitorPolicy.OpTimeoutSecs,
		},
		Requirements: conv.SliceToSlice(process.Requirements, func(requirement types.ProcessRequirement) processRequirement {
			return processRequirement{
				RequirementID:  requirement.RequirementID,
				TargetPath:     requirement.TargetPath,
				TargetFileName: requirement.TargetFileName,
				MD5:            requirement.MD5,
			}
		}),
	}

	return data
}

func convertProcessRuntimeToTypes(runtime *processRuntime) *types.ProcessRuntime {
	if runtime == nil {
		return nil
	}

	return &types.ProcessRuntime{
		BaseDeployDir: runtime.BaseDeployDir,
		DeployDir:     runtime.DeployDir,
		PluginHomeDir: runtime.PluginHomeDir,
		LogDir:        runtime.LogDir,
		DataDir:       runtime.DataDir,
		RunDir:        runtime.RunDir,
		ConfigDir:     runtime.ConfigDir,
		SubConfigDir:  runtime.SubConfigDir,
	}
}

func convProcessRuntimeFromTypes(runtime *types.ProcessRuntime) *processRuntime {
	if runtime == nil {
		return nil
	}

	return &processRuntime{
		BaseDeployDir: runtime.BaseDeployDir,
		DeployDir:     runtime.DeployDir,
		PluginHomeDir: runtime.PluginHomeDir,
		LogDir:        runtime.LogDir,
		DataDir:       runtime.DataDir,
		RunDir:        runtime.RunDir,
		ConfigDir:     runtime.ConfigDir,
		SubConfigDir:  runtime.SubConfigDir,
	}
}

func convProcessInfoFromTypes(info types.ProcessInfo) processInfo {
	processInfo := processInfo{
		Pid:         info.Pid,
		Version:     info.Version,
		AgentID:     info.AgentID,
		Trusteeship: info.AutoStart,
		Status:      string(info.Status),
		LastSyncAt:  info.LastSyncAt,
	}

	return processInfo
}

func convProcessIdentityFromTypes(identity types.ProcessIdentity) processIdentity {
	return processIdentity{
		Name:       identity.Name,
		SetupPath:  identity.SetupPath,
		PidPath:    identity.PidPath,
		ConfigPath: identity.ConfigPath,
		LogPath:    identity.LogPath,
		User:       identity.User,
	}
}

func convPlatformFromTypes(p platfmt.Platform) platform {
	return platform{
		OS:   string(p.OS),
		Arch: string(p.Arch),
	}
}
