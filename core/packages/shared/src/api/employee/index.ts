/**
 * Employee API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  AIGenInfo,
  ConversationRequest,
  CreateFolderRequest,
  DEConvDocument,
  DEConversation,
  DEConvMember,
  DECustomize,
  DEEmployee,
  DEEmployeeDTO,
  DEEmployeeExtra,
  DEEmployeeKnowledge,
  DEEmployeeMetaDTO,
  DEEngMessage,
  DEHistoryMessage,
  DEKnowledgeBase,
  DEKnowledgeBaseConfigDTO,
  DEKPCatalog,
  DEKPDocument,
  DEMessage,
  DeUserEmployee,
  EmployeeResponse,
  EventMessage,
  GetChunkListRequest,
  JsonNode,
  PageDeUserEmployee,
  PaginationDEConversation,
  PaginationDEConvMember,
  PaginationDEKPDocument,
  RAGFlowChunkBatchDeleteRequest,
  RAGFlowChunkCreateRequest,
  RAGFlowChunkEditRequest,
  RAGFlowChunkSwitchRequest,
  RAGFlowDocumentDeleteRequest,
  RAGFlowDocumentInfosRequest,
  RAGFlowDocumentRenameRequest,
  ReplyBaseChunkCreateData,
  ReplyBaseChunkListResponseData,
  ReplyBaseDEEmployeeExtra,
  ReplyBaseDEEmployeeMeta,
  ReplyBaseDEKnowledgeBase,
  ReplyBaseDEKnowledgeBaseConfigDTO,
  ReplyBaseDEKnowledgeBaseDocument,
  ReplyBaseDEKnowledgeBaseDTO,
  ReplyBaseDEUserKnowledgeSettings,
  ReplyBaseDocumentListResponseData,
  ReplyBaseDocumentUploadResponse,
  ReplyBaseInteger,
  ReplyBaseListCategoryCountDTO,
  ReplyBaseListDEUserKnowledgeCategory,
  ReplyBaseListDocumentInfo,
  ReplyBasePageDEKnowledgeBaseDetailDTO,
  ReplyBaseRAGFlowRetrievalResponse,
  ReplyBaseSemanticSearchResponseData,
  ReplyBaseString,
  ReplyBaseUserKnowledgeSettingsResponse,
  ReplyBaseVoid,
  ReplyObject,
  ReplyString,
  RetrievalTestRequest,
  SecretaryInstallTask,
  SemanticSearchRequest,
  ServiceInstance,
  SkillsOrderDTO,
  SkillsOrderItemDTO,
  SseEmitter,
  UpdateConversationPayload,
  UpdateUserKnowledgeCategoryRequest,
  UserDTO,
  UserKnowledgeSettingsRequest
} from './types'

// ==================== Employee Shortcut Order ====================

/**
 * 获取已配置的快捷指令和技能展示顺序
 */
