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

package cmdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	restclient "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/client"
	restdiscovery "github.com/TencentBlueKing/bk-nodemgr/pkg/rest/discovery"
	apigwclient "github.com/TencentBlueKing/bk-nodemgr/pkg/thirdparty/apigw/client"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tracing"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func TestBuildModuleMatchedTopoRelationsByModuleID(t *testing.T) {
	relationsByModuleID := buildModuleMatchedTopoRelationsByModuleID([]int64{101, 101, 102})

	if len(relationsByModuleID) != 2 {
		t.Fatalf("expected 2 module relations, got %d", len(relationsByModuleID))
	}
	assertTargetMatchedTopoRelation(t, relationsByModuleID[101], TopoNodeObjIDModule, 101)
	assertTargetMatchedTopoRelation(t, relationsByModuleID[102], TopoNodeObjIDModule, 102)
}

func TestTopoNodeMatchesModulePaths(t *testing.T) {
	modulePaths := [][]*Node{
		{
			{BKObjID: TopoNodeObjIDBiz, BKInstID: 2},
			{BKObjID: TopoNodeObjIDSet, BKInstID: 3},
			{BKObjID: "custom", BKInstID: 4},
			{BKObjID: TopoNodeObjIDModule, BKInstID: 5},
		},
	}

	cases := []struct {
		name     string
		topoNode *types.ScopeTopoNode
		matched  bool
	}{
		{name: "biz", topoNode: &types.ScopeTopoNode{TopoObjID: TopoNodeObjIDBiz, TopoInstID: 2}, matched: true},
		{name: "set", topoNode: &types.ScopeTopoNode{TopoObjID: TopoNodeObjIDSet, TopoInstID: 3}, matched: true},
		{name: "custom", topoNode: &types.ScopeTopoNode{TopoObjID: "custom", TopoInstID: 4}, matched: true},
		{name: "module", topoNode: &types.ScopeTopoNode{TopoObjID: TopoNodeObjIDModule, TopoInstID: 5}, matched: true},
		{name: "wrong set", topoNode: &types.ScopeTopoNode{TopoObjID: TopoNodeObjIDSet, TopoInstID: 6}, matched: false},
		{name: "nil", matched: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matched := topoNodeMatchesModulePaths(2, 5, modulePaths, tc.topoNode)
			if matched != tc.matched {
				t.Fatalf("expected matched %v, got %v", tc.matched, matched)
			}
		})
	}
}

func TestAssignAndFilterMatchedTopoRelationsByModuleID(t *testing.T) {
	targets := []*types.Target{
		{ServiceInstance: types.ServiceInstance{ModuleID: 101}},
		{ServiceInstance: types.ServiceInstance{ModuleID: 102}},
		{ServiceInstance: types.ServiceInstance{ModuleID: 103}},
		nil,
	}
	relationsByModuleID := map[int64][]types.TargetMatchedTopoRelation{
		101: {{TopoObjID: TopoNodeObjIDModule, TopoInstID: 101}},
		102: {{TopoObjID: TopoNodeObjIDSet, TopoInstID: 201}},
	}

	assignMatchedTopoRelationsByModuleID(targets, relationsByModuleID)

	assertTargetMatchedTopoRelation(t, targets[0].MatchedTopoRelations, TopoNodeObjIDModule, 101)
	assertTargetMatchedTopoRelation(t, targets[1].MatchedTopoRelations, TopoNodeObjIDSet, 201)
	if len(targets[2].MatchedTopoRelations) != 0 {
		t.Fatalf("expected no relations for unmatched module, got %v", targets[2].MatchedTopoRelations)
	}

	filteredTargets := filterTargetsWithMatchedTopoRelations(targets)
	if len(filteredTargets) != 2 {
		t.Fatalf("expected 2 filtered targets, got %d", len(filteredTargets))
	}
}

