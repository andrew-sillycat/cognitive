import { beforeEach, describe, expect, it, vi } from 'vitest'

const {
  connectMock,
  sendMock,
  disconnectMock,
  loggerWarnMock,
  onMessageHolder,
  onOpenHolder,
  onCloseHolder,
  onErrorHolder,
  webSocketState,
} = vi.hoisted(() => ({
  connectMock: vi.fn<(url: string) => void>(),
  sendMock: vi.fn<(data: ArrayBuffer | string | object | Uint8Array) => boolean>(),
  disconnectMock: vi.fn<() => void>(),
  loggerWarnMock: vi.fn(),
  onMessageHolder: {} as { current?: (data: unknown) => void },
  onOpenHolder: {} as { current?: () => void },
  onCloseHolder: {} as { current?: () => void },
  onErrorHolder: {} as { current?: (event: Event) => void },
  webSocketState: {
    isConnecting: { value: false },
    isConnected: { value: true },
  },
}))

vi.mock('@dintal/common', async () => {
  const actual = await vi.importActual<typeof import('@dintal/common')>('@dintal/common')

  return {
    ...actual,
    createLogger: () => ({ debug: vi.fn(), info: vi.fn(), warn: loggerWarnMock, error: vi.fn() }),
    useWebSocket: vi.fn((options) => {
      onMessageHolder.current = options.onMessage
      onOpenHolder.current = options.onOpen
      onCloseHolder.current = options.onClose
      onErrorHolder.current = options.onError
      return {
        connect: connectMock,
        send: sendMock,
        disconnect: disconnectMock,
        isConnecting: webSocketState.isConnecting,
        isConnected: webSocketState.isConnected,
      }
    }),
  }
})

import { useCloudVoiceWebSocket } from './useCloudVoiceWebSocket'

