import assert from 'node:assert/strict'
import test from 'node:test'
import {
  build360SpotlightCards, qualityDisplayLabel, qualityToneClass
} from '../web/src/fde/view-model/objectExplorerViewModel.ts'

test('an old instance score cannot replace missing evidence or lifecycle state', () => {
  const node = { id: 'I:1', type: 'inst', label: '甲公司', health: 85 }
  const cards = build360SpotlightCards(node, '企业', [], [], 0, 0)
  const evidence = cards.find(card => card.kind === 'evidence')
  assert.equal(evidence.subtext, '暂无来源记录')
  assert.equal(evidence.ratioPct, undefined)
  assert.equal(cards.find(card => card.kind === 'signal').value, '状态未知')
  assert.equal(qualityToneClass(node.quality), 'neutral')
  assert.doesNotMatch(JSON.stringify(cards), /健康度|85%/)
})

test('multiple sources on a field are counted as records without inferring coverage', () => {
  const node = { id: 'I:2', type: 'inst', label: '乙公司', quality: 'active' }
  const props = [{ label: '企业名称', displayValue: node.label }]
  const cards = build360SpotlightCards(node, '企业', props, [], 0, 2)
  const evidence = cards.find(card => card.kind === 'evidence')
  assert.equal(evidence.value, '1 项属性')
  assert.equal(evidence.subtext, '2 条来源记录')
  assert.equal(evidence.ratioPct, undefined)
  assert.equal(qualityDisplayLabel(node.quality), '有效')
  assert.equal(cards.find(card => card.kind === 'signal').value, '有效')
})
