<template>
  <section ref="page" class="ox-page">
    <header class="ox-topbar">
      <div class="ox-identity">
        <span class="ox-mark" aria-hidden="true"><i></i><i></i><i></i><i></i></span>
        <div>
          <div class="ox-kicker">OBJECT DATA CATALOG</div>
          <nav class="ox-breadcrumb" aria-label="当前位置">
            <button v-if="selectedTypeKey" type="button" @click="goHome">对象浏览器</button>
            <strong v-else>对象浏览器</strong>
            <template v-if="selectedTypeKey && combinedState === ServiceStateEnum.Ready">
              <span>/</span>
              <button v-if="selectedInstanceId" type="button" @click="backToType">{{ selectedTypeLabel }} 实例</button>
              <strong v-else>{{ selectedTypeLabel }} 实例</strong>
              <span v-if="selectedInstanceId">/</span>
              <strong v-if="selectedInstanceId">{{ selectedInstance?.label || selectedInstanceId }}</strong>
            </template>
            <span v-if="fixtureMode" class="ox-sample-badge">样例数据</span>
          </nav>
        </div>
      </div>
      <div class="ox-top-actions">
        <button v-if="selectedTypeKey || invalidLink" class="ox-btn quiet" type="button" @click="selectedInstanceId && !invalidLink ? backToType() : goHome()">
          ← {{ selectedInstanceId && !invalidLink ? '返回结果' : '全部对象' }}
        </button>
        <template v-else>
          <router-link class="ox-btn" :to="{ name: 'CognitiveInstanceGraph', query: workspaceQuery(route.query) }">事实图谱</router-link>
          <router-link class="ox-btn" :to="{ name: 'CognitiveLineage', query: workspaceQuery(route.query) }">语义溯源</router-link>
        </template>
        <button class="ox-icon-btn" type="button" title="刷新" aria-label="刷新对象数据" @click="loadExplorer">↻</button>
      </div>
    </header>

    <div v-if="invalidLink" class="ox-empty" role="alert">对象链接无效，请从全部对象重新选择。</div>
    <ServiceGapState
      v-else-if="combinedState !== ServiceStateEnum.Ready"
      :state="combinedState"
      :message="resultMessage"
      @retry="loadExplorer" />
    <template v-else-if="!selectedTypeKey">
      <section class="ox-search-band" aria-label="对象检索">
        <div class="ox-explorer-intro">
          <div>
            <span class="ox-intro-kicker">企业对象目录</span>
            <h1>探索业务对象</h1>
            <p>统一查找已发布的对象类型、业务实例及其关系证据。</p>
          </div>
          <div class="ox-intro-facts" aria-label="当前对象目录摘要">
            <span><b>{{ typesResult.data?.total }}</b> 对象类型</span>
            <span><b>{{ instanceNodes.length }}</b> 可见实例</span>
            <span><b>{{ Math.max(typeGroups.length - 1, 0) }}</b> 业务域</span>
          </div>
        </div>
        <div class="ox-search-line">
          <select v-model="searchScope" aria-label="检索范围">
            <option value="all">全部</option>
            <option value="types">对象类型</option>
            <option value="instances">对象实例</option>
          </select>
          <div class="ox-search-box">
            <span aria-hidden="true">⌕</span>
            <input v-model="searchQuery" type="search" autocomplete="off" placeholder="搜索对象类型、实例名称、业务 ID 或关键字段" @keydown.enter="runSearch">
            <button v-if="searchQuery" type="button" aria-label="清空搜索" @click="clearSearch">×</button>
          </div>
          <button class="ox-search-submit" type="button" @click="runSearch">搜索</button>
        </div>
        <div class="ox-search-meta">
          <span>数据源：KOS 类型目录 · OAG 已发布实例投影</span>
          <code v-if="fixtureMode">fixture://object-explorer-demo</code>
          <span v-if="moreTypes" class="warn">已加载 {{ typeItems.length }} 个类型，业务域和搜索仅覆盖已加载的目录。</span>
          <button v-if="moreTypes" type="button" class="ox-btn" :disabled="loadingTypes" @click="loadMoreTypes">{{ loadingTypes ? '加载中…' : '继续加载类型' }}</button>
          <span v-if="graphResult.data?.truncated" class="warn">当前结果已截断，显示 {{ instanceNodes.length }} 条实例</span>
        </div>
        <button v-if="selectedGroup !== '全部'" class="ox-mobile-group ox-btn" type="button" @click="selectedGroup = '全部'">
          <span>业务域 · {{ selectedGroup }}</span>清除筛选
        </button>
      </section>
      <nav class="ox-home-tabs" aria-label="对象浏览器视图">
        <button :class="{ active: homeView === 'types' }" type="button" @click="homeView = 'types'">对象类型 <span>{{ filteredTypes.length }}</span></button>
        <button :class="{ active: homeView === 'instances' }" type="button" @click="homeView = 'instances'">{{ graphResult.data?.truncated ? '可见实例' : '全部实例' }} <span>{{ filteredInstances.length }}</span></button>
        <button v-if="homeView === 'search'" class="active" type="button">搜索结果 <span>{{ filteredTypes.length + filteredInstances.length }}</span></button>
      </nav>

      <div class="ox-home-layout">
        <aside class="ox-facets">
          <header><span>对象类型组</span><button type="button" @click="selectedGroup = '全部'">清除</button></header>
          <button
            v-for="group in groupsPage.rows"
            :key="group.label"
            :class="['ox-facet', { active: selectedGroup === group.label }]"
            type="button"
            @click="selectedGroup = group.label">
            <i></i><span>{{ group.label }}</span><b>{{ group.count }}</b>
          </button>
          <ListPagination v-if="typeGroups.length > 10" v-model:offset="groupsPage.offset" v-model:limit="groupsPage.limit" label="对象类型组分页" :total="typeGroups.length" />
          <div class="ox-facet-divider"></div>
          <button class="ox-schema-link" type="button" @click="openDefinitionCatalog">
            <span>对象定义管理</span><small>属性、关系与 Schema Revision</small>
          </button>
        </aside>

        <main class="ox-content">
          <section v-if="showTypes" class="ox-section">
            <div class="ox-section-head">
              <div><span class="ox-section-kicker">TYPE CATALOG</span><h2>{{ homeView === 'search' ? '匹配的对象类型' : '对象类型目录' }}</h2><p>{{ homeView === 'search' ? `关键词「${searchQuery.trim()}」命中的对象类型。` : '按业务域组织当前发布版本中的对象类型。' }}</p></div>
              <span>{{ filteredTypes.length }} 个类型</span>
            </div>
            <div v-if="filteredTypes.length" class="ox-type-grid">
              <button v-for="type in typesPage.rows" :key="type.name" class="ox-type-card" type="button" @click="openType(type.name)">
                <span :class="['ox-type-icon', typeTone(type.name)]">{{ typeInitials(type) }}</span>
                <span class="ox-type-copy"><span class="ox-type-domain">{{ type.domain_label || type.domain || '未分组' }}</span><span class="ox-type-name"><b>{{ type.alias || type.name }}</b><code>{{ type.name }}</code></span><small>{{ type.description || '已发布业务对象类型' }}</small></span>
                <span class="ox-type-count"><b>{{ instanceCount(type.name) }}</b><small>实例</small><i>→</i></span>
              </button>
            </div>
            <div v-else class="ox-empty">没有匹配的对象类型</div>
            <ListPagination v-model:offset="typesPage.offset" v-model:limit="typesPage.limit" label="对象类型分页" :total="filteredTypes.length" :count-label="moreTypes ? '已加载匹配' : '共'" />
          </section>

          <section v-if="showInstances" class="ox-section">
            <div class="ox-section-head">
              <div><span class="ox-section-kicker">INSTANCE SEARCH</span><h2>{{ homeView === 'search' ? '匹配的对象实例' : '跨类型对象检索' }}</h2><p>{{ homeView === 'search' ? `关键词「${searchQuery.trim()}」命中的业务对象。` : '当前发布投影中的全部可见业务对象。' }}</p></div>
              <span>{{ filteredInstances.length }} 个实例</span>
            </div>
            <InstanceTable v-if="instancesPage.rows.length" :items="instancesPage.rows" show-type @open="openInstance" />
            <div v-else class="ox-empty">没有匹配的对象实例</div>
            <ListPagination v-model:offset="instancesPage.offset" v-model:limit="instancesPage.limit" label="跨类型实例分页" :total="filteredInstances.length" :count-label="instanceCountLabel" />
          </section>
        </main>
      </div>
    </template>

    <main v-else class="ox-focus-content">
      <div v-if="!selectedType && !ontoNode(selectedTypeKey)" role="alert" class="ox-empty">当前目录中找不到此对象类型，请检查链接或访问范围。</div>

      <template v-else-if="!selectedInstanceId">
        <section class="ox-type-hero">
          <div class="ox-type-hero-main">
            <span :class="['ox-type-icon large', typeTone(selectedTypeKey)]">{{ selectedTypeInitials }}</span>
            <div><span class="ox-stage-label">对象类型 · 实例目录</span><h1>{{ selectedTypeLabel }}</h1><code class="ox-type-key">{{ selectedTypeKey }}</code><p>{{ selectedTypeDescription }}</p><div class="ox-contract-strip"><span><b>{{ selectedTypeInstances.length }}</b> 当前可见</span><span>业务域 <b>{{ selectedTypeGroup }}</b></span><span>类型状态 <b>已发布</b></span><span>实例投影 <b>OAG</b></span></div></div>
          </div>
          <div class="ox-type-actions"><button class="ox-btn" type="button" @click="editTypeDefinition">查看类型定义</button><button class="ox-btn primary" type="button" @click="typeView = 'relations'">关系探索</button></div>
        </section>
        <nav class="ox-type-tabs" aria-label="类型实例视图">
          <button :class="{ active: typeView === 'instances' }" type="button" @click="typeView = 'instances'">实例列表 <span>{{ selectedTypeInstances.length }}</span></button>
          <button :class="{ active: typeView === 'relations' }" type="button" @click="typeView = 'relations'">关系探索</button>
        </nav>

        <template v-if="typeView === 'instances'">
          <section class="ox-instance-directory">
            <header class="ox-directory-head">
              <div><span class="ox-section-kicker">{{ selectedTypeKey }}</span><h2>{{ selectedTypeLabel }}实例</h2><p>仅显示当前类型的已发布对象投影。</p></div>
              <code>object://{{ selectedTypeKey }}/*</code>
            </header>
            <div class="ox-filter-row"><input v-model="typeQuery" aria-label="搜索当前类型实例" type="search" placeholder="搜索实例名称、业务 ID 或关键字段"><select v-model="qualityFilter" aria-label="业务状态"><option value="">全部业务状态</option><option v-for="quality in qualityOptions" :key="quality" :value="quality">{{ qualityLabel(quality) }}</option></select></div>
            <div class="ox-result-line"><span>找到 <b>{{ filteredTypeInstances.length }}</b> 个对象实例</span><span>{{ graphResult.data?.truncated ? "仅搜索当前已加载的实例" : "点击实例查看详情" }}</span></div>
            <InstanceTable v-if="filteredTypeInstances.length" :items="typeInstancesPage.rows" @open="openInstance" />
            <div v-else class="ox-empty">{{ selectedTypeInstances.length ? "没有符合筛选条件的实例" : "此类型暂无可见实例" }} <button v-if="typeQuery || qualityFilter" class="ox-btn" @click="typeQuery = qualityFilter = ''">清除筛选</button></div>
            <ListPagination v-model:offset="typeInstancesPage.offset" v-model:limit="typeInstancesPage.limit" label="类型实例分页" :total="filteredTypeInstances.length" :count-label="instanceCountLabel" />
          </section>
        </template>
        <section v-else class="ox-relation-workspace">
          <div class="ox-relation-center"><b>{{ selectedTypeLabel }}</b><span>{{ selectedTypeKey }}</span></div>
          <article v-for="relation in typeRelationsPage.rows" :key="relation.key"><b>{{ relation.direction === 'incoming' ? '←' : relation.direction === 'bidirectional' ? '↔' : '→' }} {{ relation.name }}</b><span>{{ relation.count }} 条 · {{ relation.targets.join('、') }}</span></article>
          <div v-if="!typeRelationGroups.length" class="ox-empty">当前类型的实例未返回可见关系</div>
          <p v-if="graphResult.data?.truncated" class="ox-page-note">仅统计已加载实例的关系。</p>
          <ListPagination v-model:offset="typeRelationsPage.offset" v-model:limit="typeRelationsPage.limit" label="类型关系分页" :total="typeRelationGroups.length" :count-label="instanceCountLabel" count-suffix="组" />
        </section>
      </template>

      <template v-else-if="selectedInstance">
        <section class="ox-instance-hero" tabindex="-1">
          <div class="ox-instance-kicker"><span :class="['ox-type-icon small', typeTone(selectedTypeKey)]">{{ selectedTypeInitials }}</span>{{ selectedTypeLabel }} · 对象实例</div>
          <div class="ox-instance-title"><div><h1>{{ selectedInstance.label }}</h1><code>{{ selectedInstance.instance_id }}</code></div><div class="ox-type-actions">
            <select v-if="siblings.length > 1" class="ox-btn" aria-label="切换结果中的实例" :value="selectedInstanceId" @change="switchInstance">
              <option v-for="item in siblings" :key="item.id" :value="item.instance_id">{{ item.label }} · {{ item.instance_id }}</option>
            </select>
            <button class="ox-btn" type="button" @click="copyObjectRef">复制引用</button><button class="ox-btn primary" type="button" @click="detailView = 'relations'">查看关系</button></div></div>
          <div class="ox-instance-facts"><span>业务状态 <b :class="qualityTone(selectedInstance.quality)">{{ qualityLabel(selectedInstance.quality) }}</b></span><span>对象类型 <b>{{ selectedTypeLabel }}</b></span><span>健康度 <b>{{ selectedInstance.health == null ? "—" : selectedInstance.health + "%" }}</b></span><span>当前投影 <b>OAG Snapshot</b></span></div>
        </section>
        <nav class="ox-instance-tabs" aria-label="实例详情视图">
          <button :class="{ active: detailView === 'overview' }" type="button" @click="detailView = 'overview'">概览</button>
          <button :class="{ active: detailView === 'relations' }" type="button" @click="detailView = 'relations'">关系 <span>{{ selectedInstance.relations?.length || 0 }}</span></button>
          <button :class="{ active: detailView === 'evidence' }" type="button" @click="detailView = 'evidence'">证据 <span>{{ evidenceItems.length }}</span></button>
          <button :class="{ active: detailView === 'activity' }" type="button" @click="openActivity">活动</button>
        </nav>

        <div v-if="detailView === 'overview'" class="ox-instance-overview">
          <div>
            <section class="ox-panel"><header><h2>业务摘要</h2><span>由对象类型展示契约生成</span></header><div class="ox-panel-body"><p class="ox-summary">{{ instanceSummary }}</p><div class="ox-key-facts"><div v-for="property in primaryFactItems" :key="property.key"><span>{{ property.key }}</span><b>{{ property.value }}</b></div></div></div></section>
            <details class="ox-all-fields"><summary>全部字段 · {{ selectedInstance.properties?.length || 0 }}</summary><dl><template v-for="property in fieldsPage.rows" :key="property.key"><dt>{{ property.key }}</dt><dd>{{ property.value }}</dd></template></dl>
              <ListPagination v-model:offset="fieldsPage.offset" v-model:limit="fieldsPage.limit" label="全部字段分页" :total="selectedInstance.properties?.length || 0" />
            </details>
          </div>
          <aside class="ox-panel"><header><h2>对象上下文</h2><span>Object identity</span></header><div class="ox-panel-body ox-context-list"><span>实例 ID <b>{{ selectedInstance.instance_id }}</b></span><span>类型 Key <b>{{ selectedTypeKey }}</b></span><span>业务域 <b>{{ selectedTypeGroup }}</b></span><span>关系 <b>{{ selectedInstance.relations?.length || 0 }} 条</b></span><span>证据来源 <b>{{ evidenceItems.length }} 项</b></span></div></aside>
        </div>
        <div v-else-if="detailView === 'relations'" class="ox-record-list"><article v-for="(relation, index) in relationsPage.rows" :key="relationsPage.offset + index"><i>R{{ relationsPage.offset + index + 1 }}</i><div><h3>{{ relation.direction === 'incoming' ? '←' : relation.direction === 'bidirectional' ? '↔' : '→' }} {{ relation.name }}</h3><p>{{ relation.target }}</p></div><code>relation://{{ selectedInstance.instance_id }}/{{ relationsPage.offset + index + 1 }}</code></article><div v-if="!selectedInstance.relations?.length" class="ox-empty">当前实例没有可见关系</div>
          <ListPagination v-model:offset="relationsPage.offset" v-model:limit="relationsPage.limit" label="实例关系分页" :total="selectedInstance.relations?.length || 0" />
        </div>
        <div v-else-if="detailView === 'evidence'" class="ox-record-list"><article v-for="(evidence, index) in evidencePage.rows" :key="`${evidence.source}-${evidence.key}`"><i>E{{ evidencePage.offset + index + 1 }}</i><div><h3>{{ evidence.source }}</h3><p>{{ evidence.key }} = {{ evidence.value }}</p></div><code>evidence://{{ selectedInstance.instance_id }}/{{ evidencePage.offset + index + 1 }}</code></article><div v-if="!evidenceItems.length" class="ox-empty">当前投影没有返回来源证据</div>
          <ListPagination v-model:offset="evidencePage.offset" v-model:limit="evidencePage.limit" label="实例证据分页" :total="evidenceItems.length" />
        </div>
        <section v-else class="ox-panel"><header><h2>对象活动</h2><span>共 {{ timelineResult.data?.total || 0 }} 条</span></header><ServiceGapState v-if="timelineResult.state !== ServiceStateEnum.Ready" :state="timelineResult.state" :message="timelineResult.message" @retry="loadTimeline()" /><div v-else class="ox-timeline"><article v-for="event in activityPage.rows" :key="event.id"><time>{{ formatTime(event.occurred_at) }}</time><b>{{ event.title || activityLabel(event.type) }}</b><p>{{ activityCopy(event) }}</p></article><div v-if="!timelineResult.data?.events.length" class="ox-empty">当前实例没有活动记录</div></div>
          <template v-if="timelineResult.data">
            <ListPagination v-model:offset="activityPage.offset" v-model:limit="activityPage.limit" label="活动分页" :total="timelineEvents.length" count-label="已加载" />
            <button v-if="timelineResult.data.next_cursor" class="ox-btn" type="button" :disabled="loadingActivity" @click="loadTimeline(true)">{{ loadingActivity ? '加载中…' : '继续加载活动' }}</button>
            <p v-else-if="timelineEvents.length < timelineResult.data.total" class="ox-page-note">当前仅返回了部分活动记录。</p>
          </template>
        </section>
      </template>

      <div v-else class="ox-empty">当前结果中找不到此实例，请检查链接或访问范围。{{ graphResult.data?.truncated ? "当前数据已截断。" : "" }}</div>
    </main>

    <div v-if="notice" class="ox-toast" role="status">{{ notice }}</div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, shallowRef, toRaw, toRefs, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getBusinessMapEntities, getInstanceGraph, getInstanceTimeline, requestJson } from '../api/businessMap.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import ListPagination from '../components/ListPagination.vue'
