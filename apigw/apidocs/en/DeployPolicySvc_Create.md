### Description

- API Version: v3.0.1+
- Required Permission: system_access (System Access)
- Function: Create a deploy policy.

### URL

POST /api/v3/deploy_policy/create

### Request Parameters

| Parameter   | Type   | Required | Description                                          |
| ----------- | ------ | -------- | ---------------------------------------------------- |
| name        | string | Yes      | Deploy policy name; must not be empty                |
| description | string | No       | Deploy policy description                            |
| enabled     | bool   | No       | Whether enabled; defaults to false                   |
| specs       | array  | No       | Deploy specification list; defaults to an empty list |
| scopes      | array  | No       | Deploy scope list; defaults to an empty list         |

#### specs[n]

Within a single policy, each `plugin_name` may appear only once in `specify_plugin` declarations. Each `plugin_pkg_name` may appear only once across `specify_plugin_pkg` and `project_plugin_pkg_to_hosts` declarations, even if the placement hosts differ. Configuration-only specs are excluded from this check.

Deploy specifications define the desired final state. Create only saves the policy and does not execute it; new policies have `ensure_absent: false`. For cleanup, change the direction with [Update](DeployPolicySvc_Update.md), then call [Execute](DeployPolicySvc_Execute.md).

| Parameter | Type   | Required | Description                             |
| --------- | ------ | -------- | --------------------------------------- |
| type      | string | Yes      | Specification type; see the table below |
| param     | object | Yes      | Parameters determined by type           |

| type                                    | Current forward execution support                                       |
| --------------------------------------- | ----------------------------------------------------------------------- |
| specify_plugin                          | Deploy a version by plugin name                                         |
| specify_plugin_pkg                      | Generate and deploy plugin instances from a package                     |
| project_plugin_pkg_to_hosts             | Project Scope targets onto placement hosts and deploy package instances |
| specify_plugin_sub_config               | Manage policy sub-configurations of existing running plugins            |
| specify_plugin_sub_config_template      | Manage policy sub-configurations using templates                        |
| specify_agent                           | Parameters can be saved; execution and preview are not supported        |
| specify_proxy                           | Parameters can be saved; execution and preview are not supported        |
| project_plugin_config_template_to_hosts | Parameters can be saved; execution and preview are not supported        |

**When type is specify_plugin, param structure:**

Installs when no running plugin is found and upgrades when the version differs. At the same version, changes to the custom context of recorded main configurations cause main configurations to be reapplied.

| Parameter             | Type   | Required | Description                           |
| --------------------- | ------ | -------- | ------------------------------------- |
| plugin_name           | string | Yes      | Non-empty plugin name                 |
| version               | string | Yes      | Non-empty plugin version              |
| custom_config_context | object | No       | Custom context for template rendering |

**When type is specify_plugin_pkg, param structure:**

Plugin names use `{plugin_pkg_name}_{deploy_policy_id}_{module_id}`; host-granularity targets use module ID 0. Installation, upgrades and main-configuration context changes follow the same rules as `specify_plugin`.

| Parameter             | Type   | Required | Description                   |
| --------------------- | ------ | -------- | ----------------------------- |
| plugin_pkg_name       | string | Yes      | Non-empty plugin package name |
| version               | string | Yes      | Non-empty package version     |
| custom_config_context | object | No       | Custom configuration context  |

**When type is project_plugin_pkg_to_hosts, param structure:**

`scopes` selects configuration-source targets, while `placement_host_ids` selects the actual installation hosts. Source targets must contain valid module and host IDs; use `service_instance` granularity. Each source target is projected onto every placement host. Plugin names use `{plugin_pkg_name}_{deploy_policy_id}_{source_module_id}_{source_host_id}`, and configuration uses the source target context. Placement hosts must already exist in the current tenant's host data.

| Parameter             | Type        | Required | Description                                                 |
| --------------------- | ----------- | -------- | ----------------------------------------------------------- |
| plugin_pkg_name       | string      | Yes      | Non-empty plugin package name                               |
| version               | string      | Yes      | Non-empty package version                                   |
| placement_host_ids    | int64 array | Yes      | Non-empty placement host ID list; every ID must be positive |
| custom_config_context | object      | No       | Custom configuration context                                |

**When type is specify_plugin_sub_config or specify_plugin_sub_config_template, param structure:**

Manages sub-configurations only; does not install or upgrade plugins. `specify_plugin_sub_config` applies configurations only to Scope hosts with a running plugin; the template type generates changes per target. Policy-owned sub-configurations no longer declared or outside the Scope are cleaned up. The template type detects template-name or custom-context changes; the plain sub-configuration type checks configuration existence and custom-context changes rather than comparing content on every execution.

| Parameter             | Type   | Required | Description                                                                                        |
| --------------------- | ------ | -------- | -------------------------------------------------------------------------------------------------- |
| plugin_name           | string | Yes      | Non-empty plugin name                                                                              |
| config_files_detail   | array  | No       | Configuration details; an empty list declares no sub-configurations and can generate cleanup tasks |
| custom_config_context | object | No       | Custom configuration context                                                                       |

