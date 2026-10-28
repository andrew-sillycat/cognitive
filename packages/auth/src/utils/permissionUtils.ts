/**
 * 权限工具函数
 * 参考: de-space keycloak.ts (只需应用级别角色检查)
 *
 * 设计原则:
 * - 只需检查用户是否拥有应用级别的必需角色 (如 ROLE_RUNTIME_USER)
 * - 不做细粒度权限控制
 */

import { createLogger } from '@dintal/common'
import type { UserInfo } from '../types'

const logger = createLogger('PermissionUtils')

/**
 * 检查用户是否拥有指定角色
 *
 * 参考: de-space hasRequiredRole
 *
 * @param user - 用户信息对象,如果为 null 或 undefined 则返回 false
 * @param role - 角色名称 (如 'ROLE_RUNTIME_USER', 'ROLE_ADMIN')
 * @returns 用户是否拥有该角色
 *
 * @example
 * ```ts
 * const user = { username: 'john', roles: ['ROLE_USER', 'ROLE_ADMIN'] }
 * hasRole(user, 'ROLE_ADMIN') // true
 * hasRole(user, 'ROLE_SUPER_ADMIN') // false
 * hasRole(null, 'ROLE_USER') // false
 * ```
 */
export function hasRole(user: UserInfo | null | undefined, role: string): boolean {
  if (!user || !user.roles) {
    return false
  }

  return user.roles.includes(role)
}

/**
 * 检查应用级别权限 (用于应用启动时检查)
 *
 * 与 hasRole 的区别:
 * - hasRole: 纯函数,只做角色检查
 * - checkAppPermission: 带日志记录,用于权限验证场景
 *
 * 参考: de-space keycloak plugin 权限检查
 *
 * @param user - 用户信息对象,如果为 null 或 undefined 则返回 false
 * @param requiredRole - 应用必需的角色名称 (如 'ROLE_RUNTIME_USER')
 * @returns 用户是否有权限访问应用
 *
 * @example
 * ```ts
 * const user = { username: 'john', roles: ['ROLE_USER'] }
 * checkAppPermission(user, 'ROLE_RUNTIME_USER') // false (会记录警告日志)
 * checkAppPermission(user, 'ROLE_USER') // true
 * ```
 */
export function checkAppPermission(
  user: UserInfo | null | undefined,
  requiredRole: string
): boolean {
  if (!user) {
    logger.warn('User not authenticated')
    return false
  }

  const hasPermission = hasRole(user, requiredRole)

  if (!hasPermission) {
    const permissionInfo = {
      username: user.username,
      requiredRole,
      userRoles: user.roles
    }
    logger.warn('User does not have required role', permissionInfo)
  }

  return hasPermission
}
