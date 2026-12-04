# nodeman 拓扑数据迁移设计说明

> 状态：设计确认完成，进入 README 操作手册与迁移脚本产出阶段。本文档记录迁移涉及的全部事实、概念映射、逻辑推演与实现约束，**本身不是操作手册，不含可执行脚本**。
>
> 适用场景：`蓝鲸7.2` 升级至 `蓝鲸7.3` 时，依据 `NodeMan` 的接入点（AccessPoint）、管控区域（Cloud）、节点（Host）数据，在 `NodeMgr` 中建立对应的 NetworkUnit、AccessPoint 拓扑，并把 Proxy / Agent assign 到对应 NetworkUnit。

## 1. 迁移目的

1. 依据 nodeman 信息，在 nodemgr 中创建 NetworkUnit 和 AccessPoint，并把它们连接成新拓扑（非直连 NetworkUnit 的上游指向迁移后的 AccessPoint）。
2. 把 Agent 和 Proxy assign 到对应的 NetworkUnit。
3. 汇总迁移结果（成功 / 跳过 / 失败）给用户，跳过项不自动处理，留给用户决断。

## 2. 核心概念映射

nodeman 与 nodemgr 是两套独立的拓扑模型，字段名相同（如都有 `AccessPoint`）但语义不同，迁移的本质是把 nodeman 的三层结构（Cloud → AccessPoint → Host）重新表达为 nodemgr 的三层结构（NetworkArea → NetworkUnit → AccessPoint/Host）。

| nodeman 概念 | nodeman 字段 | nodemgr 概念 | nodemgr 字段 | 关系 |
| --- | --- | --- | --- | --- |
| Cloud（云区域/管控区域） | `node_man_cloud.bk_cloud_id` | NetworkArea（管控区域） | `networkarea_id` | 1:1，已由 CMDB 同步自动建立，**本次迁移不创建，只做前置校验** |
| AccessPoint（nodeman 接入点，全局配置） | `node_man_accesspoint.id` + taskserver/btfileserver/dataserver | NetworkUnit 的下游 AccessPoint（挂在系统自动创建的 `defaultDirectUnit` 下） | `endpoints.cluster/file/data` | 需要迁移脚本创建；多个 Cloud 共用同一个 `ap_id` 时合并为一份；整体拓扑为**单一层级**——所有非直连 NetworkUnit 的 `Links` 都直接指向 `defaultDirectUnit` 下的 AccessPoint，不存在多级嵌套 |
| Host, `node_type=PROXY`（cloud-A, A>0） | `node_man_host` | 非直连 NetworkUnit 的 Proxy | `host.Dynamic.NetworkUnitID` | assign 到 cloud-A 对应的非直连 NetworkUnit |
| Host, `node_type=PAGENT`（cloud-A, A>0） | `node_man_host` | 非直连 NetworkUnit 的 Agent | `host.Dynamic.NetworkUnitID` | assign 到 cloud-A 对应的非直连 NetworkUnit |
| Host, `node_type=AGENT`（cloud-0） | `node_man_host` | 默认直连 NetworkUnit 的 Agent | `host.Dynamic.NetworkUnitID` | assign 到已存在的默认直连 NetworkUnit（`defaultDirectUnit`） |
| 无（Cloud 隐含） | - | 非直连 NetworkUnit（每个 cloud-A 一个） | `networkunit_<tenant>`，`is_direct=false` | 需要迁移脚本创建，ID 由 nodemgr 接口自动生成 |

## 3. 前提条件与已确认事实

1. **nodeman 的 Cloud == nodemgr 的 NetworkArea，一一对应。** NetworkArea 由定时工作流（`sync_networkarea`）自动从 CMDB 同步而来，**迁移脚本不创建 NetworkArea**，只需要校验目标 NetworkAreaID 已存在。
   - 代码交叉验证：`docs/concepts/topo/networkarea.md`；`internal/backend/manager/node_agent_unit.go` 的 `AssignAgentNetworkUnit` 强校验 `host.Static.NetworkAreaID == targetUnit.NetworkAreaID`，不一致直接报错。
   - **前提条件（已确认）：若某个 Cloud 对应的 NetworkArea 尚未同步完成，迁移脚本对该 Cloud 直接报错并提示"NetworkArea 未同步完成"，不等待、不重试。** 该 Cloud 下所有数据本轮不处理，纳入汇总。
