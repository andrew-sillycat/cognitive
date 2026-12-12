/**
 * Pinia Plugin - Async Persistedstate
 *
 * 支持异步 storage 的 Pinia 持久化插件,兼容 pinia-plugin-persistedstate 的 API 设计
 *
 * 特性:
 * - ✅ 支持异步 storage (IndexedDB/Capacitor Preferences/Electron Store)
 * - ✅ 兼容 pinia-plugin-persistedstate 的配置格式
 * - ✅ 支持 pick/omit 选择性持久化
 * - ✅ 支持自定义 serializer
 * - ✅ 支持 beforeHydrate/afterHydrate 钩子
 * - ✅ 可与 pinia-plugin-persistedstate 共存
 *
 * @example
 * ```ts
 * // 1. 全局配置
 * import { createPinia } from 'pinia'
 * import { createPersistedStateAsync } from '@dintal/shared'
 * import { storage } from '@dintal/platform'
 *
 * const pinia = createPinia()
 * pinia.use(createPersistedStateAsync({
 *   storage: {
 *     getItem: async (key) => await storage.getItem(key),
 *     setItem: async (key, value) => await storage.setItem(key, value)
 *   }
 * }))
 *
 * // 2. Store 中使用 (简单模式)
 * export const useStore = defineStore('store', {
 *   state: () => ({ count: 0 }),
 *   asyncPersist: true  // 使用默认配置
 * })
 *
 * // 3. Store 中使用 (自定义配置)
 * export const useStore = defineStore('store', {
 *   state: () => ({ count: 0, temp: '' }),
 *   asyncPersist: {
 *     key: 'my-store',
 *     storage: myCustomStorage,
 *     pick: ['count'],  // 只持久化 count
 *     beforeHydrate: (ctx) => console.log('before'),
 *     afterHydrate: (ctx) => console.log('after')
 *   }
 * })
 * ```
 */

import type { PiniaPluginContext, StateTree, Store } from 'pinia'
import { toRaw, watch } from 'vue'
import { createLogger } from '../utils/logger'

const logger = createLogger('PiniaAsyncPersist')

/**
 * 异步 Storage 接口
 */
export interface AsyncStorageLike {
  /**
   * 异步获取存储项
   * @param key 键名
   * @returns Promise<string | null>
   */
  getItem: (key: string) => Promise<string | null>

  /**
   * 异步设置存储项
   * @param key 键名
   * @param value 值(字符串)
   */
  setItem: (key: string, value: string) => Promise<void>

  /**
   * 异步移除存储项 (可选)
   * @param key 键名
   */
  removeItem?: (key: string) => Promise<void>
}

/**
 * 序列化器接口
 */
export interface Serializer {
  /**
   * 序列化状态为字符串
   * @param state 状态对象
   * @returns 序列化后的字符串
   */
  serialize: (state: StateTree) => string

  /**
   * 反序列化字符串为状态
   * @param data 序列化的字符串
   * @returns 状态对象
   */
  deserialize: (data: string) => StateTree
}

/**
 * 异步持久化配置选项
 */
export interface AsyncPersistenceOptions<State extends StateTree = StateTree> {
  /**
   * 存储 key,默认为 Store ID
   */
  key?: string

  /**
   * 异步 Storage 实例
   */
  storage?: AsyncStorageLike

  /**
   * 序列化器,默认使用 JSON
   */
  serializer?: Serializer

  /**
   * 选择需要持久化的路径 (支持点号路径)
   * @example ['user', 'settings.theme']
   */
  pick?: Array<keyof State | string>

  /**
   * 排除不需要持久化的路径 (支持点号路径)
   * @example ['temp', 'cache.data']
   */
  omit?: Array<keyof State | string>

  /**
   * Hydrate 前钩子
   */
  beforeHydrate?: (context: PiniaPluginContext) => void

  /**
   * Hydrate 后钩子
   */
  afterHydrate?: (context: PiniaPluginContext) => void

  /**
   * 是否启用调试日志
   */
  debug?: boolean
}

/**
 * 全局配置选项
 */
export interface GlobalAsyncPersistOptions {
  /**
   * 全局默认 Storage
   */
  storage?: AsyncStorageLike

  /**
   * 全局默认 Serializer
   */
  serializer?: Serializer

  /**
   * 全局 key 生成器
   * @param storeKey Store ID
   * @returns 实际存储的 key
   */
  key?: (storeKey: string) => string

  /**
   * 是否自动持久化所有 Store (需要单独配置 asyncPersist: false 退出)
   */
  auto?: boolean

  /**
   * 全局调试开关
   */
  debug?: boolean
}

/**
 * 默认序列化器 (JSON)
 */
