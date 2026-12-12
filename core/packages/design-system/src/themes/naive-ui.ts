/**
 * Naive UI 主题配置
 *
 * 用于 Desktop 和 Web-PC 应用
 * 文档: https://www.naiveui.com/zh-CN/os-theme/docs/customize-theme
 */

import type { GlobalThemeOverrides } from 'naive-ui'
import {
  baseColors,
  borderRadius,
  boxShadow,
  darkBaseColors,
  darkBoxShadow,
  darkSemanticColors,
  fontFamily,
  fontSize,
  fontWeight,
  semanticColors
} from '../tokens'

/**
 * 公共组件配置 (与主题无关)
 *
 * 提取所有亮色和暗色主题都相同的配置,避免重复
 */
const commonComponentConfig: GlobalThemeOverrides = {
  Button: {
    // 字体
    fontSizeTiny: `${fontSize[12]}px`,
    fontSizeSmall: `${fontSize[14]}px`,
    fontSizeMedium: `${fontSize[14]}px`,
    fontSizeLarge: `${fontSize[16]}px`,

    // 高度
    heightTiny: '24px',
    heightSmall: '28px',
    heightMedium: '32px',
    heightLarge: '36px',

    // 圆角
    borderRadiusTiny: `${borderRadius.sm}px`,
    borderRadiusSmall: `${borderRadius.sm}px`,
    borderRadiusMedium: `${borderRadius.md}px`,
    borderRadiusLarge: `${borderRadius.md}px`,

    // 内边距
    paddingTiny: '0 12px',
    paddingSmall: '0 14px',
    paddingMedium: '0 16px',
    paddingLarge: '0 18px'
  },

  Input: {
    // 高度
    heightTiny: '24px',
    heightSmall: '28px',
    heightMedium: '32px',
    heightLarge: '36px',

    // 字体
    fontSizeTiny: `${fontSize[12]}px`,
    fontSizeSmall: `${fontSize[14]}px`,
    fontSizeMedium: `${fontSize[14]}px`,
    fontSizeLarge: `${fontSize[16]}px`,

    // 圆角
    borderRadius: `${borderRadius.md}px`
  },

  Dropdown: {
    borderRadius: `${borderRadius.dropdown}px`
  },

  Menu: {
    borderRadius: `${borderRadius.md}px`
  },

  Card: {
    borderRadius: `${borderRadius.lg}px`,
    titleFontWeight: String(fontWeight.semibold),
    paddingSmall: '16px',
    paddingMedium: '20px',
    paddingLarge: '24px',
    paddingHuge: '32px'
  },

  Modal: {
    borderRadius: `${borderRadius.xl}px`,
    titleFontWeight: String(fontWeight.semibold)
  },

  Dialog: {
    borderRadius: `${borderRadius.xl}px`,
    titleFontWeight: String(fontWeight.semibold)
  },

  Message: {
    borderRadius: `${borderRadius.md}px`
  },

  Notification: {
    borderRadius: `${borderRadius.lg}px`
  },

  Tag: {
    borderRadius: `${borderRadius.sm}px`,
    fontSizeTiny: `${fontSize[12]}px`,
    fontSizeSmall: `${fontSize[12]}px`,
    fontSizeMedium: `${fontSize[14]}px`,
    fontSizeLarge: `${fontSize[14]}px`,

    heightTiny: '18px',
    heightSmall: '22px',
    heightMedium: '24px',
    heightLarge: '28px'
  },

  Table: {
    borderRadius: `${borderRadius.lg}px`,
    thFontWeight: String(fontWeight.semibold)
  },

  Pagination: {
    itemBorderRadius: `${borderRadius.sm}px`
  },

  Tooltip: {
    borderRadius: `${borderRadius.md}px`
  },

  Popover: {
    borderRadius: `${borderRadius.dropdown}px`
  }
}

/**
 * 浅色主题 (Light Theme)
 */
