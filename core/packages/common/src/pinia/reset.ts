/**
 * Store 重置辅助函数
 *
 * 提供清除 Store 状态和持久化数据的工具函数。
 *
 * 设计原则:
 * - 调用 Store.$reset() 重置内存状态到初始值
 * - Setup Store 必须手动实现 $reset() 方法
 * - 白名单机制: 设备信息/UI状态不清除
 *
 * 使用场景:
 * - 401 错误: 清除所有业务数据后刷新页面
 * - 用户登出: 清除用户相关数据后跳转登录页
 */

import { getActivePinia } from 'pinia'
import { createLogger } from '../utils/logger'

const logger = createLogger('StoreResetHelper')

/**
 * 不需要清除的 Store 白名单
 *
 * 这些 Store 包含设备信息、UI 状态、设备文件等,不应该在 401 或登出时清除。
 * 保留这些数据可以提升用户体验 (如保持主题设置、语言偏好、设备文件)。
 */
const SKIP_STORES = new Set([
  'safeArea', // 设备安全区域信息
  'theme', // 主题设置 (深色/浅色模式)
  'locale', // 语言设置
  'deviceInfo', // 设备信息
  'uiState', // UI 状态 (侧边栏展开/折叠等)
  'bluetoothHeadset', // 蓝牙耳机设备状态和录音文件 (用户资产)
  'xnote' // XNote 录音笔设备状态和下载文件 (用户资产)
])

/**
 * 重置所有业务 Store
 *
 * 遍历所有 Pinia Store,调用 $reset() 方法重置状态到初始值。
 * 白名单中的 Store (设备信息/UI状态) 不会被重置。
 *
 * 注意:
 * - 调用 store.$reset() 会同时重置内存状态和触发持久化插件保存初始状态
 * - Setup Store 必须手动实现 $reset() 方法,Option Store 自动支持
 * - 自动获取当前活动的 Pinia 实例
 *
 * @example
 * ```ts
 * // HTTP 401 拦截器中
 * if (error.response?.status === 401) {
 *   resetAllStores() // 重置所有业务 Store
 *   window.location.reload() // 刷新页面,触发重新认证
 * }
 * ```
 */
export function resetAllStores(): void {
  logger.info('Resetting all business stores')

  // 获取当前活动的 Pinia 实例
  const pinia = getActivePinia()
  if (!pinia) {
    logger.error('No active Pinia instance found')
    throw new Error(
      'No active Pinia instance found. Make sure Pinia is installed and app.use(pinia) is called.'
    )
  }

  const errors: Array<{ storeId: string; error: any }> = []
  let resetCount = 0
  let skippedCount = 0

  // 遍历所有 Store
  // @ts-expect-error - _s 是 Pinia 内部属性,用于访问所有已注册的 Store
  for (const [storeId, store] of pinia._s as Map<string, any>) {
    // 跳过白名单
    if (SKIP_STORES.has(storeId)) {
      logger.debug(`Skipping whitelisted store: ${storeId}`)
      skippedCount++
      continue
    }

    // 检查是否有 $reset 方法
    if (typeof store.$reset !== 'function') {
      logger.warn(`Store "${storeId}" does not have $reset() method, skipping`)
      continue
    }

    // 重置 Store
    try {
      store.$reset()
      logger.info(`Reset store: ${storeId}`)
      resetCount++
    } catch (error) {
      logger.error(`Failed to reset store: ${storeId}`, error)
      errors.push({ storeId, error })
    }
  }

  // 汇总日志
  const summary = {
    // @ts-expect-error - _s 是 Pinia 内部属性
    total: pinia._s.size,
    reset: resetCount,
    skipped: skippedCount,
    failed: errors.length
  }
  logger.info('Store reset summary', summary)

  // 如果有失败的,抛出错误
  if (errors.length > 0) {
    const errorMessage = `Failed to reset ${errors.length} stores: ${errors.map(e => e.storeId).join(', ')}`
    logger.error(errorMessage, errors)
    throw new Error(errorMessage)
  }

  logger.info('All business stores reset successfully')
}

/**
 * 添加 Store 到白名单
 *
 * 白名单中的 Store 在 resetAllStores() 时不会被清除。
 * 适用于应用特定的设备信息或 UI 状态 Store。
 *
 * @param storeId - Store ID
 *
 * @example
 * ```ts
 * // 应用初始化时添加自定义白名单
 * addStoreToWhitelist('customDeviceInfo')
 * addStoreToWhitelist('editorState')
 * ```
 */
export function addStoreToWhitelist(storeId: string): void {
  SKIP_STORES.add(storeId)
  logger.info(`Added store to whitelist: ${storeId}`)
}

/**
 * 批量添加 Store 到白名单
 *
 * 适用于不同平台需要添加各自的白名单 Store。
 *
 * @param storeIds - Store ID 数组
 *
 * @example
 * ```ts
 * // Mobile 平台初始化
 * addStoresToWhitelist([
 *   'mobileSettings',
 *   'pushNotifications',
 *   'biometricAuth'
 * ])
 *
 * // Desktop 平台初始化
 * addStoresToWhitelist([
 *   'windowState',
 *   'recentFiles',
 *   'shortcuts'
 * ])
 * ```
 */
export function addStoresToWhitelist(storeIds: string[]): void {
  for (const storeId of storeIds) {
    SKIP_STORES.add(storeId)
  }
  logger.info(`Added ${storeIds.length} stores to whitelist`, { storeIds })
}

/**
 * 从白名单移除 Store
 *
 * @param storeId - Store ID
 */
export function removeStoreFromWhitelist(storeId: string): void {
  SKIP_STORES.delete(storeId)
  logger.info(`Removed store from whitelist: ${storeId}`)
}

/**
 * 获取当前白名单
 *
 * @returns Store ID 集合
 */
export function getWhitelistedStores(): ReadonlySet<string> {
  return SKIP_STORES
}
