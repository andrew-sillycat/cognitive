/**
 * System Management API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  DECompany,
  DEEngMessage,
  DETenant,
  DeDataDict,
  FutianAuthResponseDTO,
  JsonNode,
  KeycloakOrganizationDTO,
  PaginationDECompany,
  PaginationDETenant,
  PaginationRequest,
  ReplyString,
  ResetPasswordRequestDTO,
  UpdateUserProfilePayloadDTO,
  UserInfo,
  UserProfileResponseDTO
} from './types'

// ==================== Organization Management ====================

/**
 * Retrieves all organizations from Keycloak
 */
export const getAllOrganizations = async (): Promise<ApiResult<KeycloakOrganizationDTO[]>> => {
  const { execute } = useAxios<KeycloakOrganizationDTO[]>(
    `/services/de-sysmgt2/api/v2/organizations`,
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

// ==================== User Profile Management ====================

/**
 * Resets the password for a specific user (Admin only)
 *
 * @param data 请求体数据
 */
export const resetUserPassword = async (
  data: ResetPasswordRequestDTO
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-sysmgt2/api/v2/user-profile/reset-password`,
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
 * Retrieves the profile of the currently authenticated user
 */
export const getCurrentUserProfile = async (): Promise<ApiResult<UserProfileResponseDTO>> => {
  const { execute } = useAxios<UserProfileResponseDTO>(
    `/services/de-sysmgt2/api/v2/user-profile/current`,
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
 * Updates the profile of the currently authenticated user
 *
 * @param data 请求体数据
 */
export const updateCurrentUserProfile = async (
  data: UpdateUserProfilePayloadDTO
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-sysmgt2/api/v2/user-profile/current`,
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
 * Retrieves the profile of the user
 *
 * @param id
 */
export const getUserProfile = async (id: string): Promise<ApiResult<UserProfileResponseDTO>> => {
  const { execute } = useAxios<UserProfileResponseDTO>(
    `/services/de-sysmgt2/api/v2/user-profile/id/${id}`,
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

// ==================== de-company-resource ====================

/**
 *
 * @param id
 */
export const getDECompany = async (id: string): Promise<ApiResult<DECompany>> => {
  const { execute } = useAxios<DECompany>(
    `/services/de-sysmgt2/api/v2/company/${id}`,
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
export const updateDECompany = async (
  id: string,
  data: DECompany
): Promise<ApiResult<DECompany>> => {
  const { execute } = useAxios<DECompany>(
    `/services/de-sysmgt2/api/v2/company/${id}`,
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
 * @param ids (可选)
 * @param ownerId (可选)
 * @param contactName (可选)
 * @param contactPhone (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const searchDECompany = async (params?: {
  ids?: string[]
  ownerId?: string
  contactName?: string
  contactPhone?: string
  keywords?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDECompany>> => {
  const { execute } = useAxios<PaginationDECompany>(
    `/services/de-sysmgt2/api/v2/company`,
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
 * @param data 请求体数据
 */
export const createDECompany = async (data: DECompany): Promise<ApiResult<DECompany>> => {
  const { execute } = useAxios<DECompany>(
    `/services/de-sysmgt2/api/v2/company`,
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

// ==================== de-data-dict-resource ====================

/**
 *
 * @param code (可选)
 */
export const findByCode = async (params?: { code: string }): Promise<ApiResult<DeDataDict[]>> => {
  const { execute } = useAxios<DeDataDict[]>(
    `/services/de-sysmgt2/api/v2/datadict/findByCode`,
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

// ==================== de-engine-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const push = async (data: DEEngMessage): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/engines/push`,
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

// ==================== de-industry-catalog-resource ====================

/**
 */
export const getAllDEIndustryCatalogs = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/industries`,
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
export const updateDEIndustryCatalog = async (data: JsonNode): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/industries`,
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
 * @param data 请求体数据
 */
export const savePdf_1 = async (data: object): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-sysmgt2/api/v2/catalogs/industries/upload`,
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
 */
export const makeData_1 = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/industries/makeData`,
    {
      method: 'PUT'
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

// ==================== de-keycloak-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const callback = async (data: JsonNode): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-sysmgt2/api/v2/keycloak/callback`,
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

// ==================== de-occupation-catalog-resource ====================

/**
 */
export const getAllDEOccupationCatalogs = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/occupations`,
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
export const updateDEOccupationCatalog = async (data: JsonNode): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/occupations`,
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
 * @param data 请求体数据
 */
export const savePdf = async (data: object): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-sysmgt2/api/v2/catalogs/occupations/upload`,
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
 */
export const makeData = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-sysmgt2/api/v2/catalogs/occupations/makeData`,
    {
      method: 'PUT'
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

// ==================== de-tenant-resource ====================

/**
 *
 * @param id
 */
export const getDETenant = async (id: string): Promise<ApiResult<DETenant>> => {
  const { execute } = useAxios<DETenant>(`/services/de-sysmgt2/api/v2/tenant/${id}`, httpInstance, {
    immediate: false
  })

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
export const updateDETenant = async (id: string, data: DETenant): Promise<ApiResult<DETenant>> => {
  const { execute } = useAxios<DETenant>(
    `/services/de-sysmgt2/api/v2/tenant/${id}`,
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
 * @param ids (可选)
 * @param name (可选)
 * @param status (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const searchDETenant = async (params?: {
  ids?: string[]
  name?: string
  status?: string
  keywords?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDETenant>> => {
  const { execute } = useAxios<PaginationDETenant>(
    `/services/de-sysmgt2/api/v2/tenant`,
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
 * @param data 请求体数据
 */
export const createDETenant = async (data: DETenant): Promise<ApiResult<DETenant>> => {
  const { execute } = useAxios<DETenant>(
    `/services/de-sysmgt2/api/v2/tenant`,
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

// ==================== de-user-resource ====================

/**
 */
export const session = async (): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(`/services/de-sysmgt2/api/v2/users/session`, httpInstance, {
    immediate: false
  })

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
    `/services/de-sysmgt2/api/v2/vfs/uploads`,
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
    `/services/de-sysmgt2/api/v2/vfs/uploads/presigned`,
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
    `/services/de-sysmgt2/api/v2/vfs/upload`,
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
    `/services/de-sysmgt2/api/v2/vfs/upload/presigned`,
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
    `/services/de-sysmgt2/api/v2/vfs/temps`,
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
    `/services/de-sysmgt2/api/v2/vfs/signedURL`,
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
    `/services/de-sysmgt2/api/v2/vfs/export`,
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
    `/services/de-sysmgt2/api/v2/vfs/attachment`,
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

// ==================== futian-auth-resource ====================

/**
 *
 * @param code (可选)
 */
export const authenticate = async (params?: { code: string }): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-sysmgt2/api/v2/futian/authenticate`,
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
 *
 * @param code (可选)
 */
export const auth = async (params?: {
  code: string
}): Promise<ApiResult<FutianAuthResponseDTO>> => {
  const { execute } = useAxios<FutianAuthResponseDTO>(
    `/services/de-sysmgt2/api/v2/futian/auth`,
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

// ==================== futian-department-sync-resource ====================

/**
 */
export const syncDepartments = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/sync-departments`,
    {
      method: 'POST'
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
export const getDepartmentsByNames = async (
  data: string[]
): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-sysmgt2/api/v2/futian/departments/query-by-names`,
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
 * @param taskId
 */
export const getDepartmentSyncTaskStatus = async (
  taskId: string
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/department-sync-tasks/${taskId}`,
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
export const getDepartmentSyncStatus = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/department-sync-status`,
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

// ==================== futian-user-sync-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const getUsersByNames = async (
  data: string[]
): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-sysmgt2/api/v2/futian/users/query-by-names`,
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
 * @param type (可选)
 */
export const syncUsers = async (params?: {
  type?: number
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/sync-users`,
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
 *
 * @param taskId
 */
export const getSyncTaskStatus = async (
  taskId: string
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/sync-tasks/${taskId}`,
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
export const getSyncStatus = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/futian/sync-status`,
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
 */
export const userSync = async (): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-sysmgt2/api/v2/users/sync`,
    {
      method: 'PUT'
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
export const getUserId = async (
  data: PaginationRequest
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-sysmgt2/api/v2/users`,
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
 * @param kk
 */
export const user = async (kk: string): Promise<ApiResult<UserInfo>> => {
  const { execute } = useAxios<UserInfo>(`/services/de-sysmgt2/api/v2/users/${kk}`, httpInstance, {
    immediate: false
  })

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
 * @param accounts
 */
export const names = async (accounts: string): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-sysmgt2/api/v2/users/names/${accounts}`,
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
