/**
 * 认证 Vue Plugin
 *
 * 功能:
 * - 初始化 Keycloak 配置
 * - 启动 Token 智能自动刷新 (基于过期时间,提前刷新)
 *
 * 参考: de-chat-client + OAuth2 标准实践
 *
 * 智能刷新策略:
 * - 不使用固定间隔轮询 (避免无效的后端调用)
 * - 基于 token 实际过期时间,提前 5 分钟刷新
 * - 刷新后自动调度下一次刷新
 *
 * @module AuthPlugin
 */

import { createLogger } from '@dintal/common'
import type { App, Plugin } from 'vue'
import { watch } from 'vue'
import { useAuth } from '../composables/useAuth'
import { useAuthStore } from '../stores/authStore'
import type { AuthMode, AuthPluginConfig, KeycloakInitOptions, KeycloakUserInfo } from '../types'
import { createKeycloakInstance, getKeycloakInstance, isKeycloakInstanceInitialized } from '../utils/keycloakInstance'
import { convertKeycloakUserInfo, filterValidUrl, syncTokenFromKeycloak } from '../utils/oauth2'
import { isTokenExpired, parseJWT } from '../utils/tokenUtils'

const logger = createLogger('AuthPlugin')

const MAX_TIMEOUT_MS = 2_147_483_647

/**
 * 计算 token 刷新延迟,并限制在 setTimeout 的最大安全值内
 */
export function calculateTokenRefreshDelayMs({
  timeUntilExpiryMs,
  bufferSeconds
}: {
  timeUntilExpiryMs: number
  bufferSeconds: number
}): number {
  const refreshTime = Math.max(timeUntilExpiryMs - bufferSeconds * 1000, 0)
  return Math.min(refreshTime, MAX_TIMEOUT_MS)
}

let refreshTimeoutId: ReturnType<typeof setTimeout> | null = null

/** 防止 refresh 请求重叠 (短生命周期 access token + 大 buffer 时否则会连环打 /token) */
let passwordModeRefreshInFlight = false

/**
 * 执行 Token 刷新
 */
async function performTokenRefresh(
  authStore: ReturnType<typeof useAuthStore>,
  bufferSeconds: number
) {
  if (passwordModeRefreshInFlight) {
    logger.debug('Token refresh already in progress, skipping')
    return
  }
  passwordModeRefreshInFlight = true
  try {
    logger.info('Attempting token refresh')

    const { refreshAccessToken } = useAuth()

    const refreshed = await refreshAccessToken()

    if (refreshed) {
      logger.info('Token refreshed successfully, scheduling next refresh')
      // 刷新成功,调度下一次刷新
      startTokenRefresh(bufferSeconds)
    } else {
      logger.error('Token refresh failed, clearing auth state')
      await authStore.clearAuth()

      // 不跳转,让路由守卫处理
      // 用户下次访问需要登录的页面时会自动跳转
    }
  } catch (error) {
    logger.error('Token auto-refresh error', error)
    await authStore.clearAuth()
  } finally {
    passwordModeRefreshInFlight = false
  }
}

/**
 * 启动 Token 智能自动刷新
 *
 * 基于 token 实际过期时间计算刷新时机,避免固定间隔轮询。
 * 刷新成功后会自动调度下一次刷新。
 *
 * 刷新策略:
 * 1. 解析 token 获取过期时间
 * 2. 计算刷新时间 = 过期时间 - 缓冲时间
 * 3. 使用 setTimeout 调度刷新
 * 4. 刷新成功后递归调用自己
 *
 * @param bufferSeconds - 提前刷新的缓冲时间(秒),默认 300 秒 (5 分钟)
 *
 * @example
 * ```ts
 * // 在用户登录成功后启动自动刷新
 * authStore.setTokens(tokenData)
 * startTokenRefresh(300) // 提前 5 分钟刷新
 *
 * // 在用户登出时停止自动刷新
 * stopTokenRefresh()
 * ```
 */
