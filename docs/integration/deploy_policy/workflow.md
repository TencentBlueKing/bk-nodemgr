# 部署策略工作流接入指南

本文面向通过 API 执行部署策略的第三方平台开发者，说明如何跟踪单次执行、解读父流程状态，以及在需要确认部署完成时查询子流程。

## 执行策略、观察分发、检查子流程

部署策略工作流用于跟踪**某个策略的一次执行**，而不是查询该策略的全部历史任务。**普通任务的父流程成功只表示分发完成。** 如果本轮发起了[同机组合任务](specify_plugin_pkg_and_apply_sub_config.md)，父流程还会等待这些组合子流程的结果，但不等待普通子流程。

1. 执行策略 A，保存响应中的 `data.workflow_id`。
2. 调用 `POST /api/v3/deploy_policy/workflow/list`，在 `exact_include_conditions.workflow_id` 中传入该 ID。
3. 当 `status=running` 时，在调用方设定的期限内等待并继续查询。轮询单次执行时不要添加状态过滤，以免状态变化后查不到记录。
4. 当 `status=success` 时，根据 `children` 判断是否需要继续查询子流程，详见[解读父流程状态](#解读父流程状态)。遇到 `failed` 或 `partial_failed` 时，按分发异常处理，不要继续等待 `children` 补齐。
5. 接口报错、没有匹配记录或返回未知状态时，不得据此认定执行完成；应按调用方的失败策略排查或重试查询。

Node Manager 不会在 HTTP 请求中阻塞等待部署完成，也不会根据 A 的结果自动串行执行 B，或撤销调用方已经发起的后续操作。

```mermaid
flowchart TD
    A[Execute policy A] --> B{API succeeded?}
    B -->|No| E[Handle API error; do not advance]
    B -->|Yes| C[Save workflow_id and query list]
    C --> D{Query succeeded and record found?}
    D -->|No| E
    D -->|Yes| S{status}
    S -->|running| W[Wait within caller deadline]
    W --> C
    S -->|unrecognized| U[Investigate; do not infer completion]
    S -->|success| N[Inspect children if deployment completion is required]
    N --> P[Apply caller continuation rule]
    S -->|failed or partial_failed| F[Apply caller failure policy]
    classDef decision fill:#FFD700,stroke:#333,color:#000
    classDef error fill:#FFB6C1,stroke:#333,color:#000
    class B,D,S decision
    class E,U,F error
```

## 标识与执行范围

| 标识                              | 含义                                                            |
| --------------------------------- | --------------------------------------------------------------- |
| `deploy_policy_id`                | 持久化的策略定义 ID；后续执行仍可使用同一 ID                    |
| execute 返回的 `data.workflow_id` | 请求中指定策略本次执行的父流程 ID；用于精确查询执行记录         |
| 列表项的 `trigger_id`             | 关联的触发器 ID，不是父流程 ID 的别名                           |
| 列表项的 `children[].workflow_id` | 关联的 node/plugin 子流程 ID；通过对应的现有工作流 API 查询详情 |

每次成功发起 execute 都会创建新的执行标识，包括对同一策略的并发调用。分发动作不会自动重试。对结果不确定的 execute 请求再次调用，可能创建另一轮执行，不能把它当作幂等查询。

执行时仍会发现并处理关联策略。每个参与策略都有自己的父流程记录，但同一轮发现的关联策略跟踪同一个分发操作，因此父状态不是某个策略的独立部署结果。execute 只返回请求中指定策略的父流程 ID；关联策略及定时执行的历史记录可通过列表接口的 `deploy_policy_id`、`status`、`operator` 和 `operate_time_range` 条件查询。

当前 node/plugin 子流程按策略拆分，不跨策略合并；一个策略仍可能对应多个子流程。**子流程按策略拆分不等于策略执行隔离**：执行 A 时，关联发现可能已经把 B 纳入同一轮分发，早于调用方显式执行 B。若要求“A 部署完成后才执行 B”，不能只依赖 A 的父状态，还必须考虑关联策略的执行范围和子流程结果。

## 最小 curl 模板

前提：已安装 `curl` 和 `jq`，已有启用的部署策略，并具备当前环境要求的 API 认证上下文。下面的模板只展示业务请求，需按实际部署补充认证与租户上下文；本页不定义通用网关地址、认证 header 或租户 header。

先执行一次策略，检查接口结果后提取新的父流程 ID。以下脚本使用 Bash：

```bash
set -euo pipefail

BK_NODEMGR_API_BASE="${BK_NODEMGR_API_BASE:?请设置 API 基础地址}"
DEPLOY_POLICY_ID="${DEPLOY_POLICY_ID:?请设置已有且启用的策略 ID}"

EXECUTE_RESPONSE="$(curl --fail-with-body --silent --show-error \
  -X POST "${BK_NODEMGR_API_BASE}/api/v3/deploy_policy/execute" \
  -H 'Content-Type: application/json' \
  --data "$(jq -n --argjson id "${DEPLOY_POLICY_ID}" '{deploy_policy_id: $id}')")"

WORKFLOW_ID="$(printf '%s' "${EXECUTE_RESPONSE}" | jq -er '
  if .code == 0 then
    .data.workflow_id | select(type == "string" and length > 0)
  else error("执行策略接口失败") end
')"
```

随后轮询同一个父流程 ID。下面的查询间隔、请求超时和次数上限只是调用方示例，不是服务端时效保证；`MAX_POLLS` 限制查询次数，不是总耗时，实际耗时还包含每次请求和等待。需要严格截止时间时，调用方应另行控制总期限。

接口报错、没有匹配记录或返回未知状态时，示例立即退出，不会自动执行下一条策略。

```bash
set -euo pipefail

BK_NODEMGR_API_BASE="${BK_NODEMGR_API_BASE:?请设置 API 基础地址}"
WORKFLOW_ID="${WORKFLOW_ID:?请使用 execute 返回的父流程 ID}"
POLL_INTERVAL_SECONDS=5
MAX_POLLS=60

for ((attempt = 1; attempt <= MAX_POLLS; attempt++)); do
  RESULT="$(curl --fail-with-body --silent --show-error \
    --connect-timeout 10 --max-time 30 \
    -X POST "${BK_NODEMGR_API_BASE}/api/v3/deploy_policy/workflow/list" \
    -H 'Content-Type: application/json' \
    --data "$(jq -n --arg id "${WORKFLOW_ID}" '{page: {offset: 0, limit: 1}, exact_include_conditions: {workflow_id: [$id]}}')")"

  STATUS="$(printf '%s' "${RESULT}" | jq -er '
    if .code != 0 then error("查询工作流接口失败")
    elif (.data.items | length) != 1 then error("未找到父流程记录")
    else .data.items[0].status | select(type == "string" and length > 0) end
  ')"

  case "${STATUS}" in
    success)
      printf '%s\n' "${RESULT}"
      exit 0  # 仍需检查普通子流程和机器侧状态。
      ;;
    failed|partial_failed)
      printf '%s\n' "${RESULT}" >&2
      exit 1
      ;;
    running)
      if ((attempt < MAX_POLLS)); then sleep "${POLL_INTERVAL_SECONDS}"; fi
      ;;
    *)
      printf '未知状态：%s\n' "${STATUS}" >&2
      exit 2
      ;;
  esac
done

printf '工作流 %s 已达到查询次数上限\n' "${WORKFLOW_ID}" >&2
exit 3  # 调用方停止查询不会取消执行。
```

## 解读父流程状态

列表响应包含 `data.total` 和 `data.items`。每条记录包含父流程 ID、触发器 ID、策略 ID、操作人、操作和结束时间、`status` 及子流程关联。请求时间范围使用**秒**，响应时间戳使用**毫秒**；未完成时 `finish_time=0`。完整字段及示例见[工作流列表 API](../../../apigw/apidocs/zh/DeployPolicySvc_WorkflowList.md)。

| 父流程分发操作           | `status`         | 调用方应如何理解                           |
| ------------------------ | ---------------- | ------------------------------------------ |
| 未完成                   | `running`        | 在调用方期限内继续等待                     |
| 成功，包括无需变更的情况 | `success`        | 分发完成，子流程仍可能运行                 |
| 失败或超时               | `failed`         | 按分发失败处理，已经发起的子流程仍可能运行 |
| 被终止                   | `partial_failed` | 分发被中断，不表示失败子流程的比例         |

父流程跟踪一次分发操作。普通子流程不参与父状态计算。若该操作启动了同机组合子流程，父流程在等待期间保持 `running`；任一组合子流程失败或部分失败，会在其余组合子流程结束后使父流程失败。等待超时也按失败处理，已启动的任务仍可能继续执行。共享一次操作的关联策略会看到相同的操作结果。重试子流程不会重新打开父流程。

`children` 只包含启动成功且关联已记录的子流程，以 `(type, workflow_id)` 标识，其中 `type` 为 `node` 或 `plugin`。它不包含子流程状态、缺失记录标记或完成数量。

- **关联写入失败**：普通任务停止后续分发；同机组合任务继续处理独立批次，并等待已启动的组合子流程。共享该分发操作的父流程都会标记为 `failed`。已启动的子流程不会被撤销，已记录的关联会保留，但 `children` 可能不完整。即使列表为空，也不要据此重新执行策略。
- **分发成功**：`status=success` 且 `children` 为空时，该策略本轮没有需要等待的子流程，不代表没有发生任何变更。此判断只适用于启用上述失败处理后发起的执行；旧版本的成功记录仍可能缺少关联。

状态由后台异步同步，列表查询本身不会刷新分发状态或重新计算子流程结果，不应据此假定固定的完成或可见时间。缺少状态的旧记录也经过同一同步流程；未完成记录对应的分发操作缺失时，会在自操作开始时间算起的一分钟宽限期后标记为 `failed`。已有终态记录在对应操作缺失时保留原结果。

需要确认子流程完成时，通过现有 [node workflow API](../../../apigw/apidocs/zh/NodeWorkflow_NodeWorkflowList.md) 或 [plugin workflow API](../../../apigw/apidocs/zh/PluginWorkflow_PluginWorkflowList.md) 查询关联工作流，再按业务规则判断。子流程接口的认证和 IAM 权限不变；父流程可见不代表拥有子流程访问权限，无法访问或缺失的子流程都不能视为成功。

## 错误、重试与限制

- 当前租户内没有匹配父记录时返回空列表。无效请求和数据读取失败返回接口错误。这些结果都不能证明执行完成。
- 父流程列表沿用现有身份认证、`system_access` 权限检查和租户隔离，不增加独立的部署策略工作流 IAM action，也不返回按子流程权限过滤的状态汇总。
- `only_count=true` 只返回父流程数量，`items` 为空，不能用于轮询状态。查询记录时应传入有效分页参数，`page.limit` 范围为 `(0, 500]`。
- 分发动作不自动重试，也不提供部署策略工作流的公开 retry、terminate、distinct 或 statistics API。
- 不提供阻塞等待、自动串行执行、回滚或全面的重复发起防护。再次 execute 是新的执行，不是对原执行的幂等重试。
- 父流程成功既不表示子流程完成，也不保证机器持续健康。仍需保留所选 spec mode 要求的机器侧检查。

## 接口与契约参考

- [接入总览](README.md)
- [执行部署策略 API](../../../apigw/apidocs/zh/DeployPolicySvc_Execute.md)
- [工作流列表 API](../../../apigw/apidocs/zh/DeployPolicySvc_WorkflowList.md)
- [Backend Proto](../../../proto/backend/api/v3/deploy_policy.proto)
- [Application Proto](../../../proto/application/api/v3/deploy_policy.proto)
- [Backend Swagger](../../api/swagger/backend/api/v3/deploy_policy.swagger.json)
