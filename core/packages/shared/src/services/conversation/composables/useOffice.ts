import { getToken, useAuthStore } from '@dintal/auth'
import { createLogger } from '@dintal/common'
import { getPlatformInfo } from '@dintal/platform'
import { onBeforeUnmount, ref } from 'vue'
import { generateToken } from '../../../api/assets'
import { getFileExtension } from '../utils/file-preview'
import { UrlHelper } from '../utils/url-helper'

const logger = createLogger('useOffice')

/** OnlyOffice（畅写）SDK 相对路径 */
const OFFICE_SDK_PATH = '/web-apps/apps/api/documents/api.js'
/** 等待 CXO_API 就绪的超时时间 */
const OFFICE_SDK_TIMEOUT = 15_000

/** 全局唯一的 SDK 加载 Promise，避免并发重复注入 */
let officeSdkPromise: Promise<void> | null = null

/**
 * 确保 OnlyOffice SDK 已加载并挂载 window.CXO_API
 *
 * 不再依赖 index.html 的阻塞 <script>：若运行环境（Capacitor WebView / iframe /
 * 旧构建产物）中脚本缺失或加载失败，这里会按需动态注入并轮询等待，失败后允许下次重试。
 */
function ensureOfficeSdk(): Promise<void> {
  if ((window as any).CXO_API) {
    return Promise.resolve()
  }
  if (officeSdkPromise) {
    return officeSdkPromise
  }

  const baseUrl = String(import.meta.env.VITE_OFFICE_BASE_URL || '').replace(/\/+$/, '')
  if (!baseUrl) {
    return Promise.reject(new Error('VITE_OFFICE_BASE_URL 未配置，无法加载 OnlyOffice SDK'))
  }
  const sdkUrl = `${baseUrl}${OFFICE_SDK_PATH}`

  officeSdkPromise = new Promise<void>((resolve, reject) => {
    const finish = (error?: Error) => {
      if (error) {
        officeSdkPromise = null
        logger.error('Failed to load OnlyOffice SDK', { sdkUrl, error })
        reject(error)
      } else {
        logger.info('OnlyOffice SDK ready', { sdkUrl })
        resolve()
      }
    }

    const alreadyInjected =
      document.querySelector('script[data-office-sdk="1"]') ||
      document.querySelector(`script[src="${sdkUrl}"]`)

    if (!alreadyInjected) {
      logger.info('Injecting OnlyOffice SDK', { sdkUrl })
      const script = document.createElement('script')
      script.src = sdkUrl
      script.async = false
      script.dataset.officeSdk = '1'
      script.addEventListener(
        'error',
        () => finish(new Error(`OnlyOffice SDK 加载失败: ${sdkUrl}`)),
        { once: true }
      )
      document.head.appendChild(script)
    }

    // 无论脚本来自 index.html 还是动态注入，统一轮询等待 CXO_API 就绪
    const start = Date.now()
    const timer = setInterval(() => {
      if ((window as any).CXO_API) {
        clearInterval(timer)
        finish()
      } else if (Date.now() - start > OFFICE_SDK_TIMEOUT) {
        clearInterval(timer)
        finish(new Error('等待 OnlyOffice SDK 就绪超时'))
      }
    }, 100)
  })

  return officeSdkPromise
}

/** 文档类型映射 */
const DOCUMENT_TYPE_MAP: Record<string, string> = {
  xlsx: 'cell',
  xls: 'cell',
  csv: 'cell',
  pptx: 'slide',
  ppt: 'slide',
  docx: 'word',
  doc: 'word',
  pdf: 'word' // PDF 使用 word 类型的编辑器
}

/**
 * Office 文档预览 Composable
 *
 * 职责:
 * - 初始化 OnlyOffice 编辑器
 * - 获取 OnlyOffice Token
 * - 管理编辑器生命周期
 * - 清理编辑器实例
 *
 * 参考: de-training/src/hooks/useOffice.ts
 */
