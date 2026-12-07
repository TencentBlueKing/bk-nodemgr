<template>
  <Dialog
    :is-show="isShow"
    :width="1048"
    :title="title"
    @closed="isShow = false"
  >
    <div class="flex h-[489px]">
      <!-- OS List -->
      <div class="w-[275px] bg-[#F5F7FA] overflow-y-auto shrink-0">
        <div
          v-for="os in osVersions"
          :key="os.name"
          @click="selectOs(os)"
          :class="{ 'bg-[#E1ECFF]': os.selected }"
          class="flex items-center justify-between w-full px-[12px] hover:bg-[#E1ECFF] h-[36px] cursor-pointer"
        >
          <div class="flex items-center shrink-0 min-w-0">
            <i :class="[getOsIcon(os.name), 'mr-[6px]', { 'text-[#3A84FF]': os.selected }]"></i>
            <span :class="{ 'text-[#3A84FF]': os.selected }">{{
              os.name.replace('_', '/')
            }}</span>
          </div>
          <template v-if="os.selectedVersion?.version">
            <Tag
              v-bk-tooltips="{ content: os.selectedVersion.version, disabled: os.selectedVersion.version.length <= 12 }"
              :theme="os.selected ? 'info' : undefined"
              :type="'filled'"
              class="version-tag"
            >
              {{ os.selectedVersion.version }}
            </Tag>
          </template>
        </div>
      </div>

      <!-- Agent Version -->
      <div class="ml-[11px]">
        <Table
          :data="selectedOs?.versions"
          :empty-text="$t('table.empty')"
          :sort-config="sortConfig"
        >
          <TableColumn fixed="left" width="34">
            <template #default="{ row }">
              <div class="flex items-center">
                <Radio
                  :label="row.version"
                  :model-value="selectedRadio"
                  @change="handleChange"
                />
              </div>
            </template>
          </TableColumn>
          <TableColumn
            field="version"
            fixed="left"
            :min-width="hasDefaultVersion ? 138 : 230"
            sortable
          >
            <template #header>
              <span class="text-[14px]">{{ versionColumnTitle }}</span>
            </template>
            <template #default="{ row }">
              <span v-bk-tooltips="{ content: row.version, disabled: !row.version || row.version.length <= 15 }">
                {{ row.version }}
              </span>
            </template>
          </TableColumn>
          <TableColumn
            v-if="hasDefaultVersion"
            field="tag"
            min-width="100"
          >
            <template #default="{ row }">
              <Tag v-if="row.as_default">{{ $t('components.chooseVersion.DefaultVersion') }}</Tag>
            </template>
          </TableColumn>
          <TableColumn fixed="right" min-width="34">
            <template #default="{ row }">
              <div class="flex items-center">
                <right-shape v-if="row.version === selectedVersion?.version" />
              </div>
            </template>
          </TableColumn>
        </Table>
      </div>

      <!-- Version Details -->
      <div class="flex-1">
        <div
          class="text-[14px] bg-[#FAFBFD] border border-l-none border-[#DCDEE5] h-[40.69px] leading-[40.69px] pl-[24px]"
        >
          <span v-if="selectedVersion?.version">
            {{ $t('components.chooseVersion.versionInfoTitle', { version: selectedVersion?.version }) }}
          </span>
        </div>
        <p class="text-[12px] border border-t-none h-full p-[16px]">
          {{ versionDescription || '--' }}
        </p>
      </div>
    </div>
    <template #footer>
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-[8px]" v-if="type === 'upgrade'">
          <Radio.Group v-model="force">
            <Radio.Button :label="true" :key="true">
              {{ $t('components.chooseVersion.forceUpgrade') }}
            </Radio.Button>
            <Radio.Button :label="false" :key="false">
              {{ $t('components.chooseVersion.gracefulUpgrade') }}
            </Radio.Button>
          </Radio.Group>
          <div class="flex items-center gap-[3px] ml-[20px]" v-show="!force">
            <span>{{ $t('components.operateDialog.gracefulTime') }}</span>
            <Input type="number" v-model="graceful_restart_timeout_sec" class="w-[80px] mx-[3px]"></Input>
            <span>{{ $t('components.operateDialog.seconds') }}</span>
          </div>
        </div>
        <div class="ml-auto">
          <Button class="mr-[8px]" theme="primary" @click="handleConfirm">{{ $t('action.confirm') }}</Button>
          <Button @click="handleCancel">{{ $t('action.cancel') }}</Button>
        </div>
      </div>
    </template>
  </Dialog>
