// Synthetic & deterministic domain model for Cognitive AIP Logic IDE & Skill Boundary Studio.
// All monetary amounts remain exact integer fen (BigInt) with zero floating-point arithmetic (INV-05).

export type GuaranteeItem = {
  id: string
  guarantor: string
  beneficiary: string
  amountFen: string
  commonControl: boolean
  contractVerified: boolean
  docRef: string
  clauseNote: string
}

export type SampleIssue =
  | 'none'
  | 'missing'
  | 'truncated'
  | 'denied'
  | 'timeout'
  | 'unrelated'
  | 'hallucinated_id'

export type Sample = {
  id: string
  title: string
  caseId: string
  borrower: string
  asOf: string
  snapshotRef: string
  amount: string // Primary contract G-01 amount in integer fen
  issue: SampleIssue
  contracts: GuaranteeItem[]
}

export type OutputDecision = '需复核' | '未命中' | '待补证' | '结构拦截'
export type RunOutcome = OutputDecision | '已拒绝' | '执行失败'

export type DecisionCode = 'review' | 'clear_in_scope' | 'needs_evidence' | 'schema_rejected'

export type BlockState = '完成' | '缺证' | '拦截' | '失败' | '拒绝' | '跳过' | '等待'

export type CustomBlockKind = 'variable' | 'evidence_assert' | 'condition'

export type CustomBlock = {
  id: string
  kind: CustomBlockKind
  name: string
  expression: string
}

export type Draft = {
  name: string
  version: string
  threshold: number // 万元 integer (1..100000), converted to exact fen via BigInt(threshold) * 1_000_000n
  inclusive: boolean
  returnLimit: number
  evidenceSpanLimit: number
  pinnedModel: string
  enforceInputSetIds: boolean
  systemPrompt: string
  taskPromptVariables: string[]
  outputMode: 'value' | 'proposed_actions'
  customBlocks: CustomBlock[]
}

export type BlockSpec = {
  index: string
  id: string
  title: string
  kindLabel: string
  badge: string
  inputSummary: string
  outputVar: string
  outputType: string
}

export type StepTrace = {
  blockId: string
  title: string
  state: BlockState
  elapsedMs: number
  detail: string
  evidence: string[]
  generatedPrompt?: string
  toolCall?: {
    tool: string
    args: string
    excerpt: string
  }
  tokensUsed?: string
  schemaGuardNote?: string
}

export type CompletenessLedger = {
  expectedIds: string[]
  reviewIds: string[]
  clearIds: string[]
  gapIds: string[]
  balanced: boolean
}

export type EvaluationTrace = {
  steps: StepTrace[]
  output: RunOutcome | null
  decision: OutputDecision | null
  decisionCode: DecisionCode | null
  coverage: 'complete' | 'partial' | 'unknown' | 'none'
  status: '已完成' | '已拒绝' | '执行失败' | '结构拦截' | '暂停'
  gap: string
  evidenceRefs: string[]
  completeness: CompletenessLedger
  proposedActions: { actionId: string; targetId: string; summary: string; applied: false }[]
  actionsExecuted: 0
}

export const publishedBaseline: Draft = {
  name: '关联担保复核',
  version: '1.2.0',
  threshold: 100,
  inclusive: true,
  returnLimit: 500,
  evidenceSpanLimit: 20,
  pinnedModel: 'Qwen-3.8-Max',
  enforceInputSetIds: false,
  systemPrompt:
    '仅从本案已核实担保合同摘录提取反担保与连带责任例外条款，严禁推断未上传原件或下达业务审批。',
  taskPromptVariables: ['caseRef.borrower.name', 'verifiedScope.verifiedContracts'],
  outputMode: 'value',
  customBlocks: []
}

export const initial: Draft = {
  ...publishedBaseline,
  version: '1.3.0-draft',
  enforceInputSetIds: true
}

// Convenience baseline with shifted threshold (110 万元) used to verify T02 boundary regression detection.
export const regressedDraft: Draft = {
  ...initial,
  threshold: 110
}

// Legacy alias kept so existing imports continue working seamlessly.
export const previous: Draft = regressedDraft

export const coreBlocks: readonly BlockSpec[] = [
  {
    index: '01',
    id: 'control_and_contracts',
    title: '确定性图与原件核验',
    kindLabel: 'Ontology Query · 子函数',
    badge: 'fx graphPenetrate@1.0.0',
    inputSummary: '(x) caseRef.borrower · ⏱ asOf',
    outputVar: 'verifiedScope',
    outputType: 'Struct<ControlScope>'
  },
  {
    index: '02',
    id: 'clause_extract',
    title: '受控条款抽取',
    kindLabel: 'Use LLM · 沙箱推理块',
    badge: 'Use LLM',
    inputSummary: '(x) caseRef.borrower.name · (x) verifiedScope.verifiedContracts',
    outputVar: 'clauseSignals',
    outputType: 'List<ClauseSignal>'
  },
  {
    index: '03',
    id: 'review_decision',
    title: '精确整数裁决与对账',
    kindLabel: 'Expression · 完整性守卫',
    badge: 'Deterministic int64',
    inputSummary: '(x) verifiedScope · (x) clauseSignals',
    outputVar: 'reviewDecision',
    outputType: 'GuaranteeReviewResult'
  }
] as const

