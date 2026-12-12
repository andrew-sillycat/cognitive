# @dintal/debug-panel

环境可配置的调试面板组件。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **依赖**: Vue 3.5+, `@dintal/common`, `@dintal/platform`

## 🎯 设计理念

`@dintal/debug-panel` 提供跨平台的调试信息展示组件:

- **平台信息**: 显示当前运行平台、构建目标、运行时环境
- **环境变量**: 显示所有 VITE_ 环境变量
- **设备信息**: 显示设备型号、系统版本等
- **日志查看**: 查看 Logger 记录的日志
- **UI 适配**: 自动适配 Naive UI (Desktop/Web PC) 和 Vant (Mobile)

## ✨ 核心功能

### 1. 悬浮按钮

拖拽式调试入口，点击打开调试面板。

```vue
<template>
  <DebugPanel />
</template>
```

### 2. 平台信息展示

- **构建目标**: desktop / mobile / web-pc / web-mobile
- **运行时环境**: web / ios / android / darwin / win32 / linux
- **是否原生**: true / false
- **是否移动端**: true / false

### 3. 环境变量展示

显示所有以 `VITE_` 开头的环境变量。

### 4. 日志查看

查看 `@dintal/common` Logger 记录的最近 500 条日志。

## 📂 目录结构

```
packages/debug-panel/
├── src/
│   ├── components/     # 调试面板组件
│   │   ├── DebugPanel.vue
│   │   └── FloatingButton.vue
│   ├── composables/    # useDebugInfo 等
│   └── index.ts        # 主入口
├── package.json
├── tsconfig.json
└── README.md
```

## 📖 使用示例

```vue
<script setup lang="ts">
import { DebugPanel } from '@dintal/debug-panel'
</script>

<template>
  <div class="app">
    <!-- 应用内容 -->
    <router-view />

    <!-- 调试面板 (仅开发环境显示) -->
    <DebugPanel v-if="import.meta.env.DEV" />
  </div>
</template>
```

## 🔧 环境变量控制

```bash
# .env
VITE_DEBUG_PANEL_ENABLED=true  # 是否启用调试面板 (默认仅开发环境)
```

## 📄 许可证

私有包，仅供 de-client 项目内部使用。
