/**
 * 音频处理工具类
 * 提供音频格式转换、采样率转换、PCM 编码等功能
 */

export class AudioProcessor {
  /**
   * 下采样音频缓冲区
   *
   * 注意: 当前使用简单的平均值法 (box filter)
   * 对于高质量需求,应使用 Lanczos 或 Sinc 插值算法
   * 此方法在高频部分可能产生混叠失真
   *
   * @param buffer 原始音频缓冲区
   * @param inSampleRate 输入采样率
   * @param outSampleRate 输出采样率
   * @returns 下采样后的缓冲区
   */
  static downsampleBuffer(
    buffer: Float32Array,
    inSampleRate: number,
    outSampleRate: number
  ): Float32Array {
    // 参数验证
    if (outSampleRate <= 0 || inSampleRate <= 0) {
      throw new Error('Sample rate must be positive')
    }

    if (outSampleRate > inSampleRate) {
      // 上采样不支持,直接返回原始数据
      console.warn('Upsampling is not supported, returning original buffer')
      return buffer
    }

    if (outSampleRate === inSampleRate) return buffer

    const ratio = inSampleRate / outSampleRate
    const newLength = Math.round(buffer.length / ratio)
    const result = new Float32Array(newLength)
    let offsetResult = 0
    let offsetBuffer = 0

    while (offsetResult < result.length) {
      const nextOffsetBuffer = Math.round((offsetResult + 1) * ratio)
      let accum = 0
      let count = 0

      for (let i = offsetBuffer; i < nextOffsetBuffer && i < buffer.length; i++) {
        accum += buffer[i] ?? 0
        count++
      }

      result[offsetResult] = count > 0 ? accum / count : 0
      offsetResult++
      offsetBuffer = nextOffsetBuffer
    }

    return result
  }

  /**
   * 将 Float32 音频数据转换为 16 位 PCM
   * @param float32Array Float32 音频数据
   * @returns Uint8Array PCM 数据
   */
  static floatTo16BitPCM(float32Array: Float32Array): Uint8Array {
    const buffer = new ArrayBuffer(float32Array.length * 2)
    const view = new DataView(buffer)
    let offset = 0

    for (let i = 0; i < float32Array.length; i++) {
      const s = Math.max(-1, Math.min(1, float32Array[i] ?? 0))
      view.setInt16(offset, s < 0 ? s * 0x8000 : s * 0x7fff, true)
      offset += 2
    }

    return new Uint8Array(buffer)
  }

  /**
   * 将 AudioBuffer 转换为 WAV 格式
   * @param audioBuffer Web Audio API 的 AudioBuffer
   * @returns WAV 格式的 ArrayBuffer
   */
  static audioBufferToWav(audioBuffer: AudioBuffer): ArrayBuffer {
    const numChannels = 1 // 单声道
    const sampleRate = audioBuffer.sampleRate
    const format = 1 // PCM
    const bitsPerSample = 16

    // 获取音频数据并转换为单声道
    let audioData: Float32Array
    if (audioBuffer.numberOfChannels === 1) {
      audioData = audioBuffer.getChannelData(0)
    } else {
      // 多声道混合为单声道 - 取所有声道的平均值
      const channelCount = audioBuffer.numberOfChannels
      const length = audioBuffer.length
      audioData = new Float32Array(length)

      for (let i = 0; i < length; i++) {
        let sum = 0
        for (let ch = 0; ch < channelCount; ch++) {
          sum += audioBuffer.getChannelData(ch)[i] ?? 0
        }
        audioData[i] = sum / channelCount
      }
    }

    // 转换为 16 位整数
    const samples = new Int16Array(audioData.length)
    for (let i = 0; i < audioData.length; i++) {
      const s = Math.max(-1, Math.min(1, audioData[i] ?? 0))
      samples[i] = s < 0 ? s * 0x8000 : s * 0x7fff
    }

    // 创建 WAV 文件
    const dataLength = samples.length * 2
    const buffer = new ArrayBuffer(44 + dataLength)
    const view = new DataView(buffer)

    // WAV 文件头
    const writeString = (offset: number, string: string) => {
      for (let i = 0; i < string.length; i++) {
        view.setUint8(offset + i, string.charCodeAt(i))
      }
    }

    writeString(0, 'RIFF')
    view.setUint32(4, 36 + dataLength, true)
    writeString(8, 'WAVE')
    writeString(12, 'fmt ')
    view.setUint32(16, 16, true) // fmt chunk size
    view.setUint16(20, format, true)
    view.setUint16(22, numChannels, true)
    view.setUint32(24, sampleRate, true)
    view.setUint32(28, (sampleRate * numChannels * bitsPerSample) / 8, true)
    view.setUint16(32, (numChannels * bitsPerSample) / 8, true)
    view.setUint16(34, bitsPerSample, true)
    writeString(36, 'data')
    view.setUint32(40, dataLength, true)

    // 写入音频数据
    const offset = 44
    for (let i = 0; i < samples.length; i++) {
      view.setInt16(offset + i * 2, samples[i] ?? 0, true)
    }

    return buffer
  }
}
