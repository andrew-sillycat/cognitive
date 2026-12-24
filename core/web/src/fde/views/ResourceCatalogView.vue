<template>
  <section class="resource-catalog-page">
    <header class="page-header">
      <div>
        <h1>{{ t('cognitive.nav.shell.resources') }}</h1>
        <p>从一个入口管理数据源、API、MCP、工具与 Skill；连接、同步和治理属于具体资源。</p>
      </div>
      <div class="header-actions">
        <router-link :to="{ name: 'CognitiveDataSourceWorkbench', query: workspaceQuery(route.query) }">数据接入</router-link>
        <router-link :to="{ name: 'CognitiveAssetMarket', query: workspaceQuery(route.query) }">资产市场</router-link>
        <n-button secondary :loading="catalogLoading" @click="loadCatalog">↻ 刷新</n-button>
        <n-dropdown trigger="click" :options="addResourceOptions" @select="handleAddResource">
          <n-button type="primary">＋ 添加资源</n-button>
        </n-dropdown>
      </div>
    </header>

    <div class="registry-strip" aria-label="资源目录数据来源">
      <div v-for="source in registrySources" :key="source.key" class="registry-source" :class="{ muted: !source.ready }">
        <span :class="['source-dot', source.ready ? 'ready' : 'waiting']"></span>
        <span><b>{{ sourceLabel(source.key) }}</b><small>{{ source.message || `${source.count} 项已登记` }}</small></span>
      </div>
    </div>

    <section class="catalog-workspace" aria-label="资源列表">
      <div class="catalog-toolbar">
        <div class="type-control">
          <span class="control-label">资源类型</span>
          <div class="type-segments" role="group" aria-label="资源类型筛选">
            <button
              v-for="type in resourceTypes"
              :key="type.key"
              type="button"
              :class="{ active: activeType === type.key }"
              @click="activeType = type.key">
              {{ type.label }}<small>{{ type.count == null ? '—' : type.count }}</small>
            </button>
          </div>
        </div>
        <n-input
          v-model:value="searchQuery"
          class="catalog-search"
          clearable
          size="small"
          placeholder="搜索名称、连接地址或技术类型" />
        <n-select
          v-model:value="statusFilter"
          class="status-select"
          size="small"
          :options="statusOptions" />
        <span class="result-count">{{ resultCountLabel }}</span>
      </div>

      <section v-if="activeType === 'capability'" class="provider-block" aria-label="任务模型">
        <div class="provider-head">
          <h2>任务模型</h2>
          <span>{{ capabilityProviders.length }} 个已装配算子</span>
        </div>
        <div v-if="providersLoading" class="provider-empty">正在读取算子状态…</div>
        <div v-else-if="!capabilityProviders.length" class="provider-empty">当前环境未装配任务模型算子。</div>
        <div v-else class="provider-list">
          <div v-for="p in providerPage.items" :key="p.ref" class="provider-row">
            <span :class="['provider-state', p.state]">{{ providerStateLabel(p.state) }}</span>
            <span class="provider-name"><b>{{ providerLabel(p.ref) }}</b><small>{{ p.ref }}</small></span>
            <span class="provider-note">{{ p.note || '—' }}</span>
          </div>
          <ListPagination v-bind="providerPage.controls" label="任务模型算子分页" />
        </div>
      </section>

      <ServiceGapState
        v-if="catalogResult.state !== ServiceStateEnum.Ready"
        :state="catalogResult.state"
        :message="catalogResult.message"
        @retry="loadCatalog" />

      <template v-else>
        <n-empty v-if="!filteredItems.length" class="catalog-empty" :description="emptyDescription">
          <template v-if="!searchQuery && statusFilter === 'all'" #extra>
            <n-dropdown trigger="click" :options="addResourceOptions" @select="handleAddResource">
              <n-button size="small" type="primary">添加第一个资源</n-button>
            </n-dropdown>
          </template>
        </n-empty>

        <div v-else class="resource-table-wrap">
          <table class="resource-table">
            <thead>
              <tr>
                <th>资源</th>
                <th>实现与版本</th>
                <th>权限边界</th>
                <th>内容规模</th>
                <th>状态</th>
                <th aria-label="操作"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in visibleItems" :key="item.id" tabindex="0" @click="openResource(item)" @keydown.enter="openResource(item)">
                <td>
                  <div class="resource-identity">
                    <span :class="['resource-icon', item.type]">{{ resourceIcon(item.type) }}</span>
                    <span><b>{{ item.name }}</b><small>{{ resourceTypeLabel(item.type) }} · {{ item.subtype || '—' }}</small></span>
                  </div>
                </td>
                <td><b class="cell-primary">{{ implementationLabel(item) }}</b><small class="cell-secondary">{{ item.version || '版本未声明' }} · {{ item.updated_at || '尚未刷新' }}</small></td>
                <td><span class="access-badge">{{ resourceAccessLabel(item) }}</span></td>
                <td><b class="cell-primary">{{ resourceScale(item) }}</b><small v-if="item.type === 'data'" class="cell-secondary">{{ item.field_count }} 字段 · {{ item.mapped_count }} 已映射</small><small v-else class="cell-secondary">{{ item.lifecycle_stage || '未声明阶段' }} · {{ item.sources.join(' + ') }}</small></td>
                <td><span :class="['status-badge', statusTone(item.status)]">{{ statusLabel(item.status) }}</span></td>
                <td><button class="row-open" type="button" title="查看资源详情" aria-label="查看资源详情" @click.stop="openResource(item)">›</button></td>
              </tr>
            </tbody>
          </table>
        </div>

        <ListPagination
          v-if="filteredItems.length"
          v-model:offset="pageOffset"
          v-model:limit="pageSize"
          class="catalog-pagination"
          :total="filteredItems.length"
          label="资源目录分页" />
      </template>
    </section>

    <n-drawer v-model:show="drawerVisible" :width="'min(760px, 100vw)'" placement="right">
      <n-drawer-content closable>
        <template #header>
          <div class="drawer-title">
            <span>BUSINESS RESOURCE</span>
            <b>{{ selectedItem?.name || '资源详情' }}</b>
          </div>
        </template>

        <div v-if="selectedItem" class="drawer-content">
          <div class="drawer-status-row">
            <span :class="['status-badge', statusTone(selectedItem.status)]">{{ statusLabel(selectedItem.status) }}</span>
            <code>{{ selectedItem.resource_ref }}</code>
          </div>

          <nav class="detail-tabs" aria-label="资源详情页签">
            <button v-for="tab in detailTabs" :key="tab.key" type="button" :class="{ active: detailTab === tab.key }" @click="detailTab = tab.key">{{ tab.label }}</button>
          </nav>

          <template v-if="detailTab === 'overview'">
            <dl class="resource-facts">
              <div><dt>资源类型</dt><dd>{{ resourceTypeLabel(selectedItem.type) }} / {{ selectedItem.subtype || '—' }}</dd></div>
              <div><dt>实现引用</dt><dd>{{ implementationLabel(selectedItem) }}</dd></div>
              <div><dt>访问边界</dt><dd>{{ resourceAccessLabel(selectedItem) }}</dd></div>
              <div><dt>状态原因</dt><dd>{{ selectedItem.status_reason || '运行时已登记' }}</dd></div>
            </dl>
            <section class="drawer-section"><header><h2>资源边界</h2></header><p class="detail-copy">资源是唯一管理入口。连接、数据对象、调度和治理状态均附着在当前资源上，不再拆成平级导航。</p></section>
          </template>

          <section v-else-if="detailTab === 'connection' || detailTab === 'implementation'" class="drawer-section">
            <header><h2>{{ selectedItem.type === 'data' ? '连接' : '实现契约' }}</h2><span>{{ selectedItem.version || '未版本化' }}</span></header>
            <dl class="resource-facts detail-facts"><div><dt>连接 / 实现</dt><dd>{{ implementationLabel(selectedItem) }}</dd></div><div><dt>凭据</dt><dd>托管引用 · 不显示密钥</dd></div><div><dt>Owner</dt><dd>{{ selectedItem.owner_ref || '未声明' }}</dd></div><div><dt>状态</dt><dd>{{ statusLabel(selectedItem.status) }}</dd></div></dl>
            <div class="detail-actions"><n-button v-if="selectedItem.type === 'data'" type="primary" @click="goDataSourceAccess">编辑连接</n-button><n-button @click="loadCatalog">重新检查</n-button></div>
          </section>

          <section v-else-if="detailTab === 'objects'" class="drawer-section">
            <header><h2>数据对象</h2><span>{{ selectedItem.object_count }}</span></header>
            <div v-if="detailResult.state === ServiceStateEnum.Loading" class="drawer-loading"><n-spin size="small" /> 加载详情</div>
            <div v-else-if="detailResult.state !== ServiceStateEnum.Ready" class="drawer-inline-state">{{ detailStateLabel }}</div>
            <div v-else-if="detailObjects.length" class="object-list"><div v-for="object in objectPage.items" :key="object.name"><span><b>{{ object.label || object.name }}</b><small>{{ object.name }}</small></span><em>{{ object.fields.length }} 字段</em></div></div>
            <p v-else class="drawer-inline-state">当前资源尚未扫描出数据对象。</p>
            <ListPagination v-bind="objectPage.controls" label="资源数据对象分页" />
          </section>

          <section v-else-if="detailTab === 'schedule'" class="drawer-section">
            <header><h2>同步与调度</h2><span>按当前资源过滤</span></header><p class="detail-copy">在这里维护当前资源的全量、增量、CDC 与触发计划；跨资源状态统一进入“运行”。</p><div class="detail-actions"><n-button type="primary" @click="goRuns">查看该资源运行</n-button><n-button @click="goRuns">新建调度</n-button></div>
          </section>

          <section v-else-if="detailTab === 'profile'" class="drawer-section">
            <header><h2>元数据画像</h2><span>Schema Revision</span></header><p class="detail-copy">字段类型、空值率、唯一度、样例值和主键候选绑定当前资源版本。</p><div class="detail-actions"><n-button type="primary" @click="goMetadata">查看画像</n-button></div>
          </section>

          <section v-else-if="detailTab === 'lineage'" class="drawer-section">
            <header><h2>质量与血缘</h2><span>服务边界</span></header><p class="drawer-inline-state">当前聚合接口尚未返回质量规则和血缘投影；页面不会补造关系。</p>
          </section>

          <section v-else class="drawer-section">
            <header><h2>权限与使用</h2><span>{{ selectedItem.type === 'data' ? permissionItems.length : selectedItem.action_refs.length }}</span></header>
            <div v-if="selectedItem.type === 'data' && permissionsResult.state === ServiceStateEnum.Loading" class="drawer-loading"><n-spin size="small" /> 加载权限</div>
            <div v-else-if="selectedItem.type === 'data' && permissionsResult.state !== ServiceStateEnum.Ready" class="drawer-inline-state">权限服务尚未返回可用投影。</div>
            <div v-else-if="selectedItem.type === 'data' && permissionItems.length" class="permission-list"><div v-for="permission in permissionPage.items" :key="`${permission.role}-${permission.level}`"><b>{{ permission.role }}</b><span>{{ permission.level }}</span><small>{{ permission.expires || '长期有效' }}</small></div></div>
            <div v-else-if="selectedItem.type !== 'data' && selectedItem.action_refs.length" class="permission-list"><div v-for="action in actionPage.items" :key="action"><b>{{ action }}</b><span>Ontology</span><small>声明引用</small></div></div>
            <p v-else class="drawer-inline-state">当前资源没有附加权限或使用关系。</p>
            <ListPagination v-if="selectedItem.type === 'data'" v-bind="permissionPage.controls" label="资源权限分页" />
            <ListPagination v-else v-bind="actionPage.controls" label="资源使用关系分页" />
          </section>
        </div>
      </n-drawer-content>
    </n-drawer>

    <n-modal v-model:show="addModalVisible" preset="card" title="添加资源声明" class="add-resource-modal" style="width:min(560px, 94vw)">
      <div class="add-resource-form">
        <label><span>资源类型</span><n-select v-model:value="addKind" :options="declarationTypeOptions" disabled /></label>
        <label><span>资源名称</span><n-input v-model:value="addDraft.name" placeholder="例如：指标查询 API" /></label>
        <label><span>实现引用</span><n-input v-model:value="addDraft.reference" :placeholder="`${addKind}://name@version`" /></label>
        <label><span>Owner</span><n-input v-model:value="addDraft.owner" placeholder="负责维护和解释该资源的团队" /></label>
        <label class="wide"><span>业务说明</span><n-input v-model:value="addDraft.description" type="textarea" placeholder="说明资源提供什么能力、谁可以使用" /></label>
        <p>当前资源注册接口尚未开放写入；确认后只创建本地草稿，不会伪装成已登记资源。</p>
      </div>
      <template #footer><div class="modal-actions"><n-button @click="addModalVisible = false">取消</n-button><n-button type="primary" @click="saveLocalResourceDraft">创建本地草稿</n-button></div></template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { useLocalList } from '../composables/useLocalList'
