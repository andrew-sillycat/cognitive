# @dintal/platform

跨平台抽象层 - 提供统一的 API 接口,屏蔽 Web/Capacitor/Electron 底层实现差异。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖**: `@dintal/common`, Capacitor Core, axios, localforage, file-saver

## 🎯 设计理念

`@dintal/platform` 是整个项目的**平台抽象层**,目标是让业务代码完全不感知底层平台差异:

```typescript
// ✅ 统一的 API - 在所有平台都一样用
import { storage } from '@dintal/platform'
await storage.setItem('token', 'abc123')

// ❌ 不需要手动判断平台
if (isMobile) {
  await Preferences.set({ key: 'token', value: 'abc123' })
} else if (isElectron) {
  await electronAPI.storage.set('token', 'abc123')
} else {
  localStorage.setItem('token', 'abc123')
}
```

### 核心优势

1. **统一 API**: 一次编写,所有平台运行
2. **自动适配**: 运行时自动选择最佳实现
3. **类型安全**: 完整的 TypeScript 类型定义
4. **零心智负担**: 业务代码不需要关心平台差异

## 🏗️ 架构设计

### 平台检测

项目采用**双重检测机制**:

1. **构建目标 (Build Target)**: 编译时由环境变量 `VITE_BUILD_TARGET` 指定
   - `desktop`: Electron 桌面应用
   - `mobile`: Capacitor 移动应用
   - `web-pc`: Web PC 版本
   - `web-mobile`: Web 移动版本

2. **运行时环境 (Runtime)**: 运行时自动检测
   - `web`: 浏览器环境
   - `ios`: iOS 原生环境 (Capacitor)
   - `android`: Android 原生环境 (Capacitor)
   - `darwin`: macOS 桌面环境 (Electron)
   - `win32`: Windows 桌面环境 (Electron)
   - `linux`: Linux 桌面环境 (Electron)

### 适配器平台映射

内部将运行时环境映射为三种适配器平台:

- **Electron**: `darwin` / `win32` / `linux`
- **Capacitor**: `ios` / `android`
- **Web**: `web`

## ✨ 核心功能

### 1. 平台检测

#### `detectPlatform()`

检测当前平台信息 (构建目标 + 运行时环境)。

```typescript
import { detectPlatform } from '@dintal/platform'

const platform = detectPlatform()

console.log(platform.buildTarget)  // 'mobile'
console.log(platform.runtime)      // 'android'
console.log(platform.isNative)     // true
console.log(platform.isMobile)     // true
console.log(platform.isDesktop)    // false
console.log(platform.isWeb)        // false
```

#### `getPlatformInfo()` (推荐)

获取平台信息 (单例缓存版本,避免重复检测)。

```typescript
import { getPlatformInfo } from '@dintal/platform'

const info = getPlatformInfo()

if (info.isNative) {
  console.log('原生环境:', info.runtime)
}

if (info.isMobile) {
  console.log('移动端适配')
}
```

#### `getAdapterPlatform()`

获取适配器平台类型 (用于适配器工厂函数)。

```typescript
import { getAdapterPlatform } from '@dintal/platform'

const platform = getAdapterPlatform()
// 返回: 'electron' | 'capacitor' | 'web'
```

### 2. Storage 适配器 (普通数据存储)

用于存储**普通应用数据** (用户偏好、缓存、聊天记录等)。

#### 平台实现

- **Web/Capacitor**: `localforage` (IndexedDB → WebSQL → localStorage 降级)
- **Electron**: `electron-store` (通过 IPC,待实现)

#### 基本用法

```typescript
import { storage } from '@dintal/platform'

// 保存数据 (自动序列化)
await storage.setItem('userPrefs', { theme: 'dark', lang: 'zh-CN' })

// 读取数据 (自动反序列化)
const prefs = await storage.getItem<UserPrefs>('userPrefs')
console.log(prefs?.theme)  // 'dark'

// 删除数据
await storage.removeItem('userPrefs')

// 清空所有数据
await storage.clear()
```

#### 支持的数据类型

