### Description

- API Version: v3.0.1-alpha.141+.
- Required Permissions: Both system_access (System Access) and platform_manage (Platform Management). The platform resource type is `platform_resource`, and the resource ID is `scheduler_workflow` (Scheduled Workflow Management).
- Function: Asynchronously check plugin process status expiry for the specified hosts in the target tenant and mark expired statuses as `unknown`.

### Behavior

- Using the time when the correction task executes, mark a process as `unknown` if its last synchronization time is more than 48 hours old. Records exactly at the cutoff are excluded.
- Records with a missing, `null`, or zero last synchronization time are also processed.
- Update only the process status. Preserve the last synchronization time, automatic supervision flag, PID, version, Agent ID, and other process information.
- This API corrects stored records based on their synchronization times. It does not query GSE for actual process status or start, stop, or remove processes from supervision.
- A successful response means the asynchronous task has been created and activated, not that all process statuses have been updated.

### URL

POST /api/v3/sync/gse/plugin/process/correct_unknown_status

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| --- | --- | --- | --- |
| tenant_id | string | Yes | Target tenant ID. Must not be empty. |
| host_ids | int64 array | Yes | List of host IDs in the target tenant. At least one host ID is required. |

- Authorization uses the caller's tenant and user identity. The request body field `tenant_id` selects only the tenant in which the task runs and does not change the user identity.
- Single-tenant mode: Both the caller and target tenants must be `default`.
- Multi-tenant mode: Only the `system` tenant can call this API. The target tenant must exist and be enabled in the local Node Manager tenant directory.

### Request Example

```json
{
  "tenant_id": "default",
  "host_ids": [
    101,
    102
  ]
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
    "trigger_id": "trigger-001"
  }
}
```

### Response Parameters

| Parameter Name | Parameter Type | Description |
|---------------|----------------|-------------|
| code | int32 | Status code; 0 means the task was successfully triggered |
| message | string | Request message |
| request_id | string | Request ID |
| error | object | Error information, empty on success |
| permission | object | Permission information |
| data | object | Response data |

#### data

| Parameter Name | Parameter Type | Description |
|---------------|----------------|-------------|
| trigger_id | string | Trigger ID of this asynchronous correction task |

### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | Input | `tenant_id` | Added | The request body must specify the target tenant ID. It no longer defaults to the caller's tenant. |
| v3.0.1-alpha.141+ | Behavior | Tenant restrictions | Modified | In single-tenant mode, only `default` can call this API and must target itself. In multi-tenant mode, only `system` can call this API, and the target must exist and be enabled in the local tenant directory. |
