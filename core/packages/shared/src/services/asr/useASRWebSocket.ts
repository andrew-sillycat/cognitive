import { createLogger, useWebSocket, uuid } from '@dintal/common'
import { getToken } from '@dintal/auth'
import { nextTick } from 'vue'
import { ASR_TERMINAL_EVENTS, type ASRResponse, type ASRTerminalEvent, type ASRWebSocketOptions, type TextQueryOptions } from './types'

const logger = createLogger('ASRWebSocket')
const ASR_WS_PATH = '/de-orchr/asr-server/ws'

export function normalizeASRMessage(data: ASRResponse): ASRResponse {
  if (!data.event) {
    return data
  }

  if (data.event === 'asr_final') {
    return {
      ...data,
      is_last_package: true,
    }
  }

  if (data.event === 'asr_partial') {
    return {
      ...data,
      is_last_package: false,
    }
  }

  if (ASR_TERMINAL_EVENTS.includes(data.event as ASRTerminalEvent)) {
    console.log('green')
    return {
      ...data,
      is_turn_done: data.event === 'turn_done' ? true : data.is_turn_done,
      is_terminal_event: true,
      error: data.error || data.event,
    }
  }

  return data
}

export function useASRWebSocket(options: ASRWebSocketOptions = {}): import('./types').ASRWebSocketHandle {
  const {
    wsUrl,
    autoConnect = false,
    autoReconnect = true,
    reconnectDelay = 2000,
    correctTableId,
    kbIds,
    onMessage,
    onAudioData,
    onOpen,
    onClose,
    onError,
  } = options

  const seenSequences = new Set<number>()

  const MAX_RECONNECT_ATTEMPTS = 5
  let hasReachedMaxAttempts = false

  const getWebSocketUrl = (): string | undefined => {
    const base = wsUrl || (() => {
      const baseUrl = import.meta.env.VITE_WS_URL
      if (!baseUrl) {
        logger.error('VITE_WS_URL is not defined in environment variables')
        throw new Error('VITE_WS_URL is not defined')
      }
      return `${baseUrl}${ASR_WS_PATH}`
    })()

    const params: string[] = []

    const token = getToken()
    if (token) {
      params.push(`Authorization=Bearer ${token}`)
    } else {
      logger.warn('No auth token available for WebSocket connection')
    }

    if (kbIds) {
      const ids = typeof kbIds === 'function' ? kbIds() : kbIds
      if (ids.length > 0) {
        params.push(`kb_ids=${ids.join(',')}`)
      }
    }

    if (params.length === 0) return base

    const separator = base.includes('?') ? '&' : '?'
    return `${base}${separator}${params.join('&')}`
  }

  const ws = useWebSocket<ASRResponse | ArrayBuffer>({
    autoReconnect,
    reconnectDelay,
    connectTimeout: 10000,
    maxReconnectAttempts: MAX_RECONNECT_ATTEMPTS,
    onMessage: rawData => {
      if (rawData instanceof ArrayBuffer) {
        onAudioData?.(rawData)
        return
      }

      const data = normalizeASRMessage(rawData)

      if (typeof data.payload_sequence === 'number') {
        if (seenSequences.has(data.payload_sequence)) {
          return
        }
        seenSequences.add(data.payload_sequence)

        if (seenSequences.size > 1000) {
          const firstItem = seenSequences.values().next().value as number
          if (firstItem !== undefined) {
            seenSequences.delete(firstItem)
          }
        }
      }

      if (data.error && data.event === 'asr_error') {
        logger.error('ASR error:', data.error)
        onError?.({
          code: 'ASR_ERROR',
          message: data.error,
          details: data,
        })
      }

      onMessage?.(data)
    },
    onOpen: () => {
      hasReachedMaxAttempts = false
      seenSequences.clear()

      if (correctTableId) {
        ws.send(JSON.stringify({
          type: 'config',
          config: {
            request: {
              corpus: {
                correct_table_name: correctTableId,
              },
            },
          },
        }))
      }

      onOpen?.()
    },
    onClose: () => {
      onClose?.()
    },
    onError: event => {
      logger.error('ASR WebSocket error', event)
      onError?.({
        code: 'WS_ERROR',
        message: 'WebSocket 连接错误',
        details: event,
      })
    },
    onMaxReconnectAttemptsReached: () => {
      if (!hasReachedMaxAttempts) {
        hasReachedMaxAttempts = true
        logger.error(`Max reconnect attempts (${MAX_RECONNECT_ATTEMPTS}) reached`)
        onError?.({
          code: 'MAX_RECONNECT_ATTEMPTS',
          message: '连接失败次数过多,请稍后重试',
          details: { attempts: MAX_RECONNECT_ATTEMPTS },
        })
      }
    },
  })

  function connect(customUrl?: string) {
    const url = customUrl || getWebSocketUrl()

    if (!url || url.startsWith('undefined')) {
      const error = 'VITE_WS_URL is not defined in environment variables'
      logger.error(error)
      throw new Error(error)
    }

    hasReachedMaxAttempts = false
    ws.connect(url)
  }

  function sendAudio(audioData: Uint8Array): boolean {
    if (!audioData || audioData.byteLength === 0) {
      logger.warn('Audio data is empty, skipping')
      return false
    }

    const MAX_CHUNK_SIZE = 1024 * 1024
    if (audioData.byteLength > MAX_CHUNK_SIZE) {
      logger.error(`Audio data too large: ${audioData.byteLength} bytes, max: ${MAX_CHUNK_SIZE}`)
      return false
    }

    if (ws.isConnecting.value) {
      logger.warn('WebSocket is connecting, please wait')
      return false
    }

    if (!ws.isConnected.value) {
      logger.error('WebSocket is not connected, cannot send audio data')
      return false
    }

    return ws.send(audioData)
  }

  function sendEndAudio(): boolean {
    if (ws.isConnecting.value) {
      logger.warn('WebSocket is connecting, cannot send end_audio yet')
      return false
    }

    if (!ws.isConnected.value) {
      logger.warn('WebSocket is not connected, cannot send end_audio')
      return false
    }

    return ws.send(JSON.stringify({ event: 'end_audio' }))
  }

  function sendTextQuery(text: string, queryOptions: TextQueryOptions = {}): string | null {
    const query = text.trim()
    if (!query) {
      logger.warn('Text query is empty, skipping')
      return null
    }

    if (ws.isConnecting.value) {
      logger.warn('WebSocket is connecting, cannot send text query yet')
      return null
    }

    if (!ws.isConnected.value) {
      logger.error('WebSocket is not connected, cannot send text query')
      return null
    }

    const requestId = queryOptions.requestId || uuid()
    const payload: Record<string, string> = { query, request_id: requestId }

    if (queryOptions.sessionId) {
      payload.session_id = queryOptions.sessionId
    }

    const sent = ws.send(JSON.stringify(payload))
    if (!sent) {
      logger.error('Failed to send text query via WebSocket')
      return null
    }

    logger.info('Text query sent via WebSocket', { requestId })
    return requestId
  }

  function resetSequences() {
    seenSequences.clear()
  }

  function resetReconnectCount() {
    hasReachedMaxAttempts = false
  }

  if (autoConnect) {
    nextTick(() => {
      connect()
    })
  }

  return {
    ...ws,
    connect,
    sendAudio,
    sendEndAudio,
    sendTextQuery,
    resetSequences,
    resetReconnectCount,
  }
}
