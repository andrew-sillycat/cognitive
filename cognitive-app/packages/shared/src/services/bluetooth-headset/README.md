# 蓝牙耳机服务 (Bluetooth Headset Service)

蓝牙耳机服务模块，封装 `bluetooth-headset` Capacitor 插件，提供业务层 API 和状态管理。

## 功能特性

- ✅ **蓝牙权限管理** - 自动请求和检查蓝牙权限
- ✅ **设备连接监听** - 实时监听蓝牙耳机连接/断开事件
- ✅ **按钮事件处理** - 监听蓝牙耳机按钮按下事件
- ✅ **录音文件管理** - PCM 转 WAV、本地存储、懒加载
- ✅ **Pinia 状态管理** - 响应式状态同步
- ✅ **单例模式** - 全局唯一服务实例
- ✅ **平台检测** - 仅在 Capacitor 平台可用

## 架构设计

```
bluetooth-headset/
├── service.ts       # 核心服务类 (单例)
├── store.ts         # Pinia Store (状态管理 + 录音功能)
├── types.ts         # TypeScript 类型定义
├── constants.ts     # 常量定义 (事件名、错误消息)
└── index.ts         # 统一导出
```

## 快速开始

### 1. 基础使用 (Service)

```typescript
import { bluetoothHeadsetService } from '@dintal/shared'

// 初始化服务 (自动请求权限)
await bluetoothHeadsetService.initialize()

// 开始监听蓝牙耳机事件
await bluetoothHeadsetService.startListening()

// 注册事件回调
bluetoothHeadsetService.onConnected((event) => {
	console.log('设备已连接:', event.device)
})

bluetoothHeadsetService.onDisconnected((event) => {
	console.log('设备已断开:', event.device)
})

bluetoothHeadsetService.onButtonPressed((event) => {
	console.log('按钮按下:', event.eventType)
})

// 获取已连接设备
const devices = bluetoothHeadsetService.getCurrentDevices()

// 销毁服务
await bluetoothHeadsetService.destroy()
```

### 2. 使用 Pinia Store (推荐)

```vue
<script setup lang="ts">
import { useBluetoothHeadsetStore } from '@dintal/shared'
import { onMounted } from 'vue'

const bluetoothStore = useBluetoothHeadsetStore()

onMounted(async () => {
	// 检查平台支持
	if (!bluetoothStore.isBluetoothHeadsetAvailable) {
		console.warn('当前平台不支持蓝牙耳机功能')
		return
	}

	// 初始化服务
	await bluetoothStore.initialize()

	// 开始监听
	await bluetoothStore.startListening()

	// 注册按钮事件
	bluetoothStore.onButtonPressed((event) => {
		console.log('按钮事件:', event)
	})
})
</script>

<template>
	<div>
		<p>服务状态: {{ bluetoothStore.status }}</p>
		<p>已连接设备: {{ bluetoothStore.connectedDeviceCount }}</p>
		<ul>
			<li v-for="device in bluetoothStore.connectedDevices" :key="device.address">
				{{ device.name }} ({{ device.address }})
			</li>
		</ul>
	</div>
</template>
```

## 核心 API

### BluetoothHeadsetService (服务类)

#### 初始化与权限

```typescript
// 初始化服务 (自动请求权限)
await bluetoothHeadsetService.initialize()

// 检查权限状态
const status = await bluetoothHeadsetService.checkPermissions()
// { bluetoothConnect: 'granted', bluetoothScan: 'granted' }

// 手动请求权限
const result = await bluetoothHeadsetService.requestPermissions()
```

#### 监听管理

```typescript
// 开始监听 (自动注册事件监听器)
await bluetoothHeadsetService.startListening()

// 获取服务状态
const status = bluetoothHeadsetService.getStatus()
// 'IDLE' | 'INITIALIZING' | 'LISTENING' | 'STOPPED' | 'ERROR'

// 获取已连接设备
const devices = bluetoothHeadsetService.getCurrentDevices()
```

#### 事件回调

```typescript
// 连接事件
bluetoothHeadsetService.onConnected((event: HeadsetConnectionEvent) => {
	console.log('设备已连接:', event.device)
	// event.device: { name: string, address: string }
})

// 断开事件
bluetoothHeadsetService.onDisconnected((event: HeadsetConnectionEvent) => {
	console.log('设备已断开:', event.device)
})

// 按钮事件
bluetoothHeadsetService.onButtonPressed((event: HeadsetButtonEvent) => {
	console.log('按钮按下:', event.eventType)
	// event.eventType: 'SINGLE_CLICK' | 'DOUBLE_CLICK' | 'LONG_PRESS'
})
```

#### 销毁服务

```typescript
// 停止监听、移除事件监听器、重置状态
await bluetoothHeadsetService.destroy()
```

### useBluetoothHeadsetStore (Pinia Store)

