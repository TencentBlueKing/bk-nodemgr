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

package pluginv2

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	pluginV2Utils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/pluginv2/utils/configcontext"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/winpath"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameEnsureAndUpdatePluginConfigDetailsV2 defines the action name.
	ActionNameEnsureAndUpdatePluginConfigDetailsV2 = "ensure_and_update_plugin_config_details_v2"
)

// NewActionEnsureAndUpdatePluginConfigDetailsV2 ...
func NewActionEnsureAndUpdatePluginConfigDetailsV2(capability *Capability) action.Definition {
	return &actionEnsureAndUpdatePluginConfigDetailsV2{
		daoPluginDeployment: capability.StoragePlugin,
		source: configcontext.NewRenderContextSource(
			capability.StorageTopo, capability.StorageTopo, capability.StorageTopo,
			capability.CMDBHandler, capability.FileHandler, capability.StoragePlugin,
		),
	}
}

// ActParamEnsureAndUpdatePluginConfigDetailsV2 ...
type ActParamEnsureAndUpdatePluginConfigDetailsV2 struct {
	pluginV2Utils.PluginActionStandardParam `json:",inline"`
}

// actionEnsureAndUpdatePluginConfigDetailsV2 ...
type actionEnsureAndUpdatePluginConfigDetailsV2 struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	source              *configcontext.RenderContextSource
}

// Name returns the name of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Name() string {
	return ActionNameEnsureAndUpdatePluginConfigDetailsV2
}

// Version returns the version of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Version() string {
	return "1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Description() string {
	return "ensure and update plugin config details v2"
}

// Timeout returns the timeout of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamEnsureAndUpdatePluginConfigDetailsV2)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
		return err
	}

	std := pluginV2Utils.NewPluginActionStandarder(act.daoPluginDeployment)
	if err = std.Initialize(ctx, param.PluginActionStandardParam); err != nil {
		return err
	}
	defer func() {
		if storeErr := std.Save(); storeErr != nil {
			err = errors.Join(storeErr, err)
		}
	}()

	hostInfo, err := act.source.Host(std.Context(), std.DeployInfo().Process.HostID)
	if err != nil {
		return err
	}
	// the login user is only the SSH authentication identity at install time;
	// GSE channel process/file operations use the host operate user instead.
	if err = pluginV2Utils.EnsureHostLoginUser(std, hostInfo); err != nil {
		return err
	}
	if err = pluginV2Utils.EnsureHostOperateUser(std, hostInfo); err != nil {
		return err
	}
	pluginRelease, err := act.source.Release(std.Context(), types.ReleasePluginKey{
		Generation: std.DeployInfo().Process.Generation,
		Platform:   std.DeployInfo().Process.Platform,
		Version:    std.DeployInfo().Process.Info.Version,
		Name:       std.DeployInfo().Process.PluginPkgName,
	})
	if err != nil {
		return err
	}
	if !pluginRelease.Enabled {
		return fmt.Errorf("plugin release is not enabled, plugin-name(%s), version(%s)",
			std.DeployInfo().Process.PluginName, std.DeployInfo().Process.Info.Version)
	}

	pluginConf, err := act.source.PluginConf(std.Context(), std.Token())
	if err != nil {
		return err
	}

	if err = pluginV2Utils.CheckDirPathSafe(std.DeployInfo().BaseRuntime.SubConfigDir, std.DeployInfo().Process.Platform.OS); err != nil {
		return fmt.Errorf("check subconfig dir safe failed, dir(%s): %w", std.DeployInfo().BaseRuntime.SubConfigDir, err)
	}

	var renderContext map[string]any
	switch pluginRelease.TemplateRendererType {
	case types.TemplateRendererTypeGoTemplate:
		renderContext, err = configcontext.BuildGoTemplateContext(std.Context(), act.source, std.DeployInfo(), hostInfo, pluginRelease)
		if err != nil {
			return fmt.Errorf("failed to generate go-template system config context: %w", err)
		}
	case types.TemplateRendererTypeJinja2:
		renderContext, err = configcontext.BuildJinja2Context(std.Context(), act.source, std.DeployInfo(), hostInfo, pluginRelease)
		if err != nil {
			return fmt.Errorf("failed to generate jinja2 system config context: %w", err)
		}
	default:
		return fmt.Errorf("unsupported template renderer: %s", pluginRelease.TemplateRendererType)
	}

	if err := configcontext.ValidateCustomContextBlacklist(pluginConf.CustomConfigContext); err != nil {
		return fmt.Errorf("custom context validation failed: %w", err)
	}

	pluginConf.TemplateRenderer = pluginRelease.TemplateRendererType
	pluginConf.SystemConfigContext = renderContext
	if err := act.fillConfigDetails(std, pluginRelease, pluginConf); err != nil {
		return fmt.Errorf("failed to fill config details: %w", err)
	}

	if err := act.daoPluginDeployment.UpdatePluginDeploymentPluginConf(std.Context(), std.Token(), pluginConf); err != nil {
		return fmt.Errorf("failed to update plugin deployment plugin conf: %w", err)
	}

	return nil
}

