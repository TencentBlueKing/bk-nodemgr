### Description

- API Version: v3.0.1-alpha.132+.
- Required Permission: system_access (System Access), plugin_operate (Operate Plugin).
- Function: Install the same plugin on multiple hosts using shared version selection, render context, and process configuration.
- This Backend endpoint uses user-state authentication and requires both application and user authentication.

### URL

POST /api/v3/open/plugin/install_uniform

### Input Parameters

| Parameter Name | Parameter Type | Required | Description |
| -------------- | -------------- | -------- | ----------- |
| bk_host_id | int64 array | Yes | Nonempty list of target host IDs; all IDs must be positive integers |
| plugin_name | string | Yes | Plugin to install on all target hosts |
| version | string | No | Shared version selection; when omitted or empty, the current default release is selected for each host platform |
| custom_config_context | object | No | Shared configuration render context; reserved top-level keys are forbidden |
| custom_spec | object | No | Shared process resource and monitoring policies; replaces defaults and matched configuration policies in full |

#### custom_spec

| Parameter Name | Parameter Type | Required | Description               |
| -------------- | -------------- | -------- | ------------------------- |
| resource       | object         | No       | Process resource limits   |
| monitor_policy | object         | No       | Process monitoring policy |

#### custom_spec.resource

| Parameter Name    | Parameter Type | Required | Description                    |
| ----------------- | -------------- | -------- | ------------------------------ |
| cpu_limit_percent | double         | No       | CPU usage limit, in percent    |
| mem_limit_percent | double         | No       | Memory usage limit, in percent |

#### custom_spec.monitor_policy

| Parameter Name          | Parameter Type | Required | Description                                                           |
| ----------------------- | -------------- | -------- | --------------------------------------------------------------------- |
| restart_type            | string         | No       | Restart mode: `auto` (automatic restart) or `manual` (manual restart) |
| start_check_seconds     | int64          | No       | Process survival check time after startup, in seconds                 |
| stop_check_seconds      | int64          | No       | Process status check time after stopping, in seconds                  |
| operate_timeout_seconds | int64          | No       | Process operation timeout, in seconds                                 |

**Parameter Notes**:

- `bk_host_id`: Provide at least one positive host ID. Omitted or empty lists, zero, and negative IDs fail validation.
- Per-host parameter overrides are not supported. For different plugins, versions, or contexts per host, use the `plugin[]` request of the application-state `/api/v3/plugin/install` endpoint.
- The input context is shared, but configuration is rendered separately using each host's system context. Rendered configuration may therefore differ.
- `custom_config_context`: Custom variables for template rendering. All main configuration files of the plugin share this single
  render context. Reserved top-level keys are forbidden, including
  `PluginInfo`, `NodeInfo`, `PreDefinitionConstants`, `CustomContext`, `plugin_path`, `nodeman`, `cmdb_instance`,
  `target`, and `control_info`.
- `custom_spec`: When omitted, defaults and matched configuration policies are used. When provided, it replaces both resource and monitoring policies in full, without field-by-field merging. Omitted objects or numeric fields become zero values, and an omitted `restart_type` becomes an empty string. Provide both groups in full when using this field.
- A successful response means the installation task has been submitted, not completed. Use `workflow_id` to query the plugin workflow and operation status. Reserved keys are checked during workflow execution; inspect task status and logs for related errors.

### Request Example

Install the same plugin on two hosts using one shared context and process configuration.

```json
{
  "bk_host_id": [
    1001,
    1002
  ],
  "plugin_name": "bk-monitor-agent",
  "version": "2.4.0",
  "custom_config_context": {
    "cluster_id": "prod-ap-guangzhou",
    "labels": {
      "env": "prod"
    }
  },
  "custom_spec": {
    "resource": {
      "cpu_limit_percent": 10,
      "mem_limit_percent": 10
    },
    "monitor_policy": {
      "restart_type": "auto",
      "start_check_seconds": 5,
      "stop_check_seconds": 5,
      "operate_timeout_seconds": 5
    }
  }
}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-20260324-000001",
  "error": null,
  "data": {
    "workflow_id": "plugin-install-workflow-123456"
  }
}
```

### Response Parameters

| Parameter Name | Parameter Type | Description                        |
| -------------- | -------------- | ---------------------------------- |
| code           | int32          | Status code, 0 indicates success   |
| message        | string         | Request message                    |
| request_id     | string         | Request ID                         |
| error          | object         | Error information, null on success |
| data           | object         | Response data                      |

#### data

| Parameter Name | Parameter Type | Description                                           |
| -------------- | -------------- | ----------------------------------------------------- |
| workflow_id    | string         | Workflow ID for tracking the plugin installation task |

#### error

| Parameter Name | Parameter Type | Description             |
| -------------- | -------------- | ----------------------- |
| system         | string         | Error system identifier |
| message        | string         | Error message           |
| details        | array          | Error detail list       |

#### error.details[n]

| Parameter Name | Parameter Type | Description   |
| -------------- | -------------- | ------------- |
| code           | string         | Error code    |
| message        | string         | Error message |
