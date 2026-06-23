import { createLogger } from '@dintal/common'
import { ref } from 'vue'
import {
  CloudVoiceAudioContainer,
  CloudVoiceAudioFormat,
  type CloudVoiceAudioMetadata,
  type StreamingAudioPlayerOptions,
} from './types'

const logger = createLogger('StreamingAudioPlayer')
const DEFAULT_MAX_QUEUED_PCM_BYTES = 1024 * 1024

type AudioContextConstructor = new () => AudioContext

type AudioConstructor = new (src?: string) => HTMLAudioElement

function getAudioContextConstructor(): AudioContextConstructor | undefined {
  const globalWithAudio = globalThis as typeof globalThis & {
    AudioContext?: AudioContextConstructor
    webkitAudioContext?: AudioContextConstructor
  }

  return globalWithAudio.AudioContext ?? globalWithAudio.webkitAudioContext
}

function supportsWebmOpus() {
  if (typeof Audio === 'undefined') {
    return false
  }

  const AudioCtor = Audio as AudioConstructor
  return new AudioCtor().canPlayType('audio/webm; codecs="opus"') !== ''
}

function isValidAudioMetadata(audio: CloudVoiceAudioMetadata) {
  return Number.isInteger(audio.channels) && audio.channels > 0 && Number.isFinite(audio.sample_rate) && audio.sample_rate > 0
}

function toFloat32Pcm(data: ArrayBuffer) {
  const samples = new Int16Array(data)
  const float32 = new Float32Array(samples.length)
  for (let i = 0; i < samples.length; i += 1) {
    const sample = samples[i] ?? 0
    float32[i] = sample < 0 ? sample / 0x8000 : sample / 0x7fff
  }
  return float32
}