import { t } from '@dintal/i18n'
import { NButton, NDrawer, NDrawerContent, NDropdown, NEmpty, NInput, NModal, NSelect, NSpin, useMessage } from 'naive-ui'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDatasourceDetail, getDatasourcePermissions, requestJson } from '../api/businessMap.api'
import { getBusinessResources } from '../api/businessResource.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import ListPagination from '../components/ListPagination.vue'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  ServiceStateEnum,
  type ServiceResult,
  type BusinessResourceCatalogContract,
  type BusinessResourceCatalogItem,
  type DatasourceDetailContract,
  type DatasourceObjectContract,
  type DatasourcePermissionContract,
  type DatasourcePermissionsContract
} from '../types'

type ResourceType = 'data' | 'api' | 'mcp' | 'tool' | 'skill'
type ResourceFilter = 'all' | 'data' | 'service' | 'capability'
type ResourceDetailTab = 'overview' | 'connection' | 'objects' | 'schedule' | 'profile' | 'lineage' | 'implementation' | 'access'

interface CapabilityProviderItem {
  ref: string
  state: string
  runtime_available: boolean
  sample_available: boolean
  note?: string
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const catalogResult = ref<ServiceResult<BusinessResourceCatalogContract>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const detailResult = ref<ServiceResult<DatasourceDetailContract>>({ state: ServiceStateEnum.Empty, data: null, message: '' })
const permissionsResult = ref<ServiceResult<DatasourcePermissionsContract>>({ state: ServiceStateEnum.Empty, data: null, message: '' })
const catalogLoading = ref(true)
const activeType = ref<ResourceFilter>('all')
const searchQuery = ref('')
const statusFilter = ref('all')
const pageOffset = ref(0)
const pageSize = ref(10)
const drawerVisible = ref(false)
const selectedItem = ref<BusinessResourceCatalogItem | null>(null)
const detailTab = ref<ResourceDetailTab>('overview')
const addModalVisible = ref(false)
const addKind = ref<Exclude<ResourceType, 'data'>>('api')
const addDraft = reactive({ name: '', reference: '', owner: '', description: '' })
const localDrafts = ref<BusinessResourceCatalogItem[]>([])
let catalogRequestSequence = 0
let detailRequestSequence = 0

// V2 目录分段:底层资源类型(data/api/mcp/tool/skill)合并为三类 catalog。
const segmentMeta: Record<Exclude<ResourceFilter, 'all'>, { label: string; icon: string; types: ResourceType[] }> = {
  data: { label: '数据', icon: '数', types: ['data'] },
  service: { label: '服务', icon: 'API', types: ['api', 'mcp'] },
  capability: { label: '能力', icon: 'S', types: ['tool', 'skill'] }
}

const addResourceOptions = [
  { label: '数据库', key: 'database' },
  { label: 'Excel / 文件', key: 'file' },
  { label: 'API', key: 'api' },
  { label: 'MCP', key: 'mcp' },
  { label: '工具', key: 'tool' },
  { label: 'Skill', key: 'skill' }
]
const declarationTypeOptions = [
  { label: 'API', value: 'api' },
  { label: 'MCP', value: 'mcp' },
  { label: '工具', value: 'tool' },
  { label: 'Skill', value: 'skill' }
]

const detailTabs = computed<Array<{ key: ResourceDetailTab; label: string }>>(() => selectedItem.value?.type === 'data'
  ? [
      { key: 'overview', label: '概览' },
      { key: 'connection', label: '连接' },
      { key: 'objects', label: '数据对象' },
      { key: 'schedule', label: '同步与调度' },
      { key: 'profile', label: '元数据画像' },
      { key: 'lineage', label: '质量与血缘' },
      { key: 'access', label: '权限与使用' }
    ]
  : [
      { key: 'overview', label: '概览' },
      { key: 'implementation', label: '实现契约' },
      { key: 'access', label: '权限与使用' }
    ])

const statusOptions = [
  { label: '全部状态', value: 'all' },
  { label: '可使用', value: 'ready' },
  { label: '准备中', value: 'preparing' },
  { label: '不可用', value: 'unavailable' },
  { label: '异常', value: 'error' },
  { label: '已弃用', value: 'deprecated' }
]

const catalogItems = computed(() => [...(catalogResult.value.data?.items ?? []), ...localDrafts.value])
const resourceTypes = computed(() => [
  { key: 'all' as const, label: '全部', icon: '全', count: catalogItems.value.length },
  ...(Object.keys(segmentMeta) as Array<keyof typeof segmentMeta>).map((key) => ({ key, label: segmentMeta[key].label, icon: segmentMeta[key].icon, count: catalogItems.value.filter(item => segmentMeta[key].types.includes(item.type)).length }))
])
const filteredItems = computed(() => catalogItems.value.filter((item) => {
  if (activeType.value !== 'all' && !segmentMeta[activeType.value].types.includes(item.type)) return false
  if (statusFilter.value !== 'all' && item.status !== statusFilter.value) return false
  const keyword = searchQuery.value.trim().toLowerCase()
  if (!keyword) return true
  return [item.name, item.description, item.resource_ref, item.location, item.type, item.subtype, item.owner_ref, item.implementation_ref].filter(Boolean).join(' ').toLowerCase().includes(keyword)
}))
const visibleItems = computed(() => {
  return filteredItems.value.slice(pageOffset.value, pageOffset.value + pageSize.value)
})
const activeTypeTotal = computed(() => {
  const key = activeType.value
  if (key === 'all') return catalogItems.value.length
  return catalogItems.value.filter(item => segmentMeta[key].types.includes(item.type)).length
})
const resultCountLabel = computed(() => `${filteredItems.value.length} / ${activeTypeTotal.value}`)
const emptyDescription = computed(() => {
  if (searchQuery.value || statusFilter.value !== 'all') return '没有匹配的资源'
  const key = activeType.value
  if (key === 'all') return '当前目录中没有资源'
  return `当前目录中没有${segmentMeta[key].label}资源`
})
const registrySources = computed(() => catalogResult.value.data?.sources ?? [])
const detailObjects = computed<DatasourceObjectContract[]>(() => detailResult.value.data?.objects ?? detailResult.value.data?.topics ?? [])
const permissionItems = computed<DatasourcePermissionContract[]>(() => permissionsResult.value.data?.permissions ?? [])
const objectPage = useLocalList(() => detailObjects.value, () => selectedItem.value?.id)
const permissionPage = useLocalList(() => permissionItems.value, () => selectedItem.value?.id)
const actionPage = useLocalList(() => selectedItem.value?.action_refs ?? [], () => selectedItem.value?.id)
const detailStateLabel = computed(() => detailResult.value.state === ServiceStateEnum.Gap ? '数据源详情接口尚未返回。' : detailResult.value.message || '暂时无法读取资源详情。')

watch([activeType, searchQuery, statusFilter], () => { pageOffset.value = 0 })
watch(() => filteredItems.value.length, (total) => {
  if (pageOffset.value < total) return
  pageOffset.value = total ? Math.floor((total - 1) / pageSize.value) * pageSize.value : 0
})
// 目录分段与深链同步:?type=data/service/capability
watch(() => route.query.type, (value) => {
  const key = Array.isArray(value) ? value[0] : value
  activeType.value = key === 'data' || key === 'service' || key === 'capability' ? key : 'all'
}, { immediate: true })
watch(activeType, (value) => {
  const query = { ...route.query }
  if (value === 'all') delete query.type
  else query.type = value
  void router.replace({ name: 'CognitiveResourceCatalog', query })
})
onMounted(() => { void loadCatalog(); void loadCapabilityProviders() })

const capabilityProviders = ref<CapabilityProviderItem[]>([])
const providerPage = useLocalList(() => capabilityProviders.value, () => activeType.value)
const providersLoading = ref(false)
const providerNames: Record<string, string> = {
  'document.extract@1': 'Schema 候选抽取',
  'document.parse@1': '文档解析',
  'document.ocr@1': 'OCR 识别'
}
function providerLabel(ref: string): string { return providerNames[ref] || ref }
function providerStateLabel(state: string): string {
  if (state === 'ready') return '已连接'
  if (state === 'conditional') return '待接入'
  return '未接入'
}
async function loadCapabilityProviders(): Promise<void> {
  providersLoading.value = true
  const result = await requestJson<{ providers: CapabilityProviderItem[] }>('/api/cognitive/capabilities/providers')
  capabilityProviders.value = result.state === ServiceStateEnum.Ready && result.data ? result.data.providers ?? [] : []
  providersLoading.value = false
}

async function loadCatalog(): Promise<void> {
  const requestSequence = ++catalogRequestSequence
  catalogLoading.value = true
  catalogResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  const result = await getBusinessResources()
  if (requestSequence !== catalogRequestSequence) return
  catalogResult.value = result
  catalogLoading.value = false
}

async function openResource(item: BusinessResourceCatalogItem): Promise<void> {
  selectedItem.value = item
  detailTab.value = 'overview'
  drawerVisible.value = true
  const requestSequence = ++detailRequestSequence
  if (item.type !== 'data' || !item.data_source_id) {
    detailResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
    permissionsResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
    return
  }
  detailResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  permissionsResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  const [detail, permissions] = await Promise.all([getDatasourceDetail(item.data_source_id), getDatasourcePermissions(item.data_source_id)])
  if (requestSequence !== detailRequestSequence) return
  detailResult.value = detail
  permissionsResult.value = permissions
}

// 取用轴的数据源类条目不自绘接入表单，一律跳供给轴工作台（AC-B1），并携共享 datasource_id 上下文（AC-B2）。
function workbenchQuery(seg: 'connect' | 'schedule' | 'profile'): Record<string, string> {
  const id = selectedItem.value?.data_source_id
  return id ? { datasource_id: id, src: id, seg } : { seg }
}

function goDataSourceAccess(): void {
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('connect') })
}

