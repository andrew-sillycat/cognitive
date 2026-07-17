/**
 * @dintal/i18n - 国际化支持
 *
 * 提供跨平台统一的国际化方案
 */

// ==================== Composables ====================
export { SUPPORTED_LOCALES, type SupportedLocale, useLanguage } from './composables'
// ==================== Locales ====================
export { enUS, zhCN } from './locales'
// ==================== Plugins ====================
export { getI18nInstance, I18nPlugin, type I18nPluginOptions, t } from './plugins'
// ==================== Types ====================
export type { MessageSchema } from './types'
// ==================== UI Adapters ====================
export { useNaiveUILocale, useVantLocale } from './ui-adapters'