**config_files_detail[n] structure:**

Both sub-configuration types prefer `template_name`, falling back to `name`. Entries with neither are skipped when generating configurations. Generated names use `{template_base_name}_deploy_{deploy_policy_id}{extension}`; for example, `collector.conf` becomes `collector_deploy_1001.conf` for policy 1001. Do not declare duplicate configuration-name and main-configuration-flag pairs within a policy.

| Parameter      | Type   | Required    | Description                                                                                                       |
| -------------- | ------ | ----------- | ----------------------------------------------------------------------------------------------------------------- |
| name           | string | Conditional | Template name when template_name is omitted                                                                       |
| template_name  | string | Conditional | Configuration template name; provide this or name                                                                 |
| content        | string | No          | Configuration content; the template type renders a template rather than comparing this field directly for changes |
| is_main_config | bool   | No          | Use false (default) for sub-configurations; do not declare main configurations                                    |

**When type is specify_agent or specify_proxy, param structure:**

| Parameter    | Type   | Required | Description                                                                               |
| ------------ | ------ | -------- | ----------------------------------------------------------------------------------------- |
| node_version | string | Yes      | Non-empty Agent or Proxy version; parameters can only be saved, not executed or previewed |

**When type is project_plugin_config_template_to_hosts, param structure:**

Parameters can only be saved, not executed or previewed. This does not provide an operational configuration-projection capability.

| Parameter             | Type   | Required | Description                                                                         |
| --------------------- | ------ | -------- | ----------------------------------------------------------------------------------- |
| plugin_name           | string | Yes      | Non-empty plugin name                                                               |
| config_files_detail   | array  | Yes      | Exactly one non-null entry with a non-empty template_name; fields are defined above |
| custom_config_context | object | No       | Custom configuration context                                                        |

#### scopes[n]

Deploy scopes define the target range where the policy applies.

| Parameter | Type   | Required | Description                                                                      |
| --------- | ------ | -------- | -------------------------------------------------------------------------------- |
| type      | string | Yes      | Scope type (enum: topo, service_template, set_template, instance, dynamic_group) |
| scope     | object | Yes      | Scope details, structure depends on type field                                   |

**When type is topo, scope structure:**

Specify target range by topology path.

| Parameter   | Type   | Required | Description                                       |
| ----------- | ------ | -------- | ------------------------------------------------- |
| granularity | string | Yes      | Target granularity (enum: host, service_instance) |
| bk_biz_id   | int64  | Yes      | Business ID                                       |
| filter      | object | No       | Target filter                                     |
| paths       | array  | Yes      | Topology path list                                |

**paths[n] structure:**

| Parameter    | Type   | Required | Description          |
| ------------ | ------ | -------- | -------------------- |
| topo_obj_id  | string | Yes      | Topology object ID   |
| topo_inst_id | int64  | Yes      | Topology instance ID |

**When type is service_template, scope structure:**

Specify target range by service template.

| Parameter            | Type        | Required | Description                                       |
| -------------------- | ----------- | -------- | ------------------------------------------------- |
| granularity          | string      | Yes      | Target granularity (enum: host, service_instance) |
| bk_biz_id            | int64       | Yes      | Business ID                                       |
| filter               | object      | No       | Target filter                                     |
| service_template_ids | int64 array | No       | Service template ID list                          |
| module_ids           | int64 array | No       | Module ID list                                    |

**When type is set_template, scope structure:**

Specify target range by set template.

| Parameter        | Type        | Required | Description                                       |
| ---------------- | ----------- | -------- | ------------------------------------------------- |
| granularity      | string      | Yes      | Target granularity (enum: host, service_instance) |
| bk_biz_id        | int64       | Yes      | Business ID                                       |
| filter           | object      | No       | Target filter                                     |
| set_template_ids | int64 array | No       | Set template ID list                              |
| set_ids          | int64 array | No       | Set ID list                                       |

**When type is instance, scope structure:**

Specify target range directly by instance ID.

| Parameter    | Type        | Required | Description                                       |
| ------------ | ----------- | -------- | ------------------------------------------------- |
| granularity  | string      | Yes      | Target granularity (enum: host, service_instance) |
| bk_biz_id    | int64       | Yes      | Business ID                                       |
| filter       | object      | No       | Target filter                                     |
| instance_ids | int64 array | Yes      | Instance ID list (host_id or service_instance_id) |

**When type is dynamic_group, scope structure:**

Specify target range by dynamic group. Note: dynamic_group type only supports host granularity.

| Parameter         | Type         | Required | Description                              |
| ----------------- | ------------ | -------- | ---------------------------------------- |
| granularity       | string       | Yes      | Target granularity (only supports: host) |
| bk_biz_id         | int64        | Yes      | Business ID                              |
| filter            | object       | No       | Target filter                            |
| dynamic_group_ids | string array | Yes      | Dynamic group ID list                    |

