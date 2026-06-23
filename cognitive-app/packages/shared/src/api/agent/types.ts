/**
 * Agent API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

/**
 * 添加Agent响应到workspace的请求模型
 */
export interface AddAgentResponseRequest {
  /** Agent标识符(agent_id) */
  target: string
  /** Turn标识符 */
  turnId: string
  /** Agent响应文本 */
  response: string
  /** 响应类型 */
  responseType?: string
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
  /** Union type for null */
  skillName?: string | unknown
  /** Union type for null */
  skillParameters?: Record<string, unknown> | unknown
  /** Union type for null */
  executionTime?: number | unknown
  /** Union type for null */
  status?: string | unknown
}

/**
 * 添加Agent响应的返回模型
 */
export interface AddAgentResponseResponse {
  /** 操作是否成功 */
  success: boolean
  /** 操作结果消息 */
  message: string
  /** Turn标识符 */
  turnId: string
  /** 操作时间戳 */
  timestamp: string
}

/**
 * Request model for adding segments to session storage without affecting agent context
 */
export interface AddCustomSegmentRequest {
  /** Required: links to conversation turn */
  turnId: string
  /** Required: agent identifier */
  agentId: string
  /** Array of segments with different types */
  segments: SegmentItem[]
  /** Union type for null */
  timestamp?: string | unknown
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
  /** Whether to show in history (default: yes) */
  includeInHistory?: boolean
  /** Whether to save to storage (default: yes) */
  persistToStorage?: boolean
}

/**
 * Response model for non-context segment addition
 */
export interface AddCustomSegmentResponse {
  /** 操作是否成功 */
  success: boolean
  /** 操作结果消息 */
  message: string
  /** Turn标识符 */
  turnId: string
  /** 操作时间戳 */
  timestamp: string
  /** Union type for null */
  segmentId?: string | unknown
}

/**
 * AgentMemoryItem
 */
export interface AgentMemoryItem {
  id: string
  content: string
  /** Union type for null */
  score?: number | unknown
  /** Union type for null */
  timestamp?: string | unknown
  /** Union type for null */
  agent_id?: string | unknown
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
}

/**
 * ApiKeyListResponse
 */
export interface ApiKeyListResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** List of API keys */
  data: ApiKeyResponse[]
}

/**
 * ApiKeyResponse
 */
export interface ApiKeyResponse {
  id: number
  /** Secret key (masked for security) */
  secret_key: string
  user_id: string
  /** Union type for null */
  token?: string | unknown
  /** Union type for null */
  description?: string | unknown
  is_active: boolean
  created_at: string
  updated_at: string
  /** Union type for null */
  last_used_at?: string | unknown
  /** Union type for null */
  expires_at?: string | unknown
  /** Union type for null */
  valid_duration_days?: number | unknown
  is_expired: boolean
  is_valid: boolean
}

/**
 * AudioSegment
 */
export interface AudioSegment {
  type: string
  'in-audios': Record<string, unknown>[]
}

/**
 * BatchDeleteMemoryEntriesRequest
 */
export interface BatchDeleteMemoryEntriesRequest {
  memory_ids: string[]
}

/**
 * Request model for batch memory operations
 */
export interface BatchMemoryRequest {
  /** List of memory IDs to operate on */
  memory_ids: string[]
}

/**
 * Body_upload_workspace_file_space_api_static_workspace_files_upload_post
 */
export interface Body_upload_workspace_file_space_api_static_workspace_files_upload_post {
  /** 会话ID */
  session_id: string
  /** 要上传的文件 */
  file: Blob | File
  /** Union type for null */
  metadata?: string | unknown
  /** 是否覆盖已存在的文件 */
  overwrite?: boolean
}

/**
 * Body_write_workspace_file_space_api_static_workspace_files_write_post
 */
export interface Body_write_workspace_file_space_api_static_workspace_files_write_post {
  /** 会话ID */
  session_id: string
  /** 文件名 */
  filename: string
  /** 文件内容 */
  content: string
  /** Union type for null */
  metadata?: string | unknown
  /** 是否覆盖已存在的文件 */
  overwrite?: boolean
  /** 是否追加模式（默认False：全量写入） */
  append?: boolean
  /** 追加模式下是否更新元数据（默认False：延迟更新） */
  update_metadata?: boolean
}

