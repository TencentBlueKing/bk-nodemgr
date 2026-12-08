# 标准插件v3文件结构与规范

## 目录结构

```shell
{{plugin_name}}-{{plugin_version}}.tgz
.
└──{{plugin_name}}
    ├── plugins_{{os_type}}_{{arch}}
    │   ├── definition.yaml
    │   ├── etc
    │   ├── bin
    │   │   └── {{plugin_name}}
    │   └── templates
    │       └── {{plugin_template_name}}.template
    │
    └── project.yaml
```

## 说明

- {{plugin_name}}-{{plugin_version}}.tgz：插件包压缩文件，命名规范为`插件名称-插件版本号.tgz`。
- `plugins_{{os_type}}_{{arch}}`：插件包目录，命名规范为该目录下插件支持的操作系统和系统架构，目录内包含插件的定义文件、可执行文件和配置模板文件。
  - `definition.yaml`：插件定义文件，描述插件的可定义变量信息、模板文件信息与插件控制信息。
  - `bin`：存放插件的可执行文件目录。
    - `{{plugin_name}}`：插件的主可执行文件，windows下需加上`.exe`后缀。
  - `etc`：存放插件配置文件目录。
  - `templates`：存放插件配置模板文件目录。
    - `{{plugin_template_name}}.conf.template`：插件的配置模板文件，使用Go模板语法编写，后缀强制为`.template`。
- `project.yaml`：插件项目文件，描述插件的基本信息。

## nodemgr渲染模板的变量

在插件配置模板文件中，可以使用以下变量进行渲染：

> 主配置固定下发到 `<PluginHomeDir>/etc/<name>`，子配置固定下发到 `<PluginHomeDir>/etc/<plugin_name>/<name>`。
>
> `name` 表示生成文件名；`filePath` 表示相对于插件部署目录 `PluginHomeDir` 的放置目录，不包含文件名。
>
> 导入时，`filePath` 可选：缺省或为空值（`filePath:` / `filePath: ""`）时由 NodeMgr 填入固定目录，主配置为 `etc`，子配置为 `etc/<plugin_name>`；如果提供了但不是该固定目录，导入会被拒绝。
>
> V3 模板通过 `.PluginInfo.SubConfigPath` 获取子配置绝对目录；渲染、下发和删除均使用这一固定目录。

