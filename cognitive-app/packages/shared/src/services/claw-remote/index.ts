/**
 * Claw Remote — 远程 DinTalClaw 对话服务
 */

export { useClawRemoteStore, MAX_RECONNECT_ATTEMPTS } from './store'
export { ClawRemoteStatus, WsRelayStatus } from './types'
export type {
  ClawRemoteStatusType,
  WsRelayStatusType,
  PairErrorCode,
  MessageItem,
  WsInboundFrame,
} from './types'
