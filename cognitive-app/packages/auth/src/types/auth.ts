/**
 * 认证相关类型定义
 * 参考:
 * - de-chat-client: KeycloakConfig
 * - de-training: PermissionConfig
 */

/**
 * Keycloak 配置
 *
 * 用于配置 Keycloak 认证服务器的连接参数。
 *
 * @example
 * ```ts
 * const keycloakConfig: KeycloakConfig = {
 *   url: 'https://apps.dev2.aquaintelling.com',
 *   realm: 'jhipster',
 *   clientId: 'web_app',
 *   clientSecret: 'your-client-secret'
 * }
 * ```
 */
export interface KeycloakConfig {
  /**
   * Keycloak 对外基址（包含实际上下文路径）
   *
   * @example 'https://apps.dev2.aquaintelling.com'
   * @example 'https://id.example.com/keycloak'（旧部署）
   * @note auth 包不会自动追加 /keycloak；Keycloak Quarkus 默认使用根路径
   */
  url: string

  /**
   * Realm 名称
   *
   * @example 'jhipster'
   */
  realm: string

  /**
   * Client ID
   *
   * @example 'web_app'
   */
  clientId: string

  /**
   * Client Secret (密码模式需要)
   *
   * @example 'your-client-secret'
   */
  clientSecret?: string
}

/**
 * 认证模式
 *
 * - `oauth2`: OAuth2 授权码模式 (Web PC 端使用)
 * - `password`: 资源所有者密码模式 (移动端/桌面端使用)
 */
export type AuthMode = 'oauth2' | 'password'

/**
 * 登录选项 (密码模式)
 *
 * 用于移动端和桌面端的用户名密码登录。
 *
 * @example
 * ```ts
 * const options: PasswordLoginOptions = {
 *   mode: 'password',
 *   username: 'john.doe',
 *   password: 'secretPassword'
 * }
 * ```
 */
export interface PasswordLoginOptions {
  /** 登录模式 */
  mode: 'password'
  /** 用户名 */
  username: string
  /** 密码 */
  password: string
}

/**
 * 登录选项 (OAuth2 模式)
 *
 * 用于 Web PC 端的 OAuth2 授权码流程。
 *
 * @example
 * ```ts
 * const options: OAuth2LoginOptions = {
 *   mode: 'oauth2',
 *   redirectUri: 'https://app.example.com/callback'
 * }
 * ```
 */
export interface OAuth2LoginOptions {
  /** 登录模式 */
  mode: 'oauth2'
  /** 登录后重定向 URL */
  redirectUri?: string
}

/**
 * 统一登录选项
 *
 * 支持密码模式和 OAuth2 模式的联合类型。
 */
export type LoginOptions = PasswordLoginOptions | OAuth2LoginOptions

/**
 * 权限配置 (参考 de-training)
 *
 * @deprecated 此类型已废弃,请使用 AuthGuardOptions 进行权限配置
 * @see AuthGuardOptions in guards/authGuard.ts
 */
export interface PermissionConfig {
  /** 必需的角色 */
  requiredRole?: string
  /** 无权限时跳转的页面路径 */
  forbiddenPage?: string
  /** 权限不足时的回调 */
  onPermissionDenied?: () => void
}

/**
 * 认证插件配置
 *
 * 用于配置 AuthPlugin 的初始化参数。
 * 权限相关配置请使用 AuthGuardOptions (在路由守卫中配置)。
 *
 * @example
 * ```ts
 * import { createApp } from 'vue'
 * import AuthPlugin from '@dintal/auth'
 *
 * const app = createApp(App)
 *
 * app.use(AuthPlugin, {
 *   keycloakConfig: {
 *     url: 'https://apps.dev2.aquaintelling.com',
 *     realm: 'jhipster',
 *     clientId: 'web_app',
 *     clientSecret: 'secret'
 *   },
 *   refreshBufferSeconds: 300 // 提前 5 分钟刷新 token
 * })
 * ```
 */
export interface AuthPluginConfig {
  /**
   * Keycloak 配置
   */
  keycloakConfig: KeycloakConfig

  /**
   * 认证模式 (手动配置)
   * - 'oauth2': OAuth2 授权码模式 (Web PC)
   * - 'password': 密码模式 (Desktop/Mobile)
   *
   * @default 'password'
   */
  authMode?: AuthMode

  /**
   * Token 刷新缓冲时间 (秒, 默认 300 = 5 分钟)
   *
   * 表示在 token 过期前多久开始刷新。
   * 例如: 300 表示在 token 过期前 5 分钟自动刷新。
   *
   * **注意**: OAuth2 模式使用 `keycloak.updateToken(70)` 方式刷新,此配置仅适用于密码模式。
   *
   * @default 300
   */
  refreshBufferSeconds?: number

  /**
   * OAuth2 登出后重定向 URL
   *
   * 用户登出后,Keycloak 会重定向到此 URL。
   * 如果未指定,默认重定向到当前页面的 origin (window.location.origin)。
   *
   * **注意**: 此配置仅在 OAuth2 模式下生效。
   *
   * @default window.location.origin
   */
  oauth2LogoutRedirectUri?: string
}
