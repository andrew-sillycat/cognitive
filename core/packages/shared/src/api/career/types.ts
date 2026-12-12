/**
 * Career API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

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
 * DEHuman
 */
export interface DEHuman {
  id?: string
  name?: string
  type?: string
  level?: string
  owner?: string
  origin?: string
  avatar?: string
  screenshot?: string
  prompt?: string
  catalog?: string
  status?: string
  options?: JsonNode
  industries?: string[]
  industriesName?: string[]
  occupation?: string
  occupationName?: string
  version?: string
  position?: string
  positionName?: string
  defaultProcess?: JsonNode
  description?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  publishedAt?: string
  publishedBy?: string
  referenceId?: string
  themeMetadata?: string
  secretary?: number
  visible?: boolean
  gray?: boolean
}

/**
 * DEHumanKnowledge
 */
export interface DEHumanKnowledge {
  id?: string
  human?: string
  knowledge?: string
}

/**
 * DEIndustry
 */
export interface DEIndustry {
  id?: string
  name?: string
  status?: string
  avatar?: string
  catalog?: string
  prompt?: string
  version?: string
  description?: string
  owner?: string
  referenceId?: string
  publishedAt?: string
  publishedBy?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  visible?: boolean
  options?: JsonNode
  gray?: boolean
}

/**
 * DEKnowledgeDTO
 */
export interface DEKnowledgeDTO {
  id?: string
  name?: string
  industry?: string
  occupation?: string
  position?: string
  organization?: string
  department?: string
  avatar?: string
  imports?: string
  separators?: string
  chunkSize?: number
  chunkOverlap?: number
  removeExtraSpaces?: boolean
  removeUrlsEmails?: boolean
  embeddings?: string
  retrieve?: JsonNode
  desc?: string
  options?: string
  version?: string
  ragId?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  publishedAt?: string
  publishedBy?: string
  used?: number
  level?: string
  career?: string
}

/**
 * DENodFlowDTO
 */
export interface DENodFlowDTO {
  id?: string
  name?: string
  level?: string
  owner?: string
  origin?: string
  options?: JsonNode
  description?: string
  isVisible?: boolean
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  referenceId?: string
  pathPostfix?: string
  avatar?: string
  tools?: Tool[]
  visible?: boolean
}

/**
 * DEOccupation
 */
export interface DEOccupation {
  id?: string
  name?: string
  status?: string
  avatar?: string
  industry?: string
  catalog?: string
  prompt?: string
  version?: string
  description?: string
  owner?: string
  referenceId?: string
  publishedAt?: string
  publishedBy?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  visible?: boolean
  options?: JsonNode
  gray?: boolean
}

/**
 * DEPosition
 */
export interface DEPosition {
  id?: string
  name?: string
  status?: string
  avatar?: string
  industry?: string
  occupation?: string
  department?: string
  organization?: string
  prompt?: string
  version?: string
  description?: string
  owner?: string
  referenceId?: string
  publishedAt?: string
  publishedBy?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
  visible?: boolean
  options?: JsonNode
  gray?: boolean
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
  prompt?: string
  knowledges?: DEKnowledgeDTO[]
  nodFlows?: DENodFlowDTO[]
}

/**
 * Link
 */
export interface Link {
  href?: string
  templated?: boolean
}

/**
 * PaginationDEIndustry
 */
export interface PaginationDEIndustry {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEIndustry[]
  pageNumber?: number
}

/**
 * PaginationDEOccupation
 */
export interface PaginationDEOccupation {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEOccupation[]
  pageNumber?: number
}

/**
 * PaginationDEPosition
 */
export interface PaginationDEPosition {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DEPosition[]
  pageNumber?: number
}

/**
 * PaginationRequest
 */
export interface PaginationRequest {
  deHuman?: DEHuman
  industries?: string[]
  occupations?: string[]
  positions?: string[]
  visitors?: string[]
  employees?: string[]
  human?: string
  name?: string
  description?: string
  target?: string
  targetType?: string
  keywords?: string
  company?: string
  department?: string
  conv?: string
  level?: string
  owner?: string
  type?: string
  status?: string
  offset?: number
  limit?: number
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
 * Tool
 */
export interface Tool {
  name?: string
  title?: string
  description?: string
  inputSchema?: JsonNode
}

/**
 * UserDTO
 */
export interface UserDTO {
  id?: string
  login?: string
}
