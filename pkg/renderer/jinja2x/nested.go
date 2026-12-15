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
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
)

// Loop keys: a map carrying all three expands into a list.
const (
	loopForKey  = "$for"
	loopItemKey = "$item"
	loopBodyKey = "$body"
)

// renderStringFunc renders one template string; injected so tests run on any platform.
type renderStringFunc func(nCtx contextx.IContext, tmpl string, content map[string]any) (string, error)

// RenderNestedMapWithContext renders the context dict, expanding $for/$item/$body loops and nested strings.
func (h Handler) RenderNestedMapWithContext(nCtx contextx.IContext, nested, context map[string]any) (map[string]any, error) {
	return renderNestedMap(nCtx, h.RenderWithContext, nested, context)
}

// renderNestedMap renders nested values, keeping non-template values as is.
func renderNestedMap(nCtx contextx.IContext, render renderStringFunc, nested, context map[string]any) (map[string]any, error) {
	limits := defaultServer.renderLimits()
	ctx, cancel := contextx.WithTimeout(nCtx, time.Duration(limits.RenderTimeoutSeconds)*time.Second)
	defer cancel()
	budget := nestedBudget{
		iterations:  limits.MaxLoopIterations,
		outputBytes: int64(limits.MaxOutputSizeMB) * bytesPerMiB,
	}
	rendered := make(map[string]any, len(nested))
	for key, value := range nested {
		renderedValue, err := budget.renderNestedValue(ctx, render, value, context, key, limits.MaxNestedDepth-1)
		if err != nil {
			return nil, err
		}

		rendered[key] = renderedValue
	}

	return rendered, nil
}

// nestedBudget is shared by all branches of one nested map expansion.
type nestedBudget struct {
	iterations  int
	outputBytes int64
}

// checkDepth counts containers only, so scalar leaves are valid at the boundary.
func checkDepth(value any, depth int, path string) error {
	if depth > 0 {
		return nil
	}
	switch value.(type) {
	case map[string]any, []any:
		return fmt.Errorf("jinja2 nesting depth exceeded at %s", path)
	}

	return nil
}

// renderNestedValue renders one value; path locates it in error messages.
func (budget *nestedBudget) renderNestedValue(nCtx contextx.IContext, render renderStringFunc, value any,
	context map[string]any, path string, depth int) (any, error) {

	if err := nCtx.Err(); err != nil {
		return nil, err
	}
	if err := checkDepth(value, depth, path); err != nil {
		return nil, err
	}
	switch typedValue := value.(type) {
	case string:
		rendered, err := render(nCtx, typedValue, context)
		if err != nil {
			return nil, fmt.Errorf("failed to render %s: %w", path, err)
		}

		budget.outputBytes -= int64(len(rendered))
		if budget.outputBytes < 0 {
			return nil, fmt.Errorf("jinja2 nested output size exceeded at %s", path)
		}

		return rendered, nil
	case map[string]any:
		if isLoopDefinition(typedValue) {
			return budget.renderLoop(nCtx, render, typedValue, context, path, depth)
		}

		rendered := make(map[string]any, len(typedValue))
		for key, item := range typedValue {
			renderedItem, err := budget.renderNestedValue(nCtx, render, item, context, path+"."+key, depth-1)
			if err != nil {
				return nil, err
			}

			rendered[key] = renderedItem
		}

		return rendered, nil
	case []any:
		rendered := make([]any, len(typedValue))
		for index, item := range typedValue {
			renderedItem, err := budget.renderNestedValue(nCtx, render, item, context, fmt.Sprintf("%s[%d]", path, index), depth-1)
			if err != nil {
				return nil, err
			}

			rendered[index] = renderedItem
		}

		return rendered, nil
	default:
		return value, nil
	}
}

// isLoopDefinition reports whether the map carries all three loop keys.
func isLoopDefinition(value map[string]any) bool {
	_, hasFor := value[loopForKey]
	_, hasItem := value[loopItemKey]
	_, hasBody := value[loopBodyKey]

	return hasFor && hasItem && hasBody
}

// renderLoop expands a loop definition into a list, binding each item into a context copy.
func (budget *nestedBudget) renderLoop(nCtx contextx.IContext, render renderStringFunc, definition, context map[string]any,
	path string, depth int) (any, error) {

	forPath, ok := definition[loopForKey].(string)
	if !ok {
		return nil, fmt.Errorf("failed to render %s: %s must be a string, value(%v)", path, loopForKey, definition[loopForKey])
	}

	itemName, ok := definition[loopItemKey].(string)
	if !ok {
		return nil, fmt.Errorf("failed to render %s: %s must be a string, value(%v)", path, loopItemKey, definition[loopItemKey])
	}

	arrayValue, err := findElement(context, forPath)
	if err != nil {
		return nil, fmt.Errorf("failed to render %s: %w", path, err)
	}

	items := reflect.ValueOf(arrayValue)
	if items.Kind() != reflect.Slice && items.Kind() != reflect.Array {
		return nil, fmt.Errorf("failed to render %s: %s path(%s) is not an array", path, loopForKey, forPath)
	}

	// Reserve all iterations before allocating the output, including for nested loops.
	if items.Len() > budget.iterations {
		return nil, fmt.Errorf("jinja2 loop iteration limit exceeded at %s", path)
	}
	budget.iterations -= items.Len()
	body := definition[loopBodyKey]
	rendered := make([]any, 0, items.Len())
	for index := 0; index < items.Len(); index++ {
		itemContext := contextWithItem(context, itemName, items.Index(index).Interface())
		itemPath := fmt.Sprintf("%s[%d]", path, index)
		renderedItem, err := budget.renderNestedValue(nCtx, render, body, itemContext, itemPath, depth-1)
		if err != nil {
			return nil, err
		}

		rendered = append(rendered, renderedItem)
	}

	return rendered, nil
}

// findElement resolves a dot-separated path against the context.
func findElement(context map[string]any, path string) (any, error) {
	var current any = context
	for _, key := range strings.Split(path, ".") {
		nested, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("loop path(%s) key(%s) is not a map", path, key)
		}

		value, exists := nested[key]
		if !exists {
			return nil, fmt.Errorf("loop path(%s) key(%s) not found", path, key)
		}

		current = value
	}

	return current, nil
}

// contextWithItem copies the context and binds the loop item.
func contextWithItem(context map[string]any, itemName string, item any) map[string]any {
	merged := make(map[string]any, len(context)+1)
	for key, value := range context {
		merged[key] = value
	}

	merged[itemName] = item

	return merged
}