func TestWithMatchedTopoRelationsByHostTopo(t *testing.T) {
	targets := []*types.Target{
		{Host: types.Host{Static: &types.HostStatic{Topo: []*types.HostTopo{
			{SetID: 201, ModuleID: 101},
			{SetID: 201, ModuleID: 102},
		}}}},
		{Host: types.Host{Static: &types.HostStatic{Topo: []*types.HostTopo{
			{SetID: 202, ModuleID: 103},
		}}}},
		{Host: types.Host{Static: &types.HostStatic{}}},
		{Host: types.Host{}},
		nil,
	}
	relationsByModuleID := map[int64][]types.TargetMatchedTopoRelation{
		101: {{TopoObjID: TopoNodeObjIDSet, TopoInstID: 201}, {TopoObjID: TopoNodeObjIDModule, TopoInstID: 101}},
		102: {{TopoObjID: TopoNodeObjIDSet, TopoInstID: 201}, {TopoObjID: TopoNodeObjIDModule, TopoInstID: 102}},
	}

	matchedTargets := withMatchedTopoRelationsByHostTopo(targets, relationsByModuleID)

	if len(matchedTargets) != len(targets)-1 {
		t.Fatalf("expected %d targets with the nil one skipped, got %d", len(targets)-1, len(matchedTargets))
	}
	// notice: the shared set relation must be deduplicated across the host modules.
	want := []types.TargetMatchedTopoRelation{
		{TopoObjID: TopoNodeObjIDSet, TopoInstID: 201},
		{TopoObjID: TopoNodeObjIDModule, TopoInstID: 101},
		{TopoObjID: TopoNodeObjIDModule, TopoInstID: 102},
	}
	if len(matchedTargets[0].MatchedTopoRelations) != len(want) {
		t.Fatalf("expected %d unioned relations, got %v", len(want), matchedTargets[0].MatchedTopoRelations)
	}
	for idx, relation := range want {
		if matchedTargets[0].MatchedTopoRelations[idx] != relation {
			t.Fatalf("expected relation %v at %d, got %v", relation, idx, matchedTargets[0].MatchedTopoRelations[idx])
		}
	}
	if len(matchedTargets[1].MatchedTopoRelations) != 0 {
		t.Fatalf("expected no relations for unmatched module, got %v", matchedTargets[1].MatchedTopoRelations)
	}
	if len(matchedTargets[2].MatchedTopoRelations) != 0 || len(matchedTargets[3].MatchedTopoRelations) != 0 {
		t.Fatalf("expected no relations for hosts without topo")
	}
	for idx, target := range targets {
		if target != nil && len(target.MatchedTopoRelations) != 0 {
			t.Fatalf("expected input target %d untouched, got %v", idx, target.MatchedTopoRelations)
		}
	}
}

func assertTargetMatchedTopoRelation(
	t *testing.T,
	relations []types.TargetMatchedTopoRelation,
	topoObjID string,
	topoInstID int64,
) {
	t.Helper()
	if len(relations) != 1 {
		t.Fatalf("expected one relation, got %d", len(relations))
	}
	if relations[0].TopoObjID != topoObjID || relations[0].TopoInstID != topoInstID {
		t.Fatalf("expected relation %s/%d, got %s/%d",
			topoObjID, topoInstID, relations[0].TopoObjID, relations[0].TopoInstID)
	}
}

