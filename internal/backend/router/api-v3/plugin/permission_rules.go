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

// Package plugin defines the router to handle the plugin request.
// nolint: revive
package plugin

import (
	"errors"
	"fmt"
	"slices"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	authRouter "github.com/TencentBlueKing/bk-nodemgr/internal/backend/router/api-v3/auth"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

var (
	errEmptyPluginOperateTargets       = errors.New("plugin operate targets are empty")
	errPluginOperateDeniedByEmptyScope = errors.New("no authorized plugin operates")
	errPluginRequirementDeniedByScope  = errors.New("plugin is outside the authorized scope")
)

func (h *handler) narrowAuthorizedBizIDsForPluginView(rCtx restserver.IContext, requestedIDs []int64) ([]int64, bool, error) {
	scope, err := h.authorizer.ListAuthorizedInstances(rCtx, auth.ActionPluginView, types.AuthResourceTypeBiz)
	if err != nil {
		return nil, false, err
	}

	narrowedIDs, scopeIsAny, scopeIsEmpty, err := auth.ResolveAuthorizedResourceIDsInt64(
		scope, requestedIDs, types.AuthResourceTypeBiz,
	)
	if err != nil {
		return nil, false, err
	}

	if scopeIsAny {
		return requestedIDs, true, nil
	}

	if scopeIsEmpty {
		if checkErr := h.authorizer.Check(rCtx, auth.ActionPluginView, authRouter.BuildBizResources(requestedIDs...)); checkErr != nil {
			return nil, false, checkErr
		}
	}

	return narrowedIDs, false, nil
}

func narrowPluginConditionByBiz(condition *types.PluginCondition, narrowedBizIDs []int64, scopeIsAny bool) *types.PluginCondition {
	if scopeIsAny {
		return condition
	}

	if condition == nil {
		condition = &types.PluginCondition{}
	}

	if condition.ExactInclude == nil {
		condition.ExactInclude = &types.PluginExactFields{}
	}

	condition.ExactInclude.VisibleBizIDs = conv.SliceUnique(narrowedBizIDs)

	return condition
}

func (h *handler) authorizePluginOperate(rCtx restserver.IContext, params ...*types.PluginDeploymentParam) error {
	if len(params) == 0 {
		return errPluginOperateDeniedByEmptyScope
	}

	bizIDs := make([]int64, 0, len(params))
	pluginNames := make([]string, 0, len(params))
	for _, param := range params {
		if param == nil || param.BizID <= 0 || param.PluginName == "" {
			return errPluginOperateDeniedByEmptyScope
		}
		bizIDs = append(bizIDs, param.BizID)
		pluginNames = append(pluginNames, param.PluginName)
	}

	if err := h.authorizer.Check(rCtx, auth.ActionPluginOperate, authRouter.BuildBizResources(conv.SliceUnique(bizIDs)...)); err != nil {
		return err
	}

	plugins, _, err := h.daoPlugin.ListPlugins(rCtx, types.UnlimitedPage(), &types.PluginCondition{
		ExactInclude: &types.PluginExactFields{Name: conv.SliceUnique(pluginNames)},
	})
	if err != nil {
		return fmt.Errorf("failed to list plugins for visibility check: %w", err)
	}

	pluginMap := make(map[string]*types.Plugin, len(plugins))
	for _, plugin := range plugins {
		if plugin != nil {
			pluginMap[plugin.Name] = plugin
		}
	}

	for _, param := range params {
		plugin, ok := pluginMap[param.PluginName]
		if !ok || (len(plugin.VisibleBizIDs) > 0 && !slices.Contains(plugin.VisibleBizIDs, param.BizID)) {
			return errPluginOperateDeniedByEmptyScope
		}
	}

	return nil
}

func (h *handler) authorizePluginAssetManage(rCtx restserver.IContext, pluginName string) error {
	if pluginName == "" {
		return errPluginOperateDeniedByEmptyScope
	}

	exist, err := h.daoPlugin.ExistPluginByPluginName(rCtx, pluginName)
	if err != nil {
		return fmt.Errorf("failed to check plugin existence for asset authorization, plugin-name(%s): %w", pluginName, err)
	}
	if !exist {
		return errPluginOperateDeniedByEmptyScope
	}

	plugin, err := h.daoPlugin.GetPlugin(rCtx, pluginName)
	if err != nil {
		return fmt.Errorf("failed to get plugin for asset authorization, plugin-name(%s): %w", pluginName, err)
	}

	if len(plugin.VisibleBizIDs) > 0 {
		return h.authorizer.Check(
			rCtx, auth.ActionPluginOperate, authRouter.BuildBizResources(conv.SliceUnique(plugin.VisibleBizIDs)...),
		)
	}

	// Global plugins apply to every business, so editing them requires all-biz plugin_operate.
	scope, err := h.authorizer.ListAuthorizedInstances(rCtx, auth.ActionPluginOperate, types.AuthResourceTypeBiz)
	if err != nil {
		return err
	}
	if scope.IsAny {
		return nil
	}
	if checkErr := h.authorizer.Check(rCtx, auth.ActionPluginOperate, nil); checkErr != nil {
		return checkErr
	}

	return errPluginOperateDeniedByEmptyScope
}

func (h *handler) authorizeRequirementPlugin(rCtx restserver.IContext, action auth.Action, name string) error {
	names, scopeIsAny, err := h.authorizedPluginNames(rCtx, action, []string{name})
	if err != nil {
		return err
	}
	if !scopeIsAny && len(names) == 0 {
		return errPluginRequirementDeniedByScope
	}

	return nil
}

func (h *handler) authorizedPluginNames(rCtx restserver.IContext, action auth.Action, names []string) ([]string, bool, error) {
	scope, err := h.authorizer.ListAuthorizedInstances(rCtx, action, types.AuthResourceTypeBiz)
	if err != nil {
		return nil, false, err
	}

	bizIDs, scopeIsAny, _, err := auth.ResolveAuthorizedResourceIDsInt64(scope, nil, types.AuthResourceTypeBiz)
	if err != nil {
		return nil, false, err
	}
	if scopeIsAny {
		return names, true, nil
	}

	// An empty biz scope must still resolve global plugins (visible_biz_ids empty,
	// null, or missing); short-circuiting here would make them unreachable.
	plugins, err := h.domainPlugin.ListVisiblePluginByBizIDs(rCtx, bizIDs)
	if err != nil {
		return nil, false, err
	}

	// An empty name filter keeps every visible plugin.
	if len(names) == 0 {
		return conv.SliceToSlice(plugins, func(plugin *types.Plugin) string { return plugin.Name }), false, nil
	}

	visibleNames := make(map[string]struct{}, len(plugins))
	for _, plugin := range plugins {
		visibleNames[plugin.Name] = struct{}{}
	}

	authorizedNames := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := visibleNames[name]; ok {
			authorizedNames = append(authorizedNames, name)
		}
	}

	return authorizedNames, false, nil
}
