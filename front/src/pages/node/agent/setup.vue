<template>
  <Sideslider
    v-model:is-show="isShow"
    :title="$t('route.installAgent')"
    width="1366"
    render-directive="if"
    :before-close="handleBeforeClose"
  >
    <div class="py-[20px] px-[40px]">
      <setup-tip @show-setting="handleShowSetting"></setup-tip>
      <div class="mt-[24px]">
        <div v-if="hasHistoricalPrefill" class="mb-[16px] p-[12px] bg-[#F0F8FF] text-[12px]">
          {{ $t('historyInstall.notice') }}
          <p v-if="prefillNeedsReview">{{ $t('historyInstall.review') }}</p>
        </div>
        <Form ref="formRef" :model="formData" :rules="rules">
          <Form.FormItem
            :label="$t('platform.nodeMan.installAgentPage.type')"
            label-width="100"
            required
          >
            <install-type current-node-type="agent" @change="handleChange"></install-type>
          </Form.FormItem>
          <Form.FormItem
            property="bk_biz_id"
            label-width="100"
            required
          >
            <template #label>
              <Popover
                theme="light"
                trigger="hover"
                placement="right"
                :arrow="true"
                :max-width="280"
                :offset="8"
                :popover-delay="[0, 100]"
                :component-event-delay="0"
              >
                <span
                  class="cursor-default"
                  style="border-bottom: 1px dashed #c4c6cc"
                >{{ $t('platform.nodeMan.installAgentPage.installBusiness') }}</span>
                <template #content>
                  <div class="text-[12px] leading-[20px]">
                    <p>{{ $t('platform.nodeMan.installAgentPage.installBusinessTooltip') }}</p>
                  </div>
                </template>
              </Popover>
            </template>
            <BizSelect
              select-class="w-[568px]"
              v-model="formData.bk_biz_id"
              action="agent_operate"
              :placeholder="$t('platform.nodeMan.installAgentPage.placeholder.selectBiz')"
            />
          </Form.FormItem>
          <Form.FormItem
            property="bk_networkarea_id"
            label-width="100"
            required
          >
            <template #label>
              <Popover
                theme="light"
                trigger="hover"
                placement="right"
                :arrow="true"
                :max-width="320"
                :offset="8"
                :popover-delay="[0, 100]"
                :component-event-delay="0"
              >
                <span
                  class="cursor-default"
                  style="border-bottom: 1px dashed #c4c6cc"
                >{{ $t('platform.nodeMan.installAgentPage.cloud') }}</span>
                <template #content>
                  <div class="text-[12px] leading-[20px]">
                    <p>{{ $t('platform.nodeMan.installAgentPage.cloudTooltip') }}</p>
                  </div>
                </template>
              </Popover>
            </template>
            <AreaSelector
              class="w-[568px]"
              :multiple="false"
              :bk_networkarea_id="formData.bk_networkarea_id"
              @change="handleSingleChange"
            />
          </Form.FormItem>
          <Form.FormItem
            property="bk_networkunit_id"
            label-width="100"
            required
          >
            <template #label>
              <Popover
                theme="light"
                trigger="hover"
                placement="right"
                :arrow="true"
                :max-width="320"
                :offset="8"
                :popover-delay="[0, 100]"
                :component-event-delay="0"
              >
                <span
                  class="cursor-default"
                  style="border-bottom: 1px dashed #c4c6cc"
                >{{ $t('platform.nodeMan.installAgentPage.cloud_unit') }}</span>
                <template #content>
                  <div class="text-[12px] leading-[20px]">
                    <p>{{ $t('platform.nodeMan.installAgentPage.cloudUnitTooltip') }}</p>
                  </div>
                </template>
              </Popover>
            </template>
            <UnitSelector
              class="w-[568px]"
              v-model="formData.bk_networkunit_id"
              :options="networkUnitList"
              :disabled="!formData.bk_networkarea_id"
              @change="handleNetworkUnitChange"
            />
          </Form.FormItem>
          <Form.FormItem
            :label="$t('platform.nodeMan.installAgentPage.info')"
            label-width="100"
            required
          >
            <template #label>
              <div class="mr-[2px]">{{ $t('platform.nodeMan.installAgentPage.info') }}</div>
              <!-- 导入弹窗 -->
              <Button text theme="primary" @click="handleExcelImport">
                {{ $t('platform.nodeMan.installAgentPage.excelImport') }}
              </Button>
            </template>
            <install-table
              ref="installTableRef"
              :max-height="520"
              v-model:data="formData.info"
              :current-settings="settings"
              :direct-install="directInstall"
              :require-install-method="hasHistoricalPrefill"
            >
              <UploadExcel @upload="handleUpload" v-if="activeInstallType === 'import'"></UploadExcel>
            </install-table>
          </Form.FormItem>
          <Form.FormItem label-width="100">
            <Button
              text
              theme="primary"
              @click="isAdvancedShow = !isAdvancedShow"
            >
              <span class="mr-[8.5px] text-[14px]">{{ $t('platform.nodeMan.installAgentPage.AdvancedOptions') }}</span>
              <angle-double-down-line
                :class="['text-[14px]', { 'transform rotate-180': isAdvancedShow }]"
              />
            </Button>
          </Form.FormItem>
          <Form.FormItem label-width="100" required v-if="isAdvancedShow">
            <template #label>
              <Popover
                theme="light"
                trigger="hover"
                placement="right"
                :arrow="true"
                :max-width="280"
                :offset="8"
                :popover-delay="[0, 100]"
                :component-event-delay="0"
              >
                <span
                  class="cursor-default"
                  style="border-bottom: 1px dashed #c4c6cc"
                >{{ $t('platform.nodeMan.installAgentPage.version') }}</span>
                <template #content>
                  <div class="text-[12px] leading-[20px]">
                    <p>{{ $t('platform.nodeMan.installAgentPage.versionTooltipDesc') }}</p>
                    <p class="mt-[8px]">{{ $t('platform.nodeMan.installAgentPage.versionTooltipDefault') }}</p>
                  </div>
                </template>
              </Popover>
            </template>
            <div class="w-[568px]">
              <Table
                :data="systemData"
                :border="true"
                width="568"
                :empty-text="$t('platform.nodeMan.installAgentPage.noAvailableVersion')"
              >
                <TableColumn
                  field="os"
                  :title="$t('platform.nodeMan.installAgentPage.osArch')"
                  width="200"
                >
                  <template #header>
                    <span class="text-[14px]">{{ $t('platform.nodeMan.installAgentPage.osArch') }}</span>
                  </template>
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
                    <span class="mr-[2px] text-[14px]">
                      {{ $t('platform.nodeMan.installAgentPage.packageVersion') }}
                    </span>
                    <span class="mr-[10px] w-[14px] text-[#ea3636]">*</span>
                    <Button text @click="handleBatchEditVersion">
                      <i class="nodeman-icon nc-bulk-edit cursor-pointer text-[14px]"></i>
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
      <div class="flex mt-[32px] ml-[115px] gap-[8px] items-center">
        <Button
          v-show="activeInstallType !== 'import'
            || (excelImportData.length > 0 && isEqual(formData.info, excelImportData))"
          class="w-[120px]"
          theme="primary"
          :disabled="systemData.length === 0"
          v-bk-tooltips="{
            content: $t('platform.nodeMan.installAgentPage.noAvailableVersionTip'),
            disabled: systemData.length > 0
          }"
          @click="handlePreview"
        >
          <span>{{ $t("platform.nodeMan.installAgentPage.button.install") }}</span>
          <span
            class="mx-[8px] px-[6px] bg-[#e1ecff] rounded-[8px] text-[#3a84ff] text-[12px] h-[16px] leading-[16px]"
          >
            {{ formData.info.length }}
          </span>
        </Button
        >
        <Button
          v-if="excelImportData.length && activeInstallType === 'import' && formData.info.length > 0"
          class="w-[88px]"
          @click="handleSetpBack">
          {{ $t("action.back") }}
        </Button>
        <Button @click="handleBeforeClose">{{ $t("action.cancel") }}</Button>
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
    <Dialog
      :is-show="isShowExcelImport"
      :width="1048"
      :title="$t('action.import')"
      @closed="handleExcelImportCancel">
      <UploadExcel ref="uploadExcelRef" @upload="handleUpload"></UploadExcel>
      <div v-if="excelImportErrors.length" class="mt-[12px]">
        <p class="text-[12px] text-[#FF5656] mb-[6px]">
          {{ $t('platform.nodeMan.agentNodeStatus.opsSettingImportErrors', { count: excelImportErrors.length }) }}
        </p>
        <div class="max-h-[160px] overflow-auto border border-[#DCDEE5] rounded-[2px] p-[8px]">
          <p
            v-for="item in excelImportErrors"
            :key="item.row_index"
            class="text-[12px] text-[#63656E] leading-[20px]"
          >
            {{ $t('platform.nodeMan.agentNodeStatus.opsSettingImportErrorRow',
                  { row: item.row_index, message: item.error_message }) }}
          </p>
        </div>
      </div>
      <template #footer>
        <Button
          :disabled="!uploadExcelRef?.curFile?.data"
          theme="primary"
          class="mr-[8px]"
          @click="handleExcelImportConfirm">
          {{ $t("action.confirm") }}
        </Button>
        <Button class="" @click="handleExcelImportCancel">{{ $t("action.cancel") }}</Button>
      </template>
    </Dialog>
  </Sideslider>
