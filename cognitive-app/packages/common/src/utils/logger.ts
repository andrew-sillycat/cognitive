/**
 * Logger 日志系统
 *
 * 提供跨平台统一的日志管理,支持自动序列化对象、日志级别过滤、内存存储等功能。
 *
 * @module logger
 *
 * @example
 * ```typescript
 * import { createLogger } from '@dintal/common'
 *
 * const logger = createLogger('MyModule')
 *
 * // 基本使用
 * logger.debug('Debug message')
 * logger.info('Info message')
 * logger.warn('Warning message')
 * logger.error('Error occurred', error)
 *
 * // 自动序列化对象 (Android Studio Logcat 兼容)
 * logger.info('User data:', user)  // 对象会被序列化为 JSON 字符串并输出
 *
 * // 混合参数 (非对象不会重复输出)
 * logger.info('File downloaded:', filename, fileInfo)  // filename 输出 1 次, fileInfo 输出 3 次 (原始消息 + 序列化 + 原始对象)
 *
 * // 查看所有日志 (供调试面板使用)
 * const logs = Logger.getLogs()
 * ```
 */
import { getEnvBoolean } from './env'

/**
 * 日志级别类型
 *
 * @typedef {'debug' | 'info' | 'warn' | 'error'} LogLevel
 */
export type LogLevel = 'debug' | 'info' | 'warn' | 'error'

/**
 * 日志条目接口
 *
 * 内部存储格式,供调试面板读取。
 *
 * @interface LogEntry
 */
export interface LogEntry {
  /** 时间戳 (HH:mm:ss 格式) */
  timestamp: string
  /** 模块名称 */
  module: string
  /** 日志级别 */
  level: LogLevel
  /** 日志消息 */
  message: string
  /** 附加参数 (原始对象) */
  args: any[]
}

/**
 * Logger 配置选项
 *
 * @interface LoggerOptions
 */
export interface LoggerOptions {
  /** 模块名称,用于日志前缀标识 */
  module: string
  /** 是否启用日志 (默认 true,可通过环境变量 VITE_LOG_ENABLED 控制) */
  enabled?: boolean
  /** 最小日志级别 (默认 'debug',可通过环境变量 VITE_LOG_LEVEL 控制) */
  minLevel?: LogLevel
  /**
   * 是否自动序列化对象 (默认 true)
   *
   * **重要**: Android Studio Logcat 不支持对象直接输出,必须序列化
   *
   * @default true
   */
  autoSerializeObjects?: boolean
  /**
   * 序列化字符串最大长度 (默认 4000)
   *
   * 考虑 Android Logcat 单条日志限制 (~4KB),超出部分会被截断
   *
   * @default 4000
   */
  maxObjectSize?: number
}

/**
 * 安全序列化对象为 JSON 字符串
 *
 * 自动处理循环引用、Error 对象、特殊类型,避免 JSON.stringify 抛出异常。
 *
 * @param obj - 要序列化的对象
 * @param indent - 缩进空格数 (默认 2)
 * @returns 序列化后的 JSON 字符串
 *
 * @example
 * ```typescript
 * const obj = { name: 'Alice' }
 * obj.self = obj  // 循环引用
 *
 * const result = safeStringify(obj)
 * // {"name":"Alice","self":"[Circular Reference]"}
 * ```
 */
function safeStringify(obj: any, indent = 2): string {
  const seen = new WeakSet()

  try {
    return JSON.stringify(
      obj,
      (_key, value) => {
        // 处理特殊类型
        if (value instanceof Error) {
          return {
            name: value.name,
            message: value.message,
            stack: value.stack
          }
        }

        // 处理循环引用
        if (typeof value === 'object' && value !== null) {
          if (seen.has(value)) {
            return '[Circular Reference]'
          }
          seen.add(value)
        }

        return value
      },
      indent
    )
  } catch (error) {
    return `[Serialization Error: ${error instanceof Error ? error.message : String(error)}]`
  }
}

/**
 * 截断过长字符串
 *
 * 用于处理超过 Android Logcat 限制的序列化字符串。
 *
 * @param str - 原始字符串
 * @param maxLength - 最大长度 (默认 4000)
 * @returns 截断后的字符串 (如果需要)
 *
 * @example
 * ```typescript
 * const longStr = 'A'.repeat(5000)
 * const result = truncateString(longStr, 4000)
 * // 'AAA... (truncated, total length: 5000 chars)'
 * ```
 */
