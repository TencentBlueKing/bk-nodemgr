### Description

- API Version: v3.0.1+
- Version Changes: `v3.0.1-alpha.83+` returns saved ensure_absent values; `v3.0.1-alpha.107+` supports cleanup execution for four Spec types.
- Required Permission: system_access (System Access)
- Function: Query deploy policy list with pagination and filtering support.

The list returns saved declarations, not deployment results. `ensure_absent` selects forward deployment or policy-owned artifact cleanup for subsequent execution; see [Execute](DeployPolicySvc_Execute.md) for supported types and cleanup boundaries. Listing does not execute a policy.

### URL

POST /api/v3/deploy_policy/list

### Request Parameters

| Parameter                | Type   | Required    | Description                                                      |
| ------------------------ | ------ | ----------- | ---------------------------------------------------------------- |
| page                     | object | Conditional | Valid pagination is required when only_count is false or omitted |
| only_count               | bool   | No          | Whether to return only the total count without details           |
| exact_include_conditions | object | No          | Exact match include conditions                                   |
| fuzzy_include_conditions | object | No          | Fuzzy match include conditions                                   |
| exact_exclude_conditions | object | No          | Exact match exclude conditions                                   |
| fuzzy_exclude_conditions | object | No          | Fuzzy match exclude conditions                                   |
| executed_time_range      | object | No          | Execution time range                                             |

#### page

| Parameter | Type  | Required    | Description                                                                                                                                                            |
| --------- | ----- | ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| offset    | int32 | No          | Record offset; defaults to 0 and must be non-negative                                                                                                                  |
| limit     | int32 | Conditional | Must be in (0, 1000] when only_count is false or omitted. Count-only queries skip this range conversion, so it may be omitted or 0, but negative values remain invalid |

The page object does not support count, start, sort or order. Use the top-level `only_count` field for count-only queries.

#### exact_include_conditions

Different fields are combined with AND; values within a field use OR. Empty arrays impose no restriction. All include, exclude and execution-time filters apply together.

| Parameter          | Type         | Required | Description             |
| ------------------ | ------------ | -------- | ----------------------- |
| deploy_policy_id   | int64 array  | No       | Deploy policy ID list   |
| dsu_id             | int64 array  | No       | DSU ID list             |
| deploy_policy_name | string array | No       | Deploy policy name list |
| operator           | string array | No       | Operator list           |
| enabled            | bool array   | No       | Enabled status list     |

#### fuzzy_include_conditions

Different fields use AND; any matching value within a field is sufficient. Matching is case-insensitive literal substring matching, not user-supplied regular expressions.

| Parameter          | Type         | Required | Description                           |
| ------------------ | ------------ | -------- | ------------------------------------- |
| deploy_policy_name | string array | No       | Deploy policy name list (fuzzy match) |
| operator           | string array | No       | Operator list (fuzzy match)           |

#### exact_exclude_conditions

Exact match exclude conditions. Excludes if any condition is met.

| Parameter          | Type         | Required | Description             |
| ------------------ | ------------ | -------- | ----------------------- |
| deploy_policy_id   | int64 array  | No       | Deploy policy ID list   |
| dsu_id             | int64 array  | No       | DSU ID list             |
| deploy_policy_name | string array | No       | Deploy policy name list |
| operator           | string array | No       | Operator list           |
| enabled            | bool array   | No       | Enabled status list     |

#### fuzzy_exclude_conditions

Fuzzy match exclude conditions. Excludes if any condition is met.

| Parameter          | Type         | Required | Description                           |
| ------------------ | ------------ | -------- | ------------------------------------- |
| deploy_policy_name | string array | No       | Deploy policy name list (fuzzy match) |
| operator           | string array | No       | Operator list (fuzzy match)           |

#### executed_time_range

Filters the execution timestamp stored on the policy. Omit the entire object for no time restriction. When provided, use non-negative Unix timestamps in seconds with start no later than end; both boundaries are inclusive. Do not use date strings or millisecond values.

| Parameter           | Type  | Required | Description                               |
| ------------------- | ----- | -------- | ----------------------------------------- |
| start_timestamp_sec | int64 | Yes      | Start time as a Unix timestamp in seconds |
| end_timestamp_sec   | int64 | Yes      | End time as a Unix timestamp in seconds   |

### Request Example

Query enabled deploy policies and return the first 10 records with the matching total.

