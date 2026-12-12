import { getToken, silentRefreshToken, useAuthStore } from '@dintal/auth'
import { createLogger, resetAllStores, uuidCleaned } from '@dintal/common'
import axios, { type AxiosInstance, type InternalAxiosRequestConfig, type AxiosResponse } from 'axios'
import { generateRequestId } from './request-id'

// 创建 HTTP 模块专用的 logger
const logger = createLogger('HTTP')

/**
 * 扩展 Axios 配置,添加自定义字段
 * 注意: 这里只添加业务层通用的字段
 * UI 相关的字段(如 showLoading)应该在各应用层自行扩展
 */
export interface CustomAxiosRequestConfig extends InternalAxiosRequestConfig {
  /** 请求唯一标识 (用于日志追踪) */
  requestId?: string
  /** 请求开始时间戳 (用于性能监控) */
  _startTime?: number
  /** 标记请求是否已经因 401 重试过 (防止无限重试) */
  _retry?: boolean
}

// ============ 401 拦截器 - 静默刷新状态 ============

/**
 * 并发 401 去重策略:
 * - isRefreshing: 模块级标志, 同一时刻只有一个刷新请求
 * - refreshSubscribers: 等待刷新完成的请求队列
 * - 第一个 401 触发刷新, 后续 401 加入队列等待
 * - 刷新成功: 重试所有队列中的请求
 * - 刷新失败: 拒绝所有队列中的请求, 回退到硬刷新
 */
let isRefreshing = false

interface PendingRequest {
  resolve: (value: AxiosResponse) => void
  reject: (reason: unknown) => void
  config: CustomAxiosRequestConfig
}

let refreshSubscribers: PendingRequest[] = []

/**
 * 认证失败 fallback (刷新失败或重试后仍 401)
 *
 * 重置所有业务 Store 并刷新页面, 与原始行为一致。
 * 刷新后路由守卫会检测到未认证状态, 自动跳转:
 * - OAuth2 模式: keycloak.login() 重定向到 Keycloak
 * - 密码模式: router.push('/login') 跳转登录页
 */
function handleAuthFailure(): void {
  try {
    resetAllStores()
    logger.info('All business stores reset')
  } catch (storeError) {
    logger.error('Failed to reset stores', storeError)
  }

  logger.info('Reloading page to trigger authGuard')
  window.location.reload()
}

/**
 * 刷新成功 - 重试所有排队的请求
 */
function onRefreshSuccess(): void {
  const subscribers = refreshSubscribers
  refreshSubscribers = []

  const newToken = getToken()
  subscribers.forEach(({ resolve, reject, config }) => {
    if (newToken) {
      config.headers.Authorization = `Bearer ${newToken}`
    }
    httpInstance.request(config).then(resolve).catch(reject)
  })
}

/**
 * 刷新失败 - 拒绝所有排队的请求
 */
function onRefreshFailure(error: unknown): void {
  const subscribers = refreshSubscribers
  refreshSubscribers = []

  subscribers.forEach(({ reject }) => {
    reject(error)
  })
}

/**
 * 动态获取 Axios baseURL
 *
 * 策略说明:
 * 1. Vite Dev Server (所有平台本地开发): 使用 '/' 触发 Vite Proxy
 *    - Web: http://localhost:5173
 *    - Electron: http://localhost:5172
 *    - Capacitor: http://192.168.x.x:5174 (server.url 指向 Vite)
 *
 * 2. 本地资源加载模式 (需要完整 URL):
 *    - Capacitor iOS 本地 dist: capacitor://localhost
 *    - Capacitor Android 本地 dist: https://localhost
 *    - Electron 生产环境: file:// 或 app://
 *
 * 3. 远程资源加载模式 (使用相对路径):
 *    - Web 生产环境: https://apps.dev2.aquaintelling.com/de-space/
 *    - Capacitor 远程模式: https://apps.dev2.aquaintelling.com/de-space/
 */
function getBaseURL(): string {
  // 1. Vite Dev Server (所有平台的本地开发)
  // import.meta.env.DEV 在运行 vite 时为 true
  if (import.meta.env.DEV) {
    return '/'
  }

  // 2. 生产构建 - 检查运行时环境
  if (typeof window !== 'undefined') {
    const { protocol, hostname } = window.location

    // 本地资源加载模式: 需要完整 URL (无代理服务器)
    const needsFullURL =
      protocol === 'capacitor:' || // iOS 本地 dist
      protocol === 'file:' || // Electron file://
      protocol === 'app:' || // Electron app://
      (protocol === 'https:' && hostname === 'localhost') // Android 本地 dist

    if (needsFullURL) {
      return import.meta.env.VITE_API_BASE_URL
    }
  }

  // 3. 远程资源加载模式: 使用相对路径 (同源或有代理)
  return '/'
}

