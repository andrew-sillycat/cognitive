# @dintal/design-system

设计系统 - Design Tokens、主题配置和共享样式。

## 📦 包信息

- **版本**: 1.0.0
- **类型**: 私有包 (monorepo 内部使用)
- **数据源**: `docs/design/figma-variables-manual.md`

## 🎯 设计理念

`@dintal/design-system` 提供统一的设计规范和主题系统：

- **CSS 变量系统**: 677 行完整的设计令牌定义（颜色梯度、间距、字体、圆角、阴影）
- **TypeScript Tokens**: 类型安全的设计令牌，用于 Naive UI/Vant 主题配置和 JS 运行时
- **主题系统**: 明暗主题自动切换，颜色自动反转
- **响应式适配**: 移动端 rem、大屏 px 放大
- **UI 框架集成**: Naive UI (Desktop/Web-PC) + Vant (Mobile) 主题配置

## ✨ 核心功能

### 1. CSS 变量系统 (variables.css)

**完整的设计令牌定义**，基于 Figma 设计规范生成。

#### 1.1 颜色系统

**基础色板 - 梯度色（10 级）**

```css
/* 每种颜色提供 10 级梯度 (1=最浅, 10=最深) */
--red-1 到 --red-10
--orange-1 到 --orange-10
--yellow-1 到 --yellow-10
--green-1 到 --green-10
--teal-1 到 --teal-10
--cyan-1 到 --cyan-10
--light-blue-1 到 --light-blue-10
--blue-1 到 --blue-10 (主题色)
--deepblue-1 到 --deepblue-10
--purple-1 到 --purple-10
--grey-1 到 --grey-10
--warm-grey-1 到 --warm-grey-10
```

**语义化颜色（自动映射基础色板）**

```css
/* 主题色 */
--color-primary: var(--blue-6);           /* #0057ff */
--color-primary-light: var(--blue-1);
--color-primary-hover: var(--blue-5);
--color-primary-active: var(--blue-7);

/* 文字色 */
--color-text-primary: var(--grey-10);     /* Level 1 主文字 */
--color-text-secondary: var(--grey-8);    /* Level 2 主次文字 */
--color-text-tertiary: var(--grey-7);     /* Level 3 辅助文字 */
--color-text-quaternary: var(--grey-6);   /* Level 4 次要文字 */
--color-text-disabled: var(--grey-5);     /* Level 5 置灰 */
--color-text-inverse: var(--white);       /* 反色文字 */

/* 背景色 */
--color-bg-base: var(--white);            /* 基础背景 */
--color-bg-container: var(--white);       /* 容器背景 */
--color-bg-layout: var(--grey-1);         /* 页面布局背景 */
--color-bg-elevated: var(--grey-2);       /* 浮层背景 */
--color-bg-subtle: var(--grey-3);         /* 微妙背景 */

/* 边框色 */
--color-border-light: var(--grey-3);      /* 浅色边框 */
--color-border-default: var(--grey-4);    /* 默认边框 */
--color-border-strong: var(--grey-6);     /* 强调边框 */

/* 功能色 */
--color-danger: var(--red-6);             /* 危险/错误 */
--color-warning: var(--yellow-6);         /* 警告 */
--color-success: var(--green-6);          /* 成功 */
--color-info: var(--blue-6);              /* 信息 */
--color-link: var(--blue-7);              /* 链接 */
```

#### 1.2 字体系统

```css
/* 字体家族 */
--font-family-base: 'PingFang SC', -apple-system, BlinkMacSystemFont, ...;

/* 字体大小 (10px - 30px) */
--font-size-10: 10px;
--font-size-12: 12px;
--font-size-14: 14px;
--font-size-16: 16px;
--font-size-18: 18px;
--font-size-20: 20px;
--font-size-24: 24px;
--font-size-30: 30px;

/* 行高 - 常规文本 */
--line-height-14: 20px;
--line-height-16: 22px;
--line-height-18: 26px;

/* 行高 - 展示文本（标题、文档编辑器） */
--line-height-show-14: 24px;
--line-height-show-16: 28px;
--line-height-show-20: 36px;

/* 字重 */
--font-weight-regular: 400;
--font-weight-medium: 500;
--font-weight-semibold: 600;
--font-weight-bold: 700;
```

#### 1.3 间距系统

