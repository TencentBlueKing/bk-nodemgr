<template>
  <div class="detail-table-wrap">
    <bk-loading
      title="数据加载中"
      :loading="loading"
      class="w-full mt-[16px]"
    >
      <Table
        class="w-full filterTable"
        ref="tableRef"
        :data="list"
        :empty-text="$t('table.empty')"
        empty-cell-text="--"
        :pagination="pagination"
        :sort-config="sortConfig"
        :show-settings="isShowSetting"
        :settings="settings"
        :max-height="maxHeight"
        @setting-change="handleSettingChange"
        @column-filter="handleFilter"
        @page-value-change="handlePageValueChange"
        @page-limit-change="handlePageLimitChange">
        <template #prepend>
          <div v-if="hasSelection" class="flex items-center justify-center h-[30px] bg-[#ebecf0] text-[12px]">
            <template v-if="isCrossPageSelection">
              {{ $t('taskDetail.table.crossPageSelected') }}
              <span class="font-bold mx-1"> {{ pagination.count - excludedIds.size }} </span>
              <span>{{ $t('taskDetail.table.items') }}</span>
              <Button text theme="primary" @click="handleClearSelection">
                {{ $t('taskDetail.table.cancelSelection') }}
              </Button>
            </template>
            <template v-else>
              <span>{{ $t('taskDetail.table.selected') }}</span>
              <span class="font-bold mx-1"> {{ selection.length }} </span>
              <span>{{ $t('taskDetail.table.items') }}</span>
              <Button
                v-if="pagination.count > pagination.limit"
                text theme="primary"
                @click="handleSelectAllCrossPage">
                {{ $t('taskDetail.table.selectAllPages', { x: pagination.count }) }}
              </Button>
              <Button v-else text theme="primary" @click="handleClearSelection">
                {{ $t('taskDetail.table.cancelSelection') }}
              </Button>
            </template>
          </div>
        </template>
        <TableColumn width="55" fixed="left">
          <template #header>
            <Button text class="flex items-center justify-start">
              <Checkbox
                :model-value="isCurrentPageAllChecked"
                :indeterminate="isIndeterminate"
                @change="handleHeaderClick" />
              <Dropdown trigger="click" placement="bottom-start">
                <i class="nodeman-icon nc-arrow-down ml-1 text-[18px]"></i>
                <template #content>
                  <Dropdown.DropdownMenu>
                    <Dropdown.DropdownItem @click="handleSelectCurrentPage">
                      {{ $t('taskDetail.filter.currentPage') }}
                    </Dropdown.DropdownItem>
                    <!-- 参考批量操作下拉项：整行可点，禁用态手动置灰并拦截点击（DropdownItem 无 disabled 属性） -->
                    <Dropdown.DropdownItem
                      :disabled="pagination.count <= pagination.limit"
                      :class="{ 'operate-item-disabled': pagination.count <= pagination.limit }"
                      @click="handleSelectAllCrossPage()"
                    >
                      {{ $t('taskDetail.filter.crossSelected') }}
                    </Dropdown.DropdownItem>
                  </Dropdown.DropdownMenu>
                </template>
              </Dropdown>
            </Button>
          </template>
          <template #default="{ row }">
            <Checkbox class="mt-[6px]" :model-value="row.checked" @change="(val) => handleRowCheck(val, row)" />
          </template>
        </TableColumn>
        <TableColumn
          field="bk_host_id"
          title="Host ID"
          fixed="left"
          :min-width="100"
        ></TableColumn>
        <TableColumn
          :label="$t('topoManager.workAreaDetail.table.ipv4')"
          field="bk_host_innerip"
          show-overflow="tooltip"
          fixed="left"
          :width="120">
        </TableColumn>
        <TableColumn
          :label="$t('topoManager.workAreaDetail.table.ipv6')"
          field="bk_host_innerip_v6"
          show-overflow="tooltip"
          :min-width="130">
        </TableColumn>
        <TableColumn
          :label="t('platform.nodeMan.addressing_mode')"
          field="bk_addressing"
          show-overflow="tooltip"
          :min-width="120">
          <template #default="{ row }">
            {{ row.bk_addressing === 'dynamic' ? t('platform.nodeMan.addressing_dynamic') : row.bk_addressing === 'static' ? t('platform.nodeMan.addressing_static') : '--' }}
          </template>
        </TableColumn>
        <TableColumn
          :label="$t('installProxy.exportIP')"
          field="export_ip"
          show-overflow="tooltip"
          :min-width="130">
        </TableColumn>
        <TableColumn
          :label="$t('installProxy.serviceIP')"
          field="advertise_ip"
          show-overflow="tooltip"
          :min-width="130">
        </TableColumn>
        <TableColumn
          :label="$t('installProxy.loginIP')"
          field="login_ip"
          show-overflow="tooltip"
          :min-width="130">
        </TableColumn>
        <TableColumn
          :label="$t('installProxy.businessName')"
          field="bk_biz_id"
          show-overflow="tooltip"
          :min-width="100">
          <template #default="{ row }">
            {{ businessList.find(item => item.bk_biz_id === row.bk_biz_id)?.bk_biz_name }}
          </template>
        </TableColumn>
        <TableColumn
          field="bk_networkarea_id"
          :title="t('platform.nodeMan.bk_cloud_name')"
          :filter="filterOptionSource.bk_networkarea_id"
          :min-width="132"
          show-overflow
        >
          <template #default="{ row }">
            <RouterLink
              v-if="route.name === 'proxy' && canNavigateToArea(row.bk_networkarea_id)"
              :to="{ name: 'networkareaDetail', params: { workarea: row.bk_networkarea_id } }"
              class="text-[#3A84FF]"
              @click.stop
            >
              {{ getAreaLabel(row) }}
            </RouterLink>
            <template v-else>{{ getAreaLabel(row) }}</template>
          </template>
        </TableColumn>
        <TableColumn
          show-overflow
          field="bk_networkunit_id"
          :title="t('platform.nodeMan.bk_cloud_unit')"
          :filter="filterOptionSource.bk_networkunit_id"
          :min-width="130"
        >
          <template #default="{ row }">
            <RouterLink
              v-if="route.name === 'proxy' && canNavigateToArea(row.bk_networkarea_id)
                && Number.isInteger(row.bk_networkunit_id) && isNetworkUnitAssigned(row.bk_networkunit_id)"
              :to="{
                name: 'networkareaDetail',
                params: { workarea: row.bk_networkarea_id, workUnit: row.bk_networkunit_id },
              }"
              class="text-[#3A84FF]"
              @click.stop
            >
              {{ getUnitLabel(row) }}
            </RouterLink>
            <template v-else>{{ getUnitLabel(row) }}</template>
          </template>
        </TableColumn>
        <TableColumn
          field="dept_name"
          :title="t('platform.nodeMan.dept_name')"
          :filter="filterOptionSource.dept_name"
          :min-width="120"
        ></TableColumn>
        <TableColumn
          label="Agent ID"
          field="bk_agent_id"
          show-overflow="tooltip"
          :width="200">
        </TableColumn>
        <TableColumn
          :label="$t('topoManager.workAreaDetail.table.proxyVersion')"
          field="node_version"
          show-overflow="tooltip"
          :filter="filterOptionSource.node_version"
          :min-width="150">
        </TableColumn>
        <TableColumn
          :label="$t('topoManager.workAreaDetail.table.proxyStatus')"
          field="node_status"
          show-overflow="tooltip"
          :filter="filterOptionSource.node_status"
          :width="115">
          <template #default="{ row }">
            <div class="flex items-center" v-if="row.node_status">
              <i :class="getStatusIconClass(row.node_status)"></i>
              <div>{{ statusMap.get(row.node_status) || row.node_status }}</div>
            </div>
            <div class="flex items-center" v-else>
              <span>--</span>
            </div>
          </template>
        </TableColumn>
        <TableColumn
          :label="$t('installProxy.proxyTags')"
          field="proxy_tags"
          show-overflow="tooltip"
          :min-width="300">
          <template #default="{ row }">
            <div class="flex items-center gap-[4px]">
              <div v-for="tag in getOrderedProxyTags(row.proxy_tags)" :key="tag">
                <Popover
                  theme="light"
                  trigger="hover"
                  placement="top"
                  :arrow="true"
                  :max-width="280"
                  :offset="8"
                  :popover-delay="[0, 100]"
                  :component-event-delay="0"
                >
                  <Tag>{{ proxyTagMap[tag] }}</Tag>
                  <template #content>
                    <div class="text-[12px] leading-[20px]">
                      <p>{{ proxyTagListTooltipMap[tag] }}</p>
                    </div>
                  </template>
                </Popover>
              </div>
            </div>
          </template>
        </TableColumn>
        <TableColumn
          :title="$t('installProxy.pluginNum')"
          field="pluginNum"
          :min-width="122"
        >
          <template #default="{ row }">
            <Button text theme="primary" @click="openSidebar(row)">
              {{ row.pluginNum || 0 }}
              <i class="nodeman-icon nc-plug-in ml-[5px]"></i>
            </Button>
          </template>
        </TableColumn>
        <TableColumn
          :label="$t('topoManager.workAreaDetail.table.action')"
          field="action"
          fixed="right"
          show-overflow="tooltip"
          :width="160">
          <template #default="{ row }">
            <div class="flex">
              <!-- 编辑按钮：有权限正常，无权限置灰+hover带锁+点击申请 -->
              <Button
                v-if="hasRowProxyOperateAuth(row)"
                theme="primary"
                text
                class="mr-[12px]"
                @click="handleEdit(row)"
              >
                {{ $t('topoManager.workAreaDetail.table.edit') }}
              </Button>
              <span
                v-else
                class="inline-flex items-center auth-lock-wrapper mr-[12px]"
                @click="handleProxyRowAuthClick(row, $event)"

                @mouseenter="handleProxyRowAuthMouseEnter(row, $event)"
                @mousemove="handleProxyRowAuthMouseMove(row, $event)"
                @mouseleave="authLockMouseLeave()"
              >
                <Button theme="primary" text class="auth-disabled-text-btn">
                  {{ $t('topoManager.workAreaDetail.table.edit') }}
                </Button>
              </span>
              <!-- 更多操作：始终可点击，内部选项根据 hasAuth 控制是否带锁 -->
              <MoreAction
                :ipv4="row.bk_host_innerip"
                :data="[row]"
                :has-auth="hasRowProxyOperateAuth(row)"
                :unit-proxy-count="unitProxyCount"
                :unit-agent-count="unitAgentCount"
                @reinstall="handleReinstall(row)"
                @assign-unit="emit('assignUnit', row)"
                @ops-setting="emit('opsSetting', row)"
                @auth-click="handleProxyRowAuthClick(row)"
                @auth-lock-enter="handleProxyRowAuthMouseEnter(row, $event)"
                @auth-lock-move="handleProxyRowAuthMouseMove(row, $event)"
                @auth-lock-leave="authLockMouseLeave()">
                <i class="nodeman-icon nc-more cursor"></i>
              </MoreAction>
            </div>
          </template>
        </TableColumn>
      </Table>
    </bk-loading>
    <edit-proxy-sideslider
      v-model:is-show="sidesliderData.isShow"
      :data="sidesliderData.data"
      @update="handleUpdate"
    >
    </edit-proxy-sideslider>
    <ReinstallProxy
      v-model:is-show="isShowInstallProxy"
      :data="reinstallData"
      :bk_networkunit_id="bkNetworkunitId"
    />
    <!-- 侧边栏 -->
    <processSideslider
      v-model:is-show="isShowSideslider"
      type="node"
      node-type="proxy"
      :node="currentProxy"
    ></processSideslider>
  </div>
