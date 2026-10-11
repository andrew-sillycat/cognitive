/**
 * 蓝牙耳机服务
 * 封装 bluetooth-headset 插件,提供业务层 API
 */

import type { PluginListenerHandle } from '@capacitor/core'
import { createLogger } from '@dintal/common'
import { getAdapterPlatform } from '@dintal/platform'
import { BluetoothHeadset } from 'bluetooth-headset'

import { BluetoothHeadsetEvents, ErrorMessages } from './constants'
import type {
  BluetoothHeadsetDevice,
  BluetoothPermissionStatus,
  HeadsetButtonEvent,
  HeadsetConnectionEvent,
  InitializeWakeWordOptions,
  StartWakeWordListeningOptions,
  WriteWakeWordAudioOptions,
  WakeWordDetectedEvent,
  WakeWordStatus,
} from './types'
import { BluetoothHeadsetServiceStatus } from './types'

const logger = createLogger('BluetoothHeadsetService')

const unsupportedWakeWordStatus: WakeWordStatus = {
  supported: false,
  initialized: false,
  listening: false,
  platform: 'unknown',
}

/**
 * 蓝牙耳机服务类
 */
export class BluetoothHeadsetService {
	private static instance: BluetoothHeadsetService | null = null

  // ========== 状态 ==========
  private status: BluetoothHeadsetServiceStatus = BluetoothHeadsetServiceStatus.IDLE
  private listeners: PluginListenerHandle[] = []
  private connectedDevices: BluetoothHeadsetDevice[] = []
  private wakeWordStatus: WakeWordStatus = unsupportedWakeWordStatus

  // ========== 事件回调 ==========
  private onConnectedCallback?: (event: HeadsetConnectionEvent) => void
  private onDisconnectedCallback?: (event: HeadsetConnectionEvent) => void
  private onButtonPressedCallback?: (event: HeadsetButtonEvent) => void
  private onWakeWordDetectedCallback?: (event: WakeWordDetectedEvent) => void
  private wakeWordListenerRegistered = false

  private constructor() {
    logger.info('Service initialized')
  }

  /**
   * 获取单例实例
   */
  static getInstance(): BluetoothHeadsetService {
    if (!BluetoothHeadsetService.instance) {
      BluetoothHeadsetService.instance = new BluetoothHeadsetService()
    }
    return BluetoothHeadsetService.instance
  }

  // ========== 基础初始化 ==========

  /**
   * 初始化蓝牙耳机服务。
   */
  async initialize(): Promise<void> {
    if (this.status !== BluetoothHeadsetServiceStatus.IDLE) {
      logger.info('Service already initialized, status:', this.status)
      return
    }

    this.status = BluetoothHeadsetServiceStatus.INITIALIZING
    logger.info('Initializing service...')

    try {
      const platform = getAdapterPlatform()
      if (platform !== 'capacitor') {
        throw new Error(ErrorMessages.NOT_SUPPORTED)
      }

      let permissionStatus = await BluetoothHeadset.checkPermissions()
      logger.info('Current permission status:', permissionStatus)

      const hasPermissions =
        permissionStatus.bluetoothConnect === 'granted' &&
        permissionStatus.bluetoothScan === 'granted'

      if (!hasPermissions) {
        logger.info('Permissions not granted, requesting...')
        permissionStatus = await BluetoothHeadset.requestPermissions()
        logger.info('Permission request result:', permissionStatus)

        const granted =
          permissionStatus.bluetoothConnect === 'granted' &&
          permissionStatus.bluetoothScan === 'granted'

        if (!granted) {
          throw new Error(ErrorMessages.PERMISSION_DENIED)
        }
      } else {
        logger.info('Permissions already granted')
      }

      this.status = BluetoothHeadsetServiceStatus.STOPPED
      logger.info('Service initialized successfully')
    } catch (error) {
      this.status = BluetoothHeadsetServiceStatus.ERROR
      logger.error('Initialization failed:', error)
      throw error
    }
  }

  // ========== 权限管理 ==========

  async checkPermissions(): Promise<BluetoothPermissionStatus> {
    logger.info('Checking Bluetooth permissions...')
    try {
      const result = await BluetoothHeadset.checkPermissions()
      logger.info('Permission status:', result)
      return result
    } catch (error) {
      logger.error('Failed to check permissions:', error)
      throw error
    }
  }

