### 描述

- 该接口提供版本：v3.0.1+
- 版本变更：`v3.0.1-alpha.83+` 支持保存 ensure_absent；`v3.0.1-alpha.107+` 支持四种 Spec 的反向清理执行。
- 该接口所需权限：system_access（系统访问）
- 该接口功能描述：更新部署策略。

更新仅保存字段，不触发执行。`ensure_absent: false` 表示正向部署，`true` 表示清理当前策略拥有的产物；保存后需调用[执行接口](DeployPolicySvc_Execute.md)启动对应方向的任务。

反向清理支持 `specify_plugin_pkg`、`project_plugin_pkg_to_hosts`、`specify_plugin_sub_config`、`specify_plugin_sub_config_template`。插件按策略归属和插件包名称查找，子配置按策略归属和插件名称查找；不按当前 `scopes`、`placement_host_ids` 或版本过滤，可能清理当前范围外的策略自有产物。不要先替换原插件包名或插件名再尝试清理旧产物，也不要配置同一产物的相反方向策略；跨方向冲突仲裁尚不支持。详见[执行语义与限制](DeployPolicySvc_Execute.md)。

### URL

POST /api/v3/deploy_policy/update

### 输入参数

| 参数名称        | 参数类型 | 必选 | 描述                 |
| --------------- | -------- | ---- | -------------------- |
| deploy_policies | array    | 是   | 待更新的部署策略列表 |
| fields          | object   | 是   | 指定需要更新的字段   |

#### deploy_policies[n]

| 参数名称         | 参数类型 | 必选 | 描述                                                        |
| ---------------- | -------- | ---- | ----------------------------------------------------------- |
| deploy_policy_id | int64    | 是   | 部署策略ID                                                  |
| dsu_id           | int64    | 否   | DSU ID                                                      |
| meta             | object   | 否   | 部署策略元信息                                              |
| specs            | array    | 否   | 部署规范列表                                                |
| scopes           | array    | 否   | 部署范围列表                                                |
| operator         | string   | 否   | 服务端更新为当前认证用户；请求值不能用于指定任意操作人      |
| enabled          | bool     | 否   | 是否启用                                                    |
| ensure_absent    | bool     | 否   | 期望状态方向：false 为正向意图（默认），true 为不存在意图。 |

#### deploy_policies[n].meta

| 参数名称    | 参数类型 | 必选 | 描述         |
| ----------- | -------- | ---- | ------------ |
| name        | string   | 否   | 部署策略名称 |
| description | string   | 否   | 部署策略描述 |

#### deploy_policies[n].specs[n]

仅当 `fields.specs` 为 `true` 时检查重复部署声明。同一策略内，`specify_plugin` 中的 `plugin_name` 不得重复。`specify_plugin_pkg` 和 `project_plugin_pkg_to_hosts` 中的 `plugin_pkg_name` 合并判重，即使执行机不同也不能重复声明同一包。纯配置 spec 不参与判重。批量更新时，不同策略之间不做此项判重。

部署规范定义了期望的最终状态。参数结构和当前执行支持范围见[创建部署策略](DeployPolicySvc_Create.md)；反向清理仅支持本页列出的四种类型。

| 参数名称 | 参数类型 | 必选 | 描述                                                                                                                                                                                                            |
| -------- | -------- | ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type     | string   | 是   | 规范类型：specify_agent、specify_proxy、specify_plugin、specify_plugin_pkg、project_plugin_pkg_to_hosts、project_plugin_config_template_to_hosts、specify_plugin_sub_config、specify_plugin_sub_config_template |
| param    | object   | 是   | 规范参数，结构根据type字段而定                                                                                                                                                                                  |

#### deploy_policies[n].scopes[n]

部署范围定义了策略应用的目标范围。结构说明参见"创建部署策略"接口文档。

| 参数名称 | 参数类型 | 必选 | 描述                                                                              |
| -------- | -------- | ---- | --------------------------------------------------------------------------------- |
| type     | string   | 是   | 范围类型（枚举值：topo、service_template、set_template、instance、dynamic_group） |
| scope    | object   | 是   | 范围详情，结构根据type字段而定                                                    |

#### fields

指定需要更新的字段。五个掩码均可省略（默认 false），但至少一项必须为 true；只有设置为 true 的字段才会更新，并作用于全部策略条目。选中的 meta、specs、scopes 是整体替换，不是嵌套字段合并；未提交的选中字段按空值或默认值写入。dsu_id 不在更新掩码中，不能通过本接口修改；operator 由服务端更新为当前认证用户，不能通过请求值任意指定。

| 参数名称      | 参数类型 | 必选 | 描述                                               |
| ------------- | -------- | ---- | -------------------------------------------------- |
| meta          | bool     | 否   | 是否更新元信息（name、description）                |
| scopes        | bool     | 否   | 是否更新部署范围                                   |
| specs         | bool     | 否   | 是否更新部署规范                                   |
| enabled       | bool     | 否   | 是否更新启用状态                                   |
| ensure_absent | bool     | 否   | ensure_absent 更新掩码，对所有策略条目按下表生效。 |

| fields.ensure_absent | 条目 ensure_absent | 结果       |
| -------------------- | ------------------ | ---------- |
| 省略或 false         | 任意值或省略       | 保留原值   |
| true                 | true               | 保存 true  |
| true                 | false 或省略       | 保存 false |

### 调用示例

#### 示例1：更新部署策略的名称和描述

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "meta": {
        "name": "生产环境监控插件部署策略v2",
        "description": "用于生产环境统一部署 bkmonitorbeat 3.60.3066"
      }
    }
  ],
  "fields": {
    "meta": true,
    "scopes": false,
    "specs": false,
    "enabled": false
  }
}
```

#### 示例2：更新部署策略的启用状态

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "enabled": false
    }
  ],
  "fields": {
    "meta": false,
    "scopes": false,
    "specs": false,
    "enabled": true
  }
}
```

#### 示例3：更新部署策略的规范

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "specs": [
        {
          "type": "specify_plugin",
          "param": {
            "plugin_name": "bkmonitorbeat",
            "version": "3.60.3066"
          }
        }
      ]
    }
  ],
  "fields": {
    "meta": false,
    "scopes": false,
    "specs": true,
    "enabled": false
  }
}
```

#### 示例4：将策略切换为反向清理（本次调用不执行）

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "ensure_absent": true
    }
  ],
  "fields": {
    "ensure_absent": true
  }
}
```

此例假定策略 1001 已使用支持反向清理的 Spec，例如 `specify_plugin_pkg`。保存后调用执行接口才会启动清理。恢复正向意图时，将条目值设为 `false`，同时保持 `fields.ensure_absent: true`。

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": null
}
```

### 响应参数说明

| 参数名称   | 参数类型 | 描述                                            |
| ---------- | -------- | ----------------------------------------------- |
| code       | int32    | 状态码，0表示成功                               |
| message    | string   | 请求信息                                        |
| request_id | string   | 请求ID                                          |
| error      | object   | 错误信息（成功时为空）                          |
| data       | null     | 无响应数据；更新不返回策略 ID 或执行 trigger ID |
