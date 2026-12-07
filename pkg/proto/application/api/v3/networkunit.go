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

	"github.com/TencentBlueKing/bk-nodemgr/pkg/deployconstant"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/conv"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/runtime/criteria"
	"github.com/TencentBlueKing/bk-nodemgr/pkg/types"
)

// Validate check body.
func (x *TopoNetworkUnitCreateReq) Validate() error {
	if x.GetBkNetworkunitName() == "" {
		return errors.New("bk_networkunit_name is required")
	}

	if x.GetBkNetworkareaId() < 0 {
		return errors.New("bk_networkarea_id is invalid")
	}

	if err := types.Generation(x.GetGeneration()).Validate(); err != nil {
		return fmt.Errorf("invalid generation, generation(%d): %w", x.GetGeneration(), err)
	}

	if err := validateCustomDeployDirs(x.GetCustomDeployConfig()); err != nil {
		return err
	}

	return normalizeCustomDeployFirewalls(x.GetCustomDeployConfig())
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitCreateReq) AutoConvert() {
	for _, accesspoint := range x.GetAccesspoints() {
		accesspoint.autoConvert()
	}
}

// ConvertAccssPointsToTypes convert accesspoint from proto to types.
func (x *TopoNetworkUnitCreateReq) ConvertAccssPointsToTypes(
	tenantID string,
	networkAreaID int64) []*types.AccessPoint {

	return convertAccesspointsToTypes(tenantID, networkAreaID, x.GetAccesspoints())
}

// ConvertAccesspointsFromTypes convert accesspoint from types to proto.
func (x *TopoNetworkUnitCreateReq) ConvertAccesspointsFromTypes(accessPoints []*types.AccessPoint) {
	x.Accesspoints = convertAccesspointsFromTypes(accessPoints)
}

// ConvertLinksToTypes convert links from proto to types.
func (x *TopoNetworkUnitCreateReq) ConvertLinksToTypes() types.Links {
	return convertLinksToTypes(x.GetLinks())
}

// ConvertLinksFromTypes convert links from types to proto.
func (x *TopoNetworkUnitCreateReq) ConvertLinksFromTypes(links types.Links) {
	x.Links = convertLinksFromTypes(links)
}

// ConvertDirectEndpointsToTypes convert endpoints from proto to types.
func (x *TopoNetworkUnitCreateReq) ConvertDirectEndpointsToTypes() *types.Endpoints {
	return convertEndpointToTypes(x.GetDirectEndpoints())
}

// ConvertDirectEndpointsFromTypes convert endpoints from types to proto.
func (x *TopoNetworkUnitCreateReq) ConvertDirectEndpointsFromTypes(endpoints *types.Endpoints) {
	x.DirectEndpoints = convertEndpointFromTypes(endpoints)
}

// ConvertCustomDeployConfigToTypes convert custom deploy config from proto to types.
func (x *TopoNetworkUnitCreateReq) ConvertCustomDeployConfigToTypes() map[criteria.OSType]types.CustomDeployConfig {
	return convertCustomDeployConfigToTypes(x.GetCustomDeployConfig())
}

// ConvertCustomDeployConfigFromTypes convert custom deploy config from types to proto.
func (x *TopoNetworkUnitCreateReq) ConvertCustomDeployConfigFromTypes(deployConfig map[criteria.OSType]types.CustomDeployConfig) {
	x.CustomDeployConfig = convertCustomDeployConfigFromTypes(deployConfig)
}

// ConvertNetworkUnitFromTypes convert networkunit from types to proto.
func (x *TopoNetworkUnitCreateResp) ConvertNetworkUnitFromTypes(networkUnitID int64) {
	data := &TopoNetworkUnitCreateResp_Data{BkNetworkunitId: new(int64)}
	*data.BkNetworkunitId = networkUnitID

	x.Data = data
}

// Validate validates a batch request for creating default network units.
func (x *TopoNetworkUnitCreateDefaultMultiReq) Validate() error {
	if len(x.GetBkNetworkareaId()) == 0 {
		return errors.New("bk_networkarea_id is required")
	}

	if len(x.GetBkNetworkareaId()) > 100 {
		return errors.New("bk_networkarea_id supports at most 100 items")
	}

	seen := make(map[int64]struct{}, len(x.GetBkNetworkareaId()))
	for _, networkAreaID := range x.GetBkNetworkareaId() {
		if networkAreaID <= 0 {
			return fmt.Errorf("bk_networkarea_id(%d) is invalid", networkAreaID)
		}
		if _, ok := seen[networkAreaID]; ok {
			return fmt.Errorf("bk_networkarea_id(%d) is duplicated", networkAreaID)
		}
		seen[networkAreaID] = struct{}{}
	}

	if x.GetBkNetworkunitName() == "" {
		return errors.New("bk_networkunit_name is required")
	}

	if x.GetUpstream() == nil {
		return errors.New("upstream is required")
	}
	if x.GetUpstream().GetBkNetworkareaId() < 0 ||
		x.GetUpstream().GetBkNetworkunitId() < 0 ||
		x.GetUpstream().GetAccesspointId() < 0 {
		return errors.New("upstream is invalid")
	}

	return nil
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitCreateDefaultMultiReq) AutoConvert() {
}

