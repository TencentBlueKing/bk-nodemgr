### 描述

- 该接口提供版本：v3.0.1+。
- 该接口所需权限：system_access（系统访问）、plugin_operate（操作插件）。
- 该接口功能描述：批量为指定主机下发插件子配置，并支持传入自定义配置渲染上下文。

### URL

POST /api/v3/plugin/apply_subconfig

### 输入参数

| 参数名称 | 参数类型     | 必选 | 描述                                     |
| -------- | ------------ | ---- | ---------------------------------------- |
| plugin   | object array | 是   | 待下发子配置的插件列表，至少包含一个元素 |

#### plugin[n]

| 参数名称              | 参数类型     | 必选 | 描述                                                                 |
| --------------------- | ------------ | ---- | -------------------------------------------------------------------- |
| bk_host_id            | int64        | 是   | 目标主机ID，必须为正整数                                             |
| plugin_name           | string       | 是   | 插件名称                                                             |
| config_template_name  | string array | 否   | 需要下发的子配置文件名称列表；取值来自对应插件发布包中的配置模板名称 |
| custom_config_context | object       | 否   | 自定义配置渲染上下文；为自由结构对象，但禁止使用系统保留顶层键       |

**参数说明**：

- `plugin`：至少需要传入一个待处理对象，否则请求会校验失败。
- `bk_host_id`：必须传入有效的正整数主机ID；省略或传入 `0`、负数会失败。
- `config_template_name`：当前实现未强制要求非空；未传时按插件配置明细的默认行为处理。下发指定子配置时应明确传入对应模板名称。
- `custom_config_context`：可传入模板渲染所需的自定义变量。禁止使用保留顶层键，包括 `PluginInfo`、`NodeInfo`、`PreDefinitionConstants`、`CustomContext`、`plugin_path`、`nodeman`、`cmdb_instance`、`target`、`control_info`。
- 接口成功表示配置下发任务已提交，不表示配置已生效；使用 `workflow_id` 查询插件任务流及操作状态。模板名称与保留键校验在工作流执行阶段进行，相关错误需通过任务状态和日志查看。

### 调用示例

为指定主机下发 `bk-monitor-agent` 的子配置，并传入自定义变量。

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
    "workflow_id": "plugin-apply-subconfig-workflow-123456"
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
| data       | object   | 响应数据               |

#### data

| 参数名称    | 参数类型 | 描述                                           |
| ----------- | -------- | ---------------------------------------------- |
| workflow_id | string   | 工作流ID，可用于查询本次插件子配置下发任务状态 |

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
