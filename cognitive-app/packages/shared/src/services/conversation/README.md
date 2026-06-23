# Conversation Service

AI 对话流程服务 - 提供完整的对话管理、SSE 流式接收、Canvas 画布渲染等功能。

## 目录

- [核心功能](#核心功能)
- [架构设计](#架构设计)
- [快速开始](#快速开始)
- [API 文档](#api-文档)
- [事件系统](#事件系统)
- [Canvas 画布](#canvas-画布)
- [最佳实践](#最佳实践)

## 核心功能

### 1. 对话管理
- ✅ 创建/切换会话
- ✅ 发送消息 (文本 + 多媒体文件)
- ✅ 加载历史记录
- ✅ 停止响应

### 2. SSE 流式接收
- ✅ 实时接收 AI 响应
- ✅ 支持 30+ 种消息类型
- ✅ 自动重连和错误处理
- ✅ Canvas 流式更新 (HTML/Text/PPT)

### 3. 文件上传
- ✅ 支持图片、文档、音频、视频、Excel
- ✅ 上传进度跟踪
- ✅ 取消上传
- ✅ 自动类型识别

### 4. Canvas 画布
- ✅ 流式渲染 (HTML/Text/PPT)
- ✅ iframe 通信桥接
- ✅ 多画布同时流式输出
- ✅ CanvasCard 资源注入

### 5. 工具调用
- ✅ 工具开始/完成事件
- ✅ 工具参数和输出展示
- ✅ 自动匹配和合并

## 架构设计

### 分层架构

```
┌─────────────────────────────────────────────────────────┐
│                    UI Components                         │
│              (ConversationArea, CanvasArea)              │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│                   Pinia Stores                           │
│  (useConversationStore, useEmployeeStore, usePreviewStore)│
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│                   EventBus (VueUse)                      │
│         (conversationEventBus - 类型安全事件系统)         │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│              ConversationService (单例)                  │
│    (API 调用、SSE 流式接收、Canvas 流式累积)              │
└─────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────┐
│                   API Client                             │
│         (OpenAPI 自动生成 - 333 Schema)                  │
└─────────────────────────────────────────────────────────┘
```

### 核心模块

#### 1. Service 层 (`service.ts`)
- **职责**: 原子化 API 调用、SSE 流式接收、Canvas 流式累积
- **特点**: 单例模式、无状态、通过 EventBus 发送事件
- **方法**:
  - `createConversation()` - 创建会话
  - `sendMessage()` - 发送消息
  - `loadConversationHistory()` - 加载历史
  - `stopSSEStream()` - 停止响应

#### 2. Store 层 (`stores/conversation.ts`)
- **职责**: 状态管理、消息列表、文件上传、扩展配置
- **特点**: 监听 EventBus 自动更新、智能消息合并
- **核心状态**:
  - `messages` - 原始消息列表
  - `messagesWithMergedTexts` - 合并后消息列表 (用于渲染)
  - `uploadingFiles` - 文件上传队列
  - `extendConfig` - 扩展配置 (联网搜索、深度思考等)

#### 3. EventBus (`events.ts`)
- **职责**: 类型安全的事件系统
- **特点**: 基于 VueUse EventBus、完整 TypeScript 支持
- **核心事件**:
  - `ConversationCreated` - 会话创建
  - `StreamStart` - 流开始
  - `SegmentReceived` - 收到消息段落
  - `StreamEnd` - 流结束
  - `CanvasStreamUpdate` - Canvas 流式更新

#### 4. Utils 工具层
- `message-parser.ts` - 消息解析和合并
- `segment-handlers.ts` - Segment 处理策略模式
- `iframe-bridge.ts` - iframe 通信桥接
- `canvas-card-resource-injector.ts` - CanvasCard 资源注入
- `html-processor.ts` - HTML 处理和 CDN 替换

## 快速开始

### 1. 初始化 Store

```typescript
import { useConversationStore, useEmployeeStore } from '@dintal/shared'

// 在对话页面 onMounted 时初始化
const conversationStore = useConversationStore()
const employeeStore = useEmployeeStore()

onMounted(() => {
  // 初始化 EventBus 监听器
  conversationStore.initEventListeners()

  // 设置员工 ID
  employeeStore.setEmployeeId('employee-123')
})

onBeforeUnmount(() => {
  // 清理监听器
  conversationStore.cleanupEventListeners()
})
```

### 2. 发送消息

```typescript
// 发送文本消息
await conversationStore.sendMessage('你好，请帮我分析这份数据')

// 发送消息 + 自定义配置
await conversationStore.sendMessage('搜索最新新闻', {
  internet_status: true,  // 启用联网搜索
  deepSearch: true        // 启用深度搜索
})
```

### 3. 上传文件

```typescript
// 添加文件到上传队列
await conversationStore.addUploadingFile(file)

// 文件上传完成后，发送消息会自动包含文件
await conversationStore.sendMessage('请分析这张图片')
```

### 4. 切换会话

```typescript
// 创建新会话
conversationStore.newConversation()

// 切换到已有会话
await conversationStore.switchToConversation('conversation-id-123')
```

### 5. 停止响应

```typescript
await conversationStore.stopResponse()
```

## API 文档

### ConversationStore

#### State

| 属性 | 类型 | 说明 |
|------|------|------|
| `conversationId` | `string` | 当前会话 ID |
| `messages` | `Message[]` | 原始消息列表 |
| `messagesWithMergedTexts` | `Message[]` | 合并后消息列表 (用于渲染) |
| `isLoadingHistory` | `boolean` | 是否正在加载历史 |
| `isSending` | `boolean` | 是否正在发送消息 |
| `isStreaming` | `boolean` | 是否正在接收流式响应 |
| `uploadingFiles` | `UploadingFile[]` | 文件上传队列 |
| `extendConfig` | `SendMessageExtendConfig` | 扩展配置 |

#### Getters

| 属性 | 类型 | 说明 |
|------|------|------|
| `hasMessages` | `boolean` | 是否有消息 |
| `lastMessage` | `Message \| null` | 最后一条消息 (原始) |
| `lastMergedMessage` | `Message \| null` | 最后一条消息 (合并后) |
| `canSendMessage` | `boolean` | 是否可以发送消息 |
| `canvasMessages` | `Message[]` | Canvas 消息列表 |
| `hasCanvasMessages` | `boolean` | 是否有 Canvas 消息 |

#### Actions

##### 会话管理

```typescript
// 创建新会话
newConversation(): void

// 切换到已有会话
switchToConversation(conversationId: string): Promise<void>

// 加载历史记录
loadHistory(): Promise<void>

// 取消历史加载
cancelLoadHistory(): void
```

##### 消息发送

```typescript
// 发送消息
sendMessage(
  text: string,
  customExtend?: Partial<SendMessageExtendConfig>
): Promise<void>

// 停止响应
stopResponse(): Promise<void>
```

##### 文件上传

```typescript
// 添加文件并开始上传
addUploadingFile(file: File): Promise<void>

// 删除/取消上传文件
removeUploadingFile(fileId: string): void

// 清空已上传文件
clearUploadedFiles(): void

// 取消所有正在上传的文件
cancelAllUploadingFiles(): void
```

##### 扩展配置

```typescript
// 更新扩展配置
updateExtendConfig(config: Partial<SendMessageExtendConfig>): void

// 重置扩展配置
resetExtendConfig(): void
```

##### EventBus 管理

```typescript
// 初始化监听器 (onMounted 时调用)
initEventListeners(): void

// 清理监听器 (onBeforeUnmount 时调用)
cleanupEventListeners(): void
```

### ConversationService

#### 方法

```typescript
// 创建会话
createConversation(
  employeeId: string,
  name?: string
): Promise<CreateConversationResponse>

// 发送消息
sendMessage(request: SendMessageRequest): Promise<SendMessageResponse>

// 加载历史记录
loadConversationHistory(conversationId: string): Promise<any>

// 停止 SSE 流
stopSSEStream(): Promise<void>

// 清空会话状态
clearConversation(): void
```

## 事件系统

### 事件列表

| 事件名 | 载荷类型 | 说明 |
|--------|----------|------|
| `ConversationCreated` | `{ conversation }` | 会话创建成功 |
| `StreamStart` | `{ turnId }` | 流式传输开始 |
| `SegmentReceived` | `{ segment }` | 收到消息段落 |
| `StreamEnd` | `void` | 流式传输结束 |
| `StreamError` | `{ error }` | 流式传输错误 |
| `CanvasStreamUpdate` | `{ segmentType, generation_id, delta_content, ... }` | Canvas 流式更新 |
| `CanvasTextStart` | `void` | Canvas Text 开始 |
| `CanvasTextEnd` | `void` | Canvas Text 结束 |
| `CanvasHtmlStart` | `void` | Canvas HTML 开始 |
| `CanvasHtmlEnd` | `void` | Canvas HTML 结束 |
| `CanvasPptStart` | `void` | Canvas PPT 开始 |
| `CanvasPptEnd` | `void` | Canvas PPT 结束 |

### 使用示例

```typescript
import { conversationEventBus, ConversationEvents } from '@dintal/shared'

// 监听事件
const off = conversationEventBus.on(
  ConversationEvents.SegmentReceived,
  ({ segment }) => {
    console.log('收到消息段落:', segment)
  }
)

// 监听一次
conversationEventBus.once(ConversationEvents.StreamEnd, () => {
  console.log('流式传输结束')
})

// 移除监听器
off()

// 移除所有监听器
conversationEventBus.reset()
```

## Canvas 画布

### Canvas 消息类型

- `out-file-show` - 文件展示
- `out-iframe` - iframe 嵌入
- `out-canvas-html` - Canvas HTML (流式)
- `out-canvas-text` - Canvas Text (流式)
- `out-canvas-ppt` - Canvas PPT (流式)
- `out-canvas-card` - Canvas Card (资源注入)

### 流式更新流程

```
1. Service 收到 out-canvas-html segment
   ↓
2. Service 初始化累积器 (按 generation_id)
   ↓
3. Service 收到 out-canvas-html-update
   ↓
4. Service 累积 delta_content
   ↓
5. Service 发送 CanvasStreamUpdate 事件
   ↓
6. Store 监听事件，更新消息列表
   ↓
7. UI 组件接收流式内容
   ↓
8. iframe 渲染内容
```

### Composables

#### useIframeBridge

iframe 通信桥接 Hook

```typescript
import { useIframeBridge } from '@dintal/shared'

const iframeRef = ref<HTMLIFrameElement | null>(null)
const iframeUrl = ref('https://example.com')

const {
  isReady,
  sendStreamContent,
  sendStreamContentComplete,
  setReady
} = useIframeBridge(iframeRef, iframeUrl)

// 发送流式内容
sendStreamContent('<p>Hello</p>')

// 发送完成信号
sendStreamContentComplete()

// 手动设置就绪 (用于不支持 iframe-ready 消息的应用)
setReady()
```

#### useCanvasStreamable

Canvas 流式更新 Hook

```typescript
import { useCanvasStreamable } from '@dintal/shared'

const iframeRef = ref(null)

const exposedMethods = useCanvasStreamable({
  customId: props.customId,
  iframeRef
})

// 暴露给父组件
defineExpose(exposedMethods)
```

### Components

#### UniversalIframe

通用 iframe 组件 (支持流式更新)

```vue
<template>
  <UniversalIframe
    :iframe-url="url"
    :enable-stream="true"
    @ready="handleReady"
  />
</template>

<script setup lang="ts">
import { UniversalIframe } from '@dintal/shared'

const handleReady = () => {
  console.log('iframe ready')
}
</script>
```

#### SrcdocIframe

srcdoc iframe 组件 (用于 HTML 内容)

```vue
<template>
  <SrcdocIframe
    :html-content="htmlContent"
    :enable-stream="true"
  />
</template>

<script setup lang="ts">
import { SrcdocIframe } from '@dintal/shared'

const htmlContent = ref('<h1>Hello</h1>')
</script>
```

## 最佳实践

### 1. 消息类型判断

使用枚举常量,避免硬编码字符串:

```typescript
import { MessageOutputTypeEnum } from '@dintal/shared'

// ✅ 正确
if (segment.type === MessageOutputTypeEnum.Texts) {
  // ...
}

// ❌ 错误
if (segment.type === 'out-texts') {
  // ...
}
```

### 2. EventBus 生命周期管理

在组件挂载时初始化,卸载时清理:

```typescript
onMounted(() => {
  conversationStore.initEventListeners()
})

onBeforeUnmount(() => {
  conversationStore.cleanupEventListeners()
})
```

### 3. 文件上传错误处理

```typescript
try {
  await conversationStore.addUploadingFile(file)
} catch (error) {
  console.error('文件上传失败:', error)
  // 显示错误提示
}
```

### 4. Canvas 流式更新性能优化

使用 RAF 节流,避免高频重复解析:

```typescript
// Store 内部已实现 RAF 节流
// 无需手动优化
```

### 5. 多 Canvas 同时流式输出

Service 使用 Map 结构按 `generation_id` 分别累积:

```typescript
// Service 内部实现
private canvasAccumulators: Map<string, {
  content: string
  summary: string
  content_index: string
  url: string
}> = new Map()
```

### 6. CanvasCard 资源注入

使用 `canvasCardResourceInjector` 注入资源:

```typescript
import { canvasCardResourceInjector } from '@dintal/shared'

const { html, config } = await canvasCardResourceInjector.injectResources({
  canvas_id: 'canvas-123',
  manifest: { ... },
  resources: [ ... ],
  asset_locations: [ ... ]
})
```

### 7. 日志规范

使用 `createLogger` 创建模块日志:

```typescript
import { createLogger } from '@dintal/common'

const logger = createLogger('MyModule')

logger.info('操作成功', { data })
logger.error('操作失败', error)
```

## 类型定义

### Message

```typescript
interface Message {
  id: string
  segments: MessageSegment[]
  role: MessageRole
  createdAt: Date
  isStreaming?: boolean
}
```

### MessageSegment

```typescript
interface MessageSegment {
  type: MessageType
  role: MessageRole
  content: string
  timestamp?: string
  metadata?: Record<string, unknown>
  turnId?: string
}
```

### SendMessageExtendConfig

```typescript
interface SendMessageExtendConfig {
  canvas_container_height?: number
  canvas_container_width?: number
  authCode?: string | null
  internet_status?: boolean
  deepSearch?: boolean
  docId?: string
  isUserMemory?: boolean
  isAgentMemory?: boolean
  isEpisodicMemory?: boolean
  disablePlan?: boolean
}
```

### UploadingFile

```typescript
interface UploadingFile {
  id: string
  file: File
  name: string
  size: number
  type: MessageInputType
  location: string
  localPath?: string
  progress: number
  status: 'uploading' | 'success' | 'error'
  error?: string
  cancelToken?: AbortController
}
```

## 常见问题

### 1. 为什么消息列表有两个 (messages 和 messagesWithMergedTexts)?

- `messages`: 原始消息列表,保留所有 segment
- `messagesWithMergedTexts`: 合并后消息列表,连续的文本 segment 会被合并,用于 UI 渲染

### 2. 如何判断是否可以发送消息?

使用 `canSendMessage` getter:

```typescript
if (conversationStore.canSendMessage) {
  await conversationStore.sendMessage('Hello')
}
```

### 3. 如何获取 Canvas 消息列表?

使用 `canvasMessages` getter:

```typescript
const canvasMessages = conversationStore.canvasMessages
```

### 4. 如何处理 SSE 连接错误?

监听 `StreamError` 事件:

```typescript
conversationEventBus.on(ConversationEvents.StreamError, ({ error }) => {
  console.error('SSE 错误:', error)
  // 显示错误提示
})
```

### 5. 如何实现自定义 Segment 处理?

扩展 `segment-handlers.ts` 中的策略模式:

```typescript
// 1. 在 SegmentHandlerRegistry 中注册新处理器
registry.register(MessageOutputTypeEnum.CustomType, {
  handleIncremental: (segment, context) => {
    // 处理流式更新
  },
  handleBatch: (segment) => {
    // 处理批量加载
    return segment
  }
})
```

## 相关文档

- [Platform Adapter Guide](../../../docs/guides/PLATFORM_ADAPTER_GUIDE.md)
- [API Generation Summary](../../../docs/api/GENERATION_SUMMARY.md)
- [Dependency Management](../../../docs/guides/DEPENDENCY_MANAGEMENT.md)

## 许可证

内部项目,未开源。
