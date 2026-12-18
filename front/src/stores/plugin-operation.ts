import { defineStore } from 'pinia';
import { ref } from 'vue';

import type { PluginWorkflowOperationInstallParamsGetRespData } from '@/@types/plugin_workflow';

export const usePluginOperationStore = defineStore('plugin-operation', () => {
  /** 缓存的参数配置副本（platform → formValues），供跨页面粘贴 */
  const cachedConfig = ref<Record<string, Record<string, any>> | null>(null);

  function setCopiedConfig(data: Record<string, Record<string, any>>) {
    cachedConfig.value = JSON.parse(JSON.stringify(data));
  }

  function getCopiedConfig(): Record<string, Record<string, any>> | null {
    return cachedConfig.value;
  }

  function clearCopiedConfig() {
    cachedConfig.value = null;
  }

  // One-shot in-memory handoff: custom configuration must not be written into URLs or browser storage.
  const installPrefill = ref<PluginWorkflowOperationInstallParamsGetRespData | null>(null);
  function saveInstallPrefill(prefill: PluginWorkflowOperationInstallParamsGetRespData) {
    installPrefill.value = prefill;
  }
  function consumeInstallPrefill() {
    const prefill = installPrefill.value;
    installPrefill.value = null;
    return prefill;
  }

  return {
    cachedConfig, setCopiedConfig, getCopiedConfig, clearCopiedConfig, saveInstallPrefill, consumeInstallPrefill,
  };
});
