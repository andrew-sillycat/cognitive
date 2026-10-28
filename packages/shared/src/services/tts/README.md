# TTS (Text-to-Speech) 服务

## 概述

基于火山引擎 TTS API 的文字转语音服务,支持多种语音人和音频格式。

## 功能特性

- ✅ 支持多种语音人 (中文/英文)
- ✅ 支持多种音频格式 (MP3/WAV/PCM)
- ✅ 语速、音量、音调可调
- ✅ 自动播放控制
- ✅ 完善的错误处理
- ✅ 基于火山引擎 TTS API

## 快速开始

### 基础用法

```typescript
import { TTS } from '@dintal/shared'

// 创建 TTS 播放器
const { play, stop, isPlaying } = TTS.useTTSPlayer({
  onError: (error) => {
    console.error('TTS error:', error)
  },
  onPlayStart: () => {
    console.log('播放开始')
  },
  onPlayEnd: () => {
    console.log('播放结束')
  }
})

// 播放文本
await play({
  text: '你好,这是火山引擎的语音合成测试',
  voiceType: TTS.VoiceTypeEnum.ZH_FEMALE_CANCAN,
  audioFormat: TTS.AudioFormatEnum.MP3
})
```

### 在 Vue 组件中使用

```vue
<script setup lang="ts">
import { TTS } from '@dintal/shared'
import { showToast } from 'vant'

const { play, stop, isPlaying, isLoading } = TTS.useTTSPlayer({
  onError: (error) => {
    showToast({ message: error.message, type: 'fail' })
  }
})

async function handlePlay() {
  await play({
    text: '你好,欢迎使用数智员工',
    voiceType: TTS.VoiceTypeEnum.ZH_FEMALE_CANCAN
  })
}
</script>

<template>
  <div>
    <van-button @click="handlePlay" :loading="isLoading">
      {{ isPlaying ? '播放中...' : '播放语音' }}
    </van-button>
    <van-button v-if="isPlaying" @click="stop">停止</van-button>
  </div>
</template>
```

## API 文档

### `useTTSPlayer(options)`

创建 TTS 播放器实例。

#### 参数 `TTSPlayerOptions`

| 参数 | 类型 | 说明 |
|------|------|------|
| `onError` | `(error: TTSError) => void` | 错误回调 |
| `onPlayStart` | `() => void` | 播放开始回调 |
| `onPlayEnd` | `() => void` | 播放结束回调 |
| `onPause` | `() => void` | 播放暂停回调 |
| `onResume` | `() => void` | 播放恢复回调 |

#### 返回值

| 属性/方法 | 类型 | 说明 |
|----------|------|------|
| `status` | `Ref<TTSPlayStatus>` | 播放状态 |
| `isPlaying` | `Ref<boolean>` | 是否正在播放 |
| `isLoading` | `Ref<boolean>` | 是否正在加载 |
| `play(request)` | `(request: TTSSynthesizeRequest) => Promise<void>` | 播放文本 |
| `pause()` | `() => void` | 暂停播放 |
| `resume()` | `() => Promise<void>` | 恢复播放 |
| `stop()` | `() => void` | 停止播放 |

### `TTSSynthesizeRequest`

合成请求参数:

```typescript
interface TTSSynthesizeRequest {
  text: string              // 要合成的文本 (必填)
  voiceType?: VoiceType     // 语音人类型
  audioFormat?: AudioFormat // 音频格式
  speedRatio?: number       // 语速 0.5-2.0
  volumeRatio?: number      // 音量 0.5-2.0
  pitchRatio?: number       // 音调 0.5-2.0
}
```

### 语音人类型 `VoiceTypeEnum`

```typescript
export const VoiceTypeEnum = {
  // 中文
  ZH_FEMALE_CANCAN: 'zh_female_cancan_mars_bigtts',      // 灿灿 (推荐)
  ZH_MALE_QINGSE: 'zh_male_qingse_mars_bigtts',          // 清澈男声
  ZH_FEMALE_YANGGUANG: 'zh_female_yangguang_mars_bigtts', // 阳光女声

  // 英文
  EN_FEMALE_AMANDA: 'en_female_amanda_mars_bigtts',
  EN_MALE_ADAM: 'en_male_adam_mars_bigtts'
}
```

### 音频格式 `AudioFormatEnum`

```typescript
export const AudioFormatEnum = {
  MP3: 'mp3',         // MP3 格式 (推荐)
  WAV: 'wav',         // WAV 格式
  PCM: 'pcm',         // PCM 原始格式
  OGG_OPUS: 'ogg_opus' // OGG Opus 格式
}
```

