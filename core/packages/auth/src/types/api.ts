/**
 * API 响应类型定义
 * 所有与 Keycloak API 交互的响应类型
 */

import type { TokenData } from './token'

/**
 * 登录响应
 *
 * 统一的登录 API 响应格式,支持成功和失败两种状态。
 *
 * @example
 * ```ts
 * // 成功响应
 * const successResponse: LoginResponse = {
 *   success: true,
 *   data: {
 *     access_token: 'eyJhbGciOiJSUzI1NiIsInR5cCI...',
 *     refresh_token: 'eyJhbGciOiJIUzI1NiIsInR5cCI...',
 *     expires_in: 300,
 *     refresh_expires_in: 1800,
 *     token_type: 'Bearer'
 *   }
 * }
 *
 * // 失败响应
 * const errorResponse: LoginResponse = {
 *   success: false,
 *   error: '账号或密码无效'
 * }
 * ```
 */
export interface LoginResponse {
  /**
   * 是否成功
   */
  success: boolean

  /**
   * Token 数据 (登录成功时存在)
   */
  data?: TokenData

  /**
   * 错误信息 (登录失败时存在)
   */
  error?: string
}

/**
 * Token Introspection 响应
 *
 * Keycloak Token 验证端点的响应格式。
 * 用于检查 Token 是否有效以及获取 Token 的元信息。
 *
 * 参考: RFC 7662 - OAuth 2.0 Token Introspection
 *
 * @example
 * ```ts
 * // 有效 Token
 * const validToken: TokenIntrospectionResponse = {
 *   active: true,
 *   scope: 'openid profile email',
 *   client_id: 'web_app',
 *   username: 'john.doe',
 *   token_type: 'Bearer',
 *   exp: 1609459200,
 *   iat: 1609455600,
 *   sub: '123e4567-e89b-12d3-a456-426614174000'
 * }
 *
 * // 无效 Token
 * const invalidToken: TokenIntrospectionResponse = {
 *   active: false
 * }
 * ```
 */
export interface TokenIntrospectionResponse {
  /**
   * Token 是否有效
   *
   * `true`: Token 有效且未过期
   * `false`: Token 无效或已过期
   */
  active: boolean

  /**
   * Scope (仅在 active=true 时存在)
   */
  scope?: string

  /**
   * Client ID (仅在 active=true 时存在)
   */
  client_id?: string

  /**
   * 用户名 (仅在 active=true 时存在)
   */
  username?: string

  /**
   * Token 类型 (仅在 active=true 时存在)
   *
   * @example 'Bearer'
   */
  token_type?: string

  /**
   * 过期时间 (Unix timestamp, 仅在 active=true 时存在)
   *
   * @example 1609459200 (表示 2021-01-01 00:00:00 UTC)
   */
  exp?: number

  /**
   * 签发时间 (Unix timestamp, 仅在 active=true 时存在)
   *
   * @example 1609455600 (表示 2020-12-31 23:00:00 UTC)
   */
  iat?: number

  /**
   * Subject - 用户 ID (仅在 active=true 时存在)
   *
   * @example '123e4567-e89b-12d3-a456-426614174000'
   */
  sub?: string
}