</template>
<script lang="ts" setup>
import { Button, Dialog, Form, InfoBox, Input, Message, Popover, Sideslider, Upload } from 'bkui-vue';
import { AngleDoubleDownLine } from 'bkui-vue/lib/icon';
import { cloneDeep, isEqual } from 'lodash';
import type { PropType } from 'vue';
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { Table, TableColumn } from '@blueking/table';

import Preview from './preview.vue';

import { PackageService } from '@/api/modules/pkg';
import { TopoService } from '@/api/modules/topo';
import { PACKAGE_GENERATION } from '@/common/const';
import { encrypt, initPublicKey } from '@/common/crypto';
import { getDefaultLoginMode, getWindowsInstallMethodDefault, scrollToFirstErrorByClassNames } from '@/common/util';
import BizSelect from '@/components/biz-select.vue';
import UnitSelector from '@/components/unitSelector.vue';
import Validate from '@/components/validate.vue';
import type { HistoricalInstallPrefill } from '@/pages/node/history/install-prefill';
import { commonInstallValue, historicalInstallMode, historicalInstallRows, historicalInstallVersions } from '@/pages/node/history/install-prefill';
import { useMainStore } from '@/stores/main';
import { useTopoStore } from '@/stores/topo';

const isShow = defineModel<boolean>('isShow', { default: false });
const props = defineProps({
  installPrefill: {
    type: Object as PropType<HistoricalInstallPrefill>,
    default: undefined,
  },
});
const { t } = useI18n();
const initData = {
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
  bk_networkunit_id: '',
  bk_biz_id: '',
  re_register: false,
  install_pre_ordered_plugins: true,
  is_sudo: false,
  install_method: 'ssh',
  credit: '',
};
const mainStore = useMainStore();
const hasHistoricalPrefill = props.installPrefill?.type === 'install_agent';
const applyingPrefill = ref(false);
const prefillReady = ref(!hasHistoricalPrefill);
const prefillNeedsReview = ref(false);
const availableVersions = ref<TargetVersion[]>([]);

