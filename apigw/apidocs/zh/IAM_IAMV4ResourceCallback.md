### 描述

- 该接口提供版本：v3.0.1-alpha.143+。
- 该接口所需权限：调用应用须获得蓝鲸网关资源 `IAM_IAMV4ResourceCallback` 的访问权限，无需用户身份。
- 该接口功能描述：供权限中心（`bk_iam_v4`）和审计中心（`bk_audit`）查询节点管理资源实例列表和详情。

### URL

POST /api/v3/iam/v4/resource

### 输入参数

#### 请求头

| 参数名称              | 参数类型 | 必选     | 描述                                                                 |
| --------------------- | -------- | -------- | -------------------------------------------------------------------- |
| X-Bkapi-Authorization | string   | 是       | 调用方使用自身应用凭据生成的蓝鲸网关认证信息。                       |
| Content-Type          | string   | 是       | `application/json`。                                                 |
| X-Bk-Tenant-Id        | string   | 条件必选 | 多租户模式下须传入有效的租户 ID；单租户模式使用固定租户 `default`。 |
| X-Request-Id          | string   | 否       | 请求追踪标识。认证通过后，回调在成功和失败响应头中均回传该值。       |

#### 请求体

| 参数名称 | 参数类型 | 必选     | 描述                                                                                                                                            |
| -------- | -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| type     | string   | 是       | 非空资源类型。当前已注册 `biz`、`networkarea`、`networkunit`、`package_type`、`package`。                                                       |
| method   | string   | 是       | 仅支持 `list_instance`、`fetch_instance_info`，必须传字符串，不支持数字方法标识。                                                               |
| filter   | object   | 条件必选 | `list_instance` 可省略；`fetch_instance_info` 必需且包含 `ids`。提供时不能为 `null`。                                                           |
| page     | object   | 条件必选 | 仅 `list_instance` 必需；`fetch_instance_info` 不使用分页。提供时不能为 `null`。                                                                |
| requires | array    | 否       | 字符串数组，位于请求体顶层，仅用于 `fetch_instance_info` 属性选择。省略或 `[]` 返回全部受支持属性，未知属性忽略，`id` 始终返回。不能为 `null`。 |

#### filter：list_instance

| 参数名称 | 参数类型 | 必选 | 描述                                                                                                                                                                          |
| -------- | -------- | ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| parent   | object   | 否   | 直接父资源，包含非空字符串 `type` 和 `id`。`networkunit` 支持 `networkarea` 父资源，`package` 支持 `package_type` 父资源；`biz`、`networkarea`、`package_type` 不接受父资源。 |
| keyword  | string   | 否   | 资源展示名称过滤关键字。与 `parent` 同时提供时取交集。                                                                                                                        |

省略 `parent` 时查询当前租户的候选资源，不表示授予资源权限。

#### filter：fetch_instance_info

| 参数名称 | 参数类型 | 必选 | 描述                                                                                                                    |
| -------- | -------- | ---- | ----------------------------------------------------------------------------------------------------------------------- |
| ids      | array    | 是   | 非空字符串组成的数组，最多 1000 项。数组本身可为 `[]`，此时返回 `data: []`；不能为 `null`。不存在的实例不出现在结果中。 |

#### page：list_instance

| 参数名称  | 参数类型 | 必选 | 描述                                                    |
| --------- | -------- | ---- | ------------------------------------------------------- |
| page      | int64    | 是   | 页码，从 1 开始，无默认值；计算出的分页偏移量不能溢出。 |
| page_size | int64    | 是   | 每页条数，范围为 1 到 1000，无默认值。                  |

### 调用示例

以下为请求体示例，调用时还需携带上述请求头。资源 ID 和名称仅用于说明响应结构。

#### list_instance

```json
{
  "type": "networkarea",
  "method": "list_instance",
  "filter": {
    "keyword": "default"
  },
  "page": {
    "page": 1,
    "page_size": 100
  }
}
```

#### fetch_instance_info

```json
{
  "type": "networkarea",
  "method": "fetch_instance_info",
  "filter": {
    "ids": ["2"]
  },
  "requires": ["display_name"]
}
```

