/**
 * URL → ID 生成工具
 *
 * 用于 out-canvas-text 类型:
 * - 后端只返回 URL
 * - 前端需要生成稳定的 32 字符 ID
 * - 用于 de-doc-editor 的文档标识
 */

import { createLogger } from '@dintal/common'

const logger = createLogger('UrlToId')

/**
 * 从 URL 生成稳定的 32 字符 ID
 *
 * 算法:
 * 1. 字符串哈希 → 32 位整数
 * 2. 转换为 36 进制
 * 3. 补齐 32 位
 *
 * @param url - 文件 URL
 * @returns 32 字符 ID
 * @example
 * ```typescript
 * generateIdFromUrl('/workspace-files/123/doc.md')
 * // → 'p4f2j9a8b1c3d5e7f9g2h4i6j8k0l2m4'
 * ```
 */
export function generateIdFromUrl(url: string): string {
  if (!url) {
    logger.warn('Empty URL provided to generateIdFromUrl')
    return ''
  }

  try {
    // 1. 字符串哈希 (32 位整数)
    const hash = url
      .split('')
      .reduce((acc, char) => ((acc << 5) - acc + char.charCodeAt(0)) & 0x7fffffff, 0)

    // 2. 转换为 36 进制,补齐 32 位
    const id = hash.toString(36).padEnd(32, 'abcdefghij0123456789').slice(0, 32)

    logger.debug('Generated ID from URL', { url, id })
    return id
  } catch (error) {
    logger.error('Failed to generate ID from URL', { url, error })
    return ''
  }
}

/**
 * 验证 ID 格式
 * @param id - 待验证的 ID
 * @returns 是否为合法的 32 字符 ID
 */
export function isValidDocumentId(id: string): boolean {
  return /^[0-9a-z]{32}$/.test(id)
}
