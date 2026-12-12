/**
 * Conversation Service - 对话流程服务
 *
 * 职责:
 * - 提供原子化的 API 调用方法 (创建会话、发送消息、停止响应、加载历史)
 * - 管理 SSE 流式连接
 * - 通过 EventBus 发送事件,不依赖 Store
 *
 * 参考架构: XNoteService (packages/shared/src/services/xnote/service.ts)
 */

import { createLogger } from '@dintal/common'
import {
  abort_conversation_processing_space_api_agent_engine_conversations__session_id__messages__sse_trigger_id__stream_delete,
  create_conversation_space_api_conversations_post,
  events_space_api_chat_events_post,
  get_conversation_history_space_api_agent_engine_conversations__session_id__history_get
} from '../../api/agent'
import type { ChatPayload, CreateConversationResponse } from '../../api/agent/types'
import { useAuthFetchStream } from '../../http/fetch'
import { ConversationEvents, conversationEventBus } from './events'
import {
  ConversationError,
  ConversationErrorType,
  MessageInputTypeEnum,
  type MessageOutputType,
  MessageOutputTypeEnum,
  MessageRoleEnum,
  type MessageSegment,
  type SendMessageRequest,
  type SendMessageResponse,
  type SSEEventData
} from './types'
import { parseSSEData } from './utils/message-parser'

const logger = createLogger('ConversationService')

/**
 * Conversation Service 类
 * 单例模式,提供对话相关的原子化方法
 */
export class ConversationService {
  // ==================== 单例模式 ====================
  private static instance: ConversationService | null = null

  static getInstance(): ConversationService {
    if (!ConversationService.instance) {
      ConversationService.instance = new ConversationService()
    }
    return ConversationService.instance
  }

  // ==================== 状态管理 ====================
  // SSE 连接控制器
  private sseController: AbortController | null = null

  // 当前 abort URL (用于停止响应)
  private abortUrl: string = ''

  // SSE 流是否已结束 (防止重复调用 handleSSEEnd)
  private sseEnded: boolean = false

  // 🔥 Canvas 流式更新累积器 (按 generation_id 分别累积,支持多个 canvas 同时流式输出)
  // Map<generation_id, { content, summary, content_index, url }>
  private canvasAccumulators: Map<
    string,
    {
      content: string
      summary: string
      content_index: string
      url: string
    }
  > = new Map()

  // ==================== 参数验证 ====================

  /**
   * 验证必传参数
   * @param value - 参数值
   * @param paramName - 参数名称
   * @throws {ConversationError} 当参数缺失时抛出验证错误
   */
  private ensure(value: any, paramName: string): void {
    if (!value) {
      throw new ConversationError(
        ConversationErrorType.VALIDATION_ERROR,
        `缺少必传参数: ${paramName}`
      )
    }
  }

  // ==================== 原子化方法 ====================

  /**
   * 创建新会话
   *
   * @param employeeId - 员工 ID
   * @param [name] - name
   * @returns 完整的会话响应对象
   */
  async createConversation(employeeId: string, name?: string): Promise<CreateConversationResponse> {
    try {
      // 验证必传参数
      await this.ensure(employeeId, 'employeeId')

      logger.info('Creating new conversation', { employeeId })

      const result = await create_conversation_space_api_conversations_post({
        name: name || `对话 - ${new Date().toLocaleString()}`,
        members: [employeeId]
      })

      if (result.error) {
        throw new Error(String(result.error))
      }

      if (!result.data) {
        throw new Error('Failed to get conversation data from response')
      }

      logger.info('Conversation created', { conversationId: result.data.id })

      // 发送会话创建事件
      conversationEventBus.emit(ConversationEvents.ConversationCreated, {
        conversation: result.data
      })

      return result.data
    } catch (error) {
      logger.error('Failed to create conversation', error)
      throw new ConversationError(ConversationErrorType.API_ERROR, '创建会话失败', error)
    }
  }