/**
 * Response model for browse endpoint.
 */
export interface BrowseResponse {
  success?: boolean
  data?: Record<string, unknown>
}

/**
 * ChatPayload
 */
export interface ChatPayload {
  mode: string
  type: string
  target: string
  targetType: string
  /** Union type for null */
  accountId?: string | unknown
  emitter: string
  conv: string
  segments: Segment[]
  /** Union type for null */
  extend?: Extend | unknown
  /** Union type for null */
  source?: string | unknown
  /** Union type for null */
  id?: string | unknown
  /** Union type for null */
  token?: string | unknown
  /** Union type for null */
  direct_metadata?: Record<string, unknown> | unknown
  /** Union type for null */
  trainedHumanId?: string | unknown
}

/**
 * ConversationHistoryResponse
 */
export interface ConversationHistoryResponse {
  history: HistoricalEventResponseItem[]
}

/**
 * ConversationItem
 */
export interface ConversationItem {
  id: string
  name: string
  /** Union type for null */
  visitor?: string | unknown
  /** Union type for null */
  employee?: string | unknown
  /** Union type for null */
  referent?: string | unknown
  /** Union type for null */
  detail?: string | unknown
  /** Union type for null */
  internet_status?: boolean | unknown
  /** Union type for null */
  deep_search?: boolean | unknown
  created_at: string
  /** Union type for null */
  created_by?: string | unknown
  updated_at: string
  /** Union type for null */
  updated_by?: string | unknown
  /** Union type for null */
  first_edit?: boolean | unknown
}

/**
 * ConversationListResponse
 */
export interface ConversationListResponse {
  offset: number
  limit: number
  /** Union type for null */
  orders?: string[] | unknown
  countable?: boolean
  total: number
  result: ConversationItem[]
  page_number?: number
}

/**
 * CreateConversationRequest
 */
export interface CreateConversationRequest {
  /** name or title */
  name: string
  /** List of member IDs */
  members: string[]
}

/**
 * CreateConversationResponse
 */
export interface CreateConversationResponse {
  id: string
  name: string
  /** Union type for null */
  visitor?: string | unknown
  /** Union type for null */
  employee?: string | unknown
  /** Union type for null */
  referent?: string | unknown
  /** Union type for null */
  detail?: string | unknown
  /** Union type for null */
  internet_status?: boolean | unknown
  /** Union type for null */
  deep_search?: boolean | unknown
  created_at: string
  /** Union type for null */
  created_by?: string | unknown
  updated_at: string
  /** Union type for null */
  updated_by?: string | unknown
  /** Union type for null */
  first_edit?: boolean | unknown
}

/**
 * CsvSegment
 */
export interface CsvSegment {
  type: string
  'in-csv': Record<string, unknown>[]
}

/**
 * 单个文件删除项

标识策略:
- user_upload / agent_content: 仅需 url
- agent_reference: 必需 url + reference_name
 */
export interface DeleteFileItem {
  /** Browse API 返回的完整 URL (所有类型必需) */
  url: string
  /** 文件来源类型 */
  file_source: 'user_upload' | 'agent_content' | 'agent_reference'
  /** Union type for null */
  reference_name?: string | unknown
}

/**
 * 删除文件请求（支持批量操作）

支持两种模式:
1. 批量删除: 提供 files 列表
2. 单个删除: 提供 url + file_source + reference_name (向后兼容)
 */
export interface DeleteFileRequest {
  /** Union type for null */
  files?: DeleteFileItem[] | unknown
  /** Union type for null */
  url?: string | unknown
  /** Union type for null */
  file_source?: 'user_upload' | 'agent_content' | 'agent_reference' | unknown
  /** Union type for null */
  reference_name?: string | unknown
}

/**
 * 删除文件响应
 */
export interface DeleteFileResponse {
  success: boolean
  message: string
  /** 被删除的文件路径列表 */
  deleted_files?: string[]
  /** 被删除的文件 URL 列表 */
  deleted_urls?: string[]
  /** 删除失败的项目列表 */
  failed_items?: Record<string, unknown>[]
}

