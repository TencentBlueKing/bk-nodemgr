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

// nolint: revive
package plugin

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/TencentBlueKing/bk-nodemgr/internal/backend/auth"
	pluginStg "github.com/TencentBlueKing/bk-nodemgr/internal/backend/storage/plugin"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	restserver "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/server"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

type stubRestContext struct {
	restserver.IContext
}

type stubAuthorizer struct {
	checkFn func(action auth.Action, resources []types.AuthResource) error
	scopeFn func(action auth.Action, resourceType types.AuthResourceType) (auth.AuthorizedScope, error)
}

func newTestPermissionDeniedError(action auth.Action) error {
	return auth.PermissionDeniedError{
		Actions: []auth.ActionInfo{{ID: string(action)}},
	}
}

func (s *stubAuthorizer) Check(_ contextx.IContext, action auth.Action, resources []types.AuthResource) error {
	if s.checkFn != nil {
		return s.checkFn(action, resources)
	}

	return newTestPermissionDeniedError(action)
}

func (s *stubAuthorizer) CheckMany(_ contextx.IContext, _ map[auth.Action][]types.AuthResource) error {
	return nil
}

func (s *stubAuthorizer) ListAuthorizedInstances(
	_ contextx.IContext, action auth.Action, resourceType types.AuthResourceType,
) (auth.AuthorizedScope, error) {
	if s.scopeFn != nil {
		return s.scopeFn(action, resourceType)
	}

	return auth.AuthorizedScope{}, nil
}

type stubPluginStorage struct {
	pluginStg.IDaoPlugin
	pluginStg.IDomainPlugin
	plugins             map[string]*types.Plugin
	listVisibleCalled   bool
	listVisibleBizInput []int64
}

func (s *stubPluginStorage) ExistPluginByPluginName(_ contextx.IContext, pluginName string) (bool, error) {
	_, ok := s.plugins[pluginName]

	return ok, nil
}

func (s *stubPluginStorage) GetPlugin(_ contextx.IContext, pluginName string) (*types.Plugin, error) {
	plugin, ok := s.plugins[pluginName]
	if !ok {
		return nil, errors.New("plugin not found")
	}

	return plugin, nil
}

func (s *stubPluginStorage) ListPlugins(
	_ contextx.IContext, _ types.Page, conditions ...*types.PluginCondition,
) ([]*types.Plugin, int64, error) {
	var names []string
	for _, cond := range conditions {
		if cond != nil && cond.ExactInclude != nil {
			names = append(names, cond.ExactInclude.Name...)
		}
	}

	result := make([]*types.Plugin, 0, len(names))
	for _, name := range names {
		if plugin, ok := s.plugins[name]; ok {
			result = append(result, plugin)
		}
	}

	return result, int64(len(result)), nil
}

func (s *stubPluginStorage) ListVisiblePluginByBizIDs(_ contextx.IContext, bizIDs []int64) ([]*types.Plugin, error) {
	s.listVisibleCalled = true
	s.listVisibleBizInput = append([]int64(nil), bizIDs...)

	result := make([]*types.Plugin, 0, len(s.plugins))
	for _, plugin := range s.plugins {
		if len(plugin.VisibleBizIDs) == 0 {
			result = append(result, plugin)
			continue
		}
		for _, bizID := range bizIDs {
			if slices.Contains(plugin.VisibleBizIDs, bizID) {
				result = append(result, plugin)
				break
			}
		}
	}

	return result, nil
}

func newBizAuthorizer(allowedBizIDs []int64, isAny bool) *stubAuthorizer {
	return &stubAuthorizer{
		checkFn: func(action auth.Action, resources []types.AuthResource) error {
			switch action {
			case auth.ActionPluginOperate, auth.ActionPluginView:
				if isAny {
					return nil
				}
				if len(resources) == 0 {
					return newTestPermissionDeniedError(action)
				}
				for _, res := range resources {
					if !slices.Contains(allowedBizIDs, parseTestInt64(res.ID)) {
						return newTestPermissionDeniedError(action)
					}
				}

				return nil
			default:
				return newTestPermissionDeniedError(action)
			}
		},
		scopeFn: func(_ auth.Action, resourceType types.AuthResourceType) (auth.AuthorizedScope, error) {
			if isAny {
				return auth.AuthorizedScope{IsAny: true, Resources: []types.AuthResource{}}, nil
			}
			resources := make([]types.AuthResource, 0, len(allowedBizIDs))
			for _, id := range allowedBizIDs {
				resources = append(resources, types.AuthResource{
					SystemID: types.SystemIDCMDB,
					Type:     resourceType,
					ID:       fmt.Sprintf("%d", id),
				})
			}

			return auth.AuthorizedScope{Resources: resources}, nil
		},
	}
}