async function startTokenRefresh(bufferSeconds = 300) {
  const authStore = useAuthStore()

  // 清除已存在的定时器
  if (refreshTimeoutId) {
    clearTimeout(refreshTimeoutId)
    refreshTimeoutId = null
  }

  const accessToken = authStore.accessToken
  if (!accessToken) {
    logger.debug('No access token, skipping refresh scheduling')
    return
  }

  // 解析 token 获取过期时间
  const payload = parseJWT(accessToken)
  if (!payload || !payload.exp) {
    logger.warn('Cannot parse token expiration, skipping refresh scheduling')
    return
  }

  // 检查 token 是否已过期
  if (isTokenExpired(payload)) {
    logger.warn('Token already expired, clearing auth state')
    await authStore.clearAuth()
    return
  }

  // 计算刷新时间: 目标为「过期前 bufferSeconds」。
  // 过长的延迟需要限制在 setTimeout 的安全上限内,否则浏览器会溢出并提前触发。
  const expirationTime = payload.exp * 1000 // 转换为毫秒
  const currentTime = Date.now()
  const timeUntilExpiry = expirationTime - currentTime
  const refreshTime = calculateTokenRefreshDelayMs({
    timeUntilExpiryMs: timeUntilExpiry,
    bufferSeconds
  })

  const scheduleInfo = {
    expiresAt: new Date(expirationTime).toISOString(),
    now: new Date(currentTime).toISOString(),
    tokenIat: payload.iat ? new Date(payload.iat * 1000).toISOString() : undefined,
    tokenLifetimeSeconds: payload.iat ? payload.exp - payload.iat : undefined,
    timeUntilExpirySeconds: Math.round(timeUntilExpiry / 1000),
    refreshIn: `${Math.round(refreshTime / 1000)}s`,
    refreshTimeMs: refreshTime,
    bufferSeconds
  }
  logger.info('Scheduling token refresh', scheduleInfo)

  // 调度刷新
  refreshTimeoutId = setTimeout(() => {
    performTokenRefresh(authStore, bufferSeconds)
  }, refreshTime)
}

/**
 * 停止 Token 自动刷新
 *
 * 清除定时器,停止自动刷新机制。
 * 通常在用户登出时调用。
 *
 * @example
 * ```ts
 * // 用户登出
 * async function logout() {
 *   await apiLogout()
 *   authStore.clearAuth()
 *   stopTokenRefresh() // 停止自动刷新
 * }
 * ```
 */
function stopTokenRefresh() {
  if (refreshTimeoutId) {
    clearTimeout(refreshTimeoutId)
    refreshTimeoutId = null
    logger.info('Token auto-refresh stopped')
  }
  passwordModeRefreshInFlight = false
}

// ========== OAuth2 模式逻辑 (NEW) ==========

/**
 * OAuth2 Token 自动刷新定时器 ID
 */
let oauth2RefreshIntervalId: ReturnType<typeof setInterval> | null = null

/**
 * 启动 OAuth2 Token 自动刷新
 *
 * 使用 keycloak.updateToken(70) 方式刷新 Token。
 * 每 60 秒检查一次,如果 Token 在 70 秒内过期,则刷新。
 *
 * @param keycloak - Keycloak 实例
 * @param authStore - 认证状态 Store
 */
function startOAuth2TokenRefresh(keycloak: any, authStore: ReturnType<typeof useAuthStore>): void {
  // 清除已存在的定时器
  if (oauth2RefreshIntervalId) {
    clearInterval(oauth2RefreshIntervalId)
    oauth2RefreshIntervalId = null
  }

  logger.info('Starting OAuth2 token auto-refresh (60s interval, 70s minValidity)')

  oauth2RefreshIntervalId = setInterval(async () => {
    try {
      const refreshed = await keycloak.updateToken(70)
      if (refreshed) {
        logger.info('OAuth2 token refreshed successfully')
        const tokenData = syncTokenFromKeycloak(keycloak)
        if (tokenData) {
          authStore.setTokens(tokenData)
        }
      } else {
        logger.debug('Token still valid, no refresh needed')
      }
    } catch (error) {
      logger.error('OAuth2 token refresh failed', error)
      await authStore.clearAuth()

      // 刷新页面重新初始化 Keycloak (会自动触发登录)
      logger.info('Reloading page to re-initialize Keycloak')
      window.location.reload()
    }
  }, 60000) // 60 秒间隔
}

/**
 * 停止 OAuth2 Token 自动刷新
 */
function stopOAuth2TokenRefresh(): void {
  if (oauth2RefreshIntervalId) {
    clearInterval(oauth2RefreshIntervalId)
    oauth2RefreshIntervalId = null
    logger.info('OAuth2 token auto-refresh stopped')
  }
}

