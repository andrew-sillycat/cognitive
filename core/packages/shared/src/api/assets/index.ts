/**
 * Assets API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  CopyFlowPayload,
  DECanvasCard,
  DEDocumentSplitPreviewPayload,
  DEEmployeeDTO,
  DEEngMessage,
  DEFile,
  DEHumanDTO,
  DEKnowledge,
  DEKnowledgeSimilarPayload,
  DEKWDocument,
  DEKWDSegment,
  DEKWRelation,
  DEMCPServer,
  DEMCPServerReply,
  DENodFlow,
  DENodModule,
  DESandbox,
  DESegmentQueryPayload,
  DESkillMCPSchema,
  DETiptapDocument,
  DETiptapDocumentDTO,
  DETiptapDocumentListPayload,
  DETiptapDocumentSearchRequest,
  DEToolDTO,
  EmployeeResponse,
  JsonNode,
  Operation,
  PaginationDEKnowledge,
  PaginationDEKWDocument,
  PaginationDEKWDSegment,
  PaginationDEMCPServerReply,
  PaginationDETiptapDocument,
  PaginationObject,
  PaginationRequest,
  ReplyBaseListString,
  ReplyDENodFlow,
  ReplyDENodModule,
  ReplyMapStringObject,
  ReplyString,
  Sortable,
  SplitPayload,
  StreamingResponseBody,
  SyncKnowledgePayload,
  ToolAndFlowRequest,
  UKWDSplitSegments,
  UserDTO
} from './types'

// ==================== de-engine-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const push = async (data: DEEngMessage): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-assets2/api/v2/engines/push`,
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

// ==================== de-knowledge-resource ====================

/**
 *
 * @param id
 */
