/**
 * X Note 录音笔 BLE 服务层
 * 基于 @capacitor-community/bluetooth-le 插件
 *
 * 职责:
 * - 设备扫描与连接管理
 * - 命令发送与响应接收
 * - 实时录音流处理 (MP3 格式)
 * - 离线文件下载 (MP3 格式)
 * - 错误处理与自动重连
 */

import { BleClient, ConnectionPriority } from '@capacitor-community/bluetooth-le'
import { createLogger } from '@dintal/common'
import { getPlatformInfo } from '@dintal/platform'
import {
  BATTERY_LEVEL,
  BATTERY_SERVICE,
  BIND_DELAY,
  BIND_TIMEOUT,
  BLE_SERVICE,
  CHAR_NOTIFY,
  CHAR_OFFLINE,
  CHAR_REALTIME,
  CHAR_WRITE,
  CommandEnum,
  DEVICE_NAME_PREFIX,
  FILE_INFO_LENGTH,
  NOISE_REDUCTION_MAX,
  NOISE_REDUCTION_MIN,
  type PhoneType,
  ResponseStatusEnum,
  SERIAL_DELAY,
  type SegmentDuration
} from './constants'
import { XNoteEvents, xnoteEventBus } from './events'
import { XNoteProtocol } from './protocol'
import type {
  BindRequest,
  BindStatus,
  BleDevice,
  DeviceInfo,
  DownloadRequest,
  NoiseReductionLevel,
  RecordFile,
  RecordingInfoResponse,
  RecordingPauseNotification,
  RecordingResumeNotification,
  RecordingStartNotification,
  RecordingStopNotification,
  SerialInfo,
  UnbindRequest
} from './types'
import { XNoteError, XNoteErrorType } from './types'

const logger = createLogger('XNoteService')

/**
 * X Note 录音笔 BLE 服务类
 * 单例模式,管理与录音笔设备的所有交互
 */
export class XNoteService {
  // ==================== 单例模式 ====================
  private static instance: XNoteService | null = null

  static getInstance(): XNoteService {
    if (!XNoteService.instance) {
      XNoteService.instance = new XNoteService()
    }
    return XNoteService.instance
  }

  // ==================== 状态管理 ====================
  private bleInitialized = false
  private connectedDeviceId: string | null = null
  private bindTimeout: number | null = null

  // MTU 相关
  private mtu: number = 23 // 默认 MTU
  private maxChunkSize: number = 20 // 默认最大分包大小 (MTU - 3)

  // RSSI 监控
  private rssiCheckInterval: number | null = null
  private currentRssi: number = 0

  // 响应数据缓冲区 (处理分包)
  private responseBuffer = new Uint8Array(0)

  // 下载状态
  private downloadInProgress = false
  private downloadBuffer: Uint8Array[] = []
  private downloadExpectedSize = 0
  private downloadReceivedSize = 0
  private downloadFileName = ''

  // ==================== 初始化 ====================

  /**
   * 初始化 BLE 客户端
   * 必须在使用任何功能前调用
   */
  async initialize(): Promise<void> {
    if (this.bleInitialized) {
      logger.info('BLE 已初始化,跳过')
      return
    }

    try {
      // Android 12+ 使用 neverForLocation 标志时必须传入此参数
      // 参考: https://github.com/capacitor-community/bluetooth-le#optional-android-12-bluetooth-permissions
      await BleClient.initialize({ androidNeverForLocation: true })
      this.bleInitialized = true
      logger.info('BLE 初始化成功')
    } catch (error) {
      logger.error('BLE 初始化失败', error)
      throw new XNoteError(XNoteErrorType.BLE_NOT_INITIALIZED, 'BLE 初始化失败', error)
    }
  }

  /**
   * 检查 BLE 是否已启用
   */
  async isEnabled(): Promise<boolean> {
    try {
      return await BleClient.isEnabled()
    } catch (error) {
      logger.error('检查 BLE 状态失败', error)
      return false
    }
  }

  /**
   * 请求启用 BLE (仅 Android)
   */
  async requestEnable(): Promise<void> {
    try {
      await BleClient.requestEnable()
      logger.info('BLE 已启用')
    } catch (error) {
      logger.error('启用 BLE 失败', error)
      throw new XNoteError(XNoteErrorType.BLE_NOT_INITIALIZED, '启用 BLE 失败', error)
    }
  }

  // ==================== 设备扫描 ====================

