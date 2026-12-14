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

package criteria

import "fmt"

const (
	// SchemeHTTP is the URL scheme for HTTP.
	SchemeHTTP = "http"

	// SchemeHTTPS is the URL scheme for HTTPS.
	SchemeHTTPS = "https"

	// DefaultHTTPPort is the default port for HTTP URLs without an explicit port.
	DefaultHTTPPort = 80

	// DefaultHTTPSPort is the default port for HTTPS URLs without an explicit port.
	DefaultHTTPSPort = 443
)

// NetType define the network type.
type NetType string

const (
	// NetTypeTCP this defines the network type of tcp.
	NetTypeTCP NetType = "tcp"

	// NetTypeTCP4 this defines the network type of tcp4.
	NetTypeTCP4 NetType = "tcp4"

	// NetTypeTCP6 this defines the network type of tcp6.
	NetTypeTCP6 NetType = "tcp6"

	// NetTypeUDP this defines the network type of udp.
	NetTypeUDP NetType = "udp"

	// NetTypeUDP4 this defines the network type of udp4.
	NetTypeUDP4 NetType = "udp4"

	// NetTypeUDP6 this defines the network type of udp6.
	NetTypeUDP6 NetType = "udp6"
)

// Validate validate the network type.
func (netType NetType) Validate() error {
	switch netType {
	case NetTypeTCP, NetTypeTCP4, NetTypeTCP6, NetTypeUDP, NetTypeUDP4, NetTypeUDP6:
		return nil
	default:
		return fmt.Errorf("invalid network type: %s", netType)
	}
}

// NetEndpointType define the network endpoint type.
type NetEndpointType string

const (
	// NetEndpointTypeIP this defines the network endpoint type of ip.
	NetEndpointTypeIP NetEndpointType = "ip"

	// NetEndpointTypeDomain this defines the network endpoint type of domain.
	NetEndpointTypeDomain NetEndpointType = "domain"

	// NetEndpointTypeCIDR this defines the network endpoint type of cidr.
	NetEndpointTypeCIDR NetEndpointType = "cidr"

	// NetEndpointTypeSecureGroup this defines the network endpoint type of secure_group.
	NetEndpointTypeSecureGroup NetEndpointType = "secure_group"
)

// Validate validate the network endpoint type.
func (netEndpointType NetEndpointType) Validate() error {
	switch netEndpointType {
	case NetEndpointTypeIP, NetEndpointTypeDomain, NetEndpointTypeCIDR, NetEndpointTypeSecureGroup:
		return nil
	default:
		return fmt.Errorf("invalid network endpoint type: %s", netEndpointType)
	}
}
