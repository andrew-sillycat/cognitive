/**
 * usePermission Composable - 权限检查
 * 参考: de-space keycloak plugin (应用级别权限检查)
 *
 * 设计原则:
 * - 只提供基础的角色检查功能
 * - 应用级别权限由路由守卫统一处理
 */

import { computed } from 'vue'
import { useAuthStore } from '../stores/authStore'
import { checkAppPermission, hasRole } from '../utils/permissionUtils'

/**
 * 权限检查 Composable
 *
 * 提供基于角色的权限检查功能,用于组件内部进行权限控制。
 * 使用函数式编程风格,复用 permissionUtils 的纯函数实现。
 *
 * @returns 权限相关的状态和检查方法
 * @returns currentUser - 当前用户信息 (computed)
 * @returns userRoles - 用户角色列表 (computed)
 * @returns checkRole - 检查用户是否拥有指定角色
 * @returns checkAppRole - 检查应用级别权限(带日志记录)
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { usePermission } from '@dintal/auth'
 *
 * const { currentUser, userRoles, checkRole, checkAppRole } = usePermission()
 *
 * // 检查单个角色
 * const isAdmin = checkRole('ROLE_ADMIN')
 *
 * // 检查应用级别权限(会记录日志)
 * const hasAppAccess = checkAppRole('ROLE_RUNTIME_USER')
 * </script>
 *
 * <template>
 *   <div v-if="checkRole('ROLE_ADMIN')">
 *     管理员专属功能
 *   </div>
 * </template>
 * ```
 */
export function usePermission() {
  const authStore = useAuthStore()

  // ========== 计算属性 ==========

  /** 当前用户 */
  const currentUser = computed(() => authStore.user)

  /** 用户角色列表 */
  const userRoles = computed(() => authStore.userRoles)

  // ========== 权限检查方法 ==========

  /**
   * 检查用户是否拥有指定角色
   * @param role 角色名称 (如 'ROLE_RUNTIME_USER')
   */
  function checkRole(role: string): boolean {
    return hasRole(currentUser.value, role)
  }

  /**
   * 检查应用级别权限
   * @param requiredRole 应用必需的角色 (如 'ROLE_RUNTIME_USER')
   */
  function checkAppRole(requiredRole: string): boolean {
    return checkAppPermission(currentUser.value, requiredRole)
  }

  return {
    // 状态
    currentUser,
    userRoles,

    // 方法
    checkRole,
    checkAppRole
  }
}
