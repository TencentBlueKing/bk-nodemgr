### Description

- API Version: v3.0.1-alpha.141+.
- Required Permissions: Both system_access (System Access) and platform_manage (Platform Management). The platform resource type is `platform_resource`, and the resource ID is `scheduler_workflow` (Scheduled Workflow Management).
- Function: Trigger synchronization of stopped plugin process information for specified hosts.

### URL

POST /api/v3/sync/gse/plugin/process/info/stopped

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| --- | --- | --- | --- |
| tenant_id | string | Yes | Target tenant ID. Must not be empty. |
| host_ids | int64 array | Yes | List of host IDs in the target tenant. At least one host ID is required. |

- Authorization uses the caller's tenant and user identity. The request body field `tenant_id` selects only the tenant in which the task runs and does not change the user identity.
- Single-tenant mode: Both the caller and target tenants must be `default`.
- Multi-tenant mode: Only the `system` tenant can call this API. The target tenant must exist and be enabled in the local Node Manager tenant directory.

### Usage Notes

- This interface synchronizes plugin processes whose local record status is `stopped`, complementing the alive process synchronization (`Sync_SyncAlivePluginProcessInfo`).
- For hosts whose agent is online, the real process information is queried from GSE and written back to the local record. Processes that GSE no longer reports are marked `unknown`.
- For hosts whose agent is offline, GSE cannot be queried, so those processes are also marked `unknown`; the local `stopped` record is not kept.
- A successful response only means the workflow was created and activated, not that the synchronization finished; check the workflow execution record for the result.

### Request Example

```json
{
  "tenant_id": "default",
  "host_ids": [1]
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

| Parameter Name | Parameter Type | Description                                                 |
| -------------- | -------------- | ----------------------------------------------------------- |
| code           | int32          | Status code, 0 means the workflow was created and activated |
| message        | string         | Request message                                             |
| request_id     | string         | Request ID                                                  |
| error          | object         | Error information, empty on success                         |
| permission     | object         | Permission information                                      |
| data           | object         | Response data                                               |

#### data

| Parameter Name | Parameter Type | Description                                          |
| -------------- | -------------- | ---------------------------------------------------- |
| trigger_id     | string         | Trigger ID of the workflow, not the execution result |

### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.141+ | Input | `tenant_id` | Added | The request body must specify the target tenant ID. It no longer defaults to the caller's tenant. |
| v3.0.1-alpha.141+ | Behavior | Tenant restrictions | Modified | In single-tenant mode, only `default` can call this API and must target itself. In multi-tenant mode, only `system` can call this API, and the target must exist and be enabled in the local tenant directory. |