```typescript
// 字符串
await storage.setItem('name', 'Alice')

// 数字
await storage.setItem('age', 25)

// 布尔值
await storage.setItem('isActive', true)

// 对象
await storage.setItem('user', { id: 1, name: 'Alice' })

// 数组
await storage.setItem('tags', ['vue', 'typescript'])

// Date (会被序列化为字符串)
await storage.setItem('lastLogin', new Date())
```

### 3. Secure Storage 适配器 (安全存储)

用于存储**敏感数据** (Token、密码、密钥等),采用平台安全存储机制。

#### 平台实现

- **iOS**: Keychain (通过 `@capacitor-community/secure-storage`)
- **Android**: KeyStore (通过 `@capacitor-community/secure-storage`)
- **Web**: 浏览器加密存储 (使用 `crypto-js` AES 加密 + localStorage)
- **Electron**: Keytar (系统密钥链,待实现)

#### 基本用法

```typescript
import { secureStorage } from '@dintal/platform'

// 保存敏感数据
await secureStorage.setItem('accessToken', 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...')

// 读取敏感数据
const token = await secureStorage.getItem('accessToken')

// 删除敏感数据
await secureStorage.removeItem('accessToken')

// 清空所有敏感数据
await secureStorage.clear()
```

#### 安全特性

- **iOS/Android**: 硬件级加密,系统级保护
- **Web**: AES-256 加密,密钥存储在内存中
- **Electron**: 系统密钥链 (Keytar)

### 4. Blob Storage 适配器 (大文本/文件存储)

用于存储**大文本或文件内容** (聊天记录、Markdown 文档、图片 Base64 等)。

#### 平台实现

- **Web**: IndexedDB (通过 `localforage`)
- **Capacitor**: Filesystem API (本地文件系统)
- **Electron**: Node.js `fs` 模块 (通过 IPC,待实现)

#### 基本用法

```typescript
import { blobStorage } from '@dintal/platform'

// 保存大文本内容
const markdownContent = '# 标题\n这是一篇很长的文档...'
await blobStorage.setItem('article-001', markdownContent)

// 读取大文本内容
const content = await blobStorage.getItem('article-001')

// 保存 Blob 对象 (图片、文件等)
const blob = new Blob(['Hello World'], { type: 'text/plain' })
await blobStorage.setItem('file-001', blob)

// 读取 Blob 对象
const fileBlob = await blobStorage.getItem('file-001')

// 删除
await blobStorage.removeItem('article-001')

// 清空
await blobStorage.clear()
```

#### 使用场景

- 聊天记录存储 (大量文本)
- Markdown 文档编辑器
- 图片缓存 (Base64 或 Blob)
- 离线数据同步

### 5. FileSystem 适配器 (文件系统)

用于**文件保存、下载和管理**,提供跨平台的文件操作能力。

#### 平台实现

- **Web**: `file-saver` (浏览器下载,仅支持保存和下载)
- **Capacitor**: `@capacitor/filesystem` + `@capacitor/share` (完整文件系统操作)
- **Electron**: 降级到 Web 实现 (待实现 Node.js `fs` 模块)

#### 基本用法 (所有平台)

```typescript
import { fileSystem } from '@dintal/platform'

// 保存 Blob 文件
const blob = new Blob(['Hello World'], { type: 'text/plain' })
const result = await fileSystem.saveFile(blob, {
  filename: 'hello.txt'
})

if (result.success) {
  console.log('文件保存成功:', result.uri)
} else {
  console.error('保存失败:', result.error)
}

// 从 URL 下载文件
await fileSystem.downloadFromUrl('/api/files/document.pdf', 'document.pdf')

// 保存录音文件
const audioBlob = new Blob([audioData], { type: 'audio/wav' })
await fileSystem.saveFile(audioBlob, {
  filename: 'recording.wav',
  mimeType: 'audio/wav'
})
```

#### Capacitor 高级功能 (仅移动端)

Capacitor 平台支持完整的文件系统操作:

