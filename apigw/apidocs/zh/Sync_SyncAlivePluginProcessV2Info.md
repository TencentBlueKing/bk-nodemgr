### 描述

- 该接口提供版本：v3.0.1-alpha.141+。
- 该接口所需权限：system_access（系统访问）、platform_manage（平台管理），两者均须满足。平台管理资源类型为 `platform_resource`，资源 ID 为 `scheduler_workflow`（定时任务调度）。
- 该接口功能描述：触发同步指定主机的 V2 兼容插件存活进程信息。

### URL

POST /api/v3/sync/gse/plugin/process_v2/info/alive

### 输入参数

| 参数名称 | 参数类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| tenant_id | string | 是 | 目标租户 ID，不可为空 |
| host_ids | int64 array | 是 | 目标租户内的主机 ID 列表，至少包含一个主机 ID |

- 按调用方租户和用户身份鉴权。请求体中的 `tenant_id` 仅指定任务执行的目标租户，不改变用户身份。
- 单租户模式：调用方和目标租户都必须是 `default`。
- 多租户模式：仅 `system` 租户可调用，目标租户必须在节点管理本地租户目录中存在且已启用。

### 使用说明

- 该接口只处理 `process_v2` 记录，即节点管理 V2 兼容插件的进程；V3 插件进程请使用 `Sync_SyncAlivePluginProcessInfo`。
- 同步范围是 `process_v2` 记录中状态为 `running` 的进程，以及状态为 `unknown` 且自启（`auto_start`）的进程；已记录为 `stopped` 的进程不在此接口范围内，由定时工作流 `scheduled_sync_stopped_plugin_process_v2_info` 同步。
- Agent 在线的主机：向 GSE 的 `nodeman` 命名空间查询这些进程的真实信息，以 GSE 确认的结果回写本地记录；查询失败或 GSE 未上报的进程保留本地记录状态，不会被标记为 `unknown`。
- Agent 离线的主机：这些进程被标记为 `unknown`。
- 接口成功仅表示工作流已创建并激活，不代表同步已完成；同步结果需查看工作流执行记录。

### 调用示例

```json
{
  "tenant_id": "default",
  "host_ids": [1]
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
