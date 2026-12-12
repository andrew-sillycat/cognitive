# Plugins - Vue/Pinia 插件配置

## 📦 模块概述

提供 Vue 和 Pinia 插件的跨平台配置实例，基于 `@dintal/platform` 适配器实现平台无关的持久化存储。

## 📂 目录结构

```
plugins/
├── index.ts                        # 插件导出入口
├── pinia-async-persist-config.ts   # Pinia 异步持久化配置
└── README.md                       # 本文档
```

## 🔌 核心功能

### 1. Pinia 异步持久化插件

**文件**: `pinia-async-persist-config.ts`

**功能**: 使用 `@dintal/platform` 的跨平台 storage 适配器初始化 `pinia-plugin-persistedstate-async`

**特性**:
- ✅ 跨平台支持 (Web/Electron/Capacitor)
- ✅ 异步存储 (支持 Capacitor Preferences API)
- ✅ 自动 JSON 序列化/反序列化
- ✅ 类型安全

## 📖 使用指南

### 基础用法

```typescript
import { createPinia } from 'pinia'
import { piniaAsyncPersistConfig } from '@dintal/shared/plugins'

const pinia = createPinia()
pinia.use(piniaAsyncPersistConfig)

app.use(pinia)
```

### Store 中启用持久化

```typescript
import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: '',
    userInfo: null
  }),

  // 启用异步持久化
  persistAsync: {
    enabled: true,
    key: 'user-store',  // 可选，默认使用 store id
    paths: ['token']     // 可选，只持久化指定字段
  }
})
```

### 完整配置选项

```typescript
persistAsync: {
  enabled: true,           // 是否启用持久化
  key: 'custom-key',       // 存储键名 (默认: store id)
  paths: ['field1'],       // 只持久化指定字段 (默认: 全部)
  beforeRestore: (ctx) => {
    // 恢复前钩子
  },
  afterRestore: (ctx) => {
    // 恢复后钩子
  }
}
```

## 🔧 技术实现

### Storage 适配器

将 `@dintal/platform` 的 storage 包装为 `pinia-plugin-persistedstate-async` 需要的格式:

```typescript
const platformStorageAdapter: AsyncStorageLike = {
  async getItem(key: string): Promise<string | null> {
    const value = await storage.getItem<any>(key)
    return value ? JSON.stringify(value) : null
  },

  async setItem(key: string, value: string): Promise<void> {
    await storage.setItem(key, JSON.parse(value))
  },

  async removeItem(key: string): Promise<void> {
    await storage.removeItem(key)
  }
}
```

### 平台差异处理

| 平台 | 底层实现 | 特性 |
|------|---------|------|
| **Web** | `localStorage` | 同步 API，自动转异步 |
| **Electron** | `electron-store` | 文件系统持久化 |
| **Capacitor** | `@capacitor/preferences` | 原生异步 API |

## ⚠️ 注意事项

### 1. 插件基础实现已迁移

```typescript
// ❌ 错误: 不要从 @dintal/shared 导入基础插件
import { createPersistedStateAsync } from '@dintal/shared'

// ✅ 正确: 从 @dintal/common 导入
import { createPersistedStateAsync } from '@dintal/common'
```

**说明**: `pinia-plugin-persistedstate-async` 基础实现已移至 `@dintal/common`，本模块只提供使用 `@dintal/platform` storage 的配置实例。

### 2. 异步初始化

Store 数据恢复是异步的，需要等待 `$asyncReady` Promise:

```typescript
const userStore = useUserStore()

// 等待数据恢复完成
await userStore.$asyncReady

console.log(userStore.token) // 已恢复的数据
```

### 3. 性能优化

只持久化必要字段，避免存储大量数据:

```typescript
persistAsync: {
  enabled: true,
  paths: ['token', 'userId']  // 只持久化关键字段
}
```

## 🔗 相关文档

- **基础插件**: `@dintal/common` - `pinia-plugin-persistedstate-async` 实现
- **平台适配器**: `@dintal/platform` - 跨平台 storage 适配器
- **Pinia 官方文档**: https://pinia.vuejs.org/

## 📝 开发规范

### 新增插件配置

1. 在 `plugins/` 目录创建配置文件
2. 使用 `@dintal/platform` 适配器实现跨平台支持
3. 在 `index.ts` 中导出
4. 更新本 README

### 命名规范

- 配置文件: `{plugin-name}-config.ts`
- 导出变量: `{pluginName}Config`

## 🎯 最佳实践

### 1. 敏感数据加密

```typescript
import { storage } from '@dintal/platform'
import CryptoJS from 'crypto-js'

const encryptedStorageAdapter: AsyncStorageLike = {
  async getItem(key: string) {
    const encrypted = await storage.getItem<string>(key)
    if (!encrypted) return null
    const decrypted = CryptoJS.AES.decrypt(encrypted, SECRET_KEY).toString(CryptoJS.enc.Utf8)
    return decrypted
  },

  async setItem(key: string, value: string) {
    const encrypted = CryptoJS.AES.encrypt(value, SECRET_KEY).toString()
    await storage.setItem(key, encrypted)
  },

  async removeItem(key: string) {
    await storage.removeItem(key)
  }
}
```

### 2. 版本迁移

```typescript
persistAsync: {
  enabled: true,
  afterRestore: (ctx) => {
    const store = ctx.store as any

    // 检查版本并迁移数据
    if (!store.version || store.version < 2) {
      store.migrateToV2()
      store.version = 2
    }
  }
}
```

### 3. 调试模式

```typescript
import { createLogger } from '@dintal/common'

const logger = createLogger('PiniaAsyncPersist')

persistAsync: {
  enabled: true,
  beforeRestore: (ctx) => {
    logger.debug('恢复前', ctx.store.$id)
  },
  afterRestore: (ctx) => {
    logger.debug('恢复后', ctx.store.$id, ctx.store.$state)
  }
}
```

## 🐛 常见问题

### Q: 数据没有持久化？

**A**: 检查以下几点:
1. 是否在 Pinia 实例上注册了插件
2. Store 中是否配置了 `persistAsync.enabled: true`
3. 检查浏览器控制台是否有错误

### Q: Capacitor 平台数据丢失？

**A**: Capacitor Preferences API 有存储限制，避免存储大量数据。考虑使用 `@dintal/platform` 的 `blobStorage` (基于 localForage)。

### Q: 如何清除持久化数据？

**A**:
```typescript
import { storage } from '@dintal/platform'

// 清除指定 store
await storage.removeItem('user-store')

// 清除所有数据
await storage.clear()
```
