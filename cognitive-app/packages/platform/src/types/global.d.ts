// Global type declarations for platform-specific APIs
import type { CapacitorGlobal } from '@capacitor/core'

declare global {
  interface Window {
    /**
     * Capacitor 运行时注入(仅在 Capacitor 应用中存在)
     * - Web 环境: undefined
     * - Capacitor Web: 存在但 isNativePlatform() 返回 false
     * - Capacitor iOS/Android: 存在且 isNativePlatform() 返回 true
     * @see https://capacitorjs.com/docs/core-apis/web
     */
    Capacitor?: CapacitorGlobal

    /**
     * Electron preload 注入(仅在 Electron 应用中存在)
     * - Web/Capacitor 环境: undefined
     * - Electron: 存在且包含平台相关 API
     *
     * 基础接口定义通用的 invoke 方法,各平台可扩展额外属性
     * @see apps/desktop/electron-env.d.ts 完整类型定义
     */
    electronAPI?: {
      /**
       * 通用 IPC 调用方法
       * 用于适配器与主进程通信
       */
      invoke: (channel: string, ...args: any[]) => Promise<any>
    }
  }
}
