import type { ComputedRef, Ref } from 'vue'
import { computed, ref } from 'vue'

/**
 * 分页模式
 * - 'offset-limit': offset/limit 模式 (后端常用)
 * - 'page-size': page/pageSize 模式 (前端常用)
 */
export type PaginationMode = 'offset-limit' | 'page-size'

/**
 * 分页参数接口
 */
export interface PaginationOptions {
  /** 分页模式,默认 'offset-limit' */
  mode?: PaginationMode
  /** 初始每页数量 (offset-limit 模式) */
  initialLimit?: number
  /** 初始偏移量 (offset-limit 模式) */
  initialOffset?: number
  /** 初始页码 (page-size 模式),默认 1 */
  initialPage?: number
  /** 初始每页大小 (page-size 模式) */
  initialPageSize?: number
}

/**
 * 分页返回值接口 (offset-limit 模式)
 */
export interface UsePaginationOffsetReturn {
  /** 分页模式 */
  mode: 'offset-limit'
  /** 当前偏移量 */
  offset: Ref<number>
  /** 每页数量 */
  limit: Ref<number>
  /** 总数 */
  total: Ref<number>
  /** 当前页码(从 1 开始,计算属性) */
  page: ComputedRef<number>
  /** 总页数 */
  totalPages: ComputedRef<number>
  /** 是否为最后一页 */
  isFinal: ComputedRef<boolean>
  /** 是否为第一次加载 */
  isFirstLoad: Ref<boolean>
  /** 设置偏移量 */
  setOffset: (value: number) => void
  /** 设置每页数量 */
  setLimit: (value: number) => void
  /** 设置页码 */
  setPage: (value: number) => void
  /** 设置总数 */
  setTotal: (value: number) => void
  /** 上一页 */
  prev: () => void
  /** 下一页 */
  next: () => void
  /** 重置分页 */
  reset: () => void
}

/**
 * 分页返回值接口 (page-size 模式)
 */
export interface UsePaginationPageReturn {
  /** 分页模式 */
  mode: 'page-size'
  /** 当前页码(从 1 开始) */
  page: Ref<number>
  /** 每页大小 */
  pageSize: Ref<number>
  /** 总数 */
  total: Ref<number>
  /** 总页数 */
  totalPages: ComputedRef<number>
  /** 是否为最后一页 */
  isFinal: ComputedRef<boolean>
  /** 是否为第一次加载 */
  isFirstLoad: Ref<boolean>
  /** 当前偏移量(计算属性,便于对接 offset-limit API) */
  offset: ComputedRef<number>
  /** limit 别名(等同于 pageSize,便于对接 offset-limit API) */
  limit: ComputedRef<number>
  /** 设置页码 */
  setPage: (value: number) => void
  /** 设置每页大小 */
  setPageSize: (value: number) => void
  /** 设置总数 */
  setTotal: (value: number) => void
  /** 上一页 */
  prev: () => void
  /** 下一页 */
  next: () => void
  /** 重置分页 */
  reset: () => void
}

/**
 * 分页返回值联合类型
 */
export type UsePaginationReturn = UsePaginationOffsetReturn | UsePaginationPageReturn

/**
 * 分页管理 Hook
 *
 * 支持两种分页模式:
 * 1. offset-limit 模式 (后端常用): { offset: 0, limit: 10 }
 * 2. page-size 模式 (前端常用): { page: 1, pageSize: 10 }
 *
 * @param options - 分页配置选项
 * @param options.mode - 分页模式,默认 'offset-limit'
 * @returns 分页状态和操作方法
 *
 * @example
 * // offset-limit 模式
 * ```ts
 * const { offset, limit, total, page, setTotal, next } = usePagination({
 *   mode: 'offset-limit',
 *   initialLimit: 20
 * })
 *
 * const fetchData = async () => {
 *   const res = await api.getList({ offset: offset.value, limit: limit.value })
 *   setTotal(res.total)
 * }
 * ```
 *
 * @example
 * // page-size 模式
 * ```ts
 * const { page, pageSize, total, setTotal, next } = usePagination({
 *   mode: 'page-size',
 *   initialPageSize: 20
 * })
 *
 * const fetchData = async () => {
 *   const res = await api.getList({ page: page.value, pageSize: pageSize.value })
 *   setTotal(res.total)
 * }
 *
 * // page-size 模式也可以访问 offset/limit (计算属性)
 * console.log(offset.value, limit.value) // 自动计算
 * ```
 */