// ConvertToTypes converts a batch request to the domain parameter.
func (x *TopoNetworkUnitCreateDefaultMultiReq) ConvertToTypes() types.NetworkUnitCreateDefaultMultiParam {
	param := types.NetworkUnitCreateDefaultMultiParam{
		NetworkAreaIDs: x.GetBkNetworkareaId(),
		Name:           x.GetBkNetworkunitName(),
	}
	if upstream := convertLinkToTypes(x.GetUpstream()); upstream != nil {
		param.Upstream = *upstream
	}

	return param
}

// ConvertFromTypes converts the domain parameter to a batch request.
func (x *TopoNetworkUnitCreateDefaultMultiReq) ConvertFromTypes(
	param types.NetworkUnitCreateDefaultMultiParam,
) {
	x.BkNetworkareaId = param.NetworkAreaIDs
	x.BkNetworkunitName = param.Name
	x.Upstream = convertLinkFromTypes(&param.Upstream)
}

// ConvertFromTypes converts a batch result to the response payload.
func (x *TopoNetworkUnitCreateDefaultMultiResp) ConvertFromTypes(
	result *types.NetworkUnitCreateDefaultMultiResult,
) {
	if result == nil {
		x.Data = &TopoNetworkUnitCreateDefaultMultiResp_Data{}
		return
	}

	items := make([]*TopoNetworkUnitCreateDefaultMultiRespResult, len(result.Items))
	for idx, item := range result.Items {
		if item == nil {
			continue
		}

		responseItem := &TopoNetworkUnitCreateDefaultMultiRespResult{
			BkNetworkareaId: item.NetworkAreaID,
			Success:         item.Success,
			ErrorCode:       item.ErrorCode,
			Message:         item.Message,
		}
		if item.Success {
			responseItem.BkNetworkunitId = new(int64)
			*responseItem.BkNetworkunitId = item.NetworkUnitID
		}
		items[idx] = responseItem
	}

	x.Data = &TopoNetworkUnitCreateDefaultMultiResp_Data{
		SuccessCount: result.SuccessCount,
		FailedCount:  result.FailedCount,
		Items:        items,
	}
}

// ConvertToTypes converts the response payload to the domain result.
func (x *TopoNetworkUnitCreateDefaultMultiResp) ConvertToTypes() *types.NetworkUnitCreateDefaultMultiResult {
	data := x.GetData()
	if data == nil {
		return &types.NetworkUnitCreateDefaultMultiResult{}
	}

	items := make([]*types.NetworkUnitCreateDefaultMultiResultItem, len(data.GetItems()))
	for idx, item := range data.GetItems() {
		if item == nil {
			continue
		}

		items[idx] = &types.NetworkUnitCreateDefaultMultiResultItem{
			NetworkAreaID: item.GetBkNetworkareaId(),
			NetworkUnitID: item.GetBkNetworkunitId(),
			Success:       item.GetSuccess(),
			ErrorCode:     item.GetErrorCode(),
			Message:       item.GetMessage(),
		}
	}

	return &types.NetworkUnitCreateDefaultMultiResult{
		SuccessCount: data.GetSuccessCount(),
		FailedCount:  data.GetFailedCount(),
		Items:        items,
	}
}

// Validate check body.
func (x *TopoNetworkUnitUpdateReq) Validate() error {
	if x.GetFields() == nil {
		return errors.New("fields is required")
	}

	if x.GetNetworkunit() == nil {
		return errors.New("networkunit is required")
	}

	if x.GetNetworkunit().GetBkNetworkunitId() < 0 {
		return errors.New("bk_networkunit_id is invalid")
	}

	if x.GetNetworkunit().GetBkNetworkareaId() < 0 {
		return errors.New("bk_networkarea_id is invalid")
	}

	if x.GetFields().GetCustomDeployConfig() {
		if err := validateCustomDeployDirs(x.GetNetworkunit().GetCustomDeployConfig()); err != nil {
			return err
		}

		return normalizeCustomDeployFirewalls(x.GetNetworkunit().GetCustomDeployConfig())
	}

	return nil
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitUpdateReq) AutoConvert() {
	for _, accesspoint := range x.GetNetworkunit().GetAccesspoints() {
		accesspoint.autoConvert()
	}
}

