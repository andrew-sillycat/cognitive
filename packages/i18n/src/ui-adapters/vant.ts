/**
 * Vant 语言包适配器
 *
 * 自动同步当前语言到 Vant 组件库
 */

import { createLogger } from '@dintal/common'
import { Locale } from 'vant'
import enUS from 'vant/es/locale/lang/en-US'
import zhCN from 'vant/es/locale/lang/zh-CN'
import { computed, watch } from 'vue'
import { useLanguage } from '../composables/useLanguage'

const logger = createLogger('VantLocale')

/**
 * Vant 语言包适配器
 *
 * 用于 Mobile 和 Web Mobile 应用 (使用 Vant 的平台)
 *
 * @returns {Object} Vant 语言包响应式对象
 * @returns {ComputedRef<VantLocale>} vantLocale - Vant 语言包 (供特殊场景使用)
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { ConfigProvider } from 'vant'
 * import { useVantLocale } from '@dintal/i18n'
 *
 * // 自动通过 Locale.use() 全局设置语言包
 * useVantLocale()
 * </script>
 *
 * <template>
 *   <ConfigProvider>
 *     <RouterView />
 *   </ConfigProvider>
 * </template>
 * ```
 *
 * @note Vant 的语言包通过 Locale.use() 全局设置,不需要传递给 ConfigProvider
 */
export function useVantLocale() {
  const { locale } = useLanguage()

  /**
   * Vant 语言包
   * 自动根据当前语言切换
   */
  const vantLocale = computed(() => {
    const lang = locale.value === 'zh-CN' ? zhCN : enUS
    return lang
  })

  /**
   * 监听语言变化,同步到 Vant 全局配置
   *
   * 注意: Vant 的 Locale.use() 会全局设置语言包
   */
  watch(
    locale,
    newLocale => {
      const lang = newLocale === 'zh-CN' ? zhCN : enUS
      Locale.use(newLocale, lang)
      logger.info('Vant locale synced:', { locale: newLocale })
    },
    { immediate: true } // 立即执行,确保初始化时也设置语言包
  )

  return {
    vantLocale
  }
}
