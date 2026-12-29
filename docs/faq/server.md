# Server 配置 FAQ

## 1. 如何开启 IPv4 + IPv6 双监听？

以 basicServer 为例，同时配置 `bindIP` 和 `bindIPV6`。

```yaml
basicServer:
  bindIP: 0.0.0.0
  bindIPV6: "::"
  port: 28100
```

`bindIP` 只控制 IPv4 listener，`bindIPV6` 只控制 IPv6 listener。默认不会启用 dual-stack；如果只配置其中一个，就只监听对应协议栈。

| 配置方式                        | 监听结果                |
| ------------------------------- | ----------------------- |
| 只配置 `bindIP`                 | 只监听 IPv4。           |
| 只配置 `bindIPV6`               | 只监听 IPv6。           |
| 同时配置 `bindIP` 和 `bindIPV6` | 同时监听 IPv4 和 IPv6。 |

检查监听状态：

```bash
ss -nultp | grep <process-name>
```

如果 `bindIPV6: "::1"` 启动失败，先确认系统启用了 IPv6 loopback：

```bash
ip -6 addr show lo
sysctl net.ipv6.conf.lo.disable_ipv6 net.ipv6.conf.all.disable_ipv6
```

## 2. 如何修改全局默认的 proxy filecache 目录？

这个问题对应的是 backend 配置里的 `gseDeployConfs[*].custom.proxyFileCacheDir`。

它的结构位置是：

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    custom:
      proxyFileCacheDir: "/data/bknm-proxy-cache/"
```

### 什么时候这个字段会生效？

当前代码里，这个字段只在 **proxy 节点** 场景下参与 fallback 注入：

- 节点角色必须是 `proxy`
- 没有在安装的请求里提供自定义的对应配置
- 当前配置策略里还没有显式覆盖 `fileCacheDirs`

如果这些条件同时满足，backend 会把 `proxyFileCacheDir` 注入到节点部署配置里。

### 一个可直接参考的 demo

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/linux/install.sh"
    custom:
      proxyFileCacheDir: "/data/bknm-proxy-cache/"
```

- 你要改的是 backend 的配置项中 `gseDeployConfs[*].custom.proxyFileCacheDir`
- 由于只有 linux 才会存在 proxy , 所以只需要配置 linux 的 `gseDeployConfs` 条目即可
- 如果你的配置策略已经显式下发了 `fileCacheDirs`，这里的 fallback 不会覆盖它

## 3. 如何修改插件所需的 hostid 路径？

这个问题对应的是 backend 配置里的 `gseDeployConfs[*].pluginCustom.hostIDPath`。

它的结构位置是：

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    pluginCustom:
      hostIDPath: "/var/lib/bknm_custom/host/hostid"
```

### 一个可直接参考的 demo

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/linux/install.sh"
    pluginCustom:
      hostIDPath: "/var/lib/bknm_custom/host/hostid"
```

在此处没有提供默认值的情况下，backend 会在渲染插件配置文件时根据下述规则生成一个默认值：

- Linux / Unix 风格默认值：`/var/lib/<env>/host/hostid`
- Windows 风格默认值：`C:\<env>\data\host\hostid`

这里的 `<env>` 来自 `pkg/system.GetEnv()`。

### 如何选择由谁推送 hostid？

安装 Agent 后，hostid 文件默认由配置平台（CMDB）推送。可以通过 `gseDeployConfs[*].pluginCustom.hostIDPushMode` 改为由节点管理自行推送：

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    pluginCustom:
      hostIDPushMode: "self" # cmdb（默认，留空等同 cmdb）或 self
```

- `cmdb`：由配置平台推送，内容由配置平台生成。
- `self`：节点管理生成 hostid 并通过 GSE 推送到上面的 `hostIDPath`，内容只包含节点管理自己能确定的字段（主机 ID、管控区域 ID、第一个内网 IP、Agent ID、寻址方式、租户 ID），不含业务拓扑关联和进程信息。
  - `self` 模式只在安装流程中推送一次，之后主机在配置平台上的变化（如业务拓扑、进程调整）不会再同步到 hostid 文件，也不承诺 `cmdb` 模式下配置平台的周期性同步能力。
- 取值非法时 backend 启动失败。

## 4. 如何修改兼容性安装（插件 V2）的运行目录和数据目录？

这个问题对应的是 backend 配置里的 `gseDeployConfs[*].pluginCustom.v2RunDir` 和 `gseDeployConfs[*].pluginCustom.v2DataDir`。

它的结构位置是：

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    pluginCustom:
      v2RunDir: "/data/bknm-plugin-v2/run"
      v2DataDir: "/data/bknm-plugin-v2/data"
```

### 什么时候生效？

只有插件开启兼容性安装时才会生效。插件安装或升级请求命中兼容性策略（或节点安装携带兼容性安装选项）后，部署参数会带上 `EnableCompatibilityMode=true`，backend 会额外触发 `ensure_plugin_v2` 流程，只有该流程在注入插件 V2 基础运行时时读取这两个字段。

