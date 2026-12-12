/**
 * Vant 主题配置
 *
 * 用于 Mobile 和 Web-Mobile 应用
 * 文档: https://vant-ui.github.io/vant/#/zh-CN/config-provider
 *
 * 使用方式:
 * ```vue
 * <van-config-provider :theme-vars-light="vantLightThemeVars" :theme-vars-dark="vantDarkThemeVars">
 *   <router-view />
 * </van-config-provider>
 * ```
 */

import type { ConfigProviderThemeVars } from 'vant'
import {
  baseColors,
  borderRadius,
  darkBaseColors,
  darkSemanticColors,
  fontFamily,
  fontSize,
  fontWeight,
  semanticColors,
  spacing
} from '../tokens'

/**
 * 亮色主题变量 (Light Theme)
 *
 * 完全复用 design tokens,确保与桌面端一致性
 * 对应 ConfigProvider 的 theme-vars-light 属性
 */
export const vantLightThemeVars: ConfigProviderThemeVars = {
  // ==================== 基础颜色 ====================
  black: '#000000',
  white: '#ffffff',
  // Vant gray 8级 → Design tokens grey 10级映射
  gray1: baseColors.grey[1], // #f7f8fa (最浅背景)
  gray2: baseColors.grey[2], // #f0f2f5 (浅背景)
  gray3: baseColors.grey[3], // #e4e7ed (边框)
  gray4: baseColors.grey[4], // #d7dbe3 (边框)
  gray5: baseColors.grey[5], // #cdd1da (次级文字)
  gray6: baseColors.grey[7], // #768093 (辅助文字,跳过grey-6)
  gray7: baseColors.grey[8], // #464c59 (次要文字)
  gray8: baseColors.grey[10], // #17191d (主要文字,使用最深色)

  // ==================== 主题色 ====================
  red: semanticColors.danger, // --van-red
  blue: semanticColors.primary, // --van-blue
  orange: semanticColors.warning, // --van-orange
  orangeDark: baseColors.yellow[7], // --van-orange-dark
  orangeLight: baseColors.yellow[1], // --van-orange-light
  green: semanticColors.success, // --van-green

  // ==================== 语义化颜色 ====================
  primaryColor: semanticColors.primary, // --van-primary-color
  successColor: semanticColors.success, // --van-success-color
  dangerColor: semanticColors.danger, // --van-danger-color
  warningColor: semanticColors.warning, // --van-warning-color

  // ==================== 文字色 ====================
  textColor: semanticColors.textPrimary, // --van-text-color
  textColor2: semanticColors.textSecondary, // --van-text-color-2
  textColor3: semanticColors.textTertiary, // --van-text-color-3

  // ==================== 背景色 ====================
  background: semanticColors.bgLayout, // --van-background (#f7f8fa)
  background2: semanticColors.bgContainer, // --van-background-2 (#ffffff)

  // ==================== 激活/禁用状态 ====================
  activeColor: semanticColors.bgSubtle, // --van-active-color
  activeOpacity: 0.6, // --van-active-opacity
  disabledOpacity: 0.5, // --van-disabled-opacity

  // ==================== 边框 ====================
  borderColor: semanticColors.borderLight, // --van-border-color
  borderWidth: '1px', // --van-border-width

  // ==================== 间距系统 ====================
  paddingBase: `${spacing[4]}px`, // --van-padding-base (4px)
  paddingXs: `${spacing[8]}px`, // --van-padding-xs (8px)
  paddingSm: `${spacing[12]}px`, // --van-padding-sm (12px)
  paddingMd: `${spacing[16]}px`, // --van-padding-md (16px)
  paddingLg: `${spacing[24]}px`, // --van-padding-lg (24px)
  paddingXl: `${spacing[32]}px`, // --van-padding-xl (32px)

  // ==================== 字体系统 ====================
  fontBold: fontWeight.semibold, // --van-font-bold (600)
  fontSizeXs: `${fontSize[10]}px`, // --van-font-size-xs (10px)
  fontSizeSm: `${fontSize[12]}px`, // --van-font-size-sm (12px)
  fontSizeMd: `${fontSize[14]}px`, // --van-font-size-md (14px)
  fontSizeLg: `${fontSize[16]}px`, // --van-font-size-lg (16px)
  lineHeightXs: '14px', // --van-line-height-xs
  lineHeightSm: '18px', // --van-line-height-sm
  lineHeightMd: '20px', // --van-line-height-md
  lineHeightLg: '22px', // --van-line-height-lg
  baseFont: fontFamily.base, // --van-base-font

  // ==================== 圆角系统 ====================
  radiusSm: '2px', // --van-radius-sm
  radiusMd: `${borderRadius.sm}px`, // --van-radius-md (4px)
  radiusLg: `${borderRadius.md}px`, // --van-radius-lg (8px)
  radiusMax: `${borderRadius.full}px`, // --van-radius-max (9999px)

  // ==================== 动画系统 ====================
  durationBase: '0.3s', // --van-duration-base
  durationFast: '0.2s', // --van-duration-fast
  easeOut: 'ease-out', // --van-ease-out
  easeIn: 'ease-in' // --van-ease-in
}

