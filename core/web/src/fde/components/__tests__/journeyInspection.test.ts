import assert from 'node:assert/strict'
import { it } from 'node:test'
import { inspectJourney } from '../journeyInspection'
import type { JourneyDetail } from '../../api/dshAgent.api'

it('only shows the current case and permits submission of a fresh, unsent candidate', () => {
  const instance = { id: 'one', revision: 3, status: 'active' }
  const data = {
    instance, can_activate: true,
    activations: [{ id: 'a1', package: { instance }, result: { action_proposals: [{}] } }],
  } as JourneyDetail
  assert.equal(inspectJourney('one', data).candidate, 'a1')
  assert.throws(() => inspectJourney('two', data))
  assert.throws(() => inspectJourney('two', { ...data, instance: { ...data.instance, id: 'two' } }))
  assert.equal(inspectJourney('one', { ...data, can_activate: false }).candidate, undefined)
  assert.equal(inspectJourney('one', { ...data, instance: { ...data.instance, revision: 4 } }).candidate, undefined)
  data.activations![0].proposal_id = 'p1'
  assert.equal(inspectJourney('one', data).candidate, undefined)
})