describe('useCloudVoiceWebSocket', () => {
  beforeEach(() => {
    connectMock.mockClear()
    sendMock.mockClear()
    disconnectMock.mockClear()
    loggerWarnMock.mockClear()
    sendMock.mockReturnValue(true)
    onMessageHolder.current = undefined
    onOpenHolder.current = undefined
    onCloseHolder.current = undefined
    onErrorHolder.current = undefined
    webSocketState.isConnecting.value = false
    webSocketState.isConnected.value = true
    vi.unstubAllEnvs()
  })

  it('connects to explicit URL and sends start frame on open', () => {
    const cloudVoice = useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      sessionIdFactory: () => 'session-1',
    })

    cloudVoice.connect()
    onOpenHolder.current?.()

    expect(connectMock).toHaveBeenCalledWith('wss://voice.example.com/ws')
    expect(sendMock).toHaveBeenCalledWith({
      type: 'start',
      session_id: 'session-1',
      upstream_audio: { format: 'pcm16', sample_rate: 16000, channels: 1 },
      accept_audio: [
        { format: 'opus', container: 'webm', sample_rate: 24000, channels: 1 },
        { format: 'pcm16', sample_rate: 16000, channels: 1 },
      ],
    })
  })

  it('uses VITE_CLOUD_VOICE_WS_URL when explicit URL is absent', () => {
    vi.stubEnv('VITE_CLOUD_VOICE_WS_URL', 'wss://env.example.com/cloud-voice')
    const cloudVoice = useCloudVoiceWebSocket()

    cloudVoice.connect()

    expect(connectMock).toHaveBeenCalledWith('wss://env.example.com/cloud-voice')
  })

  it('falls back to VITE_API_BASE_URL /de-orchr/asr-server/ws and resolves https to wss', () => {
    vi.stubEnv('VITE_API_BASE_URL', 'https://apps.dev2.aquaintelling.com')
    const cloudVoice = useCloudVoiceWebSocket()

    cloudVoice.connect()

    expect(connectMock).toHaveBeenCalledWith('wss://apps.dev2.aquaintelling.com/de-orchr/asr-server/ws')
  })

  it('appends Authorization value as encoded authorization query for standard websocket transport', () => {
    vi.stubEnv('VITE_API_BASE_URL', 'https://apps.dev2.aquaintelling.com')
    const cloudVoice = useCloudVoiceWebSocket({ getAuthorization: () => 'Bearer token-1' })

    cloudVoice.connect()

    expect(connectMock).toHaveBeenCalledWith('wss://apps.dev2.aquaintelling.com/de-orchr/asr-server/ws?authorization=Bearer%20token-1')
    expect(cloudVoice.getConnectionHeaders()).toEqual({ Authorization: 'Bearer token-1' })
  })

  it('preserves existing query params when appending encoded authorization query', () => {
    const cloudVoice = useCloudVoiceWebSocket({
      wsUrl: 'wss://apps.dev2.aquaintelling.com/de-orchr/asr-server/ws?debug=1',
      getAuthorization: () => 'Bearer token-1',
    })

    cloudVoice.connect()

    expect(connectMock).toHaveBeenCalledWith('wss://apps.dev2.aquaintelling.com/de-orchr/asr-server/ws?debug=1&authorization=Bearer%20token-1')
  })

  it('does not throw or connect when URL is missing', () => {
    const onError = vi.fn()
    const cloudVoice = useCloudVoiceWebSocket({ onError })

    cloudVoice.connect()

    expect(connectMock).not.toHaveBeenCalled()
    expect(onError).toHaveBeenCalledWith({
      code: 'CLOUD_VOICE_URL_MISSING',
      message: 'CloudVoice WebSocket URL is not defined',
    })
  })

  it('sends copied binary audio only when connected', () => {
    const cloudVoice = useCloudVoiceWebSocket({ wsUrl: 'wss://voice.example.com/ws' })
    const source = new Uint8Array([0, 1, 2, 3, 4, 5])
    const audioData = source.subarray(2, 5)

    const result = cloudVoice.sendAudio(audioData)

    expect(result).toBe(true)
    const payload = sendMock.mock.calls[0]?.[0]
    expect(payload).toBeInstanceOf(ArrayBuffer)
    expect(payload).toHaveProperty('byteLength', audioData.byteLength)
    expect(Array.from(new Uint8Array(payload as ArrayBuffer))).toEqual([2, 3, 4])
  })

  it('returns false for audio send while disconnected', () => {
    webSocketState.isConnected.value = false
    const cloudVoice = useCloudVoiceWebSocket({ wsUrl: 'wss://voice.example.com/ws' })

    const result = cloudVoice.sendAudio(new Uint8Array([1, 2, 3]))

    expect(result).toBe(false)
    expect(sendMock).not.toHaveBeenCalled()
    expect(loggerWarnMock).toHaveBeenCalledWith('CloudVoice WebSocket is not connected, skipping audio data')
  })

  it('dispatches audio_start, binary audio data, audio_end, and error messages', () => {
    const onAudioStart = vi.fn()
    const onAudioData = vi.fn()
    const onAudioEnd = vi.fn()
    const onError = vi.fn()
    useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      onAudioStart,
      onAudioData,
      onAudioEnd,
      onError,
    })

    onMessageHolder.current?.({
      type: 'audio_start',
      audio: { format: 'pcm16', sample_rate: 16000, channels: 1 },
    })
    const audioFrame = new ArrayBuffer(4)
    onMessageHolder.current?.(audioFrame)
    onMessageHolder.current?.({ type: 'audio_end' })
    onMessageHolder.current?.({ type: 'error', code: 'REMOTE_ERROR', message: 'remote failed' })

    expect(onAudioStart).toHaveBeenCalledWith({ format: 'pcm16', sample_rate: 16000, channels: 1 })
    expect(onAudioData).toHaveBeenCalledWith(audioFrame, { format: 'pcm16', sample_rate: 16000, channels: 1 })
    expect(onAudioEnd).toHaveBeenCalledTimes(1)
    expect(onError).toHaveBeenCalledWith({ code: 'REMOTE_ERROR', message: 'remote failed', details: undefined })
  })

  it('disconnects underlying websocket and clears active audio metadata', () => {
    const onAudioData = vi.fn()
    const cloudVoice = useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      onAudioData,
    })

    onMessageHolder.current?.({
      type: 'audio_start',
      audio: { format: 'pcm16', sample_rate: 16000, channels: 1 },
    })
    cloudVoice.disconnect()
    onMessageHolder.current?.(new ArrayBuffer(2))

    expect(disconnectMock).toHaveBeenCalledTimes(1)
    expect(onAudioData).toHaveBeenCalledWith(expect.any(ArrayBuffer), null)
  })

  it('underlying onClose clears active metadata, calls user onClose, and next binary frame receives null metadata', () => {
    const onAudioData = vi.fn()
    const onClose = vi.fn()
    useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      onAudioData,
      onClose,
    })

    onMessageHolder.current?.({
      type: 'audio_start',
      audio: { format: 'pcm16', sample_rate: 16000, channels: 1 },
    })
    onCloseHolder.current?.()
    const audioFrame = new ArrayBuffer(2)
    onMessageHolder.current?.(audioFrame)

    expect(onClose).toHaveBeenCalledTimes(1)
    expect(onAudioData).toHaveBeenCalledWith(audioFrame, null)
  })

  it('underlying onError clears active metadata and maps websocket error', () => {
    const onAudioData = vi.fn()
    const onError = vi.fn()
    useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      onAudioData,
      onError,
    })
    const event = new Event('error')

    onMessageHolder.current?.({
      type: 'audio_start',
      audio: { format: 'pcm16', sample_rate: 16000, channels: 1 },
    })
    onErrorHolder.current?.(event)
    const audioFrame = new ArrayBuffer(2)
    onMessageHolder.current?.(audioFrame)

    expect(onError).toHaveBeenCalledWith({
      code: 'CLOUD_VOICE_WS_ERROR',
      message: 'CloudVoice WebSocket 连接错误',
      details: event,
    })
    expect(onAudioData).toHaveBeenCalledWith(audioFrame, null)
  })

  it('ignores malformed error and audio_start messages with warnings', () => {
    const onAudioStart = vi.fn()
    const onError = vi.fn()
    useCloudVoiceWebSocket({
      wsUrl: 'wss://voice.example.com/ws',
      onAudioStart,
      onError,
    })
    const malformedAudioStart = { type: 'audio_start' }
    const malformedError = { type: 'error', code: 'REMOTE_ERROR' }

    onMessageHolder.current?.(malformedAudioStart)
    onMessageHolder.current?.(malformedError)

    expect(onAudioStart).not.toHaveBeenCalled()
    expect(onError).not.toHaveBeenCalled()
    expect(loggerWarnMock).toHaveBeenCalledWith('Malformed CloudVoice message ignored', malformedAudioStart)
    expect(loggerWarnMock).toHaveBeenCalledWith('Malformed CloudVoice message ignored', malformedError)
  })

})
