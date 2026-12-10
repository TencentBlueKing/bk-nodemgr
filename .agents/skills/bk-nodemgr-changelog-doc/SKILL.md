---
name: bk-nodemgr-changelog-doc
metadata:
  internal: true
description: Use when writing or reviewing bk-nodemgr changelog, release notes, 发布说明, 版本变更记录, Full Changelog links, or localized version files under support-files/changelog/{zh,en}, based on tag diffs or release facts. Not for other projects, pure version alignment, Helm publishing, GitHub Release/tag operations, PR descriptions, or API references.
---

# bk-nodemgr Changelog

为 bk-nodemgr 编写 changelog / release note Markdown；核实发布事实后写入 **`support-files/changelog/{zh,en}/` 下的版本化 Markdown 文件**，供 changelog API 和前端页面直接消费。

`release.md` 仅视为**历史单文件形态**或用户显式指定的兼容输出；默认不要再把它当成唯一目标文件。

**定位：概要，不是详细变更说明**。详细内容用户应该点击 `Full Changelog` compare 链接自己查看。

目标是让发布人员、运维人员、对接方快速判断：

1. 这次发布影响哪些组件
2. 是否存在升级风险、前置条件或兼容性限制
3. 需要执行哪些升级、灰度、回滚相关动作
4. 哪些变化属于新增、优化、修复或已知问题

## 必须使用本 skill

在以下场景必须使用本 skill：

- 用户要“写 changelog / release note / 发布说明 / 版本变更记录”
- 用户给出版本号、tag 范围、PR facts 或 issue 摘要，希望整理成版本化 Markdown
- 用户要求生成版本化 changelog 文件、兼容性说明、已知问题，或明确提到 `support-files/changelog/zh`、`support-files/changelog/en`、changelog 页面 / changelog API
- 用户要求参考 GitHub Releases 或外部 release note 模板，为 bk-nodemgr 生成统一格式
- 用户要求审阅已有 bk-nodemgr changelog，或基于 `Full Changelog` compare 链接、`from-tag...to-tag`、版本间 diff 编写发布说明

不要用于：

- 纯 API 参数/reference 文档，优先 `bk-nodemgr-api-doc`
- 纯 PR 描述、提单摘要、合并说明，优先 `bk-nodemgr-create-github-pr`
- 纯代码目录 README 整理且不涉及版本变更，优先 `bk-nodemgr-code-readme`
- 其他项目的发布说明；本 skill 的目录、术语、模板和消费契约仅适用于 bk-nodemgr
- 纯版本字段对齐或发布准备，交给 `release-version-alignment`；只有需要编写 changelog 时才组合使用
- Helm 打包/推送、GitHub Release 创建或 tag 操作；编写发布说明不授权执行发布、push 或移动 tag
- changelog API / Frontend 功能实现；本 skill 只维护 Markdown 内容，不修改消费链路
- 从完整版本日志初始化或增量维护 `support-files/changelog/{zh,en}/overview/<base_version>.md` 大版本概览，使用 `bk-nodemgr-version-overview`

## Source Anchors

执行前读取适用的 `AGENTS.md`，再按声明类型检索以下项目锚点：

- `support-files/changelog/{zh,en}/`：读取至少一组同版本双语文件及一个同类版本；沿用章节、组件名和正式发布语气，不把历史条目当作本次发布事实。
- `docs/concepts/glossary.md`：核对 Agent、Plugin、Plugin Package、Process 及插件 V2/V3 等领域术语。
- 用户确认的起止 tag、发布日期及范围内的实际 diff：证明变化属于目标版本；HEAD 中存在某能力不能证明它在本次发布中新增。
- `support-files/changelog/embed.go`、`internal/application/router/api-v3/version_log/helper.go`：涉及文件布局、文件名可识别性或 API 消费约束时读取，不复制解析逻辑到新脚本。
- `bk-nodemgr-audience-boundary`：正文读者是发布人员、运维人员和对接方；核验事项的读者是编写者，两者分开交付。
- `release-version-alignment`：需要完整发布准备或版本一致性核对时交接；本 skill 不维护 Helm、镜像 tag 或 API Gateway 发布元数据。

