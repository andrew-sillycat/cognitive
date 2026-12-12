/**
 * User Upload 文件处理器
 * 处理 file_source 为 USER_UPLOAD 的文件操作
 */

import { createLogger } from '@dintal/common'
import type { WorkspaceFileItem } from '../../../types/workspace'
import { downloadFileWithAuth } from '../../../utils/file-download'
import { resolveDownloadDisplayName } from '../display-name'
import type { OperationResult } from '../types'

const logger = createLogger('UserUploadHandler')

/**
 * 获取跨域 URL
 * 将 preview URL 转换为实际可访问的 URL
 */
function getCrossOriginUrl(url: string): string {
  if (url && url.startsWith(import.meta.env.VITE_API_BASE_URL)) {
    try {
      const urlObj = new URL(url)
      return urlObj.pathname
    } catch (error) {
      logger.warn('Failed to parse cross-origin URL, using original:', error)
    }
  }
  return url
}

/**
 * 处理 User Upload 文件下载
 */
export async function handleUserUploadDownload(item: WorkspaceFileItem): Promise<OperationResult> {
  try {
    // 将 preview URL 转换为 download URL
    const downloadUrl = item.upload_location?.replace('preview', 'download')

    if (!downloadUrl) {
      return {
        success: false,
        message: 'No download URL available for user upload file'
      }
    }

    const url = getCrossOriginUrl(downloadUrl)

    const filename = resolveDownloadDisplayName(item)

    logger.info('Downloading user upload file:', { url, filename })

    // 使用文件下载工具函数
    const result = await downloadFileWithAuth({
      url,
      filename
    })

    if (result.success) {
      return {
        success: true,
        message: `Downloading user upload file: ${filename}`,
        data: { url }
      }
    }

    return {
      success: false,
      message: result.error || 'Download Failed'
    }
  } catch (error) {
    logger.error('Failed to download user upload file:', error)
    return {
      success: false,
      message: error instanceof Error ? error.message : 'Unknown error'
    }
  }
}
