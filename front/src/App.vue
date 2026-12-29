<template>
  <div v-if="i18nReady" :class="['w-full', 'h-full', 'flex', 'flex-col', { 'notice-show': noticeShow }]">
    <notice v-if="enableNotice" :api-url="apiUrl" @show-alert-change="showAlertChange" />
    <Navigation
      class="flex-1"
      navigation-type="top-bottom"
      default-open
      :hover-width="220"
      :need-menu="!!subMenuData?.length"
    >
      <template #side-header>
        <img
          :src="platformConfig.appLogo"
          class="w-[28px] h-[28px] mr-[12px]"
          @click="handleGotoHome"
        />
        <span
          class="text-[16px] text-[#FAFBFD] cursor-pointer"
          @click="handleGotoHome"
        >{{ appName }}</span
        >
      </template>
      <template #header>
        <FlexRow class="w-full text-[#96A2B9] text-[14px]">
          <template #left>
            <span class="flex items-center text-[14px]">
              <RouterLink
                v-for="item in navData"
                :key="item.routeName"
                :to="{ name: item.routeName, params: item.params }"
                :class="[
                  'px-[16px] text-[#96A2B9]',
                  { 'text-[#fff]': item.routeName === currentMainMenu },
                ]"
              >
                {{ $t(item.title) }}
              </RouterLink>
            </span>
          </template>
          <template #right>
            <div class="flex items-center gap-[8px]">
              <!-- 语言切换 -->
              <Dropdown
                class="mr-[8px]"
                ref="langRef"
                theme="light"
                :popover-options="{
                  clickContentAutoHide: true,
                }">
                <span class="header-icon text-[18px]">
                  <i :class="curLang.icon"></i>
                </span>
                <template #content>
                  <Dropdown.DropdownMenu>
                    <Dropdown.DropdownItem
                      v-for="(item, index) in langs"
                      :key="index"
                      ext-cls="dropdown-item"
                      @click="handleChangeLang(item)"
                    >
                      <i :class="['text-[18px] mr-[3px]', item.icon]"></i>
                      {{item.name}}
                    </Dropdown.DropdownItem>
                  </Dropdown.DropdownMenu>
                </template>
              </Dropdown>
              <!-- 帮助文档 -->
              <Dropdown
                class="mr-[8px]"
                theme="light"
                :popover-options="{
                  clickContentAutoHide: true,
                }">
                <span id="siteHelp" class="header-icon !text-[18px]">
                  <i class="nodeman-icon nc-help-document-fill"></i>
                </span>
                <template #content>
                  <Dropdown.DropdownMenu>
                    <Dropdown.DropdownItem
                      v-for="(item, index) in helpList"
                      :key="index"
                      ext-cls="dropdown-item"
                      @click="handleGotoLink(item)"
                    >
                      {{item.name}}
                    </Dropdown.DropdownItem>
                  </Dropdown.DropdownMenu>
                </template>
              </Dropdown>
              <!-- 用户设置 -->
              <!-- <bk-popover
                theme="light"
                :arrow="false"
                placement="bottom-start"
                trigger="click"
              >
                <div class="flex items-center gap-[5px] cursor-pointer">
                  <span>{{ userStore.user?.username }}</span>
                  <angle-up-fill />
                </div>
                <template #content>
                  <ul>
                    <li class="dropdown-item cursor-pointer" @click="logout">{{ t('platform.logout') }}</li>
                  </ul>
                </template>
              </bk-popover> -->
              <BkLoginUserinfo :userinfo="userinfo" :class="{ 'notice-show-userinfo': noticeShow }">
                <template #default>
                  <div class="flex items-center gap-[5px] cursor-pointer">
                    <UserNameDisplay :name="bkUserName" />
                  </div>
                </template>
                <template #action>
                  <ActionItem v-if="BK_USER_SAAS_HOST" @click="handleClick('personalCenter')">
                    <template #icon>
                      <i class="nodeman-icon nc-authority"></i>
                    </template>
                    <span class="text-[12px]">{{ t('platform.personalCenter') }}</span>
                  </ActionItem>
                  <ActionItem v-if="BK_IAM_SAAS_HOST" @click="handleClick('permissionCenter')">
                    <template #icon>
                      <i class="nodeman-icon nc-user"></i>
                    </template>
                    <span class="text-[12px]">{{ t('platform.permissionCenter') }}</span>
                  </ActionItem>
                  <ActionItem
                    theme="danger"
                    @click="logout"
                  >
                    <template #icon>
                      <i class="nodeman-icon nc-export"></i>
                    </template>
                    <span class="text-[12px]">{{ t('platform.logout') }}</span>
                  </ActionItem>
                </template>
              </BkLoginUserinfo>
            </div>
          </template>
        </FlexRow>
      </template>
      <template #menu>
        <BizSelector ref="bizSelectorRef" :expanded="true" />
        <Menu :active-key="String(currentActive)">
          <Menu.Group
            v-for="item in subMenuData"
            :key="item.title"
            :name="$t(item.title)"
          >
            <Menu.Item
              v-for="subItem in item.children"
              :key="subItem.routeName"
              :need-icon="true"
              @click="handleChangeSubMenu(subItem)"
            >
              <template #icon>
                <i
                  v-if="subItem.icon"
                  :class="[
                    subItem.icon,
                    currentActive === subItem.routeName
                      ? 'text-[#3A84FF]'
                      : 'text-[#979BA5]',
                  ]"
                />
              </template>
              {{ $t(subItem.title) }}
            </Menu.Item>
          </Menu.Group>
        </Menu>
      </template>
      <RouterView />
    </Navigation>
    <log-version v-model:is-show="showLog"></log-version>
    <PermissionDialog />
  </div>
