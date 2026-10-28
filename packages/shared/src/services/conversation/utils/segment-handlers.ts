/**
 * Segment 处理器 - 策略模式
 *
 * 为每种 segment 类型提供独立的处理逻辑
 * 解决 35+ 种类型的可维护性问题
 */

import { createLogger } from '@dintal/common'
import type { MessageSegment } from '../types'
import { MessageOutputTypeEnum, MessageRoleEnum } from '../types'
import { findMatchingToolStarted, processMarkdown } from './message-parser'

const logger = createLogger('SegmentHandlers')

// ==================== 上下文接口 ====================

/**
 * 增量处理上下文（流式场景）
 */
export interface IncrementalContext {
  /** 合并后的消息对象 */
  mergedMessage: any
  /** 最后一个 segment */
  lastSegment: MessageSegment | undefined
  /** 消息 ID */
  messageId: string
  /** 调度 Markdown 解析的回调 */
  scheduleMarkdownParse: (
    messageId: string,
    mergedMessage: any,
    targetSegment: MessageSegment
  ) => void
}

/**
 * 批量处理上下文（历史场景）
 */
export interface BatchContext {
  /** 结果数组 */
  result: MessageSegment[]
  /** 文本缓冲区 */
  textBuffer: string[]
  /** Thinkings 缓冲区 */
  thinkingsBuffer: string[]
  /** 是否是最后一个 segment */
  isLastSegment: boolean
}

// ==================== 策略接口 ====================

/**
 * Segment 处理器接口
 */
export interface SegmentHandler {
  /**
   * 判断是否可以处理该 segment
   */
  canHandle(segment: MessageSegment): boolean

  /**
   * 增量处理（流式场景）
   */
  handleIncremental(segment: MessageSegment, context: IncrementalContext): void

  /**
   * 批量处理（历史场景）
   */
  handleBatch(segment: MessageSegment, context: BatchContext): void

  /**
   * 是否需要在处理前 flush 文本缓冲区
   *
   * @returns true - 需要先输出文本缓冲区（非文本类型 handler）
   * @returns false - 不需要 flush（文本类型 handler）
   */
  shouldFlushTextBuffer(): boolean
}

// ==================== 工具函数 ====================

/**
 * 自动完成未完成的工具
 *
 * 当出现新的文本或 thinkings 段落时,说明工具已经执行完成
 * 从后往前查找最近一个未完成的 ToolStarted 并标记为完成
 */
function autoCompleteUnfinishedTools(segments: MessageSegment[]): void {
  // 从后往前查找最近一个未完成的 ToolStarted
  for (let i = segments.length - 1; i >= 0; i--) {
    const seg: any = segments[i]
    if (seg.type === MessageOutputTypeEnum.ToolStarted && !seg._isFinished) {
      try {
        const toolData = JSON.parse(seg.content)
        logger.info('[autoCompleteUnfinishedTools] Auto-completing unfinished tool', {
          index: i,
          toolName: toolData.tool_name
        })

        seg._isFinished = true
        seg._finishedData = {
          tool_name: toolData.tool_name,
          auto_completed: true
        }
        // 只完成最近的一个未完成工具
        break
      } catch (error) {
        logger.error('[autoCompleteUnfinishedTools] Failed to parse tool data', error)
      }
    }
  }
}

// ==================== 具体处理器 ====================

/**
 * 文本 Segment 处理器
 */
export class TextSegmentHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.Texts
  }

  shouldFlushTextBuffer(): boolean {
    // 文本类型不需要 flush,因为它自己就是在累积文本
    return false
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage, lastSegment, messageId, scheduleMarkdownParse } = context

    // 如果上一个 segment 不是文本,说明是新的文本段落开始
    // 需要检查是否有未完成的工具,自动标记为完成
    if (lastSegment?.type !== MessageOutputTypeEnum.Texts) {
      autoCompleteUnfinishedTools(mergedMessage.segments)
    }

    // 如果上一个 segment 也是文本,累积
    if (lastSegment?.type === MessageOutputTypeEnum.Texts) {
      mergedMessage._rawTextBuffer = (mergedMessage._rawTextBuffer || '') + segment.content
      // 使用 RAF 节流解析
      scheduleMarkdownParse(messageId, mergedMessage, lastSegment)
    } else {
      // 新的文本 segment,初始化
      const newSegment = { ...segment }
      mergedMessage._rawTextBuffer = newSegment.content
      newSegment.content = processMarkdown(newSegment.content)
      mergedMessage.segments.push(newSegment)
    }
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { textBuffer, isLastSegment, result } = context

    // 如果 textBuffer 为空，说明是新的文本段落开始
    // 需要自动完成未完成的工具
    if (textBuffer.length === 0) {
      autoCompleteUnfinishedTools(result)
    }

    // 累积文本
    textBuffer.push(segment.content)

    // 如果是最后一个 segment,输出合并后的文本
    if (isLastSegment) {
      const mergedContent = textBuffer.join('')
      result.push({
        ...segment,
        content: processMarkdown(mergedContent)
      })
      textBuffer.length = 0
    }
    // 注意: 如果不是 isLastSegment,继续累积,等待非文本类型或最后一个 segment 触发 flush
  }
}

