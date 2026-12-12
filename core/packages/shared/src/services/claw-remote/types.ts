/**
 * Claw Remote — 类型定义
 * 与 de-user-websocket/src/claw-types.ts 协议对齐
 */

// ─── 连接状态机 ───

export const ClawRemoteStatus = {
  Idle: 'idle',
  Connecting: 'connecting',
  Pairing: 'pairing',
  Paired: 'paired',
  Chatting: 'chatting',
} as const

export type ClawRemoteStatusType = (typeof ClawRemoteStatus)[keyof typeof ClawRemoteStatus]

/** 与中继服务器的 WebSocket 连接状态（独立于配对状态机） */
export const WsRelayStatus = {
  Disconnected: 'disconnected',
  Connecting: 'connecting',
  Connected: 'connected',
  Reconnecting: 'reconnecting',
  Failed: 'failed',
} as const

export type WsRelayStatusType = (typeof WsRelayStatus)[keyof typeof WsRelayStatus]

// ─── Pair error codes (§3.4) ───

export type PairErrorCode =
  | 'CLAW_OFFLINE'
  | 'WRONG_PIN'
  | 'EXPIRED_PIN'
  | 'RATE_LIMITED'
  | 'ALREADY_PAIRED'
  | 'INVALID_MACHINE_ID'
  | 'NOT_PAIRED'
  | 'AUTH_INVALID'
  | 'MULTIPLE_CLAWS'
  | 'PAIR_TIMEOUT'

// ─── WS 帧（入站） ───

export interface WsConnectionFrame {
  type: 'connection'
  payload: { clientId: string; message: string }
}

export interface WsPairedFrame {
  type: 'paired'
  session_id: string
  machine_id: string
  via: 'pin' | 'token'
}

export interface WsPairErrorFrame {
  type: 'pair_error'
  code: PairErrorCode
  message: string
}

// ─── 同账号直连（token） ───

/** 当前账号名下的一台在线 Mac 设备（app_auth_ok 返回） */
export interface DeviceItem {
  machine_id: string
  session_id: string
  paired: boolean
}

/** relay 验签 access_token 成功，返回可信 sub + 该账号在线设备列表 */
export interface WsAppAuthOkFrame {
  type: 'app_auth_ok'
  sub: string
  devices: DeviceItem[]
}

/** relay 验签失败（token 无效或过期） */
export interface WsAppAuthErrorFrame {
  type: 'app_auth_error'
  code: 'TOKEN_INVALID' | 'TOKEN_EXPIRED' | 'AUTH_INVALID'
  message: string
}

export interface WsTokenFrame {
  type: 'token'
  session_id: string
  content: string
}

export interface WsFinalFrame {
  type: 'final'
  session_id: string
  content: string
}

export interface WsHistoryResultFrame {
  type: 'history_result'
  session_id: string
  /** Relay/Mac may send JSON null when history is empty (Go nil slice). */
  messages?: MessageItem[] | null
  has_more: boolean
  next_before: string | null
}

export interface WsMessageFrame {
  type: 'message'
  session_id: string
  content: string
  role?: 'user' | 'assistant'
  origin?: 'claw'
}

export interface WsErrorFrame {
  type: 'error'
  content: string
  message?: string
}

export interface WsClawSessionChangedFrame {
  type: 'claw_session_changed'
  session_id: string
}

// ─── Session list (主动切换) ───

export interface SessionListItem {
  id: string
  preview: string
  updated_at: string
  color_index: number
}

export interface WsSessionListFrame {
  type: 'session_list'
  sessions: SessionListItem[]
  active_id: string
}

export interface WsHeartbeatAckFrame {
  type: 'heartbeat_ack'
  ts: number
}

export interface WsClawReconnectedFrame {
  type: 'claw_reconnected'
}

export interface WsClawDisconnectingFrame {
  type: 'claw_disconnecting'
  grace_seconds: number
}

export type WsInboundFrame =
  | WsConnectionFrame
  | WsPairedFrame
  | WsPairErrorFrame
  | WsAppAuthOkFrame
  | WsAppAuthErrorFrame
  | WsTokenFrame
  | WsFinalFrame
  | WsMessageFrame
  | WsHistoryResultFrame
  | WsErrorFrame
  | WsClawSessionChangedFrame
  | WsSessionListFrame
  | WsHeartbeatAckFrame
  | WsClawReconnectedFrame
  | WsClawDisconnectingFrame

// ─── 消息项（UI 展示） ───

export interface MessageItem {
  role: 'user' | 'assistant'
  content: string
  timestamp: string
  source?: string
}
