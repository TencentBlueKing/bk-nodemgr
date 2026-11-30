---
name: bk-nodemgr-version-overview
metadata:
  internal: true
description: Use when creating, incrementally updating, or reviewing bk-nodemgr base version overviews (大版本概览 / 版本概览 / 版本亮点) under support-files/changelog/{zh,en}/overview/, based on detailed iteration changelogs. Not for other projects, per-iteration detailed changelogs, release version field alignment, Helm publishing, GitHub Release/tag operations, or frontend/backend code changes.
---

# bk-nodemgr Version Overview

为 bk-nodemgr 编写、增量更新或审阅大版本概览 Markdown；核实发布事实后同步写入 **`support-files/changelog/{zh,en}/overview/<base_version>.md`** 双语文件，供版本日志 API 和前端页面默认展示。同一基础版本 `v{major}.{minor}.{patch}` 下的所有 `v{major}.{minor}.{patch}-{phase}.{serial}[-{mark}]` 迭代版本共用该文档。

## 必须使用本 skill

在以下场景必须使用本 skill：

- 为已有或新增大版本编写、增量更新或审阅 `support-files/changelog/{zh,en}/overview/<base_version>.md`
- 发版时基于当前版本的完整明细日志评估并按需更新对应大版本的概览文档
- 新大版本尚无概览文件时，汇总该基础版本下全部已有明细日志初始化大版本概览

不要用于：

- 编写或审阅单个迭代的完整版本明细日志，使用 `bk-nodemgr-changelog-doc`
- 纯版本字段对齐、Helm/APIGW 发版准备或校验脚本，使用 `release-version-alignment`
- Helm 打包/推送、GitHub Release 创建或 tag 操作
- version_log API / Frontend 功能实现；本 skill 只维护 Markdown 内容，不修改消费链路
- 其他项目的版本概览；本 skill 的目录、术语、模板和消费契约仅适用于 bk-nodemgr

## Source Anchors

执行前按需读取以下项目锚点，不凭记忆假设目录结构或产品能力：

- `support-files/changelog/{zh,en}/overview/README.md`：大版本概览的文件约束、内嵌方式、空态规则与渲染限制。
- `support-files/changelog/{zh,en}/overview/v3.0.1.md`：现有大版本概览基线，用于对齐章节组织、能力归纳粒度、语气与边界表达。
- `support-files/changelog/{zh,en}/<version>_<YYYY-MM-DD>.md`：各迭代的完整明细日志，作为发布事实来源；目标迭代缺少完整日志时，先交由 `bk-nodemgr-changelog-doc` 补齐。
- `docs/concepts/version_management.md`、`pkg/version/release.go`：项目版本号组织公式 `v{major}.{minor}.{patch}-{phase}.{serial}[-{mark}]` 与基础版本 `v{major}.{minor}.{patch}` 定义。
- `support-files/changelog/embed.go`、`internal/application/router/api-v3/version_log/overview.go`：基础版本号格式（`^v\d+\.\d+\.\d+$`，去除 `-` 后缀）与内嵌路径约束。
- `docs/concepts/glossary.md`、`front/locales/{zh-CN,en-US}.yml`：核对中英文领域术语与界面文案。
- `bk-nodemgr-audience-boundary`、`bk-nodemgr-changelog-doc`：区分读者正文与编写者核实事项，沿用正式发布说明语气与双语事实一致原则。

## 归纳范围与取舍原则

参考 [v3.0.1.md](../../../support-files/changelog/zh/overview/v3.0.1.md) 的产品能力视角，读者涵盖节点管理的实际使用方、运维部署人员与平台集成方。

**纳入大版本概览的内容**：

- **核心产品能力与增量亮点**：跨网络管控与拓扑、节点全生命周期与安装方式、集中配置策略、插件包与配置交付（含 V3/V2 兼容与安装限速）、多租户与权限协作（含平台只读/管理页面与 IAM 体系）、开放 API 与 AI/MCP 辅助查询等。
- **显著的体验、默认行为或操作流程变化**：会改变操作者、部署人员或外部集成方使用方式的新增/优化项。
- **关键使用边界、前置条件与兼容性限制**：影响选型、启用或升级判断的边界说明（例如只读边界、离线/跨网络前置条件、IAM 切换不自动迁移旧授权、V2 兼容需旧版插件包等）。

**留在完整明细日志、不写入概览的内容**：

