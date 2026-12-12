# ASR (语音识别) 服务

## 概述

ASR (Automatic Speech Recognition) 服务模块提供完整的实时语音识别功能，整合了音频录制、WebSocket 通信和识别结果处理。

## 核心功能

- ✅ **实时语音识别**: 基于 WebSocket 的流式语音识别
- ✅ **音频录制**: 集成 `useAudioRecorder` 实现跨平台录音
- ✅ **自动重连**: WebSocket 断线自动重连 (最多 5 次)
- ✅ **消息去重**: 基于 `payload_sequence` 的消息去重机制
- ✅ **时长限制**: 可配置最大录音时长 (默认 60 秒)
- ✅ **错误处理**: 完善的错误处理和状态管理
- ✅ **文本解析**: 自动解析 JSON 格式的识别结果

## 架构设计

```
useASRService (service.ts)
├── useAudioRecorder (@dintal/common)  // 音频录制
│   └── onAudioData → sendAudio()
└── useASRWebSocket (useASRWebSocket.ts)  // WebSocket 通信
    ├── useWebSocket (@dintal/common)  // 通用 WebSocket
    └── onMessage → 识别结果处理
```

## 快速开始

### 基础用法

```typescript
import { useASRService } from '@dintal/shared'
import { ref } from 'vue'

const inputText = ref('')

const asr = useASRService({
	// 最终识别结果回调
	onFinalResult: (text) => {
		inputText.value = text
		console.log('识别完成:', text)
	},

	// 部分识别结果回调 (实时显示)
	onPartialResult: (text) => {
		console.log('识别中:', text)
	},

	// 状态变化回调
	onStatusChange: (status) => {
		console.log('状态:', status)
	},

	// 错误回调
	onError: (error) => {
		console.error('错误:', error.message)
	}
})

// 开始录音识别
async function startRecording() {
	try {
		await asr.startRecording()
	} catch (error) {
		console.error('启动失败:', error)
	}
}

// 停止录音
function stopRecording() {
	asr.stopRecording()
}
```

### 完整示例 (Vue 组件)

```vue
<script setup lang="ts">
import { useASRService } from '@dintal/shared'
import { ref } from 'vue'
import { showToast } from 'vant'

const inputText = ref('')
const isRecording = ref(false)

const asr = useASRService({
	maxRecordingDuration: 60000, // 60 秒
	onFinalResult: (text) => {
		inputText.value = text
		showToast({ message: '识别完成', type: 'success' })
	},
	onPartialResult: (text) => {
		// 实时显示部分结果
		inputText.value = text
	},
	onError: (error) => {
		showToast({ message: error.message, type: 'fail' })
	}
})

async function toggleRecording() {
	if (asr.isRecording.value) {
		asr.stopRecording()
	} else {
		try {
			await asr.startRecording()
		} catch (error) {
			console.error('启动录音失败:', error)
		}
	}
}
</script>

<template>
	<div class="asr-demo">
		<van-field
			v-model="inputText"
			type="textarea"
			placeholder="点击麦克风开始语音输入"
			readonly
		/>
		<van-button
			type="primary"
			:loading="asr.isRecording.value"
			@click="toggleRecording"
		>
			{{ asr.isRecording.value ? '停止录音' : '开始录音' }}
		</van-button>
		<div class="status">
			状态: {{ asr.status.value }}
		</div>
	</div>
</template>
```

## API 文档

### `useASRService(options)`

创建 ASR 服务实例。

#### 参数 `UseASRServiceOptions`

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `wsUrl` | `string` | `VITE_WS_URL + '/asr-server/ws'` | WebSocket URL |
| `sampleRate` | `number` | `16000` | 音频采样率 (Hz) |
| `bufferSize` | `number` | `4096` | 音频缓冲区大小 |
| `autoConnect` | `boolean` | `false` | 是否自动连接 WebSocket |
| `maxRecordingDuration` | `number` | `60000` | 最大录音时长 (毫秒) |
| `onPartialResult` | `(text: string) => void` | - | 部分识别结果回调 |
| `onFinalResult` | `(text: string) => void` | - | 最终识别结果回调 |
| `onStatusChange` | `(status: RecordingStatus) => void` | - | 状态变化回调 |
| `onError` | `(error: ASRError) => void` | - | 错误回调 |

#### 返回值

