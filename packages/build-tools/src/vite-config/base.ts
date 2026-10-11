/**
 * Vite 共享基础配置
 * 包含所有平台通用的基础配置(路径别名、插件、代理等)
 *
 * 使用方式:
 * import baseConfig from '@dintal/shared/vite-config/base'
 * import { getOptimizedConfig } from '@dintal/shared/vite-config/optimized'
 * import { mergeConfig } from 'vite'
 *
 * export default defineConfig(({ command, mode }) => {
 *   const base = baseConfig({ command, mode })
 *   const optimized = getOptimizedConfig({ command, mode })
 *   return mergeConfig(base, optimized)
 * })
 */

import vue from '@vitejs/plugin-vue'
import fs from 'fs'
// import mkcert from 'vite-plugin-mkcert' // 注释: 本地开发使用 localhost,无需 HTTPS (浏览器自动视为安全上下文)
import { dirname, resolve } from 'path'
import UnoCSS from 'unocss/vite'
import type { UserConfig } from 'vite'
import { loadEnv } from 'vite'
import { createSvgIconsPlugin } from 'vite-plugin-svg-icons'

/**
 * 创建基础 Vite 配置
 * @param mode - 开发模式 (dev/sit/test/prod)
 * @returns Vite 配置对象
 */
export default function baseConfig({ mode }: { mode: string }): UserConfig {
  // 当前工作目录（各平台 vite.config.ts 所在目录）
  const cwd = process.cwd()

  // Monorepo 根目录。前端现在直接位于仓库根下的 web/，不能再依赖固定层级。
  // 向上查找同时包含根 package.json 和 packages/ 的目录，兼容从任意 workspace 应用启动 Vite。
  let monorepoRoot = resolve(cwd)
  while (true) {
    if (fs.existsSync(resolve(monorepoRoot, 'package.json')) && fs.existsSync(resolve(monorepoRoot, 'packages'))) {
      break
    }
    const parent = dirname(monorepoRoot)
    if (parent === monorepoRoot) {
      monorepoRoot = resolve(cwd, '..')
      break
    }
    monorepoRoot = parent
  }

  // 加载环境变量
  const env = loadEnv(mode, cwd)

  // 读取版本信息
  const pkg = JSON.parse(fs.readFileSync(resolve(cwd, 'package.json'), 'utf-8'))
  const rootPkg = JSON.parse(fs.readFileSync(resolve(monorepoRoot, 'package.json'), 'utf-8'))

  // ==================== 基础插件列表 ====================
  const basePlugins = [
    vue({
      script: {
        defineModel: true, // Vue 3.4+ defineModel 支持
        propsDestructure: true // Props 解构支持
      }
    }),
    UnoCSS(),

    // ==================== SVG 图标插件 ====================
    // 自动扫描 design-system/assets/svg 目录下的 SVG 文件
    // 生成虚拟模块 'virtual:svg-icons-register'
    createSvgIconsPlugin({
      // 图标文件目录
      iconDirs: [resolve(monorepoRoot, 'packages/design-system/src/assets/svg')],
      // Symbol ID 格式: icon-[目录名]-[文件名]
      // 示例: svg/user/avatar.svg -> #icon-user-avatar
      symbolId: 'icon-[dir]-[name]',
      // 在开发模式注入到 <body>
      inject: 'body-last',
      // 自定义 DOM ID
      customDomId: '__svg__icons__dom__'
    })

    // 注释: 本地开发无需 HTTPS
    // 理由:
    // 1. localhost 默认被浏览器视为安全上下文 (可使用蓝牙、录音、摄像头等 API)
    // 2. Capacitor WebView 和 Electron 环境默认是安全上下文
    // 3. 生产环境使用标准 SSL 证书 (不是开发时配置)
    // 如果未来需要局域网 IP 访问 (如 http://192.168.x.x),可取消以下注释:
    // ...(isDev ? [mkcert()] : [])
  ]

  return {
    root: cwd,
    // 子路径部署支持: 使用 VITE_APP_BASE_PATH 或默认为 './'
    // 示例: VITE_APP_BASE_PATH=/de-client/ -> base: '/de-client/'
    base: env.VITE_APP_BASE_PATH || './',

    // ==================== 全局变量定义 ====================
    define: {
      'import.meta.env.VITE_APP_VERSION': JSON.stringify(pkg.version),
      'import.meta.env.VITE_APP_NAME': JSON.stringify(rootPkg.productName || 'Cognitive')
    },

    // ==================== 插件配置 ====================
    plugins: basePlugins,

    // ==================== 路径别名 ====================
    resolve: {
      alias: {
        '@': resolve(cwd, 'src'),
        '@dintal/shared': resolve(monorepoRoot, 'packages/shared/src'),
        '@dintal/platform': resolve(monorepoRoot, 'packages/platform/src'),
        '@dintal/design-system': resolve(monorepoRoot, 'packages/design-system/src'),
        '@dintal/i18n': resolve(monorepoRoot, 'packages/i18n/src')
      }
    },

    // ==================== 开发服务器配置 ====================
    server: {
      host: '0.0.0.0',
      strictPort: true,

      // HMR 配置
      hmr: {
        overlay: true
      },

      // 代理配置
      proxy: {
        '/api': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false, // 允许自签名证书
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/services': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false, // 允许自签名证书
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/keycloak': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/oauth2': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/agent-hub': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/space-api': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/agent-space': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/asr-server': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/tiptap-server': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/mineru': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/de-nodes': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/de-engine': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/user-notification': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        },
        '/doc-editor-server': {
          target: env.VITE_API_BASE_URL,
          changeOrigin: true,
          secure: false,
          headers: {
            referer: env.VITE_API_BASE_URL || '',
            origin: env.VITE_API_BASE_URL || ''
          }
        }
      }
    },

    // ==================== 构建基础配置 ====================
    build: {
      outDir: 'dist',
      // Source Map 配置:
      // - dev/sit/test: 开启 (方便测试环境调试)
      // - prod: 关闭 (安全考虑,避免暴露源代码)
      sourcemap: mode !== 'prod'
    }
  }
}
