/**
 * Claw Remote Store
 * 管理远程配对状态、消息列表、流式 assistant 内容
 *
 * 不使用 useWebSocket composable（它绑组件 onUnmounted 会导致页面切换时断连）。
 * 直接用原生 WebSocket + 手动重连。
 */

import { createLogger } from '@dintal/common'
import { useOnline } from '@vueuse/core'
import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import {
  ClawRemoteStatus,
  WsRelayStatus,
  type ClawRemoteStatusType,
  type WsRelayStatusType,
  type PairErrorCode,
  type MessageItem,
  type SessionListItem,
  type DeviceItem,
  type WsInboundFrame,
} from './types'

const logger = createLogger('ClawRemoteStore')

const PAIR_TIMEOUT = 15000
const RESUME_DELAY = 300
// 自动重连最大次数：达到上限后停止重连并置为 Failed，由用户手动点击「重试」
export const MAX_RECONNECT_ATTEMPTS = 10
const HEARTBEAT_INTERVAL = 20000
const HEARTBEAT_TIMEOUT = 10000
const CONNECT_TIMEOUT = 5000
const REPARE_RETRY_DELAY = 5000
const MAX_REPARE_RETRIES = 6
// app_auth 无响应的兜底超时：旧版 relay 不认识 app_auth 帧会静默丢弃，
// 不回 app_auth_ok/app_auth_error，导致一直卡在"正在验证账号"。超时后报
// AUTH_TIMEOUT，PairPage 监听到 authError 即降级到 PIN 手输。
const AUTH_TIMEOUT = 8000

