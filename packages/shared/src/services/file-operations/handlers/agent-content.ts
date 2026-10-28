/**
 * Agent Content 文件处理器
 * 处理 file_source 为 AGENT_CONTENT 的文件操作
 */

import { createLogger } from '@dintal/common'
import { fileSystem } from '@dintal/platform'
import { convertMarkdownString } from '../../../api/assets'
import type { WorkspaceFileItem } from '../../../types/workspace'
import { downloadFileWithAuth } from '../../../utils/file-download'
import { resolveDownloadDisplayName } from '../display-name'
import type { OperationResult } from '../types'
import { ensureDocxFilename, extractSegmentDownloadInfo, generateIdFromUrl } from '../utils'

const logger = createLogger('AgentContentHandler')

/**
 * 处理 Agent Content 文件下载
 *
 * 三层降级策略:
 * 1. segment 直接下载 (如果 segment 包含 download_url/location/url)
 * 2. mime_type 直接下载 / docId 转换下载
 * 3. item.url 兜底下载
 */
export async function handleAgentContentDownload(
  item: WorkspaceFileItem
): Promise<OperationResult> {
  try {
    // 优先: 从 segment 提取直接下载信息
    const segmentDownloadInfo = extractSegmentDownloadInfo(item)

    if (segmentDownloadInfo) {
      logger.info('Downloading agent content file from segment', {
        url: segmentDownloadInfo.url,
        filename: segmentDownloadInfo.filename
      })

      const result = await downloadFileWithAuth({
        url: segmentDownloadInfo.url,
        filename: segmentDownloadInfo.filename
      })

      if (result.success) {
        return {
          success: true,
          message: 'Document downloaded successfully',
          data: {
            url: segmentDownloadInfo.url,
            uri: result.uri
          }
        }
      }

      return {
        success: false,
        message: result.error || 'Download failed'
      }
    }

    // 如果有 mime_type 且有 url,直接下载文件内容
    if (item.mime_type && item.url) {
      logger.info('Downloading agent content file with mime type:', {
        url: item.url,
        mimeType: item.mime_type
      })

      const result = await downloadFileWithAuth({
        url: item.url,
        filename: resolveDownloadDisplayName(item)
      })

      if (result.success) {
        return {
          success: true,
          data: result.uri
        }
      }

      return {
        success: false,
        message: result.error || 'Download Failed'
      }
    }

    // 没有 mime_type,使用 convertMarkdownString API
    const docId = item.url ? generateIdFromUrl(item.url) : ''
    const docName = resolveDownloadDisplayName(item)

    if (docId) {
      logger.info('Downloading agent content as document:', { docId, docName })

      // 调用 convertMarkdownString API 下载为 docx 格式
      const result = await convertMarkdownString(docId, {
        targetFormat: 'docx',
        source: 'tiptap'
      })

      if (result.error) {
        logger.error('Convert markdown API error:', result.error)
        return {
          success: false,
          message: `Convert markdown failed: ${(result.error as any)?.message || 'Unknown error'}`
        }
      }

      if (result.data) {
        // 从响应 headers 获取真实的 MIME 类型
        const contentType =
          result.response?.headers?.get?.('content-type') ||
          result.response?.headers?.['content-type'] ||
          'application/vnd.openxmlformats-officedocument.wordprocessingml.document'

        // 创建 Blob 对象
        const blob =
          result.data instanceof Blob ? result.data : new Blob([result.data], { type: contentType })

        const filename = ensureDocxFilename(docName)

        // 使用 platform 适配器保存文件
        const saveResult = await fileSystem.saveFile(blob, {
          filename,
          mimeType: contentType
        })

        if (saveResult.success) {
          logger.info('Document downloaded successfully:', { docName, uri: saveResult.uri })

          return {
            success: true,
            message: 'Document downloaded successfully',
            data: { docId, docName, uri: saveResult.uri }
          }
        }

        return {
          success: false,
          message: saveResult.error || 'Failed to save document'
        }
      }
    }

    // 兜底: 使用 item.url 直接下载
    if (item.url) {
      const filename = resolveDownloadDisplayName(item)

      logger.info('Downloading agent content file from item url', {
        url: item.url,
        filename
      })

      const result = await downloadFileWithAuth({
        url: item.url,
        filename
      })

      if (result.success) {
        return {
          success: true,
          message: 'Document downloaded successfully',
          data: {
            url: item.url,
            uri: result.uri
          }
        }
      }

      return {
        success: false,
        message: result.error || 'Download failed'
      }
    }

    return {
      success: false,
      message: 'No download source available for agent content file'
    }
  } catch (error) {
    logger.error('Failed to download agent content file:', error)
    return {
      success: false,
      message: error instanceof Error ? error.message : 'Unknown error'
    }
  }
}
