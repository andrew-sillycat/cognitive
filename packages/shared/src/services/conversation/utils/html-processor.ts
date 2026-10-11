/**
 * HTML 处理器
 *
 * 功能:
 * - 修复未闭合的 HTML 标签
 * - 延迟执行 script 标签 (等待内容完整)
 * - let/const → var 转换 (避免流式更新时重复声明)
 */

import { createLogger } from '@dintal/common'
import { cdnReplacer } from './cdn-replacer'

const logger = createLogger('HtmlProcessor')

/**
 * HTML 处理配置
 */
export interface HtmlProcessConfig {
	/** 是否修复未闭合标签 (默认 true) */
	fixUnclosedTags?: boolean
	/** 是否延迟执行 script (默认 true) */
	deferScriptExecution?: boolean
	/** 是否转换 let/const 为 var (默认 true) */
	convertToVar?: boolean
}

/**
 * HTML 处理结果
 */
export interface HtmlProcessResult {
	/** 处理后的 HTML */
	html: string
	/** 是否需要更新 */
	needsUpdate: boolean
}

/**
 * HTML 处理器类
 */
export class HtmlProcessor {
	/**
	 * 处理 HTML 内容
	 */
	process(content: string, config: HtmlProcessConfig = {}): HtmlProcessResult {
		const {
			fixUnclosedTags = true,
			deferScriptExecution = true,
			convertToVar = true
		} = config

		let html = content

		// 步骤 0: 检测并替换 CDN 资源为本地路径
		const detection = cdnReplacer.detect(html)
		if (detection.hasCdn) {
			logger.info('Detected CDN resources', detection.resources)
			html = cdnReplacer.replace(html)
		}

		// 步骤 1: 将 let/const 替换为 var (避免流式更新时重复声明)
		if (convertToVar) {
			html = this.convertToVar(html)
		}

		// 步骤 2: 延迟执行 script 标签
		if (deferScriptExecution) {
			html = this.deferScriptExecution(html)
		}

		// 步骤 3: 修复未闭合的标签 (可选,如果内容已经是完整 HTML 可以跳过)
		if (fixUnclosedTags) {
			html = this.fixUnclosedTags(html)
		}

		return {
			html,
			needsUpdate: true
		}
	}

	/**
	 * 将 let/const 声明转换为 var
	 * 🔥 使用正则替换，避免 DOMParser
	 */
	private convertToVar(html: string): string {
		try {
			// 🔥 只替换完整的 <script>...</script> 标签对
			return html.replace(
				/(<script\b[^>]*>)([\s\S]*?)(<\/script>)/gi,
				(_match, openTag, scriptContent, closeTag) => {
					const converted = scriptContent
						.replace(/\blet\s+/g, 'var ')
						.replace(/\bconst\s+/g, 'var ')

					return openTag + converted + closeTag
				}
			)
		} catch (e) {
			logger.warn('convertToVar failed', e)
			return html
		}
	}

	/**
	 * 将内联 <script> 标记为延迟执行
	 * 🔥 使用正则替换，避免 DOMParser 破坏不完整的 HTML 片段
	 */
	private deferScriptExecution(html: string): string {
		try {
			// 仅当包含 <script 时再处理
			if (!/<script\b/i.test(html)) return html

			// 🔥 使用正则匹配内联 script（不包含 src 属性）
			// 匹配完整的 <script>...</script> 标签对
			const inlineScriptPattern = /<script\b(?![^>]*\bsrc\s*=)([^>]*)>([\s\S]*?)<\/script>/gi

			const processed = html.replace(inlineScriptPattern, (match, attrs, scriptContent) => {
				// 检查是否已经是延迟脚本
				if (/type\s*=\s*["']application\/deferred-js["']/.test(attrs)) {
					return match
				}
				if (/data-defer\s*=\s*["']true["']/.test(attrs)) {
					return match
				}

				// 提取原始 type
				const typeMatch = attrs.match(/type\s*=\s*["']([^"']+)["']/)
				const origType = typeMatch ? typeMatch[1] : ''

				// 构建新属性
				let newAttrs = attrs
				if (origType && origType !== 'application/deferred-js') {
					// 替换 type 并保存原始值
					newAttrs = newAttrs.replace(/type\s*=\s*["'][^"']+["']/, '')
					newAttrs += ` type="application/deferred-js" data-orig-type="${origType}" data-defer="true"`
				} else {
					// 添加新属性
					newAttrs += ` type="application/deferred-js" data-defer="true"`
				}

				return `<script${newAttrs}>${scriptContent}</script>`
			})

			return processed
		} catch (e) {
			logger.warn('deferScriptExecution failed', e)
			return html
		}
	}

	/**
	 * 修复未闭合的 HTML 标签
	 * 只有当 HTML 不完整时才使用 DOMParser 修复
	 */
	private fixUnclosedTags(html: string): string {
		// 如果已经是完整的 HTML 文档,直接返回
		if (this.isCompleteHtml(html)) {
			return html
		}

		try {
			const parser = new DOMParser()
			const doc = parser.parseFromString(html, 'text/html')

			// 检查是否有解析错误
			const parserError = doc.querySelector('parsererror')
			if (parserError) {
				return html
			}

			// 返回完整的 HTML 文档结构(浏览器会自动闭合未闭合的标签)
			return doc.documentElement.outerHTML
		} catch (e) {
			logger.warn('fixUnclosedTags failed', e)
			return html
		}
	}

	/**
	 * 检查是否是完整的 HTML 文档
	 */
	private isCompleteHtml(html: string): boolean {
		const trimmed = html.trim().toLowerCase()
		return (
			(trimmed.startsWith('<!doctype') || trimmed.startsWith('<html')) &&
			trimmed.includes('<head') &&
			trimmed.includes('<body')
		)
	}

}

/**
 * 单例导出
 */
export const htmlProcessor = new HtmlProcessor()
