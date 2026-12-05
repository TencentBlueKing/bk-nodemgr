// gen-api.js 自动生成，请勿手动修改
import { type Config } from '../interceptors';

import type { TopoAccessPointListBriefReq, TopoAccessPointListBriefResp, TopoAccessPointListReq, TopoAccessPointListResp, TopoBusinessHostCountGetReq, TopoBusinessHostCountGetResp, TopoBusinessInstTopoGetReq, TopoBusinessInstTopoGetResp, TopoBusinessListReq, TopoBusinessListResp, TopoCloudSecurityGroupBindingListReq, TopoCloudSecurityGroupBindingListResp, TopoCloudSecurityGroupBindingUpdateReq, TopoCloudSecurityGroupBindingUpdateResp, TopoCloudSecurityGroupPoolListReq, TopoCloudSecurityGroupPoolListResp, TopoConstantGetReq, TopoConstantGetResp, TopoEventDistinctReq, TopoEventDistinctResp, TopoEventListReq, TopoEventListResp, TopoGraphGetReq, TopoGraphGetResp, TopoGraphNodeGetReq, TopoGraphNodeGetResp, TopoHostDistinctReq, TopoHostDistinctResp, TopoHostListReq, TopoHostListResp, TopoHostSelectHostIDReq, TopoHostSelectHostIDResp, TopoHostSelectInnerIPReq, TopoHostSelectInnerIPResp, TopoHostSelectInnerIPV6Req, TopoHostSelectInnerIPV6Resp, TopoHostSelectNetWorkareaIDAndInnerIPReq, TopoHostSelectNetWorkareaIDAndInnerIPResp, TopoHostSelectNetWorkareaIDAndInnerIPV6Req, TopoHostSelectNetWorkareaIDAndInnerIPV6Resp, TopoNetworkAreaCreateReq, TopoNetworkAreaCreateResp, TopoNetworkAreaDeleteReq, TopoNetworkAreaDeleteResp, TopoNetworkAreaGetReq, TopoNetworkAreaGetResp, TopoNetworkAreaListReq, TopoNetworkAreaListResp, TopoNetworkAreaStatisticsReq, TopoNetworkAreaStatisticsResp, TopoNetworkAreaUpdateReq, TopoNetworkAreaUpdateResp, TopoNetworkUnitCreateDefaultMultiReq, TopoNetworkUnitCreateDefaultMultiResp, TopoNetworkUnitCreateReq, TopoNetworkUnitCreateResp, TopoNetworkUnitDeleteReq, TopoNetworkUnitDeleteResp, TopoNetworkUnitGetReq, TopoNetworkUnitGetResp, TopoNetworkUnitListBriefReq, TopoNetworkUnitListBriefResp, TopoNetworkUnitListReq, TopoNetworkUnitListResp, TopoNetworkUnitUpdateReq, TopoNetworkUnitUpdateResp, TopoRecommendNetworkUnitByNetworkSegmentReq, TopoRecommendNetworkUnitByNetworkSegmentResp } from '@/@types/topo';
import Fetch from '@/api/fetch';

const fetch = new Fetch({
  prefix: `${import.meta.env.BK_API_PREFIX}`,
});

