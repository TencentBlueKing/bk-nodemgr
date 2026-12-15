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

package installer

import "strings"

// unixShellSingleQuote quotes a literal argument for POSIX shells, including Cygwin sh.
func unixShellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

// quoteInstallerValue preserves legacy rendering when no platform quote is selected.
func quoteInstallerValue(value string, quote func(string) string) string {
	if quote != nil {
		return quote(value)
	}

	return value
}

// quoteInstallerEqualsValue retains the legacy double-quoted flag value on Windows.
func quoteInstallerEqualsValue(value string, quote func(string) string) string {
	if quote != nil {
		return quote(value)
	}

	return `"` + value + `"`
}

// powerShellSingleQuote quotes a literal argument for PowerShell.
func powerShellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
