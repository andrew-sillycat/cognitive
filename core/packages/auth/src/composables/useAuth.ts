/**
 * useAuth Composable - 认证逻辑
 * 参考:
 * - de-chat-client: 登录、登出、Token 刷新逻辑
 * - Composable Guide Skill: 响应式优先 + VueUse 集成
 *
 * VueUse 集成:
 * - useAsyncState: 异步状态管理 (loading, error)
 * - computed/ref: 响应式状态
 */

import { createLogger, resetAllStores, useKeepAlive, useLoading } from '@dintal/common'
import { t } from '@dintal/i18n'
import { computed, ref } from 'vue'
import { useAuthStore } from '../stores/authStore'
import {
  login as apiLogin,
  logout as apiLogout,
  refreshToken as apiRefreshToken
} from '../utils/authApi'
import { useKeycloak } from './useKeycloak'

const logger = createLogger('useAuth')

/**
 * 认证 Composable
 *
 * 提供用户认证相关的状态管理和操作方法,包括登录、登出、Token 刷新等功能。
 * 基于 Pinia Store 实现状态持久化,支持跨平台使用。
 *
 * @returns 认证状态和操作方法
 * @returns isAuthenticated - 是否已认证 (computed)
 * @returns currentUser - 当前用户信息 (computed)
 * @returns accessToken - 访问令牌 (computed)
 * @returns loginLoading - 登录加载状态 (ref)
 * @returns loginError - 登录错误信息 (ref)
 * @returns logoutLoading - 登出加载状态 (ref)
 * @returns login - 密码模式登录方法
 * @returns logout - 登出方法
 * @returns refreshAccessToken - 刷新 Token 方法
 *
 * @example
 * ```vue
 * <script setup lang="ts">
 * import { useAuth } from '@dintal/auth'
 *
 * const {
 *   isAuthenticated,
 *   currentUser,
 *   loginLoading,
 *   loginError,
 *   login,
 *   logout
 * } = useAuth()
 *
 * async function handleLogin() {
 *   const success = await login('username', 'password')
 *   if (success) {
 *     console.log('登录成功', currentUser.value)
 *   } else {
 *     console.error('登录失败', loginError.value)
 *   }
 * }
 * </script>
 * ```
 */
export function useAuth() {
  const authStore = useAuthStore()

  // ========== 状态 ==========

  /** 登录加载状态 */
  const {
    loading: loginLoading,
    startLoading: startLoginLoading,
    stopLoading: stopLoginLoading
  } = useLoading()

  /** 登录错误信息 */
  const loginError = ref<string | null>(null)

  /** 登出加载状态 */
  const {
    loading: logoutLoading,
    startLoading: startLogoutLoading,
    stopLoading: stopLogoutLoading
  } = useLoading()

  // ========== 计算属性 ==========

  /** 是否已认证 */
  const isAuthenticated = computed(() => authStore.isAuthenticated)

  /** 当前用户 */
  const currentUser = computed(() => authStore.user)

  /** 访问令牌 */
  const accessToken = computed(() => authStore.accessToken)

  // ========== 操作 ==========

  /**
   * 密码模式登录
   */
  async function login(username: string, password: string) {
    startLoginLoading()
    loginError.value = null

    try {
      const config = authStore.keycloakConfig
      if (!config) {
        throw new Error('Keycloak config not initialized')
      }

      const loginAttemptInfo = { username }
      logger.info('Logging in', loginAttemptInfo)

      const response = await apiLogin(config, username, password)

      if (!response.success) {
        loginError.value = t('auth.login.Invalid username or password')
        const failInfo = { error: response.error }
        logger.warn('Login failed', failInfo)
        return false
      }

      // 登录成功,设置 Token 到 Store
      if (response.data) {
        authStore.setTokens(response.data)
      }

      const successInfo = { username }
      logger.info('Login successful', successInfo)
      return true
    } catch (error: any) {
      loginError.value = error.message || '网络错误'
      logger.error('Login error', error)
      return false
    } finally {
      stopLoginLoading()
    }
  }

  /**
   * 清除本地状态 (认证状态 + 所有业务 Store + Keep-Alive 缓存)
   *
   * 除了白名单中的 Store (主题、语言、设备信息等) 不会被清除
   */
  async function clearLocalState() {
    // 1. 清除认证状态
    await authStore.clearAuth()

    // 2. 重置所有业务 Store
    try {
      resetAllStores()
      logger.info('All business stores reset successfully')
    } catch (error) {
      logger.error('Failed to reset some stores, but continuing', error)
    }

    // 3. 清除所有 Keep-Alive 缓存
    try {
      const { clearAllCache } = useKeepAlive()
      clearAllCache()
      logger.info('Keep-Alive cache cleared')
    } catch (error) {
      logger.error('Failed to clear Keep-Alive cache, but continuing', error)
    }
  }

  /**
   * 登出
   *
   * 根据认证模式自动选择登出方式:
   * - OAuth2 模式: 先清除本地状态,再调用 keycloak.logout() 重定向
   * - 密码模式: 调用 REST API 登出,然后清除本地状态
   *
   * 注意: OAuth2 模式下,keycloak.logout() 会触发页面重定向,
   * 所以必须先执行本地清理,再调用 logout 重定向。
   */
  async function logout() {
    startLogoutLoading()

    try {
      const keycloakComposable = useKeycloak()

      if (keycloakComposable.isInitialized.value) {
        // ========== OAuth2 模式 ==========
        logger.info('Logging out via Keycloak (OAuth2 mode)')

        // 先清除本地状态 (必须在重定向前执行!)
        await clearLocalState()

        // 最后调用 Keycloak 登出 (会触发页面重定向)
        logger.info('Redirecting to Keycloak logout page')
        await keycloakComposable.logout()

        // 注意: 下面的代码不会执行,因为已经重定向了
      } else {
        // ========== 密码模式 ==========
        logger.info('Logging out via REST API (password mode)')

        // 调用后端 API 登出
        const config = authStore.keycloakConfig
        const refreshToken = authStore.refreshToken

        if (config && refreshToken) {
          await apiLogout(config, refreshToken)
        }

        // 清除本地状态
        await clearLocalState()

        logger.info('Logout successful')
      }

      return true
    } catch (error: any) {
      logger.error('Logout error', error)

      // 即使登出 API 失败,也清除本地状态
      await clearLocalState()

      return false
    } finally {
      stopLogoutLoading()
    }
  }

  /**
   * 刷新 Token (密码模式)
   *
   * 注意: OAuth2 模式的 Token 刷新由 AuthPlugin 自动处理,
   * 使用 keycloak.updateToken() 方法,无需手动调用此函数。
   */
  async function refreshAccessToken() {
    try {
      const config = authStore.keycloakConfig
      const refreshToken = authStore.refreshToken

      if (!config || !refreshToken) {
        throw new Error('Cannot refresh token: missing config or refresh token')
      }

      logger.debug('Refreshing access token')

      const tokenData = await apiRefreshToken(config, refreshToken)
      authStore.setTokens(tokenData)

      logger.info('Access token refreshed')
      return true
    } catch (error: any) {
      logger.error('Token refresh failed', error)
      // Token 刷新失败,清除认证状态
      await authStore.clearAuth()
      return false
    }
  }

  return {
    // 状态
    isAuthenticated,
    currentUser,
    accessToken,
    loginLoading,
    loginError,
    logoutLoading,

    // 操作
    login,
    logout,
    refreshAccessToken
  }
}