// ConvertFieldsToTypes convert fields to types.
func (x *TopoNetworkUnitUpdateReq) ConvertFieldsToTypes() types.NetworkUnitUpdateFields {
	return convertFieldsToTypes(x.GetFields())
}

// ConvertFieldsFromTypes convert fields from types to proto.
func (x *TopoNetworkUnitUpdateReq) ConvertFieldsFromTypes(fields types.NetworkUnitUpdateFields) {
	x.Fields = convertFieldsFromTypes(fields)
}

// ConvertAccssPointsToTypes convert access points from proto to types.
func (x *TopoNetworkUnitUpdateReq) ConvertAccssPointsToTypes(
	tenantID string,
	networkAreaID int64) []*types.AccessPoint {

	return convertAccesspointsToTypes(tenantID, networkAreaID, x.GetNetworkunit().GetAccesspoints())
}

// ConvertAccesspointsFromTypes convert access points from types to proto.
func (x *TopoNetworkUnitUpdateReq) ConvertAccesspointsFromTypes(accessPoints []*types.AccessPoint) {
	x.Networkunit.Accesspoints = convertAccesspointsFromTypes(accessPoints)
}

// ConvertLinksToTypes convert links from proto to types.
func (x *TopoNetworkUnitUpdateReq) ConvertLinksToTypes() types.Links {
	return convertLinksToTypes(x.GetNetworkunit().GetLinks())
}

// ConvertLinksFromTypes convert links from types to proto.
func (x *TopoNetworkUnitUpdateReq) ConvertLinksFromTypes(links types.Links) {
	x.Networkunit.Links = convertLinksFromTypes(links)
}

// ConvertDirectEndpointsToTypes convert endpoints from proto to types.
func (x *TopoNetworkUnitUpdateReq) ConvertDirectEndpointsToTypes() *types.Endpoints {
	return convertEndpointToTypes(x.GetNetworkunit().GetDirectEndpoints())
}

// ConvertDirectEndpointsFromTypes convert endpoints from types to proto.
func (x *TopoNetworkUnitUpdateReq) ConvertDirectEndpointsFromTypes(endpoints *types.Endpoints) {
	x.Networkunit.DirectEndpoints = convertEndpointFromTypes(endpoints)
}

// ConvertCustomDeployConfigToTypes convert custom deploy config from proto to types.
func (x *TopoNetworkUnitUpdateReq) ConvertCustomDeployConfigToTypes() map[criteria.OSType]types.CustomDeployConfig {
	return convertCustomDeployConfigToTypes(x.GetNetworkunit().GetCustomDeployConfig())
}

// ConvertCustomDeployConfigFromTypes convert custom deploy config from types to proto.
func (x *TopoNetworkUnitUpdateReq) ConvertCustomDeployConfigFromTypes(deployConfig map[criteria.OSType]types.CustomDeployConfig) {
	x.Networkunit.CustomDeployConfig = convertCustomDeployConfigFromTypes(deployConfig)
}

// ConvertNetworkUnitFromTypes convert networkunit from types to proto.
func (x *TopoNetworkUnitUpdateResp) ConvertNetworkUnitFromTypes(networkUnitID int64) {
	data := &TopoNetworkUnitUpdateResp_Data{BkNetworkunitId: new(int64)}
	*data.BkNetworkunitId = networkUnitID

	x.Data = data
}

// Validate check body.
func (x *TopoNetworkUnitGetReq) Validate() error {
	if x.GetBkNetworkunitId() < 0 {
		return errors.New("bk_networkunit_id is invalid")
	}

	return nil
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitGetReq) AutoConvert() {
}

// ConvertNetworkUnitFromTypes convert networkunit from types to proto.
func (x *TopoNetworkUnitGetResp) ConvertNetworkUnitFromTypes(
	networkUnit *types.NetworkUnit, accessPoints []*types.AccessPoint) {

	data := newEmptyNetworkUnitDetail()
	*data.TenantId = networkUnit.TenantID
	*data.BkNetworkunitId = networkUnit.ID
	*data.BkNetworkunitName = networkUnit.Name
	*data.BkNetworkareaId = networkUnit.NetworkAreaID
	*data.IsDirect = networkUnit.IsDirect

	data.Accesspoints = convertAccesspointsFromTypes(accessPoints)
	data.Links = convertLinksFromTypes(networkUnit.Links)
	data.DirectEndpoints = convertEndpointFromTypes(networkUnit.DirectEndpoints)
	*data.Generation = int64(networkUnit.Generation)
	data.CustomDeployConfig = convertCustomDeployConfigFromTypes(networkUnit.CustomDeployConfig)

	x.Data = data
}

