/**
 * 设计令牌 (Design Tokens)
 *
 * TypeScript 形式的设计决策,用于:
 * - Naive UI / Vant 主题配置
 * - JavaScript 运行时动态计算
 * - 图表库配置 (ECharts, Chart.js)
 *
 * 注意: 这些值应与 styles/variables.css 保持一致
 */

// ==================== 颜色系统 ====================

/**
 * 基础色板 - 梯度色
 */
export const baseColors = {
  red: {
    1: '#ffece8',
    2: '#fdcac0',
    3: '#fca998',
    4: '#fa8871',
    5: '#f9674a',
    6: '#f74724',
    7: '#cc3416',
    8: '#a2250c',
    9: '#771704',
    10: '#4d0d00'
  },
  orange: {
    1: '#fff3e8',
    2: '#ffddba',
    3: '#ffc58b',
    4: '#ffae5d',
    5: '#ff962e',
    6: '#ff8000',
    7: '#d26900',
    8: '#a65300',
    9: '#793d00',
    10: '#4d2700'
  },
  yellow: {
    1: '#fff8e8',
    2: '#fdebbf',
    3: '#fcdf96',
    4: '#fad26d',
    5: '#f9c645',
    6: '#fab70b',
    7: '#cc9813',
    8: '#a2770a',
    9: '#775604',
    10: '#4d3700'
  },
  green: {
    1: '#e8fff2',
    2: '#b0f2ce',
    3: '#7de5ac',
    4: '#4ed78c',
    5: '#25ca6f',
    6: '#00bd55',
    7: '#00a148',
    8: '#00853c',
    9: '#00692f',
    10: '#004d23'
  },
  teal: {
    1: '#e8fffe',
    2: '#b0f2f0',
    3: '#7de6e2',
    4: '#4fd9d4',
    5: '#25cdc7',
    6: '#00c0b9',
    7: '#00a39e',
    8: '#008682',
    9: '#006966',
    10: '#004d4a'
  },
  cyan: {
    1: '#e8faff',
    2: '#b4e8f7',
    3: '#83d8f0',
    4: '#55c8e8',
    5: '#29b9e1',
    6: '#00aad9',
    7: '#008fb6',
    8: '#007393',
    9: '#005870',
    10: '#003c4d'
  },
  lightBlue: {
    1: '#e8f3ff',
    2: '#baddff',
    3: '#8bc5ff',
    4: '#5daeff',
    5: '#2e96ff',
    6: '#0080ff',
    7: '#0069d2',
    8: '#0053a6',
    9: '#003d79',
    10: '#00274d'
  },
  blue: {
    1: '#e8f0ff',
    2: '#bad1ff',
    3: '#8bb2ff',
    4: '#5d93ff',
    5: '#2e74ff',
    6: '#0057ff',
    7: '#0046d2',
    8: '#0037a6',
    9: '#002879',
    10: '#001a4d'
  },
  deepblue: {
    1: '#eae8ff',
    2: '#cbc5fe',
    3: '#aaa1fd',
    4: '#8b7efd',
    5: '#6c5cfc',
    6: '#4c39fb',
    7: '#3423cf',
    8: '#2213a4',
    9: '#120778',
    10: '#08004d'
  },
  purple: {
    1: '#f6e8ff',
    2: '#e4befb',
    3: '#d195f7',
    4: '#c06df4',
    5: '#af46f0',
    6: '#9f21ec',
    7: '#8115c4',
    8: '#640b9c',
    9: '#490474',
    10: '#2f004d'
  },
  grey: {
    1: '#f7f8fa',
    2: '#f0f2f5',
    3: '#e4e7ed',
    4: '#d7dbe3',
    5: '#cdd1da',
    6: '#adb3be',
    7: '#768093',
    8: '#464c59',
    9: '#272e3b',
    10: '#17191d'
  },
  warmGrey: {
    1: '#faf9f7',
    2: '#f3f2f1',
    3: '#eae8e5',
    4: '#dedbd7',
    5: '#ccc7c2',
    6: '#a9a6a2',
    7: '#7e7b77',
    8: '#4f4c49',
    9: '#2c2a26',
    10: '#171614'
  }
} as const

/**
 * 暗色基础色板 - 梯度色
 *
 * 从 variables.css 的 :root[data-theme='dark'] 提取
 * 用于暗色主题的 Naive UI / Vant 配置
 *
 * 注意: 暗色模式下的主题色应该比亮色模式更亮,以确保在深色背景上有足够对比度
 */
