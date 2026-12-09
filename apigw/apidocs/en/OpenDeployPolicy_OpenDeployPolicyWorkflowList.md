### Description

- API Version: v3.0.1-alpha.135+
- Required Permission: system_access (System Access), deploy_policy_history_view (View Deploy Policy History).
- Function: List authorized deploy policy executions as the authenticated user with pagination, exact filters, and an operation time range. Parent status describes dispatch, not child deployment results.
- This is a Backend user-state API. The API gateway authenticates the user and passes the tenant context; this is not an Application BFF login API. No username or tenant parameter is required in the request body.

### URL

POST /api/v3/open/deploy_policy/workflow/list

### Request Parameters

| Parameter                | Type   | Required | Description                                                                                    |
| ------------------------ | ------ | -------- | ---------------------------------------------------------------------------------------------- |
| page                     | object | No       | Required with a valid value when `only_count=false` or omitted                                 |
| only_count               | bool   | No       | Return only the matching count; `items` is empty                                               |
| exact_include_conditions | object | No       | Exact include filters; values within one field are alternatives, different fields are combined |
| operate_time_range       | object | No       | Filter operation start time using Unix timestamps in seconds                                   |

#### page

| Parameter | Type  | Required | Description                       |
| --------- | ----- | -------- | --------------------------------- |
| offset    | int32 | No       | Start position, starting from `0` |
| limit     | int32 | Yes      | Records per page, in `(0, 500]`   |

#### exact_include_conditions

| Parameter        | Type         | Required | Description                                                                       |
| ---------------- | ------------ | -------- | --------------------------------------------------------------------------------- |
| workflow_id      | string array | No       | Parent workflow IDs returned by the execution API                                 |
| deploy_policy_id | int64 array  | No       | Policy IDs, including executions discovered through related policies or schedules |
| status           | string array | No       | `running`, `success`, `failed`, `partial_failed`                                  |
| operator         | string array | No       | Historical operators, not an authentication parameter for this request            |

#### operate_time_range

| Parameter           | Type  | Required | Description                |
| ------------------- | ----- | -------- | -------------------------- |
| start_timestamp_sec | int64 | No       | Start timestamp in seconds |
| end_timestamp_sec   | int64 | No       | End timestamp in seconds   |

### Permissions

- `system_access` is always required. `deploy_policy` is a tenant-level top-level resource authorized by policy ID, not a business resource. A Scope's `bk_biz_id` is not its permission resource ID.
- The query first obtains policy IDs for which the user has `deploy_policy_history_view`, intersects them with requested policy IDs, and constrains the underlying query. `total`, `items` and `only_count=true` counts include only authorized policy records; unauthorized items are not merely hidden after pagination.
- No policy-history authorization or no intersection with requested policy IDs returns `total=0` and empty `items`. Filtering by `workflow_id` does not bypass policy-history authorization.
- Records from related policies or schedules are authorized using each record's own `deploy_policy_id`. Access to a parent record grants neither child workflow access nor policy create, update or execute permissions.

### Request Example

```json
{
  "page": { "offset": 0, "limit": 20 },
  "only_count": false,
  "exact_include_conditions": {
    "deploy_policy_id": [1001],
    "status": ["running", "success"]
  },
  "operate_time_range": {
    "start_timestamp_sec": 1717171200,
    "end_timestamp_sec": 1719859599
  }
}
```

To poll one execution, use `"exact_include_conditions": {"workflow_id": ["workflow-example"]}` without a status filter. To count matching records, set `only_count=true`; `page` can be omitted. Counts remain limited to authorized policies.

### Response Example

