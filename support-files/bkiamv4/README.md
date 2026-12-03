# IAM V4 权限模型迁移文件

本目录存放 bk-nodemgr 的 IAM V4 权限模型模板、渲染工具和迁移工具。

使用流程：配置变量 → 渲染模板 → 预检查 → 执行迁移。支持 `upsert_system`、`upsert_resource_type`、`upsert_action` 和 `upsert_role`：不存在时注册，已存在时有限更新。另提供显式的 `replace_action`，用于经确认后删除并重建资源绑定发生变化的 Action；默认模板不包含此操作。不自动展开操作依赖，不分配用户组授权或资源范围，不处理审批。

## 文件说明

| 文件                | 说明                                                              |
| ------------------- | ----------------------------------------------------------------- |
| `templates/`        | V4 System、五类本地 ResourceType、29 个 Action 与十五个 Role 模板 |
| `vars.yaml.example` | 变量配置示例                                                      |
| `render/`           | 渲染工具源码，构建后生成 `render/iam-render`                      |
| `migrate/`          | 迁移工具源码，构建后生成 `migrate/iam-migrate`                    |

V4 工具独立维护，不修改 V3 工具。运行时不依赖 `bk-cli`。

## 使用方法

### 1. 构建工具并准备变量

以下步骤在 `support-files/bkiamv4` 目录执行，构建需要项目要求的 Go 环境。

```bash
cd support-files/bkiamv4
make -C render build
make -C migrate build
cp vars.yaml.example vars.yaml
```

按下方「变量配置」填写 `vars.yaml`。示例中的回调地址需替换为实际部署地址，不要将应用密钥写入变量文件或模板。

### 2. 渲染模板

```bash
./render/iam-render -t templates -v vars.yaml -o output
```

渲染 `templates/` 目录下所有 `.tpl` 文件，输出到 `output/`，文件名去掉 `.tpl` 后缀。当前生成 `0001_bk_nodemgr_system.json`、`0002_bk_nodemgr_resource_type.json`、`0003_bk_nodemgr_actions.json` 和 `0004_bk_nodemgr_roles.json`，执行迁移前检查四个文件。

### 3. 预检查

通过本地环境或部署平台注入 `BK_APP_SECRET`，再执行：

```bash
./migrate/iam-migrate \
  --gateway-url "https://bkapi.example.com/api/bkiam/prod/" \
  --app-code "bk-nodemgr" \
  --tenant-id "example-tenant" \
  --dir output \
  --dry-run
```

将网关地址、应用编码和租户 ID 替换为实际值。`--dry-run` 会校验文件并查询远端模型，输出创建、更新或跳过计划，**不会写入远端**。因此预检查也需要网络和有效的应用认证。

### 4. 执行迁移

确认目标环境、租户和预检查结果后，去掉 `--dry-run`：

```bash
./migrate/iam-migrate \
  --gateway-url "https://bkapi.example.com/api/bkiam/prod/" \
  --app-code "bk-nodemgr" \
  --tenant-id "example-tenant" \
  --dir output
```

该命令直接执行，不会再次询问确认。如只执行一个文件，将 `--dir output` 替换为 `--file output/0001_bk_nodemgr_system.json`，两者不能同时使用。

## Helm 初始化

Chart 的 `iamV4.enabled` 默认关闭，与运行时鉴权开关独立。启用前使用包含两个 V4 工具的新 Backend 镜像，并配置以下 values：

```yaml
backend:
  config:
    iamV4:
      enable: false
      endpoints:
        - "https://bkapi.example.com/api/bkiam/prod/"
      appCode: "bk-nodemgr"
      # Supply appSecret through deployment values; do not commit real credentials.
      appSecret: ""
iamV4:
  enabled: true
  system:
    id: "bk_nodemgr"
    name: "BlueKing Node Manager"
    description: "BlueKing Node Manager"
    clients:
      - "bk-nodemgr"
  provider:
    host: "https://bk-nodemgr.example.com"
    path: "/api/v3/iam/v4/resource"
```

