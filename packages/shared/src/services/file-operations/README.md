# File Operations Service

文件操作业务服务 - 提供统一的文件操作接口,根据文件来源类型分发到不同的处理器。

## 📦 功能概述

- **统一接口**: 提供统一的文件操作 API (下载/删除/重命名)
- **策略模式**: 根据 `file_source` 自动分发到对应的处理器
- **跨平台支持**: 基于 `@dintal/platform` 适配器,支持 Web/Desktop/Mobile
- **类型安全**: 完整的 TypeScript 类型定义

## 🏗️ 架构设计

```
file-operations/
├── index.ts                    # 主入口 - FileOperationHandler 类
├── types.ts                    # 类型定义 (OperationResult)
├── utils.ts                    # 工具函数 (URL 处理)
└── handlers/                   # 处理器目录
    ├── agent-reference.ts      # Agent Reference 文件处理
    ├── agent-content.ts        # Agent Content 文件处理
    └── user-upload.ts          # User Upload 文件处理
```

### 文件来源类型 (FileSource)

| 类型 | 说明 | 处理器 |
|------|------|--------|
| `AGENT_REFERENCE` | Agent 引用的文档 (tiptap/doc-editor) | `agent-reference.ts` |
| `AGENT_CONTENT` | Agent 生成的内容 | `agent-content.ts` |
| `USER_UPLOAD` | 用户上传的文件 | `user-upload.ts` |

## 📖 使用指南

### 基础用法

```typescript
import { FileOperationHandler } from '@dintal/shared/services/file-operations'
import type { WorkspaceFileItem } from '@dintal/shared/types/workspace'

// 下载文件
const result = await FileOperationHandler.downloadFile(fileItem)
if (result.success) {
  console.log('下载成功:', result.data)
} else {
  console.error('下载失败:', result.message)
}

// 删除单个文件
const deleteResult = await FileOperationHandler.deleteFile(fileItem)

// 批量删除文件
const batchResult = await FileOperationHandler.deleteFiles([file1, file2])

// 重命名文件
const renameResult = await FileOperationHandler.renameFile(fileItem, '新文件名.docx')
```

### 操作结果类型

```typescript
interface OperationResult<T = any> {
  success: boolean      // 是否成功
  message?: string      // 消息 (成功/失败原因)
  data?: T             // 返回数据
}
```

## 🔧 处理器详解

### 1. Agent Reference Handler

处理 Agent 引用的文档 (来自 tiptap 或 doc-editor)。

**特性**:
- 调用 `convertMarkdownString` API 将文档转换为 DOCX 格式
- 自动识别文档来源 (`event_type` 判断)
- 使用 `fileSystem.saveFile` 保存文件

**关键逻辑**:
```typescript
// 确定文档来源
const source = item.event_type === 'out-tiptap' ? 'tiptap' : 'doc-editor'

// 调用转换 API
const result = await convertMarkdownString(docId, {
  targetFormat: 'docx',
  source
})
```

### 2. Agent Content Handler

处理 Agent 生成的内容文件。

**特性**:
- 支持两种模式:
  - 有 `mime_type`: 直接下载文件内容
  - 无 `mime_type`: 转换为 DOCX 格式
- 使用 `downloadFileWithAuth` 处理带认证的下载
- 自动从 URL 生成 32 字符 ID

**关键逻辑**:
```typescript
if (item.mime_type) {
  // 直接下载
  await downloadFileWithAuth({ url: item.url, filename: item.name })
} else {
  // 转换为 DOCX
  const docId = generateIdFromUrl(item.url)
  await convertMarkdownString(docId, { targetFormat: 'docx', source: 'tiptap' })
}
```

### 3. User Upload Handler

处理用户上传的文件。

**特性**:
- 将 preview URL 转换为 download URL
- 处理跨域 URL (去除 base URL 前缀)
- 使用 `downloadFileWithAuth` 下载

