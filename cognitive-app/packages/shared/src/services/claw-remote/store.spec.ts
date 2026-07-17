import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useClawRemoteStore } from './store'
import { ClawRemoteStatus, WsRelayStatus } from './types'

// node 测试环境无 window/online 事件，mock useOnline 暴露可控 ref
vi.mock('@vueuse/core', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@vueuse/core')>()
  const { ref } = await import('vue')
  const onlineRef = ref(true)
  return { ...actual, useOnline: () => onlineRef, __onlineRef: onlineRef }
})

async function getOnlineRef() {
  const mod = (await import('@vueuse/core')) as unknown as { __onlineRef: { value: boolean } }
  return mod.__onlineRef
}

class MockWebSocket {
  static instances: MockWebSocket[] = []
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3
  readyState = MockWebSocket.CONNECTING
  sent: string[] = []
  onopen: (() => void) | null = null
  onmessage: ((e: { data: string }) => void) | null = null
  onclose: ((e: { code: number; reason: string }) => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  constructor(public url: string) {
    MockWebSocket.instances.push(this)
  }
  send(data: string) {
    this.sent.push(data)
  }
  close(code = 1000, reason = '') {
    this.readyState = MockWebSocket.CLOSED
    this.onclose?.({ code, reason })
  }
  // —— 测试辅助 ——
  open() {
    this.readyState = MockWebSocket.OPEN
    this.onopen?.()
  }
  receive(frame: object) {
    this.onmessage?.({ data: JSON.stringify(frame) })
  }
  sentTypes(): string[] {
    return this.sent.map((s) => JSON.parse(s).type)
  }
}

function lastSocket(): MockWebSocket {
  const ws = MockWebSocket.instances.at(-1)
  if (!ws) {
    throw new Error('no socket created')
  }
  return ws
}

/** 走完 连接 → 配对 → 首次历史拉取，进入 Chatting 状态 */
function enterChatting(store: ReturnType<typeof useClawRemoteStore>) {
  store.connectToRelay('ws://test/relay/')
  const ws = lastSocket()
  ws.open()
  ws.receive({ type: 'paired', session_id: 'sess-1', machine_id: 'mac-1' })
  ws.receive({ type: 'history_result', messages: [], has_more: false, next_before: null })
  return ws
}

describe('claw-remote store: claw_reconnected 补拉', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('Chatting 状态下收到 claw_reconnected 应重新拉取历史', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)
    expect(store.status).toBe(ClawRemoteStatus.Chatting)

    ws.sent.length = 0
    ws.receive({ type: 'claw_reconnected' })

    expect(ws.sentTypes()).toContain('history')
  })

  it('claw_reconnected 补拉前应清空旧消息与流式内容，避免与 prepend 合并重复', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    // 制造已有消息 + 流式中内容
    ws.receive({ type: 'message', origin: 'claw', role: 'user', content: 'hi' })
    ws.receive({ type: 'token', content: '思考中' })
    expect(store.messages.length).toBe(1)
    expect(store.streamingContent).toBe('思考中')

    ws.receive({ type: 'claw_reconnected' })

    expect(store.messages.length).toBe(0)
    expect(store.streamingContent).toBe('')
    // 补拉结果到达后渲染完整历史
    ws.receive({
      type: 'history_result',
      messages: [
        { role: 'user', content: 'hi', timestamp: '2026-06-10T00:00:00Z' },
        { role: 'assistant', content: '答案', timestamp: '2026-06-10T00:00:01Z' },
      ],
      has_more: false,
      next_before: null,
    })
    expect(store.messages.length).toBe(2)
  })
})

describe('claw-remote store: clawReconnecting 状态', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('claw_disconnecting 置位，claw_reconnected 复位', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    expect(store.clawReconnecting).toBe(false)
    ws.receive({ type: 'claw_disconnecting', grace_seconds: 60 })
    expect(store.clawReconnecting).toBe(true)
    ws.receive({ type: 'claw_reconnected' })
    expect(store.clawReconnecting).toBe(false)
  })

  it('grace 到期收到 CLAW_OFFLINE error 时复位', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)
    ws.receive({ type: 'claw_disconnecting', grace_seconds: 60 })
    ws.receive({ type: 'error', content: 'CLAW_OFFLINE', message: 'Mac disconnected' })
    expect(store.clawReconnecting).toBe(false)
  })
})

/** 走完 token 直连：连接 → app_auth → app_pair_token → paired → 首次历史，进入 Chatting */
function enterChattingByToken(store: ReturnType<typeof useClawRemoteStore>) {
  store.connectToRelay('ws://test/relay/')
  const ws = lastSocket()
  ws.open()
  store.authByToken('tok-abc')
  ws.receive({
    type: 'app_auth_ok',
    sub: 'user-1',
    devices: [{ machine_id: 'mac-1', session_id: 'sess-1', paired: false }],
  })
  ws.receive({ type: 'paired', session_id: 'sess-1', machine_id: 'mac-1' })
  ws.receive({ type: 'history_result', messages: [], has_more: false, next_before: null })
  return ws
}