export function usePagination(options: PaginationOptions = {}): UsePaginationReturn {
  const { mode = 'offset-limit' } = options

  if (mode === 'offset-limit') {
    return usePaginationOffset(options)
  } else {
    return usePaginationPage(options)
  }
}

/**
 * offset-limit 模式分页
 */
function usePaginationOffset(options: PaginationOptions): UsePaginationOffsetReturn {
  const { initialLimit = 10, initialOffset = 0 } = options

  const isFirstLoad = ref(true)
  const offset = ref(initialOffset)
  const limit = ref(initialLimit)
  const total = ref(0)

  // 计算当前页码(从 1 开始)
  const page = computed({
    get() {
      return Math.floor(offset.value / limit.value) + 1
    },
    set(val) {
      offset.value = Math.floor(val - 1) * limit.value
    }
  })

  // 总页数
  const totalPages = computed(() => {
    return Math.ceil(total.value / limit.value)
  })

  // 是否为最后一页
  const isFinal = computed(() => {
    if (isFirstLoad.value) return false
    if (total.value <= offset.value + limit.value) return true
    return false
  })

  const setOffset = (value: number) => {
    offset.value = value
  }

  const setLimit = (value: number) => {
    limit.value = value
  }

  const setPage = (value: number) => {
    page.value = value
  }

  const setTotal = (value: number) => {
    total.value = value
    isFirstLoad.value = false
  }

  const prev = () => {
    if (page.value === 1) return
    page.value = page.value - 1
  }

  const next = () => {
    if (total.value === 0 || total.value <= offset.value + limit.value) return
    page.value = page.value + 1
  }

  const reset = () => {
    offset.value = initialOffset
    total.value = 0
    limit.value = initialLimit
    isFirstLoad.value = true
  }

  return {
    mode: 'offset-limit' as const,
    offset,
    limit,
    total,
    page,
    totalPages,
    isFinal,
    isFirstLoad,
    setOffset,
    setLimit,
    setPage,
    setTotal,
    prev,
    next,
    reset
  }
}

/**
 * page-size 模式分页
 */
function usePaginationPage(options: PaginationOptions): UsePaginationPageReturn {
  const { initialPage = 1, initialPageSize = 10 } = options

  const isFirstLoad = ref(true)
  const page = ref(initialPage)
  const pageSize = ref(initialPageSize)
  const total = ref(0)

  // 计算偏移量 (便于对接 offset-limit API)
  const offset = computed(() => {
    return (page.value - 1) * pageSize.value
  })

  // limit 别名 (便于对接 offset-limit API)
  const limit = computed(() => {
    return pageSize.value
  })

  // 总页数
  const totalPages = computed(() => {
    return Math.ceil(total.value / pageSize.value)
  })

  // 是否为最后一页
  const isFinal = computed(() => {
    if (isFirstLoad.value) return false
    return page.value >= totalPages.value
  })

  const setPage = (value: number) => {
    page.value = value
  }

  const setPageSize = (value: number) => {
    pageSize.value = value
  }

  const setTotal = (value: number) => {
    total.value = value
    isFirstLoad.value = false
  }

  const prev = () => {
    if (page.value === 1) return
    page.value = page.value - 1
  }

  const next = () => {
    if (page.value >= totalPages.value) return
    page.value = page.value + 1
  }

  const reset = () => {
    page.value = initialPage
    pageSize.value = initialPageSize
    total.value = 0
    isFirstLoad.value = true
  }

  return {
    mode: 'page-size' as const,
    page,
    pageSize,
    total,
    totalPages,
    isFinal,
    isFirstLoad,
    offset,
    limit,
    setPage,
    setPageSize,
    setTotal,
    prev,
    next,
    reset
  }
}
