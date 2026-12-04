# NodeMan 拓扑数据迁移接入指南

本文面向从蓝鲸 7.2 升级到 7.3、需要把 NodeMan 的拓扑数据接入 NodeMgr 的运维或平台开发者。

迁移结果：NodeMgr 中出现与 NodeMan Cloud 一一对应的非直连 NetworkUnit，其访问入口指向 NodeMgr 的 AccessPoint；原 Cloud 下的 Proxy 与 Agent 主机被 assign 到对应 NetworkUnit，Cloud-0 的 Agent 被 assign 到默认直连管控单元。

整个迁移由两个脚本完成，不需要手写接口调用：先用 `export_nodeman_topo.py` 从 NodeMan 导出，再用 `import_nodeman_topo.py` 经蓝鲸 API 网关写入 NodeMgr。分组规则、概念映射和逐条数据判定依据见 [NodeMan 拓扑数据迁移手册](./operation_manual.md) 与 [design.md](./design.md)。

## 快速开始

先准备 5 个环境变量，后续命令直接复用：

```bash
export BK_APIGW_BASE="https://<bkapi-host>/api/nodemgr/prod"   # 网关地址 + 环境名
export BK_APP_CODE="<app_code>"                                 # 有 nodemgr 网关资源权限的应用
export BK_APP_SECRET="<app_secret>"
export BK_USERNAME="<username>"                                 # 写入请求上下文的 bk_username
export BK_TENANT_ID="<tenant_id>"
```

然后三条命令：导出、预检、执行。

```bash
# 1. 从 NodeMan 导出（细节见「第 1 步」）
python3 export_nodeman_topo.py \
  --mysql-host <mysql_host> --mysql-user <只读账号> --mysql-password '<password>' \
  --mysql-db bk_nodeman \
  --output /tmp/nodeman_topo_export.json

# 2. 预检：只读查询，不写任何数据（细节见「第 2 步」）
python3 import_nodeman_topo.py \
  --input /tmp/nodeman_topo_export.json \
  --tenant-id "$BK_TENANT_ID" --apigw-base "$BK_APIGW_BASE" \
  --app-code "$BK_APP_CODE" --app-secret "$BK_APP_SECRET" --username "$BK_USERNAME" \
  --dry-run

# 3. 正式执行
python3 import_nodeman_topo.py \
  --input /tmp/nodeman_topo_export.json \
  --tenant-id "$BK_TENANT_ID" --apigw-base "$BK_APIGW_BASE" \
  --app-code "$BK_APP_CODE" --app-secret "$BK_APP_SECRET" --username "$BK_USERNAME"
```

导入脚本退出码为 0 表示全部完成；非 0 表示存在失败项，原因在 stderr 末尾的汇总里。脚本可重复执行，失败后直接重跑即可，已完成的步骤会被跳过。

## 前置条件

| 条件 | 说明 |
| --- | --- |
| NetworkArea 已同步 | NodeMgr 的 NetworkArea 由定时工作流从 CMDB 同步，`bk_networkarea_id` 等于 NodeMan 的 `bk_cloud_id`。未同步的 Cloud 无法迁移，脚本跳过并记入失败汇总，不等待、不重试 |
| 默认直连管控单元已存在 | 由部署参数创建，不是迁移产出物。全部 AccessPoint 挂在该单元下，缺失时脚本第一步就终止 |
| 目标租户已确定 | NodeMan 源数据没有租户字段，必须由操作者显式指定，且该租户下上述两项已就位 |
| 有 nodemgr 网关访问凭证 | 需要 `app_code` / `app_secret`（该应用在网关中已申请 nodemgr 资源的访问权限）与一个 `bk_username`。nodemgr 的网关资源是应用态鉴权（`appVerifiedRequired: true`） |
| Python 3.7+ | 两个脚本只依赖标准库；导出脚本直连模式额外需要 pymysql |
| 可读取 NodeMan 数据 | 在 NodeMan pod 内以 Django 命令运行，或在能连 NodeMan MySQL 的环境直连读取 |

