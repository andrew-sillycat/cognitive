export const CloudVoiceAudioFormat = {
  PCM16: 'pcm16',
  Opus: 'opus',
} as const

export type CloudVoiceAudioFormat = (typeof CloudVoiceAudioFormat)[keyof typeof CloudVoiceAudioFormat]

export const CloudVoiceAudioContainer = {
  WebM: 'webm',
} as const

export type CloudVoiceAudioContainer = (typeof CloudVoiceAudioContainer)[keyof typeof CloudVoiceAudioContainer]

export interface CloudVoiceAudioMetadata {
  format: CloudVoiceAudioFormat
  sample_rate: number
  channels: number
  container?: CloudVoiceAudioContainer
}

export interface CloudVoiceStartMessage {
  type: 'start'
  session_id: string
  upstream_audio: CloudVoiceAudioMetadata
  accept_audio: CloudVoiceAudioMetadata[]
}

export interface CloudVoiceAudioStartMessage {
  type: 'audio_start'
  audio: CloudVoiceAudioMetadata
}

export interface CloudVoiceAudioEndMessage {
  type: 'audio_end'
}

export interface CloudVoiceErrorMessage {
  type: 'error'
  code: string
  message: string
  details?: unknown
}

export type CloudVoiceControlMessage =
  | CloudVoiceAudioStartMessage
  | CloudVoiceAudioEndMessage
  | CloudVoiceErrorMessage

export interface CloudVoiceError {
  code: string
  message: string
  details?: unknown
}

export interface CloudVoiceWebSocketOptions {
  wsUrl?: string
  autoReconnect?: boolean
  reconnectDelay?: number
  sessionIdFactory?: () => string
  getAuthorization?: () => string | undefined
  getHeaders?: () => Record<string, string | undefined>
  onAudioStart?: (audio: CloudVoiceAudioMetadata) => void
  onAudioData?: (data: ArrayBuffer, audio: CloudVoiceAudioMetadata | null) => void
  onAudioEnd?: () => void
  onOpen?: () => void
  onClose?: () => void
  onError?: (error: CloudVoiceError) => void
}

export interface StreamingAudioPlayerOptions {
  maxQueuedPcmBytes?: number
  onPlayStart?: () => void
  onPlayEnd?: () => void
  onError?: (error: CloudVoiceError) => void
}