2. **nodeman 的 AccessPoint 与 nodemgr 的 AccessPoint 无继承关系，是不同维度的东西：**
   - nodeman AccessPoint：一条包含 taskserver/btfileserver/dataserver 服务器列表、安装包地址、agent 配置模板等的"全局接入配置"，被 Cloud 引用（`node_man_cloud.ap_id`）。
   - nodemgr AccessPoint：挂在某个 **NetworkUnit** 下的"下游地址簿"（`cluster`/`file`/`data` 三组 `host:port` 地址），供其他 NetworkUnit 的 Proxy 连接上游用，详见 `docs/concepts/topo/accesspoint.md`。
3. **nodemgr 的 NetworkUnit 不从 CMDB 同步，由 nodemgr 自行管理**，迁移脚本必须显式创建 NetworkUnit，并同时创建它关联的 AccessPoint。
4. **nodeman 的 Agent / Proxy 没有 NetworkUnit 归属概念**，必须先建好 NetworkUnit + AccessPoint，再把对应 Host 显式 assign 进去（`host.Dynamic.NetworkUnitID`，`-1` 表示未分配）。
5. **nodemgr 部署时，运维可通过 `networkUnit.defaultDirectUnit` 配置，在默认管控区域（`networkarea_id == 0`）下自动创建一个直连 NetworkUnit**（`is_direct=true`）及其下游 AccessPoint，这是迁移脚本执行前必须已存在的前提条件，不是迁移脚本的产出物。
   - 代码交叉验证：`internal/backend/manager/workflowdef/syncdata/action_ensure_direct_networkunit.go`、`docs/operation/installation/default_direct_unit.md`。该动作幂等：默认区域下已存在任意直连单元就跳过，不会更新。

## 4. 迁移逻辑

### 4.1 按 Cloud 分组处理

1. nodeman 中每个 Host 同时记录 `bk_cloud_id`（归属 Cloud）和 `node_type`（AGENT / PAGENT / PROXY），据此推出该 Host 在 nodemgr 中应归属的 NetworkArea，以及它在拓扑中扮演的角色。
2. 对非直连 Cloud-A（`bk_cloud_id > 0`，绑定 AccessPoint-B）：
   1. 校验 Cloud-A 对应的 NetworkArea 已同步存在，否则报错跳过（见第 3 节前提 1）。
   2. 为 Cloud-A 创建一个非直连 NetworkUnit（`networkarea_id = A`，`is_direct = false`），ID 由接口返回，不需要迁移脚本指定。
   3. Cloud-A 下 `node_type=PROXY` 的 Host，assign 为该 NetworkUnit 的 Proxy；其上游地址来自 AccessPoint-B 迁移后落在默认直连单元下的那份 nodemgr AccessPoint。
   4. Cloud-A 下 `node_type=PAGENT` 的 Host，assign 为该 NetworkUnit 的 Agent；Agent 连接的是本单元内 Proxy 的服务地址（nodemgr 运行时逻辑，非迁移脚本配置项）。
3. 对直连 Cloud-0（`bk_cloud_id == 0`）：
   1. Cloud-0 自身绑定的 `ap_id` **不迁移**：nodeman 对 Cloud-0 的 `ap_id` 会被 **ZooKeeper 中的数据覆盖**（nodeman 运行时逻辑），这份配置不可信、不需要迁移。
   2. Cloud-0 下 `node_type=AGENT` 的 Host，直接 assign 到第 3 节前提 5 中已存在的 `defaultDirectUnit`；Agent 连接的是该单元的直连地址（`DirectEndpoints`，运维部署时已配置好，非本次迁移产生）。

### 4.2 AccessPoint 迁移范围与去重