function goMetadata(): void {
  if (!selectedItem.value?.data_source_id) return
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('profile') })
}

function goRuns(): void {
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('schedule') })
}

function handleAddResource(key: string | number): void {
  const selected = String(key)
  if (selected === 'database' || selected === 'file') {
    selectedItem.value = null
    void router.push({ name: 'CognitiveDataSourceWorkbench', query: { seg: 'connect', add: selected } })
    return
  }
  if (!['api', 'mcp', 'tool', 'skill'].includes(selected)) return
  addKind.value = selected as Exclude<ResourceType, 'data'>
  Object.assign(addDraft, { name: '', reference: '', owner: '', description: '' })
  addModalVisible.value = true
}

function saveLocalResourceDraft(): void {
  const name = addDraft.name.trim()
  const reference = addDraft.reference.trim()
  const owner = addDraft.owner.trim()
  if (!name || !reference || !owner) {
    message.warning('请填写资源名称、实现引用和 Owner')
    return
  }
  const draft: BusinessResourceCatalogItem = {
    id: `local-${Date.now()}`,
    name,
    description: addDraft.description.trim() || '尚未提交 Resource Registry 的本地草稿。',
    type: addKind.value,
    subtype: addKind.value,
    resource_ref: reference,
    implementation_ref: reference,
    version: 'local-draft',
    status: 'preparing',
    status_reason: '本地草稿，尚未提交 Resource Registry',
    lifecycle_stage: 'register',
    owner_ref: owner,
    access_mode: 'restricted',
    access_roles: [],
    action_refs: [],
    sources: ['local_draft'],
    object_count: 0,
    field_count: 0,
    mapped_count: 0,
    updated_at: '刚刚'
  }
  localDrafts.value.unshift(draft)
  activeType.value = addKind.value === 'api' || addKind.value === 'mcp' ? 'service' : 'capability'
  addModalVisible.value = false
  message.success('已创建本地资源草稿；未写入 Registry')
  void openResource(draft)
}