## 第 1 步：从 NodeMan 导出

导出脚本只读 NodeMan 的四张表，不写任何数据，可重复执行；两种运行方式产出的文件完全一致。

方式 A，在 NodeMan pod 内以 Django 管理命令运行：

```bash
python manage.py export_nodeman_topo --output /tmp/nodeman_topo_export.json
```

方式 B，在任意能访问 NodeMan MySQL 的环境直连读取：

```bash
pip install pymysql

python3 export_nodeman_topo.py \
  --mysql-host <mysql_host> --mysql-port 3306 \
  --mysql-user <只读账号> --mysql-password '<password>' \
  --mysql-db bk_nodeman \
  --output /tmp/nodeman_topo_export.json
```

直连模式按 NodeMan 模型的默认表名 `node_man_cloud` / `node_man_host` / `node_man_accesspoint` / `node_man_installchannel` 读取；库名或表名不符会直接报错，不会静默导出空结果。密码会留在 shell 历史中，建议改用临时凭据文件。

导出完成时脚本在 stderr 打印一份汇总（待创建 AccessPoint / NetworkUnit 数量、待 assign 的 Host 数量、被跳过与排除的条数）。先看这份汇总判断迁移范围是否符合预期，再进入下一步。

导出文件结构：

```json
{
  "generated_at": "2026-12-03T10:00:00+08:00",
  "access_points": [
    {"ap_id": 1, "endpoints": {"cluster": ["1.1.1.1:28668"], "file": ["1.1.1.1:28930"], "data": ["1.1.1.1:28625"]}}
  ],
  "network_units": [
    {"bk_cloud_id": 1, "ap_id": 1, "proxy_host_ids": [101, 102], "agent_host_ids": [103, 104]}
  ],
  "direct_unit": {"agent_host_ids": [1, 2, 3]},
  "skipped": {
    "install_channel_hosts": [],
    "cloud0_special_role_hosts": [],
    "install_channel_clouds": [],
    "ap_mismatch_hosts": [],
    "unmapped_role_hosts": [],
    "missing_accesspoint_clouds": [],
    "invalid_cloud_ids": [],
    "orphan_cloud_hosts": []
  },
  "excluded_clouds": [99]
}
```

- `access_points`：按 `ap_id` 去重后的端点，地址取 `outer_ip`，端口来自 `port_config`（`io_port` 对应 `cluster`、`file_topology_bind_port` 对应 `file`、`data_port` 对应 `data`）。
- `network_units`：每个待创建的非直连 NetworkUnit 及其 Proxy / Agent 主机 ID。
- `direct_unit`：Cloud-0 下待 assign 到默认直连管控单元的 Agent 主机 ID。
- `skipped` / `excluded_clouds`：仅用于汇总，导入脚本不处理。

导出阶段被排除或跳过的数据：

| 类别 | 规则 | 结果 |
| --- | --- | --- |
| 排除 | Cloud 的 `is_deleted=true` 或 `is_visible=false` | 不出现在导出文件的任何字段 |
| 跳过 | Host 的 `install_channel_id` 非空 | 记入 `skipped.install_channel_hosts` |
| 跳过 | Cloud-0 下存在 `PROXY` / `PAGENT` 角色 Host | 记入 `skipped.cloud0_special_role_hosts` |
| 跳过 | Cloud 出现在 `node_man_installchannel` 表 | 记入 `skipped.install_channel_clouds` |
| 跳过 | Host 的 `ap_id` 与所属 Cloud 的 `ap_id` 不一致 | 记入 `skipped.ap_mismatch_hosts` |
| 跳过 | 所属 Cloud 的 AccessPoint 记录缺失 | 记入 `skipped.missing_accesspoint_clouds` |
| 跳过 | Cloud 的 `bk_cloud_id` 为负数 | 记入 `skipped.invalid_cloud_ids`；nodemgr 的 `bk_networkarea_id` 不接受负数 |
| 跳过 | Host 的 `bk_cloud_id` 在 `node_man_cloud` 中无对应行（Cloud-0 除外） | 记入 `skipped.orphan_cloud_hosts` |

