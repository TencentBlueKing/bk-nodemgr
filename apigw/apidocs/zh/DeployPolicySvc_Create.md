### 描述

- 该接口提供版本：v3.0.1+
- 该接口所需权限：system_access（系统访问）
- 该接口功能描述：创建部署策略。

### URL

POST /api/v3/deploy_policy/create

### 输入参数

| 参数名称    | 参数类型 | 必选 | 描述                     |
| ----------- | -------- | ---- | ------------------------ |
| name        | string   | 是   | 部署策略名称，不能为空   |
| description | string   | 否   | 部署策略描述             |
| enabled     | bool     | 否   | 是否启用，默认 false     |
| specs       | array    | 否   | 部署规范列表，默认空列表 |
| scopes      | array    | 否   | 部署范围列表，默认空列表 |

#### specs[n]

同一策略内，`specify_plugin` 中的 `plugin_name` 不得重复。`specify_plugin_pkg` 和 `project_plugin_pkg_to_hosts` 中的 `plugin_pkg_name` 合并判重，即使执行机不同也不能重复声明同一包。纯配置 spec 不参与判重。

部署规范定义期望的最终状态。创建接口仅保存策略，不启动执行；新策略的 `ensure_absent` 为 `false`。需要反向清理时，创建后通过[更新接口](DeployPolicySvc_Update.md)修改方向，再调用[执行接口](DeployPolicySvc_Execute.md)。

| 参数名称 | 参数类型 | 必选 | 描述                       |
| -------- | -------- | ---- | -------------------------- |
| type     | string   | 是   | 规范类型，见下表           |
| param    | object   | 是   | 规范参数，结构由 type 决定 |

| type                                    | 当前正向执行能力                                  |
| --------------------------------------- | ------------------------------------------------- |
| specify_plugin                          | 按插件名称部署指定版本                            |
| specify_plugin_pkg                      | 按插件包生成插件实例并部署                        |
| project_plugin_pkg_to_hosts             | 将 Scope 目标投射到指定部署主机上，部署插件包实例 |
| specify_plugin_sub_config               | 管理已有运行中插件的策略子配置                    |
| specify_plugin_sub_config_template      | 按模板管理策略子配置                              |
| specify_agent                           | 可保存参数，当前不支持执行或预览                  |
| specify_proxy                           | 可保存参数，当前不支持执行或预览                  |
| project_plugin_config_template_to_hosts | 可保存参数，当前不支持执行或预览                  |

**type 为 specify_plugin 时，param 结构：**

未发现运行中插件时安装，版本不匹配时升级；版本相同但已记录主配置的自定义上下文变化时，重新下发主配置。

| 参数名称              | 参数类型 | 必选 | 描述                           |
| --------------------- | -------- | ---- | ------------------------------ |
| plugin_name           | string   | 是   | 插件名称，不能为空             |
| version               | string   | 是   | 插件版本，不能为空             |
| custom_config_context | object   | 否   | 模板渲染使用的自定义配置上下文 |

**type 为 specify_plugin_pkg 时，param 结构：**

插件名称按 `{plugin_pkg_name}_{deploy_policy_id}_{module_id}` 生成；主机粒度的模块 ID 为 0。安装、升级和主配置上下文变化的处理与 `specify_plugin` 相同。

| 参数名称              | 参数类型 | 必选 | 描述                 |
| --------------------- | -------- | ---- | -------------------- |
| plugin_pkg_name       | string   | 是   | 插件包名称，不能为空 |
| version               | string   | 是   | 插件包版本，不能为空 |
| custom_config_context | object   | 否   | 自定义配置上下文     |

**type 为 project_plugin_pkg_to_hosts 时，param 结构：**

`scopes` 表示配置来源目标，`placement_host_ids` 表示实际安装插件的主机。当前要求来源目标包含有效的模块 ID 和主机 ID，应使用 `service_instance` 粒度。每个来源目标投射到每个部署主机；插件名称为 `{plugin_pkg_name}_{deploy_policy_id}_{source_module_id}_{source_host_id}`，配置使用来源目标上下文。部署主机必须已存在于当前租户的主机数据中。

| 参数名称              | 参数类型    | 必选 | 描述                                       |
| --------------------- | ----------- | ---- | ------------------------------------------ |
| plugin_pkg_name       | string      | 是   | 插件包名称，不能为空                       |
| version               | string      | 是   | 插件包版本，不能为空                       |
| placement_host_ids    | int64 array | 是   | 部署主机 ID 列表，不能为空，每项必须大于 0 |
| custom_config_context | object      | 否   | 自定义配置上下文                           |

**type 为 specify_plugin_sub_config 或 specify_plugin_sub_config_template 时，param 结构：**