func TestModuleIDsWithoutTemplateIDs(t *testing.T) {
	h := &Handler{}
	ctx := contextx.New(t.Context(), contextx.WithTenantID("default"))

	t.Run("modules only", func(t *testing.T) {
		ids, err := h.getModuleIDsByServiceTemplateIDs(ctx, 2, nil, []int64{103, 103, 104})
		require.NoError(t, err)
		require.Equal(t, []int64{103, 104}, ids)
	})
	t.Run("no service template or module filters", func(t *testing.T) {
		ids, err := h.getModuleIDsByServiceTemplateIDs(ctx, 2, nil, nil)
		require.NoError(t, err)
		require.Equal(t, []int64{}, ids)
	})
	t.Run("sets only", func(t *testing.T) {
		modules := []*ModuleInfo{
			{BKModuleID: 101, BKSetID: 201},
			{BKModuleID: 102, BKSetID: 202},
			{BKModuleID: 103, BKSetID: 202, SetTemplateID: 11},
		}
		require.Equal(t, []int64{102, 103}, filterSetTemplateModuleIDs(modules, nil, []int64{202}))
	})
	t.Run("no set filters", func(t *testing.T) {
		ids, err := h.getModuleIDsBySetTemplateIDs(ctx, 2, nil, nil)
		require.NoError(t, err)
		require.Empty(t, ids)
	})
}

func TestTemplateHostTargets(t *testing.T) {
	modules := []*ModuleInfo{
		{BKModuleID: 102, BKSetID: 202, ServiceTemplateID: 1, SetTemplateID: 11},
		{BKModuleID: 101, BKSetID: 201, ServiceTemplateID: 1, SetTemplateID: 11},
		{BKModuleID: 103, BKSetID: 203, ServiceTemplateID: 2, SetTemplateID: 12},
	}
	cases := []struct {
		name    string
		service *types.ScopeServiceTemplate
		set     *types.ScopeSetTemplate
		empty   bool
		queried []int64
		matched []int64
	}{
		{
			name:    "service template",
			service: &types.ScopeServiceTemplate{ServiceTemplateIDs: []int64{1}},
			queried: []int64{103, 101, 102},
			matched: []int64{101, 102},
		},
		{
			name:    "service template and modules",
			service: &types.ScopeServiceTemplate{ServiceTemplateIDs: []int64{1}, ModuleIDs: []int64{102, 103, 104}},
			queried: []int64{103, 102},
			matched: []int64{102},
		},
		{
			name:    "modules only",
			service: &types.ScopeServiceTemplate{ModuleIDs: []int64{103, 103, 104}},
			matched: []int64{103},
		},
		{
			name:    "service template no longer matches",
			service: &types.ScopeServiceTemplate{ServiceTemplateIDs: []int64{3}},
			queried: []int64{103, 101, 102},
		},
		{
			name:    "empty service hosts",
			service: &types.ScopeServiceTemplate{ServiceTemplateIDs: []int64{1}},
			empty:   true,
		},
		{
			name:    "set template",
			set:     &types.ScopeSetTemplate{SetTemplateIDs: []int64{11}},
			queried: []int64{103, 101, 102},
			matched: []int64{101, 102},
		},
		{
			name:    "set template and sets",
			set:     &types.ScopeSetTemplate{SetTemplateIDs: []int64{11}, SetIDs: []int64{201, 203}},
			queried: []int64{103, 101, 102},
			matched: []int64{101},
		},
		{
			name:    "sets only",
			set:     &types.ScopeSetTemplate{SetIDs: []int64{202}},
			queried: []int64{103, 101, 102},
			matched: []int64{102},
		},
		{
			name: "no set filters",
			set:  &types.ScopeSetTemplate{},
		},
		{
			name:    "set template no longer matches",
			set:     &types.ScopeSetTemplate{SetTemplateIDs: []int64{13}},
			queried: []int64{103, 101, 102},
		},
		{
			name:  "empty set hosts",
			set:   &types.ScopeSetTemplate{SetTemplateIDs: []int64{11}},
			empty: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hostModules := modules
			if tc.empty {
				hostModules = nil
			}
			h, client := newTemplateHostHandler(t, hostModules)
			ctx := contextx.New(t.Context(), contextx.WithTenantID("default"))
			var targets []*types.Target
			var err error
			if tc.service != nil {
				tc.service.BizID, tc.service.Granularity = 2, types.TargetGranularityHost
				targets, err = h.GetTargetByScopeServiceTemplate(ctx, tc.service)
			} else {
				tc.set.BizID, tc.set.Granularity = 2, types.TargetGranularityHost
				targets, err = h.GetTargetByScopeSetTemplate(ctx, tc.set)
			}
			require.NoError(t, err)
			if tc.service != nil {
				require.Equal(t, tc.service.ServiceTemplateIDs, client.serviceReq.BKServiceTemplateIDs)
				require.Equal(t, tc.service.ModuleIDs, client.serviceReq.BKModuleIDs)
			} else {
				require.Equal(t, tc.set.SetTemplateIDs, client.setReq.BKSetTemplateIDs)
				require.Equal(t, tc.set.SetIDs, client.setReq.BKSetIDs)
			}
			if len(tc.queried) > 0 {
				require.Equal(t, [][]int64{tc.queried}, client.batches)
			} else {
				require.Empty(t, client.batches)
			}
			if len(tc.matched) == 0 {
				require.Equal(t, []*types.Target{}, targets)
				return
			}
			require.Len(t, targets, 1)
			require.Len(t, targets[0].Host.Static.Topo, len(modules))
			require.Equal(t, int64(103), targets[0].Host.Static.Topo[0].ModuleID)
			require.Len(t, targets[0].MatchedTopoRelations, len(tc.matched))
			for i, id := range tc.matched {
				require.Equal(t, types.TargetMatchedTopoRelation{TopoObjID: TopoNodeObjIDModule, TopoInstID: id}, targets[0].MatchedTopoRelations[i])
			}
		})
	}
}