</template>

<script lang="ts" setup>
import { Button, Checkbox, Dropdown, Popover, rootProviderKey, Tag, useGlobalConfig } from 'bkui-vue';
import { en, zhCn } from 'bkui-vue/lib/locale';
import { debounce } from 'lodash';
import { computed, provide, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { RouterLink, useRoute } from 'vue-router';

import { Table, TableColumn } from '@blueking/table';

import processSideslider from '../../../node/plugin/process-sideslider.vue';
import ReinstallProxy from '../../install-proxy/reinstall-proxy.vue';

import EditProxySideslider from './edit-proxy-sideslider.vue';
import MoreAction from './more-action.vue';

import type { TopoHostDistinctRespData } from '@/@types/topo';
import type {
  TopoHostExactConditions,
  TopoHostFuzzyConditions,
} from '@/@types/topo.d';
import { AGENT_NODE_STATUS_LIST, getStatusIconClass } from '@/common/agent-status';
import { isNetworkUnitAssigned } from '@/common/const';
import { formatIdName } from '@/common/util';
import { ProcessAPIService } from '@/api/modules/process';
import { TopoService } from '@/api/modules/topo';
import useAuthLock from '@/composables/use-auth-lock';
import useDynamicsHeight from '@/composables/use-table-height';
import useTableSetting from '@/composables/use-table-setting';
import { useAuthStore } from '@/stores/auth';
import { useMainStore } from '@/stores/main';
import { usePermissionStore } from '@/stores/permission';

interface FilterOption {
  list: { text: string; value: string }[];
  checked: string[];
  filterScope: string;
}

const props = defineProps({
  searchSelectValue: {
    type: Array,
    default: [],
  },
  bkNetworkunitId: {
    type: Number,
    default: 0,
  },
  hasProxyOperateAuth: {
    type: Boolean,
    default: true,
  },
  unitProxyCount: {
    type: Number,
    default: 0,
  },
  unitAgentCount: {
    type: Number,
    default: 0,
  },
});
const emit = defineEmits(['update:searchSelectValue', 'selectChange', 'getData', 'excludedIdsChange', 'updateCrossPage', 'updateSearchSelectData', 'authClick', 'assignUnit', 'opsSetting']);

const { t, locale } = useI18n();
provide(rootProviderKey, reactive({
  ...useGlobalConfig().value,
  locale: computed(() => (locale.value === 'en-US' ? en : zhCn)),
}));
const route = useRoute();
const workAreaId = Number(route.params.workarea);
const list = ref<Host[]>([]);
const pagination = reactive({ count: 0, limit: 20, current: 1, remote: true });
const sortConfig = ref({ multiple: true });
const mainStore = useMainStore();
const authStore = useAuthStore();
const permissionStore = usePermissionStore();
const PROXY_OPERATE_AUTH_ITEM = {
  id: 'proxy_operate',
  action: 'proxy_operate',
  resourceType: 'biz',
  routes: [],
};
const {
  handleMouseEnter: authLockMouseEnter,
  handleMouseMove: authLockMouseMove,
  handleMouseLeave: authLockMouseLeave,
  handleAuthClick: authLockHandleAuthClick,
} = useAuthLock('proxy_operate', () => mainStore.selectedBusinessId);
const businessList = computed(() => mainStore.businessList);
const sidesliderData = reactive<{
  isShow: boolean,
  data: Host | null
}>({
  isShow: false,
  data: null,
});
const proxyTagMap = ref({
  dedicated_installer: t('installProxy.installJump'),
  cluster_tunnel: t('installProxy.agentControl'),
  file_tunnel: t('installProxy.fileTransfer'),
  data_tunnel: t('installProxy.dataReport'),
});
const proxyTagListTooltipMap = ref({
  dedicated_installer: t('installProxy.installJumpListTooltip'),
  cluster_tunnel: t('installProxy.agentControlListTooltip'),
  file_tunnel: t('installProxy.fileTransferListTooltip'),
  data_tunnel: t('installProxy.dataReportListTooltip'),
});
const proxyTagDisplayOrder = ['dedicated_installer', 'cluster_tunnel', 'file_tunnel', 'data_tunnel'];
const proxyTagOrderMap = new Map(proxyTagDisplayOrder.map((tag, index) => [tag, index]));
const getOrderedProxyTags = (tags: string[] = []) => [...tags].sort((a, b) => {
  const aIndex = proxyTagOrderMap.get(a) ?? Number.MAX_SAFE_INTEGER;
  const bIndex = proxyTagOrderMap.get(b) ?? Number.MAX_SAFE_INTEGER;
  if (aIndex === bIndex) {
    return a.localeCompare(b);
  }
  return aIndex - bIndex;
});
const getProxyRowBizId = (row: Host): number | undefined => {
  if (route.name !== 'proxy') return undefined;
  return (row as any).bk_biz_id ?? row.info?.bk_biz_id;
};
const hasRowProxyOperateAuth = (row: Host): boolean => {
  const bkBizId = getProxyRowBizId(row);
  if (bkBizId === undefined || bkBizId === null) return props.hasProxyOperateAuth;
  return authStore.hasAuthorizedResource('proxy_operate', bkBizId);
};
const handleProxyRowAuthClick = async (row: Host, e?: MouseEvent) => {
  const bkBizId = getProxyRowBizId(row);
  if (bkBizId === undefined || bkBizId === null) {
    await authLockHandleAuthClick(e);
    return;
  }
  e?.stopPropagation();
  e?.preventDefault();
  authLockMouseLeave();
  await authStore.batchVerify([PROXY_OPERATE_AUTH_ITEM], bkBizId);
  const detail = authStore.permissionDetail;
  if (detail) {
    permissionStore.showDialog(detail);
  }
};
const handleProxyRowAuthMouseEnter = (row: Host, e: MouseEvent) => {
  authLockMouseEnter(e, hasRowProxyOperateAuth(row));
};
const handleProxyRowAuthMouseMove = (row: Host, e: MouseEvent) => {
  authLockMouseMove(e, hasRowProxyOperateAuth(row));
};
const { isShowSetting, settings, handleSettingChange } = useTableSetting({
  checked: [
    'bk_host_innerip',
    'export_ip',
    'advertise_ip',
    'login_ip',
    'bk_biz_id',
    'bk_networkarea_id',
    'bk_networkunit_id',
    'bk_agent_id',
    'node_version',
    'node_status',
    'proxy_tags',
    'pluginNum',
    'action',
  ],
  disabled: ['action'],
}, `topoMng-workarea-detail-${String(route.name)}`);
// 表格勾选
const selection = computed(() => list.value.filter((item: any) => item.checked));
const setRowCheckedByHostId = (hostId: number, checked: boolean) => {
  const target = list.value.find(item => item.bk_host_id === hostId);
  if (target) {
    target.checked = checked;
  }
};
const handleSelectChange = ({
  checked,
  row,
}: {
  checked: boolean;
  row: any;
}) => {
  if (!row) return;
  const hostId = Number(row.bk_host_id);
  if (!Number.isSafeInteger(hostId) || hostId <= 0) return;
  setRowCheckedByHostId(hostId, checked);
  emit('selectChange', selection.value);
};

// 表格全选
const handleSelectAllChange = ({ checked }: { checked: boolean }) => {
  list.value.forEach((item: any) => (item.checked = checked));
  emit('selectChange', selection.value);
};

// --- 跨页全选核心状态 ---
const isCrossPageSelection = ref(false); // 是否开启跨页全选模式
const excludedIds = ref<Set<number>>(new Set()); // 全选模式下，用户手动"取消勾选"的 ID 集合
// 计算属性：是否有任何选中（用于禁用批量按钮）
const hasSelection = computed(() => list.value.some(item => item.checked) || isCrossPageSelection.value);

// 计算属性：当前页是否全选（用于表头 Checkbox 状态）
// eslint-disable-next-line max-len
const isCurrentPageAllChecked = computed(() => list.value.length > 0 && list.value.every(item => item.checked));
const isIndeterminate = computed(() => {
  const selectedCount = list.value.filter(item => item.checked).length;
  return selectedCount > 0 && selectedCount < list.value.length;
});

// 1. 处理单行勾选
const handleRowCheck = (checked: boolean, row: any) => {
  const hostId = Number(row.bk_host_id);
  if (!Number.isSafeInteger(hostId) || hostId <= 0) return;
  setRowCheckedByHostId(hostId, checked);
  if (isCrossPageSelection.value) {
    if (!checked) {
      excludedIds.value.add(hostId);
    } else {
      excludedIds.value.delete(hostId);
    }
  }
};

// 2. 跨页全选
const handleSelectAllCrossPage = async () => {
  isCrossPageSelection.value = true;
  excludedIds.value.clear();

  // 更新当前页的选中状态
  list.value.forEach(item => (item.checked = true));
};

// 3. 取消选择
const handleClearSelection = () => {
  isCrossPageSelection.value = false;
  excludedIds.value.clear();
  list.value.forEach(item => (item.checked = false));
};

// 分页切换
const handlePageValueChange = (page: number) => {
  pagination.current = page;
  getProxyList();
};
const handlePageLimitChange = (limit: number) => {
  pagination.limit = limit;
  pagination.current = 1;
  getProxyList();
};

// 4. 本页全选
const handleSelectCurrentPage = () => {
  isCrossPageSelection.value = false;
  list.value.forEach(item => (item.checked = true));
};

// 5. 表头 Checkbox 快速切换
const handleHeaderClick = () => {
  isCurrentPageAllChecked.value ? handleClearSelection() : handleSelectCurrentPage();
};

const tableRef = ref();
const loading = ref(false);
// 管控区域详情页 vs proxy状态页 的页面占用高度不同，需根据路由区分
const tableOffset = computed(() => (route.name === 'proxy' ? 300 : 445));
const { maxHeight } = useDynamicsHeight(tableOffset.value);

const handleFilter = ({ checked, field }: { checked: string[]; field: string }) => {
  // 1. 克隆一份数据，避免直接修改 props
  const newValue = [...props.searchSelectValue];

  const index = newValue.findIndex((item: any) => item.id === field);
  if (index > -1) newValue.splice(index, 1);

  if (checked.length) {
    newValue.push({
      id: field,
      name: field,
      values: checked.map((item: any) => {
        let name = item;
        if (field === 'bk_networkarea_id') name = networkAreaListMap.value.get(Number(item)) || item;
        if (field === 'bk_networkunit_id') name = networkUnitListMap.value.get(Number(item)) || item;
        if (field === 'node_status') name = statusMap.value.get(item) || item;
        return { id: item, name };
      }),
    });
  }

  // 2. 通过 emit 通知父组件更新，后续 watch(searchSelectValue) 会同步 filterOptionSource
  emit('update:searchSelectValue', newValue);
};

// 状态文案映射（从共享模块 + i18n 生成，覆盖全量 9 个 NodeStatus）
const statusMap = computed(() => {
  const map = new Map<string, string>();
  AGENT_NODE_STATUS_LIST.forEach((status) => {
    map.set(status, t(`platform.nodeMan.agentNodeStatus.${status}`));
  });
  return map;
});

const searchSelectValue = computed(() => props.searchSelectValue);
const filterOptionSource: Record<string, FilterOption> = reactive({
  bk_networkarea_id: { list: [], checked: [], filterScope: 'all' },
  bk_networkunit_id: { list: [], checked: [], filterScope: 'all' },
  dept_name: { list: [], checked: [], filterScope: 'all' },
  node_version: { list: [], checked: [], filterScope: 'all' },
  node_status: { list: [], checked: [], filterScope: 'all' },
});

// 同步 searchSelectValue 到表头筛选面板的选中态（搜索框清空/修改时表头筛选面板同步更新）
watch(() => searchSelectValue.value, () => {
  Object.keys(filterOptionSource).forEach((key) => {
    filterOptionSource[key].checked = [];
  });
  searchSelectValue.value.forEach((item: any) => {
    if (filterOptionSource[item.id]) {
      filterOptionSource[item.id].checked = item.values?.map((v: any) => v.id) ?? [];
    }
  });
}, { deep: true, immediate: true });

// ---------- 侧边栏 ----------
const isShowSideslider = ref(false);
const currentProxy = ref();
// 打开侧边栏并加载进程列表
const openSidebar = async (proxy) => {
  isShowSideslider.value = true;
  currentProxy.value = proxy;
};

const handleEdit = (row: Host) => {
  sidesliderData.isShow = true;
  sidesliderData.data = row;
};
const IPV4_REG = /^((25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(25[0-5]|2[0-4]\d|[01]?\d\d?)$/;
const IPV6_REG = /^(?:[A-F0-9]{1,4}:){7}[A-F0-9]{1,4}$/i;
const AREA_IP_REG = /^(\d+):(.+)$/; // 管控区域ID:IP 格式
const fuzzyKeys = new Set([
  'dept_name',
]);
const getParams = () => {
  const params = {
    page: {
      limit: pagination.limit,
      offset: (pagination.current - 1) * pagination.limit,
    },
    exact_include_conditions: {
      node_role: ['proxy'],
    } as TopoHostExactConditions,
    fuzzy_include_conditions: {} as TopoHostFuzzyConditions,
  };
  if (route.name === 'proxy') {
    params.exact_include_conditions.bk_biz_id = mainStore.selectedBusinessId;
  }
  if (props.bkNetworkunitId) {
    params.exact_include_conditions.bk_networkunit_id = [props.bkNetworkunitId];
  }
  searchSelectValue.value.forEach((item: any) => {
    // IP 字段：自动识别 IPv4/IPv6 并分类
    if (item.id === 'ip' && item.values?.length) {
      const ipv4List: string[] = [];
      const ipv6List: string[] = [];
      item.values.forEach((value: any) => {
        if (IPV4_REG.test(value.id)) {
          ipv4List.push(value.id);
        } else if (IPV6_REG.test(value.id)) {
          ipv6List.push(value.id);
        }
      });
      if (ipv4List.length > 0) {
        params.exact_include_conditions.bk_host_innerip = ipv4List;
      }
      if (ipv6List.length > 0) {
        params.exact_include_conditions.bk_host_innerip_v6 = ipv6List;
      }
      return;
    }

    // 管控区域ID:IP：自动拆分为 bk_networkarea_id + IP 列表
    if (item.id === 'area_ip' && item.values?.length) {
      const areaIds = new Set<number>();
      const ipv4List: string[] = [];
      const ipv6List: string[] = [];
      item.values.forEach((value: any) => {
        const match = AREA_IP_REG.exec(value.id);
        if (match) {
          const areaId = Number(match[1]);
          const ip = match[2];
          areaIds.add(areaId);
          if (IPV4_REG.test(ip)) {
            ipv4List.push(ip);
          } else if (IPV6_REG.test(ip)) {
            ipv6List.push(ip);
          }
        }
      });
      if (areaIds.size > 0) {
        params.exact_include_conditions.bk_networkarea_id = Array.from(areaIds);
      }
      if (ipv4List.length > 0) {
        params.exact_include_conditions.bk_host_innerip = ipv4List;
      }
      if (ipv6List.length > 0) {
        params.exact_include_conditions.bk_host_innerip_v6 = ipv6List;
      }
      return;
    }

    // Host ID：仅按精确条件传递，不参与任何自动识别/模糊匹配
    if (item.id === 'bk_host_id' && item.values?.length) {
      const hostIds = item.values
        .map((value: any) => String(value.id).trim())
        .filter((value: string) => /^\d+$/.test(value))
        .map((value: string) => Number(value))
        .filter((value: number) => Number.isSafeInteger(value) && value > 0);

      const uniqueHostIds = Array.from(new Set(hostIds));
      if (uniqueHostIds.length > 0) {
        params.exact_include_conditions.bk_host_id = uniqueHostIds;
      }
      return;
    }

    // 管控区域ID：字符串转数字（从管控区域列表跳转或搜索框筛选）
    if (item.id === 'bk_networkarea_id' && item.values?.length) {
      const areaIds = item.values
        .map((value: any) => Number(value.id))
        .filter((value: number) => Number.isSafeInteger(value));
      if (areaIds.length > 0) {
        params.exact_include_conditions.bk_networkarea_id = Array.from(new Set(areaIds));
      }
      return;
    }

    // 管控单元ID：字符串转数字，无法转换的输入（如直接回车的文本）不生效
    if (item.id === 'bk_networkunit_id' && item.values?.length) {
      const unitIds = item.values
        .map((value: any) => Number(value.id))
        .filter((value: number) => Number.isSafeInteger(value));
      if (unitIds.length > 0) {
        params.exact_include_conditions.bk_networkunit_id = Array.from(new Set(unitIds));
      }
      return;
    }

    const target = fuzzyKeys.has(item.id)
      ? params.fuzzy_include_conditions
      : params.exact_include_conditions;
    target[item.id] = item.values?.map((value: any) => value.id);
  });
  return params;
};
const getProxyList = async () => {
  loading.value = true;
  const res = await TopoService.HostList(getParams()).catch((err) => {
    console.error('获取Proxy列表失败:', err);
    return {
      total: 0,
      items: [],
    };
  });
  pagination.count = res.total;

  const pluginNumMap = await ProcessAPIService.GetProcessDistributionByHostID({
    exact_include_conditions: {
      bk_host_id: res.items.map((item: any) => item.bk_host_id),
    },
  }).catch((err: any) => {
    console.error('获取插件数量失败:', err);
    return {} as Record<number, number>;
  });

  list.value = res.items.map((item: any) => {
    let isChecked = false;
    if (isCrossPageSelection.value) {
      // 如果是跨页模式，只要不在排除名单里就是选中
      isChecked = !excludedIds.value.has(item.bk_host_id);
    }
    return {
      ...item.state,
      ...item.info,
      ...item,
      bk_host_innerip: item.info.bk_host_innerip_list?.join(',') || '',
      bk_host_innerip_v6: item.info.bk_host_innerip_v6_list?.join(',') || '',
      pluginNum: pluginNumMap[item.bk_host_id] || 0,
      checked: isChecked,
    };
  });
  emit('getData', list.value);
  loading.value = false;
};
const handleUpdate = async () => {
  await getProxyList();
};
const isShowInstallProxy = ref(false);
const reinstallData = ref<Host[]>([]);
const handleReinstall = (row: Host) => {
  isShowInstallProxy.value = true;
  reinstallData.value = [row];
};

/**
 * 获取主机筛选条件的唯一值
 */
const networkAreaListMap = ref(new Map<number, string>([]));
const networkUnitListMap = ref(new Map<number, string>([]));
const unassignedAreaId = Number(window.PROJECT_CONFIG.UNASSIGNED_NETWORK_AREA_ID);
const canNavigateToArea = (id: unknown): boolean => Number.isInteger(id) && Number(id) >= 0 && id !== unassignedAreaId;

// Display as [id] name; prefer the resolved label (e.g. unassigned) over the row snapshot
const getAreaLabel = (row: any) => networkAreaListMap.value.get(row.bk_networkarea_id)
  || formatIdName(row.bk_networkarea_id, row.bk_networkarea_name);
const getUnitLabel = (row: any) => networkUnitListMap.value.get(row.bk_networkunit_id)
  || formatIdName(row.bk_networkunit_id, row.bk_networkunit_name);

const hostDistinct = ref<TopoHostDistinctRespData | null>();
function getUniqueChildrenFrom <K extends keyof TopoHostDistinctRespData>(
  prop: K,
  keyMap?: Map<number | string, string | number>,
) {
  const uniqueValues = hostDistinct.value?.[prop] || [];
  return uniqueValues
    .filter((item: any) => item !== '')
    .map((value: any) => ({
      id: value,
      name: keyMap?.get(value) || String(value),
    }));
}
const getNetworkAreaList = async (data: {bk_networkarea_id: number[]} | null) => {
  const res = await TopoService.NetworkAreaList({
    page: { limit: 0 },
    exact_include_conditions: { bk_networkarea_id: data?.bk_networkarea_id || [] },
  }).catch((err: any) => {
    console.error('获取管控区域列表失败:', err);
    return { total: 0, items: [] };
  });
  networkAreaListMap.value.set(Number(window.PROJECT_CONFIG.UNASSIGNED_NETWORK_AREA_ID), t('platform.nodeMan.agentStatus.unassigned'));
  res.items.forEach((item) => {
    networkAreaListMap.value.set(
      item.bk_networkarea_id,
      formatIdName(item.bk_networkarea_id, item.bk_networkarea_name),
    );
  });
};

const getNetworkUnitList = async (data: {bk_networkunit_id: number[]} | null) => {
  const res = await TopoService.NetworkUnitListBrief({
    exact_include_conditions: { bk_networkunit_id: data?.bk_networkunit_id || [] },
  }).catch((err: any) => {
    console.error('获取管控单元列表失败:', err);
    return { total: 0, items: [] };
  });
  networkUnitListMap.value.set(-1, t('platform.nodeMan.agentStatus.unassigned'));
  res.items.forEach((item) => {
    networkUnitListMap.value.set(
      item.bk_networkunit_id,
      formatIdName(item.bk_networkunit_id, item.bk_networkunit_name),
    );
  });
};

const getHostDistinct = async () => {
  const params = {
    role_type: 'proxy' as const,
  };
  const res = await TopoService.HostDistinct(params).catch((err: any) => {
    console.error('获取主机筛选条件唯一值失败:', err);
    return null;
  });
  await Promise.all([
    getNetworkAreaList(res),
    getNetworkUnitList(res),
  ]);
  if (res) {
    hostDistinct.value = res;
    Object.keys(res).forEach((key: any) => {
      if (filterOptionSource[key]) {
        filterOptionSource[key].list = res[key]
          .filter((item: any) => item !== '')
          .map((value: string | number) => {
            let text = value;
            if (key === 'bk_networkarea_id') text = networkAreaListMap.value.get(Number(value)) || value;
            if (key === 'bk_networkunit_id') text = networkUnitListMap.value.get(Number(value)) || value;
            if (key === 'node_status') text = statusMap.value.get(value as string) || value;
            return { text, value };
          });
        // 管控区域筛选项排序：未分配最后，0（默认）最前，其余 ID 降序
        if (key === 'bk_networkarea_id') {
          filterOptionSource[key].list.sort((a: any, b: any) => {
            const aId = Number(a.value);
            const bId = Number(b.value);
            const unassignedAreaID = Number(window.PROJECT_CONFIG.UNASSIGNED_NETWORK_AREA_ID);
            if (aId === unassignedAreaID) return 1;
            if (bId === unassignedAreaID) return -1;
            if (aId === 0) return -1;
            if (bId === 0) return 1;
            return bId - aId;
          });
        }
      }
    });

    // 更新searchSelectData
    const searchSelectData = [
      {
        name: 'IP',
        id: 'ip',
        multiple: true,
      },
      {
        name: `${t('platform.nodeMan.bk_cloud_name')}ID:IP`,
        id: 'area_ip',
        multiple: true,
      },
      {
        id: 'bk_host_id',
        name: 'Host ID',
      },
      {
        name: 'AgentID',
        id: 'bk_agent_id',
      },
      {
        name: t('platform.nodeMan.bk_cloud_name'),
        id: 'bk_networkarea_id',
        children: getUniqueChildrenFrom('bk_networkarea_id', networkAreaListMap.value),
        multiple: true,
      },
      {
        name: t('platform.nodeMan.bk_cloud_unit'),
        id: 'bk_networkunit_id',
        children: getUniqueChildrenFrom('bk_networkunit_id', networkUnitListMap.value),
        multiple: true,
      },
      {
        name: t('installProxy.proxyVersion'),
        id: 'node_version',
        children: getUniqueChildrenFrom('node_version'),
        multiple: true,
      },
      {
        name: t('topoManager.workAreaDetail.table.proxyStatus'),
        id: 'node_status',
        children: getUniqueChildrenFrom('node_status', statusMap.value),
        multiple: true,
      },
      {
        id: 'dept_name',
        name: t('platform.nodeMan.dept_name'),
        children: getUniqueChildrenFrom('dept_name'),
        multiple: true,
      },
    ];
    emit('updateSearchSelectData', searchSelectData);
  };
};
watch(route, async () => {
  if (route.query.os_type) {
    // 1. 拷贝当前已有数据，避免直接修改 props
    const nextSearchValue = [...props.searchSelectValue];

    // 2. 构造从路由获取的新标签
    const routeTags = [
      {
        id: 'os_type',
        name: t('topoManager.installProxy.form.os'),
        values: [{ id: route.query.os_type, name: route.query.os_type }],
      },
      {
        id: 'cpu_arch',
        name: t('agentStrategy.table.arch'),
        values: [{ id: route.query.cpu_arch, name: route.query.cpu_arch }],
      },
      {
        id: 'node_version',
        name: t('installProxy.proxyVersion'),
        values: [{ id: route.query.node_version, name: route.query.node_version }],
      },
    ];

    // 3. 过滤掉重复的标签（防止重复 push）
    routeTags.forEach((tag) => {
      const isExist = nextSearchValue.some(item => item.id === tag.id);
      if (!isExist) {
        nextSearchValue.push(tag);
      }
    });

    // 4. 通知父组件更新 searchKey
    emit('update:searchSelectValue', nextSearchValue);
  }
}, { immediate: true, deep: true });
const debounceGetProxyList = debounce(() => {
  getProxyList();
}, 300);
watch(
  () => mainStore.selectedBusinessId,
  async () => {
    getHostDistinct();
  },
  { immediate: true, deep: true },
);
watch(
  [
    () => mainStore.selectedBusinessId,
    () => searchSelectValue.value,
  ],
  async () => {
    await debounceGetProxyList();
  },
  { immediate: true, deep: true },
);
watch(
  () => selection.value,
  () => {
    emit('selectChange', selection.value);
  },
  { deep: true },
);
watch(
  () => excludedIds.value,
  () => {
    emit('excludedIdsChange', excludedIds.value);
  },
  { deep: true },
);
watch(
  () => isCrossPageSelection.value,
  () => {
    emit('updateCrossPage', isCrossPageSelection.value);
  },
  { deep: true },
);

// Expose methods for parent component
defineExpose({
  handleUpdate,
});
</script>
<style lang="postcss" scoped>
/* 下拉项禁用态：DropdownItem 无 disabled 属性，需手动置灰并拦截点击（与 agent 列表批量操作项一致） */
.operate-item-disabled {
  color: #c4c6cc !important;
  cursor: not-allowed !important;
  pointer-events: auto !important;

  &:hover {
    color: #c4c6cc !important;
    background-color: transparent !important;
  }
}
.status-icon::before {
  content: "";
  display: inline-block;
  margin-right: 8px;
  width: 14px;
  height: 14px;
  border: 3px solid #f0f1f5;
  border-radius: 6.5px;
  background: #b2b5bd;
  flex-shrink: 0;
  vertical-align: middle;
}
.nc-running {
  &::before {
    background: #3fc06d;
    border-color: #e5f6ea;
  }
}
.nc-terminated {
  &::before {
    border-color: #ffe6e6;
    background: #ea3636;
  }
}
.nc-damaged {
  &::before {
    border-color: #ffe6e6;
    background: #ea3636;
  }
}
.nc-unknown {
  &::before {
    border-color: #f0f1f5;
    background: #b2b5bd;
  }
}
/* 无权限按钮：模拟 disabled 视觉效果但保持鼠标事件可响应 */
.auth-lock-wrapper {
  cursor: pointer;

  .auth-disabled-text-btn {
    color: #c4c6cc !important;
    cursor: pointer !important;
    pointer-events: auto !important;

    &:hover {
      color: #c4c6cc !important;
      background: transparent !important;
    }
  }
}
</style>
