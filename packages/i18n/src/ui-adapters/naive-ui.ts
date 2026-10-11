/**
 * Naive UI 语言包适配器
 *
 * 自动同步当前语言到 Naive UI 组件库
 */

import type { NDateLocale, NLocale } from 'naive-ui'
import {
  dateEnUS as naiveDateEnUS,
  dateZhCN as naiveDateZhCN,
  enUS as naiveEnUS,
  zhCN as naiveZhCN
} from 'naive-ui'
import { computed } from 'vue'
import { useLanguage } from '../composables/useLanguage'

/**
 * Naive UI 语言包适配器
 *
 * 用于 Desktop 和 Web PC 应用 (使用 Naive UI 的平台)
 *
 * @returns {Object} Naive UI 语言包响应式对象
 * @returns {ComputedRef<NLocale>} naiveLocale - Naive UI 语言包
 * @returns {ComputedRef<NDateLocale>} naiveDateLocale - Naive UI 日期语言包
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { NConfigProvider } from 'naive-ui'
 * import { useNaiveUILocale } from '@dintal/i18n/ui-adapters'
 *
 * const { naiveLocale, naiveDateLocale } = useNaiveUILocale()
 * </script>
 *
 * <template>
 *   <NConfigProvider
 *     :locale="naiveLocale"
 *     :date-locale="naiveDateLocale"
 *   >
 *     <RouterView />
 *   </NConfigProvider>
 * </template>
 * ```
 */
export function useNaiveUILocale() {
  const { locale } = useLanguage()

  /**
   * Naive UI 语言包
   * 自动根据当前语言切换
   */
  const naiveLocale = computed<NLocale>(() => {
    return locale.value === 'zh-CN' ? naiveZhCN : naiveEnUS
  })

  /**
   * Naive UI 日期语言包
   * 自动根据当前语言切换
   */
  const naiveDateLocale = computed<NDateLocale>(() => {
    return locale.value === 'zh-CN' ? naiveDateZhCN : naiveDateEnUS
  })

  return {
    naiveLocale,
    naiveDateLocale
  }
}
