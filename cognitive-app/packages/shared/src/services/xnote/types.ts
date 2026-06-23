/**
 * X Note 录音笔类型定义
 * 基于官方协议文档: docs/analysis/recordpen-protocol.md
 */

import { t } from '@dintal/i18n'
import type {
  ChargingStatus,
  DeviceMode,
  RecordingStatus,
  RecordingType,
  SegmentDuration,
  SwitchState,
  USBStatus,
  VoiceControlAction
} from './constants'

// ==================== 设备相关 ====================

/**
 * BLE 设备信息
 */
export interface BleDevice {
  /** 设备 ID (Android=MAC地址, iOS=UUID) */
  deviceId: string
  /** 设备名称 */
  name: string
  /** 服务 UUID 列表 */
  uuids: string[]
}

/**
 * 设备完整信息 (CMD 0x05 响应, 51字节)
 */
export interface DeviceInfo {
  /** 总存储空间 (KB) */
  totalSpace: number
  /** 可用存储空间 (KB) */
  freeSpace: number
  /** 充电状态 */
  chargingStatus: ChargingStatus
  /** 电池电量 (0-100) */
  battery: number
  /** 录音状态 */
  recordingStatus: RecordingStatus
  /** 版本信息 (例: "1.0.0") */
  version: string
  /** USB支持 */
  usbSupport: SwitchState
  /** 当前模式 */
  mode: DeviceMode
  /** 指示灯状态 */
  indicatorLight: SwitchState
  /** 设备型号 (20字节字符串) */
  model: string
  /** 省电关机时长 (分钟, 0-10) */
  powerSaveTimeout: number
  /** 降噪等级 (0-16, 0表示关闭) */
  noiseReduction: number
  /** 声控录音 */
  voiceControl: SwitchState
  /** 分段录音时长 */
  segmentDuration: SegmentDuration
  /** 屏幕背光状态 */
  screenAlwaysOn: SwitchState
  /** USB状态 */
  usbStatus: USBStatus
}

/**
 * 设备序列号信息 (CMD 0x01 响应)
 */
export interface SerialInfo {
  /** 序列号字符串 */
  serial: string
}

/**
 * 设备状态变化通知 (CMD 0x0F 推送, 20字节)
 */
export interface DeviceStatusChangeNotification {
  /** 充电状态 */
  chargingStatus: ChargingStatus
  /** 当前电量 */
  battery: number
  /** USB支持 */
  usbSupport: SwitchState
  /** 当前模式 */
  mode: DeviceMode
  /** 省电关机时长 */
  powerSaveTimeout: number
  /** 降噪等级 */
  noiseReduction: number
  /** 声控开关 */
  voiceControl: SwitchState
  /** 指示灯状态 */
  indicatorLight: SwitchState
  /** 录音分段时间 */
  segmentDuration: SegmentDuration
  /** 屏幕背光状态 */
  screenAlwaysOn: SwitchState
  /** USB状态 */
  usbStatus: USBStatus
}

// ==================== 绑定相关 ====================

/**
 * 绑定状态 (CMD 0x02 响应)
 */
export interface BindStatus {
  /** 是否已绑定 */
  isBound: boolean
  /** 绑定码 (手机号/用户唯一识别码, 未绑定时为空) */
  bindCode: string
}

/**
 * 绑定请求参数
 */
export interface BindRequest {
  /** 绑定码 (16字节: 手机号/用户唯一识别码) */
  bindCode: string
}

/**
 * 解绑请求参数
 */
export interface UnbindRequest {
  /** 是否删除设备上的录音文件 */
  deleteFiles: boolean
}

// ==================== 录音相关 ====================

/**
 * 录音开始通知 (CMD 0x06 响应/推送, 16字节)
 */
export interface RecordingStartNotification {
  /** 是否成功 */
  success: boolean
  /** 文件名 (时间戳格式: YYYYMMDDHHmmss) */
  fileName: string
  /** 录音类型 */
  recordingType: RecordingType
}

/**
 * 录音停止通知 (CMD 0x07 响应/推送, 21字节)
 */
export interface RecordingStopNotification {
  /** 是否成功 */
  success: boolean
  /** 文件名 (时间戳格式) */
  fileName: string
  /** 文件大小 (字节) */
  fileSize: number
  /** 录音类型 */
  recordingType: RecordingType
  /** 是否需要同步 */
  needSync: boolean
}

/**
 * 录音暂停通知 (CMD 0x08 响应, 15字节)
 */
export interface RecordingPauseNotification {
  /** 是否成功 */
  success: boolean
  /** 文件名 (时间戳格式) */
  fileName: string
  /** 录音类型 */
  recordingType: RecordingType
}

/**
 * 录音恢复通知 (CMD 0x09 响应, 15字节)
 */
export interface RecordingResumeNotification {
  /** 是否成功 */
  success: boolean
  /** 文件名 (时间戳格式) */
  fileName: string
  /** 录音类型 */
  recordingType: RecordingType
}