  /**
   * 发送消息
   *
   * @param request - 发送消息请求
   * @returns 发送消息响应 (包含 SSE pull URL)
   */
  async sendMessage(request: SendMessageRequest): Promise<SendMessageResponse> {
    try {
      // 验证必传参数
      await this.ensure(request.employeeId, 'employeeId')
      await this.ensure(request.token, 'token')

      logger.info('Sending message', { request })

      // 1. 如果没有会话 ID,创建新会话
      let convId = request.conversationId
      if (!convId) {
        // 提取 in-texts 作为会话名称
        const textSegment = request.segments.find(seg => seg.type === MessageInputTypeEnum.Texts)
        const conversationName = textSegment
          ? String(textSegment[MessageInputTypeEnum.Texts])
          : undefined

        const conversation = await this.createConversation(request.employeeId, conversationName)
        convId = conversation.id
      }

      // 2. 构建 API 请求体
      // 注意: API 的 Segment 类型定义为 { type, text?, textHTML? }
      // 但实际使用时需要动态属性名 (如 'in-texts')
      // 这里使用 Record 类型绕过 TypeScript 检查
      const segments = request.segments.map(segment => ({
        type: segment.type,
        [segment.type]: segment[segment.type]
      }))

      const payload: ChatPayload = {
        mode: 'run',
        type: 'flow-default-chat-push',
        target: request.employeeId,
        targetType: 'employee',
        emitter: '',
        conv: convId,
        segments: segments as any,
        token: request.token
      }

      // 添加可选的 accountId
      if (request.accountId) {
        payload.accountId = request.accountId
      }

      // 添加可选的 extend 配置
      if (request.extend) {
        payload.extend = request.extend
      }

      // 3. 发送消息到 API
      const result = await events_space_api_chat_events_post(payload)

      if (result.error) {
        throw new Error(String(result.error))
      }

      // result.data 是 API 返回的 data 字段
      // pulling 在 result.data.data 中
      const responseData = result.data as any

      if (!responseData?.data?.pulling) {
        throw new Error('Invalid response: missing pullUrl')
      }

      const response: SendMessageResponse = {
        conversationId: responseData.data.conversationId || convId,
        turnId: responseData.data.turnId || responseData.data.id || '',
        pullUrl: responseData.data.pulling
      }

      logger.info('Message sent successfully', { response })

      // 4. 开始 SSE 流式接收
      await this.startSSEStream(response.pullUrl, response.turnId)

      return response
    } catch (error) {
      logger.error('Failed to send message', error)
      throw new ConversationError(ConversationErrorType.API_ERROR, '发送消息失败', error)
    }
  }

  /**
   * 加载会话历史记录
   *
   * @param conversationId - 会话 ID
   * @returns API 结果对象(包含 response、abort 等方法)
   */
  async loadConversationHistory(conversationId: string) {
    try {
      // 验证必传参数
      await this.ensure(conversationId, 'conversationId')

      logger.info('Loading conversation history', { conversationId })

      const result =
        await get_conversation_history_space_api_agent_engine_conversations__session_id__history_get(
          conversationId
        )

      if (result.error) {
        throw new Error(String(result.error))
      }

      logger.info('Conversation history loaded', { total: result.data?.history?.length || 0 })
      return result
    } catch (error) {
      logger.error('Failed to load conversation history', error)
      throw new ConversationError(ConversationErrorType.API_ERROR, '加载历史记录失败', error)
    }
  }

  /**
   * 清空当前会话状态
   */
  clearConversation(): void {
    logger.info('Clearing conversation')

    // 重置状态
    this.sseController = null
    this.abortUrl = ''

    // 🔥 清理所有 Canvas 累积器
    this.canvasAccumulators.clear()

    logger.info('Conversation cleared')
  }

  // ==================== SSE 流式接收 ====================

