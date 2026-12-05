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

package topo

import (
	"fmt"

	"github.com/TencentBlueKing/bk-nodemgr/pkg/contextx"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/accesspoint"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/networkarea"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/networkunit"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

func (s *Storage) listCloudSecurityGroupBindings(
	nCtx contextx.IContext, page types.Page, condition *types.CloudSecurityGroupBindingCondition,
) ([]types.CloudSecurityGroupBinding, int64, error) {

	units, err := s.listCloudSecurityGroupBindingUnits(nCtx, condition)
	if err != nil {
		return nil, 0, err
	}

	unitByAccessPoint := make(map[int64]*types.NetworkUnit)
	accessPointIDs := make([]int64, 0)
	for _, unit := range units {
		for _, accessPointID := range unit.AccessPoints {
			if _, exists := unitByAccessPoint[accessPointID]; exists {
				continue
			}
			unitByAccessPoint[accessPointID] = unit
			accessPointIDs = append(accessPointIDs, accessPointID)
		}
	}
	if condition != nil && condition.AccessPointID != nil {
		accessPointID := *condition.AccessPointID
		if _, exists := unitByAccessPoint[accessPointID]; !exists {
			return []types.CloudSecurityGroupBinding{}, 0, nil
		}
		accessPointIDs = []int64{accessPointID}
	}
	if len(accessPointIDs) == 0 {
		return []types.CloudSecurityGroupBinding{}, 0, nil
	}

	opts := []accesspoint.OptFn{accesspoint.WithAccessPointID(accessPointIDs...)}
	if condition != nil && condition.NetworkAreaID != nil {
		opts = append(opts, accesspoint.WithNetworkAreaID(*condition.NetworkAreaID))
	}
	accessPoints, total, err := s.daoAccessPoint.List(nCtx, page, opts...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cloud security group binding accesspoints: %w", err)
	}

	areaNames, err := s.listCloudSecurityGroupBindingAreaNames(nCtx, accessPoints)
	if err != nil {
		return nil, 0, err
	}
	bindings := make([]types.CloudSecurityGroupBinding, 0, len(accessPoints))
	for _, accessPoint := range accessPoints {
		unit := unitByAccessPoint[accessPoint.ID]
		bindings = append(bindings, types.CloudSecurityGroupBinding{
			NetworkAreaID:   accessPoint.NetworkAreaID,
			NetworkAreaName: areaNames[accessPoint.NetworkAreaID],
			NetworkUnitID:   unit.ID,
			NetworkUnitName: unit.Name,
			AccessPoint:     accessPoint,
		})
	}

	return bindings, total, nil
}

func (s *Storage) listCloudSecurityGroupBindingUnits(
	nCtx contextx.IContext, condition *types.CloudSecurityGroupBindingCondition,
) ([]*types.NetworkUnit, error) {

	opts := make([]networkunit.OptFn, 0)
	if condition != nil {
		if condition.NetworkAreaID != nil {
			opts = append(opts, networkunit.WithNetworkAreaID(*condition.NetworkAreaID))
		}
		if condition.NetworkUnitID != nil {
			opts = append(opts, networkunit.WithNetworkUnitID(*condition.NetworkUnitID))
		}
	}

	units, _, err := s.daoNetworkUnit.List(nCtx, types.UnlimitedPage(), opts...)
	if err != nil {
		return nil, fmt.Errorf("list cloud security group binding networkunits: %w", err)
	}

	return units, nil
}

func (s *Storage) listCloudSecurityGroupBindingAreaNames(
	nCtx contextx.IContext, accessPoints []*types.AccessPoint,
) (map[int64]string, error) {

	areaIDSet := make(map[int64]struct{})
	areaIDs := make([]int64, 0)
	for _, accessPoint := range accessPoints {
		if _, exists := areaIDSet[accessPoint.NetworkAreaID]; exists {
			continue
		}
		areaIDSet[accessPoint.NetworkAreaID] = struct{}{}
		areaIDs = append(areaIDs, accessPoint.NetworkAreaID)
	}
	if len(areaIDs) == 0 {
		return map[int64]string{}, nil
	}

	areas, _, err := s.daoNetworkArea.List(
		nCtx, types.UnlimitedPage(), networkarea.WithNetworkAreaID(areaIDs...),
	)
	if err != nil {
		return nil, fmt.Errorf("list cloud security group binding networkareas: %w", err)
	}
	areaNames := make(map[int64]string, len(areas))
	for _, area := range areas {
		areaNames[area.ID] = area.Name
	}

	return areaNames, nil
}

func clearCloudSecurityGroupBindings(accessPoints []*types.AccessPoint) {
	for _, accessPoint := range accessPoints {
		accessPoint.CloudSecurityGroupPoolBinding = nil
	}
}
