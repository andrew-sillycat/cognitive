/**
 * Pinia 异步持久化插件全局配置
 *
 * 使用 @dintal/platform 的跨平台 storage 适配器初始化 pinia-plugin-persistedstate-async
 */

import { type AsyncStorageLike, createPersistedStateAsync } from '@dintal/common'
import { storage } from '@dintal/platform'

/**
 * 创建跨平台 Storage 适配器
 *
 * 将 @dintal/platform 的 storage 包装为 pinia-plugin-persistedstate-async 需要的格式
 */
const platformStorageAdapter: AsyncStorageLike = {
  async getItem(key: string): Promise<string | null> {
    const value = await storage.getItem<any>(key)
    return value ? JSON.stringify(value) : null
  },

  async setItem(key: string, value: string): Promise<void> {
    await storage.setItem(key, JSON.parse(value))
  },

  async removeItem(key: string): Promise<void> {
    await storage.removeItem(key)
  }
}

/**
 * Pinia 异步持久化插件实例 (使用跨平台 storage)
 *
 * 使用方式:
 * ```ts
 * import { createPinia } from 'pinia'
 * import piniaAsyncPersist from '@dintal/shared/plugins/pinia-async-persist-config'
 *
 * const pinia = createPinia()
 * pinia.use(piniaAsyncPersist)
 * ```
 */
const piniaAsyncPersist = createPersistedStateAsync({
  storage: platformStorageAdapter
})

export default piniaAsyncPersist