```typescript
import { fileSystem } from '@dintal/platform'
import { Directory } from '@capacitor/filesystem'

// 读取本地文件
if (fileSystem.readFile) {
  const blob = await fileSystem.readFile('hello.txt', Directory.Documents)
  console.log('文件大小:', blob.size)
}

// 删除文件
if (fileSystem.deleteFile) {
  await fileSystem.deleteFile('hello.txt', Directory.Documents)
}

// 检查文件是否存在
if (fileSystem.fileExists) {
  const exists = await fileSystem.fileExists('hello.txt', Directory.Documents)
  console.log('文件存在:', exists)
}

// 列出目录文件
if (fileSystem.readdir) {
  const files = await fileSystem.readdir('recordings', Directory.Data)
  files.forEach(file => {
    console.log(`${file.name} - ${file.size} bytes`)
  })
}

// 创建目录
if (fileSystem.mkdir) {
  await fileSystem.mkdir('recordings', Directory.Data, true)
}

// 获取文件信息
if (fileSystem.stat) {
  const info = await fileSystem.stat('hello.txt', Directory.Documents)
  console.log('文件信息:', info)
}

// 清空目录
if (fileSystem.clearDirectory) {
  await fileSystem.clearDirectory('temp', Directory.Cache, true)
}
```

#### 分享文件 (仅 Capacitor)

```typescript
import { Directory } from '@capacitor/filesystem'

// 保存并分享文件
const result = await fileSystem.saveFile(blob, {
  filename: 'report.pdf',
  directory: Directory.Cache,
  share: true  // 触发系统分享菜单
})
```

#### 使用场景

- **文件下载**: 导出报表、下载文档
- **录音管理**: 保存/读取/删除录音文件
- **图片保存**: 保存用户生成的图片
- **离线缓存**: 下载并缓存资源文件
- **文件分享**: 分享文件到其他应用 (Capacitor)

#### 平台差异说明

| 功能 | Web | Capacitor | Electron |
|------|-----|-----------|----------|
| `saveFile` | ✅ 浏览器下载 | ✅ 保存到文件系统 | ✅ 浏览器下载 |
| `downloadFromUrl` | ✅ | ✅ | ✅ |
| `readFile` | ❌ | ✅ | ❌ (待实现) |
| `deleteFile` | ❌ | ✅ | ❌ (待实现) |
| `fileExists` | ❌ | ✅ | ❌ (待实现) |
| `readdir` | ❌ | ✅ | ❌ (待实现) |
| `mkdir` | ❌ | ✅ | ❌ (待实现) |
| `stat` | ❌ | ✅ | ❌ (待实现) |
| `clearDirectory` | ❌ | ✅ | ❌ (待实现) |

**注意**: Capacitor 平台会自动请求文件系统权限 (如需要)。

### 6. HTTP 适配器

提供统一的 HTTP 请求接口,自动适配不同平台的网络实现。

#### 平台实现

- **Web/Electron**: `axios`
- **Capacitor**: `@capacitor/http` (原生 HTTP,更好的性能和安全性)

#### 基本用法

```typescript
import { http } from '@dintal/platform'

// GET 请求
const response = await http.get('/api/users')
console.log(response.data)

// POST 请求
const result = await http.post('/api/login', {
  username: 'alice',
  password: 'secret'
})

// PUT 请求
await http.put('/api/users/123', { name: 'Bob' })

// DELETE 请求
await http.delete('/api/users/123')

// 自定义配置
const data = await http.request({
  url: '/api/data',
  method: 'GET',
  headers: {
    'Authorization': 'Bearer token'
  }
})
```

#### 拦截器 (仅 axios)

```typescript
// 请求拦截器
http.interceptors.request.use(config => {
  config.headers.Authorization = `Bearer ${token}`
  return config
})

// 响应拦截器
http.interceptors.response.use(
  response => response,
  error => {
    console.error('Request failed:', error)
    return Promise.reject(error)
  }
)
```

## 📂 目录结构

