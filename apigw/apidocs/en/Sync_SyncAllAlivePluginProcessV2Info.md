### Description

- API Version: v3.0.1-alpha.141+.
- Required Permissions: Both system_access (System Access) and platform_manage (Platform Management). The platform resource type is `platform_resource`, and the resource ID is `scheduler_workflow` (Scheduled Workflow Management).
- Function: Trigger synchronization of alive V2 compatible plugin process information for all hosts.

### URL

POST /api/v3/sync/gse/plugin/process_v2/info/alive/all

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| --- | --- | --- | --- |
| tenant_id | string | Yes | Target tenant ID. Must not be empty. |

- Authorization uses the caller's tenant and user identity. The request body field `tenant_id` selects only the tenant in which the task runs and does not change the user identity.
- Single-tenant mode: Both the caller and target tenants must be `default`.
- Multi-tenant mode: Only the `system` tenant can call this API. The target tenant must exist and be enabled in the local Node Manager tenant directory.

### Usage Notes

- This interface reuses the generator of the scheduled workflow `scheduled_sync_alive_plugin_process_v2_info`: it scans the hosts of the target tenant whose agent ID is not empty, creates synchronization tasks in batches of at most 1,000 hosts, and applies the concurrency configured by `oper_sync_alive_plugin_process_info_max_concurrency_num` (default 100).
- Each synchronization task only handles the `process_v2` records whose status is `running`, plus the records whose status is `unknown` and `auto_start` is enabled, within its host batch. For online agents the real process information is queried from GSE in the `nodeman` namespace and the results confirmed by GSE are written back; processes whose query fails or that GSE does not report keep their recorded status. For offline agents those processes are marked `unknown`.
- This interface only covers node manager V2 compatible plugin processes; use `Sync_SyncAllAlivePluginProcessInfo` for V3 plugin processes. Processes recorded as `stopped` are synchronized by `scheduled_sync_stopped_plugin_process_v2_info`.
- A successful response only means the workflow was created and activated, not that the synchronization finished; check the workflow execution record for the result.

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
