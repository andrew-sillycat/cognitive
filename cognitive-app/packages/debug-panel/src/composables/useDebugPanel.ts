import { ref } from 'vue'

/**
 * 调试面板状态管理 Composable
 * 管理面板的显示/隐藏状态
 */
export function useDebugPanel() {
  const visible = ref(false)

  /**
   * 显示调试面板
   */
  function show() {
    visible.value = true
  }

  /**
   * 隐藏调试面板
   */
  function hide() {
    visible.value = false
  }

  /**
   * 切换调试面板显示状态
   */
  function toggle() {
    visible.value = !visible.value
  }

  return {
    visible,
    show,
    hide,
    toggle
  }
}