export const getShortcutOrder = async (): Promise<ApiResult<SkillsOrderDTO>> => {
  const { execute } = useAxios<SkillsOrderDTO>(
    `/services/de-employee2/api/v2/employee/skills-order/current-user`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * 根据员工ID更新快捷指令和技能的混合展示顺序。快捷指令和技能将按照提供的顺序统一排序显示。
 *
 * @param data 请求体数据
 */
export const updateShortcutOrder = async (
  data: SkillsOrderDTO
): Promise<ApiResult<SkillsOrderDTO>> => {
  const { execute } = useAxios<SkillsOrderDTO>(
    `/services/de-employee2/api/v2/employee/skills-order/current-user`,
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
 * 根据员工ID删除快捷指令和技能展示顺序配置
 */
export const deleteShortcutOrder = async (): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employee/skills-order/current-user`,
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
 * 根据员工ID设置或更新快捷指令和技能的混合展示顺序。快捷指令和技能将按照提供的顺序统一排序显示。
 *
 * @param data 请求体数据
 */
export const setShortcutOrder = async (
  data: SkillsOrderDTO
): Promise<ApiResult<SkillsOrderDTO>> => {
  const { execute } = useAxios<SkillsOrderDTO>(
    `/services/de-employee2/api/v2/employee/skills-order`,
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
 * 查询快捷指令和技能数据，按照设置的顺序返回。已排序的项目在前，未排序的按快捷指令、技能的顺序在后。
 */
export const getOrderedItems = async (): Promise<ApiResult<SkillsOrderItemDTO[]>> => {
  const { execute } = useAxios<SkillsOrderItemDTO[]>(
    `/services/de-employee2/api/v2/employee/skills-order/ordered/current-user`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== de-conv-member-resource ====================

/**
 *
 * @param id
 */
export const getDEConvMember = async (id: string): Promise<ApiResult<DEConvMember>> => {
  const { execute } = useAxios<DEConvMember>(
    `/services/de-employee2/api/de-conv-members/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateDEConvMember = async (
  id: string,
  data: DEConvMember
): Promise<ApiResult<DEConvMember>> => {
  const { execute } = useAxios<DEConvMember>(
    `/services/de-employee2/api/de-conv-members/${id}`,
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
export const deleteDEConvMember = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/de-conv-members/${id}`,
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
export const partialUpdateDEConvMember = async (
  id: string,
  data: DEConvMember
): Promise<ApiResult<DEConvMember>> => {
  const { execute } = useAxios<DEConvMember>(
    `/services/de-employee2/api/de-conv-members/${id}`,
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
export const getAllDEConvMembers = async (): Promise<ApiResult<DEConvMember[]>> => {
  const { execute } = useAxios<DEConvMember[]>(
    `/services/de-employee2/api/de-conv-members`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const createDEConvMember = async (data: DEConvMember): Promise<ApiResult<DEConvMember>> => {
  const { execute } = useAxios<DEConvMember>(
    `/services/de-employee2/api/de-conv-members`,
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

// ==================== de-conversation-resource ====================

/**
 *
 * @param id
 * @param desc (可选)
 */
export const genName = async (
  id: string,
  params?: { desc?: string }
): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-employee2/api/v2/employees/conversations/${id}/gens/name`,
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
 * @param conv
 * @param employee (可选)
 */
export const getConversation = async (
  conv: string,
  params?: { employee?: string }
): Promise<ApiResult<DEConversation>> => {
  const { execute } = useAxios<DEConversation>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}`,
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
 * @param conv
 * @param data 请求体数据
 */
export const updateConversation = async (
  conv: string,
  data: UpdateConversationPayload
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}`,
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
 * @param conv
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getDEConvMembers = async (
  conv: string,
  params?: { keywords?: string; offset?: number; limit?: number }
): Promise<ApiResult<PaginationDEConvMember>> => {
  const { execute } = useAxios<PaginationDEConvMember>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/members`,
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
 * @param conv
 * @param members (可选)
 */
export const updateDEConversation = async (
  conv: string,
  params?: { members?: string[] }
): Promise<ApiResult<DEConvMember[]>> => {
  const { execute } = useAxios<DEConvMember[]>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/members`,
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
 * @param conv
 * @param members (可选)
 */
export const deleteMember = async (
  conv: string,
  params?: { members?: string[] }
): Promise<ApiResult<number>> => {
  const { execute } = useAxios<number>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/members`,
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
 * @param conv
 * @param keywords (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getMessageHistory = async (
  conv: string,
  params?: { keywords?: string; offset?: number; limit?: number }
): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/histories`,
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
 * @param conv
 * @param data 请求体数据
 */
export const updateHistoryMessage = async (
  conv: string,
  data: DEHistoryMessage
): Promise<ApiResult<DEHistoryMessage>> => {
  const { execute } = useAxios<DEHistoryMessage>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/histories`,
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
 * @param conv
 * @param data 请求体数据
 */
export const docs = async (
  conv: string,
  data: DEConvDocument[]
): Promise<ApiResult<DEConvDocument[]>> => {
  const { execute } = useAxios<DEConvDocument[]>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/docs`,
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
 * @param visitorsUnuse (可选)
 * @param employees (可选)
 * @param keywords (可选)
 * @param referent (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getDEConversations = async (params?: {
  visitorsUnuse?: string[]
  employees?: string[]
  keywords?: string
  referent?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEConversation>> => {
  const { execute } = useAxios<PaginationDEConversation>(
    `/services/de-employee2/api/v2/employees/conversations`,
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
export const createDEConversation = async (
  data: ConversationRequest
): Promise<ApiResult<DEConversation>> => {
  const { execute } = useAxios<DEConversation>(
    `/services/de-employee2/api/v2/employees/conversations`,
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
export const deleteDEConversation = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employees/conversations/${id}`,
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
 * @param conv
 * @param docs
 */
export const docs_1 = async (conv: string, docs: string): Promise<ApiResult<number>> => {
  const { execute } = useAxios<number>(
    `/services/de-employee2/api/v2/employees/conversations/${conv}/docs/${docs}`,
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

// ==================== de-customize-resource ====================

/**
 *
 * @param id
 */
export const getDECustomize = async (id: string): Promise<ApiResult<DECustomize>> => {
  const { execute } = useAxios<DECustomize>(
    `/services/de-employee2/api/v2/customizes/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateDECustomize = async (
  id: string,
  data: DECustomize
): Promise<ApiResult<DECustomize>> => {
  const { execute } = useAxios<DECustomize>(
    `/services/de-employee2/api/v2/customizes/${id}`,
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
export const deleteDECustomize = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/customizes/${id}`,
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
export const partialUpdateDECustomize = async (
  id: string,
  data: DECustomize
): Promise<ApiResult<DECustomize>> => {
  const { execute } = useAxios<DECustomize>(
    `/services/de-employee2/api/v2/customizes/${id}`,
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
export const getAllDECustomizes = async (): Promise<ApiResult<DECustomize[]>> => {
  const { execute } = useAxios<DECustomize[]>(
    `/services/de-employee2/api/v2/customizes`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const createDECustomize = async (data: DECustomize): Promise<ApiResult<DECustomize>> => {
  const { execute } = useAxios<DECustomize>(
    `/services/de-employee2/api/v2/customizes`,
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

// ==================== de-employee-extra-resource ====================

/**
 *
 * @param employeeId
 * @param dataType
 */
export const getDEEmployeeExtraByEmployeeIdAndDataType = async (
  employeeId: string,
  dataType: string
): Promise<ApiResult<ReplyBaseDEEmployeeExtra>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeExtra>(
    `/services/de-employee2/api/v2/employee-extras/${employeeId}/${dataType}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param employeeId
 * @param dataType
 * @param data 请求体数据
 */
export const updateDEEmployeeExtraDataValue_1 = async (
  employeeId: string,
  dataType: string,
  data: string
): Promise<ApiResult<ReplyBaseDEEmployeeExtra>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeExtra>(
    `/services/de-employee2/api/v2/employee-extras/${employeeId}/${dataType}`,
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
 * @param from
 * @param to
 */
export const copy = async (from: string, to: string): Promise<ApiResult<ReplyBaseVoid>> => {
  const { execute } = useAxios<ReplyBaseVoid>(
    `/services/de-employee2/api/v2/employee-extras/copy/${from}/to/${to}`,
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
export const createDEEmployeeExtra = async (
  data: DEEmployeeExtra
): Promise<ApiResult<ReplyBaseDEEmployeeExtra>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeExtra>(
    `/services/de-employee2/api/v2/employee-extras`,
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
 * @param employeeId
 */
export const getAllDEEmployeeExtraByEmployeeId = async (
  employeeId: string
): Promise<ApiResult<DEEmployeeExtra[]>> => {
  const { execute } = useAxios<DEEmployeeExtra[]>(
    `/services/de-employee2/api/v2/employee-extras/${employeeId}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const getDEEmployeeExtraById = async (id: string): Promise<ApiResult<DEEmployeeExtra>> => {
  const { execute } = useAxios<DEEmployeeExtra>(
    `/services/de-employee2/api/v2/employee-extras/id/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== de-employee-knowledge-resource ====================

/**
 *
 * @param id
 * @deprecated 此 API 已废弃
 */
export const getDEEmployeeKnowledge = async (
  id: string
): Promise<ApiResult<DEEmployeeKnowledge>> => {
  const { execute } = useAxios<DEEmployeeKnowledge>(
    `/services/de-employee2/api/v2/employee/knowledges/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateDEEmployeeKnowledge = async (
  id: string,
  data: DEEmployeeKnowledge
): Promise<ApiResult<DEEmployeeKnowledge>> => {
  const { execute } = useAxios<DEEmployeeKnowledge>(
    `/services/de-employee2/api/v2/employee/knowledges/${id}`,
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
export const deleteDEEmployeeKnowledge = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employee/knowledges/${id}`,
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
export const partialUpdateDEEmployeeKnowledge = async (
  id: string,
  data: DEEmployeeKnowledge
): Promise<ApiResult<DEEmployeeKnowledge>> => {
  const { execute } = useAxios<DEEmployeeKnowledge>(
    `/services/de-employee2/api/v2/employee/knowledges/${id}`,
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
 * @deprecated 此 API 已废弃
 */
export const getAllDEEmployeeKnowledges = async (): Promise<ApiResult<DEEmployeeKnowledge[]>> => {
  const { execute } = useAxios<DEEmployeeKnowledge[]>(
    `/services/de-employee2/api/v2/employee/knowledges`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const createDEEmployeeKnowledge = async (
  data: DEEmployeeKnowledge
): Promise<ApiResult<DEEmployeeKnowledge>> => {
  const { execute } = useAxios<DEEmployeeKnowledge>(
    `/services/de-employee2/api/v2/employee/knowledges`,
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

// ==================== de-employee-meta-resource ====================

/**
 *
 * @param employeeId
 */
export const getDEEmployeeMetaByEmployeeId = async (
  employeeId: string
): Promise<ApiResult<ReplyBaseDEEmployeeMeta>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeMeta>(
    `/services/de-employee2/api/v2/employee-meta/${employeeId}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param employeeId
 * @param data 请求体数据
 */
export const updateDEEmployeeExtraDataValue = async (
  employeeId: string,
  data: string
): Promise<ApiResult<ReplyBaseDEEmployeeMeta>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeMeta>(
    `/services/de-employee2/api/v2/employee-meta/${employeeId}`,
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
 * @param from
 * @param to
 */
export const copyMeta = async (
  from: string,
  to: string
): Promise<ApiResult<ReplyBaseDEEmployeeMeta>> => {
  const { execute } = useAxios<ReplyBaseDEEmployeeMeta>(
    `/services/de-employee2/api/v2/employee-meta/copy/${from}/to/${to}`,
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

// ==================== de-employee-resource ====================

/**
 *
 * @param id
 */
export const getDEEmployee = async (id: string): Promise<ApiResult<DEEmployee>> => {
  const { execute } = useAxios<DEEmployee>(
    `/services/de-employee2/api/v2/employees/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const partialUpdateDEEmployee = async (
  id: string,
  data: DEEmployee
): Promise<ApiResult<DEEmployee>> => {
  const { execute } = useAxios<DEEmployee>(
    `/services/de-employee2/api/v2/employees/${id}`,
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
 * @param soft (可选)
 */
export const deleteDEEmployee = async (
  id: string,
  params?: { soft?: string }
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employees/${id}`,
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
 * @param id
 * @param data 请求体数据
 */
export const updateDEEmployee = async (
  id: string,
  data: DEEmployee
): Promise<ApiResult<DEEmployee>> => {
  const { execute } = useAxios<DEEmployee>(
    `/services/de-employee2/api/v2/employees/${id}`,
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
 * @param level (可选)
 */
export const syncMeta = async (
  id: string,
  params?: { level?: string }
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/employees/sync/meta/${id}`,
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
 * @param positions (可选)
 * @param keywords (可选)
 * @param company (可选)
 * @param department (可选)
 * @param human (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @param deEmployee (可选)
 */
export const getDEEmployees = async (params?: {
  industries?: string[]
  occupations?: string[]
  positions?: string[]
  keywords?: string
  company?: string
  department?: string
  human?: string
  offset?: number
  limit?: number
  deEmployee: DEEmployee
}): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/employees`,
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
export const createDEEmployee = async (data: DEEmployee): Promise<ApiResult<DEEmployee>> => {
  const { execute } = useAxios<DEEmployee>(
    `/services/de-employee2/api/v2/employees`,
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
export const getIndustriesOccupationsAndPositions = async (
  data: DEEmployee
): Promise<ApiResult<DEEmployee[]>> => {
  const { execute } = useAxios<DEEmployee[]>(
    `/services/de-employee2/api/v2/employees/query`,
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
    `/services/de-employee2/api/v2/employees/${id}/datas`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const profile = async (employee: string): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/employees/${employee}/profile`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const getMeta = async (id: string): Promise<ApiResult<DEEmployeeMetaDTO>> => {
  const { execute } = useAxios<DEEmployeeMetaDTO>(
    `/services/de-employee2/api/v2/employees/meta/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param level (可选)
 */
export const metaHasChanged = async (
  id: string,
  params?: { level?: string }
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/employees/meta-changed/${id}`,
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
    `/services/de-employee2/api/v2/engines/push`,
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

// ==================== de-event-controller ====================

/**
 *
 * @param Authorization (可选)
 */
export const streaming1 = async (params?: {
  Authorization: string
}): Promise<ApiResult<SseEmitter>> => {
  const { execute } = useAxios<SseEmitter>(
    `/services/de-employee2/api/v2/employees/events`,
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
export const completed = async (data: EventMessage): Promise<ApiResult<EventMessage>> => {
  const { execute } = useAxios<EventMessage>(
    `/services/de-employee2/api/v2/employees/events`,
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
export const publish = async (data: EventMessage): Promise<ApiResult<ReplyObject>> => {
  const { execute } = useAxios<ReplyObject>(
    `/services/de-employee2/api/v2/employees/events`,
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
 * @param data 请求体数据
 */
export const completed_1 = async (
  id: string,
  data: EventMessage
): Promise<ApiResult<EventMessage>> => {
  const { execute } = useAxios<EventMessage>(
    `/services/de-employee2/api/v2/employees/events/${id}`,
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
 * @param Authorization (可选)
 */
export const streaming0 = async (params?: {
  Authorization: string
}): Promise<ApiResult<SseEmitter>> => {
  const { execute } = useAxios<SseEmitter>(
    `/services/de-employee2/de-events2/api/v2/employees/events`,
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
 * @param Authorization (可选)
 */
export const streaming2 = async (
  id: string,
  params?: { Authorization: string }
): Promise<ApiResult<SseEmitter>> => {
  const { execute } = useAxios<SseEmitter>(
    `/services/de-employee2/de-events2/api/v2/employees/events/${id}`,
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

// ==================== de-knowledge-base-config-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const saveConfig = async (
  data: DEKnowledgeBaseConfigDTO
): Promise<ApiResult<ReplyBaseVoid>> => {
  const { execute } = useAxios<ReplyBaseVoid>(
    `/services/de-employee2/api/v2/de-kb-config/config`,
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
export const getConfigById = async (
  id: string
): Promise<ApiResult<ReplyBaseDEKnowledgeBaseConfigDTO>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBaseConfigDTO>(
    `/services/de-employee2/api/v2/de-kb-config/config/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== de-knowledge-base-resource ====================

/**
 *
 * @param id
 * @param data 请求体数据
 */
export const updateDEKnowledgeBase = async (
  id: string,
  data: DEKnowledgeBase
): Promise<ApiResult<ReplyBaseDEKnowledgeBase>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBase>(
    `/services/de-employee2/api/v2/de-kb/${id}`,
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
export const deleteDEKnowledgeBase = async (id: string): Promise<ApiResult<ReplyBaseVoid>> => {
  const { execute } = useAxios<ReplyBaseVoid>(
    `/services/de-employee2/api/v2/de-kb/${id}`,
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
export const updateName = async (
  id: string,
  data: DEKnowledgeBase
): Promise<ApiResult<ReplyBaseDEKnowledgeBase>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBase>(
    `/services/de-employee2/api/v2/de-kb/modify/owner/${id}`,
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
 * @param owner (可选)
 * @param keywords (可选)
 * @param category (可选)
 * @param excludeCat (可选)
 * @param offset (可选)
 * @param limit (可选)
 */
export const getDEKnowledgeBases = async (params?: {
  owner?: string
  keywords?: string
  category?: string
  excludeCat?: string
  offset?: number
  limit?: number
}): Promise<ApiResult<ReplyBasePageDEKnowledgeBaseDetailDTO>> => {
  const { execute } = useAxios<ReplyBasePageDEKnowledgeBaseDetailDTO>(
    `/services/de-employee2/api/v2/de-kb`,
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
export const createDEKnowledgeBase = async (
  data: DEKnowledgeBase
): Promise<ApiResult<ReplyBaseDEKnowledgeBase>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBase>(
    `/services/de-employee2/api/v2/de-kb`,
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
export const getUserKnowledgeCategory = async (): Promise<
  ApiResult<ReplyBaseListDEUserKnowledgeCategory>
> => {
  const { execute } = useAxios<ReplyBaseListDEUserKnowledgeCategory>(
    `/services/de-employee2/api/v2/de-kb/user/category`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateUserKnowledgeCategory = async (
  data: UpdateUserKnowledgeCategoryRequest
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/de-kb/user/category`,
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
export const syncKnowledgeBaseMetadata = async (
  id: string
): Promise<ApiResult<ReplyBaseInteger>> => {
  const { execute } = useAxios<ReplyBaseInteger>(
    `/services/de-employee2/api/v2/de-kb/sync-metadata/${id}`,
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
 */
export const syncAllKnowledgeBasesMetadata = async (): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/sync-metadata/all`,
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
export const createFolder = async (
  data: CreateFolderRequest
): Promise<ApiResult<ReplyBaseDEKnowledgeBaseDocument>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBaseDocument>(
    `/services/de-employee2/api/v2/de-kb/folder/create`,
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
export const semanticSearch = async (
  data: SemanticSearchRequest
): Promise<ApiResult<ReplyBaseSemanticSearchResponseData>> => {
  const { execute } = useAxios<ReplyBaseSemanticSearchResponseData>(
    `/services/de-employee2/api/v2/de-kb/document/semantic-search`,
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
export const docRename = async (
  data: RAGFlowDocumentRenameRequest
): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/document/rename`,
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
export const docRemove = async (
  data: RAGFlowDocumentDeleteRequest
): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/document/remove`,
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
export const getDocumentInfo = async (
  data: RAGFlowDocumentInfosRequest
): Promise<ApiResult<ReplyBaseListDocumentInfo>> => {
  const { execute } = useAxios<ReplyBaseListDocumentInfo>(
    `/services/de-employee2/api/v2/de-kb/document/infos`,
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
 * @param document_id (可选)
 * @param local_path (可选)
 */
export const downloadDocumentToFile = async (params?: {
  document_id: string
  local_path?: string
}): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/document/download`,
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
 * @param data 请求体数据
 */
export const batchDownloadDocuments = async (data: string[]): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/de-kb/document/batch-download`,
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
 * @param id (可选)
 * @param file_paths (可选)
 * @param data 请求体数据
 */
export const docUploads = async (
  data: object,
  params?: { id: string; file_paths?: string[] }
): Promise<ApiResult<ReplyBaseDocumentUploadResponse>> => {
  const { execute } = useAxios<ReplyBaseDocumentUploadResponse>(
    `/services/de-employee2/api/v2/de-kb/doc/uploads`,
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
 * @param fromOwner (可选)
 * @param toOwner (可选)
 * @param category (可选)
 */
export const copyKnowledge = async (params?: {
  fromOwner: string
  toOwner: string
  category?: string
}): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/copy`,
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
 * @param data 请求体数据
 */
export const chunkSwitch = async (
  data: RAGFlowChunkSwitchRequest
): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/chunk/switch`,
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
export const retrievalTest = async (
  data: RetrievalTestRequest
): Promise<ApiResult<ReplyBaseRAGFlowRetrievalResponse>> => {
  const { execute } = useAxios<ReplyBaseRAGFlowRetrievalResponse>(
    `/services/de-employee2/api/v2/de-kb/chunk/retrieval_test`,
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
export const getChunkList = async (
  data: GetChunkListRequest
): Promise<ApiResult<ReplyBaseChunkListResponseData>> => {
  const { execute } = useAxios<ReplyBaseChunkListResponseData>(
    `/services/de-employee2/api/v2/de-kb/chunk/list`,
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
export const chunkEdit = async (
  data: RAGFlowChunkEditRequest
): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/chunk/edit`,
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
export const chunkCreate = async (
  data: RAGFlowChunkCreateRequest
): Promise<ApiResult<ReplyBaseChunkCreateData>> => {
  const { execute } = useAxios<ReplyBaseChunkCreateData>(
    `/services/de-employee2/api/v2/de-kb/chunk/create`,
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
export const chunkBatchDelete = async (
  data: RAGFlowChunkBatchDeleteRequest
): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/chunk/batch-delete`,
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
export const getDEKnowledgeBaseById = async (
  id: string
): Promise<ApiResult<ReplyBaseDEKnowledgeBaseDTO>> => {
  const { execute } = useAxios<ReplyBaseDEKnowledgeBaseDTO>(
    `/services/de-employee2/api/v2/de-kb/id/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 */
export const viewDocument = async (docId: string): Promise<ApiResult<Blob | File>> => {
  const { execute } = useAxios<Blob | File>(
    `/services/de-employee2/api/v2/de-kb/document/view/${docId}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param id (可选)
 * @param keywords (可选)
 * @param parent_path (可选)
 * @param page_size (可选)
 * @param page (可选)
 */
export const getDocuments = async (params?: {
  id: string
  keywords?: string
  parent_path?: string
  page_size: number
  page: number
}): Promise<ApiResult<ReplyBaseDocumentListResponseData>> => {
  const { execute } = useAxios<ReplyBaseDocumentListResponseData>(
    `/services/de-employee2/api/v2/de-kb/document/list`,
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
 * @param documentId
 */
export const downloadDocument = async (documentId: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/de-kb/document/download/${documentId}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param created_by (可选)
 */
export const getCategoryCountByCreatedBy = async (params?: {
  created_by?: string
}): Promise<ApiResult<ReplyBaseListCategoryCountDTO>> => {
  const { execute } = useAxios<ReplyBaseListCategoryCountDTO>(
    `/services/de-employee2/api/v2/de-kb/category/count`,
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
 * @param owner (可选)
 */
export const deleteKnowledgeRela = async (params?: {
  owner: string
}): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/rela/owner`,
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
 * @param id
 */
export const deleteKnowledgeByOwner = async (id: string): Promise<ApiResult<ReplyBaseString>> => {
  const { execute } = useAxios<ReplyBaseString>(
    `/services/de-employee2/api/v2/de-kb/owner/${id}`,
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

// ==================== de-message-resource ====================

/**
 *
 * @param id
 */
export const getDEMessage = async (id: string): Promise<ApiResult<DEMessage>> => {
  const { execute } = useAxios<DEMessage>(
    `/services/de-employee2/api/de-messages/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateDEMessage = async (
  id: string,
  data: DEMessage
): Promise<ApiResult<DEMessage>> => {
  const { execute } = useAxios<DEMessage>(
    `/services/de-employee2/api/de-messages/${id}`,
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
export const deleteDEMessage = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/de-messages/${id}`,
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
export const partialUpdateDEMessage = async (
  id: string,
  data: DEMessage
): Promise<ApiResult<DEMessage>> => {
  const { execute } = useAxios<DEMessage>(
    `/services/de-employee2/api/de-messages/${id}`,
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
export const getAllDEMessages = async (): Promise<ApiResult<DEMessage[]>> => {
  const { execute } = useAxios<DEMessage[]>(
    `/services/de-employee2/api/de-messages`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const createDEMessage = async (data: DEMessage): Promise<ApiResult<DEMessage>> => {
  const { execute } = useAxios<DEMessage>(
    `/services/de-employee2/api/de-messages`,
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

// ==================== de-user-knowledge-settings-resource ====================

/**
 *
 * @param employeeId (可选)
 */
export const getUserKnowledgeSettings = async (params?: {
  employeeId: string
}): Promise<ApiResult<ReplyBaseUserKnowledgeSettingsResponse>> => {
  const { execute } = useAxios<ReplyBaseUserKnowledgeSettingsResponse>(
    `/services/de-employee2/api/v2/employees/knowledge/user-settings`,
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
export const updateUserKnowledgeSettings = async (
  data: UserKnowledgeSettingsRequest
): Promise<ApiResult<ReplyBaseVoid>> => {
  const { execute } = useAxios<ReplyBaseVoid>(
    `/services/de-employee2/api/v2/employees/knowledge/user-settings`,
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
 * @param userId (可选)
 * @param employeeId (可选)
 */
export const initUserKnowledgeSettings = async (params?: {
  userId: string
  employeeId: string
}): Promise<ApiResult<ReplyBaseDEUserKnowledgeSettings>> => {
  const { execute } = useAxios<ReplyBaseDEUserKnowledgeSettings>(
    `/services/de-employee2/api/v2/employees/knowledge/user-settings/init`,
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

// ==================== de-user-resource ====================

/**
 */
export const session = async (): Promise<ApiResult<object>> => {
  const { execute } = useAxios<object>(
    `/services/de-employee2/api/v2/users/session`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== deai-gen-controller ====================

/**
 *
 * @param data 请求体数据
 */
export const description = async (data: AIGenInfo): Promise<ApiResult<string>> => {
  const { execute } = useAxios<string>(
    `/services/de-employee2/api/v2/aigens/desc`,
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
export const avatar = async (data: AIGenInfo): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-employee2/api/v2/aigens/avatar`,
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

// ==================== dekp-document-resource ====================

/**
 *
 * @param id
 * @deprecated 此 API 已废弃
 */
export const docs3_1 = async (id: string): Promise<ApiResult<DEKPDocument>> => {
  const { execute } = useAxios<DEKPDocument>(
    `/services/de-employee2/api/v2/employees/docs/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const docs3 = async (id: string, data: DEKPDocument): Promise<ApiResult<DEKPDocument>> => {
  const { execute } = useAxios<DEKPDocument>(
    `/services/de-employee2/api/v2/employees/docs/${id}`,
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
export const docs4 = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employees/docs/${id}`,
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
 * @deprecated 此 API 已废弃
 */
export const catalogs3 = async (id: string): Promise<ApiResult<DEKPCatalog>> => {
  const { execute } = useAxios<DEKPCatalog>(
    `/services/de-employee2/api/v2/employees/catalogs/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const updateCatalog = async (
  id: string,
  data: DEKPCatalog
): Promise<ApiResult<DEKPCatalog>> => {
  const { execute } = useAxios<DEKPCatalog>(
    `/services/de-employee2/api/v2/employees/catalogs/${id}`,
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
export const catalogs4 = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/employees/catalogs/${id}`,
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
 * @param catalog (可选)
 * @param type (可选)
 * @param keywords (可选)
 * @param ids (可选)
 * @param offset (可选)
 * @param limit (可选)
 * @deprecated 此 API 已废弃
 */
export const docs1 = async (params?: {
  catalog?: string
  type?: string
  keywords?: string
  ids?: string[]
  offset?: number
  limit?: number
}): Promise<ApiResult<PaginationDEKPDocument>> => {
  const { execute } = useAxios<PaginationDEKPDocument>(
    `/services/de-employee2/api/v2/employees/docs`,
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
export const docs2 = async (data: DEKPDocument): Promise<ApiResult<DEKPDocument>> => {
  const { execute } = useAxios<DEKPDocument>(
    `/services/de-employee2/api/v2/employees/docs`,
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
 * @param employee (可选)
 * @param account (可选)
 * @param parent (可选)
 * @param name (可选)
 * @param keywords (可选)
 * @deprecated 此 API 已废弃
 */
export const getCatalogs = async (params?: {
  type?: string
  employee?: string
  account?: string
  parent?: string
  name?: string
  keywords?: string
}): Promise<ApiResult<DEKPCatalog[]>> => {
  const { execute } = useAxios<DEKPCatalog[]>(
    `/services/de-employee2/api/v2/employees/catalogs`,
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
export const createCatalog = async (data: DEKPCatalog): Promise<ApiResult<DEKPCatalog>> => {
  const { execute } = useAxios<DEKPCatalog>(
    `/services/de-employee2/api/v2/employees/catalogs`,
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

// ==================== devfs-resource ====================

/**
 *
 * @param data 请求体数据
 */
export const uploads = async (data: object): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(
    `/services/de-employee2/api/v2/vfs/uploads`,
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
    `/services/de-employee2/api/v2/vfs/uploads/presigned`,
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
    `/services/de-employee2/api/v2/vfs/upload`,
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
    `/services/de-employee2/api/v2/vfs/upload/presigned`,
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
    `/services/de-employee2/api/v2/vfs/temps`,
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
    `/services/de-employee2/api/v2/vfs/signedURL`,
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
    `/services/de-employee2/api/v2/vfs/export`,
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
    `/services/de-employee2/api/v2/vfs/attachment`,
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

// ==================== feign-call-test-controller ====================

/**
 */
export const getFeignStatus = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/test/feign/status`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const testAssetsHealth = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/test/feign/assets/health`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const testAssetsFlows = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/test/feign/assets/flows`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
    `/services/de-employee2/api/v2/users`,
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
 */
export const getUserInfo = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/users/current`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== service-discovery-test-controller ====================

/**
 */
export const getServices = async (): Promise<ApiResult<string[]>> => {
  const { execute } = useAxios<string[]>(`/services/de-employee2/api/test/services`, httpInstance, {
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
 * @param serviceName
 */
export const getServiceInstances = async (
  serviceName: string
): Promise<ApiResult<ServiceInstance[]>> => {
  const { execute } = useAxios<ServiceInstance[]>(
    `/services/de-employee2/api/test/service-instances/${serviceName}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const getDiscoveryStatus = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/test/discovery-status`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== user-employee-resource ====================

/**
 *
 * @param id
 */
export const getUserEmployee = async (id: string): Promise<ApiResult<DEEmployeeDTO>> => {
  const { execute } = useAxios<DEEmployeeDTO>(
    `/services/de-employee2/api/v2/user/employees/${id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const changeState = async (id: string): Promise<ApiResult<DeUserEmployee>> => {
  const { execute } = useAxios<DeUserEmployee>(
    `/services/de-employee2/api/v2/user/employees/${id}`,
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
 * @param id
 */
export const deleteUserEmployee = async (id: string): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/services/de-employee2/api/v2/user/employees/${id}`,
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
 */
export const installSecretary = async (id: string): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-employee2/api/v2/user/employees/secretary/${id}`,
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
 */
export const getAllUserEmployees = async (): Promise<ApiResult<DEEmployeeDTO[]>> => {
  const { execute } = useAxios<DEEmployeeDTO[]>(
    `/services/de-employee2/api/v2/user/employees`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const addUserEmployee = async (data: DeUserEmployee): Promise<ApiResult<DeUserEmployee>> => {
  const { execute } = useAxios<DeUserEmployee>(
    `/services/de-employee2/api/v2/user/employees`,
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
export const retryAllFailedTasks = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/user/employees/secretary/tasks/retry-all-failed`,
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
 * @param taskId
 */
export const retryFailedTask = async (
  taskId: string
): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/user/employees/secretary/task/${taskId}/retry`,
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
 * @param userId
 * @param force (可选)
 */
export const reinstallSecretary = async (
  userId: string,
  params?: { force?: boolean }
): Promise<ApiResult<Record<string, string>>> => {
  const { execute } = useAxios<Record<string, string>>(
    `/services/de-employee2/api/v2/user/employees/secretary/install/${userId}`,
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
export const fixAllNullOptions = async (): Promise<ApiResult<Record<string, object>>> => {
  const { execute } = useAxios<Record<string, object>>(
    `/services/de-employee2/api/v2/user/employees/admin/fix-null-options`,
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
 * @param offset (可选)
 * @param limit (可选)
 */
export const subscribeList = async (params?: {
  offset?: number
  limit?: number
}): Promise<ApiResult<PageDeUserEmployee>> => {
  const { execute } = useAxios<PageDeUserEmployee>(
    `/services/de-employee2/api/v2/user/employees/subscribe/list`,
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
 */
export const getAllTasks = async (): Promise<ApiResult<SecretaryInstallTask[]>> => {
  const { execute } = useAxios<SecretaryInstallTask[]>(
    `/services/de-employee2/api/v2/user/employees/secretary/tasks`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const getTaskStatus = async (taskId: string): Promise<ApiResult<SecretaryInstallTask>> => {
  const { execute } = useAxios<SecretaryInstallTask>(
    `/services/de-employee2/api/v2/user/employees/secretary/task/${taskId}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
export const getCurrentUserSecretaryEmployee = async (): Promise<ApiResult<DeUserEmployee>> => {
  const { execute } = useAxios<DeUserEmployee>(
    `/services/de-employee2/api/v2/user/employees/secretary/current`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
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
 * @param name (可选)
 * @param description (可选)
 */
export const getAllUserEmployees1 = async (params?: {
  name?: string
  description?: string
}): Promise<ApiResult<DEEmployeeDTO[]>> => {
  const { execute } = useAxios<DEEmployeeDTO[]>(
    `/services/de-employee2/api/v2/user/employees/all`,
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