#### State

```typescript
interface State {
	// 服务状态
	status: BluetoothHeadsetServiceStatus
	// 已连接设备列表
	connectedDevices: BluetoothHeadsetDevice[]
	// 权限是否已授予
	permissionGranted: boolean
	// 录音文件缓存列表
	recordingFileList: RecordingFileCache[]
}
```

#### Getters

```typescript
// 蓝牙耳机功能是否可用 (检查平台和插件)
bluetoothStore.isBluetoothHeadsetAvailable // boolean

// 是否正在监听
bluetoothStore.isListening // boolean

// 是否有已连接设备
bluetoothStore.hasConnectedDevices // boolean

// 已连接设备数量
bluetoothStore.connectedDeviceCount // number
```

#### Actions

```typescript
// 初始化服务
await bluetoothStore.initialize()

// 开始监听
await bluetoothStore.startListening()

// 注册按钮事件回调
bluetoothStore.onButtonPressed((event) => {
	console.log('按钮事件:', event)
})

// 销毁服务
await bluetoothStore.destroy()
```

## 录音功能

### 保存录音

```typescript
import { useBluetoothHeadsetStore } from '@dintal/shared'

const bluetoothStore = useBluetoothHeadsetStore()

// PCM 数据 (Int16Array)
const pcmData = new Int16Array([...])

// 保存录音 (自动转 WAV + 本地存储)
const fileCache = await bluetoothStore.saveRecording(
	pcmData,
	16000, // 采样率 (默认 16000)
	'my-recording' // 文件名 (可选,默认使用时间戳)
)

console.log('录音已保存:', fileCache)
// {
//   fileName: 'my-recording',
//   blob: Blob,
//   blobUrl: 'blob:...',
//   localPath: 'record/my-recording.wav' (仅 Capacitor)
// }
```

### 获取录音

```typescript
// 懒加载录音文件 (优先内存缓存 → 本地文件)
const fileCache = await bluetoothStore.getRecordingFile('my-recording')

// 播放录音
const audio = new Audio(fileCache.blobUrl)
audio.play()
```

### 删除录音

```typescript
// 删除录音 (释放 Blob URL + 删除本地文件)
await bluetoothStore.deleteRecordingFile('my-recording')
```

### 初始化本地缓存

```typescript
// 从本地 record/ 目录加载已录制的文件列表 (仅 Capacitor)
await bluetoothStore.initializeLocalCache()

// 查看缓存列表
console.log(bluetoothStore.recordingFileList)
```

## 类型定义

### BluetoothHeadsetDevice

```typescript
interface BluetoothHeadsetDevice {
	name: string // 设备名称
	address: string // 设备地址 (MAC)
}
```

### HeadsetConnectionEvent

```typescript
interface HeadsetConnectionEvent {
	device: BluetoothHeadsetDevice
}
```

### HeadsetButtonEvent

```typescript
interface HeadsetButtonEvent {
	eventType: HeadsetButtonEventType
}

enum HeadsetButtonEventType {
	SINGLE_CLICK = 'SINGLE_CLICK',
	DOUBLE_CLICK = 'DOUBLE_CLICK',
	LONG_PRESS = 'LONG_PRESS'
}
```

### BluetoothHeadsetServiceStatus

```typescript
enum BluetoothHeadsetServiceStatus {
	IDLE = 'IDLE', // 未初始化
	INITIALIZING = 'INITIALIZING', // 正在初始化
	LISTENING = 'LISTENING', // 监听中
	STOPPED = 'STOPPED', // 已停止
	ERROR = 'ERROR' // 错误
}
```

### RecordingFileCache

```typescript
interface RecordingFileCache {
	fileName: string // 文件名 (不含扩展名)
	blob: Blob | null // Blob 对象 (懒加载)
	blobUrl: string // Blob URL (用于播放)
	localPath?: string // 本地文件路径 (仅 Capacitor)
	fileInfo?: {
		size: number // 文件大小 (字节)
		mtime: number // 修改时间 (毫秒时间戳)
		uri: string // 文件 URI
	}
}
```

## 常量

### 事件名称

```typescript
export const BluetoothHeadsetEvents = {
	CONNECTED: 'headsetConnected',
	DISCONNECTED: 'headsetDisconnected',
	BUTTON_PRESSED: 'headsetButtonPressed'
} as const
```

### 错误消息

```typescript
export const ErrorMessages = {
	PERMISSION_DENIED: '蓝牙权限被拒绝',
	NOT_SUPPORTED: '当前平台不支持蓝牙耳机功能',
	ALREADY_LISTENING: '已经在监听中',
	NOT_LISTENING: '未开始监听',
	INITIALIZATION_FAILED: '初始化失败',
	START_LISTENING_FAILED: '开始监听失败',
	STOP_LISTENING_FAILED: '停止监听失败'
} as const
```

