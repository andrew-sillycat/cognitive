/**
 * 认证 API 纯函数
 * 参考: de-chat-client keycloakService.ts
 *
 * 迁移策略:
 * - loginWithPassword() → authApi.login()
 * - introspectToken() → authApi.introspectToken()
 * - refreshToken() → authApi.refreshToken()
 */

import { createLogger } from '@dintal/common'
import { http } from '@dintal/platform'
import type { KeycloakConfig, LoginResponse, TokenData, TokenIntrospectionResponse } from '../types'

const logger = createLogger('AuthAPI')

/**
 * 获取 Keycloak API 基础 URL
 * 参考 shared/http getBaseURL 逻辑,保持一致性
 *
 * 注意: /keycloak 路径由 auth 包内部管理,外部只需提供基础域名
 */
function getKeycloakBaseUrl(config: KeycloakConfig): string {
  // 1. Vite Dev Server: 使用 Vite Proxy (/keycloak)
  if (import.meta.env.DEV) {
    return '/keycloak'
  }

  // 2. 生产构建 - 检查运行时环境
  if (typeof window !== 'undefined') {
    const { protocol, hostname } = window.location

    // 本地资源加载模式: 需要完整 URL (无代理服务器)
    const needsFullURL =
      protocol === 'capacitor:' || // iOS 本地 dist
      protocol === 'file:' || // Electron file://
      protocol === 'app:' || // Electron app://
      (protocol === 'https:' && hostname === 'localhost') // Android 本地 dist

    if (needsFullURL) {
      // 使用 KeycloakConfig 中的 URL,确保包含 /keycloak 路径
      return config.url.endsWith('/keycloak')
        ? config.url
        : `${config.url.replace(/\/$/, '')}/keycloak`
    }
  }

  // 3. 远程资源加载模式: 使用相对路径 (同源或有代理)
  // Web 生产环境: /keycloak (通过后端代理到 Keycloak)
  return '/keycloak'
}

/**
 * Keycloak API 端点路径常量
 */
const KEYCLOAK_ENDPOINTS = {
  /** Token 端点 (登录、刷新 Token) */
  TOKEN: '/protocol/openid-connect/token',
  /** Token 验证端点 (Introspection) */
  INTROSPECT: '/protocol/openid-connect/token/introspect',
  /** 登出端点 */
  LOGOUT: '/protocol/openid-connect/logout'
} as const

/**
 * 构建 Keycloak API 完整 URL
 * @param config Keycloak 配置
 * @param endpoint 端点路径
 */
function buildKeycloakUrl(config: KeycloakConfig, endpoint: string): string {
  const baseUrl = getKeycloakBaseUrl(config)
  return `${baseUrl}/realms/${config.realm}${endpoint}`
}

/**
 * 密码模式登录 (Resource Owner Password Credentials)
 * 参考: de-chat-client loginWithPassword()
 */
export async function login(
  config: KeycloakConfig,
  username: string,
  password: string
): Promise<LoginResponse> {
  logger.info('Attempting password login', { username })

  try {
    const tokenUrl = buildKeycloakUrl(config, KEYCLOAK_ENDPOINTS.TOKEN)

    const formData = new URLSearchParams({
      client_id: config.clientId,
      client_secret: config.clientSecret || '',
      grant_type: 'password',
      username,
      password,
      scope: 'openid profile email'
    })

    const response = await http.post<TokenData>(tokenUrl, formData, {
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded'
      }
    })

    logger.info('Login successful', { username })
    return { success: true, data: response.data }
  } catch (error: any) {
    logger.error('Login failed', error)
    return { success: false, error: '账号或密码无效' }
  }
}

/**
 * 验证 Token 是否有效 (Introspection)
 * 参考: de-chat-client introspectToken()
 */
export async function introspectToken(config: KeycloakConfig, token: string): Promise<boolean> {
  logger.debug('Introspecting token')

  try {
    const introspectUrl = buildKeycloakUrl(config, KEYCLOAK_ENDPOINTS.INTROSPECT)

    const formData = new URLSearchParams({
      token,
      client_id: config.clientId,
      client_secret: config.clientSecret || ''
    })

    const response = await http.post<TokenIntrospectionResponse>(introspectUrl, formData, {
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded'
      }
    })

    const isActive = response.data.active === true
    logger.debug('Token introspection result', { active: isActive })
    return isActive
  } catch (error) {
    logger.error('Token introspection failed', error)
    return false
  }
}

/**
 * 刷新 Access Token (使用 Refresh Token)
 * 参考: de-chat-client refreshToken()
 */
export async function refreshToken(
  config: KeycloakConfig,
  refreshToken: string
): Promise<TokenData> {
  logger.debug('Refreshing access token')

  try {
    const tokenUrl = buildKeycloakUrl(config, KEYCLOAK_ENDPOINTS.TOKEN)

    const formData = new URLSearchParams({
      client_id: config.clientId,
      client_secret: config.clientSecret || '',
      grant_type: 'refresh_token',
      refresh_token: refreshToken
    })

    const response = await http.post<TokenData>(tokenUrl, formData, {
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded'
      }
    })

    logger.info('Token refreshed successfully')
    return response.data
  } catch (error) {
    logger.error('Token refresh failed', error)
    throw new Error('Token refresh failed')
  }
}

/**
 * 登出 (调用 Keycloak 登出端点)
 */
export async function logout(config: KeycloakConfig, refreshToken: string): Promise<void> {
  logger.info('Logging out')

  try {
    const logoutUrl = buildKeycloakUrl(config, KEYCLOAK_ENDPOINTS.LOGOUT)

    const formData = new URLSearchParams({
      client_id: config.clientId,
      client_secret: config.clientSecret || '',
      refresh_token: refreshToken
    })

    await http.post(logoutUrl, formData, {
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded'
      }
    })

    logger.info('Logout successful')
  } catch (error) {
    logger.error('Logout failed', error)
    // 即使登出失败也不抛出异常,本地状态已清除即可
  }
}
