# X Note 录音笔服务

X Note 录音笔 BLE (蓝牙低功耗) 服务模块，提供完整的录音笔设备管理、文件操作和录音控制功能。

## 📦 模块结构

```
xnote/
├── index.ts              # 模块导出
├── constants.ts          # 常量定义 (BLE UUID、命令码、枚举)
├── types.ts              # TypeScript 类型定义
├── protocol.ts           # 协议层 (数据包构建/解析、CRC16-IBM)
├── service.ts            # 服务层 (BLE 通信、命令封装)
├── store.ts              # Pinia Store (状态管理)
└── events.ts             # 事件总线 (基于 VueUse EventBus)
```

## 🚀 快速开始

### 1. 初始化 BLE

```typescript
import { useXNoteStore } from '@dintal/shared'

const xnoteStore = useXNoteStore()

// 初始化 BLE 并检查启用状态
await xnoteStore.ensureEnabled()
```

### 2. 扫描设备

```typescript
// 开始扫描 (10秒超时)
await xnoteStore.startScan(10000)

// 获取扫描结果
const devices = xnoteStore.scannedDevices
```

### 3. 连接设备

```typescript
// 选择设备并连接 (自动绑定)
const device = devices[0]
const bindCode = '13800138000' // 手机号或用户唯一识别码

await xnoteStore.connect(device, bindCode)

// 检查连接状态
if (xnoteStore.isConnected) {
	console.log('设备已连接', xnoteStore.deviceInfo)
}
```

### 4. 快速重连

```typescript
// 重连上次连接的设备 (无需扫描)
const success = await xnoteStore.quickReconnect(bindCode)
```

## 📡 核心功能

### 设备管理

#### 获取设备信息

```typescript
// 获取完整设备信息 (51字节)
await xnoteStore.fetchDeviceInfo()

const info = xnoteStore.deviceInfo
console.log('序列号:', xnoteStore.serialNumber)
console.log('电池电量:', xnoteStore.batteryLevel, '%')
console.log('存储空间:', xnoteStore.freeSpaceGB, 'GB /', xnoteStore.totalSpaceGB, 'GB')
console.log('录音状态:', info.recordingStatus)
```

#### 解绑设备

```typescript
// 解绑设备 (可选删除设备上的文件)
await xnoteStore.unbindDevice(true) // true = 删除文件
```

#### 格式化设备

```typescript
// 格式化设备 (删除所有文件)
await xnoteStore.formatDevice()
```

### 文件管理

#### 获取文件列表

```typescript
// 获取设备上的所有录音文件
await xnoteStore.fetchFileList()

const files = xnoteStore.fileList
files.forEach(file => {
	console.log('文件名:', file.name)
	console.log('时间:', file.formattedTime)
	console.log('大小:', file.sizeKB, 'KB')
	console.log('类型:', file.recordingType) // 0x00=通话, 0x01=笔记
})
```

#### 下载文件

```typescript
// 下载文件到内存 (自动缓存)
const { blob, blobUrl } = await xnoteStore.downloadFile(fileName)

// 使用 Blob URL 播放音频
const audio = new Audio(blobUrl)
audio.play()

// 查看下载进度
console.log('下载进度:', xnoteStore.downloadPercent, '%')
```

**缓存机制**:
- **Web 平台**: 文件下载后保存在内存中 (Blob)
- **Capacitor 平台**: 文件自动保存到本地 `xnote/` 目录，下次加载直接从本地读取

#### 停止下载

```typescript
// 中止正在进行的下载
await xnoteStore.stopDownload()
```

#### 删除文件

```typescript
// 删除设备上的文件 (同时删除本地缓存)
await xnoteStore.deleteFile(fileName)
```

### 录音控制

#### 开始/停止录音

```typescript
import { xnoteService } from '@dintal/shared'

// 开始录音
await xnoteService.startRecording()

// 停止录音
await xnoteService.stopRecording()

// 暂停录音
await xnoteService.pauseRecording()

// 恢复录音
await xnoteService.resumeRecording()
```

