import { getSiteURL } from '@/common/site';
import type { UserModule } from '@/types';

export const install: UserModule = async () => {
  if (window.PROJECT_CONFIG?.ENABLE_RUM !== 'true') return;

  try {
    const { BkRumWeb } = await import('@blueking/rum-web');
    new BkRumWeb({
      application: {
        name: window.PROJECT_CONFIG.RUM_APP_NAME,
        environment: window.PROJECT_CONFIG.RUM_ENVIRONMENT,
        version: window.PROJECT_CONFIG.APP_VERSION || undefined,
      },
      // The SDK appends /v1/rum to the same-origin Application proxy path.
      transport: { endpoint: `${getSiteURL()}rum` },
      tracking: {
        blankScreen: { rootSelector: '#app' },
      },
    });
  } catch (error) {
    // eslint-disable-next-line no-console
    console.warn('Failed to initialize BlueKing RUM', error);
  }
};
