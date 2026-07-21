import type {
  BackendResult,
  LogicDryRunRequestContract,
  LogicDryRunResponseContract,
  RuleAssetType,
  RuleShelfResponseContract
} from '../types'
import { requestJson, requestJsonWithBody } from './businessMap.api'

export function getRuleShelf(params: {
  type: RuleAssetType
  keyword?: string
  page: number
  page_size: number
}): Promise<BackendResult<RuleShelfResponseContract>> {
  const query = new URLSearchParams({
    type: params.type,
    page: String(params.page),
    page_size: String(params.page_size)
  })
  if (params.keyword?.trim()) query.set('keyword', params.keyword.trim())
  return requestJson<RuleShelfResponseContract>(`/api/cognitive/rule-shelf?${query.toString()}`)
}

export function runLogicDryRun(logicId: string, body: LogicDryRunRequestContract): Promise<BackendResult<LogicDryRunResponseContract>> {
  return requestJsonWithBody<LogicDryRunResponseContract>(`/api/cognitive/logic/${encodeURIComponent(logicId)}/dry-run`, body)
}