The parent dispatch succeeded. The linked plugin workflow may still be running.

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "total": 1,
    "items": [
      {
        "workflow_id": "workflow-example",
        "trigger_id": "trigger-example",
        "deploy_policy_id": 1001,
        "operator": "admin",
        "operate_time": 1717171200000,
        "finish_time": 1717171205000,
        "status": "success",
        "children": [
          { "type": "plugin", "workflow_id": "plugin-workflow-example" }
        ]
      }
    ]
  }
}
```

### Response Parameters

| Parameter  | Type   | Description                                                            |
| ---------- | ------ | ---------------------------------------------------------------------- |
| code       | int32  | API status code; `0` means the query succeeded, not deployment success |
| message    | string | API message                                                            |
| request_id | string | Request ID                                                             |
| error      | object | API error information; empty on success                                |
| permission | object | Permission information; empty without a permission error               |
| data       | object | Matching parent execution records within the authorized scope          |

#### data

| Parameter | Type         | Description                                                                      |
| --------- | ------------ | -------------------------------------------------------------------------------- |
| total     | int64        | Authorized matching parent count before pagination, not a child count            |
| items     | object array | Authorized parent records; empty for count-only queries or no authorized matches |

#### items[n]

| Parameter        | Type         | Description                                                                                         |
| ---------------- | ------------ | --------------------------------------------------------------------------------------------------- |
| workflow_id      | string       | This policy execution's parent workflow ID                                                          |
| trigger_id       | string       | Trigger association; not an alias for `workflow_id` and not returned by execute                     |
| deploy_policy_id | int64        | Policy associated with the execution; also the resource ID for policy-history permissions           |
| operator         | string       | Operator                                                                                            |
| operate_time     | int64        | Unix timestamp in milliseconds                                                                      |
| finish_time      | int64        | Unix timestamp in milliseconds; `0` while unfinished                                                |
| status           | string       | `running`, `success`, `failed`, or `partial_failed`; describes only the parent's dispatch operation |
| children         | object array | Successfully launched and linked child workflows; no child status or progress aggregation           |

#### children[n]

| Parameter   | Type   | Description                                                  |
| ----------- | ------ | ------------------------------------------------------------ |
| type        | string | `node` or `plugin`                                           |
| workflow_id | string | Child workflow ID; identify a child by `(type, workflow_id)` |

### Status and Limits

| Parent operation state | status           | Meaning                                                                  |
| ---------------------- | ---------------- | ------------------------------------------------------------------------ |
| Unfinished             | `running`        | Dispatch has not finished                                                |
| Successful             | `success`        | Dispatch finished successfully, including when no changes were needed    |
| Failed or timed out    | `failed`         | Dispatch failed; already launched children may still run                 |
| Terminated             | `partial_failed` | Dispatch ended without normal completion; not a count of failed children |

- The parent tracks one dispatch operation. It never waits for or aggregates child status, and child retry does not reopen the parent.
- Status is synchronized in the background, not recalculated from children during list queries. Legacy records without status follow the same synchronization. A missing operation is allowed a one-minute grace period before an unfinished record becomes `failed`; an already terminal record keeps its result.
- `children` contains only successful launches whose links were recorded. Missing or unreadable child records do not change the parent status. Failed dispatch can leave already launched children running.
- Use the user-state [node](OpenNodeWorkflow_OpenNodeWorkflowList.md) or [plugin](OpenPluginWorkflow_OpenPluginWorkflowList.md) workflow API for child results. Their authentication and IAM permissions must be satisfied separately; a parent record does not grant child access.
- No authorized matching parent in the authenticated tenant returns an empty list, not proof of successful completion. Invalid requests and data read failures return API errors.
- This read-only API does not execute policies or operate child workflows. There is no automatic dispatch action retry and no deploy-policy workflow retry, terminate, distinct, or statistics API. A new execute request creates a new execution and is not an idempotent retry.
- Callers choose polling deadlines and continuation rules. Parent success is neither child completion nor a machine-health guarantee.

### Related APIs

- [List deploy policies](OpenDeployPolicy_OpenDeployPolicyList.md)
- [Preview a deploy policy](OpenDeployPolicy_OpenDeployPolicyPreview.md)
- [Application-state Execute API](DeployPolicySvc_Execute.md): execution semantics only, not a grant of API access. This user-state API group provides no write operations.
