### Description

- Available since: v3.0.1-alpha.135+
- Required permissions: system_access (System Access), deploy_policy_view (View Deploy Policy).
- Synchronously previews an enabled deploy policy as the authenticated user and returns each Target's identity and satisfied, unsatisfied or unmanaged status for each original Spec.
- This is a Backend user-state API. The API gateway authenticates the user and passes the tenant context; this is not an Application BFF login API. No username or tenant parameter is required in the request body.

### URL

POST /api/v3/open/deploy_policy/preview

### Request parameters

| Name             | Type  | Required | Description                                                                                                       |
| ---------------- | ----- | -------- | ----------------------------------------------------------------------------------------------------------------- |
| deploy_policy_id | int64 | Yes      | Non-negative policy ID in the current tenant. Zero identifies a specific policy; it does not select all policies. |

### Permissions

- `system_access` is always required. `deploy_policy_view` is explicitly checked for the requested `deploy_policy_id`; denial returns `PermissionDenied`, not an empty preview.
- `deploy_policy` is a tenant-level top-level resource authorized by policy ID, not a business resource. A Scope's `bk_biz_id` is not the resource ID for policy permissions.
- Related policies participating in calculation do not grant access to their declarations. The response contains only results for the requested policy, not related policy declarations.
- Original Specs may contain sensitive custom configuration context and configuration content. Treat them as sensitive configuration; do not log complete Specs or forward them to systems, users or tools that are not authorized to receive them.

### Request example

```json
{ "deploy_policy_id": 1001 }
```

### Response example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-example",
  "data": {
    "items": [
      {
        "spec": {
          "type": "specify_plugin",
          "param": {
            "plugin_name": "example",
            "version": "2.0",
            "custom_config_context": {}
          }
        },
        "results": [
          {
            "target": {
              "host": {
                "bk_host_id": 1
              },
              "service_instance": null
            },
            "status": "satisfied"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 2
              },
              "service_instance": null
            },
            "status": "unsatisfied"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 3
              },
              "service_instance": null
            },
            "status": "unmanaged"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 4
              },
              "service_instance": {
                "id": 101,
                "bk_module_id": 20
              }
            },
            "status": "satisfied"
          }
        ]
      }
    ]
  }
}
```

### Response fields

| Name                                                        | Type        | Description                                                                                                                                                               |
| ----------------------------------------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| code                                                        | int32       | Status code; zero means success                                                                                                                                           |
| message                                                     | string      | Request message                                                                                                                                                           |
| request_id                                                  | string      | Request ID                                                                                                                                                                |
| error                                                       | object      | Error details                                                                                                                                                             |
| permission                                                  | object      | Permission details                                                                                                                                                        |
| data                                                        | object      | Complete calculation result                                                                                                                                               |
| data.items                                                  | array       | Items in the requested policy's original Spec order; empty Specs produce an empty array                                                                                   |
| data.items[].spec                                           | object      | Original type and param; see [List Deploy Policies](OpenDeployPolicy_OpenDeployPolicyList.md) for the complete type and parameter definitions                             |
| data.items[].results                                        | array       | Unified target result list; [] when there are no targets                                                                                                                  |
| data.items[].results[].target                               | object      | Identity from this direction's calculation: Scope targets for forward policies, policy-owned artifact cleanup targets for cleanup policies                                |
| data.items[].results[].target.host                          | object      | Host identity, present for both host and service instance targets                                                                                                         |
| data.items[].results[].target.host.bk_host_id               | int64       | CMDB host ID                                                                                                                                                              |
| data.items[].results[].target.service_instance              | object/null | Service instance identity; null for host targets                                                                                                                          |
| data.items[].results[].target.service_instance.id           | int64       | CMDB service instance ID                                                                                                                                                  |
| data.items[].results[].target.service_instance.bk_module_id | int64       | CMDB module ID of the service instance                                                                                                                                    |
| data.items[].results[].status                               | string      | satisfied: retained with no change task for this Spec; unsatisfied: retained with a change task for this Spec; unmanaged: excluded by existing policy conflict resolution |

### Semantics and limits

- Every request rediscovers related policies and computes forward or cleanup results according to each saved `ensure_absent` value. There is no pagination or reuse of execution history. Related policies participate, but only the requested policy is returned.
- Forward policies retain Scope calculation, deduplication, conflict resolution and analysis. All Specs in a policy share the target set. Cleanup tasks generated outside a forward policy's Scope do not add response targets.
- Cleanup policies do not reselect their cleanup range from Scope. Targets are the union of hosts with actual policy-owned plugin or sub-configuration cleanup tasks matching the policy's Specs, including former Scope or placement hosts. With no matching artifacts, every Spec has empty results rather than satisfied entries for all original Scope hosts.
- Cleanup Specs share this host set, but status follows tasks assigned to each Spec. Duplicate artifact matches belong only to the first matching Spec, so satisfied for one Spec does not mean another Spec has no cleanup tasks. Cleanup targets have host identity and null service_instance.
- Satisfaction uses execute's existing task decisions, including skips and deduplication, without extra configuration-content, process-health or on-host file checks. Satisfied is not a health check or proof of a successful past deployment. Unsatisfied indicates pending work, not guaranteed task success or host convergence.
- Each Spec's results are sorted by host ID, then module ID; empty lists serialize as []. Identity fields come from the calculation; response construction makes no additional CC queries.
- The four supported cleanup types, policy-ownership filters, absence of current scope/version/running-status filters and sub-configuration deletion limits match the [application-state Execute API](DeployPolicySvc_Execute.md). This link explains execution semantics only and does not grant access to that API. There is no cross-direction conflict arbitration; do not configure opposing directions for the same artifact.
- The query does not execute change tasks, create triggers, operations or workflows, or update execution timestamps or dsu_id. It does not provide user-state create, update or execute capabilities.
- Invalid input, missing or disabled policies, discovery errors, CC failures and analysis errors fail the entire request without partial results.
- Results reflect existing data sources at query time without active host probing or an atomic cross-source snapshot. Runtime depends on Scope size, related policies and dependencies; existing request cancellation and timeout limits apply.
