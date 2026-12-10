### Description

- API Version: v3.0.1-alpha.135+
- Required Permission: system_access (System Access).
- Function: Import an external plugin V2 package from a download URL. The interface launches an asynchronous import workflow (download and upload the external V2 package, publish the package, update package visibility) and returns a workflow ID, which can be used to query the import result via the PackageImportResult API.

### URL

POST /api/v3/package/workflow/import/v2/external_plugin

### Request Parameters

| Parameter        | Type   | Required | Description                                                                                                                                                                                                                        |
| ---------------- | ------ | -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| filename         | string | Yes      | External plugin V2 package file name                                                                                                                                                                                               |
| download_url     | string | Yes      | External plugin V2 package download URL                                                                                                                                                                                            |
| md5              | string | Yes      | MD5 checksum of the external plugin V2 package file                                                                                                                                                                                |
| is_shared        | bool   | No       | Whether to publish the package as shared. Defaults to `false`. Only takes effect for requests from the `system` tenant; ignored for other tenants.                                                                                 |
| sync_immediately | bool   | No       | Whether to sync shared releases immediately after import and publication. Defaults to `false`, leaving synchronization to the scheduled task. Only takes effect when the `system` tenant sets `is_shared=true`; ignored otherwise. |

Immediate synchronization runs within the asynchronous import workflow and syncs all shared releases from the system tenant to other enabled tenants. A successful response only means that the workflow has started. A synchronization failure causes the workflow to fail but does not prevent synchronization attempts for other tenants.

### Request Example

```json
{
  "filename": "external_plugin-1.0.0.tgz",
  "download_url": "https://example.com/packages/external_plugin-1.0.0.tgz",
  "md5": "5d41402abc4b2a76b9719d911017c592",
  "is_shared": true,
  "sync_immediately": true
}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "workflow_id": "workflow-abc123def456"
  }
}
```

### Response Parameters

| Parameter  | Type   | Description                          |
| ---------- | ------ | ------------------------------------ |
| code       | int32  | Status code, 0 for success           |
| message    | string | Response message                     |
| request_id | string | Request ID                           |
| error      | object | Error information (empty on success) |
| data       | object | Response data                        |

#### data

| Parameter   | Type   | Description                                                                         |
| ----------- | ------ | ----------------------------------------------------------------------------------- |
| workflow_id | string | Workflow ID, can be used to query the import result via the PackageImportResult API |

> Whether the import is finally complete needs to be determined by reading the workflow status via the PackageImportResult API; through the `workflow_id`, the execution of the `package_external_plugin_v2_import` operation can be observed in the response `data.operations[]`, which contains the execution logs of five actions: `package_import_external_plugin_v2_pkg_fetch_and_upload` / `package_publish_external_plugin_v2_pkg` / `package_release_plugin_enable` / `package_release_plugin_hidden` / `package_sync_shared_releases`. The final action skips synchronization when the immediate synchronization conditions are not met.
