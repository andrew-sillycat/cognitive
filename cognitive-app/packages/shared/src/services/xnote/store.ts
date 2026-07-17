/**
 * X Note 录音笔 Store
 * 管理录音笔设备状态、文件列表、下载进度等
 */

import { ConnectionPriority } from '@capacitor-community/bluetooth-le'
import { Directory } from '@capacitor/filesystem'
import { createLogger } from '@dintal/common'
import { fileSystem, getAdapterPlatform, getPlatformInfo } from '@dintal/platform'
import { defineStore } from 'pinia'
import {
  PhoneTypeEnum,
  RecordingStatusEnum,
  type SegmentDuration,
  USBStatusEnum
} from './constants'
import { XNoteEvents, xnoteEventBus } from './events'
import { xnoteService } from './service'
import type {
  BleDevice,
  DeviceInfo,
  DeviceStatusChangeNotification,
  DownloadProgress,
  RecordFile,
  RecordingPauseNotification,
  RecordingResumeNotification,
  RecordingStartNotification,
  RecordingStopNotification,
  VoiceControlStatusNotification
} from './types'
import { XNoteError, XNoteErrorType } from './types'

const logger = createLogger('XNoteStore')

/**
 * 连接状态枚举
 */
export const ConnectionStatusEnum = {
  /** 未连接 */
  Disconnected: 'disconnected',
  /** 连接中 */
  Connecting: 'connecting',
  /** 已连接 */
  Connected: 'connected'
} as const

export type ConnectionStatus = (typeof ConnectionStatusEnum)[keyof typeof ConnectionStatusEnum]

/**
 * 文件 Blob 缓存项
 */
interface FileBlobCache {
	/** 文件名 */
	fileName: string
	/** Blob 对象 (懒加载,可能为 null) */
	blob: Blob | null
	/** Blob URL (用于播放) */
	blobUrl: string
	/** 本地文件路径 (仅 Capacitor 平台) */
	localPath?: string
	/** 文件元数据 (从 readdir 获取) */
	fileInfo?: {
		/** 文件大小 (字节) */
		size: number
		/** 修改时间 (毫秒时间戳) */
		mtime: number
		/** 文件 URI */
		uri: string
	}
}

/**
 * Store State 接口
 */
interface XNoteState {
  // BLE 初始化状态
  bleInitialized: boolean
  bleEnabled: boolean

  // 连接状态
  connectionStatus: ConnectionStatus
  connectedDevice: BleDevice | null
  isUsbConnected: boolean

  // 设备信息 (完整51字节)
  deviceInfo: DeviceInfo | null
  serialNumber: string

  // 扫描状态
  isScanning: boolean
  scannedDevices: BleDevice[]

  // 上次连接设备 (用于快速重连)
  lastConnectedDevice: BleDevice | null

  // 文件列表
  fileList: RecordFile[]
  fileListLoading: boolean

  // 文件 Blob 缓存 (防止重复下载)
  fileBlobList: FileBlobCache[]

  // 下载状态
  downloadProgress: DownloadProgress | null

  // 录音状态
  currentRecording: RecordingStartNotification | null
  isRecording: boolean

  // 是否正在订阅实时录音数据
  realtimeDataEnabled: boolean

  // 实时录音数据取消监听函数
  realtimeDataOffFn: (() => void) | null
}

/**
 * X Note 录音笔 Store
 */