```
packages/platform/
├── src/
│   ├── types/                       # 类型定义
│   │   ├── storage.ts               # Storage 适配器接口
│   │   ├── secure-storage.ts        # Secure Storage 适配器接口
│   │   ├── blob-storage.ts          # Blob Storage 适配器接口
│   │   ├── file-system.ts           # FileSystem 适配器接口
│   │   ├── global.d.ts              # 全局类型声明 (window.Capacitor)
│   │   └── index.ts                 # 类型导出
│   ├── utils/                       # 工具函数
│   │   └── detectPlatform.ts        # 平台检测
│   ├── adapters/                    # 适配器实现
│   │   ├── storage/                 # Storage 适配器
│   │   │   ├── web.ts               # Web 实现 (localforage)
│   │   │   ├── capacitor.ts         # Capacitor 实现 (localforage)
│   │   │   ├── electron.ts          # Electron 实现 (降级到 Web)
│   │   │   ├── constants.ts         # 常量定义
│   │   │   └── index.ts             # 导出单例
│   │   ├── secure-storage/          # Secure Storage 适配器
│   │   │   ├── web.ts               # Web 实现 (加密 + localStorage)
│   │   │   ├── capacitor.ts         # Capacitor 实现 (Keychain/KeyStore)
│   │   │   ├── electron.ts          # Electron 实现 (降级到 Web)
│   │   │   ├── constants.ts         # 常量定义
│   │   │   └── index.ts             # 导出单例
│   │   ├── blob-storage/            # Blob Storage 适配器
│   │   │   ├── web.ts               # Web 实现 (IndexedDB)
│   │   │   ├── capacitor.ts         # Capacitor 实现 (Filesystem)
│   │   │   ├── electron.ts          # Electron 实现 (降级到 Web)
│   │   │   ├── constants.ts         # 常量定义
│   │   │   └── index.ts             # 导出单例
│   │   ├── file-system/             # FileSystem 适配器
│   │   │   ├── web.ts               # Web 实现 (file-saver)
│   │   │   ├── capacitor.ts         # Capacitor 实现 (Filesystem + Share)
│   │   │   ├── electron.ts          # Electron 实现 (降级到 Web)
│   │   │   └── index.ts             # 导出单例
│   │   ├── http/                    # HTTP 适配器
│   │   │   └── index.ts             # 导出单例 (axios)
│   │   └── index.ts                 # 适配器统一导出
│   └── index.ts                     # 主入口文件
├── package.json
├── tsconfig.json
└── README.md
```

## 📖 API 参考

### 平台检测

#### `detectPlatform(): PlatformInfo`

检测当前平台信息。

**返回**: `PlatformInfo` 对象
- `buildTarget`: 构建目标
- `runtime`: 运行时环境
- `isNative`: 是否为原生环境
- `isMobile`: 是否为移动端
- `isDesktop`: 是否为桌面端
- `isWeb`: 是否为 Web 环境

#### `getPlatformInfo(): PlatformInfo`

获取平台信息 (单例缓存版本,推荐使用)。

#### `getAdapterPlatform(): AdapterPlatform`

获取适配器平台类型。

**返回**: `'electron' | 'capacitor' | 'web'`

### Storage 适配器

#### `storage.getItem<T>(key: string): Promise<T | null>`

获取存储项,不存在返回 null。

#### `storage.setItem(key: string, value: any): Promise<void>`

设置存储项,自动序列化。

#### `storage.removeItem(key: string): Promise<void>`

删除指定存储项。

#### `storage.clear(): Promise<void>`

清空所有存储项。

### Secure Storage 适配器

#### `secureStorage.getItem(key: string): Promise<string | null>`

获取敏感数据,不存在返回 null。

#### `secureStorage.setItem(key: string, value: string): Promise<void>`

设置敏感数据 (加密存储)。

#### `secureStorage.removeItem(key: string): Promise<void>`

删除敏感数据。

#### `secureStorage.clear(): Promise<void>`

清空所有敏感数据。

### Blob Storage 适配器

#### `blobStorage.getItem<T>(key: string): Promise<T | null>`

获取大文本或 Blob 数据。

#### `blobStorage.setItem(key: string, value: any): Promise<void>`

设置大文本或 Blob 数据。

#### `blobStorage.removeItem(key: string): Promise<void>`

删除指定数据。

#### `blobStorage.clear(): Promise<void>`

清空所有数据。

### FileSystem 适配器

#### `fileSystem.saveFile(blob: Blob, options: SaveFileOptions): Promise<FileOperationResult>`

保存 Blob 文件到本地。

**参数**:
- `blob`: 要保存的 Blob 对象
- `options.filename`: 文件名 (必填)
- `options.directory`: 保存目录 (仅 Capacitor,可选)
- `options.mimeType`: MIME 类型 (可选)
- `options.share`: 是否显示分享菜单 (仅 Capacitor,可选)

