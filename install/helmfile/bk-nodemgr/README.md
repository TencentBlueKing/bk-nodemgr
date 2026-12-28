# bk-nodemgr Helmfile

本目录提供 bk-nodemgr 的 Helmfile 部署入口，目标是用一份 `example` environment 在 Kubernetes/minikube 中部署一套多租户示例环境。

## 部署模型

`example` environment 拆成 5 个 release。每个 release 使用同一个 `bk-nodemgr` chart，通过不同 values template 控制启用的模块。

| 顺序 | module        | namespace                      | 职责                                |
| ---- | ------------- | ------------------------------ | ----------------------------------- |
| 1    | `deps`        | `bk-nodemgr-deps`              | 部署内置 `etcd`、`redis`、`mongodb` |
| 2    | `file`        | `blueking-nodemgr-file`        | 部署 File 服务                      |
| 3    | `backend`     | `blueking-nodemgr-backend`     | 部署 Backend 服务                   |
| 4    | `application` | `blueking-nodemgr-application` | 部署 Application 服务               |
| 5    | `monitoring`  | `bk-nodemgr-monitoring`        | 部署自监控组件                      |

`diff`、`apply`、`sync` 按上表顺序执行；`destroy` 反向执行。

```mermaid
flowchart LR
  deps[deps: etcd/redis/mongodb]
  file[file service]
  backend[backend service]
  application[application service]
  monitoring[monitoring stack]

  deps --> file
  deps --> backend
  deps --> application
  file --> backend
  backend --> application
  file -.metrics/logs/traces.-> monitoring
  backend -.metrics/logs/traces.-> monitoring
  application -.metrics/logs/traces.-> monitoring
```

## 配置入口

主配置文件是 `environments/example/env.yaml`。

该文件只放 environment 差异和必须显式填写的业务字段，不重复 `install/helm/bk-nodemgr/values.yaml` 已有默认值。

核心分区：

- `releaseName`：Helm release name。
- `chart`：chart 来源；本地 example 默认指向 `../../helm/bk-nodemgr`。
- `namespaces`：5 个 release 的 namespace。
- `global`：多租户、BlueKing app、统一 JWT 和访问用户配置。
- `global.ingress`：统一入口域名、path、ingress class 和 TLS secret；Grafana 默认使用这里的 `grafanaPath`。
- `global.bkApiUrlTmpl`：BlueKing API Gateway 基础地址模板，不含 stage。
- `backend.config`：Backend 需要用户显式确认的业务字段。
- `application.config`：Application 需要用户显式确认的业务字段。
- `file.config`：File 需要用户显式确认的业务字段。
- `kms`：KMS 凭证集成（ESO），默认关闭；开启后各模块 release 渲染 SecretStore + ExternalSecret。

## 用户必须确认的字段

`example` 保留空值或示例值，用于提示用户部署前必须按目标环境调整。

### global

- `global.appSecret`：真实 BlueKing app secret。
- `global.user`：调用 BlueKing API 的用户名。
- `global.access.virtualUser`：Backend/Application 使用的虚拟用户。
- `global.serviceJwt.symmetricKey`：File、Backend、Application 之间共享的 JWT symmetric key。
- `global.bkApiUrlTmpl`：与上游 `BK_API_URL_TMPL` 一致，默认 `https://example.com/api/{api_name}`。
- `global.ingress`：Application 和 Grafana 共用的入口配置；`path` 用于 Application，`grafanaPath` 用于 Grafana。