1. 只迁移被非直连 Cloud（`bk_cloud_id > 0`）实际引用的 `ap_id`；Cloud-0 自身的 `ap_id` 按 4.1.3.1 不迁移。
2. **同一个 `ap_id` 被多个 Cloud 共用时，合并为一份 nodemgr AccessPoint，不重复创建**；这些 Cloud 对应的各个 NetworkUnit 的 `Links` 都指向这同一份 AccessPoint。
3. 构造 AccessPoint 的 `host:port` 时**只取 `outer_ip`**（taskserver/btfileserver/dataserver 三组记录均如此），这是 **nodeman 自身的既有逻辑**（不是 nodemgr 侧的新约束）；`inner_ip` 不使用。
4. 端口取自 `node_man_accesspoint.port_config`，三个 GSE 通道与字段的对应关系（详见第 6 节 `port_config` 子节的交叉验证）：
   - `taskserver` → nodemgr `cluster` 通道，端口取 `io_port`（28668）。
   - `btfileserver` → nodemgr `file` 通道，端口取 `file_topology_bind_port`（28930）。
   - `dataserver` → nodemgr `data` 通道，端口取 `data_port`（28625）。

### 4.3 Agent / Proxy assign 的同步/异步差异（代码交叉验证，非用户直接给出的事实，但不改变处理方式）

- **一次 assign 操作内的 Host 必须属于同一个 NetworkArea**，且必须与目标 NetworkUnit 的 `NetworkAreaID` 一致（`validateAgentAssignNetworkUnitHosts` 强校验，不一致直接报错）。迁移按 Cloud 分组 assign，天然满足这个约束。
- Agent 的 assign（`AssignAgentNetworkUnit`）是**同步的纯数据更新**：校验通过后直接写 `host.Dynamic.NetworkUnitID`，同步返回成功/失败明细，没有编排动作。
- Proxy 的 assign（`assign_proxy_unit` workflow）是**异步工作流**，包含三个顺序 action：`AssignProxyInfo → UpdateHost → InstallProxyPlugins`。其中 `InstallProxyPlugins` 会对目标 Proxy 主机**真实执行插件安装/下发**（而不仅是写库），参数还包括 `RelayCallbackPort`、`RelayDownloadPort`、`ProxyTags` 等运行期配置。
- **本次迁移的处理方式（已确认）：** 所有写操作统一走 nodemgr 业务 API，不额外设计"轻量写入"方式。Proxy 迁移走标准 `assign_proxy_unit` workflow，接受其对目标 Proxy 主机真实下发/安装插件的副作用；脚本需要处理该 workflow 的异步完成、重试与失败态。Agent 走同步的 `AssignAgentNetworkUnit` API。NetworkUnit / AccessPoint 的创建同样走 API，不操作数据库。

### 4.4 幂等与重跑策略（已确认）

迁移脚本按 API 查询现状来判断是否需要创建/assign，不依赖任何持久化的 nodeman↔nodemgr 映射表（与第 7 节实现约束第 2 条一致）。重跑时的三条判断边界：

1. **NetworkUnit 去重：** 若目标 NetworkArea 下已经存在一个非直连 NetworkUnit，则不新建，直接复用这个已有的 NetworkUnit 继续后续的 AccessPoint Link 与 Host assign。
2. **AccessPoint 去重：** 若 `defaultDirectUnit` 下已经存在一个 AccessPoint，其配置（`cluster`/`file`/`data` 三组 `host:port`）与本次要创建的完全一致，则不新建，直接复用这个已有的 AccessPoint。
3. **Host assign 去重：** 若某台 Host 已经有 NetworkUnit 归属（`host.Dynamic.NetworkUnitID` 不为 `-1`），则跳过该 Host 的 assign 调用，不重复 assign。

## 5. 异常情况（跳过 + 汇总，不自动处理，交由用户决断）

1. 若 `node_man_host.install_channel_id` 不为 `NULL`，说明该节点通过特殊安装通道安装，**无法迁移**，跳过并汇总。
2. 若默认区域 Cloud-0（`bk_cloud_id==0`）下的 Host，`node_type` 为 `PROXY` 或 `PAGENT`，说明存在特殊代理逻辑，**无法自动迁移**，跳过并汇总。
3. 若 `node_man_installchannel` 表中存在某个 `bk_cloud_id`，该 Cloud **暂不处理**，跳过并汇总。
4. 若 `node_man_host.ap_id` 与其所属 Cloud 的 `node_man_cloud.ap_id` 不一致：**该 Host 不主动处理，跳过并纳入汇总**，不默认按 Cloud 级 `ap_id` 覆盖处理。
5. 若某个 Cloud 对应的 nodemgr NetworkArea 尚未同步完成：**该 Cloud 下全部数据本轮报错跳过**，提示"NetworkArea 未同步完成"，并纳入汇总（见第 3 节前提 1）。