  /**
   * 扫描 X Note 录音笔设备
   *
   * 平台差异:
   * - 原生平台 (iOS/Android): 后台扫描,通过回调返回多个设备,超时后自动停止
   * - Web 平台: 弹出设备选择对话框,用户手动选择一个设备,选择后立即完成
   *
   * @param timeoutMs 扫描超时时间 (毫秒,仅原生平台有效)
   * @param onDeviceFound 发现设备回调
   * @returns Promise 在扫描真正结束时 resolve (Web 平台立即完成,原生平台超时后完成)
   */
  async scanDevices(
    timeoutMs: number = 10000,
    onDeviceFound: (device: BleDevice) => void
  ): Promise<void> {
    this.ensureInitialized()

    const platformInfo = getPlatformInfo()

    // Web 平台: 使用 requestDevice (立即完成)
    if (platformInfo.runtime === 'web') {
      logger.info('Web 平台: 弹出设备选择对话框')

      try {
        const result = await BleClient.requestDevice({
          // services: [BLE_SERVICE],
          namePrefix: DEVICE_NAME_PREFIX,
          // Web Bluetooth API 可选参数
          optionalServices: [BLE_SERVICE, BATTERY_SERVICE]
        })

        const device: BleDevice = {
          deviceId: result.deviceId,
          name: result.name || 'Unknown',
          uuids: result.uuids || []
        }

        logger.info('用户选择设备', device)
        onDeviceFound(device)
        // Web 平台: 用户选择后立即完成
        return
      } catch (error) {
        logger.error('用户取消选择或设备选择失败', error)
        throw new XNoteError(XNoteErrorType.UNKNOWN_ERROR, '设备选择失败', error)
      }
    }

    // 原生平台: 使用 requestLEScan (超时后完成)
    logger.info('开始扫描录音笔设备', { timeout: timeoutMs })

    return new Promise<void>((resolve, reject) => {
      BleClient.requestLEScan(
        {
          // services: [BLE_SERVICE],
          namePrefix: DEVICE_NAME_PREFIX
        },
        result => {
          const device: BleDevice = {
            deviceId: result.device.deviceId,
            name: result.device.name || 'Unknown',
            uuids: result.uuids || []
          }
          logger.debug('发现设备', device)
          onDeviceFound(device)
        }
      )
        .then(() => {
          // 超时后停止扫描并完成 Promise
          setTimeout(async () => {
            await this.stopScan()
            logger.info('扫描超时,自动停止')
            resolve()
          }, timeoutMs)
        })
        .catch(error => {
          logger.error('扫描设备失败', error)
          reject(new XNoteError(XNoteErrorType.UNKNOWN_ERROR, '扫描设备失败', error))
        })
    })
  }

  /**
   * 停止扫描 (仅原生平台有效)
   */
  async stopScan(): Promise<void> {
    const platformInfo = getPlatformInfo()

    // Web 平台无需停止扫描
    if (platformInfo.runtime === 'web') {
      logger.debug('Web 平台无需停止扫描')
      return
    }

    try {
      await BleClient.stopLEScan()
      logger.info('停止扫描')
    } catch (error) {
      logger.error('停止扫描失败', error)
    }
  }

  // ==================== 设备连接 ====================

  /**
   * 连接设备并完成绑定流程
   * @param deviceId 设备 ID
   * @param bindCode 绑定码 (16字节: 手机号/用户唯一识别码)
   */
  async connectAndBind(deviceId: string, bindCode: string): Promise<void> {
    this.ensureInitialized()

    logger.info('连接设备', { deviceId })

    try {
      // 0. Android 平台: 先断开连接,防止连接失败 (如果设备之前连接过)
      const platformInfo = getPlatformInfo()
      if (platformInfo.runtime === 'android') {
        try {
          logger.info('Android 平台: 先断开连接,防止连接失败')
          await BleClient.disconnect(deviceId)
        } catch (error) {
          // 断开失败不影响后续流程 (可能设备本来就未连接)
          logger.warn('Android 平台断开连接失败 (可能设备本来就未连接)', error)
        }
      }

      // 1. 连接设备
      await BleClient.connect(
        deviceId,
        disconnectedDeviceId => {
          logger.warn('设备断开连接', { deviceId: disconnectedDeviceId })
          this.handleDisconnect(disconnectedDeviceId)
        },
        { timeout: 10000 }
      )

      this.connectedDeviceId = deviceId
      logger.info('设备连接成功', { deviceId })

      // 2. Web 平台: 显式获取服务列表 (触发服务发现)
      if (platformInfo.runtime === 'web') {
        try {
          logger.info('🔍 Web 平台: 开始服务发现')
          const result = await BleClient.getServices(deviceId)
          logger.info('Web 平台: 服务和特征验证通过', result)
          // 添加延迟,确保浏览器完全准备好特征访问
          await this.delay(BIND_DELAY)
        } catch (error) {
          logger.error('Web 平台: 服务发现失败', error)
          throw error
        }
      }

      // 3. 订阅通知特征 (接收响应)
      await this.subscribeNotifications()

      // 4. 获取序列号 (延迟 200ms)
      await this.delay(SERIAL_DELAY)
      const serial = await this.getSerial()
      logger.info('获取序列号', serial)

      // ⚠️ 关键: 协议要求识别到序列号后 5 秒内发送绑定指令,否则设备主动断开
      // 从此处开始计时 5 秒超时
      this.bindTimeout = setTimeout(() => {
        logger.error('绑定超时 (识别序列号后 5 秒内未完成绑定)')
        this.disconnect()
        throw new XNoteError(XNoteErrorType.BIND_TIMEOUT, '绑定超时')
      }, BIND_TIMEOUT) as unknown as number

      // 5. 获取绑定状态 (延迟 1s)
      await this.delay(BIND_DELAY)
      const bindStatus = await this.getBindStatus()
      logger.info('绑定状态', bindStatus)

      // 6. 检查是否已被他人绑定
      if (bindStatus.isBound && !bindCode.startsWith(bindStatus.bindCode)) {
        // 先不处理,所有人都能访问
        await this.disconnect()
        throw new XNoteError(
        	XNoteErrorType.DEVICE_ALREADY_BOUND,
        	`设备已被绑定 (绑定码: ${bindStatus.bindCode})`
        )
      }

      // 7. 如果未绑定,则发送绑定命令
      if (bindStatus.isBound) {
        logger.info('设备已绑定到当前用户,跳过绑定步骤')
      } else {
        await this.bindDevice({ bindCode })
        logger.info('设备绑定成功')
      }

      // 8. 清除绑定超时 (绑定流程已完成)
      this.clearBindTimeout()

      // 9. 设置时间 (设备无网络,需外部同步)
      await this.setTime(new Date())
      logger.info('时间同步成功')

      // 10. 连接优化 (MTU/优先级/RSSI)
      await this.optimizeConnection(deviceId)
    } catch (error) {
      logger.error('连接或绑定失败', error)
      await this.disconnect()
      if (error instanceof XNoteError) {
        throw error
      }
      throw new XNoteError(XNoteErrorType.BIND_FAILED, '连接或绑定失败', error)
    }
  }

