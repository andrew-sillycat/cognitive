// Read the pinned upstream files directly. No application, AI provider or database is started.
import { strict as assert } from 'node:assert'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { pathToFileURL } from 'node:url'

const file = name => resolve(process.argv[2], name)
const source = name => import(pathToFileURL(file(name)).href)

const identity = await source('bkn-studio/src/modules/knowledge-network/lib/object-type-instance-identity.ts')
const keys = ['firm', 'request']
const a = { firm: 'office::north', request: '42' }
const b = { firm: 'office', request: 'north::42' }
assert.equal(identity.buildInstanceIdentityFromSampleRow({firm: 'office'}, keys), null)
assert.notDeepEqual(identity.buildInstanceIdentityFromSampleRow(a, keys), identity.buildInstanceIdentityFromSampleRow(b, keys))
assert.equal(identity.buildSampleRowKey(a, keys, 0), identity.buildSampleRowKey(b, keys, 1))
console.log('BKN Studio: distinct composite identities can share a display key, missing key refused')

const { involvesRun } = await source('nocobase/packages/plugins/app-plugin-agents/server/core/runs/access.ts')
const run = { actorUserId: 'requester', ownerUserId: 'reviewer' }
assert.deepEqual(['requester', 'reviewer', 'other'].map(user => involvesRun(run, user)), [true, true, false])
console.log('NocoBase: participant predicate only, no permission service invoked')

function policy(skill) {
  return readFileSync(file('NocoCRM/ai/skills/' + skill + '/SKILL.md'), 'utf8').split('\n')
    .filter(line => /^- (Discount:|Payment terms:|Contract terms:|Delivery commitments:|Standards the company adds)/.test(line))
}
const lines = policy('approval-review')
assert.equal(lines.length, 5)
assert.deepEqual(lines, policy('opportunity-follow-up'))
assert.match(lines[0], /10%/)
console.log('NocoCRM: two skills carry the same five standards including the default 10%')

const { runOutcomeError } = await source('flowwink/supabase/functions/_shared/execute/run-outcome.ts')
const { outcomeFromPendingOperation, toPersistableStaged } = await source('flowwink/src/lib/staged-action-outcome.ts')
assert.equal(runOutcomeError(true, 200, {status:'failed',result:{error:'refused by upstream'}}), 'refused by upstream')
assert.equal(runOutcomeError(true, 200, {status:'pending_approval'}), null)
for (const [row, expected] of [
  [null, 'expired'], [{status: 'approved'}, 'approved'], [{status: 'executed'}, 'executed'],
  [{status: 'executed', execution_result: {error: 'no delivery receipt'}}, 'failed'],
]) assert.equal(outcomeFromPendingOperation(row).resolution, expected)
assert.deepEqual(toPersistableStaged([{operation_id: 'A', resolution:'executed', result_note:'sent'}]), [{operation_id:'A'}])
console.log('FlowWink: approved, executed and failed differ. Chat omits the stale outcome')
