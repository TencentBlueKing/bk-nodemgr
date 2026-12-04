# NodeMan 拓扑数据迁移至 NodeMgr

> 适用场景：蓝鲸 7.2 升级至 7.3 时，把 NodeMan 的接入点（AccessPoint）、管控区域（Cloud）、节点（Host）数据，迁移为 NodeMgr 的 NetworkUnit / AccessPoint 拓扑，并把 Proxy / Agent assign 到对应 NetworkUnit。
>
> 本文档是操作手册。迁移背后的概念映射、逻辑推演与实现约束见同目录 [design.md](./design.md)，执行前建议先读一遍，便于理解每一步在做什么、为什么跳过某些数据。

## 1. 整体流程

```
[nodeman pod / 可连 nodeman MySQL 的环境]        [可访问 nodemgr API 的环境]
     |                                              |
     | 1. 执行导出脚本                                |
     |    export_nodeman_topo.py                     |
     |    (Django command 或 --mysql-host 直连)       |
     v                                              |
nodeman_topo_export.json  ---- 拷贝 json 文件 ----->  |
                                                     v
                                          2. 执行写入脚本
                                             import_nodeman_topo.py
                                             (纯 Python，调 nodemgr API)
                                                     |
                                                     v
                                          NodeMgr 中建好 NetworkUnit /
                                          AccessPoint，Agent / Proxy 完成 assign
```

迁移分两步、两个独立脚本：

1. **导出脚本**（`export_nodeman_topo.py`）：在 nodeman pod 内以 Django management command 形式运行，或从任意环境直连 nodeman MySQL 运行，只读查询 `node_man_cloud` / `node_man_host` / `node_man_accesspoint` / `node_man_installchannel` 四张表，按 design.md 的规则分组、过滤、去重，输出一份结构化 JSON 文件，**不写任何数据**。
2. **写入脚本**（`import_nodeman_topo.py`）：在任意能访问 nodemgr backend 服务 API 的环境运行（标准库 Python，无第三方依赖），读取上一步的 JSON，调用 nodemgr 业务 API 创建 NetworkUnit / AccessPoint，并把 Agent / Proxy assign 进对应 NetworkUnit，**只通过 API 写入，不直连数据库**。

两个脚本之间通过 JSON 文件传递数据，中间需要人工（或运维流水线）把文件从导出环境（Pod 内或直连所用的跳板机）传递到写入脚本的执行环境。

## 2. 前置条件

执行写入脚本前，必须确认以下条件全部满足，否则对应范围的数据会被迁移脚本跳过或报错：

1. **目标 NetworkArea 已同步完成。** NodeMgr 的 NetworkArea 由定时工作流从 CMDB 自动同步，与 NodeMan 的 Cloud 一一对应（`bk_networkarea_id == bk_cloud_id`）。若某个 Cloud 对应的 NetworkArea 尚未同步出现，写入脚本对该 Cloud 直接报错跳过，不等待、不重试。
2. **`defaultDirectUnit`（默认直连管控单元）已存在。** 这是运维侧通过 Helm values（`networkUnit.defaultDirectUnit`）在部署时创建的，**不是本迁移脚本的产出物**。如果尚未创建，Cloud-0 下 Agent 的 assign 以及全部 AccessPoint 的迁移都无法进行。
3. **具备蓝鲸 API 网关访问凭证。** 写入脚本通过网关调用 nodemgr 接口，需要 `app_code`、`app_secret`（该应用已在网关申请 nodemgr 资源权限）与 `bk_username`。不能改用 `bk-nodemgr-adminclient jwt_token` 直连 backend basic server：该 server 的鉴权身份是 `apigw`，使用非对称密钥校验网关签发的 JWT，而 `jwt_token` 只签对称 token，仅适用于 `application` 与 `backend admin` 这类 `rest-server` 身份的服务。
4. **明确目标租户 ID（`--tenant-id`）。** NodeMan 的四张源表都没有 `tenant_id` 字段，写入脚本不会也不能从数据里推断租户，必须由操作者显式指定，且租户下的 NetworkArea/`defaultDirectUnit` 必须已经就位。
5. **导出脚本有可用的 nodeman 数据读取途径**，二选一（见第 3 节）：
   - 在 nodeman pod 内以 Django management command 方式运行（依赖 `apps.node_man.models`）；
   - 在任意能连到 nodeman MySQL 的环境以 `--mysql-host/--mysql-db` 直连模式运行（依赖 `pymysql` 或 `mysqlclient`）。