| 属性/方法 | 类型 | 说明 |
|----------|------|------|
| `status` | `Ref<RecordingStatus>` | 当前状态 |
| `isRecording` | `Ref<boolean>` | 是否正在录音 |
| `isConnected` | `Ref<boolean>` | WebSocket 是否已连接 |
| `isConnecting` | `Ref<boolean>` | WebSocket 是否连接中 |
| `recognizedText` | `Ref<string>` | 最终识别文本 |
| `partialText` | `Ref<string>` | 部分识别文本 |
| `startRecording()` | `() => Promise<void>` | 开始录音识别 |
| `stopRecording()` | `() => Promise<void>` | 停止录音 |
| `clearText()` | `() => void` | 清空识别文本 |
| `disconnect()` | `() => Promise<void>` | 断开连接 |
| `reset()` | `() => void` | 重置状态 |

### `useASRWebSocket(options)`

创建 ASR WebSocket 实例 (底层 API，通常不直接使用)。

#### 参数 `ASRWebSocketOptions`

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `wsUrl` | `string` | `VITE_WS_URL + '/asr-server/ws'` | WebSocket URL |
| `autoConnect` | `boolean` | `false` | 是否自动连接 |
| `autoReconnect` | `boolean` | `true` | 是否启用自动重连 |
| `reconnectDelay` | `number` | `2000` | 重连延迟 (毫秒) |
| `onMessage` | `(data: ASRResponse) => void` | - | 消息接收回调 |
| `onOpen` | `() => void` | - | 连接成功回调 |
| `onClose` | `() => void` | - | 断开连接回调 |
| `onError` | `(error: ASRError) => void` | - | 错误回调 |

## 类型定义

### `RecordingStatus`

录音状态枚举：

```typescript
type RecordingStatus =
	| 'idle'        // 空闲
	| 'connecting'  // WebSocket 连接中
	| 'connected'   // WebSocket 已连接
	| 'recording'   // 录音中
	| 'processing'  // 处理中
	| 'error'       // 错误
```

### `ASRError`

错误对象：

```typescript
interface ASRError {
	code: string      // 错误码
	message: string   // 错误消息
	details?: any     // 错误详情
}
```

### `ASRResponse`

WebSocket 响应数据：

```typescript
interface ASRResponse {
	text?: string              // 识别的文本
	payload_sequence?: number  // 负载序列号
	is_last_package?: boolean  // 是否为最后一个包
	error?: string             // 错误信息
}
```

## 工作流程

### 1. 录音识别流程

```
用户点击开始
    ↓
startRecording()
    ↓
断开旧连接 → 建立新 WebSocket 连接
    ↓
等待连接成功 (status: connecting → connected)
    ↓
开始录音 (status: recording)
    ↓
实时发送音频数据 → WebSocket
    ↓
接收识别结果 (status: processing)
    ├── 部分结果 → onPartialResult
    └── 最终结果 (is_last_package: true) → onFinalResult
    ↓
用户点击停止 / 达到时长限制
    ↓
stopRecording()
    ↓
停止录音 → 断开 WebSocket (status: idle)
```

### 2. 消息去重机制

```typescript
// 基于 payload_sequence 去重
const seenSequences = new Set<number>()

if (seenSequences.has(data.payload_sequence)) {
	return // 跳过重复消息
}
seenSequences.add(data.payload_sequence)
```

### 3. 文本解析逻辑

```typescript
// 自动解析 JSON 格式的识别结果
function parseText(rawText: string): string {
	if (rawText.startsWith('{') || rawText.startsWith('[')) {
		try {
			const parsed = JSON.parse(rawText)
			if (parsed && typeof parsed === 'object' && 'text' in parsed) {
				return parsed.text || ''
			}
		} catch {
			// 解析失败，返回原始文本
		}
	}
	return rawText
}
```

## 错误处理

### 常见错误码

| 错误码 | 说明 | 处理建议 |
|--------|------|----------|
| `WS_ERROR` | WebSocket 连接错误 | 检查网络连接和服务器状态 |
| `WS_CLOSED_WHILE_RECORDING` | 录音时 WebSocket 断开 | 自动停止录音，提示用户重试 |
| `MAX_RECONNECT_ATTEMPTS` | 超过最大重连次数 (5 次) | 提示用户检查网络或稍后重试 |
| `MAX_DURATION_REACHED` | 达到最大录音时长 | 自动停止录音，提示用户 |
| `START_RECORDING_ERROR` | 启动录音失败 | 检查麦克风权限 |
| `ASR_ERROR` | 服务器返回错误 | 显示服务器错误消息 |

### 错误处理示例

