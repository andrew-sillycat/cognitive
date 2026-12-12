import { cognitiveFetch } from './cognitiveFetch'

export interface Definition {
  key: string
  label: string
  description: string
}

export interface DesignProperty extends Definition {
  type: string
  source_column?: string
  struct_ref?: string
  required: boolean
}

export type StructField = Omit<DesignProperty, 'label' | 'source_column'>

export interface DesignStruct extends Definition {
  fields: StructField[]
  builtin: boolean
  references: string[]
  changed: boolean
}

export interface DesignEntity extends Definition {
  primary_keys: string[]
  primary_display?: string
  data_source?: string
  properties: DesignProperty[]
  changed: boolean
}

export interface DesignRelation extends Definition {
  source: string
  target: string
  cardinality: string
  changed: boolean
  readonly: boolean
}

export interface OntologyDraft {
  object_wizard?: boolean
  sample_model?: boolean
  domain: string
  version: string
  base: string
  revision: number
  can_write: boolean
  dirty: boolean
  entities: DesignEntity[]
  relations: DesignRelation[]
  structs: DesignStruct[]
  removed_structs: string[]
  removed_entities: string[]
  removed_relations: string[]
}

export type Kind = 'entity' | 'property' | 'relation' | 'struct'
export type Edit = {
  action: 'create' | 'update' | 'delete'
  kind: Kind
  key: string
  owner?: string
  label?: string
  description?: string
  primary_key?: string
  primary_type?: string
  primary_display?: string
  data_source?: string
  properties?: DesignProperty[]
  type?: string
  struct_ref?: string
  fields?: StructField[]
  required?: boolean
  source?: string
  target?: string
  cardinality?: string
}
export type Command = Edit | { action: 'reset' }

const root = '/api/cognitive/ontology-design'

export class DesignError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

async function request(path = '', init?: RequestInit) {
  const reply = await cognitiveFetch(root + path, { ...init, cache: 'no-store' })
  if (!reply.ok) {
    const error = await reply.json().catch(() => null)
    throw new DesignError(reply.status, error?.message || '本体服务暂时不可用，请稍后重试。')
  }
  return reply
}

async function readDraft(path = '', init?: RequestInit): Promise<OntologyDraft> {
  const doc = await (await request(path, init)).json()
  // A running pre-Struct server can still edit objects and links. New servers
  // always return the built-ins, even when the model has no custom structs.
  if (doc && doc.structs === undefined && doc.removed_structs === undefined) {
    doc.structs = []
    doc.removed_structs = []
  }
  if (!doc?.base || !Array.isArray(doc.entities) || !Array.isArray(doc.relations) || !Array.isArray(doc.structs)) {
    throw new Error('未收到本体草稿，请检查服务端版本。')
  }
  return doc
}

export function getOntologyDraft() {
  return readDraft()
}

export function saveOntologyDraft({ base, revision }: OntologyDraft, edit: Command) {
  let path = '/reset'
  let method = 'POST'
  if (edit.action !== 'reset') {
    path = edit.kind === 'entity' ? '/entities' : edit.kind === 'relation' ? '/relations' : edit.kind === 'struct' ? '/structs'
      : '/entities/' + encodeURIComponent(edit.owner!) + '/properties'
    if (edit.action !== 'create') {
      method = edit.action === 'update' ? 'PATCH' : 'DELETE'
      path += '/' + encodeURIComponent(edit.key)
    }
  }
  return readDraft(path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...edit, base, revision })
  })
}

export async function downloadOntologyDraft({ base, revision }: OntologyDraft) {
  const reply = await request('/export?' + new URLSearchParams({ base, revision: String(revision) }))
  if (!reply.headers.get('Content-Type')?.includes('yaml')) throw new Error('未收到 YAML 本体文件。')
  const link = document.createElement('a')
  link.href = URL.createObjectURL(await reply.blob())
  link.download = 'ontology.yaml'
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
