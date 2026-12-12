/**
 * X Note 录音笔服务模块
 * 提供完整的录音笔 BLE 功能
 */

export * from './constants'
export {
  type XNoteEventName,
  type XNoteEventPayloads,
  XNoteEvents,
  xnoteEventBus
} from './events'
export { XNoteProtocol } from './protocol'
export { XNoteService, xnoteService } from './service'
export { type ConnectionStatus, ConnectionStatusEnum, useXNoteStore } from './store'
export * from './types'
