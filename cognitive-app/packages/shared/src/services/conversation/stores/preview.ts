import { createLogger } from '@dintal/common'
import { defineStore } from 'pinia'
import type { MessageSegment } from '../types'

const logger = createLogger('PreviewStore')

/**
 * 预览 Store 状态接口
 */
interface PreviewStoreState {
  /** 完整的 segment 对象 */
  segment: MessageSegment | null
  /** 元数据 */
  metadata: {
    messageId?: string
    conversationId?: string
  }
}

/**
 * 预览 Store - 通用数据保存
 *
 * 设计原则:
 * - 只负责保存数据,不做业务逻辑处理
 * - 保存完整的 segment 对象,业务逻辑由 Composable 处理
 * - 支持未来扩展 (out-canvas-*, out-table-* 等各种类型)
 */
export const usePreviewStore = defineStore('conversation-preview', {
  // ============ 状态 ============
  state: (): PreviewStoreState => ({
    /**
     * 完整的 segment 对象
     * 不做任何解析,原封不动保存
     */
    segment: null,

    /**
     * 元数据
     */
    metadata: {
      messageId: undefined,
      conversationId: undefined
    }
  }),

  // ============ 计算属性 ============
  getters: {
    /** 是否有 segment 可预览 */
    hasSegment: state => state.segment !== null
  },

  // ============ Actions ============
  actions: {
    /**
     * 设置预览数据
     * @param params - 预览参数
     */
    setPreviewData(params: {
      segment: MessageSegment
      messageId?: string
      conversationId?: string
    }) {
      // 原封不动保存完整 segment
      this.segment = params.segment

      // 保存元数据
      this.metadata = {
        messageId: params.messageId,
        conversationId: params.conversationId
      }

      logger.info('Preview data set', {
        segmentType: params.segment?.type,
        segmentRole: params.segment?.role,
        hasContent: !!params.segment?.content
      })
    },

    /**
     * 清空预览数据
     */
    clearPreviewData() {
      this.segment = null
      this.metadata = {
        messageId: undefined,
        conversationId: undefined
      }
      logger.info('Preview data cleared')
    }
  }
})
