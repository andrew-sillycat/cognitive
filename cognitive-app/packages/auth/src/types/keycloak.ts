/**
 * Keycloak 扩展类型定义
 * 参考: keycloak-js 官方类型定义
 */

import type Keycloak from 'keycloak-js'

/**
 * Keycloak 实例类型
 * 导出 keycloak-js 的默认类型
 */
export type KeycloakInstance = Keycloak

/**
 * Keycloak 初始化配置选项
 * 参考: de-training keycloak.init() 参数
 */
export interface KeycloakInitOptions {
  /**
   * 初始化时的行为
   * - 'login-required': 自动重定向到 Keycloak 登录页面
   * - 'check-sso': 静默检查 SSO 状态
   * @default 'login-required'
   */
  onLoad: 'login-required' | 'check-sso'

  /**
   * PKCE 方法
   * - false: 禁用 PKCE (兼容旧版浏览器 Chrome 88)
   * - 'S256': 启用 SHA-256 哈希的 PKCE
   * @default false
   */
  pkceMethod: false

  /**
   * 是否启用 iframe 登录状态检查
   * @default false
   */
  checkLoginIframe?: boolean

  /**
   * 请求的权限范围
   * @example 'jhipster' | 'openid profile email'
   */
  scope?: string

  /**
   * 适配器类型
   * @default 'default'
   */
  adapter?: 'default'

  /**
   * 登录后重定向 URL
   * @default window.location.href
   */
  redirectUri?: string

  /**
   * 响应模式
   * - 'query': 使用查询参数返回授权码 (?code=xxx)
   * - 'fragment': 使用 hash 片段返回授权码 (#code=xxx)
   * @default 'query'
   */
  responseMode?: 'query' | 'fragment'

  /**
   * 是否使用 nonce
   * @default false
   */
  useNonce?: boolean

  /**
   * 是否启用日志
   * @default false
   */
  enableLogging?: boolean
}

/**
 * Keycloak 用户信息
 * 从 keycloak.loadUserInfo() 返回的数据格式
 */
export interface KeycloakUserInfo {
  /** 用户唯一标识 (UUID 格式) */
  sub: string

  /** 首选用户名 */
  preferred_username?: string

  /** 邮箱地址 */
  email?: string

  /** 邮箱是否已验证 */
  email_verified?: boolean

  /** 名 */
  given_name?: string

  /** 姓 */
  family_name?: string

  /** 全名 */
  name?: string

  /** 用户角色列表 */
  roles?: string[]

  /** 其他扩展字段 */
  [key: string]: any
}
