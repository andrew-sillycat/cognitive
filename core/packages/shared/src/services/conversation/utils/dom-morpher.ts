/**
 * DOM Morphing 工具
 * 使用 morphdom 实现高效的 DOM 增量更新，避免完全重建导致的闪烁
 */

import { createLogger } from '@dintal/common'
import morphdom from 'morphdom'

const logger = createLogger('DomMorpher')

// 🔥 防抖定时器：延迟执行 script，等待流式输出完全结束
let scriptExecutionTimer: number | null = null
const SCRIPT_EXECUTION_DELAY = 150 // 150ms 延迟，避免 DOM 被后续更新覆盖

/**
 * 验证 JavaScript 代码是否有语法错误
 */
function isValidJavaScript(code: string): boolean {
	try {
		// 使用 Function 构造函数检查语法（不执行代码）
		new Function(code)
		return true
	} catch (error) {
		return false
	}
}

/**
 * 使用 morphdom 更新 iframe 内容
 *
 * @param iframeDoc - iframe 的 document 对象
 * @param newHtml - 新的 HTML 内容
 * @returns 是否成功
 */
/**
 * 执行所有待执行的内联脚本
 */
function executePendingScripts(iframeDoc: Document) {
	try {
		const pendingScripts = iframeDoc.querySelectorAll('script[data-pending-execution="true"]')
		logger.debug('Executing pending scripts', {
			count: pendingScripts.length
		})

		pendingScripts.forEach((scriptEl, index) => {
			const script = scriptEl as HTMLScriptElement
			const content = script.textContent || ''
			const origType = script.getAttribute('data-orig-type') || 'text/javascript'

			logger.debug(`Executing pending script ${index + 1}/${pendingScripts.length}`, {
				contentLength: content.length,
				origType
			})

			// 🔥 验证 JavaScript 语法
			if (!isValidJavaScript(content)) {
				logger.warn(`Skipping script ${index + 1} due to syntax error (likely incomplete)`, {
					contentLength: content.length,
					contentPreview: content.substring(0, 100)
				})
				return // 跳过这个 script，等待下次更新
			}

			try {
				// 移除 pending 标记，避免重复执行
				script.removeAttribute('data-pending-execution')

				// 🔥 标记为已执行，防止后续更新时重复执行
				script.setAttribute('data-script-executed', 'true')

				// 创建新的可执行脚本
				const newScript = iframeDoc.createElement('script')
				newScript.setAttribute('type', origType)
				newScript.textContent = content

				// 🔥 同时在新 script 上也标记为已执行
				newScript.setAttribute('data-script-executed', 'true')

				// 复制其他属性（除了 data-* 属性）
				Array.from(script.attributes).forEach(attr => {
					if (!attr.name.startsWith('data-') && attr.name !== 'type') {
						newScript.setAttribute(attr.name, attr.value)
					}
				})

				// 替换旧脚本
				script.parentNode?.replaceChild(newScript, script)

				logger.debug(`Successfully executed pending script ${index + 1}`)
			} catch (execError) {
				logger.error(`Failed to execute pending script ${index + 1}`, {
					error: execError,
					errorMessage: execError instanceof Error ? execError.message : String(execError)
				})
			}
		})
	} catch (error) {
		logger.error('Failed to execute pending scripts', {
			error,
			errorMessage: error instanceof Error ? error.message : String(error)
		})
	}
}

/**
 * 补全不完整的 HTML
 * @param html - 可能不完整的 HTML
 * @returns 补全后的完整 HTML
 */
function ensureCompleteHtml(html: string): string {
	const trimmed = html.trim()

	// 🔥 检查是否有 </html> 闭合标签
	if (/<\/html>\s*$/i.test(trimmed)) {
		return html // 已经完整
	}

	// 🔥 不完整，需要补全闭合标签
	let completed = html

	// 检查并补全 </body>
	if (/<body/i.test(completed) && !/<\/body>/i.test(completed)) {
		completed += '\n</body>'
	}

	// 检查并补全 </html>
	if (/<html/i.test(completed) && !/<\/html>/i.test(completed)) {
		completed += '\n</html>'
	}

	logger.debug('HTML completed', {
		originalLength: html.length,
		completedLength: completed.length,
		added: completed.length - html.length
	})

	return completed
}

