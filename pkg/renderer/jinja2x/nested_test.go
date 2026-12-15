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

package jinja2x

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/renderer/gotemplate"
)

// portableRender renders strings with go-template syntax so the nested rendering model can be
// exercised on every platform without the linux-only jinja2 binary. The expansion logic under test is
// engine-agnostic; only the body template syntax differs.
func portableRender(_ contextx.IContext, tmpl string, content map[string]any) (string, error) {
	return gotemplate.New().Render(tmpl, content)
}

func TestNestedRenderLimits(t *testing.T) {
	ctx := contextx.Background()
	budget := nestedBudget{iterations: 3, outputBytes: 10}
	loop := map[string]any{"$for": "items", "$item": "i", "$body": "ok"}
	input := map[string]any{"items": []int{1, 2}}
	_, err := budget.renderNestedValue(ctx, portableRender, []any{loop, loop}, input, "items", 2)
	require.ErrorContains(t, err, "loop iteration limit")

	_, err = budget.renderNestedValue(ctx, portableRender, []any{loop}, input, "items", 1)
	require.ErrorContains(t, err, "nesting depth")

	budget = nestedBudget{outputBytes: 5}
	_, err = budget.renderNestedValue(ctx, portableRender, []any{"abc", "def"}, input, "items", 1)
	require.ErrorContains(t, err, "output size")
}

// TestRenderNestedMapContextLoop checks the $for/$item/$body expansion owned by the jinja2 model.
func TestRenderNestedMapContextLoop(t *testing.T) {
	t.Run("expands list binding item and base context", func(t *testing.T) {
		nested := map[string]any{
			"labels": map[string]any{
				"$for":  "servers",
				"$item": "server",
				"$body": map[string]any{
					"name":   "{{ .server.name }}",
					"port":   "{{ .server.port }}",
					"region": "{{ .region }}",
				},
			},
		}
		context := map[string]any{
			"region": "cn",
			"servers": []any{
				map[string]any{"name": "web", "port": 80},
				map[string]any{"name": "api", "port": 8080},
			},
		}

		rendered, err := renderNestedMap(contextx.Background(), portableRender, nested, context)
		require.NoError(t, err)
		require.Equal(t, []any{
			map[string]any{"name": "web", "port": "80", "region": "cn"},
			map[string]any{"name": "api", "port": "8080", "region": "cn"},
		}, rendered["labels"])

		// the input map must stay untouched, callers persist it as user input.
		require.Equal(t, map[string]any{
			"$for":  "servers",
			"$item": "server",
			"$body": map[string]any{
				"name":   "{{ .server.name }}",
				"port":   "{{ .server.port }}",
				"region": "{{ .region }}",
			},
		}, nested["labels"])
	})

	t.Run("nested loops", func(t *testing.T) {
		nested := map[string]any{
			"environments": map[string]any{
				"$for":  "environments",
				"$item": "env",
				"$body": map[string]any{
					"name": "{{ .env.name }}",
					"servers": map[string]any{
						"$for":  "env.servers",
						"$item": "server",
						"$body": map[string]any{
							"host": "{{ .server.host }}",
							"port": "{{ .server.port }}",
						},
					},
				},
			},
		}
		context := map[string]any{
			"environments": []any{
				map[string]any{"name": "dev", "servers": []any{
					map[string]any{"host": "dev1.example.com", "port": 8000},
					map[string]any{"host": "dev2.example.com", "port": 8001},
				}},
				map[string]any{"name": "prod", "servers": []any{
					map[string]any{"host": "prod1.example.com", "port": 80},
				}},
			},
		}

		rendered, err := renderNestedMap(contextx.Background(), portableRender, nested, context)
		require.NoError(t, err)
		require.Equal(t, []any{
			map[string]any{"name": "dev", "servers": []any{
				map[string]any{"host": "dev1.example.com", "port": "8000"},
				map[string]any{"host": "dev2.example.com", "port": "8001"},
			}},
			map[string]any{"name": "prod", "servers": []any{
				map[string]any{"host": "prod1.example.com", "port": "80"},
			}},
		}, rendered["environments"])
	})

	t.Run("empty array yields empty list", func(t *testing.T) {
		nested := map[string]any{
			"items": map[string]any{"$for": "items", "$item": "item", "$body": map[string]any{"value": "{{ .item }}"}},
		}

		rendered, err := renderNestedMap(contextx.Background(), portableRender, nested, map[string]any{"items": []any{}})
		require.NoError(t, err)
		require.Equal(t, []any{}, rendered["items"])
	})

	t.Run("missing array errors", func(t *testing.T) {
		nested := map[string]any{
			"items": map[string]any{"$for": "missing", "$item": "item", "$body": map[string]any{"value": "{{ .item }}"}},
		}

		_, err := renderNestedMap(contextx.Background(), portableRender, nested, map[string]any{})
		require.Error(t, err)
	})

	t.Run("non array target errors", func(t *testing.T) {
		nested := map[string]any{
			"items": map[string]any{"$for": "scalar", "$item": "item", "$body": map[string]any{"value": "{{ .item }}"}},
		}

		_, err := renderNestedMap(contextx.Background(), portableRender, nested, map[string]any{"scalar": "not-a-list"})
		require.Error(t, err)
	})

	t.Run("partial keys stay a plain map", func(t *testing.T) {
		nested := map[string]any{
			"labels": map[string]any{"$for": "servers", "$body": map[string]any{"name": "{{ .server.name }}"}},
		}
		context := map[string]any{"servers": []any{map[string]any{"name": "web"}}}

		rendered, err := renderNestedMap(contextx.Background(), portableRender, nested, context)
		require.NoError(t, err)
		// without $item the map is not a loop definition, keys render in place.
		require.Equal(t, map[string]any{
			"$for":  "servers",
			"$body": map[string]any{"name": "<no value>"},
		}, rendered["labels"])
	})
}

