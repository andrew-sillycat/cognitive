/**
 * System Management API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

/**
 * DECompany
 */
export interface DECompany {
  id?: string
  ownerId?: string
  contactName?: string
  contactPhone?: string
  contactPhoneHash?: string
  loginLimit?: boolean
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
 * DETenant
 */
export interface DETenant {
  id?: string
  name?: string
  status?: 'ENABLE' | 'DISABLED' | 'LOCKED' | 'DELETED'
  remark?: string
  createdAt?: string
  createdBy?: string
  updatedAt?: string
  updatedBy?: string
}

/**
 * DeDataDict
 */
export interface DeDataDict {
  id?: string
  code?: string
  data?: string
  createdAt?: string
}

/**
 * FutianAuthResponseDTO
 */
export interface FutianAuthResponseDTO {
  userId?: string
  account?: string
  userName?: string
  password?: string
  newUser?: boolean
}

/**
 * JsonNode
 */
export type JsonNode = {}

/**
 * KeycloakOrganizationDTO
 */
export interface KeycloakOrganizationDTO {
  id?: string
  name?: string
  alias?: string
  enabled?: boolean
  description?: string
  domains?: KeycloakOrganizationDomainDTO[]
}

/**
 * KeycloakOrganizationDomainDTO
 */
export interface KeycloakOrganizationDomainDTO {
  name?: string
  verified?: boolean
}

/**
 * Link
 */
export interface Link {
  href?: string
  templated?: boolean
}

/**
 * PaginationDECompany
 */
export interface PaginationDECompany {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DECompany[]
  pageNumber?: number
}

/**
 * PaginationDETenant
 */
export interface PaginationDETenant {
  offset?: number
  limit?: number
  orders?: Sortable[]
  countable?: boolean
  total?: number
  result?: DETenant[]
  pageNumber?: number
}

/**
 * PaginationRequest
 */
export interface PaginationRequest {
  username?: string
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
 * ResetPasswordRequestDTO
 */
export interface ResetPasswordRequestDTO {
  oldPassword: string
  newPassword: string
}

/**
 * Sortable
 */
export interface Sortable {
  name?: string
  type?: 'ASC' | 'DESC'
}

/**
 * UpdateUserProfilePayloadDTO
 */
export interface UpdateUserProfilePayloadDTO {
  firstName?: string
  avatar?: string
  dynamicInfoList?: string[]
}

/**
 * UserInfo
 */
export interface UserInfo {
  id?: string
  name?: string
  email?: string
  phone?: string
  tenant?: string
}

/**
 * UserProfileResponseDTO
 */
export interface UserProfileResponseDTO {
  firstName?: string
  avatar?: string
  dynamicInfoList?: string[]
  name?: string
  organization?: KeycloakOrganizationDTO[]
}
