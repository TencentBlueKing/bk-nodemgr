## spec

spec 定义了期望的最终状态，用于指定目标最终应达到的状态。

策略级状态方向参见 [ensure_absent](ensure_absent.md)。

### specify_plugin

指定插件版本，确保目标主机上安装指定名称和版本的插件。如果插件不存在则安装，版本不匹配则升级。

### specify_plugin_sub_config

指定插件子配置，用于更新已安装插件的配置文件内容。仅更新配置，不涉及插件版本的安装或升级。

### specify_plugin_sub_config_template

指定插件子配置模板，用于按配置模板为已安装插件生成 deploy-policy 管理的子配置文件。仅更新配置，不涉及插件版本的安装或升级。

对每一个 scope target，系统都应按 `plugin_name` 和 template item 声明缺失的子配置文件。配置文件名称根据模板名和部署策略 ID 自动生成：`{base_name}_deploy_{deploy_policy_id}{ext}`。后续 apply sub config workflow 仍要求目标侧已有可操作的 `plugin_name` 插件。

该 spec 表达的是 `scope targets × template items` 的声明式期望状态：期望存在但实际不存在时创建，已存在时不重复创建。`plugin_name` 表示被声明配置的已安装插件；它不是插件安装声明。

### specify_plugin_pkg

指定插件包版本，确保目标主机/服务实例上安装指定插件包名称和版本的插件。插件名称会根据部署策略 ID 和模块 ID 自动生成。如果插件不存在则安装，版本不匹配则升级。

### specify_plugin_pkg_sub_config

指定插件包子配置，用于更新已安装插件包的配置文件内容。仅更新配置，不涉及插件包版本的安装或升级。插件名称会根据部署策略 ID 和模块 ID 自动生成。

### project_plugin_pkg_to_hosts

投射插件包实例到指定承载主机。scope 计算出的目标主机/服务实例只作为 remote target，用于派生插件实例身份；插件进程实际运行在 spec 参数 `placement_host_ids` 指定的承载主机上。

对每一个 scope remote target 和每一个 `placement_host_id`，系统都应确保承载主机上存在一个对应插件进程。插件名称根据插件包名、部署策略 ID、remote target 的模块 ID 和 remote target 的主机 ID 自动生成：`{plugin_pkg_name}_{deploy_policy_id}_{remote_module_id}_{remote_host_id}`。当 remote target 是主机粒度时，`remote_module_id` 保持现有 scope target 的零值语义，即 `0`。

该 spec 表达的是 `scope remote targets × placement_host_ids` 的声明式期望状态：期望存在但实际不存在时安装，版本不匹配时升级，实际存在但不再属于期望集合时卸载。`placement_host_ids` 是承载位置，不是第二套 scope，也不表达调度、分片、主备角色或按主机差异化配置。

#### 对象角色

| 对象                  | 作用                                        |
| --------------------- | ------------------------------------------- |
| `scope remote target` | 派生插件实例身份                            |
| `placement_host_id`   | 指定插件进程运行的承载主机                  |
| 期望集合              | `scope remote targets × placement_host_ids` |

#### 收敛规则

| 条件                         | 收敛动作 |
| ---------------------------- | -------- |
| 期望插件进程不存在           | 安装     |
| 期望插件进程存在但版本不一致 | 升级     |
| 期望插件进程存在且版本一致   | 不操作   |
| 运行中插件进程不属于期望集合 | 卸载     |

#### 决策树

```mermaid
graph TD
    Root["project_plugin_pkg_to_hosts"]
    Root --> Expected["属于期望集合"]
    Root --> Stale["不属于期望集合"]
    Expected --> Missing["插件进程不存在"]
    Expected --> Exists["插件进程已存在"]
    Exists --> Drift["版本不一致"]
    Exists --> Match["版本一致"]
    Missing --> Install["安装"]
    Drift --> Upgrade["升级"]
    Match --> Noop["不操作"]
    Stale --> Uninstall["卸载"]
```

#### 边界说明

- `scope remote target` 只用于派生插件实例身份，不表示插件进程运行位置。
- `placement_host_id` 只表示承载主机，不改变 remote target 的身份。
- 插件名称仍按 `{plugin_pkg_name}_{deploy_policy_id}_{remote_module_id}_{remote_host_id}` 生成。
- 当 remote target 是主机粒度时，`remote_module_id` 使用 `0`。

