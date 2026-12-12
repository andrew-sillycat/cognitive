import { createLogger } from '@dintal/common'
import { getAdapterPlatform } from '@dintal/platform'
import { StorageSerializers, useStorage, useDraggable as useVueDraggable } from '@vueuse/core'
import { SafeArea } from 'capacitor-plugin-safe-area'
import { onUnmounted, ref, watch } from 'vue'
import type { Position } from '../types'
import { type SafeAreaInsets, snapToCorner } from '../utils/cornerSnap'

const STORAGE_KEY = 'debug_panel_button_position'
const logger = createLogger('DebugPanel')

/**
 * 拖动 Composable
 * 提供悬浮按钮的拖动功能和四角吸附 (支持安全区域)
 */
export function useDraggable() {
  const buttonRef = ref<HTMLElement>()
  const isLoading = ref(true)
  const safeArea = ref<SafeAreaInsets>({ top: 0, right: 0, bottom: 0, left: 0 })

  // 使用 VueUse 的 useStorage 存储位置 (localStorage)
  // 注意: 默认值为 null 时无法自动推断类型,需要显式指定 StorageSerializers.object
  const storedPosition = useStorage<Position | null>(STORAGE_KEY, null, undefined, {
    serializer: StorageSerializers.object
  })

  // 初始化位置 (临时使用 0,0,后续会根据安全区域计算左上角位置)
  const x = ref(0)
  const y = ref(0)

  /**
   * 计算左上角的默认位置
   */
  function getTopLeftCornerPosition(_buttonSize = 56, margin = 20): Position {
    const topMargin = margin + safeArea.value.top
    const leftMargin = margin + safeArea.value.left
    return { x: leftMargin, y: topMargin }
  }

  /**
   * 获取安全区域信息 (仅在 Capacitor 原生环境)
   */
  async function updateSafeArea(): Promise<void> {
    if (getAdapterPlatform() !== 'capacitor') {
      return
    }

    try {
      const { insets } = await SafeArea.getSafeAreaInsets()
      safeArea.value = insets
      logger.info('Safe area updated:', insets)
    } catch (error) {
      logger.error('Failed to get safe area:', error)
    }
  }

  // 初始化安全区域（异步）
  updateSafeArea()
    .then(() => {
      if (storedPosition.value) {
        // 如果有保存的位置，重新吸附 (确保适配当前安全区域)
        const snappedPos = snapToCorner(
          storedPosition.value.x,
          storedPosition.value.y,
          56,
          20,
          safeArea.value
        )
        x.value = snappedPos.x
        y.value = snappedPos.y
      } else {
        // 如果没有保存的位置，使用左上角位置
        const defaultPos = getTopLeftCornerPosition()
        x.value = defaultPos.x
        y.value = defaultPos.y
      }
    })
    .finally(() => {
      isLoading.value = false
    })

  // 使用 VueUse 的 useDraggable
  const { isDragging } = useVueDraggable(buttonRef, {
    initialValue: { x: x.value, y: y.value },
    preventDefault: true, // 防止移动端触摸穿透
    stopPropagation: true,
    onMove: position => {
      x.value = position.x
      y.value = position.y
    }
  })

  // 监听拖动结束，自动吸附到最近的角 (考虑安全区域)
  watch(isDragging, dragging => {
    if (!dragging && x.value !== undefined && y.value !== undefined) {
      const snappedPos = snapToCorner(x.value, y.value, 56, 20, safeArea.value)
      x.value = snappedPos.x
      y.value = snappedPos.y

      // 持久化位置到 localStorage
      storedPosition.value = snappedPos
    }
  })

  // 监听安全区域变化 (仅在 Capacitor 原生环境)
  if (getAdapterPlatform() === 'capacitor') {
    SafeArea.addListener('safeAreaChanged', ({ insets }) => {
      safeArea.value = insets
      logger.info('Safe area changed, re-snapping position:', insets)

      // 重新吸附到最近的角
      const snappedPos = snapToCorner(x.value, y.value, 56, 20, safeArea.value)
      x.value = snappedPos.x
      y.value = snappedPos.y
      storedPosition.value = snappedPos
    }).catch(error => {
      logger.error('Failed to add safe area listener:', error)
    })
  }

  // 组件卸载时清理监听器
  onUnmounted(async () => {
    try {
      await SafeArea.removeAllListeners()
    } catch (error) {
      logger.debug('Failed to remove safe area listeners:', error)
    }
  })

  return {
    buttonRef,
    x,
    y,
    isDragging,
    isLoading
  }
}
