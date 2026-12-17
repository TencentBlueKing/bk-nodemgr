<template>
  <div class="p-[24px] h-full flex flex-col">
    <section v-if="pools.length" class="pool-overview mb-[16px]">
      <div class="pool-overview-header">
        <h2>{{ $t('cloudSecurityGroup.poolOverview') }}</h2>
      </div>
      <div class="pool-grid">
        <article v-for="pool in pools" :key="pool.pool_id" class="pool-card">
          <div class="pool-card-header">
            <span class="vendor-tag">{{ pool.vendor || '--' }}</span>
            <div class="pool-card-title" :title="pool.pool_name || pool.pool_id">
              {{ pool.pool_name || pool.pool_id }}
            </div>
          </div>
          <div class="pool-meta-row">
            <span class="pool-meta-label">{{ $t('cloudSecurityGroup.poolID') }}</span>
            <code :title="pool.pool_id">{{ pool.pool_id }}</code>
          </div>
          <div class="pool-meta-row security-group-row">
            <span class="pool-meta-label">{{ $t('cloudSecurityGroup.securityGroupIDs') }}</span>
            <div v-if="pool.security_group_ids?.length" class="security-group-list">
              <code v-for="id in pool.security_group_ids" :key="id" :title="id">{{ id }}</code>
            </div>
            <span v-else class="pool-empty-value">{{ $t('cloudSecurityGroup.noSecurityGroups') }}</span>
          </div>
        </article>
      </div>
    </section>
    <Alert theme="info" class="mb-[16px]" :title="$t('cloudSecurityGroup.notice')" />
    <FlexRow class="mb-[16px]">
      <template #left>
        <div class="flex items-center gap-[12px]">
          <Button theme="primary" @click="openAssociation">
            <i class="nodeman-icon nc-plus-line mr-[4px]"></i>
            <span>{{ $t('cloudSecurityGroup.associate') }}</span>
          </Button>
          <Button :loading="loading" @click="refresh">{{ $t('cloudSecurityGroup.refresh') }}</Button>
        </div>
      </template>
      <template #right>
        <SearchSelect
          v-model.trim="searchKey"
          :max-height="240"
          class="w-[480px] bg-white"
          unique-select
          :placeholder="$t('cloudSecurityGroup.searchPlaceholder')"
          :data="searchSelectData"
        />
      </template>
    </FlexRow>
    <Alert v-if="filterError" theme="danger" class="mb-[16px]" :title="$t('cloudSecurityGroup.invalidFilter')" />
    <Alert v-else-if="failed" theme="danger" class="mb-[16px]" :title="$t('cloudSecurityGroup.loadFailed')" />
    <Alert v-else-if="poolFailed" theme="warning" class="mb-[16px]" :title="$t('cloudSecurityGroup.poolLoadFailed')" />
    <Alert
      v-if="searchBindingsFailed"
      theme="warning"
      class="mb-[16px]"
      :title="$t('cloudSecurityGroup.searchOptionsLoadFailed')"
    >
      <Button text theme="primary" class="ml-[8px]" @click="getBindings">
        {{ $t('cloudSecurityGroup.retry') }}
      </Button>
    </Alert>
    <Loading :loading="loading" :title="$t('table.loading')" class="flex-1 overflow-auto">
      <Table
        :data="bindings"
        :pagination="pagination"
        :max-height="maxHeight"
        :empty-text="failed ? $t('cloudSecurityGroup.loadFailed') : $t('table.empty')"
        @page-limit-change="handleLimitChange"
        @page-value-change="handlePageChange"
      >
        <TableColumn :title="$t('cloudSecurityGroup.networkArea')" min-width="180">
          <template #default="{ row }">
            {{ formatIdName(row.bk_networkarea_id, row.bk_networkarea_name) }}
          </template>
        </TableColumn>
        <TableColumn :title="$t('cloudSecurityGroup.networkUnit')" min-width="180">
          <template #default="{ row }">
            {{ formatIdName(row.bk_networkunit_id, row.bk_networkunit_name) }}
          </template>
        </TableColumn>
        <TableColumn :title="$t('cloudSecurityGroup.accessPoint')" min-width="180">
          <template #default="{ row }">
            {{ formatIdName(row.accesspoint.accesspoint_id, row.accesspoint.accesspoint_name) }}
          </template>
        </TableColumn>
        <TableColumn v-for="channel in channels" :key="channel.key" :title="channel.label" min-width="180">
          <template #default="{ row }">
            <span :class="{ 'text-[#979ba5]': !poolID(row, channel.key) }">
              {{ poolDisplay(poolID(row, channel.key)) }}
            </span>
          </template>
        </TableColumn>
        <TableColumn :title="$t('table.action')" width="100" fixed="right">
          <template #default="{ row }">
            <Button theme="primary" text @click="openEditor(row)">{{ $t('cloudSecurityGroup.configure') }}</Button>
          </template>
        </TableColumn>
      </Table>
    </Loading>

    <Sideslider
      v-model:is-show="editorVisible"
      :title="editorTitle"
      :before-close="beforeEditorClose"
      :width="640"
      render-directive="if"
    >
      <div v-if="editorRow || associationMode" class="p-[24px]">
        <div v-if="associationMode" class="mb-[24px]">
          <div class="mb-[8px] text-[#63656e]">{{ $t('cloudSecurityGroup.accessPoint') }}</div>
          <Select
            v-model="associationAccessPointID"
            class="w-full"
            filterable
            :disabled="associationOptionsLoading"
            :placeholder="$t('cloudSecurityGroup.selectAccessPoint')"
          >
            <Select.Option
              v-for="row in associationOptions"
              :id="row.accesspoint.accesspoint_id"
              :key="row.accesspoint.accesspoint_id"
              :name="formatBindingOption(row)"
              :disabled="hasPoolBinding(row)"
            >
              <span
                v-bk-tooltips="{
                  content: $t('cloudSecurityGroup.alreadyAssociated'),
                  disabled: !hasPoolBinding(row),
                }"
                class="block"
              >
                {{ formatBindingOption(row) }}
              </span>
            </Select.Option>
          </Select>
          <Alert
            v-if="associationOptionsFailed"
            theme="danger"
            class="mt-[12px]"
            :title="$t('cloudSecurityGroup.associationOptionsFailed')"
          />
        </div>
        <div v-if="editorRow" class="binding-summary mb-[24px]">
          <div>
            <span>{{ $t('cloudSecurityGroup.networkArea') }}</span>
            <strong>{{ formatIdName(editorRow.bk_networkarea_id, editorRow.bk_networkarea_name) }}</strong>
          </div>
          <div>
            <span>{{ $t('cloudSecurityGroup.networkUnit') }}</span>
            <strong>{{ formatIdName(editorRow.bk_networkunit_id, editorRow.bk_networkunit_name) }}</strong>
          </div>
          <div>
            <span>{{ $t('cloudSecurityGroup.accessPoint') }}</span>
            <strong>
              {{ formatIdName(editorRow.accesspoint.accesspoint_id, editorRow.accesspoint.accesspoint_name) }}
            </strong>
          </div>
        </div>
        <Alert v-if="saveError" theme="danger" class="mb-[16px]" :title="saveError" />
        <template v-if="editorRow">
          <section v-for="channel in channels" :key="channel.key" class="channel-section">
            <h3>{{ channel.label }}</h3>
            <div class="channel-field">
              <div class="channel-field-label">{{ $t('cloudSecurityGroup.endpoints') }}</div>
              <div class="endpoint-list">
                <span v-if="!editorRow.accesspoint.endpoints?.[channel.key]?.length" class="endpoint-empty">
                  {{ $t('cloudSecurityGroup.noEndpoints') }}
                </span>
                <div
                  v-for="endpoint in editorRow.accesspoint.endpoints?.[channel.key]"
                  :key="endpoint"
                  class="endpoint-item"
                >
                  <i></i>
                  <span>{{ endpoint }}</span>
                </div>
              </div>
            </div>
            <div class="channel-field pool-binding-field">
              <div class="channel-field-label">{{ $t('cloudSecurityGroup.pool') }}</div>
              <div class="channel-field-description">{{ $t('cloudSecurityGroup.poolBindingDescription') }}</div>
              <Select
                v-model="draft[channel.key]"
                class="w-full"
                clearable
                :placeholder="$t('cloudSecurityGroup.selectPool')"
              >
                <Select.Option
                  v-for="pool in pools"
                  :id="pool.pool_id"
                  :key="pool.pool_id"
                  :name="pool.pool_name || pool.pool_id"
                />
              </Select>
            </div>
          </section>
        </template>
      </div>
      <template #footer>
        <Button
          theme="primary"
          class="mr-[8px] w-[88px]"
          :loading="saving"
          :disabled="!editorRow"
          @click="saveBinding"
        >
          {{ $t('action.save') }}
        </Button>
        <Button class="w-[88px]" :disabled="saving" @click="closeEditor">{{ $t('action.cancel') }}</Button>
      </template>
    </Sideslider>
  </div>
