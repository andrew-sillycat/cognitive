import { fileURLToPath } from 'node:url'
import { createViteConfig, getPlatformChunks } from '@dintal/build-tools/vite-config'
import { defineConfig, mergeConfig } from 'vite'

export default defineConfig(({ command, mode }) => {
  // 获取基础配置 + 性能优化配置
  const baseConfig = createViteConfig({ command, mode })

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
        '/api/cognitive': {
          target: 'http://127.0.0.1:9902',
          changeOrigin: true
        },
        '/api/ai-workbench': {
          target: 'http://127.0.0.1:9902',
          changeOrigin: true
        },
        '/api/workspaces': {
          target: 'http://127.0.0.1:9902',
          changeOrigin: true
        },
        '/api/knowledge-evolution': {
          target: 'http://127.0.0.1:9902',
          changeOrigin: true
        }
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
      '/api/cognitive': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/source': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/harvest': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/ai-workbench': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/workspaces': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/knowledge-evolution': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/ask': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/ingest': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      '/api/ontology': {
        target: 'http://127.0.0.1:9902',
        changeOrigin: true
      },
      ...baseConfig.server?.proxy
    }
  }

  return mergedConfig
})