```yaml
PluginInfo:
  Name: 插件的二进制文件名称, 与project.yaml文件中的name字段一致
  LogPath: 插件日志路径
  DataPath: 插件数据路径
  PidPath: 插件PID文件路径
  SetupPath: 插件安装路径
  ConfigPath: 插件主配置目录，即 <PluginHomeDir>/etc
  SubConfigPath: 插件子配置目录，即 <PluginHomeDir>/etc/<plugin_name>
  HostIDPath: 主机ID文件路径
  PluginIPC: PluginIPC路径，windows为端口号，linux为文件路径
  DataIPC: DataIPC路径，windows为端口号，linux为文件路径
  AgentDir: Agent安装路径
  GroupID: 插件所属的Group ID
  IsMultiTenant: 是否为多租户插件，true或false
  BindIP: 插件监听的绑定IP
  BindPort: 插件监听的绑定端口
  PortRange: 插件监听的端口范围
  StartCmd: 插件启动命令
  StopCmd: 插件停止命令
  RestartCmd: 插件重启命令
  ReloadCmd: 插件重载命令
  KillCmd: 插件强制停止命令
  VersionCmd: 插件版本查询命令
  HealthCmd: 插件健康检查命令
  DebugCmd: 插件调试命令
  ProcessName: 插件进程名称
  OS: 插件运行的操作系统类型
NodeInfo:
  HostID: 主机ID
  TenantID: 租户ID
  Static:
    BizID: 业务ID
    NetworkAreaID: 管控区域ID
    InnerIPList: 内网IP列表
    InnerIPV6List: 内网IPv6列表
    OuterIPList: 外网IP列表
    OuterIPV6List: 外网IPv6列表
    Mac: MAC地址
    Addressing: 寻址方式
    OSType: 操作系统类型
    OSTypeCCID: 操作系统类型(CMDB中存储的操作系统类型ID)
    Arch: 操作系统架构
    CPUNum: CPU核数
    MemCap: 内存容量
    HostName: 主机名称
    DeptName: 部门名称
    Operator: 操作人
    ZoneID: 所属可用区ID（来源于CMDB bk_idc_area_id）
    CityID: 所属城市ID
    BizName: 业务名称
    NetworkAreaName: 管控区域名称
    Topo: 主机所属的集群/模块拓扑列表，每项含 SetID（集群ID）与 ModuleID（模块ID）
  Dynamic:
    AgentID: 获取自GSE Agent的实际Agent ID
    AdvertiseIP: 节点使用的实际网卡的IP
    AdvertiseIPV6: 节点使用的实际网卡的IPv6
    ExportIP: 节点的出口IPv4地址
    ExportIPV6: 节点的出口IPv6地址
    NetworkUnitID: 管控单元ID
    NodeOsType: 节点操作系统类型
    NodeCPUArch: 节点CPU架构
    NodeVersion: 节点Agent的版本
    NodeRole: 节点角色，如agent、proxy等
    NodeGeneration: 节点Agent的版本代数, 1对应1.x版本的Agent, 2对应2.x版本的Agent
    NodeStatus: 节点状态
    LoginUser: 登录用户
    LoginIP: 登录IP
    LoginMode: 登录认证方式
    RelayDownloadPort: relay的下载端口
    RelayCallbackPort: relay的回调端口
    ProxyClusterPort: Proxy的gse_agent监听的端口
    ProxyFilePort: Proxy的gse_file_proxy监听的端口
    ProxyDataPort: Proxy的gse_data_proxy监听的端口
    ProxyAccessDisabled: 此节点是否建立新的代理访问连接
    ProxyInstallOriginUnitID: 代理安装时所在的管控单元ID
    ProxyTags: Proxy节点的标签列表
ScopeInfo:
  TopoRelations: 部署目标命中的 scope 拓扑节点列表，每项含 TopoObjID（拓扑对象类型，如 biz/set/module）与 TopoInstID（拓扑实例ID）；主机/服务实例粒度部署时为空列表，其身份信息见 NodeInfo/ServiceInfo
ServiceInfo:
  # 服务实例粒度部署时提供；主机粒度部署时为 null，模板可据此判空
  ID: 服务实例ID
  Name: 服务实例名称
  Labels: 服务实例标签
  BizID: 业务ID
  HostID: 主机ID
  ModuleID: 模块ID
  ServiceTemplateID: 服务模板ID
  ServiceCategoryID: 服务分类ID
ServiceProcessInfo:
  # 进程信息列表：服务实例粒度部署时为服务实例进程；主机粒度部署时为主机进程（额外含 ServiceInstanceID/HostID/ProcessTemplateID），仅当配置模板引用 ServiceProcessInfo 时才查询填充；按 ProcessName 排序，模板可用 range 迭代
  # 每个进程对象的字段如下：
  - AutoStart: 是否自动启动
    BizID: 业务ID
    FuncName: 进程功能名称
    ProcessID: 进程ID
    ProcessName: 进程名称
    StartParamRegex: 启动参数正则
    SupplierAccount: 供应商账号
    CreateTime: 创建时间
    LastTime: 最后更新时间
    Description: 描述
    FaceStopCmd: 强制停止命令
    PidFile: PID文件路径
    Priority: 优先级
    ProcNum: 进程数量
    ReloadCmd: 重载命令
    RestartCmd: 重启命令
    StartCmd: 启动命令
    StopCmd: 停止命令
    Timeout: 超时时间
    User: 运行用户
    WorkPath: 工作目录
    CreateAt: 创建时间（CMDB）
    CreateBy: 创建人
    UpdateAt: 更新时间（CMDB）
    UpdateBy: 更新人
    BindInfo: 绑定信息列表，每项含 Enable/IP/Port/Protocol/TemplateRowID
    ServiceInstanceID: 所属服务实例ID（主机粒度进程提供）
    HostID: 所属主机ID（主机粒度进程提供）
    ProcessTemplateID: 进程模板ID（主机粒度进程提供）
CustomContext:
  # 自定义变量，安装时由用户在请求参数中提供，请规范使用驼峰命名法定义变量名称
  # variables的配置内容也会出现在这里
```

