### 描述

- 该接口提供版本：v3.0.1-alpha.141+。
- 该接口所需权限：system_access（系统访问）、platform_manage（平台管理），两者均须满足。平台管理资源类型为 `platform_resource`，资源 ID 为 `scheduler_workflow`（定时任务调度）。
- 该接口功能描述：触发同步全部主机的 V2 兼容插件存活进程信息。

### URL

POST /api/v3/sync/gse/plugin/process_v2/info/alive/all

### 输入参数

| 参数名称 | 参数类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| tenant_id | string | 是 | 目标租户 ID，不可为空 |

- 按调用方租户和用户身份鉴权。请求体中的 `tenant_id` 仅指定任务执行的目标租户，不改变用户身份。
- 单租户模式：调用方和目标租户都必须是 `default`。
- 多租户模式：仅 `system` 租户可调用，目标租户必须在节点管理本地租户目录中存在且已启用。

### 使用说明

- 由定时工作流 `scheduled_sync_alive_plugin_process_v2_info` 使用同一个生成动作：先扫描目标租户下 Agent 不为空的主机，按批（每批最多 1000 台）生成同步任务，并发度由全局配置 `oper_sync_alive_plugin_process_info_max_concurrency_num`（默认 100）控制。
- 每个同步任务只处理一批主机中状态为 `running` 的 `process_v2` 记录，以及状态为 `unknown` 且自启（`auto_start`）的记录：Agent 在线时向 GSE 的 `nodeman` 命名空间查询真实信息，以 GSE 确认的结果回写，查询失败或 GSE 未上报的进程保留本地记录状态；Agent 离线时标记为 `unknown`。
- 该接口只覆盖节点管理 V2 兼容插件进程；V3 插件进程请使用 `Sync_SyncAllAlivePluginProcessInfo`。已记录为 `stopped` 的进程由 `scheduled_sync_stopped_plugin_process_v2_info` 同步。
- 接口成功仅表示工作流已创建并激活，不代表同步已完成；同步结果需查看工作流执行记录。

### 调用示例

```json
{
  "tenant_id": "default"
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "error": null,
  "permission": null,
  "data": {
    "trigger_id": "trigger-001"
  }
}
```

### 响应参数说明

| 参数名称   | 参数类型 | 描述                             |
| ---------- | -------- | -------------------------------- |
| code       | int32    | 状态码，0 表示工作流已创建并激活 |
| message    | string   | 请求信息                         |
| request_id | string   | 请求 ID                          |
| error      | object   | 错误信息，成功时为空             |
| permission | object   | 权限信息                         |
| data       | object   | 响应数据                         |

#### data

| 参数名称   | 参数类型 | 描述                                  |
| ---------- | -------- | ------------------------------------- |
| trigger_id | string   | 触发 ID（trigger ID），不表示执行结果 |

### 变更历史

| 版本号 | 作用域 | 变更对象 | 变化动作 | 说明 |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | 入参 | `tenant_id` | 新增 | 必须在请求体中指定目标租户 ID，不再默认使用调用方租户 |
| v3.0.1-alpha.141+ | 行为 | 租户限制 | 修改 | 单租户仅允许 `default` 调用并以自身为目标；多租户仅允许 `system` 调用，目标须在本地租户目录中存在且已启用 |
