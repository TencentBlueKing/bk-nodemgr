### Description

- API Version: v3.0.1-alpha.60+.
- Required Permission: system_access (System Access), proxy_operate (Operate Proxy).
- Function: Batch-update out-of-band management fields for Proxy hosts and synchronize them to CMDB.

### URL

POST /api/v3/node/ops/update_fields/proxy

### Input Parameters

| Parameter Name | Parameter Type | Required | Description                                                                                                                            |
| -------------- | -------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| hosts          | object array   | Yes      | Host information list. Each `bk_host_id` must be unique within `hosts`; duplicates return a parameter error (`duplicated bk_host_id`). |

#### hosts[n]

| Parameter Name        | Parameter Type | Required | Description                     |
| --------------------- | -------------- | -------- | ------------------------------- |
| bk_host_id            | int64          | Yes      | Host ID                         |
| ops_console_host_id   | int64          | No       | Out-of-band console host ID     |
| ops_out_band_type     | string         | No       | Out-of-band management type     |
| ops_out_band_protocol | string         | No       | Out-of-band management protocol |
| ops_out_band_ip       | string         | No       | Out-of-band IP address          |
| ops_out_band_port     | int64          | No       | Out-of-band port                |

### Request Example

```json
{
  "hosts": [
    {
      "bk_host_id": 1,
      "ops_console_host_id": 1,
      "ops_out_band_type": "string",
      "ops_out_band_protocol": "string",
      "ops_out_band_ip": "10.0.0.1",
      "ops_out_band_port": 22
    }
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
  "data": {}
}
```

### Response Parameters

| Parameter Name | Parameter Type | Description                         |
| -------------- | -------------- | ----------------------------------- |
| code           | int32          | Status code, 0 means success        |
| message        | string         | Request message                     |
| request_id     | string         | Request ID                          |
| error          | object         | Error information, empty on success |
| permission     | object         | Permission information              |
| data           | object         | Response data                       |
