# 资源回调

资源回调用于 IAM 查询接入系统的资源实例、名称与拓扑。协议来源见[官方资料](README.md#官方来源)，项目协议差异见[待核实项](integration.md#待核实项)。

## 适用范围

数据级权限且由 IAM 承载申请、管理时，需要资源回调。若申请与管理完全在接入系统内闭环，回调并非必需，但仍建议实现，否则 IAM 的个人权限汇总、审计与排查可能只能显示资源 ID。资源粒度选择见[权限模型](model.md#按权限粒度选择资源)。

## 调用方向与身份

以下说明适用于默认的 `api-gateway` 模式。其他认证方式见[配置与路由](integration.md#配置与路由)。

System 的 `callback_url` 应指向节点管理蓝鲸网关的 `POST /api/v3/iam/v4/resource`。权限中心（`bk_iam_v4`）和审计中心（`bk_audit`）分别使用自己的应用身份，通过 `X-Bkapi-Authorization` 调用网关，不再使用系统 token。

- 网关资源应关闭公开和自助申请，开启应用认证与资源权限校验，仅向上述两个应用授权。
- Backend 使用网关公钥验证 `X-Bkapi-JWT`，要求 `app.verified` 为 `true` 且 `app.app_code` 非空。应用授权由网关控制，Backend 不要求用户身份，也不接受 Basic Auth 作为替代。
- 单租户模式使用固定租户 `default`；多租户模式要求网关传递合法的 `X-Bk-Tenant-Id`。

## 请求分发与响应

Backend 先确定租户并校验网关应用身份，再解析 JSON、校验 `type` 与 `method`、定位资源 Provider、执行查询并封装响应。`type` 是已注册的 ResourceType ID，`method` 是请求体中的查询操作，不是 HTTP method。

节点管理的回调接口使用以下状态与错误码：

| 结果                                    | HTTP status | 响应                          |
| --------------------------------------- | ----------- | ----------------------------- |
| 查询成功                                | 200         | `data`                        |
| JSON 无法解析，或缺少 `type` / `method` | 400         | `error.code=INVALID_ARGUMENT` |
| 租户或网关应用认证失败                  | 401         | Backend 通用认证错误          |
| 资源类型未注册，或查询操作不支持        | 404         | `error.code=NOT_FOUND`        |
| 查询执行异常                            | 500         | `error.code=INTERNAL`         |

认证失败时，Backend 返回通用 HTTP 401，正文包含 `request_id`。认证通过后，回调在成功和失败响应头中均回传 `X-Request-Id`，并通过 HTTP 状态码区分查询结果。

最小失败响应：

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "resource not found"
  }
}
```

## 实例与路径

| 字段            | 含义                                                    |
| --------------- | ------------------------------------------------------- |
| `id`            | 资源实例 ID，在系统内同一种资源类型下唯一               |
| `type`          | ResourceType ID                                         |
| `display_name`  | 资源实例展示名称                                        |
| `_bk_iam_path_` | 可选的祖先实例拓扑字符串，采用 `/type,id/type,id/` 格式 |

官方路径示例：主机位于业务 A 的集群 B 下，其祖先路径为 `/biz,A/cluster,B/`。路径描述祖先，不把当前实例重复加入末尾。不要与模型 `ancestors` 混用：模型保存资源类型链，路径包含具体祖先实例 ID。

原文要求：支持拓扑层级配置权限时，鉴权请求同时提供 `_bk_iam_path_`。这不仅是页面显示属性；项目是否按目标环境要求传递该属性，需要单独核实。

## list_instance

根据父资源和关键字分页查询实例。

先限定目标资源类型，再按 `parent.type` 与 `parent.id` 筛选直接子实例，最后追加 `display_name` 关键字过滤。父资源和关键字同时出现时取交集，不是满足任一条件即可。`requires` 不参与该方法的字段选择。

| 请求字段         | 必填 | 限制                                                             |
| ---------------- | ---- | ---------------------------------------------------------------- |
| `type`           | 是   | 目标资源类型                                                     |
| `method`         | 是   | `list_instance`                                                  |
| `filter`         | 否   | 可同时包含 `parent`、`keyword`                                   |
| `filter.parent`  | 否   | 直接上级实例，包含 `type` 与 `id`                                |
| `filter.keyword` | 否   | 必须支持 `display_name` 包含关键字搜索；ID 搜索可扩展            |
| `page`           | 是   | 包含 `page` 和 `page_size`；页码从 1 开始，`page_size` 最大 1000 |

从官方示例保留一个父资源过滤请求：

```json
{
  "type": "host",
  "method": "list_instance",
  "filter": { "parent": { "type": "module", "id": "m1" } },
  "page": { "page": 1, "page_size": 20 }
}
```

`data.count` 是应用父资源与关键字过滤后、分页前的实例总数，不是当前页长度。`data.results` 为当前页，每项包含 `id`、`display_name`：

```json
{
  "data": {
    "count": 1,
    "results": [{ "id": "h1", "display_name": "192.168.1.1" }]
  }
}
```

## fetch_instance_info

按 ID 批量获取实例详情，不采用 `list_instance` 的分页协议。

在目标资源类型内按 `filter.ids` 查询，顶层 `requires` 控制属性选择；`filter.parent`、`filter.keyword` 和 `page` 不参与此方法。响应的 `data` 直接是实例列表，不再套 `count/results`。

| 请求字段     | 必填 | 限制                                         |
| ------------ | ---- | -------------------------------------------- |
| `type`       | 是   | 目标资源类型                                 |
| `method`     | 是   | `fetch_instance_info`                        |
| `filter.ids` | 是   | 字符串 ID 数组，最多 1000 个                 |
| `requires`   | 否   | 需要的属性列表；省略或空数组表示查询所有属性 |

必须实现的属性要求，原文：

> 权限中心为了校验用户提交的资源实例名称是否正确, 会调用fetch_instance_info查询实例的display_name属性, 该接口必须实现display_name属性的查询

最小请求与响应：

```json
{
  "type": "host",
  "method": "fetch_instance_info",
  "filter": { "ids": ["h1"] },
  "requires": ["display_name", "_bk_iam_path_"]
}
```

```json
{
  "data": [
    {
      "id": "h1",
      "display_name": "主机1",
      "_bk_iam_path_": "/biz,1/set,1/module,1/"
    }
  ]
}
```

开发指南的请求表与 callback 参考实现均使用顶层 `requires`。响应说明中的 `attrs` 不能作为请求字段别名。默认属性应覆盖 Provider 支持的属性；`display_name` 必须支持，拓扑与实例审批人属性按模型能力提供，不能把固定字段列表等同于任意资源的全部属性。

实例审批人是可选能力；采用时需确定负责人来源，并关联角色的实例审批流，见[项目接入](integration.md#待核实项)。

## 接入防护

以下是实现与验证要求，不是对缺失协议的默认解释：

- 校验 JSON 顶层为对象，`type`、`method` 为非空字符串，并校验 `filter`、`page`、`requires` 的类型，避免参数错误退化成内部异常。
- `list_instance` 校验页码、页大小与父资源字段；不依赖示例中的缺省页大小，查询应有稳定排序。
- `fetch_instance_info` 不得因 `filter.ids` 缺失或为空而移除 ID 限制、查询全部资源。空数组、缺失实例、非法父资源及越界页的具体响应仍需核实目标协议。
- 缺少有效的网关签名或应用未获授权时拒绝回调，不回退到 Basic Auth。错误响应不直接暴露内部异常文本或凭据。
