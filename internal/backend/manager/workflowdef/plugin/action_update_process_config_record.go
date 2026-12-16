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

package plugin

import (
	"errors"
	"fmt"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/crypter"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

// ActionNameUpdateProcessConfigRecord identifies the action that commits applied config records.
const ActionNameUpdateProcessConfigRecord = "update_process_config_record"

// NewActionUpdateProcessConfigRecord creates an action to persist successfully applied configs.
func NewActionUpdateProcessConfigRecord(capability *Capability) action.Definition {
	return &actionUpdateProcessConfigRecord{
		daoPluginDeployment: capability.StoragePlugin,
		daoProcessConfig:    capability.StoragePlugin,
	}
}

// ActParamUpdateProcessConfigRecord defines the parameters for updating config records.
type ActParamUpdateProcessConfigRecord struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
}

type actionUpdateProcessConfigRecord struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	daoProcessConfig    pluginStg.IDaoProcessConfig
}

// Name returns the name of the action.
func (act *actionUpdateProcessConfigRecord) Name() string {
	return ActionNameUpdateProcessConfigRecord
}

// Version returns the version of the action.
func (act *actionUpdateProcessConfigRecord) Version() string {
	return "1.0.0"
}

// Description returns the description of the action.
func (act *actionUpdateProcessConfigRecord) Description() string {
	return "update process config record"
}

// Timeout returns the timeout of the action.
func (act *actionUpdateProcessConfigRecord) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionUpdateProcessConfigRecord) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionUpdateProcessConfigRecord) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionUpdateProcessConfigRecord) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn returns the backoff delay after an action failure.
func (act *actionUpdateProcessConfigRecord) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do persists config records after file delivery, old-file cleanup and any reload succeed.
func (act *actionUpdateProcessConfigRecord) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamUpdateProcessConfigRecord)
	if err = conv.MapToStruct(ctx.Data.Content, param); err != nil {
		return err
	}

	std := pluginUtils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, param.PluginActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	pluginConf, err := act.daoPluginDeployment.GetPluginDeploymentPluginConf(std.Context(), std.Token())
	if err != nil {
		return fmt.Errorf("failed to get plugin deployment plugin conf: %w", err)
	}
	if pluginConf == nil {
		return errors.New("plugin deployment plugin conf is nil")
	}

	if err := upsertPluginProcessConfigRecords(std, act.daoProcessConfig, pluginConf); err != nil {
		return err
	}

	std.InstanceData().Log().
		Zh("更新进程配置记录成功").
		En("updated process config records successfully").
		Info()

	return nil
}

func upsertPluginProcessConfigRecords(std *pluginUtils.PluginActionStandarder,
	daoProcessConfig pluginStg.IDaoProcessConfig, pluginConf *types.PluginDeploymentPluginConf) error {

	configs := conv.SliceToSlice(pluginConf.ConfigFilesDetail, func(detail *types.PluginConfigDetail) *types.ProcessConfig {
		return &types.ProcessConfig{
			Name:                detail.Name,
			FileName:            detail.FileName,
			TemplateName:        detail.TemplateName,
			ProcessName:         std.DeployInfo().Process.PluginName,
			HostID:              std.DeployInfo().Process.HostID,
			Set:                 pluginConf.Set,
			IsMainConfig:        detail.IsMainConfig,
			Content:             detail.Content,
			MD5:                 crypter.MD5Sum(detail.Content),
			FilePath:            detail.FilePath,
			CustomConfigContext: pluginConf.CustomConfigContext,
		}
	})

	if err := daoProcessConfig.UpsertProcessConfigs(std.Context(), configs...); err != nil {
		return fmt.Errorf("failed to upsert process configs: %w", err)
	}

	return nil
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionUpdateProcessConfigRecord) DisplayNameZh() string {
	return "更新进程配置记录"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionUpdateProcessConfigRecord) DisplayNameEn() string {
	return "Update Process Config Record"
}
