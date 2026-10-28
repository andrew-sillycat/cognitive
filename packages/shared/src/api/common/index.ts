/**
 * 通用模块 - API 接口
 * VFS 文件管理系统 (跨多个微服务共享)
 *
 * 注意: VFS 接口在多个微服务中都存在相同实现
 * - /services/de-assets2/api/v2/vfs/*
 * - /services/de-career2/api/v2/vfs/*
 * - /services/de-onboarding2/api/v2/vfs/*
 * - /services/de-sysmgt2/api/v2/vfs/*
 *
 * 统一使用 de-assets2 作为主服务
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResponse, ApiResult } from '../../http/types'
import type { ReplyString } from './types'

// ==================== 文件上传 ====================

/**
 * 上传单个文件
 *
 * @param file 文件对象
 * @param profile 文件配置类型
 * @param filename 可选文件名
 *
 * @example
 * const { data } = await uploadFile(file, 'avatar', '头像.jpg')
 * console.log('文件URL:', data?.data)
 */
export const uploadFile = async (
  file: File,
  profile: string,
  filename?: string
): Promise<ApiResult<ApiResponse<string>>> => {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('profile', profile)
  if (filename) {
    formData.append('filename', filename)
  }

  const { execute } = useAxios<ApiResponse<string>>(
    '/services/de-assets2/api/v2/vfs/upload',
    {
      method: 'POST',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 批量上传文件
 *
 * @param files 文件数组
 * @param profile 文件配置类型
 *
 * @example
 * const { data } = await uploadFiles([file1, file2], 'images')
 * console.log('文件URLs:', data?.data) // ['url1', 'url2']
 */
export const uploadFiles = async (
  files: File[],
  profile: string
): Promise<ApiResult<ApiResponse<string[]>>> => {
  const formData = new FormData()
  for (const file of files) {
    formData.append('files', file)
  }
  formData.append('profile', profile)

  const { execute } = useAxios<ApiResponse<string[]>>(
    '/services/de-assets2/api/v2/vfs/uploads',
    {
      method: 'POST',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 上传单个文件 (预签名 URL)
 *
 * @param file 文件对象
 * @param profile 文件配置类型
 *
 * @example
 * const { data } = await uploadFilePresigned(file, 'documents')
 */
export const uploadFilePresigned = async (
  file: File,
  profile: string
): Promise<ApiResult<ApiResponse<string>>> => {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('profile', profile)

  const { execute } = useAxios<ApiResponse<string>>(
    '/services/de-assets2/api/v2/vfs/upload/presigned',
    {
      method: 'POST',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 批量上传文件 (预签名 URL)
 *
 * @param files 文件数组
 * @param profile 文件配置类型
 *
 * @example
 * const { data } = await uploadFilesPresigned([file1, file2], 'docs')
 */
export const uploadFilesPresigned = async (
  files: File[],
  profile: string
): Promise<ApiResult<ApiResponse<string[]>>> => {
  const formData = new FormData()
  for (const file of files) {
    formData.append('files', file)
  }
  formData.append('profile', profile)

  const { execute } = useAxios<ApiResponse<string[]>>(
    '/services/de-assets2/api/v2/vfs/uploads/presigned',
    {
      method: 'POST',
      data: formData,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== 文件下载/访问 ====================

/**
 * 获取文件预签名 URL
 *
 * @param objectURL 对象存储 URL
 * @param expiration 过期时间 (可选)
 * @param redirect 是否重定向 (默认 false)
 *
 * @example
 * const { data } = await getSignedURL('s3://bucket/file.pdf', '3600', false)
 * console.log('预签名URL:', data?.data.data)
 */
export const getSignedURL = async (
  objectURL: string,
  expiration?: string,
  redirect = false
): Promise<ApiResult<ApiResponse<ReplyString>>> => {
  const { execute } = useAxios<ApiResponse<ReplyString>>(
    '/services/de-assets2/api/v2/vfs/signedURL',
    {
      params: {
        objectURL,
        expiration,
        redirect
      }
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 导出文件
 *
 * @param objectURL 对象存储 URL
 * @param authorization 认证 Token
 * @param contentType 内容类型 (可选)
 * @param filename 文件名 (可选)
 *
 * @example
 * const { data } = await exportFile('s3://bucket/file.pdf', token, 'application/pdf', 'doc.pdf')
 */
export const exportFile = async (
  objectURL: string,
  authorization: string,
  contentType?: string,
  filename?: string
): Promise<ApiResult<ApiResponse<Blob>>> => {
  const { execute } = useAxios<ApiResponse<Blob>>(
    '/services/de-assets2/api/v2/vfs/export',
    {
      params: {
        objectURL,
        contentType,
        filename,
        Authorization: authorization
      },
      responseType: 'blob'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 下载附件
 *
 * @param objectURL 对象存储 URL
 * @param filename 文件名
 *
 * @example
 * const { data } = await downloadAttachment('s3://bucket/file.pdf', 'document.pdf')
 */
export const downloadAttachment = async (
  objectURL: string,
  filename: string
): Promise<ApiResult<ApiResponse<Blob>>> => {
  const { execute } = useAxios<ApiResponse<Blob>>(
    '/services/de-assets2/api/v2/vfs/attachment',
    {
      params: {
        objectURL,
        filename
      },
      responseType: 'blob'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}
