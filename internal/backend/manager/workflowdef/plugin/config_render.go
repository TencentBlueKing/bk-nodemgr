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
	"fmt"
	"maps"

	pluginUtils "github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils"
	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/manager/workflowdef/plugin/utils/configcontext"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/renderer"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// PreparePluginConfig fills template details and system context in memory without persisting them.
func PreparePluginConfig(nCtx contextx.IContext, source *configcontext.RenderContextSource,
	deployInfo *types.PluginDeploymentInfo, runtimeHost *types.Host, release *types.ReleasePlugin,
	conf *types.PluginDeploymentPluginConf) error {

	if !release.Enabled {
		return fmt.Errorf("plugin release is not enabled, plugin-name(%s), version(%s)",
			deployInfo.Process.PluginName, deployInfo.Process.Info.Version)
	}
	if err := pluginUtils.CheckDirPathSafe(deployInfo.BaseRuntime.SubConfigDir, deployInfo.Process.Platform.OS); err != nil {
		return fmt.Errorf("check subconfig dir safe failed, dir(%s): %w", deployInfo.BaseRuntime.SubConfigDir, err)
	}
	var renderContext map[string]any
	var err error
	switch release.TemplateRendererType {
	case types.TemplateRendererTypeGoTemplate:
		renderContext, err = configcontext.BuildGoTemplateContext(nCtx, source, deployInfo, runtimeHost, release)
		if err != nil {
			return fmt.Errorf("failed to generate go-template system config context: %w", err)
		}
	case types.TemplateRendererTypeJinja2:
		renderContext, err = configcontext.BuildJinja2Context(nCtx, source, deployInfo, runtimeHost, release)
		if err != nil {
			return fmt.Errorf("failed to generate jinja2 system config context: %w", err)
		}
	default:
		return fmt.Errorf("unsupported template renderer: %s", release.TemplateRendererType)
	}
	if err := configcontext.ValidateCustomContextBlacklist(conf.CustomConfigContext); err != nil {
		return fmt.Errorf("custom context validation failed: %w", err)
	}
	conf.TemplateRenderer = release.TemplateRendererType
	conf.SystemConfigContext = renderContext
	if err := fillPluginConfigDetails(release, conf); err != nil {
		return fmt.Errorf("failed to fill config details: %w", err)
	}

	return nil
}

type pluginConfigTemplateNotFoundError struct {
	templateName string
}

func (err *pluginConfigTemplateNotFoundError) Error() string {
	return fmt.Sprintf("no matched template for config detail, template-name(%s)", err.templateName)
}

func fillPluginConfigDetails(release *types.ReleasePlugin, conf *types.PluginDeploymentPluginConf) error {
	templates := make(map[types.PluginPkgConfigTemplateKey]types.PluginPkgConfigTemplate, len(release.ConfigTemplates))
	for _, tpl := range release.ConfigTemplates {
		templates[tpl.GetUniqueKey()] = tpl
	}
	for _, detail := range conf.ConfigFilesDetail {
		tpl, ok := templates[types.PluginPkgConfigTemplateKey{Name: detail.TemplateName, IsMainConfig: detail.IsMainConfig}]
		if !ok {
			return &pluginConfigTemplateNotFoundError{templateName: detail.TemplateName}
		}
		if detail.Name == "" {
			detail.Name = tpl.Name
		}
		detail.TemplateName = tpl.Name
		detail.Content = tpl.SourceContent
		detail.IsMainConfig = tpl.IsMainConfig
		detail.FilePath = splitPathAndCombineByOS(tpl.FilePath, release.Platform.OS)
	}

	return nil
}

type pluginConfigRenderError struct {
	index int
	cause error
}

func (err *pluginConfigRenderError) Error() string {
	return fmt.Sprintf("failed to render sub config template: %s", err.cause)
}

func (err *pluginConfigRenderError) Unwrap() error { return err.cause }

// RenderPluginConfig renders custom context and template contents in memory without persistence or logging.
func RenderPluginConfig(nCtx contextx.IContext, pluginConf *types.PluginDeploymentPluginConf) error {
	renderContext := make(map[string]any)
	renderHandler, err := renderer.NewRenderer(pluginConf.TemplateRenderer)
	if err != nil {
		return fmt.Errorf("failed to create template renderer: %w", err)
	}
	// Render custom context against system context before merging.
	customValueContext := make(map[string]any, len(pluginConf.SystemConfigContext))
	maps.Copy(customValueContext, pluginConf.SystemConfigContext)
	renderedCustomContext, err := renderer.RenderNestedMapWithContext(nCtx, renderHandler,
		pluginConf.CustomConfigContext, customValueContext)
	if err != nil {
		return fmt.Errorf("failed to render custom config context: %w", err)
	}
	switch pluginConf.TemplateRenderer {
	case types.TemplateRendererTypeJinja2:
		maps.Copy(renderContext, pluginConf.SystemConfigContext)
		maps.Copy(renderContext, renderedCustomContext)
	case types.TemplateRendererTypeGoTemplate:
		maps.Copy(renderContext, pluginConf.SystemConfigContext)
		renderContext[configcontext.GoTemplateKeyCustomContext] = renderedCustomContext
	default:
		return fmt.Errorf("unsupported template renderer type: %s", pluginConf.TemplateRenderer)
	}
	for idx, detail := range pluginConf.ConfigFilesDetail {
		detail.Content, err = renderer.RenderWithContext(nCtx, renderHandler, detail.Content, renderContext)
		if err != nil {
			return &pluginConfigRenderError{index: idx, cause: err}
		}
	}

	return nil
}
