import type { Ref } from 'vue'
import {
  useNativeAudioRecorder,
  type NativeRecoverableRecording,
  type NativeRecoverableRecordingQuery,
  type NativeRecoveredRecordingFailure,
  type NativeRecoveredRecordingMutation,
  type NativeRecordingStartOptions,
  type NativeRecordingStopOptions,
  type NativeRecordingUploadParams,
  type NativeRecordingUploadResult
} from './useNativeAudioRecorder'
import { useWebAudioRecorder } from './useWebAudioRecorder'

export interface UseAudioRecorderOptions {
  /** 目标采样率 */
  sampleRate?: number
  /** 音频缓冲区大小 */
  bufferSize?: number
  /** 音频数据回调(实时 PCM 数据) */
  onAudioData?: (data: Uint8Array) => void
  /** 录音开始回调 */
  onStart?: () => void
  /** 录音停止回调 */
  onStop?: () => void
  /** 错误回调 */
  onError?: (error: AudioRecorderError) => void
}

export interface AudioRecorderError {
  code: string
  message: string
  details?: unknown
}

export interface AudioRecorderStatus {
  available: boolean
  platform: 'web' | 'android' | 'ios' | string
  isRecording: boolean
  hasPermission: boolean
  [key: string]: unknown
}

export interface AudioRecorderComposable {
  isRecording: Ref<boolean>
  hasPermission: Ref<boolean>
  checkPermission: () => Promise<boolean>
  requestPermission: () => Promise<boolean>
  checkPhoneStatePermission: () => Promise<boolean>
  requestPhoneStatePermission: () => Promise<boolean>
  start: (options?: NativeRecordingStartOptions) => Promise<void>
  stop: (options?: NativeRecordingStopOptions) => Promise<void>
  processAudioFile: (file: File) => Promise<ArrayBuffer>
  uploadRecordingFile: (params: NativeRecordingUploadParams) => Promise<NativeRecordingUploadResult>
  listRecoverableRecordings: (query: NativeRecoverableRecordingQuery) => Promise<NativeRecoverableRecording[]>
  markRecoveredRecordingUploaded: (params: NativeRecoveredRecordingMutation) => Promise<void>
  markRecoveredRecordingUploadFailed: (params: NativeRecoveredRecordingFailure) => Promise<void>
  getStatus?: () => Promise<AudioRecorderStatus>
}

type CapacitorLike = {
  isNativePlatform?: () => boolean
  getPlatform?: () => string
  Plugins?: Record<string, unknown>
}

function getCapacitorGlobal(): CapacitorLike | null {
  if (typeof globalThis === 'undefined') {
    return null
  }

  const maybeCapacitor = (globalThis as typeof globalThis & { Capacitor?: CapacitorLike }).Capacitor
  return maybeCapacitor ?? null
}

function shouldUseNativeAudioRecorder() {
  const capacitor = getCapacitorGlobal()
  if (!capacitor?.isNativePlatform?.()) return false
  const platform = capacitor.getPlatform?.()
  return platform === 'android' || platform === 'ios'
}

/**
 * 音频录制 Composable 平台路由
 * Android/iOS 原生环境优先走原生录音器,其他平台保持现有 Web Audio 行为。
 *
 * @example
 * const recorder = useAudioRecorder({
 *   sampleRate: 16000,
 *   onAudioData: (pcmData) => ws.send(pcmData)
 * })
 * await recorder.start()
 * recorder.stop()
 */
export function useAudioRecorder(options: UseAudioRecorderOptions = {}): AudioRecorderComposable {
  if (shouldUseNativeAudioRecorder()) {
    return useNativeAudioRecorder(options)
  }

  return useWebAudioRecorder(options)
}
