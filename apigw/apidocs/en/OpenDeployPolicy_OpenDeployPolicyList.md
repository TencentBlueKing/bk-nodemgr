### Description

- API Version: v3.0.1-alpha.135+
- Required Permission: system_access (System Access), deploy_policy_view (View Deploy Policy).
- Function: Query authorized deploy policies as the authenticated user, with pagination and filtering.
- This is a Backend user-state API. The API gateway authenticates the user and passes the tenant context; this is not an Application BFF login API. No username or tenant parameter is required in the request body.

The list returns saved declarations, not deployment results. `ensure_absent` selects forward deployment or policy-owned artifact cleanup for a subsequent execution. Querying does not execute policies or provide user-state create, update or execute capabilities.

### URL

POST /api/v3/open/deploy_policy/list

### Request Parameters

| Parameter                | Type   | Required    | Description                                            |
| ------------------------ | ------ | ----------- | ------------------------------------------------------ |
| page                     | object | Conditional | Required and valid when only_count is false or omitted |
| only_count               | bool   | No          | Return only the total count without details            |
| exact_include_conditions | object | No          | Exact match include conditions                         |
| fuzzy_include_conditions | object | No          | Fuzzy match include conditions                         |
| exact_exclude_conditions | object | No          | Exact match exclude conditions                         |
| fuzzy_exclude_conditions | object | No          | Fuzzy match exclude conditions                         |
| executed_time_range      | object | No          | Execution time range                                   |

#### page

| Parameter | Type  | Required    | Description                                                                                                                              |
| --------- | ----- | ----------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| offset    | int32 | No          | Non-negative record offset; defaults to 0                                                                                                |
| limit     | int32 | Conditional | Must be in (0, 1000] unless only_count is true; count-only skips this range conversion, allowing omitted/0, but negative remains invalid |

The page object does not support count, start, sort or order. Use top-level `only_count` for count-only queries.

#### exact_include_conditions

Different fields are combined with AND; values in one array are alternatives. Empty arrays impose no restriction. Include filters, exclude filters and the execution time range apply together within the authorization scope below.

| Parameter          | Type         | Required | Description                                                       |
| ------------------ | ------------ | -------- | ----------------------------------------------------------------- |
| deploy_policy_id   | int64 array  | No       | Policy IDs, intersected with authorized policy IDs                |
| dsu_id             | int64 array  | No       | DSU IDs                                                           |
| deploy_policy_name | string array | No       | Deploy policy names                                               |
| operator           | string array | No       | Historical operators, not authentication parameters for this call |
| enabled            | bool array   | No       | Enabled states                                                    |

#### fuzzy_include_conditions

Different fields are combined with AND; any value within a field may match. Matching is a case-insensitive literal substring match, not a regular expression.

| Parameter          | Type         | Required | Description                       |
| ------------------ | ------------ | -------- | --------------------------------- |
| deploy_policy_name | string array | No       | Deploy policy names (fuzzy match) |
| operator           | string array | No       | Operators (fuzzy match)           |

#### exact_exclude_conditions

Exact match exclude conditions: exclude records matching any condition.

| Parameter          | Type         | Required | Description         |
| ------------------ | ------------ | -------- | ------------------- |
| deploy_policy_id   | int64 array  | No       | Deploy policy IDs   |
| dsu_id             | int64 array  | No       | DSU IDs             |
| deploy_policy_name | string array | No       | Deploy policy names |
| operator           | string array | No       | Operators           |
| enabled            | bool array   | No       | Enabled states      |

#### fuzzy_exclude_conditions

Fuzzy match exclude conditions: exclude records matching any condition.

| Parameter          | Type         | Required | Description                       |
| ------------------ | ------------ | -------- | --------------------------------- |
| deploy_policy_name | string array | No       | Deploy policy names (fuzzy match) |
| operator           | string array | No       | Operators (fuzzy match)           |

#### executed_time_range

Filters the stored policy execution timestamp. Omit the object for no time restriction. When present, both boundaries must be non-negative Unix timestamps in seconds, start must not exceed end, and boundaries are inclusive. Do not use strings or milliseconds.

| Parameter           | Type  | Required | Description                           |
| ------------------- | ----- | -------- | ------------------------------------- |
| start_timestamp_sec | int64 | Yes      | Start time, Unix timestamp in seconds |
| end_timestamp_sec   | int64 | Yes      | End time, Unix timestamp in seconds   |

### Permissions

