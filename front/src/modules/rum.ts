import { BkRumWeb } from '@blueking/rum-web';

import type { UserModule } from '@/types';

// BlueKing RUM (real user monitoring) bootstrap.
// The SDK is initialized exactly once on the browser side; the app name, collector endpoint
// and report token are read from the build-time environment (never hard-coded).
export const install: UserModule = () => {
  const appName = import.meta.env.BK_RUM_APP_NAME?.trim() || '';
  const endpoint = import.meta.env.BK_RUM_ENDPOINT?.trim() || '';

  // Skip initialization without a configured app name or collector endpoint to avoid silent misreporting.
  if (!appName || !endpoint) return;

  // In local dev, report through the Vite dev proxy (same-origin) to avoid Collector CORS;
  // production builds report directly to the absolute endpoint.
  const resolvedEndpoint = import.meta.env.DEV ? '/bk-rum' : endpoint;

  new BkRumWeb({
    application: {
      name: appName,
      environment: import.meta.env.BK_NODE_ENV,
      version: window.PROJECT_CONFIG?.APP_VERSION || undefined,
    },
    transport: {
      endpoint: resolvedEndpoint,
      token: import.meta.env.BK_RUM_TOKEN?.trim() || undefined,
    },
    tracking: {
      blankScreen: { rootSelector: '#app' },
    },
  });
};
