<template>
  <iframe ref="iframeElement" :src="computedIframeUrl" frameborder="0" class="universal-iframe"
    @load="handleIframeLoad" />
</template>

<script setup lang="ts">
import { useAuthStore } from '@dintal/auth'
import { createLogger } from '@dintal/common'
import { computed, useTemplateRef } from 'vue'
import { useIframeBridge } from '../composables/useIframeBridge'
import { UrlHelper } from '../utils/url-helper'

/**
 * UniversalIframe - 通用 iframe 组件
 *
 * 功能:
 * - 直接使用后端提供的 URL
 * - 自动添加 userId 参数
 * - 提供流式内容通信能力 (postMessage)
 */
defineOptions({ name: 'UniversalIframe' })

const logger = createLogger('UniversalIframe')

// ==================== 接口定义 ====================

interface Props {
  /** iframe URL (会自动添加 userId 参数) */
  url: string
}

interface Emits {
  /** iframe 加载完成事件 */
  (event: 'load'): void
}

interface Expose {
  /** 发送流式内容 */
  sendStreamContent: (content: string) => void
  /** 发送流式完成信号 */
  sendStreamContentComplete: () => void
  /** iframe 是否就绪 */
  isReady: () => boolean
}

// ==================== Props & Emits ====================

const props = defineProps<Props>()

const emit = defineEmits<Emits>()

// ==================== 状态 ====================

const authStore = useAuthStore()
const iframeElement = useTemplateRef<HTMLIFrameElement>('iframeElement')

// ==================== 计算属性 ====================

/**
 * 计算 iframe URL
 * 使用 UrlHelper 补充完整 URL 并添加 userId 参数
 */
const computedIframeUrl = computed(() => {
  if (!props.url) {
    logger.warn('No URL provided')
    return ''
  }

  // 1. 补充完整 URL (相对路径 → 完整 URL)
  const fullUrl = UrlHelper.toFullUrl(props.url)

  // 2. 获取 userId
  const userId = authStore.user?.sub || authStore.user?.id
  if (!userId) {
    logger.warn('No userId available, returning URL without userId param')
    return fullUrl
  }

  // 3. 使用 UrlHelper 添加查询参数
  return UrlHelper.addParams(fullUrl, { userId })
})

// ==================== iframe 通信 ====================

const { isReady, sendStreamContent, sendStreamContentComplete, setReady } = useIframeBridge(
  iframeElement,
  computedIframeUrl
)

// ==================== 事件处理 ====================

/**
 * iframe 加载完成
 */
function handleIframeLoad() {
  emit('load')
  logger.debug('iframe loaded', { url: computedIframeUrl.value })

  // 🔥 手动设置 iframe 为就绪状态
  // de-doc-editor 不会主动发送 iframe-ready 消息,需要手动触发
  setReady()
}

// ==================== 暴露给父组件 ====================

defineExpose<Expose>({
  sendStreamContent,
  sendStreamContentComplete,
  isReady: () => isReady.value
})
</script>

<style lang="scss" scoped>
.universal-iframe {
  width: 100%;
  height: 100%;
  border: none;
}
</style>
