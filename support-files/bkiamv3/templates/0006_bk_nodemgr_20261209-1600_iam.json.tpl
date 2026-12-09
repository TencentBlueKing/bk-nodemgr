{
  "system_id": "{{ .system.id }}",
  "enabled": true,
  "operations": [
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "deploy_policy",
        "name": "部署策略",
        "name_en": "Deploy Policy",
        "description": "租户内的部署策略",
        "description_en": "Deploy policies in the current tenant",
        "parents": [],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
    {
      "operation": "upsert_instance_selection",
      "data": {
        "id": "deploy_policy_instance_selection",
        "name": "部署策略",
        "name_en": "Deploy Policy",
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "deploy_policy"
          }
        ]
      }
    }
  ]
}
