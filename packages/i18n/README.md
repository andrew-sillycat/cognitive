# @dintal/i18n

国际化 (i18n) 支持包,基于 vue-i18n 10,提供跨平台统一的国际化方案。

## 特性

- ✅ **双语言支持**: 简体中文 (zh-CN) + 英文 (en-US)
- ✅ **系统语言自动检测**: 使用 VueUse `usePreferredLanguages` 自动检测系统语言
- ✅ **跨平台持久化**: 基于 `@dintal/platform` Storage 适配器 (Web/Capacitor/Electron)
- ✅ **UI 框架适配**: 自动同步语言到 Naive UI (Desktop/Web PC) 和 Vant (Mobile)
- ✅ **TypeScript 类型安全**: 翻译 key 自动补全和类型检查
- ✅ **混合翻译架构**: 扁平化高频词汇 + 浅层嵌套功能模块

## 安装

```bash
pnpm add @dintal/i18n
```

## 快速开始

### 1. 在 main.ts 中初始化

```typescript
import { createApp } from 'vue'
import { I18nPlugin } from '@dintal/i18n'
import App from './App.vue'

const app = createApp(App)

// 异步初始化 I18n (必须在 mount 之前)
await I18nPlugin.install(app, {
  fallbackLocale: 'zh-CN'
})

app.mount('#app')
```

### 2. 在组件中使用

```vue
<script setup lang="ts">
import { t } from '@dintal/i18n'
import { useLanguage } from '@dintal/i18n'

const { locale, setLocale, SUPPORTED_LOCALES } = useLanguage()

function switchLanguage(lang: 'zh-CN' | 'en-US') {
  setLocale(lang)
}
</script>

<template>
  <div>
    <!-- 扁平化翻译 (高频词汇) -->
    <button>{{ t('Confirm') }}</button>
    <button>{{ t('Cancel') }}</button>

    <!-- 浅层嵌套翻译 (功能模块) -->
    <h1>{{ t('auth.login.title') }}</h1>

    <!-- 语言切换 -->
    <select :value="locale" @change="switchLanguage($event.target.value)">
      <option v-for="lang in SUPPORTED_LOCALES" :key="lang" :value="lang">
        {{ lang }}
      </option>
    </select>
  </div>
</template>
```

### 3. UI 框架集成

#### Mobile App (Vant)

```vue
<script setup lang="ts">
import { ConfigProvider } from 'vant'
import { useVantLocale } from '@dintal/i18n'

// 自动通过 Locale.use() 全局设置语言包
useVantLocale()
</script>

<template>
  <ConfigProvider>
    <RouterView />
  </ConfigProvider>
</template>
```

**注意**: Vant 的语言包通过 `Locale.use()` 全局设置,不需要传递给 `ConfigProvider`。

#### Desktop/Web PC App (Naive UI)

```vue
<script setup lang="ts">
import { NConfigProvider } from 'naive-ui'
import { useNaiveUILocale } from '@dintal/i18n/ui-adapters'

const { naiveLocale, naiveDateLocale } = useNaiveUILocale()
</script>

<template>
  <NConfigProvider :locale="naiveLocale" :date-locale="naiveDateLocale">
    <RouterView />
  </NConfigProvider>
</template>
```

## 翻译资源架构

### 混合方案

- **扁平化 (common)**: 高频复用词汇直接映射,如 `$t('Confirm')`、`$t('Cancel')`
- **浅层嵌套 (auth/error)**: 功能模块使用最多 2 层嵌套,如 `$t('auth.login.title')`、`$t('error.http[401]')`

### 示例

