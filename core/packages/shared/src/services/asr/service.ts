import { createLogger, useAudioRecorder } from '@dintal/common'
import { onUnmounted, ref } from 'vue'
import type { ASRError, RecordingStatus } from './types'
import { useASRWebSocket } from './useASRWebSocket'

export interface UseASRServiceOptions {
  /** WebSocket URL (可选) */
  wsUrl?: string
  /** 音频采样率 */
  sampleRate?: number
  /** 音频缓冲区大小 */
  bufferSize?: number
  /** 是否自动连接 WebSocket */
  autoConnect?: boolean
  /** 最大录音时长 (毫秒, 默认 60000ms = 1 分钟) */
  maxRecordingDuration?: number
  /** 知识库 ID 列表 (支持函数形式,连接时动态获取) */
  kbIds?: string[] | (() => string[])
  /** 识别结果回调 (部分结果) */
  onPartialResult?: (text: string) => void
  /** 识别结果回调 (最终结果) */
  onFinalResult?: (text: string) => void
  /** 状态变化回调 */
  onStatusChange?: (status: RecordingStatus) => void
  /** 错误回调 */
  onError?: (error: ASRError) => void
}

const logger = createLogger('ASRService')

/**
 * ASR 服务 Composable
 * 整合录音和 WebSocket,提供完整的语音识别功能
 *
 * @example
 * const asr = useASRService({
 *   onFinalResult: (text) => inputText.value = text,
 *   onError: (error) => showToast(error.message)
 * })
 *
 * // 开始录音识别
 * await asr.startRecording()
 *
 * // 停止录音
 * asr.stopRecording()
 */
