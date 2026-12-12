/**
 * Conversation Service - 类型定义
 *
 * 对话流程服务的所有 TypeScript 类型定义
 * 基于实际 SSE 返回数据结构定义
 */

// ==================== 消息类型枚举 ====================

/**
 * 消息类型枚举 - 输入类型
 */
export const MessageInputTypeEnum = {
  Texts: 'in-texts',
  Docs: 'in-docs',
  Xlsx: 'in-xlsx',
  Images: 'in-images',
  Audios: 'in-audios',
  Videos: 'in-videos',
  Forms: 'in-forms',
  Slides: 'in-slides',
  Links: 'in-links',
  Command: 'in-command'
} as const

export type MessageInputType = (typeof MessageInputTypeEnum)[keyof typeof MessageInputTypeEnum]

/**
 * 消息类型枚举 - 输出类型
 */
export const MessageOutputTypeEnum = {
  Texts: 'out-texts',
  TextsAudio: 'out-texts-audio', // 语音播报文本
  Thinkings: 'out-thinkings',
  Tools: 'out-tools',
  ToolStarted: 'out-toolStarted', // 工具开始执行
  ToolFinished: 'out-toolFinished', // 工具执行完成
  Links: 'out-links',
  Images: 'out-images',
  Form: 'out-form',
  Chart: 'out-chart',
  Html: 'out-html',
  Docs: 'out-docs',
  SkillPulling: 'out-skill-pulling',
  KnowledgeBaseDoc: 'out-knowledge-base-docs',
  ContractFix: 'out-contract-fix',
  Tiptap: 'out-tiptap',
  ChatEvent: 'out-chat-event',
  CustomizedFormBlock: 'form-block',
  CanvasCard: 'out-canvas-card',
  DocEditor: 'out-doc-editor',
  FileShow: 'out-file-show',
  Iframe: 'out-iframe',
  Canvas: 'out-canvas',
  CanvasFlowchart: 'out-canvas-flowchart',
  CanvasMindmap: 'out-canvas-mindmap',
  CanvasHtml: 'out-canvas-html',
  CanvasText: 'out-canvas-text',
  CanvasPpt: 'out-canvas-ppt',
  UserInput: 'user_input', // 用户输入回显
  Finished: 'finished' // 流式传输完成标志
} as const

export type MessageOutputType = (typeof MessageOutputTypeEnum)[keyof typeof MessageOutputTypeEnum]

/**
 * 消息类型 (输入 + 输出 + 特殊)
 */
export type MessageType = MessageInputType | MessageOutputType

/**
 * 消息角色
 */
export const MessageRoleEnum = {
  User: 'user',
  Assistant: 'assistant',
  System: 'system'
} as const

export type MessageRole = (typeof MessageRoleEnum)[keyof typeof MessageRoleEnum]

/**
 * Canvas 画布类型数组
 * 包含所有需要在 CanvasArea 中渲染的消息类型
 */
export const CANVAS_MESSAGE_TYPES = [
  MessageOutputTypeEnum.FileShow,
  MessageOutputTypeEnum.Iframe,
  MessageOutputTypeEnum.CanvasHtml,
  MessageOutputTypeEnum.CanvasText,
  MessageOutputTypeEnum.CanvasPpt,
  MessageOutputTypeEnum.CanvasCard
] as const

// ==================== SSE 原始数据结构 ====================

/**
 * SSE 原始 Segment 结构
 *
 * 实际 SSE 返回的 segment 结构:
 * - 输出类型: {"type": "out-texts", "out-texts": "文本", "id": "default"}
 * - 用户输入回显: {"type": "user_input", "user_input": [{...}], "id": "default"}
 * - 完成标志: {"type": "finished", "finished": "...", "id": "default"}
 *
 * 注意: SSE 返回的字段名使用连字符格式 (如 'out-texts'),而非驼峰格式
 */
export interface RawSSESegment {
  /** Segment 类型 */
  type: string
  /** Segment ID */
  id: string

