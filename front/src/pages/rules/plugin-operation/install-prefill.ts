import { cloneDeep, isEqual } from 'lodash';

import type { PluginWorkflowOperationInstallParams, PluginWorkflowOperationInstallParamsDeploymentSpec } from '@/@types/plugin_workflow';
import { fetchHostDetails } from '@/services/ip-selector';

export type HistoricalPluginInstall = PluginWorkflowOperationInstallParams;
export type PluginInstallSpec = PluginWorkflowOperationInstallParamsDeploymentSpec;

export interface HistoricalPluginPlatform {
  version: string;
  config: Record<string, unknown>;
  spec: PluginInstallSpec | null;
  needsReview: boolean;
}

export function pluginInstallSpecPayload(spec: PluginInstallSpec): PluginInstallSpec {
  return {
    resource: {
      cpu_limit_percent: Number(spec.resource.cpu_limit_percent),
      mem_limit_percent: Number(spec.resource.mem_limit_percent),
    },
    monitor_policy: {
      restart_type: spec.monitor_policy.restart_type,
      start_check_seconds: Number(spec.monitor_policy.start_check_seconds),
      stop_check_seconds: Number(spec.monitor_policy.stop_check_seconds),
      operate_timeout_seconds: Number(spec.monitor_policy.operate_timeout_seconds),
    },
  };
}

export function validPluginInstallSpecs(specs: Record<string, PluginInstallSpec | null>): boolean {
  return Object.values(specs).every(spec => !spec || (
    Object.values(spec.resource).every(value => value !== '' && value !== null && value !== undefined
      && Number.isFinite(Number(value)) && Number(value) >= 0)
    && ['auto', 'manual'].includes(spec.monitor_policy.restart_type)
    && ['start_check_seconds', 'stop_check_seconds', 'operate_timeout_seconds'].every((field) => {
      const value = spec.monitor_policy[field as keyof typeof spec.monitor_policy];
      return value !== '' && value !== null && value !== undefined && Number.isSafeInteger(Number(value)) && Number(value) >= 0;
    })
  ));
}

// Resolve current host metadata, but never substitute current plugin defaults for historical inputs.
export async function preparePluginInstallPrefill(items: HistoricalPluginInstall[]) {
  const hostIds = [...new Set(items.map(item => item.bk_host_id).filter(id => id > 0))];
  const response = await fetchHostDetails({ hostList: hostIds.map(hostId => ({ hostId })) });
  const details = response?.data || [];
  const hosts = details.filter((host: any) => hostIds.includes(host.host_id || host.bk_host_id)).map((host: any) => ({
    ...host,
    host_id: host.host_id || host.bk_host_id,
    bk_host_id: host.host_id || host.bk_host_id,
    bk_host_innerip: host.ip || '',
    bk_host_innerip_v6: host.ipv6 || '',
    bk_host_name: host.host_name || '',
    bk_networkunit_id: host.bk_networkunit_id ?? -1,
  }));
  const platforms: Record<string, HistoricalPluginPlatform> = {};
  const grouped = new Map<string, HistoricalPluginInstall[]>();
  const unavailableHostIds = items.filter(item => item.bk_host_id <= 0 || item.missing_fields.includes('bk_host_id'))
    .map(item => item.bk_host_id);
  unavailableHostIds.push(...hostIds.filter(id => !hosts.some((host: any) => host.bk_host_id === id)));
  for (const item of items) {
    const host = hosts.find((candidate: any) => candidate.bk_host_id === item.bk_host_id);
    if (!host) continue;
    const platform = `${host.os_type || ''}_${host.cpu_arch || ''}`;
    if (!host.os_type || !host.cpu_arch) unavailableHostIds.push(item.bk_host_id);
    const group = grouped.get(platform) || [];
    group.push(item);
    grouped.set(platform, group);
  }
  for (const [platform, group] of grouped) {
    const first = group[0];
    const sameVersion = group.every(item => item.version === first.version && !item.missing_fields.includes('version'));
    const sameConfig = group.every(item => isEqual(item.custom_config_context, first.custom_config_context)
      && !item.missing_fields.includes('custom_config_context'));
    const sameSpec = group.every(item => isEqual(item.custom_spec, first.custom_spec));
    platforms[platform] = {
      version: sameVersion ? first.version : '',
      config: sameConfig ? cloneDeep(first.custom_config_context || {}) : {},
      spec: sameSpec ? cloneDeep(first.custom_spec || null) : null,
      needsReview: !sameVersion || !sameConfig || !sameSpec || group.some(item => item.missing_fields.length > 0),
    };
  }
  return { hosts, platforms, unavailableHostIds: [...new Set(unavailableHostIds)] };
}
