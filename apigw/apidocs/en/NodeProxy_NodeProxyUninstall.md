### Description

- API Version: v3.0.1+.
- Version Changes: `v3.0.1-alpha.96+` added the `unbind_agent_id` parameter.
- Required Permission: system_access (System Access), proxy_operate (Operate Proxy).
- Function: Batch uninstall node Proxy.

### URL

POST /api/v3/node/proxy/uninstall

### Input Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| host | array | Yes | Host list, see host parameters below |
| unbind_agent_id | bool | No | Whether to unbind the host AgentID relation after successful uninstallation. Default false |

**host[n]**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| bk_host_id | int64 | Yes | Host ID |

### Call Example

```json
{
    "host": [
        {
            "bk_host_id": 1001
        }
    ],
    "unbind_agent_id": true
}
```

### Response Example

```json
{
    "code": 0,
    "message": "ok",
    "request_id": "abc123",
    "data": {
        "workflow_id": "wf-20240101-005"
    }
}
```

### Response Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| code | int32 | Status code, 0 means success |
| message | string | Request message |
| request_id | string | Request ID |
| error | object | Error info, null on success |
| data | object | Response data |

**data**

| Parameter | Type | Description |
|-----------|------|-------------|
| workflow_id | string | Workflow ID |

**error**

| Parameter | Type | Description |
|-----------|------|-------------|
| system | string | Error source system |
| message | string | Error message |
| details | array | Detailed error list |

**error.details[n]**

| Parameter | Type | Description |
|-----------|------|-------------|
| code | string | Error code |
| message | string | Error detail |
