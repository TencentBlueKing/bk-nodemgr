---
name: bk-nodemgr-apigw-mcp
metadata:
  internal: true
description: Use when defining or reviewing bk-nodemgr APIGW MCP rules, including server descriptions, tool contracts, OpenAPI projection, and Agent information reachability. Not for apigw-sync integration, gateway synchronization/publication, standalone MCP servers, or OpenCode MCP configuration.
---

# bk-nodemgr APIGW MCP

## Scope

This skill owns the project's APIGW MCP definition rules, independently of gateway synchronization. Its current rules cover description ownership, tool contracts and information reachability; extend this skill when additional MCP definition rules are agreed. Synchronization mechanics belong to `bk-nodemgr-apigw-sync`.

## Core standard

Treat APIGW as the project's MCP delivery path. Classify information by **purpose, owning layer, and verified reachability**, not by how much prose fits in the service overview.

**Sent by the server ≠ received by the client ≠ included in model context ≠ enforced by the backend.**

## Information ownership

| Layer                    | Owns                                                                                                                     | Does not establish                                             |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------- |
| Server overview          | Intended scenarios, distinction from adjacent MCPs, overall access/operation boundaries, high-impact cross-tool cautions | That the model sees the overview or follows it as instructions |
| Tool description         | Action and target, semantic preconditions, result interpretation, tool-specific limits and sensitive-data cautions       | Authorization, redaction or other backend enforcement          |
| Input schema             | Input shape, required fields, types, allowed values and parameter descriptions                                           | Complete business semantics or output interpretation           |
| Human API docs           | Full examples, response reference, detailed usage and integration guidance                                               | Automatic inclusion in runtime tools or model context          |
| Backend / gateway policy | Actual identity, tenant, permission, mutation and data-exposure controls                                                 | Safety merely because a description says read-only or private  |

Place a constraint needed for safe or correct use in the relevant tool contract, even if summarized in the overview. Use schema for structural constraints and description for semantic limits. Verify that the actual client exposes these to the model. Do not rely solely on overview text, Markdown docs, or an assumed `outputSchema`.

## Working pattern

1. **Discover:** read scoped rules, the target catalog entry, selected OpenAPI operations and comparable local MCPs. Identify callers and permissions from API/auth evidence, not the service name or MCP title.
2. **Trace:** inspect the APIGW runtime projection and actual client's model-context behavior before promising visibility. Use [APIGW projection reference](references/apigw-projection.md) for source anchors and version limits; do not confuse the sync image version with the gateway runtime.
3. **Classify:** assign each fact to the table above. Reject duplicate API/parameter inventories in the overview. Keep essential per-tool restrictions discoverable at the tool layer.
4. **Write:** use compact labeled phrases for catalog descriptions, following the local `|场景:...` / `|边界:...` style. Add a judgment or sensitive-data label only when it changes use. Preserve negation, scope and material risks; complete sentences are optional.
5. **Change narrowly:** correct the owning metadata/source, not a caller-side workaround. Follow the existing Proto/Swagger import and exported-resource workflow. Preserve resource selection, identity, visibility and permission policy unless explicitly authorized to change them. Do not hand-edit generated files or add a parallel MCP implementation.
6. **Verify:** compare the intended contract against local metadata, target-stage protocol responses and the client's model-bound tool registration as available. Report unverified layers rather than claiming end-to-end acceptance. Do not synchronize, deploy or publish without separate authorization.

## Example: system diagnosis overview

Use the actual catalog and API semantics as evidence; this is an expression pattern, not a fixed resource inventory:

```text
|场景:平台调度异常、全局配置与启动配置核对；非节点/插件部署诊断
|判断:父实例成功≠子任务成功；保存值/命中实例启动配置≠最终生效保证；不推断副本一致
|敏感:全局配置跨租户共享、可能未脱敏；限制记录与转发
|边界:内部维护、非公开、用户态、只读；需对应权限；不修改配置或任务
```

The relevant scheduling tools still need the parent/child result caveat. Configuration tools still need their own value semantics and sensitive-data limits. This deliberate local repetition protects tool use when the client omits the server overview; it is not a reason to repeat every tool in the overview.

## Routing

- `bk-nodemgr-apigw-sync`: catalog assembly, stage overrides, sync image/scripts, Helm/build integration.
- `bk-nodemgr-proto`: API contract comments and Swagger projection sources.
- `bk-nodemgr-api-doc`: bilingual endpoint references; not a substitute for tool metadata.
- `bk-nodemgr-api-debug`: authorized runtime API investigation.
- `bk-nodemgr-audience-boundary`: separate caller-needed facts from author-only verification notes.

## Delivery

Report the changed layer, supporting local/upstream evidence, checks actually run, and remaining runtime/client uncertainty. Preserve the requested scope: an overview-only edit does not authorize a broad API rewrite; report tool-contract gaps separately when outside scope.

Validation scenarios: `evals/evals.json` covers overview-only caveats, runtime/client version confusion, and concise phrase-based descriptions. Keep evaluation outputs outside git.
