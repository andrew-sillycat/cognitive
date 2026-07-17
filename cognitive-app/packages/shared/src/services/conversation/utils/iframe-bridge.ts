/**
 * iframe 通信桥接器
 *
 * 提供与 iframe 的双向通信能力:
 * - 发送消息到 iframe (postMessage)
 * - 监听 iframe 消息 (addEventListener)
 * - 消息队列管理 (iframe 未就绪时缓存)
 * - 自动重试与错误处理
 */

import { createLogger } from '@dintal/common'
import {
  type IframeMessage,
  IframeMessageTypeEnum,
  isAllowedOrigin,
  isValidIframeMessage,
  type StreamContentCompleteMessage,
  type StreamContentUpdateMessage
} from './iframe-message'

const logger = createLogger('IframeBridge')

// ==================== 配置接口 ====================

/**
 * IframeBridge 配置
 */
export interface IframeBridgeConfig {
  /** iframe 元素 */
  iframe: HTMLIFrameElement | null
  /** iframe URL (用于提取 origin) */
  iframeUrl: string
  /** 允许的来源列表 (空数组表示允许所有,⚠️ 不安全) */
  allowedOrigins?: string[]
  /** 消息队列最大长度 */
  maxQueueSize?: number
}

// ==================== 事件回调接口 ====================

/**
 * iframe 消息事件回调
 */
export interface IframeMessageHandlers {
  /** iframe 就绪回调 */
  onReady?: (data: any) => void
  /** 内容变更回调 */
  onContentChanged?: (content: string, changeType: string) => void
  /** 高度变化回调 */
  onHeightChanged?: (height: number) => void
  /** 其他消息回调 */
  onMessage?: (message: IframeMessage) => void
}

// ==================== IframeBridge 类 ====================

/**
 * iframe 通信桥接器
 */
export class IframeBridge {
  private iframe: HTMLIFrameElement | null = null
  private iframeUrl: string = ''
  private allowedOrigins: string[] = []
  private maxQueueSize: number = 50

  /** iframe 是否已就绪 */
  private isReady: boolean = false

  /** 消息队列 (iframe 未就绪时缓存) */
  private messageQueue: IframeMessage[] = []

  /** 事件回调 */
  private handlers: IframeMessageHandlers = {}

  /** 消息监听器引用 (用于清理) */
  private messageListener: ((event: MessageEvent) => void) | null = null

  // ==================== 构造与初始化 ====================

  constructor(config: IframeBridgeConfig) {
    this.updateConfig(config)
  }

  /**
   * 更新配置
   */
  updateConfig(config: Partial<IframeBridgeConfig>): void {
    if (config.iframe !== undefined) {
      this.iframe = config.iframe
    }

    if (config.iframeUrl) {
      this.iframeUrl = config.iframeUrl
      this.allowedOrigins = this.extractOrigin(config.iframeUrl)
        ? [this.extractOrigin(config.iframeUrl)!]
        : []
    }

    if (config.allowedOrigins) {
      this.allowedOrigins = config.allowedOrigins
    }

    if (config.maxQueueSize !== undefined) {
      this.maxQueueSize = config.maxQueueSize
    }

    logger.debug('IframeBridge config updated', {
      hasIframe: !!this.iframe,
      iframeUrl: this.iframeUrl,
      allowedOrigins: this.allowedOrigins
    })
  }

  /**
   * 从 URL 提取 origin
   */
  private extractOrigin(url: string): string | null {
    try {
      const urlObj = new URL(url)
      return urlObj.origin
    } catch (error) {
      logger.error('Failed to extract origin from URL', { url, error })
      return null
    }
  }

  // ==================== 消息发送 ====================

  /**
   * 发送流式内容更新
   * @param content - 增量内容 (累积后的完整内容)
   */
  sendStreamContent(content: string): void {
    const message: StreamContentUpdateMessage = {
      type: IframeMessageTypeEnum.StreamContentUpdate,
      data: {
        content,
        timestamp: Date.now()
      }
    }

    this.sendMessage(message)
  }

  /**
   * 发送流式内容完成信号
   */
  sendStreamContentComplete(): void {
    const message: StreamContentCompleteMessage = {
      type: IframeMessageTypeEnum.StreamContentComplete,
      data: {
        timestamp: Date.now()
      }
    }

    this.sendMessage(message)
  }

  /**
   * 发送消息到 iframe
   */
  private sendMessage(message: IframeMessage): void {
    const win = this.iframe?.contentWindow

    if (!win) {
      logger.warn('iframe contentWindow not available, queueing message', { type: message.type })
      this.queueMessage(message)
      return
    }

    if (!this.isReady) {
      logger.debug('iframe not ready, queueing message', { type: message.type })
      this.queueMessage(message)
      return
    }

    try {
      const targetOrigin = this.allowedOrigins[0] || '*'
      win.postMessage(message, targetOrigin)

      // 🔥 优化: 减少日志输出,只记录类型和内容长度
      logger.debug('Message sent to iframe', {
        type: message.type,
        contentLength: (message.data as any)?.content?.length,
        targetOrigin
      })
    } catch (error) {
      logger.error('Failed to send message to iframe', { type: message.type, error })
    }
  }

