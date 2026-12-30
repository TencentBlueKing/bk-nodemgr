import { getSiteURL, resolveApiURL } from '@/common/site';
import type { UserModule } from '@/types';

export const install: UserModule = async ({ app }) => {
  if (window.PROJECT_CONFIG?.ENABLE_RUM !== 'true') return;

  try {
    const [{ BkRumWeb }, { vueRouterSource }] = await Promise.all([
      import('@blueking/rum-web'),
      import('@blueking/rum-web/vue-router'),
    ]);
    const apiRoot = new URL(resolveApiURL('/api/v3'), window.location.href);
    new BkRumWeb({
      application: {
        name: window.PROJECT_CONFIG.RUM_APP_NAME,
        environment: window.PROJECT_CONFIG.RUM_ENVIRONMENT,
        version: window.PROJECT_CONFIG.APP_VERSION || undefined,
      },
      // The SDK appends /v1/rum to the same-origin Application proxy path.
      transport: { endpoint: `${getSiteURL()}rum` },
      tracking: {
        view: { source: vueRouterSource(app.config.globalProperties.$router) },
        request: {
          allowedTracingUrls: apiRoot.origin === window.location.origin ? [apiRoot.href] : [],
        },
        blankScreen: { rootSelector: '#app' },
      },
    });
  } catch (error) {
    // eslint-disable-next-line no-console
    console.warn('Failed to initialize BlueKing RUM', error);
  }
};