Cloud-0 是 nodeman 的直连区域，不落在 `node_man_cloud` 表中，导出脚本按"天然存在"处理：未进 `node_man_installchannel` 表即参与迁移，且不比较 Host 的 `ap_id`。

这些数据不会被自动迁移，需要人工判断是否单独处理。

## 第 2 步：预检

正式写入前先用 `--dry-run` 跑一遍。脚本只执行只读查询，打印它准备做的每一件事，不调用任何写接口。

```bash
python3 import_nodeman_topo.py \
  --input /tmp/nodeman_topo_export.json \
  --tenant-id "$BK_TENANT_ID" --apigw-base "$BK_APIGW_BASE" \
  --app-code "$BK_APP_CODE" --app-secret "$BK_APP_SECRET" --username "$BK_USERNAME" \
  --dry-run
```

预检输出示例：

```text
defaultDirectUnit bk_networkunit_id=1
processing bk_networkarea_id=2
[dry-run] would append accesspoint for nodeman ap_id=11 onto networkunit=1
[dry-run] would create networkunit for bk_networkarea_id=2
[dry-run] would assign 2 agent host(s) [103, 104] to networkunit=5
[dry-run] would assign 2 proxy host(s) [101, 102] to networkunit=5
```

预检不通过的两类情况，此时不要继续：

- 报 `defaultDirectUnit not found under bk_networkarea_id=0`：默认直连管控单元缺失，属于部署前置条件问题，需要先修部署。
- 报 `invalid --tenant-id`：租户 ID 不满足 `^[a-z][a-z0-9-]{1,30}[a-z0-9]$`。

网关层常见错误（`code` 非 0）：

| 现象 | 原因 |
| --- | --- |
| 401 / `app_code` 相关错误 | `--app-code` 与 `--app-secret` 不匹配，或应用未通过网关鉴权 |
| 403 / 无权限 | 该应用未在网关申请 nodemgr 资源权限，或 `--username` 不是有效蓝鲸用户 |
| 404 | `--apigw-base` 少了环境前缀，应为 `https://<bkapi-host>/api/nodemgr/<stage>` |
| `invalid tenant id` | `--tenant-id` 未按租户 ID 格式下发，或该租户在 nodemgr 不存在 |

## 第 3 步：正式执行

去掉 `--dry-run` 即可。脚本按导出文件中的非直连 Cloud 逐个处理，Cloud-0 放在最后。

```bash
python3 import_nodeman_topo.py \
  --input /tmp/nodeman_topo_export.json \
  --tenant-id "$BK_TENANT_ID" --apigw-base "$BK_APIGW_BASE" \
  --app-code "$BK_APP_CODE" --app-secret "$BK_APP_SECRET" --username "$BK_USERNAME"
```

执行过程中实时打印进度；全部结束后在 stderr 打印 JSON 格式的汇总报告，形如：

```json
{
  "network_units": [{"bk_cloud_id": 2, "bk_networkunit_id": 5, "accesspoint_id": 11}],
  "agent_assign": [{"bk_networkunit_id": 5, "bk_host_ids": [103, 104], "result": {"success_count": 2, "failed_count": 0}}],
  "proxy_assign": [{"bk_networkunit_id": 5, "bk_host_ids": [101, 102], "result": {"workflow_id": "wf-xxx", "success_count": 2}}],
  "workflows": [{"workflow_id": "wf-xxx", "status": "success"}],
  "skipped_blank_hosts": [{"role": "proxy", "bk_host_ids": [11]}],
  "skipped_invisible_hosts": [{"role": "agent", "bk_host_ids": [12], "reason": "host not found in tenant"}],
  "skipped_network_units": [{"bk_cloud_id": 2, "accesspoint_id": 11, "reason": "multiple non-direct networkunits found: [5, 6]"}],
  "failures": []
}
```

