/**
 * Conversation Service - 主入口
 *
 * 对话流程服务的统一导出入口
 */

// ==================== API Types ====================
export type { CreateConversationResponse } from '../../api/agent/types'
// ==================== Components ====================
export { default as UniversalIframe } from './components/UniversalIframe.vue'
export { default as SrcdocIframe } from './components/SrcdocIframe.vue'
// ==================== Composables ====================
export { type StreamableMethods, useCanvasStreamable } from './composables/useCanvasStreamable'
export { useIframeBridge } from './composables/useIframeBridge'
export { useOffice } from './composables/useOffice'
export { useHtmlStreamProcessor } from './composables/useHtmlStreamProcessor'
export { useTTSAutoPlay, type TTSAutoPlayOptions } from './composables/useTTSAutoPlay'
export type { ConversationEventName, ConversationEventPayloads } from './events'
// ==================== EventBus ====================
export { ConversationEvents, conversationEventBus } from './events'
// ==================== Service 单例 ====================
export { ConversationService, conversationService } from './service'
export type { UploadingFile } from './stores/conversation'
// ==================== Stores ====================
export { useConversationStore } from './stores/conversation'
export { useEmployeeStore } from './stores/employee'
export { usePreviewStore } from './stores/preview'
// ==================== Types ====================
export * from './types'
export * from './utils/file-preview'
export {
  createIframeBridge,
  IframeBridge,
  type IframeBridgeConfig,
  type IframeMessageHandlers
} from './utils/iframe-bridge'
export {
  type IframeMessage,
  IframeMessageTypeEnum,
  isAllowedOrigin,
  isValidIframeMessage,
  type StreamContentCompleteMessage,
  type StreamContentUpdateMessage
} from './utils/iframe-message'
// ==================== Utils ====================
export * from './utils/message-parser'
export { htmlProcessor } from './utils/html-processor'
export { morphIframeContent } from './utils/dom-morpher'
export { cdnReplacer } from './utils/cdn-replacer'
export { globalResourceLoader } from './utils/global-resource-loader'
export { canvasCardResourceInjector } from './utils/canvas-card-resource-injector'
// ==================== URL 工具 ====================
export { UrlHelper } from './utils/url-helper'
export { generateIdFromUrl, isValidDocumentId } from './utils/url-to-id'
