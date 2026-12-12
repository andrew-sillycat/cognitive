/**
 * Agent API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'
import type { DEEmployeeMetaDTO } from '../employee/types'

import type {
  AddAgentResponseRequest,
  AddAgentResponseResponse,
  AddCustomSegmentRequest,
  AddCustomSegmentResponse,
  AgentActivityResponse,
  ApiKeyListResponse,
  BatchDeleteMemoryEntriesRequest,
  BatchMemoryRequest,
  Body_upload_workspace_file_space_api_static_workspace_files_upload_post,
  Body_write_workspace_file_space_api_static_workspace_files_write_post,
  BrowseResponse,
  ChatPayload,
  ConversationHistoryResponse,
  ConversationItem,
  ConversationListResponse,
  CreateConversationRequest,
  CreateConversationResponse,
  DeleteFileRequest,
  DeleteFileResponse,
  ExternalPushRequest,
  ExternalPushResponse,
  ExternalSyncResponse,
  FileWriteRequest,
  InitiatePolishStreamResponse,
  LongTermMemoryState,
  MemoryOperationResponse,
  MemoryUpdateSingleRequest,
  MessageRequest,
  PolishTextRequest,
  PolishTextResponse,
  PolishTextStreamRequest,
  RenameFileRequest,
  RenameFileResponse,
  SemanticTaskRequest,
  SemanticTaskResponse,
  SendCommandRequest,
  SendMessageRequest,
  SendTextRequest,
  StartAvatarRequest,
  StopAvatarRequest,
  TimedResetOperateRequest,
  TokenGenerationRequest,
  TokenGenerationResponse,
  TokenInfoResponse,
  ToolInvokeRequest,
  ToolInvokeResponse,
  ToolListResponse,
  UpdateConversationRequest,
  WorkspaceStateResponse
} from './types'

// ==================== agent-engine ====================

/**
 * Message Processing
 *
 * @param session_id The ID of the conversation session.
 * @param data 请求体数据
 */
export const message_processing_space_api_agent_engine_conversations__session_id__messages_post =
  async (session_id: string, data: MessageRequest): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/agent-engine/conversations/${session_id}/messages`,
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
 * Stream message events in specified format.

Args:
    session_id: The session identifier
    sse_trigger_id: The SSE trigger identifier
    format: Output format - "internal" (default for internal API) or "openai" (for OpenAI compatibility)
 *
 * @param session_id The ID of the conversation session.
 * @param sse_trigger_id The ID for this specific SSE stream task.
 * @param format (可选) Output format - 'internal' (default) or 'openai'
 */
export const stream_message_events_space_api_agent_engine_conversations__session_id__messages__sse_trigger_id__stream_get =
  async (
    session_id: string,
    sse_trigger_id: string,
    params?: { format?: string }
  ): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/agent-engine/conversations/${session_id}/messages/${sse_trigger_id}/stream`,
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
 * Aborts a running conversation message processing task.
This will terminate the agent processing and close the associated SSE stream.
 *
 * @param session_id The ID of the conversation session.
 * @param sse_trigger_id The ID for the conversation processing task to abort.
 */
