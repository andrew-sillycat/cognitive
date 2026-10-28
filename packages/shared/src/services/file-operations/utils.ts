/**
 * 文件操作工具函数
 */

import { createLogger } from '@dintal/common'
import type { WorkspaceFileItem } from '../../types/workspace'
import { resolveDownloadDisplayName } from './display-name'

const logger = createLogger('FileOperationUtils')

/**
 * 从 segment 提取的下载信息
 */
export type SegmentDownloadInfo = {
  url: string
  filename: string
}

/**
 * 从 WorkspaceFileItem 的 segment 中提取直接下载信息
 * 优先级: segment.download_url > segment.location > segment.url
 * 用于 agent-reference 和 agent-content 的 segment 直接下载路径
 */
export function extractSegmentDownloadInfo(item: WorkspaceFileItem): SegmentDownloadInfo | null {
  if (!item.segment || typeof item.segment !== 'object') {
    return null
  }

  const segment = item.segment

  const segmentType = segment.type

  if (typeof segmentType !== 'string' || !segmentType) {
    return null
  }

  const segmentValue = segment[segmentType]
  const segmentItem = Array.isArray(segmentValue) ? segmentValue[0] : segmentValue

  if (!segmentItem || typeof segmentItem !== 'object') {
    return null
  }

  const segmentData = segmentItem as Record<string, unknown>
  const url =
    (typeof segmentData.download_url === 'string' && segmentData.download_url) ||
    (typeof segmentData.location === 'string' && segmentData.location) ||
    (typeof segmentData.url === 'string' && segmentData.url) ||
    null

  if (!url) {
    return null
  }

  const filename =
    (typeof segmentData.file_name === 'string' && segmentData.file_name) ||
    resolveDownloadDisplayName(item)

  return {
    url,
    filename
  }
}

/**
 * 从 URL 中提取 session ID (倒数第二个路径段)
 */
export function extractSessionIdFromUrl(url: string): string | null {
  try {
    const urlObj = new URL(
      url,
      typeof window !== 'undefined' ? window.location?.origin : 'http://localhost'
    )
    const pathSegments = urlObj.pathname.split('/').filter(segment => segment.length > 0)

    if (pathSegments.length >= 2) {
      return pathSegments[pathSegments.length - 2] || null
    }
    return null
  } catch (error) {
    logger.error('Error extracting session ID from URL:', error)
    return null
  }
}

/**
 * 从 URL 生成 32 字符的 ID
 * 参考: de-training/src/utils/index.ts generateIdFromUrl
 */
export function generateIdFromUrl(url: string): string {
  const hash = url
    .split('')
    .reduce((acc, char) => ((acc << 5) - acc + char.charCodeAt(0)) & 0x7fffffff, 0)

  return hash.toString(36).padEnd(32, 'abcdefghij0123456789').slice(0, 32)
}

const DOCX_EXTENSION = '.docx'

/**
 * 确保文件名以 .docx 结尾,避免双重扩展名 (如 xxx.docx.docx)
 * 如果文件名已有其他扩展名 (如 .md),先去掉再追加 .docx
 */
export function ensureDocxFilename(filename: string): string {
  if (filename.endsWith(DOCX_EXTENSION)) {
    return filename
  }

  // 去掉已有的非 .docx 扩展名
  const dotIndex = filename.lastIndexOf('.')
  if (dotIndex > 0) {
    return `${filename.slice(0, dotIndex)}${DOCX_EXTENSION}`
  }

  return `${filename}${DOCX_EXTENSION}`
}