本地 changelog 是格式基线。外部 release note 仅作为用户明确要求的风格参考，不能替代本项目输出契约；IAM 迁移说明和 API reference 模板不是 changelog 模板。

## 核心原则

- 交流中文主述；`zh` 正文用中文，`en` 正文用英文，English technical terms 保持稳定：`Agent`、`Plugin`、`Package`、`Backend`、`Control Plane`、`Installer`、`compatibility`
- 面向发布执行者和使用方写，不写研发内部实现流水账
- **changelog 是概要，不是详细变更说明**。用户应该点击 `Full Changelog` compare 链接查看详细内容
- 先写“影响和动作”，再写“变化内容”
- 先基于证据归纳，再输出面向用户的结论
- 使用 `bk-nodemgr-audience-boundary` 区分读者正文与编写者核实事项
- 术语以 `docs/concepts/glossary.md` 为准，不照搬 PR 描述或 issue 措辞；插件代际只有 V3（当前）和旧版 V2，不存在 V1 插件，写入前用代码或 glossary 核对
- **证据语言只用于内部判断，最终 changelog 必须是正式发布说明语气**：不要把“当前证据 / 无已知 / No known / current evidence / does not show / identified”这类审查口吻写进正文
- 结构固定，章节可删减，但不要自由改写顺序
- 宁可向编写者报告缺口并暂缓正式交付，也不要编造版本号、日期、tag、兼容性；不要把核验事项写进读者正文
- 输出默认面向 **版本化文件 + API + 前端 Markdown 渲染链路**，避免依赖复杂 HTML 或页面私有能力

## Workflow Overview

按以下 7 步执行：

1. **确定范围**：读取项目规则与本地同类 changelog，确认目标版本、起止 tag、受影响组件、目标读者、输出语言（`zh` / `en`）、是模板/正文/版本化文件；完整发布需双语，显式单语请求不擅自扩写另一语言
2. **收集证据**：按优先级读取用户资料、tag diff、现有 release/changelog 文档、PR/issue 摘要、必要实现上下文
3. **归类变更**：收敛到固定分类：新增功能 / 功能优化 / 缺陷修复 / 兼容性 / 已知问题
4. **确定承载形态**：明确是单个版本文件、双语文件、还是用户显式要求的 `release.md` 兼容输出
5. **套用输出契约**：按固定 Markdown 版本块生成，不自由改章节
6. **处理缺口**：将无法确认的信息单独交给编写者；关键事实未确认时只提供正文草稿，不写入最终发布路径
7. **审查收尾**：检查 compare link、范围、风险、动作、术语、一致性、文件命名与 Markdown 兼容性

## 证据优先级与 fallback

证据优先级：

1. **用户给定资料**：版本号、日期、起止 tag、PR、issue、发布单、外部参考模板
2. **tag diff / compare range**：`from-tag...to-tag` 的 commit 和文件变化，这是 changelog 的核心证据
3. **仓库内既有 changelog 文档**：`support-files/changelog/{zh,en}/` 的同版本双语与同类版本文件，用于确认格式、术语和历史升级约束；历史 `release.md` 仅用于显式兼容请求
4. **PR / issue / 发布记录**：用于补充语义、确认影响对象
5. **必要实现上下文**：只用于确认影响范围、兼容性；不要把实现细节直接搬进 changelog

Fallback 规则：

- 用户只给目标版本、没给起始版本：先尝试识别上一个发布 tag；无法可靠确认时向编写者说明缺口，不在正文填占位符
- diff 范围过大：先按组件拆分，再合并成用户可理解的发布结果
- 只有零散事实、没有可靠 diff：输出"草稿"或"模板化整理"，标注为概要，不要假装完整
- raw commit message 只能作为证据，不能直接拼成发布说明
- compare link 的文案与 URL 必须使用同一组 `from-tag...to-tag`
- 需要落盘为版本化文件时：优先使用 `support-files/changelog/{locale}/<version>_<date>.md`；版本或日期无法确认时先向编写者核实，不创建最终版本文件

## 输出契约

### 模板模式

当用户只要模板、示例骨架或格式参考时：

- 输出空模板
- 保留固定章节与占位提示
- 不要虚构具体版本事实

### 正文模式（写入版本化 changelog 文件）