  // ==================== 输出类型字段 ====================
  /** out-texts 文本内容 */
  'out-texts'?: string
  /** out-texts-audio 语音播报文本内容 */
  'out-texts-audio'?: string
  /** out-thinkings 思考过程 */
  'out-thinkings'?: string
  /** out-tools 工具调用 */
  'out-tools'?: unknown
  /** out-toolStarted 工具开始执行 */
  'out-toolStarted'?: {
    tool_interaction_id: number
    timestamp: string
    tool_name: string
    service_name: string | null
    tool_args: Record<string, unknown>
  }
  /** out-toolFinished 工具执行完成 */
  'out-toolFinished'?: {
    tool_interaction_id: number
    timestamp: string
    tool_name: string
    service_name: string | null
    output: string
  }
  /** out-links 链接 */
  'out-links'?: unknown
  /** out-images 图片 */
  'out-images'?: unknown
  /** out-form 表单 */
  'out-form'?: unknown
  /** out-chart 图表 */
  'out-chart'?: unknown
  /** out-html HTML 内容 */
  'out-html'?: string
  /** out-docs 文档 */
  'out-docs'?: unknown
  /** out-skill-pulling 技能拉取 */
  'out-skill-pulling'?: unknown
  /** out-knowledge-base-docs 知识库文档 */
  'out-knowledge-base-docs'?: unknown
  /** out-contract-fix 合同修复 */
  'out-contract-fix'?: unknown
  /** out-tiptap Tiptap 编辑器内容 */
  'out-tiptap'?: unknown
  /** out-chat-event 聊天事件 */
  'out-chat-event'?: unknown
  /** form-block 自定义表单块 */
  'form-block'?: unknown
  /** out-canvas-card Canvas 卡片 */
  'out-canvas-card'?: unknown
  /** out-doc-editor 文档编辑器 */
  'out-doc-editor'?: unknown
  /** out-file-show 文件展示 */
  'out-file-show'?: unknown
  /** out-iframe iframe 嵌入 */
  'out-iframe'?: unknown
  /** out-canvas Canvas 内容 */
  'out-canvas'?: unknown
  /** out-canvas-flowchart Canvas 流程图 */
  'out-canvas-flowchart'?: unknown
  /** out-canvas-mindmap Canvas 思维导图 */
  'out-canvas-mindmap'?: unknown
  /** out-canvas-html Canvas HTML */
  'out-canvas-html'?: unknown
  /** out-canvas-html-update Canvas HTML 流式更新 */
  'out-canvas-html-update'?: {
    content_index?: string
    write_mode?: string
    generation_id?: string
    url?: string
    delta_content?: string
    finished?: boolean
  }
  /** out-canvas-text Canvas 文本 */
  'out-canvas-text'?: unknown
  /** out-canvas-text-update Canvas 文本流式更新 */
  'out-canvas-text-update'?: {
    content_index?: string
    write_mode?: string
    generation_id?: string
    url?: string
    delta_content?: string
    delta_summary?: string
    finished?: boolean
  }
  /** out-canvas-ppt Canvas PPT */
  'out-canvas-ppt'?: unknown
  /** out-canvas-ppt-update Canvas PPT 流式更新 */
  'out-canvas-ppt-update'?: {
    content_index?: string
    write_mode?: string
    generation_id?: string
    url?: string
    delta_content?: string
    delta_summary?: string
    finished?: boolean
  }

  // ==================== 特殊类型字段 ====================
  /** user_input 用户输入回显 */
  user_input?: Array<{
    type: string
    'in-texts'?: string
    'in-docs'?: unknown
    'in-xlsx'?: unknown
    'in-links'?: unknown
    'in-forms'?: unknown
    'in-audios'?: unknown
    'in-videos'?: unknown
    'in-slides'?: unknown
    'in-command'?: string
    text?: string
    textHTML?: string | null
  }>
  /** finished 流式传输完成标志 */
  finished?: string
}

/**
 * SSE 事件数据结构
 *
 * 实际格式: {"code": 200, "data": {"status": "pending", "segments": [...]}}
 */
export interface SSEEventData {
  /** 响应码 */
  code: number
  /** 数据内容 */
  data: {
    /** 状态 */
    status: 'pending' | 'done' | 'error'
    /** Segment 数组 */
    segments: RawSSESegment[]
  }
}

// ==================== 标准化消息数据结构 ====================

/**
 * 标准化的消息段落接口 (供 UI 使用)
 */
export interface MessageSegment {
  /** 消息类型 */
  type: MessageType
  /** 消息角色 */
  role: MessageRole
  /** 消息内容 (文本、工具调用、链接等) */
  content: string
  /** 时间戳 */
  timestamp?: string
  /** 元数据 */
  metadata?: Record<string, unknown>
  /** Turn ID (用于标识同一轮对话) */
  turnId?: string
}

/**
 * 消息 (包含多个段落)
 */
