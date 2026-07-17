/**
 * 认证路由守卫
 * 参考: de-space initPermission + keycloak plugin
 *
 * 功能:
 * - 检查应用级别权限 (用户是否有 ROLE_RUNTIME_USER)
 * - 检查路由是否需要登录 (requiresAuth, 默认 true)
 * - 支持动态路由注册 (异步路由只有在有权限后才注册)
 * - 未登录 → 跳转登录页
 * - 无应用权限 → 跳转 403 页面
 *
 * 设计原则:
 * - 应用级别权限: 用户必须拥有 requiredRole (如 ROLE_RUNTIME_USER)
 * - 路由级别权限: 通过 requiresAuth 控制 (默认 true)
 * - 白名单路由: 登录页、403、404 等无需认证
 */

import { createLogger } from '@dintal/common'
import type {
  NavigationGuardNext,
  RouteLocationNormalized,
  RouteRecordRaw,
  Router
} from 'vue-router'
import { useAuthStore } from '../stores/authStore'
import { getKeycloakInstance, isKeycloakInstanceInitialized } from '../utils/keycloakInstance'
import { checkAppPermission } from '../utils/permissionUtils'

const logger = createLogger('AuthGuard')

/**
 * 路由守卫配置选项
 */
export interface AuthGuardOptions {
  /** 登录页路径 (默认: '/login') */
  loginPath?: string
  /** 403 禁止访问页路径 (默认: '/403') */
  forbiddenPath?: string
  /** 默认是否需要认证 (默认: true, 除了 requiresAuth: false 的路由) */
  defaultRequiresAuth?: boolean
  /** 白名单路径 (无需认证即可访问, 如 ['/login', '/403', '/404']) */
  whitelist?: string[]
  /** 应用必需的角色 (如 'ROLE_RUNTIME_USER', 为空则不检查应用级别权限) */
  requiredRole?: string
  /** 异步路由 (需要登录且有权限后才动态注册) */
  asyncRoutes?: RouteRecordRaw[]
  /** 权限不足时的回调 */
  onPermissionDenied?: () => void
}

/**
 * 动态路由注册状态 (避免重复注册)
 */
let asyncRoutesRegistered = false

/**
 * 重置动态路由注册标志
 *
 * 用于登出时重置动态路由注册状态,确保下次登录可以重新注册动态路由。
 * 通常在调用应用的 resetRouter() 后调用此函数。
 *
 * @example
 * ```ts
 * import { resetAsyncRoutesFlag } from '@dintal/auth'
 * import { resetRouter } from '@/router'
 *
 * async function handleLogout() {
 *   await logout()           // 清除认证状态
 *   resetRouter()            // 清除动态路由
 *   resetAsyncRoutesFlag()   // 重置注册标志
 *   router.replace('/login')
 * }
 * ```
 */
export function resetAsyncRoutesFlag(): void {
  asyncRoutesRegistered = false
  logger.info('Reset async routes registration flag')
}

/**
 * Store 恢复状态标记
 */
let storeRestored = false

/**
 * 等待 Store 恢复完成
 *
 * 由于使用了异步持久化 (asyncPersist),刷新页面时需要等待 Store 从 storage 恢复状态。
 * 最多等待 500ms,避免阻塞路由太久。
 */
async function waitForStoreRestore(
  authStore: ReturnType<typeof useAuthStore>,
  maxWaitMs = 500
): Promise<void> {
  if (storeRestored) {
    return
  }

  const startTime = Date.now()

  // 轮询检查 Store 是否恢复 (检查 tokens 是否不为 null)
  while (Date.now() - startTime < maxWaitMs) {
    // 如果 tokens 有值,说明恢复完成
    if (authStore.tokens !== null) {
      storeRestored = true
      logger.info('Store restored from async persist')
      return
    }

    // 等待 50ms 后重试
    await new Promise(resolve => setTimeout(resolve, 50))
  }

  // 超时,认为没有持久化数据
  storeRestored = true
  logger.debug('Store restore timeout, assuming no persisted data')
}

