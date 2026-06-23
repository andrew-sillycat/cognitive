import axios, { type AxiosInstance } from 'axios'

/**
 * HTTP 适配器 (已简化为纯 Axios)
 * 所有平台使用统一实现:
 * - Web: Axios + Vite Proxy
 * - Capacitor: Axios + server.url 配置
 * - Electron: Axios (渲染进程直接调用)
 */
export const createHttpAdapter = (): AxiosInstance => {
  return axios.create()
}

/**
 * 导出 HTTP 单例实例 (底层 Axios 实例)
 * 用于发送跨平台 HTTP 请求 (GET、POST、PUT、DELETE 等)
 *
 * 架构说明:
 * - 这是最底层的 HTTP 实例,不包含任何业务逻辑
 * - @dintal/auth 使用此实例发送认证请求
 * - @dintal/shared/http 基于此实例,添加业务拦截器 (Token 注入、错误处理)
 *
 * 使用建议:
 * - 基础设施层 (如 @dintal/auth): 直接使用 platform/http
 * - 业务层 (应用代码): 使用 @dintal/shared/http (已配置 Token、日志、错误处理)
 *
 * @example
 * ```typescript
 * import { http } from '@dintal/platform'
 *
 * // 基础 HTTP 请求 (无 Token、无拦截器)
 * const response = await http.post('/keycloak/realms/dintal/protocol/openid-connect/token', formData)
 * ```
 */
export const http = createHttpAdapter()

/**
 * 类型导出 (兼容现有代码)
 */
export type HttpAdapter = AxiosInstance
