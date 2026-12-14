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

package v3

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Validate checks the editable login properties and rejects duplicate hosts.
func (x *NodeAgentUpdateReq) Validate() error {
	if len(x.GetHost()) == 0 {
		return errors.New("host can not be empty")
	}

	seen := make(map[int64]struct{}, len(x.GetHost()))
	for _, host := range x.GetHost() {
		if host == nil {
			return errors.New("host can not be nil")
		}
		if err := host.Validate(); err != nil {
			return fmt.Errorf("invalid agent host(%d): %w", host.GetBkHostId(), err)
		}
		if _, exists := seen[host.GetBkHostId()]; exists {
			return fmt.Errorf("duplicate agent host: %d", host.GetBkHostId())
		}
		seen[host.GetBkHostId()] = struct{}{}
	}

	return nil
}

// AutoConvert leaves the supplied login properties unchanged.
func (x *NodeAgentUpdateReq) AutoConvert() {}

// Validate checks that every editable property has a valid value.
func (x *NodeAgentUpdateHost) Validate() error {
	if x.GetBkHostId() <= 0 {
		return errors.New("bk_host_id must be > 0")
	}
	if err := validateIPList([]string{x.GetLoginIp()}, "login_ip"); err != nil {
		return err
	}
	if x.GetLoginPort() <= 0 || x.GetLoginPort() > 65535 {
		return errors.New("login_port must be between 1 and 65535")
	}
	if strings.TrimSpace(x.GetLoginUser()) == "" {
		return errors.New("login_user can not be empty")
	}

	return nil
}

// ConvertHostToTypes converts only the editable Agent login properties.
func (x *NodeAgentUpdateReq) ConvertHostToTypes() []*types.Host {
	hosts := make([]*types.Host, 0, len(x.GetHost()))
	for _, host := range x.GetHost() {
		hosts = append(hosts, &types.Host{
			HostID: host.GetBkHostId(),
			Dynamic: &types.HostDynamic{
				LoginIP:   host.GetLoginIp(),
				LoginPort: host.GetLoginPort(),
				LoginUser: host.GetLoginUser(),
			},
		})
	}

	return hosts
}

// ConvertParamFromTypes converts a metadata-only Agent update to the backend request.
func (x *NodeAgentUpdateReq) ConvertParamFromTypes(param *types.NodeAgentUpdateParam) {
	x.Host = make([]*NodeAgentUpdateHost, len(param.Hosts))
	for idx, host := range param.Hosts {
		x.Host[idx] = &NodeAgentUpdateHost{
			BkHostId:  host.HostID,
			LoginIp:   host.LoginIP,
			LoginPort: host.LoginPort,
			LoginUser: host.LoginUser,
		}
	}
}

// ConvertHostFieldsToTypes returns the fixed whitelist for Agent property updates.
func (x *NodeAgentUpdateReq) ConvertHostFieldsToTypes() types.HostDynamicFields {
	return types.HostDynamicFields{LoginIP: true, LoginPort: true, LoginUser: true}
}