  /**
   * 断开设备连接
   */
  async disconnect(): Promise<void> {
    if (!this.connectedDeviceId) {
      logger.warn('未连接设备,跳过断开')
      return
    }

    try {
      // 停止 RSSI 监控
      this.stopRssiMonitoring()

      await BleClient.disconnect(this.connectedDeviceId)
      logger.info('设备已断开', { deviceId: this.connectedDeviceId })
      this.connectedDeviceId = null
      this.clearBindTimeout()
    } catch (error) {
      logger.error('断开设备失败', error)
    }
  }

  /**
   * 检查设备是否已连接
   */
  isConnected(): boolean {
    return this.connectedDeviceId !== null
  }

  /**
   * 连接优化 (MTU/连接优先级/RSSI)
   * 注意: 仅原生平台支持,Web 平台跳过
   */
  private async optimizeConnection(deviceId: string): Promise<void> {
    const platformInfo = getPlatformInfo()

    // Web 平台不支持 MTU、连接优先级、RSSI,直接跳过
    if (platformInfo.runtime === 'web') {
      logger.debug('Web 平台跳过连接优化 (不支持 MTU/RSSI)')
      return
    }

    try {
      // 1. 获取 MTU 并保存最大分包大小 (仅原生平台)
      try {
        this.mtu = await BleClient.getMtu(deviceId)
        this.maxChunkSize = this.mtu - 3
        logger.info('MTU 协商成功', { mtu: this.mtu, maxChunkSize: this.maxChunkSize })
      } catch (error) {
        logger.warn('获取 MTU 失败,使用默认值', { mtu: this.mtu }, error)
      }

      // 2. Android 平台设置连接优先级为平衡模式 (默认)
      // 注意: 数据传输时会临时切换到高优先级
      if (platformInfo.runtime === 'android') {
        try {
          await BleClient.requestConnectionPriority(
            deviceId,
            ConnectionPriority.CONNECTION_PRIORITY_BALANCED
          )
          logger.info('连接优先级设置为平衡模式')
        } catch (error) {
          logger.warn('设置连接优先级失败', error)
        }
      }

      // 3. 读取初始 RSSI
      try {
        this.currentRssi = await BleClient.readRssi(deviceId)
        logger.info('初始信号强度', { rssi: this.currentRssi })
      } catch (error) {
        logger.warn('读取 RSSI 失败', error)
      }

      // 4. 启动 RSSI 监控
      this.startRssiMonitoring()
    } catch (error) {
      logger.warn('连接优化失败,使用默认参数', error)
    }
  }

  /**
   * 启动 RSSI 信号强度监控
   */
  private startRssiMonitoring(): void {
    // Web 平台不支持 RSSI 读取,跳过
    if (getPlatformInfo().runtime === 'web') {
      logger.debug('Web 平台不支持 RSSI 监控,跳过')
      return
    }

    if (this.rssiCheckInterval !== null) {
      return // 已在监控
    }

    this.rssiCheckInterval = setInterval(async () => {
      if (!this.connectedDeviceId) {
        this.stopRssiMonitoring()
        return
      }

      try {
        this.currentRssi = await BleClient.readRssi(this.connectedDeviceId)
        const isWeak = this.currentRssi < -80 // RSSI < -80 dBm 表示信号较弱

        logger.debug('当前信号强度', { rssi: this.currentRssi, isWeak })

        // 发送 RSSI 变化事件
        xnoteEventBus.emit(XNoteEvents.RssiChange, { rssi: this.currentRssi, isWeak })

        // 信号弱时额外记录警告日志
        if (isWeak) {
          logger.warn('设备信号较弱', { rssi: this.currentRssi })
        }
      } catch (error) {
        logger.error('读取 RSSI 失败', error)
      }
    }, 20000) as unknown as number // 每 20 秒检查一次
  }

  /**
   * 停止 RSSI 监控
   */
  private stopRssiMonitoring(): void {
    if (this.rssiCheckInterval !== null) {
      clearInterval(this.rssiCheckInterval)
      this.rssiCheckInterval = null
      logger.debug('已停止 RSSI 监控')
    }
  }

  /**
   * 获取当前 RSSI
   */
  getRssi(): number {
    return this.currentRssi
  }

  /**
   * 获取当前 MTU
   */
  getMtuSize(): number {
    return this.mtu
  }

  /**
   * 设置连接优先级 (仅 Android)
   * @param priority 优先级模式
   *
   * 使用场景:
   * - 文件下载前: 设置为 HIGH,提升传输速度 (3-5x)
   * - 文件下载后: 恢复为 BALANCED,平衡功耗和性能
   */
  async setConnectionPriority(priority: ConnectionPriority): Promise<void> {
    await this.ensureConnected()

    if (getPlatformInfo().runtime !== 'android') {
      logger.debug('连接优先级控制仅支持 Android 平台')
      return
    }

    try {
      await BleClient.requestConnectionPriority(this.connectedDeviceId!, priority)
      const priorityName =
        priority === ConnectionPriority.CONNECTION_PRIORITY_HIGH
          ? '高优先级'
          : priority === ConnectionPriority.CONNECTION_PRIORITY_LOW_POWER
            ? '低优先级'
            : '平衡模式'
      logger.info('连接优先级设置成功', { priority: priorityName })
    } catch (error) {
      logger.error('设置连接优先级失败', error)
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置连接优先级失败', error)
    }
  }