## 6. nodeman 源表结构（用户提供）

### `node_man_cloud`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `bk_cloud_id` | int, PK | 管控区域 ID，对应 nodemgr `networkarea_id` |
| `bk_cloud_name` | varchar(45) | 名称 |
| `isp` | varchar(45) | 云服务商 |
| `ap_id` | int | 绑定的接入点 ID，外键指向 `node_man_accesspoint.id` |
| `is_visible` / `is_deleted` | tinyint(1) | 可见性 / 删除标记 |
| `gse_v1_ap_id` | int | GSE 1.0 接入点 ID（历史字段，预期与本次迁移无关） |

### `node_man_host`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `bk_host_id` | int, PK | 主机 ID，与 nodemgr Host 对齐的主键 |
| `bk_biz_id` | int | 业务 ID |
| `bk_cloud_id` | int | 归属管控区域 |
| `node_type` | varchar(16)，取值 `AGENT`/`PAGENT`/`PROXY` | 节点角色 |
| `ap_id` | int | 绑定接入点（主机级别，理论上应与所属 Cloud 的 `ap_id` 一致，不一致时见第 5 节异常情况 4） |
| `install_channel_id` | int, 可空 | 非空表示特殊安装通道，命中第 5 节异常情况 1 |
| `upstream_nodes` | json | 上游节点信息（具体结构待确认是否需要参考） |
| `inner_ip` / `outer_ip` / `inner_ipv6` / `outer_ipv6` | varchar | 主机网络地址 |
| 其余字段（`os_type`、`cpu_arch`、`bk_agent_id` 等） | - | 本次拓扑迁移预期不涉及，留待后续按需补充 |

### `node_man_accesspoint`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | int, PK, 自增 | 接入点 ID |
| `name` | varchar(255) | 名称 |
| `taskserver` / `btfileserver` / `dataserver` | json 数组，元素形如 `{"inner_ip","outer_ip","inner_ipv6","outer_ipv6"}` | GSE 三类服务器地址列表 |
| `zk_hosts` / `zk_account` / `zk_password` | - | ZooKeeper 相关配置，预期与本次迁移无关 |
| `package_inner_url` / `package_outer_url` | longtext | 安装包地址，预期与本次迁移无关 |
| `port_config` | json | 端口配置，结构见下方子节，用于补齐 taskserver/btfileserver/dataserver 的端口 |
| `is_enabled` / `is_default` / `status` | - | 接入点状态 |
| `gse_version` | varchar(32) | GSE 版本 |

#### `port_config` 结构（用户提供示例，已更新为最新取值）

```json
{
  "bt_port": 20020,
  "io_port": 28668,
  "data_port": 28625,
  "proc_port": 50000,
  "trunk_port": 48329,
  "bt_port_end": 60030,
  "tracker_port": 20030,
  "bt_port_start": 60020,
  "db_proxy_port": 58859,
  "file_svr_port": 28925,
  "api_server_port": 50002,
  "file_svr_port_v1": 58926,
  "agent_thrift_port": 48669,
  "btsvr_thrift_port": 58931,
  "data_prometheus_port": 29402,
  "file_metric_bind_port": 29404,
  "file_topology_bind_port": 28930
}
```

字段与三个 GSE 通道的对应关系（交叉核实 `pkg/deployconstant/node_deploy_constant.go` 得出，迁移脚本按此取值）。这批取值均为 nodemgr 自身部署使用的 V2 端口，与常量**逐字段精确相等**（不再是偏移量推断），证据链比此前更强：