export const TopoService = {
  // BusinessList provides business listing.
  BusinessList: async <Request = TopoBusinessListReq, ResponseData = TopoBusinessListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/business/list')(params, config),
  // BusinessHostCountGet provides host count getting by business id.
  BusinessHostCountGet: async <Request = TopoBusinessHostCountGetReq, ResponseData = TopoBusinessHostCountGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/business/host_count/get')(params, config),
  // BusinessInstTopoGet provides business instance topology getting.
  BusinessInstTopoGet: async <Request = TopoBusinessInstTopoGetReq, ResponseData = TopoBusinessInstTopoGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/business/inst_topo/get')(params, config),
  // NetworkAreaList provides network-area listing.
  NetworkAreaList: async <Request = TopoNetworkAreaListReq, ResponseData = TopoNetworkAreaListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/list')(params, config),
  // NetworkAreaStatistics provides network-area statistics.
  NetworkAreaStatistics: async <Request = TopoNetworkAreaStatisticsReq, ResponseData = TopoNetworkAreaStatisticsResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/statistics')(params, config),
  // NetworkAreaCreate provides creating a new network-area.
  NetworkAreaCreate: async <Request = TopoNetworkAreaCreateReq, ResponseData = TopoNetworkAreaCreateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/create')(params, config),
  // NetworkAreaGet provides getting an existing network-area by id.
  NetworkAreaGet: async <Request = TopoNetworkAreaGetReq, ResponseData = TopoNetworkAreaGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/get')(params, config),
  // NetworkAreaUpdate provides updating an existing network-area by id.
  NetworkAreaUpdate: async <Request = TopoNetworkAreaUpdateReq, ResponseData = TopoNetworkAreaUpdateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/update')(params, config),
  // NetworkAreaDelete provides deleting an existing network-area by id.
  NetworkAreaDelete: async <Request = TopoNetworkAreaDeleteReq, ResponseData = TopoNetworkAreaDeleteResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkarea/delete')(params, config),
  // NetworkUnitList provides network-unit listing.
  NetworkUnitList: async <Request = TopoNetworkUnitListReq, ResponseData = TopoNetworkUnitListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/list')(params, config),
  // NetworkUnitCreate provides creating a new network-unit.
  NetworkUnitCreate: async <Request = TopoNetworkUnitCreateReq, ResponseData = TopoNetworkUnitCreateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/create')(params, config),
  // NetworkUnitCreateDefaultMulti creates empty non-direct network units in
  // multiple empty network areas.
  NetworkUnitCreateDefaultMulti: async <Request = TopoNetworkUnitCreateDefaultMultiReq, ResponseData = TopoNetworkUnitCreateDefaultMultiResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/create_default_multi')(params, config),
  // NetworkUnitGet provides getting an existing network-unit by id.
  NetworkUnitGet: async <Request = TopoNetworkUnitGetReq, ResponseData = TopoNetworkUnitGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/get')(params, config),
  // NetworkUnitUpdate provides updating an existing network-unit by id.
  NetworkUnitUpdate: async <Request = TopoNetworkUnitUpdateReq, ResponseData = TopoNetworkUnitUpdateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/update')(params, config),
  // NetworkUnitDelete provides deleting an existing network-unit by id.
  NetworkUnitDelete: async <Request = TopoNetworkUnitDeleteReq, ResponseData = TopoNetworkUnitDeleteResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/delete')(params, config),
  // NetworkUnitListBrief provides brief network-unit listing (no sensitive
  // fields).
  NetworkUnitListBrief: async <Request = TopoNetworkUnitListBriefReq, ResponseData = TopoNetworkUnitListBriefResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/list/brief')(params, config),
  // AccessPointList provides access-point listing.
  AccessPointList: async <Request = TopoAccessPointListReq, ResponseData = TopoAccessPointListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/accesspoint/list')(params, config),
  // AccessPointListBrief provides brief access-point listing (no endpoints).
  AccessPointListBrief: async <Request = TopoAccessPointListBriefReq, ResponseData = TopoAccessPointListBriefResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/accesspoint/list/brief')(params, config),
  // 查询当前用户可管理的全局安全组池列表。
  CloudSecurityGroupPoolList: async <Request = TopoCloudSecurityGroupPoolListReq, ResponseData = TopoCloudSecurityGroupPoolListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/cloud_security_group_pool/list')(params, config),
  // 查询接入点三通道安全组池绑定。
  CloudSecurityGroupBindingList: async <Request = TopoCloudSecurityGroupBindingListReq, ResponseData = TopoCloudSecurityGroupBindingListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/cloud_security_group_binding/list')(params, config),
  // 全量更新接入点三通道安全组池绑定。
  CloudSecurityGroupBindingUpdate: async <Request = TopoCloudSecurityGroupBindingUpdateReq, ResponseData = TopoCloudSecurityGroupBindingUpdateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/cloud_security_group_binding/update')(params, config),
  // RecommendNetworkUnitByNetworkSegment provides network-unit recommendation
  // by network-segment.
  RecommendNetworkUnitByNetworkSegment: async <Request = TopoRecommendNetworkUnitByNetworkSegmentReq, ResponseData = TopoRecommendNetworkUnitByNetworkSegmentResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/networkunit/recommend_by_network_segment')(params, config),
  // HostList provides host listing.
  HostList: async <Request = TopoHostListReq, ResponseData = TopoHostListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/list')(params, config),
  // HostSelectHostID provides host id selecting.
  HostSelectHostID: async <Request = TopoHostSelectHostIDReq, ResponseData = TopoHostSelectHostIDResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/scenario/select_host_id')(params, config),
  // HostSelectInnerIP provides host inner ip selecting.
  HostSelectInnerIP: async <Request = TopoHostSelectInnerIPReq, ResponseData = TopoHostSelectInnerIPResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/scenario/select_inner_ip')(params, config),
  // HostSelectInnerIPV6 provides host inner ipv6 selecting.
  HostSelectInnerIPV6: async <Request = TopoHostSelectInnerIPV6Req, ResponseData = TopoHostSelectInnerIPV6Resp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/scenario/select_inner_ipv6')(params, config),
  // HostSelectNetWorkareaIDAndInnerIP provides host networkarea id and inner ip
  // selecting.
  HostSelectNetWorkareaIDAndInnerIP: async <Request = TopoHostSelectNetWorkareaIDAndInnerIPReq, ResponseData = TopoHostSelectNetWorkareaIDAndInnerIPResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/scenario/select_networkarea_id_and_inner_ip')(params, config),
  // HostSelectNetWorkareaIDAndInnerIPV6 provides host networkarea id and inner
  // ipv6 selecting.
  HostSelectNetWorkareaIDAndInnerIPV6: async <Request = TopoHostSelectNetWorkareaIDAndInnerIPV6Req, ResponseData = TopoHostSelectNetWorkareaIDAndInnerIPV6Resp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/scenario/select_networkarea_id_and_inner_ipv6')(params, config),
  // HostDistinct provides host distincting.
  HostDistinct: async <Request = TopoHostDistinctReq, ResponseData = TopoHostDistinctResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/host/distinct')(params, config),
  // GraphGet provides getting graph nodes and edges.
  GraphGet: async <Request = TopoGraphGetReq, ResponseData = TopoGraphGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/graph/get')(params, config),
  // EventList provides event listing.
  EventList: async <Request = TopoEventListReq, ResponseData = TopoEventListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/event/list')(params, config),
  // EventDistinct provides event distincting.
  EventDistinct: async <Request = TopoEventDistinctReq, ResponseData = TopoEventDistinctResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/event/distinct')(params, config),
  // ConstantGet provides getting a constant.
  ConstantGet: async <Request = TopoConstantGetReq, ResponseData = TopoConstantGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/constant/get')(params, config),
  // TopoGraphNodeGetReq provides graph node getting.
  TopoGraphNodeGetReq: async <Request = TopoGraphNodeGetReq, ResponseData = TopoGraphNodeGetResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/topo/graph/node/get')(params, config),
};

