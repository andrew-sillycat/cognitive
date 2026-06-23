/**
 * Conversation Store - 会话状态管理
 *
 * 管理当前会话的所有状态:
 * - 会话 ID
 * - 消息列表
 * - 加载状态
 * - SSE 连接状态
 *
 * 职责:
 * - 监听 EventBus 事件自动更新消息列表
 * - 提供高级业务方法 (sendMessage, loadHistory)
 * - 使用 message-parser 工具智能处理消息拼接
 */

import { useAuthStore } from '@dintal/auth'
import { createLogger } from '@dintal/common'
import type { AxiosProgressEvent } from 'axios'
import { defineStore } from 'pinia'
import { httpInstance } from '../../../http/instance'
import { ConversationEvents, conversationEventBus } from '../events'
import { conversationService } from '../service'
import type {
  Message,
  MessageInputType,
  MessageSegment,
  MessageSegmentPayload,
  SendMessageExtendConfig
} from '../types'
import { CANVAS_MESSAGE_TYPES, MessageInputTypeEnum, MessageOutputTypeEnum } from '../types'
import {
  addSegmentToMessages,
  convertHistoryToMessages,
  createAssistantPlaceholder,
  createUserMessageFromSegments,
  markMessageStreamingEnd,
  processMarkdown
} from '../utils/message-parser'
import type { IncrementalContext } from '../utils/segment-handlers'
import { segmentProcessor } from '../utils/segment-handlers'
import { useEmployeeStore } from './employee'

const logger = createLogger('ConversationStore')

/**
 * 文件上传项定义
 */
export interface UploadingFile {
  /** 临时唯一 ID */
  id: string
  /** 原始文件对象 */
  file: File
  /** 文件名 */
  name: string
  /** 文件大小(字节) */
  size: number
  /** 消息类型 (如 'in-images') */
  type: MessageInputType
  /** 文件地址(上传成功后) */
  location: string
  /** 本地文件路径 (移动端用于预览) */
  localPath?: string
  /** 上传进度 0-100 */
  progress: number
  /** 上传状态 */
  status: 'uploading' | 'success' | 'error'
  /** 错误信息 */
  error?: string
  /** 用于取消上传 */
  cancelToken?: AbortController
}

/**
 * 快捷技能数据结构
 */
export interface QuickSkillData {
  /** 技能名称 */
  name: string
  /** 技能内容 */
  content: string
  /** 技能描述 */
  description: string
  /** 文档 ID */
  docId: string
}

/**
 * Conversation Store State 类型定义
 */
interface ConversationState {
  /** 当前会话 ID */
  conversationId: string
  /** 消息列表 (原始数据) */
  messages: Message[]
  /** 合并后的消息列表 (预处理结果,用于渲染) */
  messagesWithMergedTexts: Message[]
  /** 是否正在加载历史消息 */
  isLoadingHistory: boolean
  /** 是否正在发送消息 */
  isSending: boolean
  /** 是否正在接收流式响应 */
  isStreaming: boolean
  /** 当前 SSE 连接的 abort URL */
  abortUrl: string
  /** 当前 Turn ID */
  currentTurnId: string
  /** 扩展配置 (联网搜索、深度思考等) */
  extendConfig: Partial<SendMessageExtendConfig>
  /** 待上传/上传中的文件列表 */
  uploadingFiles: UploadingFile[]
  /** 待发送的快捷技能 (类似 uploadingFiles) */
  skill: QuickSkillData | null
  /** EventBus 监听器清理函数 */
  _eventListenerCleanups: Array<() => void>
  /** RAF 节流标记：是否已调度 Markdown 解析 */
  _parseScheduled: boolean
  /** RAF 节流标记：待解析的消息 ID */
  _pendingParseMessageId: string
  /** 历史加载 abort 控制器 */
  _historyAbortController: (() => void) | null
  /**
   * CanvasCard innerText 映射表
   * key: customId, value: innerText
   * 发送消息前同步所有 CanvasCard，发送后清空
   */
  _canvasCardInnerTextMap: Record<string, string>
}