func parseTestInt64(raw string) int64 {
	var id int64
	_, _ = fmt.Sscanf(raw, "%d", &id)

	return id
}

func TestAuthorizePluginOperate(t *testing.T) {
	storage := &stubPluginStorage{
		plugins: map[string]*types.Plugin{
			"bkmonitorbeat": {Name: "bkmonitorbeat", PkgName: "bkmonitorbeat"},
			"biz_only":      {Name: "biz_only", PkgName: "biz_only_pkg", VisibleBizIDs: []int64{10, 20}},
		},
	}

	tests := []struct {
		name        string
		allowedBiz  []int64
		params      []*types.PluginDeploymentParam
		expectAllow bool
	}{
		{
			name:        "zero biz permission denies global plugin on any host",
			allowedBiz:  nil,
			params:      []*types.PluginDeploymentParam{{HostID: 1, BizID: 10, PluginName: "bkmonitorbeat"}},
			expectAllow: false,
		},
		{
			name:        "single biz permission denies cross-biz global plugin host",
			allowedBiz:  []int64{10},
			params:      []*types.PluginDeploymentParam{{HostID: 2, BizID: 20, PluginName: "bkmonitorbeat"}},
			expectAllow: false,
		},
		{
			name:        "biz permission allows global plugin on authorized host",
			allowedBiz:  []int64{10},
			params:      []*types.PluginDeploymentParam{{HostID: 1, BizID: 10, PluginName: "bkmonitorbeat"}},
			expectAllow: true,
		},
		{
			name:        "biz permission allows private plugin visible to target biz",
			allowedBiz:  []int64{10},
			params:      []*types.PluginDeploymentParam{{HostID: 1, BizID: 10, PluginName: "biz_only"}},
			expectAllow: true,
		},
		{
			name:        "biz permission denies private plugin outside visible biz scope",
			allowedBiz:  []int64{30},
			params:      []*types.PluginDeploymentParam{{HostID: 3, BizID: 30, PluginName: "biz_only"}},
			expectAllow: false,
		},
		{
			name:        "empty params denied",
			allowedBiz:  []int64{10},
			params:      nil,
			expectAllow: false,
		},
		{
			name:        "unknown plugin denied",
			allowedBiz:  []int64{10},
			params:      []*types.PluginDeploymentParam{{HostID: 1, BizID: 10, PluginName: "missing"}},
			expectAllow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &handler{
				daoPlugin:  storage,
				authorizer: newBizAuthorizer(tt.allowedBiz, false),
			}

			err := h.authorizePluginOperate(stubRestContext{}, tt.params...)
			if tt.expectAllow {
				if err != nil {
					t.Fatalf("expected allow, got error: %v", err)
				}

				return
			}

			if err != nil {
				return
			}

			t.Fatal("expected permission denial, got nil")
		})
	}
}