/**
 * 初始化 OAuth2 模式
 *
 * 创建 Keycloak 实例,调用 keycloak.init() 进行认证,
 * 认证成功后同步 Token 和用户信息,并挂载 Vue 应用。
 *
 * @param app - Vue 应用实例
 * @param options - 认证插件配置
 */
async function initializeOAuth2Mode(app: App, options: AuthPluginConfig): Promise<void> {
  logger.info('Initializing OAuth2 mode')

  const authStore = useAuthStore()
  const keycloak = createKeycloakInstance(options.keycloakConfig)

  const initOptions: KeycloakInitOptions = {
    onLoad: 'login-required',
    pkceMethod: 'S256',
    checkLoginIframe: false,
    scope: 'openid profile email',
    adapter: 'default',
    redirectUri: filterValidUrl(window.location.href),
    responseMode: 'query',
    useNonce: true,
    enableLogging: false
  }

  try {
    const authenticated = await keycloak.init(initOptions)

    if (authenticated) {
      logger.info('User authenticated via Keycloak')

      // 1. 同步 Token
      const tokenData = syncTokenFromKeycloak(keycloak)
      if (tokenData) {
        authStore.setTokens(tokenData)
      } else {
        logger.error('Failed to sync token from Keycloak')
        throw new Error('Token synchronization failed')
      }

      // 2. 加载用户信息
      const userInfo = (await keycloak.loadUserInfo()) as KeycloakUserInfo
      const realmRoles = keycloak.tokenParsed?.realm_access?.roles ?? []
      authStore.setUser(convertKeycloakUserInfo(userInfo, realmRoles))

      // 3. 启动自动刷新
      startOAuth2TokenRefresh(keycloak, authStore)

      // 4. 挂载 Vue 应用
      logger.info('Mounting Vue application')
      app.mount('#app')
    } else {
      logger.warn('User not authenticated, redirecting to Keycloak login')
      await keycloak.login({ redirectUri: filterValidUrl(window.location.href) })
    }
  } catch (error) {
    logger.error('Keycloak initialization failed', error)
    throw error
  }
}

/**
 * 认证插件
 *
 * Vue 插件,用于初始化认证系统和自动刷新机制。
 *
 * 主要功能:
 * - 初始化 Keycloak 配置到 AuthStore
 * - 启动 Token 智能自动刷新
 * - 监听认证状态变化,自动管理刷新定时器
 *
 * @example
 * ```ts
 * import { createApp } from 'vue'
 * import { createPinia } from 'pinia'
 * import AuthPlugin from '@dintal/auth'
 * import App from './App.vue'
 *
 * const app = createApp(App)
 * const pinia = createPinia()
 *
 * app.use(pinia)
 * app.use(AuthPlugin, {
 *   keycloakConfig: {
 *     url: import.meta.env.VITE_KEYCLOAK_URL,
 *     realm: import.meta.env.VITE_KEYCLOAK_REALM,
 *     clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID,
 *     clientSecret: import.meta.env.VITE_KEYCLOAK_CLIENT_SECRET
 *   },
 *   refreshBufferSeconds: 300 // 提前 5 分钟刷新
 * })
 *
 * app.mount('#app')
 * ```
 */
const AuthPlugin: Plugin = {
  install(app: App, options: AuthPluginConfig) {
    logger.info('Installing AuthPlugin')

    const authMode: AuthMode = options.authMode ?? 'password'
    logger.info(`Auth mode: ${authMode}`)

    if (authMode === 'oauth2') {
      // ========== OAuth2 模式 ==========
      logger.info('Initializing OAuth2 mode (Keycloak auto-initialization)')
      initializeOAuth2Mode(app, options)
      // 注意: OAuth2 模式下,app.mount('#app') 在 initializeOAuth2Mode 中自动执行
    } else {
      // ========== 密码模式 (保持现有逻辑) ==========
      logger.info('Initializing password mode')

      // 1. 初始化 Keycloak 配置
      const authStore = useAuthStore()
      authStore.setKeycloakConfig(options.keycloakConfig)

      // 2. 获取刷新缓冲时间 (默认 5 分钟 = 300 秒)
      const bufferSeconds = options.refreshBufferSeconds || 300

      // 3. 启动自动刷新 (如果已认证)
      // 注意: 由于使用了异步持久化 (asyncPersist), 刷新页面时此处的同步检查
      // authStore.isAuthenticated 永远为 false (异步恢复尚未完成),
      // 所以这段代码实际上是死代码,永远不会执行。
      // 实际的自动刷新启动依赖下面的 watch 监听,当异步恢复完成后会触发。
      if (authStore.isAuthenticated) {
        logger.info('User already authenticated, starting auto-refresh')
        startTokenRefresh(bufferSeconds)
      }

      // 4. 监听认证状态变化 (登录时启动刷新,登出时停止刷新)
      // 这个 watch 会在以下情况触发:
      // - 刷新页面: 异步持久化恢复后, isAuthenticated 从 false 变为 true
      // - 用户登录: 登录成功后, isAuthenticated 从 false 变为 true
      // - 用户登出: 登出后, isAuthenticated 从 true 变为 false
      watch(
        () => authStore.isAuthenticated,
        isAuthenticated => {
          if (isAuthenticated) {
            logger.info('User authenticated, starting auto-refresh')
            startTokenRefresh(bufferSeconds)
          } else {
            logger.info('User logged out, stopping auto-refresh')
            stopTokenRefresh()
          }
        }
      )

      // 5. 提供全局配置 (可选)
      app.config.globalProperties.$authConfig = options
      app.provide('authConfig', options)

      logger.info('AuthPlugin installed successfully (password mode)')
    }
  }
}