export const useConversationStore = defineStore('conversation', {
  // ==================== State ====================
  state: (): ConversationState => ({
    conversationId: '',
    messages: [],
    messagesWithMergedTexts: [],
    isLoadingHistory: false,
    isSending: false,
    isStreaming: false,
    abortUrl: '',
    currentTurnId: '',
    extendConfig: {
      internet_status: false,
      isUserMemory: true,
      isAgentMemory: true,
      isEpisodicMemory: true
    },
    uploadingFiles: [],
    skill: null,
    _eventListenerCleanups: [],
    _parseScheduled: false,
    _pendingParseMessageId: '',
    _historyAbortController: null,
    _canvasCardInnerTextMap: {}
  }),

  // ==================== Getters ====================
  getters: {
    /** 是否有消息 */
    hasMessages: state => state.messages.length > 0,

    /** 最后一条消息 (原始数据) */
    lastMessage: state => {
      return state.messages.length > 0 ? state.messages[state.messages.length - 1] : null
    },

    /** 最后一条消息 (合并后数据) */
    lastMergedMessage: state => {
      return state.messagesWithMergedTexts.length > 0
        ? state.messagesWithMergedTexts[state.messagesWithMergedTexts.length - 1]
        : null
    },

    /** 是否可以发送消息 (不在发送中、不在流式接收中、不在加载历史消息中、没有文件正在上传) */
    canSendMessage: state => {
      const hasUploadingFiles = state.uploadingFiles.some(f => f.status === 'uploading')
      return !state.isSending && !state.isStreaming && !state.isLoadingHistory && !hasUploadingFiles
    },

    /**
     * Canvas 消息列表 (只包含画布类型的消息)
     * 过滤出 FileShow, DocEditor, CanvasHtml, CanvasText, CanvasPpt, CanvasCard 类型
     * 并保存每个 segment 的原始索引 (_originalIndex) 用于与 ConversationArea 对应
     */
    canvasMessages: state => {
      return state.messagesWithMergedTexts
        .map(message => {
          // 🔥 保存每个 segment 的原始索引 (用于与 ConversationArea 对应)
          const canvasSegments = message.segments
            .map((segment, originalIndex) => ({
              ...segment,
              _originalIndex: originalIndex // 保存原始索引
            }))
            .filter(segment => CANVAS_MESSAGE_TYPES.includes(segment.type as any))

          return {
            ...message,
            segments: canvasSegments
          }
        })
        .filter(message => message.segments.length > 0)
    },

    /**
     * 是否有 Canvas 消息
     */
    hasCanvasMessages(): boolean {
      return this.canvasMessages.length > 0
    }
  },

  // ==================== Actions ====================
  actions: {
    /**
     * 智能合并消息的 Segment
     * 将新 segment 添加到最后一条消息,并实时合并连续的文本 segment
     * 【策略模式】使用 SegmentProcessor 统一处理所有 segment 类型
     * 【性能优化】使用 RAF 节流解析,每帧最多解析 1 次 (避免高频重复解析)
     */
    _mergeSegmentToLastMessage(segment: MessageSegment) {
      // 1. 更新原始消息列表
      this.messages = addSegmentToMessages(this.messages, segment)

      // 2. 获取最后一条原始消息
      const lastMessage = this.messages[this.messages.length - 1]
      if (!lastMessage) return

      // 3. 查找合并后列表中对应的消息 (按 ID 匹配)
      const mergedMessageIndex = this.messagesWithMergedTexts.findIndex(
        m => m.id === lastMessage.id
      )

      // 4. 如果是新消息,初始化
      if (mergedMessageIndex === -1) {
        this.messagesWithMergedTexts.push({
          ...lastMessage,
          segments: [],
          _rawTextBuffer: '' // 存储原始文本累积值
        } as any)
      }

      const mergedMessage = this.messagesWithMergedTexts[
        mergedMessageIndex === -1 ? this.messagesWithMergedTexts.length - 1 : mergedMessageIndex
      ] as any

      if (!mergedMessage) return

      // 5. 使用策略模式处理 segment (替代原有的 if-else 逻辑)
      const lastSegment = mergedMessage.segments[mergedMessage.segments.length - 1]
      const context: IncrementalContext = {
        mergedMessage,
        lastSegment,
        messageId: lastMessage.id,
        scheduleMarkdownParse: this._scheduleMarkdownParse.bind(this)
      }

      segmentProcessor.handleIncremental(segment, context)

      // 6. 更新 isStreaming 状态
      mergedMessage.isStreaming = lastMessage.isStreaming
    },

    /**
     * 调度 Markdown 解析 (RAF 节流)
     * 同一帧内多次调用只会解析一次,性能提升 10-100 倍
     *
     * @param messageId - 消息 ID
     * @param mergedMessage - 合并后的消息对象
     * @param targetSegment - 目标 segment
     */
    _scheduleMarkdownParse(messageId: string, mergedMessage: any, targetSegment: MessageSegment) {
      // 如果已调度且是同一消息,直接返回 (节流)
      if (this._parseScheduled && this._pendingParseMessageId === messageId) {
        return
      }

      // 标记已调度
      this._parseScheduled = true
      this._pendingParseMessageId = messageId

      // 下一帧执行解析
      requestAnimationFrame(() => {
        // 根据 segment 类型选择对应的 buffer
        let rawBuffer: string
        if (targetSegment.type === MessageOutputTypeEnum.Thinkings) {
          rawBuffer = mergedMessage._rawThinkingsBuffer
        } else {
          rawBuffer = mergedMessage._rawTextBuffer
        }

        targetSegment.content = processMarkdown(rawBuffer)
        this._parseScheduled = false
        this._pendingParseMessageId = ''
      })
    },

    /**
     * 重新计算整个 messagesWithMergedTexts
     * 用于加载历史消息或重置时
     *
     * 【关键优化】由于 convertHistoryToMessages 已按 turnId 合并消息,
     * 不再需要跨消息匹配 ToolStarted 和 ToolFinished,使用策略模式统一处理
     */
    _rebuildMergedMessages() {
      this.messagesWithMergedTexts = this.messages.map(message => ({
        ...message,
        segments: segmentProcessor.handleBatch(message.segments)
      }))
    },

    /**
     * 初始化 EventBus 监听器
     * 应该在进入对话页面时调用
     */
    initEventListeners() {
      // 清理旧的监听器 (防止重复注册)
      this.cleanupEventListeners()

      // 监听会话创建事件
      const off1 = conversationEventBus.on(
        ConversationEvents.ConversationCreated,
        ({ conversation }) => {
          this.conversationId = conversation.id
          logger.info('Conversation created', { conversationId: conversation.id })
        }
      )

      // 监听流开始事件
      const off2 = conversationEventBus.on(ConversationEvents.StreamStart, ({ turnId }) => {
        this.isStreaming = true
        this.currentTurnId = turnId
        logger.info('Stream started', { turnId })

        // 创建 AI 占位消息
        const aiMessage = createAssistantPlaceholder()
        this.messages.push(aiMessage)
        this.messagesWithMergedTexts.push({
          ...aiMessage,
          segments: []
        })
      })

      // 监听 Segment 接收事件 - 使用智能合并
      const off3 = conversationEventBus.on(ConversationEvents.SegmentReceived, ({ segment }) => {
        logger.debug('Segment received', { segment })
        this._mergeSegmentToLastMessage(segment)
      })

      // 监听流结束事件
      const off4 = conversationEventBus.on(ConversationEvents.StreamEnd, () => {
        this.isStreaming = false
        this.currentTurnId = ''
        this.abortUrl = ''
        logger.info('Stream ended')

        // 标记最后一条消息的流式传输完成
        this.messages = markMessageStreamingEnd(this.messages)
        if (this.messagesWithMergedTexts.length > 0) {
          const lastMerged = this.messagesWithMergedTexts[this.messagesWithMergedTexts.length - 1]
          if (lastMerged) {
            lastMerged.isStreaming = false
          }
        }
      })

      // 监听流错误事件
      const off5 = conversationEventBus.on(ConversationEvents.StreamError, ({ error }) => {
        this.isStreaming = false
        this.currentTurnId = ''
        this.abortUrl = ''
        logger.error('Stream error', error)

        // 标记流式传输完成
        this.messages = markMessageStreamingEnd(this.messages)
        if (this.messagesWithMergedTexts.length > 0) {
          const lastMerged = this.messagesWithMergedTexts[this.messagesWithMergedTexts.length - 1]
          if (lastMerged) {
            lastMerged.isStreaming = false
          }
        }
      })

      // 保存清理函数
      this._eventListenerCleanups = [off1, off2, off3, off4, off5]

      logger.info('EventBus listeners initialized')
    },

    /**
     * 清理 EventBus 监听器
     * 应该在离开对话页面时调用
     */
    cleanupEventListeners() {
      this._eventListenerCleanups.forEach(cleanup => cleanup())
      this._eventListenerCleanups = []
      logger.info('EventBus listeners cleaned up')
    },

    // ==================== 高级业务方法 ====================

    /**
     * 内部方法：清空会话状态
     * 包括消息列表、流状态、员工临时状态等
     */
    _clearConversationState() {
      this.conversationId = ''
      this.messages = []
      this.messagesWithMergedTexts = []
      this.isStreaming = false
      this.isSending = false
      this.currentTurnId = ''
      this.abortUrl = ''
      this.clearAllCanvasCardInnerText()

      const employeeStore = useEmployeeStore()
      employeeStore.clearPendingSkill()
      employeeStore.clearCurrentFile()
    },

    /**
     * 创建新会话
     * 清空当前会话状态,准备开始新的对话
     * 注意: 不会立即调用创建会话 API,会在第一次 sendMessage 时自动创建
     */
    newConversation() {
      // 检查是否可以创建新会话 (不在发送中、不在流式接收中、不在加载历史消息中)
      if (!this.canSendMessage) {
        logger.warn('Cannot start new conversation: message is being sent or streaming')
        return
      }

      logger.info('Starting new conversation')
      this._clearConversationState()
      logger.info('New conversation state initialized')
    },

    /**
     * 切换到已有会话
     * @param conversationId - 会话 ID
     */
    async switchToConversation(conversationId: string): Promise<void> {
      // 安全检查
      if (!this.canSendMessage) {
        const error = new Error('Cannot switch conversation while sending or streaming')
        logger.warn('Cannot switch conversation: message is being sent or streaming')
        throw error
      }

      try {
        logger.info('Switching to conversation', { conversationId })

        // 清空当前会话状态
        this._clearConversationState()

        // 设置新的会话 ID
        this.conversationId = conversationId

        // 加载历史消息
        await this.loadHistory()

        logger.info('Conversation switched successfully', {
          conversationId,
          messageCount: this.messages.length
        })
      } catch (error) {
        logger.error('Failed to switch conversation', error)
        throw error
      }
    },

    /**
     * 发送消息 (高级方法)
     *
     * @param text - 消息文本
     * @param customExtend - 自定义扩展配置 (可选,会与 store 中的 extendConfig 合并)
     */
    async sendMessage(
      text: string,
      customExtend?: Partial<SendMessageExtendConfig>
    ): Promise<void> {
      try {
        // 0. 获取员工 ID、账户 ID 和 Token
        const employeeStore = useEmployeeStore()
        const employeeId = employeeStore.employeeId

        if (!employeeId) {
          const error = new Error('Employee not selected')
          logger.error('Cannot send message: employee not selected')
          throw error
        }

        const authStore = useAuthStore()
        const accountId = authStore.user?.id
        const token = authStore.accessToken

        if (!token) {
          const error = new Error('Access token not available')
          logger.error('Cannot send message: access token not available')
          throw error
        }

        this.isSending = true
        logger.info('Sending message', { text, employeeId, accountId, customExtend })

        // 1. 构建 segments 数组 (文本 + 已上传文件)
        const segments: MessageSegmentPayload[] = []

        // 添加文本 segment (如果有文本)
        if (text.trim()) {
          segments.push({
            type: MessageInputTypeEnum.Texts,
            [MessageInputTypeEnum.Texts]: text
          })
        }

        // 添加已上传成功的文件 segments (按顺序连续分组)
        const successfulFiles = this.uploadingFiles.filter(f => f.status === 'success')

        // 按顺序连续分组: image1 image2 docs1 image3 -> [image1,image2], [docs1], [image3]
        let currentGroup: Array<{ name: string; location: string }> = []
        let currentType: MessageInputType | null = null

        for (const file of successfulFiles) {
          // 如果类型变化,保存当前组并开始新组
          if (currentType !== null && currentType !== file.type) {
            if (currentGroup.length > 0) {
              segments.push({
                type: currentType,
                [currentType]: currentGroup
              })
            }
            currentGroup = []
          }

          currentType = file.type
          currentGroup.push({
            name: file.name,
            location: file.location
          })
        }

        // 保存最后一组
        if (currentType !== null && currentGroup.length > 0) {
          segments.push({
            type: currentType,
            [currentType]: currentGroup
          })
        }

        // 添加快捷技能 segment (如果存在)
        if (this.skill) {
          segments.push({
            type: MessageInputTypeEnum.Command,
            [MessageInputTypeEnum.Command]: this.skill.content
          })
          logger.info('Added skill segment', { skill: this.skill })
        }

        // 添加所有 CanvasCard 的 Slides segments
        // 注意: Object.entries() 保持插入顺序，而插入顺序已经是画布顺序（由 CanvasArea 遍历 slides 时保证）
        const innerTextEntries = Object.entries(this._canvasCardInnerTextMap)

        if (innerTextEntries.length > 0) {
          logger.info('Adding Slides segments from CanvasCards', {
            count: innerTextEntries.length
          })

          // 为每个 CanvasCard 添加一个 Slides segment
          for (const [customId, innerText] of innerTextEntries) {
            segments.push({
              type: MessageInputTypeEnum.Slides,
              [MessageInputTypeEnum.Slides]: innerText
            })

            logger.debug('Added Slides segment', {
              customId,
              innerTextLength: innerText.length
            })
          }

          logger.info('Added all Slides segments', {
            totalCount: innerTextEntries.length,
            totalLength: innerTextEntries.reduce((sum, [, text]) => sum + text.length, 0)
          })
        }

        logger.info('Built segments', {
          segments,
          uploadedFilesCount: successfulFiles.length,
          canvasCardCount: innerTextEntries.length
        })

        // 2. 添加用户消息到 UI (使用完整的 segments,包含文本+文件)
        const userMessage = createUserMessageFromSegments(segments)
        this.messages.push(userMessage)
        this.messagesWithMergedTexts.push({ ...userMessage })

        // 3. 合并扩展配置 (customExtend 优先级更高)
        const finalExtend = {
          ...this.extendConfig,
          ...customExtend
        }

        // 4. 调用 Service 发送消息 (Service 会自动触发 EventBus 事件)
        const response = await conversationService.sendMessage({
          conversationId: this.conversationId || undefined,
          employeeId,
          segments,
          accountId,
          extend: finalExtend,
          token
        })

        // 5. 更新会话 ID 和 abort URL
        if (response.conversationId) {
          this.conversationId = response.conversationId
        }
        this.abortUrl = response.pullUrl

        // 6. 发送成功后清空已上传的文件、技能和 CanvasCard innerText
        this.clearUploadedFiles()
        this.clearSkill()
        this.clearAllCanvasCardInnerText()

        logger.info('Message sent successfully', { response })
      } catch (error) {
        logger.error('Failed to send message', error)
        throw error
      } finally {
        this.isSending = false
      }
    },

    /**
     * 停止当前响应
     */
    async stopResponse(): Promise<void> {
      try {
        logger.info('Stopping response')
        await conversationService.stopSSEStream()
      } catch (error) {
        logger.error('Failed to stop response', error)
        throw error
      }
    },

    /**
     * 加载会话历史记录
     */
    async loadHistory(): Promise<void> {
      try {
        if (!this.conversationId) {
          logger.warn('Cannot load history: conversationId is empty')
          return
        }

        this.isLoadingHistory = true
        logger.info('Loading conversation history', { conversationId: this.conversationId })

        const result = await conversationService.loadConversationHistory(this.conversationId)

        // 保存 abort 控制器
        this._historyAbortController = result.abort || null

        // 将历史记录转换为 Message[] 格式
        const historyMessages = convertHistoryToMessages(result.data?.history || [])
        this.messages = historyMessages

        // 重新构建合并后的消息列表
        this._rebuildMergedMessages()

        logger.info('History loaded', {
          historyCount: result.data?.history?.length || 0,
          messageCount: historyMessages.length
        })
      } catch (error) {
        logger.error('Failed to load history', error)
        throw error
      } finally {
        this.isLoadingHistory = false
        this._historyAbortController = null
      }
    },

    /**
     * 取消历史加载
     */
    cancelLoadHistory(): void {
      if (this._historyAbortController) {
        logger.info('Cancelling history loading')
        this._historyAbortController()
        this._historyAbortController = null
        this.isLoadingHistory = false
      }
    },

    // ==================== 低级辅助方法 (保留用于特殊场景) ====================

    /**
     * 设置会话 ID
     */
    setConversationId(id: string) {
      this.conversationId = id
      logger.info('Conversation ID set', { conversationId: id })
    },

    /**
     * 更新扩展配置
     * @param config - 要更新的配置项
     */
    updateExtendConfig(config: Partial<SendMessageExtendConfig>) {
      this.extendConfig = {
        ...this.extendConfig,
        ...config
      }
      logger.info('Extend config updated', { config })
    },

    /**
     * 重置扩展配置为默认值
     */
    resetExtendConfig() {
      this.extendConfig = {
        internet_status: false,
        deepSearch: false,
        isUserMemory: false,
        isAgentMemory: false,
        isEpisodicMemory: false,
        disablePlan: false
      }
      logger.info('Extend config reset')
    },

    /**
     * 手动添加 Segment (使用智能合并)
     */
    addSegment(segment: MessageSegment) {
      this._mergeSegmentToLastMessage(segment)
      logger.debug('Segment added manually', { segment })
    },

    /**
     * 替换整个消息列表 (用于加载历史消息)
     */
    setMessages(newMessages: Message[]) {
      this.messages = newMessages
      this._rebuildMergedMessages()
      logger.info('Messages set', { count: newMessages.length })
    },

    /**
     * 清空消息列表
     */
    clearMessages() {
      this.messages = []
      this.messagesWithMergedTexts = []
      this.clearAllCanvasCardInnerText()
      logger.info('Messages cleared')
    },

    // ==================== 文件上传管理 ====================

    /**
     * 根据文件类型判断消息类型
     * @param file - 文件对象
     * @returns 消息类型
     */
    _getMessageTypeByFile(file: File): MessageInputType {
      const fileName = file.name.toLowerCase()
      const mimeType = file.type.toLowerCase()

      // 图片类型
      if (mimeType.startsWith('image/') || /\.(jpg|jpeg|png|gif|bmp|webp|svg)$/.test(fileName)) {
        return MessageInputTypeEnum.Images
      }

      // 音频类型
      if (mimeType.startsWith('audio/') || /\.(mp3|wav|m4a|aac|ogg|flac)$/.test(fileName)) {
        return MessageInputTypeEnum.Audios
      }

      // 视频类型
      if (mimeType.startsWith('video/') || /\.(mp4|avi|mov|wmv|flv|mkv|webm)$/.test(fileName)) {
        return MessageInputTypeEnum.Videos
      }

      // Excel 类型
      if (mimeType.includes('spreadsheet') || /\.(xls|xlsx|csv)$/.test(fileName)) {
        return MessageInputTypeEnum.Xlsx
      }

      // 文档类型 (默认)
      return MessageInputTypeEnum.Docs
    },

    /**
     * 添加文件并开始上传
     * @param file - 文件对象
     */
    async addUploadingFile(file: File): Promise<void> {
      try {
        // 生成唯一 ID
        const fileId = `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`

        // 创建 AbortController 用于取消上传
        const cancelToken = new AbortController()

        // 根据文件类型判断消息类型
        const messageType = this._getMessageTypeByFile(file)

        // 添加到上传列表
        const uploadingFile: UploadingFile = {
          id: fileId,
          file,
          name: file.name,
          size: file.size,
          type: messageType,
          location: '',
          progress: 0,
          status: 'uploading',
          cancelToken
        }

        this.uploadingFiles.push(uploadingFile)
        logger.info('File added to upload queue', {
          fileId,
          fileName: file.name,
          type: messageType
        })

        // 开始上传
        await this._uploadFile(uploadingFile)
      } catch (error) {
        logger.error('Failed to add uploading file', error)
        throw error
      }
    },

    /**
     * 内部方法：上传单个文件
     * @param uploadingFile - 上传文件项
     */
    async _uploadFile(uploadingFile: UploadingFile): Promise<void> {
      try {
        // 构建 FormData
        const formData = new FormData()
        formData.append('file', uploadingFile.file)
        formData.append('profile', 'de-conversation-document')

        // 使用原生 axios 上传(支持进度回调)
        const response = await httpInstance.post(
          '/services/de-assets2/api/v2/files/upload/pre',
          formData,
          {
            signal: uploadingFile.cancelToken?.signal,
            onUploadProgress: (progressEvent: AxiosProgressEvent) => {
              if (progressEvent.total) {
                const percent = Math.round((progressEvent.loaded * 100) / progressEvent.total)
                this.updateFileProgress(uploadingFile.id, percent)
              }
            }
          }
        )

        // 上传成功，更新文件信息
        const fileIndex = this.uploadingFiles.findIndex(f => f.id === uploadingFile.id)
        if (fileIndex !== -1 && this.uploadingFiles[fileIndex]) {
          this.uploadingFiles[fileIndex]!.location = response.data as string
          this.uploadingFiles[fileIndex]!.status = 'success'
          this.uploadingFiles[fileIndex]!.progress = 100
          logger.info('File uploaded successfully', {
            fileId: uploadingFile.id,
            location: response.data
          })
        }
      } catch (error: any) {
        // 上传失败
        const fileIndex = this.uploadingFiles.findIndex(f => f.id === uploadingFile.id)
        if (fileIndex !== -1 && this.uploadingFiles[fileIndex]) {
          this.uploadingFiles[fileIndex]!.status = 'error'
          this.uploadingFiles[fileIndex]!.error = error.message || '上传失败'
          logger.error('File upload failed', { fileId: uploadingFile.id, error })
        }
        throw error
      }
    },

    /**
     * 更新文件上传进度
     * @param fileId - 文件 ID
     * @param progress - 进度 0-100
     */
    updateFileProgress(fileId: string, progress: number): void {
      const fileIndex = this.uploadingFiles.findIndex(f => f.id === fileId)
      if (fileIndex !== -1 && this.uploadingFiles[fileIndex]) {
        this.uploadingFiles[fileIndex]!.progress = progress
      }
    },

    /**
     * 删除/取消上传文件
     * @param fileId - 文件 ID
     */
    removeUploadingFile(fileId: string): void {
      const fileIndex = this.uploadingFiles.findIndex(f => f.id === fileId)
      if (fileIndex !== -1) {
        const file = this.uploadingFiles[fileIndex]

        // 如果正在上传，取消上传
        if (file && file.status === 'uploading' && file.cancelToken) {
          file.cancelToken.abort()
          logger.info('File upload cancelled', { fileId })
        }

        // 从列表中移除
        this.uploadingFiles.splice(fileIndex, 1)
        logger.info('File removed from upload queue', { fileId })
      }
    },

    /**
     * 清空已上传文件(发送消息后调用)
     */
    clearUploadedFiles(): void {
      this.uploadingFiles = []
      logger.info('Uploaded files cleared')
    },

    /**
     * 取消所有正在上传的文件
     */
    cancelAllUploadingFiles(): void {
      const uploadingCount = this.uploadingFiles.filter(f => f.status === 'uploading').length
      if (uploadingCount > 0) {
        logger.info('Cancelling all uploading files', { count: uploadingCount })

        this.uploadingFiles.forEach(file => {
          if (file.status === 'uploading' && file.cancelToken) {
            file.cancelToken.abort()
          }
        })

        this.uploadingFiles = []
        logger.info('All uploading files cancelled')
      }
    },

    // ==================== 快捷技能管理 ====================

    /**
     * 设置快捷技能 (新数据结构)
     * @param skillData - 技能数据
     */
    setSkill(skillData: QuickSkillData): void {
      this.skill = skillData
      logger.info('Skill set', { skill: skillData })
    },

    /**
     * 清空快捷技能 (发送消息后调用)
     */
    clearSkill(): void {
      this.skill = null
      logger.info('Skill cleared')
    },

    // ==================== CanvasCard innerText 管理 ====================

    /**
     * 设置某个 CanvasCard 的 innerText
     *
     * @param customId - CanvasCard 的唯一标识
     * @param innerText - iframe innerText
     */
    setCanvasCardInnerText(customId: string, innerText: string | null): void {
      if (innerText && innerText.trim()) {
        this._canvasCardInnerTextMap[customId] = innerText
        logger.debug('Set CanvasCard innerText', {
          customId,
          length: innerText.length
        })
      } else {
        delete this._canvasCardInnerTextMap[customId]
        logger.debug('Cleared CanvasCard innerText', { customId })
      }
    },

    /**
     * 清空所有 CanvasCard innerText
     */
    clearAllCanvasCardInnerText(): void {
      this._canvasCardInnerTextMap = {}
      logger.debug('Cleared all CanvasCard innerText')
    }
  }
})
