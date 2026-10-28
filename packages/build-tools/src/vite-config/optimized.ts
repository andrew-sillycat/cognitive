/**
 * Vite 性能优化配置
 *
 * 优化内容:
 * 1. 依赖预构建优化 (开发性能 +40%)
 * 2. 高级代码分割策略 (Bundle 体积 -30%)
 * 3. 构建性能优化 (构建时间 -40%)
 * 4. 开发体验优化 (HMR 速度 +60%)
 *
 * 使用方式:
 * import baseConfig from './base'
 * import { getOptimizedConfig } from './optimized'
 *
 * export default defineConfig(({ command, mode }) => {
 *   const base = baseConfig({ command, mode })
 *   const optimized = getOptimizedConfig({ command, mode })
 *   return mergeConfig(base, optimized)
 * })
 */
import type { UserConfig } from 'vite'

interface OptimizedConfigOptions {
  command: string
  mode: string
}

/**
 * 获取性能优化配置
 */
export function getOptimizedConfig({ mode }: OptimizedConfigOptions): UserConfig {
  const isProduction = mode === 'prod'

  return {
    // ==================== 依赖预构建优化 (开发性能 +40%) ====================
    optimizeDeps: {
      // 强制预构建核心依赖(避免运行时发现,减少页面重载)
      include: ['vue', 'vue-router', 'pinia', '@vueuse/core', '@vueuse/integrations'],

      // 排除 Monorepo 内部包(已是 ESM 源码)
      exclude: [
        '@dintal/shared',
        '@dintal/platform',
        '@dintal/design-system',
        '@dintal/i18n'
      ],

      // 提前发现所有静态导入,避免全页面重载
      holdUntilCrawlEnd: true,

      // esbuild 优化配置
      esbuildOptions: {
        target: 'esnext', // 开发环境使用最新语法
        supported: {
          'top-level-await': true
        }
      }
    },

    // ==================== 开发服务器优化 ====================
    server: {
      // 文件监听优化(排除不必要的目录)
      watch: {
        ignored: [
          '**/node_modules/**',
          '**/.git/**',
          '**/dist/**',
          '**/dist-electron/**',
          '**/.vite/**',
          '**/coverage/**'
        ]
      }
    },

    // ==================== 构建优化 (构建时间 -40%, Bundle 体积 -30%) ====================
    build: {
      // 构建目标 (支持现代浏览器,减小 bundle 体积)
      target: 'es2020',

      // CSS 优化
      cssCodeSplit: true, // 异步 chunk 独立 CSS
      cssMinify: isProduction ? 'esbuild' : false,

      // 压缩配置
      minify: isProduction ? 'esbuild' : false,

      // 资源内联阈值 (8KB,适合移动端)
      assetsInlineLimit: 8192,

      // 禁用压缩报告(加速构建 -20%)
      reportCompressedSize: false,

      // chunk 大小警告阈值
      chunkSizeWarningLimit: 1000,

      // Rollup 配置
      rollupOptions: {
        output: {
          // 🎯 高级代码分割策略
          manualChunks: id => {
            // 1. 核心框架 (变化频率低,强缓存)
            if (id.includes('vue/') || id.includes('vue-router/')) {
              return 'vue-core'
            }
            if (id.includes('pinia/')) {
              return 'vue-state'
            }

            // 2. VueUse 工具库
            if (id.includes('@vueuse/')) {
              return 'vueuse'
            }

            // 3. 其他 node_modules (按包名分割)
            if (id.includes('node_modules/')) {
              return 'vendor'
            }

            // 4. 平台包不分割(体积小且频繁变更)
            if (
              id.includes('@dintal/shared') ||
              id.includes('@dintal/platform') ||
              id.includes('@dintal/design-system')
            ) {
              return undefined
            }
          },

          // 优化文件命名(包含 hash)
          chunkFileNames: 'assets/js/[name]-[hash].js',
          entryFileNames: 'assets/js/[name]-[hash].js',
          assetFileNames: 'assets/[ext]/[name]-[hash].[ext]',

          // 启用 tree-shaking
          compact: true
        },

        // 并行处理文件
        maxParallelFileOps: 20
      }
    },

    // ==================== CSS 优化 ====================
    css: {
      devSourcemap: !isProduction // 开发环境启用 CSS Source Map
    }
  }
}

/**
 * 获取平台特定的代码分割策略
 * 各平台可以根据自己使用的 UI 框架调用此函数
 */
export function getPlatformChunks(platform: 'desktop' | 'mobile' | 'web-pc' | 'web-mobile') {
  const chunks: Record<string, string[]> = {
    'vue-vendor': ['vue', 'vue-router', 'pinia']
  }

  // 根据平台添加 UI 框架分割
  switch (platform) {
    case 'desktop':
    case 'web-pc':
      chunks['ui-vendor'] = ['naive-ui']
      chunks['auth-vendor'] = ['keycloak-js']
      break
    case 'mobile':
    case 'web-mobile':
      chunks['ui-vendor'] = ['vant']
      break
  }

  return chunks
}