</template>

<script setup lang="ts">
import { Alert, Button, Loading, Message, SearchSelect, Select, Sideslider } from 'bkui-vue';
import type { ISearchItem, ISearchValue } from 'bkui-vue/lib/search-select/utils';
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { Table, TableColumn } from '@blueking/table';

import type {
  CloudSecurityGroupBinding,
  CloudSecurityGroupPool,
  TopoCloudSecurityGroupBindingListReq,
} from '@/@types/topo';
import { TopoService } from '@/api/modules/topo';
import { formatIdName } from '@/common/util';
import { useMainStore } from '@/stores/main';

type ChannelKey = keyof CloudSecurityGroupPoolBinding;

const { t } = useI18n();
const mainStore = useMainStore();
const channels: { key: ChannelKey; label: string }[] = [
  { key: 'cluster', label: 'Cluster' },
  { key: 'file', label: 'File' },
  { key: 'data', label: 'Data' },
];
const pagination = reactive({ count: 0, limit: 50, current: 1, remote: true });
const bindings = ref<CloudSecurityGroupBinding[]>([]);
const searchBindings = ref<CloudSecurityGroupBinding[]>([]);
const pools = ref<CloudSecurityGroupPool[]>([]);
const maxHeight = computed(() => Math.max(
  240,
  mainStore.windowInnerHeight - (pools.value.length ? 560 : 320) - (mainStore.noticeShow ? 40 : 0),
));
const loading = ref(false);
const failed = ref(false);
const poolFailed = ref(false);
const searchBindingsFailed = ref(false);
const filterError = ref(false);
const searchKey = ref<ISearchValue[]>([]);
type SearchField = 'bk_networkarea_id' | 'bk_networkunit_id' | 'accesspoint_id';
const searchChildren = (field: SearchField) => {
  const children = new Map<number, string>();
  searchBindings.value.forEach((row) => {
    if (field === 'bk_networkarea_id') {
      children.set(row.bk_networkarea_id, formatIdName(row.bk_networkarea_id, row.bk_networkarea_name));
      return;
    }
    if (field === 'bk_networkunit_id') {
      children.set(row.bk_networkunit_id, formatIdName(row.bk_networkunit_id, row.bk_networkunit_name));
      return;
    }
    children.set(
      row.accesspoint.accesspoint_id,
      formatIdName(row.accesspoint.accesspoint_id, row.accesspoint.accesspoint_name),
    );
  });
  return Array.from(children, ([id, name]) => ({ id: String(id), name }))
    .sort((first, second) => Number(first.id) - Number(second.id));
};
const searchSelectData = computed<ISearchItem[]>(() => [
  {
    name: t('cloudSecurityGroup.networkArea'),
    id: 'bk_networkarea_id',
    multiple: false,
    children: searchChildren('bk_networkarea_id'),
  },
  {
    name: t('cloudSecurityGroup.networkUnit'),
    id: 'bk_networkunit_id',
    multiple: false,
    children: searchChildren('bk_networkunit_id'),
  },
  {
    name: t('cloudSecurityGroup.accessPoint'),
    id: 'accesspoint_id',
    multiple: false,
    children: searchChildren('accesspoint_id'),
  },
]);
const poolMap = computed(() => Object.fromEntries(pools.value.map(pool => [pool.pool_id, pool.pool_name])));
let requestId = 0;