**关键逻辑**:
```typescript
// 转换 URL
const downloadUrl = item.upload_location?.replace('preview', 'download')
const url = getCrossOriginUrl(downloadUrl)

// 下载文件
await downloadFileWithAuth({ url, filename: item.name })
```

## 🛠️ 工具函数

### `extractSessionIdFromUrl(url: string): string | null`

从 URL 中提取 session ID (倒数第二个路径段)。

```typescript
extractSessionIdFromUrl('/api/sessions/abc123/files/file.txt')
// 返回: 'abc123'
```

### `generateIdFromUrl(url: string): string`

从 URL 生成 32 字符的唯一 ID (使用哈希算法)。

```typescript
generateIdFromUrl('https://example.com/file.txt')
// 返回: 'a1b2c3d4...' (32 字符)
```

## 🔗 依赖关系

```typescript
// 内部依赖
import { createLogger } from '@dintal/common'
import { fileSystem } from '@dintal/platform'
import { convertMarkdownString } from '@dintal/shared/api/assets'
import { downloadFileWithAuth } from '@dintal/shared/utils/file-download'

// API 依赖
import {
  delete_file_space_api_static_workspace_files_delete_delete,
  rename_file_space_api_static_workspace_files_rename_post
} from '@dintal/shared/api/agent'
```

## 📝 API 参考

### FileOperationHandler 类

#### `downloadFile(item: WorkspaceFileItem): Promise<OperationResult>`

下载文件 (根据文件类型和来源自动选择处理器)。

**参数**:
- `item`: 文件项 (包含 `file_source`, `url`, `name` 等)

**返回**: 操作结果 (包含下载的文件 URI)

---

#### `deleteFile(item: WorkspaceFileItem): Promise<OperationResult>`

删除单个文件。

**参数**:
- `item`: 文件项

**返回**: 操作结果 (包含 `deleted_files`, `deleted_urls`)

---

#### `deleteFiles(items: WorkspaceFileItem[]): Promise<OperationResult>`

批量删除文件。

**参数**:
- `items`: 文件项数组

**返回**: 操作结果 (包含 `deleted_files`, `deleted_urls`, `failed_items`)

---

#### `renameFile(item: WorkspaceFileItem, newName: string): Promise<OperationResult>`

重命名文件。

**参数**:
- `item`: 文件项
- `newName`: 新的文件名

**返回**: 操作结果 (包含 `old_url`, `new_url`, `file_path`)

## 🎯 最佳实践

### 1. 错误处理

```typescript
const result = await FileOperationHandler.downloadFile(item)

if (!result.success) {
  // 显示错误消息
  showToast(result.message || '操作失败')
  logger.error('File operation failed:', result.message)
  return
}

// 处理成功结果
console.log('操作成功:', result.data)
```

### 2. 批量操作

```typescript
// 批量删除时检查失败项
const result = await FileOperationHandler.deleteFiles(selectedFiles)

if (result.data?.failed_items?.length > 0) {
  console.warn('部分文件删除失败:', result.data.failed_items)
}
```

### 3. 日志记录

所有处理器都使用 `createLogger` 记录操作日志:

```typescript
const logger = createLogger('FileOperationHandler')
logger.info('Downloading file:', { url, name })
logger.error('Download failed:', error)
```

## 🔍 参考资料

- **原始实现**: `de-training/src/utils/file-utils.ts`
- **平台适配器**: `@dintal/platform` - `docs/guides/PLATFORM_ADAPTER_GUIDE.md`
- **文件下载工具**: `@dintal/shared/utils/file-download`
- **API 文档**: `@dintal/shared/api/agent`, `@dintal/shared/api/assets`

## 📌 注意事项

1. **AGENT_REFERENCE 类型**: 需要提供 `reference_name` 参数
2. **URL 处理**: User Upload 文件需要将 preview URL 转换为 download URL
3. **认证**: 所有下载操作都通过 `downloadFileWithAuth` 自动处理认证
4. **跨平台**: 使用 `fileSystem.saveFile` 确保跨平台兼容性
5. **MIME 类型**: 从响应 headers 获取真实的 MIME 类型,避免硬编码
