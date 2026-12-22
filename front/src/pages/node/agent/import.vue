<template>
  <Sideslider
    v-model:is-show="isShow"
    :title="$t('route.installReinstallAgent')"
    width="1366"
    render-directive="if"
    :before-close="handleBeforeClose"
  >
    <div class="py-[20px] px-[40px]">
      <setup-tip @show-setting="handleShowSetting"></setup-tip>
      <div class="mt-[24px]">
        <Form ref="formRef" :model="formData" :rules="rules">
          <Form.FormItem
            :label="$t('platform.nodeMan.installAgentPage.type')"
            label-width="100"
            required
          >
            <install-type current-node-type="agent" @change="handleChange"></install-type>
          </Form.FormItem>
          <Form.FormItem
            :label="$t('platform.nodeMan.installAgentPage.info')"
            label-width="100"
            required
          >
            <Loading :loading="loading">
              <install-table
                ref="installTableRef"
                v-model:data="formData.info"
                :is-reinstall="true"
                :current-settings="tableSetting"
                :max-height="640"
              ></install-table>
            </Loading>
          </Form.FormItem>
          <Form.FormItem label-width="100">
            <Button
              text
              theme="primary"
              class="text-[14px]"
              @click="isAdvancedShow = !isAdvancedShow"
            >
              <span class="mr-[8.5px] text-[14px]">{{ $t('platform.nodeMan.installAgentPage.AdvancedOptions') }}</span>
              <angle-double-down-line
                :class="['text-[14px]', { 'transform rotate-180': isAdvancedShow }]"
              />
            </Button>
          </Form.FormItem>
          <Form.FormItem
            v-if="isAdvancedShow"
            :label="$t('platform.nodeMan.installAgentPage.version')"
            label-width="100"
            required
          >
            <div class="w-[568px]">
              <Table
                :data="systemData"
                :border="true"
                width="568"
                :empty-text="$t('platform.nodeMan.installAgentPage.noAvailableVersion')">
                <TableColumn
                  field="os"
                  :title="$t('platform.nodeMan.installAgentPage.osArch')"
                  width="200"
                >
                  <template #default="{ row }">
                    {{ row.os?.replace('_', '/') }}
                  </template>
                </TableColumn>
                <TableColumn
                  field="version"
                  :title="$t('platform.nodeMan.installAgentPage.packageVersion')"
                  width="368"
                >
                  <template #header>
                    <span class="mr-[2px]">{{ $t('platform.nodeMan.installAgentPage.packageVersion') }}</span>
                    <span class="mr-[10px] w-[14px] text-[#ea3636]">*</span>
                    <Button text @click="handleBatchEditVersion">
                      <i class="nodeman-icon nc-bulk-edit cursor-pointer"></i>
                    </Button>
                  </template>
                  <template #default="{ row }">
                    <Validate
                      :value="row.version"
                      required
                      :ref="(el) => setInputRef(row.os, el)"
                    >
                      <Input
                        :model-value="row.version"
                        :placeholder="$t('platform.nodeMan.installAgentPage.placeholder.select')"
                        @click="handleChooseVersion(row)"
                      />
                    </Validate>
                  </template>
                </TableColumn>
              </Table>
            </div>
          </Form.FormItem>
        </Form>
      </div>
    </div>
    <template #footer>
      <div class="flex mt-[32px] ml-[115px]">
        <Button
          class="w-[100px] mr-[8px]"
          theme="primary"
          @click="handlePreview"
        >
          <span>{{ $t("platform.nodeMan.installAgentPage.button.install") }}</span>
          <span
            class="mx-[8px] px-[6px] bg-[#e1ecff] rounded-[8px] text-[#3a84ff] text-[12px] h-[16px] leading-[16px]"
          >
            {{ formData.info.length }}
          </span>
        </Button>
        <Button class="w-[88px]" @click="handleBeforeClose">{{ $t("action.cancel") }}</Button>
      </div>
    </template>
    <preview
      v-model:is-show="previewData.isShow"
      :data="previewData.data"
      :is-manual="activeInstallType === 'manual'"
      @close="isShow = false"
    ></preview>
    <choose-version-dialog
      v-model:is-show="isShowDialog"
      :data="dialogData"
      :batch="isBatch"
      :release-type="'agent'"
      @confirm="handleConfirmVersion"
    ></choose-version-dialog>
  </Sideslider>
