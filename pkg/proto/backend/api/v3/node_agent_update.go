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

// Validate checks the editable properties and rejects duplicate hosts.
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

// AutoConvert leaves the supplied properties unchanged.
func (x *NodeAgentUpdateReq) AutoConvert() {}

// Validate checks that every editable property has a valid value.
func (x *NodeAgentUpdateHost) Validate() error {
	if x.GetBkHostId() <= 0 {
		return errors.New("bk_host_id must be > 0")
	}
	fields := x.ConvertHostFieldsToTypes()
	if fields.OperateUser && !fields.LoginIP {
		return nil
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

// ConvertHostToTypes groups validated updates by the fields supplied for each host.
func (x *NodeAgentUpdateReq) ConvertHostToTypes() ([]int64, map[types.HostDynamicFields][]*types.Host) {
	hostIDs := make([]int64, 0, len(x.GetHost()))
	groups := make(map[types.HostDynamicFields][]*types.Host)
	for _, host := range x.GetHost() {
		hostIDs = append(hostIDs, host.GetBkHostId())
		fields := host.ConvertHostFieldsToTypes()
		groups[fields] = append(groups[fields], &types.Host{
			HostID: host.GetBkHostId(),
			Dynamic: &types.HostDynamic{
				LoginIP:     host.GetLoginIp(),
				LoginPort:   host.GetLoginPort(),
				LoginUser:   host.GetLoginUser(),
				OperateUser: host.GetOperateUser(),
			},
		})
	}

	return hostIDs, groups
}

// ConvertParamFromTypes converts a metadata-only Agent update to the backend request.
func (x *NodeAgentUpdateReq) ConvertParamFromTypes(param *types.NodeAgentUpdateParam) {
	x.Host = make([]*NodeAgentUpdateHost, len(param.Hosts))
	for idx, host := range param.Hosts {
		x.Host[idx] = &NodeAgentUpdateHost{
			BkHostId:    host.HostID,
			LoginIp:     host.LoginIP,
			LoginPort:   host.LoginPort,
			LoginUser:   host.LoginUser,
			OperateUser: host.OperateUser,
		}
	}
}

// ConvertHostFieldsToTypes keeps the SSH group independent from the optional GSE account.
func (x *NodeAgentUpdateHost) ConvertHostFieldsToTypes() types.HostDynamicFields {
	login := x.GetLoginIp() != "" || x.GetLoginPort() != 0 || x.GetLoginUser() != ""
	return types.HostDynamicFields{
		LoginIP:     login,
		LoginPort:   login,
		LoginUser:   login,
		OperateUser: x.OperateUser != nil,
	}
}
