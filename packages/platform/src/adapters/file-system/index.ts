/**
 * File System Adapter Entry Point
 * 根据平台自动选择对应的文件系统适配器
 */

import type { FileSystemAdapter } from '../../types/file-system'
import { getAdapterPlatform } from '../../utils/detectPlatform'
import { capacitorFileSystemAdapter } from './capacitor'
import { electronFileSystemAdapter } from './electron'
import { webFileSystemAdapter } from './web'

/**
 * 创建文件系统适配器
 * 根据运行平台自动选择合适的实现
 */
function createFileSystemAdapter(): FileSystemAdapter {
  const platform = getAdapterPlatform()

  switch (platform) {
    case 'electron':
      return electronFileSystemAdapter
    case 'capacitor':
      return capacitorFileSystemAdapter
    case 'web':
    default:
      return webFileSystemAdapter
  }
}

/**
 * 导出文件系统单例实例
 * 用于跨平台文件保存、下载、读取等操作
 *
 * 平台实现:
 * - Web: file-saver (浏览器下载)
 * - Capacitor: @capacitor/filesystem (移动端文件系统)
 * - Electron: 待实现
 *
 * @example
 * ```typescript
 * import { fileSystem } from '@dintal/platform'
 * import { Directory } from '@capacitor/filesystem'
 *
 * // 保存 Blob 文件
 * const blob = new Blob(['Hello World'], { type: 'text/plain' })
 * const result = await fileSystem.saveFile(blob, {
 *   filename: 'hello.txt',
 *   directory: Directory.Documents
 * })
 *
 * // 从 URL 下载文件
 * await fileSystem.downloadFromUrl('/api/files/document.pdf', 'document.pdf')
 *
 * // 读取本地文件 (仅 Capacitor)
 * if (fileSystem.readFile) {
 *   const blob = await fileSystem.readFile('hello.txt', Directory.Documents)
 * }
 * ```
 */
export const fileSystem = createFileSystemAdapter()
