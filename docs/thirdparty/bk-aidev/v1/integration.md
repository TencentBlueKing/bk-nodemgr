# Node Manager 集成方案

Node Manager 以独立同步镜像交付 Agent Package，在部署流程中调用平台提供的 `bkai-init`。同步时先交付 `bk-nodemgr-execution-debug`（节点管理-执行排障），再更新 `ai-nodemgr`（节点管理-助手）及其 Skill 关联。默认不创建 Job、不发布 Agent。

## 镜像与资源交付

沿用现有 APIGW 的“平台工具 + 项目资源 + 部署任务”分工，不将同步逻辑放入 Backend，也不自行实现资源客户端。

| 环节     | APIGW 当前项目入口                                                                                   | AIDEV 接入方式                                                                                                   |
| -------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| 基础镜像 | [Dockerfile](../../../../install/images/bk-nodemgr-apigw-sync/Dockerfile) 使用 `apigw-manager:4.2.4` | [Dockerfile](../../../../install/images/bk-nodemgr-aidev-sync/Dockerfile) 使用内置 `bkai-init==0.1.7` 的基础镜像 |
| 项目输入 | `apigw/` 的资源、定义及接口文档                                                                      | [aidev/](../../../../aidev/) 的 `bkai.yaml`、Agent 配置和实际使用的依赖文件                                      |
| 派生镜像 | `bk-nodemgr-apigw-sync` 打包同步输入、脚本和 `adminclient`                                           | `bk-nodemgr-aidev-sync` 将 Package 放入 `/app/package`，同时携带 `adminclient`                                   |
| 构建入口 | 根 [Makefile](../../../../Makefile) 的 `docker-prepare-apigw-sync` / `docker-build-apigw-sync`       | `docker-prepare-aidev-sync` / `docker-build-aidev-sync`                                                          |
| 部署任务 | [APIGW Job](../../../../install/helm/bk-nodemgr/templates/apigw-sync-job.yaml) 在安装、升级后执行    | 独立 AIDEV Job，运行时注入配置后调用 `bkai-init`                                                                 |

执行排障 Skill 的[平台元数据](../../../../aidev/skills/bk-nodemgr-execution-debug/skill.yaml)放在 `aidev/` 下，仅在目标空间维护，不公开。构建时从 [skills/bk-nodemgr-execution-debug/](../../../../skills/bk-nodemgr-execution-debug/) 复制 `SKILL.md` 和 `references/` 到同一目录。修改任一来源后都要重建镜像，直接使用源码中的 `aidev/` 目录会缺少 Skill 正文和参考资料。

在仓库根目录构建镜像，并分别离线校验单、多租户清单。两次输出都应包含 `Skill/bk-nodemgr-execution-debug` 和 `Agent/ai-nodemgr`：

```bash
make docker-build-aidev-sync VERSION=local
docker run --rm --network none bk-nodemgr-aidev-sync:local \
  validate -f /app/package/bkai.yaml --space bkaidev --var BKAI_GENERATE_TYPE=public
docker run --rm --network none -e BKPAAS_MULTI_TENANT_MODE=true bk-nodemgr-aidev-sync:local \
  validate -f /app/package/bkai.yaml --space system-bkaidev
```

