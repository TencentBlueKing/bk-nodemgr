const ABSOLUTE_URL_RE = /^(https?:)?\/\//i;

function normalizeSiteURL(raw?: string): string {
  const value = typeof raw === 'string' && !/\{\{/.test(raw) ? raw.trim() : '';
  const trimmed = value.replace(/^\/+|\/+$/g, '');
  return trimmed ? `/${trimmed}/` : '/';
}

/** 获取当前站点根路径，首尾带 '/' */
export function getSiteURL(): string {
  return normalizeSiteURL(window.PROJECT_CONFIG?.BK_SITE_URL);
}

/** 站点根路径，首尾带 '/' */
export const siteURL = getSiteURL();

/**
 * 解析 public 目录静态资源路径（如 '/images/403.png'）为当前部署下可访问的 URL。
 * 已是绝对 URL 的资源原样返回。
 */
export function siteAssetURL(assetPath: string): string {
  if (ABSOLUTE_URL_RE.test(assetPath)) return assetPath;
  // 资源访问前缀：构建期配置了绝对前缀（如 CDN）时优先使用，否则公共静态资源与站点根路径同源
  const assetBase = /^(\/|https?:\/\/)/.test(import.meta.env.BASE_URL)
    ? import.meta.env.BASE_URL
    : getSiteURL();
  return `${assetBase.replace(/\/+$/, '')}/${assetPath.replace(/^\/+/, '')}`;
}

function normalizePrefix(prefix?: string): string {
  const trimmed = (prefix || '').trim();
  if (!trimmed || trimmed === 'undefined' || trimmed === 'null') return '';
  return trimmed;
}

/** Resolve an API path under an explicit prefix or the configured site root. */
export function resolveApiURL(path: string, prefix = import.meta.env.BK_API_PREFIX): string {
  if (ABSOLUTE_URL_RE.test(path)) return path;
  const base = normalizePrefix(prefix) || getSiteURL();
  return `${base.replace(/\/+$/, '')}/${path.replace(/^\/+/, '')}`;
}