/**
 * 创建认证路由守卫 (工厂函数)
 *
 * 提供基于角色的路由访问控制,支持:
 * - 登录状态检查
 * - 应用级别权限验证
 * - 动态路由注册(有权限后才注册)
 * - 白名单路由配置
 * - 已登录用户访问登录页自动重定向
 * - 异步持久化状态恢复
 *
 * @param options - 路由守卫配置选项
 * @param router - Vue Router 实例 (动态路由注册时需要)
 * @returns Vue Router 导航守卫函数
 *
 * @example
 * ```ts
 * import { createRouter } from 'vue-router'
 * import { createAuthGuard } from '@dintal/auth'
 *
 * const router = createRouter({ ... })
 *
 * // 基础用法 (只检查登录)
 * const authGuard = createAuthGuard({
 *   loginPath: '/auth/login',
 *   forbiddenPath: '/error/403',
 *   whitelist: ['/auth/login', '/error/403', '/error/404']
 * })
 * router.beforeEach(authGuard)
 *
 * // 完整用法 (应用级别权限 + 动态路由)
 * const authGuard = createAuthGuard({
 *   loginPath: '/auth/login',
 *   forbiddenPath: '/error/403',
 *   whitelist: ['/auth/login', '/error/403', '/error/404'],
 *   requiredRole: 'ROLE_RUNTIME_USER',
 *   asyncRoutes: [...], // 需要登录且有权限后才注册的路由
 *   onPermissionDenied: () => {
 *     console.error('用户无权限访问应用')
 *   }
 * }, router)
 * router.beforeEach(authGuard)
 * ```
 */
export function createAuthGuard(options: AuthGuardOptions = {}, router?: Router) {
  const loginPath = options.loginPath ?? '/login'
  const forbiddenPath = options.forbiddenPath ?? '/403'
  const defaultRequiresAuth = options.defaultRequiresAuth ?? true
  const whitelist = options.whitelist ?? []
  const requiredRole = options.requiredRole
  const asyncRoutes = options.asyncRoutes ?? []
  const onPermissionDenied = options.onPermissionDenied

  return async (
    to: RouteLocationNormalized,
    _from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    const authStore = useAuthStore()

    // 0. 等待 Store 从异步持久化恢复 (仅首次路由)
    if (!storeRestored) {
      await waitForStoreRestore(authStore)
    }

    // 1. 如果是登录页,检查是否已登录 → 已登录则重定向到首页
    if (to.path === loginPath && authStore.isAuthenticated) {
      logger.info('User already authenticated, redirecting from login page to home')
      next({ path: '/', replace: true })
      return
    }

    // 2. 白名单路径直接放行
    if (whitelist.includes(to.path)) {
      next()
      return
    }

    // 3. 检查登录状态
    const requiresAuth =
      to.meta.requiresAuth !== undefined ? to.meta.requiresAuth : defaultRequiresAuth

    if (requiresAuth && !authStore.isAuthenticated) {
      const authInfo = { path: to.path }
      logger.warn('User not authenticated, redirecting to login', authInfo)

      // OAuth2 模式: 重定向到 Keycloak 登录页
      if (isKeycloakInstanceInitialized()) {
        logger.info('OAuth2 mode detected, redirecting to Keycloak login')
        try {
          const keycloak = getKeycloakInstance()
          keycloak.login({ redirectUri: window.location.href })
          // 不调用 next(),因为会进行页面跳转
          return
        } catch (error) {
          logger.error('Failed to redirect to Keycloak login', error)
          // 降级: 刷新页面重新初始化
          window.location.reload()
          return
        }
      }

      // 密码模式: 跳转应用内登录页
      next({ path: loginPath, query: { redirect: to.fullPath } })
      return
    }

    // 3. 检查应用级别权限 (如 ROLE_RUNTIME_USER)
    if (requiredRole && authStore.isAuthenticated) {
      const hasPermission = checkAppPermission(authStore.user, requiredRole)

      if (!hasPermission) {
        const permissionInfo = {
          username: authStore.user?.username,
          requiredRole,
          userRoles: authStore.user?.roles
        }
        logger.error('User does not have required role', permissionInfo)

        // 执行权限不足回调
        if (onPermissionDenied) {
          onPermissionDenied()
        }

        // 跳转 403
        next({ path: forbiddenPath })
        return
      }

      // 4. 有权限 → 动态注册异步路由 (只注册一次)
      if (router && asyncRoutes.length > 0 && !asyncRoutesRegistered) {
        const routeInfo = { count: asyncRoutes.length }
        logger.info('Registering async routes', routeInfo)
        asyncRoutes.forEach(route => {
          router.addRoute(route)
        })
        asyncRoutesRegistered = true

        // 重新导航到目标路由 (因为路由刚注册,需要重新匹配)
        next({ ...to, replace: true })
        return
      }
    }

    // 5. 放行
    next()
  }
}
