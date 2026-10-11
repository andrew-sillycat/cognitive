/**
 * 工作空间相关类型定义
 * @module @dintal/shared/types/workspace
 */

/**
 * 文件来源类型
 */
export enum FileSource {
  /** Agent 引用文件 (如 TipTap 文档) */
  AGENT_REFERENCE = 'agent_reference',
  /** 用户上传文件 */
  USER_UPLOAD = 'user_upload',
  /** Agent 生成内容 */
  AGENT_CONTENT = 'agent_content'
}

/**
 * 事件类型 (用于 Agent 引用)
 */
export enum EventType {
  /** 来自 TipTap 编辑器 */
  OUT_TIPTAP = 'out-tiptap'
  // 后续可添加更多事件类型
}

/**
 * 工作空间文件项
 */
export interface WorkspaceFileItem {
  /** 文件/目录名称 */
  name: string
  /** 类型: 'file' | 'directory' */
  type: string
  /** 文件大小 (字节) */
  size: number
  /** 修改时间戳 */
  modified: number
  /** 文件扩展名 (如 .md, .txt) */
  extension: string
  /** 目录项数量 (仅目录有效) */
  item_count: number | null
  /** 文件访问 URL */
  url: string
  /** MIME 类型 */
  mime_type: string
  /** 文件权限 (如 '644') */
  permissions: string
  /** Agent ID */
  agent_id: string
  /** Agent 名称 */
  agent_name: string
  /** Agent 类型 (如 'employee') */
  agent_type: string
  /** 创建者 */
  created_by: string | null
  /** 工具名称 */
  tool_name: string | null
  /** 是否启用 */
  enabled: boolean
  /** 文件来源 */
  file_source: FileSource
  /** 上传信息 */
  upload_info: unknown | null
  /** Turn ID */
  turn_id: string | null
  /** 上传类型 */
  upload_type: string | null
  /** 原始文件名 */
  original_filename: string | null
  /** 上传位置 */
  upload_location: string | null
  /** 事件类型 */
  event_type: EventType | null
  /** 资源类型 */
  resource_type: string | null
  /** 引用名称 */
  reference_name: string | null
  /** 资源描述 */
  resource_description: string | null
  /** 资源元数据 */
  resource_metadata: unknown | null
  /** 文档标题 */
  doc_title: string | null
  /** Segment 数据 (用于配置驱动展示名解析) */
  segment?: Record<string, unknown> | null
}

/**
 * 分页信息
 */
export interface PaginationInfo {
  /** 当前页码 */
  page: number
  /** 每页大小 */
  page_size: number
  /** 总条目数 */
  total_items: number
  /** 总页数 */
  total_pages: number
  /** 是否有下一页 */
  has_next: boolean
  /** 是否有上一页 */
  has_prev: boolean
}

/**
 * 文件统计信息
 */
export interface FileStats {
  /** 总文件数 */
  total_files: number
  /** 总目录数 */
  total_directories: number
  /** 总大小 (字节) */
  total_size: number
  /** Agent 内容文件数 */
  agent_content_files: number
  /** 用户上传文件数 */
  user_uploads: number
  /** Agent 引用文件数 */
  agent_references: number
}

/**
 * 工作空间文件浏览响应
 */
export interface WorkspaceFilesResponse {
  /** 当前路径 */
  current_path: string
  /** 父级路径 */
  parent_path: string | null
  /** 文件/目录列表 */
  items: WorkspaceFileItem[]
  /** 分页信息 */
  pagination: PaginationInfo
  /** 统计信息 */
  stats: FileStats
}
