/**
 * 蓝牙耳机服务常量
 */

/**
 * 事件名称常量
 */
export const BluetoothHeadsetEvents = {
	CONNECTED: 'headsetConnected',
	DISCONNECTED: 'headsetDisconnected',
	BUTTON_PRESSED: 'headsetButtonPressed',
	WAKE_WORD_DETECTED: 'wakeWordDetected',
} as const

/**
 * 错误消息
 */
export const ErrorMessages = {
	PERMISSION_DENIED: '蓝牙权限被拒绝',
	NOT_SUPPORTED: '当前平台不支持蓝牙耳机功能',
	ALREADY_LISTENING: '已经在监听中',
	NOT_LISTENING: '未开始监听',
	INITIALIZATION_FAILED: '初始化失败',
	START_LISTENING_FAILED: '开始监听失败',
	STOP_LISTENING_FAILED: '停止监听失败',
	WAKE_WORD_NOT_SUPPORTED: '当前平台不支持本地唤醒功能',
	WAKE_WORD_INITIALIZATION_FAILED: '本地唤醒初始化失败',
	WAKE_WORD_START_FAILED: '本地唤醒启动失败',
	WAKE_WORD_STOP_FAILED: '本地唤醒停止失败',
	WAKE_WORD_WRITE_FAILED: '本地唤醒音频写入失败',
} as const
