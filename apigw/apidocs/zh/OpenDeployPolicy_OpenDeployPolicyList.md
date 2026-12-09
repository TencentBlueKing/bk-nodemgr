### 描述

- 该接口提供版本：v3.0.1-alpha.135+
- 该接口所需权限：system_access（系统访问）、deploy_policy_view（查看部署策略）。
- 该接口功能描述：以用户身份查询有权查看的部署策略列表，支持分页和条件过滤。
- 本接口由 Backend 提供，通过 API 网关认证用户身份并传递租户上下文；不是 Application BFF 登录接口，请求体不需要用户名或租户参数。

列表返回已保存的策略声明，不表示实际部署结果。`ensure_absent` 决定后续执行采用正向部署还是策略自有产物清理。查询本身不触发执行，不提供用户态创建、更新或执行能力。

### URL

POST /api/v3/open/deploy_policy/list

### 输入参数

| 参数名称                 | 参数类型 | 必选     | 描述                                             |
| ------------------------ | -------- | -------- | ------------------------------------------------ |
| page                     | object   | 条件必选 | only_count 为 false 或省略时必须提供有效分页参数 |
| only_count               | bool     | 否       | 是否只返回总数，不返回详情                       |
| exact_include_conditions | object   | 否       | 精确匹配包含条件                                 |
| fuzzy_include_conditions | object   | 否       | 模糊匹配包含条件                                 |
| exact_exclude_conditions | object   | 否       | 精确匹配排除条件                                 |
| fuzzy_exclude_conditions | object   | 否       | 模糊匹配排除条件                                 |
| executed_time_range      | object   | 否       | 执行时间范围                                     |

#### page

| 参数名称 | 参数类型 | 必选     | 描述                                                                                                 |
| -------- | -------- | -------- | ---------------------------------------------------------------------------------------------------- |
| offset   | int32    | 否       | 记录偏移量，默认 0，不能为负                                                                         |
| limit    | int32    | 条件必选 | only_count 为 false 或省略时范围为 (0, 1000]；为 true 时跳过此范围转换，可省略或为 0，但负值仍不合法 |

不支持在 page 中传入 count、start、sort 或 order。使用顶层 `only_count` 控制是否仅统计。

#### exact_include_conditions

不同字段之间取 AND，同一字段数组内取 OR；空数组不限制该字段。所有包含条件、排除条件和执行时间范围共同生效，并受下述授权范围约束。

| 参数名称           | 参数类型     | 必选 | 描述                                   |
| ------------------ | ------------ | ---- | -------------------------------------- |
| deploy_policy_id   | int64 array  | 否   | 部署策略 ID 列表，与授权策略 ID 取交集 |
| dsu_id             | int64 array  | 否   | DSU ID 列表                            |
| deploy_policy_name | string array | 否   | 部署策略名称列表                       |
| operator           | string array | 否   | 历史操作人列表，不是本次调用的认证参数 |
| enabled            | bool array   | 否   | 启用状态列表                           |

#### fuzzy_include_conditions

不同字段之间取 AND，同一字段内匹配任一值即可；不区分大小写，按字面子串匹配，不将输入当作正则表达式。

| 参数名称           | 参数类型     | 必选 | 描述                         |
| ------------------ | ------------ | ---- | ---------------------------- |
| deploy_policy_name | string array | 否   | 部署策略名称列表（模糊匹配） |
| operator           | string array | 否   | 操作人列表（模糊匹配）       |

#### exact_exclude_conditions

精确匹配排除条件，满足任一条件即排除。

| 参数名称           | 参数类型     | 必选 | 描述             |
| ------------------ | ------------ | ---- | ---------------- |
| deploy_policy_id   | int64 array  | 否   | 部署策略 ID 列表 |
| dsu_id             | int64 array  | 否   | DSU ID 列表      |
| deploy_policy_name | string array | 否   | 部署策略名称列表 |
| operator           | string array | 否   | 操作人列表       |
| enabled            | bool array   | 否   | 启用状态列表     |

#### fuzzy_exclude_conditions

模糊匹配排除条件，满足任一条件即排除。