const bindingFor = (row: CloudSecurityGroupBinding): CloudSecurityGroupPoolBinding => (
  row.accesspoint.cloud_security_group_pool_binding || {
    cluster: '',
    file: '',
    data: '',
  }
);
const poolID = (row: CloudSecurityGroupBinding, channel: ChannelKey) => bindingFor(row)[channel];
const hasPoolBinding = (row: CloudSecurityGroupBinding) => channels.some(channel => poolID(row, channel.key));
const poolDisplay = (poolID: string) => {
  if (!poolID) return t('cloudSecurityGroup.unbound');
  return poolMap.value[poolID] || poolID;
};
const buildConditions = (): TopoCloudSecurityGroupBindingListReq['exact_include_conditions'] => {
  const conditions: TopoCloudSecurityGroupBindingListReq['exact_include_conditions'] = {};
  searchKey.value.forEach((item) => {
    const value = item.values?.[0]?.id;
    if (value === undefined || value === null) return;
    conditions[item.id as SearchField] = Number(value);
  });
  return conditions;
};

const listAllBindings = async () => {
  const items: CloudSecurityGroupBinding[] = [];
  let total = 0;
  do {
    const res = await TopoService.CloudSecurityGroupBindingList({
      page: { limit: 500, offset: items.length },
      only_count: false,
      exact_include_conditions: {},
    });
    const pageItems = res.items || [];
    items.push(...pageItems);
    total = res.total || 0;
    if (pageItems.length === 0) break;
  } while (items.length < total);
  if (items.length < total) throw new Error('Incomplete binding list');
  return items;
};
const matchesConditions = (
  row: CloudSecurityGroupBinding,
  conditions: TopoCloudSecurityGroupBindingListReq['exact_include_conditions'],
) => {
  if (conditions.bk_networkarea_id !== undefined
    && row.bk_networkarea_id !== conditions.bk_networkarea_id) return false;
  if (conditions.bk_networkunit_id !== undefined
    && row.bk_networkunit_id !== conditions.bk_networkunit_id) return false;
  if (conditions.accesspoint_id !== undefined
    && row.accesspoint.accesspoint_id !== conditions.accesspoint_id) return false;
  return true;
};
const applyBindings = () => {
  if (filterError.value) return;
  const conditions = buildConditions();
  const associatedBindings = searchBindings.value.filter(row => (
    hasPoolBinding(row) && matchesConditions(row, conditions)
  ));
  pagination.count = associatedBindings.length;
  pagination.current = Math.min(
    pagination.current,
    Math.max(1, Math.ceil(pagination.count / pagination.limit)),
  );
  const offset = (pagination.current - 1) * pagination.limit;
  bindings.value = associatedBindings.slice(offset, offset + pagination.limit);
};
const getBindings = async () => {
  requestId += 1;
  const currentRequest = requestId;
  loading.value = true;
  failed.value = false;
  searchBindingsFailed.value = false;
  try {
    const items = await listAllBindings();
    if (currentRequest !== requestId) return;
    searchBindings.value = items;
    applyBindings();
  } catch {
    if (currentRequest !== requestId) return;
    bindings.value = [];
    pagination.count = 0;
    failed.value = true;
    searchBindingsFailed.value = true;
  } finally {
    if (currentRequest === requestId) loading.value = false;
  }
};
const getPools = async () => {
  poolFailed.value = false;
  try {
    const res = await TopoService.CloudSecurityGroupPoolList({});
    pools.value = res.items || [];
  } catch {
    pools.value = [];
    poolFailed.value = true;
  }
};
const refresh = () => {
  getPools();
  getBindings();
};
const applySearch = () => {
  filterError.value = searchKey.value.some(item => (
    item.values?.some(value => !/^\d+$/.test(String(value.id).trim()))
  ));
  if (filterError.value) return;
  pagination.current = 1;
  applyBindings();
};
watch(searchKey, applySearch, { deep: true });
const handleLimitChange = (limit: number) => {
  pagination.limit = limit;
  pagination.current = 1;
  applyBindings();
};
const handlePageChange = (page: number) => {
  pagination.current = page;
  applyBindings();
};