#### 监听录音事件

```typescript
import { XNoteEvents, xnoteEventBus } from '@dintal/shared'

// 监听录音开始
xnoteEventBus.on(XNoteEvents.RecordingStart, notification => {
	console.log('录音开始:', notification.fileName)
})

// 监听录音停止
xnoteEventBus.on(XNoteEvents.RecordingStop, notification => {
	console.log('录音停止:', notification.fileName)
	console.log('文件大小:', notification.fileSize, 'bytes')
	console.log('需要同步:', notification.needSync)
})
```

#### 实时录音流

```typescript
// 订阅实时录音数据 (MP3 格式)
await xnoteStore.subscribeRealtimeData((data: Uint8Array) => {
	console.log('实时录音数据:', data.length, 'bytes')
	// 处理 MP3 数据流
})

// 取消订阅
await xnoteStore.unsubscribeRealtimeData()
```

### 设备设置

#### USB 支持

```typescript
// 启用/禁用 USB 支持
await xnoteStore.setUSBSupport(true)
```

#### 分段录音时长

```typescript
import { SegmentDurationEnum } from '@dintal/shared'

// 设置分段录音时长
await xnoteStore.setSegmentDuration(SegmentDurationEnum.Hour1) // 1小时
// 可选值: Minutes30 (30分钟), Hour1 (1小时), Hours2 (2小时), Hours3 (3小时)
```

#### 降噪级别

```typescript
// 设置降噪级别 (0-16, 0表示关闭)
await xnoteStore.setNoiseReduction(8)
```

#### 屏幕常亮

```typescript
// 启用/禁用屏幕常亮
await xnoteStore.setScreenAlwaysOn(true)
```

## 🎯 事件系统

### 可用事件

```typescript
import { XNoteEvents, xnoteEventBus } from '@dintal/shared'

// 设备断开连接
xnoteEventBus.on(XNoteEvents.Disconnect, (deviceId: string) => {
	console.log('设备断开:', deviceId)
})

// 录音开始
xnoteEventBus.on(XNoteEvents.RecordingStart, notification => {
	console.log('录音开始:', notification)
})

// 录音停止
xnoteEventBus.on(XNoteEvents.RecordingStop, notification => {
	console.log('录音停止:', notification)
})

// 录音暂停
xnoteEventBus.on(XNoteEvents.RecordingPause, notification => {
	console.log('录音暂停:', notification)
})

// 录音恢复
xnoteEventBus.on(XNoteEvents.RecordingResume, notification => {
	console.log('录音恢复:', notification)
})

// 设备状态变化
xnoteEventBus.on(XNoteEvents.DeviceStatusChange, notification => {
	console.log('设备状态变化:', notification)
})

// 声控状态变化
xnoteEventBus.on(XNoteEvents.VoiceControlStatus, notification => {
	console.log('声控状态:', notification)
})

// RSSI 信号强度变化
xnoteEventBus.on(XNoteEvents.RssiChange, ({ rssi, isWeak }) => {
	console.log('信号强度:', rssi, 'dBm', isWeak ? '(弱)' : '')
})

// 实时录音数据
xnoteEventBus.on(XNoteEvents.RealtimeData, (data: Uint8Array) => {
	console.log('实时数据:', data.length, 'bytes')
})

// 文件下载进度
xnoteEventBus.on(XNoteEvents.DownloadProgress, progress => {
	console.log('下载进度:', progress.percentage, '%')
})

// 文件下载完成
xnoteEventBus.on(XNoteEvents.DownloadComplete, ({ blob, fileName }) => {
	console.log('下载完成:', fileName, blob.size, 'bytes')
})

// 文件下载中止
xnoteEventBus.on(XNoteEvents.DownloadAborted, ({ fileName, reason }) => {
	console.log('下载中止:', fileName, reason)
})
```

