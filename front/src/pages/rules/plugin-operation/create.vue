<template>
  <div class="create-plugin-operation">
    <!-- 步骤条 -->
    <div class="steps-wrapper px-[24px] py-[16px] bg-[#fff]">
      <div class="steps-bar flex items-center justify-center">
        <div
          v-for="(step, index) in stepList"
          :key="step.key"
          class="step-item flex items-center cursor-pointer"
          :class="{ 'mr-[0px]': index === stepList.length - 1 }"
          @click="handleStepClick(index)"
        >
          <div
            class="step-circle w-[24px] h-[24px] rounded-full flex items-center justify-center text-[12px] shrink-0"
            :class="getStepClass(index)"
          >
            <i v-if="index < currentStep" class="nodeman-icon nc-check-small text-[14px]"></i>
            <span v-else>{{ index + 1 }}</span>
          </div>
          <span
            class="step-label text-[14px] ml-[8px] whitespace-nowrap"
            :class="{
              'text-[#3A84FF] font-bold': index === currentStep,
              'text-[#313238]': index < currentStep,
              'text-[#979BA5]': index > currentStep,
            }"
          >{{ step.label }}</span>
          <div
            v-if="index < stepList.length - 1"
            class="step-line w-[80px] h-[1px] mx-[16px]"
            :class="index < currentStep ? 'bg-[#3A84FF]' : 'bg-[#DCDEE5]'"
          ></div>
        </div>
      </div>
    </div>

    <div v-if="isHistoricalInstall" class="mx-[24px] mt-[16px] p-[12px] bg-[#F0F8FF] text-[12px]">
      {{ $t('pluginHistoryInstall.notice') }}
      <p v-if="prefillError">{{ prefillError }}</p>
      <p>{{ $t('pluginHistoryInstall.review') }}</p>
      <Checkbox v-if="prefillNeedsReview" v-model="historicalReviewed">
        {{ $t('pluginHistoryInstall.confirmReview') }}
      </Checkbox>
    </div>
    <!-- 步骤内容 -->
    <div
      v-if="prefillReady"
      class="step-content px-[24px] pt-[16px] pb-[20px] overflow-auto"
      :style="{ height: contentHeight }"
    >
      <!-- 步骤1: 部署目标 -->
      <StepDeployTarget
        v-show="currentStep === 0"
        ref="deployTargetRef"
        v-model:formData="formData"
        :initial-plugin-name="currentPluginName"
        :operation-type="operationType"
        :historical-platforms="historicalPlatforms"
      />

      <!-- 步骤2: 参数配置 -->
      <StepParamConfig
        v-show="currentStep === 1 && !isSimpleOperation"
        ref="paramConfigRef"
        v-model:formValues="formData.paramConfig"
        :plugin-name="formData.pluginName || ''"
        :platform-versions="deployTargetRef?.systemData || []"
        :require-loaded="isHistoricalInstall"
      />

      <HistoricalSpecEditor
        v-if="isHistoricalInstall && currentStep === 1"
        v-model="historicalSpecs"
        :platforms="(deployTargetRef?.systemData || []).map(item => item.os)"
      />

      <!-- 步骤3: 执行预览 -->
      <StepExecPreview
        v-show="currentStep === lastStepIndex"
        :form-data="formData"
        :operation-type="operationType"
        :platform-versions="isHistoricalInstall ? deployTargetRef?.systemData : undefined"
      />
    </div>

    <!-- 底部操作按钮 -->
    <div class="footer fixed bottom-0 left-[260px] right-0 h-[48px] bg-[#fff] border-t border-[#DCDEE5] flex items-center pl-[24px] pr-[24px] z-[100]">
      <!-- 有权限：正常提交按钮 -->
      <Button
        v-if="currentStep === stepList.length - 1 && hasPluginOperateAuth"
        class="mr-[8px] w-[88px]"
        theme="primary"
        @click="handleSubmit"
      >
        {{ $t('pluginOperation.preview.submitStrategy') }}
      </Button>
      <!-- 无权限：灰色 + hover 锁 + 点击申请权限 -->
      <span
        v-else-if="currentStep === stepList.length - 1"
        class="inline-flex items-center auth-lock-wrapper mr-[8px]"
        @click="handleAuthClick"
        @mouseenter="authLockMouseEnter($event, false)"
        @mousemove="authLockMouseMove($event, false)"
        @mouseleave="authLockMouseLeave()"
      >
        <Button class="auth-disabled-btn w-[88px]">
          {{ $t('pluginOperation.preview.submitStrategy') }}
        </Button>
      </span>
      <Button
        v-if="currentStep < stepList.length - 1"
        class="mr-[8px] w-[88px]"
        theme="primary"
        @click="handleNext"
      >
        {{ $t('pluginOperation.action.nextStep') }}
      </Button>
      <Button
        v-if="currentStep > 0"
        class="mr-[8px] w-[88px]"
        @click="handlePrev"
      >
        {{ $t('pluginOperation.action.prevStep') }}
      </Button>
      <Button class="w-[88px]" @click="handleBack">
        {{ $t('pluginOperation.action.cancel') }}
      </Button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { Button, Checkbox, Message } from 'bkui-vue';
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import HistoricalSpecEditor from './historical-spec-editor.vue';
import type { HistoricalPluginPlatform, PluginInstallSpec } from './install-prefill';
import { pluginInstallSpecPayload, preparePluginInstallPrefill, validPluginInstallSpecs } from './install-prefill';
import StepDeployTarget from './steps/step-deploy-target.vue';
import StepExecPreview from './steps/step-exec-preview.vue';
import StepParamConfig from './steps/step-param-config.vue';

