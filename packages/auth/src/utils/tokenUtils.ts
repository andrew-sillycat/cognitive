/**
 * Token 工具函数
 * 参考: de-chat-client setTokens() + JWT parsing
 */

import { createLogger } from '@dintal/common'
import { secureStorage } from '@dintal/platform'
import type { JWTPayload, TokenData, UserInfo } from '../types'
import { clearAuthCookies, setAuthCookies } from './cookieUtils'

const logger = createLogger('TokenUtils')

/**
 * Storage Key
 */
const TOKEN_KEY = 'access_token'

/**
 * 内存缓存 (避免频繁读取 storage)
 */
let cachedToken: string | null = null

/**
 * 解析 JWT Token (Base64 解码)
 *
 * 将 JWT Token 字符串解析为 Payload 对象。
 * JWT 格式: `header.payload.signature`
 *
 * 参考: de-chat-client setTokens() 中的手动解析逻辑
 *
 * @param token - JWT Token 字符串
 * @returns 解析后的 Payload 对象,解析失败返回 null
 *
 * @example
 * ```ts
 * const token = 'eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...'
 * const payload = parseJWT(token)
 * if (payload) {
 *   console.log('用户 ID:', payload.sub)
 *   console.log('过期时间:', new Date(payload.exp! * 1000))
 * }
 * ```
 */
export function parseJWT(token: string): JWTPayload | null {
  try {
    // JWT 格式: header.payload.signature
    const parts = token.split('.')
    if (parts.length !== 3 || !parts[1]) {
      logger.error('Invalid JWT format')
      return null
    }

    // Base64URL 解码 payload
    const base64Url = parts[1]
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/')
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split('')
        .map(c => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    )

    const payload = JSON.parse(jsonPayload) as JWTPayload
    logger.debug('JWT parsed successfully', { sub: payload.sub })
    return payload
  } catch (error) {
    logger.error('Failed to parse JWT', error)
    return null
  }
}

/**
 * 从 JWT Payload 提取用户信息
 *
 * 将 JWT Payload 中的字段映射为应用的 UserInfo 对象。
 * 主要处理:
 * - 用户 ID (去除连字符)
 * - 用户名、邮箱、姓名
 * - 角色列表 (从 realm_access.roles 提取)
 *
 * 参考: de-chat-client updateUserInfo()
 *
 * @param payload - JWT Payload 对象
 * @returns 用户信息对象
 *
 * @example
 * ```ts
 * const payload = {
 *   sub: '123e4567-e89b-12d3-a456-426614174000',
 *   preferred_username: 'john.doe',
 *   email: 'john@example.com',
 *   realm_access: { roles: ['ROLE_USER', 'ROLE_ADMIN'] }
 * }
 * const userInfo = extractUserInfo(payload)
 * console.log(userInfo.id) // '123e4567e89b12d3a456426614174000' (无连字符)
 * console.log(userInfo.username) // 'john.doe'
 * console.log(userInfo.roles) // ['ROLE_USER', 'ROLE_ADMIN']
 * ```
 */
export function extractUserInfo(payload: JWTPayload): UserInfo {
  return {
    id: payload.sub.replace(/-/g, ''), // 去掉连字符
    sub: payload.sub, // 保留原始 UUID
    username: payload.preferred_username || '',
    email: payload.email,
    emailVerified: payload.email_verified,
    firstName: payload.given_name,
    lastName: payload.family_name,
    name: payload.name,
    roles: payload.realm_access?.roles || []
  }
}

/**
 * 检查 Token 是否已过期
 *
 * 用于判断 Token 是否已经失效,无法继续使用。
 * 如果 Token 已过期,应该清除认证状态并引导用户重新登录。
 *
 * @param payload - JWT Payload 对象
 * @returns Token 是否已过期
 *
 * @example
 * ```ts
 * const payload = parseJWT(accessToken)
 * if (payload && isTokenExpired(payload)) {
 *   // Token 已过期,清除认证状态
 *   authStore.clearAuth()
 *   router.push('/login')
 * }
 * ```
 */
export function isTokenExpired(payload: JWTPayload): boolean {
  if (!payload.exp) {
    return true
  }

  const expirationTime = payload.exp * 1000
  return Date.now() >= expirationTime
}

/**
 * 从 TokenData 中提取用户信息 (一步到位)
 *
 * 组合函数,先解析 JWT 再提取用户信息。
 * 用于登录成功后直接从返回的 TokenData 中获取用户信息。
 *
 * @param tokenData - Keycloak 返回的 Token 数据
 * @returns 用户信息对象,解析失败返回 null
 *
 * @example
 * ```ts
 * // 登录成功后
 * const tokenData = await login(config, username, password)
 * const userInfo = getUserInfoFromToken(tokenData)
 * if (userInfo) {
 *   authStore.setUser(userInfo)
 *   console.log('欢迎,', userInfo.username)
 * }
 * ```
 */
