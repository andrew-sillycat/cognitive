/**
 * 通用模块 - TypeScript 类型定义
 * VFS 文件管理系统 (跨多个微服务共享)
 */

// ==================== VFS 文件管理 ====================

/**
 * 文件上传配置
 */
export type VFSProfile = string

/**
 * 预签名 URL 响应
 */
export interface ReplyString {
  code: number
  message: string
  data: string
}

/**
 * 批量文件上传响应
 */
export interface ReplyBaseListString {
  code: number
  message: string
  data: string[]
}
