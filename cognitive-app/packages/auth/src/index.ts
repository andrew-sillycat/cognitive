/**
 * @dintal/auth - 跨平台认证和权限管理包
 *
 * 架构模式: Composable + Utils + Pinia
 * 参考项目:
 * - de-chat-client: 设计模式 (密码模式登录、Token 刷新、Introspection)
 * - de-training: 逻辑处理 (OAuth2 模式、角色权限、403 页面)
 *
 * 认证模式:
 * - Web PC: OAuth2 授权码模式 (keycloak-js)
 * - Web Mobile/Desktop/Mobile: 密码模式 (REST API)
 *
 * 核心特性:
 * - 双认证模式支持 (OAuth2 + 密码模式)
 * - Token 自动刷新机制 (60s 间隔 + Introspection 验证)
 * - 角色权限控制 (requiredRole + 403 页面)
 * - 跨平台支持 (Web PC/Mobile, Capacitor, Electron)
 * - VueUse 集成 (减少 70-80% 代码量)
 */

// Composables
export * from './composables'
// 路由守卫
export * from './guards'
// Vue Plugin (自动刷新机制)
export { default as AuthPlugin } from './plugins/auth'
export { calculateTokenRefreshDelayMs, silentRefreshToken } from './plugins/auth'
// Pinia Store
export * from './stores'
// 类型定义
export * from './types'
// 工具函数 (Token 存储、JWT 解析等)
export * from './utils'
// 视图组件 (403 页面)
export * from './views'