function truncateString(str: string, maxLength: number): string {
  if (str.length <= maxLength) {
    return str
  }

  const truncateMarker = '\n... (truncated, total length: ' + str.length + ' chars)'
  const availableLength = maxLength - truncateMarker.length

  return str.slice(0, availableLength) + truncateMarker
}

/**
 * 检测是否为普通对象 (排除特殊对象)
 *
 * 用于判断是否需要自动序列化。
 * 排除: 数组、Date、RegExp、Error、Map、Set、WeakMap、WeakSet、已序列化的字符串。
 *
 * @param value - 待检测的值
 * @returns 是否为普通对象
 *
 * @example
 * ```typescript
 * isPlainObject({ a: 1 })       // true
 * isPlainObject([1, 2])         // false
 * isPlainObject(new Date())     // false
 * isPlainObject('{"a":1}')      // false (已序列化)
 * ```
 */
function isPlainObject(value: any): boolean {
  if (!value || typeof value !== 'object') {
    return false
  }

  // 排除特殊对象类型
  if (
    Array.isArray(value) ||
    value instanceof Date ||
    value instanceof RegExp ||
    value instanceof Error ||
    value instanceof Map ||
    value instanceof Set ||
    value instanceof WeakMap ||
    value instanceof WeakSet
  ) {
    return false
  }

  // 排除已经是序列化字符串的情况 (简单检测: 以 { 或 [ 开头)
  if (typeof value === 'string' && (value.trim().startsWith('{') || value.trim().startsWith('['))) {
    return false
  }

  return true
}

/**
 * 全局日志存储 (内部类)
 *
 * 单例模式,用于在内存中存储最近的日志,供调试面板读取。
 * 最多保存 500 条日志,超出部分自动删除最早的日志。
 *
 * @class LogStore
 * @internal
 */
class LogStore {
  private logs: LogEntry[] = []
  private maxSize = 500 // 最多保存 500 条

  addLog(entry: LogEntry) {
    this.logs.push(entry)
    if (this.logs.length > this.maxSize) {
      this.logs.shift() // 删除最早的日志
    }
  }

  getLogs(): LogEntry[] {
    return [...this.logs] // 返回副本
  }

  clearLogs() {
    this.logs = []
  }
}

// 单例
const logStore = new LogStore()

/**
 * Logger 日志类
 *
 * 提供结构化日志输出、自动对象序列化、日志级别过滤等功能。
 *
 * **重要特性**:
 * - 自动序列化对象 (Android Logcat 兼容)
 * - 支持日志级别过滤 (debug/info/warn/error)
 * - 内存存储最近 500 条日志 (供调试面板使用)
 * - 循环引用检测 (避免 JSON.stringify 崩溃)
 * - 日志截断 (避免超出 Android Logcat 限制)
 *
 * @class Logger
 *
 * @example
 * ```typescript
 * const logger = new Logger({ module: 'Auth' })
 *
 * logger.debug('Token validated')
 * logger.info('User logged in:', user)
 * logger.warn('Token expiring soon')
 * logger.error('Login failed:', error)
 *
 * // 查看所有日志
 * const logs = Logger.getLogs()
 * ```
 */
export class Logger {
  private module: string
  private enabled: boolean
  private minLevel: LogLevel
  private autoSerializeObjects: boolean
  private maxObjectSize: number

  /**
   * 创建 Logger 实例
   *
   * @param options - Logger 配置选项
   */
  constructor(options: LoggerOptions) {
    this.module = options.module
    this.enabled = options.enabled ?? true
    this.minLevel = options.minLevel ?? 'debug'
    this.autoSerializeObjects = options.autoSerializeObjects ?? true
    this.maxObjectSize = options.maxObjectSize ?? 4000
  }

  /**
   * 输出 DEBUG 级别日志
   *
   * @param message - 日志消息
   * @param args - 附加参数 (对象会自动序列化)
   */
  debug(message: string, ...args: any[]) {
    this.log('debug', message, ...args)
  }

  /**
   * 输出 INFO 级别日志
   *
   * @param message - 日志消息
   * @param args - 附加参数 (对象会自动序列化)
   */
  info(message: string, ...args: any[]) {
    this.log('info', message, ...args)
  }

  /**
   * 输出 WARN 级别日志
   *
   * @param message - 日志消息
   * @param args - 附加参数 (对象会自动序列化)
   */
  warn(message: string, ...args: any[]) {
    this.log('warn', message, ...args)
  }

  /**
   * 输出 ERROR 级别日志
   *
   * @param message - 日志消息
   * @param args - 附加参数 (Error 对象会自动格式化)
   */
  error(message: string, ...args: any[]) {
    this.log('error', message, ...args)
  }

