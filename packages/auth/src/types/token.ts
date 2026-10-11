/**
 * Token 相关类型定义
 * 参考: de-chat-client TokenData
 */

/**
 * Token 数据 (Keycloak 返回格式)
 *
 * Keycloak OAuth2/OIDC Token 端点的响应格式。
 * 包含访问令牌、刷新令牌和相关元信息。
 *
 * 参考:
 * - de-space 实际响应格式
 * - RFC 6749 - OAuth 2.0 Access Token Response
 *
 * @example
 * ```ts
 * const tokenData: TokenData = {
 *   access_token: 'eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   refresh_token: 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   id_token: 'eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   expires_in: 300,
 *   refresh_expires_in: 1800,
 *   token_type: 'Bearer',
 *   scope: 'openid profile email'
 * }
 * ```
 */
export interface TokenData {
  /** 访问令牌 */
  access_token: string
  /** 刷新令牌 */
  refresh_token: string
  /** ID 令牌 (OpenID Connect) */
  id_token?: string
  /** 访问令牌过期时间 (秒) */
  expires_in: number
  /** 刷新令牌过期时间 (秒) */
  refresh_expires_in: number
  /** Token 类型 (通常是 "Bearer") */
  token_type: string
  /** Scope */
  scope?: string
  /** Not-Before 策略 */
  'not-before-policy'?: number
  /** 会话状态 */
  session_state?: string
}

/**
 * JWT Payload (解析后的 Token 内容)
 *
 * JWT Access Token 解码后的 Payload 结构。
 * 包含用户身份信息和令牌元数据。
 *
 * 参考:
 * - RFC 7519 - JSON Web Token (JWT)
 * - Keycloak JWT Token 结构
 *
 * @example
 * ```ts
 * const payload: JWTPayload = {
 *   sub: '123e4567-e89b-12d3-a456-426614174000',
 *   preferred_username: 'john.doe',
 *   email: 'john@example.com',
 *   email_verified: true,
 *   given_name: 'John',
 *   family_name: 'Doe',
 *   name: 'John Doe',
 *   realm_access: {
 *     roles: ['ROLE_USER', 'ROLE_ADMIN']
 *   },
 *   iat: 1609455600,
 *   exp: 1609459200,
 *   iss: 'https://auth.example.com/realms/jhipster',
 *   aud: 'web_app'
 * }
 * ```
 */
export interface JWTPayload {
  /** 用户 ID (Subject) */
  sub: string
  /** 首选用户名 */
  preferred_username?: string
  /** 邮箱 */
  email?: string
  /** 邮箱是否验证 */
  email_verified?: boolean
  /** 名字 */
  given_name?: string
  /** 姓氏 */
  family_name?: string
  /** 全名 */
  name?: string
  /** Realm 访问权限 */
  realm_access?: {
    roles: string[]
  }
  /** 资源访问权限 */
  resource_access?: Record<string, { roles: string[] }>
  /** 签发时间 (Issued At) */
  iat?: number
  /** 过期时间 (Expiration Time) */
  exp?: number
  /** 签发者 (Issuer) */
  iss?: string
  /** 受众 (Audience) */
  aud?: string | string[]
  /** 其他自定义字段 */
  [key: string]: any
}

/**
 * Token 存储数据 (持久化格式)
 *
 * 用于本地存储的 Token 数据结构。
 * 相比 TokenData,这个格式更适合持久化存储。
 *
 * @deprecated 当前项目使用 Pinia 持久化插件直接存储 TokenData,此类型暂未使用
 *
 * @example
 * ```ts
 * const storedData: StoredTokenData = {
 *   token: 'eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   refreshToken: 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   idToken: 'eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...',
 *   timestamp: Date.now()
 * }
 * ```
 */
export interface StoredTokenData {
  /** 访问令牌 */
  token: string
  /** 刷新令牌 */
  refreshToken: string
  /** ID 令牌 */
  idToken?: string
  /** 保存时间戳 */
  timestamp: number
}
