### Description

- API Version: v3.0.1-alpha.129+.
- Required Permission: system_access (System Access), plugin_operate (Operate Plugin).
- Function: Batch remove plugin sub-configuration files and config records on specified hosts without checking process state or reloading/starting the plugin process.

### URL

POST /api/v3/plugin/remove_subconfig_no_reload

### Input Parameters

| Parameter Name | Parameter Type | Required | Description                                                          |
| -------------- | -------------- | -------- | -------------------------------------------------------------------- |
| plugin         | object array   | Yes      | Plugin targets for sub-config removal; at least one item is required |

#### plugin[n]

| Parameter Name       | Parameter Type | Required | Description                                                                                  |
| -------------------- | -------------- | -------- | -------------------------------------------------------------------------------------------- |
| bk_host_id           | int64          | Yes      | Target host ID                                                                               |
| plugin_name          | string         | Yes      | Plugin name                                                                                  |
| config_template_name | string array   | No       | Originating template names of sub-configs to remove; mutually exclusive with `config_file_name` |
| config_file_name     | string array   | No       | Exact sub-config file names to remove; mutually exclusive with `config_template_name`        |

**Parameter Notes**:

- `plugin`: At least one item must be provided, otherwise request validation fails.
- `bk_host_id`: Must be a positive integer.
- `plugin_name`: Must not be empty.
- `config_template_name`: Matches target sub-config files by originating template name. The server resolves the actual file names; unknown template names fail request validation.
- `config_file_name`: Selects sub-config files to remove by exact file name.
- `config_template_name` and `config_file_name` are mutually exclusive: within one `plugin[n]` item they cannot both be set or both be empty.
- Duplicate values in `config_template_name` and `config_file_name` are deduplicated server-side; array items must not be empty strings.
- This API targets transitional scenarios such as plugin V2 → V3 migration where the process stays stopped: the host must already have a process record for the plugin (e.g. pre-installed via `install_no_start`), but the process is not required to be running. The workflow never reloads, restarts, or starts the process.
- Only non-main configuration files are removed; missing remote files are treated as success by the removal script (`rm -f`).

### Request Example

Remove sub-configurations of `bk-monitor-agent` on a target host by template name, without reloading the process.

```json
{
  "plugin": [
    {
      "bk_host_id": 1001,
      "plugin_name": "bk-monitor-agent",
      "config_template_name": ["env.yaml"]
    }
  ]
}
```

Remove sub-configurations on a target host by exact file name, without reloading the process.

```json
{
  "plugin": [
    {
      "bk_host_id": 1002,
      "plugin_name": "bk-log-collector",
      "config_file_name": ["custom-log-path.conf"]
    }
  ]
}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-20260828-000001",
  "error": null,
  "data": {
    "workflow_id": "plugin-remove-subconfig-no-reload-workflow-123456"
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

| Parameter Name | Parameter Type | Description                                                 |
| -------------- | -------------- | ----------------------------------------------------------- |
| workflow_id    | string         | Workflow ID for tracking the plugin sub-config removal task |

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