/**
 * Thinkings Segment 处理器
 */
export class ThinkingsSegmentHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.Thinkings
  }

  shouldFlushTextBuffer(): boolean {
    // Thinkings 有自己的缓冲区,不需要 flush 文本缓冲区
    // 但为了兼容旧逻辑,仍返回 false
    return false
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage, lastSegment, messageId, scheduleMarkdownParse } = context

    // 如果上一个 segment 不是 thinkings,说明是新的 thinkings 段落开始
    // 需要检查是否有未完成的工具,自动标记为完成
    if (lastSegment?.type !== MessageOutputTypeEnum.Thinkings) {
      autoCompleteUnfinishedTools(mergedMessage.segments)
    }

    // 如果上一个 segment 也是 thinkings,累积
    if (lastSegment?.type === MessageOutputTypeEnum.Thinkings) {
      mergedMessage._rawThinkingsBuffer =
        (mergedMessage._rawThinkingsBuffer || '') + segment.content
      // 使用 RAF 节流解析
      scheduleMarkdownParse(messageId, mergedMessage, lastSegment)
    } else {
      // 新的 thinkings segment,初始化
      const newSegment = { ...segment }
      mergedMessage._rawThinkingsBuffer = newSegment.content
      newSegment.content = processMarkdown(newSegment.content)
      mergedMessage.segments.push(newSegment)
    }
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { thinkingsBuffer, isLastSegment, result } = context

    // 如果 thinkingsBuffer 为空,说明是新的 thinkings 段落开始
    // 需要自动完成未完成的工具
    if (thinkingsBuffer.length === 0) {
      autoCompleteUnfinishedTools(result)
    }

    // 累积 thinkings 内容
    thinkingsBuffer.push(segment.content)

    // 如果是最后一个 segment,输出合并后的 thinkings
    if (isLastSegment) {
      const mergedContent = thinkingsBuffer.join('')
      result.push({
        ...segment,
        content: processMarkdown(mergedContent)
      })
      thinkingsBuffer.length = 0
    }
    // 注意: 如果不是 isLastSegment,继续累积,等待非 thinkings 类型或最后一个 segment 触发 flush
  }
}

/**
 * ToolFinished Segment 处理器
 */
export class ToolFinishedHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.ToolFinished
  }

  shouldFlushTextBuffer(): boolean {
    // ToolFinished 是非文本类型,需要先 flush 文本缓冲区
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context

    try {
      const toolData = JSON.parse(segment.content)
      logger.info('[ToolFinishedHandler] Processing toolFinished', {
        toolName: toolData.tool_name,
        currentSegmentsCount: mergedMessage.segments.length
      })

      // 打印当前所有 toolStarted 段落的状态
      const toolStartedSegments = mergedMessage.segments
        .map((seg: any, idx: number) => {
          if (seg.type === MessageOutputTypeEnum.ToolStarted) {
            try {
              const startedData = JSON.parse(seg.content)
              return {
                index: idx,
                toolName: startedData.tool_name,
                isFinished: seg._isFinished || false
              }
            } catch {
              return null
            }
          }
          return null
        })
        .filter(Boolean)

      logger.info('[ToolFinishedHandler] Current toolStarted segments:', toolStartedSegments)

      const toolStartedIndex = findMatchingToolStarted(mergedMessage.segments, toolData)

      logger.info('[ToolFinishedHandler] Matching result:', {
        toolStartedIndex,
        found: toolStartedIndex !== -1
      })

      if (toolStartedIndex !== -1) {
        // 找到对应的 ToolStarted,更新其状态
        const toolSegment = mergedMessage.segments[toolStartedIndex] as any
        logger.info('[ToolFinishedHandler] Updating toolStarted segment', {
          index: toolStartedIndex,
          beforeUpdate: { _isFinished: toolSegment._isFinished },
          toolName: toolData.tool_name
        })

        toolSegment._isFinished = true
        toolSegment._finishedData = toolData

        logger.info('[ToolFinishedHandler] After update:', {
          _isFinished: toolSegment._isFinished,
          hasFinishedData: !!toolSegment._finishedData
        })
      } else {
        // 未找到对应的 ToolStarted,添加为新 segment
        logger.warn('[ToolFinishedHandler] No matching toolStarted found, adding as new segment')
        mergedMessage.segments.push({ ...segment })
      }
    } catch (error) {
      // JSON 解析失败,添加为新 segment
      logger.error('[ToolFinishedHandler] JSON parse error', error)
      mergedMessage.segments.push({ ...segment })
    }
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context

    // 使用统一的工具匹配逻辑
    try {
      const toolData = JSON.parse(segment.content)
      const toolStartedIndex = findMatchingToolStarted(result, toolData)

      if (toolStartedIndex !== -1) {
        // 找到对应的 ToolStarted,更新其状态
        const toolSegment = result[toolStartedIndex] as any
        toolSegment._isFinished = true
        toolSegment._finishedData = toolData
      } else {
        // 未找到对应的 ToolStarted,添加为新 segment
        result.push(segment)
      }
    } catch (error) {
      // JSON 解析失败,添加为新 segment
      result.push(segment)
    }
  }
}