  private log(level: LogLevel, message: string, ...args: any[]) {
    if (!this.enabled) return
    if (this.getLevelValue(level) < this.getLevelValue(this.minLevel)) return

    const timestamp = new Date().toLocaleTimeString('zh-CN', { hour12: false })
    const prefix = `[${timestamp}] [${this.module}] [${level.toUpperCase()}]`

    // 保存到内存 (保存原始参数)
    logStore.addLog({
      timestamp,
      module: this.module,
      level,
      message,
      args
    })

    // 控制台输出(带颜色)
    const color = this.getColor(level)

    // 自动序列化对象
    if (this.autoSerializeObjects && args.length > 0) {
      // 分离对象和非对象参数
      const serializedObjects: string[] = []
      const plainObjects: any[] = []
      const nonObjectArgs: any[] = []

      args.forEach(arg => {
        if (isPlainObject(arg)) {
          // 序列化对象
          const serialized = safeStringify(arg, 2)
          const truncated = truncateString(serialized, this.maxObjectSize)
          serializedObjects.push(truncated)
          plainObjects.push(arg)
        } else {
          // 基本类型和特殊对象保持不变
          nonObjectArgs.push(arg)
        }
      })

      // 输出格式: 一次性输出所有内容,确保过滤 [prefix] 时能看到完整日志
      // [prefix] message 非对象参数 \n序列化字符串 原始对象
      const serializedPart = serializedObjects.length > 0 ? '\n' + serializedObjects.join('\n') : ''

      console.log(
        `%c${prefix}`,
        `color: ${color}`,
        message,
        ...nonObjectArgs,
        serializedPart,
        ...plainObjects
      )
    } else {
      // 不启用自动序列化,保持原样输出
      console.log(`%c${prefix}`, `color: ${color}`, message, ...args)
    }
  }

  private getLevelValue(level: LogLevel): number {
    const levels = { debug: 0, info: 1, warn: 2, error: 3 }
    return levels[level]
  }

  private getColor(level: LogLevel): string {
    const colors = {
      debug: '#6b7280',
      info: '#3b82f6',
      warn: '#f59e0b',
      error: '#ef4444'
    }
    return colors[level]
  }

  /**
   * 获取所有日志 (静态方法)
   *
   * 供调试面板使用,读取内存中存储的最近 500 条日志。
   *
   * @returns 日志条目数组
   *
   * @example
   * ```typescript
   * const logs = Logger.getLogs()
   * console.log(`Total logs: ${logs.length}`)
   * ```
   */
  static getLogs(): LogEntry[] {
    return logStore.getLogs()
  }

  /**
   * 清空所有日志 (静态方法)
   *
   * 供调试面板使用,清空内存中的日志存储。
   *
   * @example
   * ```typescript
   * Logger.clearLogs()
   * ```
   */
  static clearLogs(): void {
    logStore.clearLogs()
  }
}

/**
 * 创建 Logger 实例 (工厂函数)
 *
 * 推荐使用此函数代替直接 new Logger(),可自动读取环境变量配置。
 *
 * @param module - 模块名称
 * @param options - 可选配置 (覆盖默认值)
 * @returns Logger 实例
 *
 * @example
 * ```typescript
 * // 基本用法
 * const logger = createLogger('Auth')
 *
 * // 自定义配置
 * const customLogger = createLogger('Debug', {
 *   minLevel: 'warn',
 *   autoSerializeObjects: false
 * })
 *
 * // 环境变量配置 (优先级最低)
 * // .env 文件:
 * // VITE_LOG_ENABLED=false
 * // VITE_LOG_LEVEL=warn
 * const envLogger = createLogger('Module')  // 会读取环境变量
 * ```
 */
export function createLogger(
  module: string,
  options?: Partial<Omit<LoggerOptions, 'module'>>
): Logger {
  return new Logger({
    module,
    enabled: options?.enabled ?? getEnvBoolean('VITE_LOG_ENABLED', true),
    minLevel: options?.minLevel ?? ((import.meta.env.VITE_LOG_LEVEL || 'debug') as LogLevel),
    autoSerializeObjects: options?.autoSerializeObjects ?? true,
    maxObjectSize: options?.maxObjectSize ?? 4000
  })
}

// 测试代码 (注释)
/*
const testLogger = createLogger('test')
testLogger.debug('This is debug')
testLogger.info('This is info')
testLogger.warn('This is warning')
testLogger.error('This is error', new Error('Test error'))

console.log('Total logs:', Logger.getLogs().length)
*/
