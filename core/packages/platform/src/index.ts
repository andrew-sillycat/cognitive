// @dintal/platform - Platform abstraction layer

// 引用全局类型声明(window.Capacitor, window.electronAPI)
/// <reference path="./types/global.d.ts" />

// 导出适配器
export * from './adapters'
// 导出类型
export * from './types'

// 导出工具函数
export * from './utils/detectPlatform'