export const darkBaseColors = {
  red: {
    1: '#4d0d00',
    2: '#771a07',
    3: '#a22b13',
    4: '#cc4024',
    5: '#f75a3a',
    6: '#f9674a',
    7: '#fa8972',
    8: '#fcab9b',
    9: '#fdcdc4',
    10: '#fff2ef'
  },
  orange: {
    1: '#4d2700',
    2: '#793f04',
    3: '#a6580a',
    4: '#d27313',
    5: '#ff8f1f',
    6: '#ff9226',
    7: '#ffab57',
    8: '#ffc387',
    9: '#ffdbb8',
    10: '#fff3e8'
  },
  yellow: {
    1: '#4d3700',
    2: '#775604',
    3: '#a2780f',
    4: '#cc9b1f',
    5: '#f7c034',
    6: '#f9c644',
    7: '#fad26c',
    8: '#fcdf95',
    9: '#fdebbe',
    10: '#fff8e8'
  },
  green: {
    1: '#004d23',
    2: '#046931',
    3: '#0b8542',
    4: '#13a153',
    5: '#1ebd66',
    6: '#28ca71',
    7: '#52d78e',
    8: '#80e5ad',
    9: '#b3f2cf',
    10: '#ebfff4'
  },
  teal: {
    1: '#004d4a',
    2: '#046966',
    3: '#0b8682',
    4: '#14a39e',
    5: '#1fc0ba',
    6: '#29cdc8',
    7: '#52d9d4',
    8: '#81e6e3',
    9: '#b3f2f0',
    10: '#ebfffe'
  },
  cyan: {
    1: '#003c4d',
    2: '#035870',
    3: '#097593',
    4: '#1092b6',
    5: '#1ab0d9',
    6: '#22b8e1',
    7: '#4fc7e8',
    8: '#7fd8f0',
    9: '#b2e8f7',
    10: '#e8faff'
  },
  lightBlue: {
    1: '#00274d',
    2: '#043f79',
    3: '#0a58a6',
    4: '#1373d2',
    5: '#1f8fff',
    6: '#2692ff',
    7: '#57abff',
    8: '#87c3ff',
    9: '#b8dbff',
    10: '#e8f3ff'
  },
  blue: {
    1: '#001a4d',
    2: '#042b79',
    3: '#0a3ea6',
    4: '#1353d2',
    5: '#1f6bff',
    6: '#266eff', // 暗色主题色 - 比亮色 #0057ff 更亮
    7: '#578fff',
    8: '#87afff',
    9: '#b8d0ff',
    10: '#e8f0ff'
  },
  deepblue: {
    1: '#08004d',
    2: '#120778',
    3: '#2416a4',
    4: '#3d2dcf',
    5: '#5c4bfb',
    6: '#6f5ffc',
    7: '#8f83fd',
    8: '#afa6fd',
    9: '#cfcafe',
    10: '#f1efff'
  },
  purple: {
    1: '#2f004d',
    2: '#4a0674',
    3: '#67119c',
    4: '#8621c4',
    5: '#a736ec',
    6: '#af46f0',
    7: '#c16ef4',
    8: '#d297f7',
    9: '#e5c1fb',
    10: '#f8edff'
  },
  grey: {
    1: '#17191d', // 深灰背景 (暗色模式)
    2: '#272e3b',
    3: '#464c59',
    4: '#5f5f60',
    5: '#768093',
    6: '#929293',
    7: '#adb3be',
    8: '#cdd1da',
    9: '#e4e7ed',
    10: '#f7f8fa' // 浅灰文字 (暗色模式)
  },
  warmGrey: {
    1: '#171614',
    2: '#2c2a26',
    3: '#4f4c49',
    4: '#60605f',
    5: '#7e7b77',
    6: '#939392',
    7: '#a9a6a2',
    8: '#ccc7c2',
    9: '#eae8e5',
    10: '#faf9f7'
  }
} as const

/**
 * 语义化颜色
 *
 * 引用 baseColors 基础色板,确保颜色系统的一致性和可维护性
 */
