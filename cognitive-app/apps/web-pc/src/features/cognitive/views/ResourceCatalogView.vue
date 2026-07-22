<template>
  <section class="resource-catalog-page">
    <header class="page-header">
      <div>
        <span class="page-kicker">{{ t('cognitive.nav.shell.businessResources') }}</span>
        <h1>{{ t('cognitive.nav.shell.resourceCatalog') }}</h1>
        <p>统一查找和引用已登记的数据、API、MCP、工具与 Skill，集中查看权限边界、版本和运行状态。</p>
      </div>
      <div class="header-actions">
        <n-button secondary :loading="catalogLoading" @click="loadCatalog">↻ 刷新</n-button>
        <n-button type="primary" @click="goDataSourceAccess">＋ 接入数据源</n-button>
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

      <BackendGapState
        v-if="catalogResult.state !== BackendStateEnum.Ready"
        :state="catalogResult.state"
        :message="catalogResult.message"
        @retry="loadCatalog" />

      <template v-else>
        <n-empty v-if="!filteredItems.length" class="catalog-empty" :description="emptyDescription">
          <template v-if="!searchQuery && statusFilter === 'all'" #extra>
            <n-button size="small" type="primary" @click="goDataSourceAccess">登记第一个资源</n-button>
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

        <footer v-if="filteredItems.length" class="catalog-pagination">
          <span>{{ rangeLabel }}</span>
          <label>每页
            <select v-model.number="pageSize" aria-label="每页数量">
              <option :value="10">10</option><option :value="20">20</option><option :value="30">30</option>
            </select>
          </label>
          <button type="button" :disabled="page <= 1" title="上一页" aria-label="上一页" @click="page--">‹</button>
          <b>{{ page }} / {{ totalPages }}</b>
          <button type="button" :disabled="page >= totalPages" title="下一页" aria-label="下一页" @click="page++">›</button>
        </footer>
      </template>
    </section>

    <n-drawer v-model:show="drawerVisible" :width="'min(440px, 94vw)'" placement="right">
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

          <dl class="resource-facts">
            <div><dt>资源类型</dt><dd>{{ resourceTypeLabel(selectedItem.type) }} / {{ selectedItem.subtype || '—' }}</dd></div>
            <div><dt>实现引用</dt><dd>{{ implementationLabel(selectedItem) }}</dd></div>
            <div><dt>访问边界</dt><dd>{{ resourceAccessLabel(selectedItem) }}</dd></div>
            <div><dt>状态原因</dt><dd>{{ selectedItem.status_reason || '运行时已登记' }}</dd></div>
          </dl>

          <section v-if="selectedItem.type === 'data'" class="drawer-section">
            <header><h2>数据对象</h2><span>{{ selectedItem.object_count }}</span></header>
            <div v-if="detailResult.state === BackendStateEnum.Loading" class="drawer-loading"><n-spin size="small" /> 加载详情</div>
            <div v-else-if="detailResult.state !== BackendStateEnum.Ready" class="drawer-inline-state">{{ detailStateLabel }}</div>
            <div v-else-if="detailObjects.length" class="object-list">
              <div v-for="object in detailObjects.slice(0, 8)" :key="object.name">
                <span><b>{{ object.label || object.name }}</b><small>{{ object.name }}</small></span><em>{{ object.fields.length }} 字段</em>
              </div>
            </div>
            <p v-else class="drawer-inline-state">当前资源尚未扫描出数据对象。</p>
          </section>

          <section v-if="selectedItem.type === 'data'" class="drawer-section">
            <header><h2>权限投影</h2><span>{{ permissionItems.length }}</span></header>
            <div v-if="permissionsResult.state === BackendStateEnum.Loading" class="drawer-loading"><n-spin size="small" /> 加载权限</div>
            <div v-else-if="permissionsResult.state !== BackendStateEnum.Ready" class="drawer-inline-state">权限服务尚未返回可用投影。</div>
            <div v-else-if="permissionItems.length" class="permission-list">
              <div v-for="permission in permissionItems" :key="`${permission.role}-${permission.level}`"><b>{{ permission.role }}</b><span>{{ permission.level }}</span><small>{{ permission.expires || '长期有效' }}</small></div>
            </div>
            <p v-else class="drawer-inline-state">当前资源没有附加角色授权。</p>
          </section>
          <section v-else class="drawer-section">
            <header><h2>能力引用</h2><span>{{ selectedItem.capability_refs.length }}</span></header>
            <div class="permission-list">
              <div v-for="capability in selectedItem.capability_refs" :key="capability"><b>{{ capability }}</b><span>Ontology</span><small>声明引用</small></div>
              <p v-if="!selectedItem.capability_refs.length" class="drawer-inline-state">当前资源没有附加能力引用。</p>
            </div>
          </section>
        </div>

        <template v-if="selectedItem?.type === 'data'" #footer>
          <div class="drawer-actions">
            <n-button @click="goDataSourceAccess">管理接入</n-button>
            <n-button type="primary" :disabled="!selectedItem" @click="goMetadata">查看元数据与画像</n-button>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NDrawer, NDrawerContent, NEmpty, NInput, NSelect, NSpin } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getDatasourceDetail, getDatasourcePermissions } from '../api/businessMap.api'
