/**
 * Onboarding API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  DEEmployeeDTO,
  DEEngMessage,
  DEOnboarding,
  JsonNode,
  ReplyString,
  ResponseBodyEmitter,
  UserDTO
} from './types'

// ==================== de-engine-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const push = async (data: DEEngMessage): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-onboarding2/api/v2/engines/push`,
    {
      method: 'POST',
      data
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

// ==================== de-onboarding-2-kafka-resource ====================

/**
 *
 * @param message (可选)
 */
export const publish = async (params?: { message: string }): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/de-onboarding-2-kafka/publish`,
    {
      method: 'POST',
      params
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
 */
export const unregister = async (): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/de-onboarding-2-kafka/unregister`,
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
 */
export const register = async (): Promise<ApiResult<ResponseBodyEmitter>> => {
  const { execute } = useAxios<ResponseBodyEmitter>(
    `/services/de-onboarding2/api/de-onboarding-2-kafka/register`,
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

// ==================== de-onboarding-resource ====================

/**
 *
 * @param id
 */
export const getDEOnboarding = async (id: string): Promise<ApiResult<DEOnboarding>> => {
  const { execute } = useAxios<DEOnboarding>(
    `/services/de-onboarding2/api/v2/onboarding/${id}`,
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
 *
 * @param id
 * @param data 请求体数据
 */
export const partialUpdateDEOnboarding = async (
  id: string,
  data: DEOnboarding
): Promise<ApiResult<DEOnboarding>> => {
  const { execute } = useAxios<DEOnboarding>(
    `/services/de-onboarding2/api/v2/onboarding/${id}`,
    {
      method: 'PUT',
      data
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
 *
 * @param id
 * @param data 请求体数据
 */
export const updateDEOnboarding = async (
  id: string,
  data: DEOnboarding
): Promise<ApiResult<DEOnboarding>> => {
  const { execute } = useAxios<DEOnboarding>(
    `/services/de-onboarding2/api/v2/onboarding/${id}`,
    {
      method: 'PATCH',
      data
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
 */
export const getAllDEOnboardings = async (): Promise<ApiResult<DEOnboarding[]>> => {
  const { execute } = useAxios<DEOnboarding[]>(
    `/services/de-onboarding2/api/v2/onboarding`,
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
 *
 * @param data 请求体数据
 */
export const Onboarding = async (data: DEEmployeeDTO): Promise<ApiResult<DEEmployeeDTO>> => {
  const { execute } = useAxios<DEEmployeeDTO>(
    `/services/de-onboarding2/api/v2/onboarding`,
    {
      method: 'POST',
      data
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
 *
 * @param data (可选) 请求体数据
 */
export const deleteDEOnboarding = async (data?: DEEmployeeDTO): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/v2/onboarding`,
    {
      method: 'DELETE',
      data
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

// ==================== de-user-resource ====================

/**
 */
export const session = async (): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-onboarding2/api/v2/users/session`,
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

// ==================== devfs-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const uploads = async (data: object): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-onboarding2/api/v2/vfs/uploads`,
    {
      method: 'POST',
      data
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
 *
 * @param data 请求体数据
 */
export const uploadsPresigned = async (data: object): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-onboarding2/api/v2/vfs/uploads/presigned`,
    {
      method: 'POST',
      data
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
 *
 * @param data 请求体数据
 */
export const upload = async (data: object): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-onboarding2/api/v2/vfs/upload`,
    {
      method: 'POST',
      data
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
 *
 * @param data 请求体数据
 */
export const uploadPresigned = async (data: object): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-onboarding2/api/v2/vfs/upload/presigned`,
    {
      method: 'POST',
      data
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
 *
 * @param temps (可选)
 */
export const temps = async (params?: { temps: string }): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/v2/vfs/temps`,
    {
      params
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
 *
 * @param objectURL (可选)
 * @param expiration (可选)
 * @param redirect (可选)
 */
export const signedURL = async (params?: {
  objectURL: string
  expiration?: string
  redirect?: boolean
}): Promise<ApiResult<ReplyString>> => {
  const { execute } = useAxios<ReplyString>(
    `/services/de-onboarding2/api/v2/vfs/signedURL`,
    {
      params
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
 *
 * @param objectURL (可选)
 * @param contentType (可选)
 * @param filename (可选)
 * @param Authorization (可选)
 */
export const export1 = async (params?: {
  objectURL: string
  contentType?: string
  filename?: string
  Authorization: string
}): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/v2/vfs/export`,
    {
      params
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
 *
 * @param objectURL (可选)
 * @param filename (可选)
 */
export const attachment = async (params?: {
  objectURL: string
  filename: string
}): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-onboarding2/api/v2/vfs/attachment`,
    {
      params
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

// ==================== public-user-resource ====================

/**
 *
 * @param page (可选) Zero-based page index (0..N)
 * @param size (可选) The size of the page to be returned
 * @param sort (可选) Sorting criteria in the format: property,(asc|desc). Default sort order is ascending. Multiple sort criteria are supported.
 */
export const getAllPublicUsers = async (params?: {
  page?: number
  size?: number
  sort?: string[]
}): Promise<ApiResult<UserDTO[]>> => {
  const { execute } = useAxios<UserDTO[]>(
    `/services/de-onboarding2/api/users`,
    {
      params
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
