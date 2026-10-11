import { onUnmounted, ref } from 'vue'
import { createLogger } from '../utils'

export interface UseWebSocketOptions<T = any> {
  /** WebSocket 地址 */
  url?: string
  /** 是否启用自动重连 */
  autoReconnect?: boolean
  /** 重连延迟(ms) */
  reconnectDelay?: number
  /** 连接超时(ms) */
  connectTimeout?: number
  /** 最大重连次数 (0 表示无限制) */
  maxReconnectAttempts?: number
  /** 消息接收回调 */
  onMessage?: (data: T) => void
  /** 连接成功回调 */
  onOpen?: () => void
  /** 断开连接回调 */
  onClose?: () => void
  /** 错误回调 */
  onError?: (error: Event) => void
  /** 达到最大重连次数回调 */
  onMaxReconnectAttemptsReached?: () => void
}

const logger = createLogger('useWebSocket')

/**
 * 通用 WebSocket Composable
 * @example
 * const ws = useWebSocket<MessageType>({
 *   url: 'wss://example.com/ws',
 *   onMessage: (data) => console.log(data)
 * })
 * ws.connect()
 * ws.send({ type: 'ping' })
 */
export function useWebSocket<T = any>(options: UseWebSocketOptions<T> = {}) {
  const {
    url,
    autoReconnect = true,
    reconnectDelay = 2000,
    connectTimeout = 5000,
    maxReconnectAttempts = 0,
    onMessage,
    onOpen,
    onClose,
    onError,
    onMaxReconnectAttemptsReached
  } = options

  const ws = ref<WebSocket | null>(null)
  const isConnected = ref(false)
  const isConnecting = ref(false)

  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let connectTimeoutTimer: ReturnType<typeof setTimeout> | null = null
  let manualClose = false
  let reconnectCount = 0

  /**
   * 连接 WebSocket
   */
  function connect(wsUrl?: string) {
    const targetUrl = wsUrl || url

    if (!targetUrl) {
      logger.error('WebSocket URL is required')
      return
    }

    // 防止重复连接
    if (
      ws.value &&
      (ws.value.readyState === WebSocket.CONNECTING || ws.value.readyState === WebSocket.OPEN)
    ) {
      logger.debug('WebSocket already connected or connecting')
      return
    }

    logger.debug(`Connecting to ${targetUrl}`)
    isConnecting.value = true
    manualClose = false

    try {
      ws.value = new WebSocket(targetUrl)
      ws.value.binaryType = 'arraybuffer'

      // 连接超时处理
      connectTimeoutTimer = setTimeout(() => {
        if (isConnecting.value && ws.value) {
          logger.error('WebSocket connection timeout')
          ws.value.close()
          isConnecting.value = false
        }
      }, connectTimeout)

      ws.value.onopen = () => {
        if (connectTimeoutTimer) {
          clearTimeout(connectTimeoutTimer)
          connectTimeoutTimer = null
        }

        logger.debug('WebSocket connected')
        isConnected.value = true
        isConnecting.value = false
        reconnectCount = 0 // 重置重连计数
        onOpen?.()
      }

      ws.value.onmessage = event => {
        try {
          // 尝试解析 JSON,如果失败则返回原始数据
          const data: T =
            typeof event.data === 'string' ? JSON.parse(event.data) : (event.data as T)
          onMessage?.(data)
        } catch (e) {
          logger.error('Failed to parse WebSocket message', e)
          // 如果解析失败,传递原始数据
          onMessage?.(event.data as T)
        }
      }

      ws.value.onerror = event => {
        logger.error('WebSocket error', event)
        onError?.(event)
      }

      ws.value.onclose = () => {
        if (connectTimeoutTimer) {
          clearTimeout(connectTimeoutTimer)
          connectTimeoutTimer = null
        }

        logger.debug('WebSocket closed')
        isConnected.value = false
        isConnecting.value = false
        onClose?.()

        // 自动重连
        if (autoReconnect && !manualClose) {
          reconnectCount++

          // 检查是否超过最大重连次数
          if (maxReconnectAttempts > 0 && reconnectCount >= maxReconnectAttempts) {
            logger.error(`Max reconnect attempts (${maxReconnectAttempts}) reached`)
            onMaxReconnectAttemptsReached?.()
            return
          }

          logger.debug(`Reconnecting in ${reconnectDelay}ms... (attempt ${reconnectCount})`)
          reconnectTimer = setTimeout(() => {
            connect(targetUrl)
          }, reconnectDelay)
        }
      }
    } catch (error) {
      logger.error('Failed to create WebSocket', error)
      isConnecting.value = false
    }
  }

  /**
   * 断开 WebSocket
   */
  function disconnect() {
    manualClose = true
    reconnectCount = 0

    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }

    if (connectTimeoutTimer) {
      clearTimeout(connectTimeoutTimer)
      connectTimeoutTimer = null
    }

    if (ws.value) {
      ws.value.close()
      ws.value = null
    }

    isConnected.value = false
    isConnecting.value = false
    logger.debug('WebSocket disconnected manually')
  }

  /**
   * 发送数据
   * @param data 要发送的数据 (可以是二进制、字符串或对象)
   */
  function send(data: ArrayBuffer | Uint8Array | string | object): boolean {
    if (!ws.value || ws.value.readyState !== WebSocket.OPEN) {
      logger.error('WebSocket is not connected')
      return false
    }

    try {
      if (data instanceof ArrayBuffer || data instanceof Uint8Array) {
        // 发送二进制数据
        ws.value.send(data instanceof Uint8Array ? data.buffer : data)
      } else if (typeof data === 'string') {
        // 发送字符串
        ws.value.send(data)
      } else {
        // 发送 JSON
        ws.value.send(JSON.stringify(data))
      }
      return true
    } catch (error) {
      logger.error('Failed to send data', error)
      return false
    }
  }

  /**
   * 等待连接建立
   */
  function waitForConnection(timeout = 5000): Promise<void> {
    return new Promise((resolve, reject) => {
      if (isConnected.value) {
        resolve()
        return
      }

      const timer = setTimeout(() => {
        reject(new Error('WebSocket connection timeout'))
      }, timeout)

      const checkConnection = () => {
        if (isConnected.value) {
          clearTimeout(timer)
          resolve()
        } else if (isConnecting.value) {
          setTimeout(checkConnection, 100)
        } else {
          clearTimeout(timer)
          reject(new Error('WebSocket connection failed'))
        }
      }

      checkConnection()
    })
  }

  // 组件卸载时清理
  onUnmounted(() => {
    disconnect()
  })

  return {
    ws,
    isConnected,
    isConnecting,
    connect,
    disconnect,
    send,
    waitForConnection
  }
}
