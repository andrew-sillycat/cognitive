/**
 * Agent Hub API 模块 - API 函数
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

import { useAxios } from '@vueuse/integrations/useAxios'
import { httpInstance } from '../../http/instance'
import type { ApiResult } from '../../http/types'

import type {
  AgentCreateRequest,
  AgentListResponse,
  AgentLogsResponse,
  AgentMetricsResponse,
  AgentResponse,
  AgentStatusInput,
  AgentStatusResponse,
  AlertRuleCreate,
  AlertRuleResponse,
  FlowEngineActionResponse,
  FlowEngineDetailResponse,
  FlowEngineListResponse,
  HealthCheckResponse,
  NodeCreate,
  NodeHealthCheck,
  NodeListResponse,
  NodeResponse,
  NodeStatsResponse,
  NodeUpdate
} from './types'

// ==================== agents ====================

/**
 * Create Agent
 *
 * @param data 请求体数据
 */
export const create_agent_agent_hub_api_v1_agents_create_post = async (
  data: AgentCreateRequest
): Promise<ApiResult<AgentResponse>> => {
  const { execute } = useAxios<AgentResponse>(
    `/agent-hub/api/v1/agents/create`,
    {
      method: 'POST',
      data
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get Agent Status
 *
 * @param user_id
 */
export const get_agent_status_agent_hub_api_v1_agents__user_id__status_get = async (
  user_id: string
): Promise<ApiResult<AgentStatusResponse>> => {
  const { execute } = useAxios<AgentStatusResponse>(
    `/agent-hub/api/v1/agents/${user_id}/status`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Start Agent
 *
 * @param user_id
 */
export const start_agent_agent_hub_api_v1_agents__user_id__start_post = async (
  user_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/agents/${user_id}/start`,
    {
      method: 'POST'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Stop Agent
 *
 * @param user_id
 */
export const stop_agent_agent_hub_api_v1_agents__user_id__stop_post = async (
  user_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/agents/${user_id}/stop`,
    {
      method: 'POST'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Restart Agent
 *
 * @param user_id
 */
export const restart_agent_agent_hub_api_v1_agents__user_id__restart_post = async (
  user_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/agents/${user_id}/restart`,
    {
      method: 'POST'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Delete Agent
 *
 * @param user_id
 */
export const delete_agent_agent_hub_api_v1_agents__user_id__delete = async (
  user_id: string
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/agents/${user_id}`,
    {
      method: 'DELETE'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * List Agents
 *
 * @param status (可选) Union type for null
 * @param limit (可选)
 * @param offset (可选)
 */
export const list_agents_agent_hub_api_v1_agents_list_get = async (params?: {
  status?: AgentStatusInput | unknown
  limit?: number
  offset?: number
}): Promise<ApiResult<AgentListResponse>> => {
  const { execute } = useAxios<AgentListResponse>(
    `/agent-hub/api/v1/agents/list`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get Agent Logs
 *
 * @param user_id
 * @param lines (可选)
 * @param since (可选) Union type for null
 */
export const get_agent_logs_agent_hub_api_v1_agents__user_id__logs_get = async (
  user_id: string,
  params?: { lines?: number; since?: number | unknown }
): Promise<ApiResult<AgentLogsResponse>> => {
  const { execute } = useAxios<AgentLogsResponse>(
    `/agent-hub/api/v1/agents/${user_id}/logs`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get Agent Metrics
 *
 * @param user_id
 */
export const get_agent_metrics_agent_hub_api_v1_agents__user_id__metrics_get = async (
  user_id: string
): Promise<ApiResult<AgentMetricsResponse>> => {
  const { execute } = useAxios<AgentMetricsResponse>(
    `/agent-hub/api/v1/agents/${user_id}/metrics`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== default ====================

/**
 * Root
 */
export const root__get = async (): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(`/`, httpInstance, { immediate: false })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== flow-engines ====================

/**
 * Query flow engine instances list by application ID.

If application_id is not provided, uses the default PROJECT_ID from configuration.
 *
 * @param application_id (可选) Application ID to query instances
 */
export const list_flow_engine_instances_agent_hub_api_v1_flow_engines_instances_get =
  async (params?: {
    application_id?: string | unknown
  }): Promise<ApiResult<FlowEngineListResponse>> => {
    const { execute } = useAxios<FlowEngineListResponse>(
      `/agent-hub/api/v1/flow-engines/instances`,
      {
        params
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Stop a flow engine instance.
 *
 * @param instance_id
 */
export const stop_flow_engine_instance_agent_hub_api_v1_flow_engines_instances__instance_id__stop_post =
  async (instance_id: string): Promise<ApiResult<FlowEngineActionResponse>> => {
    const { execute } = useAxios<FlowEngineActionResponse>(
      `/agent-hub/api/v1/flow-engines/instances/${instance_id}/stop`,
      {
        method: 'POST'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Start a flow engine instance.
 *
 * @param instance_id
 */
export const start_flow_engine_instance_agent_hub_api_v1_flow_engines_instances__instance_id__start_post =
  async (instance_id: string): Promise<ApiResult<FlowEngineActionResponse>> => {
    const { execute } = useAxios<FlowEngineActionResponse>(
      `/agent-hub/api/v1/flow-engines/instances/${instance_id}/start`,
      {
        method: 'POST'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Restart a flow engine instance.
 *
 * @param instance_id
 */
export const restart_flow_engine_instance_agent_hub_api_v1_flow_engines_instances__instance_id__restart_post =
  async (instance_id: string): Promise<ApiResult<FlowEngineActionResponse>> => {
    const { execute } = useAxios<FlowEngineActionResponse>(
      `/agent-hub/api/v1/flow-engines/instances/${instance_id}/restart`,
      {
        method: 'POST'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Suspend a flow engine instance.
 *
 * @param instance_id
 */
export const suspend_flow_engine_instance_agent_hub_api_v1_flow_engines_instances__instance_id__suspend_post =
  async (instance_id: string): Promise<ApiResult<FlowEngineActionResponse>> => {
    const { execute } = useAxios<FlowEngineActionResponse>(
      `/agent-hub/api/v1/flow-engines/instances/${instance_id}/suspend`,
      {
        method: 'POST'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Query flow engine instance details.

Returns detailed information including meta.state and meta.versions.
 *
 * @param instance_id 
 */
export const get_flow_engine_instance_detail_agent_hub_api_v1_flow_engines_instances__instance_id__get =
  async (instance_id: string): Promise<ApiResult<FlowEngineDetailResponse>> => {
    const { execute } = useAxios<FlowEngineDetailResponse>(
      `/agent-hub/api/v1/flow-engines/instances/${instance_id}`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

// ==================== health ====================

/**
 * Health Check
 */
export const health_check_agent_hub_api_v1_health__get = async (): Promise<
  ApiResult<HealthCheckResponse>
> => {
  const { execute } = useAxios<HealthCheckResponse>(`/agent-hub/api/v1/health/`, httpInstance, {
    immediate: false
  })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Liveness Check
 */
export const liveness_check_agent_hub_api_v1_health_liveness_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/agent-hub/api/v1/health/liveness`, httpInstance, {
    immediate: false
  })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Readiness Check
 */
export const readiness_check_agent_hub_api_v1_health_readiness_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/agent-hub/api/v1/health/readiness`, httpInstance, {
    immediate: false
  })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

// ==================== monitoring ====================

/**
 * Get Metrics Summary
 */
export const get_metrics_summary_agent_hub_api_v1_monitoring_metrics_summary_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/agent-hub/api/v1/monitoring/metrics/summary`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Get Metrics History
 *
 * @param user_id
 * @param hours (可选)
 */
export const get_metrics_history_agent_hub_api_v1_monitoring_metrics_history__user_id__get = async (
  user_id: string,
  params?: { hours?: number }
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/monitoring/metrics/history/${user_id}`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Create Alert Rule
 *
 * @param data 请求体数据
 */
export const create_alert_rule_agent_hub_api_v1_monitoring_alerts_rules_post = async (
  data: AlertRuleCreate
): Promise<ApiResult<AlertRuleResponse>> => {
  const { execute } = useAxios<AlertRuleResponse>(
    `/agent-hub/api/v1/monitoring/alerts/rules`,
    {
      method: 'POST',
      data
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * List Alert Rules
 *
 * @param is_active (可选) Union type for null
 */
export const list_alert_rules_agent_hub_api_v1_monitoring_alerts_rules_get = async (params?: {
  is_active?: boolean | unknown
}): Promise<ApiResult<AlertRuleResponse[]>> => {
  const { execute } = useAxios<AlertRuleResponse[]>(
    `/agent-hub/api/v1/monitoring/alerts/rules`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Delete Alert Rule
 *
 * @param rule_id
 */
export const delete_alert_rule_agent_hub_api_v1_monitoring_alerts_rules__rule_id__delete = async (
  rule_id: number
): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/monitoring/alerts/rules/${rule_id}`,
    {
      method: 'DELETE'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Toggle Alert Rule
 *
 * @param rule_id
 */
export const toggle_alert_rule_agent_hub_api_v1_monitoring_alerts_rules__rule_id__toggle_put =
  async (rule_id: number): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/agent-hub/api/v1/monitoring/alerts/rules/${rule_id}/toggle`,
      {
        method: 'PUT'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Get Alert History
 *
 * @param hours (可选)
 * @param limit (可选)
 */
export const get_alert_history_agent_hub_api_v1_monitoring_alerts_history_get = async (params?: {
  hours?: number
  limit?: number
}): Promise<ApiResult<unknown>> => {
  const { execute } = useAxios<unknown>(
    `/agent-hub/api/v1/monitoring/alerts/history`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get Unhealthy Agents
 */
export const get_unhealthy_agents_agent_hub_api_v1_monitoring_agents_unhealthy_get =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/agent-hub/api/v1/monitoring/agents/unhealthy`,
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Get High Restart Count Agents
 *
 * @param threshold (可选)
 */
export const get_high_restart_count_agents_agent_hub_api_v1_monitoring_agents_high_restart_count_get =
  async (params?: { threshold?: number }): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/agent-hub/api/v1/monitoring/agents/high-restart-count`,
      {
        params
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

// ==================== nodes ====================

/**
 * Create a new node.

Registers a new Docker daemon host for agent deployment.
The node's Docker connection will be tested upon creation.
 *
 * @param data 请求体数据
 */
export const create_node_agent_hub_api_v1_nodes__post = async (
  data: NodeCreate
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/agent-hub/api/v1/nodes/`,
    {
      method: 'POST',
      data
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * List all nodes with optional filters.

Returns paginated list of nodes.
 *
 * @param status (可选) Filter by node status
 * @param skip (可选) Skip N nodes
 * @param limit (可选) Limit results
 */
export const list_nodes_agent_hub_api_v1_nodes__get = async (params?: {
  status?: string | unknown
  skip?: number
  limit?: number
}): Promise<ApiResult<NodeListResponse>> => {
  const { execute } = useAxios<NodeListResponse>(
    `/agent-hub/api/v1/nodes/`,
    {
      params
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get overall node statistics.

Returns summary of all nodes including capacity and utilization.
 */
export const get_node_stats_agent_hub_api_v1_nodes_stats_get = async (): Promise<
  ApiResult<unknown>
> => {
  const { execute } = useAxios<unknown>(`/agent-hub/api/v1/nodes/stats`, httpInstance, {
    immediate: false
  })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get node details by ID.
 *
 * @param node_id
 */
export const get_node_agent_hub_api_v1_nodes__node_id__get = async (
  node_id: number
): Promise<ApiResult<NodeResponse>> => {
  const { execute } = useAxios<NodeResponse>(`/agent-hub/api/v1/nodes/${node_id}`, httpInstance, {
    immediate: false
  })

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Update node configuration.

Can update node status, capacity, connection details, etc.
 *
 * @param node_id 
 * @param data 请求体数据
 */
export const update_node_agent_hub_api_v1_nodes__node_id__put = async (
  node_id: number,
  data: NodeUpdate
): Promise<ApiResult<NodeResponse>> => {
  const { execute } = useAxios<NodeResponse>(
    `/agent-hub/api/v1/nodes/${node_id}`,
    {
      method: 'PUT',
      data
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Delete a node.

Note: Cannot delete a node that has active agents.
 *
 * @param node_id 
 */
export const delete_node_agent_hub_api_v1_nodes__node_id__delete = async (
  node_id: number
): Promise<ApiResult<void>> => {
  const { execute } = useAxios<void>(
    `/agent-hub/api/v1/nodes/${node_id}`,
    {
      method: 'DELETE'
    },
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Check node health status.

Tests Docker daemon connectivity and returns current status.
 *
 * @param node_id 
 */
export const check_node_health_agent_hub_api_v1_nodes__node_id__health_get = async (
  node_id: number
): Promise<ApiResult<NodeHealthCheck>> => {
  const { execute } = useAxios<NodeHealthCheck>(
    `/agent-hub/api/v1/nodes/${node_id}/health`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Check health of all active nodes.

Returns health status for each node.
 */
export const check_all_nodes_health_agent_hub_api_v1_nodes_health_check_all_post =
  async (): Promise<ApiResult<unknown>> => {
    const { execute } = useAxios<unknown>(
      `/agent-hub/api/v1/nodes/health/check-all`,
      {
        method: 'POST'
      },
      httpInstance,
      { immediate: false }
    )

    const result = await execute()

    return {
      data: result.data.value,
      error: result.error.value,
      response: result.response.value,
      isLoading: result.isLoading,
      isFinished: result.isFinished,
      isAborted: result.isAborted,
      isCanceled: result.isCanceled,
      abort: result.abort,
      cancel: result.cancel
    }
  }

/**
 * Get all agents running on a specific node.
 *
 * @param node_id
 */
export const get_node_agents_agent_hub_api_v1_nodes__node_id__agents_get = async (
  node_id: number
): Promise<ApiResult<object[]>> => {
  const { execute } = useAxios<object[]>(
    `/agent-hub/api/v1/nodes/${node_id}/agents`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}

/**
 * Get detailed statistics for a specific node.
 *
 * @param node_id
 */
export const get_node_statistics_agent_hub_api_v1_nodes__node_id__stats_get = async (
  node_id: number
): Promise<ApiResult<NodeStatsResponse>> => {
  const { execute } = useAxios<NodeStatsResponse>(
    `/agent-hub/api/v1/nodes/${node_id}/stats`,
    httpInstance,
    { immediate: false }
  )

  const result = await execute()

  return {
    data: result.data.value,
    error: result.error.value,
    response: result.response.value,
    isLoading: result.isLoading,
    isFinished: result.isFinished,
    isAborted: result.isAborted,
    isCanceled: result.isCanceled,
    abort: result.abort,
    cancel: result.cancel
  }
}