import InstanceTable from '../components/ObjectExplorerInstanceTable.vue'
import { workspaceQuery } from '../composables/workspaceQuery'
import { OBJECT_EXPLORER_FIXTURE_GRAPH, OBJECT_EXPLORER_FIXTURE_TYPES, objectExplorerFixtureTimeline } from '../mocks/objectExplorer.fixture'
import { ServiceStateEnum } from '../types'
import type { ServiceResult, BusinessMapEntityContract, BusinessMapEntityListContract, InstanceGraphContract, InstanceGraphNode, InstanceTimelineContract, InstanceTimelineEvent } from '../types'

const route = useRoute()
const router = useRouter()

const typesResult = ref<ServiceResult<BusinessMapEntityListContract>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const graphResult = ref<ServiceResult<InstanceGraphContract>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const timelineResult = ref<ServiceResult<InstanceTimelineContract>>({ state: ServiceStateEnum.Empty, data: null, message: '' })
const defaultFilters = {
  searchScope: 'all' as 'all' | 'types' | 'instances',
  searchQuery: '',
  selectedGroup: '全部',
  homeView: 'types' as 'types' | 'instances' | 'search',
  typeQuery: '',
  qualityFilter: ''
}
const filters = reactive({ ...defaultFilters })
const { searchScope, searchQuery, selectedGroup, homeView, typeQuery, qualityFilter } = toRefs(filters)
const typeView = ref<'instances' | 'relations'>('instances')
const detailView = ref<'overview' | 'relations' | 'evidence' | 'activity'>('overview')
const notice = ref('')
let noticeTimer = 0

