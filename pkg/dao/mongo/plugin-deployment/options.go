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

package plugindeployment

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
)

// OptFn option of find.
type OptFn = base.OptFn

// WithToken set token.
func WithToken(token ...string) OptFn {
	return base.WithValues(FieldKeyToken, token...)
}

// WithHostID set host id.
func WithHostID(hostIDs ...int64) OptFn {
	return base.WithValues(FieldKeyHostID, hostIDs...)
}

// WithPluginName set plugin name.
func WithPluginName(names ...string) OptFn {
	return base.WithValues(FieldKeyPluginName, names...)
}

// WithPluginVersion set plugin version.
func WithPluginVersion(versions ...string) OptFn {
	return base.WithValues(FieldKeyPluginVersion, versions...)
}

// WithSnapshotInnerIP filters by snapshot inner IP.
func WithSnapshotInnerIP(ips ...string) OptFn {
	return base.WithValues(FieldKeySnapshotInnerIPList, ips...)
}

// WithSnapshotInnerIPV6 filters by snapshot inner IPv6.
func WithSnapshotInnerIPV6(ips ...string) OptFn {
	return base.WithValues(FieldKeySnapshotInnerIPV6List, ips...)
}

// WithSnapshotBizID filters by snapshot business ID.
func WithSnapshotBizID(ids ...int64) OptFn {
	return base.WithValues(FieldKeySnapshotBizID, ids...)
}

// WithSnapshotNetworkAreaID filters by snapshot network area ID.
func WithSnapshotNetworkAreaID(ids ...int64) OptFn {
	return base.WithValues(FieldKeySnapshotNetworkAreaID, ids...)
}

// WithSnapshotNetworkUnitID filters by snapshot network unit ID.
func WithSnapshotNetworkUnitID(ids ...int64) OptFn {
	return base.WithValues(FieldKeySnapshotNetworkUnitID, ids...)
}
