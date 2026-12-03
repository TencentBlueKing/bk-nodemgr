# nodeman 到 nodemgr 的权限迁移

## 适用范围与执行方

本文定义旧版 nodeman 权限模型到 nodemgr 权限模型的 action、resource 和 role ID 映射，供迁移双方核对授权范围。

**实际权限迁移由 IAM 平台方协助完成，在 IAM V3 → IAM V4 的权限迁移逻辑中应用本文规则。** 本文不提供 nodemgr 侧的权限导入脚本，也不要求在 nodemgr 中单独执行权限迁移。

## 授权原则

- 以 `biz`、`networkarea` 为核心授权粒度，允许按目标角色扩大操作集合和资源范围。
- `networkunit` 是 `networkarea` 的下级资源，按区域祖先范围覆盖其全部下级单元，不逐单元控制。区域 ID 不作为单元 ID 使用。
- `agent_manager`、`proxy_manager` 的 `biz` 维度沿用原业务范围，其 `networkarea`、`networkunit` 维度授予全部区域及下级单元。这仅包含这两个角色的查看与部署使用权限，不等于授予 `networkarea_manager`、`networkunit_manager`。
- 本次成功迁入任一目标角色的主体，统一补授 `package_manager`，覆盖全部 `package_type`、`package`。不扩大到未参与迁移的平台用户；旧权限只有查看操作的迁入主体也获得资源包管理权限。
- 保留目标角色自带的 `system_access`，不需要寻找旧 action 对应项。

### 范围约定

| 范围 | 含义 |
| --- | --- |
| 原业务范围 | 沿用旧授权中的 `bk_cmdb.biz` 范围，不因角色扩散而扩大到其他业务 |
| 原区域范围 | 旧 `cloud` 对应的 `networkarea` 范围 |
| 原区域下级单元 | 原区域范围内全部 `networkunit`，通过 `networkarea` 祖先范围承接 |
| 全部区域及下级单元 | 全部 `networkarea` 和这些区域下的全部 `networkunit` |
| 策略业务范围 | 按旧鉴权使用的父／根策略口径，归并策略涉及的全部业务；跨业务分别授权 |

## 资源映射

| nodeman resource | nodemgr resource | 目标资源层级 | 转换规则 |
| --- | --- | --- | --- |
| `bk_cmdb.biz`（业务） | `biz`（业务） | 无祖先 | 同一租户、同一 CMDB 数据源下沿用业务 ID；校验实例对应关系 |
| `cloud`（管控区域） | `networkarea`（管控区域） | 无祖先 | 同一租户、同一 CMDB 数据源下沿用管控区域 ID |
| 无对应单元资源 | `networkunit`（管控单元） | 祖先：`networkarea` | 不做旧单元实例逐一映射，按对应区域祖先范围承接 |
| `ap`（接入点） | `networkarea`、`networkunit` | `networkunit` 祖先：`networkarea` | 不把旧接入点 ID 映射为区域 ID；按查看或管理能力归并为全区域授权 |
| `package`（插件包） | `package_type`（资源包类型）、`package`（资源包） | `package` 祖先：`package_type` | 不做同 ID 实例映射，统一授予全部资源包类型及资源包权限 |
| 无对应资源包类型 | `package_type`（资源包类型） | 无祖先 | 与 `package` 维度一并全授权 |
| `strategy`（策略） | `biz`（业务） | 无祖先 | 策略实例权限提升为策略业务范围内的角色权限；异常处理见下文 |
| `global_settings`（全局配置） | `platform_resource`（平台资源） | 无祖先 | 旧 `globe_task_config` 本身无关联资源；授予 `platform_manager` 全部平台资源，而非只授权 `global_settings` |

旧接入点与新区域管理、旧策略与新配置策略均为迁移能力归并，不表示两边模型或功能完全等价。

## Action 到角色及资源范围的映射

以下覆盖 20 个旧 action。目标角色的完整 action 集合见后文；同一行中的多个角色均需授予，除非已由其他授权覆盖。

### 业务与策略权限

