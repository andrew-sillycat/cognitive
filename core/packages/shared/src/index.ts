/**
 * @dintal/shared - 业务逻辑和共享类型
 *
 * 特性:
 * - 业务 API 封装
 * - HTTP 客户端
 * - 共享类型定义
 * - 业务相关的 Vue 插件
 * - 文件下载工具
 *
 * 注意:
 * - 通用工具函数请使用 @dintal/common (Logger, toAsync, getEnvBoolean 等)
 * - 平台适配器请使用 @dintal/platform (storage, http 等)
 */

// API 服务 - 重新导出所有 API 函数和类型
export * from './api'
// 共享组件
export * from './components'
// HTTP 相关
export * from './http'

// Pinia 插件
export * from './plugins'
export * as ASR from './services/asr'
export * as AppIcon from './services/app-icon'
export * as CloudVoice from './services/cloud-voice'
export * as Conversation from './services/conversation'
export * as SpeakerRecognition from './services/speaker-recognition'
export * as TTS from './services/tts'

// 业务服务 - 使用命名空间导出避免冲突
export * as BluetoothHeadset from './services/bluetooth-headset'
export * as FileOperations from './services/file-operations'
export * as XNote from './services/xnote'
export * as ClawRemote from './services/claw-remote'
// 共享类型定义 (命名空间导出)
export * from './types'
// 工具函数
export * from './utils'
