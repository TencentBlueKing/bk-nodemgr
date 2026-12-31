### 描述

- 该接口提供版本：v3.0.1-alpha.141+。
- 该接口所需权限：system_access（系统访问）、platform_manage（平台管理），两者均须满足。平台管理资源类型为 `platform_resource`，资源 ID 为 `scheduler_workflow`（定时任务调度）。
- 该接口功能描述：异步触发目标租户指定主机的插件进程状态过期检查，将过期状态修正为 `unknown`。

### 行为说明

- 以纠正任务执行时的时间为基准，进程最后同步时间早于 48 小时前时，将状态设为 `unknown`；恰好等于截止时间的记录不处理。
- 最后同步时间缺失、为 `null` 或为零时间的记录也会被处理。
- 仅修改进程状态，保留最后同步时间、自动托管标志、PID、版本和 Agent ID 等其他进程信息。
- 该接口依据已有同步时间纠正记录，不调用 GSE 查询实际进程状态，也不执行启动、停止或取消托管操作。
- 返回成功表示异步任务已创建并激活，不代表全部进程状态已完成更新。

### URL

POST /api/v3/sync/gse/plugin/process/correct_unknown_status

### 输入参数

| 参数名称 | 参数类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| tenant_id | string | 是 | 目标租户 ID，不可为空 |
| host_ids | int64 array | 是 | 目标租户内的主机 ID 列表，至少包含一个主机 ID |

- 按调用方租户和用户身份鉴权。请求体中的 `tenant_id` 仅指定任务执行的目标租户，不改变用户身份。
- 单租户模式：调用方和目标租户都必须是 `default`。
- 多租户模式：仅 `system` 租户可调用，目标租户必须在节点管理本地租户目录中存在且已启用。

### 调用示例

```json
{
  "tenant_id": "default",
  "host_ids": [
    101,
    102
  ]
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

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| code | int32 | 状态码，0 表示成功触发任务 |
| message | string | 请求信息 |
| request_id | string | 请求 ID |
| error | object | 错误信息，成功时为空 |
| permission | object | 权限信息 |
| data | object | 响应数据 |

#### data

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| trigger_id | string | 本次异步纠正任务的触发 ID |

### 变更历史

| 版本号 | 作用域 | 变更对象 | 变化动作 | 说明 |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | 入参 | `tenant_id` | 新增 | 必须在请求体中指定目标租户 ID，不再默认使用调用方租户 |
| v3.0.1-alpha.141+ | 行为 | 租户限制 | 修改 | 单租户仅允许 `default` 调用并以自身为目标；多租户仅允许 `system` 调用，目标须在本地租户目录中存在且已启用 |