export const naiveUILightTheme: GlobalThemeOverrides = {
  common: {
    // ==================== 颜色系统 ====================
    // 主题色
    primaryColor: semanticColors.primary,
    primaryColorHover: semanticColors.primaryHover,
    primaryColorPressed: semanticColors.primaryActive,
    primaryColorSuppl: semanticColors.primaryHover,

    // 信息色
    infoColor: semanticColors.info,
    infoColorHover: semanticColors.infoHover,
    infoColorPressed: semanticColors.infoActive,
    infoColorSuppl: semanticColors.infoHover,

    // 成功色
    successColor: semanticColors.success,
    successColorHover: semanticColors.successHover,
    successColorPressed: semanticColors.successActive,
    successColorSuppl: semanticColors.successHover,

    // 警告色
    warningColor: semanticColors.warning,
    warningColorHover: semanticColors.warningHover,
    warningColorPressed: semanticColors.warningActive,
    warningColorSuppl: semanticColors.warningHover,

    // 错误色
    errorColor: semanticColors.danger,
    errorColorHover: semanticColors.dangerHover,
    errorColorPressed: semanticColors.dangerActive,
    errorColorSuppl: semanticColors.dangerHover,

    // 文字色
    textColorBase: semanticColors.textPrimary,
    textColor1: semanticColors.textPrimary,
    textColor2: semanticColors.textSecondary,
    textColor3: semanticColors.textTertiary,
    textColorDisabled: semanticColors.textDisabled,
    placeholderColor: semanticColors.textQuaternary,
    placeholderColorDisabled: semanticColors.textDisabled,

    // 背景色
    bodyColor: semanticColors.bgBase,
    cardColor: semanticColors.bgContainer,
    modalColor: semanticColors.bgContainer,
    popoverColor: semanticColors.bgElevated,
    tableColor: semanticColors.bgContainer,
    tableHeaderColor: semanticColors.bgLayout,

    // 边框色
    borderColor: semanticColors.borderDefault,
    dividerColor: semanticColors.borderLight,
    closeColorHover: semanticColors.bgSubtle,
    closeColorPressed: semanticColors.borderLight,

    // ==================== 字体系统 ====================
    fontFamily: fontFamily.base,
    fontSizeTiny: `${fontSize[12]}px`,
    fontSizeSmall: `${fontSize[14]}px`,
    fontSizeMedium: `${fontSize[14]}px`,
    fontSizeLarge: `${fontSize[16]}px`,
    fontSizeHuge: `${fontSize[18]}px`,

    fontWeightStrong: String(fontWeight.semibold),

    // ==================== 圆角系统 ====================
    borderRadius: `${borderRadius.md}px`,
    borderRadiusSmall: `${borderRadius.sm}px`,

    // ==================== 阴影系统 ====================
    boxShadow1: boxShadow.xs,
    boxShadow2: boxShadow.sm,
    boxShadow3: boxShadow.md,

    // ==================== 高度系统 ====================
    heightTiny: '24px',
    heightSmall: '28px',
    heightMedium: '32px',
    heightLarge: '36px',
    heightHuge: '40px',

    // ==================== 动画系统 ====================
    cubicBezierEaseInOut: 'cubic-bezier(0.4, 0, 0.2, 1)',
    cubicBezierEaseOut: 'cubic-bezier(0, 0, 0.2, 1)',
    cubicBezierEaseIn: 'cubic-bezier(0.4, 0, 1, 1)'
  },

  // ==================== 组件级配置 (仅颜色差异) ====================

  Input: {
    ...commonComponentConfig.Input,
    boxShadowFocus: `0 0 0 2px ${baseColors.blue[2]}`
  },

  Select: {
    menuBoxShadow: boxShadow.lg
  },

  Dropdown: {
    ...commonComponentConfig.Dropdown,
    boxShadow: boxShadow.lg
  },

  Modal: {
    ...commonComponentConfig.Modal,
    boxShadow: boxShadow['2xl']
  },

  Dialog: {
    ...commonComponentConfig.Dialog,
    boxShadow: boxShadow['2xl']
  },

  Notification: {
    ...commonComponentConfig.Notification,
    boxShadow: boxShadow.xl
  },

  Tooltip: {
    ...commonComponentConfig.Tooltip,
    boxShadow: boxShadow.md,
    color: baseColors.grey[9],
    textColor: semanticColors.textInverse
  },

  Popover: {
    ...commonComponentConfig.Popover,
    boxShadow: boxShadow.lg
  },

  // 其他组件直接使用公共配置
  Button: commonComponentConfig.Button,
  Menu: commonComponentConfig.Menu,
  Card: commonComponentConfig.Card,
  Message: commonComponentConfig.Message,
  Tag: commonComponentConfig.Tag,
  Table: commonComponentConfig.Table,
  Pagination: commonComponentConfig.Pagination
}

/**
 * 暗色主题 (Dark Theme)
 */