### Request Examples

#### Example 1: Using topology path (topo) to specify scope

Create a deploy policy to deploy monitoring collector plugin on all hosts in the entire business.

```json
{
  "name": "Production Monitor Plugin Deploy Policy",
  "description": "Unified deployment of monitoring collector plugin for production environment",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "version": "3.60.3066"
      }
    }
  ],
  "scopes": [
    {
      "type": "topo",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "paths": [
          {
            "topo_obj_id": "biz",
            "topo_inst_id": 100
          }
        ]
      }
    }
  ]
}
```

#### Example 2: Using service template to specify scope

Create a deploy policy to deploy plugin on all service instances under specified service templates.

```json
{
  "name": "Web Service Monitor Plugin Deploy Policy",
  "description": "Deploy monitoring plugin for all service instances under web service templates",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "version": "3.60.3066"
      }
    }
  ],
  "scopes": [
    {
      "type": "service_template",
      "scope": {
        "granularity": "service_instance",
        "bk_biz_id": 100,
        "filter": {},
        "service_template_ids": [1001, 1002]
      }
    }
  ]
}
```

#### Example 3: Using set template to specify scope

Create a deploy policy to deploy plugin on all hosts under specified set templates.

```json
{
  "name": "Test Cluster Monitor Plugin Deploy Policy",
  "description": "Deploy monitoring plugin for all hosts under test cluster templates",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "version": "3.60.3066"
      }
    }
  ],
  "scopes": [
    {
      "type": "set_template",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "set_template_ids": [2001, 2002]
      }
    }
  ]
}
```

#### Example 4: Using instance IDs to directly specify scope

Create a deploy policy to deploy plugin on a specified list of hosts.

```json
{
  "name": "Specific Hosts Monitor Plugin Deploy Policy",
  "description": "Deploy monitoring plugin for specified host list",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "version": "3.60.3066"
      }
    }
  ],
  "scopes": [
    {
      "type": "instance",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "instance_ids": [10001, 10002, 10003]
      }
    }
  ]
}
```

#### Example 5: Using dynamic group to specify scope

Create a deploy policy to deploy plugin on all hosts in dynamic groups.

```json
{
  "name": "Dynamic Group Monitor Plugin Deploy Policy",
  "description": "Deploy monitoring plugin for hosts in dynamic groups",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "version": "3.60.3066"
      }
    }
  ],
  "scopes": [
    {
      "type": "dynamic_group",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "filter": {},
        "dynamic_group_ids": ["group-abc123", "group-def456"]
      }
    }
  ]
}
```

#### Example 6: Project source targets onto placement hosts

This example uses service instances as configuration sources and deploys the corresponding plugin instances on hosts 30001 and 30002.

```json
{
  "name": "Remote Collector Deploy Policy",
  "enabled": true,
  "specs": [
    {
      "type": "project_plugin_pkg_to_hosts",
      "param": {
        "plugin_pkg_name": "bkmonitorbeat",
        "version": "3.60.3066",
        "placement_host_ids": [30001, 30002],
        "custom_config_context": { "interval": 60 }
      }
    }
  ],
  "scopes": [
    {
      "type": "instance",
      "scope": {
        "granularity": "service_instance",
        "bk_biz_id": 100,
        "instance_ids": [1001, 1002]
      }
    }
  ]
}
```

#### Example 7: Declare a plugin sub-configuration template

The target plugin and `collector.conf` template must already exist. This declares a sub-configuration without installing the plugin. Once the policy ID is assigned, its configuration name becomes `collector_deploy_<policyID>.conf`.

```json
{
  "name": "Plugin Sub-configuration Template Policy",
  "enabled": true,
  "specs": [
    {
      "type": "specify_plugin_sub_config_template",
      "param": {
        "plugin_name": "bkmonitorbeat",
        "config_files_detail": [
          { "template_name": "collector.conf", "is_main_config": false }
        ],
        "custom_config_context": { "interval": 60 }
      }
    }
  ],
  "scopes": [
    {
      "type": "instance",
      "scope": {
        "granularity": "host",
        "bk_biz_id": 100,
        "instance_ids": [10001]
      }
    }
  ]
}
```

### Response Example

```json
{
  "code": 0,
  "message": "ok",
  "request_id": "req-123456",
  "data": {
    "deploy_policy_id": 1001
  }
}
```

### Response Parameters

| Parameter  | Type   | Description                          |
| ---------- | ------ | ------------------------------------ |
| code       | int32  | Status code, 0 for success           |
| message    | string | Response message                     |
| request_id | string | Request ID                           |
| error      | object | Error information (empty on success) |
| data       | object | Response data                        |

#### data

| Parameter        | Type  | Description              |
| ---------------- | ----- | ------------------------ |
| deploy_policy_id | int64 | Created deploy policy ID |
