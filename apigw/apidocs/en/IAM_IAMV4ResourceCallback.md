### Description

- API Version: v3.0.1-alpha.143+.
- Required Permission: The calling application must have access to the `IAM_IAMV4ResourceCallback` resource on BlueKing API Gateway. No user identity is required.
- Function: Allow IAM V4 (`bk_iam_v4`) and the Audit Center (`bk_audit`) to list Node Manager resource instances and retrieve their details.

### URL

POST /api/v3/iam/v4/resource

### Input Parameters

#### Request Headers

| Parameter             | Type   | Required    | Description                                                                                                               |
| --------------------- | ------ | ----------- | ------------------------------------------------------------------------------------------------------------------------- |
| X-Bkapi-Authorization | string | Yes         | BlueKing API Gateway authentication information generated with the calling application's own credentials.                 |
| Content-Type          | string | Yes         | `application/json`.                                                                                                       |
| X-Bk-Tenant-Id        | string | Conditional | Supply a valid tenant ID in multi-tenant mode. Single-tenant mode uses the fixed tenant `default`.                         |
| X-Request-Id          | string | No          | Request trace identifier. After authentication, the callback echoes it in the headers of both success and error responses. |

#### Request Body

| Parameter | Type   | Required    | Description                                                                                                                                                                                                        |
| --------- | ------ | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| type      | string | Yes         | Nonempty resource type. Registered types are `biz`, `networkarea`, `networkunit`, `package_type`, and `package`.                                                                                                   |
| method    | string | Yes         | Only `list_instance` and `fetch_instance_info` are supported. Must be a string; numeric method identifiers are not supported.                                                                                      |
| filter    | object | Conditional | Optional for `list_instance`; required with `ids` for `fetch_instance_info`. Must not be `null` when supplied.                                                                                                     |
| page      | object | Conditional | Required only for `list_instance`; `fetch_instance_info` does not use pagination. Must not be `null` when supplied.                                                                                                |
| requires  | array  | No          | Top-level string array used only for `fetch_instance_info` attribute selection. Omitted or `[]` selects all supported attributes; unknown attributes are ignored, and `id` is always returned. Must not be `null`. |

#### filter: list_instance

| Parameter | Type   | Required | Description                                                                                                                                                                                                              |
| --------- | ------ | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| parent    | object | No       | Direct parent with nonempty string fields `type` and `id`. `networkunit` accepts a `networkarea` parent, and `package` accepts a `package_type` parent. `biz`, `networkarea`, and `package_type` do not accept a parent. |
| keyword   | string | No       | Resource display-name filter. Intersected with `parent` when both are supplied.                                                                                                                                          |

Omitting `parent` queries candidates in the current tenant; it does not grant resource permissions.

#### filter: fetch_instance_info

| Parameter | Type  | Required | Description                                                                                                                                                                           |
| --------- | ----- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ids       | array | Yes      | An array of nonempty strings with at most 1000 entries. The array itself may be `[]`, which returns `data: []`; it must not be `null`. Missing instances are omitted from the result. |

#### page: list_instance

| Parameter | Type  | Required | Description                                                                                     |
| --------- | ----- | -------- | ----------------------------------------------------------------------------------------------- |
| page      | int64 | Yes      | Page number starting at 1, with no default. The calculated pagination offset must not overflow. |
| page_size | int64 | Yes      | Page size from 1 to 1000, with no default.                                                      |

### Request Examples

The following examples show request bodies; callers must also supply the headers described above. Resource IDs and names are illustrative.

#### list_instance

```json
{
  "type": "networkarea",
  "method": "list_instance",
  "filter": {
    "keyword": "default"
  },
  "page": {
    "page": 1,
    "page_size": 100
  }
}
```

#### fetch_instance_info

```json
{
  "type": "networkarea",
  "method": "fetch_instance_info",
  "filter": {
    "ids": ["2"]
  },
  "requires": ["display_name"]
}
```

### Response Examples

#### list_instance: HTTP 200

```json
{
  "data": {
    "count": 1,
    "results": [
      {
        "id": "2",
        "display_name": "default-network-area"
      }
    ]
  }
}
```

#### fetch_instance_info: HTTP 200

```json
{
  "data": [
    {
      "id": "2",
      "display_name": "default-network-area"
    }
  ]
}
```

#### Invalid Arguments: HTTP 400

```json
{
  "error": {
    "code": "INVALID_ARGUMENT",
    "message": "invalid callback arguments"
  }
}
```

### Response Parameters

The backend returns HTTP 401 if application identity verification fails or if the tenant ID is missing or invalid in multi-tenant mode. The response body includes `request_id` and does not use the callback error format below.

The following fields apply to callback responses after authentication.

| Parameter | Type         | Description                                                                                                                               |
| --------- | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------- |
| data      | object/array | Returned on success. An object with `count` and `results` for `list_instance`, or an array of instance details for `fetch_instance_info`. |
| error     | object       | Returned on failure with string fields `code` and `message`, without success data.                                                        |

#### data: list_instance

| Parameter               | Type   | Description                                                                                        |
| ----------------------- | ------ | -------------------------------------------------------------------------------------------------- |
| count                   | int64  | Total number of matching resources after filtering, not the current page size.                     |
| results                 | array  | Resource instances on the current page. `[]` when no instances match or the page is out of bounds. |
| results[n].id           | string | Unique resource instance identifier.                                                               |
| results[n].display_name | string | Resource instance display name.                                                                    |

#### data[n]: fetch_instance_info

| Parameter     | Type   | Description                                                                                                                                                            |
| ------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| id            | string | Unique resource instance identifier, always returned.                                                                                                                  |
| display_name  | string | Resource display name, subject to top-level `requires` selection.                                                                                                      |
| _bk_iam_path_ | string | Ancestor path for instances with a parent, such as `/networkarea,2/` for a network unit, subject to `requires` selection. The callback returns a string, not an array. |

Supported attributes are flattened into each instance object, without a nested `attributes` object. Absent or unselected attributes are omitted.

#### error

| HTTP Status | error.code       | Description                                                |
| ----------- | ---------------- | ---------------------------------------------------------- |
| 400         | INVALID_ARGUMENT | Invalid JSON, request arguments, or pagination parameters.  |
| 404         | NOT_FOUND        | Unregistered resource type or unsupported callback method. |
| 500         | INTERNAL         | Internal errors such as query or serialization failures.   |

### Notes

- This endpoint is registered only when IAM V4 callbacks are enabled. The gateway resource is private and does not accept self-service access requests. A gateway administrator must grant access.
- The gateway verifies the application identity and resource permission, then injects `X-Bkapi-JWT` when forwarding the request to the backend. Callers do not need to generate this header.
- After authentication, V4 reports callback failures through HTTP status codes and `error.code`/`error.message`, not the V3 top-level `code`/`message` fields. Pagination does not use V3 `offset`/`limit` either.

### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.143+ | Input | `X-Bkapi-Authorization` | Added | Use the calling application's own credentials to access the gateway. |
| v3.0.1-alpha.143+ | Input | `Authorization` | Removed | The callback no longer uses Basic Auth with the IAM V4 system token. |
| v3.0.1-alpha.143+ | Response | HTTP 401 | Modified | Application identity or tenant verification failures return a standard authentication error with `request_id`. |
| v3.0.1-alpha.143+ | Permission | `IAM_IAMV4ResourceCallback` | Modified | The gateway verifies application identity and resource permission without requiring a user identity. |
