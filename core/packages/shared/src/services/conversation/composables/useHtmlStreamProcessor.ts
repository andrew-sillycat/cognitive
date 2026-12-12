/**
 * HTML 流式处理 Composable
 *
 * 功能:
 * - 累积流式 HTML 内容
 * - 检测 </html> 标签触发脚本执行
 * - 静默期自动执行脚本 (1.5秒无更新)
 * - 执行延迟的 script 标签
 */

import { createLogger } from '@dintal/common'
import { ref, type Ref } from 'vue'

const logger = createLogger('useHtmlStreamProcessor')

/**
 * 配置选项
 */
export interface HtmlStreamProcessorOptions {
	/** iframe ref */
	iframeRef: Ref<HTMLIFrameElement | null>
	/** 静默期超时时间 (ms, 默认 500) */
	silentTimeout?: number
	/** 是否启用日志 (默认 true) */
	enableLogging?: boolean
}

/**
 * HTML 流式处理 Composable
 *
 * @example
 * ```typescript
 * const iframeRef = ref<HTMLIFrameElement>(null)
 * const htmlContent = ref('')
 *
 * const { processStreamChunk, completeStream } = useHtmlStreamProcessor({
 *   iframeRef
 * })
 *
 * // 接收流式内容
 * function sendStreamContent(delta: string) {
 *   htmlContent.value += processStreamChunk(delta)
 * }
 *
 * // 流式完成
 * function sendStreamContentComplete() {
 *   completeStream()
 * }
 * ```
 */
