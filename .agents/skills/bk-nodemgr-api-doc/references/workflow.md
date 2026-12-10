# API 文档编写详细流程

完整的 bk-nodemgr API 文档编写 8 阶段流程。

## 阶段 1: 理解需求

**目标**: 明确文档编写或更新的目的与范围

**步骤**:

1. 确认目标 API 范围（新建接口文档或更新既有接口文档）
2. **明确中英文分离要求**: 每个 API 必须维护 2 个文档（中文版 `apigw/apidocs/zh/` + 英文版 `apigw/apidocs/en/`）
3. 阅读模板规范 (`docs/developer/api_doc_template.md`) 与项目现有同类 `apigw/apidocs/{zh,en}/` 文档
4. **注意与旧模板的规则差异**: 旧模板与部分历史文档可能在开头保留旧版本并附带 `版本变更`，或允许权限留空/填“待补充”；编写或更新文档时必须遵循本 skill 的规范——开头 `该接口提供版本` / `API Version` 直接覆写为最新版本号，历史版本变更（字段、权限、行为等）统一记录在文档最下部的 `变更历史` / `Change History`，权限按权威定义填写，未确认信息不占位也不落盘
5. 确定使用哪种模板变体（基础 / 复杂查询 / 文件操作）

## 阶段 2: 收集技术资料

**目标**: 深入理解 API 的技术实现和业务逻辑

**步骤**:

1. **阅读 Proto 定义** (必读)
   - 位置: `proto/<service>/api/v3/*.proto`（及 `proto/backend/callback/*.proto` 等）
   - 关注点: Service/RPC 方法、Request/Response 消息、字段类型和注释、URL 路径和 HTTP 方法
2. **阅读类型与转换定义** (必读)
   - 位置: `pkg/types/*.go`、`pkg/proto/<service>/api/v3/*.go`
   - 关注点: 业务模型结构、枚举类型和常量、`Validate()` 与转换逻辑、默认值和约束规则
3. **阅读概念文档** (推荐)
   - 位置: `docs/concepts/`
   - 关注点: 业务概念、术语（`glossary.md`）、版本格式（`version_management.md`）、使用场景
4. **查看路由与实现代码** (必读)
   - 位置: `internal/<service>/router/api-v3/` 及相关 service/storage
   - 关注点: 权限校验（`h.authorizer.Check`）、参数校验逻辑、异步或业务处理边界

## 阶段 3: 设计文档结构

**目标**: 规划文档的整体结构

**步骤**:

1. 选择合适的模板（基础 / 复杂查询 / 文件操作）
2. 规划文档章节（如存在执行/查询语义限制，放在响应参数说明之后、变更历史之前）
3. 设计参数说明方式（特别是嵌套对象、多态 `google.protobuf.Struct` 字段与枚举）
4. 若为更新既有接口：核对本次版本变更的全部内容（入参、返回结果、权限或行为/限制调整，标注新增 / 修改 / 废弃 / 移除），以及是否需要迁移旧文档开头的 `版本变更` 说明

## 阶段 4: 编写 API 文档

**目标**: 按照规范编写完整准确的双语文档

**步骤**:

1. **获取文件名和候选版本号**

   ```bash
   # 获取正确的文件名
   .agents/skills/bk-nodemgr-api-doc/scripts/get_doc_filename.py <url> [method]

   # 查询下一预发布候选版本号（latest_tag + 1）
   # 注意：仅在已确认本次变更合入下一预发布版本时使用，不能替代未确认的目标版本或已发布历史版本
   .agents/skills/bk-nodemgr-api-doc/scripts/get_version.sh
   ```

2. **编写描述部分（开头版本号直接更新为最新版本号）**

   中文版：

   ```markdown
   ### 描述

   - 该接口提供版本：v3.0.1-alpha.120+。
   - 该接口所需权限：action_id（中文名）、action_id2（中文名2）。
   - 该接口功能描述：[一句话说明]
   ```

   英文版：

   ```markdown
   ### Description

   - API Version: v3.0.1-alpha.120+.
   - Required Permission: action_id (English Name), action_id2 (English Name 2).
   - Function: [One-sentence description]
   ```

   **版本填写硬性规则**：
   - 每次接口发生变更时，**直接把 `该接口提供版本` / `API Version` 修改成最新版本号**（例如将 `v3.0.0+` 直接改成 `v3.0.1-alpha.96+`）。
   - **不要**在开头保留旧版本号并在下面加一行 `- 版本变更：...` / `- Version Changes: ...` 来记录变更版本。
   - 如果是在更新一份历史文档，且原文档开头有 `- 版本变更：` / `- Version Changes:` 行，需在更新时将其中的全部历史变更信息（含入参、返回结果、权限及行为调整）归并到文档最下部的 `### 变更历史` / `### Change History` 表格中，并删除开头那条 `- 版本变更` 行。

   **权限格式说明**：
   - 中文格式: `action_id（中文名）`，多个权限用顿号分隔；无权限要求时写 `无`
   - 英文格式: `action_id (English Name)`，多个权限用逗号分隔；无权限要求时写 `None`
   - 查找方法:
     1. 在 handler 代码中搜索 `h.authorizer.Check` 调用
     2. 找到 `auth.ActionXxx` 常量
     3. 在 `internal/backend/auth/action.go` 中查找对应的 `action_id` 和 `ActionDisplayName` 中文名
     4. 在 `support-files/bkiamv3/templates/0003_bk_nodemgr_actions.json.tpl` 中查找对应 `id` 的 `name_en` 英文名