/**
 * ToolStarted Segment 处理器
 */
export class ToolStartedHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.ToolStarted
  }

  shouldFlushTextBuffer(): boolean {
    // ToolStarted 是非文本类型,需要先 flush 文本缓冲区
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    // 添加新 segment 并标记未完成
    const newSegment = { ...segment, _isFinished: false } as any

    try {
      const toolData = JSON.parse(segment.content)
      logger.info('[ToolStartedHandler] Adding toolStarted segment', {
        toolName: toolData.tool_name,
        _isFinished: newSegment._isFinished,
        currentSegmentsCount: mergedMessage.segments.length
      })
    } catch (error) {
      logger.error('[ToolStartedHandler] Failed to parse tool data', error)
    }

    mergedMessage.segments.push(newSegment)

    logger.info('[ToolStartedHandler] After push, segments count:', mergedMessage.segments.length)
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context

    // 添加 ToolStarted 并标记未完成
    result.push({ ...segment, _isFinished: false } as any)
  }
}

/**
 * FileShow Segment 处理器
 */
export class FileShowHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.FileShow
  }

  shouldFlushTextBuffer(): boolean {
    // FileShow 是非文本类型,需要先 flush 文本缓冲区
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context

    logger.info('[FileShowHandler] Processing file-show segment', {
      currentSegmentsCount: mergedMessage.segments.length
    })

    // 直接添加 segment
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context

    // 添加当前 segment
    result.push(segment)
  }
}

/**
 * Links Segment 处理器
 *
 * 处理 out-links 类型的 segment
 */
export class LinksSegmentHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.Links
  }

  shouldFlushTextBuffer(): boolean {
    // Links 是非文本类型,需要先 flush 文本缓冲区
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context

    logger.info('[LinksSegmentHandler] Processing links segment', {
      currentSegmentsCount: mergedMessage.segments.length
    })

    // 直接添加 segment
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context

    // 添加当前 segment
    result.push(segment)
  }
}

/**
 * OutIframe Segment 处理器
 *
 * 处理 out-iframe 类型的 segment
 */
export class OutIframeHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.Iframe
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[OutIframeHandler] Processing out-iframe segment')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * DocEditor Segment 处理器
 *
 * 处理 out-doc-editor 类型的 segment
 * 注意: out-doc-editor 已整合到 out-iframe 中,但保留 handler 用于兼容
 */
export class DocEditorHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.DocEditor
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[DocEditorHandler] Processing doc-editor segment (will be rendered as iframe)')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * CanvasHtml Segment 处理器
 */
export class CanvasHtmlHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.CanvasHtml
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[CanvasHtmlHandler] Processing canvas-html segment')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * CanvasText Segment 处理器
 */
export class CanvasTextHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.CanvasText
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[CanvasTextHandler] Processing canvas-text segment')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * CanvasPpt Segment 处理器
 */
export class CanvasPptHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.CanvasPpt
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[CanvasPptHandler] Processing canvas-ppt segment')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * CanvasCard Segment 处理器
 */
export class CanvasCardHandler implements SegmentHandler {
  canHandle(segment: MessageSegment): boolean {
    return segment.type === MessageOutputTypeEnum.CanvasCard
  }

  shouldFlushTextBuffer(): boolean {
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context
    logger.info('[CanvasCardHandler] Processing canvas-card segment')
    mergedMessage.segments.push({ ...segment })
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context
    result.push(segment)
  }
}

/**
 * 默认 Segment 处理器（处理所有其他类型）
 */
export class DefaultSegmentHandler implements SegmentHandler {
  canHandle(_segment: MessageSegment): boolean {
    // 默认处理器接受所有类型
    return true
  }

  shouldFlushTextBuffer(): boolean {
    // 默认处理器处理的都是非文本类型,需要先 flush 文本缓冲区
    return true
  }

  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const { mergedMessage } = context