- `system_access` is always required. `deploy_policy` is a tenant-level top-level resource authorized by policy ID, not a business resource. A Scope's `bk_biz_id` is not its permission resource ID.
- The query first obtains policy IDs for which the user has `deploy_policy_view`, intersects them with requested policy IDs, and constrains the underlying query. `total`, `items` and `only_count=true` counts include only authorized policies; unauthorized items are not merely hidden after pagination.
- No policy-view authorization or no intersection with requested policy IDs returns `total=0` and empty `items`. Omitting policy IDs does not select policies outside the authorized scope.
- Specs may contain sensitive custom configuration context and configuration content. Treat them as sensitive configuration; do not log complete Specs or forward them to systems, users or tools that are not authorized to receive them.

### Request Example

Query authorized enabled deploy policies, returning the first 10 records and the matching authorized total.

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
          "name": "Production Monitoring Plugin Deploy Policy",
          "description": "Deploy monitoring collection plugins consistently in production"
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

| Parameter  | Type   | Description                                                |
| ---------- | ------ | ---------------------------------------------------------- |
| code       | int32  | Status code; 0 means query success, not deployment success |
| message    | string | Request message                                            |
| request_id | string | Request ID                                                 |
| error      | object | Error details (empty on success)                           |
| permission | object | Permission details                                         |
| data       | object | Response data                                              |

#### data

| Parameter | Type  | Description                                                               |
| --------- | ----- | ------------------------------------------------------------------------- |
| total     | int64 | Matching authorized record count before pagination                        |
| items     | array | Authorized results; empty for count-only queries or no authorized matches |

#### data.items[n]

| Parameter        | Type   | Description                                                                                                                                      |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| deploy_policy_id | int64  | Deploy policy ID; also the resource ID for policy-view permissions                                                                               |
| dsu_id           | int64  | DSU ID                                                                                                                                           |
| meta             | object | Deploy policy metadata                                                                                                                           |
| specs            | array  | Deployment specifications in saved declaration order                                                                                             |
| scopes           | array  | Deployment scopes                                                                                                                                |
| operator         | string | Operator                                                                                                                                         |
| enabled          | bool   | Whether enabled                                                                                                                                  |
| ensure_absent    | bool   | Saved direction: false is forward intent (default, including legacy records without this field); true is absent intent. Not an execution result. |

#### data.items[n].meta

| Parameter   | Type   | Description               |
| ----------- | ------ | ------------------------- |
| name        | string | Deploy policy name        |
| description | string | Deploy policy description |

#### data.items[n].specs[n]

Specifications declare desired state. The structures below describe saved parameters; a type being returned does not mean execution or preview supports it.

| Parameter | Type   | Description                                                                                                                                                                                           |
| --------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type      | string | specify_agent, specify_proxy, specify_plugin, specify_plugin_pkg, project_plugin_pkg_to_hosts, project_plugin_config_template_to_hosts, specify_plugin_sub_config, specify_plugin_sub_config_template |
| param     | object | Specification parameters, depending on type                                                                                                                                                           |

**param for specify_plugin:**

| Parameter             | Type   | Description                  |
| --------------------- | ------ | ---------------------------- |
| plugin_name           | string | Plugin name                  |
| version               | string | Plugin version               |
| custom_config_context | object | Custom configuration context |

**param for specify_plugin_pkg:**

| Parameter             | Type   | Description                  |
| --------------------- | ------ | ---------------------------- |
| plugin_pkg_name       | string | Plugin package name          |
| version               | string | Plugin package version       |
| custom_config_context | object | Custom configuration context |

**param for project_plugin_pkg_to_hosts:**

| Parameter             | Type        | Description                  |
| --------------------- | ----------- | ---------------------------- |
| plugin_pkg_name       | string      | Plugin package name          |
| version               | string      | Plugin package version       |
| placement_host_ids    | int64 array | Actual placement host IDs    |
| custom_config_context | object      | Custom configuration context |

**param for specify_plugin_sub_config or specify_plugin_sub_config_template:**

| Parameter             | Type   | Description                  |
| --------------------- | ------ | ---------------------------- |
| plugin_name           | string | Plugin name                  |
| config_files_detail   | array  | Configuration file details   |
| custom_config_context | object | Custom configuration context |

**config_files_detail[n]:**

| Parameter      | Type   | Description                                                                             |
| -------------- | ------ | --------------------------------------------------------------------------------------- |
| name           | string | Configuration filename; supplies the template name when template_name is omitted        |
| content        | string | Configuration content; template Specs render a template instead of comparing this field |
| is_main_config | bool   | Whether this is a main configuration file; false for sub-configurations                 |
| template_name  | string | Configuration template name; defaults to name                                           |

**param for specify_agent or specify_proxy:**

| Parameter    | Type   | Description                                                                |
| ------------ | ------ | -------------------------------------------------------------------------- |
| node_version | string | Agent or Proxy version; currently save-only, not executable or previewable |

**param for project_plugin_config_template_to_hosts:**

