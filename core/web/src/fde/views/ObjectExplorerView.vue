<template>
  <section class="ox-shell">
    <KeepAlive :key="contextKey">
      <ExplorerHome
        ref="explorerRef"
        :library-key="libraryKey"
        :nodes="instanceNodes"
        :types="typeItems"
        :sample="fixtureMode ? '样例数据' : ''"
        :truncated="graphResult.data?.truncated"
        :service-state="combinedState"
        :service-message="resultMessage"
        :route-mode="parsedRoute.mode"
        :active-type-key="parsedRoute.typeKey"
        :active-instance-id="parsedRoute.instanceId"
        :invalid-reason="parsedRoute.invalidReason"
        :timeline-state="timelineResult.state"
        :timeline-events="timelineResult.data?.events || []"
        :timeline-message="timelineResult.message"
        @refresh="loadExplorer"
        @copy-ref="copyObjectRef"
        @reload-timeline="loadTimeline"
      />
    </KeepAlive>

    <div v-if="notice" class="ox-toast" role="status">{{ notice }}</div>
  </section>
</template>

<script setup lang="ts">
import { parseJWT, useAuthStore } from '@dintal/auth'
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  getBusinessMapEntities,
  getInstanceGraph,
  getInstanceTimeline,
} from '../api/businessMap.api'
import ExplorerHome from '../components/ExplorerHome.vue'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  OBJECT_EXPLORER_FIXTURE_GRAPH,
  OBJECT_EXPLORER_FIXTURE_TYPES,
  objectExplorerFixtureTimeline,
} from '../mocks/objectExplorer.fixture'
import { ServiceStateEnum } from '../types'
import type {
  BusinessMapEntityListContract,
  InstanceGraphContract,
  InstanceGraphNode,
  InstanceTimelineContract,
  ServiceResult,
} from '../types'
import { parseExplorerRouteQuery } from '../view-model/objectExplorerViewModel'
import { withVisibleRelations } from '../view-model/visibleRelations'

const route = useRoute()
const auth = useAuthStore()

const explorerRef = ref<InstanceType<typeof ExplorerHome>>()
const typesResult = ref<ServiceResult<BusinessMapEntityListContract>>({
  state: ServiceStateEnum.Loading,
  data: null,
  message: '',
})
const graphResult = ref<ServiceResult<InstanceGraphContract>>({
  state: ServiceStateEnum.Loading,
  data: null,
  message: '',
})
const timelineResult = ref<ServiceResult<InstanceTimelineContract>>({
  state: ServiceStateEnum.Empty,
  data: null,
  message: '',
})

const notice = ref('')
let noticeTimer = 0
let revision = 0
let activityRevision = 0

const creditDemo = import.meta.env.DEV && import.meta.env.VITE_CREDIT_DEMO === '1'
const fixtureMode = computed(() => route.query.fixture === 'object-explorer-demo')

const parsedRoute = computed(() =>
  parseExplorerRouteQuery(route.query as Record<string, unknown>),
)

const libraryKey = computed(() => {
  const claims = auth.accessToken ? parseJWT(auth.accessToken) : null
  const sample = fixtureMode.value ? 'fixture' : creditDemo ? 'credit' : ''
  if (!sample && !claims?.sub) return ''
  const { scope, workspace_id, group } = workspaceQuery(route.query)
  return JSON.stringify([
    sample,
    claims?.iss,
    claims?.tenant_id,
    claims?.org_id,
    claims?.sub,
    scope,
    workspace_id,
    group,
  ])
})

const contextKey = computed(() =>
  JSON.stringify([workspaceQuery(route.query), fixtureMode.value, libraryKey.value]),
)

const typeItems = computed(() => typesResult.value.data?.items || [])
const instanceNodes = computed(() => {
  const allowed = new Set(typeItems.value.map((t) => t.name))
  const rawNodes = (graphResult.value.data?.nodes || []).filter(
    (node) => node.type === 'inst' && allowed.has(node.entity_type_key || ''),
  )
  const graph = graphResult.value.data
  if (!graph) return rawNodes
  return withVisibleRelations(rawNodes, graph, allowed)
})

const combinedState = computed(() =>
  typesResult.value.state !== ServiceStateEnum.Ready
    ? typesResult.value.state
    : graphResult.value.state,
)

