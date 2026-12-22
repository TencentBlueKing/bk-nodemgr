<template>
  <div class="bg-[#fff] p-[24px] mt-[16px]">
    <h3 class="text-[16px] mb-[16px]">{{ $t('pluginHistoryInstall.spec') }}</h3>
    <div v-for="platform in platforms" :key="platform" class="mb-[20px]">
      <h4 class="mb-[8px]">{{ platform.replace('_', '/') }}</h4>
      <Checkbox :model-value="!!specs[platform]" @change="(enabled: boolean) => toggleSpec(platform, enabled)">
        {{ $t('pluginHistoryInstall.customSpec') }}
      </Checkbox>
      <Form v-if="specs[platform]" :model="specs[platform]" form-type="vertical" class="mt-[12px]">
        <Form.FormItem v-for="field in resourceFields" :key="field" :label="$t(`pluginHistoryInstall.${field}`)">
          <Input v-model="specs[platform]!.resource[field]" type="number" :min="0" />
        </Form.FormItem>
        <Form.FormItem :label="$t('pluginHistoryInstall.restart_type')">
          <Select v-model="specs[platform]!.monitor_policy.restart_type">
            <Select.Option id="auto" name="auto" />
            <Select.Option id="manual" name="manual" />
          </Select>
        </Form.FormItem>
        <Form.FormItem v-for="field in timeFields" :key="field" :label="$t(`pluginHistoryInstall.${field}`)">
          <Input v-model="specs[platform]!.monitor_policy[field]" type="number" :min="0" :precision="0" />
        </Form.FormItem>
      </Form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Checkbox, Form, Input, Select } from 'bkui-vue';

import type { PluginInstallSpec } from './install-prefill';

const specs = defineModel<Record<string, PluginInstallSpec | null>>({ required: true });
defineProps<{ platforms: string[] }>();
const resourceFields = ['cpu_limit_percent', 'mem_limit_percent'] as const;
const timeFields = ['start_check_seconds', 'stop_check_seconds', 'operate_timeout_seconds'] as const;
function toggleSpec(platform: string, enabled: boolean) {
  specs.value[platform] = enabled ? {
    resource: { cpu_limit_percent: 0, mem_limit_percent: 0 },
    monitor_policy: { restart_type: 'auto', start_check_seconds: 5, stop_check_seconds: 0, operate_timeout_seconds: 0 },
  } : null;
}
</script>
