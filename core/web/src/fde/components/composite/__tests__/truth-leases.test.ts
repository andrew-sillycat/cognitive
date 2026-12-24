import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { leaseArrayText, previewArray, previewRows, sampleRows } from '../leases'
import { compareMoney } from '../truth'

describe('multi-source truth adjudication compareMoney (INV-03 / INV-05 / INV-06)', () => {
  const baseRows = {
    registry: { source: '工商登记', currency: 'CNY', amount_fen: '10000000000' },
    report: { source: '审计报告', currency: 'CNY', amount_fen: '10300000000' },
  }

  it('enforces exact_consensus, priority_with_check boundary, and conservative_max', () => {
    const strictReject = compareMoney(baseRows, 'registry', 'exact_consensus', '5')
    assert.equal(strictReject.chosen, undefined)
    assert.match(strictReject.reason, /完全一致策略/)

    // 300 / 10300 ≈ 2.91% <= 3%: priority_with_check picks priority source ('registry').
    const within = compareMoney(baseRows, 'registry', 'priority_with_check', '3')
    assert.equal(within.chosen?.source, '工商登记')
    assert.equal(within.comparison, 'within_tolerance')

    // Exact tolerance boundary: 100 vs 95 -> diff=5, max=100 -> exactly 5%.
    const exactBoundary = compareMoney(
      {
        registry: { source: '工商', currency: 'CNY', amount_fen: '9500' },
        report: { source: '审计', currency: 'CNY', amount_fen: '10000' },
      },
      'registry',
      'conservative_max',
      '5',
    )
    assert.equal(exactBoundary.chosen?.amount_fen, '10000')
    assert.match(exactBoundary.reason, /偏差等于容差/)
  })

  it('refuses cross-currency implicit FX conversion, invalid tolerances, and out-of-tolerance drift', () => {
    const fxConflict = compareMoney(
      {
        registry: { source: '工商', currency: 'CNY', amount_fen: '1000' },
        report: { source: '审计', currency: 'USD', amount_fen: '1000' },
      },
      'registry',
      'priority_with_check',
      '10',
    )
    assert.equal(fxConflict.chosen, undefined)
    assert.match(fxConflict.reason, /不自动换汇/)

    const overTolerance = compareMoney(baseRows, 'registry', 'priority_with_check', '1')
    assert.equal(overTolerance.chosen, undefined)
    assert.match(overTolerance.reason, /偏差超过容差/)

    const badPct = compareMoney(baseRows, 'registry', 'priority_with_check', '120')
    assert.equal(badPct.chosen, undefined)
    assert.match(badPct.reason, /不能超过 100%/)
  })
})

describe('collateral lease composite array validation (INV-01 / INV-02)', () => {
  it('groups and sorts multi-row leases while preserving >53-bit exact rent', () => {
    const res = previewRows(sampleRows(), 'asset', 'lease_id')
    assert.equal(res.issue, undefined)
    assert.equal(res.groups.length, 2)
    assert.equal(res.groups[0]?.id, 'A')
    assert.deepEqual(
      res.groups[0]?.items.map(i => i.lease.lessee),
      ['甲', '乙'],
    )
    assert.match(leaseArrayText(res.groups[0]!), /"amount_fen":9007199254740993/)
  })

  it('rejects inverted term ranges, invalid calendar dates, duplicate ranks, and whitespace drift', () => {
    const inverted = previewArray(
      '[{"lessee":"承租方甲","term":{"valid_from":"2026-06-01","valid_to":"2026-05-01"}}]',
    )
    assert.match(inverted.issue?.message ?? '', /STRUCT_RANGE/)

    const fakeLeap = previewArray(
      '[{"lessee":"承租方甲","term":{"valid_from":"2026-02-29"}}]',
    )
    assert.equal(fakeLeap.issue?.path, 'leases[0].term.valid_from')

    const dupRank = previewRows(
      [
        { line: 1, asset: 'A', lease_id: '01', name: '甲', start: '2026-01-01', ccy: 'CNY', amount: '100' },
        { line: 2, asset: 'A', lease_id: '01', name: '乙', start: '2026-02-01', ccy: 'CNY', amount: '200' },
      ],
      'asset',
      'lease_id',
    )
    assert.match(dupRank.issue?.message ?? '', /重复/)

    const paddedId = previewRows(
      [
        { line: 1, asset: 'A', lease_id: '01', name: '甲', start: '2026-01-01', ccy: 'CNY', amount: '100' },
        { line: 2, asset: 'A ', lease_id: '02', name: '乙', start: '2026-02-01', ccy: 'CNY', amount: '200' },
      ],
      'asset',
      'lease_id',
    )
    assert.match(paddedId.issue?.message ?? '', /前后空格/)
  })
})