// ConvertNetworkUnitToTypes convert networkunit from proto to types.
func (x *TopoNetworkUnitGetResp) ConvertNetworkUnitToTypes() (*types.NetworkUnit, map[int64]*types.AccessPoint) {
	data := x.GetData()
	if data == nil {
		return nil, nil
	}

	accessPoints := convertAccesspointsToTypes(data.GetTenantId(), data.GetBkNetworkareaId(), data.GetAccesspoints())
	accessPointsMap := make(map[int64]*types.AccessPoint)
	accessPointIDs := make([]int64, len(accessPoints))
	for idx, accessPoint := range accessPoints {
		accessPointsMap[accessPoint.ID] = accessPoint
		accessPointIDs[idx] = accessPoint.ID
	}

	return &types.NetworkUnit{
		TenantID:           data.GetTenantId(),
		NetworkAreaID:      data.GetBkNetworkareaId(),
		ID:                 data.GetBkNetworkunitId(),
		Name:               data.GetBkNetworkunitName(),
		AccessPoints:       accessPointIDs,
		Links:              convertLinksToTypes(data.GetLinks()),
		IsDirect:           data.GetIsDirect(),
		DirectEndpoints:    convertEndpointToTypes(data.GetDirectEndpoints()),
		Generation:         types.Generation(data.GetGeneration()),
		CustomDeployConfig: convertCustomDeployConfigToTypes(data.GetCustomDeployConfig()),
	}, accessPointsMap
}

// Validate check body.
func (x *TopoNetworkUnitListReq) Validate() error {
	return validatePage(x.GetPage())
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitListReq) AutoConvert() {
}

// ConvertPageToTypes convert page to types.
func (x *TopoNetworkUnitListReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage())
}

// ConvertConditionsToTypes convert conditions to types.
func (x *TopoNetworkUnitListReq) ConvertConditionsToTypes() *types.NetworkUnitCondition {
	condition := &types.NetworkUnitCondition{}

	// exact conditions.
	if exactCond := x.GetExactIncludeConditions(); exactCond != nil {
		condition.ExactInclude = &types.NetworkUnitExactFields{
			NetworkUnitID: exactCond.GetBkNetworkunitId(),
			NetworkAreaID: exactCond.GetBkNetworkareaId(),
			IsDirect:      exactCond.GetIsDirect(),
			Generation:    exactCond.GetGeneration(),
		}
	}

	return condition
}

// ConvertConditionsFromTypes convert conditions from types to proto.
func (x *TopoNetworkUnitListReq) ConvertConditionsFromTypes(condition *types.NetworkUnitCondition) error {
	if condition == nil {
		return nil
	}

	if condition.ExactInclude != nil {
		x.ExactIncludeConditions = &TopoNetworkUnitExactConditions{
			BkNetworkunitId: condition.ExactInclude.NetworkUnitID,
			BkNetworkareaId: condition.ExactInclude.NetworkAreaID,
			IsDirect:        condition.ExactInclude.IsDirect,
			Generation:      condition.ExactInclude.Generation,
		}
	}

	if condition.FuzzyInclude != nil || condition.ExactExclude != nil || condition.FuzzyExclude != nil {
		return fmt.Errorf("fuzzy-include, exact-exclude and fuzzy-exclude not supported")
	}

	return nil
}

// ConvertNetworkUnitsFromTypes convert networkunits from types to proto.
func (x *TopoNetworkUnitListResp) ConvertNetworkUnitsFromTypes(total int64, networkUnits []*types.NetworkUnit) {
	items := make([]*NetworkUnit, len(networkUnits))
	for idx, networkUnit := range networkUnits {
		item := newEmptyNetworkUnit()
		*item.TenantId = networkUnit.TenantID
		*item.BkNetworkunitId = networkUnit.ID
		*item.BkNetworkunitName = networkUnit.Name
		*item.BkNetworkareaId = networkUnit.NetworkAreaID
		item.Links = convertLinksFromTypes(networkUnit.Links)
		*item.IsDirect = networkUnit.IsDirect
		item.DirectEndpoints = convertEndpointFromTypes(networkUnit.DirectEndpoints)
		*item.Generation = int64(networkUnit.Generation)
		item.CustomDeployConfig = convertCustomDeployConfigFromTypes(networkUnit.CustomDeployConfig)
		item.Accesspoints = networkUnit.AccessPoints

		items[idx] = item
	}

	x.Data = &TopoNetworkUnitListResp_Data{
		Total: total,
		Items: items,
	}
}