## 3. 第一步：导出 nodeman 拓扑数据

导出脚本支持两种运行方式，产出物完全一致，按现场条件二选一。

### 方式 A：在 nodeman pod 内以 Django 命令运行（推荐）

把 `export_nodeman_topo.py` 放到 nodeman 代码库的某个 app 的 `management/commands/` 目录下（与导出进程数据脚本的放置方式一致），然后执行：

```bash
python manage.py export_nodeman_topo [--output /tmp/nodeman_topo_export.json]
```

- 复用 Pod 内已有的 Django 设置与 MySQL 连接配置，不需要额外提供账号密码，也不会把数据库凭据带到 Pod 外。

### 方式 B：在任意环境直连 nodeman MySQL

适用于不方便进入 Pod、或希望在一台跳板机上一次性完成的场景。脚本此模式下只依赖 MySQL 客户端库（优先 `pymysql`，找不到时回退 `mysqlclient`）：

```bash
pip install pymysql

python3 export_nodeman_topo.py \
  --mysql-host <mysql_host> --mysql-port 3306 \
  --mysql-user <只读账号> --mysql-password '<password>' \
  --mysql-db bk_nodeman \
  --output /tmp/nodeman_topo_export.json
```

- `--mysql-user`、`--mysql-db` 必填，不做默认值猜测：nodeman 的库名随部署而异（常见为 `bk_nodeman`），填错会直接报表不存在，不会静默出错。
- 直连模式按 nodeman Django 模型的默认表名读取：`node_man_cloud` / `node_man_host` / `node_man_accesspoint` / `node_man_installchannel`，**不做表名兼容推导**。若现场改过表名（`db_table`），需先确认再改脚本里的表名常量。
- 只读 SELECT，不对库做任何写操作；建议使用只读账号，避免误操作生产库。
- 密码会出现在 shell 历史和进程列表（`ps`）里，共享机器上建议用环境变量或临时凭据文件传递。

### 两种方式共同说明

- 不传 `--output` 时默认写到当前目录下的 `nodeman_topo_export.json`。
- 脚本只读查询，不修改任何数据，可重复执行。
- 执行完成后，脚本会在 stderr 打印一份汇总（有多少 AccessPoint / NetworkUnit 待创建、有多少 Host 待 assign、有多少条数据被跳过/排除），供操作者先行判断本次迁移范围是否符合预期。

### 导出内容与过滤规则

| 处理动作 | 规则 | 对应 design.md 章节 |
| --- | --- | --- |
| 排除（不纳入任何汇总） | Cloud 的 `is_deleted=true` 或 `is_visible=false` | 2 |
| 跳过（纳入 `skipped`，不迁移） | Host 的 `install_channel_id` 不为空 | 5.1 |
| 跳过（纳入 `skipped`，不迁移） | Cloud-0 下存在 `node_type` 为 `PROXY`/`PAGENT` 的 Host | 5.2 |
| 跳过（该 Cloud 整体，纳入 `skipped`） | Cloud 的 `bk_cloud_id` 出现在 `node_man_installchannel` 表中 | 5.3 |
| 跳过（纳入 `skipped`，不迁移） | Host 的 `ap_id` 与所属 Cloud 的 `ap_id` 不一致 | 5.4 |
| 迁移 | 其余 Cloud-A（`bk_cloud_id>0`）下的 `PROXY`/`PAGENT` Host，及其绑定的 `ap_id` | 4.1 / 4.2 |
| 迁移 | Cloud-0 下的 `AGENT` Host（直接 assign 到 `defaultDirectUnit`） | 4.1.3 |

