// gen-api.js 自动生成，请勿手动修改
// TopoBusinessListReq describes the HTTP request body when list business in
// topo service.
export interface TopoBusinessListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoBusinessListReqExactConditions;
  fuzzy_include_conditions: TopoBusinessListReqFuzzyConditions;
}

export interface TopoBusinessListReqExactConditions {
  bk_biz_id: number[];
}

export interface TopoBusinessListReqFuzzyConditions {
  bk_biz_name: string[];
}

// TopoBusinessListResp describes the HTTP response body when list business in
// topo service.
export interface TopoBusinessListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoBusinessListRespData;
}

export interface TopoBusinessListRespData {
  total: number;
  items: Business[];
}

// TopoBusinessHostCountGetReq describes the HTTP request body when get host
// count of business in topo service.
export interface TopoBusinessHostCountGetReq {
  bk_biz_id: number[];
  node_role: string[];
}

// BusinessHostCount describes the host count of a single business.
export interface BusinessHostCount {
  bk_biz_id: number;
  host_count: number;
}

// TopoBusinessHostCountGetResp describes the HTTP response body when get host
// count of business in topo service.
export interface TopoBusinessHostCountGetResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoBusinessHostCountGetRespData;
}

export interface TopoBusinessHostCountGetRespData {
  items: BusinessHostCount[];
}

// TopoNodeInfo describes a business instance topology node.
export interface TopoNodeInfo {
  topo_inst_id: number;
  topo_inst_name: string;
  topo_obj_id: string;
  host_count: number;
  children: TopoNodeInfo[];
}

// TopoBusinessInstTopoGetReq describes the HTTP request body when get business
// instance topology in topo service.
export interface TopoBusinessInstTopoGetReq {
  bk_biz_id: number;
  node_role: string[];
}

// TopoBusinessInstTopoGetResp describes the HTTP response body when get
// business instance topology in topo service.
export interface TopoBusinessInstTopoGetResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoBusinessInstTopoGetRespData;
}

export interface TopoBusinessInstTopoGetRespData {
  items: TopoNodeInfo;
}

// TopoNetworkAreaListReq describes the HTTP request body when list network-area
// in topo service.
export interface TopoNetworkAreaListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoNetworkAreaListReqExactConditions;
  fuzzy_include_conditions: TopoNetworkAreaListReqFuzzyConditions;
}

export interface TopoNetworkAreaListReqExactConditions {
  bk_networkarea_id: number[];
  cloud_vendor: string[];
}

export interface TopoNetworkAreaListReqFuzzyConditions {
  bk_networkarea_name: string[];
}

// TopoNetworkAreaListResp describes the HTTP response body when list
// network-area in topo service.
export interface TopoNetworkAreaListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkAreaListRespData;
}

export interface TopoNetworkAreaListRespData {
  total: number;
  items: NetworkArea[];
}

// TopoNetworkAreaStatisticsReq describes the HTTP request body when query
// network-area statics in topo service.
export interface TopoNetworkAreaStatisticsReq {
  bk_networkarea_id: number[];
}

// TopoNetworkAreaStatisticsResp describes the HTTP response body when query
// network-area statics in topo service.
export interface TopoNetworkAreaStatisticsResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkAreaStatisticsRespData;
}

export interface TopoNetworkAreaStatisticsRespStatisticsInfo {
  bk_networkarea_id: number;
  networkunit_count: number;
  proxy_count: number;
  agent_count: number;
}

export interface TopoNetworkAreaStatisticsRespData {
  items: StatisticsInfo[];
}

// TopoNetworkAreaGetReq describes the HTTP request body when get network-area
// in topo service.
export interface TopoNetworkAreaGetReq {
  bk_networkarea_id: number;
}

// TopoNetworkAreaGetResp describe the HTTP response body when get network-area
// in topo service.
export interface TopoNetworkAreaGetResp {
  code: number;
  message: string;
  request_id: string;
  data: NetworkArea;
}

// TopoNetworkAreaCreateReq describes the HTTP request body when create
// network-area in topo service.
export interface TopoNetworkAreaCreateReq {
  bk_networkarea_name: string;
  cloud_vendor: string;
}

// TopoNetworkAreaCreateResp describes the HTTP response body when create
// network-area in topo service.
export interface TopoNetworkAreaCreateResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkAreaCreateRespData;
}

export interface TopoNetworkAreaCreateRespData {
  bk_networkarea_id: number;
}