const page = ref<HTMLElement>()
const invalidLink = computed(() => ['type', 'instance'].some(k => k in route.query &&
  (typeof route.query[k] !== 'string' || !route.query[k]?.trim())) || (!!route.query.instance && !route.query.type))
const selectedTypeKey = computed(() => String(route.query.type || ''))
const selectedInstanceId = computed(() => String(route.query.instance || ''))
const fixtureMode = computed(() => route.query.fixture === 'object-explorer-demo')
const typeItems = computed(() => typesResult.value.data?.items || [])
const graphNodes = computed(() => graphResult.value.data?.nodes || [])
const instanceNodes = computed(() => graphNodes.value.filter((node): node is InstanceGraphNode => node.type === 'inst'))
const selectedType = computed(() => typeItems.value.find(type => type.name === selectedTypeKey.value))
const selectedTypeLabel = computed(() => selectedType.value?.alias || ontoNode(selectedTypeKey.value)?.label || selectedTypeKey.value)
const selectedTypeDescription = computed(() => selectedType.value?.description || ontoNode(selectedTypeKey.value)?.description || '该类型下的已发布对象实例。')
const selectedTypeGroup = computed(() => selectedType.value?.domain_label || selectedType.value?.domain || ontoNode(selectedTypeKey.value)?.domain || '未分组')
const selectedTypeInitials = computed(() => selectedType.value ? typeInitials(selectedType.value) : selectedTypeKey.value.slice(0, 2).toUpperCase())
const selectedTypeInstances = computed(() => instanceNodes.value.filter(node => node.entity_type_key === selectedTypeKey.value))
const selectedInstance = computed(() => selectedTypeInstances.value.find(node => node.instance_id === selectedInstanceId.value))

const typeGroups = computed(() => {
  const counts = new Map<string, number>()
  typeItems.value.forEach(type => { const group = type.domain_label || type.domain || '未分组'; counts.set(group, (counts.get(group) || 0) + 1) })
  return [{ label: '全部', count: typeItems.value.length }, ...Array.from(counts, ([label, count]) => ({ label, count }))]
})

const filteredTypes = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return typeItems.value.filter(type => {
    const group = type.domain_label || type.domain || '未分组'
    const inGroup = selectedGroup.value === '全部' || group === selectedGroup.value
    return inGroup && (!query || [type.name, type.alias, type.description, group].some(value => String(value || '').toLowerCase().includes(query)))
  })
})

const filteredInstances = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return instanceNodes.value.filter(node => {
    const type = typeItems.value.find(item => item.name === node.entity_type_key)
    const group = type?.domain_label || type?.domain || node.domain || '未分组'
    const inGroup = selectedGroup.value === '全部' || group === selectedGroup.value
    const values = [node.label, node.instance_id, node.entity_type_key, ...(node.properties || []).flatMap(property => [property.key, property.value])]
    return inGroup && (!query || values.some(value => String(value || '').toLowerCase().includes(query)))
  })
})

