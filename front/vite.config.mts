import path from 'node:path';
import Unocss from 'unocss/vite';
import Components from 'unplugin-vue-components/vite';
import { defineConfig, loadEnv } from 'vite';
import VueDevTools from 'vite-plugin-vue-devtools';
import Layouts from 'vite-plugin-vue-layouts';

import VueI18n from '@intlify/unplugin-vue-i18n/vite';
import Vue from '@vitejs/plugin-vue';
import VueJsx from '@vitejs/plugin-vue-jsx';

export default ({ mode }: { mode: string }) => {
  const env = loadEnv(mode, process.cwd(), ['BK_', 'ENABLE_RUM', 'RUM_APP_NAME', 'RUM_ENVIRONMENT']);
  const trimmedSite = (env.BK_SITE_URL || '').trim().replace(/^\/+|\/+$/g, '');
  const siteURL = trimmedSite ? `/${trimmedSite}/` : '/';
  const sitePrefix = trimmedSite ? `/${trimmedSite}` : '';
  const stripSitePrefix = sitePrefix
    ? (reqPath: string) => reqPath.slice(sitePrefix.length) || '/'
    : undefined;
  const staticURL = (env.BK_STATIC_URL || '').trim();

  return defineConfig({
    base: staticURL || './',
    experimental: staticURL
      ? undefined
      : {
          // Use runtime Go template prefix in index.html so bare subpath access (/nodemgr) never resolves ./assets/ to /assets/.
          renderBuiltUrl(filename, { hostType }) {
            if (hostType === 'html') {
              return `{{ .BK_SITE_URL }}${filename.replace(/^\/+/, '')}`;
            }
            return { relative: true };
          },
        },

    server: {
      host: env.BK_APP_HOST,
      port: Number(env.BK_APP_PORT),
      // https: {},
      open: true,
      proxy: {
        [`${sitePrefix}/wiki`]: {
          target: env.BK_API_BASE_URL,
          changeOrigin: true,
          secure: true,
          ...(stripSitePrefix ? { rewrite: stripSitePrefix } : {}),
        },
        [`${sitePrefix}/api`]: {
          target: env.BK_API_BASE_URL,
          changeOrigin: true,
          secure: true,
          toProxy: true,
          ...(stripSitePrefix ? { rewrite: stripSitePrefix } : {}),
          headers: {
            referer: env.BK_API_BASE_URL,
          },
        },
        [`${sitePrefix}/rum/`]: {
          target: env.BK_API_BASE_URL,
          changeOrigin: true,
          secure: true,
          ...(stripSitePrefix ? { rewrite: stripSitePrefix } : {}),
        },
      },
    },

    // Only expose the public build settings used by the browser, not all BK_ variables.
    envPrefix: ['BK_NODE_ENV', 'BK_API_PREFIX', 'BK_SHARED_RES_BASE_JS_URL'],

    // 路径别名
    resolve: {
      alias: [
        { find: /^@\//, replacement: `${path.resolve(__dirname, 'src')}/` },
        // bkui-vue 未声明 main/exports（仅老式 module 字段），vite/vitest 按严格条件
        // 解析根入口会失败，显式指向构建产物；子路径（如 lib/icon）不受影响
        { find: /^bkui-vue$/, replacement: path.resolve(__dirname, 'node_modules/bkui-vue/lib/index.js') },
      ],
    },

    plugins: [
      {
        name: 'fill-project-config-inputs',
        apply: 'serve',
        transformIndexHtml(html) {
          return html.replace(/\{\{\s*\.(\w+)\s*\}\}/g, (_match, key: string) => {
            if (key === 'BK_SITE_URL') return siteURL;
            return env[key] ?? '';
          });
        },
      },

      // https://github.com/vitejs/vite-plugin-vue/tree/main/packages/plugin-vue
      Vue({
        template: {
          compilerOptions: {
            // bk-user-display-name 是 Web Component（Custom Element），不作为 Vue 组件解析
            isCustomElement: tag => tag === 'bk-user-display-name',
          },
        },
      }),

      // https://github.com/vitejs/vite-plugin-vue/tree/main/packages/plugin-vue-jsx
      VueJsx(),

      // https://github.com/JohnCampionJr/vite-plugin-vue-layouts
      Layouts(),

      // https://github.com/antfu/unplugin-vue-components
      Components({
        // allow auto load markdown components under `./src/components/`
        extensions: ['vue', 'md'],
        // allow auto import and register components used in markdown
        include: [/\.vue$/, /\.vue\?vue/, /\.md$/],
        dts: 'src/components.d.ts',
      }),

      // https://github.com/antfu/unocss
      // see uno.config.ts for config
      Unocss(),

      // https://github.com/intlify/bundle-tools/tree/main/packages/unplugin-vue-i18n
      VueI18n({
        runtimeOnly: true,
        compositionOnly: true,
        fullInstall: true,
        include: [path.resolve(__dirname, 'locales/**')],
      }),

      // https://github.com/webfansplz/vite-plugin-vue-devtools
      VueDevTools(),
    ],

    // https://github.com/vitest-dev/vitest
    test: {
      include: ['test/**/*.test.ts'],
      environment: 'jsdom',
    },

    ssr: {
      // TODO: workaround until they support native ESM
      noExternal: ['workbox-window', /vue-i18n/],
    },
  });
};
