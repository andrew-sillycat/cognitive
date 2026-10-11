import type { SecureStorageAdapter } from '../../types/secure-storage'
import { getAdapterPlatform } from '../../utils/detectPlatform'
import { CapacitorSecureStorageAdapter } from './capacitor'
import { ElectronSecureStorageAdapter } from './electron'
import { WebSecureStorageAdapter } from './web'

/**
 * 创建安全存储适配器
 * 根据运行平台自动选择合适的实现
 */
function createSecureStorageAdapter(): SecureStorageAdapter {
  const platform = getAdapterPlatform()

  switch (platform) {
    case 'electron':
      return new ElectronSecureStorageAdapter()
    case 'capacitor':
      return new CapacitorSecureStorageAdapter()
    case 'web':
    default:
      return new WebSecureStorageAdapter()
  }
}

/**
 * 导出安全存储单例实例
 * 用于存储敏感数据 (token、密码、密钥等)
 *
 * @example
 * ```typescript
 * import { secureStorage } from '@dintal/platform'
 *
 * // 保存 token
 * await secureStorage.setItem('accessToken', token)
 *
 * // 读取 token
 * const token = await secureStorage.getItem('accessToken')
 *
 * // 删除 token
 * await secureStorage.removeItem('accessToken')
 *
 * // 清空所有敏感数据
 * await secureStorage.clear()
 * ```
 */
export const secureStorage = createSecureStorageAdapter()
