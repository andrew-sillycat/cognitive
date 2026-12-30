import assert from 'node:assert/strict'
import test from 'node:test'
import { draftCase, readCase, trialJSON, type TrialTarget } from '../evaluationTrial'
import { computeWorldDiffLines, formatTypedValueHint, importSamples } from '../evaluationLibrary'

const target: TrialTarget = {
  source: 'workspace', function_id: 'revenue', name: '收入', kind: 'aip_logic', version: '1.0.0', revision: 1,
  inputs: [{ name: 'amount', type: 'money_fen' }, { name: 'code', type: 'string' }],
  outputs: [{ name: 'review', type: 'boolean' }]
}

test('dataset import accepts an exported sample set, never promotes a run or silently drops duplicate rows', () => {
  const sample = { id: 'REV-1', name: '收入冲突', inputs: { amount: 0 }, expected: { review: false } }
  assert.deepEqual(importSamples(JSON.stringify({ cases: [sample] })), [sample])
  assert.throws(() => importSamples(JSON.stringify([sample, sample])), /重复/)
  assert.throws(() => importSamples(JSON.stringify({ rows: [sample] })), /样本/)
  assert.throws(() => importSamples(JSON.stringify([{ ...sample, expected: {} }])), /预期/)
  assert.throws(() => importSamples(JSON.stringify([{ ...sample, outputs: { review: true } }])), /字段/)
})

test('trial fields preserve zero, false and numeric-looking business identifiers', () => {
  const item = { id: 'A', name: '收入', inputs: { amount: 0, code: '0023' }, expected: { review: false } }
  const draft = draftCase(item)
  assert.deepEqual(readCase(draft, target), item)
  draft.expected.review = ''
  assert.deepEqual(readCase(draft, target).expected, {})
  assert.equal(item.expected.review, false)
})

test('trial never silently rounds unsafe integers or fractional cents', () => {
  const draft = draftCase({ id: 'A', name: '', inputs: {}, expected: {} })
  for (const value of ['9007199254740993', '1.1', '3e2', '0.99999999999999999']) {
    draft.inputs.amount = value
    assert.throws(() => readCase(draft, target), /amount/)
  }
  assert.throws(() => trialJSON('{"amount":9007199254740993}'), /精度/)
})


test('counterfactual world diff highlights removed evidence, injected relations, and exact money_fen formatting', () => {
  const baseInputs = { audit_fen: 12000000000, has_original: true }
  const variantInputs = { audit_fen: 12000000000, has_original: false }
  const diff = computeWorldDiffLines(baseInputs, variantInputs)
  assert.equal(diff.length, 1)
  assert.equal(diff[0]?.tone, 'remove')
  assert.ok(diff[0]?.text.includes('has_original'))
  assert.match(formatTypedValueHint('money_fen', 12000000000), /1\.20 亿元/)
  assert.equal(formatTypedValueHint('rate_bps', 7000), '70.00%')
})
