/**
 * X Note 录音笔事件总线
 * 基于 VueUse EventBus 实现类型安全的事件系统
 */

import { useEventBus } from '@vueuse/core'
import type {
  DeviceStatusChangeNotification,
  DownloadProgress,
  RecordingPauseNotification,
  RecordingResumeNotification,
  RecordingStartNotification,
  RecordingStopNotification,
  VoiceControlStatusNotification
} from './types'

/**
 * X Note 事件名称常量
 * 使用 xnote: 前缀避免与其他模块事件冲突
 */
export const XNoteEvents = {
  /** 设备断开连接 */
  Disconnect: 'xnote:disconnect',
  /** 录音开始 */
  RecordingStart: 'xnote:recording:start',
  /** 录音停止 */
  RecordingStop: 'xnote:recording:stop',
  /** 录音暂停 */
  RecordingPause: 'xnote:recording:pause',
  /** 录音恢复 */
  RecordingResume: 'xnote:recording:resume',
  /** 设备状态变化 */
  DeviceStatusChange: 'xnote:device:status',
  /** 声控状态变化 */
  VoiceControlStatus: 'xnote:voice:control',
  /** RSSI 信号强度变化 */
  RssiChange: 'xnote:rssi:change',
  /** 实时录音数据 */
  RealtimeData: 'xnote:realtime:data',
  /** 文件下载进度 */
  DownloadProgress: 'xnote:download:progress',
  /** 文件下载完成 */
  DownloadComplete: 'xnote:download:complete',
  /** 文件下载中止 (设备断开) */
  DownloadAborted: 'xnote:download:aborted'
} as const

/**
 * 事件名称类型
 */
export type XNoteEventName = (typeof XNoteEvents)[keyof typeof XNoteEvents]

/**
 * 事件参数类型映射
 * 为每个事件定义对应的载荷类型
 */
export interface XNoteEventPayloads {
  [XNoteEvents.Disconnect]: string
  [XNoteEvents.RecordingStart]: RecordingStartNotification
  [XNoteEvents.RecordingStop]: RecordingStopNotification
  [XNoteEvents.RecordingPause]: RecordingPauseNotification
  [XNoteEvents.RecordingResume]: RecordingResumeNotification
  [XNoteEvents.DeviceStatusChange]: DeviceStatusChangeNotification
  [XNoteEvents.VoiceControlStatus]: VoiceControlStatusNotification
  [XNoteEvents.RssiChange]: { rssi: number; isWeak: boolean }
  [XNoteEvents.RealtimeData]: Uint8Array
  [XNoteEvents.DownloadProgress]: DownloadProgress
  [XNoteEvents.DownloadComplete]: { blob: Blob; fileName: string }
  [XNoteEvents.DownloadAborted]: { fileName: string; reason: string }
}

/**
 * X Note 全局事件总线
 * 提供完整的类型安全支持
 *
 * @example
 * ```typescript
 * // 发送事件
 * xnoteEventBus.emit(XNoteEvents.RecordingStart, notification)
 *
 * // 监听事件
 * const off = xnoteEventBus.on(XNoteEvents.RecordingStart, (notification) => {
 *   console.log('录音开始:', notification)
 * })
 *
 * // 监听一次
 * xnoteEventBus.once(XNoteEvents.RecordingStop, (notification) => {
 *   console.log('录音停止:', notification)
 * })
 *
 * // 移除监听器
 * off()
 *
 * // 移除所有监听器
 * xnoteEventBus.reset()
 * ```
 */
export const xnoteEventBus = {
  /**
   * 发送事件
   * @param event 事件名称
   * @param payload 事件载荷
   */
  emit<K extends keyof XNoteEventPayloads>(event: K, payload: XNoteEventPayloads[K]): void {
    useEventBus<XNoteEventPayloads[K]>(event as string).emit(payload)
  },

  /**
   * 监听事件
   * @param event 事件名称
   * @param handler 事件处理函数
   * @returns 返回移除监听器的函数
   */
  on<K extends keyof XNoteEventPayloads>(
    event: K,
    handler: (payload: XNoteEventPayloads[K]) => void
  ) {
    return useEventBus<XNoteEventPayloads[K]>(event as string).on(handler)
  },

  /**
   * 监听事件(仅触发一次)
   * @param event 事件名称
   * @param handler 事件处理函数
   * @returns 返回移除监听器的函数
   */
  once<K extends keyof XNoteEventPayloads>(
    event: K,
    handler: (payload: XNoteEventPayloads[K]) => void
  ) {
    const off = useEventBus<XNoteEventPayloads[K]>(event as string).on(payload => {
      handler(payload)
      off() // 触发一次后自动移除
    })
    return off
  },

  /**
   * 移除特定事件的所有监听器
   * @param event 事件名称
   */
  off<K extends keyof XNoteEventPayloads>(event: K): void {
    useEventBus<XNoteEventPayloads[K]>(event as string).reset()
  },

  /**
   * 移除所有事件的所有监听器
   */
  reset(): void {
    Object.values(XNoteEvents).forEach(event => {
      useEventBus(event).reset()
    })
  }
}
