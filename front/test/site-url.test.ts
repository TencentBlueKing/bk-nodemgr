import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { getSiteURL, resolveApiURL, siteAssetURL } from '@/common/site';
import { contentURL, embeddedPath } from '@/pages/wiki/document';

function setSiteURL(value?: string) {
  window.PROJECT_CONFIG = {
    ...(window.PROJECT_CONFIG || {}),
    BK_SITE_URL: value as string,
    BK_REQUEST_ID_HEADER_KEY: 'X-Bkapi-Request-Id',
  };
}

describe('site URL normalization and API path resolution', () => {
  beforeEach(() => {
    setSiteURL('/');
    vi.stubEnv('BK_API_PREFIX', '');
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.restoreAllMocks();
  });

  it('normalizes root, subpath, missing slashes, empty, and unrendered templates', () => {
    setSiteURL('/');
    expect(getSiteURL()).toBe('/');
    setSiteURL('');
    expect(getSiteURL()).toBe('/');
    setSiteURL(undefined);
    expect(getSiteURL()).toBe('/');
    setSiteURL('{{ .BK_SITE_URL }}');
    expect(getSiteURL()).toBe('/');
    setSiteURL('/nodemgr');
    expect(getSiteURL()).toBe('/nodemgr/');
    setSiteURL('/nodemgr/');
    expect(getSiteURL()).toBe('/nodemgr/');
    setSiteURL('nodemgr');
    expect(getSiteURL()).toBe('/nodemgr/');
    setSiteURL(' /o/bk_nodemgr/ ');
    expect(getSiteURL()).toBe('/o/bk_nodemgr/');
  });

  it('resolves API paths under root, subpath, missing trailing slash, and /api/ subpath', () => {
    setSiteURL('/');
    expect(resolveApiURL('/api/v3/topo/business/list')).toBe('/api/v3/topo/business/list');
    expect(resolveApiURL('/api/v3/topo/business/list', '')).toBe('/api/v3/topo/business/list');

    setSiteURL('/nodemgr/');
    expect(resolveApiURL('/api/v3/topo/business/list')).toBe('/nodemgr/api/v3/topo/business/list');
    expect(resolveApiURL('api/v3/node/$id?foo=bar')).toBe('/nodemgr/api/v3/node/$id?foo=bar');

    setSiteURL('/nodemgr');
    expect(resolveApiURL('/api/v3/topo/business/list')).toBe('/nodemgr/api/v3/topo/business/list');

    // A site subpath that shares the '/api/' segment must still prepend the site prefix.
    setSiteURL('/api/');
    expect(resolveApiURL('/api/v3/topo/business/list')).toBe('/api/api/v3/topo/business/list');
  });

  it('respects BK_API_PREFIX by default, ignores undefined/null strings, and preserves absolute URLs', () => {
    setSiteURL('/nodemgr/');
    expect(resolveApiURL('/api/v3/ping', 'undefined')).toBe('/nodemgr/api/v3/ping');
    expect(resolveApiURL('/api/v3/ping', 'null')).toBe('/nodemgr/api/v3/ping');
    expect(resolveApiURL('/api/v3/ping', '/custom/')).toBe('/custom/api/v3/ping');
    expect(resolveApiURL('/api/v3/ping', '/')).toBe('/api/v3/ping');
    expect(resolveApiURL('/api/v3/ping', 'https://api.example.com/gw/')).toBe('https://api.example.com/gw/api/v3/ping');
    expect(resolveApiURL('https://other.example.com/api/v3/ping')).toBe('https://other.example.com/api/v3/ping');
    expect(resolveApiURL('//cdn.example.com/file')).toBe('//cdn.example.com/file');

    vi.stubEnv('BK_API_PREFIX', 'https://api.example.com/gw');
    expect(resolveApiURL('/api/v3/node/workflow/operation/offline/download'))
      .toBe('https://api.example.com/gw/api/v3/node/workflow/operation/offline/download');
  });

  it('keeps siteAssetURL working under relative build base, CDN base, and absolute assets', () => {
    setSiteURL('/nodemgr/');
    vi.stubEnv('BASE_URL', './');
    expect(siteAssetURL('/images/403.png')).toBe('/nodemgr/images/403.png');
    expect(siteAssetURL('https://cdn.example.com/logo.png')).toBe('https://cdn.example.com/logo.png');

    vi.stubEnv('BASE_URL', 'https://cdn.example.com/static/');
    expect(siteAssetURL('/images/403.png')).toBe('https://cdn.example.com/static/images/403.png');
  });

  it('routes ConsoleFetch requests through resolveApiURL under subpath', async () => {
    setSiteURL('/nodemgr/');
    const mockFetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ code: 0, data: { ok: true } }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }));
    const originalFetch = window.fetch;
    window.fetch = mockFetch as typeof window.fetch;
    try {
      vi.resetModules();
      const { default: ConsoleFetch } = await import('@/api/fetch');
      const client = new ConsoleFetch({ prefix: '' });
      const data = await client.post<{ id: number }, { ok: boolean }>('/api/v3/topo/business/list')({ id: 1 });
      expect(data).toEqual({ ok: true });
      expect(mockFetch).toHaveBeenCalledWith(
        '/nodemgr/api/v3/topo/business/list',
        expect.objectContaining({ method: 'POST' }),
      );
    } finally {
      window.fetch = originalFetch;
    }
  });
});

