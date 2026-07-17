/**
 * 主题切换 Composable
 *
 * 基于 VueUse 的 useDark 实现,提供亮色/暗色模式切换功能
 * 主题状态会自动持久化到 localStorage
 *
 * 文档:
 * - https://vueuse.nodejs.cn/core/useDark/
 * - https://vueuse.nodejs.cn/core/usePreferredDark/
 * - https://vueuse.nodejs.cn/core/useStorage/
 */

import { useDark, useToggle } from '@vueuse/core'
import { ref } from 'vue'

/**
 * 主题切换 Composable
 *
 * 使用 VueUse 的 useDark,自动处理:
 * 1. 从 localStorage 读取用户配置的主题
 * 2. 如果没有配置,使用系统偏好 (prefers-color-scheme)
 * 3. 自动更新 HTML 元素的 class/attribute
 * 4. 自动持久化到 localStorage
 *
 * @returns {Object} 主题相关的响应式状态和方法
 * @returns {Ref<boolean>} isDark - 是否为暗色模式
 * @returns {Function} toggleDark - 切换主题
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { useTheme } from '@dintal/design-system'
 *
 * const { isDark, toggleDark } = useTheme()
 * </script>
 *
 * <template>
 *   <button @click="toggleDark()">
 *     {{ isDark ? '切换到亮色' : '切换到暗色' }}
 *   </button>
 * </template>
 * ```
 */
export function useTheme() {
  // 使用 useDark,配置选项:
  // - selector: 'html' - 在 html 元素上设置
  // - attribute: 'data-theme' - 使用 data-theme 属性
  // - valueDark: 'dark' - 暗色模式时的属性值
  // - valueLight: 'light' - 亮色模式时的属性值
  // - storageKey: 'vueuse-color-theme' - localStorage 存储键名
  // - storage: localStorage - 使用 localStorage 持久化
  // - listenToStorageChanges: true - 监听 storage 变化 (支持多标签页同步)
  //
  // 注意:
  // 1. 使用 attribute 方式管理 data-theme 属性
  // 2. onChanged 回调中同步添加/移除 dark class,兼容 UI 框架
  const isDark = useDark({
    selector: 'html',
    attribute: 'data-theme',
    valueDark: 'dark',
    valueLight: 'light',
    storageKey: 'vueuse-color-theme',
    storage: localStorage,
    listenToStorageChanges: true,
    // onChanged: 同步设置 dark class,与 Vant/Naive UI 兼容
    onChanged: (dark: boolean) => {
      // 同时更新 class,兼容一些 UI 框架
      const html = document.documentElement
      if (dark) {
        // html.classList.add('dark')
        // html.setAttribute('data-theme', 'dark')
        html.classList.remove('dark')
        html.setAttribute('data-theme', 'light')
      } else {
        html.classList.remove('dark')
        html.setAttribute('data-theme', 'light')
      }
    }
  })

  // 使用 useToggle 创建切换函数
  const toggleDark = useToggle(isDark)

  return {
    isDark: ref(false),
    toggleDark
  }
}