### 播放状态 `TTSPlayStatus`

```typescript
type TTSPlayStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'error'
```

## 高级用法

### 自定义配置

```typescript
import { TTS } from '@dintal/shared'

// 创建自定义 TTS 服务
const customTTSService = TTS.createTTSService({
  apiBaseUrl: 'http://your-tts-server:3850',
  defaultVoiceType: TTS.VoiceTypeEnum.ZH_MALE_QINGSE,
  defaultAudioFormat: TTS.AudioFormatEnum.WAV,
  defaultSpeedRatio: 1.2,
  defaultVolumeRatio: 1.5
})

// 使用自定义服务
const audioBlob = await customTTSService.synthesize({
  text: '自定义配置的语音合成'
})
```

### 仅合成不播放

```typescript
import { TTS } from '@dintal/shared'

// 合成音频并获取 Blob
const audioBlob = await TTS.ttsService.synthesize({
  text: '你好',
  voiceType: TTS.VoiceTypeEnum.ZH_FEMALE_CANCAN
})

// 合成音频并获取 URL
const audioUrl = await TTS.ttsService.synthesizeToUrl({
  text: '你好'
})

// 手动播放
const audio = new Audio(audioUrl)
await audio.play()

// 记得释放 URL
URL.revokeObjectURL(audioUrl)
```

### 播放控制

```typescript
const { play, pause, resume, stop, isPlaying } = TTS.useTTSPlayer()

// 播放
await play({ text: '你好' })

// 暂停
if (isPlaying.value) {
  pause()
}

// 恢复
await resume()

// 停止
stop()
```

## 配置说明

### 后端服务配置

TTS 服务需要后端 API 支持,默认地址为 `http://localhost:3850/api/tts`。

如需修改,可以在创建服务时指定:

```typescript
const ttsService = TTS.createTTSService({
  apiBaseUrl: 'http://your-backend-url:port'
})
```

### 环境变量

可以通过环境变量配置 TTS API 地址:

```bash
# .env.dev
VITE_TTS_API_URL=http://localhost:3850
```

## 错误处理

### 错误类型

```typescript
interface TTSError {
  code: string      // 错误码
  message: string   // 错误消息
  details?: unknown // 错误详情
}
```

### 常见错误码

| 错误码 | 说明 | 处理建议 |
|--------|------|----------|
| `TTS_SYNTHESIS_ERROR` | 合成失败 | 检查文本内容和网络连接 |
| `TTS_PLAYBACK_ERROR` | 播放失败 | 检查音频格式和浏览器支持 |
| `TTS_PLAY_ERROR` | 播放错误 | 重试或使用其他音频格式 |
| `TTS_RESUME_ERROR` | 恢复播放失败 | 重新播放 |

### 错误处理示例

```typescript
const { play } = TTS.useTTSPlayer({
  onError: (error) => {
    switch (error.code) {
      case 'TTS_SYNTHESIS_ERROR':
        showToast('语音合成失败,请稍后重试')
        break
      case 'TTS_PLAYBACK_ERROR':
        showToast('音频播放失败')
        break
      default:
        showToast(error.message)
    }
  }
})
```

## 最佳实践

### 1. 文本长度控制

```typescript
const text = '很长的文本...'

// 短文本直接播放
if (text.length < 100) {
  await play({ text })
} else {
  // 长文本分段播放
  const chunks = splitText(text, 100)
  for (const chunk of chunks) {
    await play({ text: chunk })
  }
}
```

### 2. 错误重试

```typescript
async function playWithRetry(text: string, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    try {
      await play({ text })
      return
    } catch (error) {
      if (i === maxRetries - 1) throw error
      await new Promise(resolve => setTimeout(resolve, 1000 * (i + 1)))
    }
  }
}
```

### 3. 资源清理

```typescript
import { onUnmounted } from 'vue'

const { stop } = TTS.useTTSPlayer()

// 组件卸载时停止播放
onUnmounted(() => {
  stop()
})
```

## 依赖

- `@dintal/common`: `createLogger`
- `vue`: `ref`
- `../../http/instance`: `httpInstance`

## 相关文档

- [火山引擎 TTS 文档](https://www.volcengine.com/docs/6561)
- [Conversation Service](../conversation/README.md)
- [ASR Service](../asr/README.md)

## 许可证

MIT
