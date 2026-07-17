import { afterEach, describe, expect, test, vi } from 'vitest'
import { useNativeAudioRecorder } from './useNativeAudioRecorder'

function installNativeAudioRecorderPlugin(plugin: Record<string, unknown>, platform = 'android') {
  ;(globalThis as typeof globalThis & { Capacitor?: unknown }).Capacitor = {
    isNativePlatform: () => true,
    getPlatform: () => platform,
    Plugins: {
      NativeAudioRecorder: plugin
    }
  }
}

describe('useNativeAudioRecorder stop contract', () => {
  afterEach(() => {
    delete (globalThis as typeof globalThis & { Capacitor?: unknown }).Capacitor
    vi.useRealTimers()
  })

  test('calls onStop in the successful native stopRecording branch', async () => {
    const source = await import('./useNativeAudioRecorder.ts?raw').then(module => module.default)
    const stopSection = source.slice(
      source.indexOf('async function stop(options: NativeRecordingStopOptions = {}): Promise<void> {'),
      source.indexOf('async function getStatus(): Promise<NativeRecordingStatus> {')
    )

    expect(stopSection).toContain('await plugin.stopRecording(options)')
    const successBranch = stopSection.slice(
      stopSection.indexOf('try {'),
      stopSection.indexOf('} catch (error: unknown) {')
    )
    expect(successBranch).toContain('onStop?.()')
  })

  test('waits for recordingStopped before resolving stop when stopRecording has no filePath', async () => {
    const listeners: Record<string, (payload: Record<string, unknown>) => void> = {}
    const plugin = {
      addListener: vi.fn((eventName: string, callback: (payload: Record<string, unknown>) => void) => {
        listeners[eventName] = callback
        return { remove: vi.fn() }
      }),
      startRecording: vi.fn(async () => ({ isRecording: true })),
      stopRecording: vi.fn(async () => ({ stopped: true, isRecording: false }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.start()

    let stopped = false
    const stopPromise = recorder.stop().then(() => {
      stopped = true
    })
    for (let index = 0; index < 5; index += 1) {
      await Promise.resolve()
    }

    expect(stopped).toBe(false)

    listeners.recordingStopped?.({
      filePath: '/record/native.wav',
      durationMs: 1_800_000,
      bytes: 57_600_000,
      chunkDeliveryHealthy: false
    })
    await stopPromise

    expect(recorder.latestStopResult.value?.filePath).toBe('/record/native.wav')
    expect(stopped).toBe(true)
  })

  test('checks native phone-state permission through the native plugin', async () => {
    const plugin = {
      checkPhoneStatePermission: vi.fn(async () => ({ hasPermission: true }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    const granted = await recorder.checkPhoneStatePermission()

    expect(plugin.checkPhoneStatePermission).toHaveBeenCalledTimes(1)
    expect(granted).toBe(true)
    expect(recorder.nativeRecorderState.value.hasPhoneStatePermission).toBe(true)
  })

  test('uploads a native recording file through the native plugin', async () => {
    const plugin = {
      uploadRecordingFile: vi.fn(async () => ({
        success: true,
        file_id: 'native_uploaded_file',
        original_filename: 'record.wav',
        content_type: 'audio/wav',
        size_bytes: 524288000,
        sha256: 'a'.repeat(64),
        url: '/space-api/files/native_uploaded_file',
        location: 'https://example.com/space-api/files/native_uploaded_file',
        meta_url: '/space-api/files/native_uploaded_file/meta'
      }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    const result = await recorder.uploadRecordingFile({
      filePath: '/data/user/0/com.dintal.ai/cache/recording.wav',
      baseUrl: 'https://example.com',
      accessToken: 'token-1',
      fileName: 'record.wav',
      profile: 'de-conversation-document',
      visibility: 'public',
      signed_url: false,
      chunkSizeBytes: 5 * 1024 * 1024
    })

    expect(plugin.uploadRecordingFile).toHaveBeenCalledWith({
      filePath: '/data/user/0/com.dintal.ai/cache/recording.wav',
      baseUrl: 'https://example.com',
      accessToken: 'token-1',
      fileName: 'record.wav',
      profile: 'de-conversation-document',
      visibility: 'public',
      signed_url: false,
      chunkSizeBytes: 5 * 1024 * 1024
    })
    expect(result.file_id).toBe('native_uploaded_file')
    expect(result.url).toBe('/space-api/files/native_uploaded_file')
  })

  test('passes direct plugin upload URL and form fields to the native plugin', async () => {
    const plugin = {
      uploadRecordingFile: vi.fn(async () => ({
        success: true,
        message: 'uploaded'
      }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.uploadRecordingFile({
      filePath: '/data/user/0/com.dintal.ai/cache/recording.pcm',
      baseUrl: 'https://example.com',
      accessToken: 'token-1',
      fileName: 'record.wav',
      directUploadUrl: 'https://example.com/space-api/plugin-routes/plugin-1/upload_recording?user_id=user-1&agent_id=agent-1',
      formFields: {
        visibility: 'public'
      },
      inputFormat: 'pcm_s16le',
      sampleRate: 16000
    })

    expect(plugin.uploadRecordingFile).toHaveBeenCalledWith({
      filePath: '/data/user/0/com.dintal.ai/cache/recording.pcm',
      baseUrl: 'https://example.com',
      accessToken: 'token-1',
      fileName: 'record.wav',
      directUploadUrl: 'https://example.com/space-api/plugin-routes/plugin-1/upload_recording?user_id=user-1&agent_id=agent-1',
      formFields: {
        visibility: 'public'
      },
      inputFormat: 'pcm_s16le',
      sampleRate: 16000
    })
  })

  test('throws a clear error when native recording upload is unavailable', async () => {
    installNativeAudioRecorderPlugin({})

    const recorder = useNativeAudioRecorder()

    await expect(recorder.uploadRecordingFile({
      filePath: '/record/native.wav',
      baseUrl: 'https://example.com',
      accessToken: 'token-1',
      fileName: 'record.wav'
    })).rejects.toThrow('Native recording upload is unavailable')
  })

  test('updates native recorder state when upload progress events arrive', async () => {
    const listeners: Record<string, (payload: Record<string, unknown>) => void> = {}
    const plugin = {
      addListener: vi.fn((eventName: string, callback: (payload: Record<string, unknown>) => void) => {
        listeners[eventName] = callback
        return { remove: vi.fn() }
      })
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.getStatus()

    listeners.recordingUploadProgress?.({
      phase: 'uploading',
      uploadedChunks: 2,
      totalChunks: 10,
      uploadedBytes: 10 * 1024 * 1024,
      totalBytes: 50 * 1024 * 1024
    })

    expect(recorder.nativeRecorderState.value.uploadProgress).toEqual({
      phase: 'uploading',
      uploadedChunks: 2,
      totalChunks: 10,
      uploadedBytes: 10 * 1024 * 1024,
      totalBytes: 50 * 1024 * 1024
    })
  })

  test('passes recording source to native startRecording when provided', async () => {
    const plugin = {
      startRecording: vi.fn(async () => ({ isRecording: true }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.start({ source: 'stage-preview' })

    expect(plugin.startRecording).toHaveBeenCalledWith({
      sampleRate: 16000,
      bufferSize: 4096,
      source: 'stage-preview'
    })
  })

  test('lists recoverable native recordings through the native plugin', async () => {
    const plugin = {
      listRecoverableRecordings: vi.fn(async () => ({
        recordings: [
          {
            sessionId: 'session-1',
            source: 'stage-preview',
            filePath: '/files/recordings/stage-preview/session-1/recording.pcm',
            sampleRate: 16000,
            bytesWritten: 3200,
            startedAt: 1710000000000,
            updatedAt: 1710000000100,
            status: 'recording',
            uploadStatus: 'pending'
          }
        ]
      }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    const recordings = await recorder.listRecoverableRecordings({ source: 'stage-preview' })

    expect(plugin.listRecoverableRecordings).toHaveBeenCalledWith({ source: 'stage-preview' })
    expect(recordings).toEqual([
      {
        sessionId: 'session-1',
        source: 'stage-preview',
        filePath: '/files/recordings/stage-preview/session-1/recording.pcm',
        sampleRate: 16000,
        bytesWritten: 3200,
        startedAt: 1710000000000,
        updatedAt: 1710000000100,
        status: 'recording',
        uploadStatus: 'pending'
      }
    ])
  })

  test('marks recovered recording upload success and failure through the native plugin', async () => {
    const plugin = {
      markRecoveredRecordingUploaded: vi.fn(async () => ({ success: true })),
      markRecoveredRecordingUploadFailed: vi.fn(async () => ({ success: true }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.markRecoveredRecordingUploaded({ sessionId: 'session-1' })
    await recorder.markRecoveredRecordingUploadFailed({ sessionId: 'session-2', error: 'network failed' })

    expect(plugin.markRecoveredRecordingUploaded).toHaveBeenCalledWith({ sessionId: 'session-1' })
    expect(plugin.markRecoveredRecordingUploadFailed).toHaveBeenCalledWith({
      sessionId: 'session-2',
      error: 'network failed'
    })
  })

  test('passes start trigger to native startRecording', async () => {
    const plugin = {
      startRecording: vi.fn(async () => ({ isRecording: true }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.start({ source: 'stage-preview', trigger: 'bluetooth-button' })

    expect(plugin.startRecording).toHaveBeenCalledWith({
      sampleRate: 16000,
      bufferSize: 4096,
      source: 'stage-preview',
      trigger: 'bluetooth-button'
    })
  })

  test('passes stop reason to native stopRecording', async () => {
    const plugin = {
      startRecording: vi.fn(async () => ({ isRecording: true })),
      stopRecording: vi.fn(async () => ({ stopped: true, filePath: '/tmp/recording.pcm' }))
    }
    installNativeAudioRecorderPlugin(plugin)

    const recorder = useNativeAudioRecorder()
    await recorder.start()
    await recorder.stop({ reason: 'max-duration' })

    expect(plugin.stopRecording).toHaveBeenCalledWith({ reason: 'max-duration' })
  })
})

describe('useNativeAudioRecorder iOS platform', () => {
  afterEach(() => {
    delete (globalThis as typeof globalThis & { Capacitor?: unknown }).Capacitor
    vi.useRealTimers()
  })

  test('iOS native runtime returns native recorder with ios platform', () => {
    installNativeAudioRecorderPlugin({}, 'ios')
    const recorder = useNativeAudioRecorder()
    expect(recorder.nativeRecorderState.value.platform).toBe('ios')
  })

  test('iOS phone-state permission check returns true without calling plugin', async () => {
    const plugin = {
      checkPhoneStatePermission: vi.fn(async () => ({ hasPermission: false }))
    }
    installNativeAudioRecorderPlugin(plugin, 'ios')

    const recorder = useNativeAudioRecorder()
    const granted = await recorder.checkPhoneStatePermission()

    expect(granted).toBe(true)
    expect(recorder.nativeRecorderState.value.hasPhoneStatePermission).toBe(true)
    expect(plugin.checkPhoneStatePermission).not.toHaveBeenCalled()
  })

  test('iOS phone-state permission request returns true without calling plugin', async () => {
    const plugin = {
      requestPhoneStatePermission: vi.fn(async () => ({ hasPermission: false }))
    }
    installNativeAudioRecorderPlugin(plugin, 'ios')

    const recorder = useNativeAudioRecorder()
    const granted = await recorder.requestPhoneStatePermission()

    expect(granted).toBe(true)
    expect(recorder.nativeRecorderState.value.hasPhoneStatePermission).toBe(true)
    expect(plugin.requestPhoneStatePermission).not.toHaveBeenCalled()
  })

  test('iOS startRecording calls native plugin identically to Android', async () => {
    const plugin = {
      startRecording: vi.fn(async () => ({ isRecording: true }))
    }
    installNativeAudioRecorderPlugin(plugin, 'ios')

    const recorder = useNativeAudioRecorder()
    await recorder.start({ source: 'stage-preview' })

    expect(plugin.startRecording).toHaveBeenCalledWith({
      sampleRate: 16000,
      bufferSize: 4096,
      source: 'stage-preview'
    })
  })

  test('iOS listRecoverableRecordings works through native plugin', async () => {
    const plugin = {
      listRecoverableRecordings: vi.fn(async () => ({
        recordings: [
          {
            sessionId: 'ios-session-1',
            source: 'stage-preview',
            filePath: '/Documents/StagePreviewRecordings/ios-session-1/recording.pcm',
            sampleRate: 16000,
            bytesWritten: 6400,
            startedAt: 1710000000000,
            updatedAt: 1710000000200,
            status: 'ready_to_upload',
            uploadStatus: 'pending'
          }
        ]
      }))
    }
    installNativeAudioRecorderPlugin(plugin, 'ios')

    const recorder = useNativeAudioRecorder()
    const recordings = await recorder.listRecoverableRecordings({ source: 'stage-preview' })

    expect(plugin.listRecoverableRecordings).toHaveBeenCalledWith({ source: 'stage-preview' })
    expect(recordings[0].sessionId).toBe('ios-session-1')
  })
})
