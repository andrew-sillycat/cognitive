/**
 * Agent Hub API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

/**
 * AgentCreateRequest
 */
export interface AgentCreateRequest {
  /** Unique user identifier */
  user_id: string
  /** Union type for null */
  user_name?: string | unknown
  /** Union type for null */
  node_id?: number | unknown
  /** Union type for null */
  environment?: Record<string, string> | unknown
  /** Union type for null */
  config?: object | unknown
  /** Union type for null */
  volumes?: object | unknown
}

/**
 * AgentListResponse
 */
export interface AgentListResponse {
  items: AgentResponse[]
  total: number
  limit: number
  offset: number
}

/**
 * AgentLogsResponse
 */
export interface AgentLogsResponse {
  user_id: string
  logs: string
  retrieved_at: string
}

/**
 * AgentMetricsResponse
 */
export interface AgentMetricsResponse {
  user_id: string
  cpu_percent: number
  memory_usage_mb: number
  memory_percent: number
  /** Union type for null */
  disk_usage_mb: number | unknown
  network_rx_mb: number
  network_tx_mb: number
  collected_at: string
}

/**
 * AgentResponse
 */
export interface AgentResponse {
  id: number
  user_id: string
  /** Union type for null */
  user_name: string | unknown
  container_id: string
  container_name: string
  status: AgentStatusOutput
  host_port: number
  container_port: number
  data_path: string
  route_path: string
  /** Union type for null */
  node_id?: number | unknown
  /** Union type for null */
  node_host?: string | unknown
  created_at: string
  /** Union type for null */
  updated_at: string | unknown
  health_status: string
  restart_count: number
}

/**
 * AgentStatusInput
 */
export type AgentStatusInput =
  | 'creating'
  | 'running'
  | 'stopped'
  | 'failed'
  | 'deleted'
  | 'rebuilding'

/**
 * AgentStatusOutput
 */
export type AgentStatusOutput = 'creating' | 'running' | 'stopped' | 'failed' | 'deleted'

/**
 * AgentStatusResponse
 */
export interface AgentStatusResponse {
  user_id: string
  /** Union type for null */
  user_name: string | unknown
  status: AgentStatusOutput
  container_id: string
  health_status: string
  /** Union type for null */
  last_health_check: string | unknown
  /** Union type for null */
  uptime_seconds: number | unknown
}

/**
 * AlertRuleCreate
 */
export interface AlertRuleCreate {
  name: string
  description: string
  /** Type of metric to monitor (cpu, memory, etc.) */
  metric_type: string
  threshold_value: number
  /** Operator for comparison (>, <, =, etc.) */
  comparison_operator: string
  /** Duration before triggering alert */
  duration_seconds: number
}

/**
 * AlertRuleResponse
 */
export interface AlertRuleResponse {
  id: number
  name: string
  description: string
  metric_type: string
  threshold_value: number
  comparison_operator: string
  duration_seconds: number
  is_active: boolean
  created_at: string
  /** Union type for null */
  updated_at: string | unknown
}

/**
 * FlowEngineActionResponse
 */
export interface FlowEngineActionResponse {
  status: string
}

/**
 * FlowEngineApplication
 */
export interface FlowEngineApplication {
  id: string
  name: string
  links: FlowEngineLinks
}

/**
 * FlowEngineDetailResponse
 */
export interface FlowEngineDetailResponse {
  id: string
  name: string
  safeName: string
  url: string
  createdAt: string
  updatedAt: string
  links: FlowEngineLinks
  /** Union type for null */
  hostname?: string | unknown
  application: FlowEngineApplication
  team: FlowEngineTeam
  projectType: FlowEngineProjectType
  settings: FlowEngineSettings
  template: FlowEngineTemplate
  stack: FlowEngineStack
  meta: FlowEngineMeta
}

/**
 * FlowEngineEnv
 */
export interface FlowEngineEnv {
  name: string
  value: string
  /** Union type for null */
  platform?: boolean | unknown
  /** Union type for null */
  deprecated?: boolean | unknown
}

/**
 * FlowEngineHeader
 */
export interface FlowEngineHeader {
  title: string
  /** Union type for null */
  url?: string | unknown
}

/**
 * FlowEngineInstance
 */
export interface FlowEngineInstance {
  id: string
  name: string
  /** Union type for null */
  url?: string | unknown
  createdAt: string
  updatedAt: string
  links: FlowEngineLinks
}

/**
 * FlowEngineLinks
 */
export interface FlowEngineLinks {
  self: string
}

/**
 * FlowEngineListResponse
 */
export interface FlowEngineListResponse {
  count: number
  instances: FlowEngineInstance[]
}

/**
 * FlowEngineMeta
 */
export interface FlowEngineMeta {
  id: string
  state: string
  /** Union type for null */
  lastStartTime?: number | unknown
  /** Union type for null */
  versions?: FlowEngineVersions | unknown
  /** Union type for null */
  isDeploying?: boolean | unknown
}

/**
 * FlowEnginePalette
 */
