import type { BlobStorageAdapter } from '../../types/blob-storage'
import { getAdapterPlatform } from '../../utils/detectPlatform'
import { CapacitorBlobStorageAdapter } from './capacitor'
import { ElectronBlobStorageAdapter } from './electron'
import { WebBlobStorageAdapter } from './web'

/**
 * 创建 BlobStorage 适配器
 * 根据运行平台自动选择合适的实现
 */
function createBlobStorageAdapter(): BlobStorageAdapter {
  const platform = getAdapterPlatform()

  switch (platform) {
    case 'electron':
      return new ElectronBlobStorageAdapter()
    case 'capacitor':
      return new CapacitorBlobStorageAdapter()
    case 'web':
    default:
      return new WebBlobStorageAdapter()
  }
}

/**
 * 导出 Blob 存储单例实例
 * 用于存储大文本、文件内容、Base64 数据等
 *
 * 与 storage 的区别:
 * - storage: 存储结构化数据 (对象/数组),自动 JSON 序列化
 * - blobStorage: 存储原始字符串,不进行序列化
 *
 * 平台实现:
 * - Web/Capacitor: localforage (独立实例 'dintal-blob-storage')
 * - Electron: IPC 调用主进程
 *
 * @example
 * ```typescript
 * import { blobStorage } from '@dintal/platform'
 *
 * // 保存文件内容 (大文本,不序列化)
 * const fileContent = "很长的文本内容..." // 几 MB
 * await blobStorage.setItem('file-uuid', fileContent)
 *
 * // 读取文件内容
 * const content = await blobStorage.getItem('file-uuid')
 *
 * // 列出所有 Blob 键名
 * const keys = await blobStorage.keys()
 *
 * // 删除指定 Blob
 * await blobStorage.removeItem('file-uuid')
 *
 * // 清空所有 Blob 数据
 * await blobStorage.clear()
 * ```
 */
export const blobStorage = createBlobStorageAdapter()
