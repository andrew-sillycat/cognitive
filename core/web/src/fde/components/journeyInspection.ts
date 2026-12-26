import type { JourneyDetail } from '../api/dshAgent.api'

export function inspectJourney(id: string, data: JourneyDetail) {
  const { instance, activations, can_activate } = data
  const history = activations ?? []
  if (!id || instance.id !== id || history.some(a => a.package.instance.id !== id)) {
    throw new Error('案卷已切换，请刷新')
  }
  const latest = history.at(-1)
  const candidate = can_activate && instance.status === 'active' &&
    latest?.package.instance.revision === instance.revision &&
    !latest.proposal_id && latest.result?.action_proposals?.length === 1
  return { ...data, history, candidate: candidate ? latest.id : undefined }
}