export const semanticColors = {
  // 主题色 - 蓝色系
  primary: baseColors.blue[6],
  primaryLight: baseColors.blue[1],
  primaryHover: baseColors.blue[5],
  primaryActive: baseColors.blue[7],

  // 文字色 - 灰色系
  textPrimary: baseColors.grey[10],
  textSecondary: baseColors.grey[8],
  textTertiary: baseColors.grey[7],
  textQuaternary: baseColors.grey[6],
  textDisabled: baseColors.grey[5],
  textInverse: '#ffffff',

  // 背景色 - 白色 + 灰色系
  bgBase: '#ffffff',
  bgContainer: '#ffffff',
  bgLayout: baseColors.grey[1],
  bgElevated: baseColors.grey[2],
  bgSubtle: baseColors.grey[3],

  // 边框色 - 灰色系
  borderLight: baseColors.grey[3],
  borderDefault: baseColors.grey[4],
  borderStrong: baseColors.grey[6],

  // 功能色 - 红色系
  danger: baseColors.red[6],
  dangerLight: baseColors.red[1],
  dangerHover: baseColors.red[5],
  dangerActive: baseColors.red[7],

  // 功能色 - 黄色系
  warning: baseColors.yellow[6],
  warningLight: baseColors.yellow[1],
  warningHover: baseColors.yellow[5],
  warningActive: baseColors.yellow[7],

  // 功能色 - 绿色系
  success: baseColors.green[6],
  successLight: baseColors.green[1],
  successHover: baseColors.green[5],
  successActive: baseColors.green[7],

  // 功能色 - 蓝色系 (与主题色相同)
  info: baseColors.blue[6],
  infoLight: baseColors.blue[1],
  infoHover: baseColors.blue[5],
  infoActive: baseColors.blue[7],

  // 链接色 - 蓝色系
  link: baseColors.blue[7],
  linkHover: baseColors.blue[5],
  linkActive: baseColors.blue[7]
} as const

/**
 * 暗色语义化颜色
 *
 * 引用 darkBaseColors 基础色板,用于暗色主题
 * 确保颜色系统的一致性和可维护性
 */
export const darkSemanticColors = {
  // 主题色 - 蓝色系 (使用更亮的颜色)
  primary: darkBaseColors.blue[6],
  primaryLight: darkBaseColors.blue[1],
  primaryHover: darkBaseColors.blue[5],
  primaryActive: darkBaseColors.blue[7],

  // 文字色 - 灰色系 (反转)
  textPrimary: darkBaseColors.grey[10], // 浅色文字
  textSecondary: darkBaseColors.grey[8],
  textTertiary: darkBaseColors.grey[7],
  textQuaternary: darkBaseColors.grey[6],
  textDisabled: darkBaseColors.grey[5],
  textInverse: '#000000',

  // 背景色 - 深色系 (反转)
  bgBase: '#000000', // 深色背景
  bgContainer: '#000000',
  bgLayout: darkBaseColors.grey[1],
  bgElevated: darkBaseColors.grey[2],
  bgSubtle: darkBaseColors.grey[3],

  // 边框色 - 灰色系
  borderLight: darkBaseColors.grey[3],
  borderDefault: darkBaseColors.grey[4],
  borderStrong: darkBaseColors.grey[6],

  // 功能色 - 红色系
  danger: darkBaseColors.red[6],
  dangerLight: darkBaseColors.red[1],
  dangerHover: darkBaseColors.red[5],
  dangerActive: darkBaseColors.red[7],

  // 功能色 - 黄色系
  warning: darkBaseColors.yellow[6],
  warningLight: darkBaseColors.yellow[1],
  warningHover: darkBaseColors.yellow[5],
  warningActive: darkBaseColors.yellow[7],

  // 功能色 - 绿色系
  success: darkBaseColors.green[6],
  successLight: darkBaseColors.green[1],
  successHover: darkBaseColors.green[5],
  successActive: darkBaseColors.green[7],

  // 功能色 - 蓝色系 (与主题色相同)
  info: darkBaseColors.blue[6],
  infoLight: darkBaseColors.blue[1],
  infoHover: darkBaseColors.blue[5],
  infoActive: darkBaseColors.blue[7],

  // 链接色 - 蓝色系
  link: darkBaseColors.blue[7],
  linkHover: darkBaseColors.blue[5],
  linkActive: darkBaseColors.blue[7]
} as const

// ==================== 字体系统 ====================

/**
 * 字体家族
 */
