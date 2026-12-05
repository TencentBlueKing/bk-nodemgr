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

package periodictask

import (
	"fmt"
	"time"

	cloudsgSvc "github.com/TencentBlueKing/bk-nodemgr/internal/backend/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/cloudsg"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/logger"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/tenant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

const (
	periodicTaskTimeoutCloudSGInspect = 10 * time.Minute
	periodicTaskNameCloudSGInspect    = "cloudsg_inspect"
)

// CloudSGInspect inspects global pools against desired state aggregated from every tenant's topology.
// It is strictly read-only: drifts and quota usage are only logged.
func (pt *PeriodicTask) CloudSGInspect(nCtx contextx.IContext) error {
	if !pt.conf.CloudSG.Enabled() {
		return nil
	}

	pools := pt.conf.CloudSG.ListPools()
	if len(pools) == 0 {
		return nil
	}

	aggregator := cloudsgSvc.NewPoolRuleAggregator()
	tenantIDs, err := tenant.ListEnabledTenantIDs(nCtx)
	if err != nil {
		return fmt.Errorf("failed to list enabled tenants: %w", err)
	}

	for _, tenantID := range tenantIDs {
		tenantCtx := contextx.From(nCtx, contextx.WithTenantID(tenantID))
		if err := pt.collectDesiredRules(tenantCtx, aggregator); err != nil {
			return fmt.Errorf("failed to derive cloud security group desired state for tenant(%s): %w", tenantID, err)
		}
	}

	desiredByPool := make(map[string][]cloudsg.CloudSecurityGroupRule)
	for _, poolID := range aggregator.PoolIDs() {
		desiredByPool[poolID] = pt.conf.CloudSG.NormalizeRules(poolID, aggregator.Rules(poolID))
	}

	pt.inspectPools(nCtx, pools, desiredByPool)

	return nil
}

func (pt *PeriodicTask) collectDesiredRules(
	nCtx contextx.IContext, aggregator *cloudsgSvc.PoolRuleAggregator,
) error {

	accessPoints, _, err := pt.conf.StgTopo.ListAccessPoint(nCtx, types.UnlimitedPage())
	if err != nil {
		return fmt.Errorf("failed to list accesspoints: %w", err)
	}
	networkUnits, _, err := pt.conf.StgTopo.ListNetworkUnit(nCtx, types.UnlimitedPage())
	if err != nil {
		return fmt.Errorf("failed to list networkunits: %w", err)
	}

	hosts, _, err := pt.conf.StgTopo.ListHost(nCtx, types.UnlimitedPage(), &types.HostCondition{
		DynamicExactInclude: &types.HostDynamicExactFields{
			NodeRole:   []types.NodeRole{types.NodeRoleProxy},
			NodeStatus: []types.NodeStatus{types.NodeStatusRunning},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to list proxies: %w", err)
	}

	exportCIDRsByUnit := make(map[int64][]string)
	for _, host := range hosts {
		cidrs, err := cloudsgSvc.ProxyExportCIDRs(host.Dynamic.ExportIP, host.Dynamic.ExportIPV6)
		if err != nil {
			return fmt.Errorf("invalid proxy export address, host-id(%d): %w", host.HostID, err)
		}
		exportCIDRsByUnit[host.Dynamic.NetworkUnitID] = append(exportCIDRsByUnit[host.Dynamic.NetworkUnitID], cidrs...)
	}

	for _, unit := range networkUnits {
		channels, err := cloudsgSvc.ResolveUpstreamChannels(unit, accessPoints)
		if err != nil {
			return err
		}

		for _, channel := range channels {
			if !pt.conf.CloudSG.Has(channel.PoolID) {
				return fmt.Errorf("accesspoint(%d) channel(%s) references unknown cloud security group pool: %s",
					channel.AccessPointID, channel.Name, channel.PoolID)
			}

			for _, cidr := range exportCIDRsByUnit[unit.ID] {
				aggregator.Add(channel.PoolID, cidr, "", channel.Ports)
			}
		}
	}

	return nil
}

func (pt *PeriodicTask) inspectPools(
	nCtx contextx.IContext,
	pools []cloudsg.CloudSecurityGroupPoolSummary,
	desiredByPool map[string][]cloudsg.CloudSecurityGroupRule,
) {

	for _, pool := range pools {
		inspections, err := pt.conf.CloudSG.Inspect(nCtx, pool.PoolID)
		if err != nil {
			logger.G.Sys().WithErr(err).With("pool-id", pool.PoolID).
				Warn("failed to inspect cloud security group pool")

			continue
		}

		desired := desiredByPool[pool.PoolID]
		log := logger.G.Sys().With(
			"pool-id", pool.PoolID,
			"pool-name", pool.PoolName,
			"desired-rule-count", len(desired),
		)

		for _, inspection := range inspections {
			missing, stale := cloudsgSvc.DiffRules(desired, inspection.Rules)
			log.With(
				"security-group-id", inspection.SecurityGroupID,
				"total-ingress", inspection.TotalIngress,
				"rule-count", len(inspection.Rules),
				"missing-rules", fmt.Sprintf("%+v", missing),
				"stale-rules", fmt.Sprintf("%+v", stale),
			).Info("inspected cloud security group pool")
		}
	}
}