> Cloud-0 是 nodeman 的直连区域，**不落在 `node_man_cloud` 表里**，脚本将其视为天然存在：只要 `bk_cloud_id=0` 未出现在 `node_man_installchannel` 表中就参与迁移，且不比较 Host 的 `ap_id`（Cloud-0 的 `ap_id` 按 design 4.1.3.1 不迁移）。
> 若 Host 的 `bk_cloud_id` 在 `node_man_cloud` 中根本没有对应行（非直连 Cloud 的数据异常），该 Host 记入 `skipped.orphan_cloud_hosts`，不会静默消失。

导出的 JSON 大致结构：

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

- `access_points`：按 `ap_id` 去重后的 nodemgr AccessPoint 端点数据，`host:port` 只取 `outer_ip`，端口来自 `port_config`（`io_port`→`cluster`，`file_topology_bind_port`→`file`，`data_port`→`data`）。
- `network_units`：每个待创建的非直连 NetworkUnit（一一对应一个非直连 Cloud），记录它应链接的 `ap_id`，以及它下面的 Proxy / Agent 主机 ID。
- `direct_unit`：Cloud-0 下待 assign 到 `defaultDirectUnit` 的 Agent 主机 ID。
- `skipped` / `excluded_clouds`：仅用于汇总展示，写入脚本不处理。

## 4. 第二步：在能访问 nodemgr API 的环境内导入

```bash
export BK_APIGW_BASE=https://<bkapi-host>/api/nodemgr/prod
export BK_APP_CODE=<app_code>
export BK_APP_SECRET=<app_secret>
export BK_USERNAME=<bk_username>
export BK_TENANT_ID=<tenant_id>

python3 import_nodeman_topo.py \
  --input /tmp/nodeman_topo_export.json \
  --tenant-id "$BK_TENANT_ID" \
  --apigw-base "$BK_APIGW_BASE" \
  --app-code "$BK_APP_CODE" \
  --app-secret "$BK_APP_SECRET" \
  --username "$BK_USERNAME" \
  [--dry-run]
```

- `--tenant-id`：必填，目标租户 ID，会作为 `X-Bk-Tenant-Id` 请求头下发，必须满足正则 `^[a-z][a-z0-9-]{1,30}[a-z0-9]$`。该头由网关透传给 backend，不由 JWT 携带。
- `--apigw-base`：必填，网关中 nodemgr 的环境地址（如 `https://<bkapi-host>/api/nodemgr/prod`），脚本在其后拼接 `/api/v3/...`。
- `--app-code` / `--app-secret`：必填，已在网关为 nodemgr 全部资源申请权限的应用凭证，脚本据此构造 `X-Bkapi-Authorization` 请求头。
- `--username`：必填，写入请求上下文的 `bk_username`，网关据此在 JWT 中带上用户身份，backend 用它做租户负责人与 IAM 校验。
- `--dry-run`：只执行只读查询（`networkarea/get`、`networkunit/list`、`networkunit/get`），打印将要执行的创建/更新/assign 动作，不实际调用写接口，用于预检。

脚本执行步骤（对导出 JSON 中每个非直连 Cloud 依次处理，Cloud-0 最后处理）：