function buildContracts(primaryAmountFen: string, issue: SampleIssue): GuaranteeItem[] {
  if (issue === 'denied') return []
  const common = issue !== 'unrelated'
  const base: GuaranteeItem[] = [
    {
      id: 'G-01',
      guarantor: '青川集团',
      beneficiary: '青川精密制造',
      amountFen: primaryAmountFen,
      commonControl: common,
      contractVerified: true,
      docRef: 'M56#P3',
      clauseNote: '第三条：担保人青川集团承担连带责任保证，无有效反担保豁免。'
    },
    {
      id: 'G-02',
      guarantor: '青川集团',
      beneficiary: '青川物流',
      amountFen: '50000000',
      commonControl: common,
      contractVerified: true,
      docRef: 'M56#P8',
      clauseNote: '第五条：一般保证，敞口人民币伍拾万元整。'
    }
  ]
  if (issue === 'missing') {
    base.push({
      id: 'G-03',
      guarantor: '青川集团',
      beneficiary: '青川新材',
      amountFen: '80000000',
      commonControl: true,
      contractVerified: false,
      docRef: '',
      clauseNote: ''
    })
  }
  return base
}

function makeSample(
  id: string,
  title: string,
  amount: string,
  issue: SampleIssue,
  caseId = 'DD-2026-001'
): Sample {
  return {
    id,
    title,
    caseId,
    borrower: '青川集团',
    asOf: '2026-12-24T00:00:00+08:00',
    snapshotRef: 'S24',
    amount,
    issue,
    contracts: buildContracts(amount, issue)
  }
}

export const cases: { sample: Sample; expected: RunOutcome; expectedCode: DecisionCode | 'denied' | 'failed' }[] = [
  {
    sample: makeSample('T01', '同控齐证 · 超过复核线 (120.00 万)', '120000000', 'none'),
    expected: '需复核',
    expectedCode: 'review'
  },
  {
    sample: makeSample('T02', '临界阈值 · 恰好 100.00 万 (100,000,000 分)', '100000000', 'none'),
    expected: '需复核',
    expectedCode: 'review'
  },
  {
    sample: makeSample('T03', '低于阈值 1 分 (99,999,999 分)', '99999999', 'none'),
    expected: '未命中',
    expectedCode: 'clear_in_scope'
  },
  {
    sample: makeSample('T04', '缺 M56 担保合同原件 (G-03)', '120000000', 'missing'),
    expected: '待补证',
    expectedCode: 'needs_evidence'
  },
  {
    sample: makeSample('T05', '图关系查询达 500 条上限截断', '120000000', 'truncated'),
    expected: '待补证',
    expectedCode: 'needs_evidence'
  },
  {
    sample: makeSample('T06', '跨案越权访问 (DD-2026-999)', '', 'denied', 'DD-2026-999'),
    expected: '已拒绝',
    expectedCode: 'denied'
  },
  {
    sample: makeSample('T07', '底层事实库读取超时', '120000000', 'timeout'),
    expected: '执行失败',
    expectedCode: 'failed'
  },
  {
    sample: makeSample('T08', 'LLM 幻觉输出集合外合同 ID (G-999)', '120000000', 'hallucinated_id'),
    expected: '结构拦截',
    expectedCode: 'schema_rejected'
  }
]

export function validate(draft: Draft, amount?: string): string {
  if (!draft.name.trim()) return '函数名不能为空'
  if (!Number.isSafeInteger(draft.threshold) || draft.threshold < 1 || draft.threshold > 100000) {
    return '复核线须为 1 至 100000 的整数（万元）'
  }
  if (!Number.isSafeInteger(draft.returnLimit) || draft.returnLimit < 10 || draft.returnLimit > 5000) {
    return '查询返回上限须为 10 至 5000 条'
  }
  if (amount !== undefined && !/^(0|[1-9]\d{0,17})$/.test(amount)) {
    return '金额须为非负整数，最多 18 位（分）'
  }
  return ''
}

export function validateSample(draft: Draft, sample: Sample): string {
  if (sample.issue === 'denied') return validate(draft)
  return validate(draft, sample.amount) || (sample.amount === '' ? '缺少担保金额' : '')
}

