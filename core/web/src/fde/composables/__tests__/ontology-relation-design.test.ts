import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import { shallowRef } from 'vue'
import type { RouteLocationNormalizedLoaded } from 'vue-router'

import type { DesignRelation } from '../../api/ontologyDesign.api'
import {
  definitionCategory,
  ontologyRoutes,
  ontologySection,
  type DefinitionCounts,
  type ResourceCounts,
  syncOntologyDraftCounts,
} from '../ontologyNavigation'
import {
  cardinalityCode,
  cardinalityDescription,
  confirmationMode,
  nextHops,
  relationSource,
  relationStatus,
  suggestLinkAPI,
  supportsCardinality,
} from '../relationDesign'
import { emptySolutionDirectory, solutionRoutes } from '../solutionNavigation'
import { compatibleInterfaceProperty } from '../typeCompatibility'

describe('ontology type compatibility & relation metamodel rules (INV-01 / INV-04)', () => {
  it('matches canonical scalar aliases while keeping money_fen, rate_bps, and struct_ref distinct', () => {
    assert.equal(
      compatibleInterfaceProperty({ key: 'a', label: 'A', type: 'long' }, { key: 'a', label: 'A', type: 'int64' }),
      true,
    )
    assert.equal(
      compatibleInterfaceProperty({ key: 'a', label: 'A', type: 'datetime' }, { key: 'a', label: 'A', type: 'timestamp' }),
      true,
    )
    assert.equal(
      compatibleInterfaceProperty({ key: 'amt', label: '金额', type: 'money_fen' }, { key: 'amt', label: '比率', type: 'rate_bps' }),
      false,
    )
    assert.equal(
      compatibleInterfaceProperty(
        { key: 'cap', label: '资本', type: 'struct', struct_ref: 'Money' },
        { key: 'cap', label: '资本', type: 'struct', struct_ref: 'Lease' },
      ),
      false,
    )
    assert.equal(
      compatibleInterfaceProperty(
        { key: 'cap', label: '资本', type: 'string', struct_ref: 'Money' },
        { key: 'cap', label: '资本', type: 'string' },
      ),
      false,
    )
  })

  it('validates direct vs backing-object link cardinality, human-only adjudication, and multi-hop traversal', () => {
    assert.equal(cardinalityCode('many_to_many'), 'M:N')
    assert.match(cardinalityDescription('one_to_many', '企业', '企业'), /起点对象.*终点对象/)
    assert.equal(suggestLinkAPI('对外担保', 'external_guarantee', false), 'externalGuarantee')
    assert.equal(suggestLinkAPI('对外担保', 'external_guarantee', true), 'externalGuaranteeReverse')

    assert.equal(supportsCardinality('backing_object', 'M:N'), true)
    assert.equal(supportsCardinality('backing_object', '1:N'), false)
    assert.equal(supportsCardinality('foreign_key', '1:N'), true)
    assert.equal(supportsCardinality('foreign_key', 'M:N'), false)

    const guarantee: DesignRelation = {
      key: 'external_guarantee',
      label: '对外担保',
      forward_label: '提供担保',
      reverse_label: '获其担保',
      direction: 'directed',
      cardinality: 'M:N',
      source: 'Organization',
      target: 'Organization',
      source_types: ['Organization', 'NaturalPerson'],
      target_types: ['Organization'],
      discovery: 'explicit_human_only',
      mapping: { mode: 'backing_object', backing_entity: 'GuaranteeContract' },
    }
    const pledge: DesignRelation = {
      key: 'facility_mitigation',
      label: '押品增信',
      forward_label: '担保授信',
      reverse_label: '关联押品',
      direction: 'directed',
      cardinality: '1:N',
      source: 'CollateralAsset',
      target: 'CreditFacility',
      source_types: ['CollateralAsset'],
      target_types: ['CreditFacility'],
      changed: true,
    }
    const loan: DesignRelation = {
      key: 'credit_obligation',
      label: '融资债务',
      forward_label: '申请融资',
      reverse_label: '借款主体',
      direction: 'directed',
      cardinality: '1:N',
      source: 'Organization',
      target: 'CreditFacility',
      source_types: ['Organization'],
      target_types: ['CreditFacility'],
    }

    assert.equal(relationSource(guarantee), 'backing_object')
    assert.equal(confirmationMode(guarantee), 'human_only')
    assert.equal(relationStatus(guarantee), '生效版本')
    assert.equal(relationStatus(pledge), '草稿')
    assert.equal(relationStatus({ ...pledge, forward_label: '' }), '待补定义')

    const hops = nextHops(guarantee, false, [guarantee, pledge, loan])
    assert.equal(hops.some(h => h.link.key === 'credit_obligation' && !h.reverse), true)
    assert.equal(hops.some(h => h.link.key === 'facility_mitigation'), false)
  })
})

describe('Solution Designer & Ontology Management left-rail directory isolation', () => {
  it('keeps Solution Designer routes decoupled from Ontology Management routes', () => {
    for (const routeName of solutionRoutes) {
      assert.equal(ontologyRoutes.includes(routeName), false, `${routeName} must not leak back into ontologyRoutes`)
    }
    const dir = emptySolutionDirectory()
    assert.equal(dir.loaded, false)
    assert.deepEqual(dir.solutions, [])
  })

  it('synchronizes ontology draft counts and resolves active section keys deterministically', () => {
    const defCounts = shallowRef<DefinitionCounts | undefined>(undefined)
    const resCounts: ResourceCounts = {}

    syncOntologyDraftCounts(undefined, defCounts, resCounts)
    assert.equal(defCounts.value, undefined)

    syncOntologyDraftCounts(
      {
        entities: [{ properties: [1, 2, 3] }, { properties: [4, 5] }],
        relations: [1, 2, 3, 4],
        structs: [1, 2],
        interfaces: [{ shared_properties: [1, 2] }, { shared_properties: [3] }],
        actions: [1, 2, 3],
        journeys: [1],
        blueprints: [1, 2],
        log_object_types: [1],
      },
      defCounts,
      resCounts,
    )
    assert.deepEqual(defCounts.value, { entity: 2, relation: 4, struct: 2 })
    assert.equal(resCounts.properties, 5)
    assert.equal(resCounts.versions, 1)
    assert.equal(resCounts.interfaces, 2)
    assert.equal(resCounts.shared, 3)
    assert.equal(resCounts.actions, 3)
    assert.equal(resCounts.journeys, 1)
    assert.equal(resCounts.blueprints, 2)

    assert.equal(definitionCategory({ copilotRelation: 'external_guarantee' }), 'relation')
    assert.equal(
      ontologySection({ name: 'CognitiveBusinessMap', query: { page: 'actions' } } as unknown as RouteLocationNormalizedLoaded),
      'actions',
    )
    assert.equal(
      ontologySection({ name: 'CognitiveOntologySkills', query: {} } as unknown as RouteLocationNormalizedLoaded),
      'skills',
    )
  })
})
