import { fileURLToPath } from 'node:url'
import { createViteConfig, getPlatformChunks } from '@dintal/build-tools/vite-config'
import { defineConfig, mergeConfig } from 'vite'

export default defineConfig(({ command, mode }) => {
  // 获取基础配置 + 性能优化配置
  const baseConfig = createViteConfig({ command, mode })
  // 身份由浏览器 Bearer Token 与后端 OIDC 验签建立；代理不再伪造用户/组织 Header。
  const localBackendProxy = {
    target: process.env.COGNITIVE_LOCAL_BACKEND || 'http://127.0.0.1:9902',
    changeOrigin: true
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
      '/api/knowledge-evolution': localBackendProxy,
      '/api/ask': localBackendProxy,
      '/api/ingest': localBackendProxy,
      '/api/ontology': localBackendProxy,
      ...baseConfig.server?.proxy
    }
  }

  return mergedConfig
})