export function useOffice() {
  // ============ 状态 ============

  const docEditor = ref<any>(null)
  const loading = ref(false)

  // ============ 工具方法 ============

  /**
   * 获取文档类型
   */
  function getDocumentType(filename: string): string {
    const ext = getFileExtension(filename)
    return DOCUMENT_TYPE_MAP[ext] || 'word'
  }

  /**
   * 生成文档 Key (用于 OnlyOffice 缓存)
   */
  function getDocumentKey(location: string): string {
    let key = location.split('/').pop() || ''
    key = key.split('?').shift() || ''
    return key
  }

  // ============ API 方法 ============

  /**
   * 获取 OnlyOffice Token
   */
  async function getOfficeToken(config: any) {
    const result = await generateToken(config)
    if (result.error) {
      throw result.error
    }
    return result.data
  }

  // ============ OnlyOffice 初始化 ============

  /**
   * 初始化 OnlyOffice 编辑器
   * @param params - 初始化参数
   */
  async function initOffice(params: {
    containerId: string
    location: string
    name: string
    mode?: 'view' | 'edit'
  }) {
    loading.value = true

    try {
      // 1. 确保 SDK 已加载（按需动态注入 + 轮询等待，失败可重试）
      await ensureOfficeSdk()

      // 2. 检查容器是否存在
      const container = document.getElementById(params.containerId)
      if (!container) {
        logger.error('Container element not found', { containerId: params.containerId })
        throw new Error(`Container element #${params.containerId} not found`)
      }

      // 3. 获取用户信息
      const authStore = useAuthStore()
      const userId = authStore.user?.id || 'guest'
      const userName = authStore.user?.name || 'Guest User'

      // 4. 获取平台信息
      const platformInfo = getPlatformInfo()
      const editorType = platformInfo.isMobile ? 'mobile' : 'desktop'

      // 5. 构建配置
      // const token = getToken() || ''
      // const docUrl = UrlHelper.toFullUrl(params.location)
      // const docUrlWithToken = docUrl + (docUrl.includes('?') ? '&' : '?') + `Authorization=Bearer ${token}`

      const tokenConfig = {
        documentType: getDocumentType(params.name),
        type: editorType,
        document: {
          fileType: getFileExtension(params.name),
          key: getDocumentKey(params.location),
          title: params.name,
          url: UrlHelper.toFullUrl(params.location),
          usePdfjs: true,
          headers: {
            Authorization: `Bearer ${getToken() || ''}`
          }
        },
        editorConfig: {
          callbackUrl:
            import.meta.env.VITE_API_BASE_URL +
            '/services/de-assets2/api/v2/office/callback/changxie',
          mode: params.mode || 'view',
          user: {
            id: userId,
            name: userName
          },
          customization: {
            autosave: params.mode === 'edit',
            forcesave: params.mode === 'edit',
            hideDownLoadOnMobile: true,
            zoom: -1
          }
        }
      }

      // 6. 获取 Token
      const res: any = await getOfficeToken(tokenConfig)
      if (!res?.token) {
        throw new Error('Failed to get office token')
      }

      // 7. 构建编辑器配置
      const editorConfig = {
        ...tokenConfig,
        token: res.token,
        events: {
          // 文档加载完成事件
          onDocumentReady() {
            logger.info('OnlyOffice document ready', { name: params.name })
          },
          // 编辑器执行异常或出错判断事件
          onError(event: any) {
            logger.error('OnlyOffice error', {
              name: params.name,
              errorType: event?.data?.type,
              errorCode: event?.data?.desCode,
              errorMessage: event?.data?.message,
              fullEvent: event
            })
          },
          // 编辑器发生警告判断事件
          onWarning(event: any) {
            logger.warn('OnlyOffice warning', {
              name: params.name,
              warningData: event?.data,
              fullEvent: event
            })
          }
        }
      }

      // 8. 创建编辑器
      docEditor.value = new (window as any).CXO_API.CXEditor(params.containerId, editorConfig)
      logger.info('OnlyOffice editor initialized', { name: params.name, mode: params.mode })
    } catch (error) {
      logger.error('Failed to initialize OnlyOffice', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  /**
   * 清理编辑器实例
   */
  function cleanup() {
    if (docEditor.value) {
      try {
        docEditor.value.destroyEditor()
        docEditor.value = null
        logger.debug('OnlyOffice editor destroyed')
      } catch (error) {
        logger.error('Failed to destroy editor', error)
      }
    }
  }

  // ============ 生命周期 ============

  // 组件卸载时自动清理
  onBeforeUnmount(() => {
    cleanup()
  })

  return {
    // State
    docEditor,
    loading,

    // Methods
    initOffice,
    cleanup,
    getFileExtension,
    getDocumentType,
    getDocumentKey
  }
}
