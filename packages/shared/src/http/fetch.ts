/**
 * 带认证的 Fetch 工具函数
 * 基于 VueUse useFetch,集成认证 Token 和业务 headers
 */

import { getToken, useAuthStore } from '@dintal/auth'
import { createLogger } from '@dintal/common'
import type { BeforeFetchContext, UseFetchOptions, UseFetchReturn } from '@vueuse/core'
import { useFetch } from '@vueuse/core'
import type { AuthFetchOptions, StreamCallbacks, StreamRequestOptions } from './types'

const logger = createLogger('AuthFetch')

/**
 * 创建带认证的 Fetch 请求
 *
 * 自动注入:
 * - Authorization: Bearer <token>
 * - scope: Keycloak realm
 * - token_type: Bearer
 * - X-USER-ID: 用户 UUID (仅 space-api)
 *
 * @param url - 请求 URL
 * @param options - 请求配置
 * @returns UseFetchReturn
 *
 * @example
 * ```typescript
 * import { useAuthFetch } from '@dintal/shared/http/fetch'
 *
 * // GET 请求
 * const { data, error, isFetching } = useAuthFetch('/api/users')
 *
 * // POST 请求
 * const { data, execute } = useAuthFetch('/api/users', {
 *   method: 'POST',
 *   body: JSON.stringify({ name: 'John' })
 * }).json()
 *
 * // 下载文件 (Blob)
 * const { data: blob } = useAuthFetch('/api/files/download').blob()
 * ```
 */
export function useAuthFetch<T = any>(
  url: string,
  options: AuthFetchOptions = {}
): UseFetchReturn<T> {
  const {
    withAuth = true,
    withBusinessHeaders = true,
    withUserId,
    method,
    body,
    headers,
    ...useFetchOptions
  } = options

  // 分离 RequestInit 字段
  const requestInit: RequestInit = {
    method,
    body,
    headers
  }

  // 使用 beforeFetch 钩子添加认证 headers
  const finalOptions: UseFetchOptions = {
    ...useFetchOptions,
    immediate: useFetchOptions.immediate ?? false, // 默认不立即执行
    timeout: useFetchOptions.timeout ?? 60000, // 60s 超时
    beforeFetch({ options: reqOptions, url: reqUrl }: BeforeFetchContext) {
      // 1. 添加认证 Token
      if (withAuth) {
        const token = getToken()
        if (token) {
          reqOptions.headers = {
            ...reqOptions.headers,
            Authorization: `Bearer ${token}`
          }
          logger.debug('Added Authorization header')
        } else {
          logger.warn('No token available for authenticated request')
        }
      }

      // 2. 添加业务 headers
      if (withBusinessHeaders) {
        reqOptions.headers = {
          ...reqOptions.headers,
          scope: import.meta.env.VITE_KEYCLOAK_REALM || 'jhipster',
          token_type: 'Bearer'
        }
        logger.debug('Added business headers')
      }

      // 3. 添加 X-USER-ID (space-api 特殊处理)
      const shouldAddUserId = withUserId ?? reqUrl.includes('/space-api')
      if (shouldAddUserId) {
        try {
          const authStore = useAuthStore()
          const userId = authStore.user?.sub
          if (userId) {
            reqOptions.headers = {
              ...reqOptions.headers,
              'X-USER-ID': userId
            }
            logger.debug('Added X-USER-ID header', { userId })
          }
        } catch (error) {
          logger.debug('Failed to add X-USER-ID, auth store not available')
        }
      }

      return { options: reqOptions }
    }
  }

  logger.debug('Creating authenticated fetch request', { url, method })

  // 调用 VueUse useFetch (使用第三个重载签名)
  return useFetch<T>(url, requestInit, finalOptions)
}

/**
 * 创建带认证的 Fetch 请求并立即执行
 *
 * @param url - 请求 URL
 * @param options - 请求配置
 * @returns UseFetchReturn
 *
 * @example
 * ```typescript
 * import { useAuthFetchImmediate } from '@dintal/shared/http/fetch'
 *
 * // 立即发起请求
 * const { data, error, isFetching } = useAuthFetchImmediate('/api/users')
 *
 * // 响应式数据
 * watch(data, (newData) => {
 *   console.log('Data updated:', newData)
 * })
 * ```
 */
export function useAuthFetchImmediate<T = any>(
  url: string,
  options: AuthFetchOptions = {}
): UseFetchReturn<T> {
  return useAuthFetch<T>(url, { ...options, immediate: true })
}

/**
 * 执行一次性的带认证 Fetch 请求 (Promise 形式)
 *
 * 适用于非响应式场景,例如事件处理器、按钮点击等
 *
 * @param url - 请求 URL
 * @param options - 请求配置
 * @returns Promise<T>
 *
 * @example
 * ```typescript
 * import { authFetch } from '@dintal/shared/http/fetch'
 *
 * // 在事件处理器中使用
 * async function handleDownload() {
 *   try {
 *     const blob = await authFetch<Blob>('/api/files/download', {
 *       method: 'GET'
 *     })
 *     // 处理 blob...
 *   } catch (error) {
 *     console.error('Download Failed:', error)
 *   }
 * }
 * ```
 */