export const getDEKnowledge = async (id: string): Promise<ApiResult<DEKnowledge>> => {
  const { execute } = useAxios<DEKnowledge>(
    `/services/de-assets2/api/v2/assets/knowledge/${id}`,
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
export const updateDEKnowledge = async (
  id: string,
  data: DEKnowledge
): Promise<ApiResult<DEKnowledge>> => {
  const { execute } = useAxios<DEKnowledge>(
    `/services/de-assets2/api/v2/assets/knowledge/${id}`,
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
export const deleteDEKnowledge = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/knowledge/${id}`,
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
 * @param data 请求体数据
 */
export const addRelation = async (data: DEKWRelation): Promise<ApiResult<DEKWRelation>> => {
  const { execute } = useAxios<DEKWRelation>(
    `/services/de-assets2/api/v2/assets/knowledge/relation`,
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
 * @param knowledge (可选)
 * @param level (可选)
 * @param career (可选)
 */
export const deleteRelation = async (params?: {
  knowledge?: string
  level?: string
  career?: string
}): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/assets/knowledge/relation`,
    {
      method: 'DELETE',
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
export const storeRelations = async (data: DEKWRelation[]): Promise<ApiResult<DEKWRelation[]>> => {
  const { execute } = useAxios<DEKWRelation[]>(
    `/services/de-assets2/api/v2/assets/knowledge/relation/used`,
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
export const getHumanDatas = async (data: DEHumanDTO): Promise<ApiResult<EmployeeResponse>> => {
  const { execute } = useAxios<EmployeeResponse>(
    `/services/de-assets2/api/v2/assets/knowledge/human`,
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
export const getEmployeeDatas = async (
  data: DEEmployeeDTO
): Promise<ApiResult<EmployeeResponse>> => {
  const { execute } = useAxios<EmployeeResponse>(
    `/services/de-assets2/api/v2/assets/knowledge/employee`,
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
 * @param career
 */
export const getKnowledgeUsage = async (
  career: string
): Promise<ApiResult<Record<string, string[]>>> => {
  const { execute } = useAxios<Record<string, string[]>>(
    `/services/de-assets2/api/v2/assets/knowledge/careers/${career}/usage`,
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
 * @param career
 * @param data 请求体数据
 */
export const updateKnowledgeUsage = async (
  career: string,
  data: Record<string, string[]>
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/knowledge/careers/${career}/usage`,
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
 * @param user (可选)
 * @param status (可选)
 * @param keywords (可选)
 * @param used (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getAllDEKnowledges = async (params?: {
  level?: string
  career?: string
  user?: string
  status?: string
  keywords?: string
  used?: number
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEKnowledge>> => {
  const { execute } = useAxios<PaginationDEKnowledge>(
    `/services/de-assets2/api/v2/assets/knowledge`,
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
export const createDEKnowledge = async (data: DEKnowledge): Promise<ApiResult<DEKnowledge>> => {
  const { execute } = useAxios<DEKnowledge>(
    `/services/de-assets2/api/v2/assets/knowledge`,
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
export const syncCreate = async (
  data: SyncKnowledgePayload
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/assets/knowledge/sync`,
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
export const queryDEKnowledge1 = async (
  data: DEKnowledgeSimilarPayload
): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/knowledge/similar`,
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
 * @param level (可选)
 * @param career (可选)
 * @param createdBy (可选)
 */
export const queryDEKWRelation = async (params?: {
  level: string
  career: string
  createdBy: string
}): Promise<ApiResult<DEKWRelation[]>> => {
  const { execute } = useAxios<DEKWRelation[]>(
    `/services/de-assets2/api/v2/assets/knowledge/relation/query`,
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
 * @param level (可选)
 * @param career (可选)
 * @param createdBy (可选)
 */
export const queryDEKnowledge = async (params?: {
  level: string
  career: string
  createdBy: string
}): Promise<ApiResult<DEKnowledge[]>> => {
  const { execute } = useAxios<DEKnowledge[]>(
    `/services/de-assets2/api/v2/assets/knowledge/query`,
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
 * @param level (可选)
 * @param oldCareer (可选)
 * @param newCareer (可选)
 */
export const personalDEKnowledge = async (params?: {
  level: string
  oldCareer: string
  newCareer: string
}): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/knowledge/personal`,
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

// ==================== de-nod-flow-resource ====================

/**
 *
 * @param level
 * @param owner
 * @param id
 * @param data 请求体数据
 */
export const partialUpdateDENodFlow = async (
  level: string,
  owner: string,
  id: string,
  data: DENodFlow
): Promise<ApiResult<DENodFlow>> => {
  const { execute } = useAxios<DENodFlow>(
    `/services/de-assets2/api/v2/assets/flows/${level}/${owner}/${id}`,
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
 * @param level
 * @param owner
 * @param id
 */
export const deleteDENodFlow = async (
  level: string,
  owner: string,
  id: string
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/flows/${level}/${owner}/${id}`,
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
 * @param nodes (可选)
 * @param deNodFlow (可选)
 */
export const queryFlowPrompt = async (params?: {
  nodes?: string[]
  deNodFlow: DENodFlow
}): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/assets/flows/prompts`,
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
export const updateFlowNodes = async (data: JsonNode): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/assets/flows/prompts`,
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
 * @param owner (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @param view (可选)
 */
export const queryDENodFlows_1 = async (params?: {
  level?: string
  owner?: string
  keywords?: string
  offset?: number
  limit?: number
  view?: string
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/assets/flows`,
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
export const createDENodFlow = async (data: DENodFlow): Promise<ApiResult<DENodFlow>> => {
  const { execute } = useAxios<DENodFlow>(
    `/services/de-assets2/api/v2/assets/flows`,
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
export const createDENodFlow_1 = async (
  data: ToolAndFlowRequest
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/assets/flows/tool`,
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
export const queryDENodFlows = async (data: DENodFlow): Promise<ApiResult<DENodFlow[]>> => {
  const { execute } = useAxios<DENodFlow[]>(
    `/services/de-assets2/api/v2/assets/flows/query`,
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
export const list = async (data: PaginationRequest): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/assets/flows/nodes`,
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
export const nodes5 = async (data: DENodFlow): Promise<ApiResult<DENodFlow>> => {
  const { execute } = useAxios<DENodFlow>(
    `/services/de-assets2/api/v2/assets/flows/nodes`,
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
 * @param data 请求体数据
 */
export const nodes4 = async (data: DENodFlow): Promise<ApiResult<ReplyDENodFlow>> => {
  const { execute } = useAxios<ReplyDENodFlow>(
    `/services/de-assets2/api/v2/assets/flows/nodes/reload`,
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
export const copy = async (data: CopyFlowPayload): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/flows/copy`,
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
export const copy2meta = async (data: CopyFlowPayload): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/flows/copy2meta`,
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
export const copy2employee = async (data: CopyFlowPayload): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/flows/copy2employee`,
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
export const getDENodFlow = async (id: string): Promise<ApiResult<DENodFlow>> => {
  const { execute } = useAxios<DENodFlow>(
    `/services/de-assets2/api/v2/assets/flows/${id}`,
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
export const updateDENodFlow = async (
  id: string,
  data: DENodFlow
): Promise<ApiResult<DENodFlow>> => {
  const { execute } = useAxios<DENodFlow>(
    `/services/de-assets2/api/v2/assets/flows/${id}`,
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
 * @param level
 * @param owner
 */
export const getMCPSchema = async (
  level: string,
  owner: string
): Promise<ApiResult<DESkillMCPSchema[]>> => {
  const { execute } = useAxios<DESkillMCPSchema[]>(
    `/services/de-assets2/api/v2/assets/flows/mcp/schema/${level}/${owner}`,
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
 * @param level
 * @param owner
 */
export const getOwnerFlow = async (
  level: string,
  owner: string
): Promise<ApiResult<DENodFlow[]>> => {
  const { execute } = useAxios<DENodFlow[]>(
    `/services/de-assets2/api/v2/assets/flows/level/${level}/owner/${owner}`,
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
 * @param level
 * @param owner
 */
export const deleteOwnerFlow = async (level: string, owner: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/flows/level/${level}/owner/${owner}`,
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

// ==================== de-nod-module-resource ====================

/**
 *
 * @param id
 */
export const getDENodModule = async (id: string): Promise<ApiResult<DENodModule>> => {
  const { execute } = useAxios<DENodModule>(
    `/services/de-assets2/api/v2/assets/modules/${id}`,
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
export const partialUpdateDENodModule = async (
  id: string,
  data: DENodModule
): Promise<ApiResult<DENodModule>> => {
  const { execute } = useAxios<DENodModule>(
    `/services/de-assets2/api/v2/assets/modules/${id}`,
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
export const deleteDENodModule = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/modules/${id}`,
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
export const updateDENodModule = async (
  id: string,
  data: DENodModule
): Promise<ApiResult<DENodModule>> => {
  const { execute } = useAxios<DENodModule>(
    `/services/de-assets2/api/v2/assets/modules/${id}`,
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
 * @param data 请求体数据
 */
export const modules = async (
  data: Record<string, object>
): Promise<ApiResult<ReplyMapStringObject>> => {
  const { execute } = useAxios<ReplyMapStringObject>(
    `/services/de-assets2/api/v2/assets/modules/publish`,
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
export const modules_1 = async (data: DENodModule): Promise<ApiResult<ReplyDENodModule>> => {
  const { execute } = useAxios<ReplyDENodModule>(
    `/services/de-assets2/api/v2/assets/modules/module`,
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
export const getAllDENodModules = async (): Promise<ApiResult<DENodModule[]>> => {
  const { execute } = useAxios<DENodModule[]>(
    `/services/de-assets2/api/v2/assets/modules`,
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
export const uploadZipFile = async (data: ToolAndFlowRequest): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/assets/modules`,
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
 */
export const personalCatalogues = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-assets2/api/v2/assets/modules/personal/catalogue`,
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
export const catalogues = async (): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-assets2/api/v2/assets/modules/catalogue`,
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

// ==================== de-sandbox-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const store = async (data: DESandbox): Promise<ApiResult<DESandbox>> => {
  const { execute } = useAxios<DESandbox>(
    `/services/de-assets2/api/v2/sandbox`,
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
export const getSandbox = async (id: string): Promise<ApiResult<DESandbox>> => {
  const { execute } = useAxios<DESandbox>(
    `/services/de-assets2/api/v2/sandbox/${id}`,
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
 * @param templateId (可选)
 * @param metadataKey (可选)
 */
export const getLatest = async (params?: {
  templateId: string
  metadataKey: string
}): Promise<ApiResult<DESandbox>> => {
  const { execute } = useAxios<DESandbox>(
    `/services/de-assets2/api/v2/sandbox/latest`,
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

// ==================== de-tiptap-resource ====================

/**
 *
 * @param data 请求体数据
 * @deprecated 此 API 已废弃
 */
export const jsonToFlowchart = async (data: object): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/tiptap/json-to-flowchart`,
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
 * @deprecated 此 API 已废弃
 */
export const createDocument = async (
  data: DETiptapDocument
): Promise<ApiResult<DETiptapDocument>> => {
  const { execute } = useAxios<DETiptapDocument>(
    `/services/de-assets2/api/v2/assets/tiptap/documents`,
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
 * @deprecated 此 API 已废弃
 */
export const updateDocument = async (
  data: DETiptapDocument
): Promise<ApiResult<DETiptapDocument>> => {
  const { execute } = useAxios<DETiptapDocument>(
    `/services/de-assets2/api/v2/assets/tiptap/documents`,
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
 * @param convId
 * @param data 请求体数据
 * @deprecated 此 API 已废弃
 */
export const syncToConv = async (
  convId: string,
  data: DETiptapDocument
): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/sync/${convId}`,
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
 * @param action
 * @deprecated 此 API 已废弃
 */
export const softDeleteDocument = async (
  id: string,
  action: string
): Promise<ApiResult<number>> => {
  const { execute } = useAxios<number>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/soft/${id}/${action}`,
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
 * @deprecated 此 API 已废弃
 */
export const searchDocuments = async (
  data: DETiptapDocumentSearchRequest
): Promise<ApiResult<StreamingResponseBody>> => {
  const { execute } = useAxios<StreamingResponseBody>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/search`,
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
 * @deprecated 此 API 已废弃
 */
export const listDocuments = async (
  data: DETiptapDocumentListPayload
): Promise<ApiResult<PaginationDETiptapDocument>> => {
  const { execute } = useAxios<PaginationDETiptapDocument>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/list`,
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
 * @param withoutContent (可选)
 * @deprecated 此 API 已废弃
 */
export const getDocument = async (
  id: string,
  params?: { withoutContent?: boolean }
): Promise<ApiResult<DETiptapDocument>> => {
  const { execute } = useAxios<DETiptapDocument>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/${id}`,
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
 * @param id
 * @deprecated 此 API 已废弃
 */
export const deleteDocument = async (id: string): Promise<ApiResult<number>> => {
  const { execute } = useAxios<number>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/${id}`,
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
 * @param format
 * @deprecated 此 API 已废弃
 */
export const exportDocument = async (id: string, format: string): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/${id}/export/${format}`,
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
 * @param docId
 * @deprecated 此 API 已废弃
 */
export const getMarkdownWithChildren = async (docId: string): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/markdown/${docId}`,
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
 * @deprecated 此 API 已废弃
 */
export const getDocumentChildren = async (id: string): Promise<ApiResult<DETiptapDocumentDTO>> => {
  const { execute } = useAxios<DETiptapDocumentDTO>(
    `/services/de-assets2/api/v2/assets/tiptap/documents/children/${id}`,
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

// ==================== de-tool-resource ====================

/**
 *
 * @param id
 */
export const getDETool = async (id: string): Promise<ApiResult<DEToolDTO>> => {
  const { execute } = useAxios<DEToolDTO>(`/services/de-assets2/api/v2/tools/${id}`, httpInstance, {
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
export const partialUpdateDETool = async (
  id: string,
  data: DEToolDTO
): Promise<ApiResult<DEToolDTO>> => {
  const { execute } = useAxios<DEToolDTO>(
    `/services/de-assets2/api/v2/tools/${id}`,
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
export const deleteDETool = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/tools/${id}`,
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
export const updateDETool = async (id: string, data: DEToolDTO): Promise<ApiResult<DEToolDTO>> => {
  const { execute } = useAxios<DEToolDTO>(
    `/services/de-assets2/api/v2/tools/${id}`,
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
 * @param data 请求体数据
 */
export const createDETool = async (data: DEToolDTO): Promise<ApiResult<DEToolDTO>> => {
  const { execute } = useAxios<DEToolDTO>(
    `/services/de-assets2/api/v2/tools/publish`,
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
export const operationServer = async (data: Operation): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/tools/operation`,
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
 * @param account (可选)
 * @param status (可选)
 * @param visibility (可选)
 * @param keywords (可选)
 * @param limit (可选)
 * @param offset (可选)
 */
export const getAllDETools = async (params?: {
  account?: string
  status?: string
  visibility?: string
  keywords?: string
  limit?: number
  offset?: number
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/tools`,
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
 * @param category (可选)
 * @param visibility (可选)
 */
export const getCategory = async (params?: {
  category?: string
  visibility?: string
}): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-assets2/api/v2/tools/categories`,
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

// ==================== de-user-resource ====================

/**
 */
export const session = async (): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(`/services/de-assets2/api/v2/users/session`, httpInstance, {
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

// ==================== dekw-document-resource ====================

/**
 *
 * @param level (可选)
 * @param owner (可选)
 * @param knowledge (可选)
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @param orders (可选)
 * @param countable (可选)
 * @deprecated 此 API 已废弃
 */
export const getAllDEKWDocuments = async (params?: {
  level?: string
  owner?: string
  knowledge?: string
  keywords?: string
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
}): Promise<ApiResult<PaginationDEKWDocument>> => {
  const { execute } = useAxios<PaginationDEKWDocument>(
    `/services/de-assets2/api/v2/assets/knowledge/docs`,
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
 * @deprecated 此 API 已废弃
 */
export const createDocuments = async (data: DEKWDocument[]): Promise<ApiResult<DEKWDocument[]>> => {
  const { execute } = useAxios<DEKWDocument[]>(
    `/services/de-assets2/api/v2/assets/knowledge/docs`,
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
 * @deprecated 此 API 已废弃
 */
export const getDEKWDocument = async (id: string): Promise<ApiResult<DEKWDocument>> => {
  const { execute } = useAxios<DEKWDocument>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/${id}`,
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
 * @deprecated 此 API 已废弃
 */
export const updateDEKWDocument = async (
  id: string,
  data: DEKWDocument
): Promise<ApiResult<DEKWDocument>> => {
  const { execute } = useAxios<DEKWDocument>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/${id}`,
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
 * @deprecated 此 API 已废弃
 */
export const deleteDEKWDocument = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/${id}`,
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
 * @deprecated 此 API 已废弃
 */
export const partialUpdateDEKWDocument = async (
  id: string,
  data: DEKWDocument
): Promise<ApiResult<DEKWDocument>> => {
  const { execute } = useAxios<DEKWDocument>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/${id}`,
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
 * @param data 请求体数据
 * @deprecated 此 API 已废弃
 */
export const preview = async (data: SplitPayload): Promise<ApiResult<UKWDSplitSegments>> => {
  const { execute } = useAxios<UKWDSplitSegments>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/segment/splits`,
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
 * @deprecated 此 API 已废弃
 */
export const preview_1 = async (
  data: DEDocumentSplitPreviewPayload
): Promise<ApiResult<DEKWDSegment[]>> => {
  const { execute } = useAxios<DEKWDSegment[]>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/segment/splits/preview`,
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
 * @deprecated 此 API 已废弃
 */
export const queryDEKWDocument = async (data: string): Promise<ApiResult<DEKWDocument[]>> => {
  const { execute } = useAxios<DEKWDocument[]>(
    `/services/de-assets2/api/v2/assets/knowledge/docs/query`,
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

// ==================== dekwd-segment-resource ====================

/**
 *
 * @param knowledge
 * @param data 请求体数据
 * @deprecated 此 API 已废弃
 */
export const updateDEKWDSegment = async (
  knowledge: string,
  data: DEKWDSegment[]
): Promise<ApiResult<DEKWDSegment[]>> => {
  const { execute } = useAxios<DEKWDSegment[]>(
    `/services/de-assets2/api/v2/assets/segment/${knowledge}`,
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
 * @deprecated 此 API 已废弃
 */
export const getAllDEKWDSegments = async (
  data: DESegmentQueryPayload
): Promise<ApiResult<PaginationDEKWDSegment>> => {
  const { execute } = useAxios<PaginationDEKWDSegment>(
    `/services/de-assets2/api/v2/assets/segment`,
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
 * @param knowledge (可选)
 * @param document (可选)
 * @param query (可选)
 * @param k (可选)
 * @deprecated 此 API 已废弃
 */
export const similarVector = async (params?: {
  knowledge?: string
  document?: string
  query?: string
  k?: number
}): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/assets/segment/vectors`,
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
 * @param knowledge
 * @param ids
 * @deprecated 此 API 已废弃
 */
export const deleteDEKWDSegment = async (
  knowledge: string,
  ids: string
): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-assets2/api/v2/assets/segment/${knowledge}/${ids}`,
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

// ==================== demcp-resource ====================

/**
 *
 * @param keywords (可选)
 * @param category (可选)
 * @param visibility (可选)
 * @param status (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @param withConfig (可选)
 * @param withDefaulted (可选)
 */
export const getServers = async (params?: {
  keywords?: string
  category?: string
  visibility?: string
  status?: string
  offset?: number
  limit?: number
  withConfig?: boolean
  withDefaulted?: boolean
}): Promise<ApiResult<PaginationDEMCPServerReply>> => {
  const { execute } = useAxios<PaginationDEMCPServerReply>(
    `/services/de-assets2/api/v2/mcp/servers`,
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
export const createServer = async (data: DEMCPServer): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers`,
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
 * @param server
 * @param employee
 * @param fileIds (可选)
 */
export const getServerToolsConfig = async (
  server: string,
  employee: string,
  params?: { fileIds?: string[] }
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/${server}/tools/${employee}/config`,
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
 * @param server
 * @param employee
 * @param data 请求体数据
 */
export const saveServerToolsConfig = async (
  server: string,
  employee: string,
  data: Record<string, string>
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/${server}/tools/${employee}/config`,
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
export const operationServer_1 = async (data: Operation): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/operation`,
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
 */
export const initServers = async (): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/init`,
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
 * @param srcEmployee
 * @param dstEmployee
 */
export const copyMCP = async (
  srcEmployee: string,
  dstEmployee: string
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/employees/${srcEmployee}/to/${dstEmployee}`,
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
 * @param employee
 * @param withConfig (可选)
 * @param withTools (可选)
 */
export const getEmployeeServers = async (
  employee: string,
  params?: { withConfig?: boolean; withTools?: boolean }
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/employees/${employee}/servers`,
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
 * @param employee
 * @param data 请求体数据
 */
export const storeEmployeeServers = async (
  employee: string,
  data: string[]
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/employees/${employee}/servers`,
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
 * @param employee
 */
export const removeEmployeeServers = async (employee: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/employees/${employee}/servers`,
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
 * @param server
 */
export const getServerTools = async (server: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/${server}/tools`,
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
 * @param withTools (可选)
 */
export const getServer = async (
  id: string,
  params?: { withTools?: boolean }
): Promise<ApiResult<DEMCPServerReply>> => {
  const { execute } = useAxios<DEMCPServerReply>(
    `/services/de-assets2/api/v2/mcp/servers/${id}`,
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
 * @param id
 */
export const removeServer = async (id: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/mcp/servers/${id}`,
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
 * @param category (可选)
 * @param visibility (可选)
 */
export const getServers_1 = async (params?: {
  category?: string
  visibility?: string
}): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-assets2/api/v2/mcp/servers/categories`,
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

// ==================== devfs-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const uploads = async (data: object): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-assets2/api/v2/vfs/uploads`,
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
    `/services/de-assets2/api/v2/vfs/uploads/presigned`,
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
    `/services/de-assets2/api/v2/vfs/upload`,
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
    `/services/de-assets2/api/v2/vfs/upload/presigned`,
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
    `/services/de-assets2/api/v2/vfs/temps`,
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
    `/services/de-assets2/api/v2/vfs/signedURL`,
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
    `/services/de-assets2/api/v2/vfs/export`,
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
    `/services/de-assets2/api/v2/vfs/attachment`,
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

// ==================== office在线编辑 ====================

/**
 * Generate JWT token with HS256 signature for Changxie service
 *
 * @param data 请求体数据
 */
export const generateToken = async (
  data: Record<string, object>
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/office/token`,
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
 * 调用畅写在线服务进行文档格式转换（同步方式）
 *
 * @param data 请求体数据
 */
export const convertDocument = async (
  data: Record<string, object>
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/office/convert`,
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
 * 接收畅写在线编辑服务的文档保存回调
 *
 * @param data 请求体数据
 */
export const changxieCallback = async (
  data: Record<string, object>
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/office/callback/changxie`,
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
 * 调用畅写Office服务删除指定key的缓存文档
 *
 * @param key (可选)
 */
export const removeCache = async (params?: {
  key: string
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/office/cache`,
    {
      method: 'DELETE',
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
    `/services/de-assets2/api/users`,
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

// ==================== 文件实例管理 ====================

/**
 * associate OA document attachments with an instance
 *
 * @param fileIds (可选) OA file IDs (comma separated)
 * @param instanceId (可选) OA instance ID
 * @param urgencyLevel (可选) urgency level
 * @param fileTitle (可选) file title
 * @param handleOpinion (可选) handle opinion
 * @param deadline (可选) deadline
 */
export const associateFilesToInstance2 = async (params?: {
  fileIds?: string
  instanceId: string
  urgencyLevel?: string
  fileTitle?: string
  handleOpinion?: string
  deadline?: string
}): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-assets2/external-api/v2/instances`,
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
 * delete all file attachments associated with an instance
 *
 * @param instanceId OA instance ID
 */
export const deleteInstance2 = async (instanceId: string): Promise<ApiResult<JsonNode>> => {
  const { execute } = useAxios<JsonNode>(
    `/services/de-assets2/external-api/v2/instances/${instanceId}`,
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

// ==================== 文件管理 ====================

/**
 * upload multiple files with expiry time and API key authentication
 *
 * @param data 请求体数据
 */
export const uploadsAndPreviewWithExpiry = async (
  data: object
): Promise<ApiResult<ReplyBaseListString>> => {
  const { execute } = useAxios<ReplyBaseListString>(
    `/services/de-assets2/external-api/v2/files/uploads`,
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
export const uploadsAndPreview = async (data: object): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-assets2/api/v2/files/uploads/pre`,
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
 * support file upload to object storage, automatically parse file type and save to database
 *
 * @param description (可选) file description
 * @param data 请求体数据
 */
export const uploadFile = async (
  data: object,
  params?: { description?: string }
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/files/upload`,
    {
      method: 'POST',
      data,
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
export const uploadAndPreview = async (data: object): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-assets2/api/v2/files/upload/pre`,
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
 * import file from external system via HTTPS URL
 *
 * @param fileUrl (可选) external system file URL
 * @param description (可选) file description
 */
export const importFileFromUrl = async (params?: {
  fileUrl: string
  description?: string
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/files/import-from-url`,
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
 * preview file by access ID, support online preview
 *
 * @param id access ID
 */
export const previewFile = async (id: string): Promise<ApiResult<Blob | File>> => {
  const { execute } = useAxios<Blob | File>(
    `/services/de-assets2/external-api/v2/files/view/${id}`,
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
 * get all files uploaded by current user
 */
export const getUserFiles = async (): Promise<ApiResult<DEFile[]>> => {
  const { execute } = useAxios<DEFile[]>(
    `/services/de-assets2/api/v2/files/user-files`,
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
 * preview file by file ID, support online preview
 *
 * @param fileId file ID
 * @param noconvert (可选) noconvert
 */
export const previewFile_1 = async (
  fileId: string,
  params?: { noconvert?: string }
): Promise<ApiResult<Blob | File>> => {
  const { execute } = useAxios<Blob | File>(
    `/services/de-assets2/api/v2/files/preview/${fileId}`,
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
 * get file info by file ID
 *
 * @param fileId file ID
 */
export const getFileInfo = async (fileId: string): Promise<ApiResult<DEFile>> => {
  const { execute } = useAxios<DEFile>(
    `/services/de-assets2/api/v2/files/info/${fileId}`,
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
 * download file by file ID
 *
 * @param fileId
 */
export const downloadFile = async (fileId: string): Promise<ApiResult<StreamingResponseBody>> => {
  const { execute } = useAxios<StreamingResponseBody>(
    `/services/de-assets2/api/v2/files/download/${fileId}`,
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
 * convert Markdown to target format (docx or pdf)
 *
 * @param docId document ID
 * @param targetFormat (可选) target format (docx or pdf)
 * @param source (可选) source (tiptap or doc-editor)
 */
export const convertMarkdownString = async (
  docId: string,
  params?: { targetFormat: string; source: string }
): Promise<ApiResult<Blob | File>> => {
  const { execute } = useAxios<Blob | File>(
    `/services/de-assets2/api/v2/files/convert/${docId}`,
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
 * delete file by file ID
 *
 * @param fileId file ID
 */
export const deleteFile = async (fileId: string): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-assets2/api/v2/files/${fileId}`,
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

// ==================== 画布管理 ====================

/**
 *
 * @param dstEmployee
 * @param srcEmployee
 */
export const copyEmployeeCards = async (
  dstEmployee: string,
  srcEmployee: string
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/employees/${srcEmployee}/to/${dstEmployee}`,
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
 * @param employee
 */
export const getEmployeeCards = async (employee: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/employees/${employee}/cards`,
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
 * @param employee
 * @param data 请求体数据
 */
export const storeEmployeeCards = async (
  employee: string,
  data: string[]
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/employees/${employee}/cards`,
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
 * @param employee
 */
export const removeEmployeeCards = async (employee: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/employees/${employee}/cards`,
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
 * @param keywords (可选)
 * @param visibility (可选)
 * @param status (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getCards = async (params?: {
  keywords?: string
  visibility?: string
  status?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationObject>> => {
  const { execute } = useAxios<PaginationObject>(
    `/services/de-assets2/api/v2/canvas/cards`,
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
export const storeCard = async (data: DECanvasCard): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards`,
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
 * @param employee
 * @param canvas
 * @param fileNames (可选)
 */
export const getCanvasConfig = async (
  employee: string,
  canvas: string,
  params?: { fileNames?: string[] }
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards/${employee}/${canvas}/config`,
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
 * @param employee
 * @param canvas
 * @param data 请求体数据
 */
export const saveCanvasConfig = async (
  employee: string,
  canvas: string,
  data: Record<string, string>
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards/${employee}/${canvas}/config`,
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
export const operationServer_2 = async (data: Operation): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards/operation`,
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
 * @param extend (可选)
 */
export const preview_2 = async (
  id: string,
  params?: { extend?: boolean }
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards/${id}`,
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
 * @param id
 */
export const deleteCard = async (id: string): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-assets2/api/v2/canvas/cards/${id}`,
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