  /**
   * 快速重连设备 (无需扫描,直接使用保存的设备ID连接)
   * @param deviceId 设备 ID
   * @param bindCode 绑定码
   * @throws {XNoteError} QUICK_RECONNECT_FAILED - 快速重连失败
   */
  async quickReconnect(deviceId: string, bindCode: string): Promise<void> {
    this.ensureInitialized()

    const platformInfo = getPlatformInfo()

    // Web 平台暂不支持快速重连 (navigator.bluetooth.getDevices 不可用)
    if (platformInfo.runtime === 'web') {
      logger.error('Web 平台暂不支持快速重连功能')
      throw new XNoteError(
        XNoteErrorType.QUICK_RECONNECT_FAILED,
        'Web 平台暂不支持快速重连,请使用扫描方式连接'
      )
    }

    try {
      logger.info('尝试快速重连', { deviceId })

      // iOS 平台需要先调用 getDevices 获取设备权限
      // Android 可以直接使用 deviceId 连接
      if (platformInfo.runtime === 'ios') {
        logger.info('iOS 平台: 先调用 getDevices 获取设备权限')
        await BleClient.getDevices([deviceId])
      }

      await this.connectAndBind(deviceId, bindCode)
      logger.info('快速重连成功')
    } catch (error) {
      // 如果是已知的 XNoteError,直接抛出
      if (error instanceof XNoteError) {
        logger.error('快速重连失败', { type: error.type, message: error.message })
        throw error
      }
      // 未知错误包装为 QUICK_RECONNECT_FAILED
      logger.error('快速重连失败 (未知错误)', error)
      throw new XNoteError(XNoteErrorType.QUICK_RECONNECT_FAILED, '快速重连失败', error)
    }
  }

  // ==================== 命令发送 ====================

