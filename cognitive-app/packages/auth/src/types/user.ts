/**
 * 用户相关类型定义
 * 参考: de-chat-client UserInfo
 */

/**
 * 用户信息 (从 Keycloak 获取或从 JWT 解析)
 *
 * 应用层的用户信息对象,由 JWT Token Payload 解析而来。
 * 包含用户身份信息和权限角色。
 *
 * 参考: de-chat-client UserInfo
 *
 * @example
 * ```ts
 * const userInfo: UserInfo = {
 *   id: '123e4567e89b12d3a456426614174000',
 *   sub: '123e4567-e89b-12d3-a456-426614174000',
 *   username: 'john.doe',
 *   email: 'john@example.com',
 *   emailVerified: true,
 *   firstName: 'John',
 *   lastName: 'Doe',
 *   name: 'John Doe',
 *   roles: ['ROLE_USER', 'ROLE_ADMIN']
 * }
 * ```
 */
export interface UserInfo {
  /** 用户 ID (去掉连字符的 UUID) */
  id: string
  /** 原始 Subject (带连字符的 UUID) */
  sub: string
  /** 用户名 */
  username: string
  /** 邮箱 */
  email?: string
  /** 邮箱是否验证 */
  emailVerified?: boolean
  /** 名字 */
  firstName?: string
  /** 姓氏 */
  lastName?: string
  /** 全名 */
  name?: string
  /** 用户角色列表 */
  roles: string[]
  /** 其他自定义属性 */
  [key: string]: any
}