| port_config 字段 | 值 | 对应 nodemgr 通道 | 交叉验证依据 |
| --- | --- | --- | --- |
| `io_port` | 28668 | `cluster`（信令通道，taskserver） | 与 `node_deploy_constant.go` 的 `nodeProxyBindPort = 28668` 精确相等 |
| `file_topology_bind_port` | 28930 | `file`（文件通道，btfileserver） | 与 `node_deploy_constant.go` 的 `nodeFileTopologyBindPort = 28930` 精确相等；字段名本身直接对应 `accesspoint.md` 所述"文件传输服务作为下游接入点时端口通常为 28930" |
| `data_port` | 28625 | `data`（数据通道，dataserver） | 与 `node_deploy_constant.go` 的 `nodeDataAgentBindPort = 28625` 精确相等 |
| `file_svr_port` | 28925 | 不用于 AccessPoint 迁移 | 与 `nodeFileAgentBindPort = 28925` 精确相等，这是"文件直连/agent 访问端口"，不是"下游接入点端口"，`accesspoint.md` 明确提醒二者需要区分 |
| `file_svr_port_v1` | 58926 | 不用于 AccessPoint 迁移 | GSE1.0/V1 的 agent 访问端口（对应 `nodeFileAgentBindPortV1 = 58925` 同组语义），非下游接入点端口 |
| `btsvr_thrift_port` | 58931 | 不用于 AccessPoint 迁移 | GSE1.0/V1 的文件 thrift 端口（对应 `nodeFileTopologyThriftBindPort = 58930` 同组语义），已被 V2 的 `file_topology_bind_port` 取代，不再用于本次迁移 |
| `data_prometheus_port` | 29402 | 不用于 AccessPoint 迁移 | 与 `nodeDataMetricExporterBindPort = 29402` 精确相等，是监控指标端口，不构成通道地址 |
| `file_metric_bind_port` | 29404 | 不用于 AccessPoint 迁移 | 与 `nodeFileMetricExporterBindPort = 29404` 精确相等，是监控指标端口，不构成通道地址 |
| `bt_port` / `bt_port_start` / `bt_port_end` / `tracker_port` | 20020 / 60020 / 60030 / 20030 | 不用于 AccessPoint 迁移 | BT 协议直传端口，与三类通道地址无关 |
| `agent_thrift_port` / `proc_port` / `api_server_port` / `trunk_port` / `db_proxy_port` | 48669 / 50000 / 50002 / 48329 / 58859 | 不用于 AccessPoint 迁移 | 分别是 taskserver 管理接口、进程管理、DB Proxy 等辅助端口，不构成三类通道地址 |

### `node_man_installchannel`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | int, PK, 自增 | 安装通道 ID |
| `bk_cloud_id` | int | 所属管控区域，命中则该 Cloud 整体暂不处理（第 5 节异常情况 3） |
| `jump_servers` / `upstream_servers` | json | 跳板机 / 上游信息 |
| `hidden` | tinyint(1) | 是否隐藏 |

## 7. 实现约束（已确认，供 README 与脚本设计阶段遵循）

1. **全部走 nodemgr 业务 API，不操作数据库。** NetworkUnit、AccessPoint 的创建，Agent/Proxy 的 assign，均调用 nodemgr 开放的业务接口完成。
2. **NetworkUnit / AccessPoint 的 ID 完全由 nodemgr 接口自动生成，脚本不指定、不需要与 nodeman 的 `bk_cloud_id` / `ap_id` 保持可追溯的持久化映射关系。** 脚本在一次迁移运行过程中仍需要在内存里记住"本次为某个 Cloud / `ap_id` 新建的 NetworkUnit / AccessPoint id"以便后续 assign 调用引用，但这只是运行期状态，不是需要落盘维护的映射表；重跑时改为**现查现判**（见 4.4 幂等与重跑策略），不依赖映射记录。
3. **NetworkArea 必须在迁移前已由 CMDB 同步完成；脚本不等待、不重试。** 若目标 Cloud 的 NetworkArea 尚未同步完成，直接报错并提示"NetworkArea 未同步完成"，该 Cloud 本轮跳过，纳入汇总（见第 5 节异常情况 5）。
4. **`defaultDirectUnit` 必须在迁移前已存在。** 这是运维侧的部署前提条件，不是迁移脚本的产出物；若不存在，Cloud-0 下 Agent 的 assign 无法进行。

## 8. 下一步

1. 产出同目录 `README.md` 操作手册（迁移步骤、前置条件、风险提示、回滚方式）。
2. 产出迁移脚本（导出 nodeman 数据 → 调用 nodemgr API 创建拓扑并 assign → 产出汇总报告）。