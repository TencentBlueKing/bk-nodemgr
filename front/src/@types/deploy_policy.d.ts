// gen-api.js 自动生成，请勿手动修改
// DeployPolicyMeta describes the meta of deploy policy.
export interface DeployPolicyMeta {
  name: string;
  description: string;
}

// PluginConfigDetail describes the plugin config detail.
export interface PluginConfigDetail {
  name: string;
  content: string;
  is_main_config: boolean;
  template_name: string;
}

// SpecifyAgentParam describes the specify agent param structure.
export interface SpecifyAgentParam {
  node_version: string;
}

// SpecifyProxyParam describes the specify proxy param structure.
export interface SpecifyProxyParam {
  node_version: string;
}

// SpecifyPluginParam describes the specify plugin param structure.
export interface SpecifyPluginParam {
  plugin_name: string;
  version: string;
  custom_config_context: Record<string, any>;
}

// SpecifyPluginPkgParam describes the specify plugin pkg param structure.
export interface SpecifyPluginPkgParam {
  plugin_pkg_name: string;
  version: string;
  custom_config_context: Record<string, any>;
}

// ProjectPluginPkgToHostsParam describes the project plugin pkg to hosts param
// structure.
export interface ProjectPluginPkgToHostsParam {
  plugin_pkg_name: string;
  version: string;
  custom_config_context: Record<string, any>;
  placement_host_ids: number[];
}

// ProjectPluginConfigTemplateToHostsParam describes the project plugin config
// template to hosts param structure.
export interface ProjectPluginConfigTemplateToHostsParam {
  plugin_name: string;
  config_files_detail: PluginConfigDetail[];
  custom_config_context: Record<string, any>;
}

// SpecifyPluginSubConfigParam describes the specify plugin sub config param
// structure.
export interface SpecifyPluginSubConfigParam {
  plugin_name: string;
  config_files_detail: PluginConfigDetail[];
  custom_config_context: Record<string, any>;
}

// SpecifyPluginSubConfigTemplateParam describes the specify plugin sub config
// template param structure.
export interface SpecifyPluginSubConfigTemplateParam {
  plugin_name: string;
  config_files_detail: PluginConfigDetail[];
  custom_config_context: Record<string, any>;
}

// 源插件连接信息注入目标配置模板时使用的变量名；空值表示不注入该字段。
export interface PluginInfoFieldMapping {
  // 源插件绑定 IP 对应的模板变量名。
  bind_ip: string;
  // 源插件绑定端口对应的模板变量名。
  bind_port: string;
}

// 为目标已安装插件生成子配置；不安装或升级目标插件。
export interface ApplyPluginSubConfigParam {
  // 接收子配置的目标插件名称。
  plugin_name: string;
  // 子配置模板详情；每项必须指定 template_name，且 is_main_config 为 false。
  config_files_detail: PluginConfigDetail[];
  // 目标子配置模板使用的自定义上下文，与源插件上下文独立。
  custom_config_context: Record<string, any>;
  // 源插件连接信息的模板变量映射。
  plugin_info_field_mapping: PluginInfoFieldMapping;
}

// 在 scope 目标部署源插件包，并向目标插件应用关联子配置。
export interface SpecifyPluginPkgAndApplySubConfigParam {
  // 源插件包名称。
  plugin_pkg_name: string;
  // 源插件包版本。
  version: string;
  // 源插件配置模板使用的自定义上下文。
  custom_config_context: Record<string, any>;
  // 目标插件的子配置声明。
  apply_plugin_sub_config: ApplyPluginSubConfigParam;
}

// 将源插件包投射到承载主机，并向目标插件应用关联子配置。
export interface ProjectPluginPkgToHostsAndApplySubConfigParam {
  // 源插件包名称。
  plugin_pkg_name: string;
  // 源插件包版本。
  version: string;
  // 源插件配置模板使用的自定义上下文。
  custom_config_context: Record<string, any>;
  // 源插件进程实际运行的承载主机 ID 列表。
  placement_host_ids: number[];
  // 目标插件的子配置声明。
  apply_plugin_sub_config: ApplyPluginSubConfigParam;
}

// DeploySpec describes the spec of deploy policy.
export interface DeploySpec {
  type: string;
  param: Record<string, any>;
}

// TargetFilter describes the target filter of deploy policy.
export interface TargetFilter {
}

// ScopeServiceTemplate describes the scope when type is "service_template".
export interface ScopeServiceTemplate {
  granularity: string;
  bk_biz_id: number;
  filter: TargetFilter;
  service_template_ids: number[];
  module_ids: number[];
}

// ScopeSetTemplate describes the scope when type is "set_template".
export interface ScopeSetTemplate {
  granularity: string;
  bk_biz_id: number;
  filter: TargetFilter;
  set_template_ids: number[];
  set_ids: number[];
}

// ScopeInstance describes the scope when type is "instance".
export interface ScopeInstance {
  granularity: string;
  bk_biz_id: number;
  filter: TargetFilter;
  instance_ids: number[];
}

// ScopeTopo describes the scope when type is "topo".
export interface ScopeTopo {
  granularity: string;
  bk_biz_id: number;
  filter: TargetFilter;
  paths: ScopeTopoScopeTopoNode[];
}

export interface ScopeTopoScopeTopoNode {
  topo_obj_id: string;
  topo_inst_id: number;
}

