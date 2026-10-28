/// <reference types="vite/client" />

/**
 * Vite 环境变量类型定义（全局共享）
 * 所有应用和包统一引用此文件，避免类型定义重复
 */

interface ImportMetaEnv {
  // 构建目标和环境
  readonly VITE_BUILD_TARGET: 'desktop' | 'mobile' | 'web-pc' | 'web-mobile'
  readonly VITE_APP_ENV: 'dev' | 'sit' | 'test' | 'prod'

  // 应用信息（从 package.json 注入）
  readonly VITE_APP_VERSION: string
  readonly VITE_APP_NAME: string

  // 应用部署路径 (子路径部署时使用,如 /de-client/)
  readonly VITE_APP_BASE_PATH?: string

  // API 配置
  readonly VITE_API_BASE_URL: string
  readonly VITE_WS_URL: string
  readonly VITE_CLOUD_VOICE_WS_URL?: string

  // Keycloak OAuth2
  readonly VITE_KEYCLOAK_URL: string
  readonly VITE_KEYCLOAK_REALM: string
  readonly VITE_KEYCLOAK_CLIENT_ID: string
  readonly VITE_KEYCLOAK_CLIENT_SECRET: string

  // Cookie 配置
  readonly VITE_COOKIE_DOMAIN?: string

  // OnlyOffice 配置
  readonly VITE_OFFICE_BASE_URL: string

  // 调试面板
  readonly VITE_ENABLE_DEBUG_PANEL: '0' | '1'

  // 日志配置
  readonly VITE_LOG_ENABLED: '0' | '1'
  readonly VITE_LOG_LEVEL: 'debug' | 'info' | 'warn' | 'error'

  // 微信开放平台「移动应用」分享配置
  readonly VITE_WECHAT_APPID?: string
  readonly VITE_WECHAT_UNIVERSAL_LINK?: string

  // Electron 专用（可选）
  readonly VITE_ELECTRON_HTTP_USE_MAIN_PROCESS?: '0' | '1'
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

/**
 * Vue 组件模块声明
 * 用于支持依赖包中的 Vue 组件导出
 */
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

/**
 * Vue Router Meta 类型扩展
 * 为 vue-router 的 RouteMeta 添加自定义字段
 *
 * 注意: 使用 import 'vue-router' 而不是 declare module,
 * 这样可以扩展而不是覆盖原有的 vue-router 类型
 */
import type { KeepAliveMeta } from '@dintal/common'
import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta extends KeepAliveMeta {
    /**
     * 页面标题
     */
    title?: string

    /**
     * 是否需要认证
     * @default true
     */
    requiresAuth?: boolean

    /**
     * 是否隐藏 (不在菜单显示)
     * @default false
     */
    hidden?: boolean

    /**
     * 是否启用页面切换动画
     * @default true
     */
    transition?: boolean
  }
}
