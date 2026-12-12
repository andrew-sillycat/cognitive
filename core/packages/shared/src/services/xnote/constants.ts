/**
 * X Note 录音笔常量定义
 * 基于官方协议文档: docs/analysis/xnote-protocol.md
 */

// ==================== BLE 服务和特征 UUID ====================
export const BLE_SERVICE = '0000f4f0-0000-1000-8000-00805f9b34fb'
export const CHAR_WRITE = '0000f4f1-0000-1000-8000-00805f9b34fb' // 发送指令
export const CHAR_NOTIFY = '0000f4f2-0000-1000-8000-00805f9b34fb' // 接收响应
export const CHAR_REALTIME = '0000f4f3-0000-1000-8000-00805f9b34fb' // 实时录音流
export const CHAR_OFFLINE = '0000f4f4-0000-1000-8000-00805f9b34fb' // 历史文件流

// 电池服务 (标准 BLE 服务)
export const BATTERY_SERVICE = '0000180f-0000-1000-8000-00805f9b34fb'
export const BATTERY_LEVEL = '00002a19-0000-1000-8000-00805f9b34fb'

// ==================== 命令码枚举 ====================
/**
 * 完整命令码枚举
 * 包含所有 APP→Device 和 Device→APP 的命令
 */
export const CommandEnum = {
  /** 0x01 - 获取序列号 */
  GetSerial: 0x01,
  /** 0x02 - 获取绑定信息 */
  GetBindStatus: 0x02,
  /** 0x03 - 绑定/解绑设备 */
  BindUnbind: 0x03,
  /** 0x04 - 设置时间 (设备无网络,需外部同步) */
  SetTime: 0x04,
  /** 0x05 - 获取设备信息 (51字节完整信息) */
  GetDeviceInfo: 0x05,
  /** 0x06 - 开启录音 (可主动发送/设备推送) */
  RecordingStart: 0x06,
  /** 0x07 - 停止录音 (可主动发送/设备推送) */
  RecordingStop: 0x07,
  /** 0x08 - 暂停录音 */
  RecordingPause: 0x08,
  /** 0x09 - 恢复录音 */
  RecordingResume: 0x09,
  /** 0x0A - 获取文件列表 (全量获取) */
  GetFileList: 0x0a,
  /** 0x0B - 获取文件数据 (下载) */
  GetFileData: 0x0b,
  /** 0x0C - 停止获取文件 */
  StopGetFile: 0x0c,
  /** 0x0D - 删除文件 */
  DeleteFile: 0x0d,
  /** 0x0F - 设备状态变化通知 (设备主动推送) */
  DeviceStatusChange: 0x0f,
  /** 0x10 - 格式化设备 */
  FormatDevice: 0x10,
  /** 0x11 - 设置指示灯状态 */
  SetIndicatorLight: 0x11,
  /** 0x12 - 恢复出厂设置 */
  FactoryReset: 0x12,
  /** 0x13 - 设置USB支持 */
  SetUSBSupport: 0x13,
  /** 0x14 - 设置声控开关 */
  SetVoiceControl: 0x14,
  /** 0x15 - 获取录音信息 (当前正在录音的文件信息) */
  GetRecordingInfo: 0x15,
  /** 0x16 - 设置分段录音时长 */
  SetSegmentDuration: 0x16,
  /** 0x17 - 设置降噪等级 */
  SetNoiseReduction: 0x17,
  /** 0x18 - 设置手机类型 */
  SetPhoneType: 0x18,
  /** 0x19 - 声控执行状态 (设备主动推送) */
  VoiceControlStatus: 0x19,
  /** 0x1A - 设置屏幕常亮 */
  SetScreenAlwaysOn: 0x1a
} as const

export type Command = (typeof CommandEnum)[keyof typeof CommandEnum]

// ==================== 录音类型 ====================
export const RecordingTypeEnum = {
  /** 通话录音 */
  Call: 0x00,
  /** 笔记录音 */
  Note: 0x01
} as const

export type RecordingType = (typeof RecordingTypeEnum)[keyof typeof RecordingTypeEnum]

// ==================== 录音状态 ====================
export const RecordingStatusEnum = {
  /** 未录音 */
  Idle: 0x00,
  /** 录音中 */
  Recording: 0x01,
  /** 暂停中 */
  Paused: 0x02
} as const

export type RecordingStatus = (typeof RecordingStatusEnum)[keyof typeof RecordingStatusEnum]

// ==================== 充电状态 ====================
export const ChargingStatusEnum = {
  /** 未充电 */
  None: 0x00,
  /** 充电中 */
  Charging: 0x01,
  /** 充满 */
  Full: 0x02
} as const

export type ChargingStatus = (typeof ChargingStatusEnum)[keyof typeof ChargingStatusEnum]

// ==================== 设备模式 ====================
export const DeviceModeEnum = {
  /** 普通模式 */
  Normal: 0x01,
  /** 电话模式 */
  Phone: 0x02
} as const

export type DeviceMode = (typeof DeviceModeEnum)[keyof typeof DeviceModeEnum]

