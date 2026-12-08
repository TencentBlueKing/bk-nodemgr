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
	"path/filepath"
	"strings"
	"time"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils/configcontext"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/winpath"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/workflow/action"
)

const (
	// ActionNameEnsureAndUpdatePluginConfigDetails defines the action name.
	ActionNameEnsureAndUpdatePluginConfigDetails = "ensure_and_update_plugin_config_details"
)

// NewActionEnsureAndUpdatePluginConfigDetails ...
func NewActionEnsureAndUpdatePluginConfigDetails(capability *Capability) action.Definition {
	return &actionEnsureAndUpdatePluginConfigDetails{
		daoPluginDeployment: capability.StoragePlugin,
		source: configcontext.NewRenderContextSource(
			capability.StorageTopo,
			capability.StorageTopo,
			capability.StorageTopo,
			capability.CMDBHandler,
			capability.FileHandler,
			capability.StoragePlugin,
		),
	}
}

// ActParamEnsureAndUpdatePluginConfigDetails ...
type ActParamEnsureAndUpdatePluginConfigDetails struct {
	pluginUtils.PluginActionStandardParam `json:",inline"`
}

// actionEnsureAndUpdatePluginConfigDetails ...
type actionEnsureAndUpdatePluginConfigDetails struct {
	daoPluginDeployment pluginStg.IDaoPluginDeployment
	source              *configcontext.RenderContextSource
}

// Name returns the name of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Name() string {
	return ActionNameEnsureAndUpdatePluginConfigDetails
}

// Version returns the version of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Version() string {
	return "1.0.0" // nolint: goconst
}

// Description returns the description of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Description() string {
	return "ensure and update plugin config details"
}

// Timeout returns the timeout of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Timeout() time.Duration {
	return 1 * time.Minute
}

// Tags returns the tags of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Tags() []action.Tag {
	return []action.Tag{}
}

// Queue returns the queue of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) Queue() action.Queue {
	return action.QueueDefault
}

// MaxRetryCount returns the max retry count of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) MaxRetryCount() uint {
	return 3 // nolint: mnd
}

// DelayFn this func define when this action fails, how long to wait before retrying.
func (act *actionEnsureAndUpdatePluginConfigDetails) DelayFn(attempt int) func() {
	return action.DefaultBackoffDelayFn(act, attempt)
}

// Do this func define what the action will do.
func (act *actionEnsureAndUpdatePluginConfigDetails) Do(ctx *action.InstanceContext) (err error) {
	param := new(ActParamEnsureAndUpdatePluginConfigDetails)
	err = conv.MapToStruct(ctx.Data.Content, param)
	if err != nil {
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

	hostInfo, err := act.source.Host(std.Context(), std.DeployInfo().Process.HostID)
	if err != nil {
		return err
	}
	// the login user is only the SSH authentication identity at install time;
	// GSE channel process/file operations use the host operate user instead.
	if err = pluginUtils.EnsureHostLoginUser(std, hostInfo); err != nil {
		return err
	}
	if err = pluginUtils.EnsureHostOperateUser(std, hostInfo); err != nil {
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

	if err = pluginUtils.CheckDirPathSafe(std.DeployInfo().BaseRuntime.SubConfigDir, std.DeployInfo().Process.Platform.OS); err != nil {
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

func (act *actionEnsureAndUpdatePluginConfigDetails) fillConfigDetails(std *pluginUtils.PluginActionStandarder, pluginRelease *types.ReleasePlugin,
	pluginConf *types.PluginDeploymentPluginConf) error {

	templateMap := make(map[types.PluginPkgConfigTemplateKey]types.PluginPkgConfigTemplate, len(pluginRelease.ConfigTemplates))

	for _, tpl := range pluginRelease.ConfigTemplates {
		templateMap[tpl.GetUniqueKey()] = tpl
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
func (act *actionEnsureAndUpdatePluginConfigDetails) DisplayNameZh() string {
	return "确保并更新插件配置详情"
}

// DisplayNameEn returns the English display name of the action.
func (act *actionEnsureAndUpdatePluginConfigDetails) DisplayNameEn() string {
	return "Ensure and Update Plugin Config Details"
}