const editorVisible = ref(false);
const saving = ref(false);
const saveError = ref('');
const selectedRow = ref<CloudSecurityGroupBinding>();
const associationMode = ref(false);
const associationAccessPointID = ref<number | string>('');
const associationOptions = ref<CloudSecurityGroupBinding[]>([]);
const associationOptionsLoading = ref(false);
const associationOptionsFailed = ref(false);
const draft = reactive<CloudSecurityGroupPoolBinding>({ cluster: '', file: '', data: '' });
const editorRow = computed(() => {
  if (!associationMode.value) return selectedRow.value;
  return associationOptions.value.find(row => (
    String(row.accesspoint.accesspoint_id) === String(associationAccessPointID.value)
  ));
});
const editorTitle = computed(() => {
  const key = associationMode.value ? 'cloudSecurityGroup.associateTitle' : 'cloudSecurityGroup.configureTitle';
  return t(key);
});
watch(associationAccessPointID, () => {
  if (!associationMode.value || !editorRow.value) return;
  Object.assign(draft, bindingFor(editorRow.value));
  saveError.value = '';
});
const formatBindingOption = (row: CloudSecurityGroupBinding) => [
  formatIdName(row.bk_networkarea_id, row.bk_networkarea_name),
  formatIdName(row.bk_networkunit_id, row.bk_networkunit_name),
  formatIdName(row.accesspoint.accesspoint_id, row.accesspoint.accesspoint_name),
].join(' / ');
const loadAssociationOptions = async () => {
  associationOptionsLoading.value = true;
  associationOptionsFailed.value = false;
  try {
    associationOptions.value = await listAllBindings();
  } catch {
    associationOptions.value = [];
    associationOptionsFailed.value = true;
  } finally {
    associationOptionsLoading.value = false;
  }
};
const openAssociation = () => {
  associationMode.value = true;
  selectedRow.value = undefined;
  associationAccessPointID.value = '';
  Object.assign(draft, { cluster: '', file: '', data: '' });
  saveError.value = '';
  editorVisible.value = true;
  loadAssociationOptions();
};
const openEditor = (row: CloudSecurityGroupBinding) => {
  associationMode.value = false;
  selectedRow.value = row;
  associationAccessPointID.value = '';
  Object.assign(draft, bindingFor(row));
  saveError.value = '';
  editorVisible.value = true;
};
const closeEditor = () => {
  if (!saving.value) editorVisible.value = false;
};
const beforeEditorClose = () => !saving.value;
const saveBinding = async () => {
  if (!editorRow.value) return;
  saving.value = true;
  saveError.value = '';
  try {
    await TopoService.CloudSecurityGroupBindingUpdate({
      accesspoint_id: editorRow.value.accesspoint.accesspoint_id,
      pool_binding: { cluster: draft.cluster, file: draft.file, data: draft.data },
    });
    editorVisible.value = false;
    Message({ theme: 'success', message: t('cloudSecurityGroup.saveSuccess') });
    getBindings();
  } catch (error) {
    saveError.value = error instanceof Error ? error.message : t('cloudSecurityGroup.saveFailed');
  } finally {
    saving.value = false;
  }
};

