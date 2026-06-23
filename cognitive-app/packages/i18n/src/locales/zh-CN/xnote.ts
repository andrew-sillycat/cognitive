/**
 * X Note 录音笔国际化配置 - 中文
 */
export default {
  // ==================== 页面标题 ====================
  title: 'DinTal卡片',
  scanDevice: '扫描设备',
  connectDevice: '连接设备',
  deviceDetail: '设备详情',
  files: '录音文件',

  // ==================== 连接状态 ====================
  notConnected: '设备未连接',
  goToConnect: '是否前往连接设备?',
  disconnected: '未连接',
  connecting: '连接中',
  connected: '已连接',

  // ==================== 设备信息 ====================
  deviceInfo: '设备信息',
  deviceName: '设备名称',
  serialNumber: '序列号',
  model: '设备型号',
  battery: '电量',
  chargingStatus: '充电状态',
  chargingStatusNone: '未充电',
  chargingStatusCharging: '充电中',
  chargingStatusFull: '已充满',
  mode: '设备模式',
  modeNormal: '普通模式',
  modePhone: '电话模式',
  storage: '存储空间',
  firmware: '固件版本',

  // ==================== 操作 ====================
  connect: '连接',
  disconnect: '断开连接',
  reconnect: '重新连接',
  quickConnect: '快速连接',
  scan: '扫描',
  startScan: '开始扫描',
  stopScan: '停止扫描',
  scanning: '扫描中...',

  // ==================== 扫描页面 ====================
  recentDevice: '最近使用的设备',
  knownDevices: '已配对设备',
  scannedDevices: '扫描到的设备',
  noDevices: '未发现设备',
  scanFailed: '扫描失败',

  // ==================== 连接页面 ====================
  selectedDevice: '选择的设备',
  bindCode: '绑定码',
  bindCodePlaceholder: '请输入设备绑定码',
  bindCodeRequired: '请输入绑定码',
  connectSuccess: '连接成功',
  connectFailed: '连接失败',
  reconnectSuccess: '重连成功',
  confirmDisconnect: '确认断开连接?',

  // ==================== 设备设置 ====================
  settings: '设备设置',
  advancedSettings: '高级设置',
  noiseReduction: '降噪等级',
  segmentDuration: '分段时长',
  voiceControl: '语音控制',
  screenAlwaysOn: '屏幕常亮',
  usbSupport: 'USB 支持',
  usbStatus: 'USB 状态',
  usbConnected: '已连接',
  usbDisconnected: '未连接',
  phoneType: '手机类型',
  syncTime: '同步时间',
  refreshInfo: '刷新信息',
  formatDevice: '格式化设备',
  unbindDevice: '解绑设备',

  // 降噪等级选项
  noiseReductionLevels: {
    0: '关闭',
    1: '等级 1',
    2: '等级 2',
    3: '等级 3',
    4: '等级 4',
    5: '等级 5',
    6: '等级 6',
    7: '等级 7',
    8: '等级 8',
    9: '等级 9',
    10: '等级 10',
    11: '等级 11',
    12: '等级 12',
    13: '等级 13',
    14: '等级 14',
    15: '等级 15',
    16: '等级 16'
  },

  // 分段时长选项 (对应协议 0x00-0x03)
  segmentDurations: {
    0: '30 分钟',
    1: '1 小时',
    2: '2 小时',
    3: '3 小时'
  },

  // 录音类型
  recordingTypeNote: '笔记',
  recordingTypeCall: '通话',

  // ==================== 文件管理 ====================
  noFiles: '暂无录音文件',
  noLocalFiles: '暂无本地缓存文件',
  usbConnectedTip: 'USB 连接中,无法通过蓝牙获取文件',
  fileName: '文件名',
  fileSize: '大小',
  play: '播放',
  download: '下载',
  delete: '删除',
  confirmDelete: '确认删除该文件?',
  deleteSuccess: '删除成功',
  deleteFailed: '删除失败',
  downloadSuccess: '下载成功',
  downloadFailed: '下载失败',
  downloading: '下载中...',
  loadingAudio: '加载音频中...',
  playFailed: '播放失败',
  uploadNotSupported: '当前数智员工不支持上传自动解析功能',
  fileDownloading: '有文件正在下载,请稍后再试',
  alreadyUploadedToConversation: '已上传至当前会话',
  recording: '录音中...',
  listening: '聆听中...',
  callInterruptedRecovering: '通话中断，录音恢复中...',
  paused: '已暂停',
  processing: '处理中...',
  waitingDownload: '等待下载...',
  uploading: '上传中...',
  recordingCompleteManualUpload: '录音完成,请进入数智员工自行上传录音文件',
  downloadInterrupted: '下载中断,设备已断开连接',

  // ==================== 提示信息 ====================
  refreshSuccess: '刷新成功',
  refreshFailed: '刷新失败',
  disconnectSuccess: '断开连接成功',
  disconnectFailed: '断开连接失败',
  updateSuccess: '更新成功',
  updateFailed: '更新失败',
  syncTimeSuccess: '时间同步成功',
  syncTimeFailed: '时间同步失败',
  formatSuccess: '格式化成功',
  formatFailed: '格式化失败',
  unbindSuccess: '解绑成功',
  unbindFailed: '解绑失败',
  confirmFormat: '确认格式化设备? 所有数据将被清除',
  confirmUnbind: '确认解绑设备?',
  confirmDeleteFiles: '是否同时删除设备上的录音文件?',
  confirmDeleteFilesWarning: '选择“是”将删除卡片所有录音文件，请谨慎操作!',
  yes: '是',
  no: '否',

  // ==================== 错误消息 ====================
  error: {
    BLE_NOT_INITIALIZED: '蓝牙未初始化',
    BLE_NOT_ENABLED_IOS: '请在系统设置中启用蓝牙',
    BLE_NOT_ENABLED_WEB: '请启用浏览器蓝牙权限',
    DEVICE_NOT_CONNECTED: '设备未连接',
    DEVICE_ALREADY_BOUND: '设备已被他人绑定',
    BIND_FAILED: '设备绑定失败',
    BIND_TIMEOUT: '设备绑定超时',
    COMMAND_FAILED: '命令执行失败',
    INVALID_PACKET: '数据包格式无效',
    CRC_MISMATCH: 'CRC 校验失败',
    FILE_NOT_FOUND: '文件不存在',
    DOWNLOAD_FAILED: '文件下载失败',
    DELETE_FAILED: '文件删除失败',
    FORMAT_FAILED: '设备格式化失败',
    FACTORY_RESET_FAILED: '恢复出厂设置失败',
    INVALID_PARAMETER: '参数无效',
    QUICK_RECONNECT_FAILED: '快速重连失败',
    UNKNOWN_ERROR: '未知错误'
  }
}