function resourceIcon(type: string): string {
  return ({ data: 'DATA', api: 'API', mcp: 'MCP', tool: 'TOOL', skill: 'SKILL' } as Record<string, string>)[type] ?? 'RESOURCE'
}

function resourceTypeLabel(type: string): string {
  return ({ data: '数据', api: 'API', mcp: 'MCP', tool: '工具', skill: 'Skill' } as Record<string, string>)[type] ?? type
}

function sourceLabel(key: string): string {
  return ({ ontology: 'Ontology Registry', data_registry: 'Data Source Registry', runtime: 'Runtime Resource Registry' } as Record<string, string>)[key] ?? key
}

function statusLabel(status: string): string {
  return ({ ready: '可使用', preparing: '准备中', unavailable: '不可用', error: '异常', deprecated: '已弃用', bound: '已绑定', auto: '自动归类', pending: '待人裁', unknown: '待定', content_required: '需补正文' } as Record<string, string>)[status] ?? status
}

function statusTone(status: string): string {
  return status === 'ready' || status === 'bound' || status === 'auto' || status === 'confirmed' ? 'ready' : status === 'error' || status === 'rejected' ? 'error' : 'pending'
}

function resourceAccessLabel(item: BusinessResourceCatalogItem): string {
  const mode = ({ public: '公开', internal: '内部', restricted: '受限', readwrite: '受控读写', read: '只读', schema: '仅结构' } as Record<string, string>)[item.access_mode || '']
  const roles = item.access_roles.length ? ` · ${item.access_roles.join('、')}` : ''
  return (mode || '未声明') + roles
}