沿用 V3 Job 的取值方式，但使用独立的 `backend.config.iamV4`：网关取 `endpoints` 第一项，应用凭据取 `appCode` 和 `appSecret`，不引用 V3 配置，也不在顶层 `iamV4` 下重复配置。`system.clients` 必须包含该 appCode。V4 网关为 `bkiam`，与 V3 的 `bk-iam` 不同。Backend ConfigMap 同步输出该配置；`backend.config.iamV4.enable` 控制运行时鉴权，默认关闭，不随初始化 Job 开启，且不能与 V3 运行时鉴权同时开启。

ConfigMap 将 `provider.host` 和 `provider.path` 拼为 `system.callback_url`，连接处保留一个 `/`；host 为空则输出空字符串，不做 Helm 必填校验。空值仍可能被 CLI 或 IAM 拒绝。复用的 `appSecret` 仅通过 V4 Job 的 `BK_APP_SECRET` 环境变量传给工具，不进入变量文件或 shell 参数，但仍存在于 Helm release 和 Job 配置中，应限制读取权限。

Job 在 `post-install,post-upgrade` 执行，weight 为 `10`，先渲染再按 System → ResourceType → Action → Role 迁移。调用租户遵循 V3 Job：`backend.config.tenantMode=single` 使用 `default`，其他模式使用 `system`，不遍历租户。ConfigMap 同时按该模式分别生成 `resource_type.platform_resource.tenant_id`、`action.platform_manage.tenant_id` 和 `role.platform_manager.tenant_id`，使这三个平台模型在单租户模式归属 `default`，多租户模式仅归属 `system`；其他模型不设置归属租户。Helmfile 沿用 `global.tenantMode` 到 `backend.config.tenantMode` 的映射，无需额外配置。

`iamV4.option.allowActionReplace` 默认 `false`；确认允许绑定冲突的 Action 自动删除重建时设为 `true`，Job 会传入 `--allow-action-replace`。自动替换以 `cascade: ["role"]` 清理角色中的旧 Action 成员，后续角色同步恢复模板中声明的成员；不级联清理 RBAC/ABAC 授权，旧授权不会自动迁移。显式 `replace_action` 未提供 `cascade` 时仍不级联。启用需要同时使用包含角色级联清理逻辑的工具镜像。

`iamV4.syncJob` 默认 `backoffLimit=3`、`parallelism=1`、`ttlSecondsAfterFinished=600`。成功后删除 Job；下次 hook 执行前清理旧 Job。失败会阻塞 Helm 发布，但不会回滚已经写入 IAM 的模型；Job 重试会重新执行整个迁移流程，排障后重跑仍需检查远端状态。TTL 是完成后的清理时间，不是执行超时。

根目录 `make support-files` 编译 `render/iam-render` 和 `migrate/iam-migrate`，随 Backend 镜像安装到 `/bk-nodemgr/support-files/bkiamv4/`。V4 打包仅包含模板和新编译的工具，不包含本地变量、渲染产物或旧二进制。模型初始化不代表 Provider、运行时鉴权和用户授权已就绪。

## 变量配置

变量由 `vars.yaml` 提供，示例值不是工具自动补充的默认值。模型补充配置按类型（`resource_type`、`action`、`role`）和具体 ID 分组，每个模型的归属独立配置，不互相继承。标准部署中三项归属均设为单租户 `default`、多租户 `system`；Helm 会按租户模式自动填入，独立工具则按变量原值渲染，不推导其他模型的归属。已有变量文件需按 `vars.yaml.example` 迁移到分组结构；旧的顶层 `platform_resource` 不再被模板读取。

| 变量路径                                    | 说明                                                        | 示例值                                                  |
| ------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------- |
| `system.id`                                 | IAM 系统标识，不是应用编码                                  | `bk_nodemgr`                                            |
| `system.name`                               | 系统显示名称                                                | `BlueKing Node Manager`                                 |
| `system.description`                        | 系统说明                                                    | 节点管理系统的功能说明                                  |
| `system.clients`                            | 可调用该系统的应用编码数组，必须包含本次调用的 `--app-code` | `["bk-nodemgr"]`                                        |
| `system.callback_url`                       | IAM 可访问的 V4 资源回调完整地址                            | `https://bk-nodemgr.example.com/api/v3/iam/v4/resource` |
| `resource_type.platform_resource.tenant_id` | ResourceType `platform_resource` 的归属租户                 | `default`                                               |
| `action.platform_manage.tenant_id`          | Action `platform_manage` 的归属租户                         | `default`                                               |
| `role.platform_manager.tenant_id`           | Role `platform_manager` 的归属租户                          | `default`                                               |