export const naiveUIDarkTheme: GlobalThemeOverrides = {
  common: {
    // ==================== 颜色系统 (暗色版本) ====================
    // 主题色 - 使用暗色色板
    primaryColor: darkSemanticColors.primary,
    primaryColorHover: darkSemanticColors.primaryHover,
    primaryColorPressed: darkSemanticColors.primaryActive,
    primaryColorSuppl: darkSemanticColors.primaryHover,

    // 信息色
    infoColor: darkSemanticColors.info,
    infoColorHover: darkSemanticColors.infoHover,
    infoColorPressed: darkSemanticColors.infoActive,
    infoColorSuppl: darkSemanticColors.infoHover,

    // 成功色
    successColor: darkSemanticColors.success,
    successColorHover: darkSemanticColors.successHover,
    successColorPressed: darkSemanticColors.successActive,
    successColorSuppl: darkSemanticColors.successHover,

    // 警告色
    warningColor: darkSemanticColors.warning,
    warningColorHover: darkSemanticColors.warningHover,
    warningColorPressed: darkSemanticColors.warningActive,
    warningColorSuppl: darkSemanticColors.warningHover,

    // 错误色
    errorColor: darkSemanticColors.danger,
    errorColorHover: darkSemanticColors.dangerHover,
    errorColorPressed: darkSemanticColors.dangerActive,
    errorColorSuppl: darkSemanticColors.dangerHover,

    // 文字色 - 使用暗色色板 (浅色文字)
    textColorBase: darkSemanticColors.textPrimary,
    textColor1: darkSemanticColors.textPrimary,
    textColor2: darkSemanticColors.textSecondary,
    textColor3: darkSemanticColors.textTertiary,
    textColorDisabled: darkSemanticColors.textDisabled,
    placeholderColor: darkSemanticColors.textQuaternary,
    placeholderColorDisabled: darkSemanticColors.textDisabled,

    // 背景色 - 使用暗色色板 (深色背景)
    bodyColor: darkSemanticColors.bgBase,
    cardColor: darkSemanticColors.bgContainer,
    modalColor: darkSemanticColors.bgContainer,
    popoverColor: darkSemanticColors.bgElevated,
    tableColor: darkSemanticColors.bgContainer,
    tableHeaderColor: darkSemanticColors.bgLayout,

    // 边框色
    borderColor: darkSemanticColors.borderDefault,
    dividerColor: darkSemanticColors.borderLight,
    closeColorHover: darkSemanticColors.bgSubtle,
    closeColorPressed: darkSemanticColors.borderLight,

    // ==================== 字体系统 ====================
    fontFamily: fontFamily.base,
    fontSizeTiny: `${fontSize[12]}px`,
    fontSizeSmall: `${fontSize[14]}px`,
    fontSizeMedium: `${fontSize[14]}px`,
    fontSizeLarge: `${fontSize[16]}px`,
    fontSizeHuge: `${fontSize[18]}px`,

    fontWeightStrong: String(fontWeight.semibold),

    // ==================== 圆角系统 ====================
    borderRadius: `${borderRadius.md}px`,
    borderRadiusSmall: `${borderRadius.sm}px`,

    // ==================== 阴影系统 (暗色模式需要更深的阴影) ====================
    boxShadow1: darkBoxShadow.xs,
    boxShadow2: darkBoxShadow.sm,
    boxShadow3: darkBoxShadow.md,

    // ==================== 高度系统 ====================
    heightTiny: '24px',
    heightSmall: '28px',
    heightMedium: '32px',
    heightLarge: '36px',
    heightHuge: '40px',

    // ==================== 动画系统 ====================
    cubicBezierEaseInOut: 'cubic-bezier(0.4, 0, 0.2, 1)',
    cubicBezierEaseOut: 'cubic-bezier(0, 0, 0.2, 1)',
    cubicBezierEaseIn: 'cubic-bezier(0.4, 0, 1, 1)'
  },

  // ==================== 组件级配置 (仅颜色差异) ====================

  Input: {
    ...commonComponentConfig.Input,
    boxShadowFocus: `0 0 0 2px ${darkBaseColors.blue[2]}`
  },

  Select: {
    menuBoxShadow: darkBoxShadow.lg
  },

  Dropdown: {
    ...commonComponentConfig.Dropdown,
    boxShadow: darkBoxShadow.lg
  },

  Modal: {
    ...commonComponentConfig.Modal,
    boxShadow: darkBoxShadow['2xl']
  },

  Dialog: {
    ...commonComponentConfig.Dialog,
    boxShadow: darkBoxShadow['2xl']
  },

  Notification: {
    ...commonComponentConfig.Notification,
    boxShadow: darkBoxShadow.xl
  },

  Tooltip: {
    ...commonComponentConfig.Tooltip,
    boxShadow: darkBoxShadow.md,
    color: darkBaseColors.grey[9],
    textColor: darkSemanticColors.textInverse
  },

  Popover: {
    ...commonComponentConfig.Popover,
    boxShadow: darkBoxShadow.lg
  },

  // 其他组件直接使用公共配置
  Button: commonComponentConfig.Button,
  Menu: commonComponentConfig.Menu,
  Card: commonComponentConfig.Card,
  Message: commonComponentConfig.Message,
  Tag: commonComponentConfig.Tag,
  Table: commonComponentConfig.Table,
  Pagination: commonComponentConfig.Pagination
}
