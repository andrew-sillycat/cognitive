/**
 * X Note 录音笔协议层
 * 基于官方协议文档: 今日人才AI RecordPen Protocol.pdf
 *
 * 职责:
 * - 构建符合协议的命令数据包
 * - 解析设备响应数据
 * - CRC16-IBM 校验
 * - 数据包验证
 */

import {
  BIND_CODE_LENGTH,
  BIND_UNBIND_REQUEST_LENGTH,
  type ChargingStatus,
  CommandEnum,
  DEVICE_INFO_LENGTH,
  DEVICE_MODEL_LENGTH,
  DEVICE_STATUS_CHANGE_LENGTH,
  type DeviceMode,
  DOWNLOAD_REQUEST_LENGTH,
  FILE_INFO_LENGTH,
  FILE_NAME_LENGTH,
  MIN_PACKET_LENGTH,
  NOISE_REDUCTION_MAX,
  NOISE_REDUCTION_MIN,
  type PhoneType,
  PROTOCOL_HEADER,
  PROTOCOL_HEADER_HIGH,
  PROTOCOL_HEADER_LOW,
  PROTOCOL_VERSION,
  RECORDING_PAUSE_RESUME_LENGTH,
  RECORDING_START_LENGTH,
  RECORDING_STOP_LENGTH,
  type RecordingStatus,
  RecordingTypeEnum,
  ResponseStatusEnum,
  SET_TIME_LENGTH,
  type SegmentDuration,
  type SwitchState,
  type USBStatus,
  VOICE_CONTROL_STATUS_LENGTH,
  type VoiceControlAction
} from './constants'
import type {
  BindStatus,
  DeviceInfo,
  DeviceStatusChangeNotification,
  RecordFile,
  RecordingInfoResponse,
  RecordingPauseNotification,
  RecordingResumeNotification,
  RecordingStartNotification,
  RecordingStopNotification,
  VoiceControlStatusNotification
} from './types'
import { XNoteError, XNoteErrorType } from './types'

/**
 * X Note 录音笔协议处理类
 */
export class XNoteProtocol {
  // ==================== 数据包构建 ====================

  /**
   * 构建命令数据包
   * @param cmd 命令码
   * @param data 数据载荷 (可选)
   * @returns DataView 格式的完整数据包
   *
   * @example
   * ```ts
   * // 获取序列号 (无数据)
   * const packet = XNoteProtocol.buildCommand(CommandEnum.GetSerial)
   *
   * // 绑定设备 (带数据)
   * const bindData = new Uint8Array(12)
   * bindData[0] = 0x01
   * const packet = XNoteProtocol.buildCommand(CommandEnum.BindUnbind, bindData)
   * ```
   */
  static buildCommand(cmd: number, data: Uint8Array = new Uint8Array(0)): DataView {
    const dataLen = data.length

    // 构建不含 CRC 的数据包
    const packetWithoutCRC = new Uint8Array(5 + dataLen)
    packetWithoutCRC[0] = PROTOCOL_HEADER_LOW // 0xE3
    packetWithoutCRC[1] = PROTOCOL_HEADER_HIGH // 0xE1
    packetWithoutCRC[2] = PROTOCOL_VERSION // 0x01
    packetWithoutCRC[3] = cmd
    packetWithoutCRC[4] = dataLen

    if (dataLen > 0) {
      packetWithoutCRC.set(data, 5)
    }

    // 计算 CRC16-IBM
    const crc = XNoteProtocol.crc16IBM(packetWithoutCRC)
    const crcLow = crc & 0xff
    const crcHigh = (crc >> 8) & 0xff

    // 完整数据包 (含 CRC)
    const packet = new Uint8Array(5 + dataLen + 2)
    packet.set(packetWithoutCRC, 0)
    packet[5 + dataLen] = crcLow // CRC 低字节在前
    packet[5 + dataLen + 1] = crcHigh // CRC 高字节在后

    return new DataView(packet.buffer)
  }

