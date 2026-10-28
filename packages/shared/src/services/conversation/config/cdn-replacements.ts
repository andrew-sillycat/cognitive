/**
 * CDN 替换配置
 * 定义需要替换的 CDN 资源及其本地路径映射
 */

export interface CdnReplacement {
	/** 资源名称 */
	name: string
	/** 检测规则：匹配 src/href 属性的正则表达式 */
	pattern: RegExp
	/** 本地文件路径（自动拼接 base path） */
	localPath: string
	/** 资源类型 */
	type: 'script' | 'link'
	/** 是否启用替换 */
	enabled: boolean
}

/**
 * 获取应用的 base URL 路径前缀
 *
 * 优先级:
 * 1. Vite 的 VITE_APP_BASE_PATH 环境变量 (推荐,打包时自动注入)
 * 2. 返回空字符串 (根路径部署)
 */
const getBaseUrl = (): string => {
	// ✅ 优先使用 Vite 的 VITE_APP_BASE_PATH
	const basePath = import.meta.env.VITE_APP_BASE_PATH
	if (basePath) {
		// 确保以 / 开头,去除末尾 /
		const normalized = basePath.startsWith('/') ? basePath : `/${basePath}`
		return normalized.endsWith('/') ? normalized.slice(0, -1) : normalized
	}
	return ''
}

/**
 * CDN 替换规则配置（自动拼接 base path）
 */
const createCdnReplacements = (): CdnReplacement[] => {
	const baseUrl = getBaseUrl()

	const rawReplacements = [
		// ECharts CDN 替换
		{
			name: 'ECharts',
			pattern:
				/https?:\/\/(cdn\.jsdelivr\.net|unpkg\.com|cdnjs\.cloudflare\.com)\/.*echarts.*\.js/i,
			localPath: '/libs/echarts.min.js',
			type: 'script' as const,
			enabled: true
		},

		// Tailwind CSS CDN 替换（JIT 编译器 JS 文件）
		{
			name: 'Tailwind CSS',
			pattern: /https?:\/\/cdn\.tailwindcss\.com(?:\/[\d.]+)?(?:\/.*)?/i,
			localPath: '/libs/tailwind.min.js',
			type: 'script' as const,
			enabled: true
		},

		// Chart.js CDN 替换
		{
			name: 'Chart.js',
			pattern:
				/https?:\/\/(cdn\.jsdelivr\.net|unpkg\.com|cdnjs\.cloudflare\.com)\/.*chart(?:\.js|js).*\.js/i,
			localPath: '/libs/chart.min.js',
			type: 'script' as const,
			enabled: true
		}
	]

	// 自动拼接 base path
	return rawReplacements.map(rule => ({
		...rule,
		localPath: `${baseUrl}${rule.localPath}`
	}))
}

/**
 * CDN 替换规则配置（已拼接 base path）
 */
export const CDN_REPLACEMENTS: CdnReplacement[] = createCdnReplacements()

/**
 * 获取启用的替换规则
 */
export const getEnabledReplacements = (): CdnReplacement[] => {
	return CDN_REPLACEMENTS.filter(r => r.enabled)
}