```json
{
  "page": {
    "offset": 0,
    "limit": 10
  },
  "exact_include_conditions": {
    "enabled": [true]
  }
}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "total": 25,
    "items": [
      {
        "deploy_policy_id": 1001,
        "dsu_id": 2001,
        "meta": {
          "name": "Production Monitor Plugin Deploy Policy",
          "description": "Unified deployment of monitoring collector plugin for production environment"
        },
        "specs": [
          {
            "type": "specify_plugin",
            "param": {
              "plugin_name": "bkmonitorbeat",
              "version": "3.60.3066"
            }
          }
        ],
        "scopes": [
          {
            "type": "topo",
            "scope": {
              "granularity": "host",
              "bk_biz_id": 100,
              "filter": {},
              "paths": [
                {
                  "topo_obj_id": "biz",
                  "topo_inst_id": 100
                }
              ]
            }
          }
        ],
        "operator": "admin",
        "enabled": true,
        "ensure_absent": false
      }
    ]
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

| Parameter | Type  | Description                              |
| --------- | ----- | ---------------------------------------- |
| total     | int64 | Total record count matching the criteria |
| items     | array | Query result data                        |

#### data.items[n]

| Parameter        | Type   | Description                                                                                                                                            |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| deploy_policy_id | int64  | Deploy policy ID                                                                                                                                       |
| dsu_id           | int64  | DSU ID                                                                                                                                                 |
| meta             | object | Deploy policy metadata                                                                                                                                 |
| specs            | array  | Deploy specification list                                                                                                                              |
| scopes           | array  | Deploy scope list                                                                                                                                      |
| operator         | string | Operator                                                                                                                                               |
| enabled          | bool   | Whether enabled                                                                                                                                        |
| ensure_absent    | bool   | Saved direction: false for forward intent (default, including existing policies without this field), true for absence intent; not an execution result. |

#### data.items[n].meta

| Parameter   | Type   | Description               |
| ----------- | ------ | ------------------------- |
| name        | string | Deploy policy name        |
| description | string | Deploy policy description |

#### data.items[n].specs[n]

Deploy specifications define the desired final state. The tables below describe saved parameters. See [Create Deploy Policy](DeployPolicySvc_Create.md) for all type parameters, template naming rules and execution support. A type appearing in list responses does not imply execution support.

| Parameter | Type   | Description                                                                                                                                                                                                      |
| --------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type      | string | Spec type: specify_agent, specify_proxy, specify_plugin, specify_plugin_pkg, project_plugin_pkg_to_hosts, project_plugin_config_template_to_hosts, specify_plugin_sub_config, specify_plugin_sub_config_template |
| param     | object | Spec parameters, structure depends on type field                                                                                                                                                                 |

**When type is specify_plugin, param structure:**

| Parameter             | Type   | Description                  |
| --------------------- | ------ | ---------------------------- |
| plugin_name           | string | Plugin name                  |
| version               | string | Plugin version               |
| custom_config_context | object | Custom configuration context |

**When type is specify_plugin_pkg, param structure:**

| Parameter             | Type   | Description                  |
| --------------------- | ------ | ---------------------------- |
| plugin_pkg_name       | string | Plugin package name          |
| version               | string | Plugin package version       |
| custom_config_context | object | Custom configuration context |

**When type is specify_plugin_sub_config, param structure:**

| Parameter             | Type   | Description                     |
| --------------------- | ------ | ------------------------------- |
| plugin_name           | string | Plugin name                     |
| config_files_detail   | array  | Configuration file details list |
| custom_config_context | object | Custom configuration context    |

**config_files_detail[n] structure:**

| Parameter      | Type   | Description                                                  |
| -------------- | ------ | ------------------------------------------------------------ |
| name           | string | Configuration file name                                      |
| content        | string | Configuration file content                                   |
| is_main_config | bool   | Whether it is the main configuration file                    |
| template_name  | string | Configuration template name; falls back to name when omitted |

`specify_plugin_sub_config_template` has the same parameter fields as `specify_plugin_sub_config`. `project_plugin_pkg_to_hosts` adds `placement_host_ids` (int64 array) to the package parameters. `specify_agent` and `specify_proxy` contain `node_version` (string). `project_plugin_config_template_to_hosts` contains `plugin_name`, `config_files_detail` and `custom_config_context`. See [Create](DeployPolicySvc_Create.md) for field constraints.

#### data.items[n].scopes[n]

Deploy scopes define the target range where the policy applies.

| Parameter | Type   | Description                                                                      |
| --------- | ------ | -------------------------------------------------------------------------------- |
| type      | string | Scope type (enum: topo, service_template, set_template, instance, dynamic_group) |
| scope     | object | Scope details, structure depends on type field                                   |

**When type is topo, scope structure:**

| Parameter   | Type   | Description                                       |
| ----------- | ------ | ------------------------------------------------- |
| granularity | string | Target granularity (enum: host, service_instance) |
| bk_biz_id   | int64  | Business ID                                       |
| filter      | object | Target filter                                     |
| paths       | array  | Topology path list                                |

**paths[n] structure:**

| Parameter    | Type   | Description          |
| ------------ | ------ | -------------------- |
| topo_obj_id  | string | Topology object ID   |
| topo_inst_id | int64  | Topology instance ID |

**When type is service_template, scope structure:**

| Parameter            | Type        | Description                                       |
| -------------------- | ----------- | ------------------------------------------------- |
| granularity          | string      | Target granularity (enum: host, service_instance) |
| bk_biz_id            | int64       | Business ID                                       |
| filter               | object      | Target filter                                     |
| service_template_ids | int64 array | Service template ID list                          |
| module_ids           | int64 array | Module ID list                                    |

**When type is set_template, scope structure:**

| Parameter        | Type        | Description                                       |
| ---------------- | ----------- | ------------------------------------------------- |
| granularity      | string      | Target granularity (enum: host, service_instance) |
| bk_biz_id        | int64       | Business ID                                       |
| filter           | object      | Target filter                                     |
| set_template_ids | int64 array | Set template ID list                              |
| set_ids          | int64 array | Set ID list                                       |

**When type is instance, scope structure:**

| Parameter    | Type        | Description                                       |
| ------------ | ----------- | ------------------------------------------------- |
| granularity  | string      | Target granularity (enum: host, service_instance) |
| bk_biz_id    | int64       | Business ID                                       |
| filter       | object      | Target filter                                     |
| instance_ids | int64 array | Instance ID list (host_id or service_instance_id) |

**When type is dynamic_group, scope structure:**

| Parameter         | Type         | Description                              |
| ----------------- | ------------ | ---------------------------------------- |
| granularity       | string       | Target granularity (only supports: host) |
| bk_biz_id         | int64        | Business ID                              |
| filter            | object       | Target filter                            |
| dynamic_group_ids | string array | Dynamic group ID list                    |

**Note**: dynamic_group type does not support service_instance granularity.