export const abort_conversation_processing_space_api_agent_engine_conversations__session_id__messages__sse_trigger_id__stream_delete =
  async (session_id: string, sse_trigger_id: string): Promise<ApiResult<void>> => {
    const { execute } = useAxios<void>(
      `/space-api/agent-engine/conversations/${session_id}/messages/${sse_trigger_id}/stream`,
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

// ==================== avatar ====================

/**
 * 启动数字人实例并返回视频通话参数
 *
 * @param data 请求体数据
 */
export const start_avatar_space_api_avatar_start_post = async (
  data: StartAvatarRequest | unknown
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/start`,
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
 * 发送文本让数字人播报
 *
 * @param data 请求体数据
 */
export const send_text_to_avatar_space_api_avatar_send_text_post = async (
  data: SendTextRequest
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/send_text`,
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
 * 发送通用消息到数字人
 *
 * @param data 请求体数据
 */
export const send_message_to_avatar_space_api_avatar_send_message_post = async (
  data: SendMessageRequest
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/send_message`,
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
 * 发送控制命令到数字人
 *
 * @param data 请求体数据
 */
export const send_command_to_avatar_space_api_avatar_send_command_post = async (
  data: SendCommandRequest
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/send_command`,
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
 * 停止数字人实例
 *
 * @param data 请求体数据
 */
export const stop_avatar_space_api_avatar_stop_post = async (
  data: StopAvatarRequest | unknown
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/stop`,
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
 * 获取所有活跃的数字人会话信息
 */
export const get_active_sessions_space_api_avatar_sessions_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/avatar/sessions`, httpInstance, {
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
 * 查询运行中的数字人实例
 *
 * @param tenant_id (可选) 租户ID
 * @param app_id (可选) 应用ID
 */
export const query_running_instances_space_api_avatar_running_instances_get = async (params?: {
  tenant_id?: string | unknown
  app_id?: string | unknown
}): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/running-instances`,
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
 * 获取特定会话的详细信息
 *
 * @param session_id
 */
export const get_session_info_space_api_avatar_session__session_id__get = async (
  session_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/avatar/session/${session_id}`, httpInstance, {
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
 * 启动数字人实例的定时复机操作(停复机开机)
 *
 * @param data 请求体数据
 */
export const start_timed_reset_operate_space_api_avatar_timed_reset_start_post = async (
  data: TimedResetOperateRequest | unknown
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/timed-reset-start`,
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
 * 停止数字人实例的定时复机操作(停复机关机)
 *
 * @param data 请求体数据
 */
export const close_timed_reset_operate_space_api_avatar_timed_reset_close_post = async (
  data: TimedResetOperateRequest | unknown
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/avatar/timed-reset-close`,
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
 * 查询数字人实例的定时复机操作状态
 *
 * @param tenant_id (可选) 租户ID
 * @param instance_id (可选) 实例ID
 */
export const query_timed_reset_operate_status_space_api_avatar_timed_reset_status_get =
  async (params?: {
    tenant_id?: string | unknown
    instance_id?: string | unknown
  }): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/avatar/timed-reset-status`,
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

// ==================== chat ====================

/**
 * Events
 *
 * @param data 请求体数据
 */
export const events_space_api_chat_events_post = async (
  data: ChatPayload
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/chat/events`,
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

// ==================== conversations ====================

/**
 * 创建新的会话
 *
 * @param data 请求体数据
 */
export const create_conversation_space_api_conversations_post = async (
  data: CreateConversationRequest
): Promise<ApiResult<CreateConversationResponse>> => {
  const { execute } = useAxios<CreateConversationResponse>(
    `/space-api/conversations`,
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
 * 查询会话列表
 *
 * @param employees (可选) Employee ID filter
 * @param keywords (可选) Keywords for searching
 * @param offset (可选) Offset for pagination
 * @param limit (可选) Limit for pagination
 */
export const get_conversations_space_api_conversations_get = async (params?: {
  employees?: string | unknown
  keywords?: string | unknown
  offset?: number
  limit?: number
}): Promise<ApiResult<ConversationListResponse>> => {
  const { execute } = useAxios<ConversationListResponse>(
    `/space-api/conversations`,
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
 * 根据ID查询会话详情
 *
 * @param conversation_id The ID of the conversation
 */
export const get_conversation_by_id_space_api_conversations__conversation_id__get = async (
  conversation_id: string
): Promise<ApiResult<ConversationItem>> => {
  const { execute } = useAxios<ConversationItem>(
    `/space-api/conversations/${conversation_id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 更新会话（重命名）
 *
 * @param conversation_id The ID of the conversation
 * @param data 请求体数据
 */
export const update_conversation_space_api_conversations__conversation_id__put = async (
  conversation_id: string,
  data: UpdateConversationRequest
): Promise<ApiResult<ConversationItem>> => {
  const { execute } = useAxios<ConversationItem>(
    `/space-api/conversations/${conversation_id}`,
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
 * 删除会话
 *
 * @param conversation_id The ID of the conversation to delete
 */
export const delete_conversation_space_api_conversations__conversation_id__delete = async (
  conversation_id: string
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/space-api/conversations/${conversation_id}`,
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

// ==================== default ====================

/**
 * Root
 */
export const root__get = async (): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/`, httpInstance, { immediate: false })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== digital-employees ====================

/**
 * Install a digital employee by saving its metadata and downloading associated tools and canvas libraries.
 *
 * @param data 请求体数据
 */
export const install_digital_employee_space_api_digital_employees_install_post = async (
  data: Record<string, unknown>
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/space-api/digital-employees/install`,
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
 * Get digital employee metadata by agent_id from local storage.

Args:
    agent_id: Agent ID
    include_uninstalled: Whether to include uninstalled agents
    fields: Comma-separated list of fields to return. Supports nested fields using dot notation.
            Examples:
            - 'name,version' - Returns only name and version fields
            - 'user_preferences.knowledge_base_settings' - Returns only knowledge_base_settings
            - 'user_preferences.knowledge_base_settings.industry,name' - Returns industry settings and name

Returns:
    Complete metadata if fields not specified, otherwise filtered metadata containing only requested fields
 *
 * @param agent_id 
 * @param include_uninstalled (可选) Whether to include uninstalled agents
 * @param fields (可选) 逗号分隔的字段列表，支持嵌套字段。例如: 'name,user_preferences.knowledge_base_settings' 或 'user_preferences.knowledge_base_settings.industry'
 */
export const get_digital_employee_metadata_space_api_digital_employees_metadata__agent_id__get =
  async (
    agent_id: string,
    params?: { include_uninstalled?: boolean; fields?: string }
  ): Promise<ApiResult<DEEmployeeMetaDTO>> => {
    const { execute } = useAxios<DEEmployeeMetaDTO>(
      `/space-api/digital-employees/metadata/${agent_id}`,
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
 * 部分更新数字员工元数据，支持灵活的合并策略

Query Parameters:
    - merge_strategy: 全局合并策略，默认 'deep'

Request Body:
    - 正常的元数据字段
    - _merge_strategies: 字段级策略覆盖（可选）
    - _list_operations: 列表操作策略（可选）

合并策略:
    - deep: 深度合并，保留未提及的嵌套字段
    - replace: 完全替换，不保留未提及的字段

列表操作:
    - replace: 完全替换列表（默认）
    - append: 追加到列表末尾
    - merge: 基于 id 字段智能合并

示例:
    PATCH /metadata/agent_001?merge_strategy=deep
    {
      "llm_config": {"temperature": 0.7},
      "knowledge_bases": {
        "employee": [{"id": "kb_003", "name": "新库"}]
      },
      "_merge_strategies": {
        "llm_config": "deep"
      },
      "_list_operations": {
        "knowledge_bases.employee": "append"
      }
    }
 *
 * @param agent_id 
 * @param merge_strategy (可选) 全局合并策略: 'deep' 深度合并 | 'replace' 完全替换
 * @param data 请求体数据
 */
export const update_digital_employee_metadata_space_api_digital_employees_metadata__agent_id__patch =
  async (
    agent_id: string,
    data: Record<string, unknown>,
    params?: { merge_strategy?: 'deep' | 'replace' }
  ): Promise<ApiResult<Record<string, unknown>>> => {
    const { execute } = useAxios<Record<string, unknown>>(
      `/space-api/digital-employees/metadata/${agent_id}`,
      {
        method: 'PATCH',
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
 * Soft uninstall a digital employee by setting enabled to False.
 *
 * @param agent_id
 */
export const uninstall_digital_employee_space_api_digital_employees_uninstall__agent_id__delete =
  async (agent_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/digital-employees/uninstall/${agent_id}`,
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
 * Get digital employees activity list with pagination.
 * 获取数字员工活跃列表（支持分页）
 *
 * @param page (可选) 页码（从1开始）
 * @param page_size (可选) 每页数量
 * @param include_inactive (可选) 是否包含还未使用过的员工
 */
export const get_digital_employees_activity_space_api_digital_employees_activity_get = async (params?: {
  page?: number
  page_size?: number
  include_inactive?: boolean
}): Promise<ApiResult<AgentActivityResponse>> => {
  const { execute } = useAxios<AgentActivityResponse>(
    `/space-api/digital-employees/activity`,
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
 * List all digital employees with optional filtering by installed status.
 *
 * @param include_uninstalled (可选) Whether to include uninstalled agents
 * @param installed_only (可选) If true, only return installed agents. Takes precedence over include_uninstalled
 */
export const list_digital_employees_space_api_digital_employees_list_get = async (params?: {
  include_uninstalled?: boolean
  installed_only?: boolean
}): Promise<ApiResult<Record<string, unknown>>> => {
  const { execute } = useAxios<Record<string, unknown>>(
    `/space-api/digital-employees/list`,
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

// ==================== external-api ====================

/**
 * External API endpoint for pushing messages to the agent system.
Validates secret key, obtains Keycloak token, and transforms request for internal processing.

Args:
    targetId: Target ID (can be employee ID, human ID, etc.)
    payload: Request payload containing message and metadata
    sk: Secret key for authentication
    format: Output format - "openai" (default, OpenAI-compatible) or "internal" (full event types)
 *
 * @param targetId Target ID (can be employee ID, human ID, etc.)
 * @param format (可选) Output format - 'openai' (default for external API) or 'internal'
 * @param data 请求体数据
 */
export const external_push_api_space_api_external_api__targetId__push_post = async (
  targetId: string,
  data: ExternalPushRequest,
  params?: { format?: string }
): Promise<ApiResult<ExternalPushResponse>> => {
  const { execute } = useAxios<ExternalPushResponse>(
    `/space-api/external-api/${targetId}/push`,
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
 * Complete response external API endpoint for pushing messages and waiting for the final response.
Unlike the streaming endpoint, this waits for the agent processing to complete and returns the final answer.
 *
 * @param targetId Target ID (can be employee ID, human ID, etc.)
 * @param data 请求体数据
 */
export const external_push_complete_api_space_api_external_api__targetId__push_sync_post = async (
  targetId: string,
  data: ExternalPushRequest
): Promise<ApiResult<ExternalSyncResponse>> => {
  const { execute } = useAxios<ExternalSyncResponse>(
    `/space-api/external-api/${targetId}/push/sync`,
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
 * Generates a Keycloak token using password grant and optionally creates or updates an API key.
 *
 * @param data 请求体数据
 */
export const generate_token_for_user_space_api_external_api_admin_generate_token_post = async (
  data: TokenGenerationRequest
): Promise<ApiResult<TokenGenerationResponse>> => {
  const { execute } = useAxios<TokenGenerationResponse>(
    `/space-api/external-api/admin/generate-token`,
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
 * Get token info by secret key.
Returns the user_id, access_token, and sub_id decoded from the access token.
 */
export const get_token_info_space_api_external_api_admin_token_info_get = async (): Promise<
  ApiResult<TokenInfoResponse>
> => {
  const { execute } = useAxios<TokenInfoResponse>(
    `/space-api/external-api/admin/token-info`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Management endpoint to list all API keys.
For administrative purposes only.
 */
export const list_api_keys_space_api_external_api_admin_api_keys_get = async (): Promise<
  ApiResult<ApiKeyListResponse>
> => {
  const { execute } = useAxios<ApiKeyListResponse>(
    `/space-api/external-api/admin/api-keys`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Retrieves the list of available models from the external LLM service.
Returns the models in OpenAI-compatible format.
Filters out:
- Models with prefixes (containing '/')
- Embedding models (containing 'embedding')
 */
export const get_available_models_space_api_external_api_models_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/external-api/models`, httpInstance, {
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
 * External API endpoint for pushing messages to the agent system.
Validates secret key, obtains Keycloak token, and transforms request for internal processing.

Args:
    targetId: Target ID (can be employee ID, human ID, etc.)
    payload: Request payload containing message and metadata
    sk: Secret key for authentication
    format: Output format - "openai" (default, OpenAI-compatible) or "internal" (full event types)
 *
 * @param targetId Target ID (can be employee ID, human ID, etc.)
 * @param format (可选) Output format - 'openai' (default for external API) or 'internal'
 * @param data 请求体数据
 */
export const external_push_api_space_api__targetId__push_post = async (
  targetId: string,
  data: ExternalPushRequest,
  params?: { format?: string }
): Promise<ApiResult<ExternalPushResponse>> => {
  const { execute } = useAxios<ExternalPushResponse>(
    `/space-api/${targetId}/push`,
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
 * Complete response external API endpoint for pushing messages and waiting for the final response.
Unlike the streaming endpoint, this waits for the agent processing to complete and returns the final answer.
 *
 * @param targetId Target ID (can be employee ID, human ID, etc.)
 * @param data 请求体数据
 */
export const external_push_complete_api_space_api__targetId__push_sync_post = async (
  targetId: string,
  data: ExternalPushRequest
): Promise<ApiResult<ExternalSyncResponse>> => {
  const { execute } = useAxios<ExternalSyncResponse>(
    `/space-api/${targetId}/push/sync`,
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
 * Generates a Keycloak token using password grant and optionally creates or updates an API key.
 *
 * @param data 请求体数据
 */
export const generate_token_for_user_space_api_admin_generate_token_post = async (
  data: TokenGenerationRequest
): Promise<ApiResult<TokenGenerationResponse>> => {
  const { execute } = useAxios<TokenGenerationResponse>(
    `/space-api/admin/generate-token`,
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
 * Get token info by secret key.
Returns the user_id, access_token, and sub_id decoded from the access token.
 */
export const get_token_info_space_api_admin_token_info_get = async (): Promise<
  ApiResult<TokenInfoResponse>
> => {
  const { execute } = useAxios<TokenInfoResponse>(`/space-api/admin/token-info`, httpInstance, {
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
 * Management endpoint to list all API keys.
For administrative purposes only.
 */
export const list_api_keys_space_api_admin_api_keys_get = async (): Promise<
  ApiResult<ApiKeyListResponse>
> => {
  const { execute } = useAxios<ApiKeyListResponse>(`/space-api/admin/api-keys`, httpInstance, {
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
 * Retrieves the list of available models from the external LLM service.
Returns the models in OpenAI-compatible format.
Filters out:
- Models with prefixes (containing '/')
- Embedding models (containing 'embedding')
 */
export const get_available_models_space_api_models_get = async (): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/models`, httpInstance, { immediate: false })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== health ====================

/**
 * Simple health check endpoint.
 */
export const health_check_space_api_health_get = async (): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/health`, httpInstance, { immediate: false })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 详细健康检查接口

Args:
    check_external: 是否检查外部服务（mem0等），默认为True

Returns:
    详细的健康检查结果，包括各个组件的状态
 *
 * @param check_external (可选) 
 */
export const detailed_health_check_space_api_health_detailed_get = async (params?: {
  check_external?: boolean
}): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/health/detailed`,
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
 * 获取最近一次健康检查的结果
 */
export const get_health_stats_space_api_health_stats_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/health/stats`, httpInstance, {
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

// ==================== history ====================

/**
 * Retrieves the historical conversation events for a given session_id,
formatted similarly to SSE events and sorted by timestamp.
 *
 * @param session_id The ID of the conversation session.
 */
export const get_conversation_history_space_api_agent_engine_conversations__session_id__history_get =
  async (session_id: string): Promise<ApiResult<ConversationHistoryResponse>> => {
    const { execute } = useAxios<ConversationHistoryResponse>(
      `/space-api/agent-engine/conversations/${session_id}/history`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Deletes specific memory entries from a conversation's history in batch.
 *
 * @param session_id The ID of the conversation session (maps to run_id in memory).
 * @param data (可选) 请求体数据
 */
export const delete_session_memory_entries_space_api_agent_engine_conversations__session_id__history_delete =
  async (session_id: string, data?: BatchDeleteMemoryEntriesRequest): Promise<ApiResult<void>> => {
    const { execute } = useAxios<void>(
      `/space-api/agent-engine/conversations/${session_id}/history`,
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

// ==================== memory ====================

/**
 * Batch delete memories (conversation turns) by their IDs from a specific conversation.
This operation is permanent and will remove data from both the agent's live workspace and the underlying persistent storage.
 *
 * @param target (可选) The ID of the target agent (e.g., employee ID, human ID)
 * @param conv (可选) The session ID (conversation ID) to delete memories from
 * @param targetType (可选) The type of target agent, e.g., 'employee', 'human'. Defaults to 'employee'.
 * @param data (可选) 请求体数据
 */
export const batch_delete_memories_space_api_memory_memories_batch_delete = async (
  data?: BatchMemoryRequest,
  params?: { target: string; conv: string; targetType?: string }
): Promise<ApiResult<MemoryOperationResponse>> => {
  const { execute } = useAxios<MemoryOperationResponse>(
    `/space-api/memory/memories/batch`,
    {
      method: 'DELETE',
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
 * Update a single memory by ID.
Accepts a JSON object with content field in the request body.
Returns structured response with success status, message, and details along with appropriate HTTP status codes.
 *
 * @param memory_id 
 * @param target (可选) The ID of the target agent (e.g., employee ID, human ID)
 * @param targetType (可选) The type of target agent, e.g., 'employee', 'human'. Defaults to 'employee'.
 * @param data 请求体数据
 */
export const update_memory_space_api_memory__memory_id__put = async (
  memory_id: string,
  data: MemoryUpdateSingleRequest,
  params?: { target: string; targetType?: string }
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/memory/${memory_id}`,
    {
      method: 'PUT',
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

// ==================== plugin-callback ====================

/**
 * 通用 Plugin 回调端点

外部系统通过此端点回调 plugin,携带业务数据

**流程**:
1. 验证 callback_id 是否存在
2. 检查回调是否过期或耗尽
3. 调用 plugin 注册的 handler
4. 返回执行结果

**请求示例**:
```bash
curl -X POST http://your-domain/space-api/plugin-callback/{callback_id}       -H "Content-Type: application/json"       -d '{"data": {"key": "value"}}'
```

**响应示例**:
```json
{
  "success": true,
  "callback_id": "user123_session456_plugin789_abc123def456",
  "result": {...},
  "call_count": 1
}
```
 *
 * @param callback_id 回调标识符
 */
export const handle_plugin_callback_space_api_plugin_callback_plugin_callback__callback_id__post =
  async (callback_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/${callback_id}`,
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
 * 查询回调状态

返回回调的详细信息,包括:
- 基本信息 (plugin_id, user_id, session_id 等)
- 状态信息 (是否过期、调用次数等)
- 元数据

**响应示例**:
```json
{
  "callback_id": "user123_session456_plugin789_abc123def456",
  "plugin_id": "my-plugin",
  "user_id": "user123",
  "agent_id": "agent456",
  "session_id": "session456",
  "turn_id": "turn789",
  "metadata": {...},
  "created_at": "2025-01-18T10:00:00",
  "last_accessed_at": "2025-01-18T10:30:00",
  "ttl_seconds": 3600,
  "max_calls": -1,
  "call_count": 5,
  "is_expired": false,
  "is_exhausted": false,
  "can_invoke": true
}
```
 *
 * @param callback_id 回调标识符
 */
export const get_callback_info_space_api_plugin_callback_plugin_callback__callback_id__get = async (
  callback_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-callback/plugin-callback/${callback_id}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * 手动注销回调

用于提前释放不再需要的回调,无需等待自动过期

**使用场景**:
- Plugin 完成任务后主动清理
- 用户取消授权
- 异常情况需要立即清理

**响应示例**:
```json
{
  "success": true,
  "callback_id": "user123_session456_plugin789_abc123def456"
}
```
 *
 * @param callback_id 回调标识符
 */
export const unregister_callback_space_api_plugin_callback_plugin_callback__callback_id__delete =
  async (callback_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/${callback_id}`,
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
 * 查询会话的所有回调

返回指定会话注册的所有回调信息

**响应示例**:
```json
{
  "session_id": "session456",
  "callbacks": [
    {
      "callback_id": "...",
      "plugin_id": "plugin1",
      "can_invoke": true,
      ...
    },
    {
      "callback_id": "...",
      "plugin_id": "plugin2",
      "can_invoke": false,
      ...
    }
  ],
  "total": 2
}
```
 *
 * @param session_id 会话ID
 */
export const get_session_callbacks_space_api_plugin_callback_plugin_callback_session__session_id__callbacks_get =
  async (session_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/session/${session_id}/callbacks`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * 清理会话的所有回调

批量注销指定会话的所有回调

**使用场景**:
- 会话结束时清理资源
- 用户登出时清理

**响应示例**:
```json
{
  "success": true,
  "session_id": "session456",
  "cleaned_count": 5
}
```
 *
 * @param session_id 会话ID
 */
export const cleanup_session_callbacks_space_api_plugin_callback_plugin_callback_session__session_id__callbacks_delete =
  async (session_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/session/${session_id}/callbacks`,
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
 * 获取回调统计信息

返回全局回调统计数据

**响应示例**:
```json
{
  "total_callbacks": 100,
  "active_callbacks": 80,
  "expired_callbacks": 15,
  "exhausted_callbacks": 5,
  "total_sessions": 25,
  "total_users": 10
}
```
 */
export const get_callback_stats_space_api_plugin_callback_plugin_callback_stats_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/stats`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * 手动触发过期回调清理

立即清理所有过期和耗尽的回调

**响应示例**:
```json
{
  "success": true,
  "cleaned_count": 20
}
```
 */
export const cleanup_expired_callbacks_space_api_plugin_callback_plugin_callback_cleanup_expired_post =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/cleanup/expired`,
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
 * 健康检查接口

返回服务状态和基本统计信息
 */
export const callback_health_check_space_api_plugin_callback_plugin_callback_health_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/plugin-callback/plugin-callback/health`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

// ==================== plugin-routes ====================

/**
 * Handle Plugin Route
 *
 * @param plugin_id Plugin ID (tool_id)
 * @param path Plugin route path
 */
export const handle_plugin_route_space_api_plugin_routes__plugin_id___path__delete = async (
  plugin_id: string,
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}/${path}`,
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
 * Handle Plugin Route
 *
 * @param plugin_id Plugin ID (tool_id)
 * @param path Plugin route path
 */
export const handle_plugin_route_space_api_plugin_routes__plugin_id___path__delete_1 = async (
  plugin_id: string,
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}/${path}`,
    {
      method: 'PATCH'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Handle Plugin Route
 *
 * @param plugin_id Plugin ID (tool_id)
 * @param path Plugin route path
 */
export const handle_plugin_route_space_api_plugin_routes__plugin_id___path__delete_2 = async (
  plugin_id: string,
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}/${path}`,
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
 * Handle Plugin Route
 *
 * @param plugin_id Plugin ID (tool_id)
 * @param path Plugin route path
 */
export const handle_plugin_route_space_api_plugin_routes__plugin_id___path__delete_3 = async (
  plugin_id: string,
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}/${path}`,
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
 * Handle Plugin Route
 *
 * @param plugin_id Plugin ID (tool_id)
 * @param path Plugin route path
 */
export const handle_plugin_route_space_api_plugin_routes__plugin_id___path__delete_4 = async (
  plugin_id: string,
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}/${path}`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * List Plugin Routes
 *
 * @param plugin_id Plugin ID (tool_id)
 */
export const list_plugin_routes_space_api_plugin_routes__plugin_id__get = async (
  plugin_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/plugin-routes/${plugin_id}`, httpInstance, {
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
 * Delete Plugin Routes
 *
 * @param plugin_id Plugin ID (tool_id)
 */
export const delete_plugin_routes_space_api_plugin_routes__plugin_id__delete = async (
  plugin_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/plugin-routes/${plugin_id}`,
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
 * Get Route Stats
 */
export const get_route_stats_space_api_plugin_routes_stats_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/plugin-routes-stats`, httpInstance, {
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

// ==================== polish ====================

/**
 * Receives text and a polishing type, then returns the polished text.
Supports custom prompts for flexible text polishing requirements.
 *
 * @param data 请求体数据
 */
export const polish_text_endpoint_space_api_agent_engine_polish_text_post = async (
  data: PolishTextRequest
): Promise<ApiResult<PolishTextResponse>> => {
  const { execute } = useAxios<PolishTextResponse>(
    `/space-api/agent-engine/polish-text`,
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
 * Initiates streaming text polishing process.
Returns an ID and polling URL that can be used to access the streaming response.
 *
 * @param data 请求体数据
 */
export const initiate_polish_stream_space_api_agent_engine_polish_text_stream_post = async (
  data: PolishTextStreamRequest
): Promise<ApiResult<InitiatePolishStreamResponse>> => {
  const { execute } = useAxios<InitiatePolishStreamResponse>(
    `/space-api/agent-engine/polish-text/stream`,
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
 * Streams the text polishing events for the given SSE trigger ID.
Returns a streaming response with Server-Sent Events.
 *
 * @param sse_trigger_id The ID for this specific polish streaming task.
 */
export const stream_polish_events_space_api_agent_engine_polish_text_stream__sse_trigger_id__get =
  async (sse_trigger_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/agent-engine/polish-text/stream/${sse_trigger_id}`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Aborts a running polish streaming task.
 *
 * @param sse_trigger_id The ID for the polish streaming task to abort.
 */
export const abort_polish_stream_space_api_agent_engine_polish_text_stream__sse_trigger_id__delete =
  async (sse_trigger_id: string): Promise<ApiResult<void>> => {
    const { execute } = useAxios<void>(
      `/space-api/agent-engine/polish-text/stream/${sse_trigger_id}`,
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

// ==================== semantic-task ====================

/**
 * 执行语义任务接口

支持传入自定义的输出schema和提示词。
- 任务将在后台执行，此接口立即返回一个任务ID。
- 客户端可以使用此任务ID通过SSE或其他方式接收结果。
 *
 * @param data 请求体数据
 */
export const execute_semantic_task_space_api_semantic_semantic_task_post = async (
  data: SemanticTaskRequest
): Promise<ApiResult<SemanticTaskResponse>> => {
  const { execute } = useAxios<SemanticTaskResponse>(
    `/space-api/semantic/semantic-task`,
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
 * 获取语义任务的示例
 */
export const get_semantic_task_examples_space_api_semantic_semantic_task_examples_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/semantic/semantic-task/examples`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * 获取输出schema的模板格式
 */
export const get_schema_template_space_api_semantic_semantic_task_schema_template_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/semantic/semantic-task/schema-template`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

// ==================== static-files ====================

/**
 * 提供工作空间目录中的静态文件服务（公开访问，无需认证）。

Args:
    file_path: 工作空间内文件的相对路径 (格式: user_id/session_id/filename)
    download: 如果为 True，强制下载而不是内联显示
 *
 * @param file_path 文件的相对路径
 * @param download (可选) Union type for null
 */
export const serve_workspace_file_space_api_static_workspace_files__file_path__get = async (
  file_path: string,
  params?: { download?: boolean | unknown }
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/${file_path}`,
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
 * 删除工作空间中的文件。

Args:
    file_path: 工作空间内文件的相对路径 (格式: user_id/session_id/filename)
    user_id: 从JWT token中自动提取的用户ID

Returns:
    删除操作结果
 *
 * @param file_path 文件的相对路径
 */
export const delete_workspace_file_space_api_static_workspace_files__file_path__delete = async (
  file_path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/${file_path}`,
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
 * 列出当前认证用户的文件列表。

Args:
    session_id: 可选，如果提供则只列出该会话的文件
    user_id: 从JWT token中自动提取的用户ID

Returns:
    包含文件列表、数量等信息的JSON响应
 *
 * @param session_id (可选) Union type for null
 */
export const list_user_files_space_api_static_workspace_files_user_list_get = async (params?: {
  session_id?: string | unknown
}): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/user/list`,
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
 * 创建或更新工作空间文件（JSON请求版本）。

此端点接受JSON格式的请求体，适合程序化调用。
自动处理 URL 编码的内容（如 %0A 会转换为换行符）。

支持两种写入模式：
1. 全量写入（默认，append=False）：
   - overwrite=True: 覆盖已存在的文件
   - overwrite=False: 文件存在时自动重命名（如 file.txt -> file_1.txt）
2. 追加写入（append=True）：
   - 在文件末尾追加内容（高性能O(1)操作，无需读取整个文件）
   - 文件不存在时自动创建
   - update_metadata=False: 不更新元数据（适合stream中间chunk）
   - update_metadata=True: 更新元数据（适合stream结束时）

Args:
    request: 包含文件信息的JSON请求体
    user_id: 从JWT token中自动提取的用户ID

Returns:
    包含文件URL和信息的JSON响应

Examples:
    # 全量写入（创建新文件）
    {"session_id": "s1", "filename": "report.md", "content": "# Report"}

    # 全量写入（覆盖已存在文件）
    {"session_id": "s1", "filename": "report.md", "content": "# New", "overwrite": true}

    # 追加写入（stream模式）
    {"session_id": "s1", "filename": "report.md", "content": "chunk1", "append": true}
    {"session_id": "s1", "filename": "report.md", "content": "chunk2", "append": true}
    {"session_id": "s1", "filename": "report.md", "content": "", "append": true, "update_metadata": true}
 *
 * @param data 请求体数据
 */
export const write_workspace_file_json_space_api_static_workspace_files_write_json_post = async (
  data: FileWriteRequest
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/write/json`,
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
 * 创建或更新工作空间文件（表单数据版本）。

此端点用于程序化写入文本文件内容。如果需要上传二进制文件，请使用 /upload 端点。

支持两种写入模式：
1. 全量写入（默认，append=false）：
   - overwrite=true: 覆盖已存在的文件
   - overwrite=false: 文件存在时自动重命名（如 file.txt -> file_1.txt）
2. 追加写入（append=true）：
   - 在文件末尾追加内容（高性能O(1)操作，无需读取整个文件）
   - 文件不存在时自动创建
   - update_metadata=false: 不更新元数据（适合stream中间chunk）
   - update_metadata=true: 更新元数据（适合stream结束时）

Args:
    session_id: 会话ID
    filename: 文件名
    content: 文件内容（文本）
    metadata: 可选的元数据（JSON格式）
    overwrite: 是否覆盖已存在的文件，默认False（会自动重命名）
    append: 是否追加模式（默认False：全量写入）
    update_metadata: 追加模式下是否更新元数据（默认False：延迟更新）
    user_id: 从JWT token中自动提取的用户ID

Returns:
    包含文件URL和信息的JSON响应
 *
 * @param data 请求体数据
 */
export const write_workspace_file_space_api_static_workspace_files_write_post = async (
  data: Body_write_workspace_file_space_api_static_workspace_files_write_post
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/write`,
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
 * 上传文件到工作空间（支持文本和二进制文件）。

此端点用于上传文件，支持二进制文件如图片、PDF等。
如果只需要写入文本内容，可以使用 /write 端点。

Args:
    session_id: 会话ID
    file: 上传的文件
    metadata: 可选的元数据（JSON格式）
    overwrite: 是否覆盖已存在的文件，默认False（会自动重命名）
    user_id: 从JWT token中自动提取的用户ID

Returns:
    包含文件URL和信息的JSON响应
 *
 * @param data 请求体数据
 */
export const upload_workspace_file_space_api_static_workspace_files_upload_post = async (
  data: Body_upload_workspace_file_space_api_static_workspace_files_upload_post
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/upload`,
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

// ==================== tool-invoke ====================

/**
 * Get list of available tools for the specified agent.

This endpoint returns all tools configured for the agent, including their
names, descriptions, and input schemas. Tools are extracted from the agent's
metadata configuration.

Authentication:
    - SK Header: For external system integration (priority)
    - Authorization Header: For frontend/internal systems (fallback)

Args:
    agent_id: Target agent ID
    sk: Optional SK header for authentication
    authorization: Optional Authorization header (Bearer token)
    level: Optional filter by agent level
    service: Optional filter by service/plugin name
    
Returns:
    ToolListResponse with list of available tools
 *
 * @param agent_id Target agent ID
 * @param level (可选) Filter by agent level (employee, human, industry, etc.)
 * @param service (可选) Filter by service/plugin name
 */
export const list_tools_space_api_tools__agent_id__get = async (
  agent_id: string,
  params?: { level?: string | unknown; service?: string | unknown }
): Promise<ApiResult<ToolListResponse>> => {
  const { execute } = useAxios<ToolListResponse>(
    `/space-api/tools/${agent_id}`,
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
 * Invoke a tool directly via external API.

This endpoint supports two modes based on `enable_post_processing`:

- **Sync mode** (`enable_post_processing: false`): 
  Tool is executed synchronously and result is returned directly in the response.
  No SSE streaming needed.
  
- **Async mode** (`enable_post_processing: true`, default): 
  Tool is executed and Agent processes the result. 
  Returns SSE pulling URL for streaming response.

- **Sync-wait mode** (`enable_post_processing: true`, `stream: false`):
  Tool is executed and Agent processes the result, then waits for the final response
  and returns it directly (no SSE pulling).

Authentication:
    - SK Header: For external system integration (priority)
    - Authorization Header: For frontend/internal systems (fallback)

Args:
    agent_id: Target agent ID to process the tool invocation
    payload: Tool invocation request containing tool_name, arguments, etc.
    sk: Optional SK header for authentication
    authorization: Optional Authorization header (Bearer token)
    format: Output format for SSE stream (only used in async mode)
    
Returns:
    ToolInvokeResponse with either:
    - Sync mode: tool_result, tool_name, duration_seconds
    - Sync-wait mode: answer, duration_seconds
    - Async mode: id (SSE trigger), pulling URL
 *
 * @param agent_id Target agent ID
 * @param format (可选) Output format - 'openai' (default) or 'internal'
 * @param data 请求体数据
 */
export const invoke_tool_space_api_tools__agent_id__invoke_post = async (
  agent_id: string,
  data: ToolInvokeRequest,
  params?: { format?: string }
): Promise<ApiResult<ToolInvokeResponse>> => {
  const { execute } = useAxios<ToolInvokeResponse>(
    `/space-api/tools/${agent_id}/invoke`,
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
 * Stream Tool Invocation
 *
 * @param agent_id Target agent ID
 * @param invocation_id Invocation pulling id
 */
export const stream_tool_invocation_space_api_tools__agent_id__invocations__invocation_id__stream_get =
  async (agent_id: string, invocation_id: string): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/tools/${agent_id}/invocations/${invocation_id}/stream`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

// ==================== wechat-invoice-viewer ====================

/**
 * 代理GET请求到Python HTTP服务器
支持路径:
- / 或 /index.html - 主页
- /api/get_jssdk_config - 获取JS-SDK配置
 *
 * @param path 
 */
export const proxy_get_space_api_wechat_invoice_viewer__path__get = async (
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat-invoice-viewer/${path}`, httpInstance, {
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
 * 代理POST请求到Python HTTP服务器
支持路径:
- /api/get_invoice_details - 查询发票详情
 *
 * @param path 
 */
export const proxy_post_space_api_wechat_invoice_viewer__path__post = async (
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/wechat-invoice-viewer/${path}`,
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
 * 处理OPTIONS预检请求
 *
 * @param path
 */
export const proxy_options_space_api_wechat_invoice_viewer__path__options = async (
  path: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat-invoice-viewer/${path}`, httpInstance, {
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
 * 主页 - 返回HTML页面
 */
export const index_space_api_wechat_invoice_viewer__get = async (): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat-invoice-viewer/`, httpInstance, {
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

// ==================== wechat-plugin ====================

/**
 * 微信OAuth授权回调接口
URL: /space-api/wechat/auth/callback?code=xxx&state=xxx

微信会在用户授权后重定向到此URL,携带code和state参数
 */
export const wechat_auth_callback_space_api_wechat_auth_callback_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat/auth/callback`, httpInstance, {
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
 * 健康检查接口
 */
export const wechat_plugin_health_space_api_wechat_health_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat/health`, httpInstance, {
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
 * 调试接口:查看当前会话
 */
export const debug_sessions_space_api_wechat_debug_sessions_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/space-api/wechat/debug/sessions`, httpInstance, {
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

// ==================== workspace ====================

/**
 * Get workspace state for a specific conversation session and agent.
 *
 * @param conv The ID of the conversation session.
 * @param target (可选) Agent identifier for the agent instance.
 * @param targetType (可选) Target type for the agent instance.
 * @param user_id (可选) Optional user ID. If not provided, will be extracted from token.
 */
export const get_workspace_state_space_api_agent_engine_conversations__conv__workspace_state_get =
  async (
    conv: string,
    params?: { target: string; targetType: string; user_id?: string | unknown }
  ): Promise<ApiResult<WorkspaceStateResponse>> => {
    const { execute } = useAxios<WorkspaceStateResponse>(
      `/space-api/agent-engine/conversations/${conv}/workspace/state`,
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
 * Retrieves the long-term memory state for a specific agent.
 *
 * @param target Agent identifier for the agent instance.
 * @param targetType (可选) Target type for the agent instance.
 */
export const get_agent_long_term_memory_space_api_agent_engine_agents__target__long_term_memory_get =
  async (
    target: string,
    params?: { targetType: string }
  ): Promise<ApiResult<LongTermMemoryState>> => {
    const { execute } = useAxios<LongTermMemoryState>(
      `/space-api/agent-engine/agents/${target}/long-term-memory`,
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
 * Delete a specific turn (either user input or agent response) from a conversation.
 *
 * @param conv The ID of the conversation session.
 * @param target (可选) Agent identifier for the agent instance.
 * @param targetType (可选) Target type for the agent instance.
 * @param turnId (可选) The ID of the turn to delete.
 * @param turnType (可选) The type of the turn to delete ('user' or 'agent').
 */
export const delete_conversation_turn_space_api_agent_engine_conversations__conv__workspace_turn_delete =
  async (
    conv: string,
    params?: { target: string; targetType: string; turnId: string; turnType: string }
  ): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/agent-engine/conversations/${conv}/workspace/turn`,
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
 * Add an agent response to a specific conversation's workspace runtime context
and save it to episodic storage for data consistency.
 *
 * @param conv The ID of the conversation session.
 * @param data 请求体数据
 */
export const add_agent_response_space_api_agent_engine_conversations__conv__workspace_agent_response_post =
  async (
    conv: string,
    data: AddAgentResponseRequest
  ): Promise<ApiResult<AddAgentResponseResponse>> => {
    const { execute } = useAxios<AddAgentResponseResponse>(
      `/space-api/agent-engine/conversations/${conv}/workspace/agent-response`,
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
 * Add segment to session storage without affecting agent context.

The segment will be:
- Stored in episodic storage
- Visible in history API (if includeInHistory=true)
- NOT included in agent conversation context
 *
 * @param conv The ID of the conversation session.
 * @param data 请求体数据
 */
export const add_non_context_segment_space_api_agent_engine_conversations__conv__workspace_non_context_segment_post =
  async (
    conv: string,
    data: AddCustomSegmentRequest
  ): Promise<ApiResult<AddCustomSegmentResponse>> => {
    const { execute } = useAxios<AddCustomSegmentResponse>(
      `/space-api/agent-engine/conversations/${conv}/workspace/non-context-segment`,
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

// ==================== workspace-files ====================

/**
 * Browse user workspace files and directories with filtering, sorting, and pagination.

This endpoint provides secure file listing with:
- Path traversal protection
- Hidden/sensitive file filtering
- File type filtering
- File source filtering (user_upload, agent_content, agent_reference)
- Agent ID filtering
- Agent type filtering (defaults to agent_type='employee' if not specified)
- Keyword filtering by filename (case-insensitive fuzzy search)
- Item type filtering (file or directory)
- Sorting by name, size, or modification time
- Pagination support
- Optional recursive listing with depth control

Returns:
    BrowseResponse containing:
    - current_path: Current directory path
    - parent_path: Parent directory path (if not root)
    - items: List of files and directories
    - pagination: Pagination metadata
    - stats: Directory statistics (file count, total size, etc.)
 *
 * @param path (可选) Path relative to user workspace
 * @param recursive (可选) Include subdirectories
 * @param include_hidden (可选) Include hidden files
 * @param file_types (可选) Filter by file extensions
 * @param sort_by (可选) Sort field
 * @param sort_order (可选) Sort order
 * @param page (可选) Page number
 * @param page_size (可选) Items per page
 * @param depth (可选) Maximum recursion depth
 * @param file_source (可选) Filter by file source type
 * @param agent_id (可选) Filter by agent ID
 * @param agent_type (可选) Filter by agent type. If None, only returns items with agent_type='employee' by default
 * @param search_keyword (可选) Keyword to filter files by filename (case-insensitive fuzzy search)
 * @param item_type (可选) Filter by item type (file or directory)
 */
export const browse_workspace_space_api_static_workspace_files_browse_get = async (params?: {
  path?: string
  recursive?: boolean
  include_hidden?: boolean
  file_types?: string[] | unknown
  sort_by?: string
  sort_order?: string
  page?: number
  page_size?: number
  depth?: number
  file_source?: 'user_upload' | 'agent_content' | 'agent_reference' | unknown
  agent_id?: string | unknown
  agent_type?: string | unknown
  search_keyword?: string | unknown
  item_type?: 'file' | 'directory' | unknown
}): Promise<ApiResult<BrowseResponse>> => {
  const { execute } = useAxios<BrowseResponse>(
    `/space-api/static/workspace-files/browse`,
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
 * Get statistics for a workspace directory.

Returns detailed statistics including:
- Total number of files
- Total number of directories
- Total size in bytes
- File type breakdown
- Largest files
- Recently modified files
 *
 * @param path (可选) Path relative to user workspace
 * @param user_id (可选) Optional user ID override
 */
export const get_workspace_stats_space_api_static_workspace_files_stats_get = async (params?: {
  path?: string
  user_id?: string | unknown
}): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/space-api/static/workspace-files/stats`,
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
 * Invalidate the directory cache for the current user.

This endpoint should be called after file operations (create, delete, move)
to ensure the directory listings are up-to-date.
 *
 * @param user_id (可选) Optional user ID override
 */
export const invalidate_cache_space_api_static_workspace_files_cache_invalidate_post =
  async (params?: { user_id?: string | unknown }): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/space-api/static/workspace-files/cache/invalidate`,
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
 * 重命名工作空间文件

标识策略:
- user_upload / agent_content: 仅需 url
- agent_reference: 必需 url + reference_name

此endpoint会自动处理以下操作:
1. 根据 file_source 选择适当的重命名策略
2. 更新文件名和相关元数据
3. 刷新缓存以确保目录列表是最新的

Returns:
    RenameFileResponse containing success status, old/new URLs, and file paths
 *
 * @param data 请求体数据
 */
export const rename_file_space_api_static_workspace_files_rename_post = async (
  data: RenameFileRequest
): Promise<ApiResult<RenameFileResponse>> => {
  const { execute } = useAxios<RenameFileResponse>(
    `/space-api/static/workspace-files/rename`,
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
 * 删除工作空间文件（支持单个和批量删除）

标识策略:
- user_upload / agent_content: 仅需 url
- agent_reference: 必需 url + reference_name

支持两种模式:
1. 批量删除: 提供 files 列表
2. 单个删除: 提供 url + file_source + reference_name (向后兼容)

此endpoint会自动处理以下操作:
1. 根据 file_source 选择适当的删除策略
2. 删除文件及其相关元数据
3. 刷新缓存以确保目录列表是最新的

Returns:
    DeleteFileResponse containing success status, deleted file/URL lists, and failed items
 *
 * @param data (可选) 请求体数据
 */
export const delete_file_space_api_static_workspace_files_delete_delete = async (
  data?: DeleteFileRequest
): Promise<ApiResult<DeleteFileResponse>> => {
  const { execute } = useAxios<DeleteFileResponse>(
    `/space-api/static/workspace-files/delete`,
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