版本、日期、发布窗口和版本归属已核实，且关键兼容性/升级信息足以支持发布判断时，输出完整版本块并优先落到版本化 changelog 文件。只给出其中部分事实不等于可发布；关键事实尚未确认时，只在对话中提供可确认部分的正文草稿，并另列给编写者的核实事项；不要写入最终发布路径。

**默认目标位置**

- 中文：`support-files/changelog/zh/<version>_<date>.md`
- 英文：`support-files/changelog/en/<version>_<date>.md`
- `<version>` 使用版本标识（例如 `v3.0.1-alpha.17`）
- `<date>` 使用 `YYYY-MM-DD`
- 仅当用户明确要求兼容旧流程时，才输出到单个 `release.md`

**必备项**

- 标题：`## [Version: vX.Y.Z] - YYYY-MM-DD`
- 标题下的 `Full Changelog` compare 链接；目标 tag 尚未创建但起止版本已确认时可先拟定链接，向编写者说明发布前需核验目标及范围，未完成必要核验前不宣称可发布
- `发布范围`
- 至少一个变化分类：`新增功能` / `功能优化` / `缺陷修复`
- 与发布风险相关的 `compatibility` / `组件依赖与升级前置条件`

**按需保留**

- `重要提示`：有 breaking change、强制升级、额外运维动作、重大兼容性风险时保留
- `已知问题`：确有遗留限制时保留

**删除规则**

- 章节明确“无影响”且用户不要求保留空项时，可删除整节或写“无”，同一文档内保持一致
- 用户明确要求“完整 release.md 风格”时，优先保留完整章节骨架
- 信息未知但该节对发布决策重要时，向编写者报告缺口并暂缓正式文件；草稿可省略未经证实的断言，但不得用空节或占位符冒充已确认的风险结论

## 标准模板

```markdown
## [Version: vX.Y.Z] - YYYY-MM-DD

Full Changelog: [from-tag...to-tag](https://github.com/TencentBlueKing/bk-nodemgr/compare/from-tag...to-tag)

> 重要提示

- [存在 breaking change / 强制升级 / 额外动作时保留；无则删除]

**发布范围**

- Agent:
- Plugin:
- Package:
- Backend/Control Plane:
- Application/Frontend:
- Installer/Deployment:

**新增功能**

- [新增的用户/运维能力]

**功能优化**

- [体验、性能、稳定性或可维护性优化]

**缺陷修复**

- [用户可感知或运维可感知的问题修复]

**Agent / Plugin / Package compatibility**

- [版本范围、OS / Arch 限制、包格式兼容性]

**组件依赖与升级前置条件**

- [依赖的 GSE / 制品库 / 平台能力 / 操作系统条件]

**已知问题**

- [问题现象 / 影响范围 / 临时规避方案]
```

## 文件布局与命名规则

- 默认按语言拆分目录：`support-files/changelog/zh/` 与 `support-files/changelog/en/`
- 默认一个版本对应一个 Markdown 文件，不要把多个版本持续堆叠到同一个 `release.md`
- 文件名格式优先：`<version>_<YYYY-MM-DD>.md`
- 文件名中的 version/date 同时是 API 列表与详情的重要元数据来源；不确定时不要猜，也不要创建最终版本文件，向编写者核实
- 如果用户只要正文不要求落盘，正文内容仍应保持可直接放入上述版本文件的形态

## Locale Contract

完整版本发布交付同名的 zh/en 文件；显式只要一种语言或模板时遵守请求范围。双语文件的 version、date、compare range、章节取舍、条目事实、风险、前置条件和操作要求必须一致，不在翻译时增加或删除事实。英文正文沿用以下栏目名，顺序与中文一致；空章节按同一规则删除。

| zh                                     | en                                               |
| -------------------------------------- | ------------------------------------------------ |
| 重要提示                               | Important notes                                  |
| 发布范围                               | Release scope                                    |
| 新增功能                               | New features                                     |
| 功能优化                               | Improvements                                     |
| 缺陷修复                               | Bug fixes                                        |
| Agent / Plugin / Package compatibility | Agent / Plugin / Package compatibility           |
| 组件依赖与升级前置条件                 | Component dependencies and upgrade prerequisites |
| 已知问题                               | Known issues                                     |