普通安装（插件 V3）不读取这两个字段。运行目录为 `<baseDeployDir>/<env>/plugin/<plugin_group>/<plugin_name>/run`，数据目录默认为同级的 `data`，可通过 `v3DataDir` 修改。

### 配置的是最终目录，不是父目录

留空时，兼容性安装使用 `<baseDeployDir>/<env>/plugins/run` 和 `.../data`（Windows 为 `<baseDeployDir>\<env>\plugins\run` 和 `...\data`）。

填入非空值后：

- 该值作为最终目录直接使用，不会再追加 `<env>`、`plugins` 等层级
- 不再受 `baseDeployDir`、`PluginRuntime.BaseDeployDir` 等部署目录配置影响

同一 `generation` + `osType` 下，兼容性安装默认共用运行目录和数据目录。运行目录中的 pid 文件按插件包名区分（`<plugin_pkg_name>.pid`）。共用数据目录时，需要确认插件不会写入同名文件。

### 如何只让指定插件复用 V2 数据？

建议保持 V2 和 V3 数据目录分离。通用的 `v2DataDir` 和 `v3DataDir` 指向同一目录，可能导致 `bkmonitorbeat` 等插件安装失败。仅为需要复用数据的插件设置 `pluginOverrides`，键为**插件名**（`PluginName`），不是插件包名（`PluginPkgName`）。

下面的配置中，只有 `example_plugin` 的 V3 安装复用 V2 数据目录。其他 V3 插件仍使用各自的 `<pluginHome>/data`。

```yaml
pluginCustom:
  v2DataDir: /data/bknm-plugin-v2/data
  v3DataDir: ""
  pluginOverrides:
    example_plugin:
      v3DataDir: /data/bknm-plugin-v2/data
```

### 优先级

`pluginOverrides` 只支持 `v2DataDir` 和 `v3DataDir`。两个字段分别取值，未配置或留空时依次回退。非空值须填写目标主机上的绝对路径。

| 配置项      | 优先级（从高到低）                                                                                                    |
| ----------- | --------------------------------------------------------------------------------------------------------------------- |
| `v2RunDir`  | `pluginCustom.v2RunDir` ＞ `<baseDeployDir>/<env>/plugins/run`                                                        |
| `v2DataDir` | `pluginCustom.pluginOverrides.<插件名>.v2DataDir` ＞ `pluginCustom.v2DataDir` ＞ `<baseDeployDir>/<env>/plugins/data` |
| `v3DataDir` | `pluginCustom.pluginOverrides.<插件名>.v3DataDir` ＞ `pluginCustom.v3DataDir` ＞ `<pluginHome>/data`                  |
| `logDir`    | 网络单元 `PluginRuntime.LogDir` ＞ 非空的 `pluginCustom.logDir` ＞ 内置默认日志目录                                   |

表中的 `logDir` 优先级仅适用于 V3。兼容性安装的日志目录取自节点部署配置，配置 `pluginCustom.logDir` 不会改变兼容性安装的日志路径。

### 一个可直接参考的 demo

```yaml
gseDeployConfs:
  - generation: 2
    osType: linux
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/linux/install.sh"
    pluginCustom:
      v2RunDir: "/data/bknm-plugin-v2/run"
      v2DataDir: "/data/bknm-plugin-v2/data"
```

是否安装插件 V2 仍由兼容性策略决定。修改配置并重启 Backend 后，新配置在后续部署时生效，不会自动迁移已部署插件的数据。

## 5. 如何做到项目无损升级？

这个问题主要对应 Helm 的 `updateStrategy` 和 Pod 的 `terminationGracePeriodSeconds` 设置。

`updateStrategy` 的结构位置是：

```yaml
updateStrategy:
  type: RollingUpdate
  rollingUpdate:
    maxUnavailable: 1
    maxSurge: 1
```

### 什么时候这个配置会生效？

当前 Helm 模板会把 `.Values.updateStrategy` 渲染到 `backend`、`application` 和 `file` 三类 Server 的 Deployment `strategy` 中。

当 `updateStrategy.type` 为 `RollingUpdate` 时，Kubernetes 会在升级时滚动替换 Pod：

- 先创建新的 Pod，并按 `maxSurge` 控制额外可创建的 Pod 数量
- 再停止旧的 Pod，并按 `maxUnavailable` 控制升级期间允许不可用的 Pod 数量

### 还需要配合什么？

`RollingUpdate` 只负责控制 Pod 的替换顺序。要做到无损升级，还需要给旧 Pod 留出足够的退出时间：

```yaml
terminationGracePeriodSeconds: 120
```

这个值可以使用全局配置，也可以在 `backend`、`application`、`file` 各模块下单独覆盖。它需要和 [Server Graceful Shutdown](../concepts/server/graceful_shutdown.md) 配合使用，确保旧 Pod 收到退出信号后不再接收新流量，并在宽限期内处理完已有请求或任务。
