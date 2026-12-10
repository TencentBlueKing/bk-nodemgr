---
name: bk-nodemgr-api-doc
metadata:
  internal: true
description: Use when writing, updating, or reviewing standardized bilingual API reference documentation under apigw/apidocs/{zh,en}/ for bk-nodemgr Proto APIs. Not for Proto source comments alone (bk-nodemgr-proto), endpoint scaffolding (api-scaffold), gateway sync configuration (bk-nodemgr-apigw-sync), or release changelogs (bk-nodemgr-changelog-doc).
---

# bk-nodemgr API Doc

为 bk-nodemgr 项目的 Proto API 编写、更新或审阅标准化双语参考文档，输出到 **`apigw/apidocs/{zh,en}/<OperationId>.md`**，供 API Gateway 与接口门户展示。

## 必须使用本 skill

在以下场景必须使用本 skill：

- 为新增或已有 Proto API 编写、补充、更新 `apigw/apidocs/{zh,en}/` 双语参考文档
- 接口入参、返回结果、权限或行为发生变更，需要同步更新 API 文档版本号、正文说明及底部变更历史
- 审阅 `apigw/apidocs/{zh,en}/` 的字段语义、枚举完整性、版本号规则、变更历史或双语一致性

不要用于：

- 仅修改或审阅 `proto/**` 源注释及其 Swagger/APIGW 投影，使用 `bk-nodemgr-proto`（本 skill 仍负责完整双语参考文档，不能以 Proto 注释替代语义交叉验证）
- 搭建新接口协议层脚手架，使用 `api-scaffold`
- 调整 `apigw/definition.yaml`、`apigw/resources.yaml` 或 `apigw-sync` 镜像/脚本，使用 `bk-nodemgr-apigw-sync`
- 编写发布日志或大版本概览，使用 `bk-nodemgr-changelog-doc` 或 `bk-nodemgr-version-overview`
- 通过 `bk-cli` 调试或调用已部署的网关接口，使用 `bk-nodemgr-api-debug`

## Source Anchors

执行前先读取适用 `AGENTS.md`（根目录及对应服务/proto 目录），再按需检索以下项目锚点：

- `proto/**`：Service/RPC、Request/Response 消息、HTTP 绑定与字段定义
- `docs/api/swagger/<service>/api/v3/*.swagger.json`（及 `callback/*.swagger.json`）：核对 `operationId`、URL 路径与 HTTP 方法
- `pkg/types/*.go`、`pkg/proto/**`、`internal/*/router/api-v3/`：核实枚举常量、校验规则、默认值、多态 `Struct` 实际结构及字段约束
- `internal/backend/auth/action.go`、`support-files/bkiamv3/templates/0003_bk_nodemgr_actions.json.tpl`：核实 `action_id`、`ActionDisplayName` 中文权限名与 `name_en` 英文权限名
- `docs/concepts/`（如 `glossary.md`、`version_management.md`）：核对领域术语与版本号规则
- `apigw/apidocs/{zh,en}/`：同类接口文档的格式与表达基线
- `docs/developer/api_doc_template.md`、`docs/developer/api_doc_example.md`：基础章节结构参考（**注意**：本 skill 的“开头版本号直接覆写”、“文档最下部变更历史”、“权限格式”与“未确认信息不得占位/落盘”规则优先于旧模板中的对应说明）
- `bk-nodemgr-audience-boundary`：区分面向调用方的正文与面向编写者的待核实事项

## 输出契约与目录规范

- **一个 API 一对双语文档**：
  - 中文版：`apigw/apidocs/zh/<OperationId>.md`
  - 英文版：`apigw/apidocs/en/<OperationId>.md`
- **文件命名（基于 Swagger `operationId`）**：
  - 运行 `.agents/skills/bk-nodemgr-api-doc/scripts/get_doc_filename.py <url> [method]` 获取标准文件名
  - 示例：`.agents/skills/bk-nodemgr-api-doc/scripts/get_doc_filename.py /api/v3/node/agent/install POST` → `NodeAgent_NodeAgentInstall.md`
- **模板变体选择**：

