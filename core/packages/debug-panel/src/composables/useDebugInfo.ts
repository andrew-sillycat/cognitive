import type { PluginListenerHandle } from '@capacitor/core'
import { createLogger } from '@dintal/common'
import { getAdapterPlatform, getPlatformInfo } from '@dintal/platform'
import { SafeArea } from 'capacitor-plugin-safe-area'
import { onUnmounted, ref } from 'vue'
import type { BrowserInfo, BuildInfo, DebugInfo, EnvInfo, RuntimeInfo } from '../types'
import { maskEnvValue } from '../utils/envMask'

const logger = createLogger('DebugPanel')

/**
 * 调试信息收集 Composable
 * 收集环境变量、运行时信息、构建信息
 */
export function useDebugInfo() {
  let safeAreaListener: PluginListenerHandle | null = null

  const debugInfo = ref<DebugInfo>({
    env: {},
    runtime: {
      platform: getPlatformInfo(),
      device: {
        userAgent: '',
        screenSize: '',
        viewportSize: '',
        devicePixelRatio: 1,
        language: '',
        timezone: ''
      },
      browser: {
        name: 'Unknown',
        version: 'Unknown'
      }
    },
    build: {
      version: '',
      buildEnv: '',
      buildTarget: ''
    }
  })

  /**
   * 收集环境变量信息
   */
  function collectEnvInfo(): EnvInfo {
    const env = import.meta.env
    const result: EnvInfo = {}

    for (const [key, value] of Object.entries(env)) {
      // 只收集 VITE_ 开头的环境变量
      if (!key.startsWith('VITE_')) continue

      // 对敏感信息进行脱敏处理
      result[key] = maskEnvValue(key, value)
    }

    return result
  }

  /**
   * 解析浏览器信息
   */
  function parseBrowserInfo(): BrowserInfo {
    const ua = navigator.userAgent
    let name = 'Unknown'
    let version = 'Unknown'

    // Chrome
    if (ua.includes('Chrome') && !ua.includes('Edg')) {
      name = 'Chrome'
      const match = ua.match(/Chrome\/(\d+)/)
      version = match?.[1] || 'Unknown'
    }
    // Edge
    else if (ua.includes('Edg')) {
      name = 'Edge'
      const match = ua.match(/Edg\/(\d+)/)
      version = match?.[1] || 'Unknown'
    }
    // Safari
    else if (ua.includes('Safari') && !ua.includes('Chrome')) {
      name = 'Safari'
      const match = ua.match(/Version\/(\d+)/)
      version = match?.[1] || 'Unknown'
    }
    // Firefox
    else if (ua.includes('Firefox')) {
      name = 'Firefox'
      const match = ua.match(/Firefox\/(\d+)/)
      version = match?.[1] || 'Unknown'
    }

    return { name, version }
  }

  /**
   * 收集运行时信息 (包含安全区域和状态栏高度)
   */
  async function collectRuntimeInfo(): Promise<RuntimeInfo> {
    const deviceInfo = {
      userAgent: navigator.userAgent,
      screenSize: `${screen.width}x${screen.height}`,
      viewportSize: `${window.innerWidth}x${window.innerHeight}`,
      devicePixelRatio: window.devicePixelRatio,
      language: navigator.language,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone
    }

    // 收集安全区域信息和状态栏高度 (仅在 Capacitor 原生环境)
    const isCapacitor = getAdapterPlatform() === 'capacitor'
    let statusBarHeight: number | undefined
    let safeAreaInsets: { top: number; right: number; bottom: number; left: number } | undefined

    if (isCapacitor) {
      try {
        const [{ insets }, { statusBarHeight: height }] = await Promise.all([
          SafeArea.getSafeAreaInsets(),
          SafeArea.getStatusBarHeight()
        ])
        statusBarHeight = height
        safeAreaInsets = insets
      } catch (error) {
        logger.error('Failed to get safe area info:', error)
      }
    }

    return {
      platform: getPlatformInfo(),
      device: {
        ...deviceInfo,
        ...(statusBarHeight !== undefined && { statusBarHeight }),
        ...(safeAreaInsets && { safeArea: safeAreaInsets })
      },
      browser: parseBrowserInfo()
    }
  }

  /**
   * 收集构建信息
   */
  function collectBuildInfo(): BuildInfo {
    return {
      version: import.meta.env.VITE_APP_VERSION || 'Unknown',
      buildEnv: import.meta.env.VITE_APP_ENV || 'Unknown',
      buildTarget: import.meta.env.VITE_BUILD_TARGET || 'Unknown'
    }
  }

  /**
   * 刷新调试信息 (包含安全区域实时监听)
   */
  async function refresh() {
    debugInfo.value = {
      env: collectEnvInfo(),
      runtime: await collectRuntimeInfo(),
      build: collectBuildInfo()
    }

    // 添加安全区域变化监听器 (仅在 Capacitor 原生环境)
    if (getAdapterPlatform() === 'capacitor') {
      try {
        // 移除旧监听器
        if (safeAreaListener) {
          await safeAreaListener.remove()
        }

        // 添加新监听器
        safeAreaListener = await SafeArea.addListener('safeAreaChanged', ({ insets }) => {
          if (debugInfo.value.runtime.device.safeArea) {
            debugInfo.value.runtime.device.safeArea = insets
            logger.info('Safe area changed:', insets)
          }
        })
      } catch (error) {
        logger.error('Failed to add SafeArea listener:', error)
      }
    }
  }

  // 组件卸载时清理
  onUnmounted(async () => {
    if (safeAreaListener) {
      await safeAreaListener.remove()
    }
  })

  // 初始化时收集信息
  refresh()

  return {
    debugInfo,
    refresh
  }
}
