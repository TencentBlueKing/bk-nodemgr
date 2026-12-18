# Demo 与镜像工作机制

AIDEV 上游的 `src/bkai-init/demo` 用于展示模块如何打包并同步 Agent Package。它帮助 Node Manager 开发者理解后续同步镜像的工作机制，**不要求开发者先自行运行一次 Demo**，其中的资源编码、本地镜像名和 Make 参数也不是本项目的部署入口。

## 从文件到平台资源

Demo 的组织方式体现三个边界：

```text
平台基础镜像：内置 bkai-init
        +
模块资源 package/：bkai.yaml、Agent 配置及依赖文件
        ↓ 构建
模块派生镜像：工具 + 本模块资源，不含真实凭据
        ↓ 部署时注入地址、应用凭据、租户、空间与执行参数
初始化任务：校验/预览后，按确认的范围同步并按需提交发布
        ↓
AIDEV 平台：配置、资源关联、后台发布与知识处理
```

Node Manager 采用同一分工：平台负责工具，项目负责 Package，部署任务负责目标环境。与 APIGW 镜像的具体对应见[集成方案](integration.md#镜像与资源交付)。

## 构建期与运行期

| Demo 中的内容                  | 所解释的机制                                       | Node Manager 接入时的对应                                  |
| ------------------------------ | -------------------------------------------------- | ---------------------------------------------------------- |
| `package/bkai.yaml` 及引用文件 | 清单决定同步资源，路径相对清单解析；工具按依赖处理 | 项目维护完整的资源定义与关联，不照搬 Demo 的资源组合       |
| 模块 Dockerfile                | 继承工具镜像，将 Package 放入镜像                  | 使用平台配套基础镜像并固定工具版本，不自行发布工具包       |
| `.env` / Make 运行参数         | 运行时决定地址、身份、空间、变量及同步范围         | 由项目部署配置与现有凭据机制注入，不将真实 `.env` 打入镜像 |
| `validate` / `plan`            | 校验本地输入、预览同步动作；不写入平台             | 集成调试和升级前核对，不代表后续写入或发布必然成功         |
| `sync --confirm` 与发布参数    | 将资源写入目标平台，发布是独立选择                 | 由部署任务明确传参；不继承 Demo Make 的隐式默认值          |

下面展示上游 Demo 的派生镜像结构，`BKAI_INIT_IMAGE` 为平台提供的 `bkai-init 0.1.7` 基础镜像地址。项目 [Dockerfile](../../../../install/images/bk-nodemgr-aidev-sync/Dockerfile) 还包含解析应用凭据的 `adminclient`，由 Helm Job 显式调用[同步脚本](../../../../install/images/bk-nodemgr-aidev-sync/support-files/bin/sync-aidev.sh)，不把写入操作作为镜像默认命令。

```dockerfile
ARG BKAI_INIT_IMAGE
FROM ${BKAI_INIT_IMAGE}

WORKDIR /app
COPY --chown=10001:10001 package /app/package

CMD ["sync", "--confirm", "-f", "/app/package/bkai.yaml"]
```

此示例继承基础镜像的 `bkai-init` 入口。Job 若覆盖容器 command，需显式调用工具或项目启动适配，不应将 `sync` 当作独立可执行文件。它不包含空间或凭据，也不隐式发布 Agent；完整运行参数由任务提供。

## 哪些变化需要重新构建

- Package 中的 Agent YAML、Prompt、Skill 文件或知识库文档发生变化，需要重新打包资源镜像。
- 切换初始化工具版本或基础镜像，需要重新构建模块镜像；它与 Skill 运行镜像版本独立。
- 仅修改目标地址、租户、空间、执行身份、排除列表或发布参数，不要求重建资源镜像，后续运行读取新配置。
- 部署变量通过 `--var` 显式传递，工具不自动读取同名环境变量；其替换范围见[变量替换](execution.md#变量替换)。

## Demo 不能替代的验收

Demo 包含 Skill、知识库、主子 Agent，是为了说明依赖处理；不意味着 Node Manager 首次接入必须包含全部类型。提交发布和知识库导入后，工具不等待后台处理完成。即使初始化任务正常退出，仍需确认平台后台结果及 Node Manager 的实际 MCP 调用，不能用“Demo 跑通”代替项目运行验收。