/**
 * DocsSegment
 */
export interface DocsSegment {
  type: string
  'in-docs': Record<string, unknown>[]
}

/**
 * EpisodicMemoryItem
 */
export interface EpisodicMemoryItem {
  id: string
  turn: number
  userInput: string
  agentResponse: string
  /** Union type for null */
  timestamp?: string | unknown
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
}

/**
 * Extend
 */
export interface Extend {
  /** Union type for null */
  internetStatus?: boolean | unknown
}

/**
 * ExternalExtend
 */
export interface ExternalExtend {
  /** Union type for null */
  isUserMemory?: boolean | unknown
  /** Union type for null */
  isAgentMemory?: boolean | unknown
  /** Union type for null */
  isEpisodicMemory?: boolean | unknown
  /** Union type for null */
  deepSearch?: boolean | unknown
  /** Union type for null */
  internetStatus?: boolean | unknown
  /** Union type for null */
  isCitation?: boolean | unknown
  /** Union type for null */
  outputSchema?: Record<string, unknown> | unknown
  /** Union type for null */
  earlyOutput?: Record<string, unknown> | unknown
  /** Union type for null */
  predefinedPlan?: PlanStep[] | unknown
}

/**
 * ExternalParams
 */
export interface ExternalParams {
  /** Flow type, fixed value */
  flows?: string
}

/**
 * ExternalPushRequest
 */
export interface ExternalPushRequest {
  /** Main text content */
  content: string
  params?: ExternalParams
  /** Conversation ID */
  conv: string
  /** Union type for null */
  extend?: ExternalExtend | unknown
  /** Union type for null */
  uploads?: Record<string, Record<string, unknown>[]> | unknown
}

/**
 * ExternalPushResponse
 */
export interface ExternalPushResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Response data containing id and pulling URL */
  data: Record<string, string>
}

/**
 * ExternalSyncResponse
 */
export interface ExternalSyncResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Response data containing the final answer and session info */
  data: Record<string, unknown>
}

/**
 * 文件写入请求模型

支持两种写入模式：
1. 全量写入（默认）：overwrite=True 覆盖文件，overwrite=False 自动重命名
2. 追加写入：append=True 在文件末尾追加内容（高性能，适合stream场景）

注意：append 和 overwrite 互斥，当 append=True 时，overwrite 参数被忽略
 */
export interface FileWriteRequest {
  session_id: string
  filename: string
  content: string
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
  overwrite?: boolean
  append?: boolean
  update_metadata?: boolean
}

/**
 * FormSegment
 */
export interface FormSegment {
  type: string
  'in-forms': Record<string, unknown>[]
}

/**
 * HTTPValidationError
 */
export interface HTTPValidationError {
  detail?: ValidationError[]
}

/**
 * HistoricalEventData
 */
export interface HistoricalEventData {
  status: string
  segments: Record<string, unknown>[]
  timestamp: string
}

/**
 * HistoricalEventResponseItem
 */
export interface HistoricalEventResponseItem {
  id: string
  code: number
  data: HistoricalEventData
  /** Union type for null */
  turn_id?: string | unknown
}

/**
 * ImageSegment
 */
export interface ImageSegment {
  type: string
  'in-images': Record<string, unknown>[]
}

/**
 * InitiatePolishStreamResponse
 */
export interface InitiatePolishStreamResponse {
  /** The ID for streaming the polishing process. */
  id: string
  /** The complete URL for accessing the streaming response. */
  pulling: string
  /** Status message about the polishing initiation. */
  message?: string
}

/**
 * LinksSegment
 */
export interface LinksSegment {
  type: string
  'in-links': Record<string, unknown>[]
}

/**
 * LongTermMemoryState
 */
export interface LongTermMemoryState {
  userMemory?: UserMemoryItem[]
  agentMemory?: AgentMemoryItem[]
  toolParameters?: ToolParameterConfig[]
}

/**
 * Response model for memory operations
 */