| 字段 | 含义 |
| --- | --- |
| `network_units` | 每个 Cloud 最终使用的 NetworkUnit 与 AccessPoint ID，复用与新建都在这里体现 |
| `agent_assign` | 同步 assign 的逐批结果，看 `success_count` 与 `failed_count` |
| `proxy_assign` | 异步 assign 的提交结果与 `workflow_id` |
| `workflows` | Proxy assign 工作流的终态；`status` 为 `timeout` 表示超时未结束 |
| `skipped_blank_hosts` | 因 NodeMgr 侧实时 `node_role=blank`（既无 Agent 也无 Proxy）而被跳过 assign 的主机，按 `role` 分组。不是失败项，但需要人工核实这些主机的真实安装状态 |
| `skipped_invisible_hosts` | 在 `--tenant-id` 对应租户下查不到、或 `bk_biz_id` 为空而被跳过 assign 的主机，按 `role` 分组，`reason` 区分两种成因。不是失败项，但这类主机若参与 assign 会让接口返回 `3830403 permission denied`（业务资源集合为空，与账号权限无关），需核实租户归属后单独处理 |
| `skipped_network_units` | 该 Cloud 下已有非直连 NetworkUnit，但多个并存或 `links` 与预期不一致，脚本不做猜测而跳过该 Cloud（含其 assign）时的现状记录。不是失败项，确认后重跑即可 |
| `failures` | 所有失败项及原因。非空时脚本退出码非 0 |

### 关于 AccessPoint / NetworkUnit 的命名

迁移创建的 AccessPoint 名称为 `AP-<NodeMan 原始 ap_id>[migrated]`，非直连 NetworkUnit 名称统一为 `default[migrated]`。名称在 NodeMgr 侧没有唯一约束，`[migrated]` 后缀用于把迁移产物与人工创建的对象区分开，排查时可直接按名称过滤。

### 关于 blank 角色主机

导入脚本在 assign 前会按 `topo/host/list` 的 `state.node_role` 复查每台主机，`blank` 表示该主机上既没有 Agent 也没有 Proxy，此时无论导出 JSON 里归到 `agent_host_ids` 还是 `proxy_host_ids`，都跳过 assign 并记入 `skipped_blank_hosts`。导出阶段的角色来自 NodeMan 的 `node_type`，可能与 NodeMgr 的实时状态不一致，因此不能以前者为准；`proxy/assign_unit_multi` 对非 proxy 主机会直接返回 `3800001 node role is not proxy`，`agent/assign_unit_multi` 则不会报错但会写入错误归属，所以两类 assign 都在脚本侧统一拦截。

### 关于 Proxy assign

`agent_assign` 只更新节点元数据，不触发部署。`proxy_assign` 不同：它会发起 assign_proxy_unit 工作流，对目标 Proxy 主机真实下发并安装插件。运行前确认目标主机可以接受这次操作。

脚本默认每 5 秒查询一次工作流状态，超过 30 分钟（1800 秒）视为超时失败。可用 `--poll-interval` 和 `--poll-timeout` 调整。

## 第 4 步：核对结果

`failures` 为空之后，建议再独立核对一遍落库状态：

```bash
# 该 Cloud 下的非直连 NetworkUnit，is_direct 应为 false
curl -sS -X POST "$BK_APIGW_BASE/api/v3/topo/networkunit/list" \
  -H "Content-Type: application/json" \
  -H "X-Bkapi-Authorization: {\"bk_app_code\": \"$BK_APP_CODE\", \"bk_app_secret\": \"$BK_APP_SECRET\", \"bk_username\": \"$BK_USERNAME\"}" \
  -H "X-Bk-Tenant-Id: $BK_TENANT_ID" \
  -d '{"page": {"offset": 0, "limit": 10}, "exact_include_conditions": {"bk_networkarea_id": [2], "is_direct": [false]}}'
```

验收清单：