func TestFilterTemplateHostTargetsByModuleIDs(t *testing.T) {
	targets := []*types.Target{
		{Host: types.Host{HostID: 1, Static: &types.HostStatic{Topo: []*types.HostTopo{{ModuleID: 102}, {ModuleID: 101}, {ModuleID: 102}}}}},
		{Host: types.Host{HostID: 2, Static: &types.HostStatic{Topo: []*types.HostTopo{{ModuleID: 102}, {ModuleID: 103}}}}},
		{Host: types.Host{HostID: 3, Static: &types.HostStatic{Topo: []*types.HostTopo{{ModuleID: 104}}}}},
	}

	got := filterTemplateHostTargetsByModuleIDs(targets, []int64{102, 105, 101, 102})

	require.Len(t, got, 2)
	require.Equal(t, int64(1), got[0].Host.HostID)
	require.Equal(t, []types.TargetMatchedTopoRelation{
		{TopoObjID: TopoNodeObjIDModule, TopoInstID: 101},
		{TopoObjID: TopoNodeObjIDModule, TopoInstID: 102},
	}, got[0].MatchedTopoRelations)
	require.Equal(t, int64(2), got[1].Host.HostID)
	assertTargetMatchedTopoRelation(t, got[1].MatchedTopoRelations, TopoNodeObjIDModule, 102)
}

func TestTemplateHostModuleBatches(t *testing.T) {
	modules := make([]*ModuleInfo, 501)
	for i := range modules {
		modules[i] = &ModuleInfo{BKModuleID: int64(i + 1), ServiceTemplateID: 1}
	}
	h, client := newTemplateHostHandler(t, modules)
	targets, err := h.GetTargetByScopeServiceTemplate(contextx.New(t.Context(), contextx.WithTenantID("default")), &types.ScopeServiceTemplate{
		BizID: 2, Granularity: types.TargetGranularityHost, ServiceTemplateIDs: []int64{1},
	})
	require.NoError(t, err)
	require.Len(t, client.batches, 2)
	require.Len(t, client.batches[0], CCModuleIDBatchSize)
	require.Equal(t, []int64{1}, client.batches[1])
	require.Len(t, targets, 1)
	require.Len(t, targets[0].MatchedTopoRelations, len(modules))
	for i, module := range modules {
		require.Equal(t, module.BKModuleID, targets[0].MatchedTopoRelations[i].TopoInstID)
	}
}

type templateHostClient struct {
	serviceReq FindHostByServiceTemplateReq
	setReq     FindHostBySetTemplateReq
	modules    []*ModuleInfo
	batches    [][]int64
}

