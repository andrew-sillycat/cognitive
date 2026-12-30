<template>
  <section class="scenes oma-page" aria-label="场景视图">
    <!-- =================================================================== -->
    <!-- TOP BAR: ADAPTS TO CATALOG STATE vs BUILDER / PREVIEW STATE         -->
    <!-- =================================================================== -->
    <header class="oma-topbar">
      <div class="oma-title-wrap">
        <button
          v-if="!recordTarget && (draft || current)"
          type="button"
          class="oma-btn"
          data-testid="back-to-scene-catalog"
          @click="backToCatalog"
        >
          ← 视图目录 ({{ catalog?.views.length ?? 0 }})
        </button>
        <h1>
          {{
            draft
              ? draft.id
                ? `编辑视图 · ${draft.name || draft.id}`
                : '新建场景视图'
              : current
                ? current.published_name || current.name
                : '场景视图'
          }}
        </h1>
        <code v-if="catalog" class="oma-mono" :title="catalog.base">
          {{ catalog.domain }} v{{ catalog.version }}
        </code>
        <span v-if="draft?.id" class="oma-badge pending">草稿修订 r{{ draft.revision }}</span>
        <span v-if="!draft && !current && catalog" class="oma-count-text">
          共 {{ catalog.views.length }} 项视图
        </span>
      </div>

      <div class="oma-tools">
        <template v-if="draft">
          <button type="button" class="oma-btn" :disabled="busy" @click="cancel">取消</button>
          <button type="button" class="oma-btn" :disabled="busy || !draft.fields.length" @click="preview = !preview">
            {{ preview ? '返回传导图' : '预览布局' }}
          </button>
          <button type="button" class="oma-btn" :disabled="!canSave" @click="change('save')">保存草稿</button>
          <button type="button" class="oma-btn primary" :disabled="!canSave" @click="change('publish')">发布视图</button>
        </template>
        <template v-else-if="!recordTarget && !current && catalog">
          <div class="oma-pills" role="tablist" aria-label="视图状态筛选">
            <button
              v-for="tab in statusTabs"
              :key="tab.key"
              type="button"
              class="oma-pill"
              :class="{ active: catalogStatusFilter === tab.key }"
              @click="selectStatusFilter(tab.key)"
            >
              {{ tab.label }} <b>{{ tab.count }}</b>
            </button>
          </div>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="catalogQuery"
              type="search"
              aria-label="搜索场景视图"
              placeholder="搜索视图名称、主对象或标识…"
              @input="catalogOffset = 0"
            />
          </label>

          <button
            v-if="catalog.solution_views?.length"
            type="button"
            class="oma-btn"
            :aria-expanded="showSolutions"
            @click="toggleSolutionDiagnostics(!showSolutions)"
          >
            方案视图诊断 ({{ catalog.solution_views.length }})
          </button>
          <button type="button" class="oma-btn" :disabled="busy" @click="reload">刷新</button>
          <button
            v-if="catalog.can_write"
            type="button"
            class="oma-btn primary"
            data-testid="create-scene-view-btn"
            :disabled="busy || !catalog.entities.length"
            @click="create"
          >
            ＋ 新建视图
          </button>
        </template>
        <button v-else type="button" class="oma-btn" :disabled="busy" @click="reload">刷新</button>
      </div>
    </header>

    <div v-if="error" role="alert" class="notice error">{{ error }}</div>
    <p v-if="busy" role="status" class="notice">正在同步视图…</p>

    <!-- Solutions Declarative YAML View Diagnostics -->
    <section v-if="showSolutions && catalog?.solution_views?.length" class="solutions-panel" aria-label="方案声明视图编译诊断">
      <div class="row wrap">
        <h3>方案声明视图编译诊断 <code>solutions/**/views/*.yaml</code></h3>
        <div class="grow"></div>
        <button type="button" @click="toggleSolutionDiagnostics(false)">收起</button>
      </div>
      <div class="solutions-grid">
        <article v-for="sv in catalog.solution_views" :key="sv.id" class="solution-card">
          <div class="row wrap">
            <strong>{{ sv.name || sv.id }}</strong>
            <span class="badge" :class="sv.status === 'compiled' ? 'ok' : 'warn'">{{ solutionStatusText(sv.status) }}</span>
          </div>
          <small><code>{{ sv.id }}</code> · 主对象 <code>{{ sv.primary_object }}</code> · {{ sv.perspective_count }} 个视角</small>
          <ul v-if="sv.diagnostics?.length">
            <li v-for="d in sv.diagnostics" :key="d">{{ d }}</li>
          </ul>
        </article>
      </div>
    </section>

    <section v-if="catalog && recordTarget" class="record-views" aria-label="适用的场景视图">
      <h2>{{ entityName(recordTarget.entity) }} · {{ recordTarget.record }}</h2>
      <p v-if="recordViews.length">选择一个已发布的场景视图，继续核查当前对象。</p>
      <p v-else role="status">当前对象类型暂无可用的已发布场景视图。</p>
      <router-link v-for="view in recordViews" :key="view.id" class="open-published-link"
        :to="sceneForRecord(route.query, catalog.base, view, recordTarget.record)">
        {{ view.published_name || view.name }} · v{{ view.published_revision }} →
      </router-link>
      <router-link :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery(route.query), type: recordTarget.entity, instance: recordTarget.record } }">
        查看对象档案
      </router-link>
    </section>

    <!-- =================================================================== -->
    <!-- STATE 1: FULL-WIDTH SCENE VIEWS CATALOG DIRECTORY                   -->
    <!-- =================================================================== -->
    <div v-else-if="catalog && !draft && !current" class="oma-catalog-body">
      <div v-if="selectionNotice" class="notice" role="status">{{ selectionNotice }}</div>

      <div v-if="!catalog.entities.length" class="oma-empty">
        <strong>当前本体还没有对象类型</strong>
        <span>对象类型生效后，可选择其字段与关联创建场景视图。</span>
      </div>

      <div v-else-if="!filteredCatalogViews.length" class="oma-empty">
        <strong>{{ catalog.views.length ? '没有匹配筛选条件的场景视图' : '当前工作区暂无场景视图' }}</strong>
        <span>
          {{
            catalog.views.length
              ? '可清空搜索词或切换状态筛选查看全部视图。'
              : catalog.can_write
                ? '点击右上角「＋ 新建视图」选择业务对象、视角字段、体检规则与受控行动。'
                : '当前没有可查看的场景视图。'
          }}
        </span>
        <button v-if="catalog.can_write && !catalog.views.length" type="button" class="oma-btn primary" @click="create">
          ＋ 新建第一个场景视图
        </button>
      </div>

      <template v-else>
        <table class="oma-table sv-catalog-table" aria-label="场景视图目录">
          <thead>
            <tr>
              <th>视图名称 / 标识</th>
              <th>主对象类型</th>
              <th>视角与字段</th>
              <th>体检与受控行动</th>
              <th>记录来源</th>
              <th>发布状态</th>
              <th class="num">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="view in pagedCatalogViews"
              :key="view.id"
              tabindex="0"
              @click="openViewFromCatalog(view)"
              @keydown.enter.prevent="openViewFromCatalog(view)"
            >
              <td>
                <div class="oma-cell-stack">
                  <strong>{{ view.name }}</strong>
                  <code>{{ view.id }}</code>
                </div>
              </td>
              <td>
                <div class="oma-cell-title">
                  <OntologyBadge :kind="view.entity" resource="object" :size="20" />
                  <div class="oma-cell-stack">
                    <strong>{{ entityName(view.entity) }}</strong>
                    <code>{{ view.entity }}</code>
                  </div>
                </div>
              </td>
              <td>
                <span>{{ view.perspectives?.length || 1 }} 个视角 · {{ (view.published_fields || view.fields).length }} 项字段</span>
              </td>
              <td>
                <span>{{ view.checks?.length || 0 }} 项体检 · {{ view.actions?.length || 0 }} 项行动</span>
              </td>
              <td>
                <span class="oma-mono">
                  {{ (view.published_source || view.source) === 'instances' ? '业务实例库' : '合成样例' }}
                </span>
              </td>
              <td>
                <span class="oma-badge" :class="viewStatus(view) === '已发布' ? 'ok' : 'pending'">
                  {{ viewStatus(view) }}{{ view.published_revision ? ` · v${view.published_revision}` : ` · r${view.revision}` }}
                </span>
              </td>
              <td class="num" @click.stop>
                <div class="oma-row-actions">
                  <router-link
                    v-if="view.published_revision"
                    class="oma-link-btn"
                    :to="{
                      name: 'CognitiveSceneViewPublished',
                      params: { viewId: view.id },
                      query: {
                        ...workspaceQuery(route.query),
                        base: catalog.base,
                        revision: String(view.published_revision),
                      },
                    }"
                  >
                    独立办案台 ↗
                  </router-link>
                  <button
                    v-if="catalog.can_write"
                    type="button"
                    class="oma-btn sm"
                    @click="openBuilderFromCatalog(view)"
                  >
                    编辑
                  </button>
                  <button type="button" class="oma-link-btn" @click="openViewFromCatalog(view)">
                    预览 →
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <div class="oma-pager-bar">
          <ListPagination
            :total="filteredCatalogViews.length"
            :offset="catalogOffset"
            :limit="catalogLimit"
            label="场景视图目录分页"
            @update:offset="catalogOffset = $event"
            @update:limit="catalogLimit = $event; catalogOffset = 0"
          />
        </div>
      </template>
    </div>

    <!-- =================================================================== -->
    <!-- STATE 2: GRAPH CONDUCTION DESIGNER OR PUBLISHED PREVIEW WORKBENCH   -->
    <!-- =================================================================== -->
    <div v-else-if="catalog" class="sv-detail-stage">
      <!-- Graph Conduction Builder Mode -->
      <div v-if="draft" class="sv-builder-host">
        <SceneConductionDesigner
          v-if="!preview"
          :catalog="catalog"
          :draft="draft"
          :active-persp-idx="editPerspectiveIdx"
          :published-fields="draft.id === current?.id ? current.published_fields : undefined"
          @entity-change="onDraftEntityChange"
          @source-change="onDraftSourceChange"
          @select-perspective="editPerspectiveIdx = $event"
          @add-perspective="addPerspective"
          @remove-perspective="removePerspective($event)"
          @toggle-field="toggleBuilderField"
          @move-field="move"
          @sync-union="syncDraftUnionFields"
        />
        <article v-else>
          <ScenePublicationSummary
            class="hint"
            :fields="draft.fields"
            :published="draft.id === current?.id ? current.published_fields : undefined"
          />
          <p class="hint">预览「{{ draft.name || '未命名视图' }}」的字段和顺序。发布后才会读取记录与证据。</p>
          <table aria-label="草稿布局">
            <thead><tr><th>字段</th><th>类型</th><th>约束</th></tr></thead>
            <tbody>
              <template v-for="(path, i) in draft.fields" :key="path">
                <tr v-if="groupName(path) !== groupName(draft.fields[i - 1])" class="section-row">
                  <th class="divider" colspan="3">{{ groupName(path) }}</th>
                </tr>
                <tr class="data">
                  <td>{{ fieldLabel(path) }}<code>{{ path }}</code></td>
                  <td>{{ fieldMap.get(path)?.type }}</td>
                  <td>{{ fieldMap.get(path)?.required ? '必填' : '可选' }}</td>
                </tr>
              </template>
            </tbody>
          </table>
        </article>
      </div>

      <!-- Published Preview & Studio Inspection Mode -->
      <article v-else-if="current">
        <div class="row wrap">
          <h2>{{ current.published_name || current.name }}</h2>
          <span class="badge">{{ current.published_revision ? '已发布 · v' + current.published_revision : '草稿' }}</span>
          <div class="grow actions-gap"></div>
          <router-link
            v-if="current.published_revision"
            class="open-published-link"
            :to="{
              name: 'CognitiveSceneViewPublished',
              params: { viewId: current.id },
              query: {
                ...workspaceQuery(route.query),
                base: catalog.base,
                revision: String(current.published_revision),
                ...(record ? { record: record.id } : {})
              }
            }"
          >
            打开独立办案台 ↗
          </router-link>
          <template v-if="catalog.can_write">
            <button type="button" :disabled="busy" @click="edit(current)">编辑视图</button>
            <button type="button" class="danger" :disabled="busy" @click="remove(current)">删除</button>
          </template>
          <span v-else class="muted">只读</span>
        </div>

        <p class="summary">{{ entityName(current.entity) }} <code>{{ current.entity }}</code>　·　{{ shownFields.length }} 个字段</p>

        <div v-if="!current.published_revision || current.revision > current.published_revision" class="row wrap hint">
          <div class="grow">
            <p>草稿「{{ current.name }}」修订 {{ current.revision }} 尚未发布。{{ current.published_revision ? '下方展示已发布版本。' : '下方仅展示字段定义。' }}</p>
            <ScenePublicationSummary :fields="current.fields" :published="current.published_fields" />
          </div>
          <button v-if="catalog.can_write" type="button" :disabled="busy" @click="change('publish', current)">发布草稿</button>
        </div>

        <p v-if="recordPending" class="muted">正在读取已发布记录…</p>
        <p v-else-if="recordError" class="notice error" role="alert">{{ recordError }}</p>
        <template v-else>
          <div v-if="records.length" class="row wrap record-bar">
            <label for="scene-record">当前记录</label>
            <select id="scene-record" v-model="recordId" @change="onSelectRecord">
              <option v-if="!record" disabled value="">原记录不可用，请重新选择</option>
              <option v-for="r in records" :key="r.id" :value="r.id">{{ r.label }} · {{ r.id }}</option>
            </select>
            <small v-if="sample">合成示例</small>
            <small v-else-if="sourceKind === 'synthetic_seed'">合成种子实例</small>
            <small v-else-if="sourceKind === 'tenant_instances'">租户实例</small>
            <div class="grow"></div>
            <button v-if="record" type="button" class="ask" :disabled="busy" @click="ask">
              <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">
                <path d="M10 4Q10 13 2 13Q10 13 10 22Q10 13 18 13Q10 13 10 4ZM19 2V8M16 5H22"/>
              </svg>
              请 AIP 核对
            </button>
          </div>
          <p v-else-if="current.published_revision" class="hint">此对象暂无可用记录，以下仅展示字段定义。</p>

          <p v-if="detailError" class="notice error" role="alert">{{ detailError }}</p>
          <!-- Interactive Queue Strip + Configured Object View Panel -->
          <div class="studio-preview-grid" :class="{ 'with-queue': records.length > 1 }">
            <div v-if="records.length > 1" class="mini-queue" aria-label="记录队列">
              <button
                v-for="r in records"
                :key="r.id"
                type="button"
                class="mini-queue-item"
                :class="{ active: recordId === r.id }"
                @click="chooseQueueRecord(r.id)"
              >
                <strong>{{ r.label || r.id }}</strong>
                <code>{{ r.id }}</code>
              </button>
            </div>

            <SceneViewPanel
              v-model:active-perspective-id="activePerspectiveId"
              :view="current"
              :base="catalog.base"
              :entity-meta="entity(current.entity)"
              :related-entities="entityDictionary"
              :record="hydratedDetail?.record ?? record"
              :linked="hydratedDetail?.linked"
              :check-results="hydratedDetail?.check_results"
              :source-kind="hydratedDetail?.source_kind ?? sourceKind"
              :sample="sample"
              :can-execute-actions="Boolean(catalog.can_execute_actions)"
              :detail-loading="detailLoading"
              mode="full"
              :use-published="Boolean(current.published_revision)"
              :show-builder-links="true"
              @inspect-linked="openLinkedDrawer"
              @action-updated="refreshSelectedRecordDetail"
            />
          </div>
        </template>
      </article>

      <article v-else-if="selectionNotice || catalog.views.length" class="empty" role="status">
        <h2>{{ selectionNotice || '请选择视图' }}</h2>
        <p>{{ catalog.views.length ? '请从目录重新选择视图。' : '当前本体下暂无可用视图。' }}</p>
      </article>
      <article v-else-if="!catalog.entities.length" class="empty">
        <h2>当前本体还没有对象类型</h2>
        <p>对象类型生效后，可选择其字段创建视图。</p>
      </article>
      <article v-else class="empty">
        <h2>暂无场景视图</h2>
        <p>{{ catalog.can_write ? '新建一个视图，选择业务对象与需要核对的字段。' : '当前没有可查看的视图。' }}</p>
      </article>
    </div>

    <!-- Linked Object Slide-Over Panel Drawer -->
    <Teleport to="body">
      <div v-if="linkedDrawer" class="drawer-shade" @click.self="linkedDrawer = undefined">
        <aside class="drawer-panel" role="dialog" aria-modal="true" :aria-label="linkedDrawer.title">
          <header class="row">
            <h3>{{ linkedDrawer.title }}</h3>
            <div class="grow"></div>
            <button type="button" aria-label="关闭抽屉" @click="linkedDrawer = undefined">×</button>
          </header>
          <SceneViewPanel
            :view="linkedDrawer.view"
            :base="catalog?.base"
            :entity-meta="entity(linkedDrawer.view.entity)"
            :related-entities="entityDictionary"
            :record="linkedDrawer.record"
            :sample="sample"
            mode="panel"
            :use-published="true"
            :show-builder-links="false"
          />
        </aside>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref, shallowRef, watch, watchEffect } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import SceneConductionDesigner from '../components/SceneConductionDesigner.vue'
import ScenePublicationSummary from '../components/ScenePublicationSummary.vue'
import SceneViewPanel from '../components/SceneViewPanel.vue'
import { useOntologyDetailNav, type OntologyDetailTab } from '../composables/ontologyDetailNav'
import { emptySceneDirectory, publishedInstanceViews, sceneDirectoryKey, sceneForRecord } from '../composables/sceneNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  effectivePerspectives,
  sceneCatalog,
  sceneRecordDetail,
  sceneRecords,
  SceneError,
  type LinkSectionSpec,
  type PerspectiveSpec,
  type SceneCatalog,
  type SceneEntityMeta,
  type SceneRecord,
  type SceneRecordDetail,
  type SceneSourceKind,
  type SceneView,
  type ViewAction,
  type ViewDraft
} from '../api/sceneViews.api'

const route = useRoute()
const router = useRouter()
const recordTarget = computed(() => {
  const { entity, record } = route.query
  return typeof entity === 'string' && entity && typeof record === 'string' && record ? { entity, record } : undefined
})
const message = useMessage()
const catalog = shallowRef<SceneCatalog>()
const recordViews = computed(() => publishedInstanceViews(catalog.value, recordTarget.value?.entity || ''))
const current = shallowRef<SceneView>()
const draft = ref<ViewDraft>()
const preview = ref(false)
const showSolutions = ref(false)
const busy = ref(false)
const error = ref('')
const selectionNotice = ref('')
const recordPending = ref(false)
const recordError = ref('')
const recordId = ref('')
const records = shallowRef<SceneRecord[]>([])
const record = computed(() => records.value.find(r => r.id === recordId.value))
const sample = ref(false)
const sourceKind = ref<SceneSourceKind>()
const hydratedDetail = shallowRef<SceneRecordDetail>()
const detailLoading = ref(false)
const detailError = ref('')
const activePerspectiveId = ref('')
const editPerspectiveIdx = ref(0)
const linkedDrawer = shallowRef<{ title: string; view: SceneView; record: SceneRecord }>()

const catalogQuery = ref('')
const catalogStatusFilter = ref<'all' | 'published' | 'draft'>('all')
const catalogOffset = ref(0)
const catalogLimit = ref(20)
const directory = inject(sceneDirectoryKey, emptySceneDirectory())

function selectStatusFilter(next: 'all' | 'published' | 'draft') {
  catalogStatusFilter.value = next
  catalogOffset.value = 0
  const q = { ...route.query }
  delete q.section
  delete q.mode
  if (next === 'all') delete q.status
  else q.status = next
  void router.replace({ query: q })
}

function toggleSolutionDiagnostics(open: boolean) {
  showSolutions.value = open
  if (!open && route.query.section === 'solutions') {
    const q = { ...route.query }
    delete q.section
    void router.replace({ query: q })
  }
}

watchEffect(() => {
  const data = catalog.value
  if (!data) {
    directory.loaded = false
    directory.views = []
    directory.solutionViewCount = 0
    return
  }
  directory.loaded = true
  directory.canWrite = Boolean(data.can_write)
  directory.base = data.base
  directory.domain = data.domain
  directory.version = data.version
  directory.solutionViewCount = data.solution_views?.length ?? 0
  directory.views = data.views.map(v => ({
    id: v.id,
    name: v.published_name || v.name || v.id,
    entity: v.entity,
    entityLabel: data.entities.find(e => e.key === v.entity)?.label || v.entity,
    fieldCount: (v.published_fields || v.fields).length,
    perspectiveCount: v.perspectives?.length || 1,
    checkCount: v.checks?.length || 0,
    actionCount: v.actions?.length || 0,
    publishedRevision: v.published_revision || 0,
    revision: v.revision || 0,
    source: (v.published_source || v.source) === 'instances' ? 'instances' : 'sample',
    status: !v.published_revision ? 'draft' : v.revision > v.published_revision ? 'pending' : 'published',
  }))
})

useOntologyDetailNav(() => {
  if (recordTarget.value || (!draft.value && !current.value)) return null
  const activeDraft = draft.value
  const activeView = current.value
  const entKey = activeDraft?.entity || activeView?.entity || ''
  const entLabel = entityName(entKey)
  const totalCount = catalog.value?.views.length ?? 0
  const backLabel = totalCount ? `返回视图目录 (${totalCount})` : '返回视图目录'

  if (activeDraft) {
    const tabs: OntologyDetailTab[] = [
      {
        id: 'builder',
        label: '图传导设计画布',
        count: activeDraft.fields.length,
        icon: 'M5 6a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm14 4a2 2 0 1 0 0 4 2 2 0 0 0 0-4ZM5 14a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm2-5.5 10 3m-10 4 10-3',
      },
      {
        id: 'layout',
        label: '草稿布局预览',
        icon: 'M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2ZM3 9.5h18M9.5 9.5V20',
      },
    ]
    if (activeView) {
      tabs.push({
        id: 'published_preview',
        label: '已发布视图预览',
        icon: 'M9 12.5 11.2 14.8 15.5 10M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
      })
    }
    return {
      backLabel,
      title: activeDraft.name.trim() || (activeDraft.id ? activeDraft.id : '新建场景视图'),
      subtitle: activeDraft.id || entKey,
      badgeKind: entKey,
      badgeResource: 'object',
      statusLabel: activeDraft.id ? `草稿 · r${activeDraft.revision}` : '新建草稿',
      statusTone: 'pending',
      tabs,
      activeTab: preview.value ? 'layout' : 'builder',
      summary: [
        { label: '主对象类型', value: `${entLabel} (${entKey || '—'})` },
        { label: '视角与字段', value: `${activeDraft.perspectives?.length || 1} 个视角 · ${activeDraft.fields.length} 项字段` },
        { label: '体检与行动', value: `${activeDraft.checks?.length || 0} 项体检 · ${activeDraft.actions?.length || 0} 项行动` },
        { label: '记录来源', value: (activeDraft.source || 'sample') === 'instances' ? '业务实例库' : '合成样例' },
      ],
      onBack: backToCatalog,
      onSelectTab: tabId => {
        if (tabId === 'layout') {
          if (activeDraft.fields.length) preview.value = true
        } else if (tabId === 'builder') {
          preview.value = false
        } else if (tabId === 'published_preview' && activeView) {
          cancel()
        }
      },
    }
  }

  if (!activeView) return null
  const tabs: OntologyDetailTab[] = [
    {
      id: 'preview',
      label: '视图与记录预览',
      count: records.value.length || undefined,
      icon: 'M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2ZM3 9.5h18M9.5 9.5V20',
    },
  ]
  if (catalog.value?.can_write) {
    tabs.push({
      id: 'edit',
      label: '图传导设计',
      count: activeView.fields.length,
      icon: 'M5 6a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm14 4a2 2 0 1 0 0 4 2 2 0 0 0 0-4ZM5 14a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm2-5.5 10 3m-10 4 10-3',
    })
  }
  const status = viewStatus(activeView)
  return {
    backLabel,
    title: activeView.published_name || activeView.name,
    subtitle: activeView.id,
    badgeKind: entKey,
    badgeResource: 'object',
    statusLabel: `${status}${activeView.published_revision ? ` · v${activeView.published_revision}` : ` · r${activeView.revision}`}`,
    statusTone: status === '已发布' ? 'ok' : 'pending',
    tabs,
    activeTab: 'preview',
    summary: [
      { label: '主对象类型', value: `${entLabel} (${entKey})` },
      { label: '视角与字段', value: `${activeView.perspectives?.length || 1} 个视角 · ${shownFields.value.length} 项字段` },
      { label: '体检与行动', value: `${activeView.checks?.length || 0} 项体检 · ${activeView.actions?.length || 0} 项行动` },
      { label: '记录来源', value: (activeView.published_source || activeView.source) === 'instances' ? '业务实例库' : '合成样例' },
    ],
    onBack: backToCatalog,
    onSelectTab: tabId => {
      if (tabId === 'edit' && catalog.value?.can_write) {
        edit(activeView)
      }
    },
  }
})

const statusTabs = computed(() => {
  const all = catalog.value?.views ?? []
  return [
    { key: 'all' as const, label: '全部', count: all.length },
    { key: 'published' as const, label: '已发布', count: all.filter(v => Boolean(v.published_revision)).length },
    { key: 'draft' as const, label: '草稿 / 待发布', count: all.filter(v => !v.published_revision || v.revision > v.published_revision).length },
  ]
})

const filteredCatalogViews = computed(() => {
  const all = catalog.value?.views ?? []
  const q = catalogQuery.value.toLowerCase()
  return all.filter(v => {
    if (catalogStatusFilter.value === 'published' && !v.published_revision) return false
    if (catalogStatusFilter.value === 'draft' && v.published_revision && v.revision <= v.published_revision) return false
    if (!q) return true
    return `${v.name} ${v.id} ${v.entity} ${entityName(v.entity)}`.toLowerCase().includes(q)
  })
})

const pagedCatalogViews = computed(() =>
  filteredCatalogViews.value.slice(catalogOffset.value, catalogOffset.value + catalogLimit.value),
)

// Keep the same object selected when comparing published views. Only reuse
// the identifier when the server still returns it for the new view.
let lastRecord: { base: string; entity: string; id: string } | undefined

const entityDictionary = computed(() => {
  const out: Record<string, SceneEntityMeta> = {}
  for (const e of catalog.value?.entities ?? []) out[e.key] = e
  return out
})

const currentDraftPerspective = computed<PerspectiveSpec | undefined>(() =>
  draft.value?.perspectives?.[editPerspectiveIdx.value]
)

const activeBuilderFields = computed<string[]>(() =>
  currentDraftPerspective.value ? currentDraftPerspective.value.fields : draft.value?.fields ?? []
)

const canSave = computed(() => !busy.value && !!draft.value?.name.trim() && !!draft.value.fields.length)
const shownFields = computed(() => current.value?.published_revision ? current.value.published_fields ?? [] : current.value?.fields ?? [])
const entity = (key?: string) => catalog.value?.entities.find(e => e.key === key)
const entityName = (key: string) => entity(key)?.label || key
const fieldMap = computed(() => new Map(entity(draft.value?.entity ?? current.value?.entity)?.fields.map(f => [f.path, f])))

const context = new AbortController()
let recordRequest: AbortController | undefined
let detailRequest: AbortController | undefined
let detailSeq = 0
let original = ''

const canDiscard = () => !draft.value || JSON.stringify(draft.value) === original || window.confirm('放弃未保存的视图修改？')

function clearAssistant() {
  window.dispatchEvent(new CustomEvent('cognitive:clear-view'))
}

function invalidateView() {
  clearRecords()
  recordError.value = '当前视图或记录引用已失效，请刷新目录后再核对。'
}

function clearRecords() {
  if (catalog.value && current.value && record.value) {
    lastRecord = { base: catalog.value.base, entity: current.value.entity, id: record.value.id }
  }
  recordRequest?.abort()
  detailRequest?.abort()
  recordPending.value = false
  detailLoading.value = false
  detailError.value = ''
  recordError.value = recordId.value = ''
  records.value = []
  hydratedDetail.value = undefined
  sample.value = false
  sourceKind.value = undefined
  linkedDrawer.value = undefined
  clearAssistant()
}

function viewStatus(v: SceneView) {
  return !v.published_revision ? '草稿' : v.revision > v.published_revision ? '待发布' : '已发布'
}

function solutionStatusText(status: string) {
  if (status === 'compiled') return '编译就绪'
  if (status === 'domain_mismatch') return '非当前域'
  return '待补关系绑定'
}

function groupName(path?: string) {
  if (!path) return ''
  const group = fieldMap.value.get(path)?.group
  const parent = path.includes('.') ? path.slice(0, path.lastIndexOf('.')) : ''
  return [parent, group].filter(Boolean).join(' · ') || '基础属性'
}

function fieldLabel(path: string) {
  return fieldMap.value.get(path)?.label || path
}

function ask() {
  if (!catalog.value || !current.value?.published_revision || !record.value || busy.value) return
  const resolvedPerspective = activePerspectiveId.value || effectivePerspectives(current.value, true)[0]?.id || ''
  window.dispatchEvent(new CustomEvent('cognitive:ask-view', {
    detail: {
      base: catalog.value.base,
      viewId: current.value.id,
      revision: current.value.published_revision,
      recordId: record.value.id,
      ...(resolvedPerspective && resolvedPerspective !== 'overview'
        ? { perspective: resolvedPerspective }
        : {}),
      question: '列出当前视图中需要核对的事项和证据。'
    }
  }))
}

async function hydrateRecordDetail(targetId: string) {
  detailRequest?.abort()
  hydratedDetail.value = undefined
  detailError.value = ''
  if (!targetId || !catalog.value || !current.value?.published_revision) return
  const view = current.value
  const hasRichFeatures = Boolean(
    view.published_perspectives?.some(p => p.links?.length) ||
    view.published_checks?.length ||
    view.published_actions?.length ||
    view.published_source === 'instances'
  )
  if (!hasRichFeatures) return
  const seq = ++detailSeq
  detailRequest = new AbortController()
  const { signal } = detailRequest
  detailLoading.value = true
  try {
    const fallback = records.value.find(r => r.id === targetId)
    const detail = await sceneRecordDetail(
      signal,
      catalog.value.base,
      view.id,
      view.published_revision,
      targetId,
      fallback
    )
    if (signal.aborted || seq !== detailSeq || recordId.value !== targetId || current.value?.id !== view.id) return
    hydratedDetail.value = detail
  } catch (err) {
    if (!signal.aborted && seq === detailSeq) {
      detailError.value = err instanceof Error ? err.message : '关联对象或确定性体检暂不可用。'
    }
  } finally {
    if (!signal.aborted && seq === detailSeq) detailLoading.value = false
  }
}

function onSelectRecord() {
  clearAssistant()
  void hydrateRecordDetail(recordId.value)
}

function chooseQueueRecord(id: string) {
  if (recordId.value === id) return
  recordId.value = id
  onSelectRecord()
}

function refreshSelectedRecordDetail() {
  if (recordId.value) void hydrateRecordDetail(recordId.value)
}

function openLinkedDrawer(payload: { link: LinkSectionSpec; record: SceneRecord }) {
  linkedDrawer.value = {
    title: `${payload.record.label || payload.record.id} · ${payload.link.label || payload.link.target_entity}`,
    view: {
      id: `${current.value?.id || 'view'}__${payload.link.id}`,
      name: payload.link.label || payload.link.target_entity,
      entity: payload.link.target_entity,
      fields: payload.link.fields,
      revision: 1,
      published_revision: 1,
      published_fields: payload.link.fields
    },
    record: payload.record
  }
}

function selectView(view?: SceneView) {
  if (!canDiscard()) return
  if (view) selectionNotice.value = ''
  draft.value = undefined
  error.value = ''
  activePerspectiveId.value = ''
  clearRecords()
  current.value = view
  if (!view?.published_revision || !catalog.value) return
  recordPending.value = true
  recordRequest = new AbortController()
  const { signal } = recordRequest
  sceneRecords(signal, catalog.value.base, view).then(result => {
    if (signal.aborted) return
    records.value = result.records
    sample.value = result.sample
    sourceKind.value = result.source_kind
    const prior = lastRecord && lastRecord.base === catalog.value?.base && lastRecord.entity === view.entity ? lastRecord.id : ''
    recordId.value = prior ? result.records.find(r => r.id === prior)?.id ?? '' : result.records[0]?.id ?? ''
    if (recordId.value) void hydrateRecordDetail(recordId.value)
  }).catch(err => {
    if (signal.aborted) return
    if (accessDenied(err)) {
      clearCatalog()
      error.value = err.message
    } else recordError.value = err.message
  }).finally(() => {
    if (!signal.aborted) recordPending.value = false
  })
}

function syncDraftUnionFields() {
  if (!draft.value?.perspectives?.length) return
  const union: string[] = []
  const seen = new Set<string>()
  for (const col of draft.value.queue?.columns ?? []) {
    if (!seen.has(col)) { seen.add(col); union.push(col) }
  }
  for (const p of draft.value.perspectives) {
    for (const f of p.fields) {
      if (!seen.has(f)) { seen.add(f); union.push(f) }
    }
  }
  draft.value.fields = union
}

function toggleBuilderField(path: string, checked: boolean) {
  if (!draft.value) return
  if (currentDraftPerspective.value) {
    const list = currentDraftPerspective.value.fields
    if (checked && !list.includes(path)) list.push(path)
    else if (!checked) {
      const idx = list.indexOf(path)
      if (idx >= 0) list.splice(idx, 1)
    }
    syncDraftUnionFields()
  } else {
    const list = draft.value.fields
    if (checked && !list.includes(path)) list.push(path)
    else if (!checked) {
      const idx = list.indexOf(path)
      if (idx >= 0) list.splice(idx, 1)
    }
  }
}

function enableMultiPerspectives() {
  if (!draft.value) return
  draft.value.perspectives = [{
    id: 'overview',
    name: '核心概览',
    fact_lens: 'current',
    fields: [...draft.value.fields],
    links: []
  }]
  editPerspectiveIdx.value = 0
}

function addPerspective() {
  if (!draft.value) return
  if (!draft.value.perspectives) enableMultiPerspectives()
  if ((draft.value.perspectives?.length ?? 0) >= 6) return
  const n = (draft.value.perspectives?.length ?? 0) + 1
  draft.value.perspectives!.push({
    id: `perspective-${n}`,
    name: `视角 ${n}`,
    fact_lens: 'current',
    fields: draft.value.fields.slice(0, 2),
    links: []
  })
  editPerspectiveIdx.value = draft.value.perspectives!.length - 1
  syncDraftUnionFields()
}

function removePerspective(idx: number) {
  if (!draft.value?.perspectives || draft.value.perspectives.length <= 1) return
  draft.value.perspectives.splice(idx, 1)
  editPerspectiveIdx.value = Math.max(0, idx - 1)
  syncDraftUnionFields()
}

function onDraftEntityChange() {
  if (!draft.value) return
  draft.value.fields = []
  draft.value.perspectives = undefined
  draft.value.checks = undefined
  draft.value.actions = undefined
  draft.value.queue = undefined
  editPerspectiveIdx.value = 0
}

function onDraftSourceChange() {
  if (draft.value && draft.value.source === 'sample') {
    draft.value.actions = undefined
  }
}

function edit(view: SceneView | ViewDraft) {
  preview.value = false
  clearRecords()
  error.value = ''
  editPerspectiveIdx.value = 0
  const nextDraft: ViewDraft = {
    id: view.id,
    name: view.name,
    entity: view.entity,
    revision: view.revision,
    fields: [...view.fields],
    ...(view.source ? { source: view.source } : {}),
    ...(view.queue ? { queue: JSON.parse(JSON.stringify(view.queue)) } : {}),
    ...(view.perspectives?.length ? { perspectives: JSON.parse(JSON.stringify(view.perspectives)) } : {}),
    ...(view.checks?.length ? { checks: JSON.parse(JSON.stringify(view.checks)) } : {}),
    ...(view.actions?.length ? { actions: [...view.actions] } : {})
  }
  draft.value = nextDraft
  original = JSON.stringify(draft.value)
}

function openViewFromCatalog(view: SceneView) {
  selectView(view)
  void router.push({ query: { ...route.query, view: view.id } })
}

function openBuilderFromCatalog(view: SceneView) {
  current.value = view
  edit(view)
  void router.push({ query: { ...route.query, view: view.id } })
}

function backToCatalog() {
  if (!canDiscard()) return
  draft.value = undefined
  selectView(undefined)
  const q = { ...route.query }
  delete q.view
  void router.push({ query: q })
}

function create() {
  if (catalog.value?.can_write) {
    current.value = undefined
    edit({
      id: '',
      name: '',
      entity: catalog.value.entities[0]?.key ?? '',
      fields: [],
      revision: 0
    })
  }
}

function cancel() {
  if (current.value) {
    selectView(current.value)
  } else {
    draft.value = undefined
  }
}

function move(index: number, delta: number) {
  const fields = activeBuilderFields.value
  if (!fields || !fields[index] || !fields[index + delta]) return
  const [path] = fields.splice(index, 1)
  fields.splice(index + delta, 0, path!)
  syncDraftUnionFields()
}

function remove(view: SceneView) {
  if (window.confirm('确认删除视图「' + view.name + '」及已发布版本？删除后将无法通过该视图读取记录。')) {
    void change('delete', view)
  }
}

function accessDenied(e: unknown): e is SceneError {
  return e instanceof SceneError && (e.status === 401 || e.status === 403)
}

function clearCatalog() {
  clearRecords()
  lastRecord = undefined
  catalog.value = current.value = draft.value = undefined
  selectionNotice.value = '请重新确认视图'
}

async function reload() {
  if (!busy.value && canDiscard()) await sync()
}

async function change(action: ViewAction, view: ViewDraft | SceneView | undefined = draft.value) {
  if (!view || !catalog.value?.can_write || busy.value || (action === 'save' && !canSave.value)) return
  syncDraftUnionFields()
  const payload: ViewDraft & { action: ViewAction; base: string } = {
    id: view.id,
    name: view.name.trim(),
    entity: view.entity,
    fields: view.fields,
    revision: view.revision,
    action,
    base: catalog.value.base,
    ...(view.source ? { source: view.source } : {}),
    ...(view.queue ? { queue: view.queue } : {}),
    ...(view.perspectives?.length ? { perspectives: view.perspectives } : {}),
    ...(view.checks?.length ? { checks: view.checks } : {}),
    ...(view.actions?.length ? { actions: view.actions } : {})
  }
  await sync(payload)
}

async function sync(command?: Parameters<typeof sceneCatalog>[1]) {
  busy.value = true
  error.value = ''
  clearRecords()
  try {
    const data = await sceneCatalog(context.signal, command)
    if (context.signal.aborted) return
    const previous = catalog.value
    const requestedViewId = typeof route.query.view === 'string' && route.query.view ? route.query.view : undefined
    const id = command ? data.changed_id || command.id : current.value?.id || requestedViewId
    const next = data.views.find(v => v.id === id)
    catalog.value = data
    draft.value = undefined
    if (recordTarget.value) {
      const [view] = recordViews.value
      if (view && recordViews.value.length === 1) {
        void router.replace(sceneForRecord(route.query, data.base, view, recordTarget.value.record))
      }
      return
    }
    if (previous && previous.base !== data.base) {
      lastRecord = undefined
      current.value = undefined
      selectionNotice.value = '生效本体已切换，原视图引用已解除'
    } else if (command?.action === 'delete') {
      current.value = undefined
      selectionNotice.value = '视图已删除'
      const q = { ...route.query }
      delete q.view
      void router.replace({ query: q })
    } else if (id && !next) {
      current.value = undefined
      selectionNotice.value = '原视图已不可用'
    } else if (next && (command || requestedViewId || current.value)) {
      selectView(next)
      if (command && data.changed_id && route.query.view !== data.changed_id) {
        void router.replace({ query: { ...route.query, view: data.changed_id } })
      }
    } else {
      current.value = undefined
    }
    if (command) message.success({ save: '已保存草稿', publish: '已发布视图', delete: '已删除视图' }[command.action])
  } catch (e) {
    if (context.signal.aborted) return
    if (!command || accessDenied(e)) clearCatalog()
    error.value = !command && e instanceof SceneError && e.status === 404
      ? '未找到生效本体。请确认服务已加载本体，再刷新视图目录。'
      : e instanceof Error ? e.message : '视图操作失败，请刷新重试。'
  } finally {
    busy.value = false
  }
}

watch(
  () => [route.query.status, route.query.section, route.query.mode] as const,
  ([statusParam, sectionParam, modeParam]) => {
    if (statusParam === 'published' || statusParam === 'draft') {
      if (catalogStatusFilter.value !== statusParam) {
        catalogStatusFilter.value = statusParam
        catalogOffset.value = 0
      }
    } else if (catalogStatusFilter.value !== 'all') {
      catalogStatusFilter.value = 'all'
      catalogOffset.value = 0
    }
    if (sectionParam === 'solutions') {
      showSolutions.value = true
    } else if (showSolutions.value && typeof sectionParam === 'undefined' && !catalog.value) {
      showSolutions.value = false
    }
    if (modeParam === 'create' && catalog.value?.can_write && !draft.value) {
      create()
      const q = { ...route.query }
      delete q.mode
      void router.replace({ query: q })
    }
  },
  { immediate: true },
)

watch(
  () => route.query.section,
  (nextSec, prevSec) => {
    if (nextSec === 'solutions') showSolutions.value = true
    else if (prevSec === 'solutions') showSolutions.value = false
  },
)

watch(
  () => route.query.view,
  viewParam => {
    if (!catalog.value || recordTarget.value) return
    const targetId = typeof viewParam === 'string' ? viewParam : ''
    if (!targetId) {
      if ((current.value || draft.value) && canDiscard()) {
        draft.value = undefined
        selectView(undefined)
      }
      return
    }
    if (current.value?.id !== targetId) {
      const found = catalog.value.views.find(v => v.id === targetId)
      if (found) selectView(found)
    }
  },
)

onMounted(() => {
  window.addEventListener('cognitive:view-invalidated', invalidateView)
  void reload()
})
onBeforeRouteUpdate(() => !busy.value && canDiscard())
onBeforeRouteLeave(() => !busy.value && canDiscard())
onBeforeUnmount(() => {
  window.removeEventListener('cognitive:view-invalidated', invalidateView)
  context.abort()
  clearRecords()
})
</script>

<style scoped>
.scenes {
  --sv-paper:#fff; --sv-ground:#f5f7fa; --sv-line:#dfe4eb; --sv-stroke:#bbc5d2;
  --sv-ink:#172235; --sv-body:#344156; --sv-sub:#5b687b; --sv-blue:#2156c2;
  --sv-selected:#e6eeff; --sv-on:#fff; --sv-danger:#b52e37; --sv-pad:clamp(18px,2vw,32px);
  background:var(--sv-paper); color:var(--sv-body); min-height:100vh; min-width:0;
  font-size:14px; line-height:1.55; container-type:inline-size;
}
:global(html[data-theme='dark'] .scenes) {
  --sv-paper:#171f2c; --sv-ground:#101722; --sv-line:#303d50; --sv-stroke:#52657e;
  --sv-ink:#f0f4fa; --sv-body:#d4dde9; --sv-sub:#a4b2c7; --sv-blue:#92b7ff;
  --sv-selected:#213758; --sv-on:#102342; --sv-danger:#ff9d9f; color-scheme:dark;
}
.record-views { display:grid; justify-items:start; gap:14px; padding:var(--sv-pad); }
.record-views a { color:var(--sv-blue); }
.scenes * { box-sizing:border-box; min-width:0 }
h1,h2,h3,h4,p { margin:0; overflow-wrap:anywhere }
h1,h2,h3,h4 { font-weight:600; color:var(--sv-ink) }
h1 { font-size:22px; line-height:30px }
h2 { font-size:20px; line-height:28px }
h3 { font-size:15px }
h4 { font-size:13px }
small,code,.muted,.summary,.model { color:var(--sv-sub); font-size:13px }
code,small { font-size:12px; overflow-wrap:anywhere }
code { font-family:"SFMono-Regular",Consolas,monospace }
button,select,input { font:inherit; font-size:13px; color:var(--sv-body); background:var(--sv-paper); border:1px solid var(--sv-stroke); border-radius:6px; min-height:34px; padding:5px 10px }
button,select { cursor:pointer }
button { display:inline-flex; align-items:center; justify-content:center; gap:7px; font-weight:500 }
button:hover:not(:disabled) { background:var(--sv-ground); color:var(--sv-blue) }
button:disabled { opacity:.52; cursor:not-allowed }
:focus-visible { outline:2px solid var(--sv-blue); outline-offset:2px }
button.primary { background:var(--sv-blue); color:var(--sv-on); border-color:transparent; padding-inline:14px }
button.primary:hover:not(:disabled) { background:var(--sv-blue); color:var(--sv-on); filter:brightness(.94) }
button.ask { color:var(--sv-blue); background:var(--sv-selected); border-color:transparent }
button.ask:hover:not(:disabled) { border-color:var(--sv-blue) }
button.danger { border-color:transparent; color:var(--sv-danger) }
.open-published-link {
  display: inline-flex;
  align-items: center;
  min-height: 34px;
  padding: 5px 12px;
  border-radius: 6px;
  background: var(--sv-selected);
  color: var(--sv-blue);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
}
.open-published-link:hover { text-decoration: underline; }
.bar,.row,.choice,.binding-choice,.ordered { display:flex; align-items:center; gap:10px }
.wrap,.bar { flex-wrap:wrap }
.grow { flex:1 }
.bar { min-height:72px; padding:14px var(--sv-pad); border-bottom:1px solid var(--sv-line) }
.model { margin-left:6px; padding-left:16px; border-left:1px solid var(--sv-line); overflow-wrap:anywhere }
.notice,.hint { background:var(--sv-ground); padding:12px var(--sv-pad); font-size:13px; overflow-wrap:anywhere }
.hint { margin:16px 0; border-radius:6px; padding:12px 14px }
.notice.error { color:var(--sv-danger) }
.solutions-panel {
  padding: 16px var(--sv-pad);
  background: var(--sv-ground);
  border-bottom: 1px solid var(--sv-line);
}
.solutions-grid {
  margin-top: 12px;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 12px;
}
.solution-card {
  padding: 12px 14px;
  border-radius: 6px;
  border: 1px solid var(--sv-line);
  background: var(--sv-paper);
}
.solution-card ul {
  margin: 8px 0 0 16px;
  padding: 0;
  font-size: 12.5px;
  color: var(--sv-body);
}
.sv-detail-stage { display: block; min-height: calc(100vh - 54px); }
.sv-catalog-table { table-layout: auto !important; }
.sv-catalog-table th:first-child { width: auto; }
.sv-catalog-table td { height: auto; }
aside { padding:22px 12px; border-right:1px solid var(--sv-line) }
aside .row { margin:0 10px 16px }
.entries { display:flex; flex-direction:column; gap:4px }
.entry { border:0; width:100%; font-size:14px; gap:10px; padding:11px; text-align:left; justify-content:flex-start; align-items:flex-start; overflow-wrap:anywhere }
.entry svg { flex:none; margin-top:3px }
.entry small,td code,.choice code,.binding-choice code,.ordered code { display:block; margin-top:2px; font-weight:400 }
.entry[aria-pressed=true],.entry[aria-pressed=true]:hover:not(:disabled) { background:var(--sv-selected); color:var(--sv-blue); font-weight:600 }
article { padding:24px var(--sv-pad) 40px; overflow-wrap:anywhere }
.summary { margin:5px 0 16px }
.summary code { margin-left:5px }
.empty p,p.muted { margin-top:10px }
.badge { font-size:12px; background:var(--sv-ground); padding:3px 7px; border-radius:4px }
.badge.ok { background: rgba(20, 113, 84, 0.14); color: #147154; }
.badge.warn { background: rgba(148, 84, 6, 0.14); color: #945406; }
.record-bar { padding:14px 0; border-top:1px solid var(--sv-line) }
.record-bar select { max-width:100% }
.studio-preview-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}
.studio-preview-grid.with-queue {
  grid-template-columns: 200px minmax(0, 1fr);
}
.mini-queue {
  border: 1px solid var(--sv-line);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.mini-queue-item {
  width: 100%;
  border: none;
  border-bottom: 1px solid var(--sv-line);
  border-radius: 0;
  padding: 10px 12px;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  text-align: left;
}
.mini-queue-item:last-child { border-bottom: none; }
.mini-queue-item.active {
  background: var(--sv-selected);
  color: var(--sv-blue);
}
table { width:100%; border-collapse:collapse; table-layout:fixed; text-align:left }
td,th { padding:9px 12px; border-bottom:1px solid var(--sv-line); overflow-wrap:anywhere }
td { height:54px }
th { font-size:12px; font-weight:500; color:var(--sv-sub) }
th:first-child { width:38% }
.divider { background:var(--sv-ground); font-size:13px; color:var(--sv-body); font-weight:600 }
fieldset { border:0; padding:0; margin:0 }
.columns { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:24px }
.columns.three-cols { grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); }
.inputs { margin-top:22px }
.inputs label { display:grid; gap:6px; font-weight:500; font-size:13px }
.inputs :is(select,input) { width:100%; font-weight:400 }
.builder-perspectives {
  margin: 0 0 18px;
  padding: 12px 14px;
  border: 1px solid var(--sv-line);
  border-radius: 6px;
  background: var(--sv-ground);
}
.persp-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.persp-chip.active { background: var(--sv-selected); color: var(--sv-blue); border-color: var(--sv-blue); }
.persp-edit-row { margin-top: 10px; }
.inline-label { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; }
.builder-section {
  margin-top: 18px;
  border: 1px solid var(--sv-line);
  border-radius: 6px;
  padding: 10px 14px;
}
.builder-section summary {
  font-weight: 600;
  color: var(--sv-ink);
  cursor: pointer;
}
.builder-section-body {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sub-box {
  border: 1px solid var(--sv-line);
  border-radius: 6px;
  padding: 10px 12px;
  background: var(--sv-ground);
}
.mini-checks {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 10px 16px;
}
.mini-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  cursor: pointer;
}
.mini-check input { width: 15px; height: 15px; min-height: 15px; padding: 0; }
.group { margin-top:10px }
.group h4 { background:var(--sv-ground); padding:7px 10px }
.choice,.binding-choice,.ordered { font-size:13px; min-height:54px; padding:7px 5px; border-bottom:1px solid var(--sv-line) }
.choice,.binding-choice { cursor:pointer }
.choice span,.binding-choice span { flex:1 }
.choice input,.binding-choice input { padding:0; flex:none; min-height:16px; width:16px; height:16px; cursor:pointer; accent-color:var(--sv-blue) }
.choice small,.binding-choice small { max-width:28% }
.choice:hover,.binding-choice:hover { background:var(--sv-ground) }
.ordered button { border-color:transparent; font-size:16px; min-width:32px; padding:3px }
.drawer-shade {
  --sv-paper: #ffffff;
  --sv-ground: #f5f7fa;
  --sv-line: #dfe4eb;
  --sv-stroke: #bbc5d2;
  --sv-ink: #172235;
  --sv-body: #344156;
  --sv-sub: #5b687b;
  --sv-blue: #2156c2;
  --sv-selected: #e6eeff;
  --sv-on: #ffffff;
  position: fixed;
  inset: 0;
  z-index: 1400;
  background: rgba(15, 23, 42, 0.36);
  display: flex;
  justify-content: flex-end;
  color: var(--sv-body);
  font: 400 14px/1.45 -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}
:global(html[data-theme='dark']) .drawer-shade {
  --sv-paper: #171f2c;
  --sv-ground: #111823;
  --sv-line: #2d3a4d;
  --sv-stroke: #46576f;
  --sv-ink: #f0f4fa;
  --sv-body: #d4dde9;
  --sv-sub: #9fb0c7;
  --sv-blue: #92b7ff;
  --sv-selected: #213758;
  --sv-on: #0d1626;
}
.drawer-panel {
  width: min(440px, 100vw);
  height: 100dvh;
  background: var(--sv-ground);
  border-left: 1px solid var(--sv-line);
  padding: 16px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
@container(max-width:860px) {
  .split { display:block }
  aside { border-right:none; border-bottom:1px solid var(--sv-line); padding:12px 16px }
  aside .row { display:none }
  .entries { flex-direction:row; overflow:auto; padding:4px; gap:6px }
  .entry { width:auto; flex:none; max-width:240px; padding:7px 10px }
  .columns, .studio-preview-grid.with-queue { grid-template-columns: 1fr; gap:16px }
}
@container(max-width:620px) {
  .model { order:1; width:100%; margin:0; padding:0; border:0 }
  .bar { gap:6px; padding:12px; min-height:60px }
  h1 { font-size:20px }
  h2 { font-size:18px }
  aside { padding:8px }
  article { padding:16px 12px }
  .columns { grid-template-columns:1fr }
  .summary { margin:6px 0 12px }
  .record-bar { padding:12px 0; gap:8px }
  .actions-gap { flex-basis:100%; height:0; margin-top:-10px }
}
@media(pointer:coarse) { button,select,input:not([type=checkbox]) { min-height:44px } }
</style>