| API 类型 | 模板变体 | 典型场景 |
| --- | --- | --- |
| 简单 CRUD / 操作 | 基础模板 | create, update, delete, get, execute |
| 列表查询 | 复杂查询模板 | list（含分页与过滤条件） |
| 文件操作 | 文件操作模板 | upload, download |

- **双语一致性（Locale Contract）**：中英文文档必须保持相同的版本、权限、URL、字段语义、约束、示例与变更历史，不在翻译时增减事实。标准章节标题对应关系：

| 中文章节 | English Section |
| --- | --- |
| `### 描述` | `### Description` |
| `### URL` | `### URL` |
| `### 输入参数` | `### Input Parameters` / `### Request Parameters` |
| `### 调用示例` | `### Request Example` |
| `### 响应示例` | `### Response Example` |
| `### 响应参数说明` | `### Response Parameters` |
| `### 变更历史` | `### Change History` |

## 版本号与变更历史规范（核心）

### 1. 文档开头版本号（`该接口提供版本` / `API Version`）

**查询下一预发布候选版本**：运行 `.agents/skills/bk-nodemgr-api-doc/scripts/get_version.sh` 返回基于最新 git tag 推算的**下一预发布候选版本**（`latest_tag + 1`，例如最新 tag 为 `v3.0.1-alpha.134` 时输出 `v3.0.1-alpha.135+`）。仅在已确认本次变更合入下一预发布版本时使用；不可用于替代未确认的目标版本，也不可用于补写历史已发布接口的版本。

**直接覆写规则**：

- **首次新增接口**：填写首次提供该接口的版本号，例如 `- 该接口提供版本：v3.0.1-alpha.120+`（英文 `- API Version: v3.0.1-alpha.120+`）。
- **接口每次发生变更时**（包括入参或返回结果字段变化、权限调整或接口行为/限制变更）：**直接将文档开头的 `该接口提供版本` / `API Version` 修改为本次变更后的最新版本号**（例如从 `v3.0.0+` 直接改为 `v3.0.1-alpha.96+` 或 `v3.1.0+`）。
- **禁止做法**：
  - 禁止在开头保留原本的旧版本号，并在 `该接口提供版本` / `API Version` 下方另起一行（如 `- 版本变更：v3.0.1-alpha.96+ 新增 xxx 参数` 或 `- Version Changes: ...`）来记录变更版本。
  - 若更新已有文档时发现开头仍残留旧版 `- 版本变更：` / `- Version Changes:` 行，应将开头版本号直接更新为最新变更版本号、移除开头的版本变更行，并将历史变化记录（含字段、权限、行为等所有变更）统一迁移整理到文档最下部的 `### 变更历史` / `### Change History` 表格中，不丢失既有演变脉络。
- **版本未确认时**：向编写者核实接口首次提供或本次变更的目标版本；未确认前不用 `get_version.sh` 的候选版本猜测替代，也不写入最终 `apigw/apidocs/{zh,en}/` 路径。

### 2. 文档最下部变更历史（`### 变更历史` / `### Change History`）

**位置与触发条件**：

- **首次提供的新接口文档**：不写 `### 变更历史` / `### Change History` 章节（首次发布尚无后续版本变更，不添加空章节或“首次提供接口”占位行）。
- **后续发生版本变更时**（不限于入参和返回结果，涵盖入参、返回结果、权限及接口行为/限制调整）：必须在整篇文档的**最下部**（最后一个 `###` 章节，位于 `### 响应参数说明` / `### Response Parameters` 及其嵌套说明，以及所有补充语义/限制章节之后）新增或追加该章节。

**内容要求**：记录当前版本及历史版本的全部变更内容，每条记录必须包含**版本号**、**作用域**、**变更对象**、**变化动作**和**变更说明**：

