import { createLogger } from '@dintal/common'
import localforage from 'localforage'
import type { SecureStorageAdapter } from '../../types/secure-storage'
import { LOGGER_NAME_WEB, SECURE_STORAGE_NAME, STORAGE_DRIVERS } from './constants'

const logger = createLogger(LOGGER_NAME_WEB)

/**
 * Web 平台安全存储适配器
 * 使用 localforage 独立实例 (与普通存储隔离)
 *
 * 注意:
 * - Web 环境下无法提供操作系统级加密
 * - 数据存储在浏览器的 IndexedDB 中,受同源策略保护
 * - 适合存储已加密的敏感数据
 *
 * 序列化策略:
 * - 与普通存储一致,使用 JSON.stringify/parse
 */
export class WebSecureStorageAdapter implements SecureStorageAdapter {
  private store = localforage.createInstance({
    name: SECURE_STORAGE_NAME,
    driver: STORAGE_DRIVERS
  })

  async getItem<T = any>(key: string): Promise<T | null> {
    try {
      const json = await this.store.getItem<string>(key)
      if (!json) return null
      return JSON.parse(json)
    } catch (error) {
      logger.error(`Failed to parse secure storage item "${key}":`, error)
      logger.error(
        'Corrupted data preview:',
        (await this.store.getItem<string>(key))?.substring(0, 100)
      )

      // 自动删除损坏的数据
      await this.removeItem(key).catch(() => {})

      return null
    }
  }

  async setItem(key: string, value: any): Promise<void> {
    await this.store.setItem(key, JSON.stringify(value))
  }

  async removeItem(key: string): Promise<void> {
    await this.store.removeItem(key)
  }

  async clear(): Promise<void> {
    await this.store.clear()
  }
}
