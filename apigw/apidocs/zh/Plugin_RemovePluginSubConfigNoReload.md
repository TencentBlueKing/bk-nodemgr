### 描述

- 该接口提供版本：v3.0.1-alpha.129+。
- 该接口所需权限：system_access（系统访问）、plugin_operate（操作插件）。
- 该接口功能描述：批量删除指定主机上插件的子配置文件与配置记录，不校验进程状态，也不重载或启动插件进程。

### URL

POST /api/v3/plugin/remove_subconfig_no_reload

### 输入参数

| 参数名称 | 参数类型     | 必选 | 描述                                     |
| -------- | ------------ | ---- | ---------------------------------------- |
| plugin   | object array | 是   | 待删除子配置的插件列表，至少包含一个元素 |

#### plugin[n]

| 参数名称             | 参数类型     | 必选 | 描述                                                               |
| -------------------- | ------------ | ---- | ------------------------------------------------------------------ |
| bk_host_id           | int64        | 是   | 目标主机ID                                                         |
| plugin_name          | string       | 是   | 插件名称                                                           |
| config_template_name | string array | 否   | 需要删除的子配置来源模板名称列表；与 `config_file_name` 二选一     |
| config_file_name     | string array | 否   | 需要删除的子配置文件精确名称列表；与 `config_template_name` 二选一 |

**参数说明**：

- `plugin`：至少需要传入一个待处理对象，否则请求会校验失败。
- `bk_host_id`：必须为正整数。
- `plugin_name`：不能为空。
- `config_template_name`：按配置模板名称匹配目标子配置文件。服务端会解析出对应的实际配置文件名；若模板名称不存在，请求会校验失败。
- `config_file_name`：按配置文件名称精确指定要删除的子配置文件。
- `config_template_name` 与 `config_file_name` 必须二选一：同一个 `plugin[n]` 中不能同时传入，也不能同时为空。
- `config_template_name` 与 `config_file_name` 中的重复值会被服务端去重；数组元素不能为空字符串。
- 本接口适用于插件 V2 → V3 迁移等进程处于 stopped 状态的过渡场景：要求主机上已存在对应插件进程记录（例如已通过 `install_no_start` 预安装），但不要求进程处于 running 状态；任务全程不会 reload、restart 或 start 进程。
- 仅删除非主配置文件；远程文件不存在时删除脚本按成功处理（`rm -f`）。

### 调用示例

按配置模板名称删除指定主机上 `bk-monitor-agent` 的子配置，不重载进程。

```json
{
  "plugin": [
    {
      "bk_host_id": 1001,
      "plugin_name": "bk-monitor-agent",
      "config_template_name": ["env.yaml"]
    }
  ]
}
```

按配置文件名称精确删除指定主机上的子配置，不重载进程。

```json
{
  "plugin": [
    {
      "bk_host_id": 1002,
      "plugin_name": "bk-log-collector",
      "config_file_name": ["custom-log-path.conf"]
    }
  ]
}
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-20260828-000001",
  "error": null,
  "data": {
    "workflow_id": "plugin-remove-subconfig-no-reload-workflow-123456"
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

| 参数名称    | 参数类型 | 描述                                       |
| ----------- | -------- | ------------------------------------------ |
| workflow_id | string   | 工作流ID，可用于查询插件子配置删除任务状态 |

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