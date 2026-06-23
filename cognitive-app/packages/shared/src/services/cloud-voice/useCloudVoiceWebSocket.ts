import { createLogger, useWebSocket, uuid } from '@dintal/common'
import type {
  CloudVoiceAudioMetadata,
  CloudVoiceControlMessage,
  CloudVoiceError,
  CloudVoiceErrorMessage,
  CloudVoiceStartMessage,
  CloudVoiceWebSocketOptions,
} from './types'

const logger = createLogger('CloudVoiceWebSocket')

const DEFAULT_UPSTREAM_AUDIO: CloudVoiceAudioMetadata = {
  format: 'pcm16',
  sample_rate: 16000,
  channels: 1,
}

const DEFAULT_ACCEPT_AUDIO: CloudVoiceAudioMetadata[] = [
  { format: 'opus', container: 'webm', sample_rate: 24000, channels: 1 },
  { format: 'pcm16', sample_rate: 16000, channels: 1 },
]

const CLOUD_VOICE_URL_MISSING_ERROR: CloudVoiceError = {
  code: 'CLOUD_VOICE_URL_MISSING',
  message: 'CloudVoice WebSocket URL is not defined',
}

const CLOUD_VOICE_ORCHESTRATOR_PATH = '/de-orchr/asr-server/ws'

function resolveWebSocketUrl(url: string) {
  if (url.startsWith('https://')) {
    return `wss://${url.slice('https://'.length)}`
  }

  if (url.startsWith('http://')) {
    return `ws://${url.slice('http://'.length)}`
  }

  return url
}

function appendCloudVoicePath(baseUrl: string) {
  return `${baseUrl.replace(/\/$/, '')}${CLOUD_VOICE_ORCHESTRATOR_PATH}`
}

function createFallbackCloudVoiceUrl() {
  const baseUrl = import.meta.env.VITE_API_BASE_URL
  if (!baseUrl) return undefined
  return resolveWebSocketUrl(appendCloudVoicePath(baseUrl))
}

function copyAudioData(data: Uint8Array): ArrayBuffer {
  const copied = new Uint8Array(data.byteLength)
  copied.set(data)
  return copied.buffer
}

function createStartMessage(sessionId: string): CloudVoiceStartMessage {
  return {
    type: 'start',
    session_id: sessionId,
    upstream_audio: DEFAULT_UPSTREAM_AUDIO,
    accept_audio: DEFAULT_ACCEPT_AUDIO,
  }
}

function isRecord(data: unknown): data is Record<string, unknown> {
  return typeof data === 'object' && data !== null
}

function isAudioMetadata(data: unknown): data is CloudVoiceAudioMetadata {
  if (!isRecord(data)) {
    return false
  }

  const hasValidContainer = data.container === undefined || typeof data.container === 'string'

  return (
    typeof data.format === 'string' &&
    typeof data.sample_rate === 'number' &&
    typeof data.channels === 'number' &&
    hasValidContainer
  )
}

function isControlMessage(data: unknown): data is CloudVoiceControlMessage {
  return isRecord(data) && typeof data.type === 'string'
}

function isAudioStartMessage(data: CloudVoiceControlMessage): data is Extract<CloudVoiceControlMessage, { type: 'audio_start' }> {
  return data.type === 'audio_start' && isAudioMetadata(data.audio)
}

function isErrorMessage(data: CloudVoiceControlMessage): data is CloudVoiceErrorMessage {
  return data.type === 'error' && typeof data.code === 'string' && typeof data.message === 'string'
}

export function useCloudVoiceWebSocket(options: CloudVoiceWebSocketOptions = {}) {
  const sessionIdFactory = options.sessionIdFactory ?? uuid
  let sessionId = sessionIdFactory()
  let activeAudio: CloudVoiceAudioMetadata | null = null

  const ws = useWebSocket<CloudVoiceControlMessage | ArrayBuffer>({
    autoReconnect: options.autoReconnect,
    reconnectDelay: options.reconnectDelay,
    onOpen: () => {
      sessionId = sessionIdFactory()
      ws.send(createStartMessage(sessionId))
      options.onOpen?.()
    },
    onClose: () => {
      activeAudio = null
      options.onClose?.()
    },
    onError: event => {
      activeAudio = null
      options.onError?.({
        code: 'CLOUD_VOICE_WS_ERROR',
        message: 'CloudVoice WebSocket 连接错误',
        details: event,
      })
    },
    onMessage: data => {
      if (data instanceof ArrayBuffer) {
        options.onAudioData?.(data, activeAudio)
        return
      }

      if (!isControlMessage(data)) {
        return
      }

      if (data.type === 'audio_start') {
        if (!isAudioStartMessage(data)) {
          logger.warn('Malformed CloudVoice message ignored', data)
          return
        }

        activeAudio = data.audio
        options.onAudioStart?.(data.audio)
        return
      }

      if (data.type === 'audio_end') {
        activeAudio = null
        options.onAudioEnd?.()
        return
      }

      if (data.type === 'error') {
        if (!isErrorMessage(data)) {
          logger.warn('Malformed CloudVoice message ignored', data)
          return
        }

        options.onError?.({ code: data.code, message: data.message, details: data.details })
      }
    },
  })

  function resolveUrl(customUrl?: string) {
    const configuredUrl = customUrl || options.wsUrl || import.meta.env.VITE_CLOUD_VOICE_WS_URL
    if (configuredUrl) return resolveWebSocketUrl(configuredUrl)
    return createFallbackCloudVoiceUrl()
  }

  function getConnectionHeaders() {
    const headers = options.getHeaders?.() ?? {}
    const authorization = options.getAuthorization?.()
    return authorization ? { ...headers, Authorization: authorization } : headers
  }

  function appendAuthorizationQuery(url: string) {
    const authorization = getConnectionHeaders().Authorization
    if (!authorization) return url
    const separator = url.includes('?') ? '&' : '?'
    return `${url}${separator}authorization=${encodeURIComponent(authorization)}`
  }

  function connect(customUrl?: string) {
    const targetUrl = resolveUrl(customUrl)

    if (!targetUrl) {
      options.onError?.(CLOUD_VOICE_URL_MISSING_ERROR)
      return
    }

    ws.connect(appendAuthorizationQuery(targetUrl))
  }

  function sendAudio(data: Uint8Array) {
    if (data.byteLength === 0) {
      return false
    }

    if (!ws.isConnected.value) {
      logger.warn('CloudVoice WebSocket is not connected, skipping audio data')
      return false
    }

    return ws.send(copyAudioData(data))
  }

  function disconnect() {
    activeAudio = null
    ws.disconnect()
  }

  function reset() {
    activeAudio = null
    sessionId = sessionIdFactory()
  }

  return {
    isConnected: ws.isConnected,
    isConnecting: ws.isConnecting,
    connect,
    disconnect,
    reset,
    sendAudio,
    getConnectionHeaders,
  }
}
