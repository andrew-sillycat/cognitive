/**
 * Agent Reference 文件处理器
 * 处理 file_source 为 AGENT_REFERENCE 的文件操作
 */

import { createLogger } from '@dintal/common'
import { fileSystem } from '@dintal/platform'
import { convertMarkdownString } from '../../../api/assets'
import type { EventType, WorkspaceFileItem } from '../../../types/workspace'
import { downloadFileWithAuth } from '../../../utils/file-download'
import { resolveDownloadDisplayName } from '../display-name'
import type { OperationResult } from '../types'
import { ensureDocxFilename, extractSegmentDownloadInfo } from '../utils'

const logger = createLogger('AgentReferenceHandler')

function getReferenceSource(item: WorkspaceFileItem): 'tiptap' | 'doc-editor' {
  return item.event_type === ('out-tiptap' as EventType) ? 'tiptap' : 'doc-editor'
}

/**
 * 处理 Agent Reference 文件下载
 *
 * 注意: 此函数依赖 API 函数 convertMarkdownString
 */
export async function handleAgentReferenceDownload(
  item: WorkspaceFileItem
): Promise<OperationResult> {
  try {
    const segmentDownloadInfo = extractSegmentDownloadInfo(item)

    if (segmentDownloadInfo) {
      logger.info('Downloading agent reference file from segment', {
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

    const source = getReferenceSource(item)
    const metadata = item.resource_metadata as { doc_id?: string } | null
    const docId = metadata?.doc_id
    const docName = resolveDownloadDisplayName(item)

    if (docId) {
      logger.info('Downloading agent reference document', { docId, source, docName })

      // 调用 convertMarkdownString API 下载为 docx 格式
      const result = await convertMarkdownString(docId, {
        targetFormat: 'docx',
        source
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

        // 使用 platform 适配器保存文件
        const saveResult = await fileSystem.saveFile(blob, {
          filename: ensureDocxFilename(docName),
          mimeType: contentType
        })

        if (saveResult.success) {
          logger.info('Document downloaded successfully:', {
            docName,
            source,
            uri: saveResult.uri
          })

          return {
            success: true,
            message: 'Document downloaded successfully',
            data: { docId, docName, source, uri: saveResult.uri }
          }
        }

        return {
          success: false,
          message: saveResult.error || 'Failed to save document'
        }
      }
    }

    if (item.url) {
      const filename = resolveDownloadDisplayName(item)

      logger.info('Downloading agent reference file from item url', {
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
      message: 'No download source available for agent reference file'
    }
  } catch (error) {
    logger.error('Failed to download agent reference file:', error)
    return {
      success: false,
      message: error instanceof Error ? error.message : 'Unknown error'
    }
  }
}