import type { PluginUpgradeReqUpgradeInfo } from '@/@types/plugin';
import { PluginAPIService } from '@/api/modules/plugin';
import { scrollToFirstErrorByClassNames } from '@/common/util';
import useAuthLock from '@/composables/use-auth-lock';
import { setBizId } from '@/services/ip-selector';
import { useMainStore } from '@/stores/main';
import { usePluginOperationStore } from '@/stores/plugin-operation';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const mainStore = useMainStore();

const currentStep = ref(0);
// 从路由 query 获取操作类型和插件名称
const operationType = ref((route.query.operationType as string) || '');
const currentPluginName = ref((route.query.pluginName as string) || '');

const formData = reactive({
  strategyName: '', // 保留字段兼容 model 类型
  pluginName: currentPluginName.value,
  selectedHosts: [] as any[],
  selectedVersion: '',
  paramConfig: {} as Record<string, any>,
});

const isHistoricalInstall = route.query.fromHistory === '1' && operationType.value === 'install';
const prefillReady = ref(!isHistoricalInstall);
const prefillError = ref('');
const prefillNeedsReview = ref(false);
const historicalReviewed = ref(false);
const historicalPlatforms = ref<Record<string, HistoricalPluginPlatform>>();
const historicalSpecs = ref<Record<string, PluginInstallSpec | null>>({});

onMounted(async () => {
  if (!isHistoricalInstall) return;
  const prefill = usePluginOperationStore().consumeInstallPrefill();
  if (!prefill?.items.length || prefill.type !== 'install_plugin'
    || prefill.items.some(item => item.plugin_name !== currentPluginName.value)) {
    prefillError.value = t('pluginHistoryInstall.expired');
    return;
  }
  try {
    setBizId(mainStore.selectedBusinessId);
    const prepared = await preparePluginInstallPrefill(prefill.items);
    if (prepared.unavailableHostIds.length || prepared.hosts.length === 0) {
      prefillError.value = t('pluginHistoryInstall.hostUnavailable');
      return;
    }
    formData.selectedHosts = prepared.hosts;
    historicalPlatforms.value = prepared.platforms;
    for (const [platform, values] of Object.entries(prepared.platforms)) {
      formData.paramConfig[platform] = values.config;
      historicalSpecs.value[platform] = values.spec;
    }
    prefillNeedsReview.value = Object.values(prepared.platforms).some(item => item.needsReview);
    prefillReady.value = true;
  } catch {
    prefillError.value = t('pluginHistoryInstall.loadFailed');
  }
});

// ===== plugin_operate 权限控制（提交按钮）：按预览列表选中主机所属业务判断 =====
const {
  hasAuth: hasPluginOperateAuth,
  handleMouseEnter: authLockMouseEnter,
  handleMouseMove: authLockMouseMove,
  handleMouseLeave: authLockMouseLeave,
  handleAuthClick,
} = useAuthLock('plugin_operate', () => {
  const bizIds = formData.selectedHosts
    .map((h: any) => h.bk_biz_id ?? h.meta?.bk_biz_id)
    .filter((id: any) => id != null && id !== '' && id !== 0);
  return bizIds.length ? [...new Set(bizIds)] : mainStore.selectedBusinessId;
});

// 操作类型映射显示名称
const operationTypeLabel = computed(() => {
  const map: Record<string, string> = {
    install: t('pluginManagement.plugin.operate.install'),
    upgrade: t('pluginManagement.plugin.operate.upgrade'),
    reload: t('pluginManagement.plugin.operate.reload'),
    start: t('pluginManagement.plugin.operate.start'),
    restart: t('pluginManagement.plugin.operate.restart'),
    stop: t('pluginManagement.plugin.operate.stop'),
    reinstall: t('pluginManagement.plugin.operate.reinstall'),
  };
  return map[operationType.value] || t('pluginOperation.createStrategy');
});

