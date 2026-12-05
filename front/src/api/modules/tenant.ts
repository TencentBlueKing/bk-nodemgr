// gen-api.js 自动生成，请勿手动修改
import { type Config } from '../interceptors';

import type { TenantListReq, TenantListResp } from '@/@types/tenant';
import Fetch from '@/api/fetch';

const fetch = new Fetch({
  prefix: `${import.meta.env.BK_API_PREFIX}`,
});

export const TenantService = {
  // 查询节点管理已同步的租户目录。
  //
  // 查询租户目录需要系统访问权限；多租户模式仅 system 租户可调用，单租户模式仅
  // default 租户可调用。
  TenantList: async <Request = TenantListReq, ResponseData = TenantListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/tenant/list')(params, config),
};

