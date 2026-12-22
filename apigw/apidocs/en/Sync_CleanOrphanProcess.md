### Description

- API Version: v3.0.1-alpha.141+.
- Required Permissions: Both system_access (System Access) and platform_manage (Platform Management). The platform resource type is `platform_resource`, and the resource ID is `scheduler_workflow` (Scheduled Workflow Management).
- Function: Trigger a one-off workflow that cleans the orphan process records whose host no longer exists.

### URL

POST /api/v3/sync/process/clean_orphan

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| --- | --- | --- | --- |
| tenant_id | string | Yes | Target tenant ID. Must not be empty. |

- Authorization uses the caller's tenant and user identity. The request body field `tenant_id` selects only the tenant in which the task runs and does not change the user identity.
- Single-tenant mode: Both the caller and target tenants must be `default`.
- Multi-tenant mode: Only the `system` tenant can call this API. The target tenant must exist and be enabled in the local Node Manager tenant directory.

### Usage Notes

- Candidates must have status `unknown` and a last process-info sync time older than 48 hours. Missing or null sync times are also treated as stale. No trusteeship filter is applied. The cleanup task first checks local host records, then queries CMDB only for hosts whose local records are soft deleted or missing. A process is deleted only when its host is also absent from CMDB. Processes are retained if the host exists locally or in CMDB. If either query fails, the current cleanup task fails without deleting any process records.
- The generator loads the matching candidates and creates cleanup tasks in batches of at most 500 processes, then activates the trigger after all tasks have been created. The tasks check host existence and delete orphan records individually through the existing process deletion path; they never ask GSE to stop or uninstall a process.
- A successful response only means the workflow was created and activated, not that the cleanup finished; check the workflow execution record for the result.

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
| code | int32 | Status code, 0 means the workflow was created and activated |
| message | string | Request message |
| request_id | string | Request ID |
| error | object | Error information, empty on success |
| permission | object | Permission information |
| data | object | Response data |

#### data

| Parameter Name | Parameter Type | Description |
|---------------|----------------|-------------|
| trigger_id | string | Trigger ID of the one-off workflow, not the execution result |

### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | Input | `tenant_id` | Added | The request body must specify the target tenant ID. It no longer defaults to the caller's tenant. |
| v3.0.1-alpha.141+ | Behavior | Tenant restrictions | Modified | In single-tenant mode, only `default` can call this API and must target itself. In multi-tenant mode, only `system` can call this API, and the target must exist and be enabled in the local tenant directory. |
