/**
 * Vite 配置导出
 *
 * 使用示例:
 *
 * // 方式 1: 只使用基础配置(不推荐,缺少性能优化)
 * import baseConfig from '@dintal/shared/vite-config/base'
 * export default defineConfig(({ command, mode }) => baseConfig({ command, mode }))
 *
 * // 方式 2: 基础配置 + 性能优化(推荐)
 * import { createViteConfig } from '@dintal/shared/vite-config'
 * export default defineConfig(({ command, mode }) => {
 *   return createViteConfig({ command, mode })
 * })
 *
 * // 方式 3: 自定义配置 + 性能优化
 * import { createViteConfig } from '@dintal/shared/vite-config'
 * import electron from 'vite-plugin-electron'
 * export default defineConfig(({ command, mode }) => {
 *   const config = createViteConfig({ command, mode })
 *   return {
 *     ...config,
 *     plugins: [...config.plugins!, electron([...])]
 *   }
 * })
 */

import { mergeConfig, type UserConfig } from 'vite';
import baseConfig from './base.js';
import { getOptimizedConfig } from './optimized.js';

/**
 * 创建完整的 Vite 配置(基础 + 优化)
 * @param command - 'serve' | 'build'
 * @param mode - 开发模式 (dev/sit/test/prod)
 * @returns 完整的 Vite 配置对象
 */
export function createViteConfig({ command, mode }: { command: string; mode: string }): UserConfig {
  const base = baseConfig({ mode })
  const optimized = getOptimizedConfig({ command, mode })

  return mergeConfig(base, optimized)
}

// 导出独立配置函数
export { default as baseConfig } from './base.js';
export { getOptimizedConfig, getPlatformChunks } from './optimized.js';

