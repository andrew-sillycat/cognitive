/**
 * Keep-Alive Composable
 *
 * 提供基于路由 meta 的自动缓存管理
 *
 * 核心功能:
 * - 监听路由变化,根据 meta 配置自动添加/移除缓存
 * - 支持 keepAlive: 是否缓存
 * - 支持 leaveRmCache: 离开时移除缓存
 * - 支持 cacheGroup: 缓存组 (一组相关页面)
 * - 支持 noCache: 强制不缓存
 *
 * 使用场景:
 * - 在 App.vue 中调用 setupKeepAlive() 初始化
 * - 通过路由 meta 声明式配置缓存策略
 */

import { watch } from 'vue'
import type { RouteLocationNormalized } from 'vue-router'
import { useRouter } from 'vue-router'
import { createLogger } from '../utils/logger'
import { useKeepAliveStore } from './store'

const logger = createLogger('useKeepAlive')

/**
 * 路由 Meta 扩展
 */
export interface KeepAliveMeta {
  /**
   * 是否缓存该页面
   * @default false
   */
  keepAlive?: boolean

  /**
   * 强制不缓存 (优先级高于 keepAlive)
   * @default false
   */
  noCache?: boolean

  /**
   * 离开页面时移除缓存
   * 使用场景: 详情页进入子页面时缓存,返回后不缓存
   * @default false
   */
  leaveRmCache?: boolean

  /**
   * 缓存组 - 一组相关页面的组件名称
   * 使用场景: 多步骤表单,一组页面共同缓存或清除
   * @example ['StepOne', 'StepTwo', 'StepThree']
   */
  cacheGroup?: string[]

  /**
   * 自定义缓存 key (用于区分相同组件的不同实例)
   * 默认使用 route.path
   * @example 'AgentDetail-123' (用于区分不同 ID 的详情页)
   */
  key?: string
}

/**
 * 存储上一个路由信息 (用于 leaveRmCache 判断)
 */
let previousRoute: RouteLocationNormalized | null = null

/**
 * 当前激活的缓存组
 */
let activeCacheGroup: string[] = []

/**
 * 自动设置 Keep-Alive 缓存
 *
 * 监听路由变化,根据 meta 配置自动管理缓存
 *
 * @example
 * ```ts
 * // 在 App.vue 的 <script setup> 中调用
 * import { setupKeepAlive } from '@dintal/common'
 *
 * setupKeepAlive()
 * ```
 */