// ConvertNetworkUnitsToTypes convert networkunits from proto to types.
func (x *TopoNetworkUnitListResp) ConvertNetworkUnitsToTypes() (int64, []*types.NetworkUnit) {
	data := x.GetData()
	if data == nil {
		return 0, nil
	}

	items := data.GetItems()
	result := make([]*types.NetworkUnit, len(items))
	for idx, item := range items {
		result[idx] = &types.NetworkUnit{
			TenantID:           item.GetTenantId(),
			NetworkAreaID:      item.GetBkNetworkareaId(),
			ID:                 item.GetBkNetworkunitId(),
			Name:               item.GetBkNetworkunitName(),
			AccessPoints:       item.GetAccesspoints(),
			Links:              convertLinksToTypes(item.GetLinks()),
			IsDirect:           item.GetIsDirect(),
			DirectEndpoints:    convertEndpointToTypes(item.GetDirectEndpoints()),
			Generation:         types.Generation(item.GetGeneration()),
			CustomDeployConfig: convertCustomDeployConfigToTypes(item.GetCustomDeployConfig()),
		}
	}

	return data.GetTotal(), result
}

// Validate validates the network segment recommendation request.
func (x *TopoRecommendNetworkUnitByNetworkSegmentReq) Validate() error {
	return nil
}

// AutoConvert normalizes the network segment recommendation request.
func (x *TopoRecommendNetworkUnitByNetworkSegmentReq) AutoConvert() {
}

// ConvertItemsToTypes converts recommendation items from proto to types.
func (x *TopoRecommendNetworkUnitByNetworkSegmentReq) ConvertItemsToTypes() []*types.NetworkUnitSegmentRecommendationItem {
	items := x.GetItems()
	result := make([]*types.NetworkUnitSegmentRecommendationItem, len(items))
	for idx, item := range items {
		result[idx] = &types.NetworkUnitSegmentRecommendationItem{
			NetworkAreaID: item.GetBkNetworkareaId(),
			IP:            item.GetIp(),
		}
	}

	return result
}

// ConvertResultsFromTypes converts recommendation results from types to proto.
func (x *TopoRecommendNetworkUnitByNetworkSegmentResp) ConvertResultsFromTypes(
	results []*types.NetworkUnitSegmentRecommendationResult,
) {
	items := make([]*TopoRecommendNetworkUnitByNetworkSegmentResp_Data_Item, len(results))
	for idx, result := range results {
		items[idx] = &TopoRecommendNetworkUnitByNetworkSegmentResp_Data_Item{
			BkNetworkareaId: result.NetworkAreaID,
			Ip:              result.IP,
			BkNetworkunitId: result.NetworkUnitID,
			Message:         result.Message,
		}
	}

	x.Data = &TopoRecommendNetworkUnitByNetworkSegmentResp_Data{Items: items}
}

// Validate check body.
func (x *TopoNetworkUnitDeleteReq) Validate() error {
	if x.GetBkNetworkunitId() < 0 {
		return errors.New("bk_networkunit_id is invalid")
	}

	return nil
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitDeleteReq) AutoConvert() {
}

// ConvertNetworkUnitFromTypes convert networkunit from types to proto.
func (x *TopoNetworkUnitDeleteResp) ConvertNetworkUnitFromTypes(networkUnitID int64) {
	data := &TopoNetworkUnitDeleteResp_Data{BkNetworkunitId: new(int64)}
	*data.BkNetworkunitId = networkUnitID

	x.Data = data
}

// Validate check body.
func (x *TopoNetworkUnitListBriefReq) Validate() error {
	return validatePage(x.GetPage())
}

// AutoConvert auto convert.
func (x *TopoNetworkUnitListBriefReq) AutoConvert() {
}

// ConvertPageToTypes convert page to types.
func (x *TopoNetworkUnitListBriefReq) ConvertPageToTypes() (types.Page, error) {
	return convPageToTypes(x.GetPage())
}

// ConvertConditionsToTypes convert conditions to types.
func (x *TopoNetworkUnitListBriefReq) ConvertConditionsToTypes() *types.NetworkUnitCondition {
	condition := &types.NetworkUnitCondition{}

	if exactCond := x.GetExactIncludeConditions(); exactCond != nil {
		condition.ExactInclude = &types.NetworkUnitExactFields{
			NetworkAreaID: exactCond.GetBkNetworkareaId(),
			NetworkUnitID: exactCond.GetBkNetworkunitId(),
		}
	}

	return condition
}