// TopoNetworkAreaUpdateReq describes the HTTP request body when update
// network-area in topo service.
export interface TopoNetworkAreaUpdateReq {
  bk_networkarea_id: number;
  bk_networkarea_name: string;
  cloud_vendor: string;
}

// TopoNetworkAreaUpdateResp describes the HTTP response body when update
// network-area in topo service.
export interface TopoNetworkAreaUpdateResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkAreaUpdateRespData;
}

export interface TopoNetworkAreaUpdateRespData {
  bk_networkarea_id: number;
}

// TopoNetworkAreaDeleteReq describes the HTTP request body when delete
// network-area in topo service.
export interface TopoNetworkAreaDeleteReq {
  bk_networkarea_id: number;
}

// TopoNetworkAreaDeleteResp describes the HTTP response body when delete
// network-area in topo service.
export interface TopoNetworkAreaDeleteResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkAreaDeleteRespData;
}

export interface TopoNetworkAreaDeleteRespData {
  bk_networkarea_id: number;
}

// TopoNetworkUnitExactConditions describes the exact conditions when list
export interface TopoNetworkUnitExactConditions {
  bk_networkunit_id: number[];
  bk_networkarea_id: number[];
  is_direct: boolean[];
  generation: number[];
}

// TopoNetworkUnitListReq describes the HTTP request body when list network-unit
// in topo service.
export interface TopoNetworkUnitListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoNetworkUnitExactConditions;
}

// TopoNetworkUnitListResp describes the HTTP response body when list
// network-unit in topo service.
export interface TopoNetworkUnitListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitListRespData;
}

export interface TopoNetworkUnitListRespData {
  total: number;
  items: NetworkUnit[];
}

// TopoNetworkUnitGetReq describes the HTTP request body when get network-unit
// in topo service.
export interface TopoNetworkUnitGetReq {
  bk_networkunit_id: number;
}

// TopoNetworkUnitGetResp describe the HTTP response body when get network-unit
// in topo service.
export interface TopoNetworkUnitGetResp {
  code: number;
  message: string;
  request_id: string;
  data: NetworkUnitDetail;
}

// TopoNetworkUnitCreateReq describes the HTTP request body when create
// network-unit in topo service.
export interface TopoNetworkUnitCreateReq {
  bk_networkunit_name: string;
  bk_networkarea_id: number;
  accesspoints: AccessPoint[];
  links: Links;
  is_direct: boolean;
  direct_endpoints: Endpoints;
  generation: number;
  custom_deploy_config: Record<string, CustomDeployConfig>;
}

// TopoNetworkUnitCreateResp describes the HTTP response body when create
// network unit in topo service.
export interface TopoNetworkUnitCreateResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitCreateRespData;
}

export interface TopoNetworkUnitCreateRespData {
  bk_networkunit_id: number;
}

// NetworkUnitUpdateFields describes the fields of network unit.
export interface NetworkUnitUpdateFields {
  bk_networkunit_name: boolean;
  accesspoints: boolean;
  links: boolean;
  direct_endpoints: boolean;
  custom_deploy_config: boolean;
}

// TopoNetworkUnitUpdateReq describes the HTTP request body when update
// network-unit in topo service.
export interface TopoNetworkUnitUpdateReq {
  networkunit: NetworkUnitDetail;
  fields: NetworkUnitUpdateFields;
}

// TopoAccessPointListReq describes the HTTP request body when list accesspoint
// in topo service.
export interface TopoAccessPointListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoAccessPointListReqExactConditions;
}

export interface TopoAccessPointListReqExactConditions {
  bk_networkarea_id: number[];
  accesspoint_id: number[];
}

// TopoAccessPointListResp describes the HTTP response body when list
// accesspoint in topo service.
export interface TopoAccessPointListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoAccessPointListRespData;
}

export interface TopoAccessPointListRespData {
  total: number;
  items: AccessPoint[];
}

// TopoAccessPointListBriefReq describes the HTTP request body when list
// accesspoint brief in topo service.
export interface TopoAccessPointListBriefReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoAccessPointListBriefReqExactConditions;
}

export interface TopoAccessPointListBriefReqExactConditions {
  bk_networkarea_id: number[];
  accesspoint_id: number[];
}

// TopoAccessPointListBriefResp describes the HTTP response body when list
// accesspoint brief in topo service.
export interface TopoAccessPointListBriefResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoAccessPointListBriefRespData;
}

export interface TopoAccessPointListBriefRespData {
  total: number;
  items: AccessPointBrief[];
}

// 可供接入点绑定的全局安全组池的公开信息，不包含凭据。
export interface CloudSecurityGroupPool {
  pool_id: string;
  pool_name: string;
  vendor: string;
  security_group_ids: string[];
}