// ScopeDynamicGroup describes the scope when type is "dynamic_group".
export interface ScopeDynamicGroup {
  granularity: string;
  bk_biz_id: number;
  filter: TargetFilter;
  dynamic_group_ids: string[];
}

// Scope describes the scope of deploy policy.
export interface Scope {
  type: string;
  scope: Record<string, any>;
}

// DeployPolicy describes the deploy policy.
export interface DeployPolicy {
  deploy_policy_id: number;
  dsu_id: number;
  meta: DeployPolicyMeta;
  specs: DeploySpec[];
  scopes: Scope[];
  operator: string;
  enabled: boolean;
}

// DeployPolicyExactConditions describes exact conditions of deploy policy.
export interface DeployPolicyExactConditions {
  deploy_policy_id: number[];
  dsu_id: number[];
  deploy_policy_name: string[];
  operator: string[];
  enabled: boolean[];
}

// DeployPolicyFuzzyConditions describes fuzzy conditions of deploy policy.
export interface DeployPolicyFuzzyConditions {
  deploy_policy_name: string[];
  operator: string[];
}

// DeployPolicyListReq describes HTTP request body when list deploy policy.
export interface DeployPolicyListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: DeployPolicyExactConditions;
  fuzzy_include_conditions: DeployPolicyFuzzyConditions;
  exact_exclude_conditions: DeployPolicyExactConditions;
  fuzzy_exclude_conditions: DeployPolicyFuzzyConditions;
  executed_time_range: TimeRange;
}

// DeployPolicyListResp describes HTTP response body when list deploy policy.
export interface DeployPolicyListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: DeployPolicyListRespData;
}

export interface DeployPolicyListRespData {
  total: number;
  items: DeployPolicy[];
}

// DeployPolicyExecuteReq describes HTTP request body when execute deploy
// policy.
export interface DeployPolicyExecuteReq {
  deploy_policy_id: number;
}

// DeployPolicyExecuteResp describes HTTP response body when execute deploy
// policy.
export interface DeployPolicyExecuteResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: DeployPolicyExecuteRespData;
}

export interface DeployPolicyExecuteRespData {
  // Identifies the requested policy's execution, not a child workflow.
  workflow_id: string;
}

// DeployPolicyChildWorkflow describes one associated node or plugin workflow.
export interface DeployPolicyChildWorkflow {
  // node or plugin. The pair (type, workflow_id) identifies a child workflow.
  type: string;
  workflow_id: string;
}

// DeployPolicyWorkflowInfo describes one tenant-scoped policy execution.
export interface DeployPolicyWorkflowInfo {
  workflow_id: string;
  trigger_id: string;
  deploy_policy_id: number;
  operator: string;
  // Unix timestamp in milliseconds.
  operate_time: number;
  // Unix timestamp in milliseconds, or zero when unfinished.
  finish_time: number;
  status: string;
  children: DeployPolicyChildWorkflow[];
}

// DeployPolicyWorkflowExactConditions describes exact workflow filters.
export interface DeployPolicyWorkflowExactConditions {
  workflow_id: string[];
  deploy_policy_id: number[];
  status: string[];
  operator: string[];
}

// DeployPolicyWorkflowListReq lists policy executions in the current tenant.
export interface DeployPolicyWorkflowListReq {
  page: Page;
  only_count: boolean;
  exact_include_conditions: DeployPolicyWorkflowExactConditions;
  operate_time_range: TimeRange;
}

// DeployPolicyWorkflowListResp describes the policy execution list.
export interface DeployPolicyWorkflowListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: DeployPolicyWorkflowListRespData;
}

export interface DeployPolicyWorkflowListRespData {
  total: number;
  items: DeployPolicyWorkflowInfo[];
}

// 按部署策略列表条件查询当前租户的字段候选值。
export interface DeployPolicyDistinctReq {
  distinct_field: DeployPolicyDistinctReqDistinctField;
  // 精确匹配任一给定值的包含条件。
  exact_include_conditions: DeployPolicyExactConditions;
  // 与列表查询一致的模糊包含条件。
  fuzzy_include_conditions: DeployPolicyFuzzyConditions;
  // 精确匹配的排除条件。
  exact_exclude_conditions: DeployPolicyExactConditions;
  // 与列表查询一致的模糊排除条件。
  fuzzy_exclude_conditions: DeployPolicyFuzzyConditions;
  // 策略执行时间范围，单位为秒。
  executed_time_range: TimeRange;
}

// 选择需要去重的策略级字段；未传 distinct_field 时查询全部字段。
export interface DeployPolicyDistinctReqDistinctField {
  // 查询部署服务单元 ID。
  dsu_id: boolean;
  // 查询启用状态，保留 false 值。
  enabled: boolean;
  // 查询操作人用户名。
  operator: boolean;
}

// 部署策略字段候选值；未选择或无匹配值的字段返回空数组。
export interface DeployPolicyDistinctResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  permission: Permission;
  data: DeployPolicyDistinctRespData;
}

export interface DeployPolicyDistinctRespData {
  // 按升序排列的部署服务单元 ID。
  dsu_id: number[];
  // 启用状态，false 排在 true 之前。
  enabled: boolean[];
  // 按字典序排列的操作人用户名。
  operator: string[];
}