注意区分 `bk_nodemgr`（system ID）和 `bk-nodemgr`（app code）。默认模板不包含可选字段 `managers`；如需设置，应在模板的 `data` 中显式添加字符串数组。

## 迁移参数

| 参数                     | 说明                                                                                         |
| ------------------------ | -------------------------------------------------------------------------------------------- |
| `--gateway-url`          | 完整网关入口，包含网关名 `bkiam` 和 stage，如 `/api/bkiam/prod/`                             |
| `--app-code`             | 调用应用编码，必填                                                                           |
| `--app-secret`           | 调用应用密钥；未传时读取 `BK_APP_SECRET`，两者不能都为空                                     |
| `--tenant-id`            | 目标租户 ID，必填；不是环境名称，单次只处理一个租户                                          |
| `--file`                 | 单个已渲染 JSON 文件，与 `--dir` 二选一                                                      |
| `--dir`                  | 已渲染 JSON 文件目录，与 `--file` 二选一                                                     |
| `--dry-run`              | 只查询和输出计划，不写入                                                                     |
| `--allow-action-replace` | 默认关闭；允许绑定冲突的 `upsert_action` 删除重建，并以 `cascade: ["role"]` 清理角色成员引用 |

建议通过 `BK_APP_SECRET` 提供密钥，避免在命令历史和进程参数中留下明文。显式传入的 `--app-secret` 优先，即使传入空字符串也不会回退到环境变量。

## 模板与更新规则

模板使用 Go template 语法，通过 `toJson` 输出 JSON 字符串或数组，避免引号和换行破坏 JSON：

```gotemplate
"name": {{ .system.name | toJson }},
"clients": {{ .system.clients | toJson }}
```

迁移文件通过 `system_id` 指定系统，`operations` 中每项包含 `operation` 和 `data`。`upsert_system` 的 `data.id` 必须与 `system_id` 一致；`upsert_resource_type`、`upsert_action` 的 `data.id` 分别是该系统内的资源类型 ID、操作 ID，每项只处理一个对象。

| 场景                                         | 处理方式                                        |
| -------------------------------------------- | ----------------------------------------------- |
| 查询明确返回 HTTP 404 且错误码为 `NOT_FOUND` | 创建 system，要求提供 `id`、`name` 和 `clients` |
| system 已存在                                | 更新显式提供的可变字段，不发送不可变的 `id`     |
| 更新时未提供某字段                           | 保留远端值，不自动清空                          |
| 显式提供数组                                 | 整体替换，不与远端数组合并                      |
| 显式提供空字符串或空数组                     | 按原值提交，但仍须满足本地校验和 IAM 接口约束   |
| 提供 `clients` 但不包含调用应用              | 本地报错，防止更新后失去管理权限；不会自动追加  |

目录模式仅选择 `<数字>_*.json`，按数字序号排序；序号相同则按文件名排序。每个文件内按 `operations` 顺序执行。dry-run 会将同一 system 前面计划的创建纳入后续判断，不重复计划创建。

### ResourceType 更新规则

`0002` 模板按父资源在先的顺序注册 `biz`、`networkarea`、`networkunit`、`package_type`、`package`，保留 `networkarea → networkunit` 和 `package_type → package` 两条关系。`biz` 是本系统提供的顶层资源，`ancestors` 为 `[]`；业务 ID、含义和使用方式沿用原有约定，IAM 资源提供方由 `bk_cmdb` 改为 `bk_nodemgr`。

`data` 仅接受 `id`、`name`、`ancestors`、`tenant_id`。ID 最长 32 字符，以小写字母开头，只含小写字母、数字、`_`、`-`；`ancestors` 为从根到直接父级的 ID 数组，不得重复或包含自身。