export function getUserInfoFromToken(tokenData: TokenData): UserInfo | null {
  const payload = parseJWT(tokenData.access_token)
  if (!payload) {
    return null
  }

  return extractUserInfo(payload)
}

// ============ Token 存储管理 ============

/**
 * 获取 Access Token
 *
 * 从内存缓存中获取 token (同步操作)
 * ⚠️ 需要先调用 initTokenCache() 初始化缓存
 *
 * @returns Access Token 或 null
 *
 * @example
 * ```ts
 * // http/instance.ts 或 file-download.ts 中使用
 * import { getToken } from '@dintal/auth'
 *
 * const token = getToken()
 * if (token) {
 *   headers.Authorization = `Bearer ${token}`
 * }
 * ```
 */
export function getToken(): string | null {
  return cachedToken
}

/**
 * 设置 Access Token
 *
 * 同时更新内存缓存、持久化存储和 Cookie (Authorization + x-user-id)
 * ⚠️ authStore 在更新 token 时必须调用此函数
 *
 * @param token - Access Token
 *
 * @example
 * ```ts
 * // authStore.ts 中使用
 * import { setToken } from '@dintal/auth'
 *
 * async function login(username, password) {
 *   const tokenData = await loginApi(username, password)
 *   await setToken(tokenData.access_token)
 *   this.accessToken = tokenData.access_token
 * }
 * ```
 */
export async function setToken(token: string): Promise<void> {
	try {
		// 1. 更新内存缓存
		cachedToken = token

		// 2. 持久化到 secureStorage
		await secureStorage.setItem(TOKEN_KEY, token)

		// 3. 解析 JWT 获取用户 ID
		const payload = parseJWT(token)
		if (payload?.sub) {
			// 4. 设置 Cookie: Authorization (Bearer token) + x-user-id (sub)
			setAuthCookies(token, payload.sub)
		} else {
			logger.warn('Failed to parse JWT payload, cookies not set')
		}

		logger.info('Access token saved')
	} catch (error) {
		logger.error('Failed to save access token:', error)
		throw error
	}
}

/**
 * 移除 Access Token
 *
 * 同时清空内存缓存、持久化存储和认证 Cookies
 *
 * @example
 * ```ts
 * // authStore.ts logout 中使用
 * import { removeToken } from '@dintal/auth'
 *
 * async function logout() {
 *   await removeToken()
 *   this.accessToken = null
 * }
 * ```
 */
export async function removeToken(): Promise<void> {
	try {
		// 1. 清空内存缓存
		cachedToken = null

		// 2. 从 secureStorage 移除
		await secureStorage.removeItem(TOKEN_KEY)

		// 3. 清除认证 Cookies
		clearAuthCookies()

		logger.info('Access token removed')
	} catch (error) {
		logger.error('Failed to remove access token:', error)
		throw error
	}
}

/**
 * 初始化 Token 缓存
 *
 * 从 secureStorage 预加载 token 到内存缓存,并同步 Cookie
 * ⚠️ 必须在应用启动时调用 (在 Pinia 和 Router 初始化之前)
 *
 * @example
 * ```ts
 * // main.ts
 * import { initTokenCache } from '@dintal/auth'
 *
 * async function bootstrap() {
 *   // 1. 初始化 token 缓存
 *   await initTokenCache()
 *
 *   // 2. 创建 Pinia 和 Router
 *   const pinia = createPinia()
 *   const router = createRouter(...)
 *
 *   // 3. 挂载应用
 *   app.use(pinia).use(router).mount('#app')
 * }
 * bootstrap()
 * ```
 */
export async function initTokenCache(): Promise<void> {
	try {
		logger.info('Initializing token cache...')

		// 从 secureStorage 加载 token
		const token = await secureStorage.getItem<string>(TOKEN_KEY)

		// 更新内存缓存
		cachedToken = token

		// 同步 Cookie (如果 token 存在)
		if (token) {
			const payload = parseJWT(token)
			if (payload?.sub) {
				setAuthCookies(token, payload.sub)
				logger.debug('Auth cookies synced on initialization')
			}
		}

		logger.info('Token cache initialized', { hasToken: !!token })
	} catch (error) {
		logger.error('Failed to initialize token cache:', error)
		throw error
	}
}
