# specify_plugin_pkg_and_apply_sub_config

## Purpose and applicability

Use this mode to deploy an exporter and configure an existing collector on the same host. Unlike two separate declarations, it reads the exporter's binding **after** preparing the source. The collector must already be installed. This mode does not deploy a remote exporter.

## Input

- Set `plugin_pkg_name` and `version` for the source. Its optional `custom_config_context` applies only to the source.
- Set `apply_plugin_sub_config.plugin_name` to one installed target. Include at least one `config_files_detail` entry with a distinct, nonempty `template_name` and `is_main_config=false`.
- Under `apply_plugin_sub_config`, use `custom_config_context` for target variables. `plugin_info_field_mapping.bind_ip` and `.bind_port` name variables, not literal addresses. Omit an unused mapping. Choose distinct names that do not overwrite custom or reserved variables.

## Minimal payload and curl template

Use your deployment's authenticated API context. Replace the example host, business, package, version, plugin and template with available values. The target template in this example consumes `exporter_ip` and `exporter_port`.

```bash
export BK_NODEMGR_API_BASE="https://bk-nodemgr.example.com"
export BK_BIZ_ID=2
export BK_HOST_ID=10001

CREATE_RESPONSE="$(curl -fsS -X POST "${BK_NODEMGR_API_BASE}/api/v3/deploy_policy/create" \
  -H 'Content-Type: application/json' -d @- <<EOF
{
  "name": "same-host-exporter",
  "description": "Deploy an exporter and configure the local collector",
  "enabled": true,
  "scopes": [{"type": "instance", "scope": {
    "granularity": "host", "bk_biz_id": ${BK_BIZ_ID}, "instance_ids": [${BK_HOST_ID}]
  }}],
  "specs": [{
    "type": "specify_plugin_pkg_and_apply_sub_config",
    "param": {
      "plugin_pkg_name": "example_exporter",
      "version": "1.0.0",
      "apply_plugin_sub_config": {
        "plugin_name": "bkmonitorbeat",
        "config_files_detail": [{"template_name": "example.yaml", "is_main_config": false}],
        "plugin_info_field_mapping": {"bind_ip": "exporter_ip", "bind_port": "exporter_port"}
      }
    }
  }]
}
EOF
)"
DEPLOY_POLICY_ID="$(printf '%s' "$CREATE_RESPONSE" | jq -er '.data.deploy_policy_id')" || exit 1
EXECUTE_RESPONSE="$(curl -fsS -X POST "${BK_NODEMGR_API_BASE}/api/v3/deploy_policy/execute" \
  -H 'Content-Type: application/json' -d "{\"deploy_policy_id\": ${DEPLOY_POLICY_ID}}")"
WORKFLOW_ID="$(printf '%s' "$EXECUTE_RESPONSE" | jq -er '.data.workflow_id')" || exit 1
```

## System interpretation

The source follows [package deployment](specify_plugin_pkg.md) naming. A missing source requires installation, a different version requires an upgrade, and a change to the source configuration alone requires `apply_config`. Only after source preparation succeeds can the target receive the rendered templates. Changes to the same target plugin on a host run serially.

## Immediate output

`deploy_policy_id` identifies the saved declaration. `workflow_id` identifies one execution, not a successful deployment. Follow [Workflow usage](workflow.md) to inspect the parent and its plugin children. The parent waits for dispatched compositions; a failed composition prevents parent success.

## Eventual or machine-visible artifact

Check the generated source instance and the target's managed sub-config files on the selected host. Verify that the collector uses the source's actual binding. Each source instance and template has a separate file identity; changing the port updates that file instead of creating another one.

## Repeat behavior

Preview compares the declared source and target with their current state. When only the target differs, execution skips source deployment. A matching declaration produces no new composition task. This does not deduplicate concurrent execute requests.

## Failure cases and limits

- An absent target, unavailable requested binding, or invalid template can prevent completion. A failed target update does not roll back source deployment.
- Do not mix this declaration with another plugin spec. To revise `specs`, set `fields.specs=true` and send the full list. Keep the type, position, source package, target plugin and existing template names. For an enable-only update, omit `specs`.
- You can append scopes or extend an existing instance list. Removing templates, shrinking or replacing selectors, and setting `ensure_absent=true` are unsupported. If dynamic membership leaves managed files outside the selected targets, resolve the stale configuration before retrying. Disabling a policy does not uninstall the source.

## Contract references

- [Declaration rules](../../concepts/deploy_policy/spec.md#specify_plugin_pkg_and_apply_sub_config) and [absence semantics](../../concepts/deploy_policy/ensure_absent.md)
- [Request fields](../../../proto/backend/api/v3/deploy_policy.proto) and [API envelopes](../../api/swagger/backend/api/v3/deploy_policy.swagger.json)
