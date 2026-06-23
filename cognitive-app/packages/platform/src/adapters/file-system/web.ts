/**
 * Web Platform File System Adapter
 * 使用 file-saver 库实现浏览器文件下载
 */

import { createLogger } from '@dintal/common'
import { saveAs } from 'file-saver'
import type {
  FileOperationResult,
  FileSystemAdapter,
  SaveFileOptions
} from '../../types/file-system'

const logger = createLogger('FileSystem:Web')

/**
 * Web 平台文件系统适配器
 */
export const webFileSystemAdapter: FileSystemAdapter = {
  /**
   * 保存 Blob 文件到本地
   */
  async saveFile(blob: Blob, options: SaveFileOptions): Promise<FileOperationResult> {
    try {
      const { filename } = options

      // 使用 file-saver 触发浏览器下载
      saveAs(blob, filename)

      logger.info('File saved successfully (web):', { filename, size: blob.size })

      return {
        success: true
      }
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error'
      logger.error('Failed to save file (web):', error)

      return {
        success: false,
        error: errorMessage
      }
    }
  },

  /**
   * 从 URL 下载文件
   */
  async downloadFromUrl(
    url: string,
    filename: string,
    options?: Omit<SaveFileOptions, 'filename'>
  ): Promise<FileOperationResult> {
    try {
      logger.info('Downloading file from URL (web):', { url, filename })

      const response = await fetch(url)
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const blob = await response.blob()
      return await this.saveFile(blob, { ...options, filename })
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error'
      logger.error('Failed to download file from URL (web):', error)

      return {
        success: false,
        error: errorMessage
      }
    }
  }
}