- 纯内部实现调整（重构、并发改顺序、内部观测埋点或表结构调整等）且未改变外部能力、交互、接入方式或可见结果。
- 仅供服务内部调用、无对外开放或无支持使用入口的接口与能力。
- 逐条罗列的零散缺陷修复与迭代流水账；仅当修复改变了既定可见行为、解除既有概览限制或补齐关键产品能力时，才融入或修订对应描述。
- 未经核实的性能提升断言、未确认归属目标大版本的能力，以及面向编写者的审查/核验口吻。

## Workflow

### 1. 映射基础版本号并判断执行模式

- 按 `docs/concepts/version_management.md` 的版本公式 `v{major}.{minor}.{patch}-{phase}.{serial}[-{mark}]`，截断 `-` 及其后的 `-{phase}.{serial}[-{mark}]` 部分得到基础版本号 `<base_version>`（即 `v{major}.{minor}.{patch}`，如 `v3.0.1-alpha.123` → `v3.0.1`），并核验其匹配 `^v\d+\.\d+\.\d+$`。
- 按文件现状进入对应模式：
  - **增量更新模式**：`support-files/changelog/{zh,en}/overview/<base_version>.md` **已存在** → 基于本次目标迭代的明细日志做增量评估与原地更新。
  - **首次初始化模式**：`support-files/changelog/{zh,en}/overview/<base_version>.md` **不存在** → 汇总当前主版本下全部已有明细日志初始化概览。

### 2. 增量更新模式（已有概览文件）

1. 读取目标迭代的完整明细日志 `support-files/changelog/{zh,en}/<version>_<YYYY-MM-DD>.md` 以及现有的 `support-files/changelog/{zh,en}/overview/<base_version>.md`。
2. 逐条核对本次迭代变更是否属于「归纳范围」，并结合代码、术语表或前端文案核实用户/集成方可见结果与适用边界。
3. 与现有概览比对：
   - **无新增亮点且无需修订**：本次迭代没有新增值得写入概览的能力、可见变化或边界调整（或现有概览已完整覆盖）→ **保持原概览文件完全不变，不追加任何内容**，向调用方/用户明确说明跳过原因。
   - **有新增亮点（按主题融入）**：将新亮点归并到最匹配的既有 `##` 能力主题章节（补充要点或完善该章节的边界说明）；仅当引入独立的新能力域且无法自然归入现有章节时，新增一个 `##` 章节。
   - **既有描述发生演进或变更**：若本次迭代改变了现有概览已描述的行为、默认项或限制，**原地修订对应表述**，避免概览出现重复条目或前后矛盾。
4. 仅修改受影响的章节与段落，保持未受影响章节稳定，不无故重写整份文档。

### 3. 首次初始化模式（尚无概览文件）

1. 扫描并读取 `support-files/changelog/{zh,en}/` 下**属于当前基础版本 `<base_version>` 的全部明细日志**（匹配 `<base_version>_*.md` 与 `<base_version>-*_*.md`）。
2. 按能力域去重、归并并提炼该大版本的整体定位、核心能力、代表性亮点与关键边界；禁止把各迭代明细日志直接拼接或按小版本号逐段罗列。
3. **若该大版本的全部明细日志中均无值得写入概览的新增/演进亮点**：**不创建 `overview/<base_version>.md`**（前端在文件缺失时展示默认空态），并向调用方说明未创建的原因。

### 4. 双语一致性与风格核对

- 遵循 `bk-nodemgr-changelog-doc` 的正式发布说明语气与术语规范：短句、明确结论与边界；禁止在正文出现“当前证据 / 无已知 / 未发现 / No known / current evidence”等审查口吻。
- 始终同步维护同名中英文两份概览文件（`support-files/changelog/zh/overview/<base_version>.md` 与 `support-files/changelog/en/overview/<base_version>.md`），确保能力范围、核心事实与边界限制完全一致，不单独只输出某一种语言。
- 关键事实、版本归属或兼容性边界未核实时，将待核实事项单独交付给编写者，不将猜测或待确认标记写入正式概览文件。

## 输出契约

### 模板模式

- 当用户只要模板、骨架或格式参考时，直接返回中英文标准模板；保留标题、概述段、能力主题章节及占位提示，不虚构版本事实，也不写入正式概览路径。

### 正文模式（写入大版本概览文件）

**默认目标位置**

- 中文：`support-files/changelog/zh/overview/<base_version>.md`
- 英文：`support-files/changelog/en/overview/<base_version>.md`
- 始终成对创建或更新同名中英文双语文件，不单独只交付一种语言；文件名仅使用基础版本号 `v{major}.{minor}.{patch}.md`（如 `v3.0.1.md`），**不包含** `-{phase}.{serial}[-{mark}]` 后缀和发布日期。
- 用户明确只要草稿时，在对话或指定草稿位置交付，不修改正式目录。