// TestHandlerRenderNestedMapLoopJinja2 checks $for expansion on the canonical vector, end to end through
// the real jinja2 engine.
func TestHandlerRenderNestedMapLoopJinja2(t *testing.T) {
	// the jinja2 executable is only embedded for linux.
	if runtime.GOOS != "linux" {
		t.Skipf("jinja2x is not supported on %s", runtime.GOOS)
	}

	nested := map[string]any{
		"labels": map[string]any{
			"$for":  "cmdb_instance.scope",
			"$item": "scope",
			"$body": map[string]any{
				"bk_target_ip":                  "{{ cmdb_instance.host.bk_host_innerip }}",
				"bk_target_topo_id":             "{{ scope.bk_inst_id }}",
				"bk_target_topo_level":          "{{ scope.bk_obj_id }}",
				"bk_target_service_instance_id": "{{ cmdb_instance.service.id }}",
				"bk_collect_config_id":          76,
			},
		},
	}
	context := map[string]any{
		"cmdb_instance": map[string]any{
			"host":    map[string]any{"bk_host_innerip": "127.0.0.1", "bk_cloud_id": 0},
			"service": map[string]any{"id": 2000026335},
			"scope": []any{
				map[string]any{"bk_obj_id": "module", "bk_inst_id": 2000027189},
				map[string]any{"bk_obj_id": "module", "bk_inst_id": 2000027190},
			},
		},
	}

	rendered, err := New().RenderNestedMapWithContext(contextx.Background(), nested, context)
	require.NoError(t, err)
	require.Equal(t, []any{
		map[string]any{
			"bk_target_ip": "127.0.0.1", "bk_target_topo_id": "2000027189",
			"bk_target_topo_level": "module", "bk_target_service_instance_id": "2000026335",
			"bk_collect_config_id": 76,
		},
		map[string]any{
			"bk_target_ip": "127.0.0.1", "bk_target_topo_id": "2000027190",
			"bk_target_topo_level": "module", "bk_target_service_instance_id": "2000026335",
			"bk_collect_config_id": 76,
		},
	}, rendered["labels"])
}