部署前将镜像推送到目标仓库，按 [Chart 配置](../../../../install/helm/bk-nodemgr/CONFIGURATION.md#aidev-智能体同步) 指定 `aidevSync.image`。镜像 tag 与工具版本、Package 版本、Agent 发布版本分别管理。

**关联 Skill 不等于开通执行查询。** [执行排障 Skill](../../../../skills/bk-nodemgr-execution-debug/SKILL.md) 要求运行环境提供完整仓库及相关 Skills。查询执行记录还需要已授权的执行诊断 MCP，或在未提供该 MCP 时使用已配置的 `bk-cli`。同步镜像不提供这些运行条件，也不会向助手传递部署凭据。没有查询条件时，只能分析用户提供的脱敏信息。

## 配置与凭据注入

| 内容                                                                    | 交付位置                     | 更新影响                                       |
| ----------------------------------------------------------------------- | ---------------------------- | ---------------------------------------------- |
| Prompt、模型、指令、依赖关联、Skill 文件、知识库文档                    | 项目 Package，随模块镜像交付 | 文件变化需重新构建模块镜像                     |
| 网关地址、目标租户、完整空间 ID、执行用户、部署变量、资源排除和发布参数 | 部署任务运行配置             | 配置变化不要求重建资源镜像，须重新执行相应任务 |
| 应用密钥及其它真实凭据                                                  | 部署现有凭据注入机制         | 不进入资源文件、镜像、Git 或日志               |

[AIDEV Job](../../../../install/helm/bk-nodemgr/templates/aidev-sync-job.yaml) 通过 [Chart helper](../../../../install/helm/bk-nodemgr/templates/_helpers.tpl) 的 `bkappResolveScript` 调用 `adminclient bkapp` 解析 `aidev-sync` 凭据。未开启 KMS 时仅从 `aidevSync.extraEnvVars` 取 `BK_APP_CODE`、`BK_APP_SECRET`；开启时由 `adminclient` 解析全局信封。[同步脚本](../../../../install/images/bk-nodemgr-aidev-sync/support-files/bin/sync-aidev.sh)将凭据转为 `BKAI_APP_CODE` / `BKAI_APP_SECRET`。无需启用 APIGW Job 或 Backend 工作负载。

多租户显式传应用实际租户和完整空间 ID，不从空间前缀推断租户。生产 Job 传 `BKPAAS_ADMIN_USERNAME`，由 BK User 解析真实执行身份，不设置 `BKAI_USERNAME`。详见[运行参数](execution.md#连接与运行参数)。

## 与 APIGW/MCP 的依赖关系

执行顺序为：**Node Manager API 可用 → APIGW 资源与目标环境发布 → MCP 创建、发布及所需授权 → AIDEV Package 校验和预览 → 同步并按需提交 Agent 发布 → 后台结果与实际调用验收。**

项目已有 `topo` MCP 声明，定位是拓扑、网络、接入点与主机信息的只读查询，不据此扩大为创建、修改或删除能力。接入 Agent 时使用网关返回的完整 MCP Server code，不将声明中的短名 `topo` 当作完整编码，也不猜测工具名称。

当前入口及其边界：

- [同步脚本](../../../../install/images/bk-nodemgr-apigw-sync/support-files/bin/sync-apigateway.sh) 仅在 `ENABLE_SYNC_MCP_SERVERS=true` 时同步 MCP；[Chart 默认配置](../../../../install/helm/bk-nodemgr/values.yaml) 关闭该开关，且 `apigwSync.enabled` 默认关闭。
- [产品 MCP 清单](../../../../apigw/mcp_servers.yaml) 独立于网关环境配置。开启 `apigwSync.mcp.enabled` 后，未显式覆写的 stage 使用该清单并设置 `status: 1`；显式列表保持原样，显式 `[]` 跳过。配置存在或状态启用不代表目标资源已发布或调用权限已满足。
- Helm 用 [ConfigMap](../../../../install/helm/bk-nodemgr/templates/apigw-sync-configmap.yaml) 渲染的定义覆盖镜像内 `/data/definition.yaml`；同步脚本结合内置清单生成 `/data/mcp-definition.yaml`。接入时应核对该实际输入及其与已发布资源名称的对应，不能只检查仓库文件或 Helm 渲染结果。APIGW 的环境发布仍受 `RELEASE_STAGES` 控制。
- 当前 `grant_permissions` 声明是网关资源授权，不是 MCP 主动授权配置。MCP 创建、发布、应用与目标 Agent 所需授权须分别落实；`bkai-init` 不代办审批或授权。完整引用规则见 [MCP](resources.md#apigw-mcp)。

首次初始化 Agent 尚不存在时，目标平台需支持按应用空间权限查询 MCP 的初始化规则；不要提前创建空壳 Agent 绕过校验。Agent 已存在时，其空间仍须与本次目标空间一致。

## 部署任务与发布

`aidevSync.enabled=true` 时，AIDEV Job 在 `post-install` / `post-upgrade` 阶段执行，hook weight 为 `15`，晚于同一 release 中已启用的 APIGW（`5`）和 IAM（`10`）任务。当前 Package 不依赖 MCP；以后增加 MCP 引用时，仍须提前完成发布和主动授权。

Helm 对 hook Job 等待的是 Job 完成，不是外部平台异步处理完成，见 [Helm hooks](https://helm.sh/docs/topics/charts_hooks/)。`bkai-init` 提交 Agent 发布或知识库导入后即可继续，因此需区分部署任务退出和平台业务完成。

- 写入命令必须明确 `sync --confirm`、清单路径和目标空间。人工预览先执行 `validate`、`show`、`plan`，不以 `plan` 成功代替写权限校验。
- 仅同步草稿时不加 `--publish`；需要常规发布时显式传 `--publish --publish_config_only=0`。首次包含主子 Agent 时，整包发布按先子后主提交，单独同步主 Agent 则要求其它来源已有可用发布版本。
- 发布策略不能直接继承 Demo 的 `make sync` 默认值，也不能将 APIGW 的发布开关视为 Agent 发布开关。
- 不照搬 APIGW 的 Job 重试次数。工具不自动重试写入，已成功资源不回滚；Kubernetes 重跑整个 Job 仍会再次执行同步，重跑前需核对线上状态和覆盖范围。

## 升级保护与验收

仓库维护的资源应提供完整配置。平台手工维护的 Agent 应按整个资源排除；只排除其 Skill 或角色不能保护 Agent 中的关联、环境变量或角色快照。知识库有文档时以完整本地目录为准，会删除线上多余内容。细则见[更新覆盖保护](execution.md#更新覆盖保护)。

| 验收层级   | 核对内容                                                                                                          |
| ---------- | ----------------------------------------------------------------------------------------------------------------- |
| 交付与配置 | 镜像携带正确 Package 和工具版本；实际注入的地址、租户、空间、身份、选择/排除列表及发布参数正确，凭据未泄露        |
| 资源同步   | 核对资源处理结果及 `show` / `plan` 的可回读字段；无法回读的 Skill 文件、envs 值、角色标签和知识库文档不能判为一致 |
| 后台任务   | 按平台发布状态、知识库任务 ID 确认结果；失败、部分成功或未知不算完成。无查询入口时将任务 ID 提供给平台维护方核实  |
| 实际运行   | 检查对话与 MCP 查询，以及实际引入的 Skill、子 Agent 或知识库检索；验证授权拒绝与租户、空间边界未被绕过            |

同步失败保留资源、步骤、执行时间、工具版本和 Trace ID/服务端请求标识，先查线上已写入状态再决定重跑。已发布配置、权限和知识库文档不因镜像或 Helm 回退自动恢复；不能把 Helm rollback 当作 AIDEV 资源回滚。