**返回**: `{ success: boolean, uri?: string, error?: string }`

#### `fileSystem.downloadFromUrl(url: string, filename: string, options?): Promise<FileOperationResult>`

从 URL 下载并保存文件。

**参数**:
- `url`: 文件 URL
- `filename`: 保存的文件名
- `options`: 保存选项 (同 saveFile,不含 filename)

#### `fileSystem.readFile?(filename: string, directory?: Directory): Promise<Blob>`

读取本地文件 (仅 Capacitor 支持)。

#### `fileSystem.deleteFile?(filename: string, directory?: Directory): Promise<void>`

删除本地文件 (仅 Capacitor 支持)。

#### `fileSystem.fileExists?(filename: string, directory?: Directory): Promise<boolean>`

检查文件是否存在 (仅 Capacitor 支持)。

#### `fileSystem.readdir?(path: string, directory?: Directory): Promise<FileInfo[]>`

列出目录下的文件 (仅 Capacitor 支持)。

**返回**: 文件信息数组,包含 `name`, `size`, `mtime`, `uri`, `type`

#### `fileSystem.mkdir?(path: string, directory?: Directory, recursive?: boolean): Promise<void>`

创建目录 (仅 Capacitor 支持)。

#### `fileSystem.stat?(filename: string, directory?: Directory): Promise<FileInfo>`

获取文件信息 (仅 Capacitor 支持)。

#### `fileSystem.clearDirectory?(path: string, directory?: Directory, recursive?: boolean): Promise<void>`

清空目录 (仅 Capacitor 支持)。

### HTTP 适配器

#### `http.get<T>(url: string, config?): Promise<T>`

发送 GET 请求。

#### `http.post<T>(url: string, data?, config?): Promise<T>`

发送 POST 请求。

#### `http.put<T>(url: string, data?, config?): Promise<T>`

发送 PUT 请求。

#### `http.delete<T>(url: string, config?): Promise<T>`

发送 DELETE 请求。

#### `http.request<T>(config): Promise<T>`

发送自定义请求。

## 🔧 开发指南

### 安装依赖

```bash
pnpm install
```

### 类型检查

```bash
pnpm type-check
```

### 构建

```bash
pnpm build
```

### 清理

```bash
pnpm clean
```

## 🚀 使用示例

### 完整示例 1: 用户认证存储

```typescript
import { storage, secureStorage } from '@dintal/platform'
import { createLogger } from '@dintal/common'

const logger = createLogger('Auth')

interface UserInfo {
  id: string
  username: string
  email: string
}

export async function saveAuthData(token: string, userInfo: UserInfo) {
  try {
    // 1. Token 存储到 Secure Storage (敏感数据)
    await secureStorage.setItem('accessToken', token)
    logger.info('Token saved to secure storage')

    // 2. 用户信息存储到普通 Storage
    await storage.setItem('userInfo', userInfo)
    logger.info('User info saved:', userInfo)
  } catch (error) {
    logger.error('Failed to save auth data:', error)
  }
}

export async function loadAuthData(): Promise<{ token: string | null; userInfo: UserInfo | null }> {
  try {
    const token = await secureStorage.getItem('accessToken')
    const userInfo = await storage.getItem<UserInfo>('userInfo')

    logger.info('Auth data loaded')
    return { token, userInfo }
  } catch (error) {
    logger.error('Failed to load auth data:', error)
    return { token: null, userInfo: null }
  }
}

export async function clearAuthData() {
  try {
    await secureStorage.removeItem('accessToken')
    await storage.removeItem('userInfo')
    logger.info('Auth data cleared')
  } catch (error) {
    logger.error('Failed to clear auth data:', error)
  }
}
```

### 完整示例 2: 平台适配逻辑