  /**
   * 开始 SSE 流式接收
   *
   * @param pullUrl - SSE 拉取 URL
   * @param turnId - Turn ID
   */
  private async startSSEStream(pullUrl: string, turnId: string): Promise<void> {
    try {
      // 验证必传参数
      await this.ensure(pullUrl, 'pullUrl')
      await this.ensure(turnId, 'turnId')

      logger.info('Starting SSE stream', { pullUrl, turnId })

      // 保存 abort URL
      this.abortUrl = pullUrl

      // 重置 SSE 结束标志
      this.sseEnded = false

      // 发送流开始事件
      conversationEventBus.emit(ConversationEvents.StreamStart, { turnId })

      // 使用 useAuthFetchStream 建立 SSE 连接
      this.sseController = useAuthFetchStream(
        pullUrl,
        {
          onStart: () => {
            logger.info('SSE stream started')
          },
          onChunk: chunk => {
            this.handleSSEChunk(chunk)
          },
          onEnd: () => {
            logger.info('SSE stream ended')
            this.handleSSEEnd()
          },
          onError: error => {
            logger.error('SSE stream error', error)
            this.handleSSEError(error)
          }
        },
        {
          method: 'GET'
        }
      )
    } catch (error) {
      logger.error('Failed to start SSE stream', error)
      conversationEventBus.emit(ConversationEvents.StreamError, {
        error: error instanceof Error ? error : new Error(String(error))
      })
      throw new ConversationError(ConversationErrorType.SSE_ERROR, '建立 SSE 连接失败', error)
    }
  }

  /**
   * 处理 SSE 数据块
   */
  private handleSSEChunk(chunk: string): void {
    try {
      // 解析 SSE 数据
      const eventData = parseSSEData(chunk)
      if (!eventData) {
        logger.warn('[handleSSEChunk] parseSSEData returned null/undefined')
        return
      }

      // 检查响应码和数据结构
      const sseData = eventData as unknown as SSEEventData

      logger.info('[handleSSEChunk] Received SSE data', {
        hasData: !!sseData.data,
        hasSegments: !!sseData.data?.segments,
        isArray: Array.isArray(sseData.data?.segments),
        segmentCount: sseData.data?.segments?.length || 0,
        segmentTypes: sseData.data?.segments?.map((s: any) => s.type) || []
      })

      if (!sseData.data?.segments || !Array.isArray(sseData.data.segments)) {
        logger.warn('[handleSSEChunk] Invalid segments structure')
        return
      }

      // 检查是否是完成事件
      const hasFinished = sseData.data.segments.some(
        seg => seg.type === MessageOutputTypeEnum.Finished
      )
      if (hasFinished) {
        this.handleSSEEnd()
        return
      }

      // 处理原始 segment,转换为标准 MessageSegment 并发送事件
      sseData.data.segments.forEach(rawSegment => {
        logger.info('[handleSSEChunk] Processing raw segment', {
          type: rawSegment.type
        })

        // 🔥 检测 Canvas Text 开始 (out-canvas-text)
        if (rawSegment.type === MessageOutputTypeEnum.CanvasText) {
          logger.info('[handleSSEChunk] Canvas Text started, emitting event')
          conversationEventBus.emit(ConversationEvents.CanvasTextStart)
        }

        // 🔥 检测 Canvas HTML 开始 (out-canvas-html)
        if (rawSegment.type === MessageOutputTypeEnum.CanvasHtml) {
          logger.info('[handleSSEChunk] Canvas HTML started, emitting event')
          conversationEventBus.emit(ConversationEvents.CanvasHtmlStart)
        }

        // 🔥 检测 Canvas PPT 开始 (out-canvas-ppt)
        if (rawSegment.type === MessageOutputTypeEnum.CanvasPpt) {
          logger.info('[handleSSEChunk] Canvas PPT started, emitting event')
          conversationEventBus.emit(ConversationEvents.CanvasPptStart)
        }

        // 🔥 处理 Canvas 流式更新类型 (out-canvas-*-update)
        if (
          typeof rawSegment.type === 'string' &&
          rawSegment.type.startsWith('out-canvas-') &&
          rawSegment.type.endsWith('-update')
        ) {
          // 🔥 检测 Canvas Text 结束 (out-canvas-text-update 且 finished: true)
          if (rawSegment.type === 'out-canvas-text-update') {
            const payload = rawSegment['out-canvas-text-update']
            if (payload?.finished === true) {
              const generationId = payload?.generation_id || payload?.content_index || payload?.url
              logger.info('[handleSSEChunk] Canvas Text finished, emitting event and cleaning accumulator', {
                generationId
              })
              conversationEventBus.emit(ConversationEvents.CanvasTextEnd)
              // 🔥 清理对应的累积器
              if (generationId) {
                this.canvasAccumulators.delete(generationId)
              }
            }
          }

          // 🔥 检测 Canvas HTML 结束 (out-canvas-html-update 且 finished: true)
          if (rawSegment.type === 'out-canvas-html-update') {
            const payload = rawSegment['out-canvas-html-update']
            if (payload?.finished === true) {
              const generationId = payload?.generation_id || payload?.content_index || payload?.url
              logger.info('[handleSSEChunk] Canvas HTML finished, emitting event and cleaning accumulator', {
                generationId
              })
              conversationEventBus.emit(ConversationEvents.CanvasHtmlEnd)
              // 🔥 清理对应的累积器
              if (generationId) {
                this.canvasAccumulators.delete(generationId)
              }
            }
          }

          // 🔥 检测 Canvas PPT 结束 (out-canvas-ppt-update 且 finished: true)
          if (rawSegment.type === 'out-canvas-ppt-update') {
            const payload = rawSegment['out-canvas-ppt-update']
            if (payload?.finished === true) {
              const generationId = payload?.generation_id || payload?.content_index || payload?.url
              logger.info('[handleSSEChunk] Canvas PPT finished, emitting event and cleaning accumulator', {
                generationId
              })
              conversationEventBus.emit(ConversationEvents.CanvasPptEnd)
              // 🔥 清理对应的累积器
              if (generationId) {
                this.canvasAccumulators.delete(generationId)
              }
            }
          }

          this.handleCanvasStreamUpdate(rawSegment)
          return
        }

        // 🔥 不再需要重置全局累积变量 (因为使用 Map 结构,每个 canvas 独立累积)

        const segment = this.normalizeSegment(rawSegment)
        if (segment) {
          logger.info('[handleSSEChunk] Emitting SegmentReceived event', {
            segmentType: segment.type
          })
          conversationEventBus.emit(ConversationEvents.SegmentReceived, { segment })
        } else {
          logger.warn('[handleSSEChunk] normalizeSegment returned null', {
            rawSegmentType: rawSegment.type
          })
        }
      })
    } catch (error) {
      logger.error('Failed to handle SSE chunk', { chunk, error })
    }
  }

