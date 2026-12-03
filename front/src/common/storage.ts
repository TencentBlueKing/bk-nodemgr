/** Browser-owned origin isolation is extended with the configured site path. */
export type PrivateStorage = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;

function scopedStorage(scope: 'site' | 'user'): PrivateStorage {
  // HTML initializes the adapters before first paint. Without that bootstrap,
  // private storage remains unavailable rather than falling back to shared keys.
  return {
    getItem(key) {
      return window.PROJECT_STORAGE?.[scope].getItem(key) ?? null;
    },
    setItem(key, value) {
      window.PROJECT_STORAGE?.[scope].setItem(key, value);
    },
    removeItem(key) {
      window.PROJECT_STORAGE?.[scope].removeItem(key);
    },
  };
}

/** Site preferences are available before user identity is established. */
export const siteStorage = scopedStorage('site');

/** User preferences require both the tenant and login identity; no legacy keys are read. */
export const userStorage = scopedStorage('user');
