import { beforeEach, describe, expect, it, vi } from 'vitest'
import { CloudVoiceAudioContainer, CloudVoiceAudioFormat } from './types'
import { useStreamingAudioPlayer } from './useStreamingAudioPlayer'

const {
  startMock,
  stopMock,
  connectMock,
  disconnectMock,
  createBufferMock,
  createBufferSourceMock,
  resumeMock,
  closeMock,
  playMock,
  pauseMock,
  createObjectURLMock,
  canPlayTypeMock,
  loggerWarnMock,
  revokeObjectURLMock,
  lastAudioHolder,
} = vi.hoisted(() => ({
  startMock: vi.fn<(when?: number) => void>(),
  stopMock: vi.fn<() => void>(),
  connectMock: vi.fn<() => void>(),
  disconnectMock: vi.fn<() => void>(),
  createBufferMock: vi.fn(),
  createBufferSourceMock: vi.fn(),
  resumeMock: vi.fn<() => Promise<void>>(),
  closeMock: vi.fn<() => Promise<void>>(),
  playMock: vi.fn<() => Promise<void>>(),
  pauseMock: vi.fn<() => void>(),
  createObjectURLMock: vi.fn<(blob: Blob) => string>(),
  revokeObjectURLMock: vi.fn<(url: string) => void>(),
  canPlayTypeMock: vi.fn<() => string>(),
  loggerWarnMock: vi.fn(),
  lastAudioHolder: {} as { current?: AudioMock },
}))

vi.mock('@dintal/common', async () => {
  const actual = await vi.importActual<typeof import('@dintal/common')>('@dintal/common')

  return {
    ...actual,
    createLogger: () => ({ debug: vi.fn(), info: vi.fn(), warn: loggerWarnMock, error: vi.fn() }),
  }
})

class AudioContextMock {
  currentTime = 1
  destination = {}
  state = 'running'
  resume = resumeMock
  close = closeMock
  createBuffer = createBufferMock
  createBufferSource = createBufferSourceMock
}

class AudioMock {
  onended: (() => void) | null = null
  onerror: ((error: unknown) => void) | null = null
  pause = pauseMock
  play = playMock
  canPlayType = canPlayTypeMock
  currentTime = 0

  constructor(public src = '') {
    lastAudioHolder.current = this
  }
}

