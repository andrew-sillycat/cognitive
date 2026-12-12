/**
 * NProgress 加载进度条工具
 *
 * 提供跨平台的页面加载进度条功能
 *
 * @example
 * ```typescript
 * import { nprogress } from '@dintal/common'
 *
 * // 基本使用
 * nprogress.start()  // 开始进度条
 * nprogress.done()   // 完成进度条
 *
 * // 路由守卫集成
 * router.beforeEach((to, from, next) => {
 *   nprogress.start()
 *   next()
 * })
 *
 * router.afterEach(() => {
 *   nprogress.done()
 * })
 * ```
 */

import NProgress from 'nprogress'
import 'nprogress/nprogress.css'

// 默认配置
NProgress.configure({
  showSpinner: false, // 隐藏右上角的加载旋转器
  trickleSpeed: 200, // 自动递增间隔 (ms)
  minimum: 0.1, // 最小百分比
  easing: 'ease', // 动画缓动函数
  speed: 200 // 动画速度 (ms)
})

/**
 * NProgress 实例
 *
 * 方法:
 * - start(): 开始进度条
 * - set(n): 设置进度百分比 (0-1)
 * - inc(): 递增进度
 * - done(): 完成进度条
 * - configure(options): 自定义配置
 */
export const nprogress = NProgress

/**
 * 配置 NProgress
 *
 * @param options - 配置选项
 * @example
 * ```typescript
 * configureNProgress({
 *   showSpinner: true,
 *   trickleSpeed: 100
 * })
 * ```
 */
export function configureNProgress(options: Partial<NProgress.NProgressOptions>) {
  NProgress.configure(options)
}

/**
 * 启动进度条
 */
export function startProgress() {
  NProgress.start()
}

/**
 * 完成进度条
 */
export function doneProgress() {
  NProgress.done()
}

/**
 * 设置进度百分比
 *
 * @param n - 进度百分比 (0-1)
 */
export function setProgress(n: number) {
  NProgress.set(n)
}

/**
 * 递增进度
 *
 * @param amount - 递增量 (可选)
 */
export function incProgress(amount?: number) {
  NProgress.inc(amount)
}
