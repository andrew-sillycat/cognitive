# @dintal/shared

共享类型、工具函数和业务逻辑包。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖**: `@dintal/common`, `@dintal/platform`, `@dintal/auth`, `pinia`, `axios`, `crypto-js`, `@vueuse/core`

## 🎯 设计理念

`@dintal/shared` 是业务逻辑层,提供**跨应用共享的业务代码**:

- **共享类型**: TypeScript 类型定义
- **业务 API**: 后端 API 调用封装 (10 模块 333+ Schema)
- **HTTP 客户端**: 基于 `@dintal/platform` 的 HTTP 封装
- **Services 服务层**: 业务逻辑服务
- **Components 组件**: 跨应用共享组件
- **Stores 状态管理**: Pinia Store (业务状态)
- **Vue 插件**: 业务相关的 Vue 插件
- **Utils 业务工具**: 业务相关的工具函数

**重要**:
- ❌ **不包含**通用工具函数 (请使用 `@dintal/common`)
- ❌ **不包含**平台适配器 (请使用 `@dintal/platform`)
- ✅ **只包含**业务相关的共享代码
- ✅ **可依赖**其他 `@dintal/*` 包

## ✨ 核心功能

### 1. API 客户端 (10 模块 333+ Schema)

基于 OpenAPI 自动生成的类型安全 API 客户端。

```typescript
import { SystemApi, CareerApi, OnboardingApi, CommonApi, AssetsApi, EmployeeApi, AgentApi, AgentHubApi, CanvasCardApi, DocEditorApi } from '@dintal/shared/api'

// 系统 API
const systemApi = new SystemApi()
const info = await systemApi.getSystemInfo()

// 职业发展 API
const careerApi = new CareerApi()
const goals = await careerApi.getCareerGoals()
```

**可用模块**:
- `system` - 系统配置
- `career` - 职业发展
- `onboarding` - 入职流程
- `common` - 通用功能
- `assets` - 资源管理
- `employee` - 员工信息
- `agent` - AI 代理
- `agent-hub` - AI 代理中心
- `canvas-card` - 画布卡片
- `doc-editor` - 文档编辑器

### 2. HTTP 客户端

基于 `@dintal/platform` 的 HTTP 适配器封装。

```typescript
import { httpClient } from '@dintal/shared'

// GET 请求
const users = await httpClient.get('/api/users')

// POST 请求
const result = await httpClient.post('/api/users', { name: 'Alice' })
```

### 3. Services 服务层

业务逻辑服务封装。

```typescript
import { userService, fileService } from '@dintal/shared'

// 用户服务
const user = await userService.getCurrentUser()

// 文件服务
await fileService.uploadFile(file)
```

### 4. Stores 状态管理

基于 Pinia 的业务状态管理。

```typescript
import { useUserStore, useAppStore } from '@dintal/shared'

const userStore = useUserStore()
const appStore = useAppStore()

// 访问状态
console.log(userStore.currentUser)

// 调用 actions
await userStore.fetchUserInfo()
```

### 5. 共享组件

跨应用共享的 Vue 组件。

```typescript
import { SharedComponent } from '@dintal/shared/components'
```

### 6. 共享类型

TypeScript 类型定义。

```typescript
import type { UserInfo, ApiResponse } from '@dintal/shared'
```

### 7. Vue 插件

业务相关的 Vue 插件。

```typescript
import { sharedPlugins } from '@dintal/shared/plugins'

app.use(sharedPlugins)
```

## 📂 目录结构

```
packages/shared/
├── src/
│   ├── api/            # API 客户端 (10 模块 333+ Schema)
│   │   ├── system/     # 系统配置 API
│   │   ├── career/     # 职业发展 API
│   │   ├── onboarding/ # 入职流程 API
│   │   ├── common/     # 通用功能 API
│   │   ├── assets/     # 资源管理 API
│   │   ├── employee/   # 员工信息 API
│   │   ├── agent/      # AI 代理 API
│   │   ├── agent-hub/  # AI 代理中心 API
│   │   ├── canvas-card/# 画布卡片 API
│   │   └── doc-editor/ # 文档编辑器 API
│   ├── services/       # 业务逻辑服务层
│   │   ├── asr/        # 语音识别服务 (详见 services/asr/README.md)
│   │   ├── bluetooth-headset/ # 蓝牙耳机服务 (详见 services/bluetooth-headset/README.md)
│   │   ├── conversation/      # 对话服务 (详见 services/conversation/README.md)
│   │   ├── file-operations/   # 文件操作服务 (详见 services/file-operations/README.md)
│   │   └── xnote/      # 笔记服务 (详见 services/xnote/README.md)
│   ├── http/           # HTTP 客户端封装 (详见 http/README.md)
│   ├── plugins/        # Vue 插件 (详见 plugins/README.md)
│   ├── components/     # 跨应用共享组件
│   ├── types/          # 共享类型定义
│   ├── utils/          # 业务工具函数 (非通用工具)
│   └── index.ts        # 主入口
├── package.json
├── tsconfig.json
└── README.md
```

