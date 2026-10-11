import { cognitiveFetch } from './cognitiveFetch'

export type ResearchStatus = 'draft' | 'active' | 'completed' | 'archived'
export type ResearchFieldType = 'text' | 'single' | 'multiple' | 'rating'
export interface ResearchField { id: string; name: string; type: ResearchFieldType; options: string; required: boolean }
export interface ResearchRecord {
  id: string; title: string; description: string; subject: string; notes: string
  status: ResearchStatus; fields: ResearchField[]; created_at: string; updated_at: string
}

// Research is a project design asset; reuse the permission-checked cognition store.
export async function listResearch(workspace: string): Promise<ResearchRecord[]> {
  const res = await cognitiveFetch(`/api/workspace/${encodeURIComponent(workspace)}/cognition?target_kind=research`)
  if (!res.ok) throw new Error(`读取调研失败（${res.status}）`)
  const data = await res.json() as { cognitions?: Array<{ key: string; value: string }> }
  return (data.cognitions || []).filter(row => row.key === 'definition').map(row => {
    const item = JSON.parse(row.value) as Omit<ResearchRecord, 'status'> & { status?: string }
    // Compatibility: early drafts used "published" for a saved template; it is now a completed record.
    if (item.status === 'published') item.status = 'completed'
    if (!item.id || !item.title || !Array.isArray(item.fields) || !['draft', 'active', 'completed', 'archived'].includes(item.status || '')) throw new Error('调研记录格式不完整，请检查项目数据')
    return { ...item, status: item.status as ResearchStatus }
  }).sort((a, b) => b.updated_at.localeCompare(a.updated_at))
}

export async function saveResearch(workspace: string, record: ResearchRecord): Promise<void> {
  const res = await cognitiveFetch(`/api/workspace/${encodeURIComponent(workspace)}/cognition`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ target_kind: 'research', target_id: record.id, key: 'definition', value: JSON.stringify(record) })
  })
  if (!res.ok) throw new Error(`保存失败（${res.status}），当前编辑内容仍保留`)
}
