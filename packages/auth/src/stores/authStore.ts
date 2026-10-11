/**
 * 认证状态 Store (Setup Store 模式)
 * 参考:
 * - de-chat-client: state management
 * - Pinia Patterns Skill: Setup Store + persist
 *
 * 迁移策略:
 * - Class state (accessToken, user) → Pinia ref
 * - saveToken()/getStoredToken() → pinia-plugin-persistedstate 自动处理
 */

import { createLogger } from '@dintal/common'
import { secureStorage } from '@dintal/platform'
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import type { KeycloakConfig, TokenData, UserInfo } from '../types'
import { getUserInfoFromToken, removeToken, setToken } from '../utils/tokenUtils'

const logger = createLogger('AuthStore')

/**
 * 认证状态 Store
 *
 * 使用 Setup Store 模式实现认证状态管理,支持自动持久化。
 * 通过 pinia-plugin-persistedstate 实现跨平台状态持久化(Web/Capacitor/Electron)。
 *
 * 主要功能:
 * - Token 管理 (access_token, refresh_token)
 * - 用户信息管理 (从 JWT 自动解析)
 * - Keycloak 配置管理
 * - 认证状态检查
 *
 * @returns Store 实例,包含状态、计算属性和操作方法
 *
 * @example
 * ```ts
 * import { useAuthStore } from '@dintal/auth'
 *
 * const authStore = useAuthStore()
 *
 * // 检查认证状态
 * if (authStore.isAuthenticated) {
 *   console.log('当前用户:', authStore.user)
 * }
 *
 * // 设置 Token
 * authStore.setTokens(tokenData)
 *
 * // 清除认证状态
 * authStore.clearAuth()
 * ```
 */
export const useAuthStore = defineStore(
  'auth',
  () => {
    // ========== 状态 (State) ==========

    /** Token 数据 */
    const tokens = ref<TokenData | null>(null)

    /** 用户信息 */
    const user = ref<UserInfo | null>(null)

    /** Keycloak 配置 (运行时设置) */
    const keycloakConfig = ref<KeycloakConfig | null>(null)

    // ========== 计算属性 (Getters) ==========

    /** 是否已认证 */
    const isAuthenticated = computed(() => !!tokens.value?.access_token)

    /** 访问令牌 */
    const accessToken = computed(() => tokens.value?.access_token || null)

    /** 刷新令牌 */
    const refreshToken = computed(() => tokens.value?.refresh_token || null)

    /** 用户角色列表 */
    const userRoles = computed(() => user.value?.roles || [])

    // ========== 操作 (Actions) ==========

    /**
     * 设置 Keycloak 配置
     */
    function setKeycloakConfig(config: KeycloakConfig) {
      keycloakConfig.value = config
      const configInfo = { realm: config.realm }
      logger.debug('Keycloak config set', configInfo)
    }

    /**
     * 设置 Token 数据
     * 自动从 Token 中解析用户信息
     */
    function setTokens(tokenData: TokenData) {
      tokens.value = tokenData

      // 保存 access_token 到 secureStorage + 内存缓存 (异步执行,不阻塞)
      setToken(tokenData.access_token).catch(error => {
        logger.error('Failed to save token to storage:', error)
      })

      // 从 JWT 解析用户信息
      const userInfo = getUserInfoFromToken(tokenData)
      if (userInfo) {
        user.value = userInfo
        const authInfo = { username: userInfo.username }
        logger.info('User authenticated', authInfo)
      } else {
        logger.error('Failed to parse user info from token')
      }
    }

    /**
     * 更新用户信息 (可选,如果需要从 Keycloak API 获取完整信息)
     */
    function setUser(userInfo: UserInfo) {
      user.value = userInfo
      const userUpdateInfo = { username: userInfo.username }
      logger.debug('User info updated', userUpdateInfo)
    }

    /**
     * 清除认证状态 (登出)
     */
    function clearAuth() {
      // 清除 secureStorage + 内存缓存中的 token (异步执行,不阻塞)
      removeToken().catch(error => {
        logger.error('Failed to remove token from storage:', error)
      })

      tokens.value = null
      user.value = null
      logger.info('Auth state cleared')
    }

    /**
     * 重置 Store 到初始状态
     *
     * Setup Store 必须手动实现 $reset() 方法。
     * 重置后,持久化插件会自动保存初始状态到 storage。
     */
    function $reset() {
      // 清除 secureStorage + 内存缓存中的 token (异步执行,不阻塞)
      removeToken().catch(error => {
        logger.error('Failed to remove token from storage:', error)
      })

      tokens.value = null
      user.value = null
      // keycloakConfig.value = null // 不要重置配置!
      logger.info('Auth store reset to initial state')
    }

    return {
      // State
      tokens,
      user,
      keycloakConfig,

      // Getters
      isAuthenticated,
      accessToken,
      refreshToken,
      userRoles,

      // Actions
      setKeycloakConfig,
      setTokens,
      setUser,
      clearAuth,
      $reset
    }
  },
  {
    // 异步持久化配置 (pinia-plugin-persistedstate-async)
    // 使用 @dintal/platform 的 secureStorage 加密存储 (跨平台一致)
    asyncPersist: {
      storage: {
        getItem: async (key: string) => {
          const value = await secureStorage.getItem<{
            tokens: TokenData | null
            user: UserInfo | null
          }>(key)
          return value ? JSON.stringify(value) : null
        },
        setItem: async (key: string, value: string) => {
          await secureStorage.setItem(key, JSON.parse(value))
        },
        removeItem: async (key: string) => {
          await secureStorage.removeItem(key)
        }
      },
      pick: ['tokens', 'user'] // 只持久化 tokens 和 user
    }
  }
)