export interface MemoryOperationResponse {
  success: boolean
  processed_count: number
  failed_count: number
  details?: Record<string, unknown>
  errors?: Record<string, string>[]
}

/**
 * Request model for updating a single memory via PUT endpoint
 */
export interface MemoryUpdateSingleRequest {
  /** New content for the memory */
  content: string
}

/**
 * MessageRequest
 */
export interface MessageRequest {
  /** Union type for null */
  user_id?: string | unknown
  /** Union type for null */
  agent_id?: string | unknown
  /** List of message segments, each with a specific type and corresponding data. */
  segments:
    | TextSegment
    | ImageSegment
    | XlsxSegment
    | DocsSegment
    | CsvSegment
    | LinksSegment
    | VideoSegment
    | AudioSegment
    | FormSegment[]
  /** Union type for null */
  mode?: string | unknown
  /** Union type for null */
  type?: string | unknown
  /** Union type for null */
  target?: string | unknown
  /** Union type for null */
  targetType?: string | unknown
  /** Union type for null */
  accountId?: string | unknown
  /** Union type for null */
  emitter?: string | unknown
  /** Union type for null */
  conv?: string | unknown
  /** Union type for null */
  extend?: Record<string, unknown> | unknown
  /** Union type for null */
  token?: string | unknown
  /** Union type for null */
  direct_metadata?: Record<string, unknown> | unknown
  /** Union type for null */
  trainedHumanId?: string | unknown
}

/**
 * Represents a single step in a plan with distinct sections for clarity.
It can be structured as a tree.
 */
export interface PlanStep {
  /** Unique identifier for the step. */
  id?: string
  /** The title or main goal of the step (e.g., 'Step 1: Extract text'). */
  title: string
  /** Union type for null */
  details?: string | unknown
  /** A list of tool names required for this step (e.g., ['file_reader', 'file_writer']). */
  requirements?: string[]
  /** A description of the expected output or result of this step. */
  expected_output: string
  /** Union type for null */
  branching_logic_description?: string | unknown
  /** A list of child step IDs, forming a tree. */
  children?: string[]
}

/**
 * PolishTextRequest
 */
export interface PolishTextRequest {
  /** The text to be polished. */
  text: string
  /** The type of polishing to apply. Options: 'quick_polish', 'expand', 'concise', 'formal', 'natural', 'emotional', 'humorous', 'casual', 'custom'. Defaults to 'quick_polish'. */
  polish_type?: string
  /** Union type for null */
  custom_prompt?: string | unknown
}

/**
 * PolishTextResponse
 */
export interface PolishTextResponse {
  original_text: string
  polished_text: string
  /** Indicates whether a custom prompt was used for polishing. */
  used_custom_prompt?: boolean
}

/**
 * PolishTextStreamRequest
 */
export interface PolishTextStreamRequest {
  /** The text to be polished. */
  text: string
  /** The type of polishing to apply. Options: 'quick_polish', 'expand', 'concise', 'formal', 'natural', 'emotional', 'humorous', 'casual', 'custom'. Defaults to 'quick_polish'. */
  polish_type?: string
  /** Union type for null */
  custom_prompt?: string | unknown
}

/**
 * 重命名文件请求

标识策略:
- user_upload / agent_content: 仅需 url
- agent_reference: 必需 url + reference_name
 */
export interface RenameFileRequest {
  /** Browse API 返回的完整 URL (所有类型必需) */
  url: string
  /** 新的显示名称 */
  new_name: string
  /** 文件来源类型 */
  file_source: 'user_upload' | 'agent_content' | 'agent_reference'
  /** Union type for null */
  reference_name?: string | unknown
}

/**
 * 重命名文件响应
 */
export interface RenameFileResponse {
  success: boolean
  message: string
  /** Union type for null */
  old_url?: string | unknown
  /** Union type for null */
  new_url?: string | unknown
  /** Union type for null */
  file_path?: string | unknown
}

/**
 * RetrievedMemoryItem
 */
