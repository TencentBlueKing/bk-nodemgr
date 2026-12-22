### Description

- API Version: v3.0.1-alpha.141+.
- Required Permissions: Both system_access (System Access) and platform_manage (Platform Management). The platform resource type is `platform_resource`, and the resource ID is `scheduler_workflow` (Scheduled Workflow Management).
- Function: Start a one-time workflow to synchronize shared releases from the system tenant to the target tenant.

### URL

POST /api/v3/sync/release/shared

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| --- | --- | --- | --- |
| tenant_id | string | Yes | Target tenant ID. Must not be empty. |

- Authorization uses the caller's tenant and user identity. The request body field `tenant_id` selects only the tenant in which the task runs and does not change the user identity.
- Single-tenant mode: Both the caller and target tenants must be `default`.
- Multi-tenant mode: Only the `system` tenant can call this API. The target tenant must exist and be enabled in the local Node Manager tenant directory.
- The `system` tenant is the source of the shared releases and cannot be the target tenant.

### Usage Notes

- Synchronization covers Cert, BinTool, PluginBinTool, Agent, Proxy, and Plugin releases marked as shared in the system tenant.
- A successful response means the workflow has been created and activated; shared release synchronization may still be running.

### Request Example

```json
{
  "tenant_id": "default"
}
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

### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | Input | `tenant_id` | Added | The request body must specify the target tenant ID. It no longer defaults to the caller's tenant. |
| v3.0.1-alpha.141+ | Behavior | Tenant restrictions | Modified | In single-tenant mode, only `default` can call this API and must target itself. In multi-tenant mode, only `system` can call this API, and the target must exist and be enabled in the local tenant directory. The target cannot be `system`. |
