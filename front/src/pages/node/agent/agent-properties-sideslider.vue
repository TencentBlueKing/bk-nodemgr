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
import { useI18n } from 'vue-i18n';

import useAgentProperties from './use-agent-properties';

const isShow = defineModel('isShow', { type: Boolean, default: false });
const props = defineProps<{
  host: Host | null;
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
</script>