- `topo/networkunit/list` 按 `bk_networkarea_id` 能查到该 Cloud 的非直连 NetworkUnit，`is_direct=false`。
- `topo/networkunit/get` 返回的 `links` 三个通道都指向预期的 `accesspoint_id`，且该 AccessPoint 挂在默认直连管控单元下。
- `topo/host/list` 中目标主机的 `info.bk_networkunit_id` 等于汇总里的值。
- Cloud-0 的 Agent 归属默认直连管控单元。
- 所有 Proxy assign 工作流终态为 `success`。

## 重复执行

脚本每次运行都现查现判，不维护 NodeMan 与 NodeMgr 之间的映射表，可安全重复执行：

- 目标 NetworkArea 下已有唯一一个非直连 NetworkUnit 时，先校验其 `links` 三个通道都指向预期的默认直连管控单元与 AccessPoint，一致才复用；不一致或存在多个同类单元时不新建也不修改，跳过该 Cloud 并记入 `skipped_network_units`，其他 Cloud 继续。
- 默认直连管控单元下已有 `endpoints` 完全一致的 AccessPoint 时复用，不新建。
- Host 已有归属（`bk_networkunit_id` 不为 -1）时跳过 assign。
- Host 当前 `node_role=blank` 时跳过 assign，记入 `skipped_blank_hosts`，两种 role 一致处理。
- Host 在 `--tenant-id` 对应租户下查不到或 `bk_biz_id` 为空时跳过 assign，记入 `skipped_invisible_hosts`。

已经创建过的 NetworkUnit 与 AccessPoint 在重跑时都会被识别并复用，不会重复创建；中途失败后直接重跑，只会继续处理未完成的部分。多个操作者不要同时往同一个 Cloud 写入，脚本之间没有互斥。

## 失败与边界

- NetworkArea 未同步的 Cloud 被跳过并记入 `failures`，不等待、不重试，需先确认 CMDB 同步状态。
- 默认直连管控单元缺失时脚本整体终止，属于部署前置条件问题。
- 被跳过或被排除的六类数据不会自动迁移，必须人工判断。
- `3830403 permission denied` 未必是权限问题：`agent/assign_unit_multi` 会按 `bk_host_id` 反查业务 ID 做鉴权，若这批主机在请求租户下都不存在或都没有业务 ID，业务资源集合为空，IAM 会返回 `INVALID_ARGUMENT: resource is required` 并对外表现为该错误码。先看 `skipped_invisible_hosts` 与 `topo/host/list` 的结果，再排查 IAM 授权。
- `skipped_network_units` 非空表示对应 Cloud 的拓扑无法按预期复用，该 Cloud 的 assign 被整体跳过；它不中断其他 Cloud，也不影响退出码。
- 追加 AccessPoint 依赖 `networkunit/update` 后回查真实 ID；回查不到会报错终止，不会写入错误的 `accesspoint_id`。
- `proxy/assign_unit_multi` 的接口成功响应只表示任务已提交，不证明插件已安装完成，必须等工作流终态。
- 迁移不提供自动回滚；回滚需按相反顺序手工处理，见运维手册第 7 节。

## 脚本参数

### import_nodeman_topo.py

| 参数 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- |
| `--input` | 是 | — | 导出 JSON 文件路径 |
| `--tenant-id` | 是 | — | 目标租户 ID，作为 `X-Bk-Tenant-Id` 头下发 |
| `--apigw-base` | 是 | — | 网关中 nodemgr 的环境地址，如 `https://<bkapi-host>/api/nodemgr/prod`；`/api/v3/...` 拼接在其后 |
| `--app-code` | 是 | — | 有 nodemgr 网关资源权限的应用 ID |
| `--app-secret` | 是 | — | 上述应用的 secret |
| `--username` | 是 | — | 写入请求上下文的 `bk_username`，用于租户负责人与 IAM 校验 |
| `--poll-interval` | 否 | 5 | 轮询 Proxy 工作流的间隔秒数 |
| `--poll-timeout` | 否 | 1800 | 轮询 Proxy 工作流的超时秒数 |
| `--dry-run` | 否 | 关 | 只读预检 |

### export_nodeman_topo.py