| nodeman action | nodeman 关联资源 | nodemgr role ID 及授权范围 | 权限变化 |
| --- | --- | --- | --- |
| `agent_view`（Agent 查询） | `bk_cmdb.biz`，视图 `business` | `agent_viewer(biz：原业务范围)` | 增加 `biz_access`、`agent_history_view` |
| `agent_operate`（Agent 操作） | `bk_cmdb.biz`，视图 `business` | `agent_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)` | 获得完整角色操作；区域查看及单元部署使用范围扩大为全部区域 |
| `proxy_operate`（Proxy 操作） | `bk_cmdb.biz`，视图 `business` | `proxy_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)` | 获得完整角色操作；区域查看及单元部署使用范围扩大为全部区域 |
| `plugin_view`（插件查看） | `bk_cmdb.biz`，视图 `business` | `plugin_viewer(biz：原业务范围)` | 增加 `biz_access`、`plugin_history_view` |
| `plugin_operate`（插件操作） | `bk_cmdb.biz`，视图 `business` | `plugin_manager(biz：原业务范围)` | 获得完整角色操作，不增加其他业务范围 |
| `task_history_view`（任务历史查看） | `bk_cmdb.biz`，视图 `business` | `agent_viewer(biz：原业务范围)`<br>`proxy_viewer(biz：原业务范围)`<br>`plugin_viewer(biz：原业务范围)` | 统一任务历史权限归并为三个查看角色，同时获得对应对象查看能力，不授予管理角色 |
| `strategy_create`（策略创建） | `bk_cmdb.biz`，视图 `business` | `config_policy_manager(biz：原业务范围)`<br>`agent_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)`<br>`proxy_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)` | 创建权限提升为三个完整角色，三个角色使用同一业务范围 |
| `strategy_view`（策略查看） | `bk_cmdb.biz`，视图 `business` | `config_policy_viewer(biz：原业务范围)`<br>`agent_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)`<br>`proxy_manager(biz：原业务范围；networkarea：全部；networkunit：全部区域下级单元)` | 配置策略使用 `config_policy_viewer`；Agent、Proxy 明确使用 `agent_manager`、`proxy_manager`，增加操作和全区域部署使用能力 |
| `strategy_operate`（策略编辑） | `bk_nodeman.strategy`，视图 `strategy_instance_selection` | `config_policy_manager(biz：策略业务范围)`<br>`agent_manager(biz：策略业务范围；networkarea：全部；networkunit：全部区域下级单元)`<br>`proxy_manager(biz：策略业务范围；networkarea：全部；networkunit：全部区域下级单元)` | 从指定策略操作提升为相关业务的完整角色；跨业务分别授权，异常策略不提升为全部业务 |

### 管控区域权限

| nodeman action | nodeman 关联资源 | nodemgr role ID 及授权范围 | 权限变化 |
| --- | --- | --- | --- |
| `cloud_create`（管控区域创建） | 无关联资源 | `networkarea_creator(无资源维度)` | 增加 `system_access`；不授予全部现有区域的管理权限 |
| `cloud_view`（管控区域查看） | `bk_nodeman.cloud`，视图 `cloud_instance_selection` | `topo_viewer(networkarea：原区域范围；networkunit：原区域下级单元)` | 扩散为区域及下级单元的完整拓扑查看，不扩大到其他区域 |
| `cloud_edit`（管控区域编辑） | `bk_nodeman.cloud`，视图 `cloud_instance_selection` | `networkarea_manager(networkarea：原区域范围)`<br>`networkunit_manager(networkunit：原区域下级单元)` | 提升为完整管理权限，包含区域／单元删除、创建单元及部署使用；不扩大到其他区域 |
| `cloud_delete`（管控区域删除） | `bk_nodeman.cloud`，视图 `cloud_instance_selection` | `networkarea_manager(networkarea：原区域范围)`<br>`networkunit_manager(networkunit：原区域下级单元)` | 提升为完整管理权限，包含区域／单元编辑、创建单元及部署使用；不扩大到其他区域 |

### 接入点权限

| nodeman action | nodeman 关联资源 | nodemgr role ID 及授权范围 | 权限变化 |
| --- | --- | --- | --- |
| `ap_view`（接入点查看） | `bk_nodeman.ap`，视图 `ap_instance_selection` | `topo_viewer(networkarea：全部；networkunit：全部区域下级单元)` | 指定接入点查看提升为全部区域及下级单元拓扑查看 |
| `ap_create`（接入点创建） | 无关联资源 | `networkarea_manager(networkarea：全部)`<br>`networkunit_manager(networkunit：全部区域下级单元)` | 提升为全部区域及单元管理，包含删除和部署使用；不附送 `networkarea_creator` |
| `ap_edit`（接入点编辑） | `bk_nodeman.ap`，视图 `ap_instance_selection` | `networkarea_manager(networkarea：全部)`<br>`networkunit_manager(networkunit：全部区域下级单元)` | 指定接入点编辑提升为全部区域及单元管理，包含删除和部署使用 |
| `ap_delete`（接入点删除） | `bk_nodeman.ap`，视图 `ap_instance_selection` | `networkarea_manager(networkarea：全部)`<br>`networkunit_manager(networkunit：全部区域下级单元)` | 指定接入点删除提升为全部区域及单元管理，包含编辑和部署使用 |

