### Description

- API Version: v3.0.1+
- Version Changes: `v3.0.1-alpha.84+` returns the parent `workflow_id` instead of a trigger ID.
- Required Permission: system_access (System Access); existing authentication and tenant isolation remain.
- Function: Execute a deploy policy asynchronously and return the requested policy's workflow ID for this execution.

### URL

POST /api/v3/deploy_policy/execute

### Request Parameters

| Parameter        | Type  | Required | Description                                                                                         |
| ---------------- | ----- | -------- | --------------------------------------------------------------------------------------------------- |
| deploy_policy_id | int64 | Yes      | Non-negative ID of an enabled policy in the current tenant; zero is a specific ID, not all policies |

### Request Example

```json
{
  "deploy_policy_id": 1001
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

| Parameter  | Type   | Description                                               |
| ---------- | ------ | --------------------------------------------------------- |
| code       | int32  | Status code, 0 for success                                |
| message    | string | Response message                                          |
| request_id | string | Request ID                                                |
| error      | object | Error information (empty on success)                      |
| permission | object | Permission information (empty without a permission error) |
| data       | object | Response data                                             |

#### data

| Parameter   | Type   | Description                                                                                                                                                     |
| ----------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| workflow_id | string | Parent workflow ID for this execution of the requested policy; use it in `exact_include_conditions.workflow_id` with `POST /api/v3/deploy_policy/workflow/list` |

### Execution Semantics and Limits

#### Policy direction

- `ensure_absent` comes from the saved policy, not the execute request. `false` selects forward deployment; `true` cleans up policy-owned artifacts. Cleanup is supported from `v3.0.1-alpha.107+`.
- Forward execution supports `specify_plugin`, `specify_plugin_pkg`, `project_plugin_pkg_to_hosts`, `specify_plugin_sub_config` and `specify_plugin_sub_config_template`. Other types can be saved but fail during execution calculation. See [Create](DeployPolicySvc_Create.md) for parameters.

| Spec with ensure_absent=true                                  | Cleanup scope                                                                                                                          |
| ------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| specify_plugin_pkg, project_plugin_pkg_to_hosts               | Find actual plugins by current policy ownership and plugin_pkg_name, then uninstall using recorded plugin names and hosts              |
| specify_plugin_sub_config, specify_plugin_sub_config_template | Find and delete sub-configurations by current policy ownership and plugin_name; do not delete main configurations or uninstall plugins |
| Other types                                                   | Calculation fails; the direction is not ignored to continue forward deployment                                                         |

- Cleanup is not filtered by current `scopes`, `placement_host_ids`, Spec version or process running status, so it can cover policy-owned artifacts on former targets or placement hosts. Artifacts owned by other policies or not owned by this policy are excluded.
- Sub-configuration cleanup uses recorded configuration details; the Spec need not repeat the original file list. Missing target hosts fail the entire calculation. Actual sub-configuration deletion still requires a running plugin, even when cleanup tasks are generated; deletion is not guaranteed for stopped or missing plugins.
- Forward and cleanup directions are calculated independently without cross-direction conflict arbitration. Do not configure opposing directions for the same artifact. Duplicate matches within a policy generate only one cleanup task per artifact.

#### Asynchronous execution

- Each execute call creates a new execution identity. Repeated or concurrent calls for the same policy do not share a workflow ID.
- Discovery may execute related policies. Each participating policy has its own execution record; this endpoint returns only the requested policy's workflow ID.
- Node/plugin child workflows are grouped by policy and action, not shared across policies. Strict sequencing between related policies is not guaranteed.
- The dispatch action does not retry automatically. A repeated execute request creates a new execution; there is no idempotency key or comprehensive duplicate-launch prevention guarantee.
- Invalid parameters, missing or disabled policies, and launch failures remain API errors. A successful response confirms launch, not child completion or machine convergence.
- Poll the [workflow list endpoint](DeployPolicySvc_WorkflowList.md) by parent workflow ID. Parent status describes only dispatch and never aggregates child results. Query linked children through their existing APIs before making a decision that requires deployment completion.
- Execute returns only `workflow_id`, not a `trigger_id` alias. No deploy-policy workflow retry or terminate API is exposed. Node Manager does not trigger the next policy automatically.
