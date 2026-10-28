/**
 * Career API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  DEEngMessage,
  DEHuman,
  DEHumanKnowledge,
  DEIndustry,
  DEOccupation,
  DEPosition,
  EmployeeResponse,
  JsonNode,
  PaginationDEIndustry,
  PaginationDEOccupation,
  PaginationDEPosition,
  PaginationRequest,
  ReplyString,
  UserDTO
} from './types'

// ==================== de-engine-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const push = async (data: DEEngMessage): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-career2/api/v2/engines/push`,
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

// ==================== de-human-knowledge-resource ====================

/**
 *
 * @param id
 */
export const getDEHumanKnowledge = async (id: string): Promise<ApiResult<DEHumanKnowledge>> => {
  const { execute } = useAxios<DEHumanKnowledge>(
    `/services/de-career2/api/v2/career/knowledges/${id}`,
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
export const updateDEHumanKnowledge = async (
  id: string,
  data: DEHumanKnowledge
): Promise<ApiResult<DEHumanKnowledge>> => {
  const { execute } = useAxios<DEHumanKnowledge>(
    `/services/de-career2/api/v2/career/knowledges/${id}`,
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
 */
export const deleteDEHumanKnowledge = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/knowledges/${id}`,
    {
      method: 'DELETE'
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
export const partialUpdateDEHumanKnowledge = async (
  id: string,
  data: DEHumanKnowledge
): Promise<ApiResult<DEHumanKnowledge>> => {
  const { execute } = useAxios<DEHumanKnowledge>(
    `/services/de-career2/api/v2/career/knowledges/${id}`,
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
export const getAllDEHumanKnowledges = async (): Promise<ApiResult<DEHumanKnowledge[]>> => {
  const { execute } = useAxios<DEHumanKnowledge[]>(
    `/services/de-career2/api/v2/career/knowledges`,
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
export const createDEHumanKnowledge = async (
  data: DEHumanKnowledge
): Promise<ApiResult<DEHumanKnowledge>> => {
  const { execute } = useAxios<DEHumanKnowledge>(
    `/services/de-career2/api/v2/career/knowledges`,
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
export const getDEHumanKnowledgeByHuman = async (
  data: string
): Promise<ApiResult<DEHumanKnowledge[]>> => {
  const { execute } = useAxios<DEHumanKnowledge[]>(
    `/services/de-career2/api/v2/career/knowledges/human-id`,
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
 * @param id
 */
export const deleteDEHumanKnowledgeByKnowledge = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/knowledges/knowledge/${id}`,
    {
      method: 'DELETE'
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

// ==================== de-human-resource ====================

/**
 *
 * @param id
 */
export const getDEHuman = async (id: string): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/${id}`,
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
export const partialUpdateDEHuman = async (
  id: string,
  data: DEHuman
): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/${id}`,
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
 */
export const deleteDEHuman = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/humans/${id}`,
    {
      method: 'DELETE'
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
export const updateDEHuman = async (id: string, data: DEHuman): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/${id}`,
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
 *
 * @param id
 * @param data 请求体数据
 */
export const useDEHuman_1 = async (id: string, data: DEHuman): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/use/${id}`,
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
 * @param isVisible (可选)
 */
export const personal_3 = async (
  id: string,
  params?: { isVisible?: boolean }
): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/personal/${id}`,
    {
      method: 'PUT',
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
 * @param industries (可选)
 * @param occupations (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @param deHuman (可选)
 */
export const getDEHumen = async (params?: {
  industries?: string[]
  occupations?: string[]
  keywords?: string
  offset?: number
  limit?: number
  deHuman: DEHuman
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-career2/api/v2/career/humans`,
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
export const createDEHuman = async (data: DEHuman): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans`,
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
export const getIndustriesAndOccupations = async (
  data: PaginationRequest
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-career2/api/v2/career/humans/query`,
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
export const publishDEHuman = async (data: DEHuman): Promise<ApiResult<DEHuman>> => {
  const { execute } = useAxios<DEHuman>(
    `/services/de-career2/api/v2/career/humans/publish`,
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
export const getprompts = async (
  data: PaginationRequest
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-career2/api/v2/career/humans/prompt`,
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
export const getknowledges = async (
  data: PaginationRequest
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-career2/api/v2/career/humans/knowledge`,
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
export const avatar = async (data: PaginationRequest): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-career2/api/v2/career/humans/ai/optimize/form`,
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
 * @param id
 */
export const getDatas = async (id: string): Promise<ApiResult<EmployeeResponse>> => {
  const { execute } = useAxios<EmployeeResponse>(
    `/services/de-career2/api/v2/career/humans/${id}/datas`,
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
 */
export const getMeta = async (id: string): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-career2/api/v2/career/humans/meta/${id}`,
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

// ==================== de-industry-resource ====================

/**
 *
 * @param id
 */
export const getDEIndustry = async (id: string): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries/${id}`,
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
export const updateDEIndustry = async (
  id: string,
  data: DEIndustry
): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries/${id}`,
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
 */
export const deleteDEIndustry = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/industries/${id}`,
    {
      method: 'DELETE'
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
export const useIndustry_1 = async (
  id: string,
  data: DEIndustry
): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries/use/${id}`,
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
 */
export const personal_2 = async (id: string): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries/personal/${id}`,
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
 * @param ids (可选)
 * @param catalog (可选)
 * @param status (可选)
 * @param owner (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const searchDEIndustries = async (params?: {
  ids?: string[]
  catalog?: string
  status?: string
  owner?: string
  keywords?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEIndustry>> => {
  const { execute } = useAxios<PaginationDEIndustry>(
    `/services/de-career2/api/v2/career/industries`,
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
export const createDEIndustry = async (data: DEIndustry): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries`,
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
export const deleteDEIndustries = async (data?: string[]): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/industries`,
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

/**
 *
 * @param data 请求体数据
 */
export const publishDEIndustry = async (data: DEIndustry): Promise<ApiResult<DEIndustry>> => {
  const { execute } = useAxios<DEIndustry>(
    `/services/de-career2/api/v2/career/industries/publish`,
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

// ==================== de-occupation-resource ====================

/**
 *
 * @param id
 */
export const getDEOccupation = async (id: string): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations/${id}`,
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
export const updateDEOccupation = async (
  id: string,
  data: DEOccupation
): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations/${id}`,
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
 */
export const deleteDEOccupation = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/occupations/${id}`,
    {
      method: 'DELETE'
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
export const useDEHuman = async (
  id: string,
  data: DEOccupation
): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations/use/${id}`,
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
 */
export const personal_1 = async (id: string): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations/personal/${id}`,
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
 * @param ids (可选)
 * @param industry (可选)
 * @param catalog (可选)
 * @param status (可选)
 * @param owner (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const searchDEOccupations = async (params?: {
  ids?: string[]
  industry?: string
  catalog?: string
  status?: string
  owner?: string
  keywords?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEOccupation>> => {
  const { execute } = useAxios<PaginationDEOccupation>(
    `/services/de-career2/api/v2/career/occupations`,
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
export const createDEOccupation = async (data: DEOccupation): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations`,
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
export const publishDEOccupation = async (data: DEOccupation): Promise<ApiResult<DEOccupation>> => {
  const { execute } = useAxios<DEOccupation>(
    `/services/de-career2/api/v2/career/occupations/publish`,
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

// ==================== de-position-resource ====================

/**
 *
 * @param id
 */
export const getDEPosition = async (id: string): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions/${id}`,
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
export const updateDEPosition = async (
  id: string,
  data: DEPosition
): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions/${id}`,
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
 */
export const deleteDEPosition = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/positions/${id}`,
    {
      method: 'DELETE'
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
export const useIndustry = async (id: string, data: DEPosition): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions/use/${id}`,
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
 * @param level (可选)
 * @param career (可选)
 * @param prompt (可选)
 * @param source (可选)
 */
export const addPromptRelation = async (params?: {
  level: string
  career: string
  prompt: string
  source: string
}): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-career2/api/v2/career/positions/prompt`,
    {
      method: 'PUT',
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
 * @param id
 * @param isVisible (可选)
 */
export const personal = async (
  id: string,
  params?: { isVisible?: boolean }
): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions/personal/${id}`,
    {
      method: 'PUT',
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
 * @param ids (可选)
 * @param industry (可选)
 * @param catalog (可选)
 * @param status (可选)
 * @param owner (可选)
 * @param department (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const searchDEPositions = async (params?: {
  ids?: string[]
  industry?: string
  catalog?: string
  status?: string
  owner?: string
  department?: string
  keywords?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEPosition>> => {
  const { execute } = useAxios<PaginationDEPosition>(
    `/services/de-career2/api/v2/career/positions`,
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
export const createDEPosition = async (data: DEPosition): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions`,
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
export const publishDEPosition = async (data: DEPosition): Promise<ApiResult<DEPosition>> => {
  const { execute } = useAxios<DEPosition>(
    `/services/de-career2/api/v2/career/positions/publish`,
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
  const { execute } = useAxios<object>(`/services/de-career2/api/v2/users/session`, httpInstance, {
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
    `/services/de-career2/api/v2/vfs/uploads`,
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
    `/services/de-career2/api/v2/vfs/uploads/presigned`,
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
    `/services/de-career2/api/v2/vfs/upload`,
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
    `/services/de-career2/api/v2/vfs/upload/presigned`,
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
    `/services/de-career2/api/v2/vfs/temps`,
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
    `/services/de-career2/api/v2/vfs/signedURL`,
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
    `/services/de-career2/api/v2/vfs/export`,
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
    `/services/de-career2/api/v2/vfs/attachment`,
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
    `/services/de-career2/api/users`,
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