const defaultSerializer: Serializer = {
  serialize: (state: StateTree) => JSON.stringify(toRaw(state)),
  deserialize: (data: string) => JSON.parse(data)
}

/**
 * 默认异步 Storage (使用 localStorage 的异步包装)
 */
const defaultAsyncStorage: AsyncStorageLike = {
  getItem: async (key: string) => localStorage.getItem(key),
  setItem: async (key: string, value: string) => localStorage.setItem(key, value),
  removeItem: async (key: string) => localStorage.removeItem(key)
}

/**
 * 根据 pick/omit 配置过滤状态
 */
function filterState<State extends StateTree>(
  state: State,
  pick?: Array<keyof State | string>,
  omit?: Array<keyof State | string>
): Partial<State> {
  if (pick && pick.length > 0) {
    // 只选择指定的字段
    const filtered: any = {}
    for (const key of pick) {
      if (typeof key === 'string' && key.includes('.')) {
        // 支持点号路径 (如 'settings.theme')
        const parts = key.split('.')
        let current: any = state
        let valid = true
        for (const part of parts) {
          if (current && typeof current === 'object' && part in current) {
            current = current[part]
          } else {
            valid = false
            break
          }
        }
        if (valid) {
          // 重建嵌套结构
          let target: any = filtered
          for (let i = 0; i < parts.length - 1; i++) {
            const part = parts[i]
            if (!part) continue
            if (!(part in target)) {
              target[part] = {}
            }
            target = target[part]
          }
          const lastPart = parts[parts.length - 1]
          if (lastPart) {
            target[lastPart] = current
          }
        }
      } else {
        // 简单字段
        if (key in state) {
          filtered[key] = state[key as keyof State]
        }
      }
    }
    return filtered
  }

  if (omit && omit.length > 0) {
    // 排除指定的字段
    const filtered = { ...state }
    for (const key of omit) {
      if (typeof key === 'string' && key.includes('.')) {
        // 支持点号路径
        const parts = key.split('.')
        let current: any = filtered
        for (let i = 0; i < parts.length - 1; i++) {
          const part = parts[i]
          if (!part) continue
          if (current && typeof current === 'object' && part in current) {
            current = current[part]
          } else {
            break
          }
        }
        const lastPart = parts[parts.length - 1]
        if (current && typeof current === 'object' && lastPart) {
          delete current[lastPart]
        }
      } else {
        // 简单字段
        delete filtered[key as keyof State]
      }
    }
    return filtered
  }

  // 没有 pick/omit,返回完整状态
  return state
}

/**
 * 执行异步 Hydrate (从 Storage 恢复状态)
 */
async function hydrateStore<State extends StateTree>(
  store: Store,
  options: AsyncPersistenceOptions<State>,
  context: PiniaPluginContext,
  globalOptions: GlobalAsyncPersistOptions
): Promise<void> {
  const storage = options.storage || globalOptions.storage || defaultAsyncStorage
  const serializer = options.serializer || globalOptions.serializer || defaultSerializer
  const key = options.key || (globalOptions.key ? globalOptions.key(store.$id) : store.$id)
  const debug = options.debug ?? globalOptions.debug ?? false

  try {
    // beforeHydrate 钩子
    if (options.beforeHydrate) {
      options.beforeHydrate(context)
    }

    if (debug) {
      logger.debug(`[${store.$id}] Hydrating from key: ${key}`)
    }

    // 从 Storage 读取
    const raw = await storage.getItem(key)

    if (raw) {
      // 反序列化
      const data = serializer.deserialize(raw)

      // 恢复到 Store
      store.$patch(data)

      if (debug) {
        logger.debug(`[${store.$id}] Hydrated successfully`, data)
      }
    } else if (debug) {
      logger.debug(`[${store.$id}] No data found in storage`)
    }

    // afterHydrate 钩子
    if (options.afterHydrate) {
      options.afterHydrate(context)
    }
  } catch (error) {
    logger.error(`[${store.$id}] Hydrate failed`, error)
  }
}

/**
 * 执行异步 Persist (保存状态到 Storage)
 */
async function persistStore<State extends StateTree>(
  store: Store,
  options: AsyncPersistenceOptions<State>,
  globalOptions: GlobalAsyncPersistOptions
): Promise<void> {
  const storage = options.storage || globalOptions.storage || defaultAsyncStorage
  const serializer = options.serializer || globalOptions.serializer || defaultSerializer
  const key = options.key || (globalOptions.key ? globalOptions.key(store.$id) : store.$id)
  const debug = options.debug ?? globalOptions.debug ?? false

  try {
    // 过滤状态
    const state = filterState(store.$state as State, options.pick, options.omit)

    // 序列化
    const raw = serializer.serialize(state as StateTree)

    if (debug) {
      logger.debug(`[${store.$id}] Persisting to key: ${key}`, state)
    }

    // 保存到 Storage
    await storage.setItem(key, raw)

    if (debug) {
      logger.debug(`[${store.$id}] Persisted successfully`)
    }
  } catch (error) {
    logger.error(`[${store.$id}] Persist failed`, error)
  }
}