export const useXNoteStore = defineStore('xnote', {
  // ==================== State ====================
  state: (): XNoteState => ({
    // BLE 初始化状态
    bleInitialized: false,
    bleEnabled: false,

    // 连接状态
    connectionStatus: ConnectionStatusEnum.Disconnected,
    connectedDevice: null,
    isUsbConnected: false,

    // 设备信息
    deviceInfo: null,
    serialNumber: '',

    // 扫描状态
    isScanning: false,
    scannedDevices: [],

    // 上次连接设备
    lastConnectedDevice: null,

    // 文件列表
    fileList: [],
    fileListLoading: false,

    // 文件 Blob 缓存
    fileBlobList: [],

    // 下载状态
    downloadProgress: null,

    // 录音状态
    currentRecording: null,
    isRecording: false,

    // 是否正在订阅实时录音数据
    realtimeDataEnabled: false,

    // 实时录音数据取消监听函数
    realtimeDataOffFn: null
  }),

  // ==================== Getters ====================
  getters: {
    /**
     * 是否已连接
     */
    isConnected: (state): boolean => state.connectionStatus === ConnectionStatusEnum.Connected,

    /**
     * 是否正在连接
     */
    isConnecting: (state): boolean => state.connectionStatus === ConnectionStatusEnum.Connecting,

    /**
     * 电池电量
     */
    batteryLevel: (state): number => state.deviceInfo?.battery || 0,

    /**
     * 存储空间使用率 (%)
     */
    storageUsagePercent: (state): number => {
      if (!state.deviceInfo) {
        return 0
      }
      const { totalSpace, freeSpace } = state.deviceInfo
      return Math.round(((totalSpace - freeSpace) / totalSpace) * 100)
    },

    /**
     * 可用空间 (GB)
     */
    freeSpaceGB: (state): number => {
      if (!state.deviceInfo) {
        return 0
      }
      // freeSpace 是 MB, 转换为 GB
      return Number((state.deviceInfo.freeSpace / 1024).toFixed(2))
    },

    /**
     * 总空间 (GB)
     */
    totalSpaceGB: (state): number => {
      if (!state.deviceInfo) {
        return 0
      }
      // totalSpace 是 MB, 转换为 GB
      return Number((state.deviceInfo.totalSpace / 1024).toFixed(2))
    },

    /**
     * 下载进度百分比
     */
    downloadPercent: (state): number => {
      return state.downloadProgress?.percentage || 0
    },

    /**
     * 是否正在下载
     */
    isDownloading: (state): boolean => state.downloadProgress !== null
  },

	// ==================== Actions ====================
	actions: {
		// ==================== 本地缓存初始化 ====================

		/**
		 * 初始化本地文件缓存 (仅 Capacitor 平台)
		 * 从 xnote/ 目录加载已下载的文件列表
		 */
		async initializeLocalCache(): Promise<void> {
			const platform = getAdapterPlatform()

			// 仅在 Capacitor 平台执行
			if (platform !== 'capacitor') {
				logger.debug('非 Capacitor 平台，跳过本地缓存初始化')
				return
			}

			try {
				// 确保 xnote 目录存在
				await fileSystem.mkdir!('xnote', Directory.Data, true)

				// 读取目录下的所有文件
				const files = await fileSystem.readdir!('xnote', Directory.Data)

				// 初始化缓存列表 (记录 localPath 和 fileInfo，Blob 懒加载)
				this.fileBlobList = files
					.filter(file => file.type === 'file' && file.name.endsWith('.mp3'))
					.map(file => ({
						fileName: file.name.replace('.mp3', ''), // 移除 .mp3 后缀
						blob: null, // 懒加载
						blobUrl: '',
						localPath: `xnote/${file.name}`,
						fileInfo: {
							size: file.size,
							mtime: file.mtime,
							uri: file.uri
						}
					}))

				logger.info('本地缓存初始化完成', {
					platform,
					count: this.fileBlobList.length
				})
			} catch (error) {
				logger.error('本地缓存初始化失败', error)
				// 初始化失败不影响应用运行，继续使用
			}
		},

		// ==================== BLE 初始化 ====================

		/**
		 * 初始化 BLE
		 */
		async initialize(): Promise<void> {
      if (this.bleInitialized) {
        logger.info('BLE 已初始化')
        return
      }

      try {
        await xnoteService.initialize()
        this.bleInitialized = true
      } catch (error) {
        logger.error('BLE 初始化失败', error)
        this.bleInitialized = false
        throw error
      }
    },

    /**
     * 检查并请求启用 BLE
     * 注意: requestEnable() 仅 Android 支持
     */
    async ensureEnabled(): Promise<void> {
      try {
        await this.initialize()
        this.bleEnabled = await xnoteService.isEnabled()
        if (!this.bleEnabled) {
          const platformInfo = getPlatformInfo()

          // 仅 Android 支持 requestEnable
          if (platformInfo.runtime === 'android') {
            logger.info('BLE 未启用，请求启用')
            await xnoteService.requestEnable()
            this.bleEnabled = await xnoteService.isEnabled()
          } else {
            // iOS/Web 需要用户手动在系统设置中启用
            const errorType =
              platformInfo.runtime === 'ios'
                ? XNoteErrorType.BLE_NOT_ENABLED_IOS
                : XNoteErrorType.BLE_NOT_ENABLED_WEB
            logger.error('BLE 未启用', { platform: platformInfo.runtime })
            throw new XNoteError(errorType)
          }
        }
      } catch (error) {
        logger.error('检查 BLE 状态失败', error)
        throw error
      }
    },

    // ==================== 设备扫描 ====================

    /**
     * 开始扫描设备
     */
    async startScan(timeoutMs = 10000): Promise<void> {
      try {
        await this.ensureEnabled()

        this.isScanning = true
        this.scannedDevices = []

        // 等待扫描真正结束 (Web 平台立即完成,原生平台超时后完成)
        await xnoteService.scanDevices(timeoutMs, (device: BleDevice) => {
          // 去重
          const exists = this.scannedDevices.some(d => d.deviceId === device.deviceId)
          if (!exists) {
            this.scannedDevices.push(device)
          }
        })
      } catch (error) {
        logger.error('扫描失败', error)
        throw error
      } finally {
        // 扫描结束后立即设置状态 (无论成功或失败)
        this.isScanning = false
        logger.info('扫描结束', { deviceCount: this.scannedDevices.length })
      }
    },

    /**
     * 停止扫描
     */
    async stopScan(): Promise<void> {
      if (!this.isScanning) {
        return
      }

      await xnoteService.stopScan()
      this.isScanning = false
      logger.info('停止扫描')
    },

    // ==================== 设备连接 ====================

    /**
     * 连接设备并绑定
     */
    async connect(device: BleDevice, bindCode: string): Promise<void> {
      try {
        await this.ensureEnabled()

        this.connectionStatus = ConnectionStatusEnum.Connecting

        // ⚠️ 修复: 不要在 connectAndBind 之前设置监听器
        // 原因与 quickReconnect 相同:
        // - Android 平台会主动 BleClient.disconnect() 清理旧连接
        // - 可能触发旧连接的断开回调 → handleDisconnect() → reset() 清空监听器
        // - 保持与 quickReconnect 一致的安全模式
        //
        // 正确的顺序:
        // 1. connectAndBind() → 可能触发 disconnect → 清空旧监听器 (无影响)
        // 2. setupEventListeners() → 注册新监听器 ✅

        // 连接并绑定
        await xnoteService.connectAndBind(device.deviceId, bindCode)

        this.connectedDevice = device
        // 保存上次连接设备信息 (用于快速重连)
        this.lastConnectedDevice = device

        logger.info('设备连接成功 (BLE 层)', device)

        // 延迟 500ms 后设置事件监听器,确保旧连接的断开回调已完全处理
        // 防止竞态条件: Android 平台 disconnect() 可能触发异步回调 → reset() 清空监听器
        await new Promise(resolve => setTimeout(resolve, 500))

        // 连接成功后再设置事件监听器 (此时旧连接已断开,不会触发 reset)
        this.setupEventListeners()

        // 获取设备信息
        await this.fetchDeviceInfo()

        // 设置手机类型
        await this.setPhoneType()

        // 所有初始化命令完成后,才标记为已连接
        // 避免外部监听 isConnected 触发并行蓝牙通信
        this.connectionStatus = ConnectionStatusEnum.Connected
        logger.info('设备连接完成 (应用层)', device)
      } catch (error) {
        this.handleDisconnect()
        logger.error('连接或绑定失败', error)
        throw error
      }
    },

    /**
     * 快速重连上次连接的设备
     * @param bindCode 绑定码 (必须从外部传入)
     * @returns 是否成功重连
     */
    async quickReconnect(bindCode: string): Promise<boolean> {
      if (!this.lastConnectedDevice) {
        logger.warn('没有上次连接设备信息，无法快速重连')
        return false
      }

      try {
        await this.ensureEnabled()

        this.connectionStatus = ConnectionStatusEnum.Connecting

        // ⚠️ 修复: 不要在 quickReconnect 之前设置监听器
        // 因为 quickReconnect 内部会调用 BleClient.disconnect(),触发旧连接的断开回调
        // 导致 handleDisconnect() → xnoteEventBus.reset() 清空监听器
        //
        // 原来的顺序 (有问题):
        // 1. setupEventListeners() ✅ 注册监听器
        // 2. xnoteService.quickReconnect()
        //    └─> BleClient.disconnect() → handleDisconnect() → reset() ❌ 清空监听器
        //
        // 正确的顺序:
        // 1. xnoteService.quickReconnect() → BleClient.disconnect() → 清空旧监听器 (无影响)
        // 2. setupEventListeners() ✅ 注册新监听器

        // 使用 service 的 quickReconnect
        await xnoteService.quickReconnect(this.lastConnectedDevice.deviceId, bindCode)

        this.connectedDevice = this.lastConnectedDevice

        logger.info('快速重连成功 (BLE 层)', this.lastConnectedDevice)

        // 延迟 500ms 后设置事件监听器,确保旧连接的断开回调已完全处理
        // 防止竞态条件: Android 平台 disconnect() 可能触发异步回调 → reset() 清空监听器
        await new Promise(resolve => setTimeout(resolve, 500))

        // 重连成功后再设置事件监听器 (此时旧连接已断开,不会触发 reset)
        this.setupEventListeners()

        // 获取设备信息
        await this.fetchDeviceInfo()

        // 设置手机类型
        await this.setPhoneType()

        // 所有初始化命令完成后,才标记为已连接
        // 避免外部监听 isConnected 触发并行蓝牙通信
        this.connectionStatus = ConnectionStatusEnum.Connected
        logger.info('快速重连完成 (应用层)', this.lastConnectedDevice)

        return true
      } catch (error) {
        this.handleDisconnect()
        logger.error('快速重连失败', error)
        throw error
      }
    },

    /**
     * 断开设备连接
     */
    async disconnect(): Promise<void> {
      await xnoteService.disconnect()
      this.handleDisconnect()
    },

    /**
     * 设置事件监听器
     * @private
     */
    setupEventListeners(): void {
      // 先清理旧监听器,防止重复注册
      xnoteEventBus.reset()

      // 再注册新监听器
      xnoteEventBus.on(XNoteEvents.Disconnect, (deviceId: string) => {
        logger.warn('设备断开连接', { deviceId })
        this.handleDisconnect()
      })

      xnoteEventBus.on(XNoteEvents.RecordingStart, (notification: RecordingStartNotification) => {
        logger.info('录音开始', notification)
        this.currentRecording = notification
        this.isRecording = true
      })

      xnoteEventBus.on(XNoteEvents.RecordingStop, (notification: RecordingStopNotification) => {
        logger.info('录音停止', notification)
        this.isRecording = false

        // 如果需要同步,则刷新文件列表
        if (notification.needSync) {
          logger.info('录音停止,需要同步文件列表')

          // 检查连接状态,如果已断开则跳过
          if (!this.isConnected) {
            logger.warn('设备已断开连接,跳过文件列表刷新')
            return
          }

          this.fetchFileList()
        }
      })

      xnoteEventBus.on(XNoteEvents.RecordingPause, (notification: RecordingPauseNotification) => {
        logger.info('录音暂停', notification)
      })

      xnoteEventBus.on(XNoteEvents.RecordingResume, (notification: RecordingResumeNotification) => {
        logger.info('录音恢复', notification)
      })

      xnoteEventBus.on(
        XNoteEvents.DeviceStatusChange,
        (notification: DeviceStatusChangeNotification) => {
          logger.info('设备状态变化', notification)
          // 使用通知数据更新设备信息 (而不是重新获取)
          this.updateDeviceInfoFromNotification(notification)
        }
      )

      xnoteEventBus.on(
        XNoteEvents.VoiceControlStatus,
        (notification: VoiceControlStatusNotification) => {
          logger.info('声控状态', notification)
        }
      )
    },

		/**
		 * 处理设备断开连接
		 * @private
		 */
		handleDisconnect(): void {
			// ⚠️ 关键修复: 先清理事件监听,避免状态变化触发组件 watch
			// 这样可以防止 isRecording 从 true→false 触发组件的录音停止逻辑
			xnoteEventBus.reset()

			// 再清理状态 (此时不会触发任何事件监听器)
			this.connectionStatus = ConnectionStatusEnum.Disconnected
			this.connectedDevice = null
			this.deviceInfo = null
			this.serialNumber = ''
			this.isUsbConnected = false
			this.scannedDevices = []
			this.fileList = []

			// 释放 Blob URL 避免内存泄漏 (保留 localPath 缓存记录)
			this.fileBlobList.forEach(item => {
				if (item.blobUrl) {
					URL.revokeObjectURL(item.blobUrl)
					item.blobUrl = ''
				}
				// 清空内存中的 Blob，保留 localPath
				item.blob = null
			})

			this.currentRecording = null
			this.isRecording = false
			this.downloadProgress = null

			logger.info('设备已断开,清理完成 (保留本地缓存记录)')
		},

    /**
     * 通过通知更新设备信息 (部分字段)
     * @private
     */
    updateDeviceInfoFromNotification(notification: DeviceStatusChangeNotification): void {
      if (!this.deviceInfo) {
        return
      }

      // 只更新通知中包含的字段
      this.deviceInfo = {
        ...this.deviceInfo,
        chargingStatus: notification.chargingStatus,
        battery: notification.battery,
        usbSupport: notification.usbSupport,
        mode: notification.mode,
        powerSaveTimeout: notification.powerSaveTimeout,
        noiseReduction: notification.noiseReduction,
        voiceControl: notification.voiceControl,
        indicatorLight: notification.indicatorLight,
        segmentDuration: notification.segmentDuration,
        screenAlwaysOn: notification.screenAlwaysOn,
        usbStatus: notification.usbStatus
      }

      // 更新 USB 连接状态
      this.isUsbConnected = notification.usbStatus === USBStatusEnum.Connected

      logger.debug('设备信息已从通知更新', this.deviceInfo)
    },

    // ==================== 设备信息 ====================

    /**
     * 获取设备信息
     */
    async fetchDeviceInfo(): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        // BLE 命令必须串行执行,避免响应混乱
        const serial = await xnoteService.getSerial()
        const info = await xnoteService.getDeviceInfo()

        this.serialNumber = serial.serial
        this.deviceInfo = info
        this.isRecording = info.recordingStatus !== RecordingStatusEnum.Idle
        this.isUsbConnected = info.usbStatus === USBStatusEnum.Connected

        logger.info('设备信息获取成功', { serial: serial.serial, info })
      } catch (error) {
        logger.error('获取设备信息失败', error)
        throw error
      }
    },

    // ==================== 文件管理 ====================

    /**
     * 获取文件列表 (全量获取)
     */
    async fetchFileList(): Promise<void> {
      if (this.fileListLoading) {
        logger.warn('文件列表正在加载中')
        return
      }

      this.fileListLoading = true

      try {
        await xnoteService.ensureConnected()

        const files = await xnoteService.getFileList()
        this.fileList = files

        logger.info('文件列表加载成功', { count: files.length })
      } catch (error) {
        logger.error('加载文件列表失败', error)
        throw error
      } finally {
        this.fileListLoading = false
      }
    },

		/**
		 * 下载文件到内存并返回文件信息
		 * @param fileName 文件名
		 * @returns 文件信息 { fileName, blob, blobUrl }
		 */
		async downloadFile(fileName: string): Promise<FileBlobCache> {
			const platform = getAdapterPlatform()
			const isCapacitor = platform === 'capacitor'

			try {
				// 1. 检查内存缓存
				const cached = this.fileBlobList.find(item => item.fileName === fileName)

				// 2. 如果有内存缓存且 Blob 已加载，直接返回（最快）
				if (cached?.blob) {
					logger.info('使用内存缓存的文件', { fileName })
					return cached
				}

				// 3. 如果有本地文件路径，从本地加载（次快）
				if (cached?.localPath && isCapacitor) {
					logger.info('从本地加载文件', { fileName, localPath: cached.localPath })

					try {
						const blob = await fileSystem.readFile!(cached.localPath, Directory.Data)

						// 创建 Blob URL
						const blobUrl = URL.createObjectURL(blob)

						// 更新缓存
						cached.blob = blob
						cached.blobUrl = blobUrl

						logger.info('本地文件加载成功', { fileName, size: blob.size })
						return cached
					} catch (error) {
						// 本地文件读取失败，继续从蓝牙设备下载（会自动覆盖本地文件）
						logger.warn('本地文件读取失败，将从设备重新下载', { fileName, error })
					}
				}

				// 4. 从蓝牙设备下载文件（最慢）
				logger.info('开始从设备下载文件', { fileName })

				// 确保设备已连接
				await xnoteService.ensureConnected()

				// 设置连接优先级为高 (提升传输速度 3-5x, 仅 Android 有效)
				try {
					await xnoteService.setConnectionPriority(ConnectionPriority.CONNECTION_PRIORITY_HIGH)
					logger.info('已设置连接优先级为高 (下载优化)')
				} catch (error) {
					logger.warn('设置连接优先级失败，继续下载', error)
				}

				// 注册下载进度监听
				const progressOff = xnoteEventBus.on(
					XNoteEvents.DownloadProgress,
					(progress: DownloadProgress) => {
						this.downloadProgress = progress
						logger.debug('下载进度', progress)
					}
				)

				// 等待下载完成
				const blob = await new Promise<Blob>((resolve, reject) => {
					const completeOff = xnoteEventBus.once(XNoteEvents.DownloadComplete, ({ blob }) => {
						this.downloadProgress = null
						resolve(blob)
					})

					// 监听下载中止事件 (设备断开连接)
					const abortedOff = xnoteEventBus.once(
						XNoteEvents.DownloadAborted,
						({ fileName: abortedFileName, reason }) => {
							// 只处理当前文件的下载中止
							if (abortedFileName === fileName) {
								progressOff()
								completeOff()
								this.downloadProgress = null
								reject(new XNoteError(XNoteErrorType.DOWNLOAD_FAILED, `下载中止: ${reason}`))
							}
						}
					)

					// 开始下载
					xnoteService.downloadFile({ fileName }).catch(error => {
						progressOff()
						completeOff()
						abortedOff()
						this.downloadProgress = null
						reject(error)
					})

					// 超时处理 (600秒)
					setTimeout(() => {
						progressOff()
						completeOff()
						abortedOff()
						this.downloadProgress = null
						reject(new XNoteError(XNoteErrorType.DOWNLOAD_FAILED, '下载超时'))
					}, 600000)
				})

				// 5. 创建 Blob URL
				const blobUrl = URL.createObjectURL(blob)

				// 6. 保存到本地 (仅 Capacitor 平台)
				let localPath: string | undefined

				if (isCapacitor) {
					try {
						// 保存文件到本地（recursive: true 会自动创建目录）
						const saveResult = await fileSystem.saveFile(blob, {
							filename: `xnote/${fileName}.mp3`,
							directory: Directory.Data,
							mimeType: 'audio/mpeg'
						})

						if (saveResult.success) {
							localPath = `xnote/${fileName}.mp3`
							logger.info('文件已保存到本地', { fileName, localPath, uri: saveResult.uri })
						} else {
							logger.warn('文件保存到本地失败', { fileName, error: saveResult.error })
						}
					} catch (error) {
						// 本地保存失败不影响下载流程
						logger.warn('文件保存到本地失败（继续使用内存缓存）', error)
					}
				}

				// 7. 更新或添加到缓存列表
				if (cached) {
					// 缓存已存在，更新 Blob 和 localPath
					cached.blob = blob
					cached.blobUrl = blobUrl
					if (localPath) {
						cached.localPath = localPath
					}
					logger.info('文件下载完成（更新缓存）', { fileName, size: blob.size, hasLocalPath: !!localPath })
				} else {
					// 缓存不存在，新增
					this.fileBlobList.push({ fileName, blob, blobUrl, localPath })
					logger.info('文件下载完成（新增缓存）', { fileName, size: blob.size, hasLocalPath: !!localPath })
				}

				// 8. 恢复连接优先级为平衡模式 (节省功耗, 仅 Android 有效)
				try {
					await xnoteService.setConnectionPriority(ConnectionPriority.CONNECTION_PRIORITY_BALANCED)
					logger.info('已恢复连接优先级为平衡模式 (下载完成)')
				} catch (error) {
					logger.warn('恢复连接优先级失败', error)
				}

				return { fileName, blob, blobUrl, localPath }
      } catch (error) {
        this.downloadProgress = null

        // 下载失败时也要恢复连接优先级
        try {
          await xnoteService.setConnectionPriority(ConnectionPriority.CONNECTION_PRIORITY_BALANCED)
          logger.info('下载失败，已恢复连接优先级为平衡模式')
        } catch (err) {
          logger.warn('恢复连接优先级失败', err)
        }

        logger.error('下载文件失败', error)
        throw error
      }
    },

    /**
     * 停止下载
     */
    async stopDownload(): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.stopDownload()
        this.downloadProgress = null
      } catch (error) {
        logger.error('停止下载失败', error)
        throw error
      }
    },

		/**
		 * 删除文件
		 */
		async deleteFile(fileName: string): Promise<void> {
			const platform = getAdapterPlatform()
			const isCapacitor = platform === 'capacitor'

			try {
				await xnoteService.ensureConnected()

				await xnoteService.deleteFile(fileName)
				logger.info('设备文件删除成功', { fileName })

				// 从列表中移除
				this.fileList = this.fileList.filter(file => file.name !== fileName)

				// 从缓存中移除
				const cacheIndex = this.fileBlobList.findIndex(item => item.fileName === fileName)
				if (cacheIndex !== -1) {
					const cachedItem = this.fileBlobList[cacheIndex]!

					// 释放 Blob URL
					if (cachedItem.blobUrl) {
						URL.revokeObjectURL(cachedItem.blobUrl)
					}

					// 删除本地文件 (仅 Capacitor 平台)
					if (cachedItem.localPath && isCapacitor) {
						try {
							await fileSystem.deleteFile!(cachedItem.localPath, Directory.Data)
							logger.info('本地文件删除成功', { fileName, localPath: cachedItem.localPath })
						} catch (error) {
							logger.warn('本地文件删除失败', { fileName, error })
						}
					}

					this.fileBlobList.splice(cacheIndex, 1)
				}

				logger.info('文件删除完成', { fileName })
			} catch (error) {
				logger.error('删除文件失败', error)
				throw error
			}
		},

    // ==================== 实时录音 ====================

    /**
     * 订阅实时录音数据
     */
    async subscribeRealtimeData(callback: (data: Uint8Array) => void): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        this.realtimeDataOffFn = xnoteEventBus.on(XNoteEvents.RealtimeData, callback)
        await xnoteService.subscribeRealtimeData()
        this.realtimeDataEnabled = true
        logger.info('订阅实时录音数据成功')
      } catch (error) {
        logger.error('订阅实时录音数据失败', error)
        throw error
      }
    },

    /**
     * 取消订阅实时录音数据
     */
    async unsubscribeRealtimeData(): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.unsubscribeRealtimeData()
        if (this.realtimeDataOffFn) {
          this.realtimeDataOffFn()
          this.realtimeDataOffFn = null
        }
        this.realtimeDataEnabled = false
        logger.info('取消订阅实时录音数据')
      } catch (error) {
        logger.error('取消订阅实时录音数据失败', error)
        throw error
      }
    },

    // ==================== 解绑设备 ====================

    /**
     * 解绑设备
     */
    async unbindDevice(deleteFiles = false): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.unbindDevice({ deleteFiles })
        logger.info('设备解绑成功', { deleteFiles })

        // 解绑后断开连接
        await this.disconnect()
      } catch (error) {
        logger.error('解绑设备失败', error)
        throw error
      }
    },

    // ==================== 设备管理 ====================

    /**
     * 格式化设备
     */
    async formatDevice(): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.formatDevice()
        logger.info('格式化设备成功')

        // 格式化后刷新文件列表
        await this.fetchFileList()
      } catch (error) {
        logger.error('格式化设备失败', error)
        throw error
      }
    },

    // ==================== 设备设置 ====================

    /**
     * 设置 USB 支持
     */
    async setUSBSupport(enabled: boolean): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.setUSBSupport(enabled)
        logger.info('设置 USB 支持成功', { enabled })
      } catch (error) {
        logger.error('设置 USB 支持失败', error)
        throw error
      }
    },

    /**
     * 设置分段录音时长
     */
    async setSegmentDuration(duration: SegmentDuration): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.setSegmentDuration(duration)
        logger.info('设置分段录音时长成功', { duration })
      } catch (error) {
        logger.error('设置分段录音时长失败', error)
        throw error
      }
    },

    /**
     * 设置降噪级别
     */
    async setNoiseReduction(level: number): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.setNoiseReduction(level)
        logger.info('设置降噪级别成功', { level })
      } catch (error) {
        logger.error('设置降噪级别失败', error)
        throw error
      }
    },

    /**
     * 设置手机类型
     * @param type 手机类型
     */
    async setPhoneType(): Promise<void> {
      try {
        const platformInfo = getPlatformInfo()

        // 只在原生移动环境设置手机类型
        if (!platformInfo.isNative || !platformInfo.isMobile) {
          logger.debug('非原生移动环境，跳过设置手机类型', {
            runtime: platformInfo.runtime,
            isNative: platformInfo.isNative,
            isMobile: platformInfo.isMobile
          })
          return
        }

        // 根据运行时平台设置手机类型
        const phoneType = platformInfo.runtime === 'ios' ? PhoneTypeEnum.iOS : PhoneTypeEnum.Android

        await xnoteService.setPhoneType(phoneType)
        logger.info('设置手机类型成功', { runtime: platformInfo.runtime, phoneType })
      } catch (error) {
        // 设置手机类型失败不影响连接，只记录错误
        logger.warn('设置手机类型失败', error)
      }
    },

    /**
     * 设置屏幕常亮
     */
    async setScreenAlwaysOn(enabled: boolean): Promise<void> {
      try {
        await xnoteService.ensureConnected()

        await xnoteService.setScreenAlwaysOn(enabled)
        logger.info('设置屏幕常亮成功', { enabled })
      } catch (error) {
        logger.error('设置屏幕常亮失败', error)
        throw error
      }
    }
  },

  // ==================== 持久化配置 ====================
  asyncPersist: {
    key: 'xnote',
    pick: ['lastConnectedDevice']
  }
})
