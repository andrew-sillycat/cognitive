/**
 * 蓝牙耳机 Store
 * 使用 Pinia 管理蓝牙耳机状态
 */

import { Capacitor } from '@capacitor/core'
import { Directory } from '@capacitor/filesystem'
import { createLogger } from '@dintal/common'
import { fileSystem, getAdapterPlatform } from '@dintal/platform'
import { BluetoothHeadset as BluetoothHeadsetNative } from 'bluetooth-headset'
import { defineStore } from 'pinia'

import { bluetoothHeadsetService } from './service'
import type {
  BluetoothHeadsetDevice,
  HeadsetButtonEvent,
  HeadsetConnectionEvent,
  InitializeWakeWordOptions,
  StartWakeWordListeningOptions,
  WriteWakeWordAudioOptions,
  WakeWordDetectedEvent,
  WakeWordStatus,
} from './types'
import { BluetoothHeadsetServiceStatus } from './types'

const logger = createLogger('BluetoothHeadsetStore')

const defaultWakeWordStatus: WakeWordStatus = {
  supported: false,
  initialized: false,
  listening: false,
  platform: 'unknown',
}

/**
 * 录音文件 Blob 缓存项
 */
export interface RecordingFileCache {
	/** 文件名 (不含扩展名) */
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
	source?: 'legacy-wav' | 'ivw-pcm'
	sessionId?: string
	nativeFilePath?: string
	sampleRate?: number
	bytesWritten?: number
	uploadStatus?: string
	startedAt?: number
	updatedAt?: number
}