</template>
<script lang="ts" setup>
import { Button, Form, InfoBox, Input, Loading, Select, Sideslider, Upload } from 'bkui-vue';
import { AngleDoubleDownLine } from 'bkui-vue/lib/icon';
import { cloneDeep } from 'lodash';
import type { PropType } from 'vue';
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { Table, TableColumn } from '@blueking/table';

import Preview from './preview.vue';

import type { AgentInstallInfo } from '@/@types/node_agent.d';
import { PackageService } from '@/api/modules/pkg';
import { TopoService } from '@/api/modules/topo';
import { PACKAGE_GENERATION } from '@/common/const';
import { encrypt, initPublicKey } from '@/common/crypto';
import { getDefaultLoginMode, resolveLoginMode, resolveReinstallInstallMethod, scrollToFirstErrorByClassNames } from '@/common/util';
import Validate from '@/components/validate.vue';
import { useMainStore } from '@/stores/main';

const isShow = defineModel<boolean>('isShow', { default: false });
const props = defineProps({
  data: {
    type: Array as PropType<Host[]>,
    default: [],
  },
  isCrossPageSelection: {
    type: Boolean,
    default: false,
  },
  params: {
    type: Object,
    default: () => ({}),
  },
});
const { t } = useI18n();
const mainStore = useMainStore();
const showRightPanel = ref(false);
const initData = {
  login_credit_valid: false,
  bk_addressing: 'static',
  bk_host_innerip: '',
  bk_host_innerip_v6: '',
  os_type: '',
  login_ip: '',
  login_port: '',
  login_user: '',
  login_mode: getDefaultLoginMode(),
  login_password: '',
  login_key_file: '',
  bk_networkarea_id: '',
  bk_networkarea_name: '',
  bk_networkunit_id: '',
  bk_networkunit_name: '',
  bk_biz_id: '',
  bk_host_id: '',
  re_register: false,
  install_pre_ordered_plugins: true,
  is_sudo: false,
  install_method: 'ssh',
  credit: '',
};
const formData = reactive({
  type: '',
  bk_host_name: '',
  info: [cloneDeep(initData)] as AgentInstallInfo[],
});
const previewData = reactive({
  isShow: false,
  data: null,
});
const rules = {};
const isAdvancedShow = ref(false);
// 安装方式
const activeInstallType = computed(() => mainStore.agentSetupType);

// 系统版本
const systemData = ref<Array<{ os: string; version: string }>>([]);

const getVersions = async () => {
  const res = await PackageService.ListReleaseAgentBrief({
    page: { limit: 500, offset: 0 },
    generation: PACKAGE_GENERATION,
    exact_include_conditions: {
      release_type: ['agent'],
      enabled: [true],
    },
  }).catch(() => ({
    total: 0,
    items: [],
  }));
  const enabledItems = res.items.filter(item => item.enabled && item.os_type && item.cpu_arch);
  const osKeys = [...new Set(enabledItems.map(item => `${item.os_type}_${item.cpu_arch}`))];
  systemData.value = osKeys.map(os => ({ os, version: '' }));
};

