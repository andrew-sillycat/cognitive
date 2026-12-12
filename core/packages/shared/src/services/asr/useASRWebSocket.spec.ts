import { beforeEach, describe, expect, it, vi } from 'vitest'

const {
  connectMock,
  sendMock,
  disconnectMock,
  loggerInfoMock,
  onMessageHolder,
  onOpenHolder,
  webSocketState,
} = vi.hoisted(() => ({
  connectMock: vi.fn<(url: string) => void>(),
  sendMock: vi.fn<(data: ArrayBuffer | string | object | Uint8Array) => boolean>(),
  disconnectMock: vi.fn<() => void>(),
  loggerInfoMock: vi.fn(),
  onMessageHolder: {} as { current?: (data: unknown) => void },
  onOpenHolder: {} as { current?: () => void },
  webSocketState: {
    isConnecting: { value: false },
    isConnected: { value: true },
  },
}))

vi.mock('@dintal/common', async () => {
  const actual = await vi.importActual<typeof import('@dintal/common')>('@dintal/common')

  return {
    ...actual,
    createLogger: () => ({ debug: vi.fn(), info: loggerInfoMock, warn: vi.fn(), error: vi.fn() }),
    useWebSocket: vi.fn((options) => {
      onMessageHolder.current = options.onMessage
      onOpenHolder.current = options.onOpen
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

vi.mock('@dintal/auth', () => ({
  getToken: vi.fn(() => 'token-1'),
}))

import { normalizeASRMessage, useASRWebSocket } from './useASRWebSocket'

describe('useASRWebSocket orchestrator contract', () => {
  beforeEach(() => {
    connectMock.mockClear()
    sendMock.mockClear()
    disconnectMock.mockClear()
    loggerInfoMock.mockClear()
    sendMock.mockReturnValue(true)
    onMessageHolder.current = undefined
    onOpenHolder.current = undefined
    webSocketState.isConnecting.value = false
    webSocketState.isConnected.value = true
    vi.unstubAllEnvs()
  })

  it('falls back to VITE_WS_URL /de-orchr/asr-server/ws and appends authorization query', () => {
    vi.stubEnv('VITE_WS_URL', 'wss://apps.dev2.aquaintelling.com')
    const asr = useASRWebSocket()

    asr.connect()

    expect(connectMock).toHaveBeenCalledWith('wss://apps.dev2.aquaintelling.com/de-orchr/asr-server/ws?Authorization=Bearer token-1')
  })

  it('keeps a custom wsUrl when provided', () => {
    const customUrl = 'wss://example.com/custom-asr'
    const asr = useASRWebSocket({ wsUrl: customUrl })

    asr.connect()

    expect(connectMock).toHaveBeenCalledWith(customUrl + '?Authorization=Bearer token-1')
  })

  it('sends correctTableId config as JSON on open', () => {
    useASRWebSocket({ correctTableId: 'DinTal' })

    onOpenHolder.current?.()

    expect(sendMock).toHaveBeenCalledWith(JSON.stringify({
      type: 'config',
      config: {
        request: {
          corpus: {
            correct_table_name: 'DinTal',
          },
        },
      },
    }))
  })

  it('keeps legacy text and is_last_package payloads compatible', () => {
    const onMessage = vi.fn()
    useASRWebSocket({ onMessage })

    onMessageHolder.current?.({
      payload_sequence: 7,
      text: '旧协议文本',
      is_last_package: true,
    })

    expect(onMessage).toHaveBeenCalledWith({
      payload_sequence: 7,
      text: '旧协议文本',
      is_last_package: true,
    })
  })

  it('maps turn_done event to terminal ASRResponse', () => {
    const onMessage = vi.fn()
    useASRWebSocket({ onMessage })

    onMessageHolder.current?.({
      event: 'turn_done',
    })

    expect(onMessage).toHaveBeenCalledWith(expect.objectContaining({
      event: 'turn_done',
      is_turn_done: true,
      is_terminal_event: true,
    }))
  })

  it('maps asr_final event to final text response', () => {
    const onMessage = vi.fn()
    useASRWebSocket({ onMessage })

    onMessageHolder.current?.({
      event: 'asr_final',
      text: '最终文本',
    })

    expect(onMessage).toHaveBeenCalledWith(expect.objectContaining({
      event: 'asr_final',
      text: '最终文本',
      is_last_package: true,
    }))
  })

  it('normalizes text query SSE detailed answer events through shared ASR message helper', () => {
    expect(normalizeASRMessage({
      event: 'detailed_answer_done',
      text: '答案',
    })).toEqual({
      event: 'detailed_answer_done',
      text: '答案',
    })
  })

  it('dispatches binary audio payload to onAudioData callback', () => {
    const onAudioData = vi.fn()
    useASRWebSocket({ onAudioData })
    const audioFrame = new ArrayBuffer(8)

    onMessageHolder.current?.(audioFrame)

    expect(onAudioData).toHaveBeenCalledWith(audioFrame)
  })

  it('sends binary audio data as Uint8Array', () => {
    const asr = useASRWebSocket()
    const audioData = new Uint8Array([1, 2, 3, 4])

    const result = asr.sendAudio(audioData)

    expect(result).toBe(true)
    const payload = sendMock.mock.calls[0]?.[0]
    expect(payload).toBeInstanceOf(Uint8Array)
    expect(Array.from(payload as Uint8Array)).toEqual([1, 2, 3, 4])
  })

  it('sends end_audio control event after recording stops', () => {
    const asr = useASRWebSocket()

    const result = asr.sendEndAudio()

    expect(result).toBe(true)
    expect(sendMock).toHaveBeenCalledWith(JSON.stringify({ event: 'end_audio' }))
  })
})