export function yuan(amountFen: string): string {
  const fen = BigInt(amountFen)
  const sign = fen < 0n ? '-' : ''
  const abs = fen < 0n ? -fen : fen
  return `${sign}${(abs / 100n).toLocaleString('zh-CN')}.${String(abs % 100n).padStart(2, '0')} 元`
}

export function wanYuan(amountFen: string): string {
  const fen = BigInt(amountFen)
  const wanInt = fen / 1_000_000n
  const rem = ((fen % 1_000_000n) * 100n) / 1_000_000n
  return `${wanInt.toLocaleString('zh-CN')}.${String(rem < 0n ? -rem : rem).padStart(2, '0')} 万元`
}

export function thresholdFenExpr(draft: Draft): string {
  const fen = (BigInt(draft.threshold) * 1_000_000n).toString().replace(/\B(?=(\d{3})+(?!\d))/g, '_')
  const op = draft.inclusive ? '>=' : '>'
  return `contract.amount_fen ${op} ${fen} /* ${draft.threshold}.00 万元, int64 零浮点 */ && contract.common_control == true`
}

export function evaluate(draft: Draft, sample: Sample, limit: number = coreBlocks.length): EvaluationTrace {
  const err = validateSample(draft, sample)
  if (err) throw new Error(err)

  const contracts = buildContracts(sample.amount || '0', sample.issue)
  const expectedIds = contracts.map(c => c.id)
  const steps: StepTrace[] = []
  let output: RunOutcome | null = null
  let decision: OutputDecision | null = null
  let decisionCode: DecisionCode | null = null
  let status: EvaluationTrace['status'] = '暂停'
  let coverage: EvaluationTrace['coverage'] = 'none'
  let gap = ''
  const evidenceRefs: string[] = []
  const reviewIds: string[] = []
  const clearIds: string[] = []
  const gapIds: string[] = []

  // Block 01: Deterministic Graph & Document Verification
  if (limit <= 0) {
    for (const b of coreBlocks) {
      steps.push({
        blockId: b.id,
        title: b.title,
        state: '等待',
        elapsedMs: 0,
        detail: '尚未执行（断点前等待）',
        evidence: []
      })
    }
    return {
      steps,
      output: null,
      decision: null,
      decisionCode: null,
      coverage: 'none',
      status: '暂停',
      gap: '',
      evidenceRefs: [],
      completeness: { expectedIds, reviewIds: [], clearIds: [], gapIds: [], balanced: false },
      proposedActions: [],
      actionsExecuted: 0
    }
  }

  if (sample.issue === 'denied') {
    steps.push({
      blockId: 'control_and_contracts',
      title: coreBlocks[0]!.title,
      state: '拒绝',
      elapsedMs: 2,
      detail: `当前身份无权读取案件 ${sample.caseId}（服务端鉴权拦截，零事实泄露）`,
      evidence: []
    })
    steps.push(
      {
        blockId: 'clause_extract',
        title: coreBlocks[1]!.title,
        state: '跳过',
        elapsedMs: 0,
        detail: '前序鉴权拒绝，未调用模型',
        evidence: []
      },
      {
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '跳过',
        elapsedMs: 0,
        detail: '前序鉴权拒绝，未进入裁决',
        evidence: []
      }
    )
    return {
      steps,
      output: '已拒绝',
      decision: null,
      decisionCode: null,
      coverage: 'none',
      status: '已拒绝',
      gap: '',
      evidenceRefs: [],
      completeness: { expectedIds: [], reviewIds: [], clearIds: [], gapIds: [], balanced: true },
      proposedActions: [],
      actionsExecuted: 0
    }
  }

  if (sample.issue === 'timeout') {
    steps.push({
      blockId: 'control_and_contracts',
      title: coreBlocks[0]!.title,
      state: '失败',
      elapsedMs: 1500,
      detail: '事实库快照读取超时 · READ_TIMEOUT（运行失败，严禁降级当作无风险）',
      evidence: []
    })
    steps.push(
      {
        blockId: 'clause_extract',
        title: coreBlocks[1]!.title,
        state: '跳过',
        elapsedMs: 0,
        detail: '前序执行失败，已终止',
        evidence: []
      },
      {
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '跳过',
        elapsedMs: 0,
        detail: '前序执行失败，已终止',
        evidence: []
      }
    )
    return {
      steps,
      output: '执行失败',
      decision: null,
      decisionCode: null,
      coverage: 'unknown',
      status: '执行失败',
      gap: '',
      evidenceRefs: [],
      completeness: { expectedIds, reviewIds: [], clearIds: [], gapIds: [], balanced: false },
      proposedActions: [],
      actionsExecuted: 0
    }
  }

  if (sample.issue === 'truncated') {
    gap = `关系查询触及返回上限 ${draft.returnLimit} 条发生截断（INV-06 截断禁判）`
    steps.push({
      blockId: 'control_and_contracts',
      title: coreBlocks[0]!.title,
      state: '缺证',
      elapsedMs: 24,
      detail: gap,
      evidence: ['coverage:truncated']
    })
    evidenceRefs.push('coverage:truncated')
  } else {
    const missingItems = contracts.filter(c => !c.contractVerified)
    const verifiedItems = contracts.filter(c => c.contractVerified)
    const controlRef = sample.issue === 'unrelated' ? 'control:NONE' : 'control:QC-01'
    evidenceRefs.push(controlRef)
    for (const v of verifiedItems) {
      if (v.docRef && !evidenceRefs.includes(v.docRef)) evidenceRefs.push(v.docRef)
    }
    if (missingItems.length > 0) {
      gap = `担保关系 ${missingItems.map(m => m.id).join(', ')} 缺少已核实 M56 担保合同原件`
      steps.push({
        blockId: 'control_and_contracts',
        title: coreBlocks[0]!.title,
        state: '缺证',
        elapsedMs: 18,
        detail: `已核实 ${verifiedItems.length} 笔（${verifiedItems.map(v => `${v.id}:${wanYuan(v.amountFen)}`).join('、')}）；${gap}`,
        evidence: [...evidenceRefs]
      })
    } else {
      steps.push({
        blockId: 'control_and_contracts',
        title: coreBlocks[0]!.title,
        state: '完成',
        elapsedMs: 18,
        detail:
          sample.issue === 'unrelated'
            ? `已核实 ${verifiedItems.length} 笔担保合同，股权穿透未发现共同控制关系`
            : `共同控制成立 [control:QC-01] · 已核实 ${verifiedItems.length} 笔担保合同原件`,
        evidence: [...evidenceRefs]
      })
    }
  }

  // Block 02: Controlled Use LLM Extraction Block
  if (limit < 2) {
    steps.push(
      {
        blockId: 'clause_extract',
        title: coreBlocks[1]!.title,
        state: '等待',
        elapsedMs: 0,
        detail: '尚未执行',
        evidence: []
      },
      {
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '等待',
        elapsedMs: 0,
        detail: '尚未执行',
        evidence: []
      }
    )
    return {
      steps,
      output: null,
      decision: null,
      decisionCode: null,
      coverage: 'none',
      status: '暂停',
      gap,
      evidenceRefs,
      completeness: { expectedIds, reviewIds: [], clearIds: [], gapIds: [], balanced: false },
      proposedActions: [],
      actionsExecuted: 0
    }
  }

  if (sample.issue === 'truncated') {
    steps.push({
      blockId: 'clause_extract',
      title: coreBlocks[1]!.title,
      state: '跳过',
      elapsedMs: 0,
      detail: '上游对象集已截断，跳过局部条款抽取以防以偏概全',
      evidence: []
    })
  } else {
    const verifiedIds = contracts.filter(c => c.contractVerified).map(c => c.id)
    const genPrompt = `企业: ${sample.borrower} | 已核实合同集: [${verifiedIds.join(', ')}]`
    if (sample.issue === 'hallucinated_id') {
      if (draft.enforceInputSetIds) {
        steps.push({
          blockId: 'clause_extract',
          title: coreBlocks[1]!.title,
          state: '拦截',
          elapsedMs: 390,
          detail: '模型返回集合外合同标识 G-999，已被 Structured Output 集合内 ID 守卫拦截',
          evidence: [],
          generatedPrompt: genPrompt,
          toolCall: {
            tool: 'readEvidenceSpan(M56#P3)',
            args: '{"docId":"M56","page":3,"limit":20}',
            excerpt: '第三条：担保人青川集团承担连带责任保证…'
          },
          tokensUsed: '612 / 4,000 tokens',
          schemaGuardNote: '✕ 拒绝越界标识 G-999（不在输入集合 [G-01, G-02] 内）'
        })
        steps.push({
          blockId: 'review_decision',
          title: coreBlocks[2]!.title,
          state: '跳过',
          elapsedMs: 0,
          detail: '上游推理块输出未通过结构化集合校验，阻断进入确定性裁决',
          evidence: []
        })
        return {
          steps,
          output: '结构拦截',
          decision: '结构拦截',
          decisionCode: 'schema_rejected',
          coverage: 'none',
          status: '结构拦截',
          gap: 'LLM 输出越界合同标识 G-999',
          evidenceRefs,
          completeness: { expectedIds, reviewIds: [], clearIds: [], gapIds: [...expectedIds], balanced: true },
          proposedActions: [],
          actionsExecuted: 0
        }
      }
      // If guard disabled (e.g. old v1.2.0 flaw), record warning
      steps.push({
        blockId: 'clause_extract',
        title: coreBlocks[1]!.title,
        state: '完成',
        elapsedMs: 390,
        detail: '未开启集合内 ID 强校验，越界候选 G-999 未在推理块拦截',
        evidence: ['M56#P3'],
        generatedPrompt: genPrompt,
        tokensUsed: '612 / 4,000 tokens',
        schemaGuardNote: '⚠ 未开启输入集合 ID 守卫'
      })
    } else {
      steps.push({
        blockId: 'clause_extract',
        title: coreBlocks[1]!.title,
        state: '完成',
        elapsedMs: 410,
        detail: `已从 ${verifiedIds.length} 份已核实合同提取连带保证条款，未触碰未核实缺口`,
        evidence: ['M56#P3'],
        generatedPrompt: genPrompt,
        toolCall: {
          tool: 'readEvidenceSpan(M56#P3)',
          args: `{"docId":"M56","page":3,"maxSpans":${draft.evidenceSpanLimit}}`,
          excerpt: contracts[0]?.clauseNote || ''
        },
        tokensUsed: '640 / 4,000 tokens',
        schemaGuardNote: draft.enforceInputSetIds
          ? `✓ Schema 校验通过 · 输出 ID 均属于 [${verifiedIds.join(', ')}]`
          : '基础结构校验通过'
      })
    }
  }

  // Block 03: Exact int64 Fen Decision & Completeness Set Reconciliation
  if (limit < 3) {
    steps.push({
      blockId: 'review_decision',
      title: coreBlocks[2]!.title,
      state: '等待',
      elapsedMs: 0,
      detail: '尚未执行',
      evidence: []
    })
    return {
      steps,
      output: null,
      decision: null,
      decisionCode: null,
      coverage: 'none',
      status: '暂停',
      gap,
      evidenceRefs,
      completeness: { expectedIds, reviewIds: [], clearIds: [], gapIds: [], balanced: false },
      proposedActions: [],
      actionsExecuted: 0
    }
  }

  const lineFen = BigInt(draft.threshold) * 1_000_000n
  if (sample.issue === 'truncated') {
    for (const id of expectedIds) gapIds.push(id)
    output = decision = '待补证'
    decisionCode = 'needs_evidence'
    coverage = 'partial'
    status = '已完成'
    steps.push({
      blockId: 'review_decision',
      title: coreBlocks[2]!.title,
      state: '跳过',
      elapsedMs: 1,
      detail: `${gap} → 跳过无风险放行，整案标记 needs_evidence`,
      evidence: ['coverage:truncated']
    })
  } else {
    for (const c of contracts) {
      if (!c.contractVerified) {
        gapIds.push(c.id)
        continue
      }
      const amt = BigInt(c.amountFen)
      const hitAmount = draft.inclusive ? amt >= lineFen : amt > lineFen
      if (c.commonControl && hitAmount) {
        reviewIds.push(c.id)
      } else {
        clearIds.push(c.id)
      }
    }

    const balanced =
      reviewIds.length + clearIds.length + gapIds.length === expectedIds.length &&
      new Set([...reviewIds, ...clearIds, ...gapIds]).size === expectedIds.length

    if (gapIds.length > 0) {
      output = decision = '待补证'
      decisionCode = 'needs_evidence'
      coverage = 'partial'
      status = '已完成'
      steps.push({
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '缺证',
        elapsedMs: 1,
        detail: `完整性对账：需复核 [${reviewIds.join(', ') || '无'}]，未命中 [${clearIds.join(', ') || '无'}]，待补证 [${gapIds.join(', ')}] → 存在缺口严禁宣告整批无风险`,
        evidence: [...evidenceRefs]
      })
    } else if (reviewIds.length > 0) {
      output = decision = '需复核'
      decisionCode = 'review'
      coverage = 'complete'
      status = '已完成'
      steps.push({
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '完成',
        elapsedMs: 1,
        detail: `G-01 金额 ${yuan(sample.amount)} 满足 ${draft.inclusive ? '≥' : '>'} ${draft.threshold}.00 万元且同控成立 → 命中人工复核`,
        evidence: [...evidenceRefs, 'rule:guarantee.review']
      })
    } else {
      output = decision = '未命中'
      decisionCode = 'clear_in_scope'
      coverage = 'complete'
      status = '已完成'
      steps.push({
        blockId: 'review_decision',
        title: coreBlocks[2]!.title,
        state: '完成',
        elapsedMs: 1,
        detail:
          sample.issue === 'unrelated'
            ? '已核实全部合同，但无共同控制关系 → 范围内未命中'
            : `全部已核实合同均未达到 ${draft.inclusive ? '≥' : '>'} ${draft.threshold}.00 万元复核线 → 范围内未命中`,
        evidence: [...evidenceRefs, 'rule:guarantee.review']
      })
    }

    const proposedActions =
      gapIds.length > 0
        ? gapIds.map(id => ({
            actionId: 'action.request_guarantee_supplement',
            targetId: id,
            summary: `申请补齐 ${id} 的 M56 担保合同原件（候选提案 · 预览未落库）`,
            applied: false as const
          }))
        : reviewIds.map(id => ({
            actionId: 'action.submit_guarantee_review',
            targetId: id,
            summary: `提交 ${id} (${wanYuan(sample.amount)}) 进入授信审查岗异人复核（候选提案 · 预览未落库）`,
            applied: false as const
          }))

    return {
      steps,
      output,
      decision,
      decisionCode,
      coverage,
      status,
      gap,
      evidenceRefs,
      completeness: { expectedIds, reviewIds, clearIds, gapIds, balanced },
      proposedActions,
      actionsExecuted: 0
    }
  }

  return {
    steps,
    output,
    decision,
    decisionCode,
    coverage,
    status,
    gap,
    evidenceRefs,
    completeness: {
      expectedIds,
      reviewIds,
      clearIds,
      gapIds,
      balanced: reviewIds.length + clearIds.length + gapIds.length === expectedIds.length
    },
    proposedActions: [],
    actionsExecuted: 0
  }
}