/**
 * 创建业务 HTTP 实例 (独立的 Axios 实例)
 *
 * 架构说明:
 * - 创建独立的 Axios 实例,不依赖 @dintal/platform/http
 * - 添加业务层拦截器 (Token 注入、错误处理、日志)
 * - @dintal/platform/http 作为基础设施层,供 @dintal/auth 等使用
 * - @dintal/shared/http 作为业务层,供应用代码使用
 *
 * baseURL 动态配置:
 * - Vite Dev: '/' → Vite Proxy (/api, /services, /keycloak, /oauth2)
 * - Capacitor/Electron 本地 dist: 完整 URL (CapacitorHttp 或 Electron 处理跨域)
 * - Web 生产 / Capacitor 远程: '/' (同源,直接请求后端)
 *
 * 302 重定向处理:
 * - Vite Proxy 已配置 /oauth2 代理
 * - 后端返回 302 → /oauth2/authorization/oidc 时,Axios 跟随重定向
 * - 重定向请求仍会被 Vite Proxy 拦截,不会触发 CORS
 */
export const httpInstance: AxiosInstance = axios.create()

// 配置 baseURL 和 timeout
httpInstance.defaults.baseURL = getBaseURL()
httpInstance.defaults.timeout = 60000
httpInstance.defaults.validateStatus = status => status >= 200 && status < 300

// ============ 请求拦截器 ============
httpInstance.interceptors.request.use(
  (config: CustomAxiosRequestConfig) => {
    // 1. 生成请求 ID
    config.requestId = generateRequestId()

    // 2. 添加认证 Token (从内存缓存获取)
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // 3. 添加业务 headers
    // scope: Keycloak realm (从环境变量获取)
    config.headers.scope = import.meta.env.VITE_KEYCLOAK_REALM || 'jhipster'
    // token_type: Bearer
    config.headers.token_type = 'Bearer'

    // 4. 分布式追踪 (后端 detrace): 每请求唯一 32 位 hex, 与 Web 端一致
    config.headers['de-trace-parent'] = uuidCleaned()

    // 5. space-api 特殊处理: 添加 X-USER-ID
    // 兼容完整 URL 和相对路径
    const url = config.url || ''
    if (url.includes('/space-api')) {
      try {
        const authStore = useAuthStore()
        const userId = authStore.user?.sub
        if (userId) {
          config.headers['X-USER-ID'] = userId
        }
      } catch (error) {
        // auth store 未初始化时忽略 (如登录页面、Pinia 未初始化)
        logger.debug('Auth store not available, skipping X-USER-ID injection')
      }
    }

    // 6. 记录请求开始时间 (用于性能监控)
    config._startTime = Date.now()

    // 7. 日志记录
    const requestInfo = {
      method: config.method?.toUpperCase(),
      url: config.url,
      params: config.params,
      data: config.data
    }
    logger.debug(`Request ${config.requestId}`, requestInfo)

    return config
  },
  error => {
    logger.error('Request Error', error)
    return Promise.reject(error)
  }
)

// ============ 响应拦截器 ============
httpInstance.interceptors.response.use(
  response => {
    const config = response.config as CustomAxiosRequestConfig

    // 性能监控
    if (config._startTime) {
      const duration = Date.now() - config._startTime
      const responseInfo = {
        status: response.status,
        data: response.data
      }
      logger.info(`Response ${config.requestId} - ${duration}ms`, responseInfo)
    }

    return response
  },
  async error => {
    const config = error.config as CustomAxiosRequestConfig

    // 401 未授权处理 - 静默刷新 + 重试
    if (error.response?.status === 401) {
      logger.warn(`401 Unauthorized - ${config?.requestId}`)

      // 防止无限重试: 已重试过的请求直接走 fallback
      if (config?._retry) {
        logger.warn('Request already retried after token refresh, falling back to hard reload')
        handleAuthFailure()
        return Promise.reject(error)
      }

      // 标记为已重试
      if (config) {
        config._retry = true
      }

      // 如果正在刷新, 将请求加入等待队列
      if (isRefreshing) {
        logger.info(`Token refresh in progress, queuing request ${config?.requestId}`)
        return new Promise<AxiosResponse>((resolve, reject) => {
          refreshSubscribers.push({ resolve, reject, config })
        })
      }

      // 第一个 401: 发起刷新
      isRefreshing = true
      logger.info('Starting silent token refresh')

      try {
        const refreshSuccess = await silentRefreshToken()

        if (refreshSuccess) {
          logger.info('Token refresh succeeded, retrying original request and queued requests')

          // 1. 重试所有排队的请求
          onRefreshSuccess()

          // 2. 重试当前请求 (重新注入 token)
          const newToken = getToken()
          if (newToken && config) {
            config.headers.Authorization = `Bearer ${newToken}`
          }

          return httpInstance.request(config)
        }

        logger.warn('Token refresh failed, falling back to hard reload')

        // 通知所有排队请求刷新失败
        onRefreshFailure(error)

        // 执行硬刷新 fallback
        handleAuthFailure()
        return Promise.reject(error)
      } catch (refreshError) {
        logger.error('Unexpected error during token refresh', refreshError)

        // 通知所有排队请求刷新失败
        onRefreshFailure(refreshError)

        // 执行硬刷新 fallback
        handleAuthFailure()
        return Promise.reject(error)
      } finally {
        isRefreshing = false
      }
    }

    // 友好错误信息
    if (error.response?.status === 500) {
      error.message = '服务正在升级,请稍后再试'
    }

    // 日志记录
    const errorInfo = {
      status: error.response?.status,
      message: error.message,
      data: error.response?.data
    }
    logger.error(`Error ${config?.requestId}`, errorInfo)

    return Promise.reject(error)
  }
)

export default httpInstance
