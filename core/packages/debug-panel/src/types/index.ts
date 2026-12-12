import type { PlatformInfo } from '@dintal/platform'

/**
 * 调试面板配置选项
 */
export interface DebugPanelOptions {
  /**
   * UI 适配器类型
   * - 'naive-ui': Desktop 和 Web PC (Naive UI)
   * - 'vant': Mobile 和 Web Mobile (Vant)
   */
  adapter?: 'naive-ui' | 'vant'
}

/**
 * 环境变量信息
 */
export interface EnvInfo {
  [key: string]: string | number | boolean | undefined
}

/**
 * 浏览器信息
 */
export interface BrowserInfo {
  name: string
  version: string
  engine?: string
}

/**
 * 设备信息
 */
export interface DeviceInfo {
  userAgent: string
  screenSize: string
  viewportSize: string
  devicePixelRatio: number
  language: string
  timezone: string
  statusBarHeight?: number
  safeArea?: {
    top: number
    right: number
    bottom: number
    left: number
  }
}

/**
 * 运行时信息
 */
export interface RuntimeInfo {
  platform: PlatformInfo
  device: DeviceInfo
  browser: BrowserInfo
}

/**
 * 构建信息
 */
export interface BuildInfo {
  version: string
  buildEnv: string
  buildTarget: string
}

/**
 * 调试信息集合
 */
export interface DebugInfo {
  env: EnvInfo
  runtime: RuntimeInfo
  build: BuildInfo
}

/**
 * 位置坐标
 */
export interface Position {
  x: number
  y: number
}