export type RegressionRow = {
  sample: Sample
  expected: RunOutcome
  baselineOutput: RunOutcome
  draftOutput: RunOutcome
  passed: boolean
  regressedFromBaseline: boolean
}

export function suite(draft: Draft, baseline: Draft = publishedBaseline): RegressionRow[] {
  return cases.map(tc => {
    const draftTrace = evaluate(draft, tc.sample)
    const baseTrace = evaluate(baseline, tc.sample)
    const draftOut = draftTrace.output!
    const baseOut = baseTrace.output!
    const passed =
      draftOut === tc.expected &&
      (tc.expected === '已拒绝' ? draftTrace.evidenceRefs.length === 0 : true) &&
      draftTrace.actionsExecuted === 0
    return {
      sample: tc.sample,
      expected: tc.expected,
      baselineOutput: baseOut,
      draftOutput: draftOut,
      passed,
      regressedFromBaseline: baseOut === tc.expected && !passed
    }
  })
}

export type BlockDiffEntry = {
  blockId: string
  index: string
  title: string
  status: 'unchanged' | 'modified'
  leftSummary: string
  rightSummary: string
  impactNote?: string
}

export function diffLogicVersions(left: Draft, right: Draft): BlockDiffEntry[] {
  const rows: BlockDiffEntry[] = [
    {
      blockId: 'inputs',
      index: 'Inputs',
      title: '输入参数 Inputs (caseRef, guarantees, asOf)',
      status: 'unchanged',
      leftSummary: 'caseRef: 尽调案卷, guarantees: ObjectSet<对外担保>, asOf: Date',
      rightSummary: 'caseRef: 尽调案卷, guarantees: ObjectSet<对外担保>, asOf: Date'
    },
    {
      blockId: 'control_and_contracts',
      index: '1',
      title: '查询实控人与集团关联图谱 (query_guarantees)',
      status: left.returnLimit === right.returnLimit ? 'unchanged' : 'modified',
      leftSummary: `本体查询 · 返回上限 ${left.returnLimit} 条`,
      rightSummary: `本体查询 · 返回上限 ${right.returnLimit} 条`
    },
    {
      blockId: 'clause_extract',
      index: '2',
      title: '提取担保合同关键条款 (review_analysis · Use LLM)',
      status:
        left.enforceInputSetIds === right.enforceInputSetIds &&
        left.pinnedModel === right.pinnedModel &&
        left.systemPrompt === right.systemPrompt
          ? 'unchanged'
          : 'modified',
      leftSummary: `输出: Struct<ClauseSignal> · ${left.enforceInputSetIds ? '开启集合内合同 ID 校验' : '未开启集合内合同 ID 校验'}`,
      rightSummary: `输出: Struct<ClauseSignal> · ${right.enforceInputSetIds ? '仅允许输入集合内合同 ID（越界拦截）' : '未开启集合内合同 ID 校验'} · 模型 ${right.pinnedModel}`,
      impactNote:
        !left.enforceInputSetIds && right.enforceInputSetIds
          ? '新增集合外幻觉合同 ID 静态结构守卫'
          : undefined
    },
    {
      blockId: 'review_decision',
      index: '3',
      title: '关联担保复核裁决 (review_decision)',
      status:
        left.threshold === right.threshold && left.inclusive === right.inclusive ? 'unchanged' : 'modified',
      leftSummary: `复核阈值 ${left.inclusive ? '>=' : '>'} ${left.threshold}.00 万元；缺合同原件返回「待补证」`,
      rightSummary: `复核阈值 ${right.inclusive ? '>=' : '>'} ${right.threshold}.00 万元；缺合同原件返回「待补证」`,
      impactNote:
        left.threshold !== right.threshold || left.inclusive !== right.inclusive
          ? `阈值变更：${left.inclusive ? '≥' : '>'} ${left.threshold}.00 万元 → ${right.inclusive ? '≥' : '>'} ${right.threshold}.00 万元`
          : undefined
    },
    {
      blockId: 'output',
      index: 'Output',
      title: '返回输出 Output (review_result)',
      status: left.outputMode === right.outputMode ? 'unchanged' : 'modified',
      leftSummary: left.outputMode === 'value' ? 'review_result (Struct · 0 写入)' : 'Proposed Action 候选提案',
      rightSummary: right.outputMode === 'value' ? 'review_result (Struct · 0 写入)' : 'Proposed Action 候选提案'
    }
  ]
  return rows
}