仅管理子配置，不安装或升级插件。`specify_plugin_sub_config` 仅向 Scope 内已有运行中插件的主机下发配置；模板类型按目标生成配置变更。策略不再声明或 Scope 不再包含的策略自有子配置会被清理。模板名或自定义上下文变化参与模板类型的变更判定；普通子配置类型按配置是否存在和自定义上下文变化判定，不逐次比较配置内容。

| 参数名称              | 参数类型 | 必选 | 描述                                                             |
| --------------------- | -------- | ---- | ---------------------------------------------------------------- |
| plugin_name           | string   | 是   | 插件名称，不能为空                                               |
| config_files_detail   | array    | 否   | 配置文件详情列表；空列表表示不再声明子配置，可产生旧配置清理任务 |
| custom_config_context | object   | 否   | 自定义配置上下文                                                 |

**config_files_detail[n] 结构：**

两种子配置类型都优先使用 `template_name`，缺省时使用 `name`；两者都为空的条目不参与配置生成。生成的配置名称为 `{模板基础名}_deploy_{deploy_policy_id}{扩展名}`，例如策略 1001 的 `collector.conf` 对应 `collector_deploy_1001.conf`。同一策略不要重复声明相同的配置名称和主配置标志。

| 参数名称       | 参数类型 | 必选     | 描述                                                     |
| -------------- | -------- | -------- | -------------------------------------------------------- |
| name           | string   | 条件必选 | 未提供 template_name 时用于指定模板名称                  |
| template_name  | string   | 条件必选 | 配置模板名称；与 name 至少提供一个                       |
| content        | string   | 否       | 配置内容；模板类型根据模板渲染，不直接比较此字段判断变化 |
| is_main_config | bool     | 否       | 子配置应设为 false（默认值），不要声明主配置             |

**type 为 specify_agent 或 specify_proxy 时，param 结构：**

| 参数名称     | 参数类型 | 必选 | 描述                                                        |
| ------------ | -------- | ---- | ----------------------------------------------------------- |
| node_version | string   | 是   | Agent 或 Proxy 版本，不能为空；当前仅可保存，不能执行或预览 |

**type 为 project_plugin_config_template_to_hosts 时，param 结构：**

当前仅可保存，不能执行或预览；不要将其视为已经支持的配置投射能力。

| 参数名称              | 参数类型 | 必选 | 描述                                                                  |
| --------------------- | -------- | ---- | --------------------------------------------------------------------- |
| plugin_name           | string   | 是   | 插件名称，不能为空                                                    |
| config_files_detail   | array    | 是   | 必须恰好包含一个非空配置条目，且 template_name 不能为空；字段结构同上 |
| custom_config_context | object   | 否   | 自定义配置上下文                                                      |

#### scopes[n]

部署范围定义了策略应用的目标范围。

| 参数名称 | 参数类型 | 必选 | 描述                                                                              |
| -------- | -------- | ---- | --------------------------------------------------------------------------------- |
| type     | string   | 是   | 范围类型（枚举值：topo、service_template、set_template、instance、dynamic_group） |
| scope    | object   | 是   | 范围详情，结构根据type字段而定                                                    |

**type 为 topo 时，scope 结构：**

根据拓扑路径指定目标范围。

| 参数名称    | 参数类型 | 必选 | 描述                                       |
| ----------- | -------- | ---- | ------------------------------------------ |
| granularity | string   | 是   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id   | int64    | 是   | 业务ID                                     |
| filter      | object   | 否   | 目标过滤器                                 |
| paths       | array    | 是   | 拓扑路径列表                               |

**paths[n] 结构：**

| 参数名称     | 参数类型 | 必选 | 描述       |
| ------------ | -------- | ---- | ---------- |
| topo_obj_id  | string   | 是   | 拓扑对象ID |
| topo_inst_id | int64    | 是   | 拓扑实例ID |

**type 为 service_template 时，scope 结构：**

根据服务模板指定目标范围。

| 参数名称             | 参数类型    | 必选 | 描述                                       |
| -------------------- | ----------- | ---- | ------------------------------------------ |
| granularity          | string      | 是   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id            | int64       | 是   | 业务ID                                     |
| filter               | object      | 否   | 目标过滤器                                 |
| service_template_ids | int64 array | 否   | 服务模板ID列表                             |
| module_ids           | int64 array | 否   | 模块ID列表                                 |

**type 为 set_template 时，scope 结构：**

根据集群模板指定目标范围。

| 参数名称         | 参数类型    | 必选 | 描述                                       |
| ---------------- | ----------- | ---- | ------------------------------------------ |
| granularity      | string      | 是   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id        | int64       | 是   | 业务ID                                     |
| filter           | object      | 否   | 目标过滤器                                 |
| set_template_ids | int64 array | 否   | 集群模板ID列表                             |
| set_ids          | int64 array | 否   | 集群ID列表                                 |

