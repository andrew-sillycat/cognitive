/**
 * Mobile 平台翻译资源 - 简体中文
 * 包含所有移动端专属页面的翻译
 */

export default {
  // 底部导航栏 (Tabbar)
  tabbar: {
    home: '首页',
    tasks: '任务',
    files: '文件'
  },

  // 顶部导航栏标题 (Navbar)
  navbar: {
    skill: '快捷技能',
    employee: '数智员工',
    files: '文件',
    history: '历史任务',
    knowledge: '知识',
    profile: '个人信息',
    preview: '预览',
    tasks: '任务'
  },

  // 首页 (index/home)
  home: {
    myClaw: '我的claw',
    banner: {
      title: '关注的信息',
      subtitle: '用户常问问题的相关内容推送'
    },
    sections: {
      myEmployees: '我的数智员工',
      skills: '快捷技能',
      files: '数智员工生成文件'
    }
  },

  // 文件页 (index/files)
  files: {
    tabs: {
      employeeGenerated: '数智员工生成文件',
      userUploaded: '用户上传文件'
    }
  },

  // 任务页 (index/tasks)
  tasks: {
    // 待添加
  },

  // 数智员工相关页面 (employee/*)
  employee: {
    list: {
      myEmployees: '我的数智员工',
      uninstalled: '未安装员工'
    },
    detail: {
      menu: {
        files: '文件',
        tasks: '任务',
        knowledge: '知识'
      }
    },
    history: {
      stop_task_first: '请先停止正在执行的任务后再操作'
    },
    files: {
      tabs: {
        currentTask: '当前任务',
        allTasks: '全部任务'
      }
    }
    // knowledge: {}
  },

  // 技能页面 (skill/*)
  skill: {
    // 待添加
  },

  /** Stage 嵌入式页面（apps/mobile/src/components/Stage） */
  stage: {
    missingConfigId: 'Stage 配置缺少 id，无法加载页面',
    noPageConfigured: '未配置可用的 Stage 页面',
    loading: '页面加载中…',
    loadFailed: '页面加载失败',
    recordingUploadNeedsSession: '请先开始对话后再上传录音',
    wechatNotInstalled: '未安装微信',
    wechatShareFailed: '分享到微信失败',
    wechatTimelineTextUnsupported: '朋友圈不支持纯文本分享'
  },

  // 语音播报
  tts: {
    serviceUnavailable: '语音播报服务暂时不可用',
    offlineUnavailable: '当前处于离线状态，暂无法语音播报'
  },

  // 个人中心 (profile)
  profile: {
    name: '名称',
    account: '账号',
    version: '版本',
    updateAvailable: '有更新',
    bluetoothHeadset: '蓝牙耳机',
    bluetoothConnected: '已连接',
    bluetoothDisconnected: '未连接',
    backgroundWakeup: '后台语音唤醒',
    voicePlaybackAnswer: '语音播放回答'
  },

  // 远程连接 (clawRemote)
  clawRemote: {
    title: '远程连接',
    chatTitle: '远程对话',
    desc: '在手机上远程查看和操作 DinTalClaw 的对话',
    machineId: '机器码',
    machineIdPlaceholder: 'DC-XXXX-XXXX',
    pin: '验证码 (PIN)',
    pinPlaceholder: '6 位数字',
    connect: '连接',
    pairing: '配对中...',
    connecting: '连接中...',
    wsConnected: '已连接服务器',
    wsReconnecting: '连接中断，正在重连 ({attempt}/{max})...',
    wsFailed: '无法连接服务器，请检查网络后重试',
    wsRetry: '重新连接',
    disconnect: '断开',
    switchSession: '切换远程会话',
    statusConnected: '已连接',
    statusOffline: '离线',
    statusConnecting: '连接中',
    offlineBanner: 'Claw端已离线，请在 DinTalClaw 重新开启远程连接',
    resuming: '正在恢复连接...',
    clawReconnecting: 'Mac 端连接中断，正在等待恢复...',
    replacedBanner: '已在其他设备连接，当前设备已断开',
    replacedReconnect: '重新连接',
    reclaiming: '正在重新连接...',
    sessionListDisconnected: '连接已断开，无法获取会话列表',
    authenticating: '正在验证账号...',
    reloginRequired: '账号验证失败，请重新登录后再试',
    relogin: '重新登录',
    selectDevice: '选择要连接的设备',
    deviceOnline: '在线',
    deviceBusy: '已被其它设备连接',
    noDevices: '当前账号下没有在线的设备，请在 DinTalClaw 登录同一账号并开启远程连接',
    usePinInstead: '改用验证码连接',
    errors: {
      clawOffline: 'Claw端未开启远程，请先打开 DinTalClaw 并启用远程连接',
      wrongPin: '验证码错误，请重新输入',
      expiredPin: '验证码已过期，请在 Mac 端获取新的验证码',
      rateLimited: '尝试次数过多，请稍后再试',
      alreadyPaired: '该 Mac 已与其它设备配对',
      invalidMachineId: '机器码不存在',
      pairTimeout: '连接超时，请检查机器码和验证码后重试',
    }
  }
}
