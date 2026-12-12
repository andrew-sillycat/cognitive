/**
 * useKeycloak Composable - Keycloak 实例管理
 *
 * 提供 Keycloak 实例的响应式状态和操作方法。
 * 用于在组件中访问 Keycloak 相关功能(主要用于登出)。
 */

import { createLogger } from '@dintal/common'
import { computed } from 'vue'
import { useAuthStore } from '../stores/authStore'
import { getKeycloakInstance, isKeycloakInstanceInitialized } from '../utils/keycloakInstance'
import { filterValidUrl } from '../utils/oauth2'

const logger = createLogger('useKeycloak')

/**
 * Keycloak Composable
 *
 * 提供对 Keycloak 实例的访问和操作。
 * 仅在 OAuth2 模式下可用。
 *
 * 注意: 此 Composable 主要用于内部实现和 Keycloak 特定操作。
 * 业务代码应该优先使用 useAuth,它提供了统一的认证状态和操作,
 * 兼容密码模式和 OAuth2 模式。
 *
 * @returns Keycloak 相关状态和方法
 * @returns isInitialized - Keycloak 实例是否已初始化 (computed)
 * @returns isAuthenticated - 用户是否已认证 (computed, 从 authStore 读取)
 * @returns logout - 登出方法
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { useKeycloak } from '@dintal/auth'
 *
 * const keycloak = useKeycloak()
 *
 * async function handleLogout() {
 *   if (keycloak.isInitialized.value) {
 *     await keycloak.logout()
 *   }
 * }
 * </script>
 * ```
 */
export function useKeycloak() {
  const authStore = useAuthStore()

  // ========== 计算属性 ==========

  /** Keycloak 实例是否已初始化 */
  const isInitialized = computed(() => isKeycloakInstanceInitialized())

  /**
   * 用户是否已认证 (从 authStore 读取,确保与 useAuth 一致)
   */
  const isAuthenticated = computed(() => authStore.isAuthenticated)

  // ========== 操作方法 ==========

  /**
   * 登出 (OAuth2 模式)
   *
   * 调用 keycloak.logout() 清除 Keycloak Session,
   * 并重定向到指定 URL。
   *
   * @param redirectUri - 登出后重定向 URL (默认: window.location.href,清理后的当前页面)
   */
  async function logout(redirectUri?: string): Promise<void> {
    if (!isInitialized.value) {
      logger.warn('Keycloak not initialized, skipping OAuth2 logout')
      return
    }

    try {
      const keycloak = getKeycloakInstance()
      const finalRedirectUri = redirectUri || filterValidUrl(window.location.href)

      logger.info('Logging out via Keycloak', { redirectUri: finalRedirectUri })

      await keycloak.logout({
        redirectUri: finalRedirectUri
      })
    } catch (error) {
      logger.error('Keycloak logout failed', error)
      throw error
    }
  }

  return {
    // 状态
    isInitialized,
    isAuthenticated,

    // 方法
    logout
  }
}
