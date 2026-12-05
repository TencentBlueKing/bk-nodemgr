// gen-api.js 自动生成，请勿手动修改
// 节点管理租户目录中的一项记录。
export interface TenantInfo {
  // 租户 ID。
  tenant_id: string;
  // 租户名称。
  tenant_name: string;
  // 租户是否启用；已停用租户仍可能保留在目录中。
  enabled: boolean;
}

// 查询租户目录，无筛选参数。
export interface TenantListReq {
}

// 节点管理租户目录响应。
export interface TenantListResp {
  code: number;
  message: string;
  request_id: string;
  error: Error;
  data: TenantListRespData;
  permission: Permission;
}

export interface TenantListRespData {
  // 租户列表。单租户模式仅返回 default。
  items: TenantInfo[];
}

