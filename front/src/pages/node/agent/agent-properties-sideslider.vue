<template>
  <Sideslider
    v-model:is-show="isShow"
    :width="640"
    :title="t('platform.nodeMan.agentProperties.title')"
    render-directive="if"
    :before-close="handleBeforeClose"
  >
    <template #default>
      <div class="m-[24px]">
        <dl class="grid grid-cols-[160px_1fr] gap-x-[16px] gap-y-[12px] text-[12px] mb-[24px]">
          <template v-for="item in properties" :key="item.label">
            <dt class="text-[#979BA5]">{{ item.label }}</dt>
            <dd class="m-0 break-all text-[#63656E]">{{ item.value }}</dd>
          </template>
        </dl>
        <p class="text-[12px] text-[#979BA5] mb-[16px]">
          {{ t('platform.nodeMan.agentProperties.metadataOnly') }}
        </p>
        <p v-if="host?.state.node_role !== 'agent'" class="text-[12px] text-[#979BA5] mb-[16px]">
          {{ t('platform.nodeMan.agentProperties.agentRequired') }}
        </p>
        <Form ref="formRef" :model="formData" :rules="rules" form-type="vertical">
          <Form.FormItem
            :label="t('platform.nodeMan.installAgentPage.loginIp')"
            property="login_ip"
            :required="loginChanged"
          >
            <Input v-model="formData.login_ip" :disabled="!canEdit || loading" />
          </Form.FormItem>
          <Form.FormItem
            :label="t('platform.nodeMan.installAgentPage.loginPort')"
            property="login_port"
            :required="loginChanged"
          >
            <Input v-model="formData.login_port" :disabled="!canEdit || loading" />
          </Form.FormItem>
          <Form.FormItem
            :label="t('platform.nodeMan.installAgentPage.loginUser')"
            property="login_user"
            :required="loginChanged"
          >
            <Input v-model="formData.login_user" :disabled="!canEdit || loading" />
          </Form.FormItem>
          <Form.FormItem :label="t('installProxy.operateUser')" property="operate_user">
            <Input v-model="formData.operate_user" :disabled="!canEdit || isWindows || loading" />
            <p class="text-[12px] text-[#979BA5]">
              {{ isWindows ? t('installProxy.operateUserWindowsTip') : t('installProxy.operateUserTip') }}
            </p>
          </Form.FormItem>
        </Form>
        <p v-if="saveError" role="alert" class="text-[12px] text-[#EA3636]">{{ saveError }}</p>
      </div>
    </template>
    <template #footer>
      <div class="flex items-center gap-[8px]">
        <Button v-if="canEdit" theme="primary" :loading="loading" :disabled="!isDirty" @click="handleSave">
          {{ t('action.save') }}
        </Button>
        <span
          v-else-if="host?.state.node_role === 'agent'"
          class="inline-flex items-center auth-lock-wrapper"
          @click="handleAuthClick"
          @mouseenter="authLockMouseEnter($event, false)"
          @mousemove="authLockMouseMove($event, false)"
          @mouseleave="authLockMouseLeave()"
        >
          <Button theme="primary" class="auth-disabled-btn">{{ t('action.save') }}</Button>
        </span>
        <Button :disabled="loading" @click="handleBeforeClose">{{ t('action.cancel') }}</Button>
      </div>
    </template>
  </Sideslider>
</template>

<script setup lang="ts">
import { Button, Form, Input, Sideslider } from 'bkui-vue';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import useAgentProperties from './use-agent-properties';

import { AGENT_NODE_STATUS_LIST } from '@/common/agent-status';
import { formatTimeByTimezone } from '@/common/util';

const isShow = defineModel('isShow', { type: Boolean, default: false });
const props = defineProps<{
  host: Host | null;
  businessName: string;
  networkAreaName: string;
  networkUnitName: string;
}>();
const emit = defineEmits(['updated']);
const { t } = useI18n();
const {
  formRef,
  formData,
  rules,
  loading,
  saveError,
  canEdit,
  isWindows,
  loginChanged,
  isDirty,
  handleSave,
  handleBeforeClose,
  authLockMouseEnter,
  authLockMouseMove,
  authLockMouseLeave,
  handleAuthClick,
} = useAgentProperties(isShow, () => props.host, () => emit('updated'));

const properties = computed(() => {
  const { host } = props;
  if (!host) return [];
  const { info, state } = host;
  const loginModes: Record<string, string> = {
    password: t('authenticationType.password'),
    keyfile: t('authenticationType.keyfile'),
    password_vault: window.PROJECT_CONFIG.PASSWORD_VAULT_NAME || 'password_vault',
  };
  const loginMode = loginModes[info.login_mode] || info.login_mode || '--';
  const status = AGENT_NODE_STATUS_LIST.some(status => status === state.node_status)
    ? t(`platform.nodeMan.agentNodeStatus.${state.node_status}`)
    : state.node_status || '--';
  return [
    { label: 'Host ID', value: host.bk_host_id },
    { label: t('platform.nodeMan.bk_host_name'), value: info.bk_host_name || '--' },
    { label: t('platform.nodeMan.bk_biz_id'), value: props.businessName },
    { label: t('platform.nodeMan.bk_cloud_name'), value: props.networkAreaName },
    { label: t('platform.nodeMan.bk_cloud_unit'), value: props.networkUnitName },
    { label: t('platform.nodeMan.inner_ip'), value: info.bk_host_innerip_list?.join(', ') || '--' },
    { label: t('platform.nodeMan.inner_ipv6'), value: info.bk_host_innerip_v6_list?.join(', ') || '--' },
    { label: t('platform.nodeMan.agentProperties.outerIpv4'), value: info.bk_host_outerip_list?.join(', ') || '--' },
    { label: t('platform.nodeMan.agentProperties.outerIpv6'), value: info.bk_host_outerip_v6_list?.join(', ') || '--' },
    { label: t('platform.nodeMan.os_type'), value: info.os_type || '--' },
    { label: t('platform.nodeMan.cpu_arch'), value: info.cpu_arch || '--' },
    { label: t('platform.nodeMan.agentId'), value: state.bk_agent_id || '--' },
    { label: t('platform.nodeMan.agent_version'), value: state.node_version || '--' },
    { label: t('platform.nodeMan.status'), value: status },
    { label: t('platform.nodeMan.installAgentPage.loginMode'), value: loginMode },
    {
      label: t('platform.nodeMan.agentProperties.credentialStatus'),
      value: typeof info.login_credit_valid === 'boolean'
        ? t(`platform.nodeMan.agentProperties.${info.login_credit_valid ? 'credentialValid' : 'credentialInvalid'}`)
        : '--',
    },
    { label: t('platform.nodeMan.agentProperties.lastSyncAt'), value: formatTimeByTimezone(state.last_sync_at) },
  ];
});
</script>
