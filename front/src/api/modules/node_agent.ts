// gen-api.js 自动生成，请勿手动修改
import { type Config } from '../interceptors';

import type { NodeAgentAssignUnitMultiReq, NodeAgentAssignUnitReq, NodeAgentAssignUnitResp, NodeAgentInstallCheckReq, NodeAgentInstallCheckResp, NodeAgentInstallReq, NodeAgentInstallResp, NodeAgentReconfigReq, NodeAgentReconfigResp, NodeAgentRestartReq, NodeAgentRestartResp, NodeAgentUninstallReq, NodeAgentUninstallResp, NodeAgentUpdateReq, NodeAgentUpdateResp, NodeAgentUpgradeCheckReq, NodeAgentUpgradeCheckResp, NodeAgentUpgradeReq, NodeAgentUpgradeResp } from '@/@types/node_agent';
import Fetch from '@/api/fetch';

const fetch = new Fetch({
  prefix: `${import.meta.env.BK_API_PREFIX}`,
});

export const NodeAgentService = {
  // 批量保存 Agent 节点的 SSH 登录 IP、端口和用户名，不触发重装或远程操作。
  NodeAgentUpdate: async <Request = NodeAgentUpdateReq, ResponseData = NodeAgentUpdateResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/update')(params, config),
  // 批量安装节点 Agent。
  NodeAgentInstall: async <Request = NodeAgentInstallReq, ResponseData = NodeAgentInstallResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/install')(params, config),
  // 批量升级节点 Agent。
  NodeAgentUpgrade: async <Request = NodeAgentUpgradeReq, ResponseData = NodeAgentUpgradeResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/upgrade')(params, config),
  // 批量重启节点 Agent。
  NodeAgentRestart: async <Request = NodeAgentRestartReq, ResponseData = NodeAgentRestartResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/restart')(params, config),
  // 批量重新下发节点 Agent 配置并重启 Agent。
  NodeAgentReconfig: async <Request = NodeAgentReconfigReq, ResponseData = NodeAgentReconfigResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/reconfig')(params, config),
  // 批量卸载节点 Agent。
  NodeAgentUninstall: async <Request = NodeAgentUninstallReq, ResponseData = NodeAgentUninstallResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/uninstall')(params, config),
  // 检查节点 Agent 安装条件。
  NodeAgentInstallCheck: async <Request = NodeAgentInstallCheckReq, ResponseData = NodeAgentInstallCheckResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/install_check')(params, config),
  // 检查节点 Agent 升级条件。
  NodeAgentUpgradeCheck: async <Request = NodeAgentUpgradeCheckReq, ResponseData = NodeAgentUpgradeCheckResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/upgrade_check')(params, config),
  // 为尚未分配管控单元的 Agent 主机批量分配一个管控单元，仅更新节点元数据。
  NodeAgentAssignUnit: async <Request = NodeAgentAssignUnitReq, ResponseData = NodeAgentAssignUnitResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/assign_unit')(params, config),
  // 按主机分组批量分配对应的管控单元，仅更新节点元数据。
  NodeAgentAssignUnitMulti: async <Request = NodeAgentAssignUnitMultiReq, ResponseData = NodeAgentAssignUnitResp['data']>(params?: Request, config?: Config) => await fetch.post<Request, ResponseData>('/api/v3/node/agent/assign_unit_multi')(params, config),
};

