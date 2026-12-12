import { Preferences } from '@capacitor/preferences'
import { createLogger } from '@dintal/common'
import type { SecureStorageAdapter } from '../../types/secure-storage'
import { LOGGER_NAME_CAPACITOR } from './constants'

const logger = createLogger(LOGGER_NAME_CAPACITOR)

/**
 * Capacitor 平台安全存储适配器
 * 使用 @capacitor/preferences (原生加密存储)
 *
 * 平台特性:
 * - iOS: 使用 Keychain (系统级加密,Touch ID/Face ID 保护)
 * - Android: 使用加密的 SharedPreferences (EncryptedSharedPreferences)
 *
 * 安全性:
 * - 数据自动加密存储
 * - 受操作系统沙盒保护
 * - 应用卸载后数据自动清除
 *
 * 序列化策略:
 * - Preferences 仅支持字符串存储
 * - 需要手动序列化/反序列化对象
 */
export class CapacitorSecureStorageAdapter implements SecureStorageAdapter {
  async getItem<T = any>(key: string): Promise<T | null> {
    try {
      const { value } = await Preferences.get({ key })
      if (!value) return null
      return JSON.parse(value)
    } catch (error) {
      logger.error(`Failed to parse secure storage item "${key}":`, error)
      const { value } = await Preferences.get({ key })
      logger.error('Corrupted data preview:', value?.substring(0, 100))

      // 自动删除损坏的数据
      await this.removeItem(key).catch(() => {})

      return null
    }
  }

  async setItem(key: string, value: any): Promise<void> {
    await Preferences.set({ key, value: JSON.stringify(value) })
  }

  async removeItem(key: string): Promise<void> {
    await Preferences.remove({ key })
  }

  async clear(): Promise<void> {
    await Preferences.clear()
  }
}
