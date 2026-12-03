### 描述

- 该接口提供版本：v3.0.1+
- 版本变更：`v3.0.1-alpha.84+` 返回父 `workflow_id`，不再返回 trigger ID。
- 该接口所需权限：system_access（系统访问）；保留现有身份认证和租户隔离。
- 该接口功能描述：异步执行部署策略，返回被请求策略本次执行的 workflow ID。

### URL

POST /api/v3/deploy_policy/execute

### 输入参数

| 参数名称         | 参数类型 | 必选 | 描述                                                                 |
| ---------------- | -------- | ---- | -------------------------------------------------------------------- |
| deploy_policy_id | int64    | 是   | 当前租户内已启用的部署策略 ID，必须非负；0 是具体 ID，不表示全部策略 |

### 调用示例

```json
{
  "deploy_policy_id": 1001
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "workflow_id": "workflow-abc123def456"
  }
}
```

### 响应参数说明

| 参数名称   | 参数类型 | 描述                         |
| ---------- | -------- | ---------------------------- |
| code       | int32    | 状态码，0表示成功            |
| message    | string   | 请求信息                     |
| request_id | string   | 请求ID                       |
| error      | object   | 错误信息（成功时为空）       |
| permission | object   | 权限信息（无权限错误时为空） |
| data       | object   | 响应数据                     |

#### data

| 参数名称    | 参数类型 | 描述                                                                                                                            |
| ----------- | -------- | ------------------------------------------------------------------------------------------------------------------------------- |
| workflow_id | string   | 被请求策略本次执行的父 workflow ID，作为 `exact_include_conditions.workflow_id` 调用 `POST /api/v3/deploy_policy/workflow/list` |

### 执行语义与限制

#### 策略方向

- `ensure_absent` 取自已保存的策略，不是 execute 请求参数。`false` 进行正向部署；`true` 清理该策略拥有的产物。反向清理自 `v3.0.1-alpha.107+` 支持。
- 正向执行支持 `specify_plugin`、`specify_plugin_pkg`、`project_plugin_pkg_to_hosts`、`specify_plugin_sub_config`、`specify_plugin_sub_config_template`；其余可保存的类型尚不支持执行，计算时返回错误。参数结构见[创建接口](DeployPolicySvc_Create.md)。

| ensure_absent=true 的 Spec                                    | 清理范围                                                                        |
| ------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| specify_plugin_pkg、project_plugin_pkg_to_hosts               | 按当前策略归属及 plugin_pkg_name 查找实际插件并卸载，使用已记录的插件名称和主机 |
| specify_plugin_sub_config、specify_plugin_sub_config_template | 按当前策略归属及 plugin_name 查找并删除子配置，不删除主配置或卸载插件           |
| 其他类型                                                      | 计算失败，不会忽略方向继续正向部署                                              |

- 清理不按当前 `scopes`、`placement_host_ids`、Spec 版本或进程运行状态筛选，因此可以覆盖旧范围、旧部署主机上的策略自有产物。其他策略或非本策略拥有的产物不属于清理范围。
- 子配置清理使用已记录的配置列表，不要求本次 Spec 再列出原配置文件。查不到清理目标主机时整次计算失败；即使生成清理任务，实际删除子配置仍依赖运行中的插件，不能保证已停止或不存在的插件对应配置一定被删除。
- 正向与反向独立计算，尚无跨方向冲突仲裁；不要对同一产物配置相反方向的策略。同一策略重复命中的产物只生成一份清理任务。

#### 异步执行

- 每次 execute 都产生新的执行身份；同一策略的连续或并发执行不共用 workflow ID。
- discovery 仍可能关联执行其他策略。每个参与策略建立自己的执行记录；本接口只返回被请求策略的 workflow ID。
- node/plugin 子 workflow 按策略和动作分组，不在不同策略间共享；不保证关联策略之间严格串行。
- dispatch action 不自动重试；重复 execute 会创建新的执行，本接口不提供幂等键或全面防重复发起保证。
- 参数无效、策略不存在、策略未启用或启动失败仍返回接口错误。成功响应只确认已发起，不表示子流程已结束或机器已收敛。
- 调用方通过[执行记录列表](DeployPolicySvc_WorkflowList.md)按父 workflow ID 轮询。父状态只表示 dispatch，不聚合子流程结果；需要确认部署完成时，应通过现有子流程 API 检查关联的子流程。
- execute 只返回 `workflow_id`，不提供 `trigger_id` 别名；没有公开的部署策略 workflow retry 或 terminate API。节点管理不自动触发下一策略。