// 查询可绑定的全局安全组池列表，无需参数。
export interface TopoCloudSecurityGroupPoolListReq {
}

// 全局安全组池列表的查询结果，不包含凭据。
export interface TopoCloudSecurityGroupPoolListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoCloudSecurityGroupPoolListRespData;
}

export interface TopoCloudSecurityGroupPoolListRespData {
  items: CloudSecurityGroupPool[];
}

// TopoNetworkUnitUpdateResp describes the HTTP response body when update
// network unit in topo service.
export interface TopoNetworkUnitUpdateResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitUpdateRespData;
}

export interface TopoNetworkUnitUpdateRespData {
  bk_networkunit_id: number;
}

// TopoNetworkUnitDeleteReq describes the HTTP request body when delete
// network unit in topo service.
export interface TopoNetworkUnitDeleteReq {
  bk_networkunit_id: number;
}

// TopoNetworkUnitDeleteResp describes the HTTP response body when delete
// network unit in topo service.
export interface TopoNetworkUnitDeleteResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitDeleteRespData;
}

export interface TopoNetworkUnitDeleteRespData {
  bk_networkunit_id: number;
}

// TopoNetworkUnitListBriefReq describes the HTTP request body when list
// network-unit brief in topo service.
export interface TopoNetworkUnitListBriefReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoNetworkUnitListBriefReqExactConditions;
}

export interface TopoNetworkUnitListBriefReqExactConditions {
  bk_networkunit_id: number[];
  bk_networkarea_id: number[];
  is_direct: boolean[];
  generation: number[];
}

// TopoNetworkUnitListBriefResp describes the HTTP response body when list
// network-unit brief in topo service.
export interface TopoNetworkUnitListBriefResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitListBriefRespData;
}

export interface TopoNetworkUnitListBriefRespData {
  total: number;
  items: NetworkUnitBrief[];
}

// TopoRecommendNetworkUnitByNetworkSegmentReq describes the HTTP request body
// when recommend network unit by network segment in topo service.
export interface TopoRecommendNetworkUnitByNetworkSegmentReq {
  items: Item[];
}

export interface TopoRecommendNetworkUnitByNetworkSegmentReqItem {
  bk_networkarea_id: number;
  ip: string;
}

export interface TopoRecommendNetworkUnitByNetworkSegmentResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoRecommendNetworkUnitByNetworkSegmentRespData;
}

export interface TopoRecommendNetworkUnitByNetworkSegmentRespData {
  items: Item[];
}

export interface DataItem {
  bk_networkarea_id: number;
  ip: string;
  bk_networkunit_id: number;
  message: string;
}

// TopoHostExactConditions describes host exact conditions.
export interface TopoHostExactConditions {
  bk_host_id: number[];
  bk_biz_id: number[];
  bk_networkarea_id: number[];
  os_type: string[];
  node_role: string[];
  node_status: string[];
  node_version: string[];
  bk_agent_id: string[];
  bk_networkunit_id: number[];
  node_generation: number[];
  proxy_tags: string[];
  bk_set_id: number[];
  bk_module_id: number[];
  bk_host_innerip: string[];
  bk_host_innerip_v6: string[];
}

// TopoHostFuzzyConditions describes host fuzzy conditions.
export interface TopoHostFuzzyConditions {
  bk_host_name: string[];
  dept_name: string[];
  bk_host_innerip: string[];
  bk_host_innerip_v6: string[];
  bk_host_outerip: string[];
  bk_host_outerip_v6: string[];
}

// TopoHostListReq describes the HTTP request body when list host in topo
// service.
export interface TopoHostListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
}

// TopoHostListResp describes the HTTP response body when list host in topo
// service.
export interface TopoHostListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostListRespData;
}

export interface TopoHostListRespData {
  total: number;
  items: Host[];
}

// TopoHostSelectHostIDReq describes the HTTP request body when select host
// id in topo service.
export interface TopoHostSelectHostIDReq {
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
  exact_exclude_conditions: TopoHostExactConditions;
}

// TopoHostSelectHostIDResp  describes the HTTP response body when select
// host id in topo service.
export interface TopoHostSelectHostIDResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostSelectHostIDRespData;
}

export interface TopoHostSelectHostIDRespData {
  items: number[];
}

// TopoHostSelectInnerIPReq describes the HTTP request body when select host
// inner ip in topo service.
export interface TopoHostSelectInnerIPReq {
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
  exact_exclude_conditions: TopoHostExactConditions;
}