```typescript
import { getPlatformInfo } from '@dintal/platform'
import { createLogger } from '@dintal/common'

const logger = createLogger('App')
const platform = getPlatformInfo()

export function initApp() {
  logger.info('Platform info:', platform)

  // 根据平台类型执行不同逻辑
  if (platform.isMobile) {
    // 移动端特有逻辑
    initMobileFeatures()
  }

  if (platform.isDesktop) {
    // 桌面端特有逻辑
    initDesktopFeatures()
  }

  if (platform.isNative) {
    // 原生环境特有逻辑
    logger.info(`Running on native platform: ${platform.runtime}`)
    initNativeFeatures()
  } else {
    // Web 环境特有逻辑
    logger.info('Running on web platform')
    initWebFeatures()
  }
}

function initMobileFeatures() {
  logger.debug('Initializing mobile features...')
  // 注册手势、状态栏配置等
}

function initDesktopFeatures() {
  logger.debug('Initializing desktop features...')
  // 窗口管理、菜单栏等
}

function initNativeFeatures() {
  logger.debug('Initializing native features...')
  // 原生插件、推送通知等
}

function initWebFeatures() {
  logger.debug('Initializing web features...')
  // PWA、Service Worker 等
}
```

### 完整示例 3: HTTP 请求封装

```typescript
import { http } from '@dintal/platform'
import { secureStorage } from '@dintal/platform'
import { createLogger, toAsync } from '@dintal/common'

const logger = createLogger('API')

// 配置请求拦截器 (自动添加 Token)
http.interceptors.request.use(async config => {
  const token = await secureStorage.getItem('accessToken')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 配置响应拦截器 (统一错误处理)
http.interceptors.response.use(
  response => response,
  error => {
    logger.error('API request failed:', error)
    return Promise.reject(error)
  }
)

// 封装 API 调用
export async function fetchUserList() {
  const { error, data } = await toAsync(
    http.get<{ users: User[] }>('/api/users')
  )

  if (error) {
    logger.error('Failed to fetch users:', error)
    return []
  }

  logger.info('Fetched users:', data?.users)
  return data?.users || []
}
```

### 完整示例 4: 文件下载与管理

```typescript
import { fileSystem, getPlatformInfo } from '@dintal/platform'
import { Directory } from '@capacitor/filesystem'
import { createLogger } from '@dintal/common'

const logger = createLogger('FileManager')
const platform = getPlatformInfo()

/**
 * 下载并保存文件
 */
export async function downloadFile(url: string, filename: string) {
  try {
    logger.info('Downloading file:', { url, filename })

    const result = await fileSystem.downloadFromUrl(url, filename, {
      directory: Directory.Documents,
      mimeType: 'application/pdf'
    })

    if (result.success) {
      logger.info('File downloaded successfully:', result.uri)
      return result
    } else {
      logger.error('Download failed:', result.error)
      throw new Error(result.error)
    }
  } catch (error) {
    logger.error('Failed to download file:', error)
    throw error
  }
}

/**
 * 保存录音文件 (仅 Capacitor)
 */
export async function saveRecording(audioBlob: Blob, filename: string) {
  if (!platform.isNative) {
    logger.warn('Recording save only supported on native platforms')
    return
  }

  try {
    const result = await fileSystem.saveFile(audioBlob, {
      filename,
      directory: Directory.Data,
      mimeType: 'audio/wav'
    })

    logger.info('Recording saved:', result.uri)
    return result
  } catch (error) {
    logger.error('Failed to save recording:', error)
    throw error
  }
}

/**
 * 列出所有录音文件 (仅 Capacitor)
 */
export async function listRecordings() {
  if (!fileSystem.readdir) {
    logger.warn('readdir not supported on this platform')
    return []
  }

  try {
    // 确保目录存在
    if (fileSystem.mkdir) {
      await fileSystem.mkdir('recordings', Directory.Data, true)
    }

    const files = await fileSystem.readdir('recordings', Directory.Data)
    logger.info('Found recordings:', files.length)

    return files.filter(file => file.name.endsWith('.wav'))
  } catch (error) {
    logger.error('Failed to list recordings:', error)
    return []
  }
}

/**
 * 删除录音文件 (仅 Capacitor)
 */
export async function deleteRecording(filename: string) {
  if (!fileSystem.deleteFile) {
    logger.warn('deleteFile not supported on this platform')
    return
  }

  try {
    await fileSystem.deleteFile(`recordings/${filename}`, Directory.Data)
    logger.info('Recording deleted:', filename)
  } catch (error) {
    logger.error('Failed to delete recording:', error)
    throw error
  }
}

/**
 * 清空所有录音 (仅 Capacitor)
 */
export async function clearAllRecordings() {
  if (!fileSystem.clearDirectory) {
    logger.warn('clearDirectory not supported on this platform')
    return
  }

  try {
    await fileSystem.clearDirectory('recordings', Directory.Data, true)
    logger.info('All recordings cleared')
  } catch (error) {
    logger.error('Failed to clear recordings:', error)
    throw error
  }
}
```

