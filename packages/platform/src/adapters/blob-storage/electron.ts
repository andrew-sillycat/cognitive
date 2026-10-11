import { createLogger } from '@dintal/common'
import type { BlobStorageAdapter } from '../../types/blob-storage'
import { LOGGER_NAME_ELECTRON } from './constants'

const logger = createLogger(LOGGER_NAME_ELECTRON)

/**
 * Electron BlobStorage 适配器
 * 通过 IPC 调用主进程的存储实现
 *
 * 说明:
 * - 不进行 JSON 序列化,直接传输字符串
 * - 主进程负责存储大文本到文件系统或数据库
 *
 * 注意:
 * - 需要在主进程实现以下 IPC 通道:
 *   - 'blob-storage:get'
 *   - 'blob-storage:set'
 *   - 'blob-storage:remove'
 *   - 'blob-storage:keys'
 *   - 'blob-storage:clear'
 */
export class ElectronBlobStorageAdapter implements BlobStorageAdapter {
  async getItem(key: string): Promise<string | null> {
    try {
      return await window.electronAPI!.invoke('blob-storage:get', key)
    } catch (error) {
      logger.error(`Failed to get blob item "${key}":`, error)
      return null
    }
  }

  async setItem(key: string, value: string): Promise<void> {
    try {
      // 直接传输字符串,不进行序列化
      await window.electronAPI!.invoke('blob-storage:set', key, value)
    } catch (error) {
      logger.error(`Failed to set blob item "${key}":`, error)
      throw error
    }
  }

  async removeItem(key: string): Promise<void> {
    try {
      await window.electronAPI!.invoke('blob-storage:remove', key)
    } catch (error) {
      logger.error(`Failed to remove blob item "${key}":`, error)
      throw error
    }
  }

  async keys(): Promise<string[]> {
    try {
      return await window.electronAPI!.invoke('blob-storage:keys')
    } catch (error) {
      logger.error('Failed to list blob keys:', error)
      return []
    }
  }

  async clear(): Promise<void> {
    try {
      await window.electronAPI!.invoke('blob-storage:clear')
    } catch (error) {
      logger.error('Failed to clear blob storage:', error)
      throw error
    }
  }
}
