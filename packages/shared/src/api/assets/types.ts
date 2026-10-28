/**
 * Assets API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

/**
 * CopyFlowPayload
 */
export interface CopyFlowPayload {
  srcRuntime?: string
  srcLevel?: string
  srcOwner?: string
  srcAccountId?: string
  dstRuntime?: string
  dstLevel?: string
  dstOwner?: string
  dstAccountId?: string
}

/**
 * DECanvasCard
 */
export interface DECanvasCard {
  id?: string
  name?: string
  status?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  alias?: string
  version?: string
  category?: string
  description?: string
  location?: string
  avatar?: string
  included?: string
  readme?: string
}

/**
 * DEDocumentSplitPreviewPayload
 */
export interface DEDocumentSplitPreviewPayload {
  id?: string
  knowledge?: string
}

/**
 * DEEmployeeDTO
 */
export interface DEEmployeeDTO {
  id?: string
  name?: string
  humanName?: string
  human?: string
  company?: string
  department?: string
  position?: string
  positionName?: string
  avatar?: string
  status?: string
  prompt?: string
  humanPrompt?: string
  operator?: string
  industries?: string[]
  industriesName?: string[]
  occupation?: string
  occupationName?: string
  workspace?: string
  description?: string
  options?: JsonNode
  defaultProcess?: JsonNode
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  version?: string
  referenceId?: string
  visible?: boolean
}

/**
 * DEEngMessage
 */
export interface DEEngMessage {
  id?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  group?: string
  topic?: string
  async?: boolean
  source?: string
  target?: string
  params?: Record<string, object>
  segments?: Record<string, object>[]
  sinks?: Record<string, object>
}

/**
 * DEFile
 */