  // ==================== 时间设置 (CMD 0x04) ====================

  /**
   * 构建设置时间命令
   * 格式: [年-2000][月][日][时][分][秒]
   */
  static buildSetTimeCommand(date: Date): DataView {
    const data = new Uint8Array(SET_TIME_LENGTH)
    data[0] = date.getFullYear() - 2000
    data[1] = date.getMonth() + 1
    data[2] = date.getDate()
    data[3] = date.getHours()
    data[4] = date.getMinutes()
    data[5] = date.getSeconds()
    return XNoteProtocol.buildCommand(CommandEnum.SetTime, data)
  }

  /**
   * 解析设置时间响应
   */
  static parseSetTimeResponse(payload: Uint8Array): boolean {
    return payload[0]! === ResponseStatusEnum.Success
  }

  // ==================== 绑定/解绑 (CMD 0x03) ====================

  /**
   * 构建绑定设备数据包
   * @param bindCode 绑定码 (16字节: 手机号/用户唯一识别码)
   * @returns DataView 格式的绑定命令包
   */
  static buildBindCommand(bindCode: string): DataView {
    const data = new Uint8Array(BIND_UNBIND_REQUEST_LENGTH)

    const encoder = new TextEncoder()
    const bindCodeBytes = encoder.encode(bindCode.padEnd(BIND_CODE_LENGTH, '\0'))
    data.set(bindCodeBytes.slice(0, BIND_CODE_LENGTH), 0)
    data[16] = 0x00 // 绑定时删除标志无效

    return XNoteProtocol.buildCommand(CommandEnum.BindUnbind, data)
  }

  /**
   * 构建解绑命令
   */
  static buildUnbindCommand(deleteFiles: boolean): DataView {
    const data = new Uint8Array(BIND_UNBIND_REQUEST_LENGTH)
    data.fill(0, 0, BIND_CODE_LENGTH) // 全0表示解绑
    data[16] = deleteFiles ? 0x01 : 0x00
    return XNoteProtocol.buildCommand(CommandEnum.BindUnbind, data)
  }