### specify_plugin_pkg_and_apply_sub_config

组合声明源插件包实例及目标插件子配置。源参数 `plugin_pkg_name`、`version`、`custom_config_context` 与 `specify_plugin_pkg` 相同，保持平铺；必填的 `apply_plugin_sub_config` 描述接收子配置的已安装插件，不改变旧 spec 的语义。

### project_plugin_pkg_to_hosts_and_apply_sub_config

组合声明投射到承载主机的源插件包实例及目标插件子配置。源参数与 `project_plugin_pkg_to_hosts` 相同，包含平铺的 `plugin_pkg_name`、`version`、`custom_config_context`、`placement_host_ids`；必填的 `apply_plugin_sub_config` 描述接收子配置的已安装插件。

#### apply_plugin_sub_config

两个组合 spec 共用以下嵌套参数：

| 字段                                  | 含义                                                                             |
| ------------------------------------- | -------------------------------------------------------------------------------- |
| `plugin_name`                         | 接收子配置的已安装插件名称，必填；不是源插件实例名称                             |
| `config_files_detail`                 | 非空子配置模板列表；`template_name` 不得重复，且 `is_main_config` 必须为 `false` |
| `custom_config_context`               | 目标子配置模板的自定义渲染上下文，与源插件包的上下文分别声明                     |
| `plugin_info_field_mapping.bind_ip`   | 目标子配置渲染上下文中接收源插件 BindIP 的字段名；空字符串表示不映射             |
| `plugin_info_field_mapping.bind_port` | 目标子配置渲染上下文中接收源插件 BindPort 的字段名；空字符串表示不映射           |

每个源目标、每个模板生成一份子配置。目标插件位于源插件的实际执行主机上，必须已经存在；组合 spec 不负责安装或升级该目标插件。源声明和目标子配置属于同一个组合声明，调用方不提供独立的 `set` 参数，也不需要拼接源插件实例名。

源插件不存在时先安装，版本不一致时先升级；源主配置参数变化时仅更新主配置。目标子配置缺失、参数或绑定地址变化时，更新目标配置，不重新安装源插件。源和配置声明未变化时，按目标插件当前版本的模板及实际渲染上下文重新渲染，并比较最终内容和路径；同名模板内容变化也会更新原配置。绑定地址在源部署完成后按准确的主机和插件实例读取；声明映射的地址不可用时，流程失败，不使用其他实例或空地址兜底。

配置 `set` 为 `deploy_policy_{deploy_policy_id}_composite`。配置名称按 `{template_base}_{set}_{spec_type}_{spec_index}_{source_module_id}_{source_host_id}{ext}` 自动生成；`spec_index` 是策略内固定的 spec 位置，不支持随意重排。绑定端口和任务 ID 不参与配置身份，因此地址变化仍更新同一份配置。普通部署的配置写入 scope 目标所在主机，投射部署的配置写入每个承载主机。

源目标、模板、承载主机或组合 spec 移除后，仅清理不再需要的归属配置。同一执行批次内，同一主机的组合配置变更串行处理。显式执行 `ensure_absent` 时，先清理配置并等待生效，再卸载源插件；任一清理失败则不继续卸载。删除策略本身是否触发卸载仍遵循现有规则。

### project_plugin_config_template_to_hosts

投射配置模板到指定插件所在主机。scope 计算出的目标主机/服务实例作为 source target，用于派生配置文件身份；配置文件实际声明到已存在的 `plugin_name` 对应插件进程所在主机上。该 spec 只管理配置文件，不安装插件、不升级插件，也不选择插件包或插件版本。

对每一个 scope source target，系统都应为每一个通过 `plugin_name` 反向定位到的插件进程声明一个对应的子配置文件。配置文件来自同一个配置模板，且配置文件名称根据配置模板名、部署策略 ID、source target 的模块 ID 和 source target 的主机 ID 自动生成：`{base_name}_deploy_{deploy_policy_id}_{source_module_id}_{source_host_id}{ext}`。当 source target 是主机粒度时，`source_module_id` 保持现有 scope target 的零值语义，即 `0`。

该 spec 表达的是 `scope source targets × plugin_name matched hosts` 的声明式期望状态：期望存在但实际不存在时创建，实际存在但不再属于期望集合时删除。`plugin_name` 同时表示被声明配置的插件，以及用于反向定位配置承载主机的条件；它不是插件安装声明。
