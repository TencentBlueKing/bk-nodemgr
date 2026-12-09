// gen-api.js 自动生成，请勿手动修改
import { type Config } from '../interceptors';

import type { DeployPolicyDistinctReq, DeployPolicyDistinctResp, DeployPolicyExecuteReq, DeployPolicyExecuteResp, DeployPolicyListReq, DeployPolicyListResp, DeployPolicyWorkflowListReq, DeployPolicyWorkflowListResp } from '@/@types/deploy_policy';
import Fetch from '@/api/fetch';

const fetch = new Fetch({
  prefix: `${import.meta.env.BK_API_PREFIX}`,
});

export const DeployPolicyAPIService = {
  // 查询当前租户部署策略的部署服务单元 ID、启用状态和操作人候选值。
  DistinctDeployPolicy: async <Request = DeployPolicyDistinctReq, ResponseData = DeployPolicyDistinctResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/deploy_policy/distinct')(params, config),
  // 查询部署策略列表。
  ListDeployPolicy: async <Request = DeployPolicyListReq, ResponseData = DeployPolicyListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/deploy_policy/list')(params, config),
  // 触发部署策略执行。
  ExecuteDeployPolicy: async <Request = DeployPolicyExecuteReq, ResponseData = DeployPolicyExecuteResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/deploy_policy/execute')(params, config),
  // 查询部署策略执行记录列表。
  WorkflowList: async <Request = DeployPolicyWorkflowListReq, ResponseData = DeployPolicyWorkflowListResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/deploy_policy/workflow/list')(params, config),
};

