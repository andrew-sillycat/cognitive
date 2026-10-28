/**
 * iframe 通信 Hook
 * 封装 IframeBridge 为 Vue Composition API
 */

import { createLogger } from '@dintal/common'
import { onBeforeUnmount, type Ref, ref, watch } from 'vue'
import { createIframeBridge, type IframeBridge } from '../utils/iframe-bridge'

const logger = createLogger('useIframeBridge')

/**
 * iframe 通信 Hook
 */
export function useIframeBridge(iframeRef: Ref<HTMLIFrameElement | null>, iframeUrl: Ref<string>) {
  /** iframe 桥接器实例 */
  const bridge = ref<IframeBridge | null>(null)

  /** iframe 是否就绪 */
  const isReady = ref(false)

  /**
   * 初始化桥接器
   */
  function initBridge() {
    if (!iframeRef.value || !iframeUrl.value) {
      logger.warn('Cannot init bridge: iframe or url not available')
      return
    }

    // 销毁旧的桥接器
    if (bridge.value) {
      logger.debug('Destroying old bridge before init')
      bridge.value.destroy()
    }

    // 创建新的桥接器
    bridge.value = createIframeBridge({
      iframe: iframeRef.value,
      iframeUrl: iframeUrl.value
    })

    // 设置事件回调
    bridge.value.setHandlers({
      onReady: () => {
        isReady.value = true
        logger.info('iframe ready')
      }
    })

    // 开始监听
    bridge.value.startListening()

    logger.info('IframeBridge initialized')
  }

  /**
   * 发送流式内容
   */
  function sendStreamContent(content: string) {
    if (!bridge.value) {
      logger.warn('Bridge not initialized')
      return
    }

    bridge.value.sendStreamContent(content)
  }

  /**
   * 发送流式完成信号
   */
  function sendStreamContentComplete() {
    if (!bridge.value) {
      logger.warn('Bridge not initialized')
      return
    }

    bridge.value.sendStreamContentComplete()
  }

  /**
   * 监听 iframe ref 和 URL 变化,自动初始化
   *
   * 修复场景:
   * 1. keep-alive: 只在 URL 变化时重新初始化
   * 2. v-if 延迟渲染: iframeRef 从 null 变为元素时,触发初始化
   */
  watch(
    [iframeRef, iframeUrl],
    ([newRef, newUrl], [oldRef, oldUrl]) => {
      // 场景 1: URL 变化 → 重新初始化
      const urlChanged = newUrl !== oldUrl

      // 场景 2: ref 从 null 变为元素 (v-if 延迟渲染) → 初始化
      const refBecameAvailable = !oldRef && newRef

      // 场景 3: 首次初始化
      const isFirstInit = oldUrl === undefined

      if (newRef && newUrl && (isFirstInit || urlChanged || refBecameAvailable)) {
        logger.debug('Initializing bridge', { isFirstInit, urlChanged, refBecameAvailable })
        initBridge()
      }
    },
    { immediate: true }
  )

  /**
   * 组件卸载时清理
   */
  onBeforeUnmount(() => {
    if (bridge.value) {
      bridge.value.destroy()
      bridge.value = null
    }
  })

  /**
   * 手动设置 iframe 为就绪状态
   * 用于不支持 iframe-ready 消息的 iframe 应用 (如 de-doc-editor)
   */
  function setReady() {
    if (!bridge.value) {
      logger.warn('Cannot set ready: bridge not initialized')
      return
    }

    // 调用 bridge 的 forceReady 方法
    bridge.value.forceReady()
  }

  return {
    isReady,
    sendStreamContent,
    sendStreamContentComplete,
    initBridge,
    setReady
  }
}