export function setupKeepAlive(): void {
  const router = useRouter()
  const keepAliveStore = useKeepAliveStore()

  // 监听路由变化
  watch(
    () => router.currentRoute.value,
    (currentRoute, _oldRoute) => {
      const meta = currentRoute.meta as KeepAliveMeta

      logger.debug('路由变化', {
        from: previousRoute?.name,
        to: currentRoute.name,
        activeCacheGroup,
        cachedViews: keepAliveStore.getCachedViews()
      })

      // 记录被移除的组件（用于避免步骤 3 重新添加）
      const removedCache: string[] = []

      // 1. 处理上一个路由的 leaveRmCache (优先级最高!)
      // 只在离开 cacheGroup 时触发 (当前路由不在上一个路由的 cacheGroup 中)
      if (previousRoute) {
        const prevMeta = previousRoute.meta as KeepAliveMeta
        const prevName = previousRoute.name as string

        if (prevMeta.leaveRmCache && prevMeta.keepAlive && prevName) {
          // 检查: 如果上一个路由有 cacheGroup,只有在离开 cacheGroup 时才移除缓存
          if (prevMeta.cacheGroup && prevMeta.cacheGroup.length > 0) {
            // 当前路由不在上一个路由的 cacheGroup 中 → 离开了 cacheGroup
            if (!prevMeta.cacheGroup.includes(currentRoute.name as string)) {
              keepAliveStore.removeCache(prevName)
              removedCache.push(prevName)
              logger.debug(`离开缓存组,移除缓存 (leaveRmCache): ${prevName}`)
            }
          } else {
            // 没有 cacheGroup,直接移除
            keepAliveStore.removeCache(prevName)
            removedCache.push(prevName)
            logger.debug(`离开页面移除缓存: ${prevName}`)
          }
        }
      }

      // 2. 处理缓存组切换
      if (activeCacheGroup.length > 0) {
        // 如果当前路由不在缓存组中,移除整个缓存组
        if (!activeCacheGroup.includes(currentRoute.name as string)) {
          // 过滤出真正属于缓存组的组件(排除独立缓存的组件)
          // 独立缓存: keepAlive=true 但没有 cacheGroup 的组件
          const toRemove = activeCacheGroup.filter(name => {
            // 查找该组件的路由配置
            const route = router.getRoutes().find(r => r.name === name)
            if (!route) return true // 找不到路由,默认移除

            const routeMeta = route.meta as KeepAliveMeta
            // 如果组件有 cacheGroup,则需要移除
            // 如果组件没有 cacheGroup(独立缓存),则保留
            return routeMeta.cacheGroup && routeMeta.cacheGroup.length > 0
          })

          if (toRemove.length > 0) {
            keepAliveStore.removeCache(toRemove)
            removedCache.push(...toRemove)
            logger.debug(`离开缓存组,移除缓存: ${toRemove.join(', ')} (保留独立缓存)`)
          }
          activeCacheGroup = []
        }
      }

      // 3. 处理当前路由的缓存组 (仅记录激活的缓存组,不自动添加缓存)
      // cacheGroup 的作用:
      // - 标记一组相关路由
      // - 控制缓存清理时机 (离开组时清理组内有 keepAlive: true 的路由)
      // - 不应该自动缓存组内所有路由 (应该根据 keepAlive 判断)
      if (meta.cacheGroup && meta.cacheGroup.length > 0) {
        activeCacheGroup = meta.cacheGroup
        logger.debug(`激活缓存组: ${meta.cacheGroup.join(', ')} (不自动添加缓存,根据 keepAlive 判断)`)
      }

      // 4. 处理所有匹配的路由 (包括父路由和当前路由)
      // 遍历 matched 数组,确保嵌套路由的父组件也被缓存
      currentRoute.matched.forEach(routeRecord => {
        const routeName = routeRecord.name as string
        const routeMeta = routeRecord.meta as KeepAliveMeta

        if (!routeName) {
          return
        }

        // 强制不缓存
        if (routeMeta.noCache) {
          keepAliveStore.removeCache(routeName)
          logger.debug(`强制不缓存: ${routeName}`)
          return
        }

        // 需要缓存
        if (routeMeta.keepAlive) {
          keepAliveStore.addCache(routeName)
          logger.debug(`添加缓存: ${routeName}`)
        }
      })

      // 5. 输出最终缓存状态
      logger.debug('缓存处理完成', {
        currentRoute: currentRoute.name,
        activeCacheGroup,
        cachedViews: keepAliveStore.getCachedViews(),
        cacheCount: keepAliveStore.getCachedViews().length
      })

      // 更新上一个路由
      previousRoute = currentRoute
    },
    { immediate: true }
  )

  logger.info('Keep-Alive 自动管理已启动')
}

/**
 * 使用 Keep-Alive Store (快捷访问)
 *
 * @example
 * ```ts
 * const { clearAllCache, removeCache } = useKeepAlive()
 *
 * // 用户登出时清除所有缓存
 * clearAllCache()
 *
 * // 手动移除特定页面缓存
 * removeCache('AgentDetail')
 * ```
 */
export function useKeepAlive() {
  const store = useKeepAliveStore()

  return {
    // Store 状态
    cachedViews: store.cachedViews,
    max: store.max,

    // Store 方法
    addCache: store.addCache.bind(store),
    removeCache: store.removeCache.bind(store),
    clearAllCache: store.clearAllCache.bind(store),
    setMax: store.setMax.bind(store),
    getCachedViews: store.getCachedViews.bind(store),
    isCached: store.isCached.bind(store)
  }
}
