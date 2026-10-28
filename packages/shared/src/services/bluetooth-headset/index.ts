/**
 * 蓝牙耳机服务模块
 * 统一导出所有公共 API
 */

// Service
export { BluetoothHeadsetService, bluetoothHeadsetService } from './service'

// Store
export { useBluetoothHeadsetStore } from './store'
export type { RecordingFileCache } from './store'
export { useDeviceAliasStore } from './device-alias-store'

// Types
export type {
	BluetoothHeadsetDevice,
	HeadsetButtonEvent,
	HeadsetConnectionEvent,
	BluetoothPermissionStatus,
	InitializeWakeWordOptions,
	StartWakeWordListeningOptions,
	WriteWakeWordAudioOptions,
	WakeWordDetectedEvent,
	WakeWordStatus,
} from './types'

export { BluetoothHeadsetServiceStatus, HeadsetButtonEventType } from './types'

// Constants
export { BluetoothHeadsetEvents, ErrorMessages } from './constants'
