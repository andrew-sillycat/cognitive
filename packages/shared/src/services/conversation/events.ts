/**
 * Conversation 对话事件总线
 * 基于 VueUse EventBus 实现类型安全的事件系统
 */

import { useEventBus } from '@vueuse/core'
import type { CreateConversationResponse } from '../../api/agent/types'
import type { MessageSegment } from './types'

/**
 * Conversation 事件名称常量
 * 使用 conversation: 前缀避免与其他模块事件冲突
 */
export const ConversationEvents = {
  /** 会话创建成功 */
  ConversationCreated: 'conversation:created',
  /** 流式传输开始 */
  StreamStart: 'conversation:stream:start',
  /** 收到消息段落 */
  SegmentReceived: 'conversation:segment:received',
  /** 流式传输结束 */
  StreamEnd: 'conversation:stream:end',
  /** 流式传输错误 */
  StreamError: 'conversation:stream:error',
  /** Canvas 流式更新 */
  CanvasStreamUpdate: 'conversation:canvas:stream:update',
  /** Canvas Text 开始 (自动切换到画布模式) */
  CanvasTextStart: 'conversation:canvas-text:start',
  /** Canvas Text 结束 (自动切换回对话模式) */
  CanvasTextEnd: 'conversation:canvas-text:end',
  /** Canvas HTML 开始 (自动切换到画布模式) */
  CanvasHtmlStart: 'conversation:canvas-html:start',
  /** Canvas HTML 结束 (自动切换回对话模式) */
  CanvasHtmlEnd: 'conversation:canvas-html:end',
  /** Canvas PPT 开始 (自动切换到画布模式) */
  CanvasPptStart: 'conversation:canvas-ppt:start',
  /** Canvas PPT 结束 (自动切换回对话模式) */
  CanvasPptEnd: 'conversation:canvas-ppt:end'
} as const

/**
 * 事件名称类型
 */
export type ConversationEventName = (typeof ConversationEvents)[keyof typeof ConversationEvents]

/**
 * 事件参数类型映射
 * 为每个事件定义对应的载荷类型
 */
export interface ConversationEventPayloads {
  [ConversationEvents.ConversationCreated]: { conversation: CreateConversationResponse }
  [ConversationEvents.StreamStart]: { turnId: string }
  [ConversationEvents.SegmentReceived]: { segment: MessageSegment }
  [ConversationEvents.StreamEnd]: void
  [ConversationEvents.StreamError]: { error: Error }
  [ConversationEvents.CanvasStreamUpdate]: {
    /** segment 类型 (如 'out-canvas-text') */
    segmentType: string
    /** 🔥 唯一标识符 (用于精确匹配组件) */
    generation_id?: string
    /** 🔥 内容索引 (用于备用匹配) */
    content_index?: string
    /** 🔥 URL (用于备用匹配) */
    url?: string
    /** 累积的主内容 */
    delta_content?: string
    /** 累积的摘要内容 (仅 PPT) */
    delta_summary?: string
  }
  [ConversationEvents.CanvasTextStart]: void
  [ConversationEvents.CanvasTextEnd]: void
  [ConversationEvents.CanvasHtmlStart]: void
  [ConversationEvents.CanvasHtmlEnd]: void
  [ConversationEvents.CanvasPptStart]: void
  [ConversationEvents.CanvasPptEnd]: void
}

/**
 * Conversation 全局事件总线
 * 提供完整的类型安全支持
 *
 * @example
 * ```typescript
 * // 发送事件
 * conversationEventBus.emit(ConversationEvents.StreamStart, { turnId: 'turn-123' })
 *
 * // 监听事件
 * const off = conversationEventBus.on(ConversationEvents.SegmentReceived, ({ segment }) => {
 *   console.log('收到消息段落:', segment)
 * })
 *
 * // 监听一次
 * conversationEventBus.once(ConversationEvents.StreamEnd, () => {
 *   console.log('流式传输结束')
 * })
 *
 * // 移除监听器
 * off()
 *
 * // 移除所有监听器
 * conversationEventBus.reset()
 * ```
 */
export const conversationEventBus = {
  /**
   * 发送事件
   * @param event 事件名称
   * @param payload 事件载荷
   */
  emit<K extends keyof ConversationEventPayloads>(
    event: K,
    ...args: ConversationEventPayloads[K] extends void
      ? []
      : [payload: ConversationEventPayloads[K]]
  ): void {
    const payload = args[0]
    useEventBus<ConversationEventPayloads[K]>(event as string).emit(payload)
  },

  /**
   * 监听事件
   * @param event 事件名称
   * @param handler 事件处理函数
   * @returns 返回移除监听器的函数
   */
  on<K extends keyof ConversationEventPayloads>(
    event: K,
    handler: ConversationEventPayloads[K] extends void
      ? () => void
      : (payload: ConversationEventPayloads[K]) => void
  ) {
    return useEventBus<ConversationEventPayloads[K]>(event as string).on(handler as any)
  },

  /**
   * 监听事件(仅触发一次)
   * @param event 事件名称
   * @param handler 事件处理函数
   * @returns 返回移除监听器的函数
   */
  once<K extends keyof ConversationEventPayloads>(
    event: K,
    handler: ConversationEventPayloads[K] extends void
      ? () => void
      : (payload: ConversationEventPayloads[K]) => void
  ) {
    const off = useEventBus<ConversationEventPayloads[K]>(event as string).on(payload => {
      ;(handler as any)(payload)
      off() // 触发一次后自动移除
    })
    return off
  },

  /**
   * 移除特定事件的所有监听器
   * @param event 事件名称
   */
  off<K extends keyof ConversationEventPayloads>(event: K): void {
    useEventBus<ConversationEventPayloads[K]>(event as string).reset()
  },

  /**
   * 移除所有事件的所有监听器
   */
  reset(): void {
    Object.values(ConversationEvents).forEach(event => {
      useEventBus(event).reset()
    })
  }
}