```css
/* 基础间距 (2px 递增，支持精细间距控制) */
--spacing-0: 0;
--spacing-2: 2px;
--spacing-4: 4px;
--spacing-6: 6px;
--spacing-8: 8px;
--spacing-10: 10px;
--spacing-12: 12px;
--spacing-16: 16px;
--spacing-20: 20px;
--spacing-24: 24px;
--spacing-32: 32px;
--spacing-48: 48px;
--spacing-64: 64px;
--spacing-80: 80px;

/* 语义化间距（引用基础数值变量） */
--spacing-xs: var(--spacing-4);
--spacing-sm: var(--spacing-8);
--spacing-md: var(--spacing-16);
--spacing-lg: var(--spacing-24);
--spacing-xl: var(--spacing-32);
--spacing-2xl: var(--spacing-48);
```

#### 1.4 圆角系统

```css
/* 圆角 (根据元素高度选择) */
--radius-xs: 4px;       /* h ≤ 14 (图片、标签) */
--radius-sm: 6px;       /* 14 < h ≤ 22 (图片、标签、按钮) */
--radius-md: 8px;       /* 22 < h ≤ 30 (图片、标签、按钮) */
--radius-lg: 12px;      /* 30 < h ≤ 64 (卡片、按钮、输入框) */
--radius-dropdown: 16px; /* 下拉菜单 */
--radius-xl: 20px;      /* h > 64 (卡片、弹窗) */
--radius-2xl: 24px;     /* 页面分区 */
--radius-full: 9999px;  /* 全圆角（胶囊按钮） */
```

#### 1.5 阴影系统

```css
/* 阴影 - 亮色模式 */
--shadow-xs: 0 1px 2px rgba(0, 0, 0, 0.05);
--shadow-sm: 0 2px 4px rgba(0, 0, 0, 0.08);
--shadow-md: 0 4px 8px rgba(0, 0, 0, 0.1);
--shadow-lg: 0 8px 16px rgba(0, 0, 0, 0.12);
--shadow-xl: 0 12px 24px rgba(0, 0, 0, 0.15);
--shadow-2xl: 0 16px 32px rgba(0, 0, 0, 0.18);
```

#### 1.6 动画系统

```css
/* 缓动函数 */
--ease-in: cubic-bezier(0.4, 0, 1, 1);
--ease-out: cubic-bezier(0, 0, 0.2, 1);
--ease-in-out: cubic-bezier(0.4, 0, 0.2, 1);

/* 动画时长 */
--duration-instant: 100ms;
--duration-fast: 150ms;
--duration-normal: 250ms;
--duration-slow: 350ms;
```

#### 1.7 Z-index 层级

```css
--z-dropdown: 1000;
--z-sticky: 1020;
--z-modal-backdrop: 1040;
--z-modal: 1050;
--z-popover: 1060;
--z-tooltip: 1070;
--z-toast: 1080;
```

### 2. 暗色模式 (Dark Mode)

**自动颜色反转**：通过 `:root[data-theme='dark']` 或 `.dark` 类自动切换。

```css
/* 暗色模式下，基础色板自动反转 */
:root[data-theme='dark'] {
  --grey-1: #17191d;   /* 深灰背景 */
  --grey-10: #f7f8fa;  /* 浅灰文字 */
  --blue-6: #266eff;   /* 更亮的主题色 */

  /* 阴影更深 */
  --shadow-md: 0 4px 8px rgba(0, 0, 0, 0.5);
}
```

**语义化颜色自动继承基础色板反转**，无需额外覆盖。

### 3. 响应式适配

#### 3.1 移动端适配 (≤ 768px)

```css
@media (max-width: 768px) {
  :root {
    /* 字体大小转为 rem (基于 16px = 1rem) */
    --font-size-12: 0.75rem;   /* 12px / 16 */
    --font-size-14: 0.875rem;  /* 14px / 16 */
    --font-size-16: 1rem;      /* 16px / 16 */

    /* 间距转为 rem */
    --spacing-8: 0.5rem;       /* 8px / 16 */
    --spacing-16: 1rem;        /* 16px / 16 */
  }
}
```

#### 3.2 大屏适配 (≥ 3000px)

```css
@media (min-width: 3000px) {
  :root {
    /* 字体大小放大 */
    --font-size-12: 14px;
    --font-size-14: 16px;
    --font-size-16: 18px;
  }
}
```

### 4. TypeScript Design Tokens (tokens/index.ts)

**类型安全的设计令牌**，用于 Naive UI/Vant 主题配置和 JavaScript 运行时。

