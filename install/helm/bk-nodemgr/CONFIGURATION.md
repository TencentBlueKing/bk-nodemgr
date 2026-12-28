# Helm Chart 配置参考

本文面向需要调整 bk-nodemgr Chart 配置的运维人员。首次安装所需的配置清单和操作流程见 [安装指南](INSTALL.md)，版本迁移见 [升级指南](UPGRADE.md)，文档入口见 [Chart README](README.md)。

配置示例使用 Chart 原生 values 路径，需合入环境覆盖文件；按目标 Chart 版本阅读，不要直接套用其他版本或 Helmfile environment 字段。下方在线专题链接指向 `master`，使用发行包时应切换至目标版本 tag。

- [全局公共配置](#全局公共配置)
- [站点根路径](#站点根路径)
- [用户 Wiki 指引链接](#用户-wiki-指引链接)
- [IAM V3 模型同步](#iam-v3-模型同步)
- [MCP 内置特性与完整覆写](#mcp-内置特性与完整覆写)
- [IAM V4 模型同步](#iam-v4-模型同步)
- [KMS 凭证集成](#kms-凭证集成)
- [公共组件配置](#公共组件配置)
- [自监控指南](MONITORING.md)
- [Application 登录接口](#application-登录接口)
- [用户标识兼容与平台升级](#用户标识兼容与平台升级)
- [Ingress 访问配置](#ingress-访问配置)

## 环境覆盖规则

多份 `-f` 文件按从左到右覆盖，同名字段以后面的文件为准；map 递归合并，列表整体替换。覆盖列表时写出全部所需条目，不会按条目名称自动合并。完整配置文件的准备方式和必填项见 [准备环境配置](INSTALL.md#准备环境配置)。

下列为关键配置，不是全量字段清单；完整参数及依赖组件配置以同包 `values.yaml` 和 `charts/*/values.yaml` 为准。

## 全局公共配置

**Chart全局配置**

| 参数             | 类型   | 默认值                     | 描述         |
| ---------------- | ------ | -------------------------- | ------------ |
| image.registry   | string | hub.bktencent.com          | 镜像源地址   |
| image.repository | string | blueking/bk-nodemgr-server | 服务镜像     |
| image.tag        | string | Chart对应的既定版本号      | 服务镜像标签 |
| image.pullPolicy | string | IfNotPresent               | 镜像拉取策略 |

## 站点根路径

无论使用独立域名还是共享域名，都通过 `application.config.front.bkSiteURL` 设置站点根路径，无需额外开关。根路径部署填 `/`，挂载在 `/nodemgr/` 下时填 `/nodemgr/`：

```yaml
application:
  config:
    front:
      bkSiteURL: /nodemgr/
```

| 参数 | 类型 | 默认值 | 描述 |
| ---- | ---- | ------ | ---- |
| application.config.front.bkSiteURL | string | `/` | 浏览器看到的产品站点根路径，不是域名、API 前缀或静态资源地址 |

未设置时保留 `/`；显式空字符串沿用 application 的根路径默认语义。`/nodemgr` 与 `/nodemgr/` 都可填写，application 向前端提供统一的 `/nodemgr/`。不要用当前业务页面路径、Cookie 共享域 `bkDomain` 或代理转发后的内部路径替代此值。

路径必须以 `/` 开头，不包含主机、query、fragment、空路径段（连续 `//`）、反斜杠、空白或 `.`、`..` 路径段。百分号转义必须有效，解码后也必须满足路径约束。非法值在 Chart 渲染时失败；不会静默清理或改用其他路径。

### 入口转发与浏览器链接

以 `https://ops.example.com/nodemgr/` 为例：两个字段可以都填 `/nodemgr/`，但用在请求的不同方向。

| 配置 | 用途 | 示例 |
| ---- | ---- | ---- |
| `application.ingress.path` | 入口用它匹配浏览器发来的请求 | 入口匹配 `/nodemgr/`，由代理剥离 `/nodemgr` 后转发，Application 收到的是 `/`。 |
| `application.config.front.bkSiteURL` | Application 及前端用它生成浏览器访问的地址 | Application 收到 `/`，但生成的登录返回地址仍是 `https://ops.example.com/nodemgr/`，不能用转发后的 `/`。 |

同样，浏览器访问 `/nodemgr/static/login_success.html` 或 `/nodemgr/api/v3/...` 时，代理分别转发为 `/static/login_success.html` 或 `/api/v3/...`。非根路径必须由入口代理剥离部署前缀后转发到 Application 的 `basicServer`；Application 的内部路由不变。`bkSiteURL` 也用于前端资源、路由、用户态 API、私有存储和登录回调，不依赖 Chart Ingress 是否启用。

启用 `application.ingress.enabled` 时，`application.ingress.path` 必须与 `bkSiteURL` 一致（允许仅末尾 `/` 不同），否则 Chart 渲染失败。两个字段不会互相覆盖。非根路径且 `application.ingress.className: nginx` 时，Chart 为社区版 `ingress-nginx` 生成匹配和前缀剥离规则；其他控制器需关闭 Chart Application Ingress，由自建入口处理。配置示例和限制见 [Application 子路径入口](#application-子路径入口)。

使用 Helmfile 时，`global.ingress.path` 同时设置 Application 的入口路径和前端站点根路径；已显式填写的 `application.config.front.bkSiteURL` 不会被覆盖。无论是否启用 Chart Ingress，子路径请求都需要由入口代理剥离前缀后转发。Docker Compose 的配置模板未暴露此字段，不应将本节 Chart 参数直接作为 Compose 环境变量使用。

`grafana.ingress.path` / `grafana.rootURL`、`backend.config.wiki.application.prefixURL` 和 IAM 回调等外部地址保持各自契约，不会因站点路径自动改写。Grafana 等独立组件不必与产品入口共用路径；指向本产品的外部链接和回调则需配置为可经入口访问的地址。统一登录 Cookie 与平台共享语言偏好不受此路径参数改变。

## Jinja2 渲染限制

通过 `backend.config.jinja2x.limits` 调整内嵌渲染器的限制。各项均为正整数，未设置的项使用下表默认值。修改后需重启 Backend，单次请求不能覆盖配置。

| 参数 | 默认值 | 含义 |
| --- | ---: | --- |
| `maxTemplateSizeMB` | 1 | 单个模板的 UTF-8 大小（MiB） |
| `maxRequestSizeMB` | 16 | 模板与上下文编码后的完整 JSON 请求大小（MiB） |
| `maxOutputSizeMB` | 8 | 单次渲染的 UTF-8 输出大小（MiB）；嵌套配置按所有渲染字符串累计 |
| `maxNestedDepth` | 32 | 上下文和嵌套配置的对象、数组深度，根对象算一层 |
| `maxLoopIterations` | 10000 | 单个模板中 `for` 的累计迭代次数；一次嵌套配置展开中的 `$for` 另行累计 |
| `renderTimeoutSeconds` | 60 | 单次渲染或一次嵌套配置展开的超时秒数；调用方更短的超时仍然生效 |

超限时渲染失败，不返回截断结果。渲染器在编译前后、循环迭代、生成输出和调用后端函数时检查剩余时间，不强制终止共享进程。单次耗时操作可能晚于调用方的超时时间结束。

## 用户 Wiki 指引链接

`backend.config.wiki` 配置 backend 用户可见任务日志中的产品 Wiki 链接，默认为 `github` 模式：

```yaml
backend:
  config:
    wiki:
      mode: github
      github:
        repositoryURL: https://github.com/TencentBlueKing/bk-nodemgr
```

`github` 模式的仓库地址不包含 tag 或文档目录；backend 根据自身版本解析结果构建发布 tag，文档位于该 tag 的 `support-files/wiki/zh/` 和 `support-files/wiki/en/` 下，中文、英文任务提示分别链接到对应语言的文档。构建标记不作为 tag 的一部分；`debug` 等无法解析为发布版本的构建回退到 `master`，此时文档可能与运行版本不同。旧配置未指定 `wiki` 时使用上述默认值。阅读该模式的指引需要用户能够访问 GitHub。

无法访问 GitHub 的环境可切换为 `application` 模式，使用 application 服务随产品提供的文档，无需访问外网：

```yaml
backend:
  config:
    wiki:
      mode: application
      application:
        prefixURL: "https://nodemgr.example.com/#/wiki/"
application:
  config:
    wiki:
      enabled: true
```

application 的 Wiki 默认关闭，需设置 `application.config.wiki.enabled: true` 才会注册 `/wiki/` 路由；设为 `false` 后不提供文档访问。该开关不改变 backend 的链接模式，关闭前需确认 backend 不再生成指向该入口的链接。

`application.prefixURL` 必须配置为用户可访问的绝对 HTTP(S) 文档 URL 前缀，而不是集群内服务地址；不得包含凭据或 query，默认空值仅适用于 `github` 模式。标准 Web 阅读页使用 `/#/wiki/` 前缀，复用现有 Web 登录流程，不增加独立登录配置。通过子路径部署时，应保留 `#` 前的部署路径，例如 `https://nodemgr.example.com/deploy/#/wiki/`。请确保用户访问入口可访问 Web 页面，并将 `/wiki/` 原文请求转发至 application 服务；通过 `/deploy/` 子路径部署时，浏览器请求 `/deploy/wiki/`，入口代理需将其映射到 application 的 `/wiki/`。

backend 在该前缀后拼接 `zh/` 或 `en/` 及相对文件路径。例如，中文 SSH 排障指引为 `https://nodemgr.example.com/#/wiki/zh/troubleshooting/unix-ssh-connection-failed.md`，由 Web 阅读页渲染 Markdown，原文仍通过现有 `/wiki/` 接口读取；无需新增开关或接口。

原有 `https://nodemgr.example.com/wiki/` 前缀仍可使用，直接链接到原始 Markdown。`/wiki/` 保持匿名、只读访问，由上述 `application.config.wiki.enabled` 开关控制；阅读页的登录流程不改变原文可免登录访问的边界，请勿在产品 Wiki 中放置敏感信息。

## IAM V3 模型同步

启用 `iamV3.enabled` 后，安装和升级会自动执行 IAM V3 模型同步 Job；该开关独立于运行时鉴权开关 `backend.config.iamV3.enable`，默认关闭。网关和应用凭证仍取自 `backend.config.iamV3`。注册模型的 `iamV3.system.id` 默认是 `bk_nodemgr`，应与运行时 `systemID` 及 IAM 中已注册的系统一致，不能用应用 `appCode` 代替。`iamV3.option.allowActionReplace` 默认为 `false`；设为 `true` 时，Job 向 `do_migrate.py` 传入 `--allow-action-replace`，允许清理策略、删除旧 Action 并按目标资源绑定重建。此开关作用于本次全目录同步中所有发生资源绑定变化的 `upsert_action`，不只限于 `package_history_view`。

```yaml
iamV3:
  enabled: true
  system:
    id: bk_nodemgr
  option:
    allowActionReplace: true
```

启用前需确认目标系统、租户及全部绑定变更。**策略删除不可逆，已有授权不会自动迁移**；同步后需重新配置并验证受影响的权限。完成改绑后将此开关恢复为 `false`，后续同步对相同绑定只执行普通更新。关闭开关或回退 Chart 无法恢复已删除的策略。

Helmfile 部署时，在对应 environment 的 `env.yaml` 中配置顶层 `iamV3.enabled` 和 `iamV3.system.id`；`option.allowActionReplace` 等高级配置仍可通过 `overrides/backend.yaml` 覆盖。服务运行时 IAM 配置保持不变。

**升级注意：** 此前仅通过 `backend.config.iamV3.enable` 自动触发同步的环境，需显式设置 `iamV3.enabled: true` 才会继续同步；不需要同步时保持 `false`，不要关闭运行时鉴权。若已有 IAM 系统 ID 是 `bk-nodemgr` 或其他值，须显式保留原 ID 并与运行时配置一致，不要直接改用新的默认值，以免注册到另一套系统。

使用的 server 镜像需包含支持 `--allow-action-replace` 的迁移脚本；IAM 版本要求、异步删除及失败恢复边界见 [IAM V3 迁移工具](https://github.com/TencentBlueKing/bk-nodemgr/blob/master/support-files/bkiamv3/README.md#显式替换-action-资源绑定)。

## MCP 内置特性与完整覆写

在已有网关凭证、地址和 `config.stages` 配置上合并以下片段，可同步并启用产品内置的 MCP，无需复制资源清单：

```yaml
apigwSync:
  enabled: true
  mcp:
    enabled: true
```

`apigwSync.mcp.enabled` 默认关闭；开启时优先于 `extraEnvVars` 中的 `ENABLE_SYNC_MCP_SERVERS`，自动启用 MCP 同步。它不自动发布网关资源：`config.spec_version` 必须为 `2`，对应 stage 需已发布包含 MCP 所引用资源的版本。内置清单由同步镜像中的产品定义提供；开启特性时将其 `status` 设为 `1`，其他字段沿用产品定义，不额外更改公开性、OAuth 或调用权限。内置拓扑查询和执行诊断 MCP 对外公开，系统诊断 MCP 保持非公开；三者均支持 public client OAuth2 和 personal client token，调用仍需满足对应的用户认证及资源权限要求。

各 stage 的配置优先级如下，不按 MCP 名称或字段合并：

| `config.stages[].mcp_servers` | 行为                                                                     |
| ----------------------------- | ------------------------------------------------------------------------ |
| 未设置                        | 新开关开启时使用产品内置清单；关闭时不注入                               |
| 显式非空列表                  | 完整使用该列表，包括资源、状态、公开性及 OAuth 配置，不追加内置 MCP      |
| 显式 `[]`                     | 不注入内置定义，跳过该 stage 的 MCP 同步；不会删除或停用网关中已有的 MCP |

关闭新开关后，仍可通过原 `ENABLE_SYNC_MCP_SERVERS=true` 同步显式提供的完整定义。同步镜像在运行时读取部署配置和内置清单，生成只包含非空 MCP 定义的 `/data/mcp-definition.yaml`；新开关关闭且缺少定义，或显式提供空列表的 stage 不参与 MCP 同步。需要停用已有 MCP 时，应显式提供完整定义并设置 `status: 0`，不能用空列表代替。

产品内置 MCP 只维护在仓库 `apigw/mcp_servers.yaml` 的 `mcp_servers` 列表中，不包含 stage 或后端配置。新增或调整 MCP 后，正常构建并升级 apigw-sync 镜像即可，无需修改 Helm 模板或复制清单到 values。镜像中的 `/data/mcp_servers.yaml` 不受部署 ConfigMap 覆盖；所有未显式覆写的 stage 共用该清单。

直接运行同步镜像的脚本时，设置 `ENABLE_SYNC_MCP_SERVERS=true` 开启同步，另设 `ENABLE_BUILTIN_MCP_SERVERS=true` 使用内置清单；与 Chart 使用相同的装配和覆写规则。`mcp_servers.yaml` 不是可直接传给网关同步命令的完整 definition，应使用脚本生成的 `/data/mcp-definition.yaml`。

**升级注意：** 默认 `stages` 不再携带 MCP 清单。此前仅设置 `ENABLE_SYNC_MCP_SERVERS=true`、依赖 Chart 默认清单的部署，应迁移为 `apigwSync.mcp.enabled=true`；新开关会启用内置 MCP。若需保持停用状态或其他自定义策略，请在对应 stage 显式保留完整定义。已有显式 MCP 定义保持原样，不会被新开关改写。Chart 与同步镜像需配套升级，旧镜像不支持专用 MCP 同步文件。

## AIDEV 智能体同步

`aidevSync.enabled` 默认关闭。启用后，安装和升级均会在 APIGW、IAM 同步 Job 之后执行 `sync --confirm`，先同步 `bk-nodemgr-execution-debug`（节点管理-执行排障），再更新 `ai-nodemgr`（节点管理-助手）的草稿。**即使 `publish: false`，也会写入 Skill 并重建 Agent 关联。** 启用前先用同一镜像、空间和参数执行 `plan`。

- 仅维护线上 Agent：设置 `excludeResources: [agent/ai-nodemgr]` 保护其配置，Skill 仍会同步。
- 仅维护线上 Skill：设置 `excludeResources: [skill/bk-nodemgr-execution-debug]` 跳过上传，Agent 仍会引用目标空间中已有且可访问的同名 Skill。
- 两者都由平台手工维护时，关闭同步。

```yaml
# Multiple tenant example: replace tenantId with the actual app tenant.
backend:
  config:
    tenantMode: multiple
aidevSync:
  enabled: true
  bkApiUrlTmpl: https://example.com/api/{api_name}/{stage}
  bkAdminUsername: "" # Set to the deployment administrator's login name.
  tenantId: system
  space: system-bkaidev
  publish: false
  # Omit extraEnvVars when KMS is enabled.
  extraEnvVars:
    - name: BK_APP_CODE
      value: bk-nodemgr
    - name: BK_APP_SECRET
      valueFrom:
        secretKeyRef:
          name: bk-nodemgr-aidev
          key: app-secret
```

- 先将 `bk-nodemgr-aidev-sync` 推送到 `aidevSync.image` 指定的仓库。未指定 tag 时使用 `image.tag`。构建与离线校验见[集成方案](../../../docs/thirdparty/bk-aidev/v1/integration.md)。
- 应用需有目标空间权限和 BK User 虚拟用户查询权限。非 KMS 环境在 `aidevSync.extraEnvVars` 中独立配置 `BK_APP_CODE`、`BK_APP_SECRET`，只读取这两项。上例要求同命名空间已存在对应 Secret；如之前仅配置了 `apigwSync.extraEnvVars`，需在此显式配置，不会自动回退。KMS 环境使用全局信封。`bkAdminUsername` 填环境管理员登录名，留空回退到 `bk_admin`，单、多租户均经 BK User 解析。
- 单租户使用 `tenantMode: single`，填实际 `space`（如 `bkaidev`），省略 `tenantId`。多租户必须显式填写应用实际租户和 `system-bkaidev`，不根据空间推断租户。
- `publish: true` 提交常规发布，不等待平台后台完成。失败后 Job 不自动重试，重跑前先核对已写入状态；Helm 回滚不会撤销平台写入。

## IAM V4 模型同步

`iamV4.option.allowActionReplace` 默认为 `false`。设为 `true` 后，同步 Job 在 Action 资源绑定冲突时自动复用 `replace_action`，以 `cascade: ["role"]` 清理角色中的旧 Action 成员，再删除重建 Action，后续角色同步恢复模板中声明的成员。自定义角色中未在模板声明的成员不会自动恢复；不级联清理 RBAC/ABAC 授权。日志输出旧/新绑定及替换风险；IAM 拒绝删除时立即停止，不自动扩大级联范围或回滚。已有授权不会自动迁移，启用前需确认目标租户和受影响权限。此行为需要使用包含角色级联清理逻辑的工具镜像。

```yaml
iamV4:
  enabled: true
  option:
    allowActionReplace: true
```

运行时 `backend.config.iamV4.enable` 与本节 Job 开关独立；注册的 `iamV4.system.id` 应与运行时 `backend.config.iamV4.systemID` 一致，`provider.host/path` 必须形成 IAM 实际可访问的回调 URL。详细说明见 [IAM V4 迁移工具](https://github.com/TencentBlueKing/bk-nodemgr/blob/master/support-files/bkiamv4/README.md)。

## KMS 凭证集成

`kms.enabled` 默认 `false`。启用后通过 External Secrets Operator（ESO）从 KMS/Vault 拉取全局与已启用模块的凭证，服务启动时读取并解密 envelope，覆盖对应凭证字段；Chart 不安装 ESO 或 KMS 服务。

启用前需完成：

- 在集群安装支持目标 Chart 所用资源版本的 ESO 控制器与 CRD，并确认其能够访问 KMS。
- 配置真实 `kms.server`、`kms.tls` 和 `kms.modules.{global,application,backend,file}` 的 `path/role/credential`；这些值来自目标环境的 KMS 凭证注册结果，不应直接沿用示例。
- 为目标 namespace 的 ServiceAccount 完成 KMS Kubernetes auth 授权。默认 `serviceAccount.create=false` 且名称为空时使用 `default`，需按实际账户绑定 role。
- 准备 TLS/mTLS 所引用的 Secret，确认 ExternalSecret 已同步、目标 Secret 已生成后再检查服务启动。ESO 刷新 Secret 不等于服务已重新加载凭证，轮换时还需确认相应服务的加载方式。

普通 values 中的空凭证不能代替 KMS 侧的注册、授权和同步；排障时只查看状态与必要的脱敏信息，不输出 Secret 或完整 envelope。

## 公共组件配置

`etcd.enabled`、`redis.enabled`、`mongodb.enabled` 默认均为 `true`。使用外部服务时，将对应开关设为 `false` 并填写相应 `external*`；只设置外置地址而不关闭内置组件，不会切换连接。内置依赖的高可用、认证和持久化由各子 Chart 配置，需结合实际渲染结果检查。

外置 Redis 片段（合入完整 `values-env.yaml`）：

```yaml
redis:
  enabled: false
externalRedis:
  type: standalone
  addrs:
    - "redis.example.com:6379"
  password: "<REDIS_PASSWORD>"
  db: 0
```

不使用 `externalRedis.host/port/username` 配置连接，当前模板读取的是 `addrs`。

**外置Etcd配置**

| 参数                   | 类型   | 默认值               | 描述                                                      |
| ---------------------- | ------ | -------------------- | --------------------------------------------------------- |
| externalEtcd.endpoints | list   | `["127.0.0.1:2379"]` | 外置 Etcd endpoint 列表，使用外置服务时必须替换为实际地址 |
| externalEtcd.username  | string | 空                   | 外置etcd服务username                                      |
| externalEtcd.password  | string | 空                   | 外置etcd服务password                                      |
| externalEtcd.tls.ca    | string | 空                   | 外置etcd服务的客户端证书CA内容(base64编码)                |
| externalEtcd.tls.cert  | string | 空                   | 外置etcd服务的客户端证书Cert内容(base64编码)              |
| externalEtcd.tls.key   | string | 空                   | 外置etcd服务的客户端证书Key内容(base64编码)               |

**外置Redis配置**

| 参数                           | 类型   | 默认值     | 描述                                                                                       |
| ------------------------------ | ------ | ---------- | ------------------------------------------------------------------------------------------ |
| externalRedis.type             | string | standalone | 外置 Redis 类型：`standalone`、`cluster` 或 `sentinel`                                     |
| externalRedis.addrs            | list   | []         | `host:port` 列表；standalone 填单个服务地址，cluster 填节点地址，sentinel 填 Sentinel 地址 |
| externalRedis.password         | string | 空         | 外置 Redis 服务密码                                                                        |
| externalRedis.db               | int    | 0          | standalone/sentinel 数据库编号，cluster 模式忽略                                           |
| externalRedis.masterName       | string | 空         | sentinel 模式的 master 名称                                                                |
| externalRedis.sentinelPassword | string | 空         | Sentinel 端点要求密码认证时填写，Redis 数据节点密码填在 `externalRedis.password`           |
| externalRedis.tls.ca           | string | 空         | 外置redis服务的客户端证书CA内容(base64编码)                                                |
| externalRedis.tls.cert         | string | 空         | 外置redis服务的客户端证书Cert内容(base64编码)                                              |
| externalRedis.tls.key          | string | 空         | 外置redis服务的客户端证书Key内容(base64编码)                                               |

**外置MongoDB配置**

| 参数                           | 类型   | 默认值          | 描述                                                              |
| ------------------------------ | ------ | --------------- | ----------------------------------------------------------------- |
| externalMongodb.replicaSetName | string | rs0             | 外置mongodb服务replica set名称                                    |
| externalMongodb.hosts          | array  | `[""]`          | 外置 MongoDB 地址列表；mongodb.enabled=false 时必须替换为实际地址 |
| externalMongodb.username       | string | nodemgr         | 外置mongodb服务用户名                                             |
| externalMongodb.password       | string | defaultpassword | 外置mongodb服务密码                                               |
| externalMongodb.database       | string | nodemgr         | 外置mongodb服务DB名称                                             |
| externalMongodb.authSource     | string | admin           | 外置mongodb服务认证数据库                                         |
| externalMongodb.authMechanism  | string | SCRAM-SHA-256   | 外置mongodb服务认证机制                                           |
| externalMongodb.tls.ca         | string | 空              | 外置mongodb服务的客户端证书CA内容(base64编码)                     |
| externalMongodb.tls.cert       | string | 空              | 外置mongodb服务的客户端证书Cert内容(base64编码)                   |
| externalMongodb.tls.key        | string | 空              | 外置mongodb服务的客户端证书Key内容(base64编码)                    |

## 自监控配置

自监控组件的配置、采集链路、存储限制及验证要求见 [自监控指南](MONITORING.md)。

## Application 浏览器 RUM 上报

直接使用 Helm 部署时，RUM 默认关闭。使用 Helmfile 部署时，RUM 默认[跟随 Trace Gateway](../../helmfile/bk-nodemgr/README.md#自监控-release)。如需单独指定采集端，配置 `application.config.rum`：

```yaml
application:
  config:
    rum:
      enabled: true
      appName: "bk-nodemgr-staging"
      environment: "staging"
      endpoint: "https://collector.example.com/v1/rum"
      token: "<token>"
```

`appName` 填写蓝鲸 RUM 登记的应用名（`app_name`），不是展示别名，默认值为 `bk-nodemgr`。`environment` 填写实际部署环境，默认值为 `production`。Application 将这两项和当前发布版本注入页面，请勿在其中填写敏感信息。

`endpoint` 填写 Application 可访问的完整上报 URL，可包含采集端要求的查询参数。蓝鲸 RUM 使用上例中的 `/v1/rum`；标准 OTLP/HTTP Trace 接收端通常使用 `/v1/traces`。

需要鉴权时请使用 HTTPS，`token` 填写仅有 RUM 写入权限的原始 Token，不含 `Bearer` 前缀。无需鉴权时可省略 `token`。

Helm 会将 `token` 写入 Application ConfigMap。请限制配置的读取权限，不要将真实 Token 提交到仓库。

使用 Docker Compose 时，在生成配置前修改 `install/docker-compose/bk-nodemgr/templates/config/bk-nodemgr-application.yml.tpl` 中的 `rum` 配置；二进制部署修改 Application 配置中的同名字段。

调整应用名或环境无需重新构建前端。启用后，浏览器向站点根路径下的 `rum/v1/rum` 发送 POST 请求。入口代理需将该路径转发至 Application，并保留外部 Host。上报沿用 Application 基础服务的认证配置，由 Application 向 Collector 注入凭证。登录后可在浏览器网络面板确认上报返回 `204`，请求中不应出现 Collector 地址或 Token。旧版前端构建变量 `BK_RUM_APP_NAME`、`BK_RUM_ENDPOINT`、`BK_RUM_TOKEN` 不再生效。

## Application 登录接口

`application.config.bkSaaS.bkLogin.useLegacyAPI` 默认为 `false`。保持默认值且 `authType=bk_token` 时，所有租户模式均使用 `/open/bk-tokens/userinfo/`，需要配置可访问该接口的 `endpoints` 和网关应用凭证 `appCode`、`appSecret`，以及所选 `authMode` 所需的认证参数。`loginURL` 仍用于浏览器登录跳转，不能代替 API 网关地址。

`useLegacyAPI: true` 仅支持 `application.config.tenantMode=single`，不支持多租户。`authType=bk_ticket` 的接口与认证行为不变。旧版单租户环境的影响范围、迁移示例和验证要求见 [v3.0.1-alpha.114 升级说明](UPGRADE.md#v301-alpha114)。

### 登录回跳地址白名单

`application.config.web.allowedLoginRedirectOrigins` 默认为 `[]`，不启用白名单，保持现有登录回跳行为。需要限制回跳地址时，填写允许的对外访问入口，仅包含协议、域名和可选端口：

```yaml
application:
  config:
    web:
      allowedLoginRedirectOrigins:
        - "https://nodemgr.example.com"
        - "https://portal.example.com:8443"
```

白名单按协议、域名和有效端口匹配，不使用字符串前缀匹配；域名不区分大小写。HTTP 省略端口等同于 `80`，HTTPS 省略端口等同于 `443`。配置地址可带末尾 `/`，不能包含其他路径、账号密码、查询参数、片段或通配符，格式错误会导致启动失败。

回跳地址中的路径和查询参数保持不变，同一入口下的共享域名子路径、嵌套子路径无需分别配置。白名单不区分同一协议、域名和端口下的不同应用路径，不能用来实现路径级隔离。

配置非空时，未登录访问首页所生成的 `c_url` 必须匹配白名单，否则返回 HTTP 403，不跳转到登录平台。此检查仅作用于登录 Cookie 缺失或为空时的自动登录跳转，不是全站 Host 过滤。启用前需列全用户实际使用的入口，并确认代理链传入的 Host 和协议与白名单一致；白名单不改变现有代理头处理方式，也不会还原被代理剥离的路径。修改后需重启 application 服务。

使用 Helmfile 时，在 environment 中配置相同的 `application.config.web.allowedLoginRedirectOrigins` 字段。使用 Docker Compose 时，在生成服务配置前修改 `templates/config/bk-nodemgr-application.yml.tpl` 中的 `web.allowedLoginRedirectOrigins`；二进制部署在服务 YAML 中配置相同的 `web.allowedLoginRedirectOrigins` 字段。

## 用户标识兼容与平台升级

`backend.config.userManager.useLegacyUsername`、`application.config.userManager.useLegacyUsername` 和 `file.config.userManager.useLegacyUsername` 均默认为 `false`，必须在三个服务中同步配置。该开关仅控制是否沿用 `bk_username = login_name` 的旧用户标识规则，与 `tenantMode` 独立；`tenantMode` 仍负责租户模式，不用于判断用户标识体系。`useLegacyUsername: true` 仅支持 `single`，不允许用于 `multiple`。

以下 7.2/7.3 指**蓝鲸平台大版本**，不是节点管理版本：

| 蓝鲸平台 | 租户模式             | 三个服务的 `userManager.useLegacyUsername` | 用户标识处理                                                       |
| -------- | -------------------- | ------------------------------------------ | ------------------------------------------------------------------ |
| 7.2      | 非多租户（`single`） | `true`                                     | 沿用 `bk_username = login_name`，不调用 lookup                     |
| 7.3      | `single`             | `false`                                    | 按当前租户通过用户管理 lookup 将 `login_name` 映射为 `bk_username` |
| 7.3      | `multiple`           | `false`                                    | 按当前租户通过用户管理 lookup 将 `login_name` 映射为 `bk_username` |

仍运行蓝鲸 7.2 平台时，即使升级节点管理，也必须保留三个服务的 `useLegacyUsername: true`：

```yaml
backend:
  config:
    userManager:
      useLegacyUsername: true
application:
  config:
    userManager:
      useLegacyUsername: true
file:
  config:
    userManager:
      useLegacyUsername: true
```

蓝鲸平台从 7.2 升级到 7.3 时，必须同步将三个服务切换为 `false`，确保 `userManager.endpoints`、应用凭证及请求租户标识与目标环境一致。File 使用 lookup 解析配置的 `gse.user`，不枚举租户。用户管理 lookup 默认仅需应用认证，无需申请资源权限；目标环境若调整了网关策略，须按实际配置处理，见[第三方 APIGateway 资源使用清单](../../../docs/operation/installation/thirdparty_apigateway_permission.md#bk-user)。7.3 关闭多租户后的 `single` 模式不等同于 7.2 旧版，仍需 lookup。lookup 请求失败、无权限或未找到用户时会返回错误，**不会回退为 `bk_username = login_name`**；应修复权限、租户或用户数据，而不是通过开启兼容开关绕过。

使用 Helmfile 时，在 environment 的 `backend.config.userManager`、`application.config.userManager` 和 `file.config.userManager` 中同步设置该字段；Docker Compose 在三个服务的配置模板中提供固定默认值 `false`，部署到蓝鲸 7.2 前须同步改为 `true`。本开关不替代 `application.config.bkSaaS.bkLogin.useLegacyAPI`，登录接口的兼容配置仍按上一节选择。

## Ingress 访问配置

Ingress 默认关闭。按访问对象区分为三类：`application.ingress` 用于节点管理 Web/API 服务入口，`backend.ingress` 用于 backend TCP 服务入口，`grafana.ingress` 用于自监控 Grafana 入口。

**Application Ingress**

`application.ingress` 支持两种模式：`className` 为空时使用 BCS Network Extension Ingress；`className` 非空时使用标准 Kubernetes Ingress。

| 参数                                | 类型   | 默认值              | 描述                                            |
| ----------------------------------- | ------ | ------------------- | ----------------------------------------------- |
| application.ingress.enabled         | bool   | false               | 是否创建 application Ingress                    |
| application.ingress.lbid            | string | 空                  | BCS Network Extension 负载均衡实例 ID           |
| application.ingress.lbPolicy        | string | WRR                 | BCS 负载均衡策略，可选 `WRR`、`LEAST_CONN`      |
| application.ingress.isDirectConnect | bool   | true                | BCS Network Extension 是否使用直连模式          |
| application.ingress.certID          | string | 空                  | BCS HTTPS 证书 ID，配置后使用 HTTPS 监听        |
| application.ingress.domain          | string | nodemgr.example.com | 访问域名                                        |
| application.ingress.path            | string | /                   | 访问路径                                        |
| application.ingress.className       | string | 空                  | 标准 Kubernetes IngressClass 名称，例如 `nginx` |
| application.ingress.tlsSecretName   | string | 空                  | 标准 Kubernetes Ingress TLS Secret 名称         |

标准 Kubernetes Ingress 示例：

```yaml
application:
  ingress:
    enabled: true
    className: nginx
    domain: nodemgr.example.com
    path: /
    tlsSecretName: nodemgr-tls
```

BCS Network Extension Ingress 示例：

```yaml
application:
  ingress:
    enabled: true
    lbid: <bcs-lb-id>
    lbPolicy: WRR
    isDirectConnect: true
    certID: <bcs-cert-id>
    domain: nodemgr.example.com
    path: /
```

### Application 子路径入口

Chart 管理的自动前缀剥离仅支持 `className: nginx`，且集群中名为 `nginx` 的 IngressClass 必须由社区版 `ingress-nginx`（`spec.controller: k8s.io/ingress-nginx`）处理。名称为 `nginx` 并不能证明实际控制器符合要求；部署前应由集群管理员确认。该项目已于 2026 年 3 月退役，不再提供维护及安全修复；此配置用于已有的兼容环境，不建议因此新装该控制器。F5 NGINX Ingress、BCS Network Extension 及其他控制器不适用这组注解。

例如，将产品部署在 `https://ops.example.com/nodemgr/`：

```yaml
application:
  config:
    front:
      bkSiteURL: /nodemgr/
  ingress:
    enabled: true
    className: nginx
    domain: ops.example.com
    path: /nodemgr/
    tlsSecretName: ops-tls
```

Chart 生成 `pathType: ImplementationSpecific`、`/nodemgr(/|$)(.*)` 匹配规则，以及 `nginx.ingress.kubernetes.io/use-regex: "true"` 和 `nginx.ingress.kubernetes.io/rewrite-target: /$2` 注解。第一个捕获组界定完整路径段，第二个捕获组保留转发路径：

| 浏览器请求 | Application 收到 | 用途 |
| ---------- | ---------------- | ---- |
| `/nodemgr`、`/nodemgr/` | `/` | 首页及登录跳转 |
| `/nodemgr/assets/app.js` | `/assets/app.js` | 前端静态资源 |
| `/nodemgr/api/v3/...` | `/api/v3/...` | 用户态 API |
| `/nodemgr/static/login_success.html` | `/static/login_success.html` | 登录回调 |
| `/nodemgr/wiki/zh/...` | `/wiki/zh/...` | 已启用的内嵌 Wiki 原文 |
| `/job/`、`/nodemgr-other/` | 不由本规则转发 | 同域其他产品或实例 |

查询参数保持不变；Application 的内部路由不增加站点前缀，生成给浏览器的链接仍带 `/nodemgr/`。根路径部署继续使用原来的 `Prefix` 规则，不添加重写。Backend 的 TCP Ingress 和 Grafana 的独立入口均不改变。

**范围与兼容限制：**

- 自动规则支持由字母、数字、`/`、`.`、`_`、`~`、`-` 组成的未转义站点路径；其中 `.` 按字面匹配，不当作正则通配符。其他路径可继续用于 `bkSiteURL`，但需使用自建入口。
- BCS、其他 className 的非根路径配置在启用 Chart Application Ingress 时渲染失败；不会静默生成无法剥离前缀的规则。使用自建入口时设置 `application.ingress.enabled: false`，保留 `bkSiteURL`，由入口完成相同转发。
- 自动规则管理上述两个注解，不要在 `commonAnnotations` 中重复设置；它们会被应用到其他资源，且可能覆盖路径约定。发生冲突时渲染失败。
- `ingress-nginx` 的 `use-regex` 或 `rewrite-target` 会使同一 host 下的其他 Ingress 路径也按不区分大小写的正则匹配。部署前必须核对同域其他产品的 `Exact` / `Prefix` 规则，不要依靠仅大小写不同的路径区分实例；本 Chart 无法保证其他 Ingress 的规则不受影响。
- Chart 渲染成功不等于完成部署验证。应通过真实入口检查首页和懒加载资源、API、未登录跳转、退出与登录回调；同时验证另一产品和不同实例的路径、私有存储及登录通知仍符合共存约定。不要将该检查替换为直接访问 Application Service。

Helmfile 的对应环境配置如下；它将 `path` 同时传给上述入口和前端字段：

```yaml
global:
  ingress:
    enabled: true
    className: nginx
    domain: ops.example.com
    path: /nodemgr/
    tlsSecretName: ops-tls
```

重写机制见 [ingress-nginx 官方示例](https://kubernetes.github.io/ingress-nginx/examples/rewrite/)，同域影响见 [Kubernetes 路径匹配说明](https://kubernetes.io/blog/2026/02/27/ingress-nginx-before-you-migrate/)。

**Backend Ingress**

`backend.ingress` 创建的是 BCS Network Extension TCP Ingress，会暴露 `backend.config.basicServer.port` 和 `backend.config.proxyServer.port`。

| 参数                            | 类型   | 默认值 | 描述                                       |
| ------------------------------- | ------ | ------ | ------------------------------------------ |
| backend.ingress.enabled         | bool   | false  | 是否创建 backend TCP Ingress               |
| backend.ingress.lbid            | string | 空     | BCS Network Extension 负载均衡实例 ID      |
| backend.ingress.lbPolicy        | string | WRR    | BCS 负载均衡策略，可选 `WRR`、`LEAST_CONN` |
| backend.ingress.isDirectConnect | bool   | true   | 是否使用直连模式                           |

```yaml
backend:
  ingress:
    enabled: true
    lbid: <bcs-lb-id>
    lbPolicy: WRR
    isDirectConnect: true
```

**Grafana Ingress**

`grafana.enabled=true` 只会创建 Grafana 服务，默认不会创建外部访问入口。需要通过 Ingress 访问 Grafana 时，请同时启用 `grafana.ingress.enabled=true`，并确保 `grafana.rootURL` 与 Ingress 的域名和路径一致。

| 参数                             | 类型   | 默认值              | 描述                            |
| -------------------------------- | ------ | ------------------- | ------------------------------- |
| grafana.ingress.enabled          | bool   | false               | 是否创建 Grafana Ingress        |
| grafana.ingress.ingressClassName | string | 空                  | IngressClass 名称，例如 `nginx` |
| grafana.ingress.hosts            | list   | chart-example.local | Grafana 访问域名                |
| grafana.ingress.path             | string | /                   | Grafana 访问路径                |
| grafana.ingress.pathType         | string | Prefix              | Ingress 路径匹配类型            |
| grafana.ingress.tls              | list   | []                  | HTTPS 证书配置                  |

```yaml
grafana:
  enabled: true
  rootURL: https://nodemgr.example.com/grafana/
  ingress:
    enabled: true
    ingressClassName: nginx
    hosts:
      - nodemgr.example.com
    path: /grafana
    pathType: Prefix
    tls:
      - secretName: nodemgr-grafana-tls
        hosts:
          - nodemgr.example.com
```

> 注: 使用子路径访问 Grafana 时，`grafana.rootURL` 必须包含相同子路径并以 `/` 结尾，例如 `https://nodemgr.example.com/grafana/`。如果只使用根路径访问，可将 `grafana.ingress.path` 设置为 `/`，并将 `grafana.rootURL` 设置为对应域名根路径。
