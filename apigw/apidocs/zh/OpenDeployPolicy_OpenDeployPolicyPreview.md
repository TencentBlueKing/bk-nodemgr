### 描述

- 该接口提供版本：v3.0.1-alpha.135+
- 该接口所需权限：system_access（系统访问）、deploy_policy_view（查看部署策略）。
- 该接口功能描述：以用户身份同步预览一个已启用部署策略，按原始 Spec 返回每个 Target 的身份信息和满足、不满足、非管理状态。
- 本接口由 Backend 提供，通过 API 网关认证用户身份并传递租户上下文；不是 Application BFF 登录接口，请求体不需要用户名或租户参数。

### URL

POST /api/v3/open/deploy_policy/preview

### 输入参数

| 参数名称         | 参数类型 | 必选 | 描述                                                                 |
| ---------------- | -------- | ---- | -------------------------------------------------------------------- |
| deploy_policy_id | int64    | 是   | 当前租户内的部署策略 ID，必须非负；0 表示具体策略 ID，不表示全部策略 |

### 权限说明

- 始终需要 `system_access`，并对指定的 `deploy_policy_id` 显式校验 `deploy_policy_view`；拒绝时返回 `PermissionDenied`，不会以空预览代替权限错误。
- `deploy_policy` 是租户内顶级资源，以部署策略 ID 授权，不是业务资源。Scope 中的 `bk_biz_id` 不是部署策略权限的资源 ID。
- 关联策略参与计算不等于授予其查看权限；响应只包含被请求策略的结果，不返回关联策略声明。
- 返回的原始 Spec 可能包含自定义配置上下文和配置内容等敏感信息。调用方应按敏感配置处理，不将完整 Spec 写入日志或转发给无权接收的系统、用户或工具。

### 调用示例

```json
{ "deploy_policy_id": 1001 }
```

### 响应示例

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-example",
  "data": {
    "items": [
      {
        "spec": {
          "type": "specify_plugin",
          "param": {
            "plugin_name": "example",
            "version": "2.0",
            "custom_config_context": {}
          }
        },
        "results": [
          {
            "target": {
              "host": {
                "bk_host_id": 1
              },
              "service_instance": null
            },
            "status": "satisfied"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 2
              },
              "service_instance": null
            },
            "status": "unsatisfied"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 3
              },
              "service_instance": null
            },
            "status": "unmanaged"
          },
          {
            "target": {
              "host": {
                "bk_host_id": 4
              },
              "service_instance": {
                "id": 101,
                "bk_module_id": 20
              }
            },
            "status": "satisfied"
          }
        ]
      }
    ]
  }
}
```

### 响应参数说明

| 参数名称                                                    | 参数类型    | 描述                                                                                                                      |
| ----------------------------------------------------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------- |
| code                                                        | int32       | 状态码，0 表示成功                                                                                                        |
| message                                                     | string      | 请求信息                                                                                                                  |
| request_id                                                  | string      | 请求 ID                                                                                                                   |
| error                                                       | object      | 错误信息                                                                                                                  |
| permission                                                  | object      | 权限信息                                                                                                                  |
| data                                                        | object      | 完整计算结果                                                                                                              |
| data.items                                                  | array       | 按请求策略原始 Spec 顺序返回；空 Specs 返回空数组                                                                         |
| data.items[].spec                                           | object      | 原始 Spec，包含 type 和 param，完整类型与参数定义见[查询部署策略](OpenDeployPolicy_OpenDeployPolicyList.md)               |
| data.items[].results                                        | array       | 统一的目标结果列表；无目标时返回 []                                                                                       |
| data.items[].results[].target                               | object      | 本次方向计算得到的目标身份；正向来自 Scope，反向来自策略自有产物的清理目标                                                |
| data.items[].results[].target.host                          | object      | 主机身份；主机目标和服务实例目标均返回                                                                                    |
| data.items[].results[].target.host.bk_host_id               | int64       | CMDB 主机 ID                                                                                                              |
| data.items[].results[].target.service_instance              | object/null | 服务实例身份；主机目标返回 null                                                                                           |
| data.items[].results[].target.service_instance.id           | int64       | CMDB 服务实例 ID                                                                                                          |
| data.items[].results[].target.service_instance.bk_module_id | int64       | 服务实例所属的 CMDB 模块 ID                                                                                               |
| data.items[].results[].status                               | string      | satisfied：冲突后保留且该 Spec 无变更任务；unsatisfied：冲突后保留且该 Spec 有变更任务；unmanaged：被现有策略冲突处理排除 |

### 计算语义与限制

- 每次请求都重新发现关联策略，并按已保存的 `ensure_absent` 分别进行正向或反向计算；不分页，不读取历史执行结果。关联策略参与计算，但只返回被请求策略的结果。
- 正向策略沿用 Scope 计算、去重、冲突处理和状态分析；同一策略各 Spec 共享目标集合。正向分析器产生的 Scope 外清理任务不会增加响应目标。
- 反向策略不重新按 Scope 选择清理范围；目标是本策略各 Spec 匹配的实际插件或子配置清理主机的并集，可能位于旧 Scope 或旧部署主机。没有匹配产物时，各 Spec 的 results 均为空，不是逐一返回原 Scope 主机的 satisfied。
- 反向各 Spec 共享上述主机集合，但 status 按归属该 Spec 的任务判断。重复命中的产物只归给先匹配的 Spec，因此某 Spec 的 satisfied 不表示不存在其他 Spec 的清理任务。反向目标为主机身份，service_instance 为 null。
- 满足状态完全复用 execute 的现有变更任务判定，包括跳过和去重行为；不增加额外的配置内容、进程健康或主机文件检查。satisfied 不表示健康或历史部署成功；unsatisfied 表示有待执行任务，不保证任务一定成功或主机最终收敛。
- 每个 Spec 的 results 按主机 ID、模块 ID 升序排列；空列表返回 []。身份信息取自本次计算结果，响应构造不额外查询 CC。
- 反向支持的四种类型、策略归属筛选、不按当前范围/版本/运行状态筛选及子配置删除限制，与[应用态执行接口](DeployPolicySvc_Execute.md)一致。该链接仅供理解执行语义，不授予应用态接口调用权限。正反向没有跨方向冲突仲裁，不要对同一产物配置相反方向策略。
- 查询只读：不执行变更任务，不创建 trigger、operation、workflow，不更新执行时间或 dsu_id；不提供用户态创建、更新或执行能力。
- 参数无效、策略不存在、策略未启用、关联策略发现失败、CC 查询失败或分析失败时，整次请求返回错误，不返回部分结果。
- 数据以查询时现有数据源为准，不主动探测主机，也不提供跨数据源的原子快照。耗时受 Scope 大小、关联策略和依赖接口影响，沿用请求取消和超时限制。