import { getBusinessResources } from '../api/businessResource.api'
import BackendGapState from '../components/BackendGapState.vue'
import {
  BackendStateEnum,
  type BackendResult,
  type BusinessResourceCatalogContract,
  type BusinessResourceCatalogItem,
  type DatasourceDetailContract,
  type DatasourceObjectContract,
  type DatasourcePermissionContract,
  type DatasourcePermissionsContract
} from '../types'

type ResourceType = 'data' | 'api' | 'mcp' | 'tool' | 'skill'

const router = useRouter()
const catalogResult = ref<BackendResult<BusinessResourceCatalogContract>>({ state: BackendStateEnum.Loading, data: null, message: '' })
const detailResult = ref<BackendResult<DatasourceDetailContract>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const permissionsResult = ref<BackendResult<DatasourcePermissionsContract>>({ state: BackendStateEnum.Empty, data: null, message: '' })
const catalogLoading = ref(true)
const activeType = ref<ResourceType>('data')
const searchQuery = ref('')
const statusFilter = ref('all')
const page = ref(1)
const pageSize = ref(10)
const drawerVisible = ref(false)
const selectedItem = ref<BusinessResourceCatalogItem | null>(null)
let catalogRequestSequence = 0
let detailRequestSequence = 0

const typeMeta: Record<ResourceType, { label: string; icon: string }> = {
  data: { label: '数据', icon: '数' },
  api: { label: 'API', icon: 'API' },
  mcp: { label: 'MCP', icon: 'M' },
  tool: { label: '工具', icon: '工' },
  skill: { label: 'Skill', icon: 'S' }
}

const statusOptions = [
  { label: '全部状态', value: 'all' },
  { label: '可使用', value: 'ready' },
  { label: '准备中', value: 'preparing' },
  { label: '不可用', value: 'unavailable' },
  { label: '异常', value: 'error' },
  { label: '已弃用', value: 'deprecated' }
]