`tenant_id` 是创建资源类型时可选的归属租户配置，显式提供时必须为非空、非纯空白字符串，不能为 `null`；省略时请求体不发送该字段，保留 IAM 默认语义。它与 CLI 的 `--tenant-id` 不同：后者设置调用的租户请求头，不会自动填入资源类型的 `tenant_id`。全租户系统中，运营租户省略该字段时创建全租户有效的资源类型，也可指定普通租户；普通租户省略时创建当前租户有效的资源类型，不可指定其他租户。默认模板分别从 `resource_type.platform_resource.tenant_id`、`action.platform_manage.tenant_id`、`role.platform_manager.tenant_id` 读取对应模型的归属；其他资源类型、Action 和 Role 仍省略该字段。手动渲染时须在变量文件中分别补齐这三项，不能只修改 CLI 的 `--tenant-id`。

**能力边界：迁移工具仅在创建 ResourceType 时设置归属租户，不负责变更存量 ResourceType 的归属。** IAM 创建接口支持 `tenant_id`，更新接口仅支持 `name`、`ancestors`，不支持修改归属。显式提供的 `tenant_id` 与远端值不一致（包括查询未返回该字段）时，工具报错停止，不发送归属更新请求，也不删除重建 ResourceType 或处理其依赖。`--allow-action-replace`（Helm 对应 `iamV4.option.allowActionReplace=true`）只控制 Action 绑定替换，不会放行 ResourceType 归属冲突；省略 `tenant_id` 时保留远端归属，并不代表归属已调整。

升级已有模型前，应由运维确认远端 `platform_resource` 的归属与目标配置一致；不一致可能阻塞 Helm 发布。确需调整归属时，由运维评估并处理依赖、删除重建和授权恢复：ResourceType 的子资源类型、绑定 Action、角色授权维度和实例视图属于不可级联的结构依赖；删除 Action 或角色条目又可能涉及 RBAC/ABAC 授权，不能仅凭 `cascade=role` 保证完成。授权清理可能导致权限立即失效，后台清理期间恢复角色条目还可能返回 `ORPHAN_CLEANUP_PENDING`。操作前应备份模型及授权，完成后确认目标归属、恢复模型关系并验证实际权限，再重新运行同步；迁移工具不提供这些运维操作的自动化或回滚。

例如，在自定义迁移文件的 `operations` 中声明：

```json
{
  "operation": "upsert_resource_type",
  "data": {
    "id": "resource_type1",
    "name": "Resource type 1",
    "ancestors": [],
    "tenant_id": "example-tenant"
  }
}
```

| 场景                                     | 处理方式                                                                   |
| ---------------------------------------- | -------------------------------------------------------------------------- |
| 资源类型不存在                           | 要求 `name`，通过批量创建接口提交单元素数组；省略 `ancestors` 表示顶层资源 |
| 资源类型已存在，未提供 `ancestors`       | 保留远端祖先链                                                             |
| 资源类型不存在，提供 `tenant_id`         | 创建请求按原值发送归属租户，不改写调用的租户请求头                         |
| 资源类型已存在，未提供 `tenant_id`       | 保留远端归属租户，不在更新请求中发送该字段                                 |
| 显式 `tenant_id` 与远端不一致            | 报错停止，不自动修改归属租户或删除重建；远端未返回该值时也无法确认一致性   |
| 显式祖先链与远端不一致，包括用 `[]` 清空 | 报错停止，不自动改拓扑或删除重建                                           |
| 名称改变                                 | 只更新 `name`，不发送 `id` 或 `ancestors`                                  |
| 名称未提供或相同，拓扑和租户配置无冲突   | 跳过写入                                                                   |
| 祖先尚未存在、祖先链不一致或名称冲突     | 报错停止；先创建祖先，再创建子资源                                         |

IAM API 允许受限修改祖先链，但会受后代资源类型、角色和已有授权约束；本工具有意不自动执行这类变更。

```mermaid
flowchart TD
    A[读取全部分页资源类型] --> B{资源类型存在?}
    B -- 否 --> C[校验名称和祖先链后计划创建]
    B -- 是 --> D{显式祖先链是否冲突?}
    D -- 是 --> E[报错停止]
    D -- 否 --> F{名称是否变化?}
    F -- 否 --> G[跳过]
    F -- 是 --> H[计划仅更新名称]
    C --> I{dry-run?}
    H --> I
    I -- 是 --> J[只输出计划]
    I -- 否 --> K[执行写入]
```