| 参数名称           | 参数类型     | 必选 | 描述                         |
| ------------------ | ------------ | ---- | ---------------------------- |
| deploy_policy_name | string array | 否   | 部署策略名称列表（模糊匹配） |
| operator           | string array | 否   | 操作人列表（模糊匹配）       |

#### executed_time_range

过滤策略记录中的执行时间。省略整个对象表示不限制；提供时两端均为非负 Unix 秒级时间戳，开始时间不能晚于结束时间，包含两端边界。不要使用字符串时间或毫秒值。

| 参数名称            | 参数类型 | 必选 | 描述                      |
| ------------------- | -------- | ---- | ------------------------- |
| start_timestamp_sec | int64    | 是   | 开始时间，Unix 秒级时间戳 |
| end_timestamp_sec   | int64    | 是   | 结束时间，Unix 秒级时间戳 |

### 权限说明

- 始终需要 `system_access`。`deploy_policy` 是租户内顶级资源，以部署策略 ID 授权，不是业务资源；Scope 中的 `bk_biz_id` 不是其权限资源 ID。
- 查询先获取当前用户拥有 `deploy_policy_view` 的策略 ID，与请求中的策略 ID 条件取交集后约束底层查询。`total`、`items` 和 `only_count=true` 的计数都只包含授权策略，不是在分页后隐藏未授权项。
- 用户没有任何策略查看授权，或请求策略 ID 与授权范围没有交集时，返回 `total=0`、空 `items`。省略策略 ID 条件也不会查询授权范围以外的策略。
- 返回的 Spec 可能包含自定义配置上下文和配置内容等敏感信息。调用方应按敏感配置处理，不将完整 Spec 写入日志或转发给无权接收的系统、用户或工具。

### 调用示例

查询有权查看的启用部署策略，返回前 10 条及授权范围内的匹配总数。

```json
{
  "page": {
    "offset": 0,
    "limit": 10
  },
  "exact_include_conditions": {
    "enabled": [true]
  }
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "total": 25,
    "items": [
      {
        "deploy_policy_id": 1001,
        "dsu_id": 2001,
        "meta": {
          "name": "生产环境监控插件部署策略",
          "description": "用于生产环境统一部署监控采集插件"
        },
        "specs": [
          {
            "type": "specify_plugin",
            "param": {
              "plugin_name": "bkmonitorbeat",
              "version": "3.60.3066"
            }
          }
        ],
        "scopes": [
          {
            "type": "topo",
            "scope": {
              "granularity": "host",
              "bk_biz_id": 100,
              "filter": {},
              "paths": [
                {
                  "topo_obj_id": "biz",
                  "topo_inst_id": 100
                }
              ]
            }
          }
        ],
        "operator": "admin",
        "enabled": true,
        "ensure_absent": false
      }
    ]
  }
}
```

### 响应参数说明

| 参数名称   | 参数类型 | 描述                                   |
| ---------- | -------- | -------------------------------------- |
| code       | int32    | 状态码，0 表示查询成功，不表示部署成功 |
| message    | string   | 请求信息                               |
| request_id | string   | 请求 ID                                |
| error      | object   | 错误信息（成功时为空）                 |
| permission | object   | 权限信息                               |
| data       | object   | 响应数据                               |

#### data

| 参数名称 | 参数类型 | 描述                                               |
| -------- | -------- | -------------------------------------------------- |
| total    | int64    | 授权范围内当前规则能匹配到的总记录条数，分页前统计 |
| items    | array    | 授权范围内的查询结果；仅统计或无授权匹配时为空     |

#### data.items[n]

| 参数名称         | 参数类型 | 描述                                                                                                    |
| ---------------- | -------- | ------------------------------------------------------------------------------------------------------- |
| deploy_policy_id | int64    | 部署策略 ID，也是策略查看权限对应的资源 ID                                                              |
| dsu_id           | int64    | DSU ID                                                                                                  |
| meta             | object   | 部署策略元信息                                                                                          |
| specs            | array    | 部署规范列表，顺序保留已保存声明                                                                        |
| scopes           | array    | 部署范围列表                                                                                            |
| operator         | string   | 操作人                                                                                                  |
| enabled          | bool     | 是否启用                                                                                                |
| ensure_absent    | bool     | 已保存的方向：false 为正向意图（默认，旧策略缺少此字段时也为 false），true 为不存在意图；不是执行结果。 |