const moreTypes = computed(() => typeItems.value.length < (typesResult.value.data?.total ?? 0))
const instanceCountLabel = computed(() => graphResult.value.data?.truncated ? '已加载匹配' : '共')
const loadingTypes = ref(false)
const loadingActivity = ref(false)
const showTypes = computed(() => homeView.value === 'types' || homeView.value === 'search')
const showInstances = computed(() => homeView.value === 'instances' || homeView.value === 'search')
const combinedState = computed(() => typesResult.value.state !== ServiceStateEnum.Ready ? typesResult.value.state : graphResult.value.state)
const resultMessage = computed(() => {
  switch (combinedState.value) {
    case ServiceStateEnum.Error: return '暂时无法加载对象数据，请重试。'
    case ServiceStateEnum.Forbidden: return '当前账号无权查看这些对象，请联系工作区管理员。'
    case ServiceStateEnum.Empty: return '当前范围没有可显示的对象。'
    default: return ''
  }
})
const qualityOptions = computed(() => Array.from(new Set(selectedTypeInstances.value.map(node => node.quality || 'unknown'))))
const filteredTypeInstances = computed(() => {
  const query = typeQuery.value.trim().toLowerCase()
  return selectedTypeInstances.value.filter(node => {
    const matchesQuality = !qualityFilter.value || (node.quality || 'unknown') === qualityFilter.value
    const values = [node.label, node.instance_id, ...(node.properties || []).flatMap(property => [property.key, property.value])]
    return matchesQuality && (!query || values.some(value => String(value || '').toLowerCase().includes(query)))
  })
})
const typeRelationGroups = computed(() => {
  const groups = new Map<string, { key: string; name: string; direction: string; count: number; targets: string[] }>()
  selectedTypeInstances.value.flatMap(node => node.relations || []).forEach(relation => {
    const key = `${relation.direction}:${relation.name}`
    const current = groups.get(key) || { key, name: relation.name, direction: relation.direction, count: 0, targets: [] }
    current.count += 1
    if (!current.targets.includes(relation.target) && current.targets.length < 3) current.targets.push(relation.target)
    groups.set(key, current)
  })
  return Array.from(groups.values())
})
const evidenceItems = computed(() => (selectedInstance.value?.properties || []).filter(property => property.source).map(property => ({ key: property.key, value: property.value, source: property.source })))
// Each history entry keeps its list positions. Temporary loading states must not reset them.
function newPage() { return { offset: 0, limit: 20 } }
function newListPages() {
  return { groups: newPage(), types: newPage(), instances: newPage(), directory: newPage(), typeRelations: newPage() }
}
const listPages = reactive(newListPages())
function usePage<T>(items: () => T[], position = newPage()) {
  const state = reactive(position)
  watch([() => items().length, combinedState], ([total, status]) => {
    if (status === ServiceStateEnum.Ready && state.offset >= total) {
      state.offset = Math.max(0, Math.ceil(total / state.limit) - 1) * state.limit
    }
  })
  return reactive({ ...toRefs(state), rows: computed(() => items().slice(state.offset, state.offset + state.limit)) })
}
const groupsPage = usePage(() => typeGroups.value, listPages.groups)
const typesPage = usePage(() => filteredTypes.value, listPages.types)
const instancesPage = usePage(() => filteredInstances.value, listPages.instances)
const typeInstancesPage = usePage(() => filteredTypeInstances.value, listPages.directory)
const typeRelationsPage = usePage(() => typeRelationGroups.value, listPages.typeRelations)
const fieldsPage = usePage(() => selectedInstance.value?.properties || [])
const relationsPage = usePage(() => selectedInstance.value?.relations || [])
const evidencePage = usePage(() => evidenceItems.value)
const timelineEvents = computed(() => timelineResult.value.data?.events || [])
const activityPage = usePage(() => timelineEvents.value)
watch([searchQuery, selectedGroup, searchScope], () => {
  typesPage.offset = instancesPage.offset = 0
}, { flush: 'sync' })
watch([typeQuery, qualityFilter], () => { typeInstancesPage.offset = 0 }, { flush: 'sync' })
const primaryFactItems = computed(() => configuredProperties(selectedType.value?.display_config?.primary_facts).slice(0, 4))
const instanceSummary = computed(() => {
  const node = selectedInstance.value
  if (!node) return ''
  const facts = configuredProperties(selectedType.value?.display_config?.summary_fields).map(property => `${property.key}为${property.value}`).join('，')
  return facts ? `${node.label}。${facts}。` : `${node.label} 是 ${selectedTypeLabel.value} 类型下的已发布对象实例。`
})

function configuredProperties(keys?: string[]) {
  const properties = selectedInstance.value?.properties || []
  if (!keys?.length) return properties.slice(0, 4)
  const selected = keys.map(key => properties.find(property => property.key === key)).filter((property): property is NonNullable<typeof property> => Boolean(property))
  return selected.length ? selected : properties.slice(0, 4)
}

function ontoNode(key: string) { return graphNodes.value.find(node => node.type === 'onto' && (node.api_name === key || node.id === `T:${key}`)) }
function instanceCount(key: string) { return ontoNode(key)?.instance_count ?? instanceNodes.value.filter(node => node.entity_type_key === key).length }
function typeInitials(type: BusinessMapEntityContract) { const text = type.name || type.alias || 'O'; const capitals = text.match(/[A-Z]/g)?.join(''); return (capitals || text).slice(0, 2).toUpperCase() }
function typeTone(key: string) { const tones = ['blue', 'green', 'orange', 'violet', 'red']; return tones[Math.abs(Array.from(key).reduce((sum, char) => sum + char.charCodeAt(0), 0)) % tones.length] }
function qualityTone(quality?: string) { const value = String(quality || '').toLowerCase(); if (value === 'active' || value === 'verified' || value.includes('确认')) return 'good'; if (value.includes('draft') || value.includes('pending') || value.includes('候选')) return 'warn'; return 'neutral' }
function qualityLabel(quality?: string) { return ({ verified: '已验证', pending_review: '待审核', active: '有效', published: '已发布', draft: '草稿' } as Record<string, string>)[String(quality || '').toLowerCase()] || quality || '未知' }
function runSearch() {
  if (searchScope.value === 'instances') homeView.value = 'instances'
  else if (searchScope.value === 'types') homeView.value = 'types'
  else homeView.value = searchQuery.value.trim() ? 'search' : 'types'
}
function clearSearch() { searchQuery.value = ''; homeView.value = 'types' }
function explorerQuery(values: Record<string, string> = {}) {
  return { ...workspaceQuery(route.query), ...(fixtureMode.value ? { fixture: 'object-explorer-demo' } : {}), ...values }
}
function openType(type: string) {
  void router.push({ name: 'CognitiveObjectExplorer', query: explorerQuery({ type }) })
}
// Snapshot only identifiers. Labels and permissions always come from the current response.
type ResultSelection = { type: string; id: string; top: number; ids: Set<string> }
type ResultEntry = { path: string; catalogSize?: number; pages: ReturnType<typeof newListPages>; filters: typeof defaultFilters; selection?: ResultSelection }
const results = new Map<number, ResultEntry>()
let currentList: ResultEntry | undefined
let pendingFocus: ResultSelection | undefined
const sourceIds = shallowRef<Set<string>>()
const siblings = computed(() => selectedTypeInstances.value.filter(item =>
  item.instance_id && (!sourceIds.value || sourceIds.value.has(item.instance_id))))
function switchInstance(event: Event) {
  const id = (event.target as HTMLSelectElement).value
  const item = siblings.value.find(row => row.instance_id === id)
  if (item) openInstance(item)
}

