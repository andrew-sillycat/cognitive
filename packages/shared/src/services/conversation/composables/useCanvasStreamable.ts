/**
 * Canvas 流式更新 Composable
 *
 * 统一处理 Canvas 组件的流式更新逻辑:
 * - 注册/注销组件实例到父组件 Map
 * - 提供标准的流式更新接口
 *
 * 适用组件: OutCanvasText, OutCanvasHtml, OutCanvasPpt
 */

import { createLogger } from '@dintal/common'
import { inject, onBeforeUnmount, onMounted, type Ref } from 'vue'

const logger = createLogger('useCanvasStreamable')

/**
 * 流式更新暴露方法接口
 */
export interface StreamableMethods {
  /** 发送流式内容 */
  sendStreamContent: (content: string) => void
  /** 发送流式完成信号 */
  sendStreamContentComplete: () => void
  /** 获取 iframe 的 innerText（用于发送消息前同步到 segment） */
  getIframeInnerText: () => string | null
}

/**
 * useCanvasStreamable 选项
 */
export interface UseCanvasStreamableOptions {
  /** 组件唯一标识 */
  customId: string
  /** iframe ref */
  iframeRef: Ref<any>
  /** 是否启用日志 (默认 true) */
  enableLogging?: boolean
}

/**
 * Canvas 流式更新 Composable
 *
 * @param options - 配置选项
 * @returns 暴露方法对象
 *
 * @example
 * ```typescript
 * // OutCanvasText.vue
 * const iframeRef = ref(null)
 *
 * const exposedMethods = useCanvasStreamable({
 *   customId: props.customId,
 *   iframeRef
 * })
 *
 * defineExpose(exposedMethods)
 * ```
 */
export function useCanvasStreamable(options: UseCanvasStreamableOptions): StreamableMethods {
  const { customId, iframeRef, enableLogging = true } = options

  // 从父组件注入注册和注销函数
  const registerComponentRef = inject<(id: string, instance: any) => void>('registerComponentRef')
  const unregisterComponentRef = inject<(id: string) => void>('unregisterComponentRef')

  /**
   * 暴露给父组件的方法
   */
  const exposedMethods: StreamableMethods = {
    sendStreamContent: (content: string) => {
      if (enableLogging) {
        logger.debug('Received stream content', {
          customId,
          contentLength: content.length,
          preview: content.substring(0, 50)
        })
      }

      // 转发到 iframe
      iframeRef.value?.sendStreamContent?.(content)
    },

    sendStreamContentComplete: () => {
      if (enableLogging) {
        logger.debug('Received stream complete', { customId })
      }

      // 转发到 iframe
      iframeRef.value?.sendStreamContentComplete?.()
    },

    getIframeInnerText: (): string | null => {
      try {
        // 获取 iframe 元素
        const iframeElement = iframeRef.value?.$el as HTMLIFrameElement | null

        if (!iframeElement?.contentWindow?.document?.body) {
          if (enableLogging) {
            logger.debug('iframe not ready for innerText extraction', { customId })
          }
          return null
        }

        const innerText = iframeElement.contentWindow.document.body.innerText

        if (enableLogging) {
          logger.debug('Extracted iframe innerText', {
            customId,
            length: innerText.length
          })
        }

        return innerText
      } catch (error) {
        logger.error('Failed to extract iframe innerText', { customId, error })
        return null
      }
    }
  }

  /**
   * 组件挂载时注册实例
   */
  onMounted(() => {
    if (registerComponentRef) {
      registerComponentRef(customId, exposedMethods)
      logger.debug('Component registered', { customId })
    } else {
      logger.warn('registerComponentRef not found, cannot register component', { customId })
    }
  })

  /**
   * 组件卸载时注销实例
   */
  onBeforeUnmount(() => {
    if (unregisterComponentRef) {
      unregisterComponentRef(customId)
      logger.debug('Component unregistered', { customId })
    }
  })

  return exposedMethods
}
