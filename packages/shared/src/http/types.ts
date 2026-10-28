import type { UseFetchOptions } from '@vueuse/core'

/**
 * 统一 API 响应格式
 * 参考: de-webs/types/global.d.ts
 */
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

/**
 * 排序枚举
 * 注意: 后端使用大写 (ASC/DESC)
 */
export enum OrderEnum {
  ASC = 'ASC',
  DESC = 'DESC'
}

/**
 * 排序规则
 */
export interface OrderRule {
  name: string
  type: OrderEnum
}

/**
 * 分页请求参数
 * 参考 de-webs 的 ApiRequestOfList,使用更语义化的命名
 *
 * @example
 * // 基础分页
 * const params: PaginationParams = {
 *   offset: 0,
 *   limit: 10,
 *   keywords: '搜索关键词'
 * }
 *
 * // 带额外参数
 * interface UserListParams extends PaginationParams {
 *   role?: string
 *   status?: 'active' | 'inactive'
 * }
 */
export interface PaginationParams {
  /** 偏移量 (从第几条开始,默认 0) */
  offset?: number
  /** 每页条数 (默认 10) */
  limit?: number
  /** 搜索关键词 */
  keywords?: string
  /** 排序规则 */
  orders?: OrderRule[]
}

/**
 * 分页响应数据
 * 参考 de-webs 的 ApiResponseOfList,使用更语义化的命名
 */
export interface PaginationResponse<T = any> {
  /** 结果列表 */
  result: T[]
  /** 总数 */
  total: number
  /** 偏移量 */
  offset: number
  /** 每页条数 */
  limit: number
  /** 页码 */
  page_number: number
  /** 是否可统计 */
  countable: boolean
  /** 排序规则 */
  orders?: OrderRule[]
}

/**
 * useAxios 返回结果的简化类型
 * 用于 API 服务层封装 useAxios
 *
 * - 普通字段: 直接访问 (不需要 .value)
 * - 响应式字段: 保留 Ref (用于组件响应式场景)
 * - 控制方法: 用于请求取消等操作
 */
export interface ApiResult<T> {
  // 普通字段 (已解构 .value)
  /** 响应数据 */
  data: T | undefined
  /** 错误信息 */
  error: unknown | undefined
  /** 完整响应对象 */
  response: any | undefined

  // 响应式字段 (保留 Ref,用于组件)
  /** 是否正在加载 */
  isLoading: import('vue').Ref<boolean>
  /** 是否已完成 */
  isFinished: import('vue').Ref<boolean>
  /** 是否已中止 */
  isAborted: import('vue').Ref<boolean>
  /** 是否已取消 (别名) */
  isCanceled: import('vue').Ref<boolean>

  // 控制方法
  /** 中止请求 */
  abort: (message?: string) => void
  /** 取消请求 (别名) */
  cancel: (message?: string) => void
}

/**
 * 带认证的 Fetch 请求配置
 * 扩展 VueUse UseFetchOptions 和原生 RequestInit,添加业务配置
 */
export interface AuthFetchOptions
  extends Omit<UseFetchOptions, 'beforeFetch'>,
    Pick<RequestInit, 'method' | 'body' | 'headers'> {
  /** 是否添加认证 Token (默认: true) */
  withAuth?: boolean
  /** 是否添加业务 headers (scope, token_type) (默认: true) */
  withBusinessHeaders?: boolean
  /** 是否添加 X-USER-ID header (仅 space-api 需要) (默认: 自动检测 URL) */
  withUserId?: boolean
}

/**
 * 流式请求回调函数类型
 * 用于 Server-Sent Events (SSE) 或流式响应
 */
export interface StreamCallbacks {
  /** 接收到数据块时的回调 */
  onChunk?: (chunk: string) => void
  /** 流开始时的回调 */
  onStart?: () => void
  /** 流结束时的回调 */
  onEnd?: () => void
  /** 发生错误时的回调 */
  onError?: (error: Error) => void
}

/**
 * 流式请求配置
 */
export interface StreamRequestOptions {
  /** HTTP 方法 */
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  /** 请求体 */
  body?: BodyInit | null
  /** 是否添加认证 Token (默认: true) */
  withAuth?: boolean
  /** 是否添加业务 headers (scope, token_type) (默认: true) */
  withBusinessHeaders?: boolean
  /** 是否添加 X-USER-ID header (仅 space-api 需要) (默认: 自动检测 URL) */
  withUserId?: boolean
}
