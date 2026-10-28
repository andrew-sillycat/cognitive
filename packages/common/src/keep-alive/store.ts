/**
 * Keep-Alive Store
 *
 * 跨平台页面缓存管理 Store
 *
 * 功能:
 * - 动态控制哪些组件被缓存 (通过 include 列表)
 * - 支持路由 meta 驱动的缓存策略
 * - 支持缓存组 (cacheGroup) - 一组相关页面共同缓存
 * - 支持离开时移除缓存 (leaveRmCache)
 * - LRU 缓存策略 (max 限制)
 * - 手动缓存控制 API
 *
 * 使用场景:
 * - TabBar 页面永久缓存
 * - 列表页 → 详情页返回时恢复滚动位置
 * - 多步骤表单保存中间状态
 * - 对话页缓存最近 N 个会话
 */

import { defineStore } from 'pinia'
import { createLogger } from '../utils/logger'

const logger = createLogger('KeepAliveStore')

export interface KeepAliveState {
  /**
   * 缓存的组件名称列表
   * 对应 <keep-alive :include="cachedViews">
   */
  cachedViews: string[]

  /**
   * 最大缓存数量 (LRU 策略)
   * 超出时移除最久未访问的缓存
   */
  max: number
}

export const useKeepAliveStore = defineStore('keepAlive', {
  state: (): KeepAliveState => ({
    cachedViews: [],
    max: 10 // 默认最多缓存 10 个组件
  }),

  getters: {
    /**
     * 检查组件是否已缓存
     */
    isCached:
      state =>
      (name: string): boolean => {
        return state.cachedViews.includes(name)
      },

    /**
     * 获取缓存数量
     */
    cacheCount: state => state.cachedViews.length
  },

  actions: {
    /**
     * 添加组件到缓存列表
     * @param name - 组件名称 (必须和组件的 name 选项一致)
     */
    addCache(name: string | string[]): void {
      const names = Array.isArray(name) ? name : [name]

      names.forEach(n => {
        if (!n) {
          logger.warn('尝试添加空的组件名到缓存')
          return
        }

        if (this.cachedViews.includes(n)) {
          // 已存在,移到最后 (LRU 更新访问时间)
          const index = this.cachedViews.indexOf(n)
          this.cachedViews.splice(index, 1)
          this.cachedViews.push(n)
          logger.debug(`更新缓存访问时间: ${n}`)
        } else {
          // 新增缓存
          this.cachedViews.push(n)
          logger.info(`添加缓存: ${n} (当前缓存数: ${this.cachedViews.length})`)

          // LRU 策略: 超出 max 时移除最久未访问的
          if (this.cachedViews.length > this.max) {
            const removed = this.cachedViews.shift()
            logger.info(`缓存已满,移除最久未访问: ${removed}`)
          }
        }
      })
    },

    /**
     * 从缓存列表移除组件
     * @param name - 组件名称或组件名称数组
     */
    removeCache(name: string | string[]): void {
      const names = Array.isArray(name) ? name : [name]

      names.forEach(n => {
        if (!n) return

        const index = this.cachedViews.indexOf(n)
        if (index > -1) {
          this.cachedViews.splice(index, 1)
          logger.info(`移除缓存: ${n} (剩余缓存数: ${this.cachedViews.length})`)
        }
      })
    },

    /**
     * 清除所有缓存
     * 使用场景: 用户登出、切换账号等
     */
    clearAllCache(): void {
      const count = this.cachedViews.length
      this.cachedViews = []
      logger.info(`清除所有缓存 (共 ${count} 个)`)
    },

    /**
     * 设置最大缓存数量
     * @param max - 最大缓存数量
     */
    setMax(max: number): void {
      if (max < 1) {
        logger.warn(`无效的 max 值: ${max}, 使用默认值 10`)
        this.max = 10
        return
      }

      this.max = max
      logger.info(`设置最大缓存数: ${max}`)

      // 如果当前缓存超出新的 max,移除多余的
      while (this.cachedViews.length > this.max) {
        const removed = this.cachedViews.shift()
        logger.info(`调整缓存上限,移除: ${removed}`)
      }
    },

    /**
     * 获取所有缓存的组件名称 (用于调试)
     */
    getCachedViews(): string[] {
      return [...this.cachedViews]
    }
  }
})