export interface RetrievedMemoryItem {
  id: string
  content: string
  /** Union type for null */
  score?: number | unknown
  /** Union type for null */
  agent_id?: string | unknown
  /** Union type for null */
  user_id?: string | unknown
  /** Union type for null */
  run_id?: string | unknown
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
  /** Union type for null */
  created_at?: string | unknown
  /** Union type for null */
  updated_at?: string | unknown
  /** Union type for null */
  timestamp?: string | unknown
  /** Union type for null */
  source?: string | unknown
}

/**
 * RuntimeContextState
 */
export interface RuntimeContextState {
  relevantMemoriesRetrieved?: RetrievedMemoryItem[]
  /** Union type for null */
  currentPlan?: string | unknown
  toolInteractions?: ToolInteraction[]
}

/**
 * Segment
 */
export interface Segment {
  type: string
  /** Union type for null */
  text?: string | unknown
  /** Union type for null */
  textHTML?: string | unknown
}

/**
 * Individual segment item with type and content
 */
export interface SegmentItem {
  /** Segment type (e.g., 'out-texts', 'out-knowledge-base-docs') */
  type: string
}

/**
 * 语义任务请求模型
 */
export interface SemanticTaskRequest {
  /** 语义任务的唯一标识名, 例如: project_status_analysis */
  task_name: string
  /** 会话ID */
  conv_id: string
  /** 目标ID */
  target_id: string
  /** 用户提示词/任务描述 */
  prompt: string
  /** Union type for null */
  output_schema?: Record<string, unknown> | unknown
  /** Union type for null */
  agent_config?: Record<string, string> | unknown
}

/**
 * 语义任务响应模型
 */
export interface SemanticTaskResponse {
  /** 执行是否成功 */
  success: boolean
  /** Union type for null */
  result?: unknown | unknown
  /** 结果类型：structured（结构化）或 text（纯文本） */
  result_type: string
  /** Union type for null */
  error?: string | unknown
  /** Union type for null */
  schema_info?: Record<string, unknown> | unknown
  /** Union type for null */
  task_id?: string | unknown
}

/**
 * 发送命令请求模型
 */
export interface SendCommandRequest {
  /** 会话ID */
  session_id: string
  /** 命令代码，如 CHANGE_BACKGROUND */
  code: string
  /** Union type for null */
  tenant_id?: string | unknown
  /** Union type for null */
  content?: Record<string, unknown> | unknown
  /** Union type for null */
  unique_code?: string | unknown
  /** 是否需要反馈 */
  feedback?: boolean
}

/**
 * 发送消息请求模型
 */
export interface SendMessageRequest {
  /** 会话ID */
  session_id: string
  /** Union type for null */
  tenant_id?: string | unknown
  /** Union type for null */
  text_request?: TextRequest | unknown
  /** Union type for null */
  vat_request?: Record<string, unknown> | unknown
  /** Union type for null */
  stream_extension?: StreamExtension | unknown
}

/**
 * 发送文本请求模型
 */
export interface SendTextRequest {
  /** 会话ID */
  session_id: string
  /** 要发送的文本内容 */
  text: string
  /** Union type for null */
  tenant_id?: string | unknown
  /** Union type for null */
  app_id?: string | unknown
  /** 是否中断当前播报 */
  interrupt?: boolean
  /** Union type for null */
  unique_code?: string | unknown
  /** Union type for null */
  stream_extension?: Record<string, unknown> | unknown
}

/**
 * SessionState
 */
export interface SessionState {
  episodicMemory?: EpisodicMemoryItem[]
  runtimeContext: RuntimeContextState
}

/**
 * 启动数字人请求模型
 */
export interface StartAvatarRequest {
  /** 是否启用alpha特性 */
  alpha_switch?: boolean
  /** Union type for null */
  back_ground_image_url?: string | unknown
  /** Union type for null */
  type?: string | unknown
}

/**
 * 停止数字人请求模型
 */
export interface StopAvatarRequest {
  /** Union type for null */
  session_id?: string | unknown
  /** Union type for null */
  tenant_id?: string | unknown
}

/**
 * 流扩展模型
 */
export interface StreamExtension {
  /** 是否流式传输 */
  is_stream?: boolean
  /** 流索引 */
  index?: number
  /** 流位置: start, middle, end */
  position?: string
}