| Parameter             | Type   | Description                                                                                           |
| --------------------- | ------ | ----------------------------------------------------------------------------------------------------- |
| plugin_name           | string | Plugin name                                                                                           |
| config_files_detail   | array  | Exactly one nonempty configuration entry with a nonempty template_name; entry fields are listed above |
| custom_config_context | object | Custom configuration context                                                                          |

**Spec semantics and limits:**

- `specify_plugin_pkg` generates plugin names as `{plugin_pkg_name}_{deploy_policy_id}_{module_id}`; module ID is 0 for host granularity.
- For `project_plugin_pkg_to_hosts`, Scope identifies configuration-source targets and `placement_host_ids` identifies actual installation hosts. Source targets need valid module and host IDs and should use `service_instance` granularity. Each source is projected to every placement host, with plugin name `{plugin_pkg_name}_{deploy_policy_id}_{source_module_id}_{source_host_id}` and source configuration context. Placement hosts must exist in the current tenant's host data.
- Both sub-configuration types manage sub-configurations only, without installing or upgrading plugins. Ordinary sub-configuration deployment selects existing running plugins within Scope; the template type generates changes per target. Undeclared or out-of-Scope policy-owned sub-configurations may produce cleanup tasks. The ordinary type compares presence and custom context, not content on every execution; the template type also compares template-name changes.
- Both sub-configuration types prefer `template_name`, falling back to `name`; entries with neither are skipped. Generated names are `{template_base}_deploy_{deploy_policy_id}{extension}`, such as `collector_deploy_1001.conf`. Do not repeat a configuration name and main-config flag within a policy. Empty `config_files_detail` means no sub-configurations are declared and can produce cleanup tasks for old configurations.
- `specify_agent`, `specify_proxy` and `project_plugin_config_template_to_hosts` are currently save-only, not executable or previewable.
- Cleanup with `ensure_absent=true` supports `specify_plugin`, `specify_plugin_pkg`, `project_plugin_pkg_to_hosts` and `specify_plugin_sub_config`. It operates on policy-owned artifacts without filtering by current Scope, version or running status; it does not delete all same-named plugins or configurations in the current Scope.
- See the [application-state Execute API](DeployPolicySvc_Execute.md) for complete execution and sub-configuration deletion limits and the [application-state Create API](DeployPolicySvc_Create.md) for save-time parameter limits. These links explain declaration and execution semantics only and do not grant access to those APIs. See [user-state Preview](OpenDeployPolicy_OpenDeployPolicyPreview.md) for preview results and limits.

#### data.items[n].scopes[n]

Scopes define deployment targets, not policy permission ownership.

| Parameter | Type   | Description                                                               |
| --------- | ------ | ------------------------------------------------------------------------- |
| type      | string | Scope type: topo, service_template, set_template, instance, dynamic_group |
| scope     | object | Scope details, depending on type                                          |

**scope for topo:**

| Parameter   | Type   | Description                                  |
| ----------- | ------ | -------------------------------------------- |
| granularity | string | Target granularity: host or service_instance |
| bk_biz_id   | int64  | Business ID                                  |
| filter      | object | Target filter                                |
| paths       | array  | Topology paths                               |

**paths[n]:**

| Parameter    | Type   | Description          |
| ------------ | ------ | -------------------- |
| topo_obj_id  | string | Topology object ID   |
| topo_inst_id | int64  | Topology instance ID |

**scope for service_template:**

| Parameter            | Type        | Description                                  |
| -------------------- | ----------- | -------------------------------------------- |
| granularity          | string      | Target granularity: host or service_instance |
| bk_biz_id            | int64       | Business ID                                  |
| filter               | object      | Target filter                                |
| service_template_ids | int64 array | Service template IDs                         |
| module_ids           | int64 array | Module IDs                                   |

**scope for set_template:**

| Parameter        | Type        | Description                                  |
| ---------------- | ----------- | -------------------------------------------- |
| granularity      | string      | Target granularity: host or service_instance |
| bk_biz_id        | int64       | Business ID                                  |
| filter           | object      | Target filter                                |
| set_template_ids | int64 array | Set template IDs                             |
| set_ids          | int64 array | Set IDs                                      |

**scope for instance:**

| Parameter    | Type        | Description                                   |
| ------------ | ----------- | --------------------------------------------- |
| granularity  | string      | Target granularity: host or service_instance  |
| bk_biz_id    | int64       | Business ID                                   |
| filter       | object      | Target filter                                 |
| instance_ids | int64 array | Instance IDs (host_id or service_instance_id) |

**scope for dynamic_group:**

| Parameter         | Type         | Description                   |
| ----------------- | ------------ | ----------------------------- |
| granularity       | string       | Target granularity: host only |
| bk_biz_id         | int64        | Business ID                   |
| filter            | object       | Target filter                 |
| dynamic_group_ids | string array | Dynamic group IDs             |

**Note:** dynamic_group does not support service_instance granularity.
