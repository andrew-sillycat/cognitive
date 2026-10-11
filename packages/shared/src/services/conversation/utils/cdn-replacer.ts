import { createLogger } from '@dintal/common'
import { getEnabledReplacements, type CdnReplacement } from '../config/cdn-replacements'

const logger = createLogger('CdnReplacer')

/**
 * CDN 检测结果
 */
export interface DetectionResult {
	/** 是否检测到 CDN 资源 */
	hasCdn: boolean
	/** 检测到的资源列表 */
	resources: Array<{ name: string; url: string }>
}

/**
 * CDN 替换器
 * 负责检测和替换 HTML 中的 CDN 资源引用
 */
export class CdnReplacer {
	private replacements: CdnReplacement[]

	// 共享模式开关
	// - ECharts: 使用全局共享(父窗口加载一次, iframe 内不再通过 <script src> 加载)
	// - Tailwind: 由每个 iframe 独立初始化 (globalResourceLoader 负责注入 <script src>)
	// - Chart.js: 使用全局共享
	private useSharedEcharts = false
	private manageTailwindPerIframe = true
	private useSharedChartjs = false

	constructor() {
		this.replacements = getEnabledReplacements()
	}

	/**
	 * 启用/禁用共享模式(可供未来按需切换)
	 */
	public setSharedOptions(opts: {
		echarts?: boolean
		tailwindPerIframe?: boolean
		chartjs?: boolean
	}) {
		if (typeof opts.echarts === 'boolean') this.useSharedEcharts = opts.echarts
		if (typeof opts.tailwindPerIframe === 'boolean')
			this.manageTailwindPerIframe = opts.tailwindPerIframe
		if (typeof opts.chartjs === 'boolean') this.useSharedChartjs = opts.chartjs
	}

	/**
	 * 替换 HTML 中的 CDN 引用
	 * @param html 原始 HTML
	 * @returns 替换后的 HTML
	 */
	public replace(html: string): string {
		let result = html

		// 1. 替换/移除 <script src> 标签中的 CDN
		result = this.replaceScriptTags(result)

		// 2. 替换 <link href> 标签中的 CDN
		result = this.replaceLinkTags(result)

		return result
	}

	/**
	 * 替换/移除 <script> 标签中的 CDN 引用
	 * - 对于 ECharts: 共享模式下直接移除整段 <script src>...</script>
	 * - 对于 Tailwind: 直接替换为本地路径，保留 src 属性，让脚本正常加载
	 * - 对于 Chart.js: 共享模式下直接移除
	 * - 其他脚本: 替换为本地路径
	 */
	private replaceScriptTags(html: string): string {
		const scriptReplacements = this.replacements.filter(r => r.type === 'script')
		if (scriptReplacements.length === 0) return html

		// 优先匹配完整的 <script ... src="...">...</script>
		const fullScriptTag = /<script\b([^>]*?)\bsrc\s*=\s*["']([^"']+)["']([^>]*)>\s*<\/script>/gi
		let processed = html.replace(fullScriptTag, (match, beforeSrc, srcUrl, afterSrc) => {
			for (const rule of scriptReplacements) {
				const isCdn = rule.pattern.test(srcUrl)
				const isLocalLib = srcUrl === rule.localPath || srcUrl.endsWith(rule.localPath)
				if (isCdn || isLocalLib) {
					// ECharts 共享: 占位以便保存时可恢复原始外链
					if (this.useSharedEcharts && rule.name === 'ECharts') {
						return `<script data-removed="echarts" data-orig-src="${srcUrl}"></script>`
					}
					// Chart.js 共享: 占位以便保存时可恢复原始外链
					if (this.useSharedChartjs && rule.name === 'Chart.js') {
						return `<script data-removed="chartjs" data-orig-src="${srcUrl}"></script>`
					}
					// ✅ Tailwind: 直接替换为本地路径，保留 src 属性
					if (this.manageTailwindPerIframe && rule.name === 'Tailwind CSS') {
						return `<script${beforeSrc} src="${rule.localPath}" data-orig-src="${srcUrl}" data-tailwind-cdn="true"${afterSrc}></script>`
					}
					// 默认: 替换为本地路径
					return `<script${beforeSrc} src="${rule.localPath}" data-orig-src="${srcUrl}"${afterSrc}></script>`
				}
			}
			return match
		})

		// 再处理仅匹配到开标签但没有成对闭合的极端情况(通常外链脚本为空体)
		const openScriptTag = /<script\b([^>]*?)\bsrc\s*=\s*["']([^"']+)["']([^>]*)>/gi
		processed = processed.replace(openScriptTag, (match, beforeSrc, srcUrl, afterSrc) => {
			for (const rule of scriptReplacements) {
				if (rule.pattern.test(srcUrl)) {
					if (this.useSharedEcharts && rule.name === 'ECharts') {
						return `<script data-removed="echarts" data-orig-src="${srcUrl}"></script>`
					}
					if (this.useSharedChartjs && rule.name === 'Chart.js') {
						return `<script data-removed="chartjs" data-orig-src="${srcUrl}"></script>`
					}
					// ✅ Tailwind: 直接替换为本地路径，保留 src 属性
					if (this.manageTailwindPerIframe && rule.name === 'Tailwind CSS') {
						return `<script${beforeSrc} src="${rule.localPath}" data-orig-src="${srcUrl}" data-tailwind-cdn="true"${afterSrc}>`
					}
					return `<script${beforeSrc} src="${rule.localPath}" data-orig-src="${srcUrl}"${afterSrc}>`
				}
			}
			return match
		})

		return processed
	}

	/**
	 * 替换 <link> 标签中的 CDN 引用
	 * @param html 原始 HTML
	 * @returns 替换后的 HTML
	 */
	private replaceLinkTags(html: string): string {
		const linkReplacements = this.replacements.filter(r => r.type === 'link')
		if (linkReplacements.length === 0) return html

		return html.replace(
			/<link\b([^>]*?)(?:\bhref\s*=\s*["']([^"']+)["'])([^>]*?)>/gi,
			(match, beforeHref, hrefUrl, afterHref) => {
				for (const rule of linkReplacements) {
					if (rule.pattern.test(hrefUrl)) {
						logger.info(`替换 ${rule.name} CDN: ${hrefUrl} → ${rule.localPath}`)
						return `<link${beforeHref} href="${rule.localPath}" data-orig-href="${hrefUrl}" rel="stylesheet"${afterHref}>`
					}
				}
				return match
			}
		)
	}

	/**
	 * 检测 HTML 中是否包含 CDN 引用
	 * @param html HTML 内容
	 * @returns 检测结果
	 */
	public detect(html: string): DetectionResult {
		const detected: Array<{ name: string; url: string }> = []

		for (const rule of this.replacements) {
			if (rule.type === 'script') {
				const regex = /<script\b[^>]*?\bsrc\s*=\s*["']([^"']+)["'][^>]*?>/gi
				let match
				while ((match = regex.exec(html)) !== null) {
					const url = match[1]
					if (url && rule.pattern.test(url)) {
						detected.push({ name: rule.name, url })
					}
				}
			} else if (rule.type === 'link') {
				const regex = /<link\b[^>]*?\bhref\s*=\s*["']([^"']+)["'][^>]*?>/gi
				let match
				while ((match = regex.exec(html)) !== null) {
					const url = match[1]
					if (url && rule.pattern.test(url)) {
						detected.push({ name: rule.name, url })
					}
				}
			}
		}

		return {
			hasCdn: detected.length > 0,
			resources: detected
		}
	}
}

// 导出单例
export const cdnReplacer = new CdnReplacer()
