import { createLogger } from '@dintal/common'
import { getEnabledReplacements } from '../config/cdn-replacements'

const logger = createLogger('GlobalResourceLoader')

/**
 * 资源加载状态
 */
type LoadingState = 'idle' | 'loading' | 'loaded' | 'failed'

/**
 * 资源元数据
 */
interface ResourceMeta {
	name: string
	url: string
	state: LoadingState
	instance?: any
	error?: Error
}

/**
 * 全局资源加载器
 * - ECharts: 在父窗口加载一次,以对象引用的方式共享到各个 iframe(零拷贝)
 * - Tailwind CDN: 仅进行缓存预热; 每个 iframe 内部单独插入 <script src> 完成初始化
 * - Chart.js: 在父窗口加载一次,共享到各个 iframe
 */
class GlobalResourceLoader {
	private static instance: GlobalResourceLoader
	private resources = new Map<string, ResourceMeta>()
	private autoLoadEnabled = true

	private constructor() {
		this.initializeResources()
	}

	static getInstance(): GlobalResourceLoader {
		if (!this.instance) {
			this.instance = new GlobalResourceLoader()
		}
		return this.instance
	}

	private initializeResources(): void {
		const replacements = getEnabledReplacements()

		replacements.forEach(replacement => {
			this.resources.set(replacement.name, {
				name: replacement.name,
				url: replacement.localPath,
				state: 'idle'
			})
		})

		logger.debug('Initialized resources', Array.from(this.resources.keys()))
	}

	/**
	 * 应用启动时空闲预加载
	 */
	async preloadAll(): Promise<void> {
		if (!this.autoLoadEnabled) return

		const loadTask = async () => {
			const promises = Array.from(this.resources.keys()).map(name => this.loadResource(name))
			const results = await Promise.allSettled(promises)
			const ok = results.filter(r => r.status === 'fulfilled').length
			const fail = results.filter(r => r.status === 'rejected').length
			logger.info(`Preload completed: ${ok} ok, ${fail} fail`)
		}

		if ('requestIdleCallback' in window) {
			;(window as any).requestIdleCallback(() => loadTask())
		} else {
			setTimeout(() => loadTask(), 100)
		}
	}

	/**
	 * 预加载单个资源
	 * - ECharts: 读出 window.echarts 保存为 instance
	 * - Tailwind: 仅预热缓存,不保存 instance(需要在每个文档执行)
	 * - Chart.js: 读出 window.Chart 保存为 instance
	 */
	private async loadResource(name: string): Promise<void> {
		const meta = this.resources.get(name)
		if (!meta) throw new Error(`Unknown resource: ${name}`)

		if (meta.state === 'loaded') return
		if (meta.state === 'loading') {
			return new Promise((resolve, reject) => {
				const check = () => {
					if (meta.state === 'loaded') resolve()
					else if (meta.state === 'failed') reject(meta.error)
					else setTimeout(check, 50)
				}
				check()
			})
		}

		meta.state = 'loading'

		return new Promise((resolve, reject) => {
			const script = document.createElement('script')
			script.src = meta.url
			script.async = true

			script.onload = () => {
				if (name === 'Tailwind CSS') {
					// 不缓存实例,只做缓存预热
					meta.instance = undefined
					meta.state = 'loaded'
					logger.debug(`✅ Tailwind prewarmed: ${meta.url}`)
					resolve()
					return
				}

				const globalVarName = this.getGlobalVarName(name)
				const instance = (window as any)[globalVarName]
				if (!instance) {
					const error = new Error(`Failed to find global variable: ${globalVarName}`)
					meta.state = 'failed'
					meta.error = error
					logger.error('Failed to find global variable', error)
					reject(error)
					return
				}

				meta.instance = instance
				meta.state = 'loaded'
				;(window as any)[`__SHARED_${name.toUpperCase().replace(/\s+/g, '_')}__`] = instance
				logger.debug(`✅ Loaded: ${name} (${meta.url})`)
				resolve()
			}

			script.onerror = () => {
				const e = new Error(`Failed to load: ${name} (${meta.url})`)
				meta.state = 'failed'
				meta.error = e
				logger.error('Failed to load resource', e)
				reject(e)
			}

			document.head.appendChild(script)
		})
	}

	private getGlobalVarName(name: string): string {
		const mapping: Record<string, string> = {
			ECharts: 'echarts',
			'Tailwind CSS': 'tailwind',
			'Chart.js': 'Chart'
		}
		return mapping[name] || name.toLowerCase()
	}

