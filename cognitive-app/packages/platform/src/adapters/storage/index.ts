import type { StorageAdapter } from '../../types/storage'
import { getAdapterPlatform } from '../../utils/detectPlatform'
import { CapacitorStorageAdapter } from './capacitor'
import { ElectronStorageAdapter } from './electron'
import { WebStorageAdapter } from './web'

/**
 * 创建 Storage 适配器
 * 根据运行平台自动选择合适的实现
 */
function createStorageAdapter(): StorageAdapter {
  const platform = getAdapterPlatform()

  switch (platform) {
    case 'electron':
      return new ElectronStorageAdapter()
    case 'capacitor':
      return new CapacitorStorageAdapter()
    case 'web':
    default:
      return new WebStorageAdapter()
  }
}

/**
 * 导出存储单例实例
 * 用于存储普通应用数据 (用户偏好、缓存、聊天记录等)
 *
 * 平台实现:
 * - Web/Capacitor: localforage (IndexedDB/WebSQL/localStorage)
 * - Electron: electron-store (通过 IPC)
 *
 * @example
 * ```typescript
 * import { storage } from '@dintal/platform'
 *
 * // 保存用户偏好 (自动序列化)
 * await storage.setItem('userPrefs', { theme: 'dark', lang: 'zh-CN' })
 *
 * // 读取用户偏好 (自动反序列化)
 * const prefs = await storage.getItem<UserPrefs>('userPrefs')
 *
 * // 删除指定数据
 * await storage.removeItem('userPrefs')
 *
 * // 清空所有数据
 * await storage.clear()
 * ```
 */
export const storage = createStorageAdapter()