func TestAuthorizePluginAssetManage(t *testing.T) {
	storage := &stubPluginStorage{
		plugins: map[string]*types.Plugin{
			"global_alias": {Name: "global_alias", PkgName: "official_pkg"},
			"scoped_plug":  {Name: "scoped_plug", PkgName: "scoped_pkg", VisibleBizIDs: []int64{10, 20}},
		},
	}

	tests := []struct {
		name        string
		allowedBiz  []int64
		isAny       bool
		pluginName  string
		expectAllow bool
	}{
		{
			name:        "global plugin denies zero permission user",
			pluginName:  "global_alias",
			expectAllow: false,
		},
		{
			name:        "global plugin denies single biz plugin_operate user",
			allowedBiz:  []int64{10},
			pluginName:  "global_alias",
			expectAllow: false,
		},
		{
			name:        "global plugin allows all-biz plugin_operate user",
			isAny:       true,
			pluginName:  "global_alias",
			expectAllow: true,
		},
		{
			name:        "scoped plugin denies partial biz plugin_operate user",
			allowedBiz:  []int64{10},
			pluginName:  "scoped_plug",
			expectAllow: false,
		},
		{
			name:        "scoped plugin allows user with plugin_operate on all visible biz ids",
			allowedBiz:  []int64{10, 20},
			pluginName:  "scoped_plug",
			expectAllow: true,
		},
		{
			name:        "scoped plugin allows all-biz plugin_operate user",
			isAny:       true,
			pluginName:  "scoped_plug",
			expectAllow: true,
		},
		{
			name:        "missing plugin denied",
			isAny:       true,
			pluginName:  "non_existent",
			expectAllow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &handler{
				daoPlugin:  storage,
				authorizer: newBizAuthorizer(tt.allowedBiz, tt.isAny),
			}

			err := h.authorizePluginAssetManage(stubRestContext{}, tt.pluginName)
			if tt.expectAllow {
				if err != nil {
					t.Fatalf("expected allow, got error: %v", err)
				}

				return
			}

			if err != nil {
				return
			}

			t.Fatal("expected permission denial, got nil")
		})
	}
}

func TestAuthorizedPluginViewNames_DeniesEmptyBizScope(t *testing.T) {
	storage := &stubPluginStorage{
		plugins: map[string]*types.Plugin{
			"bkmonitorbeat": {Name: "bkmonitorbeat", PkgName: "bkmonitorbeat"},
		},
	}
	h := &handler{
		domainPlugin: storage,
		authorizer:   newBizAuthorizer(nil, false),
	}

	_, _, err := h.authorizedPluginViewNames(stubRestContext{}, []string{"bkmonitorbeat"})
	var permErr auth.PermissionDeniedError
	if !errors.As(err, &permErr) {
		t.Fatalf("expected PermissionDeniedError, got %v", err)
	}
	if storage.listVisibleCalled {
		t.Fatal("expected ListVisiblePluginByBizIDs not to be called for empty biz scope")
	}
}

func TestAuthorizedPluginViewNames_IncludesGlobalPluginsForAuthorizedBiz(t *testing.T) {
	storage := &stubPluginStorage{
		plugins: map[string]*types.Plugin{
			"bkmonitorbeat": {Name: "bkmonitorbeat", PkgName: "bkmonitorbeat"},
			"biz_only":      {Name: "biz_only", PkgName: "biz_only", VisibleBizIDs: []int64{10}},
			"other_biz":     {Name: "other_biz", PkgName: "other_biz", VisibleBizIDs: []int64{20}},
		},
	}
	h := &handler{
		domainPlugin: storage,
		authorizer:   newBizAuthorizer([]int64{10}, false),
	}

	names, scopeIsAny, err := h.authorizedPluginViewNames(
		stubRestContext{}, []string{"bkmonitorbeat", "biz_only", "other_biz"},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if scopeIsAny {
		t.Fatal("expected scopeIsAny to be false")
	}
	if !slices.Equal(names, []string{"bkmonitorbeat", "biz_only"}) {
		t.Fatalf("authorizedPluginViewNames() = %v, want [bkmonitorbeat biz_only]", names)
	}

	allVisible, scopeIsAny, err := h.authorizedPluginViewNames(stubRestContext{}, nil)
	if err != nil {
		t.Fatalf("expected no error for unfiltered list, got %v", err)
	}
	if scopeIsAny {
		t.Fatal("expected scopeIsAny to be false for unfiltered list")
	}
	slices.Sort(allVisible)
	if !slices.Equal(allVisible, []string{"biz_only", "bkmonitorbeat"}) {
		t.Fatalf("authorizedPluginViewNames(nil) = %v, want [biz_only bkmonitorbeat]", allVisible)
	}
}