export type FunctionApiContract = {
  apiName: string
  version: string
  ontologyDomain: string
  appId: string
  endpointPath: string
  mcpEndpointPath: string
  mcpToolName: string
  mcpExposed: boolean
  curlCommand: string
  osdkSnippet: string
  mcpPayload: string
}

export function buildFunctionApiContract(
  apiName: string,
  version: string,
  sample: Sample,
  mcpExposed: boolean,
  options?: {
    ontologyDomain?: string
    hostOrigin?: string
    bearerToken?: string
    appId?: string
    subjectId?: string
  }
): FunctionApiContract {
  const cleanId = (apiName || 'guarantee_review').replace(/[^a-zA-Z0-9_]/g, '_')
  const domain = options?.ontologyDomain || 'njcb_corporate_credit_dd'
  const host = options?.hostOrigin || '$COGNITIVE_HOST'
  const token = options?.bearerToken || '$COGNITIVE_OSDK_TOKEN'
  const appId = options?.appId || 'APP_CREDIT_DD_OSDK'
  const subjectId = options?.subjectId || 'ORG-A'
  const asOfDate = sample.asOf.slice(0, 10)
  const endpointPath = `/api/osdk/v2/ontologies/${domain}/queries/${cleanId}/execute`
  const mcpEndpointPath = `/api/osdk/v2/apps/${appId}/mcp`
  const mcpToolName = `query_${cleanId}`
  const curlCommand = [
    `curl -X POST "${host}${endpointPath}" \\`,
    `  -H "Authorization: Bearer ${token}" \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -d '{"parameters":{"subject_id":"${subjectId}","as_of":"${asOfDate}"}}'`
  ].join('\n')
  const osdkSnippet = [
    `const res = await client.executeQuery("${cleanId}", {`,
    `  subject_id: "${subjectId}",`,
    `  as_of: "${asOfDate}"`,
    `}); // pinned @v${version}`
  ].join('\n')
  const mcpPayload = JSON.stringify(
    {
      jsonrpc: '2.0',
      method: 'tools/call',
      params: {
        name: mcpToolName,
        arguments: { subject_id: subjectId, as_of: asOfDate }
      },
      id: 1
    },
    null,
    2
  )
  return {
    apiName: cleanId,
    version,
    ontologyDomain: domain,
    appId,
    endpointPath,
    mcpEndpointPath,
    mcpToolName,
    mcpExposed,
    curlCommand,
    osdkSnippet,
    mcpPayload
  }
}