### 资源包与平台权限

| nodeman action | nodeman 关联资源 | nodemgr role ID 及授权范围 | 权限变化 |
| --- | --- | --- | --- |
| `plugin_pkg_import`（插件包导入） | 无关联资源 | `package_manager(package_type：全部；package：全部)` | 导入权限提升为全部资源包类型及资源包完整管理权限 |
| `plugin_pkg_operate`（插件包操作） | `bk_nodeman.package`，视图 `package_instance_selection` | `package_manager(package_type：全部；package：全部)` | 指定旧插件包操作提升为全部资源包类型及资源包完整管理权限，不按旧包实例限制 |
| `globe_task_config`（任务配置） | 无关联资源 | `platform_manager(platform_resource：全部)` | 包含 `global_settings`、`scheduler_workflow`；不自动授予其他业务或区域管理角色 |

## 目标角色的 Action 集合

以下角色均包含无资源维度的 `system_access`。表中列出其余 action 与对应资源维度；权限模式均为 `rbac`。

| nodemgr role ID | 授权维度 | nodemgr action ID |
| --- | --- | --- |
| `agent_viewer` | `biz` | `biz_access`、`agent_view`、`agent_history_view` |
| `agent_manager` | `biz` | `biz_access`、`agent_view`、`agent_operate`、`agent_history_view` |
| `agent_manager` | `networkarea` | `networkarea_view` |
| `agent_manager` | `networkunit` | `networkunit_view`、`networkunit_use_for_agent` |
| `proxy_viewer` | `biz` | `biz_access`、`proxy_view`、`proxy_history_view` |
| `proxy_manager` | `biz` | `biz_access`、`proxy_view`、`proxy_operate`、`proxy_history_view` |
| `proxy_manager` | `networkarea` | `networkarea_view` |
| `proxy_manager` | `networkunit` | `networkunit_view`、`networkunit_use_for_proxy` |
| `plugin_viewer` | `biz` | `biz_access`、`plugin_view`、`plugin_history_view` |
| `plugin_manager` | `biz` | `biz_access`、`plugin_view`、`plugin_operate`、`plugin_history_view` |
| `config_policy_viewer` | `biz` | `biz_access`、`config_policy_view`、`config_policy_history_view` |
| `config_policy_manager` | `biz` | `biz_access`、`config_policy_view`、`config_policy_manage`、`config_policy_history_view` |
| `networkarea_creator` | 无资源维度 | `networkarea_create` |
| `networkarea_manager` | `networkarea` | `networkarea_view`、`networkarea_edit`、`networkarea_delete`、`networkarea_history_view`、`networkunit_create` |
| `networkunit_manager` | `networkunit` | `networkunit_view`、`networkunit_edit`、`networkunit_delete`、`networkunit_history_view`、`networkunit_use_for_agent`、`networkunit_use_for_proxy` |
| `topo_viewer` | `networkarea` | `networkarea_view`、`networkarea_history_view` |
| `topo_viewer` | `networkunit` | `networkunit_view`、`networkunit_history_view` |
| `package_manager` | `package_type` | `package_type_upload`、`package_history_view` |
| `package_manager` | `package` | `package_view`、`package_manage` |
| `platform_manager` | `platform_resource` | `platform_manage` |

角色及 action 定义参见 [IAM V4 角色模型](../../../../support-files/bkiamv4/templates/0004_bk_nodemgr_roles.json.tpl)与 [IAM V4 操作模型](../../../../support-files/bkiamv4/templates/0003_bk_nodemgr_actions.json.tpl)。

## 授权合并与异常处理

- 按主体、目标 role ID、授权维度合并资源范围。已由其他授权覆盖的相同授权不重复增加。
- 同一主体的 `agent_manager` 与 `agent_viewer`、`proxy_manager` 与 `proxy_viewer`、`plugin_manager` 与 `plugin_viewer`、`config_policy_manager` 与 `config_policy_viewer` 合并时，必须比较对应业务范围。某业务具有管理权限，不表示可以删除其他业务的查看权限。
- `strategy_operate` 涉及的策略已删除、无法找到或业务范围为空时，记录异常，不自动提升为全部业务；不影响同一主体其他可正常迁移的授权。
- 补授 `package_manager` 的主体集合仅包含本次成功迁入至少一个目标角色的主体；已命中该角色的授权合并去重。
- 回退本文档不会撤销已迁移的实际授权。如需调整已写入授权，应与 IAM 平台方协同处理。