## 完整示例

### 蓝牙耳机录音页面

```vue
<script setup lang="ts">
import { useBluetoothHeadsetStore, HeadsetButtonEventType } from '@dintal/shared'
import { createLogger } from '@dintal/common'
import { onMounted, onUnmounted } from 'vue'

const logger = createLogger('BluetoothRecording')
const bluetoothStore = useBluetoothHeadsetStore()

// 录音状态
let isRecording = false
let pcmBuffer: number[] = []

onMounted(async () => {
	// 检查平台支持
	if (!bluetoothStore.isBluetoothHeadsetAvailable) {
		logger.warn('当前平台不支持蓝牙耳机功能')
		return
	}

	try {
		// 初始化服务
		await bluetoothStore.initialize()

		// 初始化本地缓存
		await bluetoothStore.initializeLocalCache()

		// 开始监听
		await bluetoothStore.startListening()

		// 注册按钮事件
		bluetoothStore.onButtonPressed((event) => {
			if (event.eventType === HeadsetButtonEventType.SINGLE_CLICK) {
				handleRecordToggle()
			}
		})

		logger.info('蓝牙耳机服务初始化成功')
	} catch (error) {
		logger.error('初始化失败:', error)
	}
})

onUnmounted(async () => {
	// 清理资源
	await bluetoothStore.destroy()
})

// 切换录音状态
function handleRecordToggle() {
	if (isRecording) {
		stopRecording()
	} else {
		startRecording()
	}
}

// 开始录音
function startRecording() {
	isRecording = true
	pcmBuffer = []
	logger.info('开始录音')
}

// 停止录音
async function stopRecording() {
	isRecording = false
	logger.info('停止录音')

	// 转换为 Int16Array
	const pcmData = new Int16Array(pcmBuffer)

	// 保存录音
	try {
		const fileCache = await bluetoothStore.saveRecording(pcmData, 16000)
		logger.info('录音已保存:', fileCache.fileName)
	} catch (error) {
		logger.error('保存录音失败:', error)
	}

	pcmBuffer = []
}

// 播放录音
async function playRecording(fileName: string) {
	try {
		const fileCache = await bluetoothStore.getRecordingFile(fileName)
		const audio = new Audio(fileCache.blobUrl)
		await audio.play()
	} catch (error) {
		logger.error('播放录音失败:', error)
	}
}

// 删除录音
async function deleteRecording(fileName: string) {
	try {
		await bluetoothStore.deleteRecordingFile(fileName)
		logger.info('录音已删除:', fileName)
	} catch (error) {
		logger.error('删除录音失败:', error)
	}
}
</script>

<template>
	<div>
		<h2>蓝牙耳机录音</h2>

		<!-- 服务状态 -->
		<div>
			<p>服务状态: {{ bluetoothStore.status }}</p>
			<p>已连接设备: {{ bluetoothStore.connectedDeviceCount }}</p>
		</div>

		<!-- 已连接设备列表 -->
		<ul>
			<li v-for="device in bluetoothStore.connectedDevices" :key="device.address">
				{{ device.name }} ({{ device.address }})
			</li>
		</ul>

		<!-- 录音文件列表 -->
		<h3>录音文件</h3>
		<ul>
			<li v-for="file in bluetoothStore.recordingFileList" :key="file.fileName">
				{{ file.fileName }}
				<button @click="playRecording(file.fileName)">播放</button>
				<button @click="deleteRecording(file.fileName)">删除</button>
			</li>
		</ul>
	</div>
</template>
```

## 注意事项

### 平台限制

- ✅ **Capacitor (Android)** - 完整支持
- ❌ **Web / Electron** - 不支持 (插件不可用)

### 权限要求

Android 需要以下权限 (已在插件中配置):

- `BLUETOOTH_CONNECT` - 连接蓝牙设备
- `BLUETOOTH_SCAN` - 扫描蓝牙设备

### 最佳实践

1. **平台检测**: 使用前检查 `isBluetoothHeadsetAvailable`
2. **错误处理**: 所有异步方法都应使用 try-catch
3. **资源清理**: 组件卸载时调用 `destroy()`
4. **懒加载**: 录音文件使用懒加载,避免内存占用
5. **单例模式**: Service 使用单例,避免重复初始化

## 依赖

- `bluetooth-headset` - Capacitor 蓝牙耳机插件
- `@dintal/common` - 日志工具
- `@dintal/platform` - 平台适配器 (文件系统)
- `pinia` - 状态管理
- `@capacitor/core` - Capacitor 核心
- `@capacitor/filesystem` - 文件系统插件

## 相关文档

- [bluetooth-headset 插件文档](../../../../../../apps/mobile/plugins/bluetooth-headset/)
- [平台适配器指南](../../../../../platform/README.md)
- [文件系统适配器](../../../../../platform/src/adapters/filesystem.ts)