func (act *actionEnsureAndUpdatePluginConfigDetailsV2) fillConfigDetails(std *pluginV2Utils.PluginActionStandarder,
	pluginRelease *types.ReleasePlugin, pluginConf *types.PluginDeploymentPluginConf) error {

	templateMap := make(map[types.PluginPkgConfigTemplateKey]types.PluginPkgConfigTemplate, len(pluginRelease.ConfigTemplates))
	var mainTemplate *types.PluginConfigDetail

	for _, tpl := range pluginRelease.ConfigTemplates {
		templateMap[tpl.GetUniqueKey()] = tpl

		if tpl.IsMainConfig && mainTemplate == nil {
			mainTemplate = &types.PluginConfigDetail{
				Name:         tpl.Name,
				FileName:     tpl.Name,
				TemplateName: tpl.Name,
				Content:      tpl.SourceContent,
				IsMainConfig: tpl.IsMainConfig,
				FilePath:     splitPathAndCombineByOS(tpl.FilePath, pluginRelease.Platform.OS),
			}
		}
	}

	for idx, detail := range pluginConf.ConfigFilesDetail {
		tpl, ok := templateMap[types.PluginPkgConfigTemplateKey{
			Name:         detail.TemplateName,
			IsMainConfig: detail.IsMainConfig,
		}]
		if !ok {
			std.InstanceData().Log().Zh("未匹配到模板, template-name(%s), plugin-name(%s)", detail.TemplateName, pluginRelease.Name).
				En("no matched template, template-name(%s), plugin-name(%s)", detail.TemplateName, pluginRelease.Name).
				Error()

			return fmt.Errorf("no matched template for config detail, template-name(%s)", detail.TemplateName)
		}

		name := detail.Name
		if name == "" {
			name = tpl.Name
		}

		pluginConf.ConfigFilesDetail[idx].Name = name
		if detail.FileName == "" {
			pluginConf.ConfigFilesDetail[idx].FileName = name
		}
		pluginConf.ConfigFilesDetail[idx].TemplateName = tpl.Name
		pluginConf.ConfigFilesDetail[idx].Content = tpl.SourceContent
		pluginConf.ConfigFilesDetail[idx].IsMainConfig = tpl.IsMainConfig
		pluginConf.ConfigFilesDetail[idx].FilePath = splitPathAndCombineByOS(tpl.FilePath, pluginRelease.Platform.OS)
	}

	if len(pluginConf.ConfigFilesDetail) == 0 && mainTemplate != nil {
		pluginConf.ConfigFilesDetail = []*types.PluginConfigDetail{mainTemplate}
	}

	return nil
}

func splitPathAndCombineByOS(fullPath string, osType criteria.OSType) string {
	if len(fullPath) == 0 {
		return fullPath
	}

	var paths []string
	switch {
	case strings.Contains(fullPath, string(filepath.Separator)):
		paths = strings.Split(fullPath, string(filepath.Separator))
	case strings.Contains(fullPath, string(winpath.DirSeparator)):
		paths = strings.Split(fullPath, string(winpath.DirSeparator))
	default:
		return fullPath
	}

	sep := winpath.DirSeparator
	if osType != criteria.OSWindows {
		// notice: nodemgr is running on linux operating system, so we use filepath for non-windows OS type
		sep = filepath.Separator
	}

	return strings.Join(paths, string(sep))
}

// DisplayNameZh returns the Chinese display name of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) DisplayNameZh() string {
	return "确保并更新 V2 插件配置详情"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionEnsureAndUpdatePluginConfigDetailsV2) DisplayNameEn() string {
	return "Ensure and Update V2 Plugin Config Details"
}