`global.ingress.path` 默认是 `/`。例如填 `/nodemgr/` 时，Helmfile 将它用作入口的请求匹配路径 `application.ingress.path`，也用作 `application.config.front.bkSiteURL` 的默认值。两者用途不同：入口剥离前缀后，Application 收到的首页请求是 `/`，但生成给浏览器的登录返回地址仍要带 `/nodemgr/`。详见 [入口转发与浏览器链接](../../helm/bk-nodemgr/CONFIGURATION.md#入口转发与浏览器链接)。

启用 `global.ingress.enabled: true` 且 `className: nginx` 时，Chart 为社区版 `ingress-nginx` 生成 Application 子路径的前缀剥离规则；根路径不添加重写。子路径部署使用其他控制器或自建代理时，保持 `global.ingress.enabled: false`，仍将 `path` 填为浏览器看到的路径，并由自建代理剥离前缀后转发到 Application。控制器要求、同域影响和示例见 [Application 子路径入口](../../helm/bk-nodemgr/CONFIGURATION.md#application-子路径入口)。

已有的 `application.config.front.bkSiteURL` 显式配置仍然生效；启用 Chart Ingress 时，它必须与入口路径一致，否则 Chart 渲染失败。高级覆盖仍使用 `overrides/application.yaml`；两处路径有变更时须保持一致。Grafana 继续使用 `global.ingress.grafanaPath`；Wiki 和 IAM 的外部地址需按各自配置填写，不随 Application 路径改写。

### API Gateway

`global.bkApiUrlTmpl` 使用 `{api_name}` 占位符，不带 stage。可填写 `https://example.com/api/{api_name}` 或 `https://{api_name}.apigw.example.com`。Helmfile 按下面的映射替换网关名，为服务 endpoint 和 IAM 回调地址补上 `/prod`。例如，使用默认模板时，IAM V4 同步访问 `https://example.com/api/bkiam/prod`，回调地址使用 `https://example.com/api/bk-nodemgr/prod` 加上 `provider.path`。

**升级前**，将旧模板 `https://example.com/api/{gateway_name}/prod` 改为 `https://example.com/api/{api_name}`，否则渲染会失败。原来使用 `/test` 等其他 stage 时，请在对应 release 的 `overrides/*.yaml` 中覆盖相关 endpoint 和 `provider.host`，填写含 stage 的完整地址，不要填模板。

当前映射：

- `nodemgr` -> `bk-nodemgr`
- `cmdb` -> `bk-cmdb`
- `gse` -> `bk-gse`
- `userManager` -> `bk-user`
- `bkUserWebURL` -> `bk-user-web`
- `bkLogin` -> `bk-login`
- `iamV3` -> `bk-iam`
- `iamV4` -> `bkiam`
- `notice` -> `bk-notice`
- `monitor` -> `bk-monitor`

### backend

- `backend.config.basicServer.jwtServerConfig.publicKeyPem`：API Gateway 调用 Backend 时使用的 JWT public key。`cryptoType: asymmetric` 是 chart 固定语义，不在 `env.yaml` 中重复配置。
- `backend.config.cmdb.supplierAccount`：CMDB supplier account。
- `backend.config.networkUnit.defaultDirectUnit`：默认直连 network unit。
- `backend.config.gse.pluginSlotID`、`backend.config.gse.pluginSlotToken`：GSE plugin slot 信息。
- `backend.config.gseDeployConfs`：Linux/Windows 部署路径和脚本配置。
- `backend.config.iamV3`、`backend.config.iamV4`：运行时 IAM 是否启用、system ID 和 callback path。
- 顶层 `iamV3.enabled`、`iamV4.enabled`：对应版本的 IAM 模型同步开关，独立于运行时鉴权，默认 `false`。
- 顶层 `iamV3.system.id`、`iamV4.system.id`：已注册的 IAM system ID，默认 `bk_nodemgr`，不从 `global.appCode` 推导，须与对应运行时 `backend.config.iamV3.systemID`、`backend.config.iamV4.systemID` 保持一致。`iamV3.provider.host`、`iamV4.provider.host` 为空时，使用 `global.bkApiUrlTmpl` 生成 `bk-nodemgr` 网关地址；原生 overrides 仍优先。
- `iamV3.provider.path`、`iamV4.provider.path` 未设置或为空时，分别取 `backend.config.iamV3.callbackPath`、`backend.config.iamV4.callbackPath`，默认是 `/api/v3/iam/v3/resource`、`/api/v3/iam/v4/resource`。显式 `provider.path` 优先；`callbackPath` 不改变 Backend 固定路由，自定义外部路径需配置相应网关映射。在原生 overrides 中修改 `callbackPath` 时，须同时覆盖对应的 `provider.path`，因为 environment 映射已在 overrides 加载前完成。

### apigwSync

顶层 `apigwSync` 映射到 backend release 的 Chart 原生配置，默认 `enabled: false`。启用后由 Chart 的 post-install/post-upgrade Job 同步网关，不新增独立 release。

填写示例见 [`environments/example/env.yaml`](environments/example/env.yaml) 的 `apigwSync`。应用凭证默认复用 `global.appCode`、`global.appSecret`；开启 KMS 时仍由 Chart 的 KMS 集成解析凭证。`BK_API_URL_TMPL` 默认直接使用 `global.bkApiUrlTmpl`，由同步工具补上管理 API 的 `/prod/`。不要提交真实凭证。

普通环境只需配置 `enabled`、`mcp.enabled` 和 `config.stages`：示例 stage 为 `prod`，回源地址使用 example 的 Backend Service 域名和 `basicServer` 端口 `28102`。修改 release、namespace 或端口时，须同步调整回源地址；API Gateway 无法访问集群 Service 时，改用其可达的地址。回源地址只包含协议、域名或 IP 和可选端口，不包含路径。启用前核对实际配置，默认不发布 stage，MCP 同步默认关闭。

网关名 `bk-nodemgr` 和默认不发布参数由模板提供，无需重复填写环境变量。只有管理 API 地址规则与全局模板不同、使用独立同步应用或需要其他高级参数时，才显式配置 `apigwSync.extraEnvVars`；也可通过 `overrides/backend.yaml` 覆盖。显式列表（包括空列表）不会与自动生成的环境变量合并。

`extraEnvVars` 和 `config.stages` 均按列表整体覆盖。自定义 `extraEnvVars` 时应显式保留 `NO_PUB: "true"`，且不要设置 `RELEASE_STAGES`，除非确实需要发布；当前同步脚本只要收到非空 `RELEASE_STAGES` 就会执行对应 stage 的发布。关闭发布不代表只读：同步仍会更新网关配置、资源、文档和授权，并删除不在资源定义中的旧资源。

完整字段及默认值见 `../../helm/bk-nodemgr/values.yaml` 的 `apigwSync`。`overrides/backend.yaml` 中的原生配置仍优先于 environment 映射。

### aidevSync

顶层 `aidevSync` 仅传给 backend release，默认关闭。`aidevSync.bkApiUrlTmpl` 未填写时，直接使用 `global.bkApiUrlTmpl`，由同步工具补上 `prod`。`global.tenantMode` 决定单、多租户模式，不推导应用租户或空间。设置 `aidevSync.bkAdminUsername` 为部署平台生成的管理员登录名，不传 `BKAI_USERNAME`。

启用前确认已推送独立同步镜像，并核对[凭据、空间与覆盖范围](../../helm/bk-nodemgr/CONFIGURATION.md#aidev-智能体同步)。未启用 KMS 时，在 `aidevSync.extraEnvVars` 中独立配置 `BK_APP_CODE` 和 `BK_APP_SECRET`，不读取 `apigwSync.extraEnvVars` 或 `global.appSecret`。启用 KMS 时使用全局信封。

### application

- `application.config.front.*`：前端页面使用的 BlueKing URL。
- `application.config.bkSaaS.bkLogin.loginURL`、`authType`：登录配置。
- `application.config.bkPaaS.analysisScript`：PaaS analysis script。
- `application.config.notice.enabled`：通知能力是否启用。
- `application.config.iamV3`：IAM V3 是否启用、system ID 和 callback path。

### file

- `file.config.repo.endpoint`、`projectID`、`repoName`、`accessKey`、`secretKey`：BKRepo 直连配置。该配置不走 API Gateway，必须显式填写。
- `file.config.gse.pluginSlotID`、`file.config.gse.pluginSlotToken`：GSE plugin slot 信息。
- `file.config.userManager.useLegacyUsername`：仅蓝鲸平台 7.2 的单租户环境启用，须与 Backend、Application 同步；默认 `false`，通过用户管理 lookup 解析 `file.config.gse.user`。网关地址和应用凭证沿用 `global` 与 `gateways.userManager` 映射。

### kms

- `kms.enabled`：是否启用 KMS 凭证集成（ESO），默认关闭。
- `kms.server`：KMS/Vault server 地址；`kms.tls`：到 KMS 的单向/mTLS 配置。
- `kms.modules.{global,application,backend,file}`：各凭证的 `path`、`role`、`credential`，由 KMS 注册凭证时生成。
- 注意：ESO 使用各模块 release namespace 下的 ServiceAccount 做 KMS Kubernetes auth（chart 默认 `serviceAccount.create=false`，即 `default` SA），KMS 侧 role 需按 namespace 绑定对应 SA。

## 内置依赖与 external 覆盖

`example` 默认部署 `deps` release，并在 `file`、`backend`、`application` template 中自动生成内部依赖地址：

- `externalEtcd` 指向 `bk-nodemgr-etcd-headless.<deps namespace>.svc.cluster.local:2379`
- `externalRedis` 指向 `bk-nodemgr-redis-headless.<deps namespace>.svc.cluster.local:6379`
- `externalMongodb` 指向 `bk-nodemgr-mongodb-headless.<deps namespace>.svc.cluster.local:27017`

不要把这些内部地址写进 `env.yaml`。它们是 Helmfile topology 推导值。

如果目标环境已有外部 Etcd/Redis/MongoDB，在对应 `overrides/*.yaml` 覆盖 `externalEtcd`、`externalRedis`、`externalMongodb`。

使用外部 Redis Sentinel 时，在 `overrides/backend.yaml` 和 `overrides/file.yaml` 中配置 `externalRedis.type: sentinel`，并设置 Sentinel 地址列表 `addrs`、主节点名称 `masterName` 和 Redis 数据节点密码 `password`。Sentinel 要求密码认证时，同时填写 `sentinelPassword`。

## overrides 边界

`environments/example/overrides/*.yaml` 是 Helm 原生兜底覆盖入口，不是常规环境配置入口。

规则：

- 常规 environment 配置写入 `env.yaml`。
- 已识别的用户必填字段按 `backend`、`application`、`file` 分组写入 `env.yaml`。
- 只有 shared template 没覆盖到、或需要临时覆盖 chart 原生 values 时，才写 `overrides/*.yaml`。
- 外部依赖替换也通过 `overrides/*.yaml` 完成。

## 自监控 release

在 `env.yaml` 中通过 `monitoring.enabled` 一键控制内置自监控体系，省略时默认为 `true`：

```yaml
monitoring:
  enabled: true
```

`monitoring` release 参考 `install/helm/bk-nodemgr/values-example.yaml`，启用自监控时部署：

- `tempo`
- `opentelemetryGateway`
- `prometheus`
- `grafana`
- `loki`
- `alloy`
- `pyroscope`

默认保留本地持久化配置：

- Prometheus：`8Gi`
- Loki：`8Gi`
- Grafana：`1Gi`
- Pyroscope：`10Gi`

Grafana 默认配置：

- `rootURL` 根据 `global.ingress.domain` 和 `global.ingress.grafanaPath` 生成。
- `ingress.enabled` 使用 `global.ingress.enabled`。
- `ingressClassName` 使用 `global.ingress.className`。
- `hosts` 使用 `global.ingress.domain`。
- `path` 使用 `global.ingress.grafanaPath`。
- TLS secret 使用 `global.ingress.tlsSecretName`；为空时不渲染 TLS。

`monitoring.enabled` 只控制内置自监控体系。启用自监控或配置外部 Trace 采集端时，Helmfile 会启用 Gateway。浏览器 RUM 默认跟随服务端 Trace，**所有外部 Trace 采集端也会收到浏览器数据**。

| `monitoring.enabled` | `opentelemetryGateway.exporters` | Trace 和 RUM 默认上报目标 |
| --- | --- | --- |
| `true` | 空 | 内置 Tempo |
| `true` | 非空 | 内置 Tempo + 外部采集端 |
| `false` | 空 | 不自动启用 Trace 和 RUM 上报 |
| `false` | 非空 | 仅外部采集端（保留 Gateway） |

Application 默认通过 OTLP/HTTP 将 RUM 转发到 Gateway 的 `4318` 端口，路径为 `/v1/traces`。可在 `env.yaml` 中通过 `application.config.rum` 单独控制：

- `enabled: false`：关闭浏览器上报，不影响服务端 Trace。
- `enabled: true`：未填写 `endpoint` 时使用 Gateway；Gateway 未启用时必须填写完整上报 URL。
- 指定 `endpoint` 时，Application 只向该地址转发，不再经过默认 Gateway。蓝鲸 RUM 的地址和 `token` 示例见 [Application 浏览器 RUM 上报](../../helm/bk-nodemgr/CONFIGURATION.md#application-浏览器-rum-上报)。

Gateway 启用时，`file`、`backend`、`application` 的 tracing 自动指向它。HTTP 服务端、Workflow、内部服务调用、第三方服务调用、文件存储与下载及 Global Trace 的缺省采样率为 `1`；MongoDB、Redis 的缺省采样率为 `0`。仅对相应服务支持的组件生效，不会启用原本关闭的业务功能。用户在 `env.yaml` 的 `<service>.config.<component>.traceSampleRate` 中显式配置的值（包括 `0`）优先，Global Trace 使用 `<service>.config.tracing.globalService.traceSampleRate`；原生 overrides 仍可覆盖最终值。

Gateway 关闭时，不再自动注入 OTLP 配置及采样率，沿用 Chart 默认值或用户显式配置。内置自监控关闭时，也不再默认开启 Profiling 或注入 Pyroscope 地址；服务日志与 Metrics 接口仍保留。

如需额外发送到统一采集端，在 `env.yaml` 的 `opentelemetryGateway.exporters` 中填写原生 Collector exporter 配置即可。模板会自动将所有额外 exporter 加入 traces pipeline；无需填写 receivers、processors 或 pipelines。多个 namespace 各自保留 Gateway 时，填写相同的采集端地址即可汇聚，跨 namespace 请使用 Service 完整 DNS，避免指回当前 Gateway 或形成转发环路。`otlp/tempo` 为内置 Tempo 保留名称。高级自定义仍放在 `overrides/*.yaml`，其配置优先于模板生成值。

切换已有环境时，对完整环境执行 `./deploy.sh diff <environment>` 确认变更，再执行 `./deploy.sh apply <environment>`；不要仅更新 monitoring release，否则服务采集配置不会同步更新。切换会触发相关业务服务的配置更新和滚动发布。关闭时可能删除自监控组件及其持久化资源，切换前确认数据保留策略并按需备份。

`tempo` 没有复制 `values-example.yaml` 中的 S3 示例；S3 是生产外部对象存储示例，不适合作为本地 minikube 默认值。

## 部署命令

本目录优先使用 `bin/` 下的本地工具，但二进制不提交到仓库。首次使用前先下载：

```bash
./bin/install-tools.sh
```

脚本会下载 Linux amd64 版本：

- `bin/helm`
- `bin/helmfile`
- `bin/helm-plugins/diff`

`deploy.sh` 会优先使用 `bin/helmfile` 和 `bin/helm`。如果 `bin/helm-plugins` 存在，脚本会通过 `HELM_PLUGINS` 使用本地 `helm diff` plugin；否则回退到用户环境中的 Helm plugin 配置。

进入目录：

```bash
cd install/helmfile/bk-nodemgr
```

渲染差异：

```bash
./deploy.sh diff example
```

部署：

```bash
./deploy.sh apply example
```

同步：

```bash
./deploy.sh sync example
```

只渲染最终 Helm values，不部署：

```bash
./deploy.sh render-values example
```

`render-values` 使用当前环境指定的 Chart（本地 Chart 或指定版本的远程 Chart），通过 Helm 原生渲染导出最终 `.Values`，包含 Chart 及启用的子 Chart 默认值、Helmfile 模板生成值和用户 override。覆盖优先级与部署时一致：Chart 默认值 < 模板生成值 < `overrides/<module>.yaml` < 命令行 `--values` / `--set`。

导出时仅对以下一级配置块进行精简：

- 当前[主 Chart 的外部依赖子 Chart](../../helm/bk-nodemgr/Chart.yaml)（如 Alloy、Redis 和 `opentelemetryGateway`）。
- 同步与初始化组件：`iamV3`、`iamV4`、`apigwSync`、`aidevSync`、`initPackages`。
- 可选集成：`kms`、`bkLogConfig`、`serviceMonitor`。
- 内部服务：`application`、`backend`、`file`、`backend_extra_worker`。

合并后的配置块若为 `enabled: false`（布尔值），则只导出该开关。没有 `enabled` 开关的依赖、启用的组件及白名单之外的配置块（包括探针、安全上下文和 `autoscaling`）保持完整，不递归精简嵌套配置。该精简不改变部署配置；如需查看禁用组件的完整配置，请查看原始输入。

默认追加 `--skip-deps`，需要 Chart 已包含所需依赖；使用远程 Chart 时需确保对应 Helm 仓库已配置且可访问。渲染仅使用临时 Chart 副本，不修改原始 Chart，也不部署到集群。输出到：

```text
rendered-values/<environment>/values/<namespace>.yaml
```

例如：

```text
rendered-values/example/values/bk-nodemgr-deps.yaml
rendered-values/example/values/blueking-nodemgr-backend.yaml
rendered-values/example/values/blueking-nodemgr-application.yaml
```

`rendered-values/<environment>/values/` 默认被 `.gitignore` 忽略，只作为本地检查和排查使用，不提交到仓库。最终 values 可能包含凭证等敏感配置，请勿直接分享。

导出使用 Helm 的 `toYaml` 序列化：各层 YAML mapping 的 key 按序输出，列表元素的顺序保持不变。排序沿用 Helm 的规则（例如 `key2` 排在 `key10` 前），不额外进行严格字典序排序，也不改变 values 的覆盖优先级。

`render-values` 要求选中的 release name 全部相同，文件名按 namespace 区分。当前 Helmfile 拓扑中各 module 的 release name 均为 `bk-nodemgr`，namespace 可不同。

销毁：

```bash
./deploy.sh destroy example
```

也可以直接按 module 渲染单个 release：

```bash
helmfile -f helmfile.yaml.gotmpl -e example -l module=backend template --skip-deps
```

可用 module：`deps`、`file`、`backend`、`application`、`monitoring`。

`deploy.sh` 会把 action 和 environment 之后的参数透传给 Helmfile。调试 dependency 或 diff 时可使用：

```bash
./deploy.sh diff example --skip-deps --debug
```

省略 environment 时默认使用 `example`：

```bash
./deploy.sh diff --skip-deps --debug
```

只运行指定 module：

```bash
./deploy.sh diff example --modules file,backend --skip-deps
./deploy.sh render-values example --modules file,backend
```

跳过指定 module：

```bash
./deploy.sh diff example --skip-module monitoring --skip-deps
./deploy.sh render-values example --skip-module monitoring
```

`--modules` 和 `--skip-module` 可以组合使用，最终执行顺序仍由脚本内置依赖顺序决定。`destroy` 始终使用反向顺序。非法 module 会直接报错并打印合法列表。

## 修改规则

新增或调整配置时按这个顺序判断：

1. 如果是 chart 已有默认值，不要复制到 `env.yaml`。
2. 如果是 environment 必填业务差异，放到 `env.yaml` 的对应服务分组。
3. 如果是 Helmfile topology 推导值，放到对应 `templates/*.yaml.gotmpl`。
4. 如果是临时覆盖 chart 原生 values，放到 `overrides/*.yaml`。
5. 如果会改变服务启动配置契约，同步检查 `install/helm/bk-nodemgr/values.yaml` 和相关 chart template。
