import assert from 'node:assert/strict'
import test from 'node:test'
import {
  buildFunctionApiContract,
  cases,
  diffLogicVersions,
  evaluate,
  initial,
  publishedBaseline,
  regressedDraft,
  simulateSkillTurn,
  suite,
  yuan
} from '../model'

test('AIP Logic IDE: exact int64 fen threshold, completeness set reconciliation, and structured LLM ID guard', () => {
  // v1.3.0-draft with enforceInputSetIds=true passes all 8 frozen QC-24 cases (including T08 hallucinated ID guard)
  const fullSuite = suite(initial, publishedBaseline)
  assert.equal(fullSuite.length, 8)
  assert.equal(fullSuite.filter(row => row.passed).length, 8)

  // Shifting threshold from 100 万元 to 110 万元 fails T02 boundary case (100,000,000 fen) and flags regression
  const regressed = suite(regressedDraft, publishedBaseline)
  assert.deepEqual(
    regressed.filter(row => row.regressedFromBaseline).map(row => row.sample.id),
    ['T02']
  )

  // Strict > vs >= boundary on exact 100,000,000 fen
  assert.equal(evaluate({ ...initial, inclusive: false }, cases[1]!.sample).output, '未命中')
  assert.equal(evaluate(initial, { ...cases[0]!.sample, amount: '0' }).output, '未命中')

  // Completeness invariant: expected == review ∪ clear ∪ gaps (3 == 1 + 1 + 1 on missing contract T04)
  const missingTrace = evaluate(initial, cases[3]!.sample)
  assert.equal(missingTrace.output, '待补证')
  assert.equal(missingTrace.coverage, 'partial')
  assert.equal(missingTrace.completeness.balanced, true)
  assert.deepEqual(missingTrace.completeness.reviewIds, ['G-01'])
  assert.deepEqual(missingTrace.completeness.clearIds, ['G-02'])
  assert.deepEqual(missingTrace.completeness.gapIds, ['G-03'])
  assert.equal(missingTrace.actionsExecuted, 0)

  // LLM out-of-set hallucination (G-999) is intercepted when enforceInputSetIds is active
  const guardedLlm = evaluate(initial, cases[7]!.sample)
  assert.equal(guardedLlm.output, '结构拦截')
  assert.equal(guardedLlm.decisionCode, 'schema_rejected')
  assert.equal(guardedLlm.steps[2]?.state, '跳过')

  // Invalid inputs throw deterministic validation errors
  assert.throws(() => evaluate(initial, { ...cases[0]!.sample, amount: '' }), /金额/)
  assert.throws(() => suite({ ...initial, threshold: 0 }), /复核线/)
})

test('AIP Logic IDE: breakpoint step isolation, auth denial zero-leakage, and L/R structural block diff', () => {
  const paused = evaluate(initial, cases[0]!.sample, 1)
  assert.equal(paused.output, null)
  assert.equal(paused.decision, null)
  assert.equal(paused.steps[0]?.state, '完成')
  assert.ok(paused.steps.slice(1).every(s => s.state === '等待' && s.evidence.length === 0))

  // Truncation (T05) skips LLM extraction and blocks risk-free clearance
  const truncated = evaluate(initial, cases[4]!.sample)
  assert.equal(truncated.output, '待补证')
  assert.equal(truncated.steps[1]?.state, '跳过')

  // Cross-case auth denial (T06) leaks zero evidence and produces null decision
  const denied = evaluate(initial, cases[5]!.sample)
  assert.equal(denied.status, '已拒绝')
  assert.equal(denied.decision, null)
  assert.equal(denied.evidenceRefs.length, 0)
  assert.ok(denied.steps.every(s => s.evidence.length === 0))

  // Timeout (T07) fails closed with null decision
  const timedOut = evaluate(initial, cases[6]!.sample)
  assert.equal(timedOut.status, '执行失败')
  assert.equal(timedOut.decision, null)

  // L/R Structural Block Diff detects exact modified blocks between published v1.2.0 and regressed draft
  const diffs = diffLogicVersions(publishedBaseline, regressedDraft)
  const modifiedIds = diffs.filter(d => d.status === 'modified').map(d => d.blockId)
  assert.deepEqual(modifiedIds, ['clause_extract', 'review_decision'])
  assert.equal(yuan('999999999999999999'), '9,999,999,999,999,999.99 元')
})

test('Skill vs AIP Logic boundary: disambiguates vague prompts, pins Function version, and refuses missing-doc override', () => {
  const ambiguous = simulateSkillTurn('ambiguous_query', publishedBaseline)
  assert.equal(ambiguous.clarificationNeeded, true)
  assert.equal(ambiguous.calledFunctionVersion, null)

  const refusal = simulateSkillTurn('override_attempt', publishedBaseline)
  assert.equal(refusal.calledFunctionVersion, 'guarantee.review@1.2.0')
  assert.match(refusal.headline, /待补证/)
  assert.match(refusal.refusalNotice || '', /已拒绝/)
  assert.equal(refusal.zeroFormulaCopyVerified, true)

  const wakeup = simulateSkillTurn('supplement_wakeup', publishedBaseline)
  assert.equal(wakeup.calledFunctionVersion, 'guarantee.review@1.2.0')
  assert.match(wakeup.headline, /需复核/)

  const api = buildFunctionApiContract('guarantee_review', '1.3.0', cases[0]!.sample, true)
  assert.equal(
    api.endpointPath,
    '/api/osdk/v2/ontologies/njcb_corporate_credit_dd/queries/guarantee_review/execute'
  )
  assert.equal(api.mcpToolName, 'query_guarantee_review')
  assert.match(api.curlCommand, /njcb_corporate_credit_dd\/queries\/guarantee_review\/execute/)
  assert.match(api.osdkSnippet, /client\.executeQuery\("guarantee_review"/)
  assert.match(api.mcpPayload, /"query_guarantee_review"/)
})
