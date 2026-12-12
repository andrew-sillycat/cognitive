/**
 * 文件下载工具函数
 * 使用 authFetch 实现带认证的文件下载,集成 @dintal/platform 的文件系统适配器
 */

import { createLogger } from '@dintal/common'
import type { SaveFileOptions } from '@dintal/platform'
import { fileSystem } from '@dintal/platform'
import { useAuthFetch } from '../http/fetch'

const logger = createLogger('FileDownload')

/**
 * 文件下载选项
 */
export interface DownloadFileOptions extends Omit<SaveFileOptions, 'filename'> {
  /** 下载 URL */
  url: string
  /** 文件名 */
  filename: string
  /** HTTP 方法 (默认: GET) */
  method?: 'GET' | 'POST'
  /** POST 请求体数据 */
  data?: any
  /** 是否添加认证 Token (默认: true) */
  withAuth?: boolean
  /** 是否添加 X-USER-ID header (仅 space-api 需要) (默认: 自动检测 URL) */
  withUserId?: boolean
}

/**
 * 下载结果
 */
export interface DownloadResult {
  /** 是否成功 */
  success: boolean
  /** 文件 URI (Capacitor 平台返回) */
  uri?: string
  /** 错误信息 */
  error?: string
}

/**
 * 下载需要认证的文件
 *
 * 使用 VueUse useFetch 实现,自动注入认证 headers
 *
 * @example
 * ```typescript
 * import { downloadFileWithAuth } from '@dintal/shared/utils/file-download'
 *
 * // 基本用法
 * await downloadFileWithAuth({
 *   url: '/api/documents/123/download',
 *   filename: 'document.pdf'
 * })
 *
 * // POST 请求
 * await downloadFileWithAuth({
 *   url: '/api/files/export',
 *   filename: 'export.xlsx',
 *   method: 'POST',
 *   data: { format: 'xlsx' }
 * })
 *
 * // Capacitor 平台保存到指定目录
 * import { Directory } from '@capacitor/filesystem'
 * await downloadFileWithAuth({
 *   url: '/api/files/report.pdf',
 *   filename: 'report.pdf',
 *   directory: Directory.Documents
 * })
 *
 * // 不需要认证的文件
 * await downloadFileWithAuth({
 *   url: '/public/template.pdf',
 *   filename: 'template.pdf',
 *   withAuth: false
 * })
 * ```
 */
export async function downloadFileWithAuth(options: DownloadFileOptions): Promise<DownloadResult> {
  const {
    url,
    filename,
    method = 'GET',
    data,
    withAuth = true,
    withUserId,
    ...saveOptions
  } = options

  try {
    logger.info('Downloading file:', { url, method, filename })

    // 2. 使用 useAuthFetch 下载文件
    const fetchOptions: any = {
      immediate: false,
      withAuth,
      withUserId,
      method
    }

    // POST 请求添加请求体
    if (method === 'POST' && data) {
      fetchOptions.body = JSON.stringify(data)
      fetchOptions.headers = {
        'Content-Type': 'application/json'
      }
    }

    const { execute, data: responseData, error } = useAuthFetch(url, fetchOptions).blob()

    // 3. 执行请求
    await execute()

    // 4. 检查错误
    if (error.value) {
      throw new Error(error.value)
    }

    if (!responseData.value) {
      throw new Error('No response data received')
    }

    // 5. 使用文件系统适配器保存文件
    const result = await fileSystem.saveFile(responseData.value, {
      filename,
      ...saveOptions
    })

    if (result.success) {
      logger.info('File downloaded successfully:', { filename, uri: result.uri })
    } else {
      logger.error('File download failed:', result.error)
    }

    return result
  } catch (error) {
    const errorMessage = error instanceof Error ? error.message : 'Unknown error'
    logger.error('Failed to download file:', error)

    return {
      success: false,
      error: errorMessage
    }
  }
}

/**
 * 简单文件下载 (不需要认证)
 *
 * @example
 * ```typescript
 * import { downloadFile } from '@dintal/shared/utils/file-download'
 *
 * await downloadFile('/public/assets/template.pdf', 'template.pdf')
 * ```
 */
export async function downloadFile(
  url: string,
  filename: string,
  options?: Omit<SaveFileOptions, 'filename'>
): Promise<DownloadResult> {
  return downloadFileWithAuth({
    url,
    filename,
    withAuth: false,
    ...options
  })
}

/**
 * 批量下载文件
 *
 * @example
 * ```typescript
 * import { batchDownloadFiles } from '@dintal/shared/utils/file-download'
 *
 * const files = [
 *   { url: '/api/files/1', filename: 'file1.pdf' },
 *   { url: '/api/files/2', filename: 'file2.pdf' }
 * ]
 *
 * const results = await batchDownloadFiles(files)
 * ```
 */
export async function batchDownloadFiles(
  files: Array<{
    url: string
    filename: string
    options?: Omit<DownloadFileOptions, 'url' | 'filename'>
  }>
): Promise<DownloadResult[]> {
  logger.info('Batch downloading files:', files.length)

  const promises = files.map(({ url, filename, options }) =>
    downloadFileWithAuth({
      url,
      filename,
      ...options
    })
  )

  return Promise.all(promises)
}