  async requestPermissions(): Promise<BluetoothPermissionStatus> {
    logger.info('Requesting Bluetooth permissions...')
    try {
      const result = await BluetoothHeadset.requestPermissions()
      logger.info('Permission result:', result)
      return result
    } catch (error) {
      logger.error('Failed to request permissions:', error)
      throw error
    }
  }

  // ========== 蓝牙耳机监听 ==========

  async startListening(): Promise<void> {
    if (this.status === BluetoothHeadsetServiceStatus.LISTENING) {
      logger.info(ErrorMessages.ALREADY_LISTENING)
      return
    }

    logger.info('Starting to listen...')

    try {
      await BluetoothHeadset.startListening()
      await this.registerEventListeners()
      await this.getConnectedDevices()

      this.status = BluetoothHeadsetServiceStatus.LISTENING
      logger.info('Started listening successfully')
    } catch (error) {
      this.status = BluetoothHeadsetServiceStatus.ERROR
      logger.error('Failed to start listening:', error)
      throw new Error(ErrorMessages.START_LISTENING_FAILED)
    }
  }

  async getConnectedDevices(): Promise<BluetoothHeadsetDevice[]> {
    try {
      const result = await BluetoothHeadset.getConnectedHeadsets()
      console.log('[BluetoothBattery][service.getConnectedDevices] native result:', result)
      this.connectedDevices = result.devices || []
      console.log('[BluetoothBattery][service.getConnectedDevices] cached devices:', this.connectedDevices)
      return this.connectedDevices
    } catch (error) {
      logger.error('Failed to get connected devices:', error)
      return []
    }
  }

  async refreshAudioSession(): Promise<void> {
    if (this.status !== BluetoothHeadsetServiceStatus.LISTENING) {
      return
    }
    try {
      await BluetoothHeadset.refreshAudioSession()
      logger.info('Audio session refreshed')
    } catch (error) {
      logger.error('Failed to refresh audio session:', error)
    }
  }

  // ========== 本地唤醒（Wake Word） ==========

  async initializeWakeWord(options: InitializeWakeWordOptions): Promise<WakeWordStatus> {
    try {
      logger.info('Initializing wake word...')
      this.wakeWordStatus = await BluetoothHeadset.initializeWakeWord(options)
      return this.wakeWordStatus
    } catch (error) {
      logger.error('Failed to initialize wake word:', error)
      throw new Error(ErrorMessages.WAKE_WORD_INITIALIZATION_FAILED)
    }
  }

  async startWakeWordListening(options?: StartWakeWordListeningOptions): Promise<WakeWordStatus> {
    try {
      logger.info('Starting wake word listening...')
      await this.ensureWakeWordEventListener()
      this.wakeWordStatus = await BluetoothHeadset.startWakeWordListening(options)
      return this.wakeWordStatus
    } catch (error) {
      logger.error('Failed to start wake word listening:', error)
      throw new Error(ErrorMessages.WAKE_WORD_START_FAILED)
    }
  }

  async stopWakeWordListening(): Promise<WakeWordStatus> {
    try {
      logger.info('Stopping wake word listening...')
      this.wakeWordStatus = await BluetoothHeadset.stopWakeWordListening()
      return this.wakeWordStatus
    } catch (error) {
      logger.error('Failed to stop wake word listening:', error)
      throw new Error(ErrorMessages.WAKE_WORD_STOP_FAILED)
    }
  }

  async getWakeWordStatus(): Promise<WakeWordStatus> {
    try {
      this.wakeWordStatus = await BluetoothHeadset.getWakeWordStatus()
      return this.wakeWordStatus
    } catch (error) {
      logger.error('Failed to get wake word status:', error)
      return this.wakeWordStatus
    }
  }

  async writeWakeWordAudio(options: WriteWakeWordAudioOptions): Promise<void> {
    try {
      await BluetoothHeadset.writeWakeWordAudio(options as any)
    } catch (error) {
      logger.error('Failed to write wake word audio:', error)
      throw new Error(ErrorMessages.WAKE_WORD_WRITE_FAILED)
    }
  }

  // ========== 插件事件绑定 ==========