// TopoHostSelectInnerIPResp  describes the HTTP response body when select
// host inner ip in topo service.
export interface TopoHostSelectInnerIPResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostSelectInnerIPRespData;
}

export interface TopoHostSelectInnerIPRespData {
  items: string[];
}

// TopoHostSelectInnerIPV6Req describes the HTTP request body when select host
// inner ipv6 in topo service.
export interface TopoHostSelectInnerIPV6Req {
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
  exact_exclude_conditions: TopoHostExactConditions;
}

// TopoHostSelectInnerIPV6Resp  describes the HTTP response body when select
// host inner ipv6 in topo service.
export interface TopoHostSelectInnerIPV6Resp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostSelectInnerIPV6RespData;
}

export interface TopoHostSelectInnerIPV6RespData {
  items: string[];
}

// TopoHostSelectNetWorkareaIDAndInnerIPReq describes the HTTP request body when
// select host networkarea id and inner ip in topo service.
export interface TopoHostSelectNetWorkareaIDAndInnerIPReq {
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
  exact_exclude_conditions: TopoHostExactConditions;
}

// TopoHostSelectNetWorkareaIDAndInnerIPResp  describes the HTTP response body
// when select host networkarea id and inner ip in topo service.
export interface TopoHostSelectNetWorkareaIDAndInnerIPResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostSelectNetWorkareaIDAndInnerIPRespData;
}

export interface TopoHostSelectNetWorkareaIDAndInnerIPRespData {
  items: string[];
}

// TopoHostSelectNetWorkareaIDAndInnerIPV6Req describes the HTTP request body
// when select host networkarea id and inner ipv6 in topo service.
export interface TopoHostSelectNetWorkareaIDAndInnerIPV6Req {
  exact_include_conditions: TopoHostExactConditions;
  fuzzy_include_conditions: TopoHostFuzzyConditions;
  exact_exclude_conditions: TopoHostExactConditions;
}

// TopoHostSelectNetWorkareaIDAndInnerIPV6Resp  describes the HTTP response body
// when select host networkarea id and inner ipv6 in topo service.
export interface TopoHostSelectNetWorkareaIDAndInnerIPV6Resp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostSelectNetWorkareaIDAndInnerIPV6RespData;
}

export interface TopoHostSelectNetWorkareaIDAndInnerIPV6RespData {
  items: string[];
}

// TopoHostDistinctReq describes the HTTP request body when distinct host in
// topp service.
export interface TopoHostDistinctReq {
  // role_type indicates which host role scope to query, served from the
  // application service in-memory cache. Allowed values: "agent" (role in
  // [agent, blank]), "proxy" (role in [proxy]).
  role_type: string;
}

// TopoHostDistinctResp describes the HTTP response body when distinct host in
// topp service.
export interface TopoHostDistinctResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoHostDistinctRespData;
}

export interface TopoHostDistinctRespData {
  node_role: string[];
  node_status: string[];
  node_version: string[];
  dept_name: string[];
  os_type: string[];
  arch: string[];
  addressing: string[];
  bk_networkarea_id: number[];
  bk_networkunit_id: number[];
  bk_biz_id: number[];
}

// TopoGraphGetReq describes the HTTP request body when get graph in topo
// service.
export interface TopoGraphGetReq {
  bk_networkarea_id: number[];
}

// TopoGraphGetResp describes the HTTP response body when get graph in topo
// service.
export interface TopoGraphGetResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoGraphGetRespData;
}

export interface TopoGraphGetRespData {
  networkunit: NetworkUnitGraph[];
  links: LinkGraph[];
}

// TopoGraphNodeGetReq describes the HTTP request body when get node
export interface TopoGraphNodeGetReq {
  bk_networkunit_id: number[];
}

// CycleTime describes the cycle time of a node in graph.
export interface CycleTime {
  bk_host_id: number;
  bk_host_innerip_list: string[];
  bk_host_innerip_v6_list: string[];
  bk_agent_id: string;
  time: string;
}

// GraphNodeInfo describes the node information in graph.
export interface GraphNodeInfo {
  bk_networkunit_id: number;
  running_proxy: number;
  total_proxy: number;
  running_agent: number;
  total_agent: number;
  is_healthy: boolean;
  cycle_times: CycleTime[];
}

// TopoGraphNodeGetResp describes the HTTP response body when get node
export interface TopoGraphNodeGetResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoGraphNodeGetRespData;
}

export interface TopoGraphNodeGetRespData {
  graph_node_info: GraphNodeInfo[];
}

