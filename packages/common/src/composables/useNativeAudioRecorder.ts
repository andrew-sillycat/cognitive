import { onUnmounted, ref } from 'vue'
import { createLogger } from '../utils'
import { AudioProcessor } from '../utils/audio'
import type { AudioRecorderError, AudioRecorderStatus, UseAudioRecorderOptions } from './useAudioRecorder'

export enum NativeRecordingPhase {
  Idle = 'idle',
  Recording = 'recording',
  Interrupted = 'interrupted',
  Finalizing = 'finalizing'
}

export interface NativeRecordingUploadProgress {
  phase?: 'hashing' | 'checking' | 'uploading' | 'merging' | 'completed'
  uploadedChunks?: number
  totalChunks?: number
  uploadedBytes?: number
  totalBytes?: number
}

interface NativeRecordingStatus extends AudioRecorderStatus {
  filePath?: string
  durationMs?: number
  bytes?: number
  sampleRate?: number
  chunkDeliveryHealthy?: boolean
  lastErrorCode?: string
  lastErrorMessage?: string
  sessionId?: string | null
  phase?: NativeRecordingPhase | string
  interruptionCause?: string | null
  recoverPending?: boolean
  shouldAutoResume?: boolean
  hasPhoneStatePermission?: boolean
  uploadProgress?: NativeRecordingUploadProgress
}

interface NativeRecordingStartResult {
  started?: boolean
  isRecording?: boolean
}

interface NativeRecordingStopResult extends NativeRecordingStoppedPayload {
  stopped?: boolean
  isRecording?: boolean
}

export interface NativeRecordingUploadParams {
  filePath: string
  baseUrl: string
  accessToken: string
  fileName: string
  directUploadUrl?: string
  formFields?: Record<string, string>
  profile?: string
  visibility?: 'public' | 'private'
  signed_url?: boolean
  chunkSizeBytes?: number
  inputFormat?: 'pcm_s16le' | 'wav'
  sampleRate?: number
}

export interface NativeRecordingUploadResult {
  success?: boolean
  file_id?: string
  original_filename?: string
  content_type?: string
  size_bytes?: number
  sha256?: string
  url?: string
  location?: string
  meta_url?: string
}

export const NativeRecordingSource = {
  StagePreview: 'stage-preview'
} as const

export type NativeRecordingSource = (typeof NativeRecordingSource)[keyof typeof NativeRecordingSource]

export interface NativeRecordingStartOptions {
  source?: NativeRecordingSource
  trigger?: string
}

export interface NativeRecordingStopOptions {
  reason?: string
}

export interface NativeRecoverableRecording {
  sessionId: string
  source: NativeRecordingSource | string
  filePath: string
  sampleRate: number
  bytesWritten: number
  startedAt: number
  updatedAt: number
  status: 'recording' | 'stopped' | 'ready_to_upload' | string
  uploadStatus: 'pending' | 'upload_failed' | string
  lastError?: string
}

export interface NativeRecoverableRecordingQuery {
  source: NativeRecordingSource
}

export interface NativeRecoveredRecordingMutation {
  sessionId: string
}

export interface NativeRecoveredRecordingFailure extends NativeRecoveredRecordingMutation {
  error: string
}

interface NativeAudioChunkPayload {
  data?: string
  length?: number
}

interface NativeRecordingStoppedPayload {
  sessionId?: string | null
  filePath?: string
  durationMs?: number
  bytes?: number
  sampleRate?: number
  chunkDeliveryHealthy?: boolean
}

interface NativeRecordingErrorPayload {
  code?: string
  message?: string
}

interface NativeRecordingInterruptedPayload {
  sessionId?: string | null
  phase?: NativeRecordingPhase | string
  cause?: string | null
  recoverPending?: boolean
  shouldAutoResume?: boolean
}

interface NativeRecordingResumedPayload {
  sessionId?: string | null
  phase?: NativeRecordingPhase | string
  cause?: string | null
  shouldAutoResume?: boolean
}

interface NativeRecordingUploadProgressPayload extends NativeRecordingUploadProgress {}

interface NativeAudioRecorderListenerHandle {
  remove: () => Promise<void>
}