### 事件监听器管理

```typescript
// 监听一次 (触发后自动移除)
xnoteEventBus.once(XNoteEvents.RecordingStop, notification => {
	console.log('录音停止 (仅触发一次)')
})

// 移除特定事件的所有监听器
xnoteEventBus.off(XNoteEvents.RecordingStart)

// 移除所有事件的所有监听器
xnoteEventBus.reset()
```

## 🔧 高级用法

### 直接使用 Service 层

```typescript
import { xnoteService } from '@dintal/shared'

// 初始化 BLE
await xnoteService.initialize()

// 扫描设备
await xnoteService.scanDevices(10000, device => {
	console.log('发现设备:', device)
})

// 连接并绑定
await xnoteService.connectAndBind(deviceId, bindCode)

// 获取设备信息
const serial = await xnoteService.getSerial()
const info = await xnoteService.getDeviceInfo()

// 获取文件列表
const files = await xnoteService.getFileList()

// 下载文件
await xnoteService.downloadFile({ fileName })

// 断开连接
await xnoteService.disconnect()
```

### 使用协议层

```typescript
import { XNoteProtocol, CommandEnum } from '@dintal/shared'

// 构建命令数据包
const packet = XNoteProtocol.buildCommand(CommandEnum.GetSerial)

// 解析响应数据
const { command, payload } = XNoteProtocol.extractPacket(responseData)

// 验证数据包
XNoteProtocol.validatePacket(responseData)

// CRC16-IBM 校验
const crc = XNoteProtocol.crc16IBM(data)
```

## 📊 Store 状态

### 连接状态

```typescript
const xnoteStore = useXNoteStore()

// BLE 初始化状态
xnoteStore.bleInitialized // boolean
xnoteStore.bleEnabled // boolean

// 连接状态
xnoteStore.connectionStatus // 'disconnected' | 'connecting' | 'connected'
xnoteStore.isConnected // boolean (getter)
xnoteStore.isConnecting // boolean (getter)
xnoteStore.connectedDevice // BleDevice | null

// USB 连接状态
xnoteStore.isUsbConnected // boolean
```

### 设备信息

```typescript
// 设备信息
xnoteStore.deviceInfo // DeviceInfo | null
xnoteStore.serialNumber // string

// 电池信息
xnoteStore.batteryLevel // number (0-100)

// 存储信息
xnoteStore.totalSpaceGB // number (GB)
xnoteStore.freeSpaceGB // number (GB)
xnoteStore.storageUsagePercent // number (0-100)
```

### 文件管理

```typescript
// 文件列表
xnoteStore.fileList // RecordFile[]
xnoteStore.fileListLoading // boolean

// 文件缓存
xnoteStore.fileBlobList // FileBlobCache[]

// 下载状态
xnoteStore.downloadProgress // DownloadProgress | null
xnoteStore.downloadPercent // number (0-100, getter)
xnoteStore.isDownloading // boolean (getter)
```

### 录音状态

```typescript
// 录音状态
xnoteStore.isRecording // boolean
xnoteStore.currentRecording // RecordingStartNotification | null

// 实时录音
xnoteStore.realtimeDataEnabled // boolean
```

## 🛡️ 错误处理

### 错误类型

```typescript
import { XNoteError, XNoteErrorType } from '@dintal/shared'

try {
	await xnoteStore.connect(device, bindCode)
} catch (error) {
	if (error instanceof XNoteError) {
		console.error('错误类型:', error.type)
		console.error('错误消息:', error.message)
		console.error('本地化消息:', error.localizedMessage)
	}
}
```

### 可用错误类型