| 维度 | 中文规范 | English Specification |
| --- | --- | --- |
| 章节标题 | `### 变更历史` | `### Change History` |
| 表格列名 | `版本号 \| 作用域 \| 变更对象 \| 变化动作 \| 说明` | `Version \| Scope \| Target \| Action \| Description` |
| 作用域 | `入参`、`返回结果`、`权限`、`行为` | `Input`, `Response`, `Permission`, `Behavior` |
| 变更对象 | 字段变更填精确字段路径（如 `` `unbind_agent_id` ``、`` `data.total` ``）；权限变更填 `action_id`（如 `` `plugin_history_view` ``）；行为变更填能力/规则项（无单一对象时填 `-`） | Exact field path for input/response changes (e.g. `` `unbind_agent_id` ``, `` `data.total` ``); `action_id` for permission changes; capability/rule name or `-` for behavior changes |
| 变化动作 | `新增`、`修改`、`废弃`、`移除` | `Added`, `Modified`, `Deprecated`, `Removed` |
| 排序规则 | 按版本号从新到旧倒序排列（最新变更在最前）；同版本建议按 `入参` → `返回结果` → `权限` → `行为` 排列 | Reverse-chronological by version (newest first); within a version, order `Input` → `Response` → `Permission` → `Behavior` |

- **什么情况记为 `修改` / `Modified`**：字段类型/必选性/枚举值/默认值/结构/业务语义变更，既有鉴权动作替换，或接口既有行为/限制调整。
- **更新既有接口文档时**：在最下部表格顶部追加本次版本的变更记录；保留历史版本变更记录，不丢失既有演变脉络。

**中文示例**（以 `PluginWorkflow_PluginWorkflowOperationList` 的多版本变更为例）：

```markdown
### 变更历史

| 版本号 | 作用域 | 变更对象 | 变化动作 | 说明 |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.83+ | 权限 | `plugin_history_view` | 修改 | 鉴权动作由 `plugin_operate` 调整为 `plugin_history_view` |
| v3.0.1-alpha.18+ | 入参 | `exact_include_conditions.bk_biz_id` | 新增 | 新增业务 ID 条件字段 |
| v3.0.1-alpha.13+ | 返回结果 | `permission` | 新增 | 新增权限响应字段 |
```

**English Example** (same endpoint `PluginWorkflow_PluginWorkflowOperationList`):

```markdown
### Change History

| Version | Scope | Target | Action | Description |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.83+ | Permission | `plugin_history_view` | Modified | Changed required authorization action from `plugin_operate` to `plugin_history_view` |
| v3.0.1-alpha.18+ | Input | `exact_include_conditions.bk_biz_id` | Added | Added business ID filter field |
| v3.0.1-alpha.13+ | Response | `permission` | Added | Added `permission` response field |
```

## 权限格式规范

- **中文格式**：`action_id（中文名）`，多个权限用顿号分隔；无权限写 `无`。
  - 示例：`agent_operate（操作 Agent）、networkunit_use_for_agent（使用管控单元部署 Agent）`
- **英文格式**：`action_id (English Name)`，多个权限用逗号分隔；无权限写 `None`。
  - 示例：`agent_operate (Operate Agent), networkunit_use_for_agent (Use Network Unit for Agent)`
- **查找步骤**：在 handler 中搜索 `h.authorizer.Check` 或 `auth.ActionXxx` → 在 `internal/backend/auth/action.go` 查找常量定义及 `ActionDisplayName` 中文名 → 在 `support-files/bkiamv3/templates/0003_bk_nodemgr_actions.json.tpl` 查找对应 `id` 的 `name_en` 英文名。

## 工作流程与交叉验证

完整 8 阶段流程见 [references/workflow.md](references/workflow.md)，核心步骤如下：

1. **确定范围**：使用 `sequential-thinking` 明确目标 API、变更版本与模板类型；仅更新目标接口，不静默批量改写无关历史文档。
2. **收集资料**：依次阅读 `proto/**`、Swagger JSON、`pkg/types/*.go`、`pkg/proto/**`、`internal/*/router/api-v3/` 及 `docs/concepts/`。
3. **选择模板与命名**：运行 `get_doc_filename.py` 确认文件名；基于已确认的发布目标确定版本号（若已确认合入下一预发布版本，可运行 `get_version.sh` 获取候选版本 `latest_tag + 1`）。
4. **编写正文与变更历史**：按模板编写描述（开头版本号直接写最新版本号）、URL、输入/响应参数及示例；若接口后续发生了版本变更（入参、返回结果、权限或行为调整），在文档最下部维护 `### 变更历史` / `### Change History`（首次提供的新接口不写该章节）。
5. **交叉验证（关键）**：Proto 只是起点，必须使用 `codegraph_explore`（`projectPath` 为当前仓库绝对路径）及代码搜索验证字段真实语义：