// TopoEventExactConditions describes the conditions when list event
export interface TopoEventExactConditions {
  bk_networkarea_id: number[];
  bk_networkunit_id: number[];
  accesspoint_id: number[];
  type: string[];
  operator: string[];
}

// TopoEventFuzzyConditions describes the conditions when list event
export interface TopoEventFuzzyConditions {
  bk_networkarea_name: string[];
  bk_networkunit_name: string[];
}

// TopoEventListReq describes the HTTP request body when get host in topo
// service.
export interface TopoEventListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoEventExactConditions;
  fuzzy_include_conditions: TopoEventFuzzyConditions;
  operate_time_range: TimeRange;
}

// TopoEventListResp describes the HTTP response body when get host in topo
// service.
export interface TopoEventListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoEventListRespData;
}

export interface TopoEventListRespData {
  total: number;
  items: TopoEvent[];
}

// TopoEventDistinctReq describes the HTTP request body when distinct topoevent
// in topo service.
export interface TopoEventDistinctReq {
  exact_include_conditions: TopoEventExactConditions;
  fuzzy_include_conditions: TopoEventFuzzyConditions;
  operate_time_range: TimeRange;
}

// TopoEventDistinctResp describes the HTTP response body when distinct
// topoevent in topo service.
export interface TopoEventDistinctResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoEventDistinctRespData;
}

export interface TopoEventDistinctRespData {
  bk_networkarea_id: number[];
  bk_networkunit_id: number[];
  accesspoint_id: number[];
  type: string[];
  operator: string[];
}

// TopoConstantGetReq describes the HTTP request body when get constant in topo
// service.
export interface TopoConstantGetReq {
  cloud_vendor: boolean;
  os_type: boolean;
}

// TopoConstantGetResp describes the HTTP response body when get constant in
// topo service.
export interface TopoConstantGetResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoConstantGetRespData;
}

export interface TopoConstantGetRespData {
  cloud_vendor: string[];
  os_type: string[];
}

// TopoNetworkUnitCreateDefaultMultiReq describes the request body when
// creating empty non-direct network units in multiple network areas.
export interface TopoNetworkUnitCreateDefaultMultiReq {
  bk_networkarea_id: number[];
  bk_networkunit_name: string;
  upstream: Link;
}

// TopoNetworkUnitCreateDefaultMultiRespResult describes one target network
// area in a batch create response.
export interface TopoNetworkUnitCreateDefaultMultiRespResult {
  bk_networkarea_id: number;
  success: boolean;
  bk_networkunit_id: number;
  error_code: string;
  message: string;
}

// TopoNetworkUnitCreateDefaultMultiResp describes the result of creating
// empty non-direct network units in multiple network areas.
export interface TopoNetworkUnitCreateDefaultMultiResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoNetworkUnitCreateDefaultMultiRespData;
}

export interface TopoNetworkUnitCreateDefaultMultiRespData {
  success_count: number;
  failed_count: number;
  items: TopoNetworkUnitCreateDefaultMultiRespResult[];
}

// CloudSecurityGroupBinding 描述一个接入点及其三通道安全组池绑定。
export interface CloudSecurityGroupBinding {
  bk_networkarea_id: number;
  bk_networkarea_name: string;
  bk_networkunit_id: number;
  bk_networkunit_name: string;
  accesspoint: AccessPoint;
}

// 查询接入点安全组绑定，支持按区域、管控单元和接入点精确筛选。
export interface TopoCloudSecurityGroupBindingListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: TopoCloudSecurityGroupBindingListReqExactConditions;
}

export interface TopoCloudSecurityGroupBindingListReqExactConditions {
  bk_networkarea_id?: number;
  bk_networkunit_id?: number;
  accesspoint_id?: number;
}

// 接入点安全组绑定列表。
export interface TopoCloudSecurityGroupBindingListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoCloudSecurityGroupBindingListRespData;
}

export interface TopoCloudSecurityGroupBindingListRespData {
  total: number;
  items: CloudSecurityGroupBinding[];
}

// 全量更新一个接入点的三通道绑定，空字符串表示解除对应通道绑定。
export interface TopoCloudSecurityGroupBindingUpdateReq {
  accesspoint_id: number;
  pool_binding: CloudSecurityGroupPoolBinding;
}

// 接入点安全组绑定更新结果。
export interface TopoCloudSecurityGroupBindingUpdateResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: TopoCloudSecurityGroupBindingUpdateRespData;
}

export interface TopoCloudSecurityGroupBindingUpdateRespData {
  accesspoint_id: number;
}