#### data.items[n].meta

| 参数名称    | 参数类型 | 描述         |
| ----------- | -------- | ------------ |
| name        | string   | 部署策略名称 |
| description | string   | 部署策略描述 |

#### data.items[n].specs[n]

部署规范定义期望的最终状态。以下是已保存参数的结构；列表能返回某种类型不代表执行器或预览已支持该类型。

| 参数名称 | 参数类型 | 描述                                                                                                                                                                                                            |
| -------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type     | string   | 规范类型：specify_agent、specify_proxy、specify_plugin、specify_plugin_pkg、project_plugin_pkg_to_hosts、project_plugin_config_template_to_hosts、specify_plugin_sub_config、specify_plugin_sub_config_template |
| param    | object   | 规范参数，结构根据 type 字段而定                                                                                                                                                                                |

**type 为 specify_plugin 时，param 结构：**

| 参数名称              | 参数类型 | 描述             |
| --------------------- | -------- | ---------------- |
| plugin_name           | string   | 插件名称         |
| version               | string   | 插件版本         |
| custom_config_context | object   | 自定义配置上下文 |

**type 为 specify_plugin_pkg 时，param 结构：**

| 参数名称              | 参数类型 | 描述             |
| --------------------- | -------- | ---------------- |
| plugin_pkg_name       | string   | 插件包名称       |
| version               | string   | 插件包版本       |
| custom_config_context | object   | 自定义配置上下文 |

**type 为 project_plugin_pkg_to_hosts 时，param 结构：**

| 参数名称              | 参数类型    | 描述                 |
| --------------------- | ----------- | -------------------- |
| plugin_pkg_name       | string      | 插件包名称           |
| version               | string      | 插件包版本           |
| placement_host_ids    | int64 array | 实际部署主机 ID 列表 |
| custom_config_context | object      | 自定义配置上下文     |

**type 为 specify_plugin_sub_config 或 specify_plugin_sub_config_template 时，param 结构：**

| 参数名称              | 参数类型 | 描述             |
| --------------------- | -------- | ---------------- |
| plugin_name           | string   | 插件名称         |
| config_files_detail   | array    | 配置文件详情列表 |
| custom_config_context | object   | 自定义配置上下文 |

**config_files_detail[n] 结构：**

| 参数名称       | 参数类型 | 描述                                                         |
| -------------- | -------- | ------------------------------------------------------------ |
| name           | string   | 配置文件名；未提供 template_name 时用于指定模板名称          |
| content        | string   | 配置文件内容；模板类型根据模板渲染，不直接比较此字段判断变化 |
| is_main_config | bool     | 是否为主配置文件；子配置应为 false                           |
| template_name  | string   | 配置模板名称；缺省时使用 name                                |

**type 为 specify_agent 或 specify_proxy 时，param 结构：**

| 参数名称     | 参数类型 | 描述                                              |
| ------------ | -------- | ------------------------------------------------- |
| node_version | string   | Agent 或 Proxy 版本；当前仅可保存，不能执行或预览 |

**type 为 project_plugin_config_template_to_hosts 时，param 结构：**

| 参数名称              | 参数类型 | 描述                                                              |
| --------------------- | -------- | ----------------------------------------------------------------- |
| plugin_name           | string   | 插件名称                                                          |
| config_files_detail   | array    | 必须恰好包含一个非空配置条目，且 template_name 非空；字段结构同上 |
| custom_config_context | object   | 自定义配置上下文                                                  |

**Spec 语义与边界：**