func (c *templateHostClient) Do(r *http.Request) (*http.Response, error) {
	modules := c.modules
	var data any
	switch r.URL.Path {
	case "/api/v3/findmany/hosts/by_service_templates/biz/2":
		if err := json.NewDecoder(r.Body).Decode(&c.serviceReq); err != nil {
			return nil, fmt.Errorf("decode service template request: %w", err)
		}
		hosts := c.hosts()
		data = FindHostByServiceTemplateResp{Info: hosts, Count: len(hosts)}
	case "/api/v3/findmany/hosts/by_set_templates/biz/2":
		if err := json.NewDecoder(r.Body).Decode(&c.setReq); err != nil {
			return nil, fmt.Errorf("decode set template request: %w", err)
		}
		hosts := c.hosts()
		data = FindHostBySetTemplateResp{Info: hosts, Count: len(hosts)}
	case "/api/v3/hosts/modules/read":
		if len(modules) == 0 {
			return nil, fmt.Errorf("unexpected host relation query")
		}
		relations := make([]*HostTopoRelation, 0, len(modules))
		for _, m := range modules {
			relations = append(relations, &HostTopoRelation{BKHostID: 10, BKBizID: 2, BKSetID: m.BKSetID, BKModuleID: m.BKModuleID})
		}
		slices.Reverse(relations)
		data = relations
	case "/api/v3/findmany/module/bk_biz_id/2":
		var req FindModuleBatchReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, fmt.Errorf("decode module request: %w", err)
		}
		if !slices.Equal(req.Fields, []string{"bk_module_id", "bk_set_id", "service_template_id", "set_template_id"}) {
			return nil, fmt.Errorf("unexpected module fields %v", req.Fields)
		}
		c.batches = append(c.batches, req.BKIDs)
		result := FindModuleBatchResp{nil}
		ids := buildInt64Set(req.BKIDs)
		for _, m := range modules {
			if _, ok := ids[m.BKModuleID]; ok {
				result = append(result, m)
			}
		}
		data = result
	default:
		return nil, fmt.Errorf("unexpected request %s", r.URL.Path)
	}
	body, err := json.Marshal(BaseBroker[any]{RespCommon: RespCommon{Result: true}, Data: data})
	if err != nil {
		return nil, fmt.Errorf("encode cmdb response: %w", err)
	}

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body)), Header: http.Header{"Content-Type": {"application/json"}}}, nil
}

func (c *templateHostClient) hosts() []*HostInfo {
	if len(c.modules) == 0 {
		return []*HostInfo{}
	}
	return []*HostInfo{{BKHostID: 10}}
}

func newTemplateHostHandler(t *testing.T, modules []*ModuleInfo) (*Handler, *templateHostClient) {
	t.Helper()
	transport := &templateHostClient{modules: modules}
	return newTestCMDBHandler(t, transport), transport
}

func newTestCMDBHandler(t *testing.T, transport restclient.HTTPClient) *Handler {
	t.Helper()
	traceSvc, err := tracing.G().NewService(tracing.ServiceConfig{ServiceName: "cmdb-test"})
	require.NoError(t, err)
	endpoints := []string{"http://cmdb.test"}
	client, err := newClient(&restclient.Capability{
		Name: "cmdb_test", HTTPClient: transport, Discover: restdiscovery.NewDiscovery("cmdb-test", endpoints), TraceSvc: traceSvc,
	}, &Config{SupplierAccount: "0", VirtualUserConfig: apigwclient.VirtualUserConfig{
		AppConfig: apigwclient.NewAppConfig(endpoints, "test", "test"), AuthMode: apigwclient.AuthModeUn, LoginName: "test",
	}})
	require.NoError(t, err)

	return &Handler{cli: client, osTypeKeeper: newOSTypeKeeper(client), cpuArchKeeper: newCPUArchKeeper(client)}
}