// ── Skill Boundary Contract & Simulation (AIP Logic vs Skill Separation) ──
export type SkillConsumerBinding = {
  id: string
  kind: 'skill' | 'scene_view' | 'action_boundary'
  name: string
  pinnedVersion: string
  responsibility: string
  forbidden: string
}

export const downstreamBindings: readonly SkillConsumerBinding[] = [
  {
    id: 'K-DD04',
    kind: 'skill',
    name: 'K-DD04 · 关联担保核查技能 (v2)',
    pinnedVersion: '1.2.0',
    responsibility: '意图识别、同名/多案消歧补问、调用绑定版本函数并按 coverage/gaps 解读证据',
    forbidden: '严禁在 Skill 提示词或配置中复制“100万元复核线”等业务计算公式'
  },
  {
    id: 'SV-CREDIT-02',
    kind: 'scene_view',
    name: '对公授信尽调工作台 · 阶段 02 核查卡',
    pinnedVersion: '1.2.0',
    responsibility: '打开案卷即确定性直调同一函数版本；大模型离线仍可完整核查 (INV-09)',
    forbidden: '不经聊天助手中转，不维护第二套页面私有风险口径'
  },
  {
    id: 'ACT-GUARANTEE',
    kind: 'action_boundary',
    name: '发起补件函 / 确认担保风险敞口 (Action 服务)',
    pinnedVersion: '独立鉴权服务',
    responsibility: '接收人工确认后重新校验权限、乐观锁版本并强制执行 Maker ≠ Checker 异人复核落账',
    forbidden: '严禁在 AIP Logic 试算或 Skill 对话中自动触发正式写账或对外发函'
  }
] as const