### 响应示例

#### list_instance：HTTP 200

```json
{
  "data": {
    "count": 1,
    "results": [
      {
        "id": "2",
        "display_name": "default-network-area"
      }
    ]
  }
}
```

#### fetch_instance_info：HTTP 200

```json
{
  "data": [
    {
      "id": "2",
      "display_name": "default-network-area"
    }
  ]
}
```

#### 参数错误：HTTP 400

```json
{
  "error": {
    "code": "INVALID_ARGUMENT",
    "message": "invalid callback arguments"
  }
}
```

### 响应参数说明

后端校验网关应用身份失败，或多租户模式下租户 ID 缺失或无效时，返回 HTTP 401。响应正文包含 `request_id`，不使用下表中的回调错误格式。

以下字段适用于认证通过后的回调响应。

| 参数名称 | 参数类型     | 描述                                                                                                 |
| -------- | ------------ | ---------------------------------------------------------------------------------------------------- |
| data     | object/array | 成功时返回。`list_instance` 为包含 `count`、`results` 的对象；`fetch_instance_info` 为实例详情数组。 |
| error    | object       | 失败时返回，包含字符串 `code` 和 `message`，不返回成功数据。                                         |

#### data：list_instance

| 参数名称                | 参数类型 | 描述                                                  |
| ----------------------- | -------- | ----------------------------------------------------- |
| count                   | int64    | 过滤后的匹配资源总数，不是当前页条数。                |
| results                 | array    | 当前页的资源实例数组。无匹配或超出分页范围时为 `[]`。 |
| results[n].id           | string   | 资源实例唯一标识。                                    |
| results[n].display_name | string   | 资源实例展示名称。                                    |

#### data[n]：fetch_instance_info

| 参数名称      | 参数类型 | 描述                                                                                                         |
| ------------- | -------- | ------------------------------------------------------------------------------------------------------------ |
| id            | string   | 资源实例唯一标识，始终返回。                                                                                 |
| display_name  | string   | 资源展示名称，受顶层 `requires` 控制。                                                                       |
| _bk_iam_path_ | string   | 有父资源的实例可返回祖先路径，如网络单元的 `/networkarea,2/`，受 `requires` 控制。回调返回字符串，而非数组。 |

受支持的属性直接平铺在实例对象中，没有嵌套的 `attributes` 对象；不存在或未选择的属性不返回。

#### error

| HTTP 状态码 | error.code       | 描述                               |
| ----------- | ---------------- | ---------------------------------- |
| 400         | INVALID_ARGUMENT | JSON、请求参数或分页参数无效。     |
| 404         | NOT_FOUND        | 资源类型未注册或回调方法不支持。   |
| 500         | INTERNAL         | 资源查询或序列化等内部错误。       |

### 说明

- 此接口仅在启用 IAM V4 回调时注册。网关资源不公开、不支持自助申请，须由网关管理员主动授权。
- 网关校验应用身份和资源权限后，向后端转发请求并注入 `X-Bkapi-JWT`。调用方无需自行生成该请求头。
- 认证通过后，V4 使用 HTTP 状态码及 `error.code`、`error.message` 表示回调失败，不使用 V3 的顶层 `code`、`message`；分页也不使用 V3 的 `offset`、`limit`。

### 变更历史

| 版本号 | 作用域 | 变更对象 | 变化动作 | 说明 |
| --- | --- | --- | --- | --- |
| v3.0.1-alpha.143+ | 入参 | `X-Bkapi-Authorization` | 新增 | 使用调用方自身的应用凭据访问网关。 |
| v3.0.1-alpha.143+ | 入参 | `Authorization` | 移除 | 不再使用 IAM V4 系统 Token 进行 Basic Auth 认证。 |
| v3.0.1-alpha.143+ | 返回结果 | HTTP 401 | 修改 | 应用身份或租户校验失败时返回包含 `request_id` 的通用认证错误。 |
| v3.0.1-alpha.143+ | 权限 | `IAM_IAMV4ResourceCallback` | 修改 | 开启网关应用认证和资源权限校验，无需用户身份。 |