export default AuthPlugin

/**
 * 导出工具函数供外部使用
 *
 * 这些函数通常由插件内部自动调用,但也可以手动控制:
 * - `startTokenRefresh`: 手动启动 Token 自动刷新 (密码模式)
 * - `stopTokenRefresh`: 手动停止 Token 自动刷新 (密码模式)
 * - `stopOAuth2TokenRefresh`: 手动停止 OAuth2 Token 自动刷新
 *
 * @example
 * ```ts
 * import { startTokenRefresh, stopTokenRefresh, stopOAuth2TokenRefresh } from '@dintal/auth'
 *
 * // 手动启动刷新(通常不需要,插件会自动处理)
 * startTokenRefresh(300)
 *
 * // 手动停止刷新(通常不需要,插件会自动处理)
 * stopTokenRefresh()
 *
 * // 停止 OAuth2 刷新
 * stopOAuth2TokenRefresh()
 * ```
 */
/**
 * 静默刷新 Token (供 401 拦截器等外部调用)
 *
 * 根据当前认证模式选择刷新方式, 内置 in-flight 去重:
 * - 与 performTokenRefresh 共享 passwordModeRefreshInFlight, 避免定时器刷新和拦截器刷新并发
 * - OAuth2 模式: keycloak.updateToken(70) + syncTokenFromKeycloak()
 * - 密码模式: useAuth().refreshAccessToken()
 *
 * @returns true = 刷新成功 (新 token 已写入 store 和内存缓存)
 *          false = 刷新失败 (密码模式下 clearAuth 已被调用)
 */
export async function silentRefreshToken(): Promise<boolean> {
  // in-flight 去重: 避免定时器刷新、拦截器刷新、手动调用三者并发
  if (passwordModeRefreshInFlight) {
    logger.debug('Token refresh already in progress, skipping silent refresh')
    return false
  }
  passwordModeRefreshInFlight = true

  try {
    if (isKeycloakInstanceInitialized()) {
      // ========== OAuth2 模式 ==========
      logger.info('Silent refresh: OAuth2 mode via keycloak.updateToken()')
      const keycloak = getKeycloakInstance()
      const refreshed = await keycloak.updateToken(70)

      if (refreshed) {
        const tokenData = syncTokenFromKeycloak(keycloak)
        if (tokenData) {
          const authStore = useAuthStore()
          authStore.setTokens(tokenData)
          logger.info('Silent refresh: OAuth2 token refreshed and synced')
          return true
        }
        logger.error('Silent refresh: failed to sync token from Keycloak')
        return false
      }

      // updateToken 返回 false: token 仍被认为有效, 但我们收到了 401
      logger.warn('Silent refresh: keycloak.updateToken() returned false but 401 was received')
      return false
    }

    // ========== 密码模式 ==========
    logger.info('Silent refresh: password mode via refreshAccessToken()')
    const { refreshAccessToken } = useAuth()
    return await refreshAccessToken()
  } catch (error) {
    logger.error('Silent refresh: exception', error)
    return false
  } finally {
    passwordModeRefreshInFlight = false
  }
}

export { startTokenRefresh, stopTokenRefresh, stopOAuth2TokenRefresh }
