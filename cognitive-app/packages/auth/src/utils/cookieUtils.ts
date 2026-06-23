/**
 * Cookie 工具函数
 * 用于 Web PC OAuth2 认证场景下的 Cookie 管理
 */

import { createLogger } from '@dintal/common'
import Cookies from 'js-cookie'

type CookieAttributes = Cookies.CookieAttributes

const logger = createLogger('CookieUtils')

/**
 * Cookie Keys
 */
export const COOKIE_KEYS = {
	AUTHORIZATION: 'Authorization',
	USER_ID: 'x-user-id'
} as const

/**
 * LocalStorage Keys
 */
export const STORAGE_KEYS = {
	TOKEN: 'token',
	USER_ID: 'x-user-id'
} as const

/**
 * 获取 Cookie
 *
 * @param key - Cookie 键名
 * @returns Cookie 值或 undefined
 *
 * @example
 * ```ts
 * const token = getCookie(COOKIE_KEYS.AUTHORIZATION)
 * if (token) {
 *   console.log('Token:', token)
 * }
 * ```
 */
export function getCookie(key: string): string | undefined {
	return Cookies.get(key)
}

/**
 * 设置 Cookie
 *
 * @param key - Cookie 键名
 * @param value - Cookie 值
 * @param options - Cookie 配置选项
 *
 * @example
 * ```ts
 * setCookie(COOKIE_KEYS.AUTHORIZATION, 'Bearer token123', {
 *   expires: 7, // 7 天过期
 *   secure: true
 * })
 * ```
 */
export function setCookie(key: string, value: string, options?: CookieAttributes): void {
	try {
		Cookies.set(key, value, options)
		logger.debug(`Cookie set: ${key}`)
	} catch (error) {
		logger.error(`Failed to set cookie: ${key}`, error)
	}
}

/**
 * 移除 Cookie
 *
 * @param key - Cookie 键名
 *
 * @example
 * ```ts
 * removeCookie(COOKIE_KEYS.AUTHORIZATION)
 * ```
 */
export function removeCookie(key: string): void {
	try {
		Cookies.remove(key)
		logger.debug(`Cookie removed: ${key}`)
	} catch (error) {
		logger.error(`Failed to remove cookie: ${key}`, error)
	}
}

/**
 * 设置认证相关的 Cookies 和 LocalStorage
 * 当更新 access_token 时自动设置：
 * - Cookie: Authorization (Bearer token) + x-user-id
 * - LocalStorage: token + x-user-id
 *
 * @param token - Access Token (不带 Bearer 前缀)
 * @param userId - 用户 ID (来自 JWT payload 的 sub)
 * @param options - Cookie 配置选项
 *
 * @example
 * ```ts
 * setAuthCookies('eyJhbGci...', '123e4567-e89b-12d3-a456-426614174000')
 * // 自动设置:
 * // - Cookie['Authorization'] = 'Bearer eyJhbGci...'
 * // - Cookie['x-user-id'] = '123e4567-e89b-12d3-a456-426614174000'
 * // - localStorage['token'] = 'eyJhbGci...'
 * // - localStorage['x-user-id'] = '123e4567-e89b-12d3-a456-426614174000'
 *
 * // 或手动覆盖 Cookie 配置
 * setAuthCookies('eyJhbGci...', '123e4567-e89b-12d3-a456-426614174000', {
 *   domain: '.custom.com'
 * })
 * ```
 */
export function setAuthCookies(token: string, userId: string, options?: CookieAttributes): void {
	// 检测是否在 localhost 环境
	const isLocalhost = typeof window !== 'undefined' &&
		(window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1')

	// 合并默认配置和用户传入的配置
	const cookieOptions: CookieAttributes = {
		// localhost 下不设置 domain，否则使用环境变量配置
		domain: isLocalhost ? undefined : (import.meta.env.VITE_COOKIE_DOMAIN || undefined),
		...options
	}

	// 1. 设置 Cookie
	setCookie(COOKIE_KEYS.AUTHORIZATION, token, cookieOptions)
	setCookie(COOKIE_KEYS.USER_ID, userId, cookieOptions)

	// 2. 设置 LocalStorage
	try {
		if (typeof window !== 'undefined' && window.localStorage) {
			localStorage.setItem(STORAGE_KEYS.TOKEN, token)
			localStorage.setItem(STORAGE_KEYS.USER_ID, userId)
			logger.debug('LocalStorage set successfully')
		}
	} catch (error) {
		logger.error('Failed to set localStorage', error)
	}

	logger.info('Auth cookies and localStorage set successfully', {
		domain: cookieOptions.domain,
		isLocalhost
	})
}

/**
 * 清除认证相关的 Cookies 和 LocalStorage
 * 登出时调用
 *
 * @example
 * ```ts
 * clearAuthCookies()
 * ```
 */
export function clearAuthCookies(): void {
	// 1. 清除 Cookie
	removeCookie(COOKIE_KEYS.AUTHORIZATION)
	removeCookie(COOKIE_KEYS.USER_ID)

	// 2. 清除 LocalStorage
	try {
		if (typeof window !== 'undefined' && window.localStorage) {
			localStorage.removeItem(STORAGE_KEYS.TOKEN)
			localStorage.removeItem(STORAGE_KEYS.USER_ID)
			logger.debug('LocalStorage cleared successfully')
		}
	} catch (error) {
		logger.error('Failed to clear localStorage', error)
	}

	logger.info('Auth cookies and localStorage cleared')
}