组件标签沿用 `Agent`、`Plugin`、`Package`、`Backend/Control Plane`、`Application/Frontend`、`Installer/Deployment`，不随语言切换改写。标题与 `Full Changelog` 链接在两个语言文件中保持相同。

## API / 前端消费兼容性

- 输出应视为 **raw markdown 内容**，可被 changelog API 返回并由前端页面直接渲染
- 优先使用标准 Markdown 结构：标题、blockquote、bullet list、普通链接
- 避免依赖复杂 HTML、自定义脚本、内联样式或仅在特定渲染器下有效的写法
- compare link、章节标题、列表层级应保持稳定，避免给前端渲染和 XSS 清洗带来歧义

## 章节填写规则

### 标题与 compare link

- 标题固定为 `## [Version: vX.Y.Z] - YYYY-MM-DD`
- compare link 默认保留，且放在标题正下方
- link text 和 URL 必须使用同一组 `from-tag...to-tag`
- 无法确定起止版本时，不要伪造 link；在对话中告知编写者并暂缓最终文件。目标 tag 尚未建立但起止版本已确定时可拟定 compare link，正式发布前核验链接及范围，核验说明不进入正文
- 若输出需要落盘，确保标题内容与文件名中的 version/date 不冲突

### 发布范围

- 至少判断 `Agent`、`Plugin`、`Package`、`Backend/Control Plane`、`Application/Frontend`、`Installer/Deployment`；只列有实际影响的组件，不把前端变化硬归入 Backend 或 Installer
- 没有影响可写“无”或删除该行，但全文策略保持一致
- 这一节用于回答“这次到底动了什么层”

### 新增 / 优化 / 修复

- **新增功能**：全新能力、支持范围扩展、发布能力新增
- **功能优化**：已有能力的体验、性能、稳定性、兼容性增强
- **缺陷修复**：异常、失败路径、错误行为的修正
- 每条都写发布结果，不写代码实现
- 每条尽量说明影响对象，例如“仅新安装节点生效”“仅 Windows Agent 受影响”

### compatibility / 升级 / 回滚

- 优先回答最低兼容版本、OS / Arch 限制、格式兼容性、依赖关系、是否支持灰度 rollout
- 这些是 changelog 和普通更新摘要的核心差异，不能一笔带过
- 没有可靠信息时不要猜；将缺口交给编写者，关键兼容性或升级前置条件未确认时不交付正式文件。已证实且影响读者决策的限制或风险仍须写入正文

### 已知问题

- 仅在确有遗留限制时保留
- 推荐顺序：问题现象 → 影响范围 → 临时规避方案

## 缺失信息处理

核心原则：宁可向编写者报告缺口，也不要补写未经确认的信息，或把编写过程放进读者正文。

绝对不要臆造：

- 版本号
- 发布日期
- 起止 tag
- compatibility 结论
- 发布范围细节

核实事项仅放在对话或明确要求的工作记录中，与正文草稿分开，例如：

`给编写者：需核实起止版本、目标 tag 的 compare 范围和 Agent compatibility；完成前不写入正式 changelog 路径。`

不要把核实清单放入正文、脚注、frontmatter，或自动创建相邻备注文件。若关键缺口仍在，草稿只在对话或经用户同意的独立草稿位置交付；核验完成后再写入最终路径。

## diff 使用注意事项

- diff 用来确认“发生了什么变化”，不是直接拷贝 commit message
- commit 可以作为候选证据来源，但最终必须先做去噪与归并，再写成面向发布对象的结果
- `feat/fix` 不等于一定要逐条入 changelog；仍要判断是否影响发布范围、compatibility、升级动作或用户可感知结果
- 对 merge / revert / cherry-pick / 纯整理提交，要优先回到实际发布结果，而不是照着提交粒度输出
- 先判断哪些变化真正影响发布对象，再写进 changelog
- 对纯重构、纯注释、纯内部整理，默认不要写进面向用户的版本说明，除非它们影响升级、compatibility 或运维动作
- 一个条目可以对应多个 commit，但最终应合并成一条用户可理解的发布结果
- 同一能力横跨多个模块时，优先按“一个发布结果”合并，而不是按文件逐条列出

## 输出风格要求

