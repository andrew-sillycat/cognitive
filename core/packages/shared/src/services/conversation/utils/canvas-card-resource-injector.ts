/**
 * Canvas Card 资源注入器
 *
 * 功能:
 * - 将 CSS/JS/External 资源注入到 HTML 中
 * - 替换相对路径为 API URL
 * - 注入 canvasData 到 window.canvasData
 *
 * 职责:
 * - 专注于资源注入逻辑
 * - 配合 html-processor 处理 HTML
 */

import { createLogger } from '@dintal/common'
import type { AssetLocation, CanvasResource } from '../types'

const logger = createLogger('CanvasCardResourceInjector')

/**
 * Canvas Card 资源注入器类
 */
export class CanvasCardResourceInjector {
	/**
	 * 将 CSS、JS、External 资源注入到 HTML 中
	 *
	 * @param html - 原始 HTML 字符串
	 * @param resources - 资源列表
	 * @param assetLocations - 资源位置映射 (可选)
	 * @returns 注入资源后的 HTML 字符串
	 */
	injectResources(
		html: string,
		resources: CanvasResource[],
		assetLocations?: AssetLocation[]
	): string {
		try {
			// 步骤 1: 解析 HTML
			const doc = this.parseHtml(html)

			// 步骤 2: 清除原有的 script 和 link stylesheet 标签
			this.clearExistingResources(doc)

			// 步骤 3: 注入 external 资源 (在 head 最前面)
			this.injectExternalScripts(doc, resources)

			// 步骤 4: 注入 CSS 资源
			this.injectCssResources(doc, resources)

			// 步骤 5: 注入 JS 资源 (在 body 末尾)
			this.injectJsResources(doc, resources)

			// 步骤 6: 替换资源路径为网络地址
			if (assetLocations && assetLocations.length > 0) {
				this.replaceAssetPaths(doc, assetLocations)
			}

			// 步骤 7: 序列化回 HTML 字符串
			return this.serializeHtml(doc)
		} catch (error) {
			logger.error('Failed to inject resources', { error })
			return html // 降级返回原始 HTML
		}
	}

	/**
	 * 将 canvasData 注入到 HTML 的 window.canvasData 中
	 *
	 * @param html - 原始 HTML 字符串 (已注入资源的 HTML)
	 * @param canvasData - 要注入的数据
	 * @returns 注入 canvasData 后的 HTML 字符串
	 */
	injectCanvasData(html: string, canvasData: unknown): string {
		if (!canvasData) {
			return html
		}

		try {
			// 🔥 使用 DOM 操作而非字符串替换,确保 script 在 head 内部
			const parser = new DOMParser()
			const doc = parser.parseFromString(html, 'text/html')

			const head = doc.querySelector('head')
			if (!head) {
				logger.warn('No <head> found, prepending script to HTML')
				const canvasScript = `<script>window.canvasData=${JSON.stringify(canvasData)}</script>`
				return canvasScript + '\n' + html
			}

			// 在 head 的第一个位置插入 canvasData script
			const canvasScriptElement = doc.createElement('script')
			canvasScriptElement.textContent = `window.canvasData=${JSON.stringify(canvasData)}`
			head.insertBefore(canvasScriptElement, head.firstChild)

			return doc.documentElement.outerHTML
		} catch (error) {
			logger.error('Failed to inject canvasData', { error })
			return html
		}
	}

	// ==================== 私有方法 ====================

	/**
	 * 解析 HTML 字符串为 Document
	 */
	private parseHtml(html: string): Document {
		const parser = new DOMParser()
		const doc = parser.parseFromString(html, 'text/html')

		// 确保存在 head 和 body
		if (!doc.querySelector('head')) {
			const head = doc.createElement('head')
			doc.documentElement.insertBefore(head, doc.body)
		}
		if (!doc.querySelector('body')) {
			const body = doc.createElement('body')
			doc.documentElement.appendChild(body)
		}

		return doc
	}

	/**
	 * 清除原有的 script 和 link stylesheet 标签
	 */
	private clearExistingResources(doc: Document): void {
		// 清除所有 <script> 标签
		const existingScripts = doc.querySelectorAll('script')
		existingScripts.forEach(script => script.remove())

		// 清除所有 <link rel="stylesheet"> 标签
		const existingStylesheets = doc.querySelectorAll('link[rel="stylesheet"]')
		existingStylesheets.forEach(link => link.remove())
	}