## 示例

以`bk-nodemgr-relay`插件为例，插件包结构如下：

```shell
bk-nodemgr-relay-1.0.0.tgz
.
└─bk-nodemgr-relay
    ├── plugins_linux_x86_64
    │     ├── definition.yaml
    │     ├── etc
    │     ├── bin
    │     │     └── bk-nodemgr-relay
    │     └── templates
    │         └── bk-nodemgr-relay.template
    └── project.yaml
```

`project.yaml`文件内容如下：

```yaml
title: bk-nodemgr-relay
version: 1.0.0
description: 蓝鲸节点管理中继模块
descriptionEn: BlueKing Node Management Relay Module
scenario: 蓝鲸节点管理中继模块，用于节点管理在多级 proxy 场景下的对 agent 的操作命令转发
scenarioEn: BlueKing Node Management Relay Module, used for forwarding operation commands to agents in multi-level proxy scenarios in node management
launchNode: proxy
templateRenderer: go-template
installCpuLimit: 0.5
legacyConflict: false
installDiskIoLimit: 2
```

- name：插件名称
- version：插件版本
- description：插件描述信息
- descriptionEn：插件英文描述信息
- scenario：插件使用场景描述
- scenarioEn：插件使用场景英文描述
- launchNode：插件启动节点类型, 支持 proxy（Proxy节点）、agent（Agent节点）、all（所有节点）
- templateRenderer：配置模板渲染器类型, 支持 go-template（Go模板，推荐）、 jinja2（Jinja2模板，不推荐）
- installCpuLimit：V3 插件安装和升级时，installer 处理 tgz 包的 CPU 限制比例。取值范围为 0 到 1；未配置、0 或 1 表示不限速，只有 0 到 1 之间的值会注入 installer 的 `--cpu-limit` 参数。该配置只影响 installer 包处理阶段，不影响插件运行时 CPU 限制。
- installDiskIoLimit：V3 插件安装和升级时，installer 处理 tgz 包的读写速率限制，单位 MB/s，支持小数。未配置或 0 表示不限速，大于 0 的值会注入 installer 的 `--diskio-limit` 参数。该配置是尽力而为的限制，只影响 installer 包处理阶段，不影响插件运行时的磁盘使用。
- legacyConflict：插件 Install API 的旧版冲突声明，bool 类型，可选，缺省为 `false`。设为 `true` 时，仅支持当前系统部署。

> **legacyConflict 注意事项**
>
> 以下兼容判定与 V2 ensure 过滤适用于插件 Install API（`POST /api/v3/plugin/install`），不覆盖节点预置、部署策略、升级或调试入口的兼容判定。
>
> - `true` 优先于全局兼容策略，即使插件命中 `enabled_plugins` 等兼容列表，也不会启用兼容模式或启动 V2 ensure 部署。
> - 安装前会检查 `nodeman` 旧版运行空间中的同名插件实例；旧实例仍在运行或状态查询失败时，部署会被阻断。旧实例运行时，需先自行停止并确认其不再运行。
> - 该字段不会自动停止旧实例，也不是持续锁：不会持续监控或阻止旧实例在检查后再次启动。
> - `false` 或未配置时仍按原有兼容规则处理，并不强制使用 `nodeman`。

> **注意**
> 配置模板渲染器请选择 go-template，因为 jinja2 模板渲染器已不推荐使用，未来版本可能会移除对 jinja2 模板的支持
> go-template后续会提供更多的功能和优化。

> **installCpuLimit 注意事项**
> `installCpuLimit` 只对 V3 插件包生效，V2 插件包会忽略该字段。负数、大于 1 或非数值类型会在插件包导入时被拒绝。
>
> **installDiskIoLimit 注意事项**
> `installDiskIoLimit` 只对 V3 插件包生效，V2 插件包会忽略该字段。负数或非数值类型会在插件包导入时被拒绝。

`definition.yaml`文件内容如下：