每个系统的资源类型列表按 `page_size=100` 读取全部分页；失败或不完整响应不会被当作空列表。dry-run 中，前面计划新建的 System 使用虚拟空列表，计划新建的 ResourceType 对后续子资源可见，不请求尚不存在的系统。单独执行 `0002` 时，System 必须已存在。dry-run 不验证服务端全部约束，也不保证后续执行期间远端状态不变。

### Action 更新规则

`0003` 模板包含 30 个操作：保留 V3 中除 `deploy_policy_*` 外的 29 个操作 ID 和名称，并增加系统访问操作 `system_access`。13 个业务操作绑定本系统的 `biz`，15 个操作保持其他本地资源绑定，`system_access` 和 `networkarea_create` 的 `resource_type_id` 为 `""`，表示无资源绑定。`networkunit_create` 仍绑定父资源 `networkarea`，`package_type_upload` 仍绑定 `package_type`。移除模板中的 Action 不会自动删除 IAM 中已注册的 Action。

`data` 仅接受 `id`、`name`、`resource_type_id`、`tenant_id`；ID 格式与 ResourceType 一致，显式提供的 `name` 和 `tenant_id` 不得为空或仅含空白，所有字段都不接受 `null`。

`tenant_id` 仅用于创建时指定归属，省略时沿用 IAM 创建默认值；更新存量 Action 时省略则保留远端归属，显式值不一致则报错停止。该检查先于绑定替换，即使开启 `--allow-action-replace` 或使用显式 `replace_action`，也不会自动变更归属。模板中的 `platform_manage` 独立读取 `action.platform_manage.tenant_id`；存量冲突由运维处理依赖、重建与授权恢复。

| 场景                                 | 处理方式                                                                      |
| ------------------------------------ | ----------------------------------------------------------------------------- |
| 操作不存在                           | 要求 `name`，通过批量创建接口提交单元素数组；省略绑定或提供 `""` 均表示无资源 |
| 新操作绑定非空资源类型               | 资源类型必须在远端或前序计划中存在，不自动创建                                |
| 操作已存在，未提供名称或绑定         | 保留对应远端值                                                                |
| 显式绑定与远端不同，包括用 `""` 清空 | 默认报错停止；开启 `--allow-action-replace` 后以 `cascade: ["role"]` 删除重建 |
| 名称改变                             | 只提交 `name`，不发送 `id` 或 `resource_type_id`                              |
| 名称相同且绑定无冲突                 | 跳过写入                                                                      |
| 名称被其他操作占用                   | 报错停止                                                                      |

每个系统的 Action 按 `page_size=100` 读取全部分页，完整性检查通过后再决定写入。创建响应必须是 HTTP 201 且只返回对应 ID，更新必须是 HTTP 204。dry-run 复用前序 System、ResourceType 和 Action 的虚拟状态；实际成功写入也对后续操作可见。单独执行 `0003` 时，System 和所需 ResourceType 必须已存在。

绑定本系统 `biz` 的 13 个操作为：`biz_access`、`agent_view`、`agent_operate`、`agent_history_view`、`proxy_view`、`proxy_operate`、`proxy_history_view`、`plugin_view`、`plugin_operate`、`plugin_history_view`、`config_policy_view`、`config_policy_manage`、`config_policy_history_view`。先执行 `0002` 注册 `biz`，再执行 `0003`；已有 Action 的绑定冲突默认仍按上表报错，只有显式开启 `--allow-action-replace` 才自动删除重建。

本工具仅补齐模型初始化，Provider、资源查询与运行时鉴权链路需另行建设和验证。**模型注册成功不代表业务权限链路已就绪。** V3 模型及已有授权数据不变，不自动迁移 V3 的操作依赖、分组和创建者授权配置。

### 显式替换 Action 绑定

普通 `upsert_action` 默认拒绝绑定变化。确认允许自动替换时，在预检查和执行命令中都加上 `--allow-action-replace`；工具使用本次读取的旧绑定作为预期值，以 `cascade: ["role"]` 复用 `replace_action` 的删除重建流程，未提供名称时保留当前名称。角色中的旧 Action 成员自动清理，后续 `upsert_role` 恢复模板中声明的成员；自定义角色中未在模板声明的成员不会自动恢复。计划及警告日志包含系统、Action、旧/新绑定、级联范围和 dry-run 状态。若有未覆盖的依赖导致 IAM 拒绝删除，工具仍停止，不自动扩大级联范围。