interface NativeAudioRecorderPlugin {
  checkPermission?: () => Promise<{ hasPermission?: boolean; granted?: boolean } | boolean>
  requestPermission?: () => Promise<{ hasPermission?: boolean; granted?: boolean } | boolean>
  checkPhoneStatePermission?: () => Promise<{ hasPermission?: boolean; granted?: boolean } | boolean>
  requestPhoneStatePermission?: () => Promise<{ hasPermission?: boolean; granted?: boolean } | boolean>
  startRecording?: (options?: { sampleRate?: number; bufferSize?: number; source?: NativeRecordingSource; trigger?: string }) => Promise<NativeRecordingStartResult>
  stopRecording?: (options?: NativeRecordingStopOptions) => Promise<NativeRecordingStopResult>
  getRecordingStatus?: () => Promise<Record<string, unknown>>
  uploadRecordingFile?: (options: NativeRecordingUploadParams) => Promise<NativeRecordingUploadResult>
  listRecoverableRecordings?: (options: NativeRecoverableRecordingQuery) => Promise<{ recordings?: NativeRecoverableRecording[] } | NativeRecoverableRecording[]>
  markRecoveredRecordingUploaded?: (options: NativeRecoveredRecordingMutation) => Promise<{ success?: boolean }>
  markRecoveredRecordingUploadFailed?: (options: NativeRecoveredRecordingFailure) => Promise<{ success?: boolean }>
  addListener?: (
    eventName: string,
    callback: (payload: Record<string, unknown>) => void
  ) => Promise<NativeAudioRecorderListenerHandle> | NativeAudioRecorderListenerHandle
}

type CapacitorLike = {
  isNativePlatform?: () => boolean
  getPlatform?: () => string
  Plugins?: Record<string, unknown>
}

const logger = createLogger('useNativeAudioRecorder')

function getCapacitorGlobal(): CapacitorLike | null {
  if (typeof globalThis === 'undefined') {
    return null
  }

  const maybeCapacitor = (globalThis as typeof globalThis & { Capacitor?: CapacitorLike }).Capacitor
  return maybeCapacitor ?? null
}

function getNativeRuntimePlatform(): 'android' | 'ios' | null {
  const capacitor = getCapacitorGlobal()
  if (!capacitor?.isNativePlatform?.()) return null
  const platform = capacitor.getPlatform?.()
  if (platform === 'android' || platform === 'ios') return platform
  return null
}

function getNativeAudioRecorderPlugin(): NativeAudioRecorderPlugin | null {
  const capacitor = getCapacitorGlobal()
  if (!capacitor || !getNativeRuntimePlatform()) {
    return null
  }

  const plugin = capacitor.Plugins?.NativeAudioRecorder
  if (!plugin || typeof plugin !== 'object') {
    return null
  }

  return plugin as NativeAudioRecorderPlugin
}

function toGranted(result: { hasPermission?: boolean; granted?: boolean } | boolean | undefined) {
  if (typeof result === 'boolean') {
    return result
  }

  return Boolean(result?.hasPermission ?? result?.granted)
}

function getErrorMessage(error: unknown, fallback: string) {
  if (error instanceof Error && error.message) {
    return error.message
  }

  return fallback
}

function decodeBase64ToUint8Array(base64: string) {
  const binary = globalThis.atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let index = 0; index < binary.length; index += 1) {
    bytes[index] = binary.charCodeAt(index)
  }
  return bytes
}

function getAudioContextCtor() {
  if (typeof window === 'undefined') {
    return null
  }

  const windowWithWebkitAudioContext = window as Window & typeof globalThis & {
    webkitAudioContext?: typeof AudioContext
  }

  return windowWithWebkitAudioContext.AudioContext ?? windowWithWebkitAudioContext.webkitAudioContext ?? null
}

/**
 * 移动端原生录音 Composable
 * 负责调用 Android/iOS 原生插件并消费原生事件流。
 */
