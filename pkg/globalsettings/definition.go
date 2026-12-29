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

// Package globalsettings provides a singleton for global settings.
package globalsettings

import (
	"errors"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/scheduler"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

const (
	// CleanTriggerIntervalSecond defines the interval of cleaning trigger records.
	CleanTriggerIntervalSecond = "clean_trigger_interval_second"
	// CloudSGInspectIntervalSecond defines the interval of the read-only cloud security group inspection.
	CloudSGInspectIntervalSecond = "cloud_sg_inspect_interval_second"
	// CMDBTopoCacheTTLSeconds controls business topology caching. Zero bypasses the cache.
	CMDBTopoCacheTTLSeconds = "cmdb_topo_cache_ttl_seconds"
	// CMDBTopoCacheTTLSecondsDefault preserves the five-minute topology cache lifetime.
	CMDBTopoCacheTTLSecondsDefault = "300"
	// NetworkUnitSegmentRules defines the setting name for network unit segment rules.
	NetworkUnitSegmentRules = "networkunit_segment_rules"
	// PluginCompatibilityModePolicy defines the setting name for plugin compatibility mode policy.
	PluginCompatibilityModePolicy = "plugin_compatibility_mode_policy"

	// OperSyncAgentInfoMaxConcurrencyNum defines the max concurrency setting for sync agent info operations.
	OperSyncAgentInfoMaxConcurrencyNum = "oper_sync_agent_info_max_concurrency_num"
	// OperSyncAgentInfoMaxConcurrencyNumDefault defines the default max concurrency for sync agent info operations.
	OperSyncAgentInfoMaxConcurrencyNumDefault = "100"

	// OperSyncAgentStateMaxConcurrencyNum defines the max concurrency setting for sync agent state operations.
	OperSyncAgentStateMaxConcurrencyNum = "oper_sync_agent_state_max_concurrency_num"
	// OperSyncAgentStateMaxConcurrencyNumDefault defines the default max concurrency for sync agent state operations.
	OperSyncAgentStateMaxConcurrencyNumDefault = "100"

	// OperSyncAlivePluginProcessInfoMaxConcurrencyNum defines the max concurrency setting for sync alive plugin process info operations.
	OperSyncAlivePluginProcessInfoMaxConcurrencyNum = "oper_sync_alive_plugin_process_info_max_concurrency_num"
	// OperSyncAlivePluginProcessInfoMaxConcurrencyNumDefault defines the default max concurrency for sync alive plugin process info operations.
	OperSyncAlivePluginProcessInfoMaxConcurrencyNumDefault = "100"

	// OperSyncStoppedPluginProcessInfoMaxConcurrencyNum defines the max concurrency setting for sync stopped plugin process info operations.
	OperSyncStoppedPluginProcessInfoMaxConcurrencyNum = "oper_sync_stopped_plugin_process_info_max_concurrency_num"
	// OperSyncStoppedPluginProcessInfoMaxConcurrencyNumDefault defines the default max concurrency for sync stopped plugin process info operations.
	OperSyncStoppedPluginProcessInfoMaxConcurrencyNumDefault = "100"

	// OperCorrectRunningProcessStatusExpiryCycles defines the alive-sync cycles before a running V3 process expires.
	OperCorrectRunningProcessStatusExpiryCycles = "oper_correct_running_process_status_expiry_cycles"
	// OperCorrectRunningProcessStatusExpiryCyclesDefault defines the default V3 process expiry multiplier.
	OperCorrectRunningProcessStatusExpiryCyclesDefault = "3"

	// OperCorrectRunningProcessV2StatusExpiryCycles defines the alive-sync cycles before a running V2 process expires.
	OperCorrectRunningProcessV2StatusExpiryCycles = "oper_correct_running_process_v2_status_expiry_cycles"
	// OperCorrectRunningProcessV2StatusExpiryCyclesDefault defines the default V2 process expiry multiplier.
	OperCorrectRunningProcessV2StatusExpiryCyclesDefault = "3"

	// OperCorrectUnknownProcessStatusMaxConcurrencyNum defines the max concurrency setting for process status correction operations.
	OperCorrectUnknownProcessStatusMaxConcurrencyNum = "oper_correct_unknown_process_status_max_concurrency_num"
	// OperCorrectUnknownProcessStatusMaxConcurrencyNumDefault defines the default max concurrency for process status correction operations.
	OperCorrectUnknownProcessStatusMaxConcurrencyNumDefault = "100"

	// OperCleanOrphanProcessPageSize defines the maximum number of processes scanned per cleanup run.
	OperCleanOrphanProcessPageSize = "oper_clean_orphan_process_page_size"
	// OperCleanOrphanProcessPageSizeDefault defines the default cleanup scan limit.
	OperCleanOrphanProcessPageSizeDefault = "1000"

	// OperSyncHostMaxConcurrencyNum defines the max concurrency setting for sync host operations.
	OperSyncHostMaxConcurrencyNum = "oper_sync_host_max_concurrency_num"
	// OperSyncHostMaxConcurrencyNumDefault defines the default max concurrency for sync host operations.
	OperSyncHostMaxConcurrencyNumDefault = "100"

	// OperNodeInstallMaxConcurrencyNum defines the max concurrency setting for node install operations.
	OperNodeInstallMaxConcurrencyNum = "oper_node_install_max_concurrency_num"
	// OperNodeInstallMaxConcurrencyNumDefault defines the default max concurrency for node install operations.
	OperNodeInstallMaxConcurrencyNumDefault = "200"

	// OperNodeUpgradeMaxConcurrencyNum defines the max concurrency setting for node upgrade operations.
	OperNodeUpgradeMaxConcurrencyNum = "oper_node_upgrade_max_concurrency_num"
	// OperNodeUpgradeMaxConcurrencyNumDefault defines the default max concurrency for node upgrade operations.
	OperNodeUpgradeMaxConcurrencyNumDefault = "200"

	// OperNodeReconfigMaxConcurrencyNum defines the max concurrency setting for node reconfig operations.
	OperNodeReconfigMaxConcurrencyNum = "oper_node_reconfig_max_concurrency_num"
	// OperNodeReconfigMaxConcurrencyNumDefault defines the default max concurrency for node reconfig operations.
	OperNodeReconfigMaxConcurrencyNumDefault = "200"

	// OperNodeRestartMaxConcurrencyNum defines the max concurrency setting for node restart operations.
	OperNodeRestartMaxConcurrencyNum = "oper_node_restart_max_concurrency_num"
	// OperNodeRestartMaxConcurrencyNumDefault defines the default max concurrency for node restart operations.
	OperNodeRestartMaxConcurrencyNumDefault = "200"

	// OperNodeUninstallMaxConcurrencyNum defines the max concurrency setting for node uninstall operations.
	OperNodeUninstallMaxConcurrencyNum = "oper_node_uninstall_max_concurrency_num"
	// OperNodeUninstallMaxConcurrencyNumDefault defines the default max concurrency for node uninstall operations.
	OperNodeUninstallMaxConcurrencyNumDefault = "200"

	// OperNodeAssignProxyUnitMaxConcurrencyNum defines the max concurrency setting for node proxy unit assignment operations.
	OperNodeAssignProxyUnitMaxConcurrencyNum = "oper_node_assign_proxy_unit_max_concurrency_num"
	// OperNodeAssignProxyUnitMaxConcurrencyNumDefault defines the default max concurrency for node proxy unit assignment operations.
	OperNodeAssignProxyUnitMaxConcurrencyNumDefault = "200"

	// OperPluginInstallMaxConcurrencyNum defines the max concurrency setting for plugin install operations.
	OperPluginInstallMaxConcurrencyNum = "oper_plugin_install_max_concurrency_num"
	// OperPluginInstallMaxConcurrencyNumDefault defines the default max concurrency for plugin install operations.
	OperPluginInstallMaxConcurrencyNumDefault = "200"

	// OperPluginUpgradeMaxConcurrencyNum defines the max concurrency setting for plugin upgrade operations.
	OperPluginUpgradeMaxConcurrencyNum = "oper_plugin_upgrade_max_concurrency_num"
	// OperPluginUpgradeMaxConcurrencyNumDefault defines the default max concurrency for plugin upgrade operations.
	OperPluginUpgradeMaxConcurrencyNumDefault = "200"

	// OperPluginUninstallMaxConcurrencyNum defines the max concurrency setting for plugin uninstall operations.
	OperPluginUninstallMaxConcurrencyNum = "oper_plugin_uninstall_max_concurrency_num"
	// OperPluginUninstallMaxConcurrencyNumDefault defines the default max concurrency for plugin uninstall operations.
	OperPluginUninstallMaxConcurrencyNumDefault = "200"

	// OperPluginApplySubConfigMaxConcurrencyNum defines the max concurrency setting for plugin sub config apply operations.
	OperPluginApplySubConfigMaxConcurrencyNum = "oper_plugin_apply_sub_config_max_concurrency_num"
	// OperPluginApplySubConfigMaxConcurrencyNumDefault defines the default max concurrency for plugin sub config apply operations.
	OperPluginApplySubConfigMaxConcurrencyNumDefault = "200"

	// OperPluginRemoveSubConfigMaxConcurrencyNum defines the max concurrency setting for plugin sub config remove operations.
	OperPluginRemoveSubConfigMaxConcurrencyNum = "oper_plugin_remove_sub_config_max_concurrency_num"
	// OperPluginRemoveSubConfigMaxConcurrencyNumDefault defines the default max concurrency for plugin sub config remove operations.
	OperPluginRemoveSubConfigMaxConcurrencyNumDefault = "200"

	// OperPluginStartProcessMaxConcurrencyNum defines the max concurrency setting for plugin process start operations.
	OperPluginStartProcessMaxConcurrencyNum = "oper_plugin_start_process_max_concurrency_num"
	// OperPluginStartProcessMaxConcurrencyNumDefault defines the default max concurrency for plugin process start operations.
	OperPluginStartProcessMaxConcurrencyNumDefault = "200"

	// OperPluginRestartProcessMaxConcurrencyNum defines the max concurrency setting for plugin process restart operations.
	OperPluginRestartProcessMaxConcurrencyNum = "oper_plugin_restart_process_max_concurrency_num"
	// OperPluginRestartProcessMaxConcurrencyNumDefault defines the default max concurrency for plugin process restart operations.
	OperPluginRestartProcessMaxConcurrencyNumDefault = "200"

	// OperPluginStopProcessMaxConcurrencyNum defines the max concurrency setting for plugin process stop operations.
	OperPluginStopProcessMaxConcurrencyNum = "oper_plugin_stop_process_max_concurrency_num"
	// OperPluginStopProcessMaxConcurrencyNumDefault defines the default max concurrency for plugin process stop operations.
	OperPluginStopProcessMaxConcurrencyNumDefault = "200"

	// OperPluginMigrateFromV2MaxConcurrencyNum defines the max concurrency setting for plugin migrate-from-v2 operations.
	OperPluginMigrateFromV2MaxConcurrencyNum = "oper_plugin_migrate_from_v2_max_concurrency_num"
	// OperPluginMigrateFromV2MaxConcurrencyNumDefault defines the default max concurrency for plugin migrate-from-v2 operations.
	OperPluginMigrateFromV2MaxConcurrencyNumDefault = "200"

	// OperPluginStartDebugMaxConcurrencyNum defines the max concurrency setting for plugin debug start operations.
	OperPluginStartDebugMaxConcurrencyNum = "oper_plugin_start_debug_max_concurrency_num"
	// OperPluginStartDebugMaxConcurrencyNumDefault defines the default max concurrency for plugin debug start operations.
	OperPluginStartDebugMaxConcurrencyNumDefault = "200"
)

// PreDefinition returns the definition of global settings.
func PreDefinition() []*types.GlobalSettings {
	return []*types.GlobalSettings{
		{
			SettingName: CleanTriggerIntervalSecond,
			Value:       scheduler.Every1m,
		},
		{
			SettingName: CloudSGInspectIntervalSecond,
			Value:       scheduler.Every1h,
		},
		{
			SettingName: CMDBTopoCacheTTLSeconds,
			Value:       CMDBTopoCacheTTLSecondsDefault,
		},
		{
			SettingName: PluginCompatibilityModePolicy,
			Value:       `{"enabled_plugins":["bkmonitorbeat"],"disabled_biz":[]}`,
		},
		{
			SettingName: OperSyncAgentInfoMaxConcurrencyNum,
			Value:       OperSyncAgentInfoMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperSyncAgentStateMaxConcurrencyNum,
			Value:       OperSyncAgentStateMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperSyncAlivePluginProcessInfoMaxConcurrencyNum,
			Value:       OperSyncAlivePluginProcessInfoMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperSyncStoppedPluginProcessInfoMaxConcurrencyNum,
			Value:       OperSyncStoppedPluginProcessInfoMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperCorrectRunningProcessStatusExpiryCycles,
			Value:       OperCorrectRunningProcessStatusExpiryCyclesDefault,
		},
		{
			SettingName: OperCorrectRunningProcessV2StatusExpiryCycles,
			Value:       OperCorrectRunningProcessV2StatusExpiryCyclesDefault,
		},
		{
			SettingName: OperCorrectUnknownProcessStatusMaxConcurrencyNum,
			Value:       OperCorrectUnknownProcessStatusMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperCleanOrphanProcessPageSize,
			Value:       OperCleanOrphanProcessPageSizeDefault,
		},
		{
			SettingName: OperSyncHostMaxConcurrencyNum,
			Value:       OperSyncHostMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeInstallMaxConcurrencyNum,
			Value:       OperNodeInstallMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeUpgradeMaxConcurrencyNum,
			Value:       OperNodeUpgradeMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeReconfigMaxConcurrencyNum,
			Value:       OperNodeReconfigMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeRestartMaxConcurrencyNum,
			Value:       OperNodeRestartMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeUninstallMaxConcurrencyNum,
			Value:       OperNodeUninstallMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperNodeAssignProxyUnitMaxConcurrencyNum,
			Value:       OperNodeAssignProxyUnitMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginInstallMaxConcurrencyNum,
			Value:       OperPluginInstallMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginUpgradeMaxConcurrencyNum,
			Value:       OperPluginUpgradeMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginUninstallMaxConcurrencyNum,
			Value:       OperPluginUninstallMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginApplySubConfigMaxConcurrencyNum,
			Value:       OperPluginApplySubConfigMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginRemoveSubConfigMaxConcurrencyNum,
			Value:       OperPluginRemoveSubConfigMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginStartProcessMaxConcurrencyNum,
			Value:       OperPluginStartProcessMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginRestartProcessMaxConcurrencyNum,
			Value:       OperPluginRestartProcessMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginStopProcessMaxConcurrencyNum,
			Value:       OperPluginStopProcessMaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginMigrateFromV2MaxConcurrencyNum,
			Value:       OperPluginMigrateFromV2MaxConcurrencyNumDefault,
		},
		{
			SettingName: OperPluginStartDebugMaxConcurrencyNum,
			Value:       OperPluginStartDebugMaxConcurrencyNumDefault,
		},
	}
}

var (
	errUninitialized = errors.New("global settings storage not initialized")
	errNonexist      = errors.New("global settings not exist")
)

// ErrUninitialized returns an error indicating that the global settings storage is not initialized.
func ErrUninitialized() error {
	return errUninitialized
}

// ErrNonexist returns an error indicating that the global settings do not exist.
func ErrNonexist() error {
	return errNonexist
}