const tableSetting = reactive({
  fields: [
    { title: t('platform.nodeMan.installAgentPage.business'), field: 'bk_biz_id' },
    { title: t('platform.nodeMan.bk_cloud_name'), field: 'bk_networkarea_name' },
    { title: t('platform.nodeMan.bk_cloud_unit'), field: 'bk_networkunit_id' },
    { title: t('platform.nodeMan.inner_ip'), field: 'bk_host_innerip' },
    { title: t('platform.nodeMan.inner_ipv6'), field: 'bk_host_innerip_v6' },
    { title: t('components.installTable.addressingMode'), field: 'bk_addressing' },
    { title: t('platform.nodeMan.os_type'), field: 'os_type' },
    { title: t('platform.nodeMan.installAgentPage.loginIp'), field: 'login_ip' },
    { title: t('platform.nodeMan.installAgentPage.loginPort'), field: 'login_port' },
    { title: t('platform.nodeMan.installAgentPage.loginUser'), field: 'login_user' },
    { title: t('components.installTable.isSudo'), field: 'is_sudo' },
    { title: t('platform.nodeMan.installAgentPage.loginMode'), field: 'login_mode' },
    { title: t('platform.nodeMan.installAgentPage.passwordKey'), field: 'credit' },
    { title: t('components.installTable.installPreOrderedPlugins'), field: 'install_pre_ordered_plugins' },
    { title: t('components.installTable.reRegisterAgentId'), field: 're_register' },
    { title: t('components.installTable.installMethod'), field: 'install_method' },
  ],
  checked: [
    'bk_biz_id',
    'bk_networkarea_name',
    'bk_networkunit_id',
    'bk_host_innerip',
    'bk_host_innerip_v6',
    'bk_addressing',
    'os_type',
    'login_port',
    'login_ip',
    'login_user',
    'is_sudo',
    'login_mode',
    'credit',
  ],
  disabled: ['os_type', 'login_port', 'login_user', 'login_mode', 'credit'],
  size: 'medium',
});

const normalizeNetworkUnitId = (id: unknown) => {
  if (id === '' || id === null || id === undefined) return '';
  return Number(id) === -1 ? '' : String(id);
};

const loading = ref(false);
// 显示侧边栏安装策略
const handleShowPanel = () => {
  showRightPanel.value = true;
};

// 切换安装方式
const handleChange = (value: string) => {
  formRef.value?.clearValidate();
};

const isShowDialog = ref(false);
const dialogData = ref([{
  os: '',
  version: '',
}]);
const isBatch = ref(false);
const handleChooseVersion = (row: { version: string; os: string }) => {
  isShowDialog.value = true;
  dialogData.value = [row];
  isBatch.value = false;
};
// 批量选择版本
const handleBatchEditVersion = () => {
  isShowDialog.value = true;
  dialogData.value = systemData.value;
  isBatch.value = true;
};
const handleConfirmVersion = (data: any[]) => {
  systemData.value.forEach((sys: { version: string; os: string }) => {
    const find = data.find(item => sys.os === `${item.os_type}_${item.cpu_arch}`);
    if (find) {
      sys.version = find.version;
    }
  });
  isBatch.value = false;
};

const inputRefs = ref<Map<string, InstanceType<typeof Validate>>>(new Map());
const setInputRef = (
  os: string,
  el: InstanceType<typeof Validate> | null,
) => {
  if (el) {
    inputRefs.value.set(os, el);
  } else {
    inputRefs.value.delete(os);
  }
};
const systemValidate = async () => {
  const refs = Array.from(inputRefs.value.values());
  const validate = [];
  for (const item of refs) {
    validate.push(item.validate('blur'));
  }
  const result = await Promise.all(validate);
  return result.every(item => item);
};

