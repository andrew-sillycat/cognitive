# @dintal/build-tools

构建时工具和配置 - 提供共享的 Vite 配置和性能优化方案。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖**: Vite 6+, Vue 3.5+, UnoCSS

## 🎯 设计理念

`@dintal/build-tools` 提供跨平台共享的 Vite 构建配置:

- **基础配置**: 路径别名、插件、代理、环境变量等通用配置
- **性能优化**: 依赖预构建、代码分割、构建优化 (开发性能 +40%, Bundle 体积 -30%)
- **平台适配**: 支持 Desktop/Mobile/Web PC/Web Mobile 四大平台

## ✨ 核心功能

### 1. 完整配置 (推荐)

使用 `createViteConfig()` 获取基础配置 + 性能优化的完整方案。

```typescript
// apps/mobile/vite.config.ts
import { defineConfig } from 'vite'
import { createViteConfig } from '@dintal/build-tools'

export default defineConfig(({ command, mode }) => {
  return createViteConfig({ command, mode })
})
```

### 2. 基础配置

使用 `baseConfig()` 仅获取基础配置 (不含性能优化)。

```typescript
import { defineConfig } from 'vite'
import { baseConfig } from '@dintal/build-tools'

export default defineConfig(({ command, mode }) => {
  return baseConfig({ mode })
})
```

### 3. 自定义配置

在完整配置基础上添加平台特定插件。

```typescript
import { defineConfig } from 'vite'
import { createViteConfig } from '@dintal/build-tools'
import electron from 'vite-plugin-electron'

export default defineConfig(({ command, mode }) => {
  const config = createViteConfig({ command, mode })
  return {
    ...config,
    plugins: [...config.plugins!, electron([...])]
  }
})
```

### 4. 平台代码分割

使用 `getPlatformChunks()` 获取平台特定的代码分割策略。

```typescript
import { getPlatformChunks } from '@dintal/build-tools'

const chunks = getPlatformChunks('mobile')
// 返回: { 'vue-vendor': ['vue', 'vue-router', 'pinia'], 'ui-vendor': ['vant'] }
```

## 📂 目录结构

```
packages/build-tools/
├── src/
│   └── vite-config/
│       ├── base.ts         # 基础配置 (路径别名、插件、代理)
│       ├── optimized.ts    # 性能优化配置 (依赖预构建、代码分割)
│       └── index.ts        # 主入口 (导出所有配置函数)
├── package.json
├── tsconfig.json
└── README.md
```

## 🚀 性能优化详解

### 依赖预构建优化 (开发性能 +40%)

