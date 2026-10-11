/**
 * 语言管理 Composable
 *
 * 基于 VueUse usePreferredLanguages 实现,提供语言检测和切换功能
 * 语言配置会自动持久化到 @dintal/platform Storage
 *
 * 特性:
 * - 自动检测系统语言偏好 (支持多语言降级)
 * - 持久化语言配置 (跨平台 Storage 适配器)
 * - 全局单例模式 (类似 useTheme)
 * - 降级策略: 用户设置 → 系统语言 → 默认中文
 *
 * 文档:
 * - https://vueuse.org/core/usePreferredLanguages/
 */

import { createLogger } from '@dintal/common'
import { storage } from '@dintal/platform'
import { usePreferredLanguages } from '@vueuse/core'
import { computed, ref } from 'vue'

const logger = createLogger('I18n')

/**
 * Storage 键名
 */
const STORAGE_KEY = 'locale-language'

/** Language preference storage must never block the application bootstrap. */
const STORAGE_READ_TIMEOUT_MS = 1000

/**
 * 支持的语言列表
 */
export const SUPPORTED_LOCALES = ['zh-CN', 'en-US'] as const

/**
 * 支持的语言类型
 */
export type SupportedLocale = (typeof SUPPORTED_LOCALES)[number]

/**
 * 全局响应式语言状态 (单例模式)
 */
const currentLocale = ref<SupportedLocale>('zh-CN')
const isInitialized = ref(false)

async function readStoredLocale(): Promise<SupportedLocale | null> {
  let timeoutId: ReturnType<typeof setTimeout> | undefined

  try {
    return await Promise.race([
      storage.getItem<SupportedLocale>(STORAGE_KEY),
      new Promise<null>(resolve => {
        timeoutId = setTimeout(() => {
          logger.warn('Locale storage read timed out; falling back to the system locale')
          resolve(null)
        }, STORAGE_READ_TIMEOUT_MS)
      })
    ])
  } finally {
    if (timeoutId) clearTimeout(timeoutId)
  }
}

/**
 * 语言管理 Composable
 *
 * 提供语言检测、切换和持久化功能
 *
 * @returns {Object} 语言相关的响应式状态和方法
 * @returns {ComputedRef<SupportedLocale>} locale - 当前语言
 * @returns {Ref<boolean>} isInitialized - 是否已初始化
 * @returns {Function} initLocale - 初始化语言 (从 Storage 或系统语言)
 * @returns {Function} setLocale - 切换语言 (并持久化到 Storage)
 * @returns {Function} detectSystemLocale - 检测系统语言
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { useLanguage } from '@dintal/i18n'
 *
 * const { locale, setLocale, initLocale } = useLanguage()
 *
 * // 初始化 (通常在 main.ts 中调用)
 * await initLocale()
 *
 * // 切换语言
 * await setLocale('en-US')
 * </script>
 *
 * <template>
 *   <div>当前语言: {{ locale }}</div>
 *   <button @click="setLocale('en-US')">English</button>
 *   <button @click="setLocale('zh-CN')">中文</button>
 * </template>
 * ```
 */
export function useLanguage() {
  // 使用 VueUse usePreferredLanguages 获取浏览器语言偏好列表
  // 例如: ['zh-CN', 'en-US', 'ja-JP']
  const systemLanguages = usePreferredLanguages()

  /**
   * 检测系统语言
   *
   * 遍历用户配置的语言偏好列表,找到第一个支持的语言
   * 如果没有匹配的语言,降级到默认中文
   *
   * @returns {SupportedLocale} 系统语言或默认语言
   */
  function detectSystemLocale(): SupportedLocale {
    // 查找第一个支持的语言
    const preferred = systemLanguages.value.find(lang => {
      // 规范化语言代码: zh_CN → zh-CN
      const normalized = lang.replace('_', '-')
      return SUPPORTED_LOCALES.includes(normalized as SupportedLocale)
    })

    if (preferred) {
      const locale = preferred.replace('_', '-') as SupportedLocale
      logger.info('Detected system locale:', {
        locale,
        systemLanguages: systemLanguages.value
      })
      return locale
    }

    // 没有匹配的语言,降级到默认中文
    logger.info('System locale not supported, using default: zh-CN', {
      systemLanguages: systemLanguages.value
    })
    return 'zh-CN'
  }

  /**
   * 初始化语言
   *
   * 降级策略:
   * 1. 从 Storage 加载用户保存的语言配置
   * 2. 如果没有保存,使用系统语言 (不保存,以便系统语言变化时自动跟随)
   * 3. 如果系统语言不支持,使用默认中文
   *
   * 注意: 此函数应该在应用启动时调用一次 (main.ts)
   */
  async function initLocale() {
    // 避免重复初始化
    if (isInitialized.value) {
      logger.debug('Locale already initialized, skipping...')
      return
    }

    try {
      // 1. 尝试从 Storage 加载用户配置
      const stored = await readStoredLocale()

      if (stored && SUPPORTED_LOCALES.includes(stored)) {
        currentLocale.value = stored
        logger.info('Loaded locale from storage:', { locale: stored })
        isInitialized.value = true
        return
      }

      // 2. 使用系统语言 (不保存到 Storage,以便系统语言变化时自动跟随)
      const systemLocale = detectSystemLocale()
      currentLocale.value = systemLocale
      logger.info('Using system locale:', { locale: systemLocale })
      isInitialized.value = true
    } catch (error) {
      logger.error('Failed to initialize locale:', error)

      // 降级到默认中文
      currentLocale.value = 'zh-CN'
      isInitialized.value = true
    }
  }

  /**
   * 切换语言
   *
   * @param {SupportedLocale} locale - 目标语言
   *
   * @example
   * await setLocale('en-US')
   */
  async function setLocale(locale: SupportedLocale) {
    // 验证语言是否支持
    if (!SUPPORTED_LOCALES.includes(locale)) {
      logger.warn('Unsupported locale:', { locale })
      return
    }

    // 更新响应式状态
    currentLocale.value = locale

    // 持久化到 Storage
    try {
      await storage.setItem(STORAGE_KEY, locale)
      logger.info('Locale changed and saved:', { locale })
    } catch (error) {
      logger.error('Failed to save locale to storage:', error)
    }
  }

  return {
    /**
     * 当前语言 (只读计算属性)
     */
    locale: computed(() => currentLocale.value),

    /**
     * 是否已初始化 (用于判断是否可以渲染应用)
     */
    isInitialized: computed(() => isInitialized.value),

    /**
     * 初始化语言 (从 Storage 或系统语言)
     */
    initLocale,

    /**
     * 设置语言 (并持久化到 Storage)
     */
    setLocale,

    /**
     * 检测系统语言
     */
    detectSystemLocale,

    /**
     * 支持的语言列表
     */
    SUPPORTED_LOCALES
  }
}