const formRef = ref(null);
const installTableRef = ref(null);
const handlePreview = async () => {
  const result = await Promise.all([
    formRef.value?.validate().catch(() => false),
    installTableRef.value?.tableValidate(),
    isAdvancedShow.value ? systemValidate() : true,
  ]);
  // 合并多重Promise
  if (Array.isArray(result[2])) {
    result[2] = result[2].every(item => item);
  }
  if (result.every(item => item)) {
    const modeMap = {
      password: 'login_password',
      keyfile: 'login_key_file',
    };
    previewData.data = cloneDeep(formData);
    for (const item of previewData.data.info) {
      // 获取对应的 key (login_password 或 login_key_file)
      const targetKey = modeMap[item.login_mode];

      if (item.credit) {
        // 统一加密入口：按当前套件加密（RSA 按长度自动 V1/V2，SM2 单层）
        const encryptedValue = await encrypt(item.credit);

        // 加密失败时 encrypt 已提示，这里中止提交，不回退为空凭据
        if (encryptedValue === false) {
          return false;
        }

        item[targetKey] = encryptedValue;
      } else {
        // 如果没有输入值，直接赋值
        item[targetKey] = item.credit;
      }
      // Keep historical semantics: empty network unit should remain -1 instead of 0.
      item.bk_networkunit_id = item.bk_networkunit_id === ''
        ? -1
        : Number(item.bk_networkunit_id);
      delete item.credit;
    }
    if (isAdvancedShow.value) {
      previewData.data.target_version = systemData.value
        .filter((item: any) => !!item.version)
        .map((item) => {
          const [os_type, ...arch] = item.os.split('_');
          const cpu_arch = arch.join('_');
          return {
            os_type,
            cpu_arch,
            version: item.version,
          };
        });
    }
    // open the preview only after encryption finished: encrypt() is async, and
    // opening early lets preview.vue snapshot rows still holding plaintext credit
    previewData.isShow = true;
  } else {
    scrollToFirstErrorByClassNames();
  }
};
// 显示表格设置
const handleShowSetting = () => {
  installTableRef.value?.showSetting();
};
const handleBeforeClose = (): Promise<boolean> => new Promise((resolve, reject) => {
  InfoBox({
    title: t('dialog.confirmClose'),
    infoType: 'warning',
    onConfirm: () => {
      resolve(true);
      isShow.value = false;
    },
    onCancel: () => reject(),
  });
});

watch(() => isShow.value, async () => {
  if (isShow.value) {
    isAdvancedShow.value = false;
    systemData.value = [];
    inputRefs.value.clear();
    const versionsPromise = getVersions();
    if (props.data.length) {
      // 使用TopoService.HostList接口进行切片查询获取数据
      if (props.isCrossPageSelection) {
        // 跨页全选模式：使用HostList接口分页获取所有数据
        const allHosts = [];
        const pageSize = 1000; // 每页大小
        let offset = 0;
        let hasMore = true;
        loading.value = true;

        while (hasMore) {
          const hostListData = await TopoService.HostList({
            page: { offset, limit: pageSize },
            only_count: false,
            ...props.params,
          }).catch(() => ({ total: 0, items: [] }));

          if (hostListData.items && hostListData.items.length > 0) {
            allHosts.push(...hostListData.items);
            offset += pageSize;

            // 如果返回的数据少于pageSize，说明没有更多数据了
            if (hostListData.items.length < pageSize) {
              hasMore = false;
            }
          } else {
            hasMore = false;
          }
        }

        formData.info = allHosts.map((host: any) => ({
          ...initData,
          ...host.state,
          ...host.info,
          ...host,
          bk_networkunit_id: normalizeNetworkUnitId(host.info.bk_networkunit_id),
          bk_host_innerip: host.info.bk_host_innerip_list?.join(','),
          bk_host_innerip_v6: host.info.bk_host_innerip_v6_list?.join(','),
          login_ip: host.info?.login_ip || host.login_ip || host.info?.bk_host_innerip_list?.[0] || '',
          login_mode: resolveLoginMode(host.info?.login_mode),
          install_method: resolveReinstallInstallMethod(
            host.info?.install_method,
            host.info?.os_type ?? host.os_type,
          ),
        }));
        loading.value = false;
      } else {
        // 本页选择模式：使用原有数据
        formData.info = props.data.map(({ info, state, ...rest }: any) => ({
          ...initData,
          target_version: state?.node_version,
          ...rest,
          bk_networkunit_id: normalizeNetworkUnitId(info.bk_networkunit_id),
          bk_host_innerip: info.bk_host_innerip_list?.[0],
          bk_host_innerip_v6: info.bk_host_innerip_v6_list?.[0],
          login_ip: info?.login_ip || info?.bk_host_innerip_list?.[0] || '',
          login_mode: resolveLoginMode(rest.login_mode || info?.login_mode),
          install_method: resolveReinstallInstallMethod(
            info?.install_method ?? rest.install_method,
            info?.os_type ?? rest.os_type,
          ),
        }));
      }
    }
    await versionsPromise;
  } else {
    isAdvancedShow.value = false;
    systemData.value = [];
    inputRefs.value.clear();
  }
});
onMounted(async () => {
  await initPublicKey();
});
</script>