export function useASRService(options: UseASRServiceOptions = {}) {
  const {
    wsUrl,
    sampleRate = 16000,
    bufferSize = 4096,
    autoConnect = false,
    maxRecordingDuration = 60000, // 默认 1 分钟
    kbIds,
    onPartialResult,
    onFinalResult,
    onStatusChange,
    onError
  } = options

  const status = ref<RecordingStatus>('idle')
  const recognizedText = ref('')
  const partialText = ref('')

  // 录音时长计时器
  let recordingTimer: ReturnType<typeof setTimeout> | null = null

  // 最大文本长度限制 (防止内存溢出)
  const MAX_TEXT_LENGTH = 10000

  /**
   * 更新状态
   */
  function updateStatus(newStatus: RecordingStatus) {
    status.value = newStatus
    logger.debug(`Status changed: ${newStatus}`)
    onStatusChange?.(newStatus)
  }

  /**
   * 处理错误
   */
  function handleError(error: ASRError) {
    logger.error('ASR error', error)
    updateStatus('error')
    onError?.(error)
  }

  /**
   * 清理录音计时器
   */
  function clearRecordingTimer() {
    if (recordingTimer) {
      clearTimeout(recordingTimer)
      recordingTimer = null
    }
  }

  /**
   * 解析服务器返回的文本 (可能是 JSON 字符串)
   */
  function parseText(rawText: string): string {
    if (!rawText || rawText.trim() === '') {
      return ''
    }

    // 尝试解析 JSON 字符串
    if (rawText.startsWith('{') || rawText.startsWith('[')) {
      try {
        const parsed = JSON.parse(rawText)
        // 如果是对象且有 text 字段,提取 text
        if (parsed && typeof parsed === 'object' && 'text' in parsed) {
          return parsed.text || ''
        }
      } catch {
        // 解析失败,返回原始文本
      }
    }

    return rawText
  }

  /**
   * 安全地更新文本 (限制长度)
   */
  function updateText(textRef: typeof recognizedText | typeof partialText, value: string) {
    // 先解析文本
    const parsed = parseText(value)
    const trimmed = parsed.trim()

    // 如果文本为空,不更新
    if (trimmed === '') {
      return
    }

    if (trimmed.length > MAX_TEXT_LENGTH) {
      logger.warn(`Text too long (${trimmed.length} chars), truncating to ${MAX_TEXT_LENGTH}`)
      textRef.value = trimmed.substring(0, MAX_TEXT_LENGTH)
    } else {
      textRef.value = trimmed
    }
  }

  // 创建 ASR WebSocket
  const asrWs = useASRWebSocket({
    wsUrl,
    autoConnect,
    kbIds,
    onMessage: data => {
      if (data.text) {
        // 解析文本
        const parsedText = parseText(data.text)

        // 如果解析后文本为空,跳过
        if (!parsedText || parsedText.trim() === '') {
          return
        }

        // 更新部分结果
        updateText(partialText, parsedText)
        onPartialResult?.(parsedText.trim())

        // 最终结果
        if (data.is_last_package) {
          updateText(recognizedText, parsedText)
          onFinalResult?.(parsedText.trim())
          updateStatus('connected')
        } else {
          updateStatus('processing')
        }
      }
    },
    onOpen: () => {
      updateStatus('connected')
    },
    onClose: async () => {
      // 如果 WebSocket 在录音时断开,停止录音
      if (status.value === 'recording') {
        logger.warn('WebSocket closed while recording, stopping recorder')
        await recorder.stop()
        clearRecordingTimer()
        updateStatus('error')
        handleError({
          code: 'WS_CLOSED_WHILE_RECORDING',
          message: 'WebSocket 连接在录音时断开',
          details: null
        })
      } else if (asrWs.isConnected.value) {
        // 正常断开
        updateStatus('idle')
      }
    },
    onError: handleError
  })

  // 创建录音器
  const recorder = useAudioRecorder({
    sampleRate,
    bufferSize,
    onAudioData: pcmData => {
      // 实时发送音频数据到 WebSocket
      if (asrWs.isConnected.value) {
        const sent = asrWs.sendAudio(pcmData)
        if (!sent) {
          logger.error('Failed to send audio data')
        }
      } else {
        logger.warn('WebSocket not connected, skipping audio data')
      }
    },
    onStart: () => {
      recognizedText.value = ''
      partialText.value = ''
      updateStatus('recording')

      // 启动录音时长计时器
      recordingTimer = setTimeout(() => {
        logger.warn(`Recording reached max duration (${maxRecordingDuration}ms), stopping`)
        stopRecording()
        handleError({
          code: 'MAX_DURATION_REACHED',
          message: `录音时长已达上限 (${maxRecordingDuration / 1000} 秒)`,
          details: { maxRecordingDuration }
        })
      }, maxRecordingDuration)
    },
    onStop: () => {
      // 清理计时器
      clearRecordingTimer()

      // 根据 WebSocket 状态决定最终状态
      if (asrWs.isConnected.value) {
        updateStatus('connected')
      } else {
        updateStatus('idle')
      }
    },
    onError: error => {
      clearRecordingTimer()
      handleError(error)
    }
  })

  /**
   * 开始录音识别
   */
  async function startRecording(): Promise<void> {
    // 防止重复录音
    if (recorder.isRecording.value) {
      logger.warn('Already recording, ignoring startRecording call')
      return
    }

    try {
      // 每次录音都重新建立 WebSocket 连接 (确保服务器会话状态正确)
      asrWs.disconnect()

      updateStatus('connecting')
      asrWs.connect()
      await asrWs.waitForConnection()

      // 开始录音
      await recorder.start()
    } catch (error: any) {
      logger.error('Failed to start recording', error)
      clearRecordingTimer()
      handleError({
        code: 'START_RECORDING_ERROR',
        message: error.message || '开始录音失败',
        details: error
      })
      throw error
    }
  }

  /**
   * 停止录音识别
   */
  async function stopRecording() {
    if (!recorder.isRecording.value) {
      logger.warn('Not recording, ignoring stopRecording call')
      return
    }

    await recorder.stop()
    clearRecordingTimer()

    // 停止录音后断开 WebSocket 连接,确保下次录音重新建立连接
    asrWs.disconnect()
  }

  /**
   * 清空识别文本
   */
  function clearText() {
    recognizedText.value = ''
    partialText.value = ''
  }

  /**
   * 断开连接
   */
  async function disconnect() {
    if (recorder.isRecording.value) {
      await recorder.stop()
    }
    clearRecordingTimer()
    asrWs.disconnect()
    updateStatus('idle')
  }

  /**
   * 重置 (用于重新开始)
   */
  function reset() {
    clearText()
    clearRecordingTimer()
    asrWs.resetSequences()
    asrWs.resetReconnectCount()
    updateStatus('idle')
  }

  /**
   * 组件卸载时清理资源
   */
  onUnmounted(async () => {
    if (recorder.isRecording.value) {
      await recorder.stop()
    }
    clearRecordingTimer()
    asrWs.disconnect()
  })

  return {
    // 状态
    status,
    isRecording: recorder.isRecording,
    isConnected: asrWs.isConnected,
    isConnecting: asrWs.isConnecting,
    recognizedText,
    partialText,

    // 方法
    startRecording,
    stopRecording,
    clearText,
    disconnect,
    reset
  }
}
