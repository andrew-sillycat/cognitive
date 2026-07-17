import { onUnmounted, ref } from 'vue'
import { createLogger } from '../utils'
import { AudioProcessor } from '../utils/audio'
import type { AudioRecorderError, UseAudioRecorderOptions } from './useAudioRecorder'

const logger = createLogger('useWebAudioRecorder')

type AudioContextCtor = typeof AudioContext

type WindowWithWebkitAudioContext = Window & typeof globalThis & {
  webkitAudioContext?: AudioContextCtor
}

function getAudioContextCtor(): AudioContextCtor | null {
  if (typeof window === 'undefined') {
    return null
  }

  const windowWithWebkitAudioContext = window as WindowWithWebkitAudioContext
  return windowWithWebkitAudioContext.AudioContext ?? windowWithWebkitAudioContext.webkitAudioContext ?? null
}

function getErrorMessage(error: unknown, fallback: string) {
  if (error instanceof Error && error.message) {
    return error.message
  }

  return fallback
}

/**
 * Web Audio 录音 Composable
 * 基于 Web Audio API 实现,支持权限请求、实时录音、音频格式转换
 */
export function useWebAudioRecorder(options: UseAudioRecorderOptions = {}) {
  let { sampleRate = 16000, bufferSize = 4096, onAudioData, onStart, onStop, onError } = options

  const validBufferSizes = [256, 512, 1024, 2048, 4096, 8192, 16384]
  if (!validBufferSizes.includes(bufferSize)) {
    logger.warn(`Invalid bufferSize: ${bufferSize}, using 4096`)
    bufferSize = 4096
  }

  if (sampleRate <= 0) {
    logger.warn(`Invalid sampleRate: ${sampleRate}, using 16000`)
    sampleRate = 16000
  }

  const isRecording = ref(false)
  const hasPermission = ref(false)

  let audioContext: AudioContext | null = null
  let sourceNode: MediaStreamAudioSourceNode | null = null
  let processorNode: ScriptProcessorNode | null = null
  let gainNode: GainNode | null = null
  let mediaStream: MediaStream | null = null

  async function checkPermission(): Promise<boolean> {
    try {
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
        logger.error('Browser does not support getUserMedia')
        hasPermission.value = false
        return false
      }

      if (navigator.permissions && navigator.permissions.query) {
        const result = await navigator.permissions.query({ name: 'microphone' as PermissionName })
        hasPermission.value = result.state === 'granted'
        return result.state === 'granted'
      }

      return await requestPermission()
    } catch (error: unknown) {
      hasPermission.value = false
      logger.error('Failed to check microphone permission', error)
      return false
    }
  }

  async function requestPermission(): Promise<boolean> {
    try {
      logger.debug('Requesting microphone permission...')

      const stream = await navigator.mediaDevices.getUserMedia({
        audio: {
          channelCount: 1,
          echoCancellation: true,
          noiseSuppression: true
        }
      })

      stream.getTracks().forEach(track => track.stop())

      hasPermission.value = true
      logger.debug('Microphone permission granted')
      return true
    } catch (error: unknown) {
      hasPermission.value = false

      if (error instanceof DOMException && error.name === 'NotAllowedError') {
        logger.error('Microphone permission denied')
        onError?.({
          code: 'PERMISSION_DENIED',
          message: '麦克风权限被拒绝',
          details: error
        } satisfies AudioRecorderError)
      } else if (error instanceof DOMException && error.name === 'NotFoundError') {
        logger.error('No microphone found')
        onError?.({
          code: 'DEVICE_NOT_FOUND',
          message: '未找到麦克风设备',
          details: error
        } satisfies AudioRecorderError)
      } else {
        logger.error('Failed to request microphone permission', error)
        onError?.({
          code: 'PERMISSION_ERROR',
          message: getErrorMessage(error, '获取麦克风权限失败'),
          details: error
        } satisfies AudioRecorderError)
      }

      return false
    }
  }

  async function start(): Promise<void> {
    if (isRecording.value) {
      logger.warn('Already recording')
      return
    }

    if (!navigator.mediaDevices?.getUserMedia) {
      const error = {
        code: 'INSECURE_CONTEXT',
        message: '需要在 HTTPS 或 localhost 下访问以使用麦克风',
        details: { protocol: window.location.protocol, hostname: window.location.hostname }
      } satisfies AudioRecorderError
      logger.warn('getUserMedia is not available (requires HTTPS or localhost)')
      hasPermission.value = false
      onError?.(error)
      throw new Error(error.message)
    }

    try {
      logger.debug('Starting recording...')

      mediaStream = await navigator.mediaDevices.getUserMedia({
        audio: {
          channelCount: 1,
          echoCancellation: true,
          noiseSuppression: true
        }
      })

      hasPermission.value = true
      logger.debug('Microphone permission granted')

      const AudioContextClass = getAudioContextCtor()
      if (!AudioContextClass) {
        throw new Error('Current browser does not support AudioContext')
      }

      if (!audioContext || audioContext.state === 'closed') {
        audioContext = new AudioContextClass()
        logger.debug('AudioContext created')
      }

      if (audioContext.state === 'suspended') {
        await audioContext.resume()
        logger.debug('AudioContext resumed')
      }

      sourceNode = audioContext.createMediaStreamSource(mediaStream)

      if (!audioContext.createScriptProcessor) {
        throw new Error('Current browser does not support ScriptProcessor')
      }

      processorNode = audioContext.createScriptProcessor(bufferSize, 1, 1)
      gainNode = audioContext.createGain()
      gainNode.gain.value = 0

      processorNode.onaudioprocess = e => {
        if (!isRecording.value) return

        const input = e.inputBuffer.getChannelData(0)
        const downsampled = AudioProcessor.downsampleBuffer(
          input,
          audioContext!.sampleRate,
          sampleRate
        )
        const pcm16 = AudioProcessor.floatTo16BitPCM(downsampled)

        if (pcm16.byteLength > 0) {
          onAudioData?.(pcm16)
        }
      }

      sourceNode.connect(processorNode)
      processorNode.connect(gainNode)
      gainNode.connect(audioContext.destination)

      isRecording.value = true
      logger.debug('Recording started')
      onStart?.()
    } catch (error: unknown) {
      logger.error('Failed to start recording', error)
      await cleanup()

      if (error instanceof DOMException && error.name === 'NotAllowedError') {
        onError?.({
          code: 'PERMISSION_DENIED',
          message: '麦克风权限被拒绝',
          details: error
        } satisfies AudioRecorderError)
      } else if (
        typeof window !== 'undefined' &&
        window.location.hostname !== 'localhost' &&
        window.location.protocol !== 'https:'
      ) {
        onError?.({
          code: 'INSECURE_CONTEXT',
          message: '需要在 HTTPS 或 localhost 下访问以使用麦克风',
          details: error
        } satisfies AudioRecorderError)
      } else {
        onError?.({
          code: 'RECORDING_ERROR',
          message: getErrorMessage(error, '录音失败'),
          details: error
        } satisfies AudioRecorderError)
      }

      throw error
    }
  }

  async function stop() {
    if (!isRecording.value) {
      logger.warn('Not recording')
      return
    }

    isRecording.value = false
    await cleanup()
    logger.debug('Recording stopped')
    onStop?.()
  }

  async function cleanup() {
    try {
      if (gainNode) {
        gainNode.disconnect()
        gainNode = null
      }

      if (processorNode) {
        processorNode.disconnect()
        processorNode.onaudioprocess = null
        processorNode = null
      }

      if (sourceNode) {
        sourceNode.disconnect()
        sourceNode = null
      }

      if (audioContext && audioContext.state !== 'closed') {
        await audioContext.close()
        audioContext = null
        logger.debug('AudioContext closed')
      }

      if (mediaStream) {
        mediaStream.getTracks().forEach(track => track.stop())
        mediaStream = null
      }
    } catch (error) {
      logger.error('Failed to cleanup audio resources', error)
    }
  }

  async function processAudioFile(file: File): Promise<ArrayBuffer> {
    let tempAudioContext: AudioContext | null = null

    try {
      logger.debug(`Processing audio file: ${file.name}, size: ${(file.size / 1024).toFixed(2)} KB`)

      const MAX_FILE_SIZE = 50 * 1024 * 1024
      if (file.size > MAX_FILE_SIZE) {
        const error = {
          code: 'FILE_TOO_LARGE',
          message: `文件过大,最大支持 ${MAX_FILE_SIZE / 1024 / 1024}MB`,
          details: { size: file.size, maxSize: MAX_FILE_SIZE }
        } satisfies AudioRecorderError
        onError?.(error)
        throw new Error(error.message)
      }

      const arrayBuffer = await file.arrayBuffer()
      const AudioContextClass = getAudioContextCtor()
      if (!AudioContextClass) {
        throw new Error('Current browser does not support AudioContext')
      }

      tempAudioContext = new AudioContextClass({ sampleRate })
      const audioBuffer = await tempAudioContext.decodeAudioData(arrayBuffer)
      const wavBuffer = AudioProcessor.audioBufferToWav(audioBuffer)

      logger.debug(`Audio file processed: ${(wavBuffer.byteLength / 1024).toFixed(2)} KB`)
      return wavBuffer
    } catch (error: unknown) {
      logger.error('Failed to process audio file', error)
      onError?.({
        code: 'FILE_PROCESS_ERROR',
        message: '音频文件处理失败',
        details: error
      } satisfies AudioRecorderError)
      throw error
    } finally {
      if (tempAudioContext && tempAudioContext.state !== 'closed') {
        await tempAudioContext.close()
      }
    }
  }

  async function uploadRecordingFile(): Promise<import('./useNativeAudioRecorder').NativeRecordingUploadResult> {
    throw new Error('Native recording upload is unavailable')
  }

  async function listRecoverableRecordings(): Promise<import('./useNativeAudioRecorder').NativeRecoverableRecording[]> {
    return []
  }

  async function markRecoveredRecordingUploaded(): Promise<void> {
    return
  }

  async function markRecoveredRecordingUploadFailed(): Promise<void> {
    return
  }

  onUnmounted(async () => {
    if (isRecording.value) {
      await stop()
    }
  })

  return {
    isRecording,
    hasPermission,
    checkPermission,
    requestPermission,
    checkPhoneStatePermission: async () => false,
    requestPhoneStatePermission: async () => false,
    start,
    stop,
    processAudioFile,
    uploadRecordingFile,
    listRecoverableRecordings,
    markRecoveredRecordingUploaded,
    markRecoveredRecordingUploadFailed,
    getStatus: async () => ({
      available: true,
      platform: 'web',
      isRecording: isRecording.value,
      hasPermission: hasPermission.value
    })
  }
}
