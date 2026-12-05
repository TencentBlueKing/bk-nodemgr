/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package cloudsg

import (
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strings"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// EndpointPorts returns unique ports from one channel's endpoints.
func EndpointPorts(endpoints []string) ([]string, error) {
	seen := make(map[string]struct{}, len(endpoints))
	ports := make([]string, 0, len(endpoints))

	for _, endpoint := range endpoints {
		_, port, err := net.SplitHostPort(endpoint)
		if err != nil {
			return nil, fmt.Errorf("invalid endpoint %q: %w", endpoint, err)
		}

		if _, ok := seen[port]; ok {
			continue
		}

		seen[port] = struct{}{}
		ports = append(ports, port)
	}

	return ports, nil
}

// ProxyExportCIDRs converts the configured IPv4 and IPv6 export addresses to host CIDRs.
func ProxyExportCIDRs(exportIP, exportIPV6 string) ([]string, error) {
	items := []struct {
		family string
		value  string
	}{
		{family: "ipv4", value: exportIP},
		{family: "ipv6", value: exportIPV6},
	}
	cidrs := make([]string, 0, len(items))
	for _, item := range items {
		if item.value == "" {
			continue
		}

		addr, err := netip.ParseAddr(item.value)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy export %s address %q: %w", item.family, item.value, err)
		}
		if addr.Zone() != "" {
			return nil, fmt.Errorf("invalid proxy export %s address %q: zoned addresses are not supported",
				item.family, item.value)
		}
		if item.family == "ipv4" && !addr.Is4() {
			return nil, fmt.Errorf("invalid proxy export ipv4 address %q: address family mismatch", item.value)
		}
		if item.family == "ipv6" && !addr.Is6() {
			return nil, fmt.Errorf("invalid proxy export ipv6 address %q: address family mismatch", item.value)
		}

		cidrs = append(cidrs, netip.PrefixFrom(addr, addr.BitLen()).String())
	}

	return cidrs, nil
}

// UpstreamChannel is one bound channel of an upstream access point.
type UpstreamChannel struct {
	Name          types.GSEChannel
	AccessPointID int64
	NetworkAreaID int64
	NetworkUnitID int64
	PoolID        string
	Ports         []string
}

// ResolveUpstreamChannels resolves bound channels without discarding their links or endpoint groups.
func ResolveUpstreamChannels(
	networkUnit *types.NetworkUnit, accessPoints []*types.AccessPoint,
) ([]UpstreamChannel, error) {

	if networkUnit == nil || networkUnit.IsDirect {
		return nil, nil
	}

	accessPointByID := make(map[int64]*types.AccessPoint, len(accessPoints))
	for _, accessPoint := range accessPoints {
		accessPointByID[accessPoint.ID] = accessPoint
	}

	channels := make([]UpstreamChannel, 0, 3) //nolint:mnd
	for _, item := range []struct {
		name types.GSEChannel
		link *types.Link
	}{
		{name: types.GSEChannelCluster, link: networkUnit.Links.Cluster},
		{name: types.GSEChannelFile, link: networkUnit.Links.File},
		{name: types.GSEChannelData, link: networkUnit.Links.Data},
	} {
		if item.link == nil {
			continue
		}

		accessPoint, ok := accessPointByID[item.link.AccessPointID]
		if !ok {
			return nil, fmt.Errorf("networkunit(%d) channel(%s) references missing accesspoint(%d)",
				networkUnit.ID, item.name, item.link.AccessPointID)
		}

		binding := accessPoint.CloudSecurityGroupPoolBinding
		if binding == nil {
			continue
		}

		var poolID string
		var endpoints []string
		switch item.name {
		case types.GSEChannelCluster:
			poolID = binding.Cluster
			endpoints = accessPoint.Endpoints.Cluster
		case types.GSEChannelFile:
			poolID = binding.File
			endpoints = accessPoint.Endpoints.File
		case types.GSEChannelData:
			poolID = binding.Data
			endpoints = accessPoint.Endpoints.Data
		}
		if poolID == "" {
			continue
		}

		ports, err := EndpointPorts(endpoints)
		if err != nil {
			return nil, fmt.Errorf("accesspoint(%d) %q channel(%s): %w", accessPoint.ID, accessPoint.Name, item.name, err)
		}
		if len(ports) == 0 {
			return nil, fmt.Errorf("accesspoint(%d) %q channel(%s) has no endpoint ports",
				accessPoint.ID, accessPoint.Name, item.name)
		}

		channels = append(channels, UpstreamChannel{
			Name:          item.name,
			AccessPointID: accessPoint.ID,
			NetworkAreaID: item.link.NetworkAreaID,
			NetworkUnitID: networkUnit.ID,
			PoolID:        poolID,
			Ports:         ports,
		})
	}

	return channels, nil
}

// PoolRuleAggregator combines ports by pool and export CIDR before authorization or inspection.
type PoolRuleAggregator struct {
	ports   map[string]map[string]map[string]struct{}
	remarks map[string]map[string]map[string]struct{}
}