export async function authFetch<T = any>(url: string, options: AuthFetchOptions = {}): Promise<T> {
  const { execute, data, error } = useAuthFetch<T>(url, {
    ...options,
    immediate: false
  })

  await execute()

  if (error.value) {
    logger.error('Fetch request failed', { url, error: error.value })
    throw new Error(error.value)
  }

  return data.value as T
}

/**
 * 创建带认证的流式请求 (Server-Sent Events / Stream)
 *
 * 适用于大模型流式输出、实时数据推送等场景
 *
 * @param url - 请求 URL
 * @param callbacks - 流式回调函数
 * @param options - 请求配置
 * @returns AbortController (用于取消请求)
 *
 * @example
 * ```typescript
 * import { useAuthFetchStream } from '@dintal/shared/http'
 *
 * // 大模型流式输出
 * const controller = useAuthFetchStream(
 *   '/api/chat/stream',
 *   {
 *     onStart: () => {
 *       console.log('Stream started')
 *     },
 *     onChunk: (chunk) => {
 *       // 实时接收数据块
 *       output.value += chunk
 *     },
 *     onEnd: () => {
 *       console.log('Stream ended')
 *     },
 *     onError: (error) => {
 *       console.error('Stream error:', error)
 *     }
 *   },
 *   {
 *     method: 'POST',
 *     body: JSON.stringify({ message: 'Hello' })
 *   }
 * )
 *
 * // 取消流式请求
 * controller.abort()
 * ```
 */
export function useAuthFetchStream(
  url: string,
  callbacks: StreamCallbacks = {},
  options: StreamRequestOptions = {}
): AbortController {
  const { onChunk, onStart, onEnd, onError } = callbacks
  const controller = new AbortController()

  // 构建请求头
  const headers: Record<string, string> = {}

  // 1. 添加认证 Token
  if (options.withAuth !== false) {
    const token = getToken()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
  }

  // 2. 添加业务 headers
  if (options.withBusinessHeaders !== false) {
    headers.scope = import.meta.env.VITE_KEYCLOAK_REALM || 'jhipster'
    headers.token_type = 'Bearer'
  }

  // 3. 添加 X-USER-ID (space-api 特殊处理)
  const shouldAddUserId = options.withUserId ?? url.includes('/space-api')
  if (shouldAddUserId) {
    try {
      const authStore = useAuthStore()
      const userId = authStore.user?.sub
      if (userId) {
        headers['X-USER-ID'] = userId
      }
    } catch (error) {
      logger.debug('Failed to add X-USER-ID, auth store not available')
    }
  }

  // 4. 合并自定义 headers
  const finalHeaders = {
    ...headers,
    'Content-Type': 'application/json',
    Accept: 'text/event-stream' // SSE
  }

  // 发起流式请求
  ;(async () => {
    try {
      onStart?.()

      const response = await fetch(url, {
        method: options.method || 'POST',
        headers: finalHeaders,
        body: options.body as BodyInit,
        signal: controller.signal
      })

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      // 读取流
      const reader = response.body?.getReader()
      if (!reader) {
        throw new Error('Response body is not readable')
      }

      const decoder = new TextDecoder()
      let buffer = '' // 累积未完成的数据

      // 逐块读取数据
      while (true) {
        const { done, value } = await reader.read()

        if (done) {
          onEnd?.()
          break
        }

        // 解码数据块
        const chunk = decoder.decode(value, { stream: true })

        // 累积到 buffer
        buffer += chunk

        // 处理 SSE 格式 (data: xxx\n\n)
        // SSE 事件以 \n\n 结尾,所以我们只处理完整的事件
        const events = buffer.split('\n\n')

        // 最后一个可能是未完成的事件,保留在 buffer 中
        buffer = events.pop() || ''

        // 处理完整的事件
        for (const event of events) {
          const lines = event.split('\n')
          for (const line of lines) {
            if (line.startsWith('data: ')) {
              const data = line.slice(6) // 移除 "data: " 前缀
              if (data === '[DONE]') {
                // OpenAI 风格的结束标记
                onEnd?.()
                return
              }
              onChunk?.(data)
            } else if (line.trim()) {
              // 非 SSE 格式,直接传递原始数据
              onChunk?.(line)
            }
          }
        }
      }
    } catch (error) {
      if (error instanceof Error && error.name === 'AbortError') {
        logger.info('Stream request aborted')
      } else {
        logger.error('Stream request failed', error)
        onError?.(error as Error)
      }
    }
  })()

  return controller
}
