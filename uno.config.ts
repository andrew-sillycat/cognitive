import {
  defineConfig,
  presetAttributify,
  presetIcons,
  presetTypography,
  presetWebFonts,
  presetWind3,
  transformerDirectives,
  transformerVariantGroup
} from 'unocss'

export default defineConfig({
  presets: [
    presetAttributify(),
    presetIcons({
      warn: true
    }),
    presetTypography(),
    presetWebFonts(),
    presetWind3()
  ],

  theme: {
    // ==================== 颜色系统 ====================
    // 使用 CSS 变量引用,自动支持主题切换 (亮色/暗色)
    // 使用方式:
    //   - 文本颜色: text-primary, text-danger, text-success
    //   - 背景颜色: bg-primary, bg-warning-light
    //   - 边框颜色: border-danger, border-success
    //   - 基础色板: text-blue-6, bg-red-1, border-grey-10
    colors: {
      // 语义化颜色（引用 variables.css）
      primary: 'var(--color-primary)',
      danger: 'var(--color-danger)',
      warning: 'var(--color-warning)',
      success: 'var(--color-success)',
      info: 'var(--color-info)',

      // 基础色板（引用 variables.css，支持梯度 1-14）
      blue: {
        1: 'var(--blue-1)',
        2: 'var(--blue-2)',
        3: 'var(--blue-3)',
        4: 'var(--blue-4)',
        5: 'var(--blue-5)',
        6: 'var(--blue-6)',
        7: 'var(--blue-7)',
        8: 'var(--blue-8)',
        9: 'var(--blue-9)',
        10: 'var(--blue-10)'
      },
      red: {
        1: 'var(--red-1)',
        2: 'var(--red-2)',
        3: 'var(--red-3)',
        4: 'var(--red-4)',
        5: 'var(--red-5)',
        6: 'var(--red-6)',
        7: 'var(--red-7)',
        8: 'var(--red-8)',
        9: 'var(--red-9)',
        10: 'var(--red-10)'
      },
      green: {
        1: 'var(--green-1)',
        2: 'var(--green-2)',
        3: 'var(--green-3)',
        4: 'var(--green-4)',
        5: 'var(--green-5)',
        6: 'var(--green-6)',
        7: 'var(--green-7)',
        8: 'var(--green-8)',
        9: 'var(--green-9)',
        10: 'var(--green-10)'
      },
      yellow: {
        1: 'var(--yellow-1)',
        2: 'var(--yellow-2)',
        3: 'var(--yellow-3)',
        4: 'var(--yellow-4)',
        5: 'var(--yellow-5)',
        6: 'var(--yellow-6)',
        7: 'var(--yellow-7)',
        8: 'var(--yellow-8)',
        9: 'var(--yellow-9)',
        10: 'var(--yellow-10)'
      },
      grey: {
        1: 'var(--grey-1)',
        2: 'var(--grey-2)',
        3: 'var(--grey-3)',
        4: 'var(--grey-4)',
        5: 'var(--grey-5)',
        6: 'var(--grey-6)',
        7: 'var(--grey-7)',
        8: 'var(--grey-8)',
        9: 'var(--grey-9)',
        10: 'var(--grey-10)'
      }
    },

    // ==================== 间距系统 ====================
    // 使用 CSS 变量引用，自动适配响应式断点
    // 桌面端: px 单位，移动端 (<768px): rem 单位（variables.css @media 自动切换）
    // 使用方式:
    //   - 语义化: p-md, m-lg, gap-xl (自动响应断点)
    //   - 数值化: p-12, m-20, gap-40 (通过 rules 动态生成)
    spacing: {
      // 语义化间距（引用 CSS 变量）
      xs: 'var(--spacing-xs)',
      sm: 'var(--spacing-sm)',
      md: 'var(--spacing-md)',
      lg: 'var(--spacing-lg)',
      xl: 'var(--spacing-xl)',
      '2xl': 'var(--spacing-2xl)'
    },

    // ==================== 字体系统 ====================
    // 使用 CSS 变量引用，自动适配响应式断点
    // 桌面端: px 单位，移动端 (<768px): rem 单位（variables.css @media 自动切换）
    // 使用方式:
    //   - 语义化: text-base, text-lg, text-2xl (映射到常用字号)
    //   - 数值化: text-14, text-18, text-24 (通过 rules 动态生成)
    fontSize: {
      // 语义化字号（引用 CSS 变量，自动响应断点）
      xs: 'var(--font-size-12)',
      sm: 'var(--font-size-14)',
      base: 'var(--font-size-14)',
      lg: 'var(--font-size-16)',
      xl: 'var(--font-size-18)',
      '2xl': 'var(--font-size-20)',
      '3xl': 'var(--font-size-24)'
    },

    // ==================== 字重系统 ====================
    // 使用 CSS 变量引用
    // 使用方式: font-regular, font-medium, font-semibold, font-bold
    fontWeight: {
      regular: 'var(--font-weight-regular)',
      medium: 'var(--font-weight-medium)',
      semibold: 'var(--font-weight-semibold)',
      bold: 'var(--font-weight-bold)'
    },

    // ==================== 圆角系统 ====================
    // 使用 CSS 变量引用
    // 使用方式:
    //   - 语义化: rounded-md, rounded-lg, rounded-xl
    //   - 数值化: rounded-4, rounded-12 (通过 rules 动态生成)
    //   - 特殊场景: rounded-dropdown (下拉菜单)
    borderRadius: {
      // 语义化圆角（引用 CSS 变量）
      xs: 'var(--radius-xs)',
      sm: 'var(--radius-sm)',
      md: 'var(--radius-md)',
      lg: 'var(--radius-lg)',
      xl: 'var(--radius-xl)',
      '2xl': 'var(--radius-2xl)',
      full: 'var(--radius-full)',

      // 特殊场景
      dropdown: 'var(--radius-dropdown)'
    },

    // ==================== 阴影系统 ====================
    // 使用 CSS 变量引用,自动适配主题
    // 使用方式: shadow-md, shadow-lg, shadow-xl
    boxShadow: {
      xs: 'var(--shadow-xs)',
      sm: 'var(--shadow-sm)',
      md: 'var(--shadow-md)',
      lg: 'var(--shadow-lg)',
      xl: 'var(--shadow-xl)',
      '2xl': 'var(--shadow-2xl)'
    },

    // ==================== Z-index 层级 ====================
    // 使用 CSS 变量引用
    // 使用方式: z-dropdown, z-modal, z-tooltip
    zIndex: {
      dropdown: 'var(--z-dropdown)',
      sticky: 'var(--z-sticky)',
      'modal-backdrop': 'var(--z-modal-backdrop)',
      modal: 'var(--z-modal)',
      popover: 'var(--z-popover)',
      tooltip: 'var(--z-tooltip)',
      toast: 'var(--z-toast)'
    }
  },

  // ==================== 自定义规则 ====================
  rules: [
    // ==================== 数值间距规则 ====================
    // 使用 CSS 变量，自动适配响应式断点
    // 使用方式:
    //   - padding: p-12, pt-12, pb-12, pl-12, pr-12, px-12, py-12
    //   - margin: m-12, mt-12, mb-12, ml-12, mr-12, mx-12, my-12
    //   - gap: gap-12
    // 支持的数值: 0/2/4/6/8/10/12/14/16/18/20/22/24/26/28/30/32/34/36/38/40/42/44/46/48/64/80
    [
      /^p([tblrxy])?-(\d+)$/,
      ([, direction, num]) => {
        const validSizes = [
          '0',
          '2',
          '4',
          '6',
          '8',
          '10',
          '12',
          '14',
          '16',
          '18',
          '20',
          '22',
          '24',
          '26',
          '28',
          '30',
          '32',
          '34',
          '36',
          '38',
          '40',
          '42',
          '44',
          '46',
          '48',
          '64',
          '80'
        ]
        if (!validSizes.includes(num!)) return

        const value = `var(--spacing-${num})`
        const directionMap: Record<string, any> = {
          t: { 'padding-top': value },
          b: { 'padding-bottom': value },
          l: { 'padding-left': value },
          r: { 'padding-right': value },
          x: { 'padding-left': value, 'padding-right': value },
          y: { 'padding-top': value, 'padding-bottom': value }
        }

        return direction ? directionMap[direction] : { padding: value }
      }
    ],
    [
      /^m([tblrxy])?-(\d+)$/,
      ([, direction, num]) => {
        const validSizes = [
          '0',
          '2',
          '4',
          '6',
          '8',
          '10',
          '12',
          '14',
          '16',
          '18',
          '20',
          '22',
          '24',
          '26',
          '28',
          '30',
          '32',
          '34',
          '36',
          '38',
          '40',
          '42',
          '44',
          '46',
          '48',
          '64',
          '80'
        ]
        if (!validSizes.includes(num!)) return

        const value = `var(--spacing-${num})`
        const directionMap: Record<string, any> = {
          t: { 'margin-top': value },
          b: { 'margin-bottom': value },
          l: { 'margin-left': value },
          r: { 'margin-right': value },
          x: { 'margin-left': value, 'margin-right': value },
          y: { 'margin-top': value, 'margin-bottom': value }
        }

        return direction ? directionMap[direction] : { margin: value }
      }
    ],
    [
      /^gap-(\d+)$/,
      ([, num]) => {
        const validSizes = [
          '0',
          '2',
          '4',
          '6',
          '8',
          '10',
          '12',
          '14',
          '16',
          '18',
          '20',
          '22',
          '24',
          '26',
          '28',
          '30',
          '32',
          '34',
          '36',
          '38',
          '40',
          '42',
          '44',
          '46',
          '48',
          '64',
          '80'
        ]
        if (!validSizes.includes(num!)) return
        return { gap: `var(--spacing-${num})` }
      }
    ],

    // ==================== 数值字体大小规则 ====================
    // 使用 CSS 变量，自动适配响应式断点
    // 使用方式: text-14, text-18, text-24 (桌面: px, 移动: rem)
    // 支持的数值: 10/11/12/14/16/18/20/22/24/26/28/30
    // 自动关联行高: text-14 → font-size: 14px, line-height: 20px
    [
      /^text-(\d+)$/,
      ([, num]) => {
        const validSizes = ['10', '11', '12', '14', '16', '18', '20', '22', '24', '26', '28', '30']
        if (!validSizes.includes(num!)) return
        return {
          'font-size': `var(--font-size-${num})`,
          'line-height': `var(--line-height-${num})`
        }
      }
    ],

    // ==================== 数值字体大小规则（展示文本） ====================
    // 用于标题、文档编辑器等需要更大行高的场景
    // 使用方式: text-show-16, text-show-20, text-show-24
    // 支持的数值: 16/18/20/24
    [
      /^text-show-(\d+)$/,
      ([, num]) => {
        const validSizes = ['16', '18', '20', '24']
        if (!validSizes.includes(num!)) return
        return {
          'font-size': `var(--font-size-${num})`,
          'line-height': `var(--line-height-show-${num})`
        }
      }
    ],

    // ==================== 数值圆角规则 ====================
    // 使用 CSS 变量
    // 使用方式: rounded-4, rounded-8, rounded-12
    // 支持的数值: 4/6/8/12/16/20/24
    [
      /^rounded-(\d+)$/,
      ([, num]) => {
        const validSizes = ['4', '6', '8', '12', '16', '20', '24']
        if (!validSizes.includes(num!)) return
        const radiusMap: Record<string, string> = {
          4: 'var(--radius-xs)',
          6: 'var(--radius-sm)',
          8: 'var(--radius-md)',
          12: 'var(--radius-lg)',
          16: 'var(--radius-dropdown)',
          20: 'var(--radius-xl)',
          24: 'var(--radius-2xl)'
        }
        return { 'border-radius': radiusMap[num!] }
      }
    ],

    // ==================== 安全区域规则 ====================
    // 用于适配移动端刘海屏、底部安全区域等
    // CSS 变量回退机制: 优先使用 --safe-area-inset-*（Capacitor 原生设置），
    //                   Web 环境自动回退到 env(safe-area-inset-*)
    // 使用方式:
    //   - 纯安全区域: pt-safe, pb-safe, pl-safe, pr-safe, px-safe, py-safe
    //   - 安全区域 + 额外间距: pt-safe-20, px-safe-12, py-safe-16 (安全区域 + var(--spacing-{num}))
    // 注意: 工具类 (.safe-area-top) 与 UnoCSS 规则功能相同,可任选使用
    // 支持的数值: 0/2/4/6/8/10/12/14/16/18/20/22/24/26/28/30/32/34/36/38/40/42/44/46/48/64/80
    [
      /^p([tblrxy])-safe$/,
      ([, direction]) => {
        const directionMap: Record<string, any> = {
          t: {
            'padding-top': 'var(--safe-area-inset-top, env(safe-area-inset-top))'
          },
          b: {
            'padding-bottom': 'var(--safe-area-inset-bottom, env(safe-area-inset-bottom))'
          },
          l: {
            'padding-left': 'var(--safe-area-inset-left, env(safe-area-inset-left))'
          },
          r: {
            'padding-right': 'var(--safe-area-inset-right, env(safe-area-inset-right))'
          },
          x: {
            'padding-left': 'var(--safe-area-inset-left, env(safe-area-inset-left))',
            'padding-right': 'var(--safe-area-inset-right, env(safe-area-inset-right))'
          },
          y: {
            'padding-top': 'var(--safe-area-inset-top, env(safe-area-inset-top))',
            'padding-bottom': 'var(--safe-area-inset-bottom, env(safe-area-inset-bottom))'
          }
        }

        return directionMap[direction!]
      }
    ],

    // ==================== 安全区域 + 额外间距规则 ====================
    // 用于在安全区域基础上添加额外间距
    // 使用方式: pt-safe-20, pb-safe-16, px-safe-12, py-safe-24
    // 生成结果: calc(var(--safe-area-inset-*) + var(--spacing-{num}))
    [
      /^p([tblrxy])-safe-(\d+)$/,
      ([, direction, num]) => {
        const validSizes = [
          '0',
          '2',
          '4',
          '6',
          '8',
          '10',
          '12',
          '14',
          '16',
          '18',
          '20',
          '22',
          '24',
          '26',
          '28',
          '30',
          '32',
          '34',
          '36',
          '38',
          '40',
          '42',
          '44',
          '46',
          '48',
          '64',
          '80'
        ]
        if (!validSizes.includes(num!)) return

        const spacing = `var(--spacing-${num})`
        const directionMap: Record<string, any> = {
          t: {
            'padding-top': `calc(var(--safe-area-inset-top, env(safe-area-inset-top)) + ${spacing})`
          },
          b: {
            'padding-bottom': `calc(var(--safe-area-inset-bottom, env(safe-area-inset-bottom)) + ${spacing})`
          },
          l: {
            'padding-left': `calc(var(--safe-area-inset-left, env(safe-area-inset-left)) + ${spacing})`
          },
          r: {
            'padding-right': `calc(var(--safe-area-inset-right, env(safe-area-inset-right)) + ${spacing})`
          },
          x: {
            'padding-left': `calc(var(--safe-area-inset-left, env(safe-area-inset-left)) + ${spacing})`,
            'padding-right': `calc(var(--safe-area-inset-right, env(safe-area-inset-right)) + ${spacing})`
          },
          y: {
            'padding-top': `calc(var(--safe-area-inset-top, env(safe-area-inset-top)) + ${spacing})`,
            'padding-bottom': `calc(var(--safe-area-inset-bottom, env(safe-area-inset-bottom)) + ${spacing})`
          }
        }

        return directionMap[direction!]
      }
    ]
  ],

  // ==================== 快捷类（Shortcuts） ====================
  // 组合多个 UnoCSS 原子类,提供语义化的布局快捷方式
  shortcuts: {
    // ==================== Flex 布局系统 ====================
    // 使用方式:
    //   - 基础容器: f-row (水平排列), f-column (垂直排列)
    //   - 弹性列: f-col (flex-1), f-shrink-0 (固定宽度)
    //   - 固定宽度: f-col-50 (50%), f-col-33 (33.33%), f-col-25 (25%)
    //   - 对齐方式: f-center (全居中), f-row-between (两端对齐), f-col-center (垂直居中)

    // 基础布局容器
    'f-row': 'flex flex-row flex-wrap box-border',
    'f-column': 'flex flex-col box-border',
    'f-col': 'flex-1 box-border min-w-0',
    'f-shrink-0': 'flex-shrink-0',

    // 固定宽度列
    'f-col-100': 'w-full! box-border',
    'f-col-90': 'w-90%! box-border',
    'f-col-80': 'w-80%! box-border',
    'f-col-75': 'w-75%! box-border',
    'f-col-70': 'w-70%! box-border',
    'f-col-67': 'w-2/3! box-border',
    'f-col-60': 'w-60%! box-border',
    'f-col-50': 'w-1/2! box-border',
    'f-col-45': 'w-45%! box-border',
    'f-col-40': 'w-40%! box-border',
    'f-col-33': 'w-1/3! box-border',
    'f-col-30': 'w-30%! box-border',
    'f-col-25': 'w-1/4! box-border',
    'f-col-20': 'w-1/5! box-border',
    'f-col-15': 'w-15%! box-border',
    'f-col-10': 'w-10%! box-border',

    // 全居中
    'f-center': 'flex items-center justify-center box-border',

    // 主轴对齐 (justify-content)
    'f-row-left': 'flex justify-start box-border',
    'f-row-center': 'flex justify-center box-border',
    'f-row-right': 'flex justify-end box-border',
    'f-row-between': 'flex justify-between box-border',
    'f-row-around': 'flex justify-around box-border',

    // 交叉轴对齐 (align-items)
    'f-col-top': 'flex items-start box-border',
    'f-col-center': 'flex items-center box-border',
    'f-col-bottom': 'flex items-end box-border',
    'f-col-baseline': 'flex items-baseline box-border',
    'f-col-stretch': 'flex items-stretch box-border',

    // 多行对齐 (align-content)
    'f-content-stretch': 'content-stretch',
    'f-content-top': 'content-start',
    'f-content-center': 'content-center',
    'f-content-bottom': 'content-end',
    'f-content-between': 'content-between',
    'f-content-around': 'content-around',

    // ==================== Grid 布局系统 ====================
    // 使用方式:
    //   - 基础容器: g (grid 容器)
    //   - 列宽设置: g-cols-2 (2列), g-cols-12 (12列), g-cols-auto (自动列宽)
    //   - 对齐方式: g-items-center (垂直居中), g-justify-center (水平居中)
    //   - 常用布局: g-layout-center (全居中), g-layout-sidebar (侧边栏布局)

    // 基础网格容器
    g: 'grid box-border',

    // 列宽设置
    'g-cols-auto': 'grid-cols-[auto]',
    'g-cols-min': 'grid-cols-[min-content]',
    'g-cols-max': 'grid-cols-[max-content]',
    'g-cols-fit': 'grid-cols-[fit-content(100%)]',
    'g-cols-2': 'grid-cols-2',
    'g-cols-3': 'grid-cols-3',
    'g-cols-4': 'grid-cols-4',
    'g-cols-6': 'grid-cols-6',
    'g-cols-12': 'grid-cols-12',

    // 行高设置
    'g-rows-auto': 'grid-rows-[auto]',
    'g-rows-min': 'grid-rows-[min-content]',
    'g-rows-max': 'grid-rows-[max-content]',
    'g-rows-fit': 'grid-rows-[fit-content(100%)]',

    // 项目对齐 (align-items)
    'g-items-start': 'items-start',
    'g-items-center': 'items-center',
    'g-items-end': 'items-end',
    'g-items-stretch': 'items-stretch',
    'g-items-baseline': 'items-baseline',

    // 项目对齐 (justify-items)
    'g-justify-start': 'justify-items-start',
    'g-justify-center': 'justify-items-center',
    'g-justify-end': 'justify-items-end',
    'g-justify-stretch': 'justify-items-stretch',

    // 内容对齐 (align-content)
    'g-content-start': 'content-start',
    'g-content-center': 'content-center',
    'g-content-end': 'content-end',
    'g-content-between': 'content-between',
    'g-content-around': 'content-around',
    'g-content-evenly': 'content-evenly',
    'g-content-stretch': 'content-stretch',

    // 自动流
    'g-auto-flow-row': 'grid-flow-row',
    'g-auto-flow-col': 'grid-flow-col',
    'g-auto-flow-dense': 'grid-flow-dense',

    // 常用布局模板
    'g-layout-center': 'grid place-items-center min-h-full',
    'g-layout-sidebar': 'grid grid-cols-[var(--sidebar-width,250px)_1fr] min-h-full',
    'g-layout-header': 'grid grid-rows-[var(--header-height,auto)_1fr] min-h-full',

    // ==================== 文本溢出省略 ====================
    // 单行文本溢出省略
    truncate: 'overflow-hidden text-ellipsis whitespace-nowrap',
    // 多行文本溢出省略 (需要配合 line-clamp-{n} 使用)
    'truncate-multi': 'overflow-hidden text-ellipsis',

    // ==================== 多行文本省略 ====================
    // 2-5 行文本溢出省略
    'line-clamp-2': 'line-clamp-2',
    'line-clamp-3': 'line-clamp-3',
    'line-clamp-4': 'line-clamp-4',
    'line-clamp-5': 'line-clamp-5',

    // ==================== 可访问性工具 ====================
    // 视觉隐藏,但保留屏幕阅读器可访问性
    'sr-only': 'absolute w-1px h-1px p-0 -m-1px overflow-hidden whitespace-nowrap border-0',
    'not-sr-only': 'static w-auto h-auto p-0 m-0 overflow-visible whitespace-normal',

    // ==================== 滚动行为 ====================
    // 平滑滚动
    'scroll-smooth': 'scroll-smooth',
    // 隐藏滚动条 (需配合自定义样式)
    'scrollbar-hidden': 'scrollbar-hide',

    // ==================== 用户交互 ====================
    // 用户选择控制
    'select-none': 'select-none',
    'select-text': 'select-text',
    'select-all': 'select-all',
    // 指针事件控制
    'pointer-events-none': 'pointer-events-none',
    'pointer-events-auto': 'pointer-events-auto',

    // ==================== 长宽比容器 ====================
    // 16:9 视频比例
    'aspect-16-9': 'aspect-video',
    // 4:3 传统比例
    'aspect-4-3': 'aspect-4/3',
    // 1:1 正方形
    'aspect-square': 'aspect-square'
  },

  // Transformers (支持 @apply 指令和变体组语法)
  transformers: [
    transformerDirectives(), // 支持 @apply 指令
    transformerVariantGroup() // 支持 hover:(text-red bg-blue) 语法
  ]
})