// 头部标题：如 "Plugin Install" / "安装插件"
const headerTitle = computed(() => {
  if (operationType.value) {
    const pluginName = formData.pluginName || currentPluginName.value;
    return pluginName ? `${operationTypeLabel.value} ${pluginName}` : operationTypeLabel.value;
  }
  return t('pluginOperation.createStrategy');
});
const deployTargetRef = ref<InstanceType<typeof StepDeployTarget> | null>(null);
const paramConfigRef = ref<InstanceType<typeof StepParamConfig> | null>(null);

const contentHeight = computed(() => `${mainStore.windowInnerHeight - 160 - 48 - (mainStore.noticeShow ? 40 : 0)}px`);

// 启动、重启和停止操作不需要参数配置步骤
const isSimpleOperation = computed(() => ['start', 'restart', 'stop'].includes(operationType.value));
// 最后一步的步骤索引（简单操作跳过参数配置，只有2步）
const lastStepIndex = computed(() => stepList.value.length - 1);

const stepList = computed(() => {
  const steps = [
    { key: 'deployTarget', label: t('pluginOperation.steps.deployTarget') },
    { key: 'paramConfig', label: t('pluginOperation.steps.paramConfig') },
    { key: 'execPreview', label: t('pluginOperation.steps.execPreview') },
  ];
  if (isSimpleOperation.value) {
    // 启动/重启/停止：跳过参数配置
    return steps.filter(s => s.key !== 'paramConfig');
  }
  return steps;
});

const getStepClass = (index: number) => {
  if (index < currentStep.value) {
    return 'bg-[#3A84FF] text-[#fff]';
  }
  if (index === currentStep.value) {
    return 'bg-[#3A84FF] text-[#fff]';
  }
  return 'bg-[#F0F1F5] text-[#979BA5]';
};

const handleStepClick = (index: number) => {
  // 只允许点击已完成的步骤或当前步骤的下一步
  if (index <= currentStep.value) {
    currentStep.value = index;
  }
};

const handleNext = async () => {
  if (!prefillReady.value) return;
  if (currentStep.value === 0) {
    // 校验第一步（部署目标）
    const valid = await deployTargetRef.value?.validate();
    if (!valid) {
      scrollToFirstErrorByClassNames();
      return;
    }
  }
  if (currentStep.value === 1 && isHistoricalInstall && !validPluginInstallSpecs(historicalSpecs.value)) {
    Message({ theme: 'warning', message: t('pluginHistoryInstall.invalidSpec') });
    return;
  }
  if (currentStep.value === 1 && isHistoricalInstall && prefillNeedsReview.value && !historicalReviewed.value) {
    Message({ theme: 'warning', message: t('pluginHistoryInstall.confirmReview') });
    return;
  }
  if (currentStep.value === 1 && !isSimpleOperation.value) {
    // 校验第二步（参数配置），启动/重启/停止跳过此步骤
    const valid = await paramConfigRef.value?.validate();
    if (!valid) {
      scrollToFirstErrorByClassNames();
      return;
    }
  }
  if (currentStep.value < stepList.value.length - 1) {
    currentStep.value += 1;
    // 进入参数配置步骤时，加载各平台的配置变量
    if (!isSimpleOperation.value && currentStep.value === 1) {
      paramConfigRef.value?.load();
    }
  }
};

const handlePrev = () => {
  if (currentStep.value > 0) {
    currentStep.value -= 1;
  }
};

