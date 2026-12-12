/**
 * iframe 通信消息协议
 *
 * 定义前端与 iframe 内部应用的通信格式
 */

import { createLogger } from '@dintal/common'

const logger = createLogger('IframeMessage')

// ==================== 消息类型枚举 ====================

/**
 * iframe 消息类型
 */
export const IframeMessageTypeEnum = {
  /** 流式内容更新 (前端 → iframe) */
  StreamContentUpdate: 'stream-content-update',
  /** 流式内容完成 (前端 → iframe) */
  StreamContentComplete: 'stream-content-complete',
  /** iframe 就绪通知 (iframe → 前端) */
  IframeReady: 'iframe-ready',
  /** 内容变更通知 (iframe → 前端) */
  ContentChanged: 'content-changed',
  /** 高度变化通知 (iframe → 前端) */
  HeightChanged: 'height-changed'
} as const

export type IframeMessageType = (typeof IframeMessageTypeEnum)[keyof typeof IframeMessageTypeEnum]

// ==================== 消息数据结构 ====================

/**
 * 流式内容更新消息
 */
export interface StreamContentUpdateMessage {
  type: typeof IframeMessageTypeEnum.StreamContentUpdate
  data: {
    /** 增量内容 (累积后的完整内容) */
    content: string
    /** 时间戳 */
    timestamp: number
    /** 是否完成 (可选,用于向后兼容) */
    isComplete?: boolean
  }
}

/**
 * 流式内容完成消息
 */
export interface StreamContentCompleteMessage {
  type: typeof IframeMessageTypeEnum.StreamContentComplete
  data: {
    /** 时间戳 */
    timestamp: number
  }
}

/**
 * iframe 就绪通知消息
 */
export interface IframeReadyMessage {
  type: typeof IframeMessageTypeEnum.IframeReady
  data: {
    /** iframe 应用名称 */
    appName: string
    /** 版本号 */
    version?: string
  }
}

/**
 * 内容变更通知消息
 */
export interface ContentChangedMessage {
  type: typeof IframeMessageTypeEnum.ContentChanged
  data: {
    /** 变更后的内容 */
    content: string
    /** 变更类型 */
    changeType: 'user-edit' | 'auto-save'
  }
}

/**
 * 高度变化通知消息
 */
export interface HeightChangedMessage {
  type: typeof IframeMessageTypeEnum.HeightChanged
  data: {
    /** 新高度 (px) */
    height: number
  }
}

/**
 * iframe 消息联合类型
 */
export type IframeMessage =
  | StreamContentUpdateMessage
  | StreamContentCompleteMessage
  | IframeReadyMessage
  | ContentChangedMessage
  | HeightChangedMessage

// ==================== 消息验证 ====================

/**
 * 验证消息是否为合法的 iframe 消息
 */
export function isValidIframeMessage(event: MessageEvent): boolean {
  if (!event.data || typeof event.data !== 'object') {
    return false
  }

  const validTypes = Object.values(IframeMessageTypeEnum)
  return validTypes.includes(event.data.type)
}

/**
 * 验证消息来源
 * @param event - MessageEvent
 * @param allowedOrigins - 允许的来源列表
 */
export function isAllowedOrigin(event: MessageEvent, allowedOrigins: string[]): boolean {
  if (allowedOrigins.length === 0) {
    logger.warn('No allowed origins configured, accepting all origins (unsafe)')
    return true
  }

  return allowedOrigins.some(origin => event.origin === origin)
}
