/**
 * Onboarding API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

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
  themeMetadata?: string
  secretary?: number
  catalog?: string
  organizations?: string[]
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
 * DEOnboarding
 */
export interface DEOnboarding {
  id?: string
  human?: string
  position?: string
  owner?: string
  employee?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * JsonNode
 */
export type JsonNode = {}

/**
 * Link
 */
export interface Link {
  href?: string
  templated?: boolean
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
 * ResponseBodyEmitter
 */
export interface ResponseBodyEmitter {
  timeout?: number
}

/**
 * UserDTO
 */
export interface UserDTO {
  id?: string
  login?: string
}
