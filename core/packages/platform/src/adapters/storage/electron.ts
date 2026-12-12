import { createLogger } from '@dintal/common'
import type { StorageAdapter } from '../../types/storage'
import { LOGGER_NAME_ELECTRON } from './constants'

const logger = createLogger(LOGGER_NAME_ELECTRON)

/**
 * Electron Storage 适配器
 * 通过 IPC 调用主进程的 electron-store
 *
 * 序列化策略:
 * - 为什么序列化? Electron IPC 会自动序列化传输数据
 * - 但如果对象中包含函数或引用(如 cancel 函数),将直接报错:
 *   "Error: An object could not be cloned"
 * - 提前 JSON.stringify 可以安全处理任意可序列化类型
 *
 * 参考: de-chat-client 项目的实现经验
 */
export class ElectronStorageAdapter implements StorageAdapter {
  async getItem<T = any>(key: string): Promise<T | null> {
    try {
      const json = await window.electronAPI!.invoke('storage:get', key)
      if (!json) return null
      return JSON.parse(json)
    } catch (error) {
      logger.error(`Failed to parse storage item "${key}":`, error)
      logger.error(
        'Corrupted data preview:',
        (await window.electronAPI!.invoke('storage:get', key))?.substring(0, 100)
      )

      // 自动删除损坏的数据
      await this.removeItem(key).catch(() => {})

      return null
    }
  }

  async setItem(key: string, value: any): Promise<void> {
    // IPC 传输前序列化,避免对象克隆错误
    const valueJson = JSON.stringify(value)
    await window.electronAPI!.invoke('storage:set', key, valueJson)
  }

  async removeItem(key: string): Promise<void> {
    await window.electronAPI!.invoke('storage:remove', key)
  }

  async clear(): Promise<void> {
    await window.electronAPI!.invoke('storage:clear')
  }
}
