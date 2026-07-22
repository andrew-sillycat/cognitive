/**
 * OAuth2 工具函数
 * 参考: de-training keycloak plugin
 *
 * 功能:
 * - Token 同步: 将 Keycloak 实例的 Token 转换为内部 TokenData 格式
 * - 用户信息转换: 将 Keycloak 用户信息转换为内部 UserInfo 格式
 * - URL 清理: 移除 Keycloak 回调参数
 */

import { createLogger } from '@dintal/common'
import type { KeycloakInstance, KeycloakUserInfo, TokenData, UserInfo } from '../types'

const logger = createLogger('OAuth2Utils')

/**
 * 从 Keycloak 实例同步 Token
 *
 * 将 Keycloak 实例中的 token、refreshToken 等字段
 * 转换为内部统一的 TokenData 格式,供 authStore 使用。
 *
 * @param keycloak - Keycloak 实例
 * @returns TokenData 或 null (如果 Token 不存在)
 *
 * @example
 * ```ts
 * const keycloak = getKeycloakInstance()
 * const tokenData = syncTokenFromKeycloak(keycloak)
 * if (tokenData) {
 *   authStore.setTokens(tokenData)
 * }
 * ```
 */
export function syncTokenFromKeycloak(keycloak: KeycloakInstance): TokenData | null {
  if (!keycloak.token || !keycloak.refreshToken) {
    logger.warn('Keycloak token or refreshToken is missing')
    return null
  }

  const tokenData: TokenData = {
    access_token: keycloak.token,
    refresh_token: keycloak.refreshToken,
    id_token: keycloak.idToken,
    expires_in: keycloak.tokenParsed?.exp
      ? keycloak.tokenParsed.exp - Math.floor(Date.now() / 1000)
      : 300,
    refresh_expires_in: keycloak.refreshTokenParsed?.exp
      ? keycloak.refreshTokenParsed.exp - Math.floor(Date.now() / 1000)
      : 1800,
    token_type: 'Bearer',
    scope: keycloak.tokenParsed?.scope
  }

  logger.debug('Token synced from Keycloak', {
    expiresIn: tokenData.expires_in,
    refreshExpiresIn: tokenData.refresh_expires_in
  })

  return tokenData
}

/**
 * 转换 Keycloak 用户信息为内部格式
 *
 * 将 keycloak.loadUserInfo() 返回的用户信息
 * 转换为内部统一的 UserInfo 格式。
 *
 * @param keycloakUserInfo - Keycloak 用户信息
 * @returns 内部 UserInfo 格式
 *
 * @example
 * ```ts
 * const keycloak = getKeycloakInstance()
 * const kcUserInfo = await keycloak.loadUserInfo()
 * const userInfo = convertKeycloakUserInfo(kcUserInfo)
 * authStore.setUser(userInfo)
 * ```
 */
export function convertKeycloakUserInfo(keycloakUserInfo: KeycloakUserInfo, tokenRoles: string[] = []): UserInfo {
  const userInfo: UserInfo = {
    // 将 UUID 格式的 sub 转换为无连字符的 id (参考 de-training)
    id: keycloakUserInfo.sub.replace(/-/g, ''),
    sub: keycloakUserInfo.sub,
    username: keycloakUserInfo.preferred_username || keycloakUserInfo.sub,
    email: keycloakUserInfo.email,
    emailVerified: keycloakUserInfo.email_verified,
    firstName: keycloakUserInfo.given_name,
    lastName: keycloakUserInfo.family_name,
    name: keycloakUserInfo.name,
    // Keycloak UserInfo 通常不返回 realm_access；角色以已签名 Access Token 为准。
    roles: keycloakUserInfo.roles?.length ? keycloakUserInfo.roles : tokenRoles
  }

  const logInfo = {
    username: userInfo.username,
    rolesCount: userInfo.roles.length
  }
  logger.debug('Keycloak user info converted', logInfo)

  return userInfo
}

/**
 * 清理 URL 中的 Keycloak 回调参数
 *
 * 移除 URL 中的授权码、状态等参数,防止刷新页面时重复处理。
 * 参考: de-training filterValidUrl()
 *
 * @param url - 原始 URL
 * @returns 清理后的 URL
 *
 * @example
 * ```ts
 * const cleanUrl = filterValidUrl('https://app.com?code=abc123&state=xyz')
 * // 返回: 'https://app.com'
 * ```
 */
export function filterValidUrl(url: string): string {
  try {
    const urlObj = new URL(url)

    // 移除 Keycloak 回调参数
    const paramsToRemove = ['code', 'state', 'session_state', 'iss', 'error', 'error_description']
    paramsToRemove.forEach(param => {
      urlObj.searchParams.delete(param)
    })

    return urlObj.toString()
  } catch (error) {
    logger.error('Failed to filter URL', error)
    return url
  }
}