const formData = reactive({
  type: '',
  bk_biz_id: '',
  bk_networkarea_id: '',
  bk_networkunit_id: '',
  bk_networkarea_name: '',
  bk_networkunit_name: '',
  bk_host_name: '',
  info: [cloneDeep(initData)],
  target_version: [] as any[],
});

// 表头设置
const settings = reactive({
  fields: [
    { title: t('components.installTable.innerIPv4'), field: 'bk_host_innerip' },
    { title: t('components.installTable.innerIPv6'), field: 'bk_host_innerip_v6' },
    { title: t('components.installTable.addressingMode'), field: 'bk_addressing' },
    { title: t('components.installTable.osType'), field: 'os_type' },
    { title: t('components.installTable.loginIP'), field: 'login_ip' },
    { title: t('components.installTable.port'), field: 'login_port' },
    { title: t('components.installTable.account'), field: 'login_user' },
    { title: t('components.installTable.isSudo'), field: 'is_sudo' },
    { title: t('components.installTable.authMethod'), field: 'login_mode' },
    { title: t('components.installTable.passwordKey'), field: 'credit' },
    { title: t('components.installTable.installPreOrderedPlugins'), field: 'install_pre_ordered_plugins' },
    { title: t('components.installTable.reRegisterAgentId'), field: 're_register' },
    { title: t('components.installTable.installMethod'), field: 'install_method' },
  ],
  checked: [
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

const previewData = reactive({
  isShow: false,
  data: null,
});
const systemData = ref<Array<{ os: string; version: string }>>([]);
const rules = {};
const isAdvancedShow = ref(false);
const isShowDialog = ref(false);
const dialogData = ref([{
  os: '',
  version: '',
}]);
const isBatch = ref(false);

// 切换安装方式
const handleChange = (value: string) => {
  formRef.value?.clearValidate();
};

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

// excel 导入弹窗
const isShowExcelImport = ref(false);
const excelImportData = ref([]);
const excelImportErrors = ref<any[]>([]);
const uploadExcelRef = ref();
const handleExcelImport = () => {
  excelImportErrors.value = [];
  isShowExcelImport.value = true;
};
const handleExcelImportConfirm = () => {
  // 导入数据覆盖当前表格：过滤掉空行（无 ipv4 且无 ipv6 的行）
  const newRows = (excelImportData.value as any[]).filter((row: any) => row.bk_host_innerip || row.bk_host_innerip_v6);

  // 直接使用导入数据覆盖当前表格
  formData.info = newRows.length > 0 ? newRows : [cloneDeep(initData)];
  isShowExcelImport.value = false;
  excelImportErrors.value = [];
  uploadExcelRef.value?.handleDelete();
};
const handleExcelImportCancel = () => {
  isShowExcelImport.value = false;
  excelImportErrors.value = [];
  uploadExcelRef.value?.handleDelete();
};
const handleUpload = (data: any) => {
  const rows = data?.items || [];
  excelImportData.value = rows.filter((row: any) => !row.error_message).map((row: any) => ({
    ...row,
    install_method: row.os_type?.toLowerCase() === 'windows'
      ? row.install_method || getWindowsInstallMethodDefault()
      : 'ssh',
  }));
  excelImportErrors.value = rows.filter((row: any) => row.error_message);
  if (excelImportErrors.value.length) {
    Message({
      theme: 'warning',
      message: t('platform.nodeMan.agentNodeStatus.opsSettingImportErrors', { count: excelImportErrors.value.length }),
    });
  }
};
const handleImport = () => {
  formData.info = excelImportData.value;
};
const handleNetworkUnitChange = (id: string | number, row: any) => {
  formData.bk_networkunit_name = row?.bk_networkunit_name || '';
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
// 安装方式
const activeInstallType = computed(() => mainStore.agentSetupType);

const handleSingleChange = (id: string, rows: any[]) => {
  // 单选通常用于表单赋值
  formData.bk_networkarea_id = id;
  formData.bk_networkunit_id = '';
  formData.bk_networkarea_name = rows[0].bk_networkarea_name;
};

// 管控单元下拉列表获取
const networkUnitList = ref<NetworkUnitBrief[]>([]);
const directInstall = computed(() => networkUnitList.value.some(unit => unit.is_direct
  && String(unit.bk_networkunit_id) === String(formData.bk_networkunit_id)));
const getNetworkUnitList = async () => {
  const res = await TopoService.NetworkUnitListBrief({
    exact_include_conditions: {
      bk_networkarea_id: [Number(formData.bk_networkarea_id)],
    },
  }).catch((err: any) => {
    console.error('获取管控单元列表失败:', err);
    return {
      total: 0,
      items: [],
    };
  });
  networkUnitList.value = res.items;
  if (res.items.length === 1) {
    formData.bk_networkunit_id = String(res.items[0].bk_networkunit_id);
    formData.bk_networkunit_name = String(res.items[0].bk_networkunit_name);
  }
};

const formRef = ref(null);
const installTableRef = ref(null);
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

// 显示表格设置
const handleShowSetting = () => {
  installTableRef.value?.showSetting();
};

const handlePreview = async () => {
  if (!prefillReady.value) return;
  if (hasHistoricalPrefill && (!activeInstallType.value || !formData.bk_biz_id
    || !formData.bk_networkarea_id || !formData.bk_networkunit_id
    || !systemData.value.length || systemData.value.some(item => !item.version))) {
    Message({ theme: 'warning', message: t('historyInstall.review') });
    return;
  }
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
    // Deep clone to avoid mutating original formData — cancel preview should preserve credit
    const clonedData = cloneDeep(formData);
    for (const item of clonedData.info as any[]) {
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

      // 清理不需要的字段 — only on the cloned copy
      delete item.credit;
      delete item.bk_host_id;
    }
    if (isAdvancedShow.value || hasHistoricalPrefill) {
      clonedData.target_version = systemData.value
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
    previewData.data = clonedData;
    // open the preview only after encryption finished: encrypt() is async, and
    // opening early lets preview.vue snapshot rows still holding plaintext credit
    previewData.isShow = true;
  } else {
    scrollToFirstErrorByClassNames();
  }
};
const handleSetpBack = () => {
  formData.info = [];
};

// 获取版本，用来检查是否有对应架构的包版本去安装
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
  availableVersions.value = enabledItems;
  systemData.value = osKeys.map(os => ({ os, version: '' }));
};

const applyHistoricalPrefill = async () => {
  if (!hasHistoricalPrefill || !props.installPrefill) return;
  applyingPrefill.value = true;
  try {
    const { items } = props.installPrefill;
    mainStore.updateAgentSetupType(historicalInstallMode(items));
    await nextTick();
    const bizId = commonInstallValue(items.map(item => item.host.bk_biz_id));
    formData.bk_biz_id = mainStore.businessList.some(biz => biz.bk_biz_id === bizId) ? String(bizId) : '';
    const areaId = commonInstallValue(items.map(item => item.host.bk_networkarea_id));
    const topoStore = useTopoStore();
    await topoStore.handleFetchTopoWorkareaList();
    const area = topoStore.allWorkareaList.find(item => item.bk_networkarea_id === areaId
      && item.bk_networkarea_id !== Number(window.PROJECT_CONFIG.UNASSIGNED_NETWORK_AREA_ID));
    formData.bk_networkarea_id = area ? String(areaId) : '';
    formData.bk_networkarea_name = area?.bk_networkarea_name ?? '';
    await nextTick();
    if (area) await getNetworkUnitList();
    const unitId = commonInstallValue(items.map(item => item.host.bk_networkunit_id));
    const unit = area && networkUnitList.value.find(item => item.bk_networkunit_id === unitId);
    formData.bk_networkunit_id = unit ? String(unitId) : '';
    formData.bk_networkunit_name = unit ? unit.bk_networkunit_name : '';
    formData.info = historicalInstallRows(items).map(row => ({ ...cloneDeep(initData), ...row }));
    settings.checked = [...new Set([...settings.checked, 'install_method'])];
    systemData.value = historicalInstallVersions(items, availableVersions.value);
    isAdvancedShow.value = true;
    prefillNeedsReview.value = !formData.bk_biz_id || !area || !unit || !activeInstallType.value
      || systemData.value.some(item => !item.version) || items.some(item => item.missing_fields.length > 0);
    prefillReady.value = true;
  } finally {
    applyingPrefill.value = false;
  }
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

watch(() => activeInstallType.value, () => {
  if (hasHistoricalPrefill) return;
  excelImportData.value = [];
  if (activeInstallType.value === 'import') {
    formData.info = [];
  } else {
    formData.info = [cloneDeep(initData)];
  }
  formRef.value?.clearValidate();
}, { immediate: true });
watch(
  () => formData.bk_networkarea_id,
  async () => {
    if (formData.bk_networkarea_id && !applyingPrefill.value) {
      await getNetworkUnitList();
    }
  },
);
watch(() => isShow.value, async () => {
  if (isShow.value) {
    inputRefs.value.clear();
    await getVersions();
    await nextTick();
    await applyHistoricalPrefill();
  } else {
    formRef.value?.clearValidate();
    isAdvancedShow.value = false;
    systemData.value = [];
    inputRefs.value.clear();
    Object.assign(formData, {
      type: '',
      bk_biz_id: '',
      bk_networkarea_id: '',
      bk_networkunit_id: '',
      bk_networkarea_name: '',
      bk_networkunit_name: '',
      bk_host_name: '',
      info: [cloneDeep(initData)],
      target_version: [] as any[],
    });
  }
}, { immediate: !!props.installPrefill });
onMounted(async () => {
  await initPublicKey();
});
</script>

<style lang="postcss" scoped>
/* Long English labels should wrap within the fixed label-width instead of overflowing
   and visually overlapping the form content next to it. */
:deep(.bk-form-label) {
  word-break: break-word;
}
</style>