| 字段类型 | 风险 | 验证方法 |
| --- | --- | --- |
| `repeated string` | 可能是预定义枚举而非自由标签 | 查找对应 Go 类型、`const` 与 `Validate()` |
| `string`（注释为枚举） | 枚举值可能不完整 | 在 `pkg/types/`、`pkg/proto/` 查全量常量与分支 |
| `google.protobuf.Struct` / 嵌套 `object` | 多态结构或隐藏关联约束 | 查所有变体实现与转换/校验逻辑 |

6. **双语生成与审查**：同步输出中英文两份文档并逐项对照检查清单。

## 缺失信息与读者边界

遵循 `bk-nodemgr-audience-boundary`：

- 宁可少写并向编写者报告缺口，也不要猜测业务语义、枚举值或版本归属，更不要将 `待确认`、核实清单或内部审查口吻写入面向调用方的正文、脚注或 frontmatter。
- 当版本、权限、关键字段语义或有效枚举值无法验证时，只在对话或经用户同意的独立草稿位置提供已证实内容，不写入最终 `apigw/apidocs/{zh,en}/` 路径；将具体缺口和核实来源单独交付给编写者。
- 已证实且影响调用方使用的约束或限制，必须保留在正文中。

## Quick Review Checklist

- [ ] 文件名正确（已运行 `.agents/skills/bk-nodemgr-api-doc/scripts/get_doc_filename.py` 确认与 `operationId` 一致）
- [ ] 开头的 `该接口提供版本` / `API Version` 已直接更新为本次变更的已确认最新版本号（如已确认合入下一预发布版本，已用 `get_version.sh` 获取候选版本 `latest_tag + 1`），未在开头保留旧版本或附带 `- 版本变更` 行
- [ ] 若本次涉及版本变更（入参、返回结果、权限或行为调整），文档最下部已包含 `### 变更历史` / `### Change History` 章节，完整记录版本号、作用域（`入参`/`返回结果`/`权限`/`行为`）、变更对象、变化动作（`新增`/`修改`/`废弃`/`移除`）及说明并按版本倒序排列；首次提供的新接口文档未添加冗余的变更历史章节
- [ ] 中英文两份文档均已同步生成/更新（`apigw/apidocs/{zh,en}/`），事实、版本号、权限与变更历史一致
- [ ] 权限格式符合 `action_id（中文名）` / `action_id (English Name)`，中英文名已分别核对 `action.go` 与 `0003_bk_nodemgr_actions.json.tpl`
- [ ] 所有字段、类型、必选性、枚举值与多态/嵌套结构已通过 Go 类型和转换/校验代码交叉验证，JSON 示例合法且与参数表一致
- [ ] 未确认的版本、权限或字段语义已单独交给编写者，未写入最终发布路径

## Evals

`evals/evals.json` 覆盖：新接口首次提供时的双语文档生成（无冗余变更历史）、字段变更时直接覆写开头版本号并在底部追加变更历史、旧文档开头 `版本变更`（含权限/行为等非字段变更）迁移整理、以及契约/版本未确认时的读者边界门禁。

## Cross-References

- `bk-nodemgr-proto`：Proto 源注释、命名/tag 规则及 Swagger/APIGW 投影检查
- `api-scaffold`：接口协议层脚手架（Step 0 创建占位文档，实现完成后交回本 skill 补全）
- `bk-nodemgr-apigw-sync`：`apigw/definition.yaml`、`apigw/resources.yaml` 与 `apigw-sync` 集成面调整
- `bk-nodemgr-apigw-mcp`：APIGW MCP 服务与工具契约描述（`apigw/apidocs/` 不替代运行时 tool 元数据）
- `bk-nodemgr-api-debug`：使用 `bk-cli` 构造与调试已部署网关接口
- `bk-nodemgr-audience-boundary`：读者正文与编写者核实事项分流
- `bk-nodemgr-agent-information-architecture`：`apigw/apidocs/{zh,en}` 与 `docs/**` 的落点边界
- `bk-nodemgr-changelog-doc`：版本发布说明与 changelog 编写
