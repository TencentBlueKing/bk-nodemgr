### Description

- API Version: v3.0.1+
- Version Changes: `v3.0.1-alpha.83+` supports saving ensure_absent; `v3.0.1-alpha.107+` supports cleanup execution for four Spec types.
- Required Permission: system_access (System Access)
- Function: Update a deploy policy.

Update only saves fields and does not execute the policy. `ensure_absent: false` selects forward deployment; `true` selects cleanup of artifacts owned by this policy. Call [Execute](DeployPolicySvc_Execute.md) after saving to launch work in the selected direction.

Cleanup supports `specify_plugin_pkg`, `project_plugin_pkg_to_hosts`, `specify_plugin_sub_config` and `specify_plugin_sub_config_template`. Plugins are selected by policy ownership and package name; sub-configurations by policy ownership and plugin name. Current `scopes`, `placement_host_ids` and versions do not filter cleanup, which can remove policy-owned artifacts outside the current scope. Do not replace the original package or plugin name before cleaning up its old artifacts, or configure opposing policy directions for the same artifact; cross-direction conflict arbitration is not supported. See [Execution Semantics and Limits](DeployPolicySvc_Execute.md).

### URL

POST /api/v3/deploy_policy/update

### Request Parameters

| Parameter       | Type   | Required | Description                      |
| --------------- | ------ | -------- | -------------------------------- |
| deploy_policies | array  | Yes      | Deploy policy list to be updated |
| fields          | object | Yes      | Specify which fields to update   |

#### deploy_policies[n]

| Parameter        | Type   | Required | Description                                                                                                |
| ---------------- | ------ | -------- | ---------------------------------------------------------------------------------------------------------- |
| deploy_policy_id | int64  | Yes      | Deploy policy ID                                                                                           |
| dsu_id           | int64  | No       | DSU ID                                                                                                     |
| meta             | object | No       | Deploy policy metadata                                                                                     |
| specs            | array  | No       | Deploy specification list                                                                                  |
| scopes           | array  | No       | Deploy scope list                                                                                          |
| operator         | string | No       | Set by the server to the current authenticated user; the request value cannot select an arbitrary operator |
| enabled          | bool   | No       | Whether enabled                                                                                            |
| ensure_absent    | bool   | No       | Desired-state direction: false for forward intent (default), true for absence intent.                      |

#### deploy_policies[n].meta

| Parameter   | Type   | Required | Description               |
| ----------- | ------ | -------- | ------------------------- |
| name        | string | No       | Deploy policy name        |
| description | string | No       | Deploy policy description |

#### deploy_policies[n].specs[n]

The API checks for duplicate deployments only when `fields.specs` is `true`. Within a single policy, each `plugin_name` may appear only once in `specify_plugin` declarations. Each `plugin_pkg_name` may appear only once across `specify_plugin_pkg` and `project_plugin_pkg_to_hosts` declarations, even if the placement hosts differ. The check excludes configuration-only specs and does not compare different policies in a batch.

Deploy specifications define the desired final state. See [Create Deploy Policy](DeployPolicySvc_Create.md) for parameter structures and current execution support. Cleanup supports only the four types listed on this page.

| Parameter | Type   | Required | Description                                                                                                                                                                                                      |
| --------- | ------ | -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| type      | string | Yes      | Spec type: specify_agent, specify_proxy, specify_plugin, specify_plugin_pkg, project_plugin_pkg_to_hosts, project_plugin_config_template_to_hosts, specify_plugin_sub_config, specify_plugin_sub_config_template |
| param     | object | Yes      | Spec parameters, structure depends on type field                                                                                                                                                                 |

#### deploy_policies[n].scopes[n]

Deploy scopes define the target range where the policy applies. For structure details, refer to the "Create Deploy Policy" API documentation.

| Parameter | Type   | Required | Description                                                                      |
| --------- | ------ | -------- | -------------------------------------------------------------------------------- |
| type      | string | Yes      | Scope type (enum: topo, service_template, set_template, instance, dynamic_group) |
| scope     | object | Yes      | Scope details, structure depends on type field                                   |

#### fields

All five masks are optional and default to false, but at least one must be true. Only fields set to true are updated, for every policy entry. Selected meta, specs and scopes are replaced as a whole, not merged by nested field; omitted selected values are written as empty or default values. dsu_id has no update mask and cannot be changed through this endpoint; operator is set by the server to the current authenticated user and cannot be arbitrarily selected through the request.

| Parameter     | Type | Required | Description                                                              |
| ------------- | ---- | -------- | ------------------------------------------------------------------------ |
| meta          | bool | No       | Whether to update metadata (name, description)                           |
| scopes        | bool | No       | Whether to update deploy scopes                                          |
| specs         | bool | No       | Whether to update deploy specifications                                  |
| enabled       | bool | No       | Whether to update enabled status                                         |
| ensure_absent | bool | No       | Update mask for ensure_absent, applied to every policy entry as follows. |

| fields.ensure_absent | Entry ensure_absent  | Result                    |
| -------------------- | -------------------- | ------------------------- |
| Omitted or false     | Any value or omitted | Preserve the stored value |
| true                 | true                 | Save true                 |
| true                 | false or omitted     | Save false                |

### Request Examples

#### Example 1: Update deploy policy name and description

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "meta": {
        "name": "Production Monitor Plugin Deploy Policy v2",
        "description": "Unified deployment of bkmonitorbeat 3.60.3066 for production environment"
      }
    }
  ],
  "fields": {
    "meta": true,
    "scopes": false,
    "specs": false,
    "enabled": false
  }
}
```

#### Example 2: Update deploy policy enabled status

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "enabled": false
    }
  ],
  "fields": {
    "meta": false,
    "scopes": false,
    "specs": false,
    "enabled": true
  }
}
```

#### Example 3: Update deploy policy specifications

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "specs": [
        {
          "type": "specify_plugin",
          "param": {
            "plugin_name": "bkmonitorbeat",
            "version": "3.60.3066"
          }
        }
      ]
    }
  ],
  "fields": {
    "meta": false,
    "scopes": false,
    "specs": true,
    "enabled": false
  }
}
```

#### Example 4: Switch a policy to cleanup without executing it

```json
{
  "deploy_policies": [
    {
      "deploy_policy_id": 1001,
      "ensure_absent": true
    }
  ],
  "fields": {
    "ensure_absent": true
  }
}
```

This example assumes policy 1001 already uses a cleanup-supported Spec such as `specify_plugin_pkg`. Call Execute after saving to start cleanup. To restore forward intent, set the entry value to `false` while keeping `fields.ensure_absent: true`.

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": null
}
```

### Response Parameters

| Parameter  | Type   | Description                                                                     |
| ---------- | ------ | ------------------------------------------------------------------------------- |
| code       | int32  | Status code, 0 for success                                                      |
| message    | string | Response message                                                                |
| request_id | string | Request ID                                                                      |
| error      | object | Error information (empty on success)                                            |
| data       | null   | No response payload; update does not return a policy ID or execution trigger ID |