export const useBluetoothHeadsetStore = defineStore('bluetoothHeadset', {
	// ========== State ==========
	state: () => ({
		/**
		 * 服务状态
		 */
		status: BluetoothHeadsetServiceStatus.IDLE as BluetoothHeadsetServiceStatus,

		/**
		 * 已连接的设备列表
		 */
		connectedDevices: [] as BluetoothHeadsetDevice[],

		/**
		 * 权限是否已授予
		 */
		permissionGranted: false,

		wakeWordStatus: defaultWakeWordStatus as WakeWordStatus,
		wakeWordEnabled: false,
		lastWakeWordEvent: null as WakeWordDetectedEvent | null,

		// ========== 录音相关 ==========

		/**
		 * 录音文件缓存列表
		 */
		recordingFileList: [] as RecordingFileCache[],
	}),

	// ========== Getters ==========
	getters: {
		/**
		 * 蓝牙耳机功能是否可用
		 * 检查平台是否为 Capacitor 且插件是否可用
		 */
		isBluetoothHeadsetAvailable: (): boolean => {
			const platform = getAdapterPlatform()
			if (platform !== 'capacitor') {
				return false
			}
			return Capacitor.isPluginAvailable('BluetoothHeadset')
		},

		isWakeWordSupported: (state) => state.wakeWordStatus.supported,
		isWakeWordListening: (state) => state.wakeWordStatus.listening,

		/**
		 * 是否正在监听
		 */
		isListening: (state) => state.status === BluetoothHeadsetServiceStatus.LISTENING,

		/**
		 * 是否有已连接设备
		 */
		hasConnectedDevices: (state) => state.connectedDevices.length > 0,

		/**
		 * 已连接设备数量
		 */
		connectedDeviceCount: (state) => state.connectedDevices.length,
	},

	// ========== Actions ==========
	actions: {
		// ==================== 本地缓存初始化 ====================

		/**
		 * 初始化本地文件缓存 (仅 Capacitor 平台)
		 * 从 record/ 目录加载已录制的文件列表
		 */
		async initializeLocalCache(): Promise<void> {
			const platform = getAdapterPlatform()

			// 仅在 Capacitor 平台执行
			if (platform !== 'capacitor') {
				logger.debug('非 Capacitor 平台,跳过本地缓存初始化')
				return
			}

			if (Capacitor.isPluginAvailable('BluetoothHeadset')) {
				try {
					await this.initializeIvwRecordingHistory()
					return
				} catch (error) {
					logger.warn('IVW 录音历史初始化失败，回退 legacy record/*.wav', error)
				}
			}

			await this.initializeLegacyWavCache()
		},

		async initializeIvwRecordingHistory(): Promise<void> {
			const result = await BluetoothHeadsetNative.listIvwRecordings()
			const recordings = result.recordings ?? []
			this.recordingFileList = recordings.map(recording => ({
				fileName: recording.sessionId,
				blob: null,
				blobUrl: '',
				localPath: recording.filePath,
				source: 'ivw-pcm',
				sessionId: recording.sessionId,
				nativeFilePath: recording.filePath,
				sampleRate: recording.sampleRate || 16000,
				bytesWritten: recording.bytesWritten,
				uploadStatus: recording.uploadStatus,
				startedAt: recording.startedAt,
				updatedAt: recording.updatedAt,
				fileInfo: {
					size: recording.bytesWritten,
					mtime: recording.updatedAt,
					uri: recording.filePath
				}
			}))
			logger.info('IVW 录音历史初始化完成', { count: this.recordingFileList.length })
		},

		async initializeLegacyWavCache(): Promise<void> {
			const platform = getAdapterPlatform()
			try {
				// 确保 record 目录存在
				await fileSystem.mkdir!('record', Directory.Data, true)

				// 读取目录下的所有文件
				const files = await fileSystem.readdir!('record', Directory.Data)

				// 初始化缓存列表 (记录 localPath 和 fileInfo,Blob 懒加载)
				this.recordingFileList = files
					.filter(file => file.type === 'file' && file.name.endsWith('.wav'))
					.map(file => ({
						fileName: file.name.replace('.wav', ''), // 移除 .wav 后缀
						blob: null, // 懒加载
						blobUrl: '',
						localPath: `record/${file.name}`,
						source: 'legacy-wav',
						fileInfo: {
							size: file.size,
							mtime: file.mtime,
							uri: file.uri
						}
					}))

				logger.info('本地缓存初始化完成', {
					platform,
					count: this.recordingFileList.length
				})
			} catch (error) {
				logger.error('本地缓存初始化失败', error)
				// 初始化失败不影响应用运行,继续使用
			}
		},

		// ==================== 蓝牙耳机服务 ====================

		/**
		 * 初始化服务 (包含权限请求)
		 */
		async initialize(): Promise<void> {
			try {
				logger.info('Initializing Bluetooth headset store...')
				await bluetoothHeadsetService.initialize()
				this.status = bluetoothHeadsetService.getStatus()
				this.permissionGranted = true
				logger.info('Bluetooth headset store initialized successfully')
			} catch (error) {
				logger.error('Failed to initialize Bluetooth headset store:', error)
				this.status = BluetoothHeadsetServiceStatus.ERROR
				this.permissionGranted = false
				throw error
			}
		},

		async initializeWakeWord(options: InitializeWakeWordOptions): Promise<WakeWordStatus> {
			this.wakeWordStatus = await bluetoothHeadsetService.initializeWakeWord(options)
			this.wakeWordEnabled = this.wakeWordStatus.initialized
			return this.wakeWordStatus
		},

		async startWakeWordListening(options?: StartWakeWordListeningOptions): Promise<WakeWordStatus> {
			this.wakeWordStatus = await bluetoothHeadsetService.startWakeWordListening(options)
			this.wakeWordEnabled = this.wakeWordStatus.listening
			return this.wakeWordStatus
		},

		async stopWakeWordListening(): Promise<WakeWordStatus> {
			this.wakeWordStatus = await bluetoothHeadsetService.stopWakeWordListening()
			this.wakeWordEnabled = false
			return this.wakeWordStatus
		},

		async refreshWakeWordStatus(): Promise<WakeWordStatus> {
			this.wakeWordStatus = await bluetoothHeadsetService.getWakeWordStatus()
			this.wakeWordEnabled = this.wakeWordStatus.listening
			return this.wakeWordStatus
		},

		async writeWakeWordAudio(options: WriteWakeWordAudioOptions): Promise<void> {
			// Capacitor 原生侧更稳定地接收 number[]（JSONArray），这里统一做一次归一化
			const pcm = options.pcm instanceof Uint8Array ? Array.from(options.pcm) : options.pcm
			await bluetoothHeadsetService.writeWakeWordAudio({ ...options, pcm } as any)
		},

		onWakeWordDetected(callback: (event: WakeWordDetectedEvent) => void): void {
			bluetoothHeadsetService.onWakeWordDetected((event) => {
				this.lastWakeWordEvent = event
				callback(event)
			})
		},

		/**
		 * 开始监听
		 */
		async startListening(): Promise<void> {
			try {
				logger.info('Starting to listen...')
				this.registerEventCallbacks()
				await bluetoothHeadsetService.startListening()
				this.status = bluetoothHeadsetService.getStatus()
				this.connectedDevices = bluetoothHeadsetService.getCurrentDevices()
				console.log('[BluetoothBattery][store.startListening] connectedDevices:', this.connectedDevices)
				logger.info('Started listening successfully')
			} catch (error) {
				logger.error('Failed to start listening:', error)
				this.status = BluetoothHeadsetServiceStatus.ERROR
				throw error
			}
		},

		/**
		 * 注册事件回调 (仅注册连接/断开事件)
		 */
		registerEventCallbacks(): void {
			bluetoothHeadsetService.onConnected((event: HeadsetConnectionEvent) => {
				logger.info('Device connected:', event)
				this.connectedDevices = bluetoothHeadsetService.getCurrentDevices()
				console.log('[BluetoothBattery][store.connectedEvent] connectedDevices:', this.connectedDevices)
			})

			bluetoothHeadsetService.onDisconnected((event: HeadsetConnectionEvent) => {
				logger.info('Device disconnected:', event)
				this.connectedDevices = bluetoothHeadsetService.getCurrentDevices()
			})
		},

		/**
		 * 注册按钮事件处理函数 (供外部组件使用)
		 * @param callback 按钮事件处理函数
		 */
		onButtonPressed(callback: (event: HeadsetButtonEvent) => void): void {
			bluetoothHeadsetService.onButtonPressed(callback)
		},

		/**
		 * 刷新音频会话 (录音结束后调用,恢复蓝牙 A2DP 链路)
		 */
		async refreshAudioSession(): Promise<void> {
			await bluetoothHeadsetService.refreshAudioSession()
		},

		/**
		 * 重置 Store
		 */
		async destroy(): Promise<void> {
			logger.info('Resetting Bluetooth headset store...')
			await bluetoothHeadsetService.destroy()
			this.$reset()
			logger.info('Store reset successfully')
		},

		// ==================== 录音功能 ====================

		/**
		 * 保存录音文件到本地
		 * @param pcmData PCM 音频数据 (Int16Array)
		 * @param sampleRate 采样率 (默认 16000)
		 * @param fileName 文件名 (可选,不含扩展名,默认使用时间戳)
		 * @returns 保存的文件信息 { fileName, blob, blobUrl, localPath }
		 */
		async saveRecording(pcmData: Int16Array, sampleRate = 16000, fileName?: string): Promise<RecordingFileCache> {
			const platform = getAdapterPlatform()
			const isCapacitor = platform === 'capacitor'

			try {
				const finalFileName = fileName || this.generateFileName(Date.now())
				logger.info('Saving recording...', { fileName: finalFileName, pcmLength: pcmData.length })
				const wavBlob = this.convertPCMToWAV(pcmData, sampleRate)
				logger.info('Converted PCM to WAV', { size: wavBlob.size })
				const blobUrl = URL.createObjectURL(wavBlob)
				let localPath: string | undefined

				if (isCapacitor) {
					try {
						const saveResult = await fileSystem.saveFile(wavBlob, {
							filename: `record/${finalFileName}.wav`,
							directory: Directory.Data,
							mimeType: 'audio/wav'
						})

						if (saveResult.success) {
							localPath = `record/${finalFileName}.wav`
							logger.info('文件已保存到本地', { fileName: finalFileName, localPath, uri: saveResult.uri })
						} else {
							logger.warn('文件保存到本地失败', { fileName: finalFileName, error: saveResult.error })
						}
					} catch (error) {
						logger.warn('文件保存到本地失败(继续使用内存缓存)', error)
					}
				}

				const fileCache: RecordingFileCache = {
					fileName: finalFileName,
					blob: wavBlob,
					blobUrl,
					localPath,
					fileInfo: isCapacitor && localPath ? {
						size: wavBlob.size,
						mtime: Date.now(),
						uri: ''
					} : undefined
				}

				this.recordingFileList.push(fileCache)
				logger.info('Recording saved', {
					fileName: finalFileName,
					size: wavBlob.size,
					hasLocalPath: !!localPath
				})

				return fileCache
			} catch (error) {
				logger.error('Failed to save recording', error)
				throw error
			}
		},

		async getRecordingFile(fileName: string): Promise<RecordingFileCache> {
			const platform = getAdapterPlatform()
			const isCapacitor = platform === 'capacitor'

			try {
				const cached = this.recordingFileList.find(item => item.fileName === fileName)
				if (!cached) {
					throw new Error(`Recording file not found: ${fileName}`)
				}

				if (cached.blob) {
					logger.info('使用内存缓存的文件', { fileName })
					return cached
				}

				if (cached.source === 'ivw-pcm' && cached.sessionId && isCapacitor) {
					logger.info('从 IVW 原生录音加载文件', { fileName, sessionId: cached.sessionId })
					const result = await BluetoothHeadsetNative.readIvwRecordingFile({ sessionId: cached.sessionId })
					const pcmBytes = this.base64ToUint8Array(result.data)
					const pcm16 = new Int16Array(
						pcmBytes.buffer,
						pcmBytes.byteOffset,
						Math.floor(pcmBytes.byteLength / 2)
					)
					const wavBlob = this.convertPCMToWAV(pcm16, result.sampleRate || cached.sampleRate || 16000)
					const blobUrl = URL.createObjectURL(wavBlob)
					cached.blob = wavBlob
					cached.blobUrl = blobUrl
					cached.fileInfo = {
						size: wavBlob.size,
						mtime: cached.updatedAt ?? Date.now(),
						uri: cached.nativeFilePath ?? cached.localPath ?? ''
					}
					return cached
				}

				if (cached.localPath && isCapacitor) {
					logger.info('从本地加载文件', { fileName, localPath: cached.localPath })

					try {
						const blob = await fileSystem.readFile!(cached.localPath, Directory.Data)
						const blobUrl = URL.createObjectURL(blob)
						cached.blob = blob
						cached.blobUrl = blobUrl
						logger.info('本地文件加载成功', { fileName, size: blob.size })
						return cached
					} catch (error) {
						logger.error('本地文件读取失败', { fileName, error })
						throw error
					}
				}

				throw new Error(`Recording file not available: ${fileName}`)
			} catch (error) {
				logger.error('Failed to get recording file', error)
				throw error
			}
		},

		async deleteRecordingFile(fileName: string): Promise<void> {
			const platform = getAdapterPlatform()
			const isCapacitor = platform === 'capacitor'

			try {
				logger.info('Deleting recording file', { fileName })
				const cacheIndex = this.recordingFileList.findIndex(item => item.fileName === fileName)
				if (cacheIndex !== -1) {
					const cachedItem = this.recordingFileList[cacheIndex]!

					if (cachedItem.blobUrl) {
						URL.revokeObjectURL(cachedItem.blobUrl)
					}

					if (cachedItem.source === 'ivw-pcm' && cachedItem.sessionId && isCapacitor) {
						await BluetoothHeadsetNative.deleteIvwRecording({ sessionId: cachedItem.sessionId })
						logger.info('IVW 录音删除成功', { fileName, sessionId: cachedItem.sessionId })
					} else if (cachedItem.localPath && isCapacitor) {
						try {
							await fileSystem.deleteFile!(cachedItem.localPath, Directory.Data)
							logger.info('本地文件删除成功', { fileName, localPath: cachedItem.localPath })
						} catch (error) {
							logger.warn('本地文件删除失败', { fileName, error })
						}
					}

					this.recordingFileList.splice(cacheIndex, 1)
				}

				logger.info('Recording file deleted', { fileName })
			} catch (error) {
				logger.error('Failed to delete recording file', error)
				throw error
			}
		},

		base64ToUint8Array(base64: string): Uint8Array {
			const binary = atob(base64)
			const bytes = new Uint8Array(binary.length)
			for (let i = 0; i < binary.length; i++) {
				bytes[i] = binary.charCodeAt(i)
			}
			return bytes
		},

		convertPCMToWAV(pcmData: Int16Array, sampleRate: number): Blob {
			const numChannels = 1
			const bitsPerSample = 16
			const dataSize = pcmData.length * 2
			const fileSize = 44 + dataSize
			const buffer = new ArrayBuffer(fileSize)
			const view = new DataView(buffer)

			this.writeString(view, 0, 'RIFF')
			view.setUint32(4, fileSize - 8, true)
			this.writeString(view, 8, 'WAVE')
			this.writeString(view, 12, 'fmt ')
			view.setUint32(16, 16, true)
			view.setUint16(20, 1, true)
			view.setUint16(22, numChannels, true)
			view.setUint32(24, sampleRate, true)
			view.setUint32(28, sampleRate * numChannels * (bitsPerSample / 8), true)
			view.setUint16(32, numChannels * (bitsPerSample / 8), true)
			view.setUint16(34, bitsPerSample, true)
			this.writeString(view, 36, 'data')
			view.setUint32(40, dataSize, true)

			new Int16Array(buffer, 44, pcmData.length).set(pcmData)

			return new Blob([buffer], { type: 'audio/wav' })
		},

		writeString(view: DataView, offset: number, str: string): void {
			for (let i = 0; i < str.length; i++) {
				view.setUint8(offset + i, str.charCodeAt(i))
			}
		},

		generateFileName(timestamp: number): string {
			const date = new Date(timestamp)
			const year = date.getFullYear()
			const month = String(date.getMonth() + 1).padStart(2, '0')
			const day = String(date.getDate()).padStart(2, '0')
			const hours = String(date.getHours()).padStart(2, '0')
			const minutes = String(date.getMinutes()).padStart(2, '0')
			const seconds = String(date.getSeconds()).padStart(2, '0')
			return `${year}${month}${day}${hours}${minutes}${seconds}`
		},
	},
})