- `BLE_NOT_INITIALIZED` - BLE 未初始化
- `BLE_NOT_ENABLED_IOS` - BLE 未启用 (iOS)
- `BLE_NOT_ENABLED_WEB` - BLE 未启用 (Web)
- `DEVICE_NOT_CONNECTED` - 设备未连接
- `DEVICE_ALREADY_BOUND` - 设备已被他人绑定
- `BIND_FAILED` - 绑定失败
- `BIND_TIMEOUT` - 绑定超时
- `COMMAND_FAILED` - 命令执行失败
- `INVALID_PACKET` - 数据包无效
- `CRC_MISMATCH` - CRC 校验失败
- `FILE_NOT_FOUND` - 文件不存在
- `DOWNLOAD_FAILED` - 下载失败
- `DELETE_FAILED` - 删除失败
- `FORMAT_FAILED` - 格式化失败
- `FACTORY_RESET_FAILED` - 恢复出厂设置失败
- `INVALID_PARAMETER` - 参数无效
- `QUICK_RECONNECT_FAILED` - 快速重连失败
- `UNKNOWN_ERROR` - 未知错误

## 🔌 平台支持

### Web 平台

- 需要浏览器支持 Web Bluetooth API
- 文件缓存在内存中 (Blob)
- 不支持 `requestEnable()` (需手动在系统设置中启用蓝牙)

### Capacitor 平台 (iOS/Android)

- 使用 `@capacitor-community/bluetooth-le` 插件
- 文件自动保存到本地 `xnote/` 目录
- Android 支持 `requestEnable()` 自动请求启用蓝牙
- iOS 需手动在系统设置中启用蓝牙

## 📝 协议说明

### BLE 服务和特征 UUID

```typescript
// 主服务
BLE_SERVICE = '0000f4f0-0000-1000-8000-00805f9b34fb'

// 特征
CHAR_WRITE = '0000f4f1-0000-1000-8000-00805f9b34fb' // 发送指令
CHAR_NOTIFY = '0000f4f2-0000-1000-8000-00805f9b34fb' // 接收响应
CHAR_REALTIME = '0000f4f3-0000-1000-8000-00805f9b34fb' // 实时录音流
CHAR_OFFLINE = '0000f4f4-0000-1000-8000-00805f9b34fb' // 历史文件流

// 电池服务 (标准 BLE 服务)
BATTERY_SERVICE = '0000180f-0000-1000-8000-00805f9b34fb'
BATTERY_LEVEL = '00002a19-0000-1000-8000-00805f9b34fb'
```

### 数据包格式

```
[协议头2B][版本1B][命令1B][数据长度1B][数据载荷NB][CRC16-IBM 2B]
```

- **协议头**: `0xE1E3` (小端序)
- **版本**: `0x01`
- **CRC16-IBM**: 多项式 `0xA001`, 初始值 `0x0000`

### 命令码

详见 `constants.ts` 中的 `CommandEnum`，包含 30+ 个命令。

## 🔍 调试

### 启用日志

```typescript
// 在 .env.* 文件中配置
VITE_LOG_ENABLED=true
VITE_LOG_LEVEL=debug
```

### 查看日志

```typescript
import { createLogger } from '@dintal/common'

const logger = createLogger('MyComponent')
logger.debug('调试信息')
logger.info('业务流程')
logger.warn('警告')
logger.error('错误', error)
```

## 📚 相关文档

- **协议文档**: `docs/analysis/xnote-protocol.md`
- **平台适配器**: `packages/platform/README.md`
- **事件总线**: 基于 [VueUse EventBus](https://vueuse.org/core/useEventBus/)

## ⚠️ 注意事项

1. **绑定超时**: 连接后必须在 5 秒内完成绑定，否则设备主动断开
2. **命令串行**: BLE 命令必须串行执行，避免响应混乱
3. **文件名格式**: 文件名为时间戳格式 `YYYYMMDDHHmmss` (14字节)
4. **降噪范围**: 降噪等级 0-16，0 表示关闭
5. **连接优先级**: 下载文件时自动设置为高优先级 (Android)，完成后恢复平衡模式
6. **本地缓存**: Capacitor 平台文件自动保存到 `xnote/` 目录，断开连接后仍可访问

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！