/**
 * 录音信息响应 (CMD 0x15 响应, 20字节)
 */
export interface RecordingInfoResponse {
  /** 录音状态 */
  status: RecordingStatus
  /** 当前录音文件名 (录音中/暂停时有效) */
  fileName: string
  /** 当前录制文件大小 (字节) */
  fileSize: number
  /** 录音类型 */
  recordingType: RecordingType
}

/**
 * 声控状态通知 (CMD 0x19 推送, 5字节)
 */
export interface VoiceControlStatusNotification {
  /** 声控动作 (暂停/开启) */
  action: VoiceControlAction
  /** 当前录制文件大小 (字节) */
  fileSize: number
}

// ==================== 文件相关 ====================

/**
 * 录音文件信息 (CMD 0x0A 响应单条, 20字节)
 */
export interface RecordFile {
	/** 文件状态 (0x00=success, 0x01=fail, 0x02=列表结束) */
	status?: number
	/** 文件名 (时间戳格式: YYYYMMDDHHmmss) */
	name: string
	/** 时间戳字符串 */
	timestamp: string
	/** 格式化时间 (YYYY-MM-DD HH:mm:ss) */
	formattedTime: string
	/** 文件大小 (字节) */
	size: number
	/** 文件大小 (KB, 格式化字符串) */
	sizeKB?: string
	/** 录音类型 */
	recordingType?: RecordingType
}

/**
 * 文件下载请求参数
 */
export interface DownloadRequest {
  /** 文件名 (时间戳格式) */
  fileName: string
  /** 断点续传起始位置 (字节偏移量) */
  seekOffset?: number
}

/**
 * 文件下载进度信息
 */
export interface DownloadProgress {
  /** 文件名 */
  fileName: string
  /** 已接收字节数 */
  received: number
  /** 文件总大小 */
  total: number
  /** 进度百分比 (0-100) */
  percentage: number
}

// ==================== 数值范围类型 ====================

/**
 * 降噪等级 (0-16)
 * - 0: 关闭降噪
 * - 1-16: 降噪强度,数值越大降噪越强
 */
export type NoiseReductionLevel = number // 运行时由协议层验证 0-16 范围

// ==================== 错误类型 ====================

/**
 * X Note 错误类型
 */
export enum XNoteErrorType {
  /** BLE 未初始化 */
  BLE_NOT_INITIALIZED = 'BLE_NOT_INITIALIZED',
  /** BLE 未启用 (iOS) */
  BLE_NOT_ENABLED_IOS = 'BLE_NOT_ENABLED_IOS',
  /** BLE 未启用 (Web) */
  BLE_NOT_ENABLED_WEB = 'BLE_NOT_ENABLED_WEB',
  /** 设备未连接 */
  DEVICE_NOT_CONNECTED = 'DEVICE_NOT_CONNECTED',
  /** 设备已被他人绑定 */
  DEVICE_ALREADY_BOUND = 'DEVICE_ALREADY_BOUND',
  /** 绑定失败 */
  BIND_FAILED = 'BIND_FAILED',
  /** 绑定超时 */
  BIND_TIMEOUT = 'BIND_TIMEOUT',
  /** 命令执行失败 */
  COMMAND_FAILED = 'COMMAND_FAILED',
  /** 数据包无效 */
  INVALID_PACKET = 'INVALID_PACKET',
  /** CRC 校验失败 */
  CRC_MISMATCH = 'CRC_MISMATCH',
  /** 文件不存在 */
  FILE_NOT_FOUND = 'FILE_NOT_FOUND',
  /** 下载失败 */
  DOWNLOAD_FAILED = 'DOWNLOAD_FAILED',
  /** 删除失败 */
  DELETE_FAILED = 'DELETE_FAILED',
  /** 格式化失败 */
  FORMAT_FAILED = 'FORMAT_FAILED',
  /** 恢复出厂设置失败 */
  FACTORY_RESET_FAILED = 'FACTORY_RESET_FAILED',
  /** 参数无效 */
  INVALID_PARAMETER = 'INVALID_PARAMETER',
  /** 快速重连失败 */
  QUICK_RECONNECT_FAILED = 'QUICK_RECONNECT_FAILED',
  /** 未知错误 */
  UNKNOWN_ERROR = 'UNKNOWN_ERROR'
}

/**
 * X Note 错误类
 * 同时保留自定义消息和 i18n 本地化消息
 */
export class XNoteError extends Error {
  /** i18n 本地化的标准错误消息 */
  public readonly localizedMessage: string

  constructor(
    public type: XNoteErrorType,
    message?: string,
    public originalError?: unknown
  ) {
    super(message || '')
    this.name = 'XNoteError'
    // localizedMessage 始终从 i18n 获取
    this.localizedMessage = t(`xnote.error.${type}`)
  }
}