```typescript
const asr = useASRService({
	onError: (error) => {
		switch (error.code) {
			case 'MAX_RECONNECT_ATTEMPTS':
				showToast('网络连接失败，请检查网络后重试')
				break
			case 'MAX_DURATION_REACHED':
				showToast('录音时长已达上限')
				break
			case 'WS_CLOSED_WHILE_RECORDING':
				showToast('连接断开，请重新录音')
				break
			default:
				showToast(error.message)
		}
	}
})
```

## 配置说明

### 环境变量

在 `.env.*` 文件中配置 WebSocket URL：

```bash
# .env.dev
VITE_WS_URL=ws://localhost:8080

# .env.sit
VITE_WS_URL=wss://sit.example.com

# .env.prod
VITE_WS_URL=wss://api.example.com
```

### 音频参数

```typescript
const asr = useASRService({
	sampleRate: 16000,   // 采样率 (Hz)
	bufferSize: 4096,    // 缓冲区大小
	maxRecordingDuration: 60000  // 最大时长 (ms)
})
```

**推荐配置**:
- 采样率: `16000 Hz` (标准语音识别)
- 缓冲区: `4096` (平衡延迟和性能)
- 最大时长: `60000 ms` (1 分钟)

## 最佳实践

### 1. 每次录音重新建立连接

```typescript
// ✅ 正确: 每次录音都重新连接 (确保服务器会话状态正确)
async function startRecording() {
	asrWs.disconnect()  // 断开旧连接
	asrWs.connect()     // 建立新连接
	await asrWs.waitForConnection()
	await recorder.start()
}
```

### 2. 防止重复录音

```typescript
// ✅ 正确: 检查录音状态
async function startRecording() {
	if (asr.isRecording.value) {
		console.warn('Already recording')
		return
	}
	await asr.startRecording()
}
```

### 3. 组件卸载时清理资源

```typescript
// ✅ 自动清理 (useASRService 内部已实现)
onUnmounted(async () => {
	if (recorder.isRecording.value) {
		await recorder.stop()
	}
	clearRecordingTimer()
	asrWs.disconnect()
})
```

### 4. 文本长度限制

```typescript
// ✅ 内置保护 (最大 10000 字符)
const MAX_TEXT_LENGTH = 10000

if (text.length > MAX_TEXT_LENGTH) {
	text = text.substring(0, MAX_TEXT_LENGTH)
}
```

## 性能优化

### 1. 消息去重

- 基于 `payload_sequence` 去重
- Set 大小限制 (最多 1000 个)
- 自动清理旧序列号

### 2. 音频数据验证

```typescript
// 验证数据有效性
if (!audioData || audioData.byteLength === 0) {
	return false
}

// 限制单次发送大小 (1MB)
if (audioData.byteLength > 1024 * 1024) {
	return false
}
```

### 3. 自动重连限制

- 最大重连次数: 5 次
- 重连延迟: 2 秒
- 防止无限重连

## 故障排查

### 问题 1: WebSocket 连接失败

**原因**:
- `VITE_WS_URL` 未配置
- 服务器未启动
- 网络问题

**解决**:
```bash
# 检查环境变量
echo $VITE_WS_URL

# 测试 WebSocket 连接
wscat -c ws://localhost:8080/asr-server/ws
```

### 问题 2: 无法录音

**原因**:
- 麦克风权限未授予
- 浏览器不支持 MediaRecorder
- HTTPS 要求 (生产环境)

**解决**:
```typescript
// 检查麦克风权限
navigator.mediaDevices.getUserMedia({ audio: true })
	.then(() => console.log('麦克风权限已授予'))
	.catch((error) => console.error('麦克风权限被拒绝:', error))
```

### 问题 3: 识别结果为空

**原因**:
- 音频数据未发送
- 服务器未返回结果
- 消息被去重过滤

**解决**:
```typescript
// 启用调试日志
import { createLogger } from '@dintal/common'
const logger = createLogger('ASRService')
logger.setLevel('debug')
```

## 依赖

- `@dintal/common`: `useAudioRecorder`, `useWebSocket`, `createLogger`
- `vue`: `ref`, `onUnmounted`, `nextTick`

## 相关文档

- [useAudioRecorder 文档](../../common/src/composables/useAudioRecorder/README.md)
- [useWebSocket 文档](../../common/src/composables/useWebSocket/README.md)
- [平台适配器指南](../../../docs/guides/PLATFORM_ADAPTER_GUIDE.md)

## 许可证

MIT