// ConvertNetworkUnitBriefsFromTypes convert networkunit briefs from types to proto.
func (x *TopoNetworkUnitListBriefResp) ConvertNetworkUnitBriefsFromTypes(total int64, networkUnits []*types.NetworkUnit) {
	items := make([]*NetworkUnitBrief, len(networkUnits))
	for idx, networkUnit := range networkUnits {
		item := newEmptyNetworkUnitBrief()
		*item.BkNetworkareaId = networkUnit.NetworkAreaID
		*item.BkNetworkunitId = networkUnit.ID
		*item.TenantId = networkUnit.TenantID
		*item.BkNetworkunitName = networkUnit.Name
		item.Accesspoints = networkUnit.AccessPoints
		item.Links = convertLinksFromTypes(networkUnit.Links)
		*item.IsDirect = networkUnit.IsDirect
		*item.Generation = int64(networkUnit.Generation)
		items[idx] = item
	}
	x.Data = &TopoNetworkUnitListBriefResp_Data{
		Total: total,
		Items: items,
	}
}

func (ap *AccessPoint) autoConvert() {
	if ap.AccesspointId == nil {
		ap.AccesspointId = new(int64)
		*ap.AccesspointId = -1
	}

	if ap.BkNetworkareaId == nil {
		ap.BkNetworkareaId = new(int64)
		*ap.BkNetworkareaId = -1
	}
}

func newEmptyNetworkUnit() *NetworkUnit {
	return &NetworkUnit{
		TenantId:          new(string),
		BkNetworkunitId:   new(int64),
		BkNetworkunitName: new(string),
		BkNetworkareaId:   new(int64),
		Accesspoints:      make([]int64, 0),
		Links: &Links{
			Cluster: newEmptyLink(),
			File:    newEmptyLink(),
			Data:    newEmptyLink(),
		},
		IsDirect: new(bool),
		DirectEndpoints: &Endpoints{
			Cluster: make([]string, 0),
			File:    make([]string, 0),
			Data:    make([]string, 0),
		},
		Generation:         new(int64),
		CustomDeployConfig: make(map[string]*CustomDeployConfig, 0),
	}
}

func newEmptyNetworkUnitDetail() *NetworkUnitDetail {
	return &NetworkUnitDetail{
		TenantId:          new(string),
		BkNetworkunitId:   new(int64),
		BkNetworkunitName: new(string),
		BkNetworkareaId:   new(int64),
		Accesspoints:      make([]*AccessPoint, 0),
		Links: &Links{
			Cluster: newEmptyLink(),
			File:    newEmptyLink(),
			Data:    newEmptyLink(),
		},
		IsDirect: new(bool),
		DirectEndpoints: &Endpoints{
			Cluster: make([]string, 0),
			File:    make([]string, 0),
			Data:    make([]string, 0),
		},
		Generation:         new(int64),
		CustomDeployConfig: make(map[string]*CustomDeployConfig, 0),
	}
}

func newEmptyNetworkUnitBrief() *NetworkUnitBrief {
	return &NetworkUnitBrief{
		TenantId:          new(string),
		BkNetworkunitId:   new(int64),
		BkNetworkunitName: new(string),
		BkNetworkareaId:   new(int64),
		Accesspoints:      make([]int64, 0),
		Links: &Links{
			Cluster: newEmptyLink(),
			File:    newEmptyLink(),
			Data:    newEmptyLink(),
		},
		IsDirect:   new(bool),
		Generation: new(int64),
	}
}

func newEmptyLink() *Link {
	return &Link{AccesspointId: -1}
}

func newEmptyAccessPoint() *AccessPoint {
	return &AccessPoint{
		TenantId:        new(string),
		AccesspointId:   new(int64),
		AccesspointName: new(string),
		BkNetworkareaId: new(int64),
		Endpoints: &Endpoints{
			Cluster: make([]string, 0),
			File:    make([]string, 0),
			Data:    make([]string, 0),
		},
	}
}

func convertFieldsToTypes(fields *NetworkUnitUpdateFields) types.NetworkUnitUpdateFields {
	if fields == nil {
		return types.NetworkUnitUpdateFields{}
	}

	return types.NetworkUnitUpdateFields{
		Name:               fields.GetBkNetworkunitName(),
		AccessPoints:       fields.GetAccesspoints(),
		Links:              fields.GetLinks(),
		DirectEndpoints:    fields.GetDirectEndpoints(),
		CustomDeployConfig: fields.GetCustomDeployConfig(),
	}
}

func convertFieldsFromTypes(fields types.NetworkUnitUpdateFields) *NetworkUnitUpdateFields {
	return &NetworkUnitUpdateFields{
		BkNetworkunitName:  fields.Name,
		Accesspoints:       fields.AccessPoints,
		Links:              fields.Links,
		DirectEndpoints:    fields.DirectEndpoints,
		CustomDeployConfig: fields.CustomDeployConfig,
	}
}

func convertAccesspointsToTypes(
	tenantID string, networkAreaID int64, accessPoints []*AccessPoint) []*types.AccessPoint {

	data := make([]*types.AccessPoint, len(accessPoints))
	for idx, accessPoint := range accessPoints {
		data[idx] = convertAccessPointToTypes(accessPoint)
		data[idx].TenantID = tenantID
		data[idx].NetworkAreaID = networkAreaID
	}

	return data
}