  /**
   * 构建获取文件列表命令 (全量获取)
   */
  static buildGetFileListCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.GetFileList)
  }

  /**
   * 构建下载文件数据包
   * @param fileName 文件名 (时间戳格式: YYYYMMDDHHmmss)
   * @param seekOffset 断点续传起始位置 (字节偏移量, 默认0)
   * @returns DataView 格式的下载文件命令包
   */
  static buildDownloadFileCommand(fileName: string, seekOffset: number = 0): DataView {
    const downloadData = new Uint8Array(DOWNLOAD_REQUEST_LENGTH)

    // 文件名 (14字节)
    const nameBytes = new TextEncoder().encode(fileName)
    if (nameBytes.length > FILE_NAME_LENGTH) {
      throw new Error(`文件名长度不能超过 ${FILE_NAME_LENGTH} 字节`)
    }
    downloadData.set(nameBytes.slice(0, FILE_NAME_LENGTH), 0)

    // Seek 偏移量 (大端序 4字节) - 注意: 这里是大端序!
    downloadData[14] = (seekOffset >> 24) & 0xff
    downloadData[15] = (seekOffset >> 16) & 0xff
    downloadData[16] = (seekOffset >> 8) & 0xff
    downloadData[17] = seekOffset & 0xff

    return XNoteProtocol.buildCommand(CommandEnum.GetFileData, downloadData)
  }

  /**
   * 构建删除文件数据包
   * @param fileName 文件名 (时间戳格式: YYYYMMDDHHmmss)
   * @returns DataView 格式的删除文件命令包
   */
  static buildDeleteFileCommand(fileName: string): DataView {
    const deleteData = new Uint8Array(FILE_NAME_LENGTH)
    const nameBytes = new TextEncoder().encode(fileName)
    deleteData.set(nameBytes.slice(0, FILE_NAME_LENGTH), 0)

    return XNoteProtocol.buildCommand(CommandEnum.DeleteFile, deleteData)
  }

  // ==================== 录音控制命令 ====================

  static buildRecordingStartCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.RecordingStart)
  }

  static buildRecordingStopCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.RecordingStop)
  }

  static buildRecordingPauseCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.RecordingPause)
  }

  static buildRecordingResumeCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.RecordingResume)
  }

  // ==================== 获取录音信息 ====================

  static buildGetRecordingInfoCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.GetRecordingInfo)
  }

  // ==================== 设备管理命令 ====================

  static buildFormatDeviceCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.FormatDevice)
  }

  static buildFactoryResetCommand(): DataView {
    return XNoteProtocol.buildCommand(CommandEnum.FactoryReset)
  }

  // ==================== 设置命令 ====================

  static buildSetIndicatorLightCommand(enabled: boolean): DataView {
    const data = new Uint8Array([enabled ? 0x01 : 0x00])
    return XNoteProtocol.buildCommand(CommandEnum.SetIndicatorLight, data)
  }

  static buildSetUSBSupportCommand(enabled: boolean): DataView {
    const data = new Uint8Array([enabled ? 0x01 : 0x00])
    return XNoteProtocol.buildCommand(CommandEnum.SetUSBSupport, data)
  }

  static buildSetVoiceControlCommand(enabled: boolean): DataView {
    const data = new Uint8Array([enabled ? 0x01 : 0x00])
    return XNoteProtocol.buildCommand(CommandEnum.SetVoiceControl, data)
  }

  static buildSetSegmentDurationCommand(duration: SegmentDuration): DataView {
    const data = new Uint8Array([duration])
    return XNoteProtocol.buildCommand(CommandEnum.SetSegmentDuration, data)
  }

  static buildSetNoiseReductionCommand(level: number): DataView {
    if (level < NOISE_REDUCTION_MIN || level > NOISE_REDUCTION_MAX) {
      throw new Error(`降噪等级超出范围: ${level}`)
    }
    const data = new Uint8Array([level])
    return XNoteProtocol.buildCommand(CommandEnum.SetNoiseReduction, data)
  }

  static buildSetPhoneTypeCommand(type: PhoneType): DataView {
    const data = new Uint8Array([type])
    return XNoteProtocol.buildCommand(CommandEnum.SetPhoneType, data)
  }

  static buildSetScreenAlwaysOnCommand(enabled: boolean): DataView {
    const data = new Uint8Array([enabled ? 0x01 : 0x00])
    return XNoteProtocol.buildCommand(CommandEnum.SetScreenAlwaysOn, data)
  }

  // ==================== 数据包解析 ====================

  /**
   * 解析文件信息 (CMD 0x0A 响应单条, 20字节)
   * 格式: [状态1B][文件名14B][文件大小4B][类型1B]
   *
   * @param payload 响应数据载荷 (20字节)
   * @returns 文件信息对象
   */
  static parseFileInfo(payload: Uint8Array): RecordFile {
    if (payload.length !== FILE_INFO_LENGTH) {
      throw new Error(
        `文件信息长度错误: 期望 ${FILE_INFO_LENGTH} 字节, 实际 ${payload.length} 字节`
      )
    }

    const status = payload[0]!

    // 文件名 (14字节, 移除填充的0)
    const nameBytes = payload.slice(1, 15)
    const nameStr = new TextDecoder().decode(nameBytes).replace(/\0/g, '')

    // 文件大小 (4字节大端序, 单位 Byte) - data[15-18]
    // 大端序: 高字节在前 [15]=最高位, [18]=最低位
    const size =
      ((payload[15]! << 24) | (payload[16]! << 16) | (payload[17]! << 8) | payload[18]!) >>> 0

    // 录音类型 (1字节) - data[19]
    const recordingType = payload[19]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note

    // 解析时间戳: YYYYMMDDHHmmss
    let timestamp = ''
    let formattedTime = ''
    if (nameStr.length === FILE_NAME_LENGTH && /^\d+$/.test(nameStr)) {
      timestamp = nameStr
      const year = nameStr.substring(0, 4)
      const month = nameStr.substring(4, 6)
      const day = nameStr.substring(6, 8)
      const hour = nameStr.substring(8, 10)
      const minute = nameStr.substring(10, 12)
      const second = nameStr.substring(12, 14)
      formattedTime = `${year}-${month}-${day} ${hour}:${minute}:${second}`
    }

    return {
      status,
      name: nameStr,
      timestamp,
      formattedTime,
      size,
      sizeKB: (size / 1024).toFixed(2),
      recordingType
    }
  }

  /**
   * 解析设备信息 (完整51字节,兼容52字节)
   */
  static parseDeviceInfo(payload: Uint8Array): DeviceInfo {
    // 兼容设备返回 51 或 52 字节 (实际设备可能多返回1字节)
    if (payload.length < DEVICE_INFO_LENGTH || payload.length > DEVICE_INFO_LENGTH + 1) {
      throw new Error(
        `设备信息长度错误: 期望 ${DEVICE_INFO_LENGTH}-${
          DEVICE_INFO_LENGTH + 1
        } 字节, 实际 ${payload.length} 字节`
      )
    }

    // 存储容量 (4字节大端序, 单位 MB)
    // 协议说明: data[0-3] 转为十进制后单位是 MB (例: 0x00002000 = 8192 MB = 8 GB)
    // 大端序: 高字节在前 payload[0],低字节在后 payload[3]
    // 实际案例: [0x00, 0x00, 0xEA, 0x3C] = 59964 MB ≈ 58.56 GB
    // 使用无符号右移 >>> 0 确保结果为无符号32位整数,避免最高位为1时被解释为负数
    const totalSpace =
      ((payload[0]! << 24) | (payload[1]! << 16) | (payload[2]! << 8) | payload[3]!) >>> 0
    const freeSpace =
      ((payload[4]! << 24) | (payload[5]! << 16) | (payload[6]! << 8) | payload[7]!) >>> 0

    const chargingStatus = payload[8]! as ChargingStatus
    const battery = payload[9]!
    const recordingStatus = payload[10]! as RecordingStatus

    // 版本信息 (3字节,直接读取: [1,2,6] -> "1.2.6")
    // 协议文档说明有误,实际是直接读取每个字节作为版本号
    const major = payload[11]!
    const minor = payload[12]!
    const patch = payload[13]!
    const version = `${major}.${minor}.${patch}`

    const usbSupport = payload[14]! as SwitchState
    const mode = payload[15]! as DeviceMode
    const indicatorLight = payload[16]! as SwitchState

    // 设备型号 (20字节)
    const modelBytes = payload.slice(17, 17 + DEVICE_MODEL_LENGTH)
    const model = new TextDecoder().decode(modelBytes).replace(/\0/g, '')

    // 字段 37-43 (协议文档顺序有误,根据实际设备数据修正)
    // 实际数据: [0, 0, 6, 255, 3, 0, 1/0, ...]
    // 协议文档错误: data[38]=降噪, data[39]=声控, data[40]=分段, data[41]=背光, data[42]=USB
    // 实际正确:   data[38]=未知, data[39]=降噪, data[40]=声控, data[41]=分段, data[42]=背光, data[43]=USB
    const powerSaveTimeout = payload[37]! // 省电关机时长 (0-10分钟)
    // data[38] 未知字段,实际设备返回 0 (可能是预留字段)
    const noiseReduction = payload[39]! // 降噪等级 (0-16)
    const voiceControl = payload[40]! as SwitchState // 声控录音 (0/1/0xFF)
    const segmentDuration = payload[41]! as SegmentDuration // 分段录音时长 (0-3)
    const screenAlwaysOn = payload[42]! as SwitchState // 屏幕背光状态 (0/1/0xFF)
    const usbStatus = payload[43]! as USBStatus // USB状态 (0=未连接, 1=连接中)

    return {
      totalSpace,
      freeSpace,
      chargingStatus,
      battery,
      recordingStatus,
      version,
      usbSupport,
      mode,
      indicatorLight,
      model,
      powerSaveTimeout,
      noiseReduction,
      voiceControl,
      segmentDuration,
      screenAlwaysOn,
      usbStatus
    }
  }

  /**
   * 解析绑定状态
   *
   * 注意: 根据协议文档,绑定状态长度可变 (data_length: 0x**)
   * - 未绑定: 可能返回空数组或全 0 数组
   * - 已绑定: 返回实际的绑定码 (手机号或用户 ID)
   */
  static parseBindStatus(payload: Uint8Array): BindStatus {
    // 空数组或全 0 表示未绑定
    if (payload.length === 0 || payload.every(byte => byte === 0)) {
      return { isBound: false, bindCode: '' }
    }

    // 移除所有控制字符和空字符 (包括 \0, \u0001 等)
    // 只保留可打印字符 (ASCII 32-126)
    const rawStr = new TextDecoder().decode(payload)
    const bindCode = rawStr.replace(/[\x00-\x1F\x7F]/g, '')

    return { isBound: true, bindCode }
  }

  /**
   * 解析录音开始通知 (CMD 0x06 响应, 16字节)
   * 格式: [结果1B][文件名14B][类型1B]
   *
   * @param payload 响应数据载荷 (16字节)
   * @returns 录音开始通知对象
   */
  static parseRecordingStart(payload: Uint8Array): RecordingStartNotification {
    if (payload.length !== RECORDING_START_LENGTH) {
      throw new Error(
        `录音开始通知长度错误: 期望 ${RECORDING_START_LENGTH} 字节, 实际 ${payload.length} 字节`
      )
    }

    const success = payload[0]! === ResponseStatusEnum.Success
    const fileNameBytes = payload.slice(1, 15)
    const fileName = new TextDecoder().decode(fileNameBytes).replace(/\0/g, '')
    const recordingType = payload[15]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note

    return {
      success,
      fileName,
      recordingType
    }
  }

  /**
   * 解析录音停止通知 (CMD 0x07 响应, 21字节)
   * 格式: [结果1B][文件名14B][文件大小4B][类型1B][是否需同步1B]
   *
   * @param payload 响应数据载荷 (21字节)
   * @returns 录音停止通知对象
   */
  static parseRecordingStop(payload: Uint8Array): RecordingStopNotification {
    if (payload.length !== RECORDING_STOP_LENGTH) {
      throw new Error(
        `录音停止通知长度错误: 期望 ${RECORDING_STOP_LENGTH} 字节, 实际 ${payload.length} 字节`
      )
    }

    const success = payload[0]! === ResponseStatusEnum.Success
    const fileNameBytes = payload.slice(1, 15)
    const fileName = new TextDecoder().decode(fileNameBytes).replace(/\0/g, '')

    // 文件大小 (大端序 4字节) - 使用无符号右移确保为无符号整数
    // 大端序: 高字节在前 [15]=高位, [18]=低位
    const fileSize =
      ((payload[15]! << 24) | (payload[16]! << 16) | (payload[17]! << 8) | payload[18]!) >>> 0

    const recordingType = payload[19]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note
    const needSync = payload[20]! === 0x01

    return {
      success,
      fileName,
      fileSize,
      recordingType,
      needSync
    }
  }

  static parseRecordingPause(payload: Uint8Array): RecordingPauseNotification {
    // 失败响应只有1字节
    if (payload.length === 1) {
      return {
        success: false,
        fileName: '',
        recordingType: RecordingTypeEnum.Note
      }
    }

    // 成功响应应为15字节
    if (payload.length !== RECORDING_PAUSE_RESUME_LENGTH) {
      throw new Error(
        `录音暂停响应长度错误: 期望 ${RECORDING_PAUSE_RESUME_LENGTH} 字节, 实际 ${payload.length} 字节`
      )
    }

    const success = payload[0]! === ResponseStatusEnum.Success
    const fileNameBytes = payload.slice(1, 15)
    const fileName = new TextDecoder().decode(fileNameBytes).replace(/\0/g, '')
    const recordingType = payload[15]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note

    return { success, fileName, recordingType }
  }

  static parseRecordingResume(payload: Uint8Array): RecordingResumeNotification {
    // 失败响应只有1字节
    if (payload.length === 1) {
      return {
        success: false,
        fileName: '',
        recordingType: RecordingTypeEnum.Note
      }
    }

    // 成功响应应为15字节
    if (payload.length !== RECORDING_PAUSE_RESUME_LENGTH) {
      throw new Error(
        `录音恢复响应长度错误: 期望 ${RECORDING_PAUSE_RESUME_LENGTH} 字节, 实际 ${payload.length} 字节`
      )
    }

    const success = payload[0]! === ResponseStatusEnum.Success
    const fileNameBytes = payload.slice(1, 15)
    const fileName = new TextDecoder().decode(fileNameBytes).replace(/\0/g, '')
    const recordingType = payload[15]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note

    return { success, fileName, recordingType }
  }

  static parseRecordingInfoResponse(payload: Uint8Array): RecordingInfoResponse {
    if (payload.length === 1) {
      return {
        status: payload[0]! as RecordingStatus,
        fileName: '',
        fileSize: 0,
        recordingType: RecordingTypeEnum.Note
      }
    }

    const status = payload[0]! as RecordingStatus
    const fileNameBytes = payload.slice(1, 15)
    const fileName = new TextDecoder().decode(fileNameBytes).replace(/\0/g, '')
    // 文件大小 (4字节大端序) - data[15-18]
    // 大端序: 高字节在前 [15]=高位, [18]=低位 (同停止录音大小计算方式)
    const fileSize =
      ((payload[15]! << 24) | (payload[16]! << 16) | (payload[17]! << 8) | payload[18]!) >>> 0
    const recordingType = payload[19]! as
      | typeof RecordingTypeEnum.Call
      | typeof RecordingTypeEnum.Note

    return { status, fileName, fileSize, recordingType }
  }

  /**
   * 解析下载文件响应开始标志 (CMD 0x0B 响应阶段1, 5字节)
   * 格式: [状态1B][文件大小4B]
   *
   * @param payload 响应数据载荷 (5字节)
   * @returns { success: boolean, fileSize: number }
   */
  static parseDownloadStart(payload: Uint8Array): { success: boolean; fileSize: number } {
    if (payload.length !== 5) {
      throw new Error(`下载开始响应长度错误: 期望 5 字节, 实际 ${payload.length} 字节`)
    }

    const success = payload[0]! === ResponseStatusEnum.Success

    // 文件大小 (大端序 4字节) - 注意: 这里是大端序! 使用无符号右移确保为无符号整数
    const fileSize =
      ((payload[1]! << 24) | (payload[2]! << 16) | (payload[3]! << 8) | payload[4]!) >>> 0

    return { success, fileSize }
  }

  static parseDeviceStatusChange(payload: Uint8Array): DeviceStatusChangeNotification {
    if (payload.length !== DEVICE_STATUS_CHANGE_LENGTH) {
      throw new Error(`设备状态变化通知长度错误: ${payload.length} 字节`)
    }

    return {
      chargingStatus: payload[0]! as ChargingStatus,
      battery: payload[1]!,
      usbSupport: payload[2]! as SwitchState,
      mode: payload[3]! as DeviceMode,
      powerSaveTimeout: payload[4]!,
      noiseReduction: payload[5]!,
      voiceControl: payload[6]! as SwitchState,
      indicatorLight: payload[7]! as SwitchState,
      segmentDuration: payload[8]! as SegmentDuration,
      screenAlwaysOn: payload[9]! as SwitchState,
      usbStatus: payload[10]! as USBStatus
    }
  }

  static parseVoiceControlStatus(payload: Uint8Array): VoiceControlStatusNotification {
    if (payload.length !== VOICE_CONTROL_STATUS_LENGTH) {
      throw new Error(`声控状态通知长度错误: ${payload.length} 字节`)
    }

    const action = payload[0]! as VoiceControlAction
    // 文件大小 (4字节大端序) - data[1-4]
    // 大端序: 高字节在前 [1]=高位, [4]=低位 (同停止录音大小计算方式)
    const fileSize =
      ((payload[1]! << 24) | (payload[2]! << 16) | (payload[3]! << 8) | payload[4]!) >>> 0

    return { action, fileSize }
  }

  // ==================== 数据包验证 ====================

  /**
   * 验证数据包完整性
   * @param data 接收到的完整数据包
   * @throws {XNoteError} 数据包无效或 CRC 校验失败时抛出
   */
  static validatePacket(data: Uint8Array): void {
    // 1. 长度检查
    if (data.length < MIN_PACKET_LENGTH) {
      throw new XNoteError(
        XNoteErrorType.INVALID_PACKET,
        `数据包过短: 最小 ${MIN_PACKET_LENGTH} 字节, 实际 ${data.length} 字节`
      )
    }

    // 2. 协议头检查
    const header = (data[1]! << 8) | data[0]!
    if (header !== PROTOCOL_HEADER) {
      throw new XNoteError(
        XNoteErrorType.INVALID_PACKET,
        `协议头错误: 期望 0x${PROTOCOL_HEADER.toString(16)}, 实际 0x${header.toString(16)}`
      )
    }

    // 3. 数据长度检查
    const dataLen = data[4]!
    const expectedLength = 5 + dataLen + 2
    if (data.length < expectedLength) {
      throw new XNoteError(
        XNoteErrorType.INVALID_PACKET,
        `数据不完整: 期望 ${expectedLength} 字节, 实际 ${data.length} 字节`
      )
    }

    // 4. CRC 校验
    const crcReceived = (data[data.length - 1]! << 8) | data[data.length - 2]!
    const crcCalculated = XNoteProtocol.crc16IBM(data.slice(0, data.length - 2))

    if (crcReceived !== crcCalculated) {
      throw new XNoteError(
        XNoteErrorType.CRC_MISMATCH,
        `CRC 校验失败: 期望 0x${crcCalculated.toString(16)}, 实际 0x${crcReceived.toString(16)}`
      )
    }
  }

  /**
   * 提取数据包中的命令码和载荷
   * @param data 已验证的完整数据包
   * @returns { command: number, payload: Uint8Array }
   */
  static extractPacket(data: Uint8Array): { command: number; payload: Uint8Array } {
    const command = data[3]!
    const dataLen = data[4]!
    const payload = data.slice(5, 5 + dataLen)

    return { command, payload }
  }

  // ==================== CRC16-IBM 算法 ====================

  /**
   * CRC16-IBM 校验算法
   * 多项式: 0xA001 (反向多项式)
   * 初始值: 0x0000
   *
   * @param data 待校验的数据
   * @returns CRC16 校验值 (16位无符号整数)
   */
  static crc16IBM(data: Uint8Array): number {
    let crc = 0x0000

    for (let i = 0; i < data.length; i++) {
      crc ^= data[i]!

      for (let j = 0; j < 8; j++) {
        if (crc & 0x0001) {
          crc = (crc >> 1) ^ 0xa001
        } else {
          crc = crc >> 1
        }
      }
    }

    return crc & 0xffff
  }
}