需要固定预期旧绑定或显式声明级联范围时，单独准备迁移文件，使用 `replace_action` 声明预期旧绑定和目标绑定；显式操作不受上述开关限制。该操作可能清除已有权限，执行前确认目标系统、租户、受影响角色和授权范围；旧授权不会自动转换到新维度。

`data` 必须提供 `id`、`name`、`resource_type_id`（目标绑定）和 `expected_resource_type_id`（预期旧绑定）；无资源绑定用 `""` 表示，旧绑定与目标绑定必须不同。可选 `tenant_id` 在 Action 已存在时必须与远端一致，省略时保留原归属并用于重建请求；Action 不存在时用于创建。它不能用于修改已有 Action 的归属。可选 `cascade` 是去重的字符串数组，默认不级联，只允许下列值，不支持 `all`：

| cascade 值           | 删除影响                                                                                                             |
| -------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `role`               | 从引用该 Action 的角色中移除该成员，保留角色本身；不会自动恢复成员                                                   |
| `rbac_authorization` | 清理以该 Action 为末级维度的 RBAC 授权，权限立即失效；后台清理完成前可能无法重建或重新加入同名 Action                |
| `abac_authorization` | 从显式引用该 Action 的 ABAC 策略范围移除该成员并更新版本；范围为空时删除策略并使其绑定失效，通配范围不在此清理范围内 |

未声明的依赖或不可级联依赖会使 IAM 返回 HTTP 409，工具立即停止，不自动扩大 `cascade`、重试删除或回滚。dry-run 只检查本地规则和当前模型，输出旧绑定、目标绑定与级联范围，不调用删除接口，不能证明服务端不存在依赖。

| 远端状态                           | 行为                                                    |
| ---------------------------------- | ------------------------------------------------------- |
| 绑定等于预期旧绑定                 | 先验证目标资源和名称，再删除旧 Action 并创建目标 Action |
| 绑定已等于目标绑定                 | 按普通 upsert 更新名称或跳过，不再次删除                |
| Action 不存在                      | 创建目标 Action，也可用于删除成功后创建失败的恢复       |
| 绑定既不是预期旧绑定也不是目标绑定 | 拒绝执行，不删除                                        |

以下命令在 `support-files/bkiamv4` 目录执行，以 `package_history_view` 从 `package` 改为 `package_type` 为例。替换网关、应用和租户参数，并通过环境注入 `BK_APP_SECRET`。示例不授权清理已有 RBAC/ABAC 授权，仅声明角色成员清理；如 IAM 返回依赖冲突，应先评估具体依赖，不要直接添加全部级联项。

```bash
make -C migrate build
cat > replace-package-history.json <<'JSON'
{
  "system_id": "bk_nodemgr",
  "operations": [
    {
      "operation": "replace_action",
      "data": {
        "id": "package_history_view",
        "name": "查看资源包历史",
        "expected_resource_type_id": "package",
        "resource_type_id": "package_type",
        "cascade": ["role"]
      }
    }
  ]
}
JSON

./migrate/iam-migrate \
  --gateway-url "https://bkapi.example.com/api/bkiam/prod/" \
  --app-code "bk-nodemgr" \
  --tenant-id "example-tenant" \
  --file replace-package-history.json \
  --dry-run

# Execute only after reviewing the target, plan, and cascade effects.
./migrate/iam-migrate \
  --gateway-url "https://bkapi.example.com/api/bkiam/prod/" \
  --app-code "bk-nodemgr" \
  --tenant-id "example-tenant" \
  --file replace-package-history.json
```

删除成功但创建失败时，错误会明确提示部分完成，不自动回滚。先查询 IAM 当前模型和后台清理状态，再按上表恢复；不要在结果未知时盲目重试。重建成功后，重新渲染并检查普通模板，先以 `--dir output --dry-run` 预检查，再按「执行迁移」同步，恢复模板中声明的角色成员与新维度；不在模板中的角色成员需单独处理。重新加入角色成员不等于完成旧授权迁移，仍需核验新维度的实际授权。

### Role 更新规则

