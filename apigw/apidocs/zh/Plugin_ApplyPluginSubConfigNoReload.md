### 描述

- 该接口提供版本：v3.0.1-alpha.129+。
- 该接口所需权限：system_access（系统访问）、plugin_operate（操作插件）。
- 该接口功能描述：批量为指定主机下发插件子配置，不校验进程状态，也不重载或启动插件进程；目标子配置目录不存在时由 GSE 自动创建。

### URL

POST /api/v3/plugin/apply_subconfig_no_reload

### 输入参数

| 参数名称 | 参数类型     | 必选 | 描述                                     |
| -------- | ------------ | ---- | ---------------------------------------- |
| plugin   | object array | 是   | 待下发子配置的插件列表，至少包含一个元素 |

#### plugin[n]

| 参数名称              | 参数类型     | 必选 | 描述                                                                 |
| --------------------- | ------------ | ---- | -------------------------------------------------------------------- |
| bk_host_id            | int64        | 是   | 目标主机ID，必须为正整数                                             |
| plugin_name           | string       | 是   | 插件名称                                                             |
| config_template_name  | string array | 是   | 需要下发的子配置模板名称列表，至少包含一个非空元素；取值来自对应插件发布包中的配置模板名称 |
| custom_config_context | object       | 否   | 自定义配置渲染上下文；为自由结构对象，但禁止使用系统保留顶层键       |

**参数说明**：

- `plugin`：至少需要传入一个待处理对象，否则请求会校验失败。
- `bk_host_id`：必须传入有效的正整数主机ID；省略或传入 `0`、负数会失败。
- `config_template_name`：必选，至少包含一个非空模板名称；重复值会被服务端去重。取值来自对应插件发布包中的配置模板名称。
- `custom_config_context`：可传入模板渲染所需的自定义变量。禁止使用保留顶层键，包括 `PluginInfo`、`NodeInfo`、`PreDefinitionConstants`、`CustomContext`、`plugin_path`、`nodeman`、`cmdb_instance`、`target`、`control_info`。
- 本接口适用于插件 V2 → V3 迁移等进程处于 stopped 状态的过渡场景：要求主机上已存在对应插件进程记录（例如已通过 `install_no_start` 预安装），但不要求进程处于 running 状态；任务全程不会 reload、restart 或 start 进程。
- 目标子配置目录不存在时由 GSE 自动创建（`auto_mkdir=true`），无需预先创建目录。
- 接口成功表示配置下发任务已提交，不表示配置已生效；使用 `workflow_id` 查询插件任务流及操作状态。模板名称与保留键校验在工作流执行阶段进行，相关错误需通过任务状态和日志查看。

### 调用示例

为已预安装且进程处于 stopped 状态的主机下发 `bk-monitor-agent` 的子配置。

```json
{
  "plugin": [
    {
      "bk_host_id": 1001,
      "plugin_name": "bk-monitor-agent",
      "config_template_name": ["bkmonitoragent.conf", "env.yaml"],
      "custom_config_context": {
        "cluster_id": "prod-ap-guangzhou",
        "labels": {
          "env": "prod"
        }
      }
    }
  ]
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-20260324-000002",
  "error": null,
  "data": {
    "workflow_id": "plugin-apply-subconfig-no-reload-workflow-123456"
  }
}
```

### 响应参数说明

| 参数名称   | 参数类型 | 描述                   |
| ---------- | -------- | ---------------------- |
| code       | int32    | 状态码，0表示成功      |
| message    | string   | 请求信息               |
| request_id | string   | 请求ID                 |
| error      | object   | 错误信息，成功时为null |
| permission | object   | 权限信息               |
| data       | object   | 响应数据               |

#### data

| 参数名称    | 参数类型 | 描述                                           |
| ----------- | -------- | ---------------------------------------------- |
| workflow_id | string   | 工作流ID，可用于查询插件子配置下发任务状态     |

#### error

| 参数名称 | 参数类型 | 描述         |
| -------- | -------- | ------------ |
| system   | string   | 错误系统标识 |
| message  | string   | 错误消息     |
| details  | array    | 错误详情列表 |

#### error.details[n]

| 参数名称 | 参数类型 | 描述     |
| -------- | -------- | -------- |
| code     | string   | 错误代码 |
| message  | string   | 错误消息 |

#### permission

| 参数名称    | 参数类型 | 描述         |
| ----------- | -------- | ------------ |
| system      | string   | 权限系统 ID  |
| system_name | string   | 权限系统名称 |
| apply_url   | string   | 权限申请链接 |
| actions     | array    | 关联动作列表 |

#### permission.actions[n]

| 参数名称               | 参数类型 | 描述         |
| ---------------------- | -------- | ------------ |
| id                     | string   | 动作 ID      |
| name                   | string   | 动作名称     |
| related_resource_types | array    | 关联资源类型 |