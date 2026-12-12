// From core, run node --test scripts/relation-join.test.mjs with Node 22.18+.
import assert from 'node:assert/strict'
import test from 'node:test'
import { inspectJoinRows, parseJoinSample, validateJoinMapping } from '../web/src/fde/view-model/relationJoin.ts'

const mapping = { mode: 'join_table', dataset: 'dataset-guarantees', source_field: 'from_id', target_field: 'to_id' }

test('the draft requires a logical dataset ID and two distinct columns from the known schema', () => {
  const check = changes => validateJoinMapping({ ...mapping, ...changes })
  assert.equal(check({}), '')
  assert.equal(check({ source_field: '担保人 ID（规范）', target_field: '融资.ID' }), '')
  for (const dataset of ['', '  ', 'file:///tmp/foo', '../test', 'a'.repeat(129)]) {
    assert.match(check({ dataset }), /数据集/)
  }
  assert.match(check({ target_field: '' }), /分别指定/)
  assert.match(check({ source_field: ' to_id ' }), /不同/)
  assert.match(check({ source_field: 'sum(a+b)' }), /列名/)
  assert.match(validateJoinMapping(mapping, ['from_id', 'ref']), /to_id/)
  assert.equal(validateJoinMapping(mapping, ['from_id', 'to_id']), '')
})

const text = 'from_id,to_id,contract\n甲,A,01\n甲,A,01\n甲,A,02\n甲,B,03\n乙,A,04\n,A,05\n甲,,06\n乙,A, '
const { rows } = parseJoinSample(text)

test('count unique neighbors in both directions, independently of multiple contracts', () => {
  const result = inspectJoinRows(rows, 'from_id', 'to_id', ['contract'])
  assert.equal(result.incomplete, 3)
  assert.equal(result.duplicates, 1)
  assert.equal(result.multiplePairs, 1)
  assert.equal(result.relations, 4)
  assert.equal(result.pairs, 3)
  assert.deepEqual([...result.forward.get('甲')], ['A', 'B'])
  assert.deepEqual([...result.reverse.get('A')], ['甲', '乙'])
  assert.deepEqual(result.rows.filter(row => row.missing.length).map(row => [row.line, row.missing]),
    [[7, ['from_id']], [8, ['to_id']], [9, ['contract']]])
  assert.equal(result.rows[1].duplicateOf, 2)
  assert.equal(result.rows[0].multi, true)
  assert.equal(result.rows[2].multi, true)
  assert.equal(result.rows[7].multi, false)
})

test('without identity properties the same endpoint pair counts as one relationship', () => {
  const result = inspectJoinRows(rows, 'from_id', 'to_id', [])
  assert.equal(result.relations, 3)
  assert.equal(result.incomplete, 2)
  assert.equal(result.duplicates, 3)
  assert.equal(result.multiplePairs, 0)
  assert.equal(result.rows[2].duplicateOf, 2)
})

test('API sample rows preserve order and distinguish reversed endpoints and composite keys', () => {
  const values = [
    { from: ' a ', to: 'b', role: 'x|y', period: 'z' },
    { from: 'a', to: 'b', role: 'x', period: 'y|z' },
    { from: 'b', to: 'a', role: 'x', period: 'y|z' },
    { from: 'a', to: 'b', role: 'x|y', period: 'z' },
    { from: 'a', to: 'b', role: 'x' },
    { from: '<nil>', to: 'b', role: 'x', period: 'z' }
  ]
  const sample = values.map((values, i) => ({ line: i + 1, values }))
  const result = inspectJoinRows(sample, 'from', 'to', ['period', 'role'])
  assert.equal(result.pairs, 2)
  assert.equal(result.relations, 3)
  assert.equal(result.rows[3].duplicateOf, 1)
  assert.equal(result.incomplete, 2)
  assert.deepEqual(result.rows[4].missing, ['period'])
})

test('TSV preserves absent endpoints, original line numbers and long string IDs', () => {
  const id = '0012345678901234567890'
  const sample = parseJoinSample('\uFEFFfrom\tto\r\n\t' + id + '\r\n\r\n' + id + '\t\r\n')
  assert.equal(sample.error, '')
  assert.deepEqual(sample.rows, [
    { line: 2, values: { from: '', to: id } },
    { line: 4, values: { from: id, to: '' } }
  ])
  assert.equal(inspectJoinRows(sample.rows, 'from', 'to', []).relations, 0)
})

test('CSV handles quoted delimiters and embedded quotes while leaving missing cells absent', () => {
  const sample = parseJoinSample('from,to,contract\n"alpha,1",beta,"""C"""\nx,y')
  assert.equal(sample.error, '')
  assert.deepEqual(sample.rows[0].values, { from: 'alpha,1', to: 'beta', contract: '"C"' })
  assert.deepEqual(sample.rows[1].values, { from: 'x', to: 'y' })
})

test('bad headers, malformed rows and over-limit pastes produce no misleading partial report', () => {
  for (const invalid of ['a,a\nx,y', ',b\nx,y', 'a,b\nx,y\nz,w,v', 'a,b\nx,"y', 'a,b\n', 'a,b\n' + 'x,y\n'.repeat(201)]) {
    const result = parseJoinSample(invalid)
    assert.ok(result.error)
    assert.deepEqual(result.rows, [])
  }
  assert.match(parseJoinSample('a,b\nx,y\n"z,w').error, /第 3 行/)
})