1. **建立网关会话**：脚本对每个请求带上 `X-Bkapi-Authorization: {"bk_app_code":...,"bk_app_secret":...,"bk_username":...}` 与 `X-Bk-Tenant-Id: <tenant_id>`，由网关校验应用身份并签发 `X-Bkapi-JWT` 转发给 backend basic server（见前置条件 3）。
2. **校验 NetworkArea**：对每个待迁移的 Cloud-A，调用 `POST /api/v3/topo/networkarea/get`（`bk_networkarea_id=A`）。查不到则该 Cloud 整体报错跳过，纳入失败汇总，不中断其他 Cloud 的处理。
3. **定位 `defaultDirectUnit`**：调用 `POST /api/v3/topo/networkunit/list`，`exact_include_conditions={bk_networkarea_id:[0], is_direct:[true]}`。查不到则整体终止（这是前置条件 2 的硬约束）。
4. **AccessPoint 去重并追加**：调用 `POST /api/v3/topo/networkunit/get`（`bk_networkunit_id=<defaultDirectUnit>`）拿到 `NetworkUnitDetail.accesspoints` 完整对象列表，逐个比较 `endpoints.cluster/file/data`：
   - 若已存在内容完全一致的 AccessPoint，直接复用其 `accesspoint_id`，不创建。
   - 否则调用 `POST /api/v3/topo/networkunit/update`（`fields.accesspoints=true`，把新 AccessPoint 对象追加进 `defaultDirectUnit` 当前的 `accesspoints` 列表后整体回传），再重新调用一次 `networkunit/get` 反查新建 AccessPoint 的真实 `accesspoint_id`（update 接口本身不返回）。新建 AccessPoint 的 `accesspoint_name` 固定按 nodeman 原始 `ap_id` 生成为 `AP-<ap_id>[migrated]`（名称必填，`[migrated]` 后缀用于和人工创建的 AccessPoint 区分、便于溯源；名称本身没有唯一约束）。
5. **非直连 NetworkUnit 去重并创建**：对每个 Cloud-A，调用 `POST /api/v3/topo/networkunit/list`（`exact_include_conditions={bk_networkarea_id:[A], is_direct:[false]}`）：
   - 若已存在且**仅有一个**，先校验其 `links.cluster/file/data` 三个通道是否都指向本次预期的 `{bk_networkarea_id:0, bk_networkunit_id:<defaultDirectUnit>, accesspoint_id:<上一步的ap_id>}`，一致才复用其 `bk_networkunit_id`；不一致则**跳过该 Cloud**（不新建、不修改，记入 `skipped_network_units`），继续处理其他 Cloud。
   - 若该 NetworkArea 下存在**多个**非直连 NetworkUnit，同样**跳过该 Cloud**（`networkunit/list` 的 `page` 协议没有 `sort` 字段，无法稳定选中一个），记入 `skipped_network_units`，不影响其他 Cloud。
   - 否则调用 `POST /api/v3/topo/networkunit/create`（`bk_networkunit_name="default[migrated]"`，`bk_networkarea_id=A`，`is_direct=false`，`generation=2`，`links.cluster/file/data` 均指向 `{bk_networkarea_id:0, bk_networkunit_id:<defaultDirectUnit>, accesspoint_id:<上一步的ap_id>}`）。`generation` 是必填项且只接受 `2`：`0` 是 `GenerationAll` 占位，`1` 已被 `types.Generation.Validate` 禁用，缺失或取其他值一律返回 `3800001 invalid parameter`。名称统一写死为 `default[migrated]`（名称必填；每个 Cloud 下只会有一个非直连 NetworkUnit，不需要按 ID 区分，`[migrated]` 后缀同 AccessPoint，用于区分迁移产物）。
6. **Agent assign**：
   - Cloud-A 下的 `agent_host_ids`（PAGENT）assign 到该 Cloud 新建/复用的 NetworkUnit；
   - Cloud-0 下 `direct_unit.agent_host_ids`（AGENT）assign 到 `defaultDirectUnit`；
   - 调用前先批量查询 `POST /api/v3/topo/host/list` 拿到每个 Host 当前的 `state.node_role`：**`node_role=blank`（既没有 Agent 也没有 Proxy）的 Host 一律跳过该次 assign**，不信任导出阶段从 nodeman `node_type` 推出的角色（两者可能不一致），跳过结果计入汇总报告的 `skipped_blank_hosts`，不会静默消失。
   - 同一次 `host/list` 里**查不到的主机**（当前租户不可见）与 **`bk_biz_id` 为空的主机**不参与 assign，记入 `skipped_invisible_hosts`：服务端 assign 时会按 `bk_host_id` 反查业务 ID 用于鉴权，这批主机反查不到业务 ID 会让整批请求的业务资源集合为空，IAM 直接返回 `INVALID_ARGUMENT: resource is required`，接口对外表现为 `3830403 permission denied`，与账号权限无关。
   - 其余 Host 调用 `POST /api/v3/node/agent/assign_unit_multi`（同一 NetworkUnit 下批量 `bk_host_id`），**先查 Host 当前 `bk_networkunit_id` 是否已非 `-1`，已有归属则跳过**（幂等规则 3）。