function openInstance(node: InstanceGraphNode) {
  if (!node.instance_id || !node.entity_type_key) return
  const query = explorerQuery({ type: node.entity_type_key, instance: node.instance_id })
  if (selectedInstanceId.value) {
    void router.replace({ name: 'CognitiveObjectExplorer', query, state: { oxOrigin: history.state?.oxOrigin ?? null } })
    return
  }
  if (!currentList) return
  const position = history.state.position
  const row = findRow(node.entity_type_key, node.instance_id)
  const items = selectedTypeKey.value ? filteredTypeInstances.value : filteredInstances.value
  const ids = new Set<string>()
  for (const item of items) {
    if (item.entity_type_key === node.entity_type_key && item.instance_id) ids.add(item.instance_id)
  }
  currentList.selection = { type: node.entity_type_key, id: node.instance_id,
    top: row?.getBoundingClientRect().top ?? 120, ids }
  void router.push({ name: 'CognitiveObjectExplorer', query, state: { oxOrigin: position } })
}
function findRow(type: string, id: string) {
  return page.value?.querySelector<HTMLElement>(`tr[data-type="${CSS.escape(type)}"][data-instance="${CSS.escape(id)}"]`)
}
function goHome() { void router.push({ name: 'CognitiveObjectExplorer', query: explorerQuery() }) }
function backToType() {
  const origin = results.get(history.state?.oxOrigin)
  if (origin && history.state.back === origin.path) router.back()
  else void router.replace({ name: 'CognitiveObjectExplorer', query: explorerQuery({ type: selectedTypeKey.value }) })
}
function openDefinitionCatalog() { void router.push({ name: 'CognitiveBusinessMap', query: { ...workspaceQuery(route.query), page: 'entities' } }) }
function editTypeDefinition() { void router.push({ name: 'CognitiveEntityWorkbench', params: { entityType: selectedTypeKey.value }, query: workspaceQuery(route.query) }) }
function copyObjectRef() { if (!selectedInstance.value?.instance_id) return; const ref = `object://${selectedTypeKey.value}/${selectedInstance.value.instance_id}`; void navigator.clipboard?.writeText(ref); showNotice(`已复制 ${ref}`) }
function showNotice(message: string) { notice.value = message; window.clearTimeout(noticeTimer); noticeTimer = window.setTimeout(() => { notice.value = '' }, 2200) }
function formatTime(value: string) { const date = new Date(value); return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN', { hour12: false }) }
function activityLabel(type: string) { return ({ property_changed: '属性变更', relation_added: '新增关系', relation_removed: '移除关系', asset_changed: '资产变更' } as Record<string, string>)[type] || type }
function activityCopy(event: InstanceTimelineEvent) { if (event.property_key) return `${event.property_key}: ${String(event.previous_value ?? '—')} → ${String(event.current_value ?? '—')}`; if (event.relation_key) return `${event.relation_key} · ${event.target_label || event.target_instance_id || ''}`; if (event.file_name) return event.file_name; return event.source || '对象活动' }

let revision = 0
let activityRevision = 0
const context = computed(() => JSON.stringify([workspaceQuery(route.query), fixtureMode.value]))
const workspaceParams = () => Object.fromEntries(Object.entries(workspaceQuery(route.query)).filter(([k,v]) => k !== 'ux_mode' && typeof v === 'string'))
const catalogBatch = 200
// Only replay batches that the user previously requested for this history entry.
async function loadCatalog(key: string, ticket: number) {
  const params = { ...workspaceParams(), keyword: key || undefined, limit: catalogBatch }
  const target = key ? catalogBatch : currentList?.catalogSize ?? catalogBatch
  const first = await getBusinessMapEntities({ ...params, offset: 0 })
  if (!first.data || first.data.items.length >= target) return first
  const items = [...first.data.items]
  for (let offset = catalogBatch; ticket === revision && offset < Math.min(target, first.data.total); offset += catalogBatch) {
    if (items.length !== offset) break
    const next = await getBusinessMapEntities({ ...params, offset })
    if (!next.data) return next
    const seen = new Set(items.map(item => item.name))
    items.push(...next.data.items.filter(item => !seen.has(item.name)))
  }
  return { ...first, data: { ...first.data, items } }
}
async function loadMoreTypes() {
  if (loadingTypes.value || !moreTypes.value) return
  const ticket = revision
  loadingTypes.value = true
  const result = await getBusinessMapEntities({ ...workspaceParams(), offset: typeItems.value.length, limit: catalogBatch })
  if (ticket !== revision) return
  loadingTypes.value = false
  if (!result.data) {
    typesResult.value = result
    return
  }
  const seen = new Set(typeItems.value.map(item => item.name))
  const additions = result.data.items.filter(item => !seen.has(item.name))
  if (!additions.length) {
    showNotice('类型目录已变化，请刷新后重试。')
    return
  }
  typesResult.value = { ...result, data: { ...result.data, items: [...typeItems.value, ...additions] } }
  if (currentList) currentList.catalogSize = typeItems.value.length
}
async function loadExplorer() {
  loadingTypes.value = false
  loadingActivity.value = false
  const ticket = ++revision
  const key = selectedTypeKey.value
  ++activityRevision
  detailView.value = 'overview'
  notice.value = ''
  timelineResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
  graphResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  typesResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  if (invalidLink.value) return
  if (fixtureMode.value) {
    typesResult.value = { state: ServiceStateEnum.Ready, data: OBJECT_EXPLORER_FIXTURE_TYPES, message: '' }
    const nodes = OBJECT_EXPLORER_FIXTURE_GRAPH.nodes.filter(node => !key || node.api_name === key || node.entity_type_key === key)
    graphResult.value = { state: ServiceStateEnum.Ready, data: { ...OBJECT_EXPLORER_FIXTURE_GRAPH, nodes }, message: '' }
    return
  }
  const [types, graph] = await Promise.all([
    loadCatalog(key, ticket),
    getInstanceGraph({ entity_type: key || undefined, depth: 1, limit: 120 })
  ])
  if (ticket !== revision) return
  const ready = types.state === ServiceStateEnum.Ready && graph.state === ServiceStateEnum.Ready
  typesResult.value = ready ? types : { ...types, data: null }
  graphResult.value = ready ? graph : { ...graph, data: null }
}
async function loadTimeline(append = false) {
  const instance = selectedInstance.value?.instance_id
  const type = selectedTypeKey.value
  if (!instance || !type) return
  const ticket = ++activityRevision
  const previous = append ? timelineResult.value.data : null
  loadingActivity.value = true
  if (!previous) timelineResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  if (fixtureMode.value) {
    loadingActivity.value = false
    timelineResult.value = { state: ServiceStateEnum.Ready, data: objectExplorerFixtureTimeline(instance, type), message: '' }
    return
  }
  const params = { instance_id: instance, entity_type_key: type, event_type: 'all' }
  const cursor = previous?.next_cursor
  const result = cursor
    ? await requestJson<InstanceTimelineContract>('/api/cognitive/instance-graph/timeline?' + new URLSearchParams({ ...params, limit: String(activityPage.limit), cursor }))
    : await getInstanceTimeline({ ...params, limit: activityPage.limit })
  if (ticket !== activityRevision) return
  loadingActivity.value = false
  if (result.data && (result.data.instance_id !== instance || result.data.entity_type_key !== type)) {
    timelineResult.value = { state: ServiceStateEnum.Error, data: null, message: '活动与当前实例不匹配，请重试。' }
    return
  }
  if (previous && result.data) {
    // The server counts only the records after the cursor on subsequent calls.
    const seen = new Set(previous.events.map(event => event.id))
    const additions = result.data.events.filter(event => !seen.has(event.id))
    const events = [...previous.events, ...additions]
    const nextCursor = additions.length && result.data.next_cursor !== cursor ? result.data.next_cursor : null
    timelineResult.value = { ...result, data: { ...result.data, events, next_cursor: nextCursor, total: previous.total } }
    if (additions.length) activityPage.offset = Math.floor(previous.events.length / activityPage.limit) * activityPage.limit
  } else timelineResult.value = result
}
function openActivity() {
  detailView.value = 'activity'
  if (!timelineResult.value.data && !loadingActivity.value) void loadTimeline()
}

// Restore a list only on navigation. Retrying the requests must preserve live edits and focus.
watch([() => route.fullPath, context], ([path, workspace], [, previousWorkspace]) => {
  if (workspace !== previousWorkspace) results.clear()
  else if (currentList) {
    currentList.filters = { ...filters }
    currentList.pages = structuredClone(toRaw(listPages))
  }
  currentList = undefined
  pendingFocus = undefined
  sourceIds.value = undefined
  if (invalidLink.value) return
  if (selectedInstanceId.value) {
    const position = history.state?.oxOrigin
    if (position != null) {
      const origin = results.get(position)
      sourceIds.value = origin?.path === history.state.back && origin?.selection?.type === selectedTypeKey.value
        ? origin.selection.ids : new Set()
    }
    return
  }
  const position = history.state.position
  const saved = results.get(position)
  currentList = saved?.path === path ? saved : { path, filters: { ...defaultFilters }, pages: newListPages() }
  results.set(position, currentList)
  Object.assign(filters, currentList.filters)
  for (const key of Object.keys(currentList.pages) as (keyof typeof currentList.pages)[]) {
    Object.assign(listPages[key], currentList.pages[key])
  }
  pendingFocus = currentList.selection
}, { immediate: true })
watch([context, selectedTypeKey, invalidLink], () => {
  typeView.value = 'instances'
  void loadExplorer()
}, { immediate: true })
watch([selectedTypeKey, selectedInstanceId, context], () => {
  ++activityRevision
  loadingActivity.value = false
  fieldsPage.offset = relationsPage.offset = evidencePage.offset = activityPage.offset = 0
  notice.value = ''
  detailView.value = 'overview'
  timelineResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
})
watch([() => route.fullPath, combinedState], async (_, __, invalidate) => {
  if (combinedState.value !== ServiceStateEnum.Ready) return
  let cancelled = false
  invalidate(() => { cancelled = true })
  const saved = pendingFocus
  pendingFocus = undefined
  await nextTick()
  requestAnimationFrame(() => {
    if (cancelled) return
    if (saved) {
      const row = findRow(saved.type, saved.id)
      if (!row) return
      row.focus({ preventScroll: true })
      let host = row.parentElement
      while (host && !(host.scrollHeight > host.clientHeight && /auto|scroll/.test(getComputedStyle(host).overflowY))) host = host.parentElement
      ;(host || window).scrollBy(0, row.getBoundingClientRect().top - saved.top)
    } else if (selectedInstance.value) {
      const hero = page.value?.querySelector<HTMLElement>('.ox-instance-hero')
      hero?.focus({ preventScroll: true })
      page.value?.scrollIntoView({ block: 'start' })
    }
  })
}, { immediate: true, flush: 'post' })
onBeforeUnmount(() => { ++revision; ++activityRevision; window.clearTimeout(noticeTimer) })
</script>

<style lang="scss" scoped>
.ox-page { min-height: 100vh; overflow: auto; background: #f4f6f7; color: #20292e; font-family: "PingFang SC", "Microsoft YaHei", sans-serif; --ox-accent: #176a82; --ox-accent-soft: #eaf3f5; --ox-line: #dce2e5; --ox-muted: #68777f; }
.ox-topbar { position: sticky; top: 0; z-index: 20; min-height: 64px; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 6px 18px; padding: 0 24px; border-bottom: 1px solid var(--ox-line); background: rgba(255, 255, 255, .98); box-shadow: 0 1px 0 rgba(31, 44, 50, .02); }
.ox-top-actions { flex-wrap: wrap; padding-block: 5px; }
.ox-top-actions a { display: inline-flex; align-items: center; white-space: nowrap; text-decoration: none; }
.ox-identity { min-width: 0; display: flex; align-items: center; gap: 12px; }
.ox-mark { width: 34px; height: 34px; display: grid; grid-template-columns: repeat(2, 7px); grid-template-rows: repeat(2, 7px); place-content: center; gap: 3px; border: 1px solid #c7dce3; border-radius: 7px; background: var(--ox-accent-soft); }
.ox-mark i { border-radius: 2px; background: var(--ox-accent); }.ox-mark i:nth-child(2) { background: #c26a3d; }.ox-mark i:nth-child(3) { background: #4c8066; }.ox-mark i:nth-child(4) { background: #695e8f; }
.ox-kicker,.ox-intro-kicker,.ox-section-kicker,.ox-stage-label { color: #849198; font-size: 9px; font-weight: 800; letter-spacing: 0; }
.ox-breadcrumb { min-width: 0; display: flex; align-items: center; gap: 7px; margin-top: 2px; font-size: 12px; }.ox-breadcrumb button { padding: 0; border: 0; background: none; color: var(--ox-accent); cursor: pointer; }.ox-breadcrumb strong { max-width: 520px; overflow: hidden; color: #29343a; font-size: 15px; text-overflow: ellipsis; white-space: nowrap; }.ox-breadcrumb>span:not(.ox-sample-badge) { color: #9aa3a8; }
.ox-sample-badge { margin-left: 3px; padding: 2px 6px; border: 1px solid #e2c395; border-radius: 3px; background: #fff8e9; color: #865c27; font-size: 9px; font-weight: 700; }
.ox-top-actions,.ox-type-actions { display: flex; align-items: center; gap: 8px; }.ox-btn,.ox-icon-btn { min-height: 34px; border: 1px solid #c8d1d6; border-radius: 6px; background: #fff; color: #334149; font-size: 11px; font-weight: 700; cursor: pointer; }.ox-btn { padding: 7px 12px; }.ox-btn:hover,.ox-icon-btn:hover { border-color: #8fa7b1; }.ox-btn.primary { border-color: var(--ox-accent); background: var(--ox-accent); color: #fff; }.ox-btn.quiet { border-color: transparent; background: transparent; color: #5f6f77; }.ox-icon-btn { width: 34px; font-size: 15px; }
.ox-search-band { padding: 20px 24px 12px; border-bottom: 1px solid var(--ox-line); background: #fff; }.ox-explorer-intro { max-width: 1260px; display: flex; align-items: flex-end; justify-content: space-between; gap: 28px; margin: 0 auto 20px; }.ox-explorer-intro h1 { margin: 3px 0 0; color: #1f2a30; font-size: 28px; font-weight: 680; line-height: 1.2; }.ox-explorer-intro p { margin: 7px 0 0; color: #66757d; font-size: 12px; }.ox-intro-facts { display: flex; align-items: center; gap: 0; padding-bottom: 2px; }.ox-intro-facts span { min-width: 96px; padding: 2px 16px; border-left: 1px solid var(--ox-line); color: #7a878d; font-size: 10px; }.ox-intro-facts b { display: block; margin-bottom: 2px; color: #29363d; font-size: 15px; }
.ox-search-line { max-width: 1260px; display: grid; grid-template-columns: 116px minmax(280px, 1fr) 66px; margin: 0 auto; }.ox-search-line>select { padding: 0 11px; border: 1px solid #c4cdd2; border-right: 0; border-radius: 6px 0 0 6px; background: #f7f9fa; color: #46545c; font-size: 11px; font-weight: 700; }.ox-search-box { position: relative; }.ox-search-box>span { position: absolute; left: 13px; top: 50%; transform: translateY(-50%); color: #6f7d84; font-size: 17px; }.ox-search-box input { width: 100%; height: 43px; padding: 0 40px; border: 1px solid #c4cdd2; outline: none; color: #263239; font-size: 12px; }.ox-search-box input:focus { border-color: var(--ox-accent); box-shadow: inset 0 0 0 1px var(--ox-accent); }.ox-search-box button { position: absolute; right: 6px; top: 6px; width: 31px; height: 31px; border: 0; background: none; color: #728087; cursor: pointer; }.ox-search-submit { border: 1px solid var(--ox-accent); border-radius: 0 6px 6px 0; background: var(--ox-accent); color: #fff; font-size: 11px; font-weight: 800; cursor: pointer; }.ox-search-meta { max-width: 1260px; display: flex; align-items: center; gap: 14px; margin: 8px auto 0; color: #859198; font-size: 9px; }.ox-search-meta code { margin-left: auto; color: #8b744f; }.ox-search-meta .warn { margin-left: auto; color: #985a31; }
.ox-home-tabs { height: 48px; display: flex; align-items: end; gap: 4px; padding: 0 max(24px, calc((100% - 1260px) / 2)); border-bottom: 1px solid var(--ox-line); background: #fff; }.ox-home-tabs button,.ox-type-tabs button,.ox-instance-tabs button { height: 47px; padding: 0 15px; border: 0; border-bottom: 2px solid transparent; background: transparent; color: #64727a; font-size: 11px; font-weight: 750; cursor: pointer; }.ox-home-tabs button.active,.ox-type-tabs button.active,.ox-instance-tabs button.active { border-bottom-color: var(--ox-accent); color: var(--ox-accent); }.ox-home-tabs span,.ox-type-tabs span,.ox-instance-tabs span { margin-left: 5px; padding: 2px 6px; border-radius: 9px; background: #eef2f4; font-size: 9px; }
.ox-home-layout { max-width: 1308px; display: grid; grid-template-columns: 210px minmax(0, 1fr); gap: 28px; margin: 0 auto; padding: 24px 24px 48px; }.ox-facets { padding-right: 22px; border-right: 1px solid var(--ox-line); }.ox-facets header { display: flex; justify-content: space-between; margin: 2px 0 10px; color: #3f4d55; font-size: 11px; font-weight: 800; }.ox-facets header button { border: 0; background: none; color: var(--ox-accent); font-size: 10px; cursor: pointer; }.ox-facet { width: 100%; min-height: 36px; display: grid; grid-template-columns: 10px minmax(0, 1fr) auto; align-items: center; gap: 8px; padding: 7px 9px; border: 1px solid transparent; border-radius: 5px; background: transparent; color: #536169; text-align: left; font-size: 11px; cursor: pointer; }.ox-facet i { width: 7px; height: 7px; border-radius: 2px; background: #a5afb4; }.ox-facet b { color: #839097; font-size: 10px; }.ox-facet.active { border-color: #c9dde3; background: #edf5f7; color: #155d76; font-weight: 800; }.ox-facet.active i { background: var(--ox-accent); }.ox-facet-divider { height: 1px; margin: 16px 4px; background: var(--ox-line); }.ox-schema-link { width: 100%; display: grid; gap: 4px; padding: 11px; border: 1px solid var(--ox-line); border-radius: 6px; background: #fff; color: #3e4c54; text-align: left; cursor: pointer; }.ox-schema-link:hover { border-color: #a7b7bf; }.ox-schema-link span { font-size: 11px; font-weight: 800; }.ox-schema-link small { color: #7e8b92; font-size: 9px; line-height: 1.5; }
.ox-content,.ox-focus-content { min-width: 0; }.ox-section+.ox-section { margin-top: 30px; }.ox-section-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 14px; }.ox-section-head h2 { margin: 3px 0 0; color: #27343a; font-size: 18px; }.ox-section-head p { margin: 5px 0 0; color: #66757d; font-size: 11px; }.ox-section-head>span { color: #77868d; font-size: 10px; }.ox-type-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }.ox-type-card { min-height: 124px; display: grid; grid-template-columns: 46px minmax(0, 1fr) 62px; gap: 13px; align-items: start; padding: 16px; border: 1px solid var(--ox-line); border-radius: 7px; background: #fff; color: inherit; text-align: left; cursor: pointer; transition: border-color .14s, box-shadow .14s, transform .14s; }.ox-type-card:hover { border-color: #9eafb7; box-shadow: 0 8px 22px rgba(38, 52, 59, .08); transform: translateY(-1px); }.ox-type-icon { width: 44px; height: 44px; display: grid; place-items: center; border-radius: 7px; font-size: 11px; font-weight: 900; }.ox-type-icon.blue { background: #e4f0f4; color: #176b87; }.ox-type-icon.green { background: #e5f0e9; color: #2f6b4f; }.ox-type-icon.orange { background: #f5ebe3; color: #9b5a2e; }.ox-type-icon.violet { background: #ece9f4; color: #69558c; }.ox-type-icon.red { background: #f5e7e7; color: #994444; }.ox-type-icon.large { width: 56px; height: 56px; font-size: 14px; }.ox-type-icon.small { width: 25px; height: 25px; border-radius: 5px; font-size: 8px; }.ox-type-copy { min-width: 0; display: grid; align-content: start; }.ox-type-domain { color: #839097; font-size: 9px; font-weight: 700; }.ox-type-name { min-width: 0; display: flex; align-items: baseline; gap: 8px; margin-top: 3px; }.ox-type-name b { color: #263239; font-size: 13px; }.ox-type-name code { overflow: hidden; color: #839097; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }.ox-type-copy>small { min-height: 36px; margin-top: 7px; overflow: hidden; color: #64727a; font-size: 10px; line-height: 1.6; }.ox-type-count { height: 100%; display: grid; grid-template-rows: auto auto 1fr; justify-items: end; border-left: 1px solid #e6eaec; padding-left: 13px; color: #79868d; }.ox-type-count b { color: #26333a; font-size: 18px; line-height: 1; }.ox-type-count small { margin-top: 3px; font-size: 9px; }.ox-type-count i { align-self: end; color: var(--ox-accent); font-size: 17px; font-style: normal; }.ox-empty { min-height: 130px; display: grid; place-items: center; padding: 28px; border: 1px dashed #cbd4d8; border-radius: 7px; background: rgba(255,255,255,.72); color: #7c8a91; font-size: 11px; }
.ox-focus-content { max-width: 1260px; margin: 0 auto; padding: 24px 24px 48px; }.ox-type-hero,.ox-instance-hero { border: 1px solid var(--ox-line); background: #fff; }.ox-type-hero { display: flex; align-items: flex-start; justify-content: space-between; gap: 24px; padding: 22px; border-left: 5px solid var(--ox-accent); border-radius: 7px 7px 0 0; }.ox-type-hero-main { display: grid; grid-template-columns: 56px minmax(0, 1fr); gap: 15px; }.ox-stage-label { color: var(--ox-accent); }.ox-type-hero h1,.ox-instance-hero h1 { margin: 3px 0 0; color: #1f2a30; font-size: 23px; font-weight: 700; }.ox-type-key { display: block; margin-top: 2px; color: #77858c; font-size: 10px; }.ox-type-hero p { max-width: 720px; margin: 8px 0 0; color: #5f6e76; font-size: 11px; line-height: 1.65; }.ox-contract-strip { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 12px; }.ox-contract-strip span { padding: 5px 8px; border: 1px solid #e0e5e7; border-radius: 4px; background: #f8fafb; color: #6d7a81; font-size: 9px; }.ox-contract-strip b { color: #334149; }.ox-type-hero>.ox-type-actions { margin-top: 9px; }.ox-type-tabs,.ox-instance-tabs { height: 48px; display: flex; align-items: end; gap: 3px; margin-bottom: 18px; padding: 0 10px; border: 1px solid var(--ox-line); border-top: 0; background: #fff; }.ox-instance-directory { min-width: 0; }.ox-directory-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 14px; margin-bottom: 13px; }.ox-directory-head h2 { margin: 3px 0 0; color: #27343a; font-size: 17px; }.ox-directory-head p { margin: 4px 0 0; color: #69777f; font-size: 10px; }.ox-directory-head code { color: #7a878e; font-size: 9px; }.ox-filter-row { display: grid; grid-template-columns: minmax(220px, 1fr) 180px; gap: 9px; margin-bottom: 8px; }.ox-filter-row input,.ox-filter-row select { height: 38px; padding: 0 11px; border: 1px solid #c5ced3; border-radius: 6px; background: #fff; color: #46545c; font-size: 11px; }.ox-filter-row input:focus,.ox-filter-row select:focus { border-color: var(--ox-accent); outline: none; }.ox-result-line { display: flex; justify-content: space-between; gap: 12px; margin-bottom: 9px; color: #79868d; font-size: 9px; }.ox-result-line b { color: #334149; }.ox-relation-workspace { min-height: 420px; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); align-content: center; gap: 14px; padding: 40px; border: 1px solid var(--ox-line); border-radius: 7px; background-color: #fff; background-image: linear-gradient(#edf0f2 1px, transparent 1px), linear-gradient(90deg, #edf0f2 1px, transparent 1px); background-size: 24px 24px; }.ox-relation-workspace article,.ox-relation-center { min-height: 76px; padding: 12px; border: 1px solid #cbd3d7; border-radius: 7px; background: #fff; color: #344149; text-align: center; }.ox-relation-center { border-color: #7eafbf; background: #eff7f9; }.ox-relation-workspace b,.ox-relation-workspace span { display: block; }.ox-relation-workspace b { font-size: 11px; }.ox-relation-workspace span { margin-top: 5px; color: #718087; font-size: 9px; line-height: 1.5; }
.ox-instance-hero { padding: 22px 24px 18px; border-left: 5px solid var(--ox-accent); border-radius: 7px 7px 0 0; }.ox-instance-kicker { display: flex; align-items: center; gap: 7px; margin-bottom: 9px; color: #607078; font-size: 10px; font-weight: 800; }.ox-instance-title { display: flex; align-items: flex-start; justify-content: space-between; gap: 18px; }.ox-instance-title code { display: block; margin-top: 6px; color: #7e8b92; font-size: 10px; }.ox-instance-facts { display: flex; flex-wrap: wrap; gap: 22px; margin-top: 16px; padding-top: 14px; border-top: 1px solid var(--ox-line); color: #7c898f; font-size: 9px; }.ox-instance-facts span { min-width: 130px; }.ox-instance-facts b { display: block; margin-top: 4px; color: #3d4a52; font-size: 11px; }.ox-instance-facts b.good { color: #2f6b4f; }.ox-instance-facts b.warn { color: #9b5a2e; }.ox-instance-overview { display: grid; grid-template-columns: minmax(0, 1.55fr) minmax(260px, .72fr); gap: 14px; }.ox-panel { border: 1px solid var(--ox-line); border-radius: 7px; background: #fff; }.ox-panel>header { display: flex; align-items: center; justify-content: space-between; padding: 12px 14px; border-bottom: 1px solid var(--ox-line); background: #fafbfb; }.ox-panel h2 { margin: 0; font-size: 12px; }.ox-panel header span { color: #7f8c92; font-size: 9px; }.ox-panel-body { padding: 15px; }.ox-summary { margin: 0; color: #425159; font-size: 11px; line-height: 1.75; }.ox-key-facts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; margin-top: 14px; }.ox-key-facts div { min-height: 64px; padding: 11px; border: 1px solid #e2e7e9; border-radius: 6px; background: #fafbfb; }.ox-key-facts span { display: block; color: #7b898f; font-size: 9px; }.ox-key-facts b { display: block; margin-top: 5px; color: #314047; font-size: 11px; }.ox-context-list { display: grid; }.ox-context-list>span { display: grid; grid-template-columns: 88px minmax(0, 1fr); gap: 9px; padding: 9px 0; border-bottom: 1px solid #e9edef; color: #7e8b91; font-size: 9px; }.ox-context-list>span:last-child { border-bottom: 0; }.ox-context-list b { color: #3e4c54; text-align: right; word-break: break-word; }.ox-all-fields { margin-top: 14px; border: 1px solid var(--ox-line); border-radius: 7px; background: #fff; }.ox-all-fields summary { padding: 12px 14px; color: #46545c; font-size: 10px; font-weight: 800; cursor: pointer; }.ox-all-fields dl { display: grid; grid-template-columns: 140px minmax(0, 1fr); margin: 0; padding: 0 14px 12px; }.ox-all-fields dt,.ox-all-fields dd { margin: 0; padding: 10px 0; border-top: 1px solid #e9edef; font-size: 10px; }.ox-all-fields dt { color: #748188; }.ox-all-fields dd { color: #334149; font-weight: 700; }.ox-record-list { display: grid; gap: 9px; }.ox-record-list article { display: grid; grid-template-columns: 34px minmax(0, 1fr) auto; gap: 12px; align-items: start; padding: 13px 14px; border: 1px solid var(--ox-line); border-radius: 7px; background: #fff; }.ox-record-list i { width: 34px; height: 34px; display: grid; place-items: center; border-radius: 6px; background: #edf4f6; color: var(--ox-accent); font-size: 9px; font-style: normal; font-weight: 900; }.ox-record-list h3 { margin: 0; color: #344149; font-size: 11px; }.ox-record-list p { margin: 5px 0 0; color: #64727a; font-size: 10px; }.ox-record-list code { color: #78868d; font-size: 9px; }.ox-timeline { position: relative; padding: 16px 18px 5px 35px; }.ox-timeline:before { content: ""; position: absolute; left: 22px; top: 20px; bottom: 20px; width: 1px; background: #c9d2d6; }.ox-timeline article { position: relative; padding: 0 0 17px 11px; }.ox-timeline article:before { content: ""; position: absolute; left: -17px; top: 4px; width: 8px; height: 8px; border: 2px solid #fff; border-radius: 50%; background: var(--ox-accent); box-shadow: 0 0 0 1px #a4b8c0; }.ox-timeline time { color: #7d8a90; font-size: 9px; }.ox-timeline b { display: block; margin-top: 4px; color: #38464e; font-size: 11px; }.ox-timeline p { margin: 4px 0 0; color: #627078; font-size: 10px; }.ox-toast { position: fixed; right: 20px; bottom: 20px; z-index: 60; padding: 10px 13px; border-radius: 6px; background: #26343b; color: #fff; box-shadow: 0 10px 26px rgba(25, 34, 39, .18); font-size: 10px; }
@media (max-width: 1040px) { .ox-home-layout { grid-template-columns: 180px minmax(0, 1fr); gap: 20px; }.ox-type-grid { grid-template-columns: 1fr; }.ox-intro-facts span { min-width: 82px; padding: 2px 11px; } }
@media (max-width: 720px) { .ox-topbar { padding: 0 12px; }.ox-top-actions .quiet { display: inline-flex; }.ox-kicker { display: none; }.ox-search-band { padding: 16px 12px 10px; }.ox-explorer-intro { display: grid; gap: 13px; margin-bottom: 16px; }.ox-explorer-intro h1 { font-size: 23px; }.ox-intro-facts { justify-content: stretch; }.ox-intro-facts span { min-width: 0; flex: 1; padding-left: 10px; }.ox-search-line { grid-template-columns: 84px minmax(0, 1fr) 48px; }.ox-search-meta>span:first-child { display: none; }.ox-search-meta code { margin-left: 0; }.ox-home-tabs { padding: 0 12px; overflow: auto; }.ox-home-layout { grid-template-columns: 1fr; padding: 18px 12px 32px; }.ox-facets { display: none; }.ox-type-card { grid-template-columns: 42px minmax(0, 1fr) 52px; padding: 13px; }.ox-focus-content { padding: 16px 12px 32px; }.ox-type-hero { display: grid; padding: 17px 14px; }.ox-type-hero-main { grid-template-columns: 46px minmax(0, 1fr); }.ox-type-icon.large { width: 46px; height: 46px; }.ox-filter-row { grid-template-columns: 1fr; }.ox-directory-head { display: grid; }.ox-directory-head code { overflow-wrap: anywhere; }.ox-instance-title { display: grid; }.ox-instance-overview { grid-template-columns: 1fr; }.ox-key-facts { grid-template-columns: 1fr; }.ox-record-list article { grid-template-columns: 30px minmax(0, 1fr); }.ox-record-list code { grid-column: 2; }.ox-relation-workspace { grid-template-columns: 1fr; padding: 18px; }.ox-breadcrumb strong { max-width: 210px; }.ox-sample-badge { flex-shrink: 0; } }
.ox-page { --ink: #20292e; --line: var(--ox-line); --muted: var(--ox-muted); --graph: var(--ox-accent); --paper: #fff; }
.ox-relation-workspace > .pager, .ox-page-note { grid-column: 1 / -1; }
.ox-page-note { color: var(--ox-muted); font-size: 12px; }
.ox-panel > .pager, .ox-all-fields > .pager, .ox-panel > .ox-btn, .ox-panel > .ox-page-note { margin: 0 12px 12px; }
.ox-search-meta { flex-wrap: wrap; }
.ox-type-actions { flex-wrap: wrap; min-width: 0; }
.ox-type-actions select { max-width: min(100%, 280px); text-overflow: ellipsis; }
.ox-instance-hero:focus { outline: none; }
.ox-mobile-group.ox-btn { display: none; }
@media (max-width: 720px) {
  .ox-mobile-group.ox-btn { display: flex; width: 100%; min-height: 40px; height: auto; justify-content: space-between; gap: 12px; }
  .ox-mobile-group span { min-width: 0; white-space: normal; text-align: left; }
  .ox-breadcrumb { flex-wrap: wrap; }
  .ox-identity, .ox-instance-title > div, .ox-instance-directory, .ox-instance-overview > * { min-width: 0; overflow-wrap: anywhere; }
  .ox-page { overflow-wrap: anywhere; }
  .ox-type-tabs, .ox-instance-tabs { overflow: auto; padding-inline: 4px; }
  .ox-instance-tabs button, .ox-type-tabs button { white-space: nowrap; padding-inline: 8px; }
  .ox-instance-tabs span { margin-left: 2px; }
  .ox-instance-hero { padding: 16px 14px; }
  .ox-instance-facts { gap: 10px 14px; }
  .ox-instance-title .ox-type-actions { justify-content: flex-start; }
  .ox-type-actions select { width: 100%; }
  .ox-panel header { flex-wrap: wrap; }
  .ox-instance-title, .ox-instance-overview { grid-template-columns: minmax(0, 1fr); }
}
</style>