export interface Message {
  /** 消息 ID */
  id: string
  /** 消息段落列表 */
  segments: MessageSegment[]
  /** 消息角色 */
  role: MessageRole
  /** 创建时间 */
  createdAt: Date
  /** 是否正在流式传输 */
  isStreaming?: boolean
}

// ==================== API 请求/响应类型 ====================

/**
 * 发送消息扩展配置
 */
export interface SendMessageExtendConfig {
  /** Canvas 容器高度 */
  canvas_container_height?: number
  /** Canvas 容器宽度 */
  canvas_container_width?: number
  /** 授权码 */
  authCode?: string | null
  /** 是否启用联网搜索 */
  internet_status?: boolean
  /** 是否启用深度搜索 */
  deepSearch?: boolean
  /** 文档 ID */
  docId?: string
  /** 是否启用用户记忆 */
  isUserMemory?: boolean
  /** 是否启用 Agent 记忆 */
  isAgentMemory?: boolean
  /** 是否启用情景记忆 */
  isEpisodicMemory?: boolean
  /** 是否禁用计划 */
  disablePlan?: boolean
}

/**
 * 消息 Segment (用于发送消息到 API)
 *
 * 示例:
 * - 文本: { type: 'in-texts', 'in-texts': '消息内容' }
 * - 图片: { type: 'in-images', 'in-images': [{name: 'xxx.jpg', location: 'https://...'}] }
 * - 文档: { type: 'in-docs', 'in-docs': [{name: 'xxx.pdf', location: 'https://...'}] }
 * - 音频: { type: 'in-audios', 'in-audios': [{name: 'xxx.mp3', location: 'https://...'}] }
 * - 视频: { type: 'in-videos', 'in-videos': [{name: 'xxx.mp4', location: 'https://...'}] }
 */
export interface MessageSegmentPayload {
  /** Segment 类型 */
  type: MessageInputType
  /** 对应类型的字段 (文本为 string, 文件为 Array<{name, location}>) */
  [key: string]: unknown
}

/**
 * 发送消息请求
 */
export interface SendMessageRequest {
  /** 会话 ID (可选,如果没有会创建新会话) */
  conversationId?: string
  /** 员工 ID */
  employeeId: string
  /** 消息 Segments (支持文本、图片、文档等多种类型) */
  segments: MessageSegmentPayload[]
  /** 账户 ID (可选) */
  accountId?: string
  /** 扩展配置 (可选) */
  extend?: SendMessageExtendConfig
  /** 认证 Token (业务必填) */
  token: string
}

/**
 * 发送消息响应
 */
export interface SendMessageResponse {
  /** 会话 ID */
  conversationId: string
  /** Turn ID */
  turnId: string
  /** SSE 拉取 URL */
  pullUrl: string
}

// ==================== 错误类型 ====================

/**
 * Conversation 错误类型枚举
 */
export enum ConversationErrorType {
  /** API 调用错误 */
  API_ERROR = 'API_ERROR',
  /** SSE 连接错误 */
  SSE_ERROR = 'SSE_ERROR',
  /** 语音识别错误 */
  VOICE_RECOGNITION_ERROR = 'VOICE_RECOGNITION_ERROR',
  /** 网络错误 */
  NETWORK_ERROR = 'NETWORK_ERROR',
  /** 参数验证错误 */
  VALIDATION_ERROR = 'VALIDATION_ERROR',
  /** 未知错误 */
  UNKNOWN_ERROR = 'UNKNOWN_ERROR'
}

/**
 * Conversation 错误类
 */
export class ConversationError extends Error {
  constructor(
    public type: ConversationErrorType,
    message: string,
    public originalError?: unknown
  ) {
    super(message)
    this.name = 'ConversationError'
  }
}

// ==================== Canvas Card 类型定义 ====================

/**
 * Canvas 资源类型
 */
export type CanvasResourceKind = 'html' | 'css' | 'js' | 'external'

/**
 * Canvas 资源
 */
export interface CanvasResource {
  /** 资源类型 */
  kind: CanvasResourceKind
  /** 本地路径 (相对于 canvas 根目录) */
  path?: string
  /** 外部 URL (用于 external 类型) */
  url?: string
  /** 资源内容 */
  content?: string
  /** 媒体类型 */
  media_type?: string
  /** 编码格式 */
  encoding?: string
  /** 文件大小 */
  size?: number
}

/**
 * 资源位置映射
 */