```yaml
configTemplates:
  - name: bk-nodemgr-relay.conf
    isMainConfig: true
    filePath: etc
    sourcePath: templates/bk-nodemgr-relay.conf.template
    variables:
      - title: Log
        type: object
        default:
        required: false
        description: 日志配置
        descriptionEn: Log Configuration
        properties:
          - title: LogDir
            type: string
            default: ""
            required: false
            description: 日志目录
            descriptionEn: Log Directory
            properties:
          - title: LogLevel
            type: string
            default: INFO
            required: false
            description: 日志级别
            descriptionEn: Log Level
            properties:
          - title: LogMaxSizeMB
            type: number
            default: 100
            required: false
            description: 日志文件最大大小（MB）
            descriptionEn: Log Max Size (MB)
            properties:
          - title: LogMaxNum
            type: number
            default: 7
            required: false
            description: 最大日志文件数量
            descriptionEn: Log Max File Number
            properties:
          - title: LogToStderr
            type: bool
            default: false
            required: false
            description: 是否将日志输出到标准错误
            descriptionEn: Whether to output logs to standard error
            properties:
          - title: LogAlsoToStderr
            type: bool
            default: false
            required: false
            description: 是否同时将日志输出到标准错误
            descriptionEn: Whether to also output logs to standard error
            properties:
      - title: InfoServer
        type: object
        default:
        required: false
        description: 信息服务器信息
        descriptionEn: Info Server Information
        properties:
          - title: Port
            type: number
            default: 28300
            required: false
            description: 绑定端口
            descriptionEn: Bind Port
            properties:
      - title: AdminServer
        type: object
        default:
        required: false
        description: 管理服务器信息
        descriptionEn: Admin Server Information
        properties:
          - title: Port
            type: number
            default: 28301
            required: false
            description: 绑定端口
            descriptionEn: Bind Port
            properties:
      - title: WorkspaceFileGroupFullPath
        type: string
        default: /tmp/bknm/
        required: false
        description: 文件分发工作空间路径
        descriptionEn: File Distribution Workspace Path
        properties:
control:
  start: "./start.sh bk-nodemgr-relay"
  stop: "./stop.sh bk-nodemgr-relay"
  restart: "./restart.sh bk-nodemgr-relay"
  reload: "./reload.sh bk-nodemgr-relay"
  debug: "./debug.sh bk-nodemgr-relay"
  version: "./bk-nodemgr-relay -v"
bindAddressAllocated:
  enable: true
  bindIP: 0.0.0.0
  bindPortAvailableRange: 10000,28300-28399
```

> **注意**
> 配置模板必须提供至少一份主配置文件模板，允许提供多份主配置文件模板，模板必须为yaml格式
> control中必须提供start、stop、restart、reload和version命令，其他命令可选

- configTemplates：插件配置模板列表，描述插件支持的配置模板信息。
  - name：生成的配置文件名称
  - filePath：生成文件相对于 `PluginHomeDir` 的放置目录，不包含文件名；可选，缺省或为空值时由 Node Manager 填入 `etc`（主配置）或 `etc/<plugin_name>`（子配置），提供了则必须等于该目录，否则拒绝导入
  - isMainConfig：是否为主配置文件, 支持 true（是）、 false（否）；可配置多个主配置文件，名称需唯一
  - sourcePath：配置模板文件在插件包中的相对路径, 相对于插件包内的`plugins_{{os_type}}_{{arch}}`目录, 以`/`分隔符分隔
  - variables：提供给页面配置的变量列表
    - title：变量名称
    - type：变量类型，支持 string（字符串）、 number（数字）、 bool（布尔值）、 object（对象）、 array（数组）
    - default：变量默认值
    - required：变量是否必填，支持 true（是）、 false（否）
    - description：变量描述信息
    - descriptionEn：变量英文描述信息
    - properties: 该变量的子配置，仅支持type为 object 和 array 配置，结构与variables一致，array的子配置仅允许存在一个，用于描述数组元素的类型，即数组内元素均为同一类型

- control：插件控制信息，描述插件的启动、停止、重启、热加载、调试启动和版本查询命令。
  - start：插件启动命令
  - stop：插件停止命令
  - restart：插件重启命令
  - reload：插件热加载命令
  - debug：插件调试启动命令，可选；命令按插件包内 `bin` 目录下的相对路径解析，适合直接前台运行插件进程，供后台调试编排使用
  - version：插件版本查询命令
  - health：插件健康检查命令
  - kill： 插件强制停止命令