/**
 * 暗色主题变量 (Dark Theme)
 *
 * 复用 darkSemanticColors,确保与桌面端暗色模式一致性
 * 对应 ConfigProvider 的 theme-vars-dark 属性
 */
export const vantDarkThemeVars: ConfigProviderThemeVars = {
  // ==================== 基础颜色 (暗色模式反转) ====================
  black: '#000000',
  white: '#ffffff',
  // Vant gray 8级 → Design tokens darkGrey 10级映射 (暗色模式反转)
  gray1: darkBaseColors.grey[1], // #17191d (最深背景)
  gray2: darkBaseColors.grey[2], // #272e3b (深背景)
  gray3: darkBaseColors.grey[3], // #464c59 (边框)
  gray4: darkBaseColors.grey[4], // #5f5f60 (边框)
  gray5: darkBaseColors.grey[5], // #768093 (次级文字)
  gray6: darkBaseColors.grey[7], // #adb3be (辅助文字,跳过grey-6)
  gray7: darkBaseColors.grey[8], // #cdd1da (次要文字)
  gray8: darkBaseColors.grey[10], // #f7f8fa (主要文字,使用最浅色)

  // ==================== 主题色 (使用暗色色板) ====================
  red: darkSemanticColors.danger,
  blue: darkSemanticColors.primary,
  orange: darkSemanticColors.warning,
  orangeDark: darkBaseColors.yellow[7],
  orangeLight: darkBaseColors.yellow[1],
  green: darkSemanticColors.success,

  // ==================== 语义化颜色 ====================
  primaryColor: darkSemanticColors.primary,
  successColor: darkSemanticColors.success,
  dangerColor: darkSemanticColors.danger,
  warningColor: darkSemanticColors.warning,

  // ==================== 文字色 (浅色文字) ====================
  textColor: darkSemanticColors.textPrimary, // #f7f8fa
  textColor2: darkSemanticColors.textSecondary, // #cdd1da
  textColor3: darkSemanticColors.textTertiary, // #adb3be

  // ==================== 背景色 (深色背景) ====================
  background: darkSemanticColors.bgBase, // #000000
  background2: darkSemanticColors.bgContainer, // #000000

  // ==================== 激活/禁用状态 ====================
  activeColor: darkSemanticColors.bgSubtle, // #464c59
  activeOpacity: 0.6,
  disabledOpacity: 0.5,

  // ==================== 边框 ====================
  borderColor: darkSemanticColors.borderLight, // #464c59
  borderWidth: '1px',

  // ==================== 间距系统 ====================
  paddingBase: `${spacing[4]}px`,
  paddingXs: `${spacing[8]}px`,
  paddingSm: `${spacing[12]}px`,
  paddingMd: `${spacing[16]}px`,
  paddingLg: `${spacing[24]}px`,
  paddingXl: `${spacing[32]}px`,

  // ==================== 字体系统 ====================
  fontBold: fontWeight.semibold,
  fontSizeXs: `${fontSize[10]}px`,
  fontSizeSm: `${fontSize[12]}px`,
  fontSizeMd: `${fontSize[14]}px`,
  fontSizeLg: `${fontSize[16]}px`,
  lineHeightXs: '14px',
  lineHeightSm: '18px',
  lineHeightMd: '20px',
  lineHeightLg: '22px',
  baseFont: fontFamily.base,

  // ==================== 圆角系统 ====================
  radiusSm: '2px',
  radiusMd: `${borderRadius.sm}px`,
  radiusLg: `${borderRadius.md}px`,
  radiusMax: `${borderRadius.full}px`,

  // ==================== 动画系统 ====================
  durationBase: '0.3s',
  durationFast: '0.2s',
  easeOut: 'ease-out',
  easeIn: 'ease-in'
}