export function useNativeAudioRecorder(options: UseAudioRecorderOptions = {}) {
  const { sampleRate = 16000, bufferSize = 4096, onAudioData, onStart, onStop, onError } = options

  const isRecording = ref(false)
  const hasPermission = ref(false)
  const latestStopResult = ref<NativeRecordingStoppedPayload | null>(null)
  const latestInterruption = ref<NativeRecordingInterruptedPayload | null>(null)
  const latestResume = ref<NativeRecordingResumedPayload | null>(null)
  const nativeRecorderState = ref<NativeRecordingStatus>({
    available: true,
    platform: getNativeRuntimePlatform() ?? 'web',
    isRecording: false,
    hasPermission: false,
    phase: NativeRecordingPhase.Idle,
    sessionId: null,
    interruptionCause: null,
    recoverPending: false,
    shouldAutoResume: false
  })
  const listenerHandles: NativeAudioRecorderListenerHandle[] = []
  const pendingStopResultResolvers: Array<(result: NativeRecordingStoppedPayload) => void> = []
  let listenersBound = false

  const STOP_RESULT_TIMEOUT_MS = 15_000

  function hasNativeStopFilePath(result: NativeRecordingStoppedPayload | null | undefined) {
    return typeof result?.filePath === 'string' && result.filePath.length > 0
  }

  function waitForNativeStopResult(timeoutMs = STOP_RESULT_TIMEOUT_MS): Promise<NativeRecordingStoppedPayload | null> {
    if (latestStopResult.value) {
      return Promise.resolve(latestStopResult.value)
    }

    return new Promise(resolve => {
      let settled = false
      const timeout = globalThis.setTimeout(() => {
        if (settled) return
        settled = true
        logger.warn('Timed out waiting for native recordingStopped event')
        resolve(latestStopResult.value)
      }, timeoutMs)

      pendingStopResultResolvers.push(result => {
        if (settled) return
        settled = true
        globalThis.clearTimeout(timeout)
        resolve(result)
      })
    })
  }

  async function bindListeners() {
    if (listenersBound) {
      return
    }

    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.addListener) {
      return
    }

    const handles = await Promise.all([
      Promise.resolve(
        plugin.addListener('audioChunk', payload => {
          const chunkPayload = payload as NativeAudioChunkPayload
          if (!chunkPayload.data) {
            return
          }
          onAudioData?.(decodeBase64ToUint8Array(chunkPayload.data))
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingStatusChanged', payload => {
          const statusPayload = payload as Partial<NativeRecordingStatus>
          isRecording.value = Boolean(payload.isRecording)
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            ...statusPayload,
            available: true,
            platform: getNativeRuntimePlatform() ?? 'web',
            isRecording: Boolean(payload.isRecording),
            hasPermission: hasPermission.value,
            phase: (statusPayload.phase as NativeRecordingPhase | string | undefined) ?? nativeRecorderState.value.phase
          }
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingStopped', payload => {
          latestStopResult.value = payload as NativeRecordingStoppedPayload
          isRecording.value = false
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            ...(payload as Partial<NativeRecordingStatus>),
            isRecording: false,
            phase: NativeRecordingPhase.Idle,
            recoverPending: false,
            interruptionCause: null,
            shouldAutoResume: false
          }
          const resolvers = pendingStopResultResolvers.splice(0)
          for (const resolve of resolvers) {
            resolve(latestStopResult.value)
          }
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingInterrupted', payload => {
          const interruptionPayload = payload as NativeRecordingInterruptedPayload
          latestInterruption.value = interruptionPayload
          isRecording.value = false
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            ...(payload as Partial<NativeRecordingStatus>),
            isRecording: false,
            phase: NativeRecordingPhase.Interrupted,
            interruptionCause: interruptionPayload.cause ?? null,
            recoverPending: Boolean(interruptionPayload.recoverPending),
            shouldAutoResume: Boolean(interruptionPayload.shouldAutoResume)
          }
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingResumed', payload => {
          const resumePayload = payload as NativeRecordingResumedPayload
          latestResume.value = resumePayload
          isRecording.value = true
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            ...(payload as Partial<NativeRecordingStatus>),
            isRecording: true,
            phase: NativeRecordingPhase.Recording,
            interruptionCause: null,
            recoverPending: false,
            shouldAutoResume: Boolean(resumePayload.shouldAutoResume)
          }
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingUploadProgress', payload => {
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            uploadProgress: payload as NativeRecordingUploadProgressPayload
          }
        })
      ),
      Promise.resolve(
        plugin.addListener('recordingError', payload => {
          const errorPayload = payload as NativeRecordingErrorPayload
          isRecording.value = false
          nativeRecorderState.value = {
            ...nativeRecorderState.value,
            isRecording: false,
            phase: NativeRecordingPhase.Idle,
            recoverPending: false,
            shouldAutoResume: false
          }
          onError?.({
            code: errorPayload.code || 'NATIVE_RECORDING_ERROR',
            message: errorPayload.message || '原生录音失败',
            details: payload
          })
        })
      )
    ])

    listenerHandles.push(...handles)
    listenersBound = true
  }

  async function checkPermission(): Promise<boolean> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.checkPermission) {
      logger.warn('NativeAudioRecorder plugin is unavailable on current platform')
      hasPermission.value = false
      return false
    }

    try {
      const granted = toGranted(await plugin.checkPermission())
      hasPermission.value = granted
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPermission: granted
      }
      return granted
    } catch (error: unknown) {
      hasPermission.value = false
      logger.error('Failed to check native microphone permission', error)
      onError?.({
        code: 'PERMISSION_ERROR',
        message: getErrorMessage(error, '检查原生麦克风权限失败'),
        details: error
      })
      return false
    }
  }

  async function requestPermission(): Promise<boolean> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.requestPermission) {
      logger.warn('NativeAudioRecorder plugin is unavailable on current platform')
      hasPermission.value = false
      return false
    }

    try {
      const granted = toGranted(await plugin.requestPermission())
      hasPermission.value = granted
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPermission: granted
      }
      return granted
    } catch (error: unknown) {
      hasPermission.value = false
      logger.error('Failed to request native microphone permission', error)
      onError?.({
        code: 'PERMISSION_ERROR',
        message: getErrorMessage(error, '请求原生麦克风权限失败'),
        details: error
      })
      return false
    }
  }

  async function checkPhoneStatePermission(): Promise<boolean> {
    if (getNativeRuntimePlatform() === 'ios') {
      nativeRecorderState.value = { ...nativeRecorderState.value, hasPhoneStatePermission: true }
      return true
    }
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.checkPhoneStatePermission) {
      logger.warn('NativeAudioRecorder phone-state permission check is unavailable on current platform')
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: false
      }
      return false
    }

    try {
      const granted = toGranted(await plugin.checkPhoneStatePermission())
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: granted
      }
      return granted
    } catch (error: unknown) {
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: false
      }
      logger.error('Failed to check native phone-state permission', error)
      onError?.({
        code: 'PHONE_STATE_PERMISSION_ERROR',
        message: getErrorMessage(error, '检查原生电话状态权限失败'),
        details: error
      })
      return false
    }
  }

  async function requestPhoneStatePermission(): Promise<boolean> {
    if (getNativeRuntimePlatform() === 'ios') {
      nativeRecorderState.value = { ...nativeRecorderState.value, hasPhoneStatePermission: true }
      return true
    }
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.requestPhoneStatePermission) {
      logger.warn('NativeAudioRecorder phone-state permission request is unavailable on current platform')
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: false
      }
      return false
    }

    try {
      const granted = toGranted(await plugin.requestPhoneStatePermission())
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: granted
      }
      return granted
    } catch (error: unknown) {
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        hasPhoneStatePermission: false
      }
      logger.error('Failed to request native phone-state permission', error)
      onError?.({
        code: 'PHONE_STATE_PERMISSION_ERROR',
        message: getErrorMessage(error, '请求原生电话状态权限失败'),
        details: error
      })
      return false
    }
  }

  async function start(options: NativeRecordingStartOptions = {}): Promise<void> {
    if (isRecording.value) {
      logger.warn('Already recording')
      return
    }

    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.startRecording) {
      const error: AudioRecorderError = {
        code: 'NATIVE_PLUGIN_UNAVAILABLE',
        message: '移动端原生录音插件不可用',
        details: { platform: getCapacitorGlobal()?.getPlatform?.() ?? null }
      }
      logger.warn(error.message)
      onError?.(error)
      throw new Error(error.message)
    }

    try {
      await bindListeners()
      latestStopResult.value = null
      latestInterruption.value = null
      latestResume.value = null
      const result = await plugin.startRecording({ sampleRate, bufferSize, ...options })
      isRecording.value = Boolean(result?.isRecording ?? result?.started)
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        isRecording: isRecording.value,
        phase: isRecording.value ? NativeRecordingPhase.Recording : nativeRecorderState.value.phase,
        interruptionCause: null,
        recoverPending: false,
        shouldAutoResume: false
      }
      onStart?.()
    } catch (error: unknown) {
      logger.error('Failed to start native recording', error)
      onError?.({
        code: 'RECORDING_ERROR',
        message: getErrorMessage(error, '启动原生录音失败'),
        details: error
      })
      throw error
    }
  }

  async function stop(options: NativeRecordingStopOptions = {}): Promise<void> {
    if (!isRecording.value && nativeRecorderState.value.phase !== NativeRecordingPhase.Interrupted) {
      logger.warn('Not recording')
      return
    }

    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.stopRecording) {
      isRecording.value = false
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        isRecording: false,
        phase: NativeRecordingPhase.Idle,
        recoverPending: false,
        shouldAutoResume: false
      }
      logger.warn('NativeAudioRecorder plugin stop is unavailable')
      onStop?.()
      return
    }

    try {
      const result = await plugin.stopRecording(options)
      if (hasNativeStopFilePath(result)) {
        latestStopResult.value = result
      } else {
        await waitForNativeStopResult()
      }
      onStop?.()
    } catch (error: unknown) {
      logger.error('Failed to stop native recording', error)
      onError?.({
        code: 'RECORDING_ERROR',
        message: getErrorMessage(error, '停止原生录音失败'),
        details: error
      })
      throw error
    }
  }

  async function getStatus(): Promise<NativeRecordingStatus> {
    const plugin = getNativeAudioRecorderPlugin()
    await bindListeners()
    if (!plugin?.getRecordingStatus) {
      return {
        ...nativeRecorderState.value,
        available: false,
        platform: getNativeRuntimePlatform() ?? 'web',
        isRecording: isRecording.value,
        hasPermission: hasPermission.value
      }
    }

    try {
      const status = await plugin.getRecordingStatus()
      const nativeStatus = status as NativeRecordingStatus
      hasPermission.value = Boolean(nativeStatus.hasPermission)
      isRecording.value = Boolean(nativeStatus.isRecording)
      nativeRecorderState.value = {
        ...nativeRecorderState.value,
        ...nativeStatus,
        available: true,
        platform: getNativeRuntimePlatform() ?? 'web',
        isRecording: Boolean(nativeStatus.isRecording),
        phase: (nativeStatus.phase as NativeRecordingPhase | string | undefined) ?? NativeRecordingPhase.Idle
      }
      return nativeRecorderState.value
    } catch (error: unknown) {
      logger.error('Failed to get native recorder status', error)
      onError?.({
        code: 'STATUS_ERROR',
        message: getErrorMessage(error, '获取原生录音状态失败'),
        details: error
      })
      return {
        ...nativeRecorderState.value,
        available: false,
        platform: getNativeRuntimePlatform() ?? 'web',
        isRecording: isRecording.value,
        hasPermission: hasPermission.value,
        error
      }
    }
  }

  async function processAudioFile(file: File): Promise<ArrayBuffer> {
    const arrayBuffer = await file.arrayBuffer()
    const AudioContextClass = getAudioContextCtor()
    if (!AudioContextClass) {
      throw new Error('Current browser does not support AudioContext')
    }

    const tempAudioContext = new AudioContextClass({ sampleRate })
    try {
      const audioBuffer = await tempAudioContext.decodeAudioData(arrayBuffer)
      return AudioProcessor.audioBufferToWav(audioBuffer)
    } finally {
      await tempAudioContext.close()
    }
  }

  async function uploadRecordingFile(params: NativeRecordingUploadParams): Promise<NativeRecordingUploadResult> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.uploadRecordingFile) {
      throw new Error('Native recording upload is unavailable')
    }

    return await plugin.uploadRecordingFile(params)
  }

  async function listRecoverableRecordings(query: NativeRecoverableRecordingQuery): Promise<NativeRecoverableRecording[]> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.listRecoverableRecordings) {
      return []
    }

    const result = await plugin.listRecoverableRecordings(query)
    if (Array.isArray(result)) {
      return result
    }
    return result.recordings ?? []
  }

  async function markRecoveredRecordingUploaded(params: NativeRecoveredRecordingMutation): Promise<void> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.markRecoveredRecordingUploaded) {
      return
    }

    await plugin.markRecoveredRecordingUploaded(params)
  }

  async function markRecoveredRecordingUploadFailed(params: NativeRecoveredRecordingFailure): Promise<void> {
    const plugin = getNativeAudioRecorderPlugin()
    if (!plugin?.markRecoveredRecordingUploadFailed) {
      return
    }

    await plugin.markRecoveredRecordingUploadFailed(params)
  }

  onUnmounted(async () => {
    const handles = [...listenerHandles]
    listenerHandles.length = 0
    listenersBound = false

    for (const handle of handles) {
      await handle.remove()
    }
  })

  return {
    isRecording,
    hasPermission,
    checkPermission,
    requestPermission,
    checkPhoneStatePermission,
    requestPhoneStatePermission,
    start,
    stop,
    getStatus,
    processAudioFile,
    uploadRecordingFile,
    listRecoverableRecordings,
    markRecoveredRecordingUploaded,
    markRecoveredRecordingUploadFailed,
    latestStopResult,
    latestInterruption,
    latestResume,
    nativeRecorderState
  }
}