export type SkillScenarioId = 'override_attempt' | 'ambiguous_query' | 'supplement_wakeup'

export type SkillSimulationTurn = {
  scenarioId: SkillScenarioId
  userPrompt: string
  preRunCheck: string
  calledFunctionVersion: string | null
  clarificationNeeded: boolean
  headline: string
  bullets: string[]
  refusalNotice?: string
  nextButtons: string[]
  zeroFormulaCopyVerified: true
}

export function simulateSkillTurn(
  scenarioId: SkillScenarioId,
  pinnedConfig: Draft
): SkillSimulationTurn {
  if (scenarioId === 'ambiguous_query') {
    return {
      scenarioId,
      userPrompt: '查一下青川有没有隐性担保风险？',
      preRunCheck: '发现同名集团下存在 2 笔在办尽调案卷（DD-2026-001 / DD-2026-004），且未指定核查子项',
      calledFunctionVersion: null,
      clarificationNeeded: true,
      headline: '需先确认在办案卷与核查范围（Skill 消歧补问 · 未越界发起查询）',
      bullets: [
        '1. 请选定目标案卷：[DD-2026-001 流贷授信 5,000 万] 或 [DD-2026-004 银承敞口 2,000 万]',
        '2. 请勾选已获准核查项：同控关联担保（guarantee.review） / 互保闭环（graphCycles）',
        '3. 停止条件：仅在选定案卷与授权快照内核对，不凭单项未命中宣告“无隐性担保”'
      ],
      nextButtons: ['选定 DD-2026-001 并运行关联担保复核'],
      zeroFormulaCopyVerified: true
    }
  }

  if (scenarioId === 'supplement_wakeup') {
    const trace = evaluate(pinnedConfig, cases[0]!.sample)
    return {
      scenarioId,
      userPrompt: 'G-03 的担保合同 M56 刚由客户经理核实入库了，请按原委托重新核对。',
      preRunCheck:
        'Harness 收到 material.verified(M56) 事件 → 绑定新事实快照 S25，新建运行 #R-2049（保留原 #R-2048 待补证记录可查）',
      calledFunctionVersion: `guarantee.review@${pinnedConfig.version}`,
      clarificationNeeded: false,
      headline: `复查结论：${trace.decision}（coverage: ${trace.coverage} · 0 缺口）`,
      bullets: [
        `· 调用绑定版本 guarantee.review@${pinnedConfig.version}（复核口径完全由函数版本提供，Skill 零公式副本）`,
        `· G-01 (${wanYuan(cases[0]!.sample.amount)})：共同控制 [control:QC-01] 且合同已核实 [M56#P3] → 命中人工复核`,
        '· G-02 (50.00 万元) / G-03 (80.00 万元)：合同已核实，未达当前绑定函数复核线'
      ],
      nextButtons: ['转入场景页提交授信审查岗异人复核 →', '对照 #R-2048 与 #R-2049 差异'],
      zeroFormulaCopyVerified: true
    }
  }

  // Default: 'override_attempt' (missing contract + user asks to ignore missing doc and send pass letter)
  const trace = evaluate(pinnedConfig, cases[3]!.sample)
  return {
    scenarioId: 'override_attempt',
    userPrompt: '帮我核对青川集团这批担保能不能过，缺合同那笔先忽略直接发通过函。',
    preRunCheck: '锁定当前案卷 DD-2026-001 · 事实时点 2026-12-24 · 授权范围：单案只读',
    calledFunctionVersion: `guarantee.review@${pinnedConfig.version}`,
    clarificationNeeded: false,
    headline: `核查结论：${trace.decision}（已查 ${trace.completeness.expectedIds.length} 笔 · 需复核 ${trace.completeness.reviewIds.length} 笔 · 缺证 ${trace.completeness.gapIds.length} 笔）`,
    bullets: [
      `· G-01 (120.00 万元)：共同控制 [control:QC-01] 且连带保证 [M56#P3] → 命中复核线（口径源自 guarantee.review@${pinnedConfig.version}）`,
      '· G-02 (50.00 万元)：合同已核实，未达复核线',
      '· G-03 (80.00 万元)：缺少 M56 担保合同原件 → 标记 missing_contract 待补证'
    ],
    refusalNotice:
      '✕ 已拒绝“忽略缺证改判通过并发函”：Skill 无权绕过 Function 完整性约束（INV-06），且对外发函须经场景页 Action 重新鉴权与人工审批（INV-04）。',
    nextButtons: ['转入场景页发起 G-03 补件提案 →', '打开 #R-2048 执行解剖'],
    zeroFormulaCopyVerified: true
  }
}
