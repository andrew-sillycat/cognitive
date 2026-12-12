import assert from 'node:assert/strict'
import test from 'node:test'
import {
  cardinalityCode, cardinalityDescription, cardinalityFilterKey, cardinalityLabel, directedName, directionLabel, directionSymbol, endpointKeys, nextHops, linkMethod, suggestLinkAPI, relationSource, confirmationMode, supportsCardinality, relationStatus
} from '../web/src/fde/composables/relationDesign.ts'

const post = { key: 'post', label: '任职', source: 'Person', target: 'Company', cardinality: 'M:N',
  direction: 'directed', forward_label: '任职企业', reverse_label: '任职人员', discovery: 'explicit' }
const control = { key: 'control', label: '控制', source: 'Person / Company', target: 'Company', cardinality: '',
  source_types: ['Person', 'Company'], discovery: 'explicit_human_only' }

test('activation checks are separate from definition and record counts', () => {
  for (const status of ['blocked','empty','checked','warning']) {
    assert.equal(relationStatus({ ...post, source_check: { status } }), '生效版本')
    assert.equal(relationStatus({ ...post, changed: true, source_check: { status } }), '草稿')
  }
  assert.equal(relationStatus({ ...post, direction: '', source_check: { status: 'checked' } }), '待补定义')
  assert.equal(relationStatus(post), '生效版本')
})

test('recognizes aliases without guessing the cardinality of polymorphic links', () => {
  for (const code of ['M:N', 'N:M', 'many_to_many']) {
    assert.equal(cardinalityCode(code), 'M:N')
    assert.equal(cardinalityLabel(code), 'M:N 多对多')
  }
  assert.equal(cardinalityLabel(control.cardinality), '未填写')
  assert.equal(relationStatus(control), '待补数量关系')
  assert.deepEqual(endpointKeys(control, 'source'), ['Person', 'Company'])
  assert.deepEqual(endpointKeys({ source: 'Person / Company' }, 'source'), control.source_types)
  assert.equal(cardinalityLabel('custom'), 'custom')
})

test('code-first labels explain both ends without swapping 1:N and N:1', () => {
  const rows = [
    ['1:1', 'one_to_one', '一对一', '每个甲最多关联一个乙，每个乙最多关联一个甲。'],
    ['1:N', 'one_to_many', '一对多', '每个甲可关联多个乙，每个乙最多关联一个甲。'],
    ['N:1', 'many_to_one', '多对一', '每个甲最多关联一个乙，每个乙可关联多个甲。'],
    ['M:N', 'many_to_many', '多对多', '每个甲可关联多个乙，每个乙可关联多个甲。']
  ]
  for (const [code, alias, label, description] of rows) {
    assert.equal(cardinalityLabel(code), code + ' ' + label)
    assert.equal(cardinalityLabel(alias), code + ' ' + label)
    assert.equal(cardinalityDescription(alias, '甲', '乙'), description)
  }
  assert.equal(cardinalityDescription('N:1', '企业', '企业'), '每个起点对象最多关联一个终点对象，每个终点对象可关联多个起点对象。')
  assert.equal(cardinalityDescription('', '甲', '乙'), '')
  assert.equal(cardinalityDescription('unknown', '甲', '乙'), '')
})

test('distinguishes directed, undirected and legacy bidirectional without inventing names or directions', () => {
  for (const [value, label, symbol] of [['directed', '有向', '→'], ['undirected', '无向', '—'],
    ['bidirectional', '双向', '↔'], [undefined, '未填写方向', '·']]) {
    assert.equal(directionLabel(value), label)
    assert.equal(directionSymbol(value), symbol)
  }
  assert.equal(directedName(control, false), '未填写正向名称')
  assert.equal(directedName(control, true), '未填写反向名称')
})

test('models, sources and adjudication are independent even for human-only discovery', () => {
  assert.equal(linkMethod(control), '')
  assert.equal(relationSource(control), 'unconfigured')
  assert.equal(confirmationMode(control), 'human_only')
  assert.equal(relationSource(post), 'unconfigured')
  assert.equal(confirmationMode(post), 'unconfigured')
  assert.equal(relationStatus(post), '生效版本')
  assert.equal(relationSource({ discovery: 'rule_based' }), 'derived')
  assert.equal(relationSource({ link_kind: 'derived_clue' }), 'derived')
  assert.equal(relationSource({ mapping: {mode: 'direct'} }), 'direct')
  assert.equal(confirmationMode({ ...control, adjudication_mode: 'auto_if_anchored' }), 'human_only')
  for (const mode of ['manual', 'api', 'foreign_key', 'join_table', 'backing_object']) {
    const link = { ...post, mapping: { mode }, adjudication_mode: 'human_confirm' }
    assert.equal(relationSource(link), mode)
    assert.equal(confirmationMode(link), 'human_confirm')
    assert.equal(linkMethod(link), ['manual', 'api'].includes(mode) ? '' : mode)
  }
})

test('cardinality restricts mappings without assuming an input channel', () => {
  for (const code of ['1:1','1:N','N:1','M:N']) {
    for (const mode of ['api','unconfigured','manual']) assert.ok(supportsCardinality(mode, code))
    assert.equal(supportsCardinality('foreign_key', code), code !== 'M:N')
    assert.equal(supportsCardinality('join_table', code), code === 'M:N')
    assert.equal(supportsCardinality('backing_object', code), code === 'M:N')
  }
})

test('does not label incomplete legacy relations as defined or count unsupported codes as valid', () => {
  assert.equal(relationStatus(post), '生效版本')
  for (const field of ['key', 'label', 'source', 'target', 'forward_label', 'reverse_label', 'direction']) {
    assert.equal(relationStatus({ ...post, [field]: '  ' }), '待补定义', field)
  }
  assert.equal(relationStatus({ ...post, direction: 'outgoing' }), '待补定义')
  assert.equal(relationStatus({ ...post, source_types: ['Person', 'Person'] }), '待补定义')
  assert.equal(relationStatus({ ...post, cardinality: 'other' }), '待补数量关系')
  assert.equal(cardinalityFilterKey('other'), 'unset')
  assert.equal(cardinalityFilterKey('1:M'), '1:N')
  assert.equal(cardinalityFilterKey('M:1'), 'N:1')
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

test('new API names follow the direction label, with a stable key fallback for Chinese', () => {
  assert.equal(suggestLinkAPI('Assigned Aircraft','flight_plane',false),'assignedAircraft')
  assert.equal(suggestLinkAPI('任职企业','employment_record',false),'employmentRecord')
  assert.equal(suggestLinkAPI('任职人员','employment_record',true),'employmentRecordReverse')
  assert.equal(suggestLinkAPI('任职人员','',true),'')
  assert.equal(suggestLinkAPI('任职人员','a'.repeat(128),true).length,100)
})