```typescript
// ✅ 扁平化 - 高频词汇
t('Confirm')           // 确认
t('Cancel')            // 取消
t('Save')              // 保存
t('Delete')            // 删除
t('Loading')           // 加载中...
t('Success')           // 成功

// ✅ 浅层嵌套 - 认证模块
t('auth.login.title')              // 登录
t('auth.logout.confirm')           // 确认退出登录?
t('auth.register.title')           // 注册

// ✅ 浅层嵌套 - 错误消息
t('error.http[401]')               // 未授权,请登录
t('error.http[404]')               // 请求的资源不存在
t('Invalid credentials')           // 用户名或密码错误
t('Session expired')               // 登录会话已过期

// ✅ 浅层嵌套 - 移动端
t('mobile.tabbar.home')            // 首页
t('mobile.navbar.skill')           // 快捷技能
t('mobile.home.banner.title')      // 关注的信息
t('mobile.files.tabs.employeeGenerated')  // 数智员工生成文件

// ✅ 浅层嵌套 - X Note 录音笔
t('xnote.title')                   // DinTal卡片
t('xnote.scanDevice')              // 扫描设备
t('xnote.deviceInfo')              // 设备信息

// ✅ 浅层嵌套 - 蓝牙录音
t('bluetooth.title')               // 蓝牙录音文件
t('bluetooth.files')               // 录音文件
```

## API

### Composables

#### `useLanguage()`

语言管理核心 Composable。

```typescript
import { useLanguage } from '@dintal/i18n'

const {
  locale,              // 当前语言 (ComputedRef<'zh-CN' | 'en-US'>)
  isInitialized,       // 是否已初始化 (ComputedRef<boolean>)
  initLocale,          // 初始化语言 (async function)
  setLocale,           // 设置语言 (async function)
  detectSystemLocale,  // 检测系统语言 (function)
  SUPPORTED_LOCALES    // 支持的语言列表
} = useLanguage()

// 初始化 (通常在 I18nPlugin 中自动调用)
await initLocale()

// 切换语言
await setLocale('en-US')

// 检测系统语言
const systemLang = detectSystemLocale() // 'zh-CN' | 'en-US'
```

### Plugins

#### `I18nPlugin`

Vue I18n 插件封装。

```typescript
import { I18nPlugin } from '@dintal/i18n'

await I18nPlugin.install(app, {
  // 应用级翻译资源 (可选)
  messages: {
    'zh-CN': { home: { title: '首页' } },
    'en-US': { home: { title: 'Home' } }
  },

  // 降级语言 (可选,默认 'zh-CN')
  fallbackLocale: 'zh-CN',

  // 是否使用 Legacy API (可选,默认 false)
  legacy: false,

  // 是否全局注入 $t (可选,默认 true)
  globalInjection: true
})
```

#### `getI18nInstance()` / `t()`

**非组件上下文中使用翻译** (Pinia Store、Router Guard、Utils 等)。

```typescript
import { t, getI18nInstance } from '@dintal/i18n'

// ✅ 在 Pinia Store 中使用
export const useUserStore = defineStore('user', () => {
  function showWelcome() {
    const message = t('Welcome back')
    console.log(message)
  }

  return { showWelcome }
})

// ✅ 在 Router Guard 中使用
router.beforeEach((to, from) => {
  if (!isAuthenticated) {
    showToast(t('Please login first'))
    return '/login'
  }
})

// ✅ 在工具函数中使用
export function formatError(code: number): string {
  return t(`error.http[${code}]`)
}

// 获取 i18n 实例 (高级用法)
const i18n = getI18nInstance()
console.log(i18n.global.locale.value) // 'zh-CN'
```

**重要**:
- **Vue 组件中**: 推荐使用 `import { t } from '@dintal/i18n'` (符合项目规范,简洁统一)
- **非组件上下文**: 使用 `t()` from `@dintal/i18n` (Pinia Store、Router Guard、工具函数等)

**说明**: `t()` 是响应式的 (调用 `i18n.global.t()`),语言切换后自动更新。如需更多功能 (`locale`、`availableLocales` 等),可在组件中使用 `useI18n()` from `vue-i18n`。

### UI Adapters

#### `useNaiveUILocale()`

Naive UI 语言包适配器 (Desktop/Web PC)。

```typescript
import { useNaiveUILocale } from '@dintal/i18n/ui-adapters'

const {
  naiveLocale,      // Naive UI 语言包 (ComputedRef)
  naiveDateLocale   // Naive UI 日期语言包 (ComputedRef)
} = useNaiveUILocale()
```