  /**
   * 消息入队
   */
  private queueMessage(message: IframeMessage): void {
    if (this.messageQueue.length >= this.maxQueueSize) {
      logger.warn('Message queue full, dropping oldest message')
      this.messageQueue.shift()
    }

    this.messageQueue.push(message)
    logger.debug('Message queued', { queueSize: this.messageQueue.length })
  }

  /**
   * 刷新消息队列
   * 优化: 流式内容只保留最后一条,其他消息全部发送
   */
  private flushQueue(): void {
    if (this.messageQueue.length === 0) {
      return
    }

    logger.info('Flushing message queue', { count: this.messageQueue.length })

    // 🔥 优化: 区分流式内容和其他消息
    const streamUpdates = this.messageQueue.filter(
      m => m.type === IframeMessageTypeEnum.StreamContentUpdate
    )
    const otherMessages = this.messageQueue.filter(
      m => m.type !== IframeMessageTypeEnum.StreamContentUpdate
    )

    // 流式内容: 只发送最后一条 (中间状态可以跳过)
    if (streamUpdates.length > 0) {
      const lastUpdate = streamUpdates[streamUpdates.length - 1]
      if (lastUpdate) {
        logger.debug('Sending last stream update from queue', {
          skipped: streamUpdates.length - 1,
          contentLength: (lastUpdate.data as any).content?.length
        })
        this.sendMessage(lastUpdate)
      }
    }

    // 其他消息: 全部发送
    otherMessages.forEach(msg => {
      this.sendMessage(msg)
    })

    // 清空队列
    this.messageQueue = []
  }

  // ==================== 消息接收 ====================

  /**
   * 设置事件回调
   */
  setHandlers(handlers: IframeMessageHandlers): void {
    this.handlers = { ...this.handlers, ...handlers }
    logger.debug('Handlers updated', { handlers: Object.keys(handlers) })
  }

  /**
   * 开始监听 iframe 消息
   */
  startListening(): void {
    if (this.messageListener) {
      logger.warn('Already listening, skipping')
      return
    }

    this.messageListener = (event: MessageEvent) => {
      this.handleMessage(event)
    }

    window.addEventListener('message', this.messageListener)
    logger.info('Started listening to iframe messages')
  }

  /**
   * 停止监听 iframe 消息
   */
  stopListening(): void {
    if (this.messageListener) {
      window.removeEventListener('message', this.messageListener)
      this.messageListener = null
      logger.info('Stopped listening to iframe messages')
    }
  }

  /**
   * 处理接收到的消息
   */
  private handleMessage(event: MessageEvent): void {
    // 验证消息格式
    if (!isValidIframeMessage(event)) {
      return
    }

    // 验证来源
    if (!isAllowedOrigin(event, this.allowedOrigins)) {
      logger.warn('Message from disallowed origin', { origin: event.origin })
      return
    }

    const message = event.data as IframeMessage

    logger.debug('Received message from iframe', { message })

    // 根据消息类型分发
    switch (message.type) {
      case IframeMessageTypeEnum.IframeReady:
        this.handleIframeReady(message.data)
        break

      case IframeMessageTypeEnum.ContentChanged:
        this.handlers.onContentChanged?.(message.data.content, message.data.changeType)
        break

      case IframeMessageTypeEnum.HeightChanged:
        this.handlers.onHeightChanged?.(message.data.height)
        break

      default:
        this.handlers.onMessage?.(message)
    }
  }

  /**
   * 处理 iframe 就绪事件
   */
  private handleIframeReady(data: any): void {
    logger.info('iframe ready', data)

    this.isReady = true
    this.handlers.onReady?.(data)

    // 刷新消息队列
    this.flushQueue()
  }

  // ==================== 公开方法 ====================

  /**
   * 手动设置 iframe 为就绪状态
   * 用于不支持 iframe-ready 消息的 iframe 应用
   */
  forceReady(): void {
    if (this.isReady) {
      logger.debug('iframe already ready, skipping')
      return
    }

    logger.info('Forcing iframe to ready state (manual trigger)')
    this.isReady = true
    this.handlers.onReady?.({
      source: 'manual',
      timestamp: Date.now()
    })

    // 刷新消息队列
    this.flushQueue()
  }

  // ==================== 生命周期 ====================

  /**
   * 重置状态
   */
  reset(): void {
    this.isReady = false
    this.messageQueue = []
    logger.debug('IframeBridge reset')
  }

  /**
   * 销毁
   */
  destroy(): void {
    this.stopListening()
    this.reset()
    this.iframe = null
    logger.info('IframeBridge destroyed')
  }
}

/**
 * 创建 IframeBridge 实例
 */
export function createIframeBridge(config: IframeBridgeConfig): IframeBridge {
  return new IframeBridge(config)
}
