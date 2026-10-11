/**
 * ASR (语音识别) 服务类型定义
 */

/** 录音状态 */
export type RecordingStatus =
  | 'idle' // 空闲
  | 'connecting' // WebSocket 连接中
  | 'connected' // WebSocket 已连接
  | 'recording' // 录音中
  | 'processing' // 处理中
  | 'error' // 错误

/** ASR 错误 */
export interface ASRError {
  code: string
  message: string
  details?: any
}

export const ASR_TERMINAL_EVENTS = [
  'turn_done',
  'turn_failed',
  'asr_error',
  // 'asr_no_final',
] as const

export type ASRTerminalEvent = (typeof ASR_TERMINAL_EVENTS)[number]

export const ASR_DETAILED_ANSWER_EVENTS = [
  'detailed_answer_started',
  'detailed_answer_delta',
  'detailed_answer_done',
  'detailed_answer_failed',
] as const

export type ASRDetailedAnswerEvent = (typeof ASR_DETAILED_ANSWER_EVENTS)[number]

/** ASR WebSocket 响应数据 */
export interface ASRResponse {
  /** 事件类型 */
  event?: string
  /** 识别的文本 */
  text?: string
  /** 负载序列号 */
  payload_sequence?: number
  /** 是否为最后一个包 */
  is_last_package?: boolean
  /** 错误信息 */
  error?: string
  /** 是否为终止事件 (turn_failed / asr_error / asr_no_final) */
  is_terminal_event?: boolean
  /** 是否为 turn_done 事件 */
  is_turn_done?: boolean
  /** 输入类型 (text = 文字提问, audio = 语音) */
  input_type?: string
}

/** ASR WebSocket 选项 */
export interface ASRWebSocketOptions {
  /** WebSocket URL (默认: VITE_WS_URL + '/asr-server/ws') */
  wsUrl?: string
  /** 是否自动连接 */
  autoConnect?: boolean
  /** 是否启用自动重连 */
  autoReconnect?: boolean
  /** 重连延迟(ms) */
  reconnectDelay?: number
  /** 火山引擎替换词表 ID (保留兼容，当前编排服务忽略) */
  correctTableId?: string
  /** Authorization 值提供器（如 'Bearer xxx'） */
  getAuthorization?: () => string | undefined
  /** 知识库 ID 列表 (连接时动态获取,追加到 URL query) */
  kbIds?: string[] | (() => string[])
  /** 文本消息回调 */
  onMessage?: (data: ASRResponse) => void
  /** 二进制音频消息回调 */
  onAudioData?: (data: ArrayBuffer) => void
  /** 连接成功回调 */
  onOpen?: () => void
  /** 断开连接回调 */
  onClose?: () => void
  /** 错误回调 */
  onError?: (error: ASRError) => void
}

/** 文字提问选项 */
export interface TextQueryOptions {
  sessionId?: string
  requestId?: string
}

export interface ASRWebSocketHandle {
  connect: (customUrl?: string) => void
  disconnect: () => void
  sendAudio: (audioData: Uint8Array) => boolean
  sendEndAudio: () => boolean
  sendTextQuery: (text: string, options?: TextQueryOptions) => string | null
  resetSequences: () => void
  resetReconnectCount: () => void
  isConnecting: { value: boolean }
  isConnected: { value: boolean }
  waitForConnection: (timeout?: number) => Promise<void>
}

/** ASR 服务选项 */
export interface ASRServiceOptions {
  /** WebSocket URL */
  wsUrl?: string
  /** 音频采样率 */
  sampleRate?: number
  /** 音频缓冲区大小 */
  bufferSize?: number
  /** 是否自动连接 WebSocket */
  autoConnect?: boolean
  /** 是否启用自动重连 */
  autoReconnect?: boolean
  /** 识别结果回调 (部分结果) */
  onPartialResult?: (text: string) => void
  /** 识别结果回调 (最终结果) */
  onFinalResult?: (text: string) => void
  /** 状态变化回调 */
  onStatusChange?: (status: RecordingStatus) => void
  /** 错误回调 */
  onError?: (error: ASRError) => void
}