export const fontFamily = {
  base: "'PingFang SC', -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Helvetica Neue', Arial, 'Noto Sans', sans-serif"
} as const

/**
 * 字体大小 (px)
 */
export const fontSize = {
  10: 10,
  11: 11,
  12: 12,
  14: 14,
  16: 16,
  18: 18,
  20: 20,
  22: 22,
  24: 24,
  26: 26,
  28: 28,
  30: 30
} as const

/**
 * 行高 (px)
 */
export const lineHeight = {
  10: 14,
  11: 16,
  12: 16,
  14: 20,
  16: 22,
  18: 26,
  20: 28,
  22: 32,
  24: 34,
  26: 36,
  28: 40,
  30: 42
} as const

/**
 * 字重
 */
export const fontWeight = {
  regular: 400,
  medium: 500,
  semibold: 600,
  bold: 700
} as const

// ==================== 圆角系统 ====================

/**
 * 圆角 (px)
 */
export const borderRadius = {
  xs: 4,
  sm: 6,
  md: 8,
  lg: 12,
  dropdown: 16,
  xl: 20,
  '2xl': 24,
  full: 9999
} as const

// ==================== 间距系统 ====================

/**
 * 基础间距 (px)
 */
export const spacing = {
  0: 0,
  2: 2,
  4: 4,
  6: 6,
  8: 8,
  10: 10,
  12: 12,
  14: 14,
  16: 16,
  18: 18,
  20: 20,
  22: 22,
  24: 24,
  26: 26,
  28: 28,
  30: 30,
  32: 32,
  34: 34,
  36: 36,
  38: 38,
  40: 40,
  42: 42,
  44: 44,
  46: 46,
  48: 48,
  64: 64,
  80: 80
} as const

/**
 * 语义化间距 (映射到基础间距)
 */
export const semanticSpacing = {
  xs: 4,
  sm: 8,
  md: 16,
  lg: 24,
  xl: 32,
  '2xl': 48
} as const

// ==================== 阴影系统 ====================

/**
 * 阴影 - 亮色模式
 */
export const boxShadow = {
  xs: '0 1px 2px rgba(0, 0, 0, 0.05)',
  sm: '0 2px 4px rgba(0, 0, 0, 0.08)',
  md: '0 4px 8px rgba(0, 0, 0, 0.1)',
  lg: '0 8px 16px rgba(0, 0, 0, 0.12)',
  xl: '0 12px 24px rgba(0, 0, 0, 0.15)',
  '2xl': '0 16px 32px rgba(0, 0, 0, 0.18)'
} as const

/**
 * 阴影 - 暗色模式
 *
 * 暗色模式需要更深的阴影以确保层次感
 */
export const darkBoxShadow = {
  xs: '0 1px 2px rgba(0, 0, 0, 0.3)',
  sm: '0 2px 4px rgba(0, 0, 0, 0.4)',
  md: '0 4px 8px rgba(0, 0, 0, 0.5)',
  lg: '0 8px 16px rgba(0, 0, 0, 0.6)',
  xl: '0 12px 24px rgba(0, 0, 0, 0.7)',
  '2xl': '0 16px 32px rgba(0, 0, 0, 0.8)'
} as const

// ==================== 动画系统 ====================

/**
 * 缓动函数
 */
export const easing = {
  easeIn: 'cubic-bezier(0.4, 0, 1, 1)',
  easeOut: 'cubic-bezier(0, 0, 0.2, 1)',
  easeInOut: 'cubic-bezier(0.4, 0, 0.2, 1)'
} as const

/**
 * 动画时长 (ms)
 */
export const duration = {
  instant: 100,
  fast: 150,
  normal: 250,
  slow: 350
} as const

// ==================== Z-index 层级 ====================

/**
 * Z-index 层级
 */
export const zIndex = {
  dropdown: 1000,
  sticky: 1020,
  modalBackdrop: 1040,
  modal: 1050,
  popover: 1060,
  tooltip: 1070,
  toast: 1080
} as const

// ==================== 导出聚合 ====================

/**
 * 所有设计令牌
 */
export const tokens = {
  baseColors,
  semanticColors,
  darkBaseColors,
  darkSemanticColors,
  fontFamily,
  fontSize,
  lineHeight,
  fontWeight,
  borderRadius,
  spacing,
  semanticSpacing,
  boxShadow,
  darkBoxShadow,
  easing,
  duration,
  zIndex
} as const