**结构与渲染约束**

- 文档以 `# 蓝鲸节点管理 vX.Y.Z` / `# BlueKing Node Manager vX.Y.Z` 开头，紧接一段整体能力定位说明。
- 主体按产品能力主题划分多个 `##` 二级章节；每个章节包含：简明导语（1–2 句）、单层 Markdown 无序列表（具体能力与使用亮点）、以及必要的边界/前置条件/兼容性说明段。
- 仅使用标准 Markdown（标题、段落、列表、链接）；不使用可执行 HTML、脚本或依赖私有渲染器的语法。
- 保持 `support-files/changelog/{zh,en}/<version>_<YYYY-MM-DD>.md` 完整明细日志原样不变。

**无新增亮点与冲突处理**

- 已有概览且本次迭代无新增亮点时：**不修改原文件**。
- 新大版本初始化且全部明细日志无亮点时：**不创建文件**（不写入任何“详见完整版本日志”类的空占位文件）。
- 现有概览内容与当前迭代事实冲突、或待补充事实尚未核实时：向编写者指出具体差异与待核实项，确认后再落盘。

## 标准模板

### 中文

```markdown
# 蓝鲸节点管理 vX.Y.Z

[用 1-2 句话概括该大版本围绕的核心场景与整体能力定位。]

## [能力主题一]

[用 1 句话概括该主题解决的问题与核心价值。]

- [该主题下的核心能力、可见变化或典型使用方式。]
- [另一项代表性能力或流程变化。]

[补充该主题的使用边界、前置条件或兼容性限制；无则可省略本段。]

## [能力主题二]

[用 1 句话概括该主题解决的问题与核心价值。]

- [该主题下的核心能力、可见变化或典型使用方式。]

[补充该主题的使用边界、前置条件或兼容性限制；无则可省略本段。]
```

### English

```markdown
# BlueKing Node Manager vX.Y.Z

[Summarize the core scenarios and overall capability focus of this base version in 1-2 sentences.]

## [Capability theme 1]

[Summarize what this theme enables in 1 sentence.]

- [Key capability, visible change, or typical usage workflow under this theme.]
- [Another representative capability or workflow improvement.]

[State applicable usage boundaries, prerequisites, or compatibility limits; omit this paragraph if none apply.]

## [Capability theme 2]

[Summarize what this theme enables in 1 sentence.]

- [Key capability, visible change, or typical usage workflow under this theme.]

[State applicable usage boundaries, prerequisites, or compatibility limits; omit this paragraph if none apply.]
```

## Quick Review Checklist

- [ ] 基础版本号已按 `v{major}.{minor}.{patch}` 规则剥离 `-{phase}.{serial}[-{mark}]` 后缀，目标路径为 `support-files/changelog/{zh,en}/overview/<base_version>.md`（无日期）。
- [ ] 已读取现有 `overview/<base_version>.md`（若存在）或该主版本全部明细日志（若初始化），未简单拼接迭代流水账。
- [ ] 纳入内容符合 `v3.0.1.md` 基线的产品能力与边界粒度，未混入纯内部实现细节、内部服务接口或未经核实的结论。
- [ ] 增量更新已按主题归入对应 `##` 章节，既有演进项已原地修订，无重复或自相矛盾条目。
- [ ] 若无新增亮点，已严格保持原文件不变（初始化时未创建空占位文件）。
- [ ] 中英文两份概览已成对创建或更新，且事实、能力范围与边界限制一致，术语对齐 `docs/concepts/glossary.md`，界面名称对齐 `front/locales/{zh-CN,en-US}.yml`，无审查口吻。
- [ ] 完整明细日志保持原样，且 Markdown 仅使用标准语法。

## Evals

`evals/evals.json` 覆盖基于已有 `v3.0.1.md` 的增量主题融合（含平台只读页面、IAM 角色与开放接口边界）、既有描述的原地修订、无新增亮点时不修改原文件、新大版本首次初始化（汇总全部迭代明细与无亮点不建文件）、以及双语概览模板输出。

## Cross-References

- `bk-nodemgr-changelog-doc`：编写各迭代完整明细日志 `support-files/changelog/{zh,en}/<version>_<YYYY-MM-DD>.md`；明细日志缺失时先由该 skill 补齐。
- `release-version-alignment`：完整发版 PR 流程中，在明细日志就绪后调用本 skill 评估并按需更新大版本概览。
- `bk-nodemgr-audience-boundary`：读者正文与编写者核验事项分流，确保不把审查口吻或未核实假设写入概览正文。
