/**
 * Mobile Platform Translation Resources - English
 * Contains all mobile-specific page translations
 */

export default {
  // Bottom Navigation Bar (Tabbar)
  tabbar: {
    home: 'Home',
    tasks: 'Tasks',
    files: 'Files'
  },

  // Top Navigation Bar Title (Navbar)
  navbar: {
    skill: 'Quick Skills',
    employee: 'AI Employee',
    files: 'Files',
    history: 'History',
    knowledge: 'Knowledge',
    profile: 'Profile',
    preview: 'Preview',
    tasks: 'Tasks'
  },

  // Home page (index/home)
  home: {
    myClaw: 'My Claw',
    banner: {
      title: 'Focused Information',
      subtitle: 'Content related to frequently asked questions'
    },
    sections: {
      myEmployees: 'My AI Employees',
      skills: 'Quick Skills',
      files: 'AI Generated Files'
    }
  },

  // Files page (index/files)
  files: {
    tabs: {
      employeeGenerated: 'Employee Generated Files',
      userUploaded: 'User Uploaded Files'
    }
  },

  // Tasks page (index/tasks)
  tasks: {
    // To be added
  },

  // Employee related pages (employee/*)
  employee: {
    list: {
      myEmployees: 'My AI Employees',
      uninstalled: 'Uninstalled Employees'
    },
    detail: {
      menu: {
        files: 'Files',
        tasks: 'Tasks',
        knowledge: 'Knowledge'
      }
    },
    history: {
      stop_task_first: 'Please stop the current task before proceeding'
    },
    files: {
      tabs: {
        currentTask: 'Current Task',
        allTasks: 'All Tasks'
      }
    }
    // knowledge: {}
  },

  // Skill page (skill/*)
  skill: {
    // 待添加
  },

  /** Stage embedded pages (apps/mobile/src/components/Stage) */
  stage: {
    missingConfigId: 'Stage is missing an id; the page cannot be loaded',
    noPageConfigured: 'No Stage page is configured',
    loading: 'Loading…',
    loadFailed: 'Failed to load page',
    recordingUploadNeedsSession: 'Start a conversation before uploading the recording',
    wechatNotInstalled: 'WeChat is not installed',
    wechatShareFailed: 'Failed to share to WeChat',
    wechatTimelineTextUnsupported: 'WeChat Moments does not support plain text sharing'
  },

  // Text-to-speech
  tts: {
    serviceUnavailable: 'Voice broadcast service is temporarily unavailable',
    offlineUnavailable: 'You are offline, voice broadcast is unavailable for now'
  },

  // Profile page
  profile: {
    name: 'Name',
    account: 'Account',
    version: 'Version',
    updateAvailable: 'Update Available',
    bluetoothHeadset: 'Bluetooth Headset',
    bluetoothConnected: 'Connected',
    bluetoothDisconnected: 'Disconnected',
    backgroundWakeup: 'Background Voice Wakeup',
    voicePlaybackAnswer: 'Voice Playback Answer'
  },

  // Remote Connection (clawRemote)
  clawRemote: {
    title: 'Remote Connection',
    chatTitle: 'Remote Chat',
    desc: 'View and control your DinTalClaw conversations remotely from your phone',
    machineId: 'Machine ID',
    machineIdPlaceholder: 'DC-XXXX-XXXX',
    pin: 'Verification PIN',
    pinPlaceholder: '6-digit number',
    connect: 'Connect',
    pairing: 'Pairing...',
    connecting: 'Connecting...',
    wsConnected: 'Connected to server',
    wsReconnecting: 'Connection lost. Reconnecting ({attempt}/{max})...',
    wsFailed: 'Cannot connect to server. Check your network and try again.',
    wsRetry: 'Retry',
    disconnect: 'Disconnect',
    switchSession: 'Switch Remote Session',
    statusConnected: 'Connected',
    statusOffline: 'Offline',
    statusConnecting: 'Connecting',
    offlineBanner: 'Claw is offline. Please re-enable remote connection on your DinTalClaw.',
    resuming: 'Reconnecting...',
    clawReconnecting: 'Mac connection lost, waiting to recover...',
    replacedBanner: 'Remote chat was taken over by another device',
    replacedReconnect: 'Reconnect',
    reclaiming: 'Reconnecting...',
    sessionListDisconnected: 'Disconnected — cannot load sessions',
    authenticating: 'Verifying account...',
    reloginRequired: 'Account verification failed. Please log in again and retry.',
    relogin: 'Log in again',
    selectDevice: 'Select a device to connect',
    deviceOnline: 'Online',
    deviceBusy: 'Connected by another device',
    noDevices: 'No online devices under this account. Log in with the same account on your DinTalClaw and enable remote connection.',
    usePinInstead: 'Use PIN instead',
    errors: {
      clawOffline: 'Claw is offline. Please open DinTalClaw on your computer and enable remote connection.',
      wrongPin: 'Incorrect PIN, please try again.',
      expiredPin: 'PIN has expired, please get a new one from your Mac.',
      rateLimited: 'Too many attempts, please try again later.',
      alreadyPaired: 'This Mac is already paired with another device.',
      invalidMachineId: 'Machine ID does not exist.',
      pairTimeout: 'Connection timed out. Please check the machine ID and PIN, then try again.',
    }
  }
}