onMounted(refresh);
onBeforeUnmount(() => {
  requestId += 1;
});
</script>

<style scoped>
.pool-overview {
  padding: 20px;
  overflow: auto;
  background: linear-gradient(135deg, #f0f6ff 0%, #f8faff 55%, #f5f7fa 100%);
  border: 1px solid #dcdee5;
  border-radius: 8px;
  max-height: 248px;
}

.pool-overview-header {
  margin-bottom: 16px;
}

.pool-overview-header h2 {
  margin: 0;
  color: #63656e;
  font-size: 14px;
  font-weight: 400;
  line-height: 22px;
}

.pool-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}

.pool-card {
  min-width: 0;
  padding: 16px;
  background: #fff;
  border: 1px solid #e6eaf2;
  border-radius: 6px;
  box-shadow: 0 2px 6px rgb(49 50 56 / 5%);
}

.pool-card-header {
  display: flex;
  align-items: center;
  margin-bottom: 14px;
  gap: 12px;
}

.pool-card-title {
  flex: 1;
  overflow: hidden;
  min-width: 0;
  color: #313238;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.vendor-tag {
  flex-shrink: 0;
  padding: 1px 8px;
  color: #1768e4;
  background: #edf4ff;
  border: 1px solid #c7dcff;
  border-radius: 3px;
  font-size: 12px;
  line-height: 18px;
}