/**
 * 文本请求模型
 */
export interface TextRequest {
  /** 命令类型: START(开始播报), HOLDING(暂停), RESUME(恢复) */
  command_type: string
  /** 播报文本内容，支持纯文本或SSML格式 */
  speech_text: string
  /** Union type for null */
  id?: string | unknown
  /** 是否中断当前播报 */
  interrupt?: boolean
}

/**
 * TextSegment
 */
export interface TextSegment {
  type: string
  'in-texts': string
  /** Union type for null */
  text?: string | unknown
  /** Union type for null */
  textHTML?: string | unknown
}

/**
 * 定时复机操作请求模型
 */
export interface TimedResetOperateRequest {
  /** Union type for null */
  tenant_id?: string | unknown
  /** Union type for null */
  instance_id?: string | unknown
}

/**
 * TokenGenerationRequest
 */
export interface TokenGenerationRequest {
  /** Keycloak username */
  username: string
  /** Keycloak password */
  password: string
  /** Union type for null */
  user_id?: string | unknown
}

/**
 * TokenGenerationResponse
 */
export interface TokenGenerationResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Union type for null */
  secret_key?: string | unknown
  /** Union type for null */
  access_token?: string | unknown
  /** Union type for null */
  expires_in?: number | unknown
}

/**
 * TokenInfoResponse
 */
export interface TokenInfoResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Union type for null */
  user_id?: string | unknown
  /** Union type for null */
  access_token?: string | unknown
  /** Union type for null */
  x_user_id?: string | unknown
}

/**
 * Information about a single tool
 */
export interface ToolInfo {
  /** Full tool name in format 'service_alias__tool_name' */
  name: string
  /** Union type for null */
  description?: string | unknown
  /** Union type for null */
  input_schema?: Record<string, unknown> | unknown
  /** Union type for null */
  service?: string | unknown
  /** Union type for null */
  level?: string | unknown
}

/**
 * Represents a single tool interaction event (start or finish).
 */
export interface ToolInteraction {
  id: string
  timestamp: string
  tool_name: string
  /** Union type for null */
  service_name?: string | unknown
  event: string
  /** Union type for null */
  arguments?: Record<string, unknown> | string | unknown
  /** Union type for null */
  result?: unknown | unknown
}

/**
 * Options for tool invocation
 */
export interface ToolInvokeOptions {
  /** Whether to enable Agent post-processing after tool execution */
  enable_post_processing?: boolean
  /** When enable_post_processing is true, whether to stream results via SSE (pulling URL). If false, waits for the final Agent response synchronously and returns it directly. */
  stream?: boolean
  /** Union type for null */
  user_input?: string | unknown
  /** Execution timeout in seconds */
  timeout?: number
  /** Union type for null */
  instance_id?: string | unknown
  /** Output type negotiation: 'json' (default), 'adaptive' (result-or-stream pulling), 'binary_stream' (Path B), or 'realtime_sse' (Path B2). */
  output_type?: string
  /** When output_type='adaptive', wait window in milliseconds for returning a final tool_result; otherwise returns tool_result=null. */
  initial_wait_ms?: number
  /** Union type for null */
  filename?: string | unknown
  /** Union type for null */
  content_type?: string | unknown
  /** When output_type='realtime_sse', max queue size for the producer/consumer bridge. */
  queue_maxsize?: number
  /** When output_type='realtime_sse', queue full policy: 'block' (default), 'drop_new', or 'drop_old'. */
  queue_policy?: string
  /** When output_type='realtime_sse', heartbeat interval in seconds. */
  heartbeat_interval_seconds?: number
}

/**
 * Request body for tool invocation
 */
export interface ToolInvokeRequest {
  /** Tool name in format 'plugin_name__tool_name' */
  tool_name: string
  /** Tool invocation arguments */
  arguments: Record<string, unknown>
  /** Union type for null */
  session_id?: string | unknown
  /** Union type for null */
  options?: ToolInvokeOptions | unknown
}

/**
 * Response for tool invocation
 */
export interface ToolInvokeResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Union type for null */
  data?: ToolInvokeResponseData | unknown
}