export interface DEFile {
  id?: string
  filename: string
  originalFilename: string
  contentType: string
  fileSize: number
  storagePath: string
  md5Hash?: string
  description?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * DEHumanDTO
 */
export interface DEHumanDTO {
  id?: string
  name?: string
  type?: string
  level?: string
  owner?: string
  origin?: string
  avatar?: string
  prompt?: string
  catalog?: string
  status?: string
  options?: JsonNode
  industries?: string[]
  industriesName?: string[]
  occupation?: string
  occupationName?: string
  version?: string
  defaultProcess?: JsonNode
  description?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  publishedAt?: string
  publishedBy?: string
  referenceId?: string
  position?: string
  positionName?: string
  visible?: boolean
  gray?: boolean
}

/**
 * DEKWDSegment
 */
export interface DEKWDSegment {
  id?: string
  knowledge?: string
  docs?: string
  type?: string
  content?: string
  number?: number
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  offset?: number
}

/**
 * DEKWDocument
 */
export interface DEKWDocument {
  id?: string
  knowledge?: string
  filename?: string
  location?: string
  directory?: string
  contentType?: string
  type?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  md5?: string
  separators?: string
  chunkSize?: number
  chunkOverlap?: number
  removeExtraSpaces?: boolean
  removeUrlsEmails?: boolean
  desc?: string
}

/**
 * DEKWRelation
 */
export interface DEKWRelation {
  id?: string
  knowledge?: string
  user?: string
  level?: string
  career?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  used?: boolean
}

/**
 * DEKnowledge
 */
export interface DEKnowledge {
  id?: string
  name?: string
  industry?: string
  occupation?: string
  position?: string
  organization?: string
  department?: string
  status?: string
  avatar?: string
  imports?: string
  separators?: string
  chunkSize?: number
  chunkOverlap?: number
  removeExtraSpaces?: boolean
  removeUrlsEmails?: boolean
  embeddings?: string
  ragId?: string
  desc?: string
  options?: string
  version?: string
  publishedAt?: string
  publishedBy?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  retrieve?: JsonNode
  used?: number
  level?: string
  career?: string
  owner?: string
}

/**
 * DEKnowledgeSimilarPayload
 */
export interface DEKnowledgeSimilarPayload {
  knowledge?: string
  keywords?: string
  document?: string
  query?: string
  k?: number
}

/**
 * DEMCPServer
 */
export interface DEMCPServer {
  id?: string
  name?: string
  status?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  alias?: string
  category?: string
  version?: string
  description?: string
  runConfig?: string
  transportType?: string
  packageUrl?: string
  sseUrl?: string
  defaulted?: boolean
  avatarUrl?: string
  readmeUrl?: string
  includedTools?: string
  toolsUi?: string
  deleted?: boolean
}

/**
 * DEMCPServerReply
 */
export interface DEMCPServerReply {
  id?: string
  name?: string
  status?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  alias?: string
  category?: string
  version?: string
  description?: string
  runConfig?: string
  transportType?: string
  packageUrl?: string
  sseUrl?: string
  defaulted?: boolean
  avatarUrl?: string
  readmeUrl?: string
  includedTools?: string
  toolsUi?: string
  deleted?: boolean
  tools?: JsonNode
  createdByName?: string
  config?: JsonNode
  toolForms?: JsonNode
  inputSchema?: JsonNode
  toolsJson?: JsonNode
}

/**
 * DENodFlow
 */
export interface DENodFlow {
  id?: string
  name?: string
  level?: string
  owner?: string
  origin?: string
  options?: JsonNode
  description?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  referenceId?: string
  inputSchema?: string
  pathPostfix?: string
  avatar?: string
  route?: string
  tools?: Tool[]
  visible?: boolean
}

/**
 * DENodModule
 */
export interface DENodModule {
  id?: string
  logo?: string
  nodes?: string[]
  title?: string
  author?: string
  version?: string
  category?: string
  emailHash?: string
  identifier?: string[]
  description?: string
  vectors?: string
  packageJson?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * DESandbox
 */
export interface DESandbox {
  id?: string
  templateId?: string
  metadata?: string
  metadataKey?: string
  sandboxId?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * DESegmentQueryPayload
 */
export interface DESegmentQueryPayload {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  object?: DEKWDSegment
  keywords?: string
  pageNumber?: number
}

/**
 * DESkillMCPSchema
 */
export interface DESkillMCPSchema {
  id?: string
  name?: string
  description?: string
  parameters?: object
}

/**
 * DETiptapDocument
 */
export interface DETiptapDocument {
  id?: string
  title?: string
  content?: JsonNode
  docType?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  agentId?: string
  parentId?: string
  status?: number
}

/**
 * DETiptapDocumentDTO
 */
export interface DETiptapDocumentDTO {
  id?: string
  title?: string
  docType?: string
  children?: DETiptapDocumentDTO[]
}

/**
 * DETiptapDocumentListPayload
 */
export interface DETiptapDocumentListPayload {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  object?: DETiptapDocument
  docTypes?: string[]
  pageNumber?: number
}

/**
 * DETiptapDocumentSearchRequest
 */
export interface DETiptapDocumentSearchRequest {
  keyword?: string
  docId?: string
  docTypes?: string[]
}

/**
 * DETool
 */
export interface DETool {
  id?: string
  name?: string
  status?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  gray?: boolean
  type?: string
  avatar?: string
  plugin?: string
  account?: string
  industry?: string
  company?: string
  department?: string
  occupation?: string
  position?: string
  version?: string
  location?: string
  description?: string
  vectors?: string
  includedNodes?: string
  readmeUrl?: string
  category?: string
  createdByName?: string
}

/**
 * DEToolDTO
 */
export interface DEToolDTO {
  id?: string
  name?: string
  type?: string
  avatar?: string
  plugin?: string
  account?: string
  industry?: string
  company?: string
  department?: string
  occupation?: string
  position?: string
  version?: string
  description?: string
  location?: string
  vectors?: string
  status?: string
  gray?: boolean
  includedNodes?: string
  readmeUrl?: string
  category?: string
  createdAt?: string
  createdBy?: string
  createdByName?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * EmployeeResponse
 */
export interface EmployeeResponse {
  industry?: KwSource[]
  occupation?: KwSource
  position?: KwSource
  human?: KwSource
  employee?: KwSource
}

/**
 * JsonNode
 */
export type JsonNode = {}

/**
 * KwSource
 */
export interface KwSource {
  id?: string
  name?: string
  knowledges?: DEKnowledge[]
  nodFlows?: DENodFlow[]
  socketPath?: string
  prompt?: string
}

/**
 * Link
 */
export interface Link {
  href?: string
  templated?: boolean
}

/**
 * Operation
 */
export interface Operation {
  id?: string
  type?: string
}

/**
 * PaginationDEKWDSegment
 */
export interface PaginationDEKWDSegment {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEKWDSegment[]
  pageNumber?: number
}

/**
 * PaginationDEKWDocument
 */
export interface PaginationDEKWDocument {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEKWDocument[]
  pageNumber?: number
}

/**
 * PaginationDEKnowledge
 */
export interface PaginationDEKnowledge {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEKnowledge[]
  pageNumber?: number
}

/**
 * PaginationDEMCPServerReply
 */
export interface PaginationDEMCPServerReply {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEMCPServerReply[]
  pageNumber?: number
}

/**
 * PaginationDETiptapDocument
 */
export interface PaginationDETiptapDocument {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DETiptapDocument[]
  pageNumber?: number
}

/**
 * PaginationObject
 */
export interface PaginationObject {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: object[]
  pageNumber?: number
}

/**
 * PaginationRequest
 */
export interface PaginationRequest {
  deNodFlow?: DENodFlow
  owner?: string
  keywords?: string
  account?: string
  level?: string
  employee?: string
  view?: string
  status?: string
  visibility?: string
  nodes?: string[]
  offset?: number
  limit?: number
}

/**
 * ReplyBaseListString
 */
export interface ReplyBaseListString {
  code?: string
  message?: string
  data?: string[]
}

/**
 * ReplyDENodFlow
 */
export interface ReplyDENodFlow {
  code?: number
  message?: string
  data?: DENodFlow
}

/**
 * ReplyDENodModule
 */
export interface ReplyDENodModule {
  code?: number
  message?: string
  data?: DENodModule
}

/**
 * ReplyMapStringObject
 */
export interface ReplyMapStringObject {
  code?: number
  message?: string
  data?: Record<string, object>
}

/**
 * ReplyString
 */
export interface ReplyString {
  code?: number
  message?: string
  data?: string
}

/**
 * Sortable
 */
export interface Sortable {
  name?: string
  type?: 'ASC' | 'DESC'
}

/**
 * SplitPayload
 */
export interface SplitPayload {
  knowledge?: string
  documents?: string[]
  content?: boolean
}

/**
 * StreamingResponseBody
 */
export type StreamingResponseBody = {}

/**
 * SyncKnowledgePayload
 */
export interface SyncKnowledgePayload {
  operType?: string
  name?: string
  ragId?: string
}

/**
 * Tool
 */
export interface Tool {
  name?: string
  title?: string
  description?: string
  inputSchema?: JsonNode
}

/**
 * ToolAndFlowRequest
 */
export interface ToolAndFlowRequest {
  tool?: DETool
  nodFlow?: DENodFlow
  location?: string
}

/**
 * UKWDSplitSegments
 */
export interface UKWDSplitSegments {
  success?: Record<string, DEKWDSegment[]>
  failure?: Record<string, string>
}

/**
 * UserDTO
 */
export interface UserDTO {
  id?: string
  login?: string
}