| 参数 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- |
| `--mysql-host` | 否 | `127.0.0.1` | NodeMan MySQL 地址 |
| `--mysql-port` | 否 | 3306 | NodeMan MySQL 端口 |
| `--mysql-user` | 直连模式必填 | — | 建议只读账号 |
| `--mysql-password` | 否 | 空 | MySQL 密码 |
| `--mysql-db` | 直连模式必填 | — | NodeMan 所在的库名 |
| `--mysql-charset` | 否 | `utf8mb4` | 连接字符集 |
| `--output` | 否 | `nodeman_topo_export.json` | 导出文件路径 |

## 鉴权与请求头

导入脚本的请求全部经蓝鲸 API 网关转发到 nodemgr backend 服务。backend basic server 的鉴权身份是 `apigw`，使用**非对称**密钥校验网关签发的 JWT；因此不能像对称模式那样用 `bk-nodemgr-adminclient jwt_token` 本地签发一个 token 直连 basic server（内部工具只签对称 token，且只针对 `application` / `backend admin` 这类 `rest-server` 身份的服务）。走网关是唯一可用路径。

手工调用时的请求头：

| 请求头 | 取值 |
| --- | --- |
| `X-Bkapi-Authorization` | JSON：`{"bk_app_code": ..., "bk_app_secret": ..., "bk_username": ...}` |
| `X-Bk-Tenant-Id` | 目标租户 ID |

网关校验通过后会注入 `X-Bkapi-JWT`，backend 从中取出 `bk_username` 与租户 ID。响应 `code == 0` 表示成功，其余按 `message` 处理。

脚本按顺序调用下列接口：

| 顺序 | 接口 | 作用 | 失败时 |
| --- | --- | --- | --- |
| 1 | `POST /api/v3/topo/networkarea/get` | 校验 NetworkArea 已同步 | 跳过该 Cloud，记入 `failures` |
| 2 | `POST /api/v3/topo/networkunit/list` | 定位默认直连管控单元 | 整体终止 |
| 3 | `POST /api/v3/topo/networkunit/get` | 读取默认直连管控单元的 AccessPoint 现状 | 整体终止 |
| 4 | `POST /api/v3/topo/networkunit/update` | 追加缺失的 AccessPoint | 整体终止 |
| 5 | `POST /api/v3/topo/networkunit/create` | 创建非直连 NetworkUnit | 整体终止 |
| 6 | `POST /api/v3/topo/host/list` | 校验主机当前归属与 `node_role`（`blank` 跳过 assign） | 整体终止 |
| 7 | `POST /api/v3/node/agent/assign_unit_multi` | assign Agent（同步，仅元数据） | 记入 `failures`，继续 |
| 8 | `POST /api/v3/node/proxy/assign_unit_multi` | assign Proxy（返回 `workflow_id`） | 记入 `failures`，继续 |
| 9 | `POST /api/v3/node/workflow/list` | 轮询 Proxy 工作流终态 | 超时记入 `failures` |

非直连 NetworkUnit 不持有 AccessPoint，只通过 `links` 指向默认直连管控单元下的 AccessPoint，这是 NodeMgr 单一层级拓扑的既有设计。

## Contract 参考

- [NodeMan 拓扑数据迁移手册](./operation_manual.md)
- [迁移设计说明](./design.md)
- [Topo Swagger](../../api/swagger/backend/api/v3/topo.swagger.json)
- [Node Agent Swagger](../../api/swagger/backend/api/v3/node_agent.swagger.json)
- [Node Proxy Swagger](../../api/swagger/backend/api/v3/node_proxy.swagger.json)
- [Node Workflow Swagger](../../api/swagger/backend/api/v3/node_workflow.swagger.json)
- [Topo Proto](../../../../proto/backend/api/v3/topo.proto)
- [Node Agent Proto](../../../../proto/backend/api/v3/node_agent.proto)
- [Node Proxy Proto](../../../../proto/backend/api/v3/node_proxy.proto)
- [Common Proto（Links / Endpoints）](../../../../proto/backend/api/v3/common.proto)