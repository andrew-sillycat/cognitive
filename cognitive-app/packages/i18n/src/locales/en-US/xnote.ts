/**
 * X Note Recorder Internationalization - English
 */
export default {
  // ==================== Page Titles ====================
  title: 'DinTal Card',
  scanDevice: 'Scan Device',
  connectDevice: 'Connect Device',
  deviceDetail: 'Device Details',
  files: 'Recordings',

  // ==================== Connection Status ====================
  notConnected: 'Device not connected',
  goToConnect: 'Go to connect device?',
  disconnected: 'Disconnected',
  connecting: 'Connecting',
  connected: 'Connected',

  // ==================== Device Info ====================
  deviceInfo: 'Device Info',
  deviceName: 'Device Name',
  serialNumber: 'Serial Number',
  model: 'Model',
  battery: 'Battery',
  chargingStatus: 'Charging Status',
  chargingStatusNone: 'Not Charging',
  chargingStatusCharging: 'Charging',
  chargingStatusFull: 'Full',
  mode: 'Mode',
  modeNormal: 'Normal Mode',
  modePhone: 'Phone Mode',
  storage: 'Storage',
  firmware: 'Firmware',

  // ==================== Actions ====================
  connect: 'Connect',
  disconnect: 'Disconnect',
  reconnect: 'Reconnect',
  quickConnect: 'Quick Connect',
  scan: 'Scan',
  startScan: 'Start Scan',
  stopScan: 'Stop Scan',
  scanning: 'Scanning...',

  // ==================== Scan Page ====================
  recentDevice: 'Recent Device',
  knownDevices: 'Paired Devices',
  scannedDevices: 'Scanned Devices',
  noDevices: 'No devices found',
  scanFailed: 'Scan failed',

  // ==================== Connect Page ====================
  selectedDevice: 'Selected Device',
  bindCode: 'Bind Code',
  bindCodePlaceholder: 'Enter device bind code',
  bindCodeRequired: 'Bind code is required',
  connectSuccess: 'Connected successfully',
  connectFailed: 'Connection failed',
  reconnectSuccess: 'Reconnected successfully',
  confirmDisconnect: 'Disconnect device?',

  // ==================== Device Settings ====================
  settings: 'Settings',
  advancedSettings: 'Advanced Settings',
  noiseReduction: 'Noise Reduction',
  segmentDuration: 'Segment Duration',
  voiceControl: 'Voice Control',
  screenAlwaysOn: 'Screen Always On',
  usbSupport: 'USB Support',
  usbStatus: 'USB Status',
  usbConnected: 'Connected',
  usbDisconnected: 'Disconnected',
  phoneType: 'Phone Type',
  syncTime: 'Sync Time',
  refreshInfo: 'Refresh Info',
  formatDevice: 'Format Device',
  unbindDevice: 'Unbind Device',

  // Noise Reduction Levels
  noiseReductionLevels: {
    0: 'Off',
    1: 'Level 1',
    2: 'Level 2',
    3: 'Level 3',
    4: 'Level 4',
    5: 'Level 5',
    6: 'Level 6',
    7: 'Level 7',
    8: 'Level 8',
    9: 'Level 9',
    10: 'Level 10',
    11: 'Level 11',
    12: 'Level 12',
    13: 'Level 13',
    14: 'Level 14',
    15: 'Level 15',
    16: 'Level 16'
  },

  // Segment Duration Options (protocol 0x00-0x03)
  segmentDurations: {
    0: '30 minutes',
    1: '1 hour',
    2: '2 hours',
    3: '3 hours'
  },

  // Recording Types
  recordingTypeNote: 'Note',
  recordingTypeCall: 'Call',

  // ==================== File Management ====================
  noFiles: 'No recordings',
  noLocalFiles: 'No local cached files',
  usbConnectedTip: 'USB connected, cannot access files via Bluetooth',
  fileName: 'File Name',
  fileSize: 'Size',
  play: 'Play',
  download: 'Download',
  delete: 'Delete',
  confirmDelete: 'Delete this file?',
  deleteSuccess: 'Deleted successfully',
  deleteFailed: 'Delete failed',
  downloadSuccess: 'Downloaded successfully',
  downloadFailed: 'Download failed',
  downloading: 'Downloading...',
  loadingAudio: 'Loading audio...',
  playFailed: 'Play failed',
  uploadNotSupported: 'Current AI employee does not support automatic parsing upload',
  fileDownloading: 'A file is downloading, please try again later',
  alreadyUploadedToConversation: 'Already uploaded to current conversation',
  recording: 'Recording...',
  listening: 'Listening...',
  callInterruptedRecovering: 'Call interrupted, recovering recording...',
  paused: 'Paused',
  processing: 'Processing...',
  waitingDownload: 'Waiting to download...',
  uploading: 'Uploading...',
  recordingCompleteManualUpload: 'Recording complete, please enter AI employee to upload manually',
  downloadInterrupted: 'Download interrupted, device disconnected',

  // ==================== Messages ====================
  refreshSuccess: 'Refreshed successfully',
  refreshFailed: 'Refresh failed',
  disconnectSuccess: 'Disconnected successfully',
  disconnectFailed: 'Disconnect failed',
  updateSuccess: 'Updated successfully',
  updateFailed: 'Update failed',
  syncTimeSuccess: 'Time synced successfully',
  syncTimeFailed: 'Time sync failed',
  formatSuccess: 'Formatted successfully',
  formatFailed: 'Format failed',
  unbindSuccess: 'Unbound successfully',
  unbindFailed: 'Unbind failed',
  confirmFormat: 'Format device? All data will be erased',
  confirmUnbind: 'Unbind device?',
  confirmDeleteFiles: 'Delete recordings on device?',
  confirmDeleteFilesWarning: 'Selecting “Yes” will delete all recording files on the card. Please proceed with caution!',
  yes: 'Yes',
  no: 'No',

  // ==================== Error Messages ====================
  error: {
    BLE_NOT_INITIALIZED: 'Bluetooth not initialized',
    BLE_NOT_ENABLED_IOS: 'Please enable Bluetooth in system settings',
    BLE_NOT_ENABLED_WEB: 'Please enable browser Bluetooth permission',
    DEVICE_NOT_CONNECTED: 'Device not connected',
    DEVICE_ALREADY_BOUND: 'Device already bound to another user',
    BIND_FAILED: 'Device bind failed',
    BIND_TIMEOUT: 'Device bind timeout',
    COMMAND_FAILED: 'Command execution failed',
    INVALID_PACKET: 'Invalid packet format',
    CRC_MISMATCH: 'CRC checksum mismatch',
    FILE_NOT_FOUND: 'File not found',
    DOWNLOAD_FAILED: 'File download failed',
    DELETE_FAILED: 'File delete failed',
    FORMAT_FAILED: 'Device format failed',
    FACTORY_RESET_FAILED: 'Factory reset failed',
    INVALID_PARAMETER: 'Invalid parameter',
    QUICK_RECONNECT_FAILED: 'Quick reconnect failed',
    UNKNOWN_ERROR: 'Unknown error'
  }
}
