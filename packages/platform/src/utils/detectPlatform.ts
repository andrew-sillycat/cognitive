/**
 * 构建目标类型
 * 由环境变量 VITE_BUILD_TARGET 在编译时指定
 *
 * - `desktop`: Electron 桌面应用
 * - `mobile`: Capacitor 移动应用
 * - `web-pc`: Web PC 版本
 * - `web-mobile`: Web 移动版本
 */
export type BuildTarget = 'desktop' | 'mobile' | 'web-pc' | 'web-mobile'

/**
 * 运行时平台类型
 * 在运行时自动检测当前环境
 *
 * - `web`: 浏览器环境
 * - `ios`: iOS 原生环境 (Capacitor)
 * - `android`: Android 原生环境 (Capacitor)
 * - `darwin`: macOS 桌面环境 (Electron)
 * - `win32`: Windows 桌面环境 (Electron)
 * - `linux`: Linux 桌面环境 (Electron)
 */
export type Runtime = 'web' | 'ios' | 'android' | 'darwin' | 'win32' | 'linux'

/**
 * 平台信息接口
 * 包含构建目标、运行时环境和派生属性
 */
export interface PlatformInfo {
  /** 构建目标 (编译时指定) */
  buildTarget: BuildTarget
  /** 运行时平台 (运行时检测) */
  runtime: Runtime
  /** 是否为原生环境 (Electron/Capacitor) */
  isNative: boolean
  /** 是否为移动端 (mobile/web-mobile) */
  isMobile: boolean
  /** 是否为桌面端 (desktop) */
  isDesktop: boolean
  /** 是否为 Web 环境 (非原生) */
  isWeb: boolean
}

/**
 * 检测当前平台信息
 *
 * 检测逻辑:
 * 1. 从环境变量获取构建目标 (VITE_BUILD_TARGET)
 * 2. 检测 Electron (window.electronAPI)
 * 3. 检测 Capacitor (window.Capacitor)
 * 4. 降级到 Web
 *
 * @returns 平台信息对象
 *
 * @example
 * ```typescript
 * const platform = detectPlatform()
 * console.log(platform.buildTarget)  // 'mobile'
 * console.log(platform.runtime)      // 'android'
 * console.log(platform.isNative)     // true
 * ```
 */
export function detectPlatform(): PlatformInfo {
  // 1. 构建目标(编译时从环境变量获取)
  const buildTarget = (import.meta.env.VITE_BUILD_TARGET || 'web-pc') as BuildTarget

  // 2. 运行环境(运行时检测)
  let runtime: Runtime = 'web'

  // Electron 环境
  if (typeof window !== 'undefined' && (window as any).electronAPI) {
    // Electron 会在 preload 中注入 electronAPI
    const electronAPI = (window as any).electronAPI
    if (electronAPI.platform) {
      runtime = electronAPI.platform // 'darwin' | 'win32' | 'linux'
    }
  }
  // Capacitor 原生环境（使用 window.Capacitor 避免静态导入）
  else if (typeof window !== 'undefined' && (window as any).Capacitor) {
    const Capacitor = (window as any).Capacitor
    if (Capacitor.isNativePlatform && Capacitor.isNativePlatform()) {
      runtime = Capacitor.getPlatform() as 'ios' | 'android'
    }
  }
  // Web 环境(降级)
  else {
    runtime = 'web'
  }

  // 3. 计算派生属性
  const isNative = ['ios', 'android', 'darwin', 'win32', 'linux'].includes(runtime)
  const isMobile = buildTarget === 'mobile' || buildTarget === 'web-mobile'
  const isDesktop = buildTarget === 'desktop'
  const isWeb = !isNative

  return {
    buildTarget,
    runtime,
    isNative,
    isMobile,
    isDesktop,
    isWeb
  }
}

// 单例缓存(避免重复检测)
let cachedPlatformInfo: PlatformInfo | null = null

/**
 * 获取平台信息 (单例缓存版本)
 *
 * 该函数会缓存 detectPlatform() 的结果,避免重复检测。
 * 推荐在业务代码中使用此函数而不是 detectPlatform()。
 *
 * @returns 缓存的平台信息对象
 *
 * @example
 * ```typescript
 * import { getPlatformInfo } from '@dintal/platform'
 *
 * const info = getPlatformInfo()
 *
 * if (info.isNative) {
 *   console.log('原生环境:', info.runtime)
 * }
 *
 * if (info.isMobile) {
 *   console.log('移动端适配')
 * }
 * ```
 */
export function getPlatformInfo(): PlatformInfo {
  if (!cachedPlatformInfo) {
    cachedPlatformInfo = detectPlatform()
  }
  return cachedPlatformInfo
}

/**
 * 适配器平台类型(三分类)
 * 用于适配器工厂函数选择实现
 */
export type AdapterPlatform = 'electron' | 'capacitor' | 'web'

/**
 * 将运行时类型映射为适配器平台类型
 * @param runtime 运行时类型
 * @returns 适配器平台类型
 * @internal
 */
function runtimeToAdapterPlatform(runtime: Runtime): AdapterPlatform {
  switch (runtime) {
    case 'darwin':
    case 'win32':
    case 'linux':
      return 'electron'

    case 'ios':
    case 'android':
      return 'capacitor'

    case 'web':
    default:
      return 'web'
  }
}

/**
 * 获取适配器平台类型
 * 用于适配器工厂函数选择平台实现
 *
 * @returns 'electron' | 'capacitor' | 'web'
 * @example
 * ```ts
 * const platform = getAdapterPlatform()
 * switch (platform) {
 *   case 'electron': return new ElectronAdapter()
 *   case 'capacitor': return new CapacitorAdapter()
 *   case 'web': return new WebAdapter()
 * }
 * ```
 */
export function getAdapterPlatform(): AdapterPlatform {
  const { runtime } = getPlatformInfo()
  return runtimeToAdapterPlatform(runtime)
}