**type 为 instance 时，scope 结构：**

根据实例ID直接指定目标范围。

| 参数名称     | 参数类型    | 必选 | 描述                                       |
| ------------ | ----------- | ---- | ------------------------------------------ |
| granularity  | string      | 是   | 目标粒度（枚举值：host、service_instance） |
| bk_biz_id    | int64       | 是   | 业务ID                                     |
| filter       | object      | 否   | 目标过滤器                                 |
| instance_ids | int64 array | 是   | 实例ID列表（host_id或service_instance_id） |

**type 为 dynamic_group 时，scope 结构：**

根据动态分组指定目标范围。注意：dynamic_group 类型仅支持 host 粒度。

| 参数名称          | 参数类型     | 必选 | 描述                     |
| ----------------- | ------------ | ---- | ------------------------ |
| granularity       | string       | 是   | 目标粒度（仅支持：host） |
| bk_biz_id         | int64        | 是   | 业务ID                   |
| filter            | object       | 否   | 目标过滤器               |
| dynamic_group_ids | string array | 是   | 动态分组ID列表           |

### 调用示例

#### 示例1：使用拓扑路径（topo）指定范围

创建一个部署策略，用于在整个业务的所有主机上部署监控采集插件。

```json
{
  "name": "生产环境监控插件部署策略",
  "description": "用于生产环境统一部署监控采集插件",
  "enabled": true,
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
  ]
}
```

#### 示例2：使用服务模板（service_template）指定范围

创建一个部署策略，用于在指定服务模板下的所有服务实例上部署插件。

```json
{
  "name": "Web服务监控插件部署策略",
  "description": "针对Web服务模板下的所有服务实例部署监控插件",
  "enabled": true,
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
      "type": "service_template",
      "scope": {
        "granularity": "service_instance",
        "bk_biz_id": 100,
        "filter": {},
        "service_template_ids": [1001, 1002]
      }
    }
  ]
}
```

#### 示例3：使用集群模板（set_template）指定范围

创建一个部署策略，用于在指定集群模板下的所有主机上部署插件。

```json
{
  "name": "测试集群监控插件部署策略",
  "description": "针对测试集群模板下的所有主机部署监控插件",
  "enabled": true,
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
      "type": "set_template",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "set_template_ids": [2001, 2002]
      }
    }
  ]
}
```

#### 示例4：使用实例ID（instance）直接指定范围

创建一个部署策略，用于在指定的主机列表上部署插件。

```json
{
  "name": "特定主机监控插件部署策略",
  "description": "针对指定主机列表部署监控插件",
  "enabled": true,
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
      "type": "instance",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "instance_ids": [10001, 10002, 10003]
      }
    }
  ]
}
```

#### 示例5：使用动态分组（dynamic_group）指定范围

创建一个部署策略，用于在动态分组中的所有主机上部署插件。

```json
{
  "name": "动态分组监控插件部署策略",
  "description": "针对动态分组中的主机部署监控插件",
  "enabled": true,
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
      "type": "dynamic_group",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "dynamic_group_ids": ["group-abc123", "group-def456"]
      }
    }
  ]
}
```

#### 示例6：将来源目标投射到指定主机部署插件包

以下使用服务实例作为配置来源，在主机 30001、30002 上部署对应的插件实例。

```json
{
  "name": "远程采集插件部署策略",
  "enabled": true,
  "specs": [
    {
      "type": "project_plugin_pkg_to_hosts",
      "param": {
        "plugin_pkg_name": "bkmonitorbeat",
        "version": "3.60.3066",
        "placement_host_ids": [30001, 30002],
        "custom_config_context": { "interval": 60 }
      }
    }
  ],
  "scopes": [
    {
      "type": "instance",
      "scope": {
        "granularity": "service_instance",
        "bk_biz_id": 100,
        "instance_ids": [1001, 1002]
      }
    }
  ]
}
```

#### 示例7：声明插件子配置模板

目标插件及 `collector.conf` 模板应已存在。本例声明子配置，不会安装插件；策略 ID 确定后，配置名称自动生成为 `collector_deploy_<策略ID>.conf`。

```json
{
  "name": "插件子配置模板策略",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin_sub_config_template",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "config_files_detail": [
          { "template_name": "collector.conf", "is_main_config": false }
        ],
        "custom_config_context": { "interval": 60 }
      }
    }
  ],
  "scopes": [
    {
      "type": "instance",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "instance_ids": [10001]
      }
    }
  ]
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "deploy_policy_id": 1001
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

| 参数名称         | 参数类型 | 描述                 |
| ---------------- | -------- | -------------------- |
| deploy_policy_id | int64    | 创建成功的部署策略ID |