// ==================== 开关状态 ====================
export const SwitchStateEnum = {
  /** 关闭 */
  Off: 0x00,
  /** 开启 */
  On: 0x01,
  /** 无此功能 */
  NotSupported: 0xff
} as const

export type SwitchState = (typeof SwitchStateEnum)[keyof typeof SwitchStateEnum]

// ==================== USB 状态 ====================
export const USBStatusEnum = {
  /** 未连接 */
  Disconnected: 0x00,
  /** 连接中 */
  Connected: 0x01
} as const

export type USBStatus = (typeof USBStatusEnum)[keyof typeof USBStatusEnum]

// ==================== 分段录音时长 ====================
export const SegmentDurationEnum = {
  /** 30分钟 */
  Minutes30: 0x00,
  /** 1小时 */
  Hour1: 0x01,
  /** 2小时 */
  Hours2: 0x02,
  /** 3小时 */
  Hours3: 0x03
} as const

export type SegmentDuration = (typeof SegmentDurationEnum)[keyof typeof SegmentDurationEnum]

// ==================== 手机类型 ====================
export const PhoneTypeEnum = {
  /** Android */
  Android: 0x00,
  /** iOS */
  iOS: 0x01
} as const

export type PhoneType = (typeof PhoneTypeEnum)[keyof typeof PhoneTypeEnum]

// ==================== 声控状态 ====================
export const VoiceControlActionEnum = {
  /** 暂停 */
  Pause: 0x00,
  /** 开启 */
  Start: 0x01
} as const

export type VoiceControlAction =
  (typeof VoiceControlActionEnum)[keyof typeof VoiceControlActionEnum]

// ==================== 响应状态码 ====================
export const ResponseStatusEnum = {
  /** 成功 */
  Success: 0x00,
  /** 失败 */
  Failure: 0x01,
  /** 文件列表传输完成 or 暂停录音 */
  FileListEnd: 0x02
} as const

export type ResponseStatus = (typeof ResponseStatusEnum)[keyof typeof ResponseStatusEnum]

// ==================== 协议包常量 ====================
/** 协议头 - 低字节 */
export const PROTOCOL_HEADER_LOW = 0xe3
/** 协议头 - 高字节 */
export const PROTOCOL_HEADER_HIGH = 0xe1
/** 协议头组合值 (小端序: 0xE1E3) */
export const PROTOCOL_HEADER = 0xe1e3
/** 协议版本 */
export const PROTOCOL_VERSION = 0x01
/** 最小数据包长度 (头2 + 版本1 + 命令1 + 长度1 + CRC2 = 7字节) */
export const MIN_PACKET_LENGTH = 7

// ==================== 数据长度常量 ====================
/** 文件名长度 (时间戳格式: YYYYMMDDHHmmss) */
export const FILE_NAME_LENGTH = 14
/** 绑定码长度 (手机号/用户唯一识别码) */
export const BIND_CODE_LENGTH = 16
/** 文件列表单条记录长度 */
export const FILE_INFO_LENGTH = 20
/** 设备信息数据长度 (完整51字节) */
export const DEVICE_INFO_LENGTH = 51
/** 设备状态变化通知长度 */
export const DEVICE_STATUS_CHANGE_LENGTH = 20
/** 录音开始通知数据长度 */
export const RECORDING_START_LENGTH = 16
/** 录音停止通知数据长度 */
export const RECORDING_STOP_LENGTH = 21
/** 暂停/恢复录音响应长度 */
export const RECORDING_PAUSE_RESUME_LENGTH = 15
/** 绑定/解绑请求数据长度 */
export const BIND_UNBIND_REQUEST_LENGTH = 17
/** 下载文件请求数据长度 */
export const DOWNLOAD_REQUEST_LENGTH = 18
/** 设置时间数据长度 */
export const SET_TIME_LENGTH = 6
/** 设备型号字段长度 */
export const DEVICE_MODEL_LENGTH = 20
/** 声控状态通知长度 */
export const VOICE_CONTROL_STATUS_LENGTH = 5

// ==================== 设备配置 ====================
/** 设备名称前缀 */
export const DEVICE_NAME_PREFIX = 'X Note'
/**
 * 绑定超时时间 (毫秒)
 * 协议要求: 识别到序列号后 5 秒内必须发送绑定指令,否则设备主动断开
 */
export const BIND_TIMEOUT = 5000
/** 序列号延迟时间 (毫秒) - 连接后先获取序列号 */
export const SERIAL_DELAY = 200
/** 绑定延迟时间 (毫秒) - 获取序列号后延迟发送绑定 */
export const BIND_DELAY = 1000

// ==================== 降噪等级范围 ====================
/** 降噪等级最小值 (0表示关闭) */
export const NOISE_REDUCTION_MIN = 0x00
/** 降噪等级最大值 */
export const NOISE_REDUCTION_MAX = 0x10

// ==================== 省电关机时长范围 ====================
/** 省电关机时长最小值 (0分钟) */
export const POWER_SAVE_MIN = 0x00
/** 省电关机时长最大值 (10分钟) */
export const POWER_SAVE_MAX = 0x0a
