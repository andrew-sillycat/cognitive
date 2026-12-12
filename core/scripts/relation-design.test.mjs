import assert from 'node:assert/strict'
import test from 'node:test'
import {
  cardinalityCode, cardinalityLabel, directedName, endpointKeys, nextHops, relationMethod, relationStatus
} from '../web/src/fde/composables/relationDesign.ts'

const post = { key: 'post', label: '任职', source: 'Person', target: 'Company', cardinality: 'M:N',
  forward_label: '任职企业', reverse_label: '任职人员', discovery: 'explicit' }
const control = { key: 'control', label: '控制', source: 'Person / Company', target: 'Company', cardinality: '',
  source_types: ['Person', 'Company'], discovery: 'explicit_human_only' }

test('recognizes aliases without guessing the cardinality of polymorphic links', () => {
  for (const code of ['M:N', 'N:M', 'many_to_many']) {
    assert.equal(cardinalityCode(code), 'M:N')
    assert.equal(cardinalityLabel(code), '多对多 M:N')
  }
  assert.equal(cardinalityLabel(control.cardinality), '未声明')
  assert.equal(relationStatus(control), '待补基数')
  assert.deepEqual(endpointKeys(control, 'source'), ['Person', 'Company'])
  assert.deepEqual(endpointKeys({ source: 'Person / Company' }, 'source'), control.source_types)
  assert.equal(cardinalityLabel('custom'), 'custom')
})

test('preserves rule-based and human-only discovery when there is no explicit mapping', () => {
  assert.equal(relationMethod(control), 'direct')
  assert.equal(relationMethod({ discovery: 'rule_based' }), 'derived')
  assert.equal(relationMethod({ link_kind: 'derived_clue' }), 'derived')
  assert.equal(relationStatus({ cardinality: '1:1' }), '待定来源')
  assert.equal(relationMethod({ ...post, mapping: { mode: 'join_table' } }), 'join_table')
})

test('traversal follows only matching types and distinguishes the two directions', () => {
  const unrelated = { key: 'allocation', source: 'Order', target: 'Stock' }
  const model = [post, control, unrelated]
  assert.equal(directedName(post, false), '任职企业')
  assert.equal(directedName(post, true), '任职人员')
  assert.deepEqual(nextHops(post, false, model), [
    { via: ['Company'], link: control, reverse: false, to: ['Company'] },
    { via: ['Company'], link: control, reverse: true, to: ['Person', 'Company'] }
  ])
  assert.deepEqual(nextHops(post, true, model), [
    { via: ['Person'], link: control, reverse: false, to: ['Company'] }
  ])
})
