/** 站点根路径，首尾带 '/' */
export const siteURL = window.PROJECT_CONFIG.BK_SITE_URL;

// 资源访问前缀：构建期配置了绝对前缀（如 CDN）时优先使用，
// 否则公共静态资源与站点根路径同源
const assetBase = /^(\/|https?:\/\/)/.test(import.meta.env.BASE_URL)
  ? import.meta.env.BASE_URL
  : siteURL;

/**
 * 解析 public 目录静态资源路径（如 '/images/403.png'）为当前部署下可访问的 URL。
 * 已是绝对 URL 的资源原样返回。
 */
export function siteAssetURL(assetPath: string): string {
  if (/^(https?:)?\/\//.test(assetPath)) return assetPath;
  return `${assetBase.replace(/\/+$/, '')}/${assetPath.replace(/^\/+/, '')}`;
}