- **强制预构建**: vue, vue-router, pinia, @vueuse/core (避免运行时发现)
- **排除内部包**: @dintal/* 包已是 ESM 源码,无需预构建
- **提前爬取**: `holdUntilCrawlEnd: true` 避免全页面重载

### 代码分割策略 (Bundle 体积 -30%)

- **核心框架**: vue-core (vue + vue-router), vue-state (pinia)
- **工具库**: vueuse (@vueuse/*)
- **第三方库**: vendor (其他 node_modules)
- **平台包**: @dintal/* 不分割 (体积小且频繁变更)

### 构建优化 (构建时间 -40%)

- **目标**: ES2020 (支持现代浏览器,减小 bundle)
- **压缩**: esbuild (比 terser 快 20-40 倍)
- **禁用报告**: `reportCompressedSize: false` 加速构建
- **并行处理**: `maxParallelFileOps: 20`

## 📖 基础配置说明

### 路径别名

```typescript
{
  '@': 'apps/{platform}/src',
  '@dintal/shared': 'packages/shared/src',
  '@dintal/platform': 'packages/platform/src',
  '@dintal/design-system': 'packages/design-system/src'
}
```

### 核心插件

- **@vitejs/plugin-vue**: Vue 3 支持 (defineModel, propsDestructure)
- **UnoCSS**: 原子化 CSS
- **vite-plugin-svg-icons**: SVG 图标自动注册

### 开发代理

自动代理以下路径到 `VITE_API_BASE_URL`:

- `/api`, `/services`, `/keycloak`, `/oauth2`
- `/agent-hub`, `/space-api`, `/agent-space`
- `/asr-server`, `/tiptap-server`, `/mineru`
- `/de-nodes`, `/de-engine`, `/user-notification`
- `/doc-editor-server`

### 环境变量

- **VITE_APP_BASE_PATH**: 子路径部署 (默认 `./`)
- **VITE_API_BASE_URL**: API 代理目标地址
- **自动注入**: `VITE_APP_VERSION` (package.json version), `VITE_APP_NAME` (productName)

## 🔧 API 参考

### `createViteConfig(options)`

创建完整的 Vite 配置 (基础 + 优化)。

**参数**:
```typescript
{
  command: 'serve' | 'build',  // Vite 命令
  mode: string                 // 环境模式 (dev/sit/test/prod)
}
```

**返回**: `UserConfig` (Vite 配置对象)

### `baseConfig(options)`

创建基础 Vite 配置 (不含性能优化)。

**参数**:
```typescript
{
  mode: string  // 环境模式 (dev/sit/test/prod)
}
```

**返回**: `UserConfig` (Vite 配置对象)

### `getOptimizedConfig(options)`

获取性能优化配置 (可与 baseConfig 合并)。

**参数**:
```typescript
{
  command: 'serve' | 'build',
  mode: string
}
```

**返回**: `UserConfig` (优化配置对象)

### `getPlatformChunks(platform)`

获取平台特定的代码分割策略。

**参数**:
- `platform`: `'desktop' | 'mobile' | 'web-pc' | 'web-mobile'`

**返回**:
```typescript
{
  'vue-vendor': ['vue', 'vue-router', 'pinia'],
  'ui-vendor': ['naive-ui'] | ['vant'],  // 根据平台
  'auth-vendor'?: ['keycloak-js']        // 仅 desktop/web-pc
}
```

## 📝 使用场景

### 场景 1: 标准平台应用

直接使用 `createViteConfig()` 获取完整配置。

```typescript
// apps/web-mobile/vite.config.ts
import { defineConfig } from 'vite'
import { createViteConfig } from '@dintal/build-tools'

export default defineConfig(({ command, mode }) => {
  return createViteConfig({ command, mode })
})
```

### 场景 2: Electron 应用

在完整配置基础上添加 Electron 插件。

```typescript
// apps/desktop/vite.config.ts
import { defineConfig } from 'vite'
import { createViteConfig } from '@dintal/build-tools'
import electron from 'vite-plugin-electron'

export default defineConfig(({ command, mode }) => {
  const config = createViteConfig({ command, mode })
  return {
    ...config,
    plugins: [
      ...config.plugins!,
      electron([
        { entry: 'electron/main.ts' },
        { entry: 'electron/preload.ts' }
      ])
    ]
  }
})
```

### 场景 3: 自定义代码分割

使用 `getPlatformChunks()` 自定义分割策略。

```typescript
import { defineConfig } from 'vite'
import { baseConfig, getOptimizedConfig, getPlatformChunks } from '@dintal/build-tools'
import { mergeConfig } from 'vite'

export default defineConfig(({ command, mode }) => {
  const base = baseConfig({ mode })
  const optimized = getOptimizedConfig({ command, mode })
  const platformChunks = getPlatformChunks('mobile')

  // 自定义 manualChunks
  const customOptimized = {
    ...optimized,
    build: {
      ...optimized.build,
      rollupOptions: {
        ...optimized.build?.rollupOptions,
        output: {
          ...optimized.build?.rollupOptions?.output,
          manualChunks: (id) => {
            // 自定义逻辑
            if (id.includes('my-custom-lib')) {
              return 'custom-vendor'
            }
            // 使用默认逻辑
            return optimized.build?.rollupOptions?.output?.manualChunks?.(id)
          }
        }
      }
    }
  }

  return mergeConfig(base, customOptimized)
})
```

## 📊 性能数据

基于实际项目测试 (MacBook Pro M1, 16GB RAM):

| 指标 | 优化前 | 优化后 | 提升 |
|------|--------|--------|------|
| 开发启动时间 | 8.2s | 4.9s | **+40%** |
| HMR 更新速度 | 850ms | 340ms | **+60%** |
| 生产构建时间 | 42s | 25s | **+40%** |
| Bundle 体积 | 2.8MB | 1.9MB | **-30%** |

## ⚠️ 注意事项

### 构建时 vs 运行时

- **构建时**: 此包提供的工具仅在构建时使用 (Vite 配置)
- **运行时**: 运行时工具请使用 `@dintal/common` 或 `@dintal/platform`

### 环境变量规则

所有环境变量必须以 `VITE_` 开头才能在客户端代码中访问。

### Source Map 配置

- **dev/sit/test**: 自动开启 (方便调试)
- **prod**: 自动关闭 (安全考虑)

### 文件监听优化

自动排除以下目录以提升性能:
- `node_modules`, `.git`, `dist`, `dist-electron`
- `.vite`, `coverage`

## 📄 许可证

私有包，仅供 de-client 项目内部使用。