.pool-meta-row {
  display: flex;
  align-items: baseline;
  color: #313238;
  font-size: 12px;
  line-height: 22px;
  gap: 12px;
}

.pool-meta-row + .pool-meta-row {
  margin-top: 6px;
}

.pool-meta-label {
  flex: 0 0 68px;
  color: #979ba5;
}

.pool-meta-row code {
  overflow: hidden;
  color: #63656e;
  font-family: inherit;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.security-group-row {
  align-items: flex-start;
}

.security-group-list {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  min-width: 0;
  gap: 4px 8px;
}

.security-group-list code {
  padding: 0 6px;
  color: #4d4f56;
  background: #f0f1f5;
  border-radius: 2px;
  line-height: 20px;
}

.pool-empty-value {
  color: #979ba5;
}

.binding-summary {
  padding: 14px 16px;
  color: #63656e;
  background: #f5f7fa;
  border: 1px solid #e9edf3;
  border-radius: 4px;
  font-size: 12px;
  line-height: 24px;
}

.binding-summary > div {
  display: flex;
  gap: 12px;
}

.binding-summary span {
  flex: 0 0 60px;
  color: #979ba5;
}

.binding-summary strong {
  overflow-wrap: anywhere;
  color: #313238;
  font-weight: 400;
}

.channel-section {
  padding: 18px;
  margin-bottom: 16px;
  background: #fafbfd;
  border: 1px solid #e6eaf2;
  border-radius: 6px;
}

.channel-section h3 {
  padding-bottom: 12px;
  margin: 0 0 16px;
  color: #313238;
  border-bottom: 1px solid #e9edf3;
  font-size: 14px;
  font-weight: 600;
}

.channel-field-label {
  margin-bottom: 6px;
  color: #313238;
  font-size: 12px;
  font-weight: 600;
  line-height: 20px;
}

.channel-field-description {
  margin-bottom: 8px;
  color: #979ba5;
  font-size: 12px;
  line-height: 18px;
}

.pool-binding-field {
  padding-top: 16px;
  margin-top: 16px;
  border-top: 1px dashed #dcdee5;
}

.endpoint-list {
  padding: 8px 12px;
  overflow: auto;
  color: #63656e;
  background: #fff;
  border: 1px solid #e6eaf2;
  border-radius: 4px;
  max-height: 132px;
  font-size: 12px;
  line-height: 20px;
}

.endpoint-item {
  display: flex;
  align-items: flex-start;
  padding: 3px 0;
  gap: 8px;
}

.endpoint-item i {
  flex: 0 0 4px;
  height: 4px;
  margin-top: 8px;
  background: #a3c5fd;
  border-radius: 50%;
}

.endpoint-item span {
  overflow-wrap: anywhere;
}

.endpoint-empty {
  display: block;
  padding: 3px 0;
  color: #979ba5;
}
</style>