export interface FlowEnginePalette {
  modules: FlowEnginePaletteModule[]
}

/**
 * FlowEnginePaletteModule
 */
export type FlowEnginePaletteModule = {}

/**
 * FlowEngineProjectType
 */
export interface FlowEngineProjectType {
  id: string
  name: string
}

/**
 * FlowEngineSettings
 */
export interface FlowEngineSettings {
  header: FlowEngineHeader
  env: FlowEngineEnv[]
  palette: FlowEnginePalette
}

/**
 * FlowEngineStack
 */
export interface FlowEngineStack {
  id: string
  name: string
  label: string
  properties: FlowEngineStackProperties
  /** Union type for null */
  replacedBy?: string | unknown
  links: FlowEngineLinks
}

/**
 * FlowEngineStackProperties
 */
export interface FlowEngineStackProperties {
  /** Union type for null */
  cpu?: string | unknown
  /** Union type for null */
  memory?: string | unknown
  /** Union type for null */
  container?: string | unknown
}

/**
 * FlowEngineTeam
 */
export interface FlowEngineTeam {
  id: string
  name: string
  slug: string
  suspended: boolean
  links: FlowEngineLinks
}

/**
 * FlowEngineTemplate
 */
export interface FlowEngineTemplate {
  id: string
  name: string
  links: FlowEngineLinks
  /** Union type for null */
  settings?: object | unknown
  /** Union type for null */
  policy?: object | unknown
}

/**
 * FlowEngineVersions
 */
export interface FlowEngineVersions {
  /** Union type for null */
  node?: string | unknown
  /** Union type for null */
  launcher?: string | unknown
  /** Union type for null */
  'node-red'?: string | unknown
}

/**
 * HTTPValidationError
 */
export interface HTTPValidationError {
  detail?: ValidationError[]
}

/**
 * HealthCheckResponse
 */
export interface HealthCheckResponse {
  status: string
  database: boolean
  docker: boolean
  nginx: boolean
  redis: boolean
  timestamp: string
}

/**
 * Schema for creating a new node.
 */
export interface NodeCreate {
  /** Unique node name */
  name: string
  /** Node IP address or hostname */
  host: string
  /** Docker daemon port */
  docker_port?: number
  /** Enable TLS for Docker connection */
  docker_tls_enabled?: boolean
  /** Maximum number of agents */
  capacity?: number
  /** Union type for null */
  description?: string | unknown
  /** Union type for null */
  tls_ca_cert?: string | unknown
  /** Union type for null */
  tls_cert?: string | unknown
  /** Union type for null */
  tls_key?: string | unknown
}

/**
 * Schema for node health check response.
 */
export interface NodeHealthCheck {
  node_id: number
  node_name: string
  is_healthy: boolean
  docker_reachable: boolean
  /** Union type for null */
  docker_version: string | unknown
  current_load: number
  capacity: number
  last_check: string
  /** Union type for null */
  error_message?: string | unknown
}

/**
 * Schema for node list response.
 */
export interface NodeListResponse {
  nodes: NodeResponse[]
  total: number
  page?: number
  page_size?: number
}

/**
 * Schema for node response.
 */
export interface NodeResponse {
  /** Unique node name */
  name: string
  /** Node IP address or hostname */
  host: string
  /** Docker daemon port */
  docker_port?: number
  /** Enable TLS for Docker connection */
  docker_tls_enabled?: boolean
  /** Maximum number of agents */
  capacity?: number
  /** Union type for null */
  description?: string | unknown
  id: number
  status: string
  current_load: number
  health_status: string
  /** Union type for null */
  last_health_check: string | unknown
  created_at: string
  updated_at: string
  load_percentage: number
  is_available: boolean
  docker_url: string
}

/**
 * Schema for node statistics.
 */
export interface NodeStatsResponse {
  node_id: number
  node_name: string
  total_agents: number
  running_agents: number
  stopped_agents: number
  failed_agents: number
  /** Union type for null */
  cpu_usage?: number | unknown
  /** Union type for null */
  memory_usage?: number | unknown
  /** Union type for null */
  disk_usage?: number | unknown
}

/**
 * Node status enumeration.
 */
export type NodeStatus = 'active' | 'inactive' | 'maintenance'

/**
 * Schema for updating a node.
 */
export interface NodeUpdate {
  /** Union type for null */
  name?: string | unknown
  /** Union type for null */
  host?: string | unknown
  /** Union type for null */
  docker_port?: number | unknown
  /** Union type for null */
  docker_tls_enabled?: boolean | unknown
  /** Union type for null */
  capacity?: number | unknown
  /** Union type for null */
  status?: NodeStatus | unknown
  /** Union type for null */
  description?: string | unknown
  /** Union type for null */
  tls_ca_cert?: string | unknown
  /** Union type for null */
  tls_cert?: string | unknown
  /** Union type for null */
  tls_key?: string | unknown
}

/**
 * ValidationError
 */
export interface ValidationError {
  loc: string | number[]
  msg: string
  type: string
}