  /**
   * 标准化原始 Segment 为 MessageSegment
   */
  private normalizeSegment(rawSegment: any): MessageSegment | null {
    const type = rawSegment.type as MessageOutputType

    logger.info('[normalizeSegment] Processing segment', {
      type,
      hasTypeProperty: rawSegment[type] !== undefined,
      rawSegmentKeys: Object.keys(rawSegment)
    })

    // out-texts
    if (
      type === MessageOutputTypeEnum.Texts &&
      rawSegment[MessageOutputTypeEnum.Texts] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-texts segment')
      return {
        type: MessageOutputTypeEnum.Texts,
        role: MessageRoleEnum.Assistant,
        content: rawSegment[MessageOutputTypeEnum.Texts]
      }
    }

    // out-texts-audio
    if (
      type === MessageOutputTypeEnum.TextsAudio &&
      rawSegment[MessageOutputTypeEnum.TextsAudio] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-texts-audio segment')
      return {
        type: MessageOutputTypeEnum.TextsAudio,
        role: MessageRoleEnum.Assistant,
        content: rawSegment[MessageOutputTypeEnum.TextsAudio]
      }
    }

    // out-thinkings
    if (
      type === MessageOutputTypeEnum.Thinkings &&
      rawSegment[MessageOutputTypeEnum.Thinkings] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-thinkings segment')
      return {
        type: MessageOutputTypeEnum.Thinkings,
        role: MessageRoleEnum.Assistant,
        content: rawSegment[MessageOutputTypeEnum.Thinkings]
      }
    }

    // out-tools: 不处理,因为使用的是out-toolStarted out-toolFinished

    // out-toolStarted
    if (
      type === MessageOutputTypeEnum.ToolStarted &&
      rawSegment[MessageOutputTypeEnum.ToolStarted] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-toolStarted segment')
      return {
        type: MessageOutputTypeEnum.ToolStarted,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.ToolStarted])
      }
    }

    // out-toolFinished
    if (
      type === MessageOutputTypeEnum.ToolFinished &&
      rawSegment[MessageOutputTypeEnum.ToolFinished] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-toolFinished segment')
      return {
        type: MessageOutputTypeEnum.ToolFinished,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.ToolFinished])
      }
    }

    // out-links
    if (
      type === MessageOutputTypeEnum.Links &&
      rawSegment[MessageOutputTypeEnum.Links] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-links segment', {
        linksData: rawSegment[MessageOutputTypeEnum.Links]
      })
      return {
        type: MessageOutputTypeEnum.Links,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.Links])
      }
    }

    // out-file-show
    if (
      type === MessageOutputTypeEnum.FileShow &&
      rawSegment[MessageOutputTypeEnum.FileShow] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-file-show segment', {
        fileData: rawSegment[MessageOutputTypeEnum.FileShow]
      })
      return {
        type: MessageOutputTypeEnum.FileShow,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.FileShow])
      }
    }

    // out-iframe
    if (
      type === MessageOutputTypeEnum.Iframe &&
      rawSegment[MessageOutputTypeEnum.Iframe] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-iframe segment', {
        iframeData: rawSegment[MessageOutputTypeEnum.Iframe]
      })
      return {
        type: MessageOutputTypeEnum.Iframe,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.Iframe])
      }
    }

    // out-doc-editor (整合到 out-iframe,但保留兼容)
    if (
      type === MessageOutputTypeEnum.DocEditor &&
      rawSegment[MessageOutputTypeEnum.DocEditor] !== undefined
    ) {
      logger.info(
        '[normalizeSegment] Returning out-doc-editor segment (will be rendered as iframe)',
        {
          docData: rawSegment[MessageOutputTypeEnum.DocEditor]
        }
      )
      return {
        type: MessageOutputTypeEnum.DocEditor,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.DocEditor])
      }
    }

    // out-canvas-html
    if (
      type === MessageOutputTypeEnum.CanvasHtml &&
      rawSegment[MessageOutputTypeEnum.CanvasHtml] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-canvas-html segment', {
        htmlData: rawSegment[MessageOutputTypeEnum.CanvasHtml]
      })

      // 🔥 如果初始 segment 有 delta_content，初始化累积器并发送流式更新事件
      const payload = rawSegment[MessageOutputTypeEnum.CanvasHtml]
      if (payload?.delta_content) {
        const generationId = payload.generation_id || payload.content_index || payload.url
        if (generationId) {
          // 初始化累积器
          this.canvasAccumulators.set(generationId, {
            content: payload.delta_content,
            summary: '',
            content_index: payload.content_index || '',
            url: payload.url || ''
          })
          logger.info('[normalizeSegment] Initialized canvas-html accumulator', {
            generationId,
            initialLength: payload.delta_content.length
          })

          // 🔥 发送初始流式更新事件
          conversationEventBus.emit(ConversationEvents.CanvasStreamUpdate, {
            segmentType: MessageOutputTypeEnum.CanvasHtml,
            generation_id: generationId,
            content_index: payload.content_index,
            url: payload.url,
            delta_content: payload.delta_content
          })
        }
      }

      return {
        type: MessageOutputTypeEnum.CanvasHtml,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.CanvasHtml])
      }
    }

    // out-canvas-text
    if (
      type === MessageOutputTypeEnum.CanvasText &&
      rawSegment[MessageOutputTypeEnum.CanvasText] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-canvas-text segment', {
        textData: rawSegment[MessageOutputTypeEnum.CanvasText]
      })

      // 🔥 如果初始 segment 有 delta_content，初始化累积器并发送流式更新事件
      const payload = rawSegment[MessageOutputTypeEnum.CanvasText]
      if (payload?.delta_content) {
        const generationId = payload.generation_id || payload.content_index || payload.url
        if (generationId) {
          // 初始化累积器
          this.canvasAccumulators.set(generationId, {
            content: payload.delta_content,
            summary: '',
            content_index: payload.content_index || '',
            url: payload.url || ''
          })
          logger.info('[normalizeSegment] Initialized canvas-text accumulator', {
            generationId,
            initialLength: payload.delta_content.length
          })

          // 🔥 发送初始流式更新事件
          conversationEventBus.emit(ConversationEvents.CanvasStreamUpdate, {
            segmentType: MessageOutputTypeEnum.CanvasText,
            generation_id: generationId,
            content_index: payload.content_index,
            url: payload.url,
            delta_content: payload.delta_content
          })
        }
      }

      return {
        type: MessageOutputTypeEnum.CanvasText,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.CanvasText])
      }
    }

    // out-canvas-ppt
    if (
      type === MessageOutputTypeEnum.CanvasPpt &&
      rawSegment[MessageOutputTypeEnum.CanvasPpt] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-canvas-ppt segment', {
        pptData: rawSegment[MessageOutputTypeEnum.CanvasPpt]
      })

      // 🔥 如果初始 segment 有 delta_content/delta_summary，初始化累积器并发送流式更新事件
      const payload = rawSegment[MessageOutputTypeEnum.CanvasPpt]
      if (payload?.delta_content || payload?.delta_summary) {
        const generationId = payload.generation_id || payload.content_index || payload.url
        if (generationId) {
          // 初始化累积器
          this.canvasAccumulators.set(generationId, {
            content: payload.delta_content || '',
            summary: payload.delta_summary || '',
            content_index: payload.content_index || '',
            url: payload.url || ''
          })
          logger.info('[normalizeSegment] Initialized canvas-ppt accumulator', {
            generationId,
            contentLength: payload.delta_content?.length || 0,
            summaryLength: payload.delta_summary?.length || 0
          })

          // 🔥 发送初始流式更新事件
          conversationEventBus.emit(ConversationEvents.CanvasStreamUpdate, {
            segmentType: MessageOutputTypeEnum.CanvasPpt,
            generation_id: generationId,
            content_index: payload.content_index,
            url: payload.url,
            delta_content: payload.delta_content,
            delta_summary: payload.delta_summary
          })
        }
      }

      return {
        type: MessageOutputTypeEnum.CanvasPpt,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.CanvasPpt])
      }
    }

    // out-canvas-card
    if (
      type === MessageOutputTypeEnum.CanvasCard &&
      rawSegment[MessageOutputTypeEnum.CanvasCard] !== undefined
    ) {
      logger.info('[normalizeSegment] Returning out-canvas-card segment', {
        cardData: rawSegment[MessageOutputTypeEnum.CanvasCard]
      })
      return {
        type: MessageOutputTypeEnum.CanvasCard,
        role: MessageRoleEnum.Assistant,
        content: JSON.stringify(rawSegment[MessageOutputTypeEnum.CanvasCard])
      }
    }

    // user_input: 不处理,因为前端发送消息时已经创建了用户消息

    // 其他类型暂不处理
    logger.info('[normalizeSegment] Returning null (unhandled type)', { type })
    return null
  }

  /**
   * 处理 Canvas 流式更新
   *
   * 处理 out-canvas-*-update 类型的流式更新
   * 按 generation_id 分别累积 delta_content 和 delta_summary,发送事件
   *
   * 🔥 修复: 支持多个 canvas 同时流式输出,互不干扰
   * - 使用 Map 结构按 generation_id 分别累积
   * - 事件 payload 包含 generation_id 用于精确匹配组件
   *
   * 注意: Service 层只负责累积和发送原始数据
   * convIndex/segIndex/customId 由 Store 层计算
   */
  private handleCanvasStreamUpdate(rawSegment: any): void {
    const updateType = rawSegment.type // 'out-canvas-text-update'
    const segmentType = updateType.slice(0, -'-update'.length) // 'out-canvas-text'
    const payload = rawSegment[updateType]

    // 🔥 获取唯一标识符 (优先使用 generation_id)
    const generationId = payload?.generation_id || payload?.content_index || payload?.url
    if (!generationId) {
      logger.warn('[handleCanvasStreamUpdate] Missing identifier (generation_id/content_index/url)', {
        updateType,
        payload
      })
      return
    }

    logger.info('[handleCanvasStreamUpdate] Processing canvas stream update', {
      updateType,
      segmentType,
      generationId,
      contentIndex: payload?.content_index,
      hasDeltaContent: !!payload?.delta_content,
      hasDeltaSummary: !!payload?.delta_summary
    })

    // 🔥 初始化累积器 (如果不存在)
    if (!this.canvasAccumulators.has(generationId)) {
      this.canvasAccumulators.set(generationId, {
        content: '',
        summary: '',
        content_index: payload?.content_index || '',
        url: payload?.url || ''
      })
      logger.info('[handleCanvasStreamUpdate] Created new accumulator', {
        generationId,
        contentIndex: payload?.content_index
      })
    }

    // 🔥 获取累积器
    const accumulator = this.canvasAccumulators.get(generationId)!

    // 累积 delta_content
    if (payload?.delta_content) {
      accumulator.content += payload.delta_content
      logger.debug('[handleCanvasStreamUpdate] Accumulated delta_content', {
        generationId,
        deltaLength: payload.delta_content.length,
        totalLength: accumulator.content.length
      })
    }

    // 累积 delta_summary (仅 out-canvas-ppt)
    if (payload?.delta_summary) {
      accumulator.summary += payload.delta_summary
      logger.debug('[handleCanvasStreamUpdate] Accumulated delta_summary', {
        generationId,
        deltaLength: payload.delta_summary.length,
        totalLength: accumulator.summary.length
      })
    }

    // 🔥 发送流式更新事件 (包含标识符)
    conversationEventBus.emit(ConversationEvents.CanvasStreamUpdate, {
      segmentType,
      generation_id: generationId, // ✅ 新增: 唯一标识符
      content_index: accumulator.content_index, // ✅ 新增: 内容索引
      url: accumulator.url, // ✅ 新增: URL
      delta_content: accumulator.content,
      delta_summary: accumulator.summary
    })
  }

  /**
   * 处理 SSE 流结束
   */
  private handleSSEEnd(): void {
    // 防止重复调用 (finished segment 和 onEnd 回调都会触发)
    if (this.sseEnded) {
      return
    }
    this.sseEnded = true

    logger.info('Handling SSE end', {
      activeAccumulators: this.canvasAccumulators.size
    })

    // 🔥 清理所有 Canvas 累积器
    this.canvasAccumulators.clear()

    // 发送流结束事件
    conversationEventBus.emit(ConversationEvents.StreamEnd)

    // 清理会话状态
    this.clearConversation()
  }

  /**
   * 处理 SSE 错误
   */
  private handleSSEError(error: Error): void {
    logger.error('SSE error occurred', error)

    // 发送错误事件
    conversationEventBus.emit(ConversationEvents.StreamError, { error })

    // 标记流式传输结束
    this.handleSSEEnd()
  }

  /**
   * 停止当前响应
   *
   * @returns Promise<void>
   */
  async stopSSEStream(): Promise<void> {
    try {
      logger.info('Stopping SSE stream')

      // 1. 优先调用后端 abort 接口 (会自动结束 SSE 流)
      if (this.abortUrl) {
        // 从 abortUrl 解析 sessionId 和 sseTriggerId
        // URL 格式: /space-api/agent-engine/conversations/{session_id}/messages/{sse_trigger_id}/stream
        const match = this.abortUrl.match(/conversations\/([^/]+)\/messages\/([^/]+)\/stream/)
        if (match) {
          const [, sessionId, sseTriggerId] = match
          if (sessionId && sseTriggerId) {
            logger.info('Aborting conversation processing via API', {
              sessionId,
              sseTriggerId
            })

            const result =
              await abort_conversation_processing_space_api_agent_engine_conversations__session_id__messages__sse_trigger_id__stream_delete(
                sessionId,
                sseTriggerId
              )

            if (result.error) {
              throw new Error(String(result.error))
            }

            logger.info('Conversation processing aborted successfully')
          }
        }
      } else if (this.sseController) {
        // 2. 如果 abortUrl 不存在,才手动取消 SSE 连接
        logger.info('No abort URL available, manually cancelling SSE connection')
        this.sseController.abort()
      }

      // 3. 发送流结束事件
      conversationEventBus.emit(ConversationEvents.StreamEnd)

      // 4. 清理会话状态
      this.clearConversation()

      logger.info('SSE stream stopped successfully')
    } catch (error) {
      logger.error('Failed to stop SSE stream', error)
      // 即使失败也要清理状态和发送流结束事件
      conversationEventBus.emit(ConversationEvents.StreamEnd)
      this.clearConversation()
      throw new ConversationError(ConversationErrorType.API_ERROR, '停止响应失败', error)
    }
  }
}

/**
 * 导出单例实例
 */
export const conversationService = ConversationService.getInstance()