- `specify_plugin_pkg` 的插件名称按 `{plugin_pkg_name}_{deploy_policy_id}_{module_id}` 生成；主机粒度的模块 ID 为 0。
- `project_plugin_pkg_to_hosts` 中，Scope 是配置来源目标，`placement_host_ids` 是实际安装主机；来源须有有效模块和主机 ID，应使用 `service_instance` 粒度。每个来源目标投射到每个部署主机，插件名为 `{plugin_pkg_name}_{deploy_policy_id}_{source_module_id}_{source_host_id}`，配置使用来源上下文；部署主机须存在于当前租户主机数据中。
- 两种子配置类型只管理子配置，不安装或升级插件。普通子配置仅向 Scope 内已有运行中插件的主机下发；模板类型按目标生成变更。未再声明或不在 Scope 内的策略自有子配置可产生清理任务；普通类型按配置存在性和自定义上下文变化判定，不逐次比较内容，模板类型还比较模板名变化。
- 两种子配置类型都优先使用 `template_name`，缺省时使用 `name`；两者都为空的条目不参与生成。配置名称为 `{模板基础名}_deploy_{deploy_policy_id}{扩展名}`，如 `collector_deploy_1001.conf`。同一策略不要重复声明相同配置名称和主配置标志；空 `config_files_detail` 表示不再声明子配置，可产生旧配置清理任务。
- `specify_agent`、`specify_proxy` 和 `project_plugin_config_template_to_hosts` 当前仅可保存，不能执行或预览。
- `ensure_absent=true` 的清理支持 `specify_plugin`、`specify_plugin_pkg`、`project_plugin_pkg_to_hosts`、`specify_plugin_sub_config` 四种类型。清理以策略自有产物为边界，不按当前 Scope、版本或运行状态筛选；不得把它解释为删除当前 Scope 中的所有同名插件或配置。
- 完整执行及子配置删除限制见[应用态执行接口](DeployPolicySvc_Execute.md)，保存参数限制见[应用态创建接口](DeployPolicySvc_Create.md)。这些链接仅供理解声明与执行语义，不授予相应应用态调用权限。预览结果和限制见[用户态预览接口](OpenDeployPolicy_OpenDeployPolicyPreview.md)。

#### data.items[n].scopes[n]

部署范围定义了策略应用的目标范围；不是部署策略权限的资源归属。

| 参数名称 | 参数类型 | 描述                                                                              |
| -------- | -------- | --------------------------------------------------------------------------------- |
| type     | string   | 范围类型（枚举值：topo、service_template、set_template、instance、dynamic_group） |
| scope    | object   | 范围详情，结构根据 type 字段而定                                                  |

**type 为 topo 时，scope 结构：**

| 参数名称    | 参数类型 | 描述                                       |
| ----------- | -------- | ------------------------------------------ |
| granularity | string   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id   | int64    | 业务 ID                                    |
| filter      | object   | 目标过滤器                                 |
| paths       | array    | 拓扑路径列表                               |

**paths[n] 结构：**

| 参数名称     | 参数类型 | 描述        |
| ------------ | -------- | ----------- |
| topo_obj_id  | string   | 拓扑对象 ID |
| topo_inst_id | int64    | 拓扑实例 ID |

**type 为 service_template 时，scope 结构：**

| 参数名称             | 参数类型    | 描述                                       |
| -------------------- | ----------- | ------------------------------------------ |
| granularity          | string      | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id            | int64       | 业务 ID                                    |
| filter               | object      | 目标过滤器                                 |
| service_template_ids | int64 array | 服务模板 ID 列表                           |
| module_ids           | int64 array | 模块 ID 列表                               |

**type 为 set_template 时，scope 结构：**

| 参数名称         | 参数类型    | 描述                                       |
| ---------------- | ----------- | ------------------------------------------ |
| granularity      | string      | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id        | int64       | 业务 ID                                    |
| filter           | object      | 目标过滤器                                 |
| set_template_ids | int64 array | 集群模板 ID 列表                           |
| set_ids          | int64 array | 集群 ID 列表                               |

**type 为 instance 时，scope 结构：**

| 参数名称     | 参数类型    | 描述                                           |
| ------------ | ----------- | ---------------------------------------------- |
| granularity  | string      | 目标粒度（枚举值：host、service_instance）     |
| bk_biz_id    | int64       | 业务 ID                                        |
| filter       | object      | 目标过滤器                                     |
| instance_ids | int64 array | 实例 ID 列表（host_id 或 service_instance_id） |

**type 为 dynamic_group 时，scope 结构：**

| 参数名称          | 参数类型     | 描述                     |
| ----------------- | ------------ | ------------------------ |
| granularity       | string       | 目标粒度（仅支持：host） |
| bk_biz_id         | int64        | 业务 ID                  |
| filter            | object       | 目标过滤器               |
| dynamic_group_ids | string array | 动态分组 ID 列表         |

**注意**：dynamic_group 类型不支持 service_instance 粒度。