/**
 * Response data for tool invocation.

Three modes:
- Sync mode (enable_post_processing: false): Returns tool_result directly
- Async mode (enable_post_processing: true, stream: true): Returns pulling URL for SSE streaming
- Sync-wait mode (enable_post_processing: true, stream: false): Waits for final Agent response and returns it
 */
export interface ToolInvokeResponseData {
  /** Session ID (provided or newly generated) */
  session_id: string
  /** Response mode: 'sync' (direct tool result), 'async' (SSE streaming), or 'sync_wait' (wait for final Agent response) */
  mode?: string
  /** Union type for null */
  tool_result?: unknown | unknown
  /** Union type for null */
  tool_name?: string | unknown
  /** Union type for null */
  duration_seconds?: number | unknown
  /** Union type for null */
  status?: string | unknown
  /** Union type for null */
  instance_id?: string | unknown
  /** Union type for null */
  answer?: unknown | unknown
  /** Union type for null */
  id?: string | unknown
  /** Union type for null */
  pulling?: string | unknown
}

/**
 * Response for tool list query
 */
export interface ToolListResponse {
  /** Response code */
  code: number
  /** Response message */
  message: string
  /** Union type for null */
  data?: ToolListResponseData | unknown
}

/**
 * Response data for tool list
 */
export interface ToolListResponseData {
  /** List of available tools */
  tools?: ToolInfo[]
  /** Total number of tools */
  total: number
}

/**
 * ToolParameterConfig
 */
export interface ToolParameterConfig {
  id: string
  name: string
  alias: string
  env: Record<string, unknown>
}

/**
 * UpdateConversationRequest
 */
export interface UpdateConversationRequest {
  /** Union type for null */
  name?: string | unknown
  /** Union type for null */
  internet_status?: boolean | unknown
  /** Union type for null */
  deep_search?: boolean | unknown
}

/**
 * UserMemoryItem
 */
export interface UserMemoryItem {
  id: string
  content: string
  /** Union type for null */
  score?: number | unknown
  /** Union type for null */
  timestamp?: string | unknown
  /** Union type for null */
  user_id?: string | unknown
  /** Union type for null */
  metadata?: Record<string, unknown> | unknown
}

/**
 * ValidationError
 */
export interface ValidationError {
  loc: string | number[]
  msg: string
  type: string
}

/**
 * VideoSegment
 */
export interface VideoSegment {
  type: string
  'in-videos': Record<string, unknown>[]
}

/**
 * WorkspaceStateResponse
 */
export interface WorkspaceStateResponse {
  session: SessionState
  longTermMemory: LongTermMemoryState
  lastUpdatedAt: string
  timestamp: string
}

/**
 * XlsxSegment
 */
export interface XlsxSegment {
  type: string
  'in-xlsx': Record<string, unknown>[]
}

/**
 * 数字员工活跃信息
 */
export interface AgentActivityItem {
  /** 数字员工 ID */
  agent_id: string
  /** 数字员工名称 */
  name: string
  /** 最后活跃时间（ISO 8601 格式） */
  last_active_at: string
  /** 最后会话 ID */
  last_session_id: string
  /** 最后回复摘要（前 50 字） */
  last_response_preview: string
}

/**
 * 分页信息
 */
export interface PaginationInfo {
  /** 当前页码 */
  page: number
  /** 每页数量 */
  page_size: number
  /** 总数量 */
  total: number
  /** 总页数 */
  total_pages: number
  /** 是否有下一页 */
  has_next: boolean
  /** 是否有上一页 */
  has_prev: boolean
}

/**
 * 排序信息
 */
export interface SortInfo {
  /** 排序字段 */
  sort_by: string
  /** 排序顺序 */
  sort_order: string
}

/**
 * 数字员工活跃列表响应
 */
export interface AgentActivityResponse {
  /** 员工活跃信息列表 */
  agents: AgentActivityItem[]
  /** 分页信息 */
  pagination: PaginationInfo
  /** 当前排序设置 */
  sort: SortInfo
  /** 是否存在从未使用过的员工 */
  has_inactive: boolean
}