describe('useStreamingAudioPlayer', () => {
  beforeEach(() => {
    startMock.mockClear()
    stopMock.mockClear()
    connectMock.mockClear()
    disconnectMock.mockClear()
    createBufferMock.mockClear()
    createBufferSourceMock.mockClear()
    resumeMock.mockClear()
    closeMock.mockClear()
    playMock.mockClear()
    pauseMock.mockClear()
    canPlayTypeMock.mockClear()
    createObjectURLMock.mockClear()
    revokeObjectURLMock.mockClear()
    loggerWarnMock.mockClear()
    lastAudioHolder.current = undefined

    createBufferMock.mockReturnValue({ duration: 0.000_125, getChannelData: () => new Float32Array(2) })
    createBufferSourceMock.mockImplementation(() => ({ connect: connectMock, start: startMock, stop: stopMock, disconnect: disconnectMock }))
    closeMock.mockResolvedValue(undefined)
    resumeMock.mockResolvedValue(undefined)
    playMock.mockResolvedValue(undefined)
    canPlayTypeMock.mockReturnValue('probably')
    createObjectURLMock.mockReturnValue('blob:opus')

    vi.stubGlobal('AudioContext', AudioContextMock)
    vi.stubGlobal('webkitAudioContext', AudioContextMock)
    vi.stubGlobal('Audio', AudioMock)
    vi.stubGlobal('URL', {
      createObjectURL: createObjectURLMock,
      revokeObjectURL: revokeObjectURLMock,
    })
  })

  it('queues and schedules pcm16 chunks in order', async () => {
    const player = useStreamingAudioPlayer()
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })

    await player.push(new Int16Array([0, 32767]).buffer)
    await player.push(new Int16Array([-32768, 0]).buffer)

    expect(createBufferMock).toHaveBeenCalledTimes(2)
    expect(createBufferMock).toHaveBeenCalledWith(1, 2, 16000)
    expect(startMock).toHaveBeenNthCalledWith(1, 1)
    expect(startMock).toHaveBeenNthCalledWith(2, 1.000_125)
  })

  it('converts pcm16 little-endian samples to float32 channel data', async () => {
    const channelData = new Float32Array(3)
    createBufferMock.mockReturnValue({ duration: 0.000_187_5, getChannelData: () => channelData })
    const player = useStreamingAudioPlayer()
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })

    await player.push(new Int16Array([0, 32767, -32768]).buffer)

    expect([...channelData]).toEqual([0, 1, -1])
  })

  it('clears pcm queue and closes audio context on stop', async () => {
    const player = useStreamingAudioPlayer()
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })
    await player.push(new Int16Array([1, 2]).buffer)

    player.stop()

    expect(stopMock).toHaveBeenCalledTimes(1)
    expect(closeMock).toHaveBeenCalledTimes(1)
    expect(player.isPlaying.value).toBe(false)
    expect(player.activeAudio.value).toBeNull()
  })

  it('buffers webm opus chunks and plays them on finish', async () => {
    const player = useStreamingAudioPlayer()
    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([1, 2]).buffer)
    await player.push(new Uint8Array([3, 4]).buffer)

    await player.finish()

    expect(createObjectURLMock).toHaveBeenCalledWith(expect.any(Blob))
    expect(playMock).toHaveBeenCalledTimes(1)
    expect(player.isPlaying.value).toBe(true)
  })

  it('cleans opus object URL on end, error, and stop', async () => {
    const player = useStreamingAudioPlayer()
    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([1, 2]).buffer)
    await player.finish()

    lastAudioHolder.current?.onended?.()

    expect(revokeObjectURLMock).toHaveBeenCalledWith('blob:opus')

    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([3, 4]).buffer)
    await player.finish()
    lastAudioHolder.current?.onerror?.(new Event('error'))

    expect(revokeObjectURLMock).toHaveBeenCalledTimes(2)

    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([5, 6]).buffer)
    await player.finish()
    player.stop()

    expect(pauseMock).toHaveBeenCalled()
    expect(revokeObjectURLMock).toHaveBeenCalledTimes(3)
  })

  it('emits error and cleans opus playback when Audio.play rejects', async () => {
    const onError = vi.fn()
    const player = useStreamingAudioPlayer({ onError })
    const error = new Error('blocked')
    playMock.mockRejectedValueOnce(error)
    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([1, 2]).buffer)

    await player.finish()

    expect(onError).toHaveBeenCalledWith({
      code: 'OPUS_PLAYBACK_ERROR',
      message: 'CloudVoice Opus playback failed',
      details: error,
    })
    expect(player.isPlaying.value).toBe(false)
    expect(player.activeAudio.value).toBeNull()
    expect(revokeObjectURLMock).toHaveBeenCalledWith('blob:opus')
    expect(lastAudioHolder.current?.onended).toBeNull()
    expect(lastAudioHolder.current?.onerror).toBeNull()
  })

  it('rejects unsupported webm opus playback before buffering', async () => {
    const onError = vi.fn()
    canPlayTypeMock.mockReturnValue('')
    const player = useStreamingAudioPlayer({ onError })

    player.start({
      format: CloudVoiceAudioFormat.Opus,
      container: CloudVoiceAudioContainer.WebM,
      sample_rate: 24000,
      channels: 1,
    })
    await player.push(new Uint8Array([1, 2]).buffer)
    await player.finish()

    expect(onError).toHaveBeenCalledWith({
      code: 'UNSUPPORTED_AUDIO_FORMAT',
      message: 'WebM Opus audio playback is unsupported',
    })
    expect(player.activeAudio.value).toBeNull()
    expect(createObjectURLMock).not.toHaveBeenCalled()
    expect(playMock).not.toHaveBeenCalled()
  })

  it('drops odd-byte pcm chunks before Int16Array conversion', async () => {
    const onError = vi.fn()
    const player = useStreamingAudioPlayer({ onError })
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })

    await player.push(new Uint8Array([1]).buffer)

    expect(onError).toHaveBeenCalledWith({
      code: 'INVALID_PCM_CHUNK',
      message: 'Invalid CloudVoice PCM chunk byte length',
      details: { bytes: 1 },
    })
    expect(createBufferMock).not.toHaveBeenCalled()
    expect(startMock).not.toHaveBeenCalled()
  })

  it('rejects invalid audio metadata before playback starts', async () => {
    const onError = vi.fn()
    const player = useStreamingAudioPlayer({ onError })

    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: Number.POSITIVE_INFINITY, channels: 1 })
    await player.push(new Int16Array([1, 2]).buffer)

    expect(onError).toHaveBeenCalledWith({
      code: 'INVALID_AUDIO_METADATA',
      message: 'Invalid CloudVoice audio metadata',
      details: { format: CloudVoiceAudioFormat.PCM16, sample_rate: Number.POSITIVE_INFINITY, channels: 1 },
    })
    expect(player.activeAudio.value).toBeNull()
    expect(createBufferMock).not.toHaveBeenCalled()
    expect(startMock).not.toHaveBeenCalled()
  })

  it('disconnects pcm source on ended and stop', async () => {
    const player = useStreamingAudioPlayer()
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })
    await player.push(new Int16Array([1, 2]).buffer)
    const firstSource = createBufferSourceMock.mock.results[0]?.value as AudioBufferSourceNode

    firstSource.onended?.(new Event('ended'))

    expect(disconnectMock).toHaveBeenCalledTimes(1)

    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })
    await player.push(new Int16Array([3, 4]).buffer)
    player.stop()

    expect(disconnectMock).toHaveBeenCalledTimes(2)
  })

  it('ignores unsupported audio metadata safely', async () => {
    const onError = vi.fn()
    const player = useStreamingAudioPlayer({ onError })

    player.start({ format: 'aac' as never, sample_rate: 24000, channels: 1 })
    await player.push(new Uint8Array([1, 2]).buffer)

    expect(onError).toHaveBeenCalledWith({
      code: 'UNSUPPORTED_AUDIO_FORMAT',
      message: 'Unsupported CloudVoice audio format: aac',
    })
    expect(startMock).not.toHaveBeenCalled()
    expect(playMock).not.toHaveBeenCalled()
  })

  it('drops pcm chunk and emits error when pcm queue overflows', async () => {
    const onError = vi.fn()
    const player = useStreamingAudioPlayer({ maxQueuedPcmBytes: 2, onError })
    player.start({ format: CloudVoiceAudioFormat.PCM16, sample_rate: 16000, channels: 1 })

    await player.push(new Int16Array([1, 2]).buffer)

    expect(onError).toHaveBeenCalledWith({
      code: 'PCM_QUEUE_OVERFLOW',
      message: 'CloudVoice PCM queue overflow, dropping audio chunk',
      details: { bytes: 4 },
    })
    expect(createBufferMock).not.toHaveBeenCalled()
    expect(startMock).not.toHaveBeenCalled()
  })
})