const resultMessage = computed(() => {
  switch (combinedState.value) {
    case ServiceStateEnum.Error:
      return '暂时无法加载对象数据，请重试。'
    case ServiceStateEnum.Forbidden:
      return '当前账号无权查看这些对象，请联系工作区管理员。'
    case ServiceStateEnum.Empty:
      return '当前范围没有可显示的对象。'
    default:
      return ''
  }
})

async function loadExplorer() {
  const ticket = ++revision
  ++activityRevision
  notice.value = ''
  graphResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  typesResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }

  if (fixtureMode.value) {
    typesResult.value = {
      state: ServiceStateEnum.Ready,
      data: OBJECT_EXPLORER_FIXTURE_TYPES,
      message: '',
    }
    graphResult.value = {
      state: ServiceStateEnum.Ready,
      data: OBJECT_EXPLORER_FIXTURE_GRAPH,
      message: '',
    }
    if (parsedRoute.value.mode === 'profile') {
      void loadTimeline()
    }
    return
  }

  const workspace = Object.fromEntries(
    Object.entries(workspaceQuery(route.query)).filter(
      ([k, v]) => k !== 'ux_mode' && typeof v === 'string',
    ),
  )

  // Always load full 1-hop visible instance graph so sidebar counts, cross-type pivots, and 360° neighbors remain consistent
  const [types, graph] = await Promise.all([
    getBusinessMapEntities({ ...workspace, offset: 0, limit: 200 }),
    getInstanceGraph({ depth: 1, limit: 180 }),
  ])
  if (ticket !== revision) return

  const ready =
    types.state === ServiceStateEnum.Ready && graph.state === ServiceStateEnum.Ready
  typesResult.value = ready ? types : { ...types, data: null }
  graphResult.value = ready ? graph : { ...graph, data: null }

  if (ready && parsedRoute.value.mode === 'profile') {
    void loadTimeline()
  }
}

async function loadTimeline() {
  const { mode, typeKey, instanceId } = parsedRoute.value
  if (mode !== 'profile' || !typeKey || !instanceId) return
  const ticket = ++activityRevision
  timelineResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }

  if (fixtureMode.value) {
    timelineResult.value = {
      state: ServiceStateEnum.Ready,
      data: objectExplorerFixtureTimeline(instanceId, typeKey),
      message: '',
    }
    return
  }

  const result = await getInstanceTimeline({
    instance_id: instanceId,
    entity_type_key: typeKey,
    event_type: 'all',
    limit: 30,
  })
  if (ticket !== activityRevision) return
  if (
    result.data &&
    (result.data.instance_id !== instanceId || result.data.entity_type_key !== typeKey)
  ) {
    timelineResult.value = {
      state: ServiceStateEnum.Error,
      data: null,
      message: '活动记录与当前对象不匹配，请重试。',
    }
    return
  }
  timelineResult.value = result
}

function copyObjectRef(node: InstanceGraphNode) {
  if (!node.instance_id || !node.entity_type_key) return
  const refUri = `object://${node.entity_type_key}/${node.instance_id}`
  void navigator.clipboard?.writeText(refUri)
  notice.value = `已复制 ${refUri}`
  window.clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => {
    notice.value = ''
  }, 2200)
}

watch(
  contextKey,
  () => {
    void loadExplorer()
  },
  { immediate: true },
)

watch(
  () => [parsedRoute.value.mode, parsedRoute.value.typeKey, parsedRoute.value.instanceId],
  async ([mode]) => {
    ++activityRevision
    notice.value = ''
    if (mode === 'profile') {
      if (combinedState.value === ServiceStateEnum.Ready) {
        void loadTimeline()
      }
      await nextTick()
      explorerRef.value?.focusProfileTitle()
    } else {
      timelineResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
    }
  },
)

onBeforeUnmount(() => {
  ++revision
  ++activityRevision
  window.clearTimeout(noticeTimer)
})
</script>

<style scoped>
.ox-shell {
  min-height: calc(100dvh - 48px);
}

.ox-toast {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: 70;
  padding: 8px 14px;
  border-radius: 5px;
  background: #172235;
  color: #ffffff;
  font-size: 12px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
}
</style>