3. **编写 URL**
4. **编写输入参数表格**
   - 顶层参数表格
   - 嵌套对象的子表格（使用 `####` 标题）
   - 多态参数详细说明每种类型的结构
5. **编写调用示例**
   - 提供真实可用的 JSON 示例
   - 对于复杂 API，提供多个场景的示例
6. **编写响应示例**
   - 提供成功响应的完整 JSON
   - 包含所有重要字段
7. **编写响应参数说明**
   - 顶层响应字段表格
   - `data` 对象的字段表格
   - 嵌套对象与 `error` 结构的详细说明
8. **编写文档最下部的变更历史（仅在后续发生版本变更时填写）**

   - **首次提供的新接口文档**：不创建 `### 变更历史` / `### Change History` 章节。
   - **后续发生版本变更时**（包括入参、返回结果、权限或接口行为/限制调整）：在整篇文档的最下部添加或追加 `### 变更历史`（英文 `### Change History`），按版本号从新到旧倒序记录当前版本及历史版本的全部变更内容：

     - **记录字段**：`版本号` | `作用域`（`入参` / `返回结果` / `权限` / `行为`） | `变更对象` | `变化动作`（`新增` / `修改` / `废弃` / `移除`） | `说明`
     - **英文对应**：`Version` | `Scope`（`Input` / `Response` / `Permission` / `Behavior`） | `Target` | `Action`（`Added` / `Modified` / `Deprecated` / `Removed`） | `Description`
     - **更新场景示例**（原 `v3.0.0+` 接口在 `v3.0.1-alpha.96+` 新增入参 `unbind_agent_id`）：
       - 开头：`该接口提供版本：v3.0.1-alpha.96+。`（不再保留 `v3.0.0+`）
       - 最下部：

         ```markdown
         ### 变更历史

         | 版本号 | 作用域 | 变更对象 | 变化动作 | 说明 |
         | --- | --- | --- | --- | --- |
         | v3.0.1-alpha.96+ | 入参 | `unbind_agent_id` | 新增 | 是否在卸载成功后解绑主机 AgentID 关系，默认 `false` |
         ```

## 阶段 5: 补充实用信息（可选）

**目标**: 提供帮助用户使用的补充信息

**步骤**:

1. 添加接口语义与限制说明（位于 `### 响应参数说明` 之后、`### 变更历史` 之前）
2. 添加典型使用场景示例
3. 添加相关接口链接（如同一业务流程的 list/create/execute 文档）

## 阶段 6: 交叉验证（关键）

**目标**: 确保字段语义准确，避免仅凭 Proto 定义产生误解

**核心原则**: Proto 只是起点，不是终点。Proto 定义通常只有字段名和基本类型，缺乏业务语义。

### 验证流程

```
Proto 定义 → Go 类型定义 → 使用场景分析 → 验证文档描述
    ↓              ↓              ↓              ↓
 字段名/类型    枚举值/约束    实际业务含义    确保准确性
```

### 必须验证的字段类型

| 字段类型 | 风险 | 验证方法 |
| --- | --- | --- |
| `repeated string` | 可能是预定义枚举而非自定义值 | 搜索对应的 Go 类型定义 |
| `string`（带注释“枚举”） | 枚举值可能不完整 | 查找 `const` 定义和 `Validate` 方法 |
| 嵌套 `object` | 字段间可能有隐藏的业务关联 | 查找 struct 定义和字段注释 |
| `google.protobuf.Struct` | 多态结构，Proto 无法体现 | 必须找到实际的 Go 类型定义 |

### 验证步骤

**步骤 1: 识别高风险字段**

阅读 Proto 后，标记以下字段为“待验证”:

- 看起来像枚举但 Proto 中没有明确定义的字段
- `repeated string` 类型的字段（可能是标签/标记）
- 嵌套的 object 字段
- 任何使用 `google.protobuf.Struct` 的字段

**步骤 2: 使用 Codegraph 深入代码**

```javascript
// 调查字段使用、类型定义和验证逻辑
codegraph_explore({
  query: "字段名 FieldName TypeName Validate",
  projectPath: "/absolute/path/to/bk-nodemgr",
});
```

将查询中的字段、类型和项目绝对路径替换为实际值；使用文件读取和搜索工具补充核实图中未覆盖的定义和引用。

