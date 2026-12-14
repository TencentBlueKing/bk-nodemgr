import type { Form } from 'bkui-vue';
import { InfoBox, Message } from 'bkui-vue';
import type { Ref } from 'vue';
import { computed, nextTick, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { NodeAgentService } from '@/api/modules/node_agent';
import { VALIDATE_REGEX } from '@/common/const';
import { scrollToFirstErrorByClassNames } from '@/common/util';
import useAuthLock from '@/composables/use-auth-lock';

export default function useAgentProperties(
  isShow: Ref<boolean>,
  getHost: () => Host | null,
  onUpdated: () => void,
) {
  const { t } = useI18n();
  const formRef = ref<InstanceType<typeof Form>>();
  const formData = reactive({ login_ip: '', login_port: '', login_user: '' });
  const originData = ref({ ...formData });
  const loading = ref(false);
  const saveError = ref('');
  const auth = useAuthLock('agent_operate', () => getHost()?.info.bk_biz_id);
  const isAgent = computed(() => getHost()?.state.node_role === 'agent');
  const canEdit = computed(() => isAgent.value && auth.hasAuth.value);
  const isDirty = computed(() => Object.keys(formData)
    .some(key => formData[key as keyof typeof formData] !== originData.value[key as keyof typeof formData]));
  const ipv4 = new RegExp(`^${VALIDATE_REGEX.IPV4}$`);
  const ipv6 = new RegExp(`^${VALIDATE_REGEX.IPV6}$`);
  const isValidLoginIp = (value: string) => {
    if (!value || !/^[\da-f:.]+$/i.test(value)) return false;
    if (value.split(':').some(part => !part.includes('.') && part.length > 4)) return false;
    if (value.includes('.')) {
      const address = value.slice(value.lastIndexOf(':') + 1);
      if (!ipv4.test(address) || address.split('.').some(part => part.length > 1 && part.startsWith('0'))) return false;
      if (!value.includes(':')) return true;
      // An IPv4 tail occupies two IPv6 groups, including in fully expanded addresses.
      return ipv6.test(`${value.slice(0, value.lastIndexOf(':') + 1)}0:0`);
    }
    return ipv6.test(value);
  };
  const rules = computed(() => ({
    login_ip: [{
      validator: isValidLoginIp,
      message: t('platform.nodeMan.agentProperties.invalidLoginIp'),
    }],
    login_port: [{
      validator: (value: string) => /^\d+$/.test(value) && Number(value) >= 1 && Number(value) <= 65535,
      message: t('platform.nodeMan.agentProperties.invalidLoginPort'),
    }],
    login_user: [{
      validator: (value: string) => Boolean(value.trim()),
      message: t('validate.loginUser'),
    }],
  }));

  watch(isShow, async (visible) => {
    const info = visible ? getHost()?.info : null;
    Object.assign(formData, {
      login_ip: info?.login_ip ?? '',
      login_port: info?.login_port ? String(info.login_port) : '',
      login_user: info?.login_user ?? '',
    });
    originData.value = { ...formData };
    saveError.value = '';
    await nextTick();
    formRef.value?.clearValidate();
  }, { immediate: true });

  const handleBeforeClose = (): Promise<boolean> => {
    if (loading.value) return Promise.resolve(false);
    if (!isDirty.value) {
      isShow.value = false;
      return Promise.resolve(true);
    }
    return new Promise((resolve) => {
      InfoBox({
        title: t('dialog.confirmClose'),
        infoType: 'warning',
        onConfirm: () => {
          isShow.value = false;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  };

  const handleSave = async () => {
    const host = getHost();
    if (!host || !canEdit.value || loading.value || !isDirty.value) return;
    loading.value = true;
    saveError.value = '';
    try {
      const valid = await formRef.value?.validate().catch(() => false);
      if (!valid) {
        scrollToFirstErrorByClassNames();
        return;
      }
      if (!canEdit.value) return;
      await NodeAgentService.NodeAgentUpdate({
        host: [{
          bk_host_id: host.bk_host_id,
          login_ip: formData.login_ip,
          login_port: Number(formData.login_port),
          login_user: formData.login_user,
        }],
      });
      originData.value = { ...formData };
      isShow.value = false;
      Message({ theme: 'success', message: t('message.success.edit') });
      onUpdated();
    } catch {
      saveError.value = t('platform.nodeMan.agentProperties.saveFailed');
    } finally {
      loading.value = false;
    }
  };

  return {
    formRef,
    formData,
    rules,
    loading,
    saveError,
    canEdit,
    isDirty,
    handleSave,
    handleBeforeClose,
    authLockMouseEnter: auth.handleMouseEnter,
    authLockMouseMove: auth.handleMouseMove,
    authLockMouseLeave: auth.handleMouseLeave,
    handleAuthClick: auth.handleAuthClick,
  };
}
