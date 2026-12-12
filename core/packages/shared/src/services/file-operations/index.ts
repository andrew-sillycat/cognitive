/**
 * 文件操作业务服务 - 主入口
 * 提供统一的文件操作接口,根据 file_source 分发到不同的处理器
 *
 * 参考: de-training/src/utils/file-utils.ts
 */

import { createLogger } from '@dintal/common'
import {
  delete_file_space_api_static_workspace_files_delete_delete,
  rename_file_space_api_static_workspace_files_rename_post
} from '../../api/agent'
import type { DeleteFileRequest, RenameFileRequest } from '../../api/agent/types'
import { FileSource, type WorkspaceFileItem } from '../../types/workspace'
import { handleAgentContentDownload } from './handlers/agent-content'
import { handleAgentReferenceDownload } from './handlers/agent-reference'
import { handleUserUploadDownload } from './handlers/user-upload'
import type { OperationResult } from './types'

const logger = createLogger('FileOperationHandler')

/**
 * 文件操作处理器
 * 根据文件来源类型分发到不同的处理器
 */
export class FileOperationHandler {
  /**
   * 下载文件 (根据文件类型和来源)
   *
   * @param item - 文件项
   * @returns 操作结果
   */
  static async downloadFile(item: WorkspaceFileItem): Promise<OperationResult> {
    try {
      switch (item.file_source) {
        case FileSource.AGENT_REFERENCE:
          return await handleAgentReferenceDownload(item)

        case FileSource.USER_UPLOAD:
          return await handleUserUploadDownload(item)

        case FileSource.AGENT_CONTENT:
          return await handleAgentContentDownload(item)

        default:
          logger.warn('Unsupported file source for download:', item.file_source)
          return {
            success: false,
            message: `Unsupported file source: ${item.file_source}`
          }
      }
    } catch (error) {
      logger.error('Download Failed:', error)
      return {
        success: false,
        message: `Download Failed: ${error instanceof Error ? error.message : 'Unknown error'}`
      }
    }
  }

  /**
   * 删除单个文件
   *
   * @param item - 文件项
   * @returns 操作结果
   */
  static async deleteFile(item: WorkspaceFileItem): Promise<OperationResult> {
    try {
      logger.info('Deleting file:', { url: item.url, name: item.name })

      // 构建删除参数
      const deleteParams: DeleteFileRequest = {
        url: item.url,
        file_source: item.file_source
      }

      // 如果是 AGENT_REFERENCE 类型,需要提供 reference_name
      if (item.file_source === FileSource.AGENT_REFERENCE && item.reference_name) {
        deleteParams.reference_name = item.reference_name
      }

      const result = await delete_file_space_api_static_workspace_files_delete_delete(deleteParams)

      if (result.error) {
        logger.error('Delete API error:', result.error)
        return {
          success: false,
          message: `Delete failed: ${(result.error as any)?.message || 'Unknown error'}`
        }
      }

      if (result.data?.success) {
        logger.info('File deleted successfully:', {
          deletedFiles: result.data.deleted_files,
          deletedUrls: result.data.deleted_urls
        })

        return {
          success: true,
          message: result.data.message || 'File deleted successfully',
          data: {
            deleted_files: result.data.deleted_files,
            deleted_urls: result.data.deleted_urls
          }
        }
      }

      return {
        success: false,
        message: result.data?.message || 'Delete failed'
      }
    } catch (error) {
      logger.error('Delete failed:', error)
      return {
        success: false,
        message: `Delete failed: ${error instanceof Error ? error.message : 'Unknown error'}`
      }
    }
  }

  /**
   * 批量删除文件
   *
   * @param items - 文件项数组
   * @returns 操作结果
   */
  static async deleteFiles(items: WorkspaceFileItem[]): Promise<OperationResult> {
    try {
      logger.info('Deleting multiple files:', { count: items.length })

      // 构建批量删除参数
      const files = items.map(item => {
        const fileItem: DeleteFileRequest = {
          url: item.url,
          file_source: item.file_source
        }

        // 如果是 AGENT_REFERENCE 类型,需要提供 reference_name
        if (item.file_source === FileSource.AGENT_REFERENCE && item.reference_name) {
          fileItem.reference_name = item.reference_name
        }

        return fileItem
      })

      const result = await delete_file_space_api_static_workspace_files_delete_delete({
        files
      })

      if (result.error) {
        logger.error('Batch delete API error:', result.error)
        return {
          success: false,
          message: `Batch delete failed: ${(result.error as any)?.message || 'Unknown error'}`
        }
      }

      if (result.data?.success) {
        logger.info('Files deleted successfully:', {
          deletedFiles: result.data.deleted_files,
          deletedUrls: result.data.deleted_urls,
          failedItems: result.data.failed_items
        })

        return {
          success: true,
          message: result.data.message || 'Files deleted successfully',
          data: {
            deleted_files: result.data.deleted_files,
            deleted_urls: result.data.deleted_urls,
            failed_items: result.data.failed_items
          }
        }
      }

      return {
        success: false,
        message: result.data?.message || 'Batch delete failed'
      }
    } catch (error) {
      logger.error('Batch delete failed:', error)
      return {
        success: false,
        message: `Batch delete failed: ${error instanceof Error ? error.message : 'Unknown error'}`
      }
    }
  }

  /**
   * 重命名文件
   *
   * @param item - 文件项
   * @param newName - 新的文件名
   * @returns 操作结果
   */
  static async renameFile(item: WorkspaceFileItem, newName: string): Promise<OperationResult> {
    try {
      logger.info('Renaming file:', { url: item.url, oldName: item.name, newName })

      // 构建重命名参数
      const renameParams: RenameFileRequest = {
        url: item.url,
        new_name: newName,
        file_source: item.file_source
      }

      // 如果是 AGENT_REFERENCE 类型,需要提供 reference_name
      if (item.file_source === FileSource.AGENT_REFERENCE && item.reference_name) {
        renameParams.reference_name = item.reference_name
      }

      const result = await rename_file_space_api_static_workspace_files_rename_post(renameParams)

      if (result.error) {
        logger.error('Rename API error:', result.error)
        return {
          success: false,
          message: `Rename failed: ${(result.error as any)?.message || 'Unknown error'}`
        }
      }

      if (result.data?.success) {
        logger.info('File renamed successfully:', {
          oldUrl: result.data.old_url,
          newUrl: result.data.new_url
        })

        return {
          success: true,
          message: result.data.message || 'File renamed successfully',
          data: {
            old_url: result.data.old_url,
            new_url: result.data.new_url,
            file_path: result.data.file_path
          }
        }
      }

      return {
        success: false,
        message: result.data?.message || 'Rename failed'
      }
    } catch (error) {
      logger.error('Rename failed:', error)
      return {
        success: false,
        message: `Rename failed: ${error instanceof Error ? error.message : 'Unknown error'}`
      }
    }
  }
}

// 重新导出类型和工具函数
export type { OperationResult } from './types'
export type { SegmentDownloadInfo } from './utils'
export { extractSegmentDownloadInfo, extractSessionIdFromUrl, generateIdFromUrl } from './utils'
export { resolveDisplayName, resolveDownloadDisplayName, resolveSegmentDisplayName } from './display-name'

// 默认导出主处理器
export default FileOperationHandler
