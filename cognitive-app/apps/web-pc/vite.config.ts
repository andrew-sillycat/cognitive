import { fileURLToPath } from 'node:url'
import { createViteConfig, getPlatformChunks } from '@dintal/build-tools/vite-config'
import { defineConfig, mergeConfig } from 'vite'

export default defineConfig(({ command, mode }) => {
  // 获取基础配置 + 性能优化配置
  const baseConfig = createViteConfig({ command, mode })
  // 生产身份由已鉴权的 nexus bridge 注入，浏览器代码不持有这些 Header。
  // 本地 dev 没有 bridge，因此仅在 Vite 代理侧模拟一个稳定的租户身份。
  const localBackendProxy = {
    target: process.env.COGNITIVE_LOCAL_BACKEND || 'http://127.0.0.1:9902',
    changeOrigin: true,
    ...(mode === 'dev'
      ? { headers: { 'X-User-Id': 'local-fde', 'X-Org-Id': 'local-organization' } }
      : {})
  }

  // Web PC 专属配置
  const webPcConfig = {
    // 路径别名配置
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@assets': fileURLToPath(new URL('../../assets', import.meta.url))
      }
    },

    // 专属服务器配置
    server: {
      ...baseConfig.server,
      port: 5175,
      proxy: {
        ...baseConfig.server?.proxy,
        '/api/cognitive': localBackendProxy,
        '/api/ai-workbench': localBackendProxy,
        '/api/workspaces': localBackendProxy,
        '/api/knowledge-evolution': localBackendProxy
      }
    },

    // 专属构建配置
    build: {
      ...baseConfig.build,
      rollupOptions: {
        output: {
          // 使用平台专属的代码分割策略
          manualChunks: getPlatformChunks('web-pc')
        }
      }
    }
  }

  const mergedConfig = mergeConfig(baseConfig, webPcConfig)

  mergedConfig.server = {
    ...mergedConfig.server,
    proxy: {
      '/api/cognitive': localBackendProxy,
      '/api/source': localBackendProxy,
      '/api/harvest': localBackendProxy,
      '/api/ai-workbench': localBackendProxy,
      '/api/workspaces': localBackendProxy,
      '/api/knowledge-evolution': localBackendProxy,
      '/api/ask': localBackendProxy,
      '/api/ingest': localBackendProxy,
      '/api/ontology': localBackendProxy,
      ...baseConfig.server?.proxy
    }
  }

  return mergedConfig
})