const catalogItems = computed(() => catalogResult.value.data?.items ?? [])
const resourceTypes = computed(() => (Object.keys(typeMeta) as ResourceType[]).map((key) => ({
  key,
  ...typeMeta[key],
  count: catalogResult.value.data?.type_counts[key] ?? 0
})))
const filteredItems = computed(() => catalogItems.value.filter((item) => {
  if (item.type !== activeType.value) return false
  if (statusFilter.value !== 'all' && item.status !== statusFilter.value) return false
  const keyword = searchQuery.value.trim().toLowerCase()
  if (!keyword) return true
  return [item.name, item.description, item.resource_ref, item.location, item.type, item.subtype, item.owner_ref, item.implementation_ref].filter(Boolean).join(' ').toLowerCase().includes(keyword)
}))
const totalPages = computed(() => Math.max(1, Math.ceil(filteredItems.value.length / pageSize.value)))
const visibleItems = computed(() => {
  const offset = (page.value - 1) * pageSize.value
  return filteredItems.value.slice(offset, offset + pageSize.value)
})
const resultCountLabel = computed(() => `${filteredItems.value.length} / ${catalogResult.value.data?.type_counts[activeType.value] ?? 0}`)
const emptyDescription = computed(() => searchQuery.value || statusFilter.value !== 'all' ? '没有匹配的资源' : `当前目录中没有${typeMeta[activeType.value].label}资源`)
const rangeLabel = computed(() => {
  if (!filteredItems.value.length) return '0 / 0'
  const start = (page.value - 1) * pageSize.value + 1
  return `${start}–${Math.min(start + pageSize.value - 1, filteredItems.value.length)} / ${filteredItems.value.length}`
})
const registrySources = computed(() => catalogResult.value.data?.sources ?? [])
const detailObjects = computed<DatasourceObjectContract[]>(() => detailResult.value.data?.objects ?? detailResult.value.data?.topics ?? [])
const permissionItems = computed<DatasourcePermissionContract[]>(() => permissionsResult.value.data?.permissions ?? [])
const detailStateLabel = computed(() => detailResult.value.state === BackendStateEnum.Gap ? '数据源详情接口尚未返回。' : detailResult.value.message || '暂时无法读取资源详情。')

watch([activeType, searchQuery, statusFilter, pageSize], () => { page.value = 1 })
watch(totalPages, (value) => { if (page.value > value) page.value = value })
onMounted(loadCatalog)

async function loadCatalog(): Promise<void> {
  const requestSequence = ++catalogRequestSequence
  catalogLoading.value = true
  catalogResult.value = { state: BackendStateEnum.Loading, data: null, message: '' }
  const result = await getBusinessResources()
  if (requestSequence !== catalogRequestSequence) return
  catalogResult.value = result
  catalogLoading.value = false
}

async function openResource(item: BusinessResourceCatalogItem): Promise<void> {
  selectedItem.value = item
  drawerVisible.value = true
  const requestSequence = ++detailRequestSequence
  if (item.type !== 'data' || !item.data_source_id) {
    detailResult.value = { state: BackendStateEnum.Empty, data: null, message: '' }
    permissionsResult.value = { state: BackendStateEnum.Empty, data: null, message: '' }
    return
  }
  detailResult.value = { state: BackendStateEnum.Loading, data: null, message: '' }
  permissionsResult.value = { state: BackendStateEnum.Loading, data: null, message: '' }
  const [detail, permissions] = await Promise.all([getDatasourceDetail(item.data_source_id), getDatasourcePermissions(item.data_source_id)])
  if (requestSequence !== detailRequestSequence) return
  detailResult.value = detail
  permissionsResult.value = permissions
}

function goDataSourceAccess(): void {
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceAccess' })
}

function goMetadata(): void {
  if (!selectedItem.value?.data_source_id) return
  drawerVisible.value = false
  void router.push({ name: 'CognitiveMetaGovernance', query: { src: selectedItem.value.data_source_id } })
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
  if (item.type !== 'data') return item.capability_refs.length ? `${item.capability_refs.length} 个能力引用` : '目录资源'
  return `${item.object_count} 个对象`
}
</script>

