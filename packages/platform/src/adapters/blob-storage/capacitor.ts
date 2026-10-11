import { createLogger } from '@dintal/common'
import localforage from 'localforage'
import type { BlobStorageAdapter } from '../../types/blob-storage'
import { BLOB_STORAGE_NAME, LOGGER_NAME_CAPACITOR, STORAGE_DRIVERS } from './constants'

const logger = createLogger(LOGGER_NAME_CAPACITOR)

/**
 * Capacitor BlobStorage 适配器
 * 使用 localforage (与 Web 统一实现)
 *
 * 说明:
 * - 与 Web 平台使用相同的实现 (localforage)
 * - 不进行 JSON 序列化,直接存储原始字符串
 * - 适合存储大文本、文件内容
 */
export class CapacitorBlobStorageAdapter implements BlobStorageAdapter {
  private store = localforage.createInstance({
    name: BLOB_STORAGE_NAME,
    driver: STORAGE_DRIVERS
  })

  async getItem(key: string): Promise<string | null> {
    try {
      return await this.store.getItem<string>(key)
    } catch (error) {
      logger.error(`Failed to get blob item "${key}":`, error)
      return null
    }
  }

  async setItem(key: string, value: string): Promise<void> {
    try {
      await this.store.setItem(key, value)
    } catch (error) {
      logger.error(`Failed to set blob item "${key}":`, error)
      throw error
    }
  }

  async removeItem(key: string): Promise<void> {
    try {
      await this.store.removeItem(key)
    } catch (error) {
      logger.error(`Failed to remove blob item "${key}":`, error)
      throw error
    }
  }

  async keys(): Promise<string[]> {
    try {
      return await this.store.keys()
    } catch (error) {
      logger.error('Failed to list blob keys:', error)
      return []
    }
  }

  async clear(): Promise<void> {
    try {
      await this.store.clear()
    } catch (error) {
      logger.error('Failed to clear blob storage:', error)
      throw error
    }
  }
}