	/**
	 * 注入到 iframe：
	 * - ECharts: 直接零拷贝共享 window.echarts 引用
	 * - Tailwind: 若 iframe 内无 tailwind 脚本,插入 <script src> 到 iframe(命中缓存,极快)
	 * - Chart.js: 直接零拷贝共享 window.Chart 引用
	 * @returns Promise<void> 如果注入了 Tailwind,会等待其初始化完成
	 */
	async injectToIframe(
		iframeWindow: Window,
		options: { force?: boolean; only?: string[] } = {}
	): Promise<void> {
		const { force = false, only } = options
		const promises: Promise<void>[] = []

		this.resources.forEach((meta, name) => {
			if (only && !only.includes(name)) return
			// 不再因未预加载而跳过注入；即使未 loaded 也尝试插入 <script src>

			if (name === 'Tailwind CSS') {
				// ✅ 创建 Promise 等待 Tailwind 加载和初始化
				const promise = new Promise<void>((resolve, reject) => {
					try {
						const doc = iframeWindow.document
						// 已有 tailwind 标记或脚本时跳过
						const exists =
							!!(iframeWindow as any).tailwind ||
							!!doc.querySelector('script[data-tailwind-cdn], script[src*="tailwind"]')
						if (exists && !force) {
							resolve()
							return
						}

						const s = doc.createElement('script')
						s.src = meta.url
						// ✅ 移除 async,改为同步阻塞加载
						s.async = false
						s.setAttribute('data-tailwind-cdn', 'true')

						s.onload = () => {
							// ✅ 等待 Tailwind 完成初始扫描和编译
							// Tailwind Play CDN 在 load 后会自动扫描和编译,需要等待一个微任务
							requestAnimationFrame(() => {
								requestAnimationFrame(() => {
									logger.debug('Tailwind CSS injected and initialized')
									resolve()
								})
							})
						}

						s.onerror = () => {
							reject(new Error('Tailwind script load failed'))
						}

						doc.head ? doc.head.appendChild(s) : doc.body.appendChild(s)
					} catch (e) {
						reject(e)
					}
				})
				promises.push(promise)
				return
			}

			// ✅ 按需注入 ECharts（若 iframe 内未就绪）
			if (name === 'ECharts') {
				const promise = new Promise<void>((resolve, reject) => {
					try {
						const doc = iframeWindow.document
						const hasGlobal = !!(iframeWindow as any).echarts
						const hasScript = !!doc.querySelector(
							'script[data-echarts-cdn], script[src*="echarts"]'
						)
						if ((hasGlobal || hasScript) && !force) {
							resolve()
							return
						}

						const s = doc.createElement('script')
						s.src = meta.url
						s.async = false
						s.setAttribute('data-echarts-cdn', 'true')
						s.onload = () => {
							logger.debug('ECharts injected')
							resolve()
						}
						s.onerror = () => reject(new Error('ECharts script load failed'))
						doc.head ? doc.head.appendChild(s) : doc.body.appendChild(s)
					} catch (e) {
						reject(e)
					}
				})
				promises.push(promise)
				return
			}

			// ✅ 按需注入 Chart.js（若 iframe 内未就绪）
			if (name === 'Chart.js') {
				const promise = new Promise<void>((resolve, reject) => {
					try {
						const doc = iframeWindow.document
						const hasGlobal = !!(iframeWindow as any).Chart
						const hasScript = !!doc.querySelector(
							'script[data-chartjs-cdn], script[src*="chart"]'
						)
						if ((hasGlobal || hasScript) && !force) {
							resolve()
							return
						}

						const s = doc.createElement('script')
						s.src = meta.url
						s.async = false
						s.setAttribute('data-chartjs-cdn', 'true')
						s.onload = () => {
							logger.debug('Chart.js injected')
							resolve()
						}
						s.onerror = () => reject(new Error('Chart.js script load failed'))
						doc.head ? doc.head.appendChild(s) : doc.body.appendChild(s)
					} catch (e) {
						reject(e)
					}
				})
				promises.push(promise)
				return
			}
		})

		// ✅ 等待所有注入的资源完成加载
		if (promises.length > 0) {
			await Promise.all(promises)
		}
	}

	getResource(name: string): any {
		const meta = this.resources.get(name)
		return meta?.instance
	}

	getState(name: string): LoadingState {
		return this.resources.get(name)?.state || 'idle'
	}

	getSummary(): Record<string, LoadingState> {
		const summary: Record<string, LoadingState> = {}
		this.resources.forEach((meta, name) => (summary[name] = meta.state))
		return summary
	}

	disableAutoLoad(): void {
		this.autoLoadEnabled = false
	}

	enableAutoLoad(): void {
		this.autoLoadEnabled = true
	}

	cleanup(): void {
		this.resources.forEach(meta => {
			meta.state = 'idle'
			meta.instance = undefined
			meta.error = undefined
		})
		logger.debug('Cleanup completed')
	}
}

export const globalResourceLoader = GlobalResourceLoader.getInstance()

// 🔥 应用启动时预加载所有资源
if (typeof window !== 'undefined') {
	globalResourceLoader.preloadAll()
}
