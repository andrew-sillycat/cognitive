import { createLogger } from '@dintal/common'
import type { SecureStorageAdapter } from '../../types/secure-storage'
import { LOGGER_NAME_ELECTRON } from './constants'

const logger = createLogger(LOGGER_NAME_ELECTRON)

/**
 * Electron 平台安全存储适配器
 * 通过 IPC 调用主进程的 safeStorage API
 *
 * 平台特性:
 * - macOS: 使用 Keychain
 * - Windows: 使用 DPAPI (Data Protection API)
 * - Linux: 使用 libsecret
 *
 * 安全性:
 * - 数据由操作系统加密
 * - 只有当前用户可以解密
 * - 需要在主进程实现 IPC 处理器
 *
 * 序列化策略:
 * - IPC 传输前序列化,避免对象克隆错误
 *
 * 注意:
 * - 需要在主进程实现以下 IPC 通道:
 *   - 'secure-storage:get'
 *   - 'secure-storage:set'
 *   - 'secure-storage:remove'
 *   - 'secure-storage:clear'
 */
export class ElectronSecureStorageAdapter implements SecureStorageAdapter {
  async getItem<T = any>(key: string): Promise<T | null> {
    try {
      const json = await window.electronAPI!.invoke('secure-storage:get', key)
      if (!json) return null
      return JSON.parse(json)
    } catch (error) {
      logger.error(`Failed to parse secure storage item "${key}":`, error)
      logger.error(
        'Corrupted data preview:',
        (await window.electronAPI!.invoke('secure-storage:get', key))?.substring(0, 100)
      )

      // 自动删除损坏的数据
      await this.removeItem(key).catch(() => {})

      return null
    }
  }

  async setItem(key: string, value: any): Promise<void> {
    const valueJson = JSON.stringify(value)
    await window.electronAPI!.invoke('secure-storage:set', key, valueJson)
  }

  async removeItem(key: string): Promise<void> {
    await window.electronAPI!.invoke('secure-storage:remove', key)
  }

  async clear(): Promise<void> {
    await window.electronAPI!.invoke('secure-storage:clear')
  }
}