`0004` 在 Action 之后注册以下十五个角色。所有角色均显式包含无资源绑定的 `system_access`，仅授予系统准入，不替代各功能的 Action 和资源范围校验。Agent 和 Proxy 管理人员各自管理对应节点，包含 NetworkArea/NetworkUnit 查看及对应的 NetworkUnit 使用权限，不再包含 Plugin 权限；插件权限由独立的插件管理员和插件只读人员提供。管控区域创建权限由独立角色提供，管控区域和管控单元各有管理角色；配置策略管理人员和只读人员分别包含 Config Policy 的管理或只读权限。不自动展开 `related_actions`。

| Role ID                 | 名称             | Action 数 |
| ----------------------- | ---------------- | --------- |
| `platform_manager`      | 平台管理员       | 2         |
| `plugin_manager`        | 插件管理员       | 5         |
| `plugin_viewer`         | 插件只读人员     | 4         |
| `config_policy_viewer`  | 配置策略只读人员 | 4         |
| `agent_manager`         | Agent 管理人员   | 8         |
| `proxy_manager`         | Proxy 管理人员   | 8         |
| `networkarea_creator`   | 管控区域创建者   | 2         |
| `networkarea_manager`   | 管控区域管理人员 | 6         |
| `networkunit_manager`   | 管控单元管理人员 | 7         |
| `config_policy_manager` | 配置策略管理人员 | 5         |
| `package_manager`       | 资源包管理人员   | 5         |
| `agent_viewer`          | Agent 只读人员   | 4         |
| `proxy_viewer`          | Proxy 只读人员   | 4         |
| `topo_viewer`           | 网络拓扑只读人员 | 5         |
| `package_viewer`        | 资源包只读人员   | 3         |

**平台管理员：** `platform_manager` 包含无资源绑定的 `system_access` 和绑定 `platform_resource` 的 `platform_manage`。平台资源范围以授权为准，不自动授予全部平台资源，也不包含 Agent、Proxy、插件等其他管理权限。

**只读角色：** 除共同的 `system_access` 外，Agent 和 Proxy 只读人员各自仅包含对应节点的查看、历史查看及业务访问权限。`plugin_viewer` 包含插件查看、历史查看及业务访问权限；`config_policy_viewer` 包含配置策略的查看、历史查看及业务访问权限。网络拓扑只读人员包含管控区域和管控单元的查看及历史查看权限；资源包只读人员仅包含资源包查看及历史查看权限。只读角色不包含创建、编辑、删除、操作、管理、上传或使用管控单元部署的权限；Action 资源绑定保持不变，资源范围以授权为准。

**插件与策略角色拆分：** 模板先注册 `plugin_manager`、`plugin_viewer` 和 `config_policy_viewer`，再从 Agent/Proxy 管理角色移除插件权限，从 Agent/Proxy 只读角色移除插件、配置策略和部署策略权限。已有授权不会自动迁移到新角色；仍需这些权限的用户需要另行获得新角色及对应资源范围的授权。成员移除失败时迁移立即停止，已创建的新角色不会回滚。

`data` 仅接受 `id`、`name`、`description`、`actions`、`tenant_id`。每次 upsert 都必须提供完整、非空的 `actions` 数组；每个成员必须显式提供 `id` 和 `resource_type_id`，不允许重复 Action ID、未知字段或 `null`。名称非空，描述允许空字符串；显式 `tenant_id` 必须为非空、非纯空白字符串。

`tenant_id` 仅用于创建时指定归属，省略时沿用 IAM 创建默认值；存量 Role 省略时保留远端归属，显式值不一致则在修改成员或元数据前报错停止，不自动更新归属或删除重建。模板中的 `platform_manager` 独立读取 `role.platform_manager.tenant_id`；存量冲突由运维处理，不能通过重新同步角色成员完成归属变更。

模板成员保持 Action 当前直接资源绑定，包括 `networkunit_create → networkarea` 和无资源的 `networkarea_create → ""`。工具也支持 IAM 允许的祖先维度；非空维度必须是 Action 绑定或其祖先，所引用的 Action 和 ResourceType 必须在远端或前序计划中存在。

