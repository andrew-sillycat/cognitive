/**
 * Electron Platform File System Adapter
 * Electron 平台暂未实现,提供空函数占位
 */

import { createLogger } from '@dintal/common'
import type {
  FileOperationResult,
  FileSystemAdapter,
  SaveFileOptions
} from '../../types/file-system'

const logger = createLogger('FileSystem:Electron')

/**
 * Electron 平台文件系统适配器 (待实现)
 */
export const electronFileSystemAdapter: FileSystemAdapter = {
  /**
   * 保存文件 (待实现)
   */
  async saveFile(_blob: Blob, _options: SaveFileOptions): Promise<FileOperationResult> {
    logger.warn('Electron file system not implemented yet')
    return {
      success: false,
      error: 'Electron file system not implemented yet'
    }
  },

  /**
   * 从 URL 下载文件 (待实现)
   */
  async downloadFromUrl(
    _url: string,
    _filename: string,
    _options?: Omit<SaveFileOptions, 'filename'>
  ): Promise<FileOperationResult> {
    logger.warn('Electron file system not implemented yet')
    return {
      success: false,
      error: 'Electron file system not implemented yet'
    }
  }
}
