/**
 * Keep-Alive 管理
 *
 * 跨平台页面缓存管理解决方案
 *
 * @example
 * ```ts
 * // 1. 在 App.vue 中初始化
 * import { setupKeepAlive } from '@dintal/common'
 * setupKeepAlive()
 *
 * // 2. 在路由中配置 meta
 * {
 *   path: '/home',
 *   name: 'Home',
 *   component: () => import('@/views/home/index.vue'),
 *   meta: {
 *     keepAlive: true  // 缓存该页面
 *   }
 * }
 *
 * // 3. 在 template 中使用
 * <keep-alive :include="cachedViews">
 *   <component :is="Component" />
 * </keep-alive>
 * ```
 */

export type { KeepAliveMeta } from './composable'
export { setupKeepAlive, useKeepAlive } from './composable'
export type { KeepAliveState } from './store'
export { useKeepAliveStore } from './store'