- **概要优先**：changelog 是概要，不是详细变更说明。详细内容用户应该点击 `Full Changelog` compare 链接查看
- 短句、可执行、少修辞
- 多用 bullet list，少写大段背景
- 先给结论，再给限制
- 每个版本块应能独立阅读
- 用户只要模板时输出空模板；用户给了足以核实发布窗口及关键结论的事实时才输出可发布正文
- 术语前后一致，不混用同义词
- 禁止审查/分析口吻进入正文：
  - 中文避免：`当前证据`、`依据当前变更证据`、`无已知`、`未发现`、`未显示`
  - English avoid: `No known`、`Based on current evidence`、`Current evidence does not show`、`is identified`
  - 已核实的结论用发布说明语气表达，例如 `本版本不涉及 ... 变更`、`... 保持兼容`；不能只为消除审查口吻而把未知事项改写成肯定结论
- 默认让正文可直接被 Markdown 渲染器消费，不额外依赖人工二次整理

## Quick Review Checklist

- [ ] 版本号和日期是否明确
- [ ] 是否已确定起止版本；目标 tag 尚未建立时，是否把发布前核验留在编写者交接中
- [ ] 是否使用 tag diff 作为核心证据
- [ ] 是否生成正确的 `Full Changelog` compare 链接
- [ ] 是否确认输出目标是 `support-files/changelog/{zh,en}/` 版本化文件，或用户显式要求的旧式 `release.md`
- [ ] 版本和日期是否足以确定 `<version>_<YYYY-MM-DD>.md` 文件名
- [ ] 是否读取适用规则、本地同版本双语与同类版本文件，且只把目标发布窗口内的变化归入本次版本
- [ ] 是否写清实际受影响组件，包含适用的 `Application/Frontend`，而非套用空范围
- [ ] 双语交付是否使用同名文件、对应栏目和一致的事实、风险及动作；单语请求是否保持原范围
- [ ] 是否区分新增 / 优化 / 修复
- [ ] 是否覆盖 compatibility 与前置条件
- [ ] 未核实的关键事实是否单独交给编写者、未进入正文；是否暂缓写入最终发布路径
- [ ] 已证实、影响升级决策的限制和前置条件是否保留在正文
- [ ] 是否避免实现细节和空泛措辞
- [ ] 是否清理“当前证据 / 无已知 / No known / current evidence”等审查口吻，并改为正式发布说明语气
- [ ] 是否适合直接被 changelog API / 前端页面消费（概要定位，不是详细变更说明）

## Eval / Acceptance Criteria

这个 skill 至少应通过以下场景：

1. **模板生成**：给定外部参考风格时，能输出可复用的 bk-nodemgr changelog 模板
2. **事实归类**：给定变更事实时，能正确归类为新增 / 优化 / 修复，并补齐发布范围与 compatibility 视角
3. **缺口分流**：信息不全时，正文草稿与编写者核实事项分开；关键事实未确认时不写入最终发布路径
4. **diff 优先**：给定 `from-tag...to-tag` 时，先基于 diff 归纳，再输出发布结论，而不是复制 raw commits
5. **compare link 正确**：需要 compare link 时，link text 和 URL 使用完全一致的 tag 范围
6. **版本文件正确**：需要落盘时，优先输出到 `support-files/changelog/{zh,en}/<version>_<date>.md` 形态，而不是默认回退到 `release.md`
7. **Markdown 可消费**：输出能被 changelog API 返回并由前端页面直接渲染，不依赖复杂 HTML

## Evals

`evals/evals.json` 覆盖模板、事实归类、缺口分流、tag diff、compare link、Application/Frontend 双语、发布操作边界及 HEAD 归属检查。运行产物保留在 `/tmp/opencode/`，不写入发布目录。

## Cross-References

- `bk-nodemgr-audience-boundary`：读者正文与编写者核验事项分流；不静默改写已发布历史文档。
- `bk-nodemgr-version-overview`：基于完整明细日志初始化或增量更新 `support-files/changelog/{zh,en}/overview/<base_version>.md` 大版本概览。
- `bk-nodemgr-agent-information-architecture`：changelog、docs、API reference 与 agent workflow 的承载边界。
- `release-version-alignment`：完整发布版本字段及本地双语 changelog 的一致性检查；缺失内容由本 skill 补齐后交回，不代替用户确认。