export const useClawRemoteStore = defineStore('clawRemote', () => {
  // ─── State ───

  const status = ref<ClawRemoteStatusType>(ClawRemoteStatus.Idle)
  const sessionId = ref<string>('')
  const machineId = ref<string>('')
  const pairError = ref<{ code: PairErrorCode; message: string } | null>(null)
  const messages = ref<MessageItem[]>([])
  const streamingContent = ref<string>('')
  const hasMore = ref(false)
  const nextBefore = ref<string | null>(null)
  const loadingHistory = ref(false)
  const sessions = ref<SessionListItem[]>([])
  const loadingSessions = ref(false)
  // Mac 端临时断开、relay 处于 grace 等待期（claw_disconnecting → claw_reconnected / CLAW_OFFLINE）
  const clawReconnecting = ref(false)

  // ─── Background resume ───

  let lastPairCredentials: { machineId: string; pin: string } | null = null
  const isBackgrounded = ref(false)
  const isResuming = ref(false)
  let finalReceived = false

  // ─── Token direct-connect (same-account) ───

  // When connected by account token, we re-send app_auth (not PIN) on reconnect.
  // connectMode tracks which auth path this connection uses.
  let connectMode: 'pin' | 'token' = 'pin'
  let lastAuthToken: string | null = null
  let pendingPairMachineId: string | null = null // auto-pair target after auth
  let authTimer: ReturnType<typeof setTimeout> | null = null
  const verifiedSub = ref<string>('')
  const devices = ref<DeviceItem[]>([])
  const authError = ref<{ code: string; message: string } | null>(null)
  const isAuthenticating = ref(false)

  // ─── Raw WebSocket ───

  let socket: WebSocket | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let reconnectCount = 0
  let currentUrl = ''
  let manualClose = false
  let pairTimer: ReturnType<typeof setTimeout> | null = null
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null
  let heartbeatAckTimer: ReturnType<typeof setTimeout> | null = null
  let connectTimeoutTimer: ReturnType<typeof setTimeout> | null = null
  let rePairTimer: ReturnType<typeof setTimeout> | null = null
  let rePairRetries = 0
  let isAutoRePair = false
  let heartbeatAckReceived = false

  const isConnected = ref(false)
  const wsRelayStatus = ref<WsRelayStatusType>(WsRelayStatus.Disconnected)
  const reconnectAttempt = ref(0)

  function wsConnect(url: string) {
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      return
    }
    currentUrl = url
    manualClose = false
    wsRelayStatus.value = WsRelayStatus.Connecting

    try {
      socket = new WebSocket(url)
    } catch (e) {
      logger.error('WebSocket create failed', e)
      scheduleReconnect()
      return
    }

    connectTimeoutTimer = setTimeout(() => {
      if (socket && socket.readyState === WebSocket.CONNECTING) {
        logger.warn('Connection timeout, closing')
        socket.close()
        socket = null
      }
    }, CONNECT_TIMEOUT)

    socket.onopen = () => {
      if (connectTimeoutTimer) {
        clearTimeout(connectTimeoutTimer)
        connectTimeoutTimer = null
      }
      logger.info('WS connected')
      isConnected.value = true
      reconnectCount = 0
      reconnectAttempt.value = 0
      wsRelayStatus.value = WsRelayStatus.Connected
      if (status.value === ClawRemoteStatus.Idle || status.value === ClawRemoteStatus.Connecting) {
        status.value = ClawRemoteStatus.Connecting
      }
      startHeartbeat()
      // Auto re-auth/re-pair after reconnect using whichever mode we connected with
      if (connectMode === 'token' && lastAuthToken) {
        setTimeout(() => {
          if (lastAuthToken && isConnected.value) {
            logger.info('Auto re-auth (token) after reconnect')
            isAutoRePair = true
            // Re-pair the same device automatically once auth succeeds
            pendingPairMachineId = machineId.value || pendingPairMachineId
            authByToken(lastAuthToken)
          }
        }, RESUME_DELAY)
      } else if (lastPairCredentials) {
        setTimeout(() => {
          if (lastPairCredentials && isConnected.value) {
            logger.info('Auto re-pairing (pin) after reconnect')
            isAutoRePair = true
            pair(lastPairCredentials.machineId, lastPairCredentials.pin)
          }
        }, RESUME_DELAY)
      }
    }

    socket.onmessage = (event) => {
      try {
        const frame: WsInboundFrame = JSON.parse(event.data)
        handleFrame(frame)
      } catch (e) {
        logger.error('Failed to parse WS message', e)
      }
    }

    socket.onclose = (event) => {
      if (connectTimeoutTimer) {
        clearTimeout(connectTimeoutTimer)
        connectTimeoutTimer = null
      }
      stopHeartbeat()
      logger.info('WS closed', 'code=' + event.code, 'reason=' + event.reason)
      isConnected.value = false
      socket = null

      // Replaced by another device — do not reconnect
      if (event.code === 4000) {
        logger.info('Replaced by another device, not reconnecting')
        pairError.value = { code: 'ALREADY_PAIRED', message: event.reason || 'Replaced by new app' }
        // 保留 lastPairCredentials / lastAuthToken：支撑用户手动「重新连接」抢回；
        // 不自动重连，避免两台设备互踢死循环。
        status.value = ClawRemoteStatus.Idle
        wsRelayStatus.value = WsRelayStatus.Disconnected
        return
      }

      if (!manualClose) {
        if (isBackgrounded.value && lastPairCredentials) {
          logger.info('Background disconnect, preserving pair state for resume')
          wsRelayStatus.value = WsRelayStatus.Disconnected
        } else if (status.value === ClawRemoteStatus.Chatting || status.value === ClawRemoteStatus.Paired) {
          pairError.value = { code: 'CLAW_OFFLINE', message: 'Connection lost' }
          status.value = ClawRemoteStatus.Idle
          scheduleReconnect()
        } else {
          scheduleReconnect()
        }
      } else {
        wsRelayStatus.value = WsRelayStatus.Disconnected
      }
    }

    socket.onerror = (e) => {
      logger.error('WS error', e)
    }
  }

  function wsSend(data: object): boolean {
    if (!socket || socket.readyState !== WebSocket.OPEN) return false
    try {
      socket.send(JSON.stringify(data))
      return true
    } catch (e) {
      logger.error('WS send failed', e)
      return false
    }
  }

  function wsDisconnect() {
    manualClose = true
    stopHeartbeat()
    if (connectTimeoutTimer) {
      clearTimeout(connectTimeoutTimer)
      connectTimeoutTimer = null
    }
    if (rePairTimer) {
      clearTimeout(rePairTimer)
      rePairTimer = null
    }
    rePairRetries = 0
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    reconnectCount = 0
    if (socket) {
      socket.close()
      socket = null
    }
    isConnected.value = false
    wsRelayStatus.value = WsRelayStatus.Disconnected
  }

  function scheduleReconnect() {
    if (manualClose) return
    // 达到最大重连次数：停止自动重连，置为 Failed，由用户手动点击「重试」
    if (reconnectCount >= MAX_RECONNECT_ATTEMPTS) {
      logger.warn(`Max reconnect attempts (${MAX_RECONNECT_ATTEMPTS}) reached, giving up`)
      if (reconnectTimer) {
        clearTimeout(reconnectTimer)
        reconnectTimer = null
      }
      wsRelayStatus.value = WsRelayStatus.Failed
      return
    }
    reconnectCount++
    reconnectAttempt.value = reconnectCount
    wsRelayStatus.value = WsRelayStatus.Reconnecting
    const delay = Math.min(1000 * Math.pow(2, reconnectCount - 1) + Math.random() * 500, 30000)
    logger.info(`Reconnecting in ${Math.round(delay)}ms (attempt ${reconnectCount})`)
    reconnectTimer = setTimeout(() => {
      wsConnect(currentUrl)
    }, delay)
  }

  // 网络恢复自动重试：飞行模式/电梯等长断网会耗尽 MAX_RECONNECT_ATTEMPTS 置 Failed，
  // 此后只能手动重试；监听 offline → online 沿，自动唤起 retryRelayConnect。
  // Reconnecting 状态也提前重试（不等退避计时器）。sync flush 便于单测同步断言。
  const online = useOnline()
  watch(
    online,
    (isOnline, wasOnline) => {
      if (!isOnline || wasOnline) return
      if (
        !manualClose &&
        currentUrl &&
        (wsRelayStatus.value === WsRelayStatus.Failed || wsRelayStatus.value === WsRelayStatus.Reconnecting)
      ) {
        logger.info('Network recovered, retrying relay connection')
        retryRelayConnect()
      }
    },
    { flush: 'sync' },
  )

  function retryRelayConnect() {
    if (!currentUrl) return
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    reconnectCount = 0
    reconnectAttempt.value = 0
    wsRelayStatus.value = WsRelayStatus.Connecting
    if (socket) {
      socket.close()
      socket = null
    }
    wsConnect(currentUrl)
  }

  function startHeartbeat() {
    stopHeartbeat()
    heartbeatAckReceived = false
    heartbeatTimer = setInterval(() => {
      if (!socket || socket.readyState !== WebSocket.OPEN) return
      wsSend({ type: 'heartbeat', ts: Date.now() })
      // Only enforce ack timeout after relay has proven it supports heartbeat_ack
      if (heartbeatAckReceived) {
        heartbeatAckTimer = setTimeout(() => {
          logger.warn('Heartbeat ack timeout, closing socket')
          if (socket) {
            socket.close()
            socket = null
          }
        }, HEARTBEAT_TIMEOUT)
      }
    }, HEARTBEAT_INTERVAL)
  }

  function stopHeartbeat() {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
    if (heartbeatAckTimer) {
      clearTimeout(heartbeatAckTimer)
      heartbeatAckTimer = null
    }
  }

  // ─── Getters ───

  const isPaired = computed(() =>
    status.value === ClawRemoteStatus.Paired || status.value === ClawRemoteStatus.Chatting,
  )
  const isStreaming = computed(() => streamingContent.value.length > 0)

  // ─── Frame handler ───

  function handleFrame(frame: WsInboundFrame) {
    switch (frame.type) {
      case 'connection':
        logger.debug('server assigned clientId:', frame.payload.clientId)
        break

      case 'paired':
        clearPairTimer()
        clearReclaimTimer()
        isReclaiming.value = false
        logger.info('paired', frame)
        status.value = ClawRemoteStatus.Paired
        sessionId.value = frame.session_id
        machineId.value = frame.machine_id
        pairError.value = null
        rePairRetries = 0
        isAutoRePair = false
        if (rePairTimer) {
          clearTimeout(rePairTimer)
          rePairTimer = null
        }
        messages.value = []
        hasMore.value = false
        nextBefore.value = null
        requestHistory()
        requestSessionList()
        break

      case 'pair_error':
        clearPairTimer()
        logger.warn('pair_error', frame.code, frame.message)
        pairError.value = { code: frame.code, message: frame.message }
        if (status.value === ClawRemoteStatus.Pairing) {
          status.value = ClawRemoteStatus.Connecting
        }
        // Only retry if this was an automatic re-pair (not user-initiated)
        if (
          isAutoRePair &&
          (frame.code === 'INVALID_MACHINE_ID' || frame.code === 'CLAW_OFFLINE') &&
          lastPairCredentials &&
          rePairRetries < MAX_REPARE_RETRIES
        ) {
          rePairRetries++
          logger.info(`Claw not ready, retrying pair in ${REPARE_RETRY_DELAY}ms (${rePairRetries}/${MAX_REPARE_RETRIES})`)
          rePairTimer = setTimeout(() => {
            if (lastPairCredentials && isConnected.value) {
              pair(lastPairCredentials.machineId, lastPairCredentials.pin)
            }
          }, REPARE_RETRY_DELAY)
        } else {
          isAutoRePair = false
        }
        break

      case 'app_auth_ok':
        clearAuthTimer()
        logger.info('app_auth_ok', 'sub=' + frame.sub, 'devices=' + frame.devices.length)
        isAuthenticating.value = false
        authError.value = null
        verifiedSub.value = frame.sub
        devices.value = frame.devices
        // Auto-pair: explicit pending target (reconnect) or a single device.
        if (pendingPairMachineId && frame.devices.some(d => d.machine_id === pendingPairMachineId)) {
          const target = pendingPairMachineId
          pendingPairMachineId = null
          pairByToken(target)
        } else if (frame.devices.length === 1) {
          pairByToken(frame.devices[0]!.machine_id)
        } else {
          // 0 or multiple devices: surface to UI for selection (no auto-pair).
          pendingPairMachineId = null
          if (status.value === ClawRemoteStatus.Pairing || status.value === ClawRemoteStatus.Connecting) {
            status.value = ClawRemoteStatus.Connecting
          }
        }
        break

      case 'app_auth_error':
        clearAuthTimer()
        logger.warn('app_auth_error', frame.code, frame.message)
        isAuthenticating.value = false
        authError.value = { code: frame.code, message: frame.message }
        verifiedSub.value = ''
        devices.value = []
        // Token expired/invalid: drop cached token so we don't loop on reconnect.
        if (frame.code === 'TOKEN_EXPIRED' || frame.code === 'TOKEN_INVALID') {
          lastAuthToken = null
        }
        if (status.value === ClawRemoteStatus.Pairing) {
          status.value = ClawRemoteStatus.Connecting
        }
        break

      case 'message':
        if (frame.origin === 'claw' && frame.role === 'user') {
          finalReceived = false
          messages.value.push({
            role: 'user',
            content: frame.content,
            timestamp: new Date().toISOString(),
            source: 'claw',
          })
        }
        break

      case 'token': {
        if (finalReceived) {
          // token 是累积全量快照：旧轮迟到帧必为上一条 assistant 内容的前缀；
          // 非前缀 ⇒ 新一轮流式（Mac 用户消息帧可能在断线窗口丢失，不能依赖它复位门控）
          const lastAssistant = [...messages.value].reverse().find(m => m.role === 'assistant')
          if (lastAssistant && frame.content && lastAssistant.content.startsWith(frame.content)) {
            break
          }
          finalReceived = false
        }
        status.value = ClawRemoteStatus.Chatting
        streamingContent.value = frame.content
        break
      }

      case 'final':
        finalReceived = true
        messages.value.push({
          role: 'assistant',
          content: frame.content,
          timestamp: new Date().toISOString(),
        })
        streamingContent.value = ''
        break

      case 'history_result':
        handleHistoryResult(frame)
        break

      case 'error':
        logger.error('remote error:', frame.content)
        if (frame.content === 'CLAW_OFFLINE') {
          clawReconnecting.value = false
          pairError.value = { code: 'CLAW_OFFLINE', message: frame.message ?? 'Mac disconnected' }
          lastPairCredentials = null
          status.value = ClawRemoteStatus.Idle
        }
        break

      case 'claw_session_changed':
        logger.info('session changed by Mac', frame.session_id)
        sessionId.value = frame.session_id
        refreshCurrentSession()
        break

      case 'session_list':
        clearSessionListTimer()
        sessions.value = frame.sessions ?? []
        loadingSessions.value = false
        break

      case 'heartbeat_ack':
        heartbeatAckReceived = true
        if (heartbeatAckTimer) {
          clearTimeout(heartbeatAckTimer)
          heartbeatAckTimer = null
        }
        break

      case 'claw_reconnected':
        logger.info('Claw reconnected after temporary disconnect')
        clawReconnecting.value = false
        pairError.value = null
        if (status.value === ClawRemoteStatus.Connecting || status.value === ClawRemoteStatus.Idle) {
          if (lastPairCredentials) {
            status.value = ClawRemoteStatus.Paired
          }
        }
        // Mac 断线窗口内 claw/relay 两层均无消息缓存（静默丢弃），
        // 无条件整体补拉，否则漏掉的消息只有切换会话才能看到。
        if (isPaired.value) {
          refreshCurrentSession()
        }
        break

      case 'claw_disconnecting':
        logger.info('Claw temporarily disconnecting, grace period:', frame.grace_seconds)
        clawReconnecting.value = true
        break
    }
  }

  function handleHistoryResult(frame: {
    messages?: MessageItem[] | null
    has_more: boolean
    next_before: string | null
  }) {
    const incoming = (frame.messages ?? []).filter(m => m.role === 'user' || m.role === 'assistant')
    logger.info(`history_result: incoming=${incoming.length} existing=${messages.value.length} has_more=${frame.has_more} next_before=${frame.next_before}`)
    messages.value = [...incoming, ...messages.value]
    logger.info(`history_result: total=${messages.value.length}`)
    hasMore.value = frame.has_more
    nextBefore.value = frame.next_before
    loadingHistory.value = false

    if (status.value === ClawRemoteStatus.Paired) {
      status.value = ClawRemoteStatus.Chatting
    }
  }

  // ─── Actions ───

  function connectToRelay(url: string) {
    status.value = ClawRemoteStatus.Connecting
    pairError.value = null
    reconnectCount = 0
    reconnectAttempt.value = 0
    wsConnect(url)
  }

  function clearPairTimer() {
    if (pairTimer) {
      clearTimeout(pairTimer)
      pairTimer = null
    }
  }

  // ─── Reclaim after being replaced (close 4000) ───

  const RECLAIM_TIMEOUT = 20000
  const isReclaiming = ref(false)
  let reclaimTimer: ReturnType<typeof setTimeout> | null = null

  function clearReclaimTimer() {
    if (reclaimTimer) {
      clearTimeout(reclaimTimer)
      reclaimTimer = null
    }
  }

  // 被其他设备替换后，由用户显式发起的抢回。自动路径禁止调用（防互踢循环）。
  // token 主路径：wsConnect.onopen 内置分支会自动 app_auth → app_pair_token 原 machineId；
  // PIN 兼容路径：onopen 用保留的 lastPairCredentials 自动 app_pair。
  function reclaimPairing() {
    if (!currentUrl || isReclaiming.value) return
    isReclaiming.value = true
    pairError.value = null
    status.value = ClawRemoteStatus.Connecting
    reconnectCount = 0
    reconnectAttempt.value = 0
    clearReclaimTimer()
    // 总超时收口：链路各段超时（连接 5s/auth 8s/pair 15s）失败后 status 会停在
    // Connecting 且无 UI 出路；20s 内没到 Paired 一律判失败，恢复 ALREADY_PAIRED
    // 横幅初始态（按钮重新出现，可再试），杜绝「连接中」橙点无限挂起。
    reclaimTimer = setTimeout(() => {
      if (isReclaiming.value && !isPaired.value) {
        logger.warn('Reclaim timed out, restoring replaced state')
        isReclaiming.value = false
        wsDisconnect()
        pairError.value = { code: 'ALREADY_PAIRED', message: 'Reclaim timed out' }
        status.value = ClawRemoteStatus.Idle
      }
    }, RECLAIM_TIMEOUT)
    wsConnect(currentUrl)
  }

  function pair(targetMachineId: string, pin: string) {
    connectMode = 'pin'
    status.value = ClawRemoteStatus.Pairing
    pairError.value = null
    clearPairTimer()
    lastPairCredentials = { machineId: targetMachineId, pin }
    pairTimer = setTimeout(() => {
      if (status.value === ClawRemoteStatus.Pairing) {
        pairError.value = { code: 'PAIR_TIMEOUT', message: 'Pair timeout' }
        status.value = ClawRemoteStatus.Connecting
      }
    }, PAIR_TIMEOUT)
    wsSend({ type: 'app_pair', machine_id: targetMachineId, pin })
  }

  // ─── Token direct-connect actions ───

  // authByToken authenticates the connection by Keycloak access_token. relay
  // verifies it and replies app_auth_ok with this account's online devices.
  // The token/sub are passed in by the caller (PairPage) — the store does not
  // depend on the auth store directly.
  function authByToken(accessToken: string) {
    if (!accessToken) {
      authError.value = { code: 'AUTH_INVALID', message: 'No access token' }
      return
    }
    connectMode = 'token'
    lastAuthToken = accessToken
    // Token path supersedes any stale PIN credentials.
    lastPairCredentials = null
    authError.value = null
    pairError.value = null
    isAuthenticating.value = true
    if (status.value === ClawRemoteStatus.Idle || status.value === ClawRemoteStatus.Connecting) {
      status.value = ClawRemoteStatus.Connecting
    }
    clearAuthTimer()
    authTimer = setTimeout(() => {
      if (isAuthenticating.value) {
        logger.warn('app_auth timed out (relay may not support token auth), falling back')
        isAuthenticating.value = false
        // Surface as authError so PairPage falls back to PIN pairing.
        authError.value = { code: 'AUTH_TIMEOUT', message: 'Account verification timed out' }
      }
    }, AUTH_TIMEOUT)
    wsSend({ type: 'app_auth', access_token: accessToken })
  }

  function clearAuthTimer() {
    if (authTimer) {
      clearTimeout(authTimer)
      authTimer = null
    }
  }

  // pairByToken binds to a specific device after a successful app_auth. relay
  // authorizes it against the verified sub on the connection — no PIN needed.
  function pairByToken(targetMachineId: string) {
    connectMode = 'token'
    status.value = ClawRemoteStatus.Pairing
    pairError.value = null
    clearPairTimer()
    machineId.value = targetMachineId
    pairTimer = setTimeout(() => {
      if (status.value === ClawRemoteStatus.Pairing) {
        pairError.value = { code: 'PAIR_TIMEOUT', message: 'Pair timeout' }
        status.value = ClawRemoteStatus.Connecting
      }
    }, PAIR_TIMEOUT)
    wsSend({ type: 'app_pair_token', machine_id: targetMachineId })
  }

  function sendMessage(content: string) {
    if (!isPaired.value || !content.trim()) return
    finalReceived = false
    const msg: MessageItem = {
      role: 'user',
      content: content.trim(),
      timestamp: new Date().toISOString(),
      source: 'app',
    }
    messages.value.push(msg)
    wsSend({ type: 'message', session_id: sessionId.value, content: msg.content })
  }

  function requestHistory(limit = 50) {
    if (loadingHistory.value) return
    loadingHistory.value = true
    const payload: Record<string, unknown> = {
      type: 'history',
      session_id: sessionId.value,
      limit,
    }
    if (nextBefore.value) {
      payload.before = nextBefore.value
    }
    if (!wsSend(payload)) {
      loadingHistory.value = false
    }
  }

  // 清空当前会话视图并整体补拉历史。
  // 用于断点恢复场景：history_result 是 prepend 合并，不清空会产生重复消息。
  function refreshCurrentSession() {
    messages.value = []
    streamingContent.value = ''
    hasMore.value = false
    nextBefore.value = null
    loadingHistory.value = false
    requestHistory()
  }

  const SESSION_LIST_TIMEOUT = 8000
  let sessionListTimer: ReturnType<typeof setTimeout> | null = null

  function clearSessionListTimer() {
    if (sessionListTimer) {
      clearTimeout(sessionListTimer)
      sessionListTimer = null
    }
  }

  function requestSessionList() {
    loadingSessions.value = true
    clearSessionListTimer()
    if (!wsSend({ type: 'list_sessions' })) {
      // socket 已关：立即回滚，UI 落到空态/旧列表而非永久 spinner
      loadingSessions.value = false
      return
    }
    sessionListTimer = setTimeout(() => {
      logger.warn('session_list timed out')
      loadingSessions.value = false
    }, SESSION_LIST_TIMEOUT)
  }

  function switchSession(targetSessionId: string) {
    wsSend({ type: 'switch_session', session_id: targetSessionId })
  }

  function onBackground() {
    if (isPaired.value) {
      isBackgrounded.value = true
      logger.info('Entered background with active pair session')
    }
  }

  function onForeground() {
    if (!isBackgrounded.value) return
    isBackgrounded.value = false
    logger.info('Returned to foreground, checking connection state')

    if (isConnected.value && isPaired.value) {
      logger.info('Socket looks alive after foreground, probing and backfilling')
      // 探测：iOS 挂起期间 relay 可能已 terminate 这条连接（10s ping + 5s pong 超时），
      // 但 JS 侧 onclose 不一定及时触发。立即发一次心跳：若死链接，ack 超时
      // 会触发 close → onclose → scheduleReconnect → 自动重配对。
      wsSend({ type: 'heartbeat', ts: Date.now() })
      if (heartbeatAckReceived && !heartbeatAckTimer) {
        heartbeatAckTimer = setTimeout(() => {
          logger.warn('Foreground probe ack timeout, closing socket')
          if (socket) {
            socket.close()
            socket = null
          }
        }, HEARTBEAT_TIMEOUT)
      }
      // 补拉：后台期间 relay 可能已判定本端断开并通知过 claw（appPaired=false），
      // 这段时间 Mac 产生的消息已被丢弃，必须整体重拉。
      refreshCurrentSession()
      return
    }

    if (!lastPairCredentials) {
      logger.info('No saved credentials, cannot resume')
      pairError.value = { code: 'CLAW_OFFLINE', message: 'Connection lost' }
      status.value = ClawRemoteStatus.Idle
      return
    }

    resumeFromBackground()
  }

  function resumeFromBackground() {
    if (!lastPairCredentials || !currentUrl) return
    isResuming.value = true
    wsRelayStatus.value = WsRelayStatus.Reconnecting
    reconnectCount = 0
    reconnectAttempt.value = 0

    if (socket) {
      socket.close()
      socket = null
    }

    const savedOnOpen = () => {
      logger.info('WS reconnected for resume, re-pairing...')
      setTimeout(() => {
        if (lastPairCredentials) {
          pair(lastPairCredentials.machineId, lastPairCredentials.pin)
        }
      }, RESUME_DELAY)
    }

    manualClose = false
    wsRelayStatus.value = WsRelayStatus.Connecting

    try {
      socket = new WebSocket(currentUrl)
    } catch (e) {
      logger.error('Resume WS create failed', e)
      isResuming.value = false
      pairError.value = { code: 'CLAW_OFFLINE', message: 'Connection lost' }
      status.value = ClawRemoteStatus.Idle
      return
    }

    socket.onopen = () => {
      logger.info('WS connected (resume)')
      isConnected.value = true
      reconnectCount = 0
      reconnectAttempt.value = 0
      wsRelayStatus.value = WsRelayStatus.Connected
      savedOnOpen()
    }

    socket.onmessage = (event) => {
      try {
        const frame: WsInboundFrame = JSON.parse(event.data)
        if (isResuming.value && frame.type === 'paired') {
          isResuming.value = false
          logger.info('Resume successful')
        } else if (isResuming.value && frame.type === 'pair_error') {
          isResuming.value = false
          lastPairCredentials = null
          logger.warn('Resume failed:', frame.code)
        }
        handleFrame(frame)
      } catch (e) {
        logger.error('Failed to parse WS message', e)
      }
    }

    socket.onclose = () => {
      logger.info('WS closed (resume)')
      isConnected.value = false
      socket = null
      if (isResuming.value) {
        isResuming.value = false
        pairError.value = { code: 'CLAW_OFFLINE', message: 'Connection lost' }
        status.value = ClawRemoteStatus.Idle
      }
      if (!manualClose) {
        wsRelayStatus.value = WsRelayStatus.Disconnected
      }
    }

    socket.onerror = (e) => {
      logger.error('WS error (resume)', e)
    }
  }

  function disconnect() {
    clearPairTimer()
    clearAuthTimer()
    clearReclaimTimer()
    clearSessionListTimer()
    isReclaiming.value = false
    lastPairCredentials = null
    lastAuthToken = null
    pendingPairMachineId = null
    connectMode = 'pin'
    isResuming.value = false
    isBackgrounded.value = false
    wsDisconnect()
    reset()
  }

  function reset() {
    status.value = ClawRemoteStatus.Idle
    sessionId.value = ''
    machineId.value = ''
    pairError.value = null
    messages.value = []
    streamingContent.value = ''
    hasMore.value = false
    nextBefore.value = null
    loadingHistory.value = false
    sessions.value = []
    loadingSessions.value = false
    clearSessionListTimer()
    clawReconnecting.value = false
    clearReclaimTimer()
    isReclaiming.value = false
    wsRelayStatus.value = WsRelayStatus.Disconnected
    reconnectAttempt.value = 0
    verifiedSub.value = ''
    devices.value = []
    authError.value = null
    isAuthenticating.value = false
  }

  return {
    status,
    sessionId,
    machineId,
    pairError,
    messages,
    streamingContent,
    hasMore,
    nextBefore,
    loadingHistory,
    sessions,
    loadingSessions,
    clawReconnecting,
    isConnected,
    wsRelayStatus,
    reconnectAttempt,
    isPaired,
    isStreaming,
    isResuming,
    isBackgrounded,
    verifiedSub,
    devices,
    authError,
    isAuthenticating,
    isReclaiming,
    connectToRelay,
    retryRelayConnect,
    reclaimPairing,
    pair,
    authByToken,
    pairByToken,
    sendMessage,
    requestHistory,
    requestSessionList,
    switchSession,
    onBackground,
    onForeground,
    disconnect,
    reset,
  }
})