</template>

<script setup lang="ts">
import { Dropdown, Menu, Navigation, rootProviderKey, useGlobalConfig } from 'bkui-vue';
import { en, zhCn } from 'bkui-vue/lib/locale';
import { debounce } from 'lodash';
import { computed, onBeforeMount, onMounted, provide, reactive, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import { setDocumentTitle, setShortcutIcon  } from '@blueking/platform-config';
import { useHead } from '@vueuse/head';

import { TopoService } from '@/api/modules/topo';
import { logout } from '@/common/auth';
import { resolveApiURL, siteAssetURL } from '@/common/site';
import { userStorage } from '@/common/storage';
import { parseCookies } from '@/common/util';
import BizSelector from '@/components/biz-selector.vue';
import Notice from '@/components/notice.vue';
import LogVersion from '@/components/log-version.vue';
import PermissionDialog from '@/components/permission-dialog.vue';
import type { NavItem } from '@/composables/use-menu';
import useMenu from '@/composables/use-menu';
import usePlatform from '@/composables/use-platform';
import { getModuleAuthorizedItems, getPageAuthorizedItems, matchPageAuth, PAGE_AUTH_CONFIG, shouldDeferBizAuthCheck } from '@/constants/auth';
import BkUserDisplayName from '@blueking/bk-user-display-name';
import BkLoginUserinfo, { ActionItem } from '@blueking/login-userinfo';
import('@blueking/login-userinfo/vue3/vue3.css');

import UserNameDisplay from '@/components/user-name-display.vue';

/** 包管理子路由名 → 包类型 id 映射（用于 authorized/verify 传入正确的资源实例 ID） */
const ROUTE_TO_PKG_TYPE_ID: Record<string, string> = {
  agentPackageMng: 'agent',
  proxyPackageMng: 'proxy',
  certPackageMng: 'cert',
  bintoolPackageMng: 'bintool',
  plugin_bintoolPackageMng: 'plugin_bintool',
  pluginPackageMng: 'plugin',
};

/** 根据当前路由名获取包类型 id（仅包管理页面有效） */
function getPkgTypeIdFromRoute(): string | undefined {
  const name = typeof route.name === 'string' ? route.name : undefined;
  return name ? ROUTE_TO_PKG_TYPE_ID[name] : undefined;
}
import { i18nReady } from '@/modules/i18n';
import { useAuthStore } from '@/stores/auth';
import { useMainStore } from '@/stores/main';
import { useNodeManageStore } from '@/stores/node-manage';
import { usePermissionStore } from '@/stores/permission';
import useUserStore from '@/stores/user';

const { t, locale } = useI18n();
provide(rootProviderKey, reactive({
  ...useGlobalConfig().value,
  locale: computed(() => (locale.value === 'en-US' ? en : zhCn)),
}));

const mainStore = useMainStore();
const authStore = useAuthStore();
const nodeManageStore = useNodeManageStore();
const permissionStore = usePermissionStore();
// 路由信息
const route = useRoute();
const router = useRouter();

// 用户store
const userStore = useUserStore();

// 同步初始化 BkUserDisplayName（必须在任何 <bk-user-display-name> 渲染之前调用）
if (window.PROJECT_CONFIG.BK_USER_WEB_URL && window.PROJECT_CONFIG.BK_TENANT) {
  BkUserDisplayName.configure({
    tenantId: window.PROJECT_CONFIG.BK_TENANT,
    // 后端 URL 带尾缀 /，去掉尾部 / 避免拼接路径时出现 //
    apiBaseUrl: window.PROJECT_CONFIG.BK_USER_WEB_URL.replace(/\/$/, ''),
    cacheDuration: 1000 * 60 * 5,
    emptyText: window.PROJECT_CONFIG.LOGIN_NAME || '--',
  });
}

// 导航配置
const { navData, subMenuData } = useMenu();

// 蓝鲸平台相关配置hook
const { platformConfig, platformI18n, getPlatformInfo } = usePlatform();
const appName = computed(() => platformI18n.value.productName);
const currentMainMenu = computed(() => (route.meta.mainMenu || (route.query.mainMenu as string)));

// 跳转首页
function handleGotoHome() {
  router.push({
    name: 'nodeManager',
  });
}

const ensureCurrentRoutePermission = async () => {
  if (route.name === '403' || route.name === '404') return;

  // 包管理：路由级不做 verify/403 跳转，由 pkg/index.vue 渲染 NoPermission 占位页
  if (route.meta?.mainMenu === 'pkgManager') return;

  // 拓扑管理-操作记录：由 record.vue 渲染 NoPermission 占位页，不触发 verify
  if (route.name === 'record' && route.meta?.mainMenu === 'topoManager') return;

  const matched = matchPageAuth(route, PAGE_AUTH_CONFIG);
  if (!matched) return;
  const isRuleManagerRoute = route.path.includes('rule-manager');
  const isNodeManagerRoute = route.path.includes('node-manager');

  // 读取当前选中的业务 ID（默认选值逻辑由 biz-selector 组件负责）
  let selectedBizIds = null;
  if (isRuleManagerRoute) {
    selectedBizIds = mainStore.strategyBizId ? [mainStore.strategyBizId] : null;
  } else if (isNodeManagerRoute) {
    selectedBizIds = mainStore.selectedBusinessId.length > 0 ? [...mainStore.selectedBusinessId] : null;
  }
  let currentBizId = selectedBizIds ? selectedBizIds[0] : null;

  const bizScope = selectedBizIds && selectedBizIds.length > 0
    ? selectedBizIds.map(id => String(id))
    : currentBizId ? [String(currentBizId)] : undefined;
  if (shouldDeferBizAuthCheck(matched, mainStore.isBusinessReady, currentBizId ?? undefined)) {
    authStore.refreshPermissions();
    return;
  }

  // 按 resourceType 从路由提取 verify 所需的资源 ID（biz 资源由 bizScope 承载，此处不用）
  const resourceId: string | number | undefined = (() => {
    if (matched.resourceType === 'package_type' || matched.resourceType === 'package') {
      return getPkgTypeIdFromRoute();
    }
    if (matched.resourceType === 'networkarea') {
      // networkareaDetail 路由：networkarea-detail/:workarea/:workUnit?
      return route.params?.workarea ? Number(route.params.workarea) : undefined;
    }
    return undefined;
  })();

  if (
    authStore.needRefresh
    || authStore.isDifferentBiz(bizScope)
    || !authStore.hasPermissionCache(matched.id, bizScope, resourceId)
    || authStore.isPermissionCacheExpired(matched.id, bizScope, resourceId)
  ) {
    const verified = await authStore.batchVerify([matched], bizScope, resourceId);
    if (!verified) return;
  }

  if (!authStore.hasPermission(matched.id, bizScope, resourceId)) {
    authStore.setDeniedActionIds([matched.id]);
    // 与路由守卫保持一致：无权限时先弹出当前 action 相关的权限申请弹窗，再跳 403
    let detail = authStore.permissionDetail;
    // 明细缺失（残留的是其它 action 如单元查看的 verify 结果）时重新 verify 拉取当前 action 明细，
    // 否则 403 页只能显示裸 action id，且「去申请」会弹出无关权限的申请弹窗
    if (!detail?.actions?.some(action => action.id === matched.action)) {
      await authStore.batchVerify([matched], bizScope, resourceId);
      detail = authStore.permissionDetail;
    }
    if (detail?.actions?.some(action => action.id === matched.action)) {
      permissionStore.showDialog({
        ...detail,
        actions: detail.actions.filter(action => action.id === matched.action),
      });
    }
    router.replace({ name: '403' });
  }
};

// 切换通知
const apiUrl = resolveApiURL('/api/v3/notice/announcements/current');
const enableNotice = window.PROJECT_CONFIG?.ENABLE_NOTICE === 'true';
const noticeShow = computed(() => mainStore.noticeShow);
function showAlertChange(isShow: boolean) {
  mainStore.updateNoticeShow(isShow);
};

// 切换子菜单
function handleChangeSubMenu(item: Omit<NavItem, 'group'>) {
  router.push({
    name: item.routeName,
    params: item.params,
  });
}

// 业务选择器
const bizSelectorRef = ref<InstanceType<typeof BizSelector>>();
// opsSetting 是 agent/proxy 共用的带外管理页，菜单高亮需跟随进入来源（store 中记录的 nodeType），
// 避免从 proxy 状态页进入时左侧菜单跳到「Agent管理」
const currentActive = computed(() => {
  if (route.name === 'opsSetting') {
    return nodeManageStore.opsFieldsParams.nodeType === 'proxy' ? 'proxy' : 'agent';
  }
  return route.meta.parentName || route.name;
});
const loading = ref(false);
const getBusinessList = async () => {
  loading.value = true;
  const res = await TopoService.BusinessList({
    page: {
      limit: 0,
    },
  }, {
    irrevocable: true,
  });
  mainStore.updateBusinessList(res.items);
  loading.value = false;
};
const helpList = computed(() => [
  {
    id: 'DOC',
    name: t('platform.productDoc'),
    href: window.PROJECT_CONFIG.BK_DOCS_CENTER_URL,
  },
  {
    id: 'VERSION',
    name: t('platform.releaseNotes'),
  },
  {
    id: 'FAQ',
    name: t('platform.feedback'),
    href: 'https://bk.tencent.com/s-mart/community',
  },
  {
    id: 'FAQ',
    name: t('platform.openSource'),
    href: window.PROJECT_CONFIG.BKAPP_NAV_OPEN_SOURCE_URL,
  },
]);
/**
 * 系统外链
 */
const helpListRef = ref();
const showLog = ref(false);
function handleGotoLink(item) {
  switch (item.id) {
    case 'DOC':
    case 'FAQ':
      item.href && window.open(item.href);
      break;
    case 'VERSION':
      showLog.value = true;
      break;
  }
  helpListRef.value && helpListRef.value.instance.hide();
}
// 语言
const langs = ref([
  {
    icon: 'nodeman-icon nc-lang-zh-cn',
    name: '中文',
    id: 'zh-CN', // 前端语言标识
  },
  {
    icon: 'nodeman-icon nc-lang-en',
    name: 'English',
    id: 'en-US',
  },
]);
const curLang = computed(() => {
  // 与国际化模块读取同一个语言 cookie（切换语言后写入的值）
  let currentLang = parseCookies().blueking_language || 'zh-cn';

  if (['zh-CN', 'zh-cn', 'cn', 'zhCN', 'zhcn', 'None', 'none'].indexOf(currentLang) > -1) {
    currentLang = 'zh-CN';
  } else {
    currentLang = 'en-US';
  }
  mainStore.updateLanguage(currentLang);
  return langs.value.find(item => item.id === currentLang) || { id: 'zh-CN', icon: 'nodeman-icon nc-lang-zh-cn' };
});
// 切换语言
async function handleChangeLang(item) {
  if (item.id !== curLang.value) {
    const {
      BK_DOMAIN: domain = '',
      BK_TENANT: tenant_id = '',
      BK_USER_WEB_URL: apiBaseUrl = '',
    } = window.PROJECT_CONFIG;

    // 参数消毒：只允许字母数字和下划线
    const safeLanguage = item.id === 'zh-CN' ? 'zh-cn' : 'en';
    if (!safeLanguage) {
      console.error('Invalid language parameter after sanitization');
      return;
    }

    // 同步语言偏好到后端（best-effort：apiBaseUrl 未渲染/接口失败不影响本地切换）
    try {
      if (apiBaseUrl && typeof apiBaseUrl === 'string' && /^https?:\/\//i.test(apiBaseUrl)) {
        const baseUrl = apiBaseUrl.endsWith('/') ? apiBaseUrl.slice(0, -1) : apiBaseUrl;
        const url = `${baseUrl}/api/v3/open-web/tenant/current-user/language/`;

        const response = await fetch(url, {
          method: 'PUT',
          headers: {
            'X-Bk-Tenant-Id': tenant_id,
            'Content-type': 'application/json',
          },
          body: JSON.stringify({
            language: safeLanguage,
          }),
          credentials: 'include',
        });

        if (!response.ok) {
          throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }
      }
    } catch (err) {
      console.error('Sync language to backend failed:', err);
    }

    // 设置合理的cookie过期时间（1小时）
    const today = new Date();
    today.setTime(today.getTime() + 1000 * 60 * 60);

    // 安全设置cookie，对值进行编码
    const encodedLang = encodeURIComponent(safeLanguage);
    // 写入的 cookie 与国际化读取使用同一个 blueking_language，刷新后以切换后的语言生效
    const domainStr = domain ? `;domain=${domain}` : '';
    document.cookie = `blueking_language=${encodedLang};path=/;expires=${today.toUTCString()}${domainStr}`;

    // 更新HTML lang属性
    document.querySelector('html')?.setAttribute('lang', safeLanguage === 'zh-cn' ? 'zh-CN' : 'en-US');

    // 刷新页面使语言生效
    window.location.reload();
  }
}
// 个人中心
const BK_USER_SAAS_HOST = computed(() => window.PROJECT_CONFIG?.BK_USER_SAAS_HOST);
const BK_IAM_SAAS_HOST = computed(() => window.PROJECT_CONFIG?.BK_IAM_SAAS_HOST);
const bkUserName = computed(() => window.PROJECT_CONFIG.BK_USERNAME);
const userinfo = ref({
  name: window.PROJECT_CONFIG.BK_USERNAME,
  email: window.PROJECT_CONFIG.USER_EMAIL,
  organization: window.PROJECT_CONFIG.BK_TENANT,
  timezone: window.PROJECT_CONFIG.USER_TIMEZONE,
});
const handleClick = (id: string) => {
  if (id === 'personalCenter') {
    const url = window.PROJECT_CONFIG?.BK_USER_SAAS_HOST;
    if (url) window.open(url);
  } else if (id === 'permissionCenter') {
    const url = window.PROJECT_CONFIG?.BK_IAM_SAAS_HOST;
    if (url) window.open(url);
  }
};
// 设置title
watch(appName, () => {
  // https://github.com/vueuse/head
  useHead({
    title: appName.value,
    meta: [
      {
        name: 'description',
        content: '',
      },
    ],
    link: [
      {
        rel: 'icon',
        type: 'image/svg+xml',
        href: () => siteAssetURL('/favicon.png'),
      },
    ],
  });
});
watch(
  // 监听完整业务选择（而非仅首个业务）：多选新增/移除业务时若首个业务不变，
  // 只监听 selectedBusinessId[0] 会漏掉权限复检（如从业务3多选一个无权限业务不弹权限弹窗）
  [() => mainStore.isBusinessReady, () => mainStore.selectedBusinessId.join(','), () => mainStore.strategyBizId, () => route.fullPath],
  () => {
    void ensureCurrentRoutePermission();
  },
  { immediate: true },
);
onBeforeMount(async () => {
  void authStore.fetchAuthorized(getModuleAuthorizedItems('platformManager'), 'platformManager');
  userStore.getUser();
  // 获取平台配置信息
  await getPlatformInfo();
  // 设置文档标题
  setDocumentTitle(platformI18n.value);
  // 设置favicon
  setShortcutIcon(platformConfig.favicon);

  await getBusinessList();
  // 首次进入：加载当前菜单页所需的 authorized items（view + operate 合并，均在页面级配置）
  // 注：若 route.name 未就绪则不兜底加载，等 watch(route.name)/watch(route.meta.mainMenu) 触发时再加载
  const currentName = typeof route.name === 'string' ? route.name : '';
  if (currentName) {
    const pageItems = getPageAuthorizedItems(currentName);
    if (pageItems.length) {
      await authStore.fetchAuthorized(pageItems, `page:${currentName}`);
    }
  }
  // 初始化业务选择器（恢复收藏、多选业务、排序、策略默认业务）
  bizSelectorRef.value?.init();
  mainStore.setBusinessReady();
});
onMounted(async () => {
  mainStore.updateWindowInnerHeight(window.innerHeight);
  window.addEventListener(
    'resize',
    debounce(() => {
      mainStore.updateWindowInnerHeight(window.innerHeight);
    }, 300),
  );
  // 初始化收藏管控区域（仅首次使用时设置默认值，避免刷新后覆盖用户的收藏）
  if (!userStorage.getItem('collect_workarea')) {
    userStorage.setItem('collect_workarea', JSON.stringify([0]));
  }
});

// 路由切换时增量加载目标模块的 authorized items
// 注：403/404 路由 meta.mainMenu 为空，此处兼容读取 query.mainMenu 兜底触发
//     （跳转到 403 时 router.ts 会带 query.mainMenu 指明原模块，刷新后仍能正确加载原模块的 authorized）
watch(
  () => {
    if (route.meta?.mainMenu) return String(route.meta.mainMenu);
    if (route.name === '403' || route.name === '404') {
      const fallback = route.query?.mainMenu;
      if (typeof fallback === 'string' && fallback) return fallback;
    }
    return '';
  },
  async (moduleName) => {
    if (!moduleName) return;
    // biz 类模块首次切入时同时加载 bizSelector（biz_access 全局共享）
    // topoManager 的管控区域详情（安装 Proxy 归属业务等）同样依赖 biz_access 判断业务可选状态
    if (['nodeManager', 'ruleManager', 'topoManager'].includes(moduleName)) {
      const bizItems = getModuleAuthorizedItems('bizSelector');
      if (bizItems.length) {
        await authStore.fetchAuthorized(bizItems, 'bizSelector');
      }
    }
    // 加载当前菜单页所需的 authorized items（view + operate 合并，均在页面级配置）
    // 403/404 页面无对应菜单页 items，跳过
    if (route.name === '403' || route.name === '404') return;
    const currentName = typeof route.name === 'string' ? route.name : '';
    if (currentName) {
      const pageItems = getPageAuthorizedItems(currentName);
      if (pageItems.length) {
        await authStore.fetchAuthorized(pageItems, `page:${currentName}`);
      }
    }
  },
  { immediate: true },
);

// 菜单页切换时按需加载该页所需的非 view 类 action
// 注：只处理「同模块内换页」场景（mainMenu 未变，route.name 变了）；
//    切模块/首次进入统一由 watch(meta.mainMenu) 串行处理，避免两个 watch 并发打乱「view → operate」顺序
watch(
  () => route.name,
  async (newName, oldName) => {
    if (!newName || typeof newName !== 'string') return;
    // oldName 为 undefined 说明是初次进入（首屏），由 watch(meta.mainMenu) 负责，不在这里重复加载
    if (!oldName) return;
    const pageItems = getPageAuthorizedItems(newName);
    if (!pageItems.length) return;
    // 以 `page:<routeName>` 作为 key，避免与模块级 items 重复触发
    await authStore.fetchAuthorized(pageItems, `page:${newName}`);
  },
);
</script>
<style lang="postcss" scoped>
.dropdown-item {
  &:hover {
    background-color: #eaf3ff;
    color: #3a84ff;
  }
}
:deep(.bk-login-userinfo) {
  cursor: pointer;
  font-size: 14px;
  &:hover {
    color: #d3d9e4;
  }
  &.is-active {
    color: #d3d9e4;
  }
  .bk-login-userinfo-panel {
    right: 10px;
    top: 60px;
    z-index: 9999;
    position: fixed !important;
  }
}
/* 公告条(40px)出现时，面板随导航整体下移 */
:deep(.bk-login-userinfo.notice-show-userinfo) .bk-login-userinfo-panel {
  top: 100px !important;
}
</style>
<style lang="postcss">
body {
  overflow-y: auto;
}
.bk-navigation .navigation-container {
  max-width: none !important;
}
/* 左上角 logo 区域宽度需与左侧导航栏展开宽度（:hover-width="220"）保持一致，
   库默认 flex: 0 0 260px 与导航栏宽度脱节 */
.bk-navigation-title {
  flex: 0 0 220px !important;
}

.filterTable {
  min-height: 300px;
  .vxe-table--empty-content {
    height: 200px;
    line-height: 200px;
  }
}
.bk-vxe-table .vxe-table--filter-body {
  min-height: 80px;
}
/* 表格列筛选面板搜索框（由 scripts/patch-bk-table.cjs 注入） */
.vxe-table--filter-wrapper .vxe-table--filter-header > li.vxe-table--filter-search {
  max-width: none;
  padding: 8px 8px 4px;
  cursor: default;
  .vxe-table--filter-search-input {
    width: 100%;
    height: 28px;
    padding: 0 8px;
    font-size: 12px;
    color: #313238;
    border: 1px solid #c4c6cc;
    border-radius: 2px;
    outline: none;
    box-sizing: border-box;
    &:focus {
      border-color: #3a84ff;
    }
  }
}

/* ====== 表格设置弹窗 - 旧版蓝鲸样式覆盖 ====== */
.tippy-box[data-theme~='bk-vxe-table-setting-column-theme'] {
  min-width: 390px !important;
  max-width: 390px !important;
  .tippy-content {
    padding: 0 !important;
  }
  /* 设置菜单容器 - 添加标题 */
  .bk-vxe-table-setting-menu {
    padding-bottom: 8px;
    &::before {
      content: '表格设置';
      display: block;
      font-size: 18px;
      font-weight: 700;
      color: #313238;
      line-height: 24px;
      padding: 25px 24px 0;
    }
  }
  /* 隐藏 Tab 栏 */
  .action-tab-wrapper {
    display: none !important;
  }
  /* 字段列表区 - 双列 flex 布局 */
  .field-list-wrapper {
    max-height: 400px !important;
    padding: 0 24px !important;
    margin: 16px 0 0 !important;
    position: relative;
    /* "字段显示设置"小标题 */
    &::before {
      content: '字段显示设置';
      display: block;
      font-size: 14px;
      font-weight: normal;
      color: #63656e;
      margin-bottom: 8px;
      line-height: 20px;
      width: 100%;
    }
    /* 全选 checkbox - 移到右上角（与小标题同行） */
    > span:first-child {
      position: absolute;
      top: 0;
      right: 24px;
      font-size: 14px;
    }
    /* checkbox group 双列 flex-wrap 布局，固定宽度 390px */
    .bk-checkbox-group {
      display: flex !important;
      flex-wrap: wrap;
      width: 100%;
    }
    .field-list-item {
      height: 36px;
      box-sizing: border-box;
      &:nth-child(odd) {
        width: 55%;
      }
      &:nth-child(even) {
        width: 45%;
      }
    }
  }
}
.bk-loading-mask, .bk-loading-indicator {
  z-index: 10 !important;
}
::-webkit-scrollbar {
  width: 14px;
  height: 14px;
}
::-webkit-scrollbar-thumb {
  border-radius: 7px;
  border: 3px solid transparent;
  -webkit-box-shadow: inset 0 0 8px 8px #c4c6cc;
  box-shadow: inset 0 0 8px 8px #c4c6cc;
}
.notice-show {
  .bk-navigation {
    height: calc(100vh - 40px);
  }
}
/* use-auth-lock hook 创建的跟随鼠标锁图标 */
.auth-lock-cursor {
  position: fixed;
  z-index: 999999;
  pointer-events: none;
}
/* 无权限元素置灰文字 */
.unauthorized-text {
  color: #c4c6cc !important;
}
/* 无权限下拉项：置灰但可 hover 带锁 */
.auth-lock-dropdown-item {
  color: #c4c6cc !important;
  cursor: pointer !important;
  pointer-events: auto !important;

  &:hover {
    color: #c4c6cc !important;
    background-color: #f5f7fa !important;
  }
}
/* 管控单元下拉无权限选项：置灰但可 hover 带锁 */
.unauthorized-unit-row {
  color: #c4c6cc !important;
  cursor: pointer !important;
  pointer-events: auto !important;

  &:hover {
    color: #c4c6cc !important;
    background-color: #f5f7fa !important;
  }
}
</style>
<style lang="postcss">

/* 无权限按钮：模拟 disabled 视觉效果但保持鼠标事件可响应 */
.auth-lock-wrapper {
  cursor: pointer;

  .auth-disabled-btn {
    opacity: 0.5;
    cursor: pointer !important;
    pointer-events: auto !important;
  }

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