	/**
	 * 注入 external 资源 (CDN 脚本)
	 */
	private injectExternalScripts(doc: Document, resources: CanvasResource[]): void {
		const head = doc.querySelector('head')!
		const externalResources = resources.filter(r => r.kind === 'external' && r.url)

		// 🔥 在 head 最前面插入 (保证优先加载)
		externalResources.forEach(resource => {
			const script = doc.createElement('script')
			script.src = resource.url!
			script.type = 'text/javascript'
			head.insertBefore(script, head.firstChild)
		})
	}

	/**
	 * 注入 CSS 资源
	 */
	private injectCssResources(doc: Document, resources: CanvasResource[]): void {
		const head = doc.querySelector('head')!
		const cssResources = resources.filter(r => r.kind === 'css' && r.content)

		cssResources.forEach(resource => {
			const style = doc.createElement('style')
			style.textContent = resource.content!
			head.appendChild(style)
		})
	}

	/**
	 * 注入 JS 资源
	 */
	private injectJsResources(doc: Document, resources: CanvasResource[]): void {
		const body = doc.querySelector('body')!
		const jsResources = resources.filter(r => r.kind === 'js' && r.content)

		// 🔥 在 body 末尾插入 (等待 DOM 加载)
		jsResources.forEach(resource => {
			const script = doc.createElement('script')
			script.textContent = resource.content!
			script.type = 'text/javascript'
			body.appendChild(script)
		})
	}

	/**
	 * 替换 HTML 中的资源相对路径为网络地址
	 */
	private replaceAssetPaths(doc: Document, assetLocations: AssetLocation[]): void {
		// 构建路径映射表 (path -> url)
		const pathToUrlMap = this.buildPathMap(assetLocations)

		if (pathToUrlMap.size === 0) {
			return
		}

		// 1. 替换 <img> 标签的 src 属性
		this.replaceImagePaths(doc, pathToUrlMap)

		// 2. 替换 <source> 标签的 src 和 srcset 属性
		this.replaceSourcePaths(doc, pathToUrlMap)

		// 3. 替换 <audio> 和 <video> 标签的 src 属性
		this.replaceMediaPaths(doc, pathToUrlMap)

		// 4. 替换 <link> 标签的 href 属性
		this.replaceLinkPaths(doc, pathToUrlMap)

		// 5. 替换内联样式中的 url()
		this.replaceInlineStyles(doc, pathToUrlMap)

		// 6. 替换 <style> 标签中的 url()
		this.replaceStyleTags(doc, pathToUrlMap)

		// 7. 替换 <script> 标签中的资源路径
		this.replaceScriptPaths(doc, pathToUrlMap)
	}

	/**
	 * 构建路径映射表
	 */
	private buildPathMap(assetLocations: AssetLocation[]): Map<string, string> {
		const pathToUrlMap = new Map<string, string>()
		assetLocations.forEach(asset => {
			if (asset.exists && asset.path && asset.url) {
				pathToUrlMap.set(asset.path, asset.url)
			}
		})
		return pathToUrlMap
	}

	/**
	 * 替换图片路径
	 */
	private replaceImagePaths(doc: Document, pathToUrlMap: Map<string, string>): void {
		const images = doc.querySelectorAll('img[src]')
		images.forEach(img => {
			const src = img.getAttribute('src')
			if (src && pathToUrlMap.has(src)) {
				img.setAttribute('src', pathToUrlMap.get(src)!)
			}
		})
	}

	/**
	 * 替换 source 标签路径
	 */
	private replaceSourcePaths(doc: Document, pathToUrlMap: Map<string, string>): void {
		const sources = doc.querySelectorAll('source[src], source[srcset]')
		sources.forEach(source => {
			const src = source.getAttribute('src')
			if (src && pathToUrlMap.has(src)) {
				source.setAttribute('src', pathToUrlMap.get(src)!)
			}

			const srcset = source.getAttribute('srcset')
			if (srcset) {
				const newSrcset = this.replaceSrcset(srcset, pathToUrlMap)
				if (newSrcset !== srcset) {
					source.setAttribute('srcset', newSrcset)
				}
			}
		})
	}

	/**
	 * 替换 srcset 属性中的路径
	 * 格式: "path1 1x, path2 2x" 或 "path1 100w, path2 200w"
	 */
	private replaceSrcset(srcset: string, pathToUrlMap: Map<string, string>): string {
		return srcset
			.split(',')
			.map(item => {
				const parts = item.trim().split(/\s+/)
				if (parts.length >= 1 && parts[0]) {
					const path = parts[0]
					if (pathToUrlMap.has(path)) {
						const newPath = pathToUrlMap.get(path)
						if (newPath) {
							parts[0] = newPath
						}
					}
				}
				return parts.join(' ')
			})
			.join(', ')
	}