  /**
   * 发送命令并等待单次响应
   *
   * 使用场景: 标准的请求-响应模式 (99% 的命令)
   * - 获取设备信息 (getSerial, getDeviceInfo, getBindStatus)
   * - 设置设备参数 (setTime, setIndicatorLight, setVoiceControl...)
   * - 控制录音状态 (startRecording, stopRecording, pauseRecording...)
   * - 文件操作 (downloadFile, deleteFile, stopDownload)
   * - 设备管理 (formatDevice, factoryReset, bindDevice...)
   *
   * @param cmd 命令码
   * @param data 数据载荷 (可选)
   * @returns 响应载荷
   */
  private async sendCommand(cmd: number, data?: Uint8Array): Promise<Uint8Array> {
    this.ensureConnected()

    const packet = XNoteProtocol.buildCommand(cmd, data)
    const dataView = new DataView(packet.buffer)

    try {
      await BleClient.writeWithoutResponse(
        this.connectedDeviceId!,
        BLE_SERVICE,
        CHAR_WRITE,
        dataView
      )

      logger.info('写入命令成功,等待响应', { cmd: `0x${cmd.toString(16)}` })

      // 等待响应 (通过 CHAR_NOTIFY 回调处理)
      return await this.waitForResponse(cmd)
    } catch (error) {
      logger.error('发送命令失败', { cmd: `0x${cmd.toString(16)}` }, error)
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '发送命令失败', error)
    }
  }

  /**
   * 仅发送命令,不自动等待响应
   *
   * 使用场景: 需要手动处理多次响应的特殊命令
   * - getFileList(): 设备会多次推送文件信息,需循环接收
   *
   * ⚠️ 注意: 调用此方法后,需要手动使用 waitForResponse() 接收响应
   *
   * @param cmd 命令码
   * @param data 数据载荷 (可选)
   */
  private async sendCommandOnly(cmd: number, data?: Uint8Array): Promise<void> {
    this.ensureConnected()

    const packet = XNoteProtocol.buildCommand(cmd, data)
    const dataView = new DataView(packet.buffer)

    try {
      await BleClient.writeWithoutResponse(
        this.connectedDeviceId!,
        BLE_SERVICE,
        CHAR_WRITE,
        dataView
      )

      logger.info('写入命令成功', { cmd: `0x${cmd.toString(16)}` })
    } catch (error) {
      logger.error('发送命令失败', { cmd: `0x${cmd.toString(16)}` }, error)
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '发送命令失败', error)
    }
  }

  /**
   * 等待命令响应
   * @param expectedCmd 期望的命令码
   * @param timeoutMs 超时时间
   */
  private async waitForResponse(expectedCmd: number, timeoutMs = 5000): Promise<Uint8Array> {
    return new Promise((resolve, reject) => {
      const timeout = setTimeout(() => {
        reject(new XNoteError(XNoteErrorType.COMMAND_FAILED, '命令响应超时'))
      }, timeoutMs)

      // 临时存储回调
      const originalCallback = this.handleNotification.bind(this)

      this.handleNotification = (data: Uint8Array) => {
        try {
          // 验证数据包 (失败会抛出 XNoteError)
          XNoteProtocol.validatePacket(data)

          const { command, payload } = XNoteProtocol.extractPacket(data)

          if (command === expectedCmd) {
            clearTimeout(timeout)
            this.handleNotification = originalCallback // 恢复原回调
            resolve(payload)
          }
        } catch (error) {
          // 数据包验证失败时仅记录警告,继续等待
          if (
            error instanceof XNoteError &&
            (error.type === XNoteErrorType.INVALID_PACKET ||
              error.type === XNoteErrorType.CRC_MISMATCH)
          ) {
            logger.warn('数据包验证失败', { type: error.type, message: error.message })
            return
          }
          // 其他错误则终止等待
          clearTimeout(timeout)
          this.handleNotification = originalCallback
          reject(error)
        }
      }
    })
  }

  // ==================== BLE 特征订阅 ====================

  /**
   * 订阅通知特征 (接收命令响应)
   */
  private async subscribeNotifications(): Promise<void> {
    this.ensureConnected()

    try {
      await BleClient.startNotifications(
        this.connectedDeviceId!,
        BLE_SERVICE,
        CHAR_NOTIFY,
        value => {
          const data = new Uint8Array(value.buffer)
          this.handleNotification(data)
        }
      )
      logger.debug('订阅 CHAR_NOTIFY 成功')
    } catch (error) {
      logger.error('订阅 CHAR_NOTIFY 失败', error)
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '订阅通知失败', error)
    }
  }

  /**
   * 处理通知数据
   * 支持分包组装和主动推送处理
   */
  private handleNotification(data: Uint8Array): void {
    // 合并到缓冲区
    this.responseBuffer = this.mergeUint8Arrays(this.responseBuffer, data)

    try {
      // 尝试验证完整数据包 (失败会抛出 XNoteError)
      XNoteProtocol.validatePacket(this.responseBuffer)
    } catch (error) {
      // 数据包不完整或验证失败,等待更多数据
      if (error instanceof XNoteError) {
        logger.debug('数据包验证失败,等待更多数据', {
          type: error.type,
          bufferLength: this.responseBuffer.length
        })
      }
      return
    }

    // 提取命令和载荷
    const { command, payload } = XNoteProtocol.extractPacket(this.responseBuffer)
    logger.debug('收到完整响应', {
      cmd: `0x${command.toString(16)}`,
      payloadLength: payload.length
    })

    // 清空缓冲区
    this.responseBuffer = new Uint8Array(0)

    // 处理主动推送通知
    this.handlePushNotification(command, payload)
  }

  /**
   * 处理设备主动推送通知
   */
  private handlePushNotification(command: number, payload: Uint8Array): void {
    try {
      if (command === CommandEnum.RecordingStart) {
        // 录音开始通知
        const notification = XNoteProtocol.parseRecordingStart(payload)
        logger.info('录音开始', notification)
        xnoteEventBus.emit(XNoteEvents.RecordingStart, notification)
      } else if (command === CommandEnum.RecordingStop) {
        // 录音停止通知
        const notification = XNoteProtocol.parseRecordingStop(payload)
        logger.info('录音停止', notification)
        xnoteEventBus.emit(XNoteEvents.RecordingStop, notification)
      } else if (command === CommandEnum.RecordingPause) {
        // 录音暂停通知
        const notification = XNoteProtocol.parseRecordingPause(payload)
        logger.info('录音暂停', notification)
        xnoteEventBus.emit(XNoteEvents.RecordingPause, notification)
      } else if (command === CommandEnum.RecordingResume) {
        // 录音恢复通知
        const notification = XNoteProtocol.parseRecordingResume(payload)
        logger.info('录音恢复', notification)
        xnoteEventBus.emit(XNoteEvents.RecordingResume, notification)
      } else if (command === CommandEnum.DeviceStatusChange) {
        // 设备状态变化通知
        const notification = XNoteProtocol.parseDeviceStatusChange(payload)
        logger.info('设备状态变化', notification)
        xnoteEventBus.emit(XNoteEvents.DeviceStatusChange, notification)
      } else if (command === CommandEnum.VoiceControlStatus) {
        // 声控状态通知
        const notification = XNoteProtocol.parseVoiceControlStatus(payload)
        logger.info('声控状态', notification)
        xnoteEventBus.emit(XNoteEvents.VoiceControlStatus, notification)
      }
    } catch (error) {
      logger.error('处理推送通知失败', { cmd: `0x${command.toString(16)}` }, error)
    }
  }

  /**
   * 订阅实时录音流 (MP3 格式数据)
   */
  async subscribeRealtimeData(): Promise<void> {
    this.ensureConnected()

    try {
      await BleClient.startNotifications(
        this.connectedDeviceId!,
        BLE_SERVICE,
        CHAR_REALTIME,
        value => {
          const data = new Uint8Array(value.buffer)
          logger.debug('收到实时录音数据', { length: data.length })
          xnoteEventBus.emit(XNoteEvents.RealtimeData, data)
        }
      )
      logger.info('订阅实时录音流成功')
    } catch (error) {
      logger.error('订阅实时录音流失败', error)
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '订阅实时录音流失败', error)
    }
  }

  /**
   * 取消订阅实时录音流
   */
  async unsubscribeRealtimeData(): Promise<void> {
    this.ensureConnected()

    try {
      await BleClient.stopNotifications(this.connectedDeviceId!, BLE_SERVICE, CHAR_REALTIME)
      logger.info('取消订阅实时录音流')
    } catch (error) {
      logger.error('取消订阅实时录音流失败', error)
    }
  }

  // ==================== 设备信息 ====================

  /**
   * 获取设备序列号
   */
  async getSerial(): Promise<SerialInfo> {
    const payload = await this.sendCommand(CommandEnum.GetSerial)
    const serial = new TextDecoder().decode(payload).replace(/\0/g, '')
    return { serial }
  }

  /**
   * 获取设备信息 (存储/电量/录音状态)
   */
  async getDeviceInfo(): Promise<DeviceInfo> {
    const payload = await this.sendCommand(CommandEnum.GetDeviceInfo)
    return XNoteProtocol.parseDeviceInfo(payload)
  }

  /**
   * 获取电池电量 (通过标准 BLE 电池服务)
   */
  async getBatteryLevel(): Promise<number> {
    this.ensureConnected()

    try {
      const value = await BleClient.read(this.connectedDeviceId!, BATTERY_SERVICE, BATTERY_LEVEL)
      const battery = new Uint8Array(value.buffer)[0]!
      logger.debug('电池电量', { battery })
      return battery
    } catch (error) {
      logger.error('读取电池电量失败', error)
      return 0
    }
  }

  // ==================== 绑定管理 ====================

  /**
   * 获取绑定状态
   */
  async getBindStatus(): Promise<BindStatus> {
    const payload = await this.sendCommand(CommandEnum.GetBindStatus)
    return XNoteProtocol.parseBindStatus(payload)
  }

  /**
   * 绑定设备
   */
  async bindDevice(request: BindRequest): Promise<void> {
    // buildBindCommand 会自动处理绑定码长度:
    // - 不足 16 字节: 使用 \0 填充到 16 字节
    // - 超过 16 字节: 截断到 16 字节
    const packet = XNoteProtocol.buildBindCommand(request.bindCode)
    const data = new Uint8Array(packet.buffer).slice(5, -2) // 提取数据部分
    const payload = await this.sendCommand(CommandEnum.BindUnbind, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.BIND_FAILED, '绑定失败')
    }

    logger.info('设备绑定成功', { bindCode: request.bindCode })
    this.clearBindTimeout()
  }

  /**
   * 解绑设备
   */
  async unbindDevice(request: UnbindRequest): Promise<void> {
    const packet = XNoteProtocol.buildUnbindCommand(request.deleteFiles)
    const data = new Uint8Array(packet.buffer).slice(5, -2) // 提取数据部分
    const payload = await this.sendCommand(CommandEnum.BindUnbind, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '解绑失败')
    }

    logger.info('设备解绑成功')
  }

  /**
   * 设置时间 (设备无网络,需外部同步)
   */
  async setTime(date: Date): Promise<void> {
    const packet = XNoteProtocol.buildSetTimeCommand(date)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetTime, data)

    const success = XNoteProtocol.parseSetTimeResponse(payload)
    if (!success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置时间失败')
    }

    logger.info('设置时间成功', { date })
  }

  // ==================== 录音控制 ====================

  /**
   * 主动开启录音
   * @returns 录音开始响应 (包含文件名、类型等信息)
   */
  async startRecording(): Promise<RecordingStartNotification> {
    const packet = XNoteProtocol.buildRecordingStartCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.RecordingStart, data)
    const response = XNoteProtocol.parseRecordingStart(payload)
    logger.info('开启录音成功', response)
    return response
  }

  /**
   * 主动停止录音
   * @returns 录音停止响应 (包含文件名、文件大小、类型、同步标志等信息)
   */
  async stopRecording(): Promise<RecordingStopNotification> {
    const packet = XNoteProtocol.buildRecordingStopCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.RecordingStop, data)
    const response = XNoteProtocol.parseRecordingStop(payload)
    logger.info('停止录音成功', response)
    return response
  }

  /**
   * 暂停录音
   * @returns 录音暂停响应 (包含文件名、类型等信息)
   */
  async pauseRecording(): Promise<RecordingPauseNotification> {
    const packet = XNoteProtocol.buildRecordingPauseCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.RecordingPause, data)
    const response = XNoteProtocol.parseRecordingPause(payload)
    logger.info('暂停录音成功', response)
    return response
  }

  /**
   * 恢复录音
   * @returns 录音恢复响应 (包含文件名、类型等信息)
   */
  async resumeRecording(): Promise<RecordingResumeNotification> {
    const packet = XNoteProtocol.buildRecordingResumeCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.RecordingResume, data)
    const response = XNoteProtocol.parseRecordingResume(payload)
    logger.info('恢复录音成功', response)
    return response
  }

  /**
   * 获取录音信息
   */
  async getRecordingInfo(): Promise<RecordingInfoResponse> {
    const packet = XNoteProtocol.buildGetRecordingInfoCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.GetRecordingInfo, data)
    return XNoteProtocol.parseRecordingInfoResponse(payload)
  }

  // ==================== 设备管理 ====================

  /**
   * 格式化设备 (删除所有文件)
   */
  async formatDevice(): Promise<void> {
    const packet = XNoteProtocol.buildFormatDeviceCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.FormatDevice, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.FORMAT_FAILED, '格式化设备失败')
    }

    logger.info('格式化设备成功')
  }

  /**
   * 恢复出厂设置
   */
  async factoryReset(): Promise<void> {
    const packet = XNoteProtocol.buildFactoryResetCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.FactoryReset, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.FACTORY_RESET_FAILED, '恢复出厂设置失败')
    }

    logger.info('恢复出厂设置成功')
  }

  // ==================== 设备设置 ====================

  /**
   * 设置指示灯
   */
  async setIndicatorLight(enabled: boolean): Promise<void> {
    const packet = XNoteProtocol.buildSetIndicatorLightCommand(enabled)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetIndicatorLight, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置指示灯失败')
    }

    logger.info('设置指示灯成功', { enabled })
  }

  /**
   * 设置USB支持
   */
  async setUSBSupport(enabled: boolean): Promise<void> {
    const packet = XNoteProtocol.buildSetUSBSupportCommand(enabled)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetUSBSupport, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置USB支持失败')
    }

    logger.info('设置USB支持成功', { enabled })
  }

  /**
   * 设置声控开关
   */
  async setVoiceControl(enabled: boolean): Promise<void> {
    const packet = XNoteProtocol.buildSetVoiceControlCommand(enabled)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetVoiceControl, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置声控开关失败')
    }

    logger.info('设置声控开关成功', { enabled })
  }

  /**
   * 设置分段录音时长
   */
  async setSegmentDuration(duration: SegmentDuration): Promise<void> {
    const packet = XNoteProtocol.buildSetSegmentDurationCommand(duration)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetSegmentDuration, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置分段录音时长失败')
    }

    logger.info('设置分段录音时长成功', { duration })
  }

  /**
   * 设置降噪等级
   */
  async setNoiseReduction(level: NoiseReductionLevel): Promise<void> {
    // 参数验证: 降噪等级必须在 0-16 之间
    if (level < NOISE_REDUCTION_MIN || level > NOISE_REDUCTION_MAX) {
      throw new XNoteError(
        XNoteErrorType.INVALID_PARAMETER,
        `降噪等级无效: 必须在 ${NOISE_REDUCTION_MIN}-${NOISE_REDUCTION_MAX} 之间, 实际 ${level}`
      )
    }

    const packet = XNoteProtocol.buildSetNoiseReductionCommand(level)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetNoiseReduction, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置降噪等级失败')
    }

    logger.info('设置降噪等级成功', { level })
  }

  /**
   * 设置手机类型
   */
  async setPhoneType(type: PhoneType): Promise<void> {
    const packet = XNoteProtocol.buildSetPhoneTypeCommand(type)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetPhoneType, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置手机类型失败')
    }

    logger.info('设置手机类型成功', { type })
  }

  /**
   * 设置屏幕常亮
   */
  async setScreenAlwaysOn(enabled: boolean): Promise<void> {
    const packet = XNoteProtocol.buildSetScreenAlwaysOnCommand(enabled)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.SetScreenAlwaysOn, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.COMMAND_FAILED, '设置屏幕常亮失败')
    }

    logger.info('设置屏幕常亮成功', { enabled })
  }

  // ==================== 文件管理 ====================

  /**
   * 获取文件列表 (全量获取)
   */
  async getFileList(): Promise<RecordFile[]> {
    const packet = XNoteProtocol.buildGetFileListCommand()
    const data = new Uint8Array(packet.buffer).slice(5, -2)

    // 仅发送命令,不自动等待响应 (设备会多次推送文件列表,需手动循环接收)
    await this.sendCommandOnly(CommandEnum.GetFileList, data)

    const files: RecordFile[] = []
    let isEnd = false

    // 循环接收文件列表,直到收到结束标志
    while (!isEnd) {
      const payload = await this.waitForResponse(CommandEnum.GetFileList, 10000)

      // 结束标志: 只有1字节且为 0x02
      if (payload.length === 1 && payload[0] === ResponseStatusEnum.FileListEnd) {
        isEnd = true
        break
      }

      // 解析文件信息 (20字节)
      if (payload.length === FILE_INFO_LENGTH) {
        const file = XNoteProtocol.parseFileInfo(payload)

        // 状态 0x02 也表示列表结束(兼容处理)
        if (file.status === ResponseStatusEnum.FileListEnd) {
          isEnd = true
          break
        }

        files.push(file)
      } else {
        logger.warn('文件信息长度异常', { length: payload.length })
      }
    }

    logger.info('获取文件列表', { count: files.length })

    return files
  }

  /**
   * 下载文件
   * @param request 下载请求
   */
  async downloadFile(request: DownloadRequest): Promise<void> {
    if (this.downloadInProgress) {
      throw new XNoteError(XNoteErrorType.DOWNLOAD_FAILED, '已有下载任务进行中')
    }

    logger.info('开始下载文件', request)

    // 重置下载状态
    this.downloadInProgress = true
    this.downloadBuffer = []
    this.downloadReceivedSize = 0
    this.downloadFileName = request.fileName

    try {
      // 1. 订阅离线数据流
      await this.subscribeOfflineData()

      // 2. 发送下载命令
      const packet = XNoteProtocol.buildDownloadFileCommand(
        request.fileName,
        request.seekOffset || 0
      )
      const data = new Uint8Array(packet.buffer).slice(5, -2)
      const payload = await this.sendCommand(CommandEnum.GetFileData, data)

      // 3. 解析下载开始响应
      const { success, fileSize } = XNoteProtocol.parseDownloadStart(payload)
      if (!success) {
        throw new XNoteError(XNoteErrorType.FILE_NOT_FOUND, '文件不存在')
      }

      this.downloadExpectedSize = fileSize
      logger.info('下载开始', { fileName: request.fileName, fileSize })

      // 离线数据流会通过 CHAR_OFFLINE 回调接收
    } catch (error) {
      this.downloadInProgress = false
      logger.error('下载文件失败', error)
      throw new XNoteError(XNoteErrorType.DOWNLOAD_FAILED, '下载文件失败', error)
    }
  }

  /**
   * 订阅离线文件流
   */
  private async subscribeOfflineData(): Promise<void> {
    this.ensureConnected()

    try {
      await BleClient.startNotifications(
        this.connectedDeviceId!,
        BLE_SERVICE,
        CHAR_OFFLINE,
        value => {
          const chunk = new Uint8Array(value.buffer)
          this.handleOfflineDataChunk(chunk)
        }
      )
      logger.debug('订阅离线文件流成功')
    } catch (error) {
      logger.error('订阅离线文件流失败', error)
      throw new XNoteError(XNoteErrorType.DOWNLOAD_FAILED, '订阅离线文件流失败', error)
    }
  }

  /**
   * 处理离线数据分片
   */
  private handleOfflineDataChunk(chunk: Uint8Array): void {
    if (!this.downloadInProgress) {
      return
    }

    this.downloadBuffer.push(chunk)
    this.downloadReceivedSize += chunk.length

    logger.debug('收到数据分片', { length: chunk.length, total: this.downloadReceivedSize })

    // 更新进度
    const progress = {
      fileName: this.downloadFileName,
      received: this.downloadReceivedSize,
      total: this.downloadExpectedSize,
      percentage: Math.min((this.downloadReceivedSize / this.downloadExpectedSize) * 100, 100)
    }
    xnoteEventBus.emit(XNoteEvents.DownloadProgress, progress)

    // 检查是否下载完成
    if (this.downloadReceivedSize >= this.downloadExpectedSize) {
      this.finishDownload()
    }
  }

  /**
   * 完成下载
   */
  private async finishDownload(): Promise<void> {
    logger.info('下载完成', {
      fileName: this.downloadFileName,
      size: this.downloadReceivedSize
    })

    // 合并数据块
    const totalLength = this.downloadBuffer.reduce((sum, chunk) => sum + chunk.length, 0)
    const fileData = new Uint8Array(totalLength)
    let offset = 0
    for (const chunk of this.downloadBuffer) {
      fileData.set(chunk, offset)
      offset += chunk.length
    }

    // 创建 Blob (协议文档: 设备传输的是 MP3 数据)
    const blob = new Blob([fileData], { type: 'audio/mpeg' })

    // 停止订阅离线流
    await this.unsubscribeOfflineData()

    // 重置状态
    this.downloadInProgress = false
    this.downloadBuffer = []
    this.downloadReceivedSize = 0
    this.downloadExpectedSize = 0

    // 发送下载完成事件
    xnoteEventBus.emit(XNoteEvents.DownloadComplete, {
      blob,
      fileName: this.downloadFileName
    })
  }

  /**
   * 停止下载
   */
  async stopDownload(): Promise<void> {
    if (!this.downloadInProgress) {
      return
    }

    const fileName = this.downloadFileName
    this.downloadInProgress = false
    this.downloadBuffer = []
    this.downloadReceivedSize = 0
    this.downloadExpectedSize = 0
    this.downloadFileName = ''

    xnoteEventBus.emit(XNoteEvents.DownloadAborted, {
      fileName,
      reason: 'user_cancelled'
    })

    logger.info('已停止下载')

    try {
      await this.sendCommand(CommandEnum.StopGetFile)
      await this.unsubscribeOfflineData()
    } catch (error) {
      logger.error('停止下载蓝牙清理失败', error)
    }
  }

  /**
   * 取消订阅离线文件流
   */
  private async unsubscribeOfflineData(): Promise<void> {
    this.ensureConnected()

    try {
      await BleClient.stopNotifications(this.connectedDeviceId!, BLE_SERVICE, CHAR_OFFLINE)
      logger.debug('取消订阅离线文件流')
    } catch (error) {
      logger.error('取消订阅离线文件流失败', error)
    }
  }

  /**
   * 删除文件
   */
  async deleteFile(fileName: string): Promise<void> {
    const packet = XNoteProtocol.buildDeleteFileCommand(fileName)
    const data = new Uint8Array(packet.buffer).slice(5, -2)
    const payload = await this.sendCommand(CommandEnum.DeleteFile, data)

    const status = payload[0]!
    if (status !== ResponseStatusEnum.Success) {
      throw new XNoteError(XNoteErrorType.DELETE_FAILED, '删除文件失败')
    }

    logger.info('文件删除成功', { fileName })
  }

  // ==================== 私有辅助方法 ====================

  /**
   * 确保 BLE 已初始化
   */
  public ensureInitialized(): void {
    if (!this.bleInitialized) {
      throw new XNoteError(XNoteErrorType.BLE_NOT_INITIALIZED, 'BLE 未初始化,请先调用 initialize()')
    }
  }

  /**
   * 确保设备已连接
   */
  public ensureConnected(): void {
    if (!this.connectedDeviceId) {
      throw new XNoteError(XNoteErrorType.DEVICE_NOT_CONNECTED, '设备未连接')
    }
  }

  /**
   * 处理设备断开连接
   */
  private handleDisconnect(deviceId: string): void {
    this.connectedDeviceId = null
    this.clearBindTimeout()

    // 清理下载状态 (防止断开时下载状态泄露)
    if (this.downloadInProgress) {
      const fileName = this.downloadFileName
      logger.warn('设备断开连接时下载正在进行,清理下载状态', {
        fileName,
        receivedSize: this.downloadReceivedSize,
        expectedSize: this.downloadExpectedSize
      })

      // 发送下载中止事件
      xnoteEventBus.emit(XNoteEvents.DownloadAborted, {
        fileName,
        reason: 'device_disconnected'
      })

      // 清理下载状态
      this.downloadInProgress = false
      this.downloadBuffer = []
      this.downloadReceivedSize = 0
      this.downloadExpectedSize = 0
      this.downloadFileName = ''
    }

    xnoteEventBus.emit(XNoteEvents.Disconnect, deviceId)
  }

  /**
   * 清除绑定超时
   */
  private clearBindTimeout(): void {
    if (this.bindTimeout !== null) {
      clearTimeout(this.bindTimeout)
      this.bindTimeout = null
    }
  }

  /**
   * 合并两个 Uint8Array
   */
  private mergeUint8Arrays(
    a: Uint8Array<ArrayBuffer>,
    b: Uint8Array<ArrayBufferLike>
  ): Uint8Array<ArrayBuffer> {
    const result = new Uint8Array(a.length + b.length)
    result.set(a, 0)
    result.set(b, a.length)
    return result
  }

  // ==================== 工具方法 ====================

  /**
   * 延迟工具函数
   */
  private delay(ms: number): Promise<void> {
    return new Promise(resolve => setTimeout(resolve, ms))
  }
}

/**
 * 导出单例实例
 */
export const xnoteService = XNoteService.getInstance()
