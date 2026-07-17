import { createLogger } from '@dintal/common'
import localforage from 'localforage'
import type { StorageAdapter } from '../../types/storage'
import { LOGGER_NAME_CAPACITOR, STORAGE_DRIVERS, STORAGE_NAME } from './constants'

const logger = createLogger(LOGGER_NAME_CAPACITOR)

/**
 * Capacitor Storage 适配器
 * 使用 localforage (与 Web 统一实现)
 *
 * 说明:
 * - 普通数据存储使用 localforage (IndexedDB/WebSQL/localStorage)
 * - 敏感数据存储使用 SecureStorage (基于 @capacitor/preferences)
 *
 * 序列化策略:
 * - 与 Web 平台保持一致,统一使用 JSON.stringify/parse
 */
export class CapacitorStorageAdapter implements StorageAdapter {
  private store = localforage.createInstance({
    name: STORAGE_NAME,
    driver: STORAGE_DRIVERS
  })

  async getItem<T = any>(key: string): Promise<T | null> {
    try {
      const json = await this.store.getItem<string>(key)
      if (!json) return null
      return JSON.parse(json)
    } catch (error) {
      logger.error(`Failed to parse storage item "${key}":`, error)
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
