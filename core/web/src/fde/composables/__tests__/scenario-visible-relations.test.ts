import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import { effectScope } from 'vue'

import type { InstanceGraphContract, InstanceGraphNode } from '../../types'
import { withVisibleRelations } from '../../view-model/visibleRelations'
import { scenarioValue, useScenarioInputs } from '../useScenarioInputs'

describe('What-if scenario input scaling & reactive guardrails (INV-05 / INV-07)', () => {
  it('formats money_fen (万元) and rate_bps (%) without floating-point rounding loss', () => {
    assert.equal(scenarioValue(6000000000, 'money_fen'), '6,000万元')
    assert.equal(scenarioValue(3150500000, 'money_fen'), '3,150.5万元')
    assert.equal(scenarioValue(5250, 'rate_bps'), '52.5%')
    assert.equal(scenarioValue(-2500, 'rate_bps'), '-25%')
  })

  it('computes exact BigInt percent shock patches and rejects >100% drops or duplicate contract edits', () => {
    const scope = effectScope()
    scope.run(() => {
      const state = useScenarioInputs(() => ({
        preset: 'collateral_shock',
        version: '2.1.1',
        scope: ['ASSET-A', 'ORG-A'],
        nodes: [{ id: 'ASSET-A', label: '一号厂房', entityType: 'CollateralAsset' }],
      }))

      state.objectId.value = 'ASSET-A'
      state.propertyData.value = {
        as_of: '2026-12-24T00:00:00Z',
        modelVersion: '2.1.1',
        node: { id: 'ASSET-A', label: '一号厂房', entityType: 'CollateralAsset', properties: { appraised_value_fen: 6000000000 } },
        properties: [{ key: 'appraised_value_fen', label: '评估净值', type: 'money_fen' }],
      }
      state.objectEdit.propertyKey = 'appraised_value_fen'
      state.objectEdit.amount = '-25'

      assert.equal(state.objectEdit.next, 4500000000)
      assert.deepEqual(state.edit.value, {
        as_of: '2026-12-24T00:00:00Z',
        seedIds: ['ASSET-A'],
        shock: {
          entityId: 'ASSET-A',
          property: 'appraised_value_fen',
          expectedValue: 6000000000,
          deltaPctBps: -2500,
        },
      })

      // Negative guard: -120% drop must be rejected with clear validation message.
      state.objectEdit.amount = '-120'
      assert.equal(state.objectEdit.next, undefined)
      assert.match(state.objectEdit.validation, /降幅不能超过 100%/)
      assert.equal(state.edit.value, null)

      // Negative guard: editing the exact same backing contract as both objectId and relationKey is blocked.
      state.objectId.value = 'G-CONTRACT-1'
      state.propertyData.value = {
        as_of: '2026-12-24T00:00:00Z',
        modelVersion: '2.1.1',
        node: { id: 'G-CONTRACT-1', label: '担保合同1', entityType: 'GuaranteeContract', properties: { amount_fen: 1000000000 } },
        properties: [{ key: 'amount_fen', label: '担保额', type: 'money_fen' }],
      }
      state.objectEdit.propertyKey = 'amount_fen'
      state.objectEdit.amount = '-10'
      state.addRelation.value = true
      state.anchor.value = 'ORG-A'
      state.relationData.value = {
        as_of: '2026-12-24T00:00:00Z',
        modelVersion: '2.1.1',
        node: { id: 'ORG-A', label: '甲企业', entityType: 'Organization', properties: {} },
        properties: [],
        graph: {
          nodes: [
            { id: 'ORG-A', label: '甲企业', entityType: 'Organization' },
            { id: 'ORG-B', label: '乙企业', entityType: 'Organization' },
          ],
          edges: [
            {
              id: 'folded-ab',
              from: 'ORG-A',
              to: 'ORG-B',
              relationType: 'external_guarantee',
              label: '对外担保',
              backingSources: [{ contractId: 'G-CONTRACT-1', sourceRelationId: 'r1', targetRelationId: 'r2' }],
            },
          ],
        },
      }
      state.relationKey.value = 'contract:G-CONTRACT-1'
      state.relationMode.value = 'exclude'
      assert.equal(state.duplicateContract.value, true)
      assert.equal(state.edit.value, null)
    })
    scope.stop()
  })
})

describe('instance graph visibleRelations join & type-scope guard (T09 / INV-01)', () => {
  it('joins relations only on verified (id, entity_type_key, instance_id) and strips unallowed or ambiguous nodes', () => {
    const rows: InstanceGraphNode[] = [
      { id: 'n-a', type: 'inst', label: '甲企业', instance_id: 'ORG-A', entity_type_key: 'Organization' },
      { id: 'n-dup', type: 'inst', label: '冲突节点', instance_id: 'DUP-1', entity_type_key: 'Organization' },
    ]
    const graph: InstanceGraphContract = {
      nodes: [
        { id: 'n-a', type: 'inst', label: '甲企业', instance_id: 'ORG-A', entity_type_key: 'Organization' },
        { id: 'n-b', type: 'inst', label: '乙企业', instance_id: 'ORG-B', entity_type_key: 'Organization' },
        { id: 'n-secret', type: 'inst', label: '受限对象', instance_id: 'SEC-1', entity_type_key: 'RestrictedSecret' },
        { id: 'n-dup', type: 'inst', label: '冲突节点1', instance_id: 'DUP-1', entity_type_key: 'Organization' },
        { id: 'n-dup', type: 'inst', label: '冲突节点2', instance_id: 'DUP-2', entity_type_key: 'Organization' },
      ],
      links: [
        { source: 'n-a', target: 'n-b', kind: 'relation', label: '提供担保' },
        { source: 'n-a', target: 'n-secret', kind: 'relation', label: '隐藏关联' },
        { source: 'n-a', target: 'n-dup', kind: 'relation', label: '歧义关联' },
      ],
    }

    const joined = withVisibleRelations(rows, graph, new Set(['Organization']))
    assert.deepEqual(joined[0]?.relations, [
      {
        direction: 'outgoing',
        name: '提供担保',
        target: '乙企业',
        targetId: 'ORG-B',
        targetType: 'Organization',
      },
    ])
    assert.equal(joined[1]?.relations, undefined)
  })
})