/**
 * 创建异步持久化插件
 *
 * @param globalOptions 全局配置选项
 * @returns Pinia 插件函数
 *
 * @example
 * ```ts
 * import { createPersistedStateAsync } from '@dintal/shared'
 * import { storage } from '@dintal/platform'
 *
 * const pinia = createPinia()
 *
 * pinia.use(createPersistedStateAsync({
 *   storage: {
 *     getItem: async (key) => await storage.getItem(key),
 *     setItem: async (key, value) => await storage.setItem(key, value)
 *   },
 *   debug: import.meta.env.DEV
 * }))
 * ```
 */
export function createPersistedStateAsync(globalOptions: GlobalAsyncPersistOptions = {}) {
  return (context: PiniaPluginContext) => {
    const { store, options } = context

    // 优先检查是否已配置 persist (pinia-plugin-persistedstate)
    // 如果已配置 persist,则跳过 asyncPersist (避免冲突)
    const persist = (options as any).persist
    if (persist) {
      return
    }

    // 检查是否配置了 asyncPersist
    const asyncPersist = (options as any).asyncPersist

    if (!asyncPersist) {
      // 如果没有配置 asyncPersist,且没有开启全局 auto,则跳过
      if (!globalOptions.auto) {
        return
      }
    }

    // 如果 asyncPersist === false,显式禁用
    if (asyncPersist === false) {
      return
    }

    // 解析配置 (支持简写 asyncPersist: true)
    const persistOptions: AsyncPersistenceOptions =
      asyncPersist === true ? {} : (asyncPersist as AsyncPersistenceOptions)

    // 1. 立即执行 Hydrate
    hydrateStore(store, persistOptions, context, globalOptions)

    // 2. 监听状态变化,自动 Persist
    // 使用 watch 而不是 store.$subscribe,因为需要支持 pick/omit
    const watchPaths = persistOptions.pick || Object.keys(store.$state)

    watch(
      () => {
        // 只监听需要持久化的字段
        return watchPaths.map(path => {
          if (typeof path === 'string' && path.includes('.')) {
            // 支持点号路径
            const parts = path.split('.')
            let current: any = store.$state
            for (const part of parts) {
              if (current && typeof current === 'object' && part in current) {
                current = current[part]
              } else {
                return undefined
              }
            }
            return current
          }
          return store.$state[path as keyof StateTree]
        })
      },
      () => {
        // 状态变化时,异步保存
        persistStore(store, persistOptions, globalOptions)
      },
      { deep: true }
    )

    // 3. 添加 $persistAsync 方法,允许手动触发持久化
    store.$persistAsync = () => persistStore(store, persistOptions, globalOptions)

    // 4. 添加 $hydrateAsync 方法,允许手动重新加载
    store.$hydrateAsync = () => hydrateStore(store, persistOptions, context, globalOptions)
  }
}

/**
 * 默认导出 (兼容 pinia-plugin-persistedstate 的导入方式)
 *
 * 支持两种导入方式:
 * 1. import piniaPluginPersistedstateAsync from '@dintal/shared' // 默认导出,无配置
 * 2. import { createPersistedStateAsync } from '@dintal/shared' // 命名导出,可传配置
 */
const piniaPluginPersistedstateAsync = createPersistedStateAsync()
export default piniaPluginPersistedstateAsync

/**
 * 扩展 Pinia 类型定义
 */
declare module 'pinia' {
  export interface DefineStoreOptionsBase<S extends StateTree, Store> {
    /**
     * 异步持久化配置
     *
     * @example
     * ```ts
     * // 简单模式
     * asyncPersist: true
     *
     * // 自定义配置
     * asyncPersist: {
     *   key: 'my-store',
     *   storage: myStorage,
     *   pick: ['field1', 'field2']
     * }
     *
     * // 禁用
     * asyncPersist: false
     * ```
     */
    asyncPersist?: boolean | AsyncPersistenceOptions<S>
  }

  export interface PiniaCustomProperties {
    /**
     * 手动触发异步持久化
     */
    $persistAsync: () => Promise<void>

    /**
     * 手动重新加载 (从 Storage 恢复状态)
     */
    $hydrateAsync: () => Promise<void>
  }
}
