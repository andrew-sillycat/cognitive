/**
 * 权限相关类型定义
 * 参考: de-space main.ts (只需应用级别权限检查)
 *
 * 设计原则:
 * - 应用级别权限: 用户必须拥有 ROLE_RUNTIME_USER 才能访问应用
 * - 路由级别权限: 通过 requiresAuth 控制是否需要登录 (默认 true)
 * - 不做细粒度权限控制 (当前不需要)
 */

/**
 * 路由元信息 (权限控制)
 *
 * Vue Router 路由配置中的 meta 字段类型定义。
 * 用于控制路由的访问权限和页面元信息。
 *
 * @example
 * ```ts
 * import type { RouteRecordRaw } from 'vue-router'
 * import type { RouteMeta } from '@dintal/auth'
 *
 * const routes: RouteRecordRaw[] = [
 *   {
 *     path: '/dashboard',
 *     component: Dashboard,
 *     meta: {
 *       requiresAuth: true,
 *       title: '控制台'
 *     } as RouteMeta
 *   },
 *   {
 *     path: '/login',
 *     component: Login,
 *     meta: {
 *       requiresAuth: false,
 *       title: '登录'
 *     } as RouteMeta
 *   }
 * ]
 * ```
 */
export interface RouteMeta {
  /** 是否需要登录 (默认 true) */
  requiresAuth?: boolean
  /** 页面标题 */
  title?: string
  /** 其他元信息 */
  [key: string]: any
}

/**
 * 应用权限配置
 *
 * 用于配置应用级别的权限控制。
 * 应用级别权限检查在路由守卫中统一处理。
 *
 * 参考: de-space keycloak plugin options
 *
 * @deprecated 此类型已废弃,请直接在 AuthGuardOptions 中配置权限
 * @see AuthGuardOptions in guards/authGuard.ts
 *
 * @example
 * ```ts
 * const permissionConfig: AppPermissionConfig = {
 *   requiredRole: 'ROLE_RUNTIME_USER',
 *   forbiddenPath: '/403',
 *   onPermissionDenied: () => {
 *     console.error('用户无权限访问应用')
 *   }
 * }
 * ```
 */
export interface AppPermissionConfig {
  /** 应用必需的角色 (如 ROLE_RUNTIME_USER) */
  requiredRole: string
  /** 无权限时跳转的页面 (如 /403) */
  forbiddenPath?: string
  /** 权限不足时的回调 */
  onPermissionDenied?: () => void
}