**注意**: `utils/` 仅存放业务相关工具，通用工具函数请使用 `@dintal/common`。

## 📚 子模块文档

详细文档请参考各子模块 README:

- **HTTP 客户端**: [http/README.md](./src/http/README.md)
- **Vue 插件**: [plugins/README.md](./src/plugins/README.md)
- **Services 服务层**:
  - [asr/README.md](./src/services/asr/README.md) - 语音识别服务
  - [bluetooth-headset/README.md](./src/services/bluetooth-headset/README.md) - 蓝牙耳机服务
  - [conversation/README.md](./src/services/conversation/README.md) - 对话服务
  - [file-operations/README.md](./src/services/file-operations/README.md) - 文件操作服务
  - [xnote/README.md](./src/services/xnote/README.md) - 笔记服务

## 📖 使用示例

### 完整示例

```typescript
import { SystemApi } from '@dintal/shared/api/system'
import { useUserStore } from '@dintal/shared'
import { createLogger, toAsync } from '@dintal/common'

const logger = createLogger('UserProfile')

// 1. 使用 API 客户端
async function fetchSystemInfo() {
  const systemApi = new SystemApi()
  const { error, data } = await toAsync(
    systemApi.getSystemInfo()
  )

  if (error) {
    logger.error('获取系统信息失败:', error)
    return null
  }

  logger.info('系统信息:', data)
  return data
}

// 2. 使用 Pinia Store
export function useUserProfile() {
  const userStore = useUserStore()

  async function loadUserProfile() {
    await userStore.fetchUserInfo()
    logger.info('当前用户:', userStore.currentUser)
  }

  return {
    currentUser: computed(() => userStore.currentUser),
    loadUserProfile
  }
}

// 3. 使用 HTTP 客户端 (低级 API)
import { httpClient } from '@dintal/shared'

async function customRequest() {
  const { error, data } = await toAsync(
    httpClient.get('/api/custom-endpoint')
  )

  if (error) {
    logger.error('请求失败:', error)
    return null
  }

  return data
}
```

### 依赖关系示例

```typescript
// ✅ 正确: shared 可以依赖其他 @dintal/* 包
import { createLogger, toAsync, validate } from '@dintal/common'
import { platformAdapter } from '@dintal/platform'
import { authStore } from '@dintal/auth'

// ✅ 正确: 业务逻辑使用 shared
import { SystemApi } from '@dintal/shared/api/system'
import { useUserStore } from '@dintal/shared'

// ❌ 错误: 通用工具应该用 @dintal/common
// 不要在 shared 中重复实现 logger、validator 等
```

## 🔧 技术栈

### 核心依赖

- **Pinia** (`^3.0.1`) - Vue 状态管理
- **Axios** (`^1.7.9`) - HTTP 客户端
- **crypto-js** (`^4.2.0`) - 加密工具
- **@vueuse/core** (`^14.1.0`) - Vue 组合式工具集
- **@vueuse/integrations** (`^14.1.0`) - VueUse 集成
- **marked** (`^17.0.1`) - Markdown 解析
- **morphdom** (`^2.7.8`) - DOM 差异更新
- **@capacitor-community/bluetooth-le** (`^7.3.0`) - 蓝牙低功耗

### 内部依赖

- `@dintal/auth` - 认证系统
- `@dintal/common` - 通用工具
- `@dintal/platform` - 平台适配器
- `@dintal/i18n` - 国际化
- `bluetooth-headset` - 蓝牙耳机插件

## 📋 开发规范

### 1. 工具函数使用原则

```typescript
// ✅ 正确: 通用工具用 @dintal/common
import { validate, format, createLogger } from '@dintal/common'

// ✅ 正确: 业务工具放在 shared/utils
import { parseBusinessData, formatOrderStatus } from '@dintal/shared/utils'

// ❌ 错误: 不要在 shared 中重复实现通用工具
```

### 2. 状态管理规范

```typescript
// ✅ 正确: 使用 Pinia Store
import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', {
  state: () => ({
    currentUser: null
  }),
  actions: {
    async fetchUserInfo() {
      // ...
    }
  }
})
```

### 3. API 调用规范

```typescript
// ✅ 优先: 使用类型安全的 API 客户端
import { SystemApi } from '@dintal/shared/api/system'
const systemApi = new SystemApi()

// ✅ 备选: 使用 HTTP 客户端 (自定义端点)
import { httpClient } from '@dintal/shared'
await httpClient.get('/api/custom')
```

## 📄 许可证

私有包,仅供 de-client 项目内部使用。