describe('wiki document URLs and router configuration under subpath', () => {
  it('resolves and validates embedded wiki URLs under root, subpath, and missing trailing slash', () => {
    setSiteURL('/');
    const rootDoc = contentURL('zh/README.md');
    expect(rootDoc.pathname).toBe('/wiki/zh/README.md');
    expect(embeddedPath(rootDoc)).toBe('zh/README.md');

    setSiteURL('/nodemgr');
    const subDoc = contentURL('zh/guide/intro.md');
    expect(subDoc.pathname).toBe('/nodemgr/wiki/zh/guide/intro.md');
    expect(embeddedPath(subDoc)).toBe('zh/guide/intro.md');
    expect(embeddedPath(new URL('/wiki/zh/guide/intro.md', window.location.origin))).toBeUndefined();
  });

  it('configures router.ts with root path and runtime getSiteURL hash history', () => {
    const source = readFileSync(resolve(__dirname, '../src/modules/router.ts'), 'utf8');
    expect(source).toContain('path: \'/\',');
    expect(source).toContain('history: createWebHashHistory(getSiteURL()),');
    expect(source).not.toContain('import.meta.env.BK_SITE_URL');
  });

  it('canonicalizes bare subpath URLs in index.html without losing query or hash', () => {
    const html = readFileSync(resolve(__dirname, '../index.html'), 'utf8');
    const scriptMatch = html.match(/<script>([\s\S]*?)<\/script>/);
    expect(scriptMatch).not.toBeNull();

    const runBootstrapScript = (siteURL: string, initialURL: string) => {
      window.history.replaceState(null, '', initialURL);
      const rendered = scriptMatch![1]
        .replace(/\{\{\s*\.BK_SITE_URL\s*\}\}/g, siteURL)
        .replace(/\{\{\s*\.\w+\s*\}\}/g, '');
      const script = document.createElement('script');
      script.textContent = rendered;
      document.head.appendChild(script);
      script.remove();
    };

    runBootstrapScript('/nodemgr/', '/nodemgr?biz=2#/node-list');
    expect(window.location.pathname).toBe('/nodemgr/');
    expect(window.location.search).toBe('?biz=2');
    expect(window.location.hash).toBe('#/node-list');

    runBootstrapScript('/nodemgr/', '/nodemgr//?biz=2#/node-list');
    expect(window.location.pathname).toBe('/nodemgr/');
    expect(window.location.search).toBe('?biz=2');
    expect(window.location.hash).toBe('#/node-list');

    runBootstrapScript('/o/nodemgr/', '/o//nodemgr///#/node-list');
    expect(window.location.pathname).toBe('/o/nodemgr/');
    expect(window.location.hash).toBe('#/node-list');

    runBootstrapScript('/nodemgr/', '/nodemgr-other?biz=2#/node-list');
    expect(window.location.pathname).toBe('/nodemgr-other');

    runBootstrapScript('/', '/nodemgr');
    expect(window.location.pathname).toBe('/nodemgr');

    runBootstrapScript('/o//nodemgr/', '/o/nodemgr');
    expect(window.location.pathname).toBe('/o/nodemgr');

    runBootstrapScript('{{ .BK_SITE_URL }}', '/nodemgr');
    expect(window.location.pathname).toBe('/nodemgr');

    window.history.replaceState(null, '', '/');
  });

  it('configures vite.config.mts to emit BK_SITE_URL asset prefixes for HTML output', () => {
    const source = readFileSync(resolve(__dirname, '../vite.config.mts'), 'utf8');
    expect(source).toContain('renderBuiltUrl(filename, { hostType })');
    expect(source).toContain('return `{{ .BK_SITE_URL }}${filename.replace(/^\\/+/, \'\')}`;');
    expect(source).toContain('return { relative: true };');
  });
});