export interface AssetLocation {
  /** 相对路径 (如 'images/logo.png') */
  path: string
  /** 网络 URL (API 地址) */
  url: string
  /** 资源是否存在 */
  exists: boolean
  /** 媒体类型 */
  media_type?: string
}

/**
 * Canvas Manifest (manifest.json)
 */
export interface CanvasManifest {
  /** Canvas 名称 */
  name: string
  /** Canvas 版本 */
  version: string
  /** HTML 模板路径 */
  html: string
  /** CSS 文件路径列表 */
  css?: string[]
  /** JS 文件路径列表 */
  js?: string[]
  /** 外部依赖 (CDN) */
  dependencies?: {
    external?: string[]
  }
}

/**
 * Canvas Card 配置
 */
export interface CanvasCardConfig {
  /** 卡片别名 */
  alias: string
  /** Canvas ID */
  id: string
  /** 包含的资源列表 (JSON 字符串) */
  included: string
  /** 配置对象 */
  config: Record<string, unknown>
  /** metadata 中的 key (可选) */
  cardKey?: string
  /** bot.type (可选) */
  type?: string
}

/**
 * Canvas Card Segment 数据结构
 * 从 segment['out-canvas-card'] 解析后的数据
 *
 * 实际结构示例:
 * {
 *   "success": true,
 *   "message": "Dashboard saved to workspace",
 *   "data": {
 *     "metadata": { "id": "xxx", "alias": "会议管理看板", "included": "[...]", ... },
 *     "canvasData": { "fileUrl": "...", "templateFile": "...", ... }
 *   }
 * }
 */
export interface CanvasCardSegmentData {
  /** 是否成功 */
  success?: boolean
  /** 消息 */
  message?: string

  /** 数据对象 */
  data?: {
    /** Canvas 卡片元数据 */
    metadata?: {
      /** Canvas ID */
      id: string
      /** Canvas 名称 */
      name?: string
      /** 卡片别名 */
      alias: string
      /** 描述 */
      description?: string
      /** 版本 */
      version?: string
      /** 状态 */
      status?: string
      /** 位置 (预览 URL) */
      location?: string
      /** 包含的资源列表 (JSON 字符串,需要解析) */
      included: string
      /** 配置对象 */
      config?: Record<string, unknown> | null
      /** 选项配置 (JSON 字符串) */
      options?: string
      /** 分类 */
      category?: string | null
      /** 输入 Schema */
      inputSchema?: unknown
      /** 卡片覆盖配置 */
      card_overrides?: Record<string, unknown>
      /** YAML 覆盖配置 */
      yaml_overrides?: Record<string, unknown>
      /** 创建时间 */
      createdAt?: string
      /** 创建人 */
      createdBy?: string
      /** 创建人名称 */
      createdByName?: string
      /** 更新时间 */
      updatedAt?: string
      /** 更新人 */
      updatedBy?: string
      /** 是否可复用 */
      reuse?: boolean
      /** 是否是主题 */
      isTheme?: boolean
      /** 唯一键 */
      __uniqueKey?: string
    }
    /** 卡片数据 (表单数据等) */
    canvasData?: {
      /** 文件 URL */
      fileUrl?: string
      /** 模板文件 */
      templateFile?: string
      /** 模板 ID */
      templateId?: string
      /** 标记 ID */
      markerId?: string
      [key: string]: unknown
    }
  }
}

/**
 * 预加载的 Canvas Card 内容
 */
export interface PreloadedCardContent {
  /** 注入资源后的 HTML */
  html: string
  /** 配置对象 */
  config: Record<string, unknown>
  /** metadata 中的 key */
  cardKey: string
  /** 卡片别名 */
  alias: string
  /** bot.type */
  type: string
  /** Manifest 元数据 (可选) */
  manifest?: CanvasManifest
  /** 原始资源列表 (可选) */
  resources?: CanvasResource[]
  /** 资源位置映射 (可选) */
  asset_locations?: AssetLocation[]
}

/**
 * 批量获取 Canvas Card 响应
 */
export interface BatchGetCanvasCardsResponse {
  /** 是否成功 */
  success: boolean
  /** Canvas Card 列表 */
  items: Array<{
    /** Canvas ID */
    canvas_id: string
    /** 是否存在 */
    exists: boolean
    /** Manifest 元数据 */
    manifest?: CanvasManifest
    /** 资源列表 */
    resources?: CanvasResource[]
    /** 资源位置映射 */
    asset_locations?: AssetLocation[]
    /** 错误信息列表 */
    errors?: string[]
  }>
}
