/**
 * 蓝牙耳机服务类型定义
 * 重新导出插件类型,并添加业务层扩展类型
 */

export type {
	BluetoothHeadsetDevice,
	HeadsetButtonEvent,
	HeadsetConnectionEvent,
	InitializeWakeWordOptions,
	PermissionStatus as BluetoothPermissionStatus,
	StartWakeWordListeningOptions,
	WriteWakeWordAudioOptions,
	WakeWordDetectedEvent,
	WakeWordStatus,
} from 'bluetooth-headset'

export { HeadsetButtonEventType } from 'bluetooth-headset'

/**
 * 蓝牙耳机服务状态
 */
export enum BluetoothHeadsetServiceStatus {
	IDLE = 'IDLE',
	INITIALIZING = 'INITIALIZING',
	LISTENING = 'LISTENING',
	STOPPED = 'STOPPED',
	ERROR = 'ERROR',
}
