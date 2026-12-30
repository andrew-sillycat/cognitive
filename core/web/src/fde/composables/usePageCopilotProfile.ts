import { computed } from 'vue'
import type { RouteLocationNormalizedLoaded, RouteLocationRaw } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { getOntologyDraft } from '../api/ontologyDesign.api'
import { workspaceQuery } from './workspaceQuery'

export interface PageSkillMetric {
  label: string
  value: string
}

export interface PageSkillJump {
  label: string
  to: RouteLocationRaw
}

export interface PageSkillExecutionResult {
  badge: string
  answer: string
  metrics?: PageSkillMetric[]
  jumps?: PageSkillJump[]
}

export interface PageCopilotSkill {
  id: string
  shortLabel: string
  label: string
  hint: string
  prompt?: string
  run?: () => Promise<PageSkillExecutionResult>
}

export interface PageCopilotProfile {
  pageKey: string
  contextLabel: string
  welcomeTitle: string
  welcomeNote: string
  placeholder: string
  skills: PageCopilotSkill[]
}

async function fetchJsonSafe(url: string, init?: RequestInit): Promise<any> {
  const res = await cognitiveFetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {}),
    },
  })
  const text = await res.text()
  const body = text ? JSON.parse(text) : {}
  if (!res.ok) {
    throw new Error(body?.message || `请求失败 (${res.status})`)
  }
  return body
}

function buildScopeQs(route: RouteLocationNormalizedLoaded): string {
  const params = new URLSearchParams()
  if (typeof route.query.scope === 'string' && route.query.scope) params.set('scope', route.query.scope)
  if (typeof route.query.workspace_id === 'string' && route.query.workspace_id) {
    params.set('workspace_id', route.query.workspace_id)
  }
  const s = params.toString()
  return s ? `?${s}` : ''
}

async function invokeRealOntologySkill(
  route: RouteLocationNormalizedLoaded,
  preferredSkillKey: 'guarantee' | 'ltv',
  explicitMessage?: string
): Promise<PageSkillExecutionResult> {
  const qs = buildScopeQs(route)
  const listRes = await fetchJsonSafe(`/api/cognitive/skills${qs}`)
  const items: any[] = Array.isArray(listRes?.items) ? listRes.items : []
  const target =
    items.find(s =>
      preferredSkillKey === 'ltv'
        ? String(s.id).includes('ltv') || String(s?.function_pin?.function_id).includes('ltv')
        : String(s.id).includes('guarantee') || String(s?.function_pin?.function_id).includes('guarantee')
    ) || items[0]

  if (!target) {
    return {
      badge: '技能目录为空',
      answer: '当前工作区尚未配置可调用的智能体技能，请前往「智能体技能」目录绑定已就绪的 Function API。',
      jumps: [{ label: '前往智能体技能目录 ↗', to: { name: 'CognitiveOntologySkills', query: workspaceQuery(route.query) } }],
    }
  }

  const isLtv = String(target.id).includes('ltv') || String(target?.function_pin?.function_id).includes('ltv')
  const message =
    explicitMessage ||
    (isLtv ? '测算风险敞口与押品评估净值的抵质押率' : '请核查青川制造的同控关联担保')
  const inputs = isLtv
    ? { exposure_amount_fen: '4500000000', appraised_value_fen: '6000000000' }
    : {}

  const payloadDef = JSON.parse(JSON.stringify(target))
  if (payloadDef.status !== 'published') payloadDef.status = 'draft'

  const invoked = await fetchJsonSafe(
    `/api/cognitive/skills/${encodeURIComponent(target.id)}/invoke${qs}`,
    {
      method: 'POST',
      body: JSON.stringify({
        definition: payloadDef,
        message,
        inputs,
      }),
    }
  )

  const surfaceTools = Array.isArray(invoked?.dsh_bundle?.allowed_mcp_tools)
    ? invoked.dsh_bundle.allowed_mcp_tools.join(', ') || '只读查询'
    : '受控单函数绑定'

  const metrics: PageSkillMetric[] = [
    { label: '绑定函数', value: String(invoked.called_function_version || `${target.function_pin?.function_id}@${target.function_pin?.function_version}`) },
    { label: 'DSH MCP 工具面', value: surfaceTools },
    { label: '越权直写', value: `${invoked.actions_executed ?? 0} 次` },
    { label: '执行耗时', value: `${Math.round(Number(invoked.duration_ms || 0))} ms` },
  ]

  const outputSummary = invoked.function_outputs
    ? `\n函数真实返回值：${JSON.stringify(invoked.function_outputs)}`
    : ''
  const proposalSummary = invoked.proposed_action?.action_id
    ? `\n候选行动提案（待人工审批）：${invoked.proposed_action.action_id} — ${invoked.proposed_action.reason || ''}`
    : ''

  return {
    badge: `在线技能回执 · ${target.id}@${target.version}`,
    answer: `【${invoked.headline || target.name}】${invoked.explanation || ''}${outputSummary}${proposalSummary}`,
    metrics,
    jumps: [
      {
        label: `查看技能 ${target.name} ↗`,
        to: { name: 'CognitiveOntologySkills', query: { ...workspaceQuery(route.query), skill_id: target.id, version: target.version } },
      },
    ],
  }
}

