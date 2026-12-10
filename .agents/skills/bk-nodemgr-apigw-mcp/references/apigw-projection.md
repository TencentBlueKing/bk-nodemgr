# APIGW projection reference

## Evidence scope

Verified upstream revision: [`TencentBlueKing/blueking-apigateway@6af5aae52a21572dfe79e72b94b17349bed8330f`](https://github.com/TencentBlueKing/blueking-apigateway/tree/6af5aae52a21572dfe79e72b94b17349bed8330f).

This is a source reference, not proof of the deployed gateway version or a client's model-context behavior. Recheck the target runtime and client when either matters. The `apigw-manager` sync image version identifies the synchronization client, not the MCP runtime.

## Observed projection

| Input                                  | Observed destination                                                                           | Evidence                                                                                                                                                                                                                  |
| -------------------------------------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| MCP server description                 | `initialize` → `serverInfo.description`; not `instructions`, not appended to individual tools  | [`server.go`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/mcp-proxy/pkg/infra/proxy/server.go), `SetDescription`, `withServerDescription`                    |
| Selected resource name / operation ID  | Tool name, unless a configured alias overrides it                                              | [`converter.go`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/mcp-proxy/pkg/infra/proxy/converter.go), `OpenapiToMcpToolConfig`                               |
| OpenAPI operation `description`        | Tool `description`; fallback to `summary` when empty                                           | Same converter                                                                                                                                                                                                            |
| OpenAPI parameters / JSON request body | Tool `inputSchema`; wrappers include `header_param`, `query_param`, `path_param`, `body_param` | Same converter; [`proxy.go`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/mcp-proxy/pkg/infra/proxy/proxy.go), `buildMCPTool`                                 |
| OpenAPI responses                      | `buildMCPTool` does not set `OutputSchema`; do not assume response schemas appear in tools     | Same `buildMCPTool`                                                                                                                                                                                                       |
| Markdown API docs                      | Separate documentation path; not automatically merged into runtime tool descriptions           | [`mcp_server.py`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/dashboard/apigateway/apigateway/biz/mcp_server/mcp_server.py), `get_tool_doc`; converter above |

The runtime uses the stage's released OpenAPI specification, not the developer's current checkout: [`mcp.go`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/mcp-proxy/pkg/mcp/mcp.go), `GetMCPServerConfigWithRelease`, `addMCPServer`.

Dashboard resource export also matters: [`openapi_export.py`](https://github.com/TencentBlueKing/blueking-apigateway/blob/6af5aae52a21572dfe79e72b94b17349bed8330f/src/dashboard/apigateway/apigateway/service/resource_version/openapi_export.py) sets operation metadata and merges schema. Inspect the final exported operation and live tool rather than assuming an import preserved prose.

## Local ownership

- `apigw/mcp_servers.yaml`: product MCP grouping, overview and selected resources.
- `apigw/resources.yaml`: exported OpenAPI operation metadata, schema and gateway policy. Preserve auth, visibility and permission metadata during wording changes.
- `proto/**`: API contract comments and Swagger source; use `bk-nodemgr-proto` when a wording correction belongs upstream. There is no implied local automatic Swagger-to-APIGW conversion.
- `apigw/apidocs/{zh,en}/`: human-facing endpoint references; use `bk-nodemgr-api-doc`. These do not replace runtime tool descriptions.
- `apigw/definition.yaml`: stages and deployment overrides.
- `install/images/bk-nodemgr-apigw-sync/support-files/bin/prepare-mcp-definition.py`: stage override precedence and catalog assembly, not OpenAPI-to-tool conversion.
- `install/images/bk-nodemgr-apigw-sync/support-files/bin/sync-apigateway.sh`: separate resource/doc/MCP synchronization steps; use `bk-nodemgr-apigw-sync` for changes here.

## Verification ladder

1. **Local:** selected resource exists; operation description and input schema carry the necessary contract; no unintended policy changes.
2. **Runtime:** authorized, read-only inspection of `initialize` and `tools/list` from the target stage; redact credentials and sensitive data.
3. **Client:** inspect the actual client's tool registration or model-bound payload to establish what reaches the model. A received field or marketplace display is not enough.
4. **Behavior:** check a concrete acceptance scenario without introducing a mutation. Record which layers were actually verified.

Do not release a resource version, synchronize a gateway, or change client/runtime configuration merely to close an evidence gap without authorization. If runtime/client evidence is unavailable, report that limit separately; do not encode an unsupported delivery guarantee in public descriptions.