```typescript
import {
  baseColors,           // 基础色板（亮色）
  darkBaseColors,       // 基础色板（暗色）
  semanticColors,       // 语义化颜色（亮色）
  darkSemanticColors,   // 语义化颜色（暗色）
  fontSize,             // 字体大小
  spacing,              // 间距
  borderRadius,         // 圆角
  boxShadow,            // 阴影
  zIndex                // 层级
} from '@dintal/design-system'

// 使用示例
const primaryColor = baseColors.blue[6]  // '#0057ff'
const textColor = semanticColors.textPrimary  // '#17191d'
```

### 5. 主题切换 (useTheme)

```vue
<script setup lang="ts">
import { useTheme } from '@dintal/design-system'

const { theme, toggleTheme, setTheme } = useTheme()

// 切换主题
toggleTheme()

// 设置主题
setTheme('dark')  // 'light' | 'dark'
</script>

<template>
  <button @click="toggleTheme">
    当前主题: {{ theme }}
  </button>
</template>
```

### 6. UI 框架主题配置

#### 6.1 Naive UI 主题 (Desktop + Web-PC)

```typescript
import { naiveUILightTheme, naiveUIDarkTheme } from '@dintal/design-system'
import { NConfigProvider } from 'naive-ui'

// 使用示例
<NConfigProvider :theme="theme === 'dark' ? naiveUIDarkTheme : naiveUILightTheme">
  <YourApp />
</NConfigProvider>
```

#### 6.2 Vant 主题 (Mobile + Web-Mobile)

```typescript
import { vantLightThemeVars, vantDarkThemeVars } from '@dintal/design-system'
import { ConfigProvider } from 'vant'

// 使用示例
<ConfigProvider :theme-vars="theme === 'dark' ? vantDarkThemeVars : vantLightThemeVars">
  <YourApp />
</ConfigProvider>
```

### 7. 图标系统 (SvgIcon)

#### 7.1 iconfont 图标（平台通用图标）

来自阿里 iconfont 平台的图标资源，已本地化存储。

```vue
<script setup>
import { SvgIcon } from '@dintal/design-system'
</script>

<template>
  <!-- 基础使用 -->
  <SvgIcon name="close_linear" />

  <!-- 自定义尺寸和颜色 -->
  <SvgIcon name="view_linear" size="24" color="var(--color-primary)" />

  <!-- 无障碍支持 -->
  <SvgIcon
    name="delete_linear"
    aria-label="删除"
    :aria-hidden="false"
  />
</template>
```

**Props 说明**:

| 属性 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `name` | `string` | - | 图标名称（必填）|
| `prefix` | `string` | `'icon'` | 图标前缀 |
| `size` | `string \| number` | `'1em'` | 图标尺寸，数字会转为 px |
| `color` | `string` | `'currentColor'` | 图标颜色，支持任何 CSS 颜色值 |
| `role` | `string` | `'img'` | ARIA role 属性 |
| `ariaHidden` | `boolean` | `false` | ARIA hidden 属性 |
| `ariaLabel` | `string` | - | ARIA label 属性 |

#### 7.2 自定义 SVG 图标

将自定义 SVG 文件放入 `packages/design-system/src/assets/svg/` 目录，会自动扫描并生成图标。

**文件结构**:
```
packages/design-system/src/assets/svg/
├── custom-logo.svg      # 使用: <SvgIcon name="custom-logo" />
├── user/
│   └── avatar.svg       # 使用: <SvgIcon name="user-avatar" />
└── common/
    └── search.svg       # 使用: <SvgIcon name="common-search" />
```

**命名规则**:
- 根目录文件: `icon-[name]`
- 子目录文件: `icon-[dir]-[name]`

**添加新图标**:
1. 将 SVG 文件放入 `packages/design-system/src/assets/svg/`
2. 重启开发服务器（Vite 会自动扫描）
3. 使用 `<SvgIcon name="文件名" />` 引用

**注意事项**:
- SVG 文件会在构建时内联到 HTML
- 推荐使用单色图标（可通过 `color` prop 控制颜色）
- 避免在 SVG 中硬编码颜色，使用 `currentColor`

## 📂 目录结构