describe('claw-remote store: 被其他设备替换（close 4000）', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('置 ALREADY_PAIRED 且不自动重连', () => {
    const store = useClawRemoteStore()
    const ws = enterChattingByToken(store)
    expect(store.status).toBe(ClawRemoteStatus.Chatting)

    const instancesBefore = MockWebSocket.instances.length
    ws.close(4000, 'Replaced by new app')

    expect(store.status).toBe(ClawRemoteStatus.Idle)
    expect(store.pairError?.code).toBe('ALREADY_PAIRED')
    vi.advanceTimersByTime(35_000)
    expect(MockWebSocket.instances.length).toBe(instancesBefore)
  })

  it('reclaimPairing 经 token 重认证并重配对原设备', () => {
    const store = useClawRemoteStore()
    const ws = enterChattingByToken(store)
    ws.close(4000, 'Replaced by new app')

    store.reclaimPairing()
    expect(store.isReclaiming).toBe(true)

    const ws2 = lastSocket()
    expect(ws2).not.toBe(ws)
    ws2.open()
    vi.advanceTimersByTime(300) // RESUME_DELAY 后自动重认证
    expect(ws2.sentTypes()).toContain('app_auth')

    ws2.receive({
      type: 'app_auth_ok',
      sub: 'user-1',
      devices: [{ machine_id: 'mac-1', session_id: 'sess-1', paired: true }],
    })
    expect(ws2.sentTypes()).toContain('app_pair_token')

    ws2.receive({ type: 'paired', session_id: 'sess-1', machine_id: 'mac-1' })
    expect(store.status).toBe(ClawRemoteStatus.Paired)
    expect(store.pairError).toBeNull()
    expect(store.isReclaiming).toBe(false)
  })

  it('抢回 20s 总超时后回到 ALREADY_PAIRED 横幅初始态', () => {
    const store = useClawRemoteStore()
    const ws = enterChattingByToken(store)
    ws.close(4000, 'Replaced by new app')

    store.reclaimPairing()
    // relay 不可达：socket 永远不 open，连接超时 → 退避重连循环
    vi.advanceTimersByTime(20_000)

    expect(store.isReclaiming).toBe(false)
    expect(store.pairError?.code).toBe('ALREADY_PAIRED')
    expect(store.status).toBe(ClawRemoteStatus.Idle)
  })
})

describe('claw-remote store: requestSessionList 防卡死', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('socket 已关时立即回滚 loadingSessions', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)
    ws.close(4000, 'Replaced by new app')

    store.requestSessionList()
    expect(store.loadingSessions).toBe(false)
  })

  it('发送成功但无回包，8s 超时后回滚', () => {
    const store = useClawRemoteStore()
    enterChatting(store)

    store.requestSessionList()
    expect(store.loadingSessions).toBe(true)
    vi.advanceTimersByTime(8_000)
    expect(store.loadingSessions).toBe(false)
  })

  it('收到 session_list 后清除超时计时器', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    store.requestSessionList()
    ws.receive({ type: 'session_list', sessions: [{ id: 's1', preview: 'p', color_index: 0 }] })
    expect(store.loadingSessions).toBe(false)
    expect(store.sessions.length).toBe(1)
    vi.advanceTimersByTime(8_000)
    expect(store.loadingSessions).toBe(false)
    expect(store.sessions.length).toBe(1)
  })
})

describe('claw-remote store: final 后 token 门控', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('Mac 用户消息帧丢失时，新一轮流式仍应渲染', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    ws.receive({ type: 'message', origin: 'claw', role: 'user', content: '问题一' })
    ws.receive({ type: 'token', content: '这是上一轮' })
    ws.receive({ type: 'final', content: '这是上一轮的完整回答' })
    expect(store.streamingContent).toBe('')

    // 模拟用户消息帧在断线窗口丢失，直接来新一轮 token
    ws.receive({ type: 'token', content: '新一轮回答开头' })
    expect(store.streamingContent).toBe('新一轮回答开头')
    expect(store.status).toBe(ClawRemoteStatus.Chatting)
  })

  it('旧轮迟到 token（旧文前缀）不复活流式气泡', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    ws.receive({ type: 'message', origin: 'claw', role: 'user', content: '问题一' })
    ws.receive({ type: 'final', content: '这是上一轮的完整回答' })

    ws.receive({ type: 'token', content: '这是上一轮' })
    expect(store.streamingContent).toBe('')
  })
})

describe('claw-remote store: 网络恢复自动重试', () => {
  beforeEach(async () => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
    ;(await getOnlineRef()).value = true
  })

  it('Failed 状态下网络恢复应自动重试', async () => {
    const store = useClawRemoteStore()
    const online = await getOnlineRef()
    store.connectToRelay('ws://test/relay/')
    // 模拟连接一直失败直到耗尽 10 次重连（每次 5s 连接超时 + 退避 ≤30s）
    vi.advanceTimersByTime(10 * 60_000)
    expect(store.wsRelayStatus).toBe(WsRelayStatus.Failed)

    const instancesBefore = MockWebSocket.instances.length
    online.value = false
    online.value = true

    expect(MockWebSocket.instances.length).toBeGreaterThan(instancesBefore)
    expect(store.wsRelayStatus).toBe(WsRelayStatus.Connecting)
  })

  it('手动断开后网络恢复不重试', async () => {
    const store = useClawRemoteStore()
    const online = await getOnlineRef()
    const ws = enterChatting(store)
    expect(ws).toBeTruthy()
    store.disconnect()

    const instancesBefore = MockWebSocket.instances.length
    online.value = false
    online.value = true

    expect(MockWebSocket.instances.length).toBe(instancesBefore)
  })
})

describe('claw-remote store: onForeground 探测与补拉', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
    MockWebSocket.instances = []
    vi.stubGlobal('WebSocket', MockWebSocket)
  })

  it('回前台且 socket 看似存活时，应发心跳探测并补拉历史', () => {
    const store = useClawRemoteStore()
    const ws = enterChatting(store)

    store.onBackground()
    ws.sent.length = 0
    store.onForeground()

    const types = ws.sentTypes()
    expect(types).toContain('heartbeat')
    expect(types).toContain('history')
  })
})