  private async registerEventListeners(): Promise<void> {
    const connectedListener = await BluetoothHeadset.addListener(
      BluetoothHeadsetEvents.CONNECTED,
      (event: HeadsetConnectionEvent) => {
        logger.info('Headset connected:', event)
        console.log('[BluetoothBattery][service.connectedEvent] event:', event)
        const existingIndex = this.connectedDevices.findIndex(
          (device) => device.address === event.device.address,
        )
        if (existingIndex === -1) {
          this.connectedDevices.push(event.device)
        } else {
          this.connectedDevices[existingIndex] = event.device
        }
        this.onConnectedCallback?.(event)
      },
    )
    this.listeners.push(connectedListener)

    const disconnectedListener = await BluetoothHeadset.addListener(
      BluetoothHeadsetEvents.DISCONNECTED,
      (event: HeadsetConnectionEvent) => {
        logger.info('Headset disconnected:', event)
        this.connectedDevices = this.connectedDevices.filter(
          (device) => device.address !== event.device.address,
        )
        this.onDisconnectedCallback?.(event)
      },
    )
    this.listeners.push(disconnectedListener)

    const buttonListener = await BluetoothHeadset.addListener(
      BluetoothHeadsetEvents.BUTTON_PRESSED,
      (event: HeadsetButtonEvent) => {
        logger.info('Button pressed:', event)
        this.onButtonPressedCallback?.(event)
      },
    )
    this.listeners.push(buttonListener)

    await this.ensureWakeWordEventListener()

    logger.info('Event listeners registered')
  }

  private async ensureWakeWordEventListener(): Promise<void> {
    if (this.wakeWordListenerRegistered) return
    const wakeWordListener = await BluetoothHeadset.addListener(
      BluetoothHeadsetEvents.WAKE_WORD_DETECTED,
      (event: WakeWordDetectedEvent) => {
        logger.info('Wake word detected:', event)
        this.onWakeWordDetectedCallback?.(event)
      },
    )
    this.listeners.push(wakeWordListener)
    this.wakeWordListenerRegistered = true
    logger.info('Wake word event listener registered')
  }

  private async removeEventListeners(): Promise<void> {
    for (const listener of this.listeners) {
      await listener.remove()
    }
    this.listeners = []
    this.wakeWordListenerRegistered = false
    await BluetoothHeadset.removeAllListeners()
    logger.info('Event listeners removed')
  }

  // ========== 外部回调注册 ==========

  onConnected(callback: (event: HeadsetConnectionEvent) => void): void {
    this.onConnectedCallback = callback
  }

  onDisconnected(callback: (event: HeadsetConnectionEvent) => void): void {
    this.onDisconnectedCallback = callback
  }

  onButtonPressed(callback: (event: HeadsetButtonEvent) => void): void {
    this.onButtonPressedCallback = callback
  }

  onWakeWordDetected(callback: (event: WakeWordDetectedEvent) => void): void {
    this.onWakeWordDetectedCallback = callback
  }

  // ========== 状态查询 ==========

  getStatus(): BluetoothHeadsetServiceStatus {
    return this.status
  }

  getCurrentWakeWordStatus(): WakeWordStatus {
    return this.wakeWordStatus
  }

  getCurrentDevices(): BluetoothHeadsetDevice[] {
    return [...this.connectedDevices]
  }

  // ========== 销毁 ==========

  async destroy(): Promise<void> {
    logger.info('Destroying service...')

    if (this.status === BluetoothHeadsetServiceStatus.LISTENING) {
      try {
        await this.removeEventListeners()
        await BluetoothHeadset.stopListening()
      } catch (error) {
        logger.error('Failed to stop listening during destroy:', error)
      }
    }

    try {
      await BluetoothHeadset.stopWakeWordListening()
    } catch (error) {
      logger.warn('Failed to stop wake word during destroy:', error)
    }

    this.onConnectedCallback = undefined
    this.onDisconnectedCallback = undefined
    this.onButtonPressedCallback = undefined
    this.onWakeWordDetectedCallback = undefined

    this.connectedDevices = []
    this.wakeWordStatus = unsupportedWakeWordStatus
    this.status = BluetoothHeadsetServiceStatus.IDLE

    logger.info('Service destroyed')
  }
}

/**
 * 蓝牙耳机服务单例实例
 */
export const bluetoothHeadsetService = BluetoothHeadsetService.getInstance()
