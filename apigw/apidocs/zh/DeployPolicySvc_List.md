### 描述

- 该接口提供版本：v3.0.1+
- 版本变更：`v3.0.1-alpha.83+` 返回已保存的 ensure_absent；`v3.0.1-alpha.107+` 支持四种 Spec 的反向清理执行。
- 该接口所需权限：system_access（系统访问）
- 该接口功能描述：查询部署策略列表，支持分页和条件过滤。

列表返回已保存的策略声明，不表示实际部署结果。`ensure_absent` 决定后续执行采用正向部署还是策略自有产物清理；支持范围及清理边界见[执行接口](DeployPolicySvc_Execute.md)。查询本身不触发执行。

### URL

POST /api/v3/deploy_policy/list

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

不同字段之间取 AND，同一字段数组内取 OR；空数组不限制该字段。所有包含条件、排除条件和执行时间范围共同生效。

| 参数名称           | 参数类型     | 必选 | 描述             |
| ------------------ | ------------ | ---- | ---------------- |
| deploy_policy_id   | int64 array  | 否   | 部署策略ID列表   |
| dsu_id             | int64 array  | 否   | DSU ID列表       |
| deploy_policy_name | string array | 否   | 部署策略名称列表 |
| operator           | string array | 否   | 操作人列表       |
| enabled            | bool array   | 否   | 启用状态列表     |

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
| deploy_policy_id   | int64 array  | 否   | 部署策略ID列表   |
| dsu_id             | int64 array  | 否   | DSU ID列表       |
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

### 调用示例

查询启用状态的部署策略，返回前 10 条及匹配总数。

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

| 参数名称   | 参数类型 | 描述                   |
| ---------- | -------- | ---------------------- |
| code       | int32    | 状态码，0表示成功      |
| message    | string   | 请求信息               |
| request_id | string   | 请求ID                 |
| error      | object   | 错误信息（成功时为空） |
| data       | object   | 响应数据               |

#### data

| 参数名称 | 参数类型 | 描述                         |
| -------- | -------- | ---------------------------- |
| total    | int64    | 当前规则能匹配到的总记录条数 |
| items    | array    | 查询返回的数据               |

#### data.items[n]

| 参数名称         | 参数类型 | 描述                                                                                                    |
| ---------------- | -------- | ------------------------------------------------------------------------------------------------------- |
| deploy_policy_id | int64    | 部署策略ID                                                                                              |
| dsu_id           | int64    | DSU ID                                                                                                  |
| meta             | object   | 部署策略元信息                                                                                          |
| specs            | array    | 部署规范列表                                                                                            |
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

部署规范定义期望的最终状态。以下是已保存参数的结构；完整类型参数、模板命名规则及当前执行支持范围见[创建部署策略](DeployPolicySvc_Create.md)。列表能返回某种类型不代表执行器已支持该类型。

| 参数名称 | 参数类型 | 描述                                                                                                                                                                                                            |
| -------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type     | string   | 规范类型：specify_agent、specify_proxy、specify_plugin、specify_plugin_pkg、project_plugin_pkg_to_hosts、project_plugin_config_template_to_hosts、specify_plugin_sub_config、specify_plugin_sub_config_template |
| param    | object   | 规范参数，结构根据type字段而定                                                                                                                                                                                  |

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

**type 为 specify_plugin_sub_config 时，param 结构：**

| 参数名称              | 参数类型 | 描述             |
| --------------------- | -------- | ---------------- |
| plugin_name           | string   | 插件名称         |
| config_files_detail   | array    | 配置文件详情列表 |
| custom_config_context | object   | 自定义配置上下文 |

**config_files_detail[n] 结构：**

| 参数名称       | 参数类型 | 描述                          |
| -------------- | -------- | ----------------------------- |
| name           | string   | 配置文件名                    |
| content        | string   | 配置文件内容                  |
| is_main_config | bool     | 是否为主配置文件              |
| template_name  | string   | 配置模板名称；缺省时使用 name |

`specify_plugin_sub_config_template` 与 `specify_plugin_sub_config` 使用相同的参数字段。`project_plugin_pkg_to_hosts` 在插件包参数基础上增加 `placement_host_ids`（int64 array）。`specify_agent`、`specify_proxy` 的 param 包含 `node_version`（string）。`project_plugin_config_template_to_hosts` 包含 `plugin_name`、`config_files_detail` 和 `custom_config_context`。各字段限制见[创建接口](DeployPolicySvc_Create.md)。

#### data.items[n].scopes[n]

部署范围定义了策略应用的目标范围。

| 参数名称 | 参数类型 | 描述                                                                              |
| -------- | -------- | --------------------------------------------------------------------------------- |
| type     | string   | 范围类型（枚举值：topo、service_template、set_template、instance、dynamic_group） |
| scope    | object   | 范围详情，结构根据type字段而定                                                    |

**type 为 topo 时，scope 结构：**

| 参数名称    | 参数类型 | 描述                                       |
| ----------- | -------- | ------------------------------------------ |
| granularity | string   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id   | int64    | 业务ID                                     |
| filter      | object   | 目标过滤器                                 |
| paths       | array    | 拓扑路径列表                               |

**paths[n] 结构：**

| 参数名称     | 参数类型 | 描述       |
| ------------ | -------- | ---------- |
| topo_obj_id  | string   | 拓扑对象ID |
| topo_inst_id | int64    | 拓扑实例ID |

**type 为 service_template 时，scope 结构：**

| 参数名称             | 参数类型    | 描述                                       |
| -------------------- | ----------- | ------------------------------------------ |
| granularity          | string      | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id            | int64       | 业务ID                                     |
| filter               | object      | 目标过滤器                                 |
| service_template_ids | int64 array | 服务模板ID列表                             |
| module_ids           | int64 array | 模块ID列表                                 |

**type 为 set_template 时，scope 结构：**

| 参数名称         | 参数类型    | 描述                                       |
| ---------------- | ----------- | ------------------------------------------ |
| granularity      | string      | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id        | int64       | 业务ID                                     |
| filter           | object      | 目标过滤器                                 |
| set_template_ids | int64 array | 集群模板ID列表                             |
| set_ids          | int64 array | 集群ID列表                                 |

**type 为 instance 时，scope 结构：**

| 参数名称     | 参数类型    | 描述                                       |
| ------------ | ----------- | ------------------------------------------ |
| granularity  | string      | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id    | int64       | 业务ID                                     |
| filter       | object      | 目标过滤器                                 |
| instance_ids | int64 array | 实例ID列表（host_id或service_instance_id） |

**type 为 dynamic_group 时，scope 结构：**

| 参数名称          | 参数类型     | 描述                     |
| ----------------- | ------------ | ------------------------ |
| granularity       | string       | 目标粒度（仅支持：host） |
| bk_biz_id         | int64        | 业务ID                   |
| filter            | object       | 目标过滤器               |
| dynamic_group_ids | string array | 动态分组ID列表           |

**注意**：dynamic_group 类型不支持 service_instance 粒度。