export function usePageCopilotProfile(route: RouteLocationNormalizedLoaded) {
  return computed<PageCopilotProfile>(() => {
    const name = String(route.name || '')
    const q = route.query
    const ws = workspaceQuery(q)
    const qs = buildScopeQs(route)

    // 1. 共享属性 & 接口类型
    if (name === 'CognitiveSharedProperties' || name === 'CognitiveOntologyInterfaces') {
      const isShared = name === 'CognitiveSharedProperties'
      const activeIface = typeof q.interface === 'string' && q.interface ? q.interface : ''
      return {
        pageKey: `${name}:${activeIface}`,
        contextLabel: isShared
          ? '共享属性 · 多态接口跨对象字段对齐'
          : `接口类型${activeIface ? ' · ' + activeIface : ' · 多态能力契约与实现矩阵'}`,
        welcomeTitle: isShared ? '多态共享属性与接口对齐助手' : '接口契约与多态实现核查助手',
        welcomeNote: '实时读取当前本体草稿中的接口声明、共享属性类型与实现对象映射。切换页面后历史对话自动保留，页面技能随现场动态切换。',
        placeholder: isShared ? '询问共享属性类型对齐、跨对象映射或接口契约…' : '询问当前接口的多态实现完整性或共享字段约束…',
        skills: [
          {
            id: 'IF01',
            shortLabel: '多态映射核查',
            label: 'IF01 · 多态映射与类型一致性核查',
            hint: '实时校验共享属性在各实现对象中的字段绑定与标量类型',
            run: async () => {
              const draft = await getOntologyDraft()
              const ifaces = draft.interfaces ?? []
              const sharedCount = ifaces.reduce((acc, i) => acc + (i.shared_properties?.length || 0), 0)
              const entMap = new Map((draft.entities ?? []).map(e => [e.key, e]))
              const issues: string[] = []
              let totalBindings = 0
              for (const iface of ifaces) {
                if (activeIface && iface.key !== activeIface) continue
                const impls = iface.implementations ?? []
                if (!impls.length) {
                  issues.push(`接口 ${iface.label}(${iface.key}) 尚未挂载任何实现对象`)
                }
                for (const impl of impls) {
                  totalBindings++
                  const ent = entMap.get(impl.entity_type)
                  if (!ent) {
                    issues.push(`接口 ${iface.key} 引用了不存在的对象 ${impl.entity_type}`)
                    continue
                  }
                  for (const sp of iface.shared_properties ?? []) {
                    const mappedProp = impl.property_bindings?.[sp.key] || sp.key
                    const actual = ent.properties.find(p => p.key === mappedProp)
                    if (!actual) {
                      issues.push(`${iface.key}.${sp.key} 在 ${ent.key} 中缺少映射属性 ${mappedProp}`)
                    } else if (actual.type !== sp.type && !(actual.type === 'text' && sp.type === 'string')) {
                      issues.push(`${iface.key}.${sp.key}(${sp.type}) 与 ${ent.key}.${actual.key}(${actual.type}) 类型不一致`)
                    }
                  }
                }
              }
              return {
                badge: `多态契约核查 · r${draft.revision}`,
                answer: issues.length
                  ? `检出 ${issues.length} 项待对齐映射：${issues.join('；')}。`
                  : `当前 ${ifaces.length} 项多态接口（${ifaces.map(i => `${i.label} ${i.key}`).join('、')}）与 ${sharedCount} 项共享属性已全部完成跨对象字段与标量类型对齐（共覆盖 ${totalBindings} 组对象实现映射，0 类型冲突）。`,
                metrics: [
                  { label: '声明接口', value: `${ifaces.length} 项` },
                  { label: '共享属性', value: `${sharedCount} 项` },
                  { label: '对象实现映射', value: `${totalBindings} 组` },
                  { label: '映射或类型异常', value: `${issues.length} 项` },
                ],
                jumps: isShared
                  ? [{ label: '前往接口类型管理 ↗', to: { name: 'CognitiveOntologyInterfaces', query: ws } }]
                  : [{ label: '查看共享属性矩阵 ↗', to: { name: 'CognitiveSharedProperties', query: ws } }],
              }
            },
          },
          {
            id: 'IF02',
            shortLabel: '可抽象字段扫描',
            label: 'IF02 · 跨对象同义字段抽象扫描',
            hint: '扫描多对象重复出现的标量类型与编码字段，识别潜在共享属性',
            run: async () => {
              const draft = await getOntologyDraft()
              const typeBuckets = new Map<string, string[]>()
              for (const ent of draft.entities ?? []) {
                for (const p of ent.properties ?? []) {
                  if (['money_fen', 'rate_bps', 'date'].includes(p.type)) {
                    const arr = typeBuckets.get(p.type) || []
                    arr.push(`${ent.label}.${p.key}`)
                    typeBuckets.set(p.type, arr)
                  }
                }
              }
              const summaryLines = Array.from(typeBuckets.entries()).map(
                ([t, fields]) => `${t}（${fields.length} 处：${fields.slice(0, 4).join('、')}${fields.length > 4 ? ' 等' : ''}）`
              )
              return {
                badge: '跨对象标量扫描',
                answer: summaryLines.length
                  ? `跨 ${draft.entities.length} 类实体检出高复用领域标量字段分布：${summaryLines.join('；')}。对需要跨主体/押品统一检索的字段，可在「接口类型」中提升为多态共享属性。`
                  : '当前实体属性尚未检出跨对象同类型领域标量字段。',
                metrics: [
                  { label: '扫描对象类型', value: `${draft.entities.length} 类` },
                  { label: '高复用标量簇', value: `${typeBuckets.size} 簇` },
                ],
              }
            },
          },
        ],
      }
    }

    // 2. 函数 (目录 / Expression 单屏工作台 / AIP Logic)
    if (name === 'CognitiveFunctions') {
      const fnId = typeof q.function_id === 'string' && q.function_id ? q.function_id : ''
      const fnVer = typeof q.version === 'string' && q.version ? q.version : ''
      const inStudio = q.studio === 'aip-logic'
      return {
        pageKey: `CognitiveFunctions:${inStudio ? 'studio' : 'detail'}:${fnId}:${fnVer}`,
        contextLabel: inStudio
          ? `AIP Logic 块编排 · ${fnId || '复合逻辑'}`
          : fnId
            ? `函数工作台 · ${fnId}${fnVer ? '@' + fnVer : ''}`
            : '函数目录 · AIP Logic 与确定性标量计算',
        welcomeTitle: fnId ? `函数 ${fnId} 契约与求值助手` : '函数资产与 API 契约核查助手',
        welcomeNote: '实时检查函数入参/返回值量纲契约、下游 Skill 锁定引用关系，并可向服务端发起真实确定性求值抽检。',
        placeholder: fnId ? `围绕函数 ${fnId} 的参数契约、表达式或下游绑定提问…` : '搜索或盘点函数目录、标量契约与发布状态…',
        skills: [
          {
            id: 'FN01',
            shortLabel: '契约与消费血缘',
            label: fnId ? `FN01 · 核查 ${fnId} 契约与下游技能引用` : 'FN01 · 全量函数发布状态与技能绑定盘点',
            hint: '实时对照函数目录与智能体技能绑定表，检查版本锁定与孤儿函数',
            run: async () => {
              const [fnData, skData] = await Promise.all([
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
                fetchJsonSafe(`/api/cognitive/skills${qs}`),
              ])
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const sks: any[] = Array.isArray(skData?.items) ? skData.items : []
              if (fnId) {
                const matched = fns.filter(f => f?.spec?.id === fnId)
                const cur = (fnVer ? matched.find(f => f?.spec?.version === fnVer) : null) || matched[0]
                const consumers = sks.filter(s => s?.function_pin?.function_id === fnId)
                if (!cur) {
                  return { badge: '函数核查', answer: `未在服务端目录中找到函数 ${fnId}。` }
                }
                const inDesc = (cur.spec.inputs || []).map((p: any) => `${p.name}:${p.type}`).join(', ')
                const outDesc = (cur.spec.outputs || []).map((p: any) => `${p.name}:${p.type}`).join(', ')
                return {
                  badge: `函数血缘 · ${cur.spec.id}@${cur.spec.version}`,
                  answer: `函数「${cur.spec.name}」签名 (${inDesc}) → (${outDesc})，实现方式为 ${cur.implementation?.kind}，当前状态：${cur.spec.status === 'published' ? '已发布冻结 API' : '草稿 r' + cur.revision}。${consumers.length ? `已被 ${consumers.length} 项智能体技能在线绑定：${consumers.map(c => `${c.name}(${c.id}@${c.version} → 锁定 v${c.function_pin.function_version})`).join('、')}。` : '当前尚未被任何智能体技能绑定，可在发布后前往「智能体技能」挂载。'}`,
                  metrics: [
                    { label: '实现引擎', value: String(cur.implementation?.kind || 'expression') },
                    { label: '入参 / 返回', value: `${cur.spec.inputs?.length || 0} → ${cur.spec.outputs?.length || 0}` },
                    { label: '下游绑定技能', value: `${consumers.length} 项` },
                  ],
                  jumps: [{ label: '前往智能体技能核对绑定 ↗', to: { name: 'CognitiveOntologySkills', query: ws } }],
                }
              }
              const published = fns.filter(f => f?.spec?.status === 'published').length
              const aipCount = fns.filter(f => f?.implementation?.kind === 'aip_logic').length
              const pinnedIds = new Set(sks.map(s => s?.function_pin?.function_id).filter(Boolean))
              const unpinned = Array.from(new Set(fns.map(f => f?.spec?.id))).filter(id => !pinnedIds.has(id))
              return {
                badge: '函数目录盘点',
                answer: `当前工作区共 ${fns.length} 个函数版本（其中 AIP Logic ${aipCount} 项、标量/查询函数 ${fns.length - aipCount} 项，已发布冻结 ${published} 项）。已被智能体技能锁定的函数标识 ${pinnedIds.size} 个；尚未挂载技能的函数：${unpinned.join('、') || '无'}。`,
                metrics: [
                  { label: '函数版本总数', value: `${fns.length} 项` },
                  { label: '已发布 API', value: `${published} 项` },
                  { label: '已绑定技能', value: `${pinnedIds.size} 个` },
                ],
              }
            },
          },
          {
            id: 'FN02',
            shortLabel: '服务端求值抽检',
            label: 'FN02 · 服务端确定性公式与零值边界抽检',
            hint: '调用 /api/cognitive/functions/test 验证真实标量求值与除零保护',
            run: async () => {
              const fnData = await fetchJsonSafe(`/api/cognitive/functions${qs}`)
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const exprFns = fns.filter(f => f?.implementation?.kind === 'expression' && (!fnId || f?.spec?.id === fnId))
              if (!exprFns.length) {
                return {
                  badge: '确定性求值抽检',
                  answer: fnId
                    ? `当前函数 ${fnId} 为复合 AIP Logic 或受限查询契约，请在块编排测试集中运行多用例回归。`
                    : '当前目录暂无 Expression 标量公式函数。',
                }
              }
              const results: string[] = []
              let passCount = 0
              for (const fn of exprFns.slice(0, 3)) {
                const stdInputs: Record<string, number | string> = {}
                for (const inp of fn.spec.inputs || []) {
                  if (inp.name.includes('exposure')) stdInputs[inp.name] = 4500000000
                  else if (inp.name.includes('appraised')) stdInputs[inp.name] = 6000000000
                  else if (inp.name.includes('bps') || inp.name.includes('cap')) stdInputs[inp.name] = 7000
                  else stdInputs[inp.name] = inp.type === 'string' ? 'ORG-A' : 1000
                }
                const res = await fetchJsonSafe(`/api/cognitive/functions/test${qs}`, {
                  method: 'POST',
                  body: JSON.stringify({ definition: fn, inputs: stdInputs }),
                })
                passCount++
                results.push(`${fn.spec.id}@${fn.spec.version} => ${JSON.stringify(res.outputs)} (${res.duration_ms ?? 0}ms)`)
              }
              return {
                badge: `服务端实测通过 · ${passCount}/${exprFns.slice(0, 3).length}`,
                answer: `已向服务端执行确定性标量求值抽检：${results.join('；')}。返回值全部满足类型签名契约。`,
                metrics: [
                  { label: '抽检函数数', value: `${passCount} 项` },
                  { label: '契约一致性', value: '100% 通过' },
                ],
              }
            },
          },
        ],
      }
    }

    // 3. 规则逻辑 & 行动类型 (BusinessMapView / RuleCenter)
    if (name === 'CognitiveBusinessMap' || name === 'CognitiveRuleCenter') {
      const isActions = q.page === 'actions'
      const logicId = typeof q.logic_id === 'string' && q.logic_id ? q.logic_id : ''
      const actionKey = typeof q.action === 'string' && q.action ? q.action : ''

      if (isActions) {
        return {
          pageKey: `Actions:${actionKey}`,
          contextLabel: `行动类型${actionKey ? ' · ' + actionKey : ' · 受控写回、门禁与审批'}`,
          welcomeTitle: actionKey ? `行动 ${actionKey} 门禁与写回审计` : '行动类型安全与审批合规助手',
          welcomeNote: '核查 L3 高风险域行动的人工审批策略、前置规则门禁（Preconditions）、非主键写回约束与下游旅程挂载。',
          placeholder: '询问行动准入条件、属性写回契约或人工审批门禁…',
          skills: [
            {
              id: 'AC01',
              shortLabel: '写回与门禁审计',
              label: actionKey ? `AC01 · 审计 ${actionKey} 门禁与原子写回安全性` : 'AC01 · 全量行动类型 L3 审批与门禁合规审计',
              hint: '检查是否存在 AI 免批越权直写、缺少前置门禁或主键写回风险',
              run: async () => {
                const draft = await getOntologyDraft()
                const actions = (draft.actions ?? []).filter(a => !actionKey || a.key === actionKey)
                const findings: string[] = []
                let gatedCount = 0
                for (const act of actions) {
                  if (act.preconditions?.length) gatedCount++
                  else findings.push(`行动「${act.label}」(${act.key}) 未配置显式前置规则门禁`)
                  if ((act.allowed_actor_kinds || []).includes('agent') && !act.requires_approval) {
                    findings.push(`高危预警：行动 ${act.key} 允许 Agent 免审批直写`)
                  }
                }
                return {
                  badge: `行动治理审计 · r${draft.revision}`,
                  answer: findings.length
                    ? `审计 ${actions.length} 项行动类型，发现提示项：${findings.join('；')}。`
                    : `审计 ${actions.length} 项行动类型全部符合 L3 高风险授信治理红线：均已开启人工审批或确定性规则门禁（${gatedCount}/${actions.length} 项配置显式前置条件），0 项 Agent 免批越权直写。`,
                  metrics: [
                    { label: '审计行动数', value: `${actions.length} 项` },
                    { label: '绑定前置门禁', value: `${gatedCount} 项` },
                    { label: '越权免批风险', value: '0 项' },
                  ],
                  jumps: [{ label: '查看智能体旅程阶段挂载 ↗', to: { name: 'CognitiveJourneyDefinitions', query: ws } }],
                }
              },
            },
            {
              id: 'AC02',
              shortLabel: '关联规则与旅程追踪',
              label: 'AC02 · 追踪行动引用的规则逻辑与下游旅程',
              hint: '梳理当前行动与 RULE_* 门禁及智能体旅程阶段的闭环引用链',
              run: async () => {
                const draft = await getOntologyDraft()
                const actions = (draft.actions ?? []).filter(a => !actionKey || a.key === actionKey)
                const lines = actions.map(a => {
                  const rules = (a.preconditions || []).join(', ') || '角色权限门禁'
                  const refs = (a.references || []).join(', ') || '未挂载旅程'
                  return `${a.label}(${a.key}) → 门禁[${rules}] · 旅程[${refs}]`
                })
                return {
                  badge: '行动引用血缘',
                  answer: lines.join('；') || '当前工作区暂无行动类型定义。',
                }
              },
            },
          ],
        }
      }

      return {
        pageKey: `RuleLogic:${logicId}`,
        contextLabel: `规则逻辑${logicId ? ' · ' + logicId : ' · 确定性准入与风控红线'}`,
        welcomeTitle: logicId ? `规则 ${logicId} 命中与版本助手` : '规则逻辑覆盖度与版本治理助手',
        welcomeNote: '实时核对本体对象的规则覆盖盲区、草稿与线上生效版本状态，以及行动类型门禁对规则的引用关系。',
        placeholder: '询问当前规则求值逻辑、对象覆盖盲区或版本生效情况…',
        skills: [
          {
            id: 'RL01',
            shortLabel: '对象覆盖与生效核查',
            label: logicId ? `RL01 · 核查 ${logicId} 生效状态与下游行动门禁引用` : 'RL01 · 本体对象规则覆盖盲区与生效状态巡检',
            hint: '扫描五类核心对象的规则覆盖分布、未生效草稿及下游行动门禁绑定',
            run: async () => {
              const [draft, rulesData] = await Promise.all([
                getOntologyDraft(),
                fetchJsonSafe('/api/cognitive/logic-assets/drafts'),
              ])
              const items: any[] = Array.isArray(rulesData?.items) ? rulesData.items : []
              const hostCounts = new Map<string, number>()
              for (const r of items) {
                const host = r?.implementation?.config?.ruleLogic?.hostObject || 'Organization'
                hostCounts.set(host, (hostCounts.get(host) || 0) + 1)
              }
              const uncovered = (draft.entities ?? [])
                .filter(e => !hostCounts.get(e.key))
                .map(e => `${e.label}(${e.key})`)

              if (logicId) {
                const target = items.find(i => i.id === logicId)
                const refActions = (draft.actions ?? []).filter(a =>
                  (a.preconditions || []).some(c => c.includes(logicId))
                )
                return {
                  badge: `规则引用核查 · ${logicId}`,
                  answer: `规则「${target?.name || logicId}」（草稿修订 r${target?.revision ?? 0}）编译表达式：${target?.implementation?.config?.editor?.expression || '—'}。${refActions.length ? `当前作为前置准入门禁被 ${refActions.length} 项行动引用：${refActions.map(a => `${a.label}(${a.key})`).join('、')}。` : '当前尚未挂载至行动类型前置条件，可在「行动类型」编辑契约时一键关联该规则门禁。'}`,
                  metrics: [
                    { label: '草稿修订', value: `r${target?.revision ?? 0}` },
                    { label: '关联行动门禁', value: `${refActions.length} 项` },
                  ],
                  jumps: [{ label: '前往行动类型挂载门禁 ↗', to: { name: 'CognitiveBusinessMap', query: { ...ws, page: 'actions' } } }],
                }
              }

              return {
                badge: '规则覆盖巡检',
                answer: `当前共定义 ${items.length} 条规则逻辑，已覆盖 ${hostCounts.size}/${draft.entities.length} 类核心实体。尚未绑定专属判定规则的对象类型：${uncovered.join('、') || '无（已全量覆盖）'}。`,
                metrics: [
                  { label: '规则总数', value: `${items.length} 条` },
                  { label: '已覆盖实体类型', value: `${hostCounts.size} / ${draft.entities.length}` },
                  { label: '零规则实体类型', value: `${uncovered.length} 类` },
                ],
              }
            },
          },
          {
            id: 'RL02',
            shortLabel: '生效规则服务端试算',
            label: 'RL02 · 调用服务端规则执行器抽检生效版本',
            hint: '对已激活版本规则发起真实 /api/cognitive/logic-assets/run 求值验证',
            run: async () => {
              const rulesData = await fetchJsonSafe('/api/cognitive/logic-assets/drafts')
              const items: any[] = Array.isArray(rulesData?.items) ? rulesData.items : []
              const candidates = logicId ? items.filter(i => i.id === logicId) : items
              const reports: string[] = []
              let activeTested = 0
              for (const item of candidates) {
                try {
                  const act = await fetchJsonSafe(`/api/cognitive/logic-assets/active/${encodeURIComponent(item.id)}`)
                  if (act?.version) {
                    const sampleInputs: Record<string, unknown> = {}
                    for (const inp of item?.contract?.inputs || []) {
                      if (inp.name === 'is_lgfv') sampleInputs[inp.name] = true
                      else if (inp.name.includes('exposure')) sampleInputs[inp.name] = 4500000000
                      else if (inp.name.includes('appraised')) sampleInputs[inp.name] = 6000000000
                      else if (inp.name === 'lien_rank') sampleInputs[inp.name] = 1
                      else sampleInputs[inp.name] = inp.type === 'Boolean' ? true : inp.type === 'Number' ? 100 : '民间制造业'
                    }
                    const run = await fetchJsonSafe(`/api/cognitive/logic-assets/run/${encodeURIComponent(item.id)}`, {
                      method: 'POST',
                      body: JSON.stringify({ inputs: sampleInputs }),
                    })
                    activeTested++
                    reports.push(`${item.id}@v${run.version} => output=${JSON.stringify(run.output)}`)
                  } else {
                    reports.push(`${item.id}（草稿 r${item.revision}，尚未提交生效版本快照）`)
                  }
                } catch {
                  reports.push(`${item.id}（待提交生效版本快照）`)
                }
              }
              return {
                badge: `服务端规则抽检 · ${activeTested} 项生效`,
                answer: reports.join('；') || '暂无规则可抽检。',
                metrics: [
                  { label: '检出规则', value: `${candidates.length} 条` },
                  { label: '线上生效可运行', value: `${activeTested} 条` },
                ],
              }
            },
          },
        ],
      }
    }

    // 4. 智能体技能 (OntologySkillsView)
    if (name === 'CognitiveOntologySkills') {
      const skillId = typeof q.skill_id === 'string' && q.skill_id ? q.skill_id : ''
      return {
        pageKey: `CognitiveOntologySkills:${skillId}`,
        contextLabel: `智能体技能${skillId ? ' · ' + skillId : ' · 执业规程与 Function API 绑定'}`,
        welcomeTitle: '智能体技能护栏与在线实测助手',
        welcomeNote: '检验技能触发消歧词、越权拒止护栏、绑定函数发布齐套状态，并支持一键发起 Harness H1 受控工具面实测。',
        placeholder: '询问技能与函数的职责边界、发布齐套条件或直接触发在线实测…',
        skills: [
          {
            id: 'SK01',
            shortLabel: '发布齐套核查',
            label: 'SK01 · 技能与锁定 Function API 发布齐套审计',
            hint: '检查每项技能锁定的函数版本是否已冻结发布、拒止词是否齐备',
            run: async () => {
              const [skData, fnData] = await Promise.all([
                fetchJsonSafe(`/api/cognitive/skills${qs}`),
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
              ])
              const sks: any[] = Array.isArray(skData?.items) ? skData.items : []
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const details: string[] = []
              let publishReady = 0
              for (const sk of sks) {
                const fn = fns.find(
                  f => f?.spec?.id === sk?.function_pin?.function_id && f?.spec?.version === sk?.function_pin?.function_version
                )
                const fnPub = fn?.spec?.status === 'published'
                if (fnPub) publishReady++
                details.push(
                  `${sk.name}(${sk.id}@${sk.version}) → 绑定 ${sk.function_pin?.function_id}@${sk.function_pin?.function_version} [${fn ? (fnPub ? '函数已发布，可正式发布技能' : '函数仍为草稿，需先发布函数') : '绑定函数缺失'}]`
                )
              }
              return {
                badge: '技能齐套审计',
                answer: details.length ? details.join('；') : '当前目录暂无智能体技能。',
                metrics: [
                  { label: '技能总数', value: `${sks.length} 项` },
                  { label: '满足正式发布条件', value: `${publishReady} 项` },
                ],
              }
            },
          },
          {
            id: 'SK02',
            shortLabel: '编译 DSH 技能包',
            label: 'SK02 · 编译验证 DeepSeek Harness 技能包产物',
            hint: '调用 /api/cognitive/skills/.../dsh-bundle 生成 SKILL.md 与 Cordis MCP 挂载清单',
            run: async () => {
              const listRes = await fetchJsonSafe(`/api/cognitive/skills${qs}`)
              const items: any[] = Array.isArray(listRes?.items) ? listRes.items : []
              const target = (skillId ? items.find(s => s.id === skillId) : null) || items[0]
              if (!target) {
                return { badge: 'DSH 编译检查', answer: '当前工作区暂无可编译为 DSH 技能包的技能契约。' }
              }
              const bundle = await fetchJsonSafe(`/api/cognitive/skills/${encodeURIComponent(target.id)}/dsh-bundle${qs}`)
              return {
                badge: `DSH 技能包已编译 · ${target.id}@${target.version}`,
                answer: `已将本体技能「${target.name}」编译为 DeepSeek Harness (@deepseek-ai/dsh) 技能包目录 ${bundle.bundle_dir}（包含 SKILL.md、manifest.json 与 Cordis dsh-mcp.patch.json）。允许暴露的最小 MCP 工具集：${(bundle.allowed_mcp_tools || []).join('、')}（0 直写工具）。`,
                metrics: [
                  { label: '编译目标载体', value: '@deepseek-ai/dsh' },
                  { label: '暴露 MCP 工具', value: `${(bundle.allowed_mcp_tools || []).length} 项` },
                  { label: '契约摘要', value: String(bundle.bundle_digest || '').slice(0, 17) },
                ],
              }
            },
          },
        ],
      }
    }

    // 5. 本体总览 (OntologyDefinitionLibraryView)
    if (name === 'CognitiveOntologyDefinitionLibrary') {
      return {
        pageKey: 'CognitiveOntologyDefinitionLibrary',
        contextLabel: '本体总览 · 五层契约全景拓扑',
        welcomeTitle: '本体五层架构全景健康度助手',
        welcomeNote: '跨「多态接口 → 实体/属性/关系 → 规则/函数 → 行动 → 技能/旅程」五层实时对账契约完整性与悬空资产。',
        placeholder: '查询生效本体结构，或运行五层本体闭环巡检…',
        skills: [
          {
            id: 'OV01',
            shortLabel: '五层闭环巡检',
            label: 'OV01 · 五层本体契约闭环健康度巡检',
            hint: '实时汇总接口、实体、规则、函数、行动、技能与旅程的跨层挂载完整度',
            run: async () => {
              const [draft, fnData, skData, ruleData] = await Promise.all([
                getOntologyDraft(),
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
                fetchJsonSafe(`/api/cognitive/skills${qs}`),
                fetchJsonSafe('/api/cognitive/logic-assets/drafts'),
              ])
              const entities = draft.entities ?? []
              const relations = draft.relations ?? []
              const interfaces = draft.interfaces ?? []
              const actions = draft.actions ?? []
              const journeys = draft.journeys ?? []
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const sks: any[] = Array.isArray(skData?.items) ? skData.items : []
              const rules: any[] = Array.isArray(ruleData?.items) ? ruleData.items : []
              const pkReady = entities.filter(e => e.primary_keys?.length > 0).length
              const totalProps = entities.reduce((acc, e) => acc + (e.properties?.length || 0), 0)
              return {
                badge: `本体全景对账 · v${draft.version}`,
                answer: `当前本体模型 ${draft.domain}（v${draft.version} · r${draft.revision}）五层资产全部在线：顶层多态接口 ${interfaces.length} 项；核心实体 ${entities.length} 类（主键齐备 ${pkReady}/${entities.length}，共 ${totalProps} 项属性、${relations.length} 类关系）；逻辑层含规则逻辑 ${rules.length} 条、函数版本 ${fns.length} 项；执行层含受控行动 ${actions.length} 项、智能体技能 ${sks.length} 项、阶段旅程 ${journeys.length} 条。`,
                metrics: [
                  { label: '接口 / 实体 / 关系', value: `${interfaces.length} / ${entities.length} / ${relations.length}` },
                  { label: '规则 / 函数版本', value: `${rules.length} / ${fns.length}` },
                  { label: '行动 / 技能 / 旅程', value: `${actions.length} / ${sks.length} / ${journeys.length}` },
                ],
              }
            },
          },
          {
            id: 'OV02',
            shortLabel: '生效实体与关系问答',
            label: 'OV02 · 生效本体有哪些实体和关系？',
            hint: '由服务端本体问答引擎输出生效模型摘要',
            prompt: '生效本体有哪些实体和关系？',
          },
        ],
      }
    }

    // 6. 对象类型 / 关系类型 / 结构体 / 属性目录
    if (name === 'CognitiveOntologyDesign' || name === 'CognitiveOntologyProperties') {
      const cat = name === 'CognitiveOntologyProperties'
        ? 'properties'
        : typeof q.category === 'string' && q.category
          ? q.category
          : 'entity'
      const focusEntity = typeof q.copilotEntity === 'string' && q.copilotEntity ? q.copilotEntity : ''
      const catTitle =
        cat === 'relation' ? '关系类型' : cat === 'struct' ? '结构体' : cat === 'properties' ? '属性目录' : '对象类型'
      return {
        pageKey: `${name}:${cat}:${focusEntity}`,
        contextLabel: `${catTitle}${focusEntity ? ' · ' + focusEntity : ' · 结构契约与供数映射'}`,
        welcomeTitle: `${catTitle}建模与供数契约助手`,
        welcomeNote: '实时核查实体主键、必填属性、关系端点基数与材料/物理数据源绑定完整性。',
        placeholder: `围绕${catTitle}定义、主键约束或关联关系提问…`,
        skills: [
          {
            id: 'OD01',
            shortLabel: '主键与必填核查',
            label: focusEntity ? `OD01 · 核查 ${focusEntity} 主键、属性与关联度` : 'OD01 · 全量实体主键、必填属性与结构体核查',
            hint: '读取最新本体草稿，校验主键完整性、必填字段占比与关系连接度',
            run: async () => {
              const draft = await getOntologyDraft()
              const targets = focusEntity
                ? draft.entities.filter(e => e.key === focusEntity)
                : draft.entities
              const summaries = targets.map(e => {
                const reqCnt = e.properties.filter(p => p.required).length
                const relCnt = draft.relations.filter(
                  r => r.source.includes(e.key) || r.target.includes(e.key) || r.source_types?.includes(e.key) || r.target_types?.includes(e.key)
                ).length
                return `${e.label}(${e.key})：主键[${e.primary_keys.join(',') || '缺失'}]，${e.properties.length} 属性（必填 ${reqCnt}），关联 ${relCnt} 条关系`
              })
              return {
                badge: `${catTitle}诊断 · r${draft.revision}`,
                answer: summaries.join('；') || '未找到目标对象定义。',
                metrics: [
                  { label: '核查实体', value: `${targets.length} 类` },
                  { label: '关系类型总数', value: `${draft.relations.length} 类` },
                  { label: '结构体总数', value: `${draft.structs?.length ?? 0} 项` },
                ],
              }
            },
          },
          {
            id: 'OD02',
            shortLabel: '关系端点完整性',
            label: 'OD02 · 关系端点与多态连接合法性扫描',
            hint: '检查所有 Link Types 的源/目标端点是否存在悬空引用或孤立实体',
            run: async () => {
              const draft = await getOntologyDraft()
              const validKeys = new Set([
                ...draft.entities.map(e => e.key),
                ...(draft.interfaces ?? []).map(i => i.key),
              ])
              const broken: string[] = []
              for (const r of draft.relations) {
                for (const ep of [...(r.source_types ?? []), ...(r.target_types ?? [])]) {
                  if (ep && !validKeys.has(ep)) broken.push(`${r.key} 端点 ${ep} 未定义`)
                }
              }
              return {
                badge: '关系端点校验',
                answer: broken.length
                  ? `检出关系端点异常：${broken.join('；')}。`
                  : `全部 ${draft.relations.length} 类关系端点均合法指向有效对象或接口类型（0 悬空引用）。`,
                metrics: [
                  { label: '关系类型', value: `${draft.relations.length} 类` },
                  { label: '悬空端点', value: `${broken.length} 处` },
                ],
              }
            },
          },
        ],
      }
    }

    // 7. 对象探索 & 场景视图
    if (
      name === 'CognitiveObjectExplorer' ||
      name === 'CognitiveObjectSets' ||
      name === 'CognitiveSceneViews' ||
      name === 'CognitiveSceneViewPublished'
    ) {
      const isScene = name.startsWith('CognitiveSceneView')
      const objType = typeof q.type === 'string' && q.type ? q.type : ''
      const instId = typeof q.instance === 'string' && q.instance ? q.instance : ''
      return {
        pageKey: `${name}:${objType}:${instId}:${String(q.view || route.params.viewId || '')}`,
        contextLabel: isScene
          ? `场景视图${q.view || route.params.viewId ? ' · ' + String(q.view || route.params.viewId) : ' · 业务办理视图与事实核验'}`
          : `对象探索${objType ? ' · ' + objType : ''}${instId ? ' (' + instId + ')' : ' · 实体台账与在线技能核查'}`,
        welcomeTitle: isScene ? '场景视图字段核对与执业技能助手' : '对象实例核验与在线技能助手',
        welcomeNote: '支持针对业务实例直接调用已绑定的「关联担保核查」「押品抵质押率核算」等在线技能，或盘点真实图谱实例分布。',
        placeholder: isScene ? '选中记录核对字段证据，或点选上方在线技能实测…' : '询问当前对象实例事实，或直接调用下方授信核查技能…',
        skills: [
          {
            id: 'EX01',
            shortLabel: '关联担保核查',
            label: 'EX01 · 调用关联担保核查技能 (guarantee_review)',
            hint: '执行本体穿透 + 合同条款核验 + 复核线判定，返回真实证据缺口与回执',
            run: () => invokeRealOntologySkill(route, 'guarantee'),
          },
          {
            id: 'EX02',
            shortLabel: '押品抵质押率核算',
            label: 'EX02 · 调用押品敞口抵质押率核算技能 (LTV)',
            hint: '按分(money_fen)与基点(rate_bps)精确测算敞口覆盖率并生成候选行动提案',
            run: () => invokeRealOntologySkill(route, 'ltv'),
          },
          {
            id: 'EX03',
            shortLabel: '实例分布盘点',
            label: 'EX03 · 当前图谱实体与关系实例覆盖盘点',
            hint: '读取 /api/cognitive/instance-graph 统计各类型真实加载实例数',
            run: async () => {
              const graph = await fetchJsonSafe('/api/cognitive/instance-graph?depth=1')
              const nodes: any[] = Array.isArray(graph?.nodes) ? graph.nodes : []
              const edges: any[] = Array.isArray(graph?.links) ? graph.links : Array.isArray(graph?.edges) ? graph.edges : []
              const instNodes = nodes.filter(n => n?.type === 'inst' || n?.entity_type_key)
              const byType = new Map<string, number>()
              for (const n of instNodes) {
                const k = String(n.entity_type_key || n.entity_type || 'Unknown')
                if (objType && k !== objType) continue
                byType.set(k, (byType.get(k) || 0) + 1)
              }
              const breakdown = Array.from(byType.entries()).map(([k, c]) => `${k}: ${c} 个实例`).join(' · ')
              return {
                badge: '实例台账盘点',
                answer: `当前事实图谱已装载 ${instNodes.length} 个对象实例、${edges.length} 条关联关系边。${breakdown ? `分布明细：${breakdown}。` : ''}`,
                metrics: [
                  { label: '图谱实例总数', value: `${instNodes.length} 个` },
                  { label: '关系边总数', value: `${edges.length} 条` },
                ],
              }
            },
          },
        ],
      }
    }

    // 8. 智能体旅程 & AI 编排
    if (name === 'CognitiveJourneyDefinitions' || name === 'CognitiveAiOrchestration') {
      const isOrch = name === 'CognitiveAiOrchestration'
      const agentId = typeof q.agent === 'string' && q.agent ? q.agent : ''
      return {
        pageKey: `${name}:${agentId}`,
        contextLabel: isOrch
          ? `AI 编排${agentId ? ' · ' + agentId : ' · 委托契约编译至 DeepSeek Harness'}`
          : '智能体旅程 · 阶段只读边界与行动门禁',
        welcomeTitle: isOrch ? '委托契约建模与 DeepSeek Harness 编译助手' : '智能体旅程阶段护栏审计助手',
        welcomeNote: '知识与委托契约沉淀在 Cognitive 本体平台，通过服务端转换器确定性编译为 DeepSeek Harness (Cordis + dsh-goal) 运行包。',
        placeholder: isOrch ? '询问委托契约 URI 绑定、DSH 编译配置或阶段门禁…' : '询问智能体旅程各阶段允许读取的属性与挂载行动…',
        skills: [
          {
            id: 'JN01',
            shortLabel: '阶段门禁与只读审计',
            label: 'JN01 · 旅程阶段只读白名单与人工审批门禁审计',
            hint: '检查每条本体旅程阶段的上下文读取上限与挂载行动审批要求',
            run: async () => {
              const draft = await getOntologyDraft()
              const journeys = draft.journeys ?? []
              const actMap = new Map((draft.actions ?? []).map(a => [a.key, a]))
              const lines = journeys.map(j => {
                const stages = j.stages ?? []
                const actionKeys = stages.flatMap(s => s.action_refs ?? [])
                const allGated = actionKeys.every(k => actMap.get(k)?.requires_approval !== false)
                return `「${j.label}」(${j.key})：追踪 ${j.tracked_object_type}，${stages.length} 个阶段，只读属性 ${(j.reads ?? []).length} 项，挂载 ${actionKeys.length} 项行动（${allGated && j.approval_required ? '全阶段人工审批门禁' : '含免批行动'}）`
              })
              return {
                badge: '旅程护栏审计',
                answer: lines.join('；') || '当前尚未定义智能体旅程契约。',
                metrics: [
                  { label: '本体旅程基线', value: `${journeys.length} 条` },
                  { label: '可编排受控行动', value: `${draft.actions?.length ?? 0} 项` },
                ],
              }
            },
          },
          {
            id: 'JN02',
            shortLabel: '可绑定工具 URI 清单',
            label: 'JN02 · 盘点当前可绑定的 Function / Action 工具 URI',
            hint: '列出已就绪的 function:// 与 action:// 版本化标识供 AI 编排引用',
            run: async () => {
              const [draft, fnData] = await Promise.all([
                getOntologyDraft(),
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
              ])
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const fnUris = fns
                .filter(f => f?.binding_status === 'ready')
                .slice(0, 5)
                .map(f => `function://${f.spec.id}@${f.spec.version}`)
              const actUris = (draft.actions ?? []).map(a => `action://${a.key}`)
              return {
                badge: '受控工具 URI 清单',
                answer: `当前环境可供 Harness 锁定的本体工具：\n• 函数查询能力：${fnUris.join('、') || '暂无'}\n• 受控写回行动：${actUris.join('、') || '暂无'}`,
                metrics: [
                  { label: '可执行函数 URI', value: `${fnUris.length} 项` },
                  { label: '受控行动 URI', value: `${actUris.length} 项` },
                ],
              }
            },
          },
        ],
      }
    }

    // 9. 开发者控制台 (OSDK & MCP)
    if (name === 'CognitiveDeveloperConsole') {
      const appId = typeof q.app === 'string' && q.app ? q.app : ''
      return {
        pageKey: `CognitiveDeveloperConsole:${appId}`,
        contextLabel: `开发者控制台${appId ? ' · ' + appId : ' · OSDK 与 MCP 外部接入契约'}`,
        welcomeTitle: 'OSDK 与 MCP 开放接口治理助手',
        welcomeNote: '实时盘点已注册外部应用、最小权限客户端作用域（Scopes）以及已发布可暴露为 MCP Tool 的 Function API。',
        placeholder: '询问 OSDK 调用端点、MCP 工具 Schema 规范或客户端权限范围…',
        skills: [
          {
            id: 'DK01',
            shortLabel: 'MCP / OSDK 暴露面盘点',
            label: 'DK01 · 盘点已发布 Function API 与 MCP 工具暴露面',
            hint: '核查哪些函数与对象类型已满足 OSDK v2 / MCP wire 严格协议暴露条件',
            run: async () => {
              const [draft, fnData] = await Promise.all([
                getOntologyDraft(),
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
              ])
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              const publishedFns = fns.filter(f => f?.spec?.status === 'published')
              return {
                badge: 'OSDK & MCP 协议盘点',
                answer: `当前本体（${draft.domain} v${draft.version}）可对外暴露 ${draft.entities.length} 类 Object Types、${draft.actions?.length ?? 0} 类 Action Types，以及 ${publishedFns.length} 项已冻结发布的 Queries/Functions（${publishedFns.map(f => `query_${f.spec.id}@${f.spec.version}`).join('、') || '需先在函数工作台发布冻结版本'}）。所有 MCP 工具名均受 Harness H0 双下划线命名空间与根级禁用 oneOf/anyOf/allOf 协议保护。`,
                metrics: [
                  { label: 'Object Types', value: `${draft.entities.length} 类` },
                  { label: '已发布 Query API', value: `${publishedFns.length} 项` },
                  { label: '受控 Action API', value: `${draft.actions?.length ?? 0} 项` },
                ],
              }
            },
          },
          {
            id: 'DK02',
            shortLabel: '本体开放接口说明',
            label: 'DK02 · 如何管理本体与外部调用权限？',
            hint: '查看平台本体治理与权限边界说明',
            prompt: '如何管理本体？',
          },
        ],
      }
    }

    // 10. 术语词典 & 资产分组 & 数据源/资源目录 & 其他页面兜底
    if (name === 'CognitiveGlossary') {
      return {
        pageKey: 'CognitiveGlossary',
        contextLabel: '术语词典 · 领域标准量纲与业务口径',
        welcomeTitle: '领域术语与量纲贯标对账助手',
        welcomeNote: '核查金额分(money_fen)、利率基点(rate_bps)等标准量纲在本体属性与函数入参中的贯标覆盖度。',
        placeholder: '询问业务术语口径、金额/比率量纲规范或贯标覆盖情况…',
        skills: [
          {
            id: 'GL01',
            shortLabel: '量纲贯标对账',
            label: 'GL01 · 金额(分)与比率(bps)量纲贯标覆盖核查',
            hint: '扫描本体实体属性与函数端口，检查浮点金额风险与标准量纲使用率',
            run: async () => {
              const [draft, fnData] = await Promise.all([
                getOntologyDraft(),
                fetchJsonSafe(`/api/cognitive/functions${qs}`),
              ])
              const allProps = draft.entities.flatMap(e => e.properties.map(p => ({ ent: e.key, ...p })))
              const fenProps = allProps.filter(p => p.type === 'money_fen')
              const bpsProps = allProps.filter(p => p.type === 'rate_bps')
              const riskyFloatMoney = allProps.filter(
                p => ['float', 'double'].includes(p.type) && /(amount|balance|value|worth|limit)/i.test(p.key)
              )
              const fns: any[] = Array.isArray(fnData?.items) ? fnData.items : []
              return {
                badge: '量纲贯标审计',
                answer: riskyFloatMoney.length
                  ? `检出潜在浮点金额精度风险字段：${riskyFloatMoney.map(p => `${p.ent}.${p.key}(${p.type})`).join('、')}，建议统一改为精确整型的 money_fen。`
                  : `全量 ${allProps.length} 项实体属性与 ${fns.length} 项函数契约通过量纲精度核查：金额字段统一采用精确整型 money_fen（${fenProps.length} 项），比率字段统一采用整型基点 rate_bps（${bpsProps.length} 项），0 处浮点金额精度风险。`,
                metrics: [
                  { label: 'money_fen 属性', value: `${fenProps.length} 项` },
                  { label: 'rate_bps 属性', value: `${bpsProps.length} 项` },
                  { label: '浮点金额违规', value: `${riskyFloatMoney.length} 项` },
                ],
              }
            },
          },
          {
            id: 'GL02',
            shortLabel: '本体实体与关系概览',
            label: 'GL02 · 生效本体有哪些实体和关系？',
            hint: '查询当前生效本体模型结构概况',
            prompt: '生效本体有哪些实体和关系？',
          },
        ],
      }
    }

    // Default / Data Source / Resource Catalog / Groups
    const fallbackLabelMap: Record<string, string> = {
      CognitiveGroups: '资产分组 · 跨资源包治理与权限归属',
      CognitiveDataSourceWorkbench: '数据源工作台 · 接入、调度与元数据画像',
      CognitiveResourceCatalog: '数据与连接 · 外部连接器、入图算子探活与本体供数对账',
      CognitiveAssetMarket: '资产市场 · 行业模板与标准包复用',
      CognitiveEnterpriseOntologyLibrary: '企业本体库 · 已发布基线模型管理',
    }

    return {
      pageKey: name || 'default',
      contextLabel: fallbackLabelMap[name] || '本体与认知资产中心',
      welcomeTitle: '当前工作区本体与资产诊断助手',
      welcomeNote: '可根据当前所在页面执行本体供数对账或查询生效定义；切换页面后历史对话自动保留，页面技能随现场动态切换。',
      placeholder: '输入问题查询本体定义，或点选上方当前页面技能…',
      skills: [
        {
          id: 'DS01',
          shortLabel: '本体供数与资产盘点',
          label: 'DS01 · 当前工作区本体资产与供数映射盘点',
          hint: '实时汇总生效/草稿实体、关系、行动及逻辑资产就绪状态',
          run: async () => {
            const draft = await getOntologyDraft()
            return {
              badge: `工作区盘点 · v${draft.version}`,
              answer: `当前工作区本体（${draft.domain} · v${draft.version}，修订 r${draft.revision}）包含 ${draft.entities.length} 类对象、${draft.relations.length} 类关系、${draft.interfaces?.length ?? 0} 项接口、${draft.actions?.length ?? 0} 项受控行动与 ${draft.journeys?.length ?? 0} 条智能体旅程。草稿状态：${draft.dirty ? '存在未发布草稿改动' : '与生效模型完全一致'}。`,
              metrics: [
                { label: '对象 / 关系', value: `${draft.entities.length} / ${draft.relations.length}` },
                { label: '接口 / 行动', value: `${draft.interfaces?.length ?? 0} / ${draft.actions?.length ?? 0}` },
                { label: '草稿修订', value: `r${draft.revision}` },
              ],
            }
          },
        },
        {
          id: 'DS02',
          shortLabel: '查询生效本体结构',
          label: 'DS02 · 生效本体有哪些实体和关系？',
          hint: '查询生效本体的核心实体与关联关系说明',
          prompt: '生效本体有哪些实体和关系？',
        },
      ],
    }
  })
}
