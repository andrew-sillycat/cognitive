// Web PC entry point

import { AuthPlugin } from '@dintal/auth'
import { getEnvBoolean } from '@dintal/common'
import { piniaAsyncPersistConfig } from '@dintal/shared/plugins'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

// ==================== 导入设计系统样式 ====================
// 1. 全局样式 (包含 CSS 变量、CSS Reset、工具类等)
import '@dintal/design-system/styles/global.css'
// 2. UnoCSS 原子化样式 (虚拟模块由 Vite 插件生成)
import 'virtual:uno.css'
// 3. UnoCSS 开发者工具 (仅开发环境,按 Shift+Alt+D 打开)
// import 'virtual:unocss-devtools'
import { I18nPlugin, useLanguage } from '@dintal/i18n'

async function initApp() {
  const app = createApp(App)
  const useMockAuth = getEnvBoolean('VITE_WEB_PC_MOCK_AUTH')

  // 配置 Pinia 状态管理
  const pinia = createPinia()
  pinia.use(piniaPluginPersistedstate)
  pinia.use(piniaAsyncPersistConfig)
  app.use(pinia)

  // 配置 I18n (国际化)
  if (I18nPlugin.install) {
    await I18nPlugin.install(app, {
      fallbackLocale: 'zh-CN'
    })
    const { setLocale } = useLanguage()
    setLocale('zh-CN')
  }

  // 配置 Vue Router
  app.use(router)

  // 配置认证插件 (OAuth2 模式)
  if (!useMockAuth) {
    app.use(AuthPlugin, {
      authMode: 'oauth2',
      keycloakConfig: {
        url: import.meta.env.VITE_KEYCLOAK_URL,
        realm: import.meta.env.VITE_KEYCLOAK_REALM,
        clientId: import.meta.env.VITE_KEYCLOAK_CLIENT_ID
      }
    })
  }

  // 条件挂载调试面板（仅在 dev 环境）
  if (getEnvBoolean('VITE_ENABLE_DEBUG_PANEL')) {
    import(/* @vite-ignore */ '@dintal/debug-panel').then(({ debugPanelPlugin }) => {
      app.use(debugPanelPlugin, { adapter: 'naive-ui' })
    })
  }

  // 注意: OAuth2 模式下,app.mount('#app') 由 AuthPlugin 自动执行
  // 插件会在 Keycloak 认证成功后自动挂载应用
  if (useMockAuth) {
    app.mount('#app')
  }
}

void initApp()