export function useHtmlStreamProcessor(options: HtmlStreamProcessorOptions) {
	const { iframeRef, silentTimeout = 500, enableLogging = true } = options

	/** 累积的原始内容 (用于检测 </html>) */
	const accumulatedContent = ref('')

	/** 静默期计时器 */
	const silentTimer = ref<ReturnType<typeof setTimeout> | null>(null)

	/** 是否已完成脚本执行 */
	const hasFinalized = ref(false)

	/** iframe 是否就绪 */
	const isIframeReady = ref(false)

	/**
	 * 处理流式内容片段
	 * @param deltaContent 增量内容
	 * @returns 处理后的 HTML (用于累积到 srcdoc)
	 */
	function processStreamChunk(deltaContent: string): void {
		// 🔥 只用于检测 </html> 标签和静默期
		// 不处理内容（因为会破坏结构）

		// 累积内容用于检测结束标签
		accumulatedContent.value += deltaContent

		// 🔥 检测 </html> 标签
		if (/<\/html>/i.test(accumulatedContent.value)) {
			if (enableLogging) {
				logger.info('Detected </html> tag, scheduling script execution')
			}
			scheduleScriptExecution()
			// 重置累积内容
			accumulatedContent.value = ''
		} else {
			// 🔥 启动静默期计时器
			resetSilentTimer()
		}
	}

	/**
	 * 重置静默期计时器
	 * 1.5 秒无更新自动执行脚本
	 */
	function resetSilentTimer() {
		if (silentTimer.value) {
			clearTimeout(silentTimer.value)
		}

		silentTimer.value = setTimeout(() => {
			if (!hasFinalized.value) {
				if (enableLogging) {
					logger.info('Silent period timeout, executing scripts')
				}
				executeScripts()
			}
		}, silentTimeout)
	}

	/**
	 * 调度脚本执行
	 */
	function scheduleScriptExecution() {
		// 清除静默期计时器
		if (silentTimer.value) {
			clearTimeout(silentTimer.value)
			silentTimer.value = null
		}

		// 延迟执行,确保 DOM 已完全更新
		setTimeout(() => {
			if (!isIframeReady.value) {
				if (enableLogging) {
					logger.warn('iframe not ready, delaying script execution')
				}
				return
			}
			executeScripts()
		}, 100)
	}

	/**
	 * 执行延迟的脚本
	 * 🔥 支持流式输出的 script 标签：只执行语法完整的 script
	 */
	function executeScripts() {
		if (hasFinalized.value) {
			if (enableLogging) {
				logger.debug('Scripts already executed, skipping')
			}
			return
		}

		try {
			const iframe = iframeRef.value
			if (!iframe?.contentWindow) {
				logger.warn('iframe not available')
				return
			}

			const doc = iframe.contentWindow.document

			// 🔥 查找所有待执行的脚本（包括后端标记的延迟脚本和流式输出的普通脚本）
			const pendingScripts = Array.from(
				doc.querySelectorAll(
					'script[data-pending-execution="true"], script[type="application/deferred-js"][data-defer="true"]'
				)
			) as HTMLScriptElement[]

			// 🔥 调试：查找所有 script 标签
			const allScripts = Array.from(doc.querySelectorAll('script')) as HTMLScriptElement[]
			if (enableLogging) {
				logger.debug('All scripts in document', {
					total: allScripts.length,
					scripts: allScripts.map(s => ({
						hasSrc: s.hasAttribute('src'),
						src: s.getAttribute('src'),
						type: s.getAttribute('type'),
						hasPendingAttr: s.hasAttribute('data-pending-execution'),
						hasDataDefer: s.hasAttribute('data-defer'),
						contentLength: s.textContent?.length || 0,
						contentPreview: s.textContent?.slice(0, 50)
					}))
				})
			}

			if (pendingScripts.length === 0) {
				if (enableLogging) {
					logger.debug('No pending scripts found')
				}
				hasFinalized.value = true
				return
			}

			if (enableLogging) {
				logger.info('Executing pending scripts', { count: pendingScripts.length })
			}

			// 🔥 按照 DOM 顺序执行脚本（保证执行顺序）
			let executedCount = 0
			let skippedCount = 0

			pendingScripts.forEach((script, index) => {
				try {
					const scriptContent = script.textContent || ''

					// 🔥 验证脚本语法完整性（过滤流式输出中不完整的 script）
					if (!validateScriptSyntax(scriptContent)) {
						if (enableLogging) {
							logger.warn('Script syntax invalid or incomplete, skipping', {
								index,
								contentLength: scriptContent.length,
								preview: scriptContent.slice(0, 50)
							})
						}
						skippedCount++
						return
					}

					// 创建新的 script 元素
					const newScript = doc.createElement('script')

					// 还原原类型
					const origType = script.getAttribute('data-orig-type') || 'text/javascript'
					newScript.type = origType

					// 复制脚本内容
					newScript.text = scriptContent

					// 🔥 标记为已执行（防止重复执行）
					script.setAttribute('data-executed', 'true')
					script.removeAttribute('data-pending-execution')

					// 替换旧脚本（触发执行）
					script.parentNode?.replaceChild(newScript, script)

					executedCount++

					if (enableLogging) {
						logger.debug('Script executed successfully', { index })
					}
				} catch (error) {
					logger.error('Failed to execute script', { index, error })
					skippedCount++
				}
			})

			if (enableLogging) {
				logger.info('Script execution complete', {
					total: pendingScripts.length,
					executed: executedCount,
					skipped: skippedCount
				})
			}

			hasFinalized.value = true
		} catch (error) {
			logger.error('executeScripts failed', error)
		}
	}

	/**
	 * 验证 JavaScript 代码的语法完整性
	 */
	function validateScriptSyntax(code: string): boolean {
		if (!code || code.trim() === '') return false

		try {
			new Function(code)
			return true
		} catch (e) {
			return false
		}
	}

	/**
	 * 标记 iframe 已就绪
	 */
	function setIframeReady() {
		isIframeReady.value = true

		// 如果有待执行的脚本,立即执行
		if (!hasFinalized.value) {
			scheduleScriptExecution()
		}
	}

	/**
	 * 完成流式传输
	 */
	function completeStream() {
		if (enableLogging) {
			logger.info('Stream complete, finalizing scripts')
		}

		// 清除静默期计时器
		if (silentTimer.value) {
			clearTimeout(silentTimer.value)
			silentTimer.value = null
		}

		// 执行脚本
		scheduleScriptExecution()
	}

	/**
	 * 清理资源
	 */
	function cleanup() {
		if (silentTimer.value) {
			clearTimeout(silentTimer.value)
			silentTimer.value = null
		}

		accumulatedContent.value = ''
		hasFinalized.value = false
		isIframeReady.value = false
	}

	return {
		/** 处理流式内容片段 */
		processStreamChunk,
		/** 完成流式传输 */
		completeStream,
		/** 标记 iframe 已就绪 */
		setIframeReady,
		/** 清理资源 */
		cleanup,
		/** 是否已完成 */
		hasFinalized
	}
}
