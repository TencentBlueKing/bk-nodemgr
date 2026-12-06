### Description

- API Version: v3.0.1-alpha.85+.
- Required Permission: system_access (System Access).
- Function: Start a one-time workflow to synchronize shared releases from the system tenant to the current tenant.

### URL

POST /api/v3/sync/release/shared

### Input Parameters

No business parameters. Submit an empty JSON object `{}`. The tenant ID and operator username are taken from the authenticated request context and must both be non-empty; do not pass them in the request body.

### Usage Notes

- No additional IAM action permission is required. API identity authentication is still required.
- The current tenant must not be system. Requests from the system tenant are rejected before a workflow is created.
- Synchronization covers Cert, BinTool, PluginBinTool, Agent, Proxy, and Plugin releases marked as shared in the system tenant.
- A successful response means the workflow has been created and activated; shared release synchronization may still be running.

### Request Example

```json
{}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "error": null,
  "permission": null,
  "data": {
    "trigger_id": "trig:6c0379fe82b44920a8c49508fb744d72"
  }
}
```

### Response Parameters

| Parameter Name | Parameter Type | Description |
|---------------|----------------|-------------|
| code | int32 | Status code; 0 means the workflow was created and activated successfully |
| message | string | Request message |
| request_id | string | Request ID |
| error | object | Error information, empty on success |
| permission | object | Permission information |
| data | object | Response data |

#### data

| Parameter Name | Parameter Type | Description |
|---------------|----------------|-------------|
| trigger_id | string | Trigger ID of the one-time workflow; this is not an execution result |