	/**
	 * 替换媒体标签路径
	 */
	private replaceMediaPaths(doc: Document, pathToUrlMap: Map<string, string>): void {
		const media = doc.querySelectorAll('audio[src], video[src]')
		media.forEach(element => {
			const src = element.getAttribute('src')
			if (src && pathToUrlMap.has(src)) {
				element.setAttribute('src', pathToUrlMap.get(src)!)
			}
		})
	}

	/**
	 * 替换 link 标签路径
	 */
	private replaceLinkPaths(doc: Document, pathToUrlMap: Map<string, string>): void {
		const links = doc.querySelectorAll('link[href]')
		links.forEach(link => {
			const href = link.getAttribute('href')
			if (href && pathToUrlMap.has(href)) {
				link.setAttribute('href', pathToUrlMap.get(href)!)
			}
		})
	}

	/**
	 * 替换内联样式中的 url()
	 */
	private replaceInlineStyles(doc: Document, pathToUrlMap: Map<string, string>): void {
		const elementsWithStyle = doc.querySelectorAll('[style]')
		elementsWithStyle.forEach(element => {
			const style = element.getAttribute('style')
			if (style) {
				const newStyle = this.replaceCssUrls(style, pathToUrlMap)
				if (newStyle !== style) {
					element.setAttribute('style', newStyle)
				}
			}
		})
	}

	/**
	 * 替换 style 标签中的 url()
	 */
	private replaceStyleTags(doc: Document, pathToUrlMap: Map<string, string>): void {
		const styles = doc.querySelectorAll('style')
		styles.forEach(style => {
			if (style.textContent) {
				style.textContent = this.replaceCssUrls(style.textContent, pathToUrlMap)
			}
		})
	}

	/**
	 * 替换 CSS 中的 url() 路径
	 * 匹配: url("path") 或 url('path') 或 url(path)
	 */
	private replaceCssUrls(css: string, pathToUrlMap: Map<string, string>): string {
		const urlRegex = /url\(\s*(['"]?)([^'")]+)\1\s*\)/g
		return css.replace(urlRegex, (match, quote, path) => {
			const trimmedPath = path.trim()
			if (pathToUrlMap.has(trimmedPath)) {
				return `url(${quote}${pathToUrlMap.get(trimmedPath)}${quote})`
			}
			return match
		})
	}

	/**
	 * 替换 script 标签中的资源路径
	 */
	private replaceScriptPaths(doc: Document, pathToUrlMap: Map<string, string>): void {
		const scripts = doc.querySelectorAll('script')
		scripts.forEach(script => {
			if (script.textContent) {
				script.textContent = this.replaceJsResourcePaths(script.textContent, pathToUrlMap)
			}
		})
	}

	/**
	 * 替换 JavaScript 代码中的资源路径
	 */
	private replaceJsResourcePaths(js: string, pathToUrlMap: Map<string, string>): string {
		let result = js

		// 从长到短排序 (避免短路径误匹配长路径的一部分)
		const sortedPaths = Array.from(pathToUrlMap.keys()).sort((a, b) => b.length - a.length)

		for (const path of sortedPaths) {
			const url = pathToUrlMap.get(path)!

			// 替换字符串字面量中的路径: "path" 或 'path' 或 `path`
			const doubleQuoteRegex = new RegExp(`"(${this.escapeRegExp(path)})"`, 'g')
			const singleQuoteRegex = new RegExp(`'(${this.escapeRegExp(path)})'`, 'g')
			const backtickRegex = new RegExp(`\`(${this.escapeRegExp(path)})\``, 'g')

			result = result.replace(doubleQuoteRegex, `"${url}"`)
			result = result.replace(singleQuoteRegex, `'${url}'`)
			result = result.replace(backtickRegex, `\`${url}\``)
		}

		return result
	}

	/**
	 * 转义正则表达式特殊字符
	 */
	private escapeRegExp(str: string): string {
		return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
	}

	/**
	 * 序列化 Document 为 HTML 字符串
	 */
	private serializeHtml(doc: Document): string {
		return doc.documentElement.outerHTML
	}
}

/**
 * 单例导出
 */
export const canvasCardResourceInjector = new CanvasCardResourceInjector()