func convertAccesspointsFromTypes(accessPoints []*types.AccessPoint) []*AccessPoint {
	data := make([]*AccessPoint, len(accessPoints))
	for idx, accessPoint := range accessPoints {
		data[idx] = convertAccessPointFromTypes(accessPoint)
	}

	return data
}

func convertAccessPointFromTypes(accessPoint *types.AccessPoint) *AccessPoint {
	data := newEmptyAccessPoint()
	*data.TenantId = accessPoint.TenantID
	*data.BkNetworkareaId = accessPoint.NetworkAreaID
	*data.AccesspointId = accessPoint.ID
	*data.AccesspointName = accessPoint.Name
	data.Endpoints = &Endpoints{
		Cluster: accessPoint.Endpoints.Cluster,
		File:    accessPoint.Endpoints.File,
		Data:    accessPoint.Endpoints.Data,
	}
	if binding := accessPoint.CloudSecurityGroupPoolBinding; binding != nil {
		data.CloudSecurityGroupPoolBinding = &CloudSecurityGroupPoolBinding{}
		data.CloudSecurityGroupPoolBinding.Cluster = new(string)
		*data.CloudSecurityGroupPoolBinding.Cluster = binding.Cluster
		data.CloudSecurityGroupPoolBinding.File = new(string)
		*data.CloudSecurityGroupPoolBinding.File = binding.File
		data.CloudSecurityGroupPoolBinding.Data = new(string)
		*data.CloudSecurityGroupPoolBinding.Data = binding.Data
	}

	return data
}

func convertAccessPointToTypes(accessPoint *AccessPoint) *types.AccessPoint {
	data := &types.AccessPoint{
		TenantID:      accessPoint.GetTenantId(),
		NetworkAreaID: accessPoint.GetBkNetworkareaId(),
		ID:            accessPoint.GetAccesspointId(),
		Name:          accessPoint.GetAccesspointName(),
	}

	if endpoints := accessPoint.GetEndpoints(); endpoints != nil {
		data.Endpoints = types.Endpoints{
			Cluster: endpoints.GetCluster(),
			File:    endpoints.GetFile(),
			Data:    endpoints.GetData(),
		}
	}
	if binding := accessPoint.GetCloudSecurityGroupPoolBinding(); binding != nil {
		data.CloudSecurityGroupPoolBinding = &types.CloudSecurityGroupPoolBinding{
			Cluster: binding.GetCluster(),
			File:    binding.GetFile(),
			Data:    binding.GetData(),
		}
	}

	return data
}

func convertLinksToTypes(links *Links) types.Links {
	data := types.Links{}
	if links != nil {
		data.Cluster = convertLinkToTypes(links.GetCluster())
		data.File = convertLinkToTypes(links.GetFile())
		data.Data = convertLinkToTypes(links.GetData())
	}

	return data
}

func convertLinksFromTypes(links types.Links) *Links {
	return &Links{
		Cluster: convertLinkFromTypes(links.Cluster),
		File:    convertLinkFromTypes(links.File),
		Data:    convertLinkFromTypes(links.Data),
	}
}

func convertLinkToTypes(link *Link) *types.Link {
	if link == nil {
		return nil
	}

	return &types.Link{
		NetworkAreaID: link.GetBkNetworkareaId(),
		NetworkUnitID: link.GetBkNetworkunitId(),
		AccessPointID: link.GetAccesspointId(),
	}
}

func convertLinkFromTypes(link *types.Link) *Link {
	if link == nil {
		return nil
	}

	return &Link{
		BkNetworkareaId: link.NetworkAreaID,
		BkNetworkunitId: link.NetworkUnitID,
		AccesspointId:   link.AccessPointID,
	}
}

func convertEndpointToTypes(endpoint *Endpoints) *types.Endpoints {
	if endpoint == nil {
		return nil
	}

	return &types.Endpoints{
		Cluster: endpoint.Cluster,
		File:    endpoint.File,
		Data:    endpoint.Data,
	}
}

func convertEndpointFromTypes(endpoint *types.Endpoints) *Endpoints {
	if endpoint == nil {
		return nil
	}

	return &Endpoints{
		Cluster: endpoint.Cluster,
		File:    endpoint.File,
		Data:    endpoint.Data,
	}
}