const handleSubmit = async () => {
  try {
    if (!prefillReady.value || (prefillNeedsReview.value && !historicalReviewed.value)) return;
    if (isHistoricalInstall && (!await deployTargetRef.value?.validate()
      || !await paramConfigRef.value?.validate())) return;
    if (isHistoricalInstall && !validPluginInstallSpecs(historicalSpecs.value)) {
      Message({ theme: 'warning', message: t('pluginHistoryInstall.invalidSpec') });
      return;
    }
    const hosts = formData.selectedHosts;
    if (!formData.pluginName?.trim()) {
      Message({ theme: 'warning', message: t('platform.nodeMan.pluginOperation.form.pluginNameRequired') });
      return;
    }
    if (!hosts.length) {
      Message({ theme: 'warning', message: t('common.selectedCount', { count: 0 }) });
      return;
    }

    // 获取参数配置相关信息
    const paramConfig = formData.paramConfig || {};
    // 获取每个平台的版本映射（platform → version）
    const systemData = deployTargetRef.value?.systemData || [];
    const versionMap: Record<string, string> = {};
    systemData.forEach((item: { os: string; version: string }) => {
      if (item.os && item.version) {
        versionMap[item.os] = item.version;
      }
    });

    // 构建平台匹配：用 host 的 os_type + cpu_arch 拼接成 platform key（如 "linux_x86_64"）精确匹配
    const allPlatformKeys = [...new Set([...Object.keys(paramConfig), ...Object.keys(versionMap)])];
    const getMatchedPlatform = (osType: string, cpuArch: string): string => {
      if (osType && cpuArch) {
        const platformKey = `${osType}_${cpuArch}`;
        if (allPlatformKeys.includes(platformKey)) {
          return platformKey;
        }
      }
      // 回退：尝试用 os_type 前缀匹配
      if (osType) {
        const matched = allPlatformKeys.find(key => key.startsWith(`${osType}_`));
        if (matched) return matched;
      }
      return allPlatformKeys[0] || '';
    };

    // 构造插件参数：每个 host 带上对应 platform 的 version 和 custom_config_context
    const pluginName = formData.pluginName?.trim() || currentPluginName.value;
    const buildBasePluginInfo = (host: any) => {
      const hostOsType = host.os_type || '';
      const hostCpuArch = host.cpu_arch || '';
      const matchedPlatform = isHistoricalInstall ? `${hostOsType}_${hostCpuArch}` : getMatchedPlatform(hostOsType, hostCpuArch);
      return {
        bk_host_id: host.bk_host_id || host.host_id,
        plugin_name: pluginName,
        version: versionMap[matchedPlatform] || (isHistoricalInstall ? '' : formData.selectedVersion) || '',
        custom_config_context: paramConfig[matchedPlatform] || {},
        ...(isHistoricalInstall && historicalSpecs.value[matchedPlatform]
          ? { custom_spec: pluginInstallSpecPayload(historicalSpecs.value[matchedPlatform]!) } : {}),
      };
    };

    const installPayload = hosts.map(host => buildBasePluginInfo(host));
    const upgradePayload: PluginUpgradeReqUpgradeInfo[] = hosts.map(host => buildBasePluginInfo(host));

    let res: { workflow_id: string };
    // 根据操作类型调用不同 API
    if (operationType.value === 'upgrade') {
      res = await PluginAPIService.UpgradePlugin({ plugin: upgradePayload });
    } else if (operationType.value === 'restart') {
      // 重启只需 bk_host_id + plugin_name
      res = await PluginAPIService.RestartPlugin({
        plugin: hosts.map((host: any) => ({
          bk_host_id: host.bk_host_id || host.host_id,
          plugin_name: pluginName,
        })),
      });
    } else if (operationType.value === 'start') {
      // 启动只需 bk_host_id + plugin_name
      res = await PluginAPIService.StartPlugin({
        plugin: hosts.map((host: any) => ({
          bk_host_id: host.bk_host_id || host.host_id,
          plugin_name: pluginName,
        })),
      });
    } else if (operationType.value === 'stop') {
      // 停止只需 bk_host_id + plugin_name
      res = await PluginAPIService.StopPlugin({
        plugin: hosts.map((host: any) => ({
          bk_host_id: host.bk_host_id || host.host_id,
          plugin_name: pluginName,
        })),
      });
    } else {
      // 默认安装/重装（重装也调 InstallPlugin，由后端判断已有插件时执行重装逻辑）
      res = await PluginAPIService.InstallPlugin({ plugin: installPayload });
    }

    // 操作成功 → 跳转到任务详情
    if (res?.workflow_id) {
      Message({ theme: 'success', message: t('pluginManagement.plugin.operate.operateSuccess') });
      router.push({
        name: 'taskDetail',
        params: { taskId: res.workflow_id },
        query: { active: 'plugin' },
      });
    }
  } catch (e) {
    console.error('Plugin operation failed:', e);
  }
};

const handleBack = () => {
  if (isHistoricalInstall) {
    router.back();
    return;
  }
  if (operationType.value) {
    // 从插件列表页跳转来的，返回插件列表
    router.push({ name: 'plugin' });
  } else {
    router.push({ name: 'pluginStrategy' });
  }
};

// 动态修改路由 meta.title，让 PageHeader 显示正确的操作标题
const originalTitle = route.meta.title;
onMounted(() => {
  if (operationType.value) {
    // 直接设置为翻译后的文本，$t 找不到 key 时会 fallback 到原文
    route.meta.title = headerTitle.value;
  }
});
onBeforeUnmount(() => {
  // 离开页面时恢复原始 title
  route.meta.title = originalTitle;
});
</script>

<style lang="postcss" scoped>
.create-plugin-operation {
  background: #f5f7fa;
}
.step-content {
  background: #f5f7fa;
}
</style>