function implementationLabel(item: BusinessResourceCatalogItem): string {
  return item.implementation_ref || item.connector_ref || item.location || '运行时引用未声明'
}

function resourceScale(item: BusinessResourceCatalogItem): string {
  if (item.type !== 'data') return item.action_refs.length ? `${item.action_refs.length} 个动作引用` : '目录资源'
  return `${item.object_count} 个对象`
}
</script>

<style lang="scss" scoped>
.resource-catalog-page {
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: 20px 28px 24px;
  color: var(--ink);
}
.page-header { display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 12px 20px; margin-bottom: 14px; }
.page-header h1 { margin: 0 0 4px; color: var(--ink); font: 700 22px/1.2 system-ui, sans-serif; letter-spacing: 0; }
.page-header p { max-width: 720px; margin: 0; color: var(--muted); font-size: 12.5px; line-height: 1.55; }
.header-actions { display: flex; align-items: center; flex-wrap: wrap; flex: 0 0 auto; max-width: 100%; gap: 8px; }
.header-actions a { padding: 7px 6px; color: var(--source, #225bda); font-size: 13px; text-decoration: none; white-space: nowrap; }
.header-actions a:hover { text-decoration: underline; }

.registry-strip { min-height: 48px; display: flex; align-items: center; flex-wrap: wrap; gap: 16px; margin-bottom: 12px; padding: 8px 14px; border: 1px solid var(--line, #dce3e6); border-radius: 10px; background: var(--panel, #ffffff); }
.registry-source { min-width: 0; display: flex; align-items: center; gap: 8px; }
.registry-source > span:last-child { min-width: 0; }
.registry-source b { display: block; color: var(--ink); font-size: 12px; font-weight: 660; }
.registry-source small { display: block; margin-top: 2px; color: var(--muted); font-size: 11px; }
.registry-source.muted { opacity: .74; }
.registry-separator { width: 1px; height: 26px; background: var(--line, #dde3e5); }
.source-dot { width: 7px; height: 7px; flex: 0 0 7px; border-radius: 50%; background: #a39c94; box-shadow: 0 0 0 3px rgba(163, 156, 148, .12); }
.source-dot.ready { background: #16a34a; box-shadow: 0 0 0 3px rgba(22, 163, 74, .14); }
.source-dot.loading { background: #2563eb; animation: pulse 1.2s ease-in-out infinite; }
.source-dot.error { background: #dc2626; }

.catalog-workspace { flex: 1; display: flex; flex-direction: column; min-height: 0; overflow: hidden; border: 1px solid var(--line, #dfe5ef); border-radius: 12px; background: var(--panel, #fff); }
.catalog-toolbar { min-height: 56px; display: flex; align-items: center; gap: 10px; padding: 10px 14px; border-bottom: 1px solid var(--line, #dfe5ef); background: var(--panel, #fff); }
.type-control { min-width: 0; display: flex; align-items: center; gap: 7px; }
.control-label { color: var(--faint); font-size: 11.5px; font-weight: 650; white-space: nowrap; }
.type-segments { display: inline-flex; overflow: hidden; border: 1px solid var(--line, #E5E7EB); border-radius: 7px; background: rgba(148, 163, 184, 0.12); }
.type-segments button { min-width: 64px; height: 31px; display: inline-flex; align-items: center; justify-content: center; gap: 4px; padding: 0 10px; border: 0; border-right: 1px solid var(--line, #E5E7EB); background: transparent; color: var(--muted, #6B7280); font-size: 12px; font-weight: 620; cursor: pointer; }
.type-segments button:last-child { border-right: 0; }
.type-segments button:hover { background: var(--panel, #fff); color: var(--ink); }
.type-segments button.active { background: var(--panel, #fff); color: #2563eb; box-shadow: inset 0 -2px #2563EB; }
.type-segments small { color: var(--muted); font-size: 11px; }
.catalog-search { width: min(280px, 24vw); margin-left: auto; }
.status-select { width: 118px; }
.result-count { min-width: 48px; color: var(--muted); font-size: 12px; text-align: right; white-space: nowrap; }

.registry-gap { flex: 1; min-height: 300px; display: flex; align-items: center; justify-content: center; gap: 15px; padding: 42px; color: var(--muted); }
.gap-mark { width: 45px; height: 45px; display: grid; place-items: center; flex: 0 0 45px; border: 1px solid var(--line); border-radius: 7px; background: rgba(37, 99, 235, 0.08); color: #2563eb; font-size: 11px; font-weight: 800; }
.registry-gap b { color: var(--ink); font-size: 13px; }
.registry-gap p { max-width: 480px; margin: 5px 0 8px; color: var(--muted); font-size: 12px; line-height: 1.55; }
.registry-gap code { color: var(--muted); font-size: 11px; }
.catalog-empty { flex: 1; min-height: 300px; display: grid; place-content: center; }

.resource-table-wrap { flex: 1; overflow: auto; }
.resource-table { width: 100%; min-width: 880px; border-collapse: collapse; }
.resource-table th { padding: 10px 14px; border-bottom: 1px solid var(--line); background: rgba(148, 163, 184, 0.08); color: var(--muted); font-size: 11.5px; font-weight: 650; letter-spacing: 0; text-align: left; }
.resource-table td { height: 64px; padding: 10px 14px; border-bottom: 1px solid var(--line-soft, rgba(148, 163, 184, 0.16)); font-size: 12.5px; vertical-align: middle; }
.resource-table tbody tr { cursor: pointer; transition: background 120ms ease; }
.resource-table tbody tr:hover, .resource-table tbody tr:focus-visible { outline: 0; background: rgba(37, 99, 235, 0.05); }
.resource-identity { min-width: 210px; display: flex; align-items: center; gap: 10px; }
.resource-identity > span:last-child { min-width: 0; }
.resource-identity b, .cell-primary { display: block; overflow: hidden; color: var(--ink); font-size: 13px; font-weight: 650; text-overflow: ellipsis; white-space: nowrap; }
.resource-identity small, .cell-secondary { display: block; margin-top: 3px; overflow: hidden; color: var(--muted); font-size: 11.5px; text-overflow: ellipsis; white-space: nowrap; }
.resource-icon { width: 38px; height: 38px; display: grid; place-items: center; flex: 0 0 38px; border-radius: 8px; background: rgba(37, 99, 235, 0.1); color: #2563eb; font-size: 9.5px; font-weight: 800; }
.resource-icon.file, .resource-icon.upload { background: rgba(22, 163, 74, 0.12); color: #16a34a; }
.resource-icon.mq { background: rgba(217, 119, 6, 0.12); color: #d97706; }
.access-badge { display: inline-flex; padding: 3px 8px; border-radius: 6px; background: rgba(148, 163, 184, 0.14); color: var(--muted); font-size: 11.5px; font-weight: 600; }
.status-badge { display: inline-flex; align-items: center; gap: 5px; padding: 3px 9px; border-radius: 99px; font-size: 11.5px; font-weight: 650; white-space: nowrap; }
.status-badge::before { width: 6px; height: 6px; border-radius: 50%; background: currentColor; content: ''; }
.status-badge.ready { background: rgba(22, 163, 74, 0.12); color: #15803d; }
.status-badge.pending { background: rgba(217, 119, 6, 0.14); color: #b45309; }
.status-badge.error { background: rgba(220, 38, 38, 0.14); color: #b91c1c; }
html[data-theme="dark"] .status-badge.ready { color: #4ade80; }
html[data-theme="dark"] .status-badge.pending { color: #fbbf24; }
html[data-theme="dark"] .status-badge.error { color: #f87171; }
.row-open { width: 28px; height: 28px; display: grid; place-items: center; border: 1px solid transparent; border-radius: 6px; background: transparent; color: var(--muted); font-size: 17px; cursor: pointer; }
.row-open:hover { border-color: var(--line); background: var(--panel); color: var(--ink); }

.catalog-pagination { margin-top: auto; min-height: 45px; justify-content: flex-end; padding: 8px 14px; border-top: 1px solid var(--line); }

.drawer-title span { display: block; color: #71848d; font-size: 8px; font-weight: 900; letter-spacing: 0; }
.drawer-title b { display: block; margin-top: 3px; color: #30383c; font-size: 15px; }
.drawer-content { color: #3d4142; }
.drawer-status-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding-bottom: 14px; border-bottom: 1px solid #F3F4F6; }
.drawer-status-row code { overflow: hidden; color: #8a969b; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.detail-tabs { display: flex; gap: 2px; overflow-x: auto; margin: 0 -24px; padding: 0 24px; border-bottom: 1px solid #F3F4F6; }
.detail-tabs button { min-height: 40px; padding: 0 9px; border: 0; border-bottom: 2px solid transparent; background: transparent; color: #7b7670; font-size: 9px; font-weight: 850; white-space: nowrap; cursor: pointer; }
.detail-tabs button:hover { color: #486d7e; }
.detail-tabs button.active { border-bottom-color: #2563EB; color: #486d7e; }
.resource-facts { display: grid; grid-template-columns: 1fr 1fr; margin: 0; border-bottom: 1px solid #F3F4F6; }
.resource-facts div { min-width: 0; padding: 12px 0; border-bottom: 1px solid #eee9e4; }
.resource-facts div:nth-last-child(-n+2) { border-bottom: 0; }
.resource-facts dt { color: #92908b; font-size: 8px; }
.resource-facts dd { margin: 4px 0 0; overflow: hidden; color: #44413e; font-size: 10px; font-weight: 750; text-overflow: ellipsis; white-space: nowrap; }
.drawer-section { margin-top: 18px; }
.drawer-section > header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 7px; }
.drawer-section h2 { margin: 0; color: #41484b; font-size: 10px; font-weight: 900; }
.drawer-section > header span { color: #92999c; font-size: 8px; }
.drawer-loading, .drawer-inline-state { display: flex; align-items: center; justify-content: center; gap: 7px; min-height: 66px; margin: 0; border-top: 1px solid #eee9e4; color: #92908b; font-size: 9px; text-align: center; }
.object-list, .permission-list { border-top: 1px solid #eee9e4; }
.object-list > div { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 9px 0; border-bottom: 1px solid #eee9e4; }
.object-list span { min-width: 0; }
.object-list b { display: block; overflow: hidden; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.object-list small { display: block; margin-top: 2px; overflow: hidden; color: #92908b; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.object-list em { flex: 0 0 auto; color: #718087; font-size: 8px; font-style: normal; }
.permission-list > div { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; gap: 8px; align-items: center; padding: 9px 0; border-bottom: 1px solid #eee9e4; font-size: 9px; }
.permission-list small { color: #92908b; }
.drawer-actions { display: flex; justify-content: flex-end; gap: 8px; }
.detail-copy { margin: 0; padding: 14px 0; border-top: 1px solid #eee9e4; color: #74726e; font-size: 10px; line-height: 1.65; }
.detail-facts { margin-top: 8px; border-top: 1px solid #F3F4F6; }
.detail-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; }
.add-resource-form { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.add-resource-form label { display: grid; gap: 6px; }
.add-resource-form label > span { color: #6B7280; font-size: 10px; font-weight: 850; }
.add-resource-form .wide, .add-resource-form p { grid-column: 1 / -1; }
.add-resource-form p { margin: 0; padding: 10px 12px; border: 1px solid rgba(37, 99, 235, 0.25); border-radius: 8px; background: rgba(37, 99, 235, 0.06); color: var(--muted); font-size: 12px; line-height: 1.55; }
.modal-actions { display: flex; justify-content: flex-end; gap: 8px; }

@keyframes pulse { 50% { opacity: .42; } }
@media (max-width: 1020px) { .catalog-toolbar { align-items: flex-start; flex-wrap: wrap; } .catalog-search { width: min(330px, 55vw); margin-left: 0; } .result-count { margin-left: auto; } }
@media (max-width: 720px) {
  .resource-catalog-page { min-width: 0; padding: 16px 14px 36px; }
  .page-header { align-items: flex-start; flex-direction: column; }
  .header-actions { width: 100%; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); text-align: center; }
  .registry-strip { align-items: flex-start; flex-direction: column; }
  .registry-separator { width: 100%; height: 1px; }
  .type-control { width: 100%; align-items: flex-start; flex-direction: column; }
  .type-segments { width: 100%; overflow-x: auto; }
  .type-segments button { min-width: 52px; flex: 1; }
  .catalog-search { width: 100%; }
  .status-select { min-width: 120px; flex: 1; }
  .registry-gap { align-items: flex-start; padding: 54px 22px; }
  .resource-table { min-width: 0; }
  .resource-table thead { display: none; }
  .resource-table tbody { display: grid; }
  .resource-table tr { min-height: 72px; display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; border-bottom: 1px solid var(--line-soft); }
  .resource-table tr:last-child { border-bottom: 0; }
  .resource-table td { height: auto; display: none; padding: 10px 8px; border-bottom: 0; }
  .resource-table td:first-child,
  .resource-table td:nth-last-child(2),
  .resource-table td:last-child { display: table-cell; }
  .resource-table td:first-child { min-width: 0; padding-left: 12px; }
  .resource-table td:last-child { padding-left: 2px; padding-right: 8px; }
  .resource-identity { min-width: 0; }
  .resource-facts { grid-template-columns: 1fr; }
  .resource-facts div:nth-last-child(-n+2) { border-bottom: 1px solid #eee9e4; }
  .resource-facts div:last-child { border-bottom: 0; }
  .detail-tabs { margin: 0 -18px; padding: 0 18px; }
  .add-resource-form { grid-template-columns: 1fr; }
  .add-resource-form .wide, .add-resource-form p { grid-column: auto; }
}

/* 任务模型算子块:能力分段的真实装配状态 */
.provider-block { margin-bottom: 12px; border: 1px solid var(--line, #e5e7eb); border-radius: 8px; background: var(--panel, #fff); }
.provider-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 14px; border-bottom: 1px solid var(--line, #e5e7eb); }
.provider-head h2 { margin: 0; font-size: 13px; font-weight: 650; }
.provider-head span { color: var(--faint, #9ca3af); font-size: 11px; }
.provider-empty { padding: 16px 14px; color: var(--faint, #9ca3af); font-size: 12px; }
.provider-list { display: flex; flex-direction: column; }
.provider-row { display: flex; align-items: center; gap: 10px; padding: 8px 14px; border-bottom: 1px solid var(--line-soft, #f3f4f6); }
.provider-row:last-child { border-bottom: 0; }
.provider-state { flex: 0 0 auto; padding: 2px 7px; border-radius: 4px; font-size: 10.5px; font-weight: 650; background: var(--line-soft, #f3f4f6); color: var(--muted, #6b7280); }
.provider-state.ready { background: rgba(22, 163, 74, 0.1); color: #16a34a; }
.provider-state.conditional { background: rgba(217, 119, 6, 0.12); color: #d97706; }
.provider-name { min-width: 200px; }
.provider-name b { display: block; font-size: 12.5px; font-weight: 650; }
.provider-name small { display: block; margin-top: 1px; color: var(--faint, #9ca3af); font-size: 10.5px; }
.provider-note { min-width: 0; flex: 1; color: var(--muted, #6b7280); font-size: 11px; }
</style>
