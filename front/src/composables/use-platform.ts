
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import { getPlatformConfig, setDocumentTitle, setShortcutIcon } from '@blueking/platform-config';

import { siteAssetURL } from '@/common/site';
import { usePlatformConfigStore } from '@/stores/platform-config';
export default function usePlatform() {
  const platformConfig = usePlatformConfigStore();
  const { t, locale } = useI18n();
  const platformI18n = computed(() => {
    const english = locale.value === 'en-US';
    return {
      name: english ? platformConfig.nameEn : platformConfig.name,
      brandName: english ? platformConfig.brandNameEn : platformConfig.brandName,
      productName: (english ? platformConfig.productNameEn : platformConfig.productName) || t('platform.title'),
      footerInfoHTML: english ? platformConfig.footerInfoHTMLEn : platformConfig.footerInfoHTML,
    };
  });

  async function getPlatformInfo() {
    // 根据环境设置版本信息
    const getVersionByEnv = () => {
      const env = import.meta.env.BK_NODE_ENV;
      if (env === 'production') {
        return window.PROJECT_CONFIG.APP_VERSION;
      }
      return '';
    };

    const defaults = {
      name: '节点管理',
      nameEn: 'Nodemgr',
      appLogo: siteAssetURL('/nodeman.png'),
      brandName: '蓝鲸智云',
      brandNameEn: 'Tencent BlueKing',
      productName: '蓝鲸节点管理',
      productNameEn: 'BK Nodemgr',
      favicon: siteAssetURL('/favicon.png'),
      helperLink: 'wxwork://message?uin=8444252571319680',
      helperText: t('platform.onCall'),
      footerInfoHTML: '',
      version: getVersionByEnv(),
      i18n: {
        footerInfoHTML: '',
      },
    };
    // In vite dev mode index.html is not rendered by the backend, the value stays as the raw
    // Go template placeholder; fall back to the build-time env in that case.
    const rawSharedResBaseJsUrl = window.PROJECT_CONFIG.BK_SHARED_RES_BASE_JS_URL.includes('BK_SHARED_RES_BASE_JS_URL')
      ? import.meta.env.BK_SHARED_RES_BASE_JS_URL
      : window.PROJECT_CONFIG.BK_SHARED_RES_BASE_JS_URL;
    // 为空或已含 base.js 时原样返回；否则拼接默认路径 /bk_nodemgr/base.js
    const sharedResBaseJsUrl = !rawSharedResBaseJsUrl || rawSharedResBaseJsUrl.includes('base.js')
      ? rawSharedResBaseJsUrl
      : `${rawSharedResBaseJsUrl}/bk_nodemgr/base.js`;
    let data: Record<string, any> = {};
    if (sharedResBaseJsUrl) {
      data = await getPlatformConfig(sharedResBaseJsUrl, defaults);
    } else {
      data = await getPlatformConfig(defaults);
    }
    Object.keys(platformConfig.$state).forEach((key) => {
      platformConfig.$patch({
        [key]: data[key],
      });
    });
    return data;
  };
  return {
    platformConfig,
    platformI18n,
    getPlatformInfo,
    setDocumentTitle,
    setShortcutIcon,
  };
}