// NewPoolRuleAggregator creates an empty rule aggregator.
func NewPoolRuleAggregator() *PoolRuleAggregator {
	return &PoolRuleAggregator{
		ports:   make(map[string]map[string]map[string]struct{}),
		remarks: make(map[string]map[string]map[string]struct{}),
	}
}

// Add adds channel ports and optional remark parts to one pool and CIDR.
func (aggregator *PoolRuleAggregator) Add(poolID, cidr, remark string, ports []string) {
	if aggregator.ports[poolID] == nil {
		aggregator.ports[poolID] = make(map[string]map[string]struct{})
		aggregator.remarks[poolID] = make(map[string]map[string]struct{})
	}
	if aggregator.ports[poolID][cidr] == nil {
		aggregator.ports[poolID][cidr] = make(map[string]struct{})
		aggregator.remarks[poolID][cidr] = make(map[string]struct{})
	}

	for _, port := range ports {
		aggregator.ports[poolID][cidr][port] = struct{}{}
	}
	for _, part := range strings.Split(remark, cloudsg.CloudSecurityGroupRemarkSeparator) {
		if part != "" {
			aggregator.remarks[poolID][cidr][part] = struct{}{}
		}
	}
}

// PoolIDs returns pool IDs in deterministic order.
func (aggregator *PoolRuleAggregator) PoolIDs() []string {
	poolIDs := make([]string, 0, len(aggregator.ports))
	for poolID := range aggregator.ports {
		poolIDs = append(poolIDs, poolID)
	}
	sort.Strings(poolIDs)

	return poolIDs
}

// Rules returns deduplicated rules of one pool in deterministic order.
func (aggregator *PoolRuleAggregator) Rules(poolID string) []cloudsg.CloudSecurityGroupRule {
	cidrs := make([]string, 0, len(aggregator.ports[poolID]))
	for cidr := range aggregator.ports[poolID] {
		cidrs = append(cidrs, cidr)
	}
	sort.Strings(cidrs)

	rules := make([]cloudsg.CloudSecurityGroupRule, 0, len(cidrs))
	for _, cidr := range cidrs {
		ports := make([]string, 0, len(aggregator.ports[poolID][cidr]))
		for port := range aggregator.ports[poolID][cidr] {
			ports = append(ports, port)
		}
		remarkParts := make([]string, 0, len(aggregator.remarks[poolID][cidr]))
		for part := range aggregator.remarks[poolID][cidr] {
			remarkParts = append(remarkParts, part)
		}
		sort.Strings(remarkParts)

		rules = append(rules, cloudsg.CloudSecurityGroupRule{
			CIDR:     cidr,
			Port:     CombinePorts(ports),
			Protocol: "TCP",
			Remark:   strings.Join(remarkParts, cloudsg.CloudSecurityGroupRemarkSeparator),
		})
	}

	return rules
}

// CombinePorts merges ports into one discrete port expression supported by the cloud
// security group api, for example "28625,28668,28925". One combined rule per export ip
// costs one third of the rule quota of per-port rules. Ports are deduplicated and sorted
// so the expression is stable for idempotent comparison.
func CombinePorts(ports []string) string {
	seen := make(map[string]struct{}, len(ports))
	unique := make([]string, 0, len(ports))
	for _, port := range ports {
		if _, ok := seen[port]; ok {
			continue
		}

		seen[port] = struct{}{}
		unique = append(unique, port)
	}

	sort.Strings(unique)

	return strings.Join(unique, cloudsg.CloudSecurityGroupPortSeparator)
}

// DiffRules splits desired and actual rules into missing and stale rules.
func DiffRules(desired, actual []cloudsg.CloudSecurityGroupRule) (
	[]cloudsg.CloudSecurityGroupRule, []cloudsg.CloudSecurityGroupRule,
) {

	missing := make([]cloudsg.CloudSecurityGroupRule, 0)
	for _, rule := range desired {
		// a desired rule already covered by any live entry is not missing, matching the
		// coverage-aware skip of the authorize path.
		if cloudsg.CloudSecurityGroupRuleCoveredBy(actual, rule) {
			continue
		}

		missing = append(missing, rule)
	}

	desiredSet := make(map[string]cloudsg.CloudSecurityGroupRule, len(desired))
	for _, rule := range desired {
		desiredSet[ruleKey(rule)] = rule
	}

	stale := make([]cloudsg.CloudSecurityGroupRule, 0)
	for _, rule := range actual {
		if _, ok := desiredSet[ruleKey(rule)]; !ok {
			stale = append(stale, rule)
		}
	}

	return missing, stale
}

func ruleKey(rule cloudsg.CloudSecurityGroupRule) string {
	return rule.CIDR + "|" + rule.Port + "|" + strings.ToUpper(rule.Protocol) + "|" + string(rule.EffectiveAction())
}