    logger.info('[DefaultSegmentHandler] Processing segment', {
      type: segment.type,
      currentSegmentsCount: mergedMessage.segments.length
    })

    // 直接添加 segment
    mergedMessage.segments.push({ ...segment })

    logger.info(
      '[DefaultSegmentHandler] After push, segments count:',
      mergedMessage.segments.length
    )
  }

  handleBatch(segment: MessageSegment, context: BatchContext): void {
    const { result } = context

    // 添加当前 segment
    result.push(segment)
  }
}

// ==================== Segment 处理器管理器 ====================

/**
 * Segment 处理器管理器
 *
 * 负责注册和分发 segment 到对应的处理器
 */
export class SegmentProcessor {
  private handlers: SegmentHandler[] = []

  constructor() {
    // 注册处理器（顺序很重要！）
    this.registerHandler(new TextSegmentHandler())
    this.registerHandler(new ThinkingsSegmentHandler())
    this.registerHandler(new ToolFinishedHandler())
    this.registerHandler(new ToolStartedHandler())
    this.registerHandler(new FileShowHandler())
    this.registerHandler(new LinksSegmentHandler())
    this.registerHandler(new OutIframeHandler())
    this.registerHandler(new DocEditorHandler())
    this.registerHandler(new CanvasHtmlHandler())
    this.registerHandler(new CanvasTextHandler())
    this.registerHandler(new CanvasPptHandler())
    this.registerHandler(new CanvasCardHandler())
    this.registerHandler(new DefaultSegmentHandler()) // 默认处理器放最后
  }

  /**
   * 注册处理器
   */
  registerHandler(handler: SegmentHandler): void {
    this.handlers.push(handler)
  }

  /**
   * 找到可以处理该 segment 的处理器
   */
  private findHandler(segment: MessageSegment): SegmentHandler {
    for (const handler of this.handlers) {
      if (handler.canHandle(segment)) {
        return handler
      }
    }
    // 理论上不会到这里，因为有默认处理器
    throw new Error(`No handler found for segment type: ${segment.type}`)
  }

  /**
   * 增量处理 segment（流式场景）
   */
  handleIncremental(segment: MessageSegment, context: IncrementalContext): void {
    const handler = this.findHandler(segment)
    handler.handleIncremental(segment, context)
  }

  /**
   * 批量处理 segments（历史场景）
   */
  handleBatch(segments: MessageSegment[]): MessageSegment[] {
    const result: MessageSegment[] = []
    const textBuffer: string[] = []
    const thinkingsBuffer: string[] = []

    for (let i = 0; i < segments.length; i++) {
      const segment = segments[i]
      if (!segment) continue

      const handler = this.findHandler(segment)
      const currentType = segment.type

      // 根据类型决定是否需要 flush 缓冲区
      if (currentType !== MessageOutputTypeEnum.Texts && textBuffer.length > 0) {
        // 遇到非文本类型,flush 文本缓冲区
        this.flushTextBuffer(textBuffer, result)
      }

      if (currentType !== MessageOutputTypeEnum.Thinkings && thinkingsBuffer.length > 0) {
        // 遇到非 thinkings 类型,flush thinkings 缓冲区
        this.flushThinkingsBuffer(thinkingsBuffer, result)
      }

      const context: BatchContext = {
        result,
        textBuffer,
        thinkingsBuffer,
        isLastSegment: i === segments.length - 1
      }

      handler.handleBatch(segment, context)
    }

    // 🔥 处理完所有 segments 后,自动完成未完成的工具
    autoCompleteUnfinishedTools(result)

    return result
  }

  /**
   * 输出文本缓冲区
   *
   * 将累积的文本合并后添加到结果数组
   */
  private flushTextBuffer(textBuffer: string[], result: MessageSegment[]): void {
    if (textBuffer.length > 0) {
      const mergedContent = textBuffer.join('')
      result.push({
        type: MessageOutputTypeEnum.Texts,
        role: MessageRoleEnum.Assistant,
        content: processMarkdown(mergedContent)
      })
      textBuffer.length = 0
    }
  }

  /**
   * 输出 thinkings 缓冲区
   *
   * 将累积的 thinkings 合并后添加到结果数组
   */
  private flushThinkingsBuffer(thinkingsBuffer: string[], result: MessageSegment[]): void {
    if (thinkingsBuffer.length > 0) {
      const mergedContent = thinkingsBuffer.join('')
      result.push({
        type: MessageOutputTypeEnum.Thinkings,
        role: MessageRoleEnum.Assistant,
        content: processMarkdown(mergedContent)
      })
      thinkingsBuffer.length = 0
    }
  }
}

// 导出单例
export const segmentProcessor = new SegmentProcessor()