```
packages/design-system/
├── src/
│   ├── styles/              # 样式文件
│   │   ├── variables.css    # CSS 变量定义（677 行，核心文件）
│   │   ├── global.css       # 全局样式（含 mutual 样式）
│   │   ├── mixins.scss      # SCSS mixins
│   │   └── utilities.css    # 工具类
│   ├── tokens/              # TypeScript Design Tokens
│   │   └── index.ts         # 类型安全的设计令牌（649 行）
│   ├── themes/              # UI 框架主题配置
│   │   ├── index.ts         # 主题导出
│   │   ├── naive-ui.ts      # Naive UI 主题配置
│   │   └── vant.ts          # Vant 主题配置
│   ├── composables/         # Vue Composables
│   │   └── useTheme.ts      # 主题切换
│   ├── components/          # 组件
│   │   ├── SvgIcon.vue      # SVG 图标组件
│   │   └── types.ts         # 组件类型定义
│   ├── assets/              # 静态资源
│   │   ├── iconfont.js      # iconfont 图标资源
│   │   └── svg/             # 自定义 SVG 图标目录
│   └── index.ts             # 主入口
├── package.json
├── tsconfig.json
└── README.md
```

## 📖 使用示例

### 完整示例

```vue
<script setup lang="ts">
import { useTheme, SvgIcon, semanticColors } from '@dintal/design-system'

const { theme, toggleTheme } = useTheme()

// 使用 TypeScript tokens
console.log('主题色:', semanticColors.primary)
</script>

<template>
  <div class="app">
    <button @click="toggleTheme">
      <SvgIcon name="theme_linear" />
      切换到 {{ theme === 'light' ? '深色' : '浅色' }} 模式
    </button>
  </div>
</template>

<style lang="scss" scoped>
.app {
  /* 使用 CSS 变量 */
  padding: var(--spacing-md);
  background: var(--color-bg-base);
  color: var(--color-text-primary);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-md);

  button {
    padding: var(--spacing-8) var(--spacing-16);
    background: var(--color-primary);
    color: var(--color-text-inverse);
    border-radius: var(--radius-sm);
    font-size: var(--font-size-14);
    font-weight: var(--font-weight-medium);
    transition: all var(--duration-fast) var(--ease-out);

    &:hover {
      background: var(--color-primary-hover);
    }
  }
}
</style>
```

## 🎨 设计规范

### 颜色使用规范

1. **优先使用语义化颜色**：`--color-primary` 而非 `--blue-6`
2. **文字色分级使用**：
   - Level 1 (`--color-text-primary`): 标题、重要文字
   - Level 2 (`--color-text-secondary`): 正文、主次文字
   - Level 3 (`--color-text-tertiary`): 辅助文字、说明
   - Level 4 (`--color-text-quaternary`): 次要文字、占位符
   - Level 5 (`--color-text-disabled`): 禁用状态
3. **背景色分层使用**：
   - `--color-bg-base`: 页面基础背景
   - `--color-bg-container`: 卡片容器背景
   - `--color-bg-layout`: 页面布局背景
   - `--color-bg-elevated`: 浮层背景（Modal、Dropdown）

### 间距使用规范

1. **优先使用语义化间距**：`--spacing-md` 而非 `--spacing-16`
2. **间距选择建议**：
   - `xs` (4px): 紧凑间距（图标与文字）
   - `sm` (8px): 小间距（表单元素内边距）
   - `md` (16px): 标准间距（卡片内边距）
   - `lg` (24px): 大间距（区块间距）
   - `xl` (32px): 超大间距（页面分区）

### 圆角使用规范

根据元素高度选择合适的圆角：
- `h ≤ 14px`: `--radius-xs` (4px)
- `14px < h ≤ 22px`: `--radius-sm` (6px)
- `22px < h ≤ 30px`: `--radius-md` (8px)
- `30px < h ≤ 64px`: `--radius-lg` (12px)
- `h > 64px`: `--radius-xl` (20px)

## 🔧 开发指南

### 修改设计令牌

1. **修改 CSS 变量**：编辑 `src/styles/variables.css`
2. **同步 TypeScript Tokens**：编辑 `src/tokens/index.ts`
3. **更新 UI 框架主题**：编辑 `src/themes/naive-ui.ts` 和 `src/themes/vant.ts`

### 添加新颜色

```css
/* 1. 在 variables.css 中添加基础色板 */
:root {
  --new-color-1: #xxx;
  --new-color-6: #xxx;
  --new-color-10: #xxx;
}

/* 2. 添加语义化颜色 */
:root {
  --color-new: var(--new-color-6);
}

/* 3. 在暗色模式中添加反转颜色 */
:root[data-theme='dark'] {
  --new-color-1: #xxx;
  --new-color-10: #xxx;
}
```

```typescript
// 4. 在 tokens/index.ts 中同步
export const baseColors = {
  newColor: {
    1: '#xxx',
    6: '#xxx',
    10: '#xxx'
  }
}

export const semanticColors = {
  new: baseColors.newColor[6]
}
```

## 📄 许可证

私有包，仅供 de-client 项目内部使用。
