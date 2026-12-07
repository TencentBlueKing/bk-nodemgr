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

package dpmgr

import (
	"fmt"
	"path"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func genPluginNameForSpecifyPluginPkg(pluginPkgName string, deployPolicyID int64, moduleID int64) string {
	return fmt.Sprintf("%s_%d_%d", pluginPkgName, deployPolicyID, moduleID)
}

func genPluginNameForProjectPluginPkgToHosts(pluginPkgName string, deployPolicyID int64, moduleID int64, hostID int64) string {
	return fmt.Sprintf("%s_%d_%d_%d", pluginPkgName, deployPolicyID, moduleID, hostID)
}

func genProcessUniqueID(hostID int64, pluginName string) string {
	return fmt.Sprintf("%d_%s", hostID, pluginName)
}

func genProcessConfigUniqueID(name string, isMainConfig bool) string {
	return fmt.Sprintf("%s_%t", name, isMainConfig)
}

func genDeployPolicySubConfigName(configName string, deployPolicyID int64) string {
	ext := path.Ext(configName)
	baseName := strings.TrimSuffix(configName, ext)

	return fmt.Sprintf("%s_deploy_%d%s", baseName, deployPolicyID, ext)
}

func genDeployPolicySubConfigNameByConfigTemplateName(configTemplateName string, deployPolicyID int64) string {
	ext := path.Ext(configTemplateName)
	baseName := strings.TrimSuffix(configTemplateName, ext)

	return fmt.Sprintf("%s_deploy_%d%s", baseName, deployPolicyID, ext)
}

func genTargetSubConfigName(configName string, target *types.Target) string {
	ext := path.Ext(configName)
	baseName := strings.TrimSuffix(configName, ext)

	if target.ServiceInstance.ID > 0 {
		return fmt.Sprintf("%s_%s_%d%s", baseName, types.TargetGranularityServiceInstance, target.ServiceInstance.ID, ext)
	}

	return fmt.Sprintf("%s_%s_%d%s", baseName, types.TargetGranularityHost, target.Host.HostID, ext)
}

func genDeployPolicyProcessConfigSet(deployPolicyID int64) string {
	return fmt.Sprintf(processConfigSetDeployPolicyFormat, deployPolicyID)
}

// DSU disjoint set Union.
type DSU[T ~int64] struct {
	father map[T]T
}

// NewDsu new a disjoint set union.
func NewDsu[T ~int64]() *DSU[T] {
	return &DSU[T]{
		father: make(map[T]T),
	}
}

// Find x's father.
func (dsu *DSU[T]) Find(x T) T {
	if _, ok := dsu.father[x]; !ok {
		dsu.father[x] = x
	}

	if dsu.father[x] != x {
		dsu.father[x] = dsu.Find(dsu.father[x])
	}

	return dsu.father[x]
}

// Union x and y.
func (dsu *DSU[T]) Union(x, y T) {
	r1, r2 := dsu.Find(x), dsu.Find(y)
	dsu.father[r2] = r1
}

// Judge whether x and y are in the same set.
func (dsu *DSU[T]) Judge(x, y T) bool {
	return dsu.Find(x) == dsu.Find(y)
}