export function morphIframeContent(iframeDoc: Document, newHtml: string): boolean {
	// 🔥 劫持 insertBefore 方法，捕获 morphdom 内部错误（参考项目的关键保护）
	const originalInsertBefore = Node.prototype.insertBefore
	const safeInsertBefore = function (this: Node, newNode: Node, refNode: Node | null) {
		try {
			// 验证参数
			if (!newNode || newNode.nodeType === undefined) {
				logger.warn('Invalid newNode in insertBefore', { newNode })
				return newNode
			}

			// 验证 refNode（可以为 null）
			if (refNode !== null && refNode.nodeType === undefined) {
				logger.warn('Invalid refNode in insertBefore', { refNode })
				return newNode
			}

			// 调用原始方法
			return originalInsertBefore.call(this, newNode, refNode)
		} catch (error) {
			logger.error('insertBefore error caught', { error, newNode, refNode })
			// 降级：直接 appendChild
			try {
				return this.appendChild(newNode)
			} catch (appendError) {
				logger.error('appendChild also failed', appendError)
				return newNode
			}
		}
	}

	// 临时替换 insertBefore
	Node.prototype.insertBefore = safeInsertBefore as any

	try {
		// 🔥 补全不完整的 HTML（确保有闭合标签）
		const completeHtml = ensureCompleteHtml(newHtml)

		// 🔥 使用 DOMParser 解析 HTML（保留 script 标签）
		let tempContainer: HTMLElement
		try {
			// 使用 iframe 的 DOMParser 来解析 HTML
			const parser = new iframeDoc.defaultView!.DOMParser()
			const parsedDoc = parser.parseFromString(completeHtml, 'text/html')

			// 获取解析后的 documentElement
			tempContainer = parsedDoc.documentElement as HTMLElement

			// 🔥 调试：检查原始 HTML 中的 script 标签
			const scriptMatches = completeHtml.match(/<script[\s\S]*?<\/script>/gi)
			logger.debug('Scripts in original HTML', {
				count: scriptMatches?.length || 0,
				hasInlineScript: completeHtml.includes('<script>'),
				htmlLength: completeHtml.length
			})

			// 🔥 调试：检查解析后的 script 标签
			const scripts = tempContainer.querySelectorAll('script')
			logger.debug('Scripts in tempContainer after parsing', {
				count: scripts.length,
				scripts: Array.from(scripts).map(s => ({
					hasSrc: s.hasAttribute('src'),
					src: s.getAttribute('src'),
					hasContent: !!s.textContent,
					contentLength: s.textContent?.length || 0
				}))
			})
		} catch (parseError) {
			logger.debug('Failed to parse HTML', parseError)
			return false
		}

		// 🔥 验证解析后的节点是否有效
		if (!tempContainer.childNodes || tempContainer.childNodes.length === 0) {
			logger.debug('Parsed container is empty')
			return false
		}

		// 🔥 检查是否有 null 节点
		const hasNullNode = Array.from(tempContainer.childNodes).some(node => node === null || node === undefined)
		if (hasNullNode) {
			logger.warn('Detected null nodes in parsed container, skipping morphdom')
			return false
		}

		// 🔥 递归检查所有子节点
		function hasNullInTree(node: Node): boolean {
			if (!node || node.nodeType === undefined) return true
			if (node.childNodes) {
				for (let i = 0; i < node.childNodes.length; i++) {
					const child = node.childNodes[i]
					if (!child || hasNullInTree(child)) return true
				}
			}
			return false
		}

		if (hasNullInTree(tempContainer)) {
			logger.warn('Detected null nodes in tempContainer, skipping morphdom')
			return false
		}

		// 🔥 验证 iframeDoc.documentElement 是否有 null 节点
		if (!iframeDoc.documentElement || hasNullInTree(iframeDoc.documentElement)) {
			logger.warn('Detected null nodes in iframeDoc, skipping morphdom')
			return false
		}

		// 🔥 使用 morphdom 进行智能 DOM diff
		morphdom(iframeDoc.documentElement, tempContainer, {
			// 🔥 阻止删除节点的钩子：保护 style 和 script 标签
			onBeforeNodeDiscarded: (node) => {
				// 保护 style 标签：防止流式渲染时被错误删除
				if (node.nodeName === 'STYLE') {
					const styleEl = node as HTMLStyleElement
					logger.debug('[onBeforeNodeDiscarded] Preventing style removal', {
						contentLength: styleEl.textContent?.length || 0,
						contentPreview: styleEl.textContent?.substring(0, 50)
					})
					return false // 阻止删除
				}

				// 保护已执行的 script 标签：防止被删除
				if (node.nodeName === 'SCRIPT') {
					const scriptEl = node as HTMLScriptElement
					if (scriptEl.hasAttribute('data-script-executed')) {
						logger.debug('[onBeforeNodeDiscarded] Preventing executed script removal', {
							hasSrc: scriptEl.hasAttribute('src'),
							contentLength: scriptEl.textContent?.length || 0
						})
						return false // 阻止删除
					}
				}

				return true // 允许删除其他节点
			},

			// 🔥 更新元素前的钩子
			onBeforeElUpdated: (fromEl, toEl) => {
				// 🔥 调试：记录关键元素的更新
				if (fromEl.nodeName === 'SCRIPT' || fromEl.nodeName === 'STYLE' || fromEl.nodeName === 'BODY' || fromEl.nodeName === 'HEAD') {
					logger.debug('[onBeforeElUpdated] Element update', {
						nodeName: fromEl.nodeName,
						isEqual: fromEl.isEqualNode(toEl)
					})
				}

				// 跳过相同的元素（优化性能）
				if (fromEl.isEqualNode(toEl)) {
					return false
				}

				// 🔥 style 标签更新处理：区分流式追加和不同的 style 标签
				if (fromEl.nodeName === 'STYLE' && toEl.nodeName === 'STYLE') {
					const fromStyle = fromEl as HTMLStyleElement
					const toStyle = toEl as HTMLStyleElement

					// 如果内容相同，跳过更新
					if (fromStyle.textContent === toStyle.textContent) {
						return false
					}

					// 🔥 关键修复：区分流式追加和不同的 style 标签
					if (fromStyle.textContent && toStyle.textContent) {
						// 🔥 特殊情况：旧内容包含 HTML 闭合标签（被错误截断）→ 允许更新
						if (/<\/html>|<\/head>|<\/body>/i.test(fromStyle.textContent)) {
							logger.debug('[onBeforeElUpdated] Style content corrupted (contains closing tags), allowing update', {
								fromLength: fromStyle.textContent.length,
								toLength: toStyle.textContent.length,
								fromPreview: fromStyle.textContent.substring(0, 50)
							})
							return true
						}

						// 情况 1：新内容包含旧内容 → 流式追加（允许更新）
						if (toStyle.textContent.includes(fromStyle.textContent)) {
							logger.debug('[onBeforeElUpdated] Style content appended (streaming)', {
								fromLength: fromStyle.textContent.length,
								toLength: toStyle.textContent.length
							})
							return true
						}

						// 情况 2：旧内容包含新内容 → 流式输出不完整（保留旧内容）
						if (fromStyle.textContent.includes(toStyle.textContent)) {
							logger.debug('[onBeforeElUpdated] Style content incomplete, keeping old style', {
								fromLength: fromStyle.textContent.length,
								toLength: toStyle.textContent.length
							})
							return false
						}

						// 情况 3：内容完全不同 → 不同的 style 标签（跳过更新，保留旧的）
						// 这种情况下，morphdom 错误地将两个不同的 style 标签当作同一个
						// 我们应该保留旧的 style，让新的 style 通过 onBeforeNodeAdded 添加
						logger.debug('[onBeforeElUpdated] Different style content, keeping old style (will add new one)', {
							fromLength: fromStyle.textContent.length,
							toLength: toStyle.textContent.length,
							fromPreview: fromStyle.textContent.substring(0, 50),
							toPreview: toStyle.textContent.substring(0, 50)
						})
						return false
					}

					logger.debug('[onBeforeElUpdated] Updating style', {
						fromLength: fromStyle.textContent?.length || 0,
						toLength: toStyle.textContent?.length || 0
					})
					return true
				}

				// 🔥 script 标签更新处理（流式输出时 script 内容可能逐步完整）
				if (fromEl.nodeName === 'SCRIPT' && toEl.nodeName === 'SCRIPT') {
					const toScript = toEl as HTMLScriptElement

					logger.debug('[onBeforeElUpdated] Script element detected', {
						hasSrc: toScript.hasAttribute('src'),
						hasContent: !!toScript.textContent,
						contentLength: toScript.textContent?.length || 0
					})

					// 外部脚本：不需要特殊处理
					if (toScript.hasAttribute('src')) {
						logger.debug('[onBeforeElUpdated] External script, skipping')
						return true
					}

					// 🔥 内联脚本：标记为待执行（无论是否完整）
					if (toScript.textContent) {
						// 🔥 检查是否已经执行过（通过检查 fromScript 是否有 executed 标记）
						const fromScript = fromEl as HTMLScriptElement
						if (fromScript.hasAttribute('data-script-executed')) {
							// 已经执行过，允许内容更新但不再重复标记为 pending
							logger.debug('[onBeforeElUpdated] Script already executed, allowing update but not re-marking', {
								contentLength: toScript.textContent.length
							})
							// 🔥 保留 executed 标记到新节点
							toScript.setAttribute('data-script-executed', 'true')
							return true // 允许更新内容，但不标记为 pending
						}

						// 🔥 关键修复：修改 toScript（新节点），而不是 fromScript（旧节点）
						// morphdom 会用 toScript 的内容更新 fromScript，所以必须在 toScript 上设置属性

						// 保存原始类型
						const origType = toScript.getAttribute('type') || 'text/javascript'
						toScript.setAttribute('data-orig-type', origType)

						// 标记为待执行
						toScript.setAttribute('data-pending-execution', 'true')

						// 暂时设置为延迟类型，防止浏览器执行
						toScript.setAttribute('type', 'application/deferred-js')

						logger.debug('[onBeforeElUpdated] Inline script marked as pending', {
							contentLength: toScript.textContent.length,
							hasPendingAttr: toScript.hasAttribute('data-pending-execution'),
							type: toScript.getAttribute('type')
						})
					}
				}

				return true
			},

			// 🔥 添加节点前的钩子
			onBeforeNodeAdded: (node): Node | false => {
				// 🔥 调试：记录所有节点（包括非 script）
				if (node.nodeType === 1) { // Element node
					const el = node as Element
					if (el.tagName === 'SCRIPT' || el.tagName === 'BODY' || el.tagName === 'HEAD' || el.tagName === 'STYLE') {
						logger.debug('[onBeforeNodeAdded] Node added', {
							tagName: el.tagName,
							nodeType: node.nodeType
						})
					}
				}

				// 🔥 style 标签特殊处理：防止重复添加相同内容的 style
				if (node.nodeName === 'STYLE') {
					const styleEl = node as HTMLStyleElement
					const newContent = styleEl.textContent || ''

					// 检查是否已存在相同内容的 style 标签
					const existingStyles = Array.from(iframeDoc.querySelectorAll('style'))
					const hasSameContent = existingStyles.some(s => s.textContent === newContent)

					if (hasSameContent) {
						logger.debug('[onBeforeNodeAdded] Style with same content already exists, skipping', {
							contentLength: newContent.length,
							contentPreview: newContent.substring(0, 50)
						})
						return false // 跳过添加
					}

					logger.debug('[onBeforeNodeAdded] Adding new style', {
						contentLength: newContent.length,
						contentPreview: newContent.substring(0, 50),
						existingStylesCount: existingStyles.length
					})

					return node // 允许添加
				}

				// script 标签特殊处理
				if (node.nodeName === 'SCRIPT') {
					const scriptEl = node as HTMLScriptElement
					const hasSrc = scriptEl.hasAttribute('src')

					logger.debug('[onBeforeNodeAdded] Script element detected', {
						hasSrc,
						hasContent: !!scriptEl.textContent,
						contentLength: scriptEl.textContent?.length || 0
					})

					// 外部脚本：创建新脚本触发加载
					if (hasSrc) {
						logger.debug('[onBeforeNodeAdded] External script, creating executable')
						const newScript = createExecutableScript(iframeDoc, scriptEl)
						return newScript // 返回新脚本
					}

					// 🔥 内联脚本：标记为待执行（无论是否完整）
					if (scriptEl.textContent) {
						// 保存原始类型
						const origType = scriptEl.getAttribute('type') || 'text/javascript'
						if (origType !== 'application/deferred-js') {
							scriptEl.setAttribute('data-orig-type', origType)
						}

						// 标记为待执行
						scriptEl.setAttribute('data-pending-execution', 'true')

						// 暂时设置为延迟类型，防止浏览器执行
						scriptEl.setAttribute('type', 'application/deferred-js')

						logger.debug('[onBeforeNodeAdded] Inline script marked as pending', {
							contentLength: scriptEl.textContent.length,
							hasPendingAttr: scriptEl.hasAttribute('data-pending-execution'),
							type: scriptEl.getAttribute('type')
						})

						// 返回标记后的节点，允许添加到 DOM
						return node
					}
				}

				return node
			}
		})

		logger.debug('Morphdom update complete')

		// 🔥 使用防抖机制延迟执行 script，等待流式输出完全结束
		// 避免 script 修改的 DOM 被后续更新覆盖
		if (scriptExecutionTimer !== null) {
			clearTimeout(scriptExecutionTimer)
			logger.debug('Cleared previous script execution timer')
		}

		scriptExecutionTimer = window.setTimeout(() => {
			logger.debug('Script execution timer fired, executing pending scripts')
			executePendingScripts(iframeDoc)
			scriptExecutionTimer = null
		}, SCRIPT_EXECUTION_DELAY)

		return true
	} catch (error) {
		logger.error('Morphdom failed', {
			error,
			errorMessage: error instanceof Error ? error.message : String(error),
			errorStack: error instanceof Error ? error.stack : undefined
		})
		return false
	} finally {
		// 🔥 恢复原始 insertBefore 方法
		Node.prototype.insertBefore = originalInsertBefore
	}
}

/**
 * 创建可执行的 script 元素
 */
function createExecutableScript(doc: Document, from: HTMLScriptElement): HTMLScriptElement {
	const script = doc.createElement('script')

	// 复制属性
	Array.from(from.attributes).forEach(attr => {
		script.setAttribute(attr.name, attr.value)
	})

	// 设置内容
	if (from.src) {
		script.async = false // 保证顺序
	} else {
		script.text = from.textContent || ''
	}

	return script
}