## 📝 注意事项

### Electron 平台实现状态

**当前状态**: Electron 平台的 Storage/Secure Storage/Blob Storage/FileSystem 适配器尚未实现,使用 Web 适配器作为降级方案。

**待实现**:
- Electron Storage: 使用 `electron-store` (通过 IPC)
- Electron Secure Storage: 使用 `keytar` (系统密钥链)
- Electron Blob Storage: 使用 Node.js `fs` 模块
- Electron FileSystem: 使用 Node.js `fs` 模块 + Electron dialog

**当前降级行为**:
```typescript
// Electron 环境会自动降级到 Web 实现
const storage = new ElectronStorageAdapter()  // 内部实际使用 WebStorageAdapter
```

### 存储选择指南

| 数据类型 | 推荐存储 | 原因 |
|---------|---------|------|
| Token、密码、密钥 | `secureStorage` | 硬件级加密,更安全 |
| 用户偏好、设置 | `storage` | 普通数据,性能更好 |
| 聊天记录、文档 | `blobStorage` | 支持大文本,性能优化 |
| 图片、文件 | `blobStorage` | 支持 Blob 类型 |
| 文件下载、保存 | `fileSystem` | 触发浏览器下载或保存到文件系统 |

### 性能建议

1. **避免频繁写入**: Storage 操作是异步的,频繁写入会影响性能
2. **使用批量操作**: 多个数据更新时,尽量合并为一次操作
3. **缓存读取结果**: 避免重复读取同一数据
4. **定期清理**: 定期清理过期数据,避免存储空间占用过大

### 平台差异

#### IndexedDB 限制 (Web/Capacitor)

- 私密模式/无痕模式下可能不可用
- 用户可能禁用 IndexedDB
- 存储配额限制 (通常 50MB-1GB)

#### Keychain/KeyStore 限制 (iOS/Android)

- 数据量限制 (建议每项 < 4KB)
- 仅支持字符串类型
- 卸载应用时数据会被清除 (除非开启 iCloud/Google Backup)

## 🤝 贡献指南

在添加新适配器前,请确保:

1. **接口设计**: 提供统一的抽象接口
2. **平台实现**: 为所有平台提供实现 (至少包含 Web 降级方案)
3. **类型定义**: 完整的 TypeScript 类型定义
4. **文档更新**: 更新 README 和代码注释

### 添加新适配器示例

```typescript
// 1. 定义接口 (src/types/new-adapter.ts)
export interface NewAdapter {
  doSomething(): Promise<void>
}

// 2. Web 实现 (src/adapters/new-adapter/web.ts)
export class WebNewAdapter implements NewAdapter {
  async doSomething() {
    // Web 实现
  }
}

// 3. Capacitor 实现 (src/adapters/new-adapter/capacitor.ts)
export class CapacitorNewAdapter implements NewAdapter {
  async doSomething() {
    // Capacitor 实现
  }
}

// 4. Electron 实现 (src/adapters/new-adapter/electron.ts)
export class ElectronNewAdapter implements NewAdapter {
  async doSomething() {
    // Electron 实现或降级到 Web
  }
}

// 5. 导出单例 (src/adapters/new-adapter/index.ts)
function createNewAdapter(): NewAdapter {
  const platform = getAdapterPlatform()
  switch (platform) {
    case 'electron': return new ElectronNewAdapter()
    case 'capacitor': return new CapacitorNewAdapter()
    case 'web': return new WebNewAdapter()
  }
}

export const newAdapter = createNewAdapter()

// 6. 更新 src/adapters/index.ts
export { newAdapter } from './new-adapter'
```

## 📄 许可证

私有包,仅供 de-client 项目内部使用。
