{
  "system_id": "{{ .system.id  }}",
  "enabled": true,
  "operations": [
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "networkarea",
        "name": "管控区域",
        "name_en": "Network Area",
        "description": "管控区域, 用于隔离不同的云区域或IP池",
        "description_en": "Network Area, used to isolate different cloud regions or IP pools",
        "parents": [],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "networkunit",
        "name": "管控单元",
        "name_en": "Network Unit",
        "description": "管控单元, 节点所属的基本单位, 共享同一组上游服务, 归属于管控区域",
        "description_en": "Network Unit, the basic unit of nodes, shares the same upstream services, belongs to Network Area",
        "parents": [
          {
            "system_id": "{{ .system.id }}",
            "id": "networkarea"
          }
        ],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "package_type",
        "name": "资源包类型",
        "name_en": "Package Type",
        "description": "资源包类型",
        "description_en": "Package Type",
        "parents": [],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "package",
        "name": "资源包",
        "name_en": "Package",
        "description": "资源包",
        "description_en": "Package",
        "parents": [
          {
            "system_id": "{{ .system.id }}",
            "id": "package_type"
          }
        ],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
    {
      "operation": "upsert_resource_type",
      "data": {
        "id": "platform_resource",
        "name": "平台资源",
        "name_en": "Platform Resource",
        "description": "平台管理功能的固定枚举资源",
        "description_en": "Fixed enumerated resources for platform management capabilities",
        "parents": [],
        "provider_config": {
          "path": "{{ .provider.path }}"
        }
      }
    },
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
        "id": "networkarea_instance_selection",
        "name": "管控区域",
        "name_en": "Network Area",
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "networkarea"
          }
        ]
      }
    },
    {
      "operation": "upsert_instance_selection",
      "data": {
        "id": "networkunit_instance_selection",
        "name": "管控单元",
        "name_en": "Network Unit",
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "networkarea"
          },
          {
            "system_id": "{{ .system.id }}",
            "id": "networkunit"
          }
        ]
      }
    },
    {
      "operation": "upsert_instance_selection",
      "data": {
        "id": "package_type_instance_selection",
        "name": "资源包类型",
        "name_en": "Package Type",
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "package_type"
          }
        ]
      }
    },
    {
      "operation": "upsert_instance_selection",
      "data": {
        "id": "package_instance_selection",
        "name": "资源包",
        "name_en": "Package",
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "package_type"
          },
          {
            "system_id": "{{ .system.id }}",
            "id": "package"
          }
        ]
      }
    },
    {
      "operation": "upsert_instance_selection",
      "data": {
        "id": "platform_instance_selection",
        "name": "平台资源",
        "name_en": "Platform Resource",
        "tenant_id": {{ .platform_resource.tenant_id | toJson }},
        "resource_type_chain": [
          {
            "system_id": "{{ .system.id }}",
            "id": "platform_resource"
          }
        ]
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