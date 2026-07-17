import { createLogger } from '@dintal/common'
import localforage from 'localforage'
import type { BlobStorageAdapter } from '../../types/blob-storage'
import { BLOB_STORAGE_NAME, LOGGER_NAME_WEB, STORAGE_DRIVERS } from './constants'

const logger = createLogger(LOGGER_NAME_WEB)

/**
 * Web BlobStorage 适配器
 * 使用 localforage (IndexedDB/WebSQL/localStorage)
 *
 * 特点:
 * - 不进行 JSON 序列化,直接存储原始字符串
 * - 适合存储大文本、文件内容、Base64 数据
 * - 与普通 Storage 隔离 (不同的 localforage 实例)
 */
export class WebBlobStorageAdapter implements BlobStorageAdapter {
  private store = localforage.createInstance({
    name: BLOB_STORAGE_NAME,
    driver: STORAGE_DRIVERS
  })

  async getItem(key: string): Promise<string | null> {
    try {
      // 直接返回字符串,不进行 JSON.parse
      return await this.store.getItem<string>(key)
    } catch (error) {
      logger.error(`Failed to get blob item "${key}":`, error)
      return null
    }
  }

  async setItem(key: string, value: string): Promise<void> {
    try {
      // 直接存储字符串,不进行 JSON.stringify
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