**步骤 3: 验证文档描述**

| 验证项 | 检查内容 |
| --- | --- |
| 枚举值 | 文档列出的枚举值是否与代码 `const` 定义一致？ |
| 字段含义 | 文档描述是否与代码注释/业务逻辑一致？ |
| 示例值 | JSON 示例中的值是否是有效的枚举值？ |
| 约束关系 | 是否遗漏了字段间的依赖或互斥关系？ |
| 变更归属 | 变更历史中的版本号、作用域、变更对象与动作是否与真实变更一致？ |

**步骤 4: 修正文档**

如发现不一致，立即修正字段描述、枚举值、JSON 示例、约束说明与变更历史记录。

### 典型案例

#### 案例 1: `proxy_tags` 字段

- **Proto 定义**（误导性）: `repeated string proxy_tags = 19;`（看似自定义标签）
- **Go 验证**（`pkg/types/host.go`）: 实为 `ProxyTag` 枚举，仅允许 `dedicated_installer`、`cluster_tunnel`、`file_tunnel`、`data_tunnel` 四个常量。
- **正确文档**: 明确列出四个枚举值及含义，并在 JSON 示例中使用合法枚举值。

#### 案例 2: 多态 `param` 字段

- **Proto 定义**: `DeploySpec` 中 `string type = 1; google.protobuf.Struct param = 2;`
- **验证**: 通过 `codegraph_explore` 查出所有 `DeploySpecType` 常量及其对应的参数 struct、校验与转换函数，确保文档覆盖全部有效变体而非只列其中一两个示例。

## 阶段 7: 审查和优化

**目标**: 确保文档的准确性、完整性和可读性

### 准确性检查

- [ ] 文件名正确（运行 `.agents/skills/bk-nodemgr-api-doc/scripts/get_doc_filename.py` 确认）
- [ ] 开头的 `该接口提供版本` / `API Version` 已直接更新为已确认的最新变化版本（若已确认合入下一预发布版本，可运行 `.agents/skills/bk-nodemgr-api-doc/scripts/get_version.sh` 获取候选版本 `latest_tag + 1`），未保留旧版本号或残留 `- 版本变更` 行
- [ ] 若存在版本变更（入参、返回结果、权限或行为调整），文档最下部包含 `### 变更历史` / `### Change History`，完整记录版本号、作用域、变更对象、变化动作及说明；首次提供的新接口文档不写该章节
- [ ] 中英文文档都已生成/更新（每个 API 应有 2 个文件），且双方信息完全对齐

### 完整性与结构检查

- [ ] 中文文档位于 `apigw/apidocs/zh/`，英文文档位于 `apigw/apidocs/en/`
- [ ] 所有必填与可选字段都已说明，嵌套对象和多态参数所有类型都已覆盖
- [ ] 权限格式符合规范

### 可用性与边界检查

- [ ] JSON 示例格式正确、枚举值有效
- [ ] 描述清晰易懂，Markdown 表格对齐、代码块有语法高亮
- [ ] 未确认的版本、权限或字段语义已单独交付编写者，未写入最终 `apigw/apidocs/{zh,en}/` 路径

## 阶段 8: 交付与后续核对

1. 交付已更新的 `apigw/apidocs/{zh,en}/<OperationId>.md` 路径与验证结果
2. 若存在未解决的契约/版本/权限缺口，在对话中单独向编写者列明待确认事项，保持草稿不落盘至最终目录

---

## 常见问题

### Q1: Proto 中使用 `google.protobuf.Struct` 如何文档化？

1. 查看代码中的类型定义 (`pkg/types/` 与 `pkg/proto/`)
2. 在文档中说明“根据 type 不同而不同”
3. 详细列出每种 type 对应的具体结构与字段约束
4. 提供覆盖主要类型的真实 JSON 示例

### Q2: 字段的业务含义或版本号不明确？

**不要猜测！**

1. 查阅概念文档 (`docs/concepts/`)、代码校验逻辑与测试
2. **如果仍不明确，把核实事项单独告知编写者**，不要写进面向调用方的文档:
   - 指明具体字段/版本问题、已查证的来源，以及还需要确认的内容
   - 如果缺口影响版本、权限、请求或响应契约，不将草稿写入最终 `apigw/apidocs/{zh,en}/` 路径；可在对话或经用户同意的独立草稿位置提供已证实的内容
   - 已证实且影响调用方使用的限制仍应写入正文

### Q3: 更新旧文档时，开头原本写了 `- 版本变更：` 怎么办？

1. 将开头 `该接口提供版本` / `API Version` 直接修改为最新一次变更的版本号
2. 删除开头描述区的 `- 版本变更：` / `- Version Changes:` 行
3. 将原 `- 版本变更` 中记录的全部历史变化（包括字段、权限和行为调整）连同本次新变化，按版本号倒序整理进文档最下部的 `### 变更历史` / `### Change History` 表格中，确保不丢失既有演变脉络
