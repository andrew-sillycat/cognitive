/**
 * I18n Plugin
 *
 * Vue I18n 插件封装,提供统一的国际化配置
 *
 * 特性:
 * - 集成 useLanguage Composable
 * - 自动从 Storage 加载语言配置
 * - 支持应用级翻译资源合并
 * - 自动同步语言变化到 vue-i18n
 */

import { createLogger } from '@dintal/common'
import type { App, Plugin } from 'vue'
import { watch } from 'vue'
import type { I18n, I18nOptions } from 'vue-i18n'
import { createI18n } from 'vue-i18n'
import { type SupportedLocale, useLanguage } from '../composables/useLanguage'
import { enUS, zhCN } from '../locales'

const logger = createLogger('I18nPlugin')

/**
 * I18n 插件配置选项
 */
export interface I18nPluginOptions {
  /**
   * 应用级自定义翻译资源
   * 将与包级翻译资源合并
   *
   * @example
   * {
   *   'zh-CN': { home: { title: '首页' } },
   *   'en-US': { home: { title: 'Home' } }
   * }
   */
  messages?: Record<SupportedLocale, Record<string, any>>

  /**
   * 降级语言
   * @default 'zh-CN'
   */
  fallbackLocale?: SupportedLocale

  /**
   * 是否使用 legacy API (Options API 模式)
   * @default false (使用 Composition API 模式)
   */
  legacy?: boolean

  /**
   * 是否全局注入 $t 等函数
   * @default true
   */
  globalInjection?: boolean

  /**
   * 其他 vue-i18n 配置选项
   */
  i18nOptions?: Partial<I18nOptions>
}

/**
 * 全局 i18n 实例 (单例)
 */
let i18nInstance: I18n | null = null

/**
 * I18n 插件
 *
 * @example
 * // 在 main.ts 中使用
 * import { I18nPlugin } from '@dintal/i18n'
 * import mobileMessages from './locales'
 *
 * const app = createApp(App)
 *
 * // 异步初始化 I18n
 * await I18nPlugin.install(app, {
 *   messages: mobileMessages,
 *   fallbackLocale: 'zh-CN'
 * })
 *
 * app.mount('#app')
 */
export const I18nPlugin: Plugin<I18nPluginOptions[]> = {
  async install(app: App, options: I18nPluginOptions = {}) {
    const { locale, initLocale } = useLanguage()

    logger.info('Initializing I18n plugin...')

    // 1. 初始化语言 (从 Storage/系统语言)
    await initLocale()

    logger.info('Locale initialized:', { locale: locale.value })

    // 2. 合并翻译资源 (包级 + 应用级)
    const messages = {
      'zh-CN': { ...zhCN, ...(options.messages?.['zh-CN'] || {}) },
      'en-US': { ...enUS, ...(options.messages?.['en-US'] || {}) }
    }

    logger.debug('Messages merged:', {
      hasAppMessages: !!options.messages,
      locales: Object.keys(messages)
    })

    // 3. 创建 I18n 实例
    i18nInstance = createI18n({
      locale: locale.value,
      fallbackLocale: options.fallbackLocale || 'zh-CN',
      legacy: options.legacy ?? false, // 使用 Composition API 模式
      globalInjection: options.globalInjection ?? true,
      messages: messages as any, // 类型断言,避免复杂的类型推断
      // 合并用户自定义配置
      ...options.i18nOptions
    }) as any

    logger.info('I18n instance created', {
      locale: locale.value,
      fallbackLocale: options.fallbackLocale || 'zh-CN',
      legacy: options.legacy ?? false
    })

    // 4. 安装到 Vue 应用
    app.use(i18nInstance as any)

    // 5. 监听语言变化,同步到 vue-i18n
    watch(
      locale,
      newLocale => {
        if (i18nInstance?.global) {
          // 兼容 Composition API 和 Legacy API
          if (typeof i18nInstance.global.locale === 'string') {
            // Legacy API
            ;(i18nInstance.global as any).locale = newLocale
          } else {
            // Composition API
            i18nInstance.global.locale.value = newLocale
          }
          logger.info('I18n locale synced:', { locale: newLocale })
        }
      },
      { immediate: false }
    )

    logger.info('I18n plugin installed successfully')
  }
}

/**
 * 获取 I18n 实例
 *
 * 用于在非组件上下文中使用 I18n (如 Pinia Store、工具函数等)
 *
 * @returns {I18n} I18n 实例
 * @throws {Error} 如果 I18n 插件未安装
 *
 * @example
 * import { getI18nInstance } from '@dintal/i18n/plugins'
 *
 * const i18n = getI18nInstance()
 * const message = i18n.global.t('common.action.confirm')
 */
export function getI18nInstance(): I18n {
  if (!i18nInstance) {
    throw new Error('[I18n] Plugin not installed. Please install I18nPlugin in main.ts.')
  }
  return i18nInstance
}

/**
 * 在非组件上下文中使用翻译函数
 *
 * @param {string} key - 翻译键名
 * @param {Record<string, any>} [values] - 插值参数
 * @returns {string} 翻译后的文本
 *
 * @example
 * import { t } from '@dintal/i18n/plugins'
 *
 * const message = t('common.action.confirm')
 * const greeting = t('home.greeting', { name: 'Alice' })
 */
export function t(key: string, values?: Record<string, any>): string {
  const i18n = getI18nInstance()
  // @ts-expect-error - vue-i18n 类型推断过于复杂
  return i18n.global.t(key, values) as string
}
