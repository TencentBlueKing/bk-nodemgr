### 描述

- 该接口提供版本：v3.0.0+。
- 版本变更：`v3.0.1-alpha.96+` 新增 `unbind_agent_id` 参数。
- 该接口所需权限：system_access（系统访问）、agent_operate（操作Agent）。
- 该接口功能描述：批量卸载节点Agent。

### URL

POST /api/v3/node/agent/uninstall

### 输入参数

| 参数名称 | 参数类型 | 必选 | 描述 |
|---------|----------|------|------|
| host | object array | 是 | 待卸载Agent的主机列表 |
| unbind_agent_id | bool | 否 | 是否在卸载成功后解绑主机的 AgentID 关系，默认 false |

#### host[n]

| 参数名称 | 参数类型 | 必选 | 描述 |
|---------|----------|------|------|
| bk_host_id | int64 | 是 | 主机ID |

### 调用示例

批量卸载两台主机的Agent，并在卸载成功后解绑主机的 AgentID 关系。

```json
{
  "host": [
    {
      "bk_host_id": 1001
    },
    {
      "bk_host_id": 1002
    }
  ],
  "unbind_agent_id": true
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-1234567890",
  "data": {
    "workflow_id": "workflow-abc123def456"
  }
}
```

### 响应参数说明

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| code | int32 | 状态码，0表示成功 |
| message | string | 请求信息 |
| request_id | string | 请求ID |
| error | object | 错误信息，成功时为null |
| data | object | 响应数据 |

#### data

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| workflow_id | string | 工作流ID，可用于查询卸载任务状态 |

#### error

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| system | string | 错误系统标识 |
| message | string | 错误消息 |
| details | array | 错误详情列表 |

#### error.details[n]

| 参数名称 | 参数类型 | 描述 |
|---------|----------|------|
| code | string | 错误代码 |
| message | string | 错误消息 |