7. **Proxy assign**：Cloud-A 下的 `proxy_host_ids` 同样先按上一步的方式查 `node_role`，`blank` 则跳过并计入 `skipped_blank_hosts`（`node role is not proxy` 是该校验在服务端的硬性体现，脚本在调用前主动拦截，不依赖报错）；其余 Host 调用 `POST /api/v3/node/proxy/assign_unit_multi`，同样先跳过已有归属的 Host。该接口触发异步 `assign_proxy_unit` workflow（**会对目标 Proxy 主机真实下发/安装插件**，见下方风险提示），响应中的 `workflow_id` 记录下来用于轮询。
8. **轮询 Proxy workflow**：对第 7 步收集到的全部 `workflow_id`，循环调用 `POST /api/v3/node/workflow/list`（`exact_include_conditions.workflow_id=[...]`），读取每条返回的 `status` 字段，直到变为 `success` / `failed` / `partial_failed`（`running` 则继续轮询，超时视为失败纳入汇总）。
9. **输出汇总报告**：按 Cloud 打印创建/复用的 NetworkUnit、AccessPoint，assign 成功/跳过/失败的 Host 数量及原因（含因 `node_role=blank` 跳过的 Host，汇总字段 `skipped_blank_hosts`；含当前租户下查不到或无业务 ID 的 Host，汇总字段 `skipped_invisible_hosts`），workflow 的最终状态。

## 5. 幂等与重跑

写入脚本每次运行都现查现判，不维护任何持久化的 nodeman↔nodemgr 映射表，可安全重复执行：

1. 目标 NetworkArea 下已有唯一一个非直连 NetworkUnit，且其 `links` 三个通道与本次预期一致 → 不新建，直接复用；`links` 不一致或存在多个同类单元 → 不新建、不修改，跳过该 Cloud 并记入 `skipped_network_units`，其余 Cloud 照常处理。
2. `defaultDirectUnit` 下已有内容完全一致的 AccessPoint → 不新建，直接复用。
3. Host 已有 NetworkUnit 归属（`bk_networkunit_id != -1`）→ 跳过该 Host 的 assign。
4. Host 当前 `node_role=blank`（既没有 Agent 也没有 Proxy）→ 不管在导出 JSON 里被归为 `agent_host_ids` 还是 `proxy_host_ids`，都跳过该 Host 的 assign，计入 `skipped_blank_hosts`；这类 Host 需人工确认其在 nodeman 侧的真实安装状态后再决定是否单独处理。
5. Host 在 `--tenant-id` 对应租户下查不到，或 `bk_biz_id` 为空 → 跳过该 Host 的 assign，计入 `skipped_invisible_hosts`；通常表示该主机属于其他租户或尚未同步到 nodemgr，需人工确认租户归属后单独处理。

以上判断全部来自实时查询，因此重跑是安全的：已经创建过的 NetworkUnit / AccessPoint 会被直接复用，不会重复创建；"存在多个同类单元"与"`links` 被改动过"这两种情况脚本刻意不自行选择，只把现状记入 `skipped_network_units` 并跳过该 Cloud，既不重复创建也不中断整轮迁移，等待人工确认后再重跑。

因此中途失败（如网络抖动、某个 Cloud 的 NetworkArea 未同步）后重新执行写入脚本，已经成功的部分会被直接跳过，只会继续处理尚未完成的部分。`skipped_network_units` 非空时脚本退出码仍为 0（它不是失败），但需要人工确认这些 Cloud 能否按预期复用。

## 6. 风险提示