func convertCustomDeployConfigToTypes(deployConfig map[string]*CustomDeployConfig) map[criteria.OSType]types.CustomDeployConfig {
	if deployConfig == nil {
		return nil
	}

	data := make(map[criteria.OSType]types.CustomDeployConfig, len(deployConfig))
	for osType, config := range deployConfig {
		data[criteria.OSType(osType)] = types.CustomDeployConfig{
			InstallerRuntime: types.InstallerRuntime{
				BaseWorkDir: config.GetInstallerRuntime().GetBaseWorkDir(),
				Firewall:    config.GetInstallerRuntime().GetFirewall().convertToTypes(),
			},
			NodeRuntime: types.NodeRuntime{
				BaseDeployDir: config.GetNodeRuntime().GetBaseDeployDir(),
				DataIPC:       config.GetNodeRuntime().GetDataIpc(),
				PluginIPC:     config.GetNodeRuntime().GetPluginIpc(),
				LogDir:        config.GetNodeRuntime().GetLogDir(),
				ZoneID:        config.GetNodeRuntime().GetZoneId(),
				CityID:        config.GetNodeRuntime().GetCityId(),
			},
			PluginRuntime: types.PluginRuntime{
				BaseDeployDir: config.GetPluginRuntime().GetBaseDeployDir(),
				LogDir:        config.GetPluginRuntime().GetLogDir(),
			},
		}
	}

	return data
}

func convertCustomDeployConfigFromTypes(deployConfig map[criteria.OSType]types.CustomDeployConfig) map[string]*CustomDeployConfig {
	if deployConfig == nil {
		return nil
	}

	data := make(map[string]*CustomDeployConfig, len(deployConfig))
	for osType, config := range deployConfig {
		data[osType.String()] = &CustomDeployConfig{
			InstallerRuntime: &InstallerRuntime{
				BaseWorkDir: &config.InstallerRuntime.BaseWorkDir,
				Firewall:    convertFirewallFromTypes(config.InstallerRuntime.Firewall),
			},
			NodeRuntime: &NodeRuntime{
				BaseDeployDir: &config.NodeRuntime.BaseDeployDir,
				DataIpc:       &config.NodeRuntime.DataIPC,
				PluginIpc:     &config.NodeRuntime.PluginIPC,
				LogDir:        &config.NodeRuntime.LogDir,
				ZoneId:        &config.NodeRuntime.ZoneID,
				CityId:        &config.NodeRuntime.CityID,
			},
			PluginRuntime: &PluginRuntime{
				BaseDeployDir: &config.PluginRuntime.BaseDeployDir,
				LogDir:        &config.PluginRuntime.LogDir,
			},
		}
	}

	return data
}

func (x *Firewall) convertToTypes() *types.DeploymentFirewall {
	if x == nil {
		return nil
	}

	return &types.DeploymentFirewall{
		RemoteIPs: x.GetRemoteIps(),
		Features: conv.SliceToSlice(x.GetFeatures(), func(feature string) types.FirewallFeature {
			return types.FirewallFeature(feature)
		}),
	}
}

func convertFirewallFromTypes(firewall *types.DeploymentFirewall) *Firewall {
	if firewall == nil {
		return nil
	}

	return &Firewall{
		RemoteIps: firewall.RemoteIPs,
		Features: conv.SliceToSlice(firewall.Features, func(feature types.FirewallFeature) string {
			return string(feature)
		}),
	}
}

func normalizeCustomDeployFirewalls(configs map[string]*CustomDeployConfig) error {
	for osType, config := range configs {
		firewall := config.GetInstallerRuntime().GetFirewall().convertToTypes()
		if firewall == nil {
			continue
		}

		normalized, err := firewall.Normalize()
		if err != nil {
			return fmt.Errorf("invalid custom_deploy_config[%s].installer_runtime.firewall: %w", osType, err)
		}

		config.InstallerRuntime.Firewall = convertFirewallFromTypes(&normalized)
	}

	return nil
}

func validateCustomDeployDirs(configs map[string]*CustomDeployConfig) error {
	for osType, config := range configs {
		targetOS := criteria.OSType(osType)
		if err := deployconstant.ValidateDeployDir(targetOS, config.GetInstallerRuntime().GetBaseWorkDir()); err != nil {
			return fmt.Errorf("invalid custom_deploy_config[%s].installer_runtime.base_work_dir: %w", osType, err)
		}

		if err := deployconstant.ValidateDeployDir(targetOS, config.GetNodeRuntime().GetBaseDeployDir()); err != nil {
			return fmt.Errorf("invalid custom_deploy_config[%s].node_runtime.base_deploy_dir: %w", osType, err)
		}

		if err := deployconstant.ValidateDeployDir(targetOS, config.GetPluginRuntime().GetBaseDeployDir()); err != nil {
			return fmt.Errorf("invalid custom_deploy_config[%s].plugin_runtime.base_deploy_dir: %w", osType, err)
		}
	}

	return nil
}