#### `useVantLocale()`

Vant 语言包适配器 (Mobile/Web Mobile)。

```typescript
import { useVantLocale } from '@dintal/i18n/ui-adapters'

const {
  vantLocale  // Vant 语言包 (ComputedRef)
} = useVantLocale()
```

## 语言检测逻辑

降级策略:
1. **用户手动设置**: 从 Storage 读取用户上次选择的语言
2. **系统语言**: 使用 `usePreferredLanguages` 检测系统语言偏好列表
3. **默认中文**: 如果系统语言不支持,降级到 `zh-CN`

**注意**: 如果用户未手动设置语言,系统将自动跟随系统语言变化 (不保存到 Storage)。

## TypeScript 类型支持

翻译 key 自动补全和类型检查:

```typescript
// ✅ 正确的 key
t('Confirm')              // 类型检查通过
t('auth.login.title')     // 类型检查通过

// ❌ 错误的 key
t('invalid.key')          // TypeScript 错误
```

类型定义位于 `src/types/i18n.ts`。

## 翻译资源结构

```
packages/i18n/src/locales/
├── zh-CN/
│   ├── common.ts      # 扁平化高频词汇
│   ├── auth.ts        # 认证模块 (登录/登出/注册)
│   ├── error.ts       # 错误消息 (HTTP/表单/系统)
│   ├── mobile.ts      # 移动端专属 (Tabbar/Navbar/首页/文件/任务/数智员工/技能/个人中心)
│   ├── xnote.ts       # X Note 录音笔 (设备连接/信息/设置/文件管理)
│   ├── bluetooth.ts   # 蓝牙录音 (文件管理)
│   └── index.ts       # 聚合导出
└── en-US/
    ├── common.ts
    ├── auth.ts
    ├── error.ts
    ├── mobile.ts
    ├── xnote.ts
    ├── bluetooth.ts
    └── index.ts
```

## 依赖关系

```
@dintal/i18n
  ├── @dintal/common      # Logger、工具函数
  ├── @dintal/platform    # Storage 适配器
  ├── @vueuse/core        # usePreferredLanguages
  └── vue-i18n ^10.0.0    # 国际化核心库
```

## 最佳实践

### 1. 优先使用扁平化翻译

```typescript
// ✅ 推荐: 使用 common 中的扁平化高频词汇
t('Confirm')
t('Cancel')
t('Save')

// ❌ 避免: 为高频词汇创建嵌套结构
t('common.action.confirm')
```

### 2. 功能模块使用浅层嵌套

```typescript
// ✅ 推荐: 最多 2 层嵌套
t('auth.login.title')
t('error.http[401]')

// ❌ 避免: 过深的嵌套
t('modules.auth.pages.login.components.form.fields.username.placeholder')
```

### 3. 语言切换后立即生效

```typescript
// 语言切换会自动同步到:
// - vue-i18n 全局实例
// - Naive UI / Vant 组件库
// - 所有使用 useI18n() 的组件

await setLocale('en-US')
// 无需手动刷新页面或组件
```

### 4. 避免硬编码文本

```vue
<!-- ❌ 不好的做法 -->
<button>确认</button>

<!-- ✅ 好的做法 -->
<button>{{ t('Confirm') }}</button>
```

## 开发指南

### 添加新的翻译

1. 在 `src/locales/zh-CN/` 和 `src/locales/en-US/` 中添加翻译
2. 高频词汇添加到 `common.ts` (扁平化)
3. 功能模块添加到对应模块文件:
   - 认证相关 → `auth.ts`
   - 错误消息 → `error.ts`
   - 移动端专属 → `mobile.ts`
   - X Note 录音笔 → `xnote.ts`
   - 蓝牙录音 → `bluetooth.ts`
4. 运行 `pnpm build` 重新构建

### 构建

```bash
# 构建
pnpm build

# 重新构建 (清理后构建)
pnpm rebuild

# 类型检查
pnpm type-check

# 清理构建产物
pnpm clean
```

## 许可证

Private
