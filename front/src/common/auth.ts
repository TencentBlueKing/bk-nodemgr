import { InfoBox } from 'bkui-vue';
import { h } from 'vue';

import { showLoginModal } from '@blueking/login-modal';

import { getSiteURL } from '@/common/site';
import { i18n } from '@/modules/i18n';

const LOGIN_CALLBACK_PATH = 'static/login_success.html';
const LOGIN_CHANNEL_PREFIX = 'nodemgr:login-success:';
const LOGIN_SUCCESS_MESSAGE = 'loginSuccess';

function getSiteRootURL(): URL {
  return new URL(getSiteURL(), location.origin);
}

interface ILoginData {
  loginUrl?: string;
}
// 获取登录地址
const getLoginUrl = (url: string, cUrl: string, isFromLogout: boolean) => {
  const loginUrl = new URL(url);
  // 这里需要判断登录地址尾部是否以/结尾,如果不是则需要添加/
  if (!loginUrl.pathname.endsWith('/')) {
    loginUrl.pathname += '/';
  }
  if (isFromLogout) {
    loginUrl.searchParams.append('is_from_logout', '1');
  }
  loginUrl.searchParams.set('c_url', cUrl);
  return loginUrl.href;
};

// 跳转到登录页
export const login = (data: ILoginData = {}) => {
  location.href = data.loginUrl || getLoginUrl(window.PROJECT_CONFIG.BK_LOGIN_URL, getSiteRootURL().href, false);
};

// 打开登录弹框
export const loginModal = async () => {
  const loginPage = new URL(window.PROJECT_CONFIG.BK_LOGIN_URL);
  loginPage.pathname = `${loginPage.pathname.replace(/\/+$/, '')}/plain/`;
  const loginUrl = getLoginUrl(
    loginPage.href,
    new URL(LOGIN_CALLBACK_PATH, getSiteRootURL()).href,
    false,
  );

  window.loginModal = await showLoginModal({ loginUrl });
  if (!window.loginModal) {
    const language = i18n.global.locale.value === 'en-US' ? 'en' : 'zh-Hans';
    const target = `https://support.google.com/chrome/answer/95472?hl=${language}&co=GENIE.Platform%3DDesktop`;
    InfoBox({
      title: 'HTTP 401: Authorization Required',
      content: h(
        'div',
        {
          style: 'color: #000; font-size: 14px; line-height: 1.5; margin-bottom: 10px;',
        },
        [
          i18n.global.t('common.loginPopupBlocked'),
          h(
            'a',
            {
              href: target,
              target: '_blank',
              style: 'color: #3a84ff; text-decoration: underline;',
            },
            i18n.global.t('common.loginPopupHelp'),
          ),
        ],
      ),
      type: 'warning',
    });
  }
};

// BroadcastChannel is origin-scoped; the channel name also separates deployment paths.
try {
  const loginChannel = new BroadcastChannel(`${LOGIN_CHANNEL_PREFIX}${getSiteURL()}`);
  loginChannel.addEventListener('message', ({ data }) => {
    if (data?.type === LOGIN_SUCCESS_MESSAGE) {
      window.location.reload();
    }
  });
} catch (e) {
  // The callback can still refresh its same-site opener when BroadcastChannel is unavailable.
}

// 退出登录
export const logout = () => {
  window.location.replace(getLoginUrl(window.PROJECT_CONFIG.BK_LOGIN_URL, getSiteRootURL().href, true));
};
