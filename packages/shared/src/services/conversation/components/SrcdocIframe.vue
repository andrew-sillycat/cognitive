<template>
	<iframe
		ref="iframeElement"
		:srcdoc="srcdoc"
		frameborder="0"
		:sandbox="sandbox"
		class="srcdoc-iframe"
		@load="handleIframeLoad"
	/>
</template>

<script setup lang="ts">
import { createLogger } from '@dintal/common'
import { computed, useTemplateRef } from 'vue'
import { useIframeBridge } from '../composables/useIframeBridge'

/**
 * SrcdocIframe - 纯粹的 srcdoc iframe 渲染器
 *
 * 功能:
 * - 渲染内联 HTML 内容 (srcdoc)
 * - 提供流式通信能力 (postMessage)
 * - 沙箱隔离
 *
 * 职责:
 * - 只负责 iframe 渲染和通信
 * - 不包含业务逻辑 (加载状态、空状态等由父组件处理)
 *
 * 与 UniversalIframe 的区别:
 * - UniversalIframe: src 属性,加载外部 URL
 * - SrcdocIframe: srcdoc 属性,渲染内联 HTML
 *
 * 安全说明:
 * ⚠️ sandbox 同时包含 allow-scripts + allow-same-origin 会触发浏览器警告
 * - 这是预期行为,因为 srcdoc 内容来自可信的服务端 (AI Agent 生成的 HTML/Office 文档)
 * - 需要 allow-same-origin 来支持 postMessage 通信和 DOM 操作
 * - 如果未来 srcdoc 内容来源改为用户输入,必须移除 allow-same-origin
 * - CSP 属性对 srcdoc 无效,只能依赖服务端内容可信性
 */
defineOptions({ name: 'SrcdocIframe' })

const logger = createLogger('SrcdocIframe')

// ==================== 接口定义 ====================

interface Props {
	/** HTML 内容 (srcdoc) */
	srcdoc: string
	/** 沙箱属性 */
	sandbox?: string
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

const props = withDefaults(defineProps<Props>(), {
	sandbox:
		'allow-scripts allow-same-origin allow-downloads allow-popups allow-top-navigation-by-user-activation'
})

const emit = defineEmits<Emits>()

// ==================== 状态 ====================

const iframeElement = useTemplateRef<HTMLIFrameElement>('iframeElement')

// ==================== iframe 通信 ====================

const { isReady, sendStreamContent, sendStreamContentComplete, setReady } = useIframeBridge(
	iframeElement,
	computed(() => '') // srcdoc 模式不需要 URL
)

// ==================== 事件处理 ====================

/**
 * iframe 加载完成
 */
function handleIframeLoad() {
	emit('load')
	logger.debug('iframe loaded', { srcdocLength: props.srcdoc?.length || 0 })

	// 🔥 手动设置 iframe 为就绪状态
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
.srcdoc-iframe {
	width: 100%;
	height: 100%;
	border: none;
}
</style>
