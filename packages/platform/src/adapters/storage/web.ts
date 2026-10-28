import { createLogger } from '@dintal/common'
import localforage from 'localforage'
import type { StorageAdapter } from '../../types/storage'
import { LOGGER_NAME_WEB, STORAGE_DRIVERS, STORAGE_NAME } from './constants'

const logger = createLogger(LOGGER_NAME_WEB)

/**
 * Web Storage 适配器
 * 使用 localforage (IndexedDB/WebSQL/localStorage)
 *
 * 序列化策略:
 * - 虽然 IndexedDB 可以直接存储对象,但为了避免对象中包含函数或引用导致报错
 * - 统一使用 JSON.stringify 序列化,确保跨平台一致性
 */
export class WebStorageAdapter implements StorageAdapter {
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
    // 序列化处理:避免 IndexedDB 存储对象时包含函数或引用导致报错
    await this.store.setItem(key, JSON.stringify(value))
  }

  async removeItem(key: string): Promise<void> {
    await this.store.removeItem(key)
  }

  async clear(): Promise<void> {
    await this.store.clear()
  }
}