<style lang="scss" scoped>
.resource-catalog-page { min-height: 100vh; padding: 24px 32px 54px; color: var(--ink); }
.page-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; margin-bottom: 14px; }
.page-kicker { color: var(--source); font-size: 9px; font-weight: 900; letter-spacing: 0; }
.page-header h1 { margin: 4px 0 3px; color: #3f5c6b; font: 700 26px/1.15 Georgia, 'Songti SC', serif; letter-spacing: 0; }
.page-header p { max-width: 720px; margin: 0; color: var(--muted); font-size: 12px; line-height: 1.6; }
.header-actions { display: flex; flex: 0 0 auto; gap: 8px; }

.registry-strip { min-height: 48px; display: flex; align-items: center; gap: 16px; margin-bottom: 12px; padding: 8px 12px; border: 1px solid #dce3e6; border-radius: 7px; background: rgba(255, 255, 255, .72); }
.registry-source { min-width: 0; display: flex; align-items: center; gap: 8px; }
.registry-source > span:last-child { min-width: 0; }
.registry-source b { display: block; color: #394850; font-size: 10px; font-weight: 850; }
.registry-source small { display: block; margin-top: 2px; color: #7f8c92; font-size: 8px; }
.registry-source.muted { opacity: .74; }
.registry-separator { width: 1px; height: 26px; background: #dde3e5; }
.source-dot { width: 7px; height: 7px; flex: 0 0 7px; border-radius: 50%; background: #a39c94; box-shadow: 0 0 0 3px rgba(163, 156, 148, .12); }
.source-dot.ready { background: #53795f; box-shadow: 0 0 0 3px rgba(83, 121, 95, .13); }
.source-dot.loading { background: #5f8192; animation: pulse 1.2s ease-in-out infinite; }
.source-dot.error { background: #ad5e55; }

.catalog-workspace { min-height: 420px; overflow: hidden; border: 1px solid var(--line); border-radius: 8px; background: #fff; box-shadow: 0 16px 44px rgba(55, 42, 31, .065); }
.catalog-toolbar { min-height: 56px; display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-bottom: 1px solid var(--line); background: #faf9f7; }
.type-control { min-width: 0; display: flex; align-items: center; gap: 7px; }
.control-label { color: var(--faint); font-size: 9px; font-weight: 900; white-space: nowrap; }
.type-segments { display: inline-flex; overflow: hidden; border: 1px solid #ddd7d0; border-radius: 6px; background: #f5f2ee; }
.type-segments button { min-width: 60px; height: 31px; display: inline-flex; align-items: center; justify-content: center; gap: 4px; padding: 0 9px; border: 0; border-right: 1px solid #ddd7d0; background: transparent; color: #716a63; font-size: 10px; font-weight: 850; cursor: pointer; }
.type-segments button:last-child { border-right: 0; }
.type-segments button:hover { background: #fff; color: #456b7d; }
.type-segments button.active { background: #fff; color: #456b7d; box-shadow: inset 0 -2px #58788d; }
.type-segments small { color: #9b948c; font-size: 8px; }
.catalog-search { width: min(280px, 24vw); margin-left: auto; }
.status-select { width: 118px; }
.result-count { min-width: 48px; color: var(--faint); font-size: 9px; text-align: right; white-space: nowrap; }

.registry-gap { min-height: 360px; display: flex; align-items: center; justify-content: center; gap: 15px; padding: 42px; color: var(--muted); }
.gap-mark { width: 45px; height: 45px; display: grid; place-items: center; flex: 0 0 45px; border: 1px solid #cad7dd; border-radius: 7px; background: #edf3f5; color: #527688; font-size: 11px; font-weight: 900; }
.registry-gap b { color: #394b54; font-size: 13px; }
.registry-gap p { max-width: 480px; margin: 5px 0 8px; color: #7c898f; font-size: 10px; line-height: 1.55; }
.registry-gap code { color: #829097; font-size: 9px; }
.catalog-empty { min-height: 350px; display: grid; place-content: center; }

.resource-table-wrap { overflow: auto; }
.resource-table { width: 100%; min-width: 880px; border-collapse: collapse; }
.resource-table th { padding: 9px 13px; border-bottom: 1px solid var(--line); background: #fff; color: var(--faint); font-size: 9px; font-weight: 900; letter-spacing: 0; text-align: left; }
.resource-table td { height: 68px; padding: 10px 13px; border-bottom: 1px solid var(--line-soft); font-size: 10px; vertical-align: middle; }
.resource-table tbody tr { cursor: pointer; transition: background 120ms ease; }
.resource-table tbody tr:hover, .resource-table tbody tr:focus-visible { outline: 0; background: #fafcfc; }
.resource-identity { min-width: 210px; display: flex; align-items: center; gap: 10px; }
.resource-identity > span:last-child { min-width: 0; }
.resource-identity b, .cell-primary { display: block; overflow: hidden; color: #31383b; font-size: 11px; font-weight: 850; text-overflow: ellipsis; white-space: nowrap; }
.resource-identity small, .cell-secondary { display: block; margin-top: 4px; overflow: hidden; color: var(--faint); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.resource-icon { width: 38px; height: 38px; display: grid; place-items: center; flex: 0 0 38px; border-radius: 7px; background: #e6eef2; color: #527385; font-size: 8px; font-weight: 950; }
.resource-icon.file, .resource-icon.upload { background: #e8efe9; color: #54735d; }
.resource-icon.mq { background: #f4e9df; color: #9b6338; }
.access-badge { display: inline-flex; padding: 4px 6px; border-radius: 4px; background: #f0ede9; color: #716a63; font-size: 9px; font-weight: 800; }
.status-badge { display: inline-flex; align-items: center; gap: 5px; padding: 4px 7px; border-radius: 99px; font-size: 9px; font-weight: 900; white-space: nowrap; }
.status-badge::before { width: 5px; height: 5px; border-radius: 50%; background: currentColor; content: ''; }
.status-badge.ready { background: #e7efe9; color: #54735d; }
.status-badge.pending { background: #f6eadc; color: #9a6734; }
.status-badge.error { background: #f6e7e4; color: #a95f55; }
.row-open { width: 28px; height: 28px; display: grid; place-items: center; border: 1px solid transparent; border-radius: 6px; background: transparent; color: #82939b; font-size: 17px; cursor: pointer; }
.row-open:hover { border-color: #cedae0; background: #fff; color: #4e7182; }

.catalog-pagination { min-height: 45px; display: flex; align-items: center; justify-content: flex-end; gap: 8px; padding: 8px 12px; border-top: 1px solid var(--line); color: var(--faint); font-size: 9px; }
.catalog-pagination label { display: flex; align-items: center; gap: 5px; }
.catalog-pagination select { height: 27px; border: 1px solid var(--line); border-radius: 5px; background: #fff; color: var(--muted); font-size: 9px; }
.catalog-pagination button { width: 27px; height: 27px; border: 1px solid var(--line); border-radius: 5px; background: #fff; color: var(--muted); font-size: 14px; cursor: pointer; }
.catalog-pagination button:disabled { cursor: not-allowed; opacity: .4; }
.catalog-pagination b { min-width: 34px; color: var(--muted); font-size: 9px; text-align: center; }

.drawer-title span { display: block; color: #71848d; font-size: 8px; font-weight: 900; letter-spacing: 0; }
.drawer-title b { display: block; margin-top: 3px; color: #30383c; font-size: 15px; }
.drawer-content { color: #3d4142; }
.drawer-status-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding-bottom: 14px; border-bottom: 1px solid #e9e4de; }
.drawer-status-row code { overflow: hidden; color: #8a969b; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.resource-facts { display: grid; grid-template-columns: 1fr 1fr; margin: 0; border-bottom: 1px solid #e9e4de; }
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

@keyframes pulse { 50% { opacity: .42; } }
@media (max-width: 1020px) { .catalog-toolbar { align-items: flex-start; flex-wrap: wrap; } .catalog-search { width: min(330px, 55vw); margin-left: 0; } .result-count { margin-left: auto; } }
@media (max-width: 720px) {
  .resource-catalog-page { min-width: 0; padding: 16px 14px 36px; }
  .page-header { align-items: flex-start; flex-direction: column; }
  .header-actions { width: 100%; }
  .header-actions :deep(.n-button) { min-width: 0; flex: 1; }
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
}
</style>