1. **Proxy assign 会真实下发/安装插件。** `assign_proxy_unit` workflow 的 `InstallProxyPlugins` 动作会对目标 Proxy 主机执行真实的插件安装/下发，不是纯数据写入；执行前确认目标 Proxy 主机处于可以接受这次操作的状态。
2. **异常情况跳过的数据不会被自动处理**，必须人工判断后再决定是否需要单独处理：
   - Host 的 `install_channel_id` 不为空（特殊安装通道，无法迁移）；
   - Cloud-0 下存在 `PROXY`/`PAGENT` 角色的 Host（存在特殊代理逻辑，无法自动迁移）；
   - Cloud 出现在 `node_man_installchannel` 表中（该 Cloud 整体暂不处理）；
   - Host 的 `ap_id` 与所属 Cloud 的 `ap_id` 不一致（不默认按 Cloud 级 `ap_id` 覆盖处理）；
   - 对应 NetworkArea 尚未同步完成的 Cloud（脚本报 `networkarea/get failed: code=3800009`，存储层把"记录不存在"也归入 `db exec cmd failed`）。
   - `bk_cloud_id` 为负数的 Cloud（脚本报 `networkarea/get failed: code=3800001 message=invalid parameter`，nodemgr 的 `bk_networkarea_id` 不接受负数，导出脚本已将其记入 `skipped.invalid_cloud_ids` 并从计划中剔除）。
3. **`is_deleted`/`is_visible` 为假的 Cloud 被静默排除**，不出现在导出 JSON 的任何字段里（包括 `skipped`），如需确认某个 Cloud 是否被排除，需要直接查 nodeman 的 `node_man_cloud` 表。
4. **直连模式（方式 B）依赖表名约定。** 脚本按 nodeman Django 模型的默认表名（`node_man_cloud` 等四张）读取，若现场通过 `db_table` 改过表名，脚本会直接报表不存在——这是刻意的快速失败，不会静默导出空数据。库名/账号填错同理。另外密码会留在 shell 历史中，建议改用环境变量或临时凭据文件。
5. **AccessPoint 实际挂在 `defaultDirectUnit` 下，不是挂在新建的非直连 NetworkUnit 下。** 新建的非直连 NetworkUnit 不持有 `accesspoints`，只通过 `Links` 指向 `defaultDirectUnit` 下的 AccessPoint，这是 nodemgr 单一层级拓扑的既有设计，迁移脚本据此实现，不是迁移产生的特例。
6. **导出阶段的角色（`node_type`）与导入时的实时 `node_role` 可能不一致。** nodeman 的 `node_type` 是迁移发生时刻的快照，若目标主机实际尚未完成 Agent/Proxy 部署（nodemgr 侧 `node_role=blank`），assign 会被跳过而不是报错失败；这类 Host 不会出现在 `agent_assign`/`proxy_assign` 的成功列表里，只出现在 `skipped_blank_hosts`，需要人工核实其真实状态后决定是否补迁移。

## 7. 回滚方式

迁移脚本不提供自动回滚，原因是写入的每一步都是 nodemgr 的正常业务操作（创建 NetworkUnit/AccessPoint、assign Agent/Proxy），回滚需要走 nodemgr 现有的管理能力，按反方向手工处理：

1. **Agent assign 回滚**：调用 `node/agent/assign_unit(_multi)` 把 Host 重新 assign 到其原来的 NetworkUnit（若原来是 `-1` 未分配，nodemgr 是否支持 assign 回 `-1` 需先确认；不支持则需人工评估去向）。
2. **Proxy assign 回滚**：Proxy 的 assign 是异步 workflow 且含真实插件安装，回滚前必须确认目标主机当前的插件/服务状态，不能简单反向 assign；建议先排查 `node/workflow/list` 中对应 `workflow_id` 的执行详情，再决定是否需要走 nodemgr 的下线/重装流程。
3. **NetworkUnit / AccessPoint 回滚**：确认其下已无 Host 归属后，依次调用 `topo/networkunit/delete` 删除新建的非直连 NetworkUnit；`defaultDirectUnit` 上追加的 AccessPoint 如需撤销，调用 `topo/networkunit/update`（`fields.accesspoints=true`）传入去掉该 AccessPoint 后的列表。
4. 回滚前建议先用 `--dry-run` 或手工查询确认当前状态，避免在仍有 Host 归属的情况下删除 NetworkUnit 导致接口报错。