</template>
<script lang="ts" setup>
import { Button, Dialog, Input, Radio, Tag } from 'bkui-vue';
import { RightShape } from 'bkui-vue/lib/icon';
import type { PropType } from 'vue';
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { VxeTablePropTypes } from 'vxe-table';

import { Table, TableColumn } from '@blueking/table';

import type { VersionSelectionTarget } from './use-version-selection';
import useVersionSelection from './use-version-selection';

import { compareVersions } from '@/common/util';
import { useMainStore } from '@/stores/main';

interface RowVO {
  name: string;
  role: string;
  num: number;
}

const isShow = defineModel('isShow', { type: Boolean, default: false });
const props = defineProps({
  title: {
    type: String,
    default: '',
  },
  data: {
    type: Array as PropType<VersionSelectionTarget[]>,
    default: [{
      os: '',
      version: '',
    }],
  },
  batch: {
    type: Boolean,
    default: false,
  },
  releaseType: {
    type: String,
    default: 'agent',
  },
  isCrossPageSelection: {
    type: Boolean,
    default: false,
  },
  type: {
    type: String,
    default: '',
  },
  // 插件包名（release plugin 的 name 条件匹配的是 pkg_name）
  pluginPkgName: {
    type: String,
    default: '',
  },
});
const emit = defineEmits(['confirm', 'cancel']);
const { t } = useI18n();

const mainStore = useMainStore();

const {
  osVersions,
  selectedOs,
  selectedVersion,
  initialize,
  selectOs,
  selectVersion: handleChange,
  getSelectedVersions,
} = useVersionSelection(props);
const title = computed(() => props.title || t('components.chooseVersion.title'));
const selectedRadio = computed(() => selectedVersion.value?.version || '');
const descriptionLanguage = ref(mainStore.curLanguage);
const versionDescription = computed(() => (descriptionLanguage.value === 'zh-CN'
  ? selectedVersion.value?.change_log_zh
  : selectedVersion.value?.change_log_en));
const getOsIcon = (name: string) => {
  const osType = name.split('_')[0];
  return `nodeman-icon nc-${osType === 'darwin' ? 'macos' : osType}`;
};
const force = ref(false); // 是否强制升级
const graceful_restart_timeout_sec = ref(120);

// 当前 OS 下是否有默认版本标签，没有则隐藏 tag 列
const hasDefaultVersion = computed(() => selectedOs.value?.versions.some(version => version.as_default) ?? false);

// 根据 releaseType 动态显示版本列标题
const versionColumnTitle = computed(() => {
  const typeMap: Record<string, string> = {
    agent: t('components.chooseVersion.AgentVersion'),
    plugin: t('components.chooseVersion.PluginVersion'),
    proxy: t('components.chooseVersion.ProxyVersion'),
  };
  return typeMap[props.releaseType] || t('components.chooseVersion.AgentVersion');
});

function handleConfirm() {
  emit('confirm', getSelectedVersions(), {
    force: force.value,
    graceful_restart_timeout_sec: graceful_restart_timeout_sec.value,
  });
  isShow.value = false;
}

function handleCancel() {
  isShow.value = false;
}

const sortConfig = ref<VxeTablePropTypes.SortConfig<RowVO>>({
  sortMethod({ data, sortList }) {
    const sortItem = sortList[0];
    // 取出第一个排序的列
    const { field, order } = sortItem;
    let list: [] = data;
    if (field === 'version') {
      list = data.sort((a, b) => (order === 'desc'
        ? compareVersions(b.version, a.version)
        : compareVersions(a.version, b.version)));
    }
    return list;
  },
});

watch(
  () => isShow,
  async () => {
    if (isShow.value) {
      await initialize();
      descriptionLanguage.value = mainStore.curLanguage;
    }
  },
  { immediate: true, deep: true },
);
</script>

<style lang="postcss" scoped>
.version-tag {
  max-width: 120px;
  :deep(.bk-tag-text) {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