export function useStreamingAudioPlayer(options: StreamingAudioPlayerOptions = {}) {
  const { maxQueuedPcmBytes = DEFAULT_MAX_QUEUED_PCM_BYTES, onPlayStart, onPlayEnd, onError } = options

  const isPlaying = ref(false)
  const activeAudio = ref<CloudVoiceAudioMetadata | null>(null)

  let audioContext: AudioContext | null = null
  let nextPlayTime = 0
  let queuedPcmBytes = 0
  let pcmSources: AudioBufferSourceNode[] = []
  let opusChunks: ArrayBuffer[] = []
  let audioElement: HTMLAudioElement | null = null
  let currentObjectUrl: string | null = null

  function emitError(code: string, message: string, details?: unknown) {
    logger.warn(message, details)
    onError?.(details === undefined ? { code, message } : { code, message, details })
  }

  async function ensureAudioContext() {
    if (audioContext) {
      if (audioContext.state === 'suspended') {
        await audioContext.resume()
      }
      return audioContext
    }

    const AudioContextCtor = getAudioContextConstructor()
    if (!AudioContextCtor) {
      emitError('AUDIO_CONTEXT_UNAVAILABLE', 'Web Audio API is unavailable')
      return null
    }

    audioContext = new AudioContextCtor()
    if (audioContext.state === 'suspended') {
      await audioContext.resume()
    }
    nextPlayTime = audioContext.currentTime
    return audioContext
  }

  function disconnectPcmSource(source: AudioBufferSourceNode) {
    try {
      source.disconnect()
    } catch {
      // Source may have already been disconnected.
    }
  }

  function stopOpusAudio() {
    if (audioElement) {
      audioElement.pause()
      audioElement.currentTime = 0
      audioElement.onended = null
      audioElement.onerror = null
      audioElement = null
    }

    if (currentObjectUrl) {
      URL.revokeObjectURL(currentObjectUrl)
      currentObjectUrl = null
    }
  }

  function start(audio: CloudVoiceAudioMetadata) {
    stop()

    if (!isValidAudioMetadata(audio)) {
      emitError('INVALID_AUDIO_METADATA', 'Invalid CloudVoice audio metadata', audio)
      return
    }

    const isSupportedPcm = audio.format === CloudVoiceAudioFormat.PCM16
    const isSupportedOpus = audio.format === CloudVoiceAudioFormat.Opus && audio.container === CloudVoiceAudioContainer.WebM
    if (!isSupportedPcm && !isSupportedOpus) {
      emitError('UNSUPPORTED_AUDIO_FORMAT', `Unsupported CloudVoice audio format: ${audio.format}`)
      return
    }

    if (isSupportedOpus && !supportsWebmOpus()) {
      emitError('UNSUPPORTED_AUDIO_FORMAT', 'WebM Opus audio playback is unsupported')
      return
    }

    activeAudio.value = audio
  }

  async function push(data: ArrayBuffer) {
    const audio = activeAudio.value
    if (!audio) {
      return
    }

    if (audio.format === CloudVoiceAudioFormat.PCM16) {
      await pushPcm(data, audio)
      return
    }

    if (audio.format === CloudVoiceAudioFormat.Opus && audio.container === CloudVoiceAudioContainer.WebM) {
      opusChunks.push(data.slice(0))
      return
    }

    emitError('UNSUPPORTED_AUDIO_FORMAT', `Unsupported CloudVoice audio format: ${audio.format}`)
  }

  async function pushPcm(data: ArrayBuffer, audio: CloudVoiceAudioMetadata) {
    if (data.byteLength % 2 !== 0) {
      emitError('INVALID_PCM_CHUNK', 'Invalid CloudVoice PCM chunk byte length', { bytes: data.byteLength })
      return
    }

    if (queuedPcmBytes + data.byteLength > maxQueuedPcmBytes) {
      emitError('PCM_QUEUE_OVERFLOW', 'CloudVoice PCM queue overflow, dropping audio chunk', { bytes: data.byteLength })
      return
    }

    const context = await ensureAudioContext()
    if (!context) {
      return
    }

    const pcm = toFloat32Pcm(data)
    const frameCount = Math.floor(pcm.length / audio.channels)
    const buffer = context.createBuffer(audio.channels, frameCount, audio.sample_rate)
    for (let channel = 0; channel < audio.channels; channel += 1) {
      const channelData = buffer.getChannelData(channel)
      for (let i = 0; i < channelData.length; i += 1) {
        channelData[i] = pcm[i * audio.channels + channel] ?? 0
      }
    }

    const source = context.createBufferSource()
    source.buffer = buffer
    source.connect(context.destination)

    const startAt = Math.max(nextPlayTime, context.currentTime)
    source.start(startAt)
    pcmSources.push(source)
    queuedPcmBytes += data.byteLength
    nextPlayTime = startAt + buffer.duration

    if (!isPlaying.value) {
      isPlaying.value = true
      onPlayStart?.()
    }

    source.onended = () => {
      disconnectPcmSource(source)
      queuedPcmBytes = Math.max(queuedPcmBytes - data.byteLength, 0)
      pcmSources = pcmSources.filter(item => item !== source)
      if (pcmSources.length === 0 && activeAudio.value?.format === CloudVoiceAudioFormat.PCM16) {
        isPlaying.value = false
        onPlayEnd?.()
      }
    }
  }

  async function finish() {
    const audio = activeAudio.value
    if (audio?.format === CloudVoiceAudioFormat.Opus && audio.container === CloudVoiceAudioContainer.WebM && opusChunks.length > 0) {
      if (!supportsWebmOpus()) {
        emitError('UNSUPPORTED_AUDIO_FORMAT', 'WebM Opus audio playback is unsupported')
        stop()
        return
      }

      stopOpusAudio()
      const blob = new Blob(opusChunks, { type: 'audio/webm; codecs=opus' })
      currentObjectUrl = URL.createObjectURL(blob)
      audioElement = new Audio(currentObjectUrl)
      audioElement.onended = () => {
        isPlaying.value = false
        onPlayEnd?.()
        stopOpusAudio()
      }
      audioElement.onerror = error => {
        isPlaying.value = false
        emitError('OPUS_PLAYBACK_ERROR', 'CloudVoice Opus playback failed', error)
        stopOpusAudio()
      }
      isPlaying.value = true
      onPlayStart?.()
      try {
        await audioElement.play()
      } catch (error) {
        isPlaying.value = false
        activeAudio.value = null
        opusChunks = []
        emitError('OPUS_PLAYBACK_ERROR', 'CloudVoice Opus playback failed', error)
        stopOpusAudio()
        return
      }
    }

    opusChunks = []
    activeAudio.value = null
  }

  function stop() {
    for (const source of pcmSources) {
      try {
        source.stop()
      } catch {
        // Source may have already ended.
      }
      disconnectPcmSource(source)
    }
    pcmSources = []
    queuedPcmBytes = 0
    nextPlayTime = 0
    opusChunks = []
    stopOpusAudio()

    if (audioContext) {
      audioContext.close().catch(error => logger.warn('Failed to close CloudVoice AudioContext', error))
      audioContext = null
    }

    activeAudio.value = null
    isPlaying.value = false
  }

  return {
    isPlaying,
    activeAudio,
    start,
    push,
    finish,
    stop,
  }
}
