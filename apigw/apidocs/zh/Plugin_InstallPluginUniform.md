### 描述

- 该接口提供版本：v3.0.1-alpha.132+。
- 该接口所需权限：system_access（系统访问）、plugin_operate（操作插件）。
- 该接口功能描述：使用统一参数在多台主机上安装同一插件，所有主机共用插件版本选择、自定义渲染上下文和进程配置。
- 本接口为 Backend 应用态入口，需验证应用身份，不要求用户态身份认证。

### URL

POST /api/v3/plugin/install_uniform

### 输入参数

| 参数名称 | 参数类型 | 必选 | 描述 |
| -------- | -------- | ---- | ---- |
| bk_host_id | int64 array | 是 | 目标主机 ID 列表，不能为空，所有 ID 必须为正整数 |
| plugin_name | string | 是 | 所有目标主机共同安装的插件名称 |
| version | string | 否 | 统一指定的版本；未传或为空时按各主机的平台选择当前默认发布版本 |
| custom_config_context | object | 否 | 所有目标主机共同使用的配置渲染上下文；禁止使用系统保留顶层键 |
| custom_spec | object | 否 | 共同使用的进程资源和监控策略；传入时整体覆盖默认配置及匹配的配置策略 |

#### custom_spec

| 参数名称       | 参数类型 | 必选 | 描述         |
| -------------- | -------- | ---- | ------------ |
| resource       | object   | 否   | 进程资源限制 |
| monitor_policy | object   | 否   | 进程监控策略 |

#### custom_spec.resource

| 参数名称          | 参数类型 | 必选 | 描述                       |
| ----------------- | -------- | ---- | -------------------------- |
| cpu_limit_percent | double   | 否   | CPU 使用率限制，单位百分比 |
| mem_limit_percent | double   | 否   | 内存使用率限制，单位百分比 |

#### custom_spec.monitor_policy

| 参数名称                | 参数类型 | 必选 | 描述                                               |
| ----------------------- | -------- | ---- | -------------------------------------------------- |
| restart_type            | string   | 否   | 重启方式：`auto`（自动重启）、`manual`（手动重启） |
| start_check_seconds     | int64    | 否   | 启动后检查进程存活的时间，单位秒                   |
| stop_check_seconds      | int64    | 否   | 停止后检查进程状态的时间，单位秒                   |
| operate_timeout_seconds | int64    | 否   | 进程操作超时时间，单位秒                           |

**参数说明**：

- `bk_host_id`：至少提供一个有效正整数主机 ID；省略、空列表或包含 `0`、负数会校验失败。
- 该接口不接受逐台主机覆盖参数。若主机之间需要不同的插件、版本或上下文，请使用应用态 `/api/v3/plugin/install` 的 `plugin[]` 请求。
- 共用的是输入上下文，系统仍结合各主机的系统上下文分别渲染配置，因此最终配置内容可以不同。
- `custom_config_context`：可传入模板渲染所需的自定义变量，同一插件的多份主配置文件共用这一份渲染上下文。禁止使用保留顶层键，包括 `PluginInfo`、`NodeInfo`、
  `PreDefinitionConstants`、`CustomContext`、`plugin_path`、`nodeman`、`cmdb_instance`、`target`、`control_info`。
- `custom_spec`：未传时使用默认配置和匹配的配置策略。传入时整体覆盖资源及监控策略，不进行逐字段合并；省略的对象或数值字段按零值处理，省略的 `restart_type` 按空字符串处理。使用时应完整提供两组配置。
- 接口成功表示安装任务已提交，不表示插件已安装完成；使用 `workflow_id` 查询插件任务流及操作状态。保留键校验在工作流执行阶段进行，相关错误需通过任务状态和日志查看。

### 调用示例

为两台主机安装同一插件，两台主机共用一份上下文和进程配置。

```json
{
  "bk_host_id": [
    1001,
    1002
  ],
  "plugin_name": "bk-monitor-agent",
  "version": "2.4.0",
  "custom_config_context": {
    "cluster_id": "prod-ap-guangzhou",
    "labels": {
      "env": "prod"
    }
  },
  "custom_spec": {
    "resource": {
      "cpu_limit_percent": 10,
      "mem_limit_percent": 10
    },
    "monitor_policy": {
      "restart_type": "auto",
      "start_check_seconds": 5,
      "stop_check_seconds": 5,
      "operate_timeout_seconds": 5
    }
  }
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-20260324-000001",
  "error": null,
  "data": {
    "workflow_id": "plugin-install-workflow-123456"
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

| 参数名称    | 参数类型 | 描述                                 |
| ----------- | -------- | ------------------------------------ |
| workflow_id | string   | 工作流ID，可用于查询插件安装任务状态 |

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