| 场景                                  | 处理方式                                                                               |
| ------------------------------------- | -------------------------------------------------------------------------------------- |
| Role 不存在                           | 要求名称，提交包含成员的单元素数组创建                                                 |
| Role 已存在                           | 按 `(Action ID, resource_type_id)` 集合比较，忽略成员顺序                              |
| 保留全部已有成员及其维度，新增 Action | 仅通过追加接口提交缺少的成员，不重复提交已有成员                                       |
| 删除已有成员或改变其维度              | 保留 Role，按 Action ID 删除旧成员；维度变化时先删除旧绑定，再追加新绑定；失败立即停止 |
| 显式名称或描述改变                    | 仅发送发生变化的元数据字段；空描述用于清除描述。若同时新增成员，先追加，再更新元数据   |
| 名称或描述省略                        | 保留远端对应值                                                                         |
| 成员一致且元数据无变化                | 跳过写入                                                                               |
| 名称冲突、Action 缺失或维度不合法     | 报错停止                                                                               |

Role 列表读取全部分页后再决策，异常或不完整响应不会被当作空列表。dry-run 复用前序 System、ResourceType、Action 和 Role 的虚拟状态，不写入远端；成功写入也对后续操作可见。单独执行 `0004` 时，其前置模型必须已存在。Role 注册不包含用户组授权或资源范围分配。

**已有角色调整：** `agent_manager` 保留 ID，更新名称并增加 `networkunit_view`；新增 `proxy_manager` 和 `networkunit_manager`。`networkarea_create` 单独归入 `networkarea_creator`；`networkarea_manager` 保留 Role 本身及区域查看、编辑、删除、历史查看和 `networkunit_create`，不再包含创建管控区域的权限。`config_policy_manager` 使用新 ID 注册，工具不会自动删除模板中已移除的 `policy_manager`，也不会迁移其已有授权。新模型一致后重跑会跳过；成员调整不等于将已有授权迁移至新 Role。

**创建与管理分离：** `networkarea_creator` 仅包含无资源绑定的系统访问和创建管控区域操作。创建管控区域后，运行时创建者授权机制自动授予创建者针对新建资源的 `networkarea_manager` 权限，不授予其他管控区域的管理权限；此授权不由模型迁移工具执行。模板先注册创建角色，再从原管理角色移除创建操作；原角色上的创建权限不会自动转移到新角色，需要另行授权。若成员移除被 IAM 拒绝，迁移立即停止，已注册的新角色不会回滚。

更新前会检查名称冲突、Action 和资源维度；省略的名称、描述沿用远端值。dry-run 按执行顺序输出 `delete_role_actions`、`add_role_actions`、`update_role` 的组合并更新虚拟状态，不写入远端，也不保证 IAM 会允许删除。**删除某个授权维度下的全部操作时，该维度下不应存在授权**；工具不会自动撤销或迁移授权，也不会回退到删除整个 Role。IAM 拒绝时立即停止。

新增 Action 关联的资源类型已在 Role 中时，IAM 会使已有用户在原授权资源范围内获得该 Action 权限；关联新资源类型时，同样追加模型成员，但用户需要另行申请该资源类型的权限。工具不替用户授权或扩大资源范围。

`system_access` 在 Role 中使用无资源维度 `""`。将其加入角色模型不等于对所有已有用户执行补授权；接入系统访问中间件前，应验证既有授权是否覆盖该无资源操作，必要时另行补授权。本次模型变更不启用中间件，也不改变原有业务 Action 的资源范围。

删除成员、追加成员、更新元数据依次执行，均为独立请求。如果删除成功、追加失败，Role 仍存在，但已删除的成员不会回滚；后续元数据更新不会执行。检查远端后重跑，工具重新计算差异，只提交剩余变化。后续操作可见成功写入或 dry-run 计划中的成员。

## 失败处理

- 所有选中文件先完成本地校验，再访问远端。未知字段、未知 operation、`null` 字段值或不一致的 system ID 都会报错。
- 认证失败、超时、异常响应等错误不会被当成「系统不存在」，也不会触发创建。
- 单次 HTTP 请求超时为 30 秒，不跟随重定向，不自动重试写入。
- 任一步骤失败即停止，已成功的操作不会回滚。写入中断或失败后，先检查远端状态，再决定是否重跑。
- 执行计划输出到 stdout，诊断信息输出到 stderr；失败时返回非零退出码。
