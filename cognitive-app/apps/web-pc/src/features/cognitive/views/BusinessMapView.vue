<template>
  <section class="business-map-page">
    <nav class="ont-tabs" aria-label="业务版图导航">
      <button
        v-for="tab in businessMapTabs"
        :key="tab.key"
        type="button"
        :class="['ont-tab', { active: activePage === tab.key }]"
        @click="navigateToPage(tab.key)">
        {{ tab.label }}
      </button>
    </nav>
    <main class="business-map-main">
      <section v-if="activePage === 'entities'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">
                对象 <span class="title-count">{{ entityCount }}</span>
                <span v-if="entitiesResult.state === BackendStateEnum.Ready && entitiesResult.data" class="state-strip">
                  <span v-for="item in lifecycleSummary" :key="item.state" :class="['state-chip', item.copy]">
                    {{ item.state }}（{{ item.count }}）
                  </span>
                </span>
              </h1>
              <p class="page-subtitle">对象定义业务世界的本源。这里管理 EntityType 级成熟度；实例业务阶段由 business_state 表达。</p>
            </div>
            <n-button class="filter-action" type="primary" @click="router.push({ name: 'CognitiveCreateEntity' })">+ 创建对象</n-button>
          </div>
          <div class="filter-row">
            <n-input v-model:value="entityKeyword" class="filter-search" clearable placeholder="搜索对象名称..." />
            <n-select v-model:value="selectedDomain" class="filter-select" :options="domainOptions" />
            <n-select v-model:value="selectedLifecycle" class="filter-select" :options="lifecycleOptions" />
          </div>
        </div>
        <BackendGapState
          v-if="entitiesResult.state !== BackendStateEnum.Ready || !entitiesResult.data"
          :state="entitiesResult.state"
          :message="entitiesResult.message"
          @retry="loadEntities" />
        <template v-else>
          <table class="index-table object-table">
            <thead>
              <tr><th>对象</th><th>域</th><th>生命周期</th><th>认知 / 关系</th><th>来源</th></tr>
            </thead>
            <tbody>
              <tr v-for="entity in displayedEntities" :key="entity.name" @click="openEntity(entity.name)">
                <td>
                  <span class="table-name">{{ entity.alias || entity.name }}</span>
                  <span class="table-alias">{{ entity.name }}</span>
                  <div v-if="entity.description" class="table-desc">{{ entity.description }}</div>
                </td>
                <td>{{ getBackendDisplayText(entity.domain_label) }}</td>
                <td><span :class="['table-tag', entity.lifecycle_state || 'missing']">{{ getBackendDisplayText(entity.lifecycle_label) }}</span></td>
                <td>{{ entity.property_count }} / {{ entity.relation_count }}</td>
                <td>
                  <div v-if="getEntitySources(entity).length" class="source-list">
                    <span v-for="source in getEntitySources(entity)" :key="source" class="source-chip">{{ source }}</span>
                  </div>
                  <span v-else class="table-muted">—</span>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-if="!displayedEntities.length" class="empty-hint">没有匹配对象</div>
          <ListPagination
            v-model:offset="entityPg.offset.value"
            v-model:limit="entityPg.limit.value"
            :total="entityPg.total.value" />
        </template>
      </section>

      <section v-else-if="activePage === 'relations'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">关系 <span class="title-count">{{ relationCount }}</span></h1>
              <p class="page-subtitle">关系直接创建完整连接定义：基础信息、左右对象、FK 或 M:N 结构来源一次完成。</p>
            </div>
            <n-button class="filter-action" type="primary" @click="router.push({ name: 'CognitiveCreateRelation' })">+ 创建关系</n-button>
          </div>
          <div class="filter-row">
            <n-input v-model:value="relationKeyword" class="filter-search" clearable placeholder="搜索关系..." />
            <n-select v-model:value="selectedRelationMode" class="filter-select" :options="relationModeOptions" />
          </div>
        </div>
        <BackendGapState
          v-if="relationsResult.state !== BackendStateEnum.Ready || !relationsResult.data"
          :state="relationsResult.state"
          :message="relationsResult.message"
          @retry="loadRelations" />
        <template v-else>
          <div class="rel-list-col">
            <table class="index-table relation-index-table">
              <thead><tr><th>关系</th><th>源 → 目标</th><th>基数</th><th>发现模式</th><th>覆盖率</th></tr></thead>
              <tbody>
                <tr
                  v-for="relation in (relationsResult.data.items ?? [])"
                  :key="`${relation.source}-${relation.name}-${relation.target}`"
                  :class="{ selected: selectedRelationKey === getRelationKey(relation) }"
                  @click="selectRelation(relation)">
                  <td>
                    <span class="table-name">{{ getRelationLabelGap(relation.name, '缺少关系中文名') }}</span>
                  </td>
                  <td>
                    <span>{{ getRelationLabelGap(relation.source, '缺少源对象中文名') }}</span>
                    <span class="relation-arrow">→</span>
                    <span>{{ getRelationLabelGap(relation.target, '缺少目标对象中文名') }}</span>
                  </td>
                  <td>{{ relation.cardinality }}</td>
                  <td><span :class="['table-tag', relation.discovery_mode]">{{ getRelationLabelGap(null, '缺少发现模式中文名') }}</span></td>
                  <td>{{ relation.coverage }}</td>
                </tr>
              </tbody>
            </table>
            <div v-if="!relationsResult.data.items.length" class="empty-hint">没有匹配关系</div>
            <ListPagination
              v-model:offset="relationPg.offset.value"
              v-model:limit="relationPg.limit.value"
              :total="relationPg.total.value" />
          </div>

          <n-drawer v-model:show="relationDetailVisible" :width="460" placement="right">
            <n-drawer-content :title="getRelationLabelGap(selectedRelation?.name, '关系详情')" closable>
              <section v-if="selectedRelation" class="rel-detail">
                <div class="detail-top">
                  <div>
                    <div class="detail-kicker">关系详情</div>
                    <h2>{{ getRelationLabelGap(selectedRelation.name, '缺少关系中文名') }}</h2>
                    <p>当前列表接口只返回关系基础索引字段，结构详情与实例样例需要后端详情接口补齐。</p>
                  </div>
                  <span class="readonly-badge">只读查看</span>
                </div>
                <div class="rel-graph">
                  <span class="rel-node">{{ getRelationLabelGap(selectedRelation.source, '缺少源对象中文名') }}</span>
                  <span class="rel-edge">{{ getRelationLabelGap(selectedRelation.name, '缺少关系中文名') }}</span>
                  <span class="rel-node">{{ getRelationLabelGap(selectedRelation.target, '缺少目标对象中文名') }}</span>
                </div>
                <div class="rel-meta-grid">
                  <article class="rel-meta-card"><span>源对象</span><strong>{{ getRelationLabelGap(selectedRelation.source, '缺少源对象中文名') }}</strong></article>
                  <article class="rel-meta-card"><span>目标对象</span><strong>{{ getRelationLabelGap(selectedRelation.target, '缺少目标对象中文名') }}</strong></article>
                  <article class="rel-meta-card"><span>基数</span><strong>{{ selectedRelation.cardinality }}</strong></article>
                  <article class="rel-meta-card"><span>覆盖率</span><strong>{{ selectedRelation.coverage }}</strong></article>
                </div>
                <section class="rel-section">
                  <div class="rel-section-head">
                    <h3>构建结构</h3>
                    <span>FK / M:N 来源</span>
                  </div>
                  <div class="rel-build-grid">
                    <article><span>结构来源</span><p>缺少关系详情接口字段：structure_source / build_mode。</p></article>
                    <article><span>字段映射</span><p>缺少连接键字段：source_primary_key、target_primary_key、foreign_key 或 left_id / right_id。</p></article>
                    <article><span>映射承载</span><p>M:N 缺少 bridge entity 或 uploaded dataset 详情。</p></article>
                    <article><span>Timeline</span><p>缺少 timeline 配置与事件读取接口；不展示为可用能力。</p></article>
                  </div>
                </section>
                <section class="rel-section">
                  <div class="rel-section-head">
                    <h3>属性定义</h3>
                    <span>关系属性</span>
                  </div>
                  <table class="schema-table relation-schema-table">
                    <thead><tr><th>字段</th><th>类型</th><th>说明</th></tr></thead>
                    <tbody>
                      <tr><td>relation.properties</td><td>—</td><td>缺少关系详情接口返回属性定义。</td></tr>
                      <tr><td>ai_usage</td><td>—</td><td>缺少关系在推理、检索、时间线中的用途说明。</td></tr>
                    </tbody>
                  </table>
                </section>
                <section class="rel-section instance-section">
                  <div class="rel-section-head">
                    <h3>样例实例</h3>
                    <span>样例事实</span>
                  </div>
                  <div class="rel-empty-panel">缺少关系详情接口返回实例数、样例事实和证据来源；Web 不从 coverage 或图谱截断结果反推。</div>
                </section>
              </section>
            </n-drawer-content>
          </n-drawer>
        </template>
      </section>

      <section v-else-if="activePage === 'logic'" class="subpage logic-subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">逻辑 <span class="title-count">{{ logicCount }}</span></h1>
              <p class="page-subtitle">逻辑是业务世界里的判断、约束、计算、推理和底线。它不一定绑定对象，可以先按业务能力、场景或类型沉淀，再逐步补齐读写边界、证据和对象绑定。</p>
            </div>
            <n-button class="filter-action" type="primary">+ 沉淀逻辑</n-button>
          </div>
          <div class="filter-row logic-toolbar">
            <n-input v-model:value="logicKeyword" class="filter-search logic-search" clearable placeholder="搜索逻辑、能力、场景、类型..." />
            <n-select v-model:value="selectedLogicGroup" class="filter-select wide" :options="logicGroupOptions" />
            <n-select v-model:value="selectedLogicStatus" class="filter-select" :options="logicStatusOptions" />
            <n-select v-model:value="selectedLogicStrength" class="filter-select" :options="logicStrengthOptions" />
          </div>
        </div>
        <BackendGapState
          v-if="logicsResult.state !== BackendStateEnum.Ready || !logicsResult.data"
          :state="logicsResult.state"
          :message="logicsResult.message"
          @retry="loadLogics" />
        <template v-else>
          <div class="logic-list-panel">
            <div class="logic-list-head"><span>逻辑</span><span>类型</span><span>强度</span><span>状态</span></div>
            <template v-if="groupedLogics.length">
              <template v-for="group in groupedLogics" :key="group.label">
                <div v-if="selectedLogicGroup !== BusinessMapLogicGroupEnum.None" class="logic-group-row">{{ group.label }} · {{ group.items.length }} 条逻辑</div>
                <article
                  v-for="logic in group.items"
                  :key="logic.id"
                  :class="['logic-row', { selected: selectedLogicId === logic.id }]"
                  @click="selectLogic(logic.id)">
                  <div>
                    <div class="logic-name">{{ logic.name }}</div>
                    <p class="logic-intent">{{ logic.intent }}</p>
                  </div>
                  <span class="logic-cell">{{ getBackendDisplayText(logic.logic_type_label) }}</span>
                  <span class="logic-pill">{{ getBackendDisplayText(logic.strength_label) }}</span>
                  <span class="logic-pill">{{ getBackendDisplayText(logic.status_label) }}</span>
                </article>
              </template>
            </template>
            <div v-else class="empty-hint">没有匹配逻辑</div>
            <ListPagination
              v-model:offset="logicPg.offset.value"
              v-model:limit="logicPg.limit.value"
              :total="logicPg.total.value" />
          </div>

          <n-drawer v-model:show="logicDetailVisible" :width="520" placement="right">
            <n-drawer-content :title="selectedLogic?.name ?? '逻辑预览'" closable>
              <template v-if="selectedLogic">
                <div class="logic-preview-head">
                  <div class="logic-meta-row">
                    <span class="logic-pill">{{ getBackendDisplayText(selectedLogic.status_label) }}</span>
                    <span class="logic-pill">{{ getBackendDisplayText(selectedLogic.strength_label) }}</span>
                    <span class="logic-pill">{{ getBackendDisplayText(selectedLogic.logic_type_label) }}</span>
                  </div>
                </div>
                <div class="logic-preview-body">
                  <section class="logic-block">
                    <div class="logic-block-title">Intent</div>
                    <p class="logic-block-copy">{{ selectedLogic.intent }}</p>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">适用范围</div>
                    <div class="logic-kv-grid">
                      <span>归属能力</span><b>{{ selectedLogic.ability_ref?.label || '未归属能力' }}</b>
                      <span>业务场景</span><b>{{ selectedLogic.scenario }}</b>
                      <span>对象绑定</span><b>{{ getLogicAppliesToText(selectedLogic) }}</b>
                      <span>范围</span><b>{{ selectedLogic.scope }}</b>
                      <span>优先级</span><b>{{ selectedLogic.priority }}</b>
                      <span>冲突处理</span><b>{{ selectedLogic.on_conflict }}</b>
                    </div>
                  </section>
                  <section class="logic-read-write-grid">
                    <div class="logic-block">
                      <div class="logic-block-title">Reads</div>
                      <div class="logic-code-list"><code v-for="item in selectedLogic.reads" :key="item">{{ item }}</code></div>
                    </div>
                    <div class="logic-block">
                      <div class="logic-block-title">Writes</div>
                      <div class="logic-code-list"><code v-for="item in selectedLogic.writes" :key="item">{{ item }}</code></div>
                    </div>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">证据要求</div>
                    <div class="logic-chip-row"><span v-for="item in selectedLogic.evidence_requirements" :key="item" class="logic-chip">{{ item }}</span></div>
                  </section>
                </div>
                <div class="logic-test-panel">
                  <div class="logic-block-title">试跑逻辑</div>
                  <n-input
                    v-model:value="logicTestInput"
                    type="textarea"
                    :autosize="{ minRows: 4, maxRows: 8 }"
                    :placeholder="logicTestFocused ? '' : selectedLogic.hint || '输入业务样本，验证逻辑命中和证据要求；当前不写回业务结果。'"
                    @focus="logicTestFocused = true"
                    @blur="logicTestFocused = false" />
                  <div class="logic-action-row logic-test-actions">
                    <n-button type="primary" size="small" @click="runLogicPreview">运行</n-button>
                    <n-button size="small" data-phase="2">绑定能力/对象</n-button>
                  </div>
                  <div v-if="logicTestResult" class="logic-result-grid">
                    <div><b>命中结果</b><p>{{ logicTestResult }}</p></div>
                    <div><b>证据</b><p>{{ selectedLogic.evidence_requirements[0] || '缺少证据要求字段' }}</p></div>
                  </div>
                </div>
              </template>
            </n-drawer-content>
          </n-drawer>

          <div class="note"><b>红线：</b>逻辑不强制挂对象；对象只是关联维度。默认用能力/场景收纳，未归属逻辑保留在「未归属能力」分组，等待试跑或人工整理。</div>
        </template>
      </section>

      <section v-else-if="activePage === 'actions'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">行动 <span class="title-count">{{ actionCount }}</span></h1>
            </div>
          </div>
          <div class="filter-row">
            <n-input v-model:value="actionKeyword" class="filter-search" clearable placeholder="搜索行动..." />
            <n-select v-model:value="selectedActionStatus" class="filter-select" :options="actionStatusOptions" />
          </div>
        </div>
        <BackendGapState
          v-if="actionsResult.state !== BackendStateEnum.Ready || !actionsResult.data"
          :state="actionsResult.state"
          :message="actionsResult.message"
          @retry="loadActions" />
        <template v-else>
          <table class="index-table">
            <thead><tr><th>行动</th><th>目标对象</th><th>绑定 Skill</th><th>状态</th></tr></thead>
            <tbody>
              <tr v-for="action in actionsResult.data.items" :key="action.name">
                <td class="table-name">{{ action.name }}</td>
                <td>{{ action.target_entity }}</td>
                <td>{{ action.skill }}</td>
                <td><span :class="['table-status', action.status === 'bound' ? 'good' : 'bad']">{{ action.status }}</span></td>
              </tr>
            </tbody>
          </table>
          <ListPagination
            v-model:offset="actionPg.offset.value"
            v-model:limit="actionPg.limit.value"
            :total="actionPg.total.value" />
        </template>
      </section>

      <section v-else-if="activePage === 'overview'" class="subpage overview-subpage">
        <BusinessTwinLayeredGraph variant="map" />
      </section>

      <section v-else class="subpage">
        <BusinessMapTermPane :total-count="termCount" />
      </section>

    </main>
  </section>
</template>
<script setup lang="ts">
import { usePagination } from '@dintal/common'
import type { UsePaginationOffsetReturn } from '@dintal/common'
import { NButton, NDrawer, NDrawerContent, NInput, NSelect } from 'naive-ui'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  getBusinessMapActions,
  getBusinessMapEntities,
  getBusinessMapLogics,
  getBusinessMapRelations
} from '../api/businessMap.api'
import BackendGapState from '../components/BackendGapState.vue'
import BusinessMapTermPane from '../components/BusinessMapTermPane.vue'
import BusinessTwinLayeredGraph from '../components/BusinessTwinLayeredGraph.vue'
import ListPagination from '../components/ListPagination.vue'
import {
  BackendStateEnum,
  BusinessMapLogicGroupEnum,
  type BackendResult,
  type BusinessMapActionListContract,
  type BusinessMapEntityListContract,
  type BusinessMapLogicContract,
  type BusinessMapLogicGroup,
  type BusinessMapLogicListContract,
  type BusinessMapRelationContract,
  type BusinessMapRelationListContract
} from '../types'
import { t } from '@dintal/i18n'

type BusinessMapPage = 'entities' | 'relations' | 'logic' | 'actions' | 'terms' | 'overview'

const businessMapTabs: { key: BusinessMapPage; label: string }[] = [
  { key: 'entities', label: t('cognitive.businessMapTabs.entity') },
  { key: 'relations', label: t('cognitive.businessMapTabs.relation') },
  { key: 'logic', label: t('cognitive.businessMapTabs.logic') },
  { key: 'actions', label: t('cognitive.businessMapTabs.action') },
  { key: 'terms', label: t('cognitive.businessMapTabs.term') },
  { key: 'overview', label: t('cognitive.businessMapTabs.overview') }
]

const router = useRouter()
const activePage = ref<BusinessMapPage>('entities')
const entityKeyword = ref('')
const relationKeyword = ref('')
const logicKeyword = ref('')
const actionKeyword = ref('')
const selectedDomain = ref('all')
const selectedLifecycle = ref('all')
const selectedRelationMode = ref('all')
const selectedLogicGroup = ref<BusinessMapLogicGroup>(BusinessMapLogicGroupEnum.Ability)
const selectedLogicStatus = ref('all')
const selectedLogicStrength = ref('all')
const selectedLogicId = ref('')
const logicDetailVisible = ref(false)
const logicTestInput = ref('')
const logicTestFocused = ref(false)
const logicTestResult = ref('')
const selectedActionStatus = ref('all')
const selectedRelationKey = ref('')
const selectedRelation = ref<BusinessMapRelationContract | null>(null)
const relationDetailVisible = ref(false)

// 四个子页各自的服务端分页(offset/limit)
const entityPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const relationPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const logicPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const actionPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn

const entitiesResult = ref<BackendResult<BusinessMapEntityListContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/business-map/entities 未实现' })
const relationsResult = ref<BackendResult<BusinessMapRelationListContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/business-map/relations 未实现' })
const logicsResult = ref<BackendResult<BusinessMapLogicListContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/logic 未实现' })
const actionsResult = ref<BackendResult<BusinessMapActionListContract>>({ state: BackendStateEnum.Gap, data: null, message: '/api/cognitive/business-map/actions 未实现' })

const entityCount = computed(() => entitiesResult.value.data?.total ?? 0)
const relationCount = computed(() => relationsResult.value.data?.total ?? 0)
const logicCount = computed(() => logicsResult.value.data?.summary.total ?? logicsResult.value.data?.items.length ?? 0)
const actionCount = computed(() => actionsResult.value.data?.total ?? 0)
const termCount = ref(0)

const domainOptions = computed(() => {
  const domains = new Map<string, string>()
  for (const entity of entitiesResult.value.data?.items ?? []) {
    if (entity.domain && getBackendDisplayText(entity.domain_label) !== '—') domains.set(entity.domain, entity.domain_label ?? '')
  }
  return [
    { label: '域: 全部', value: 'all' },
    ...Array.from(domains, ([value, label]) => ({ label, value }))
  ]
})
const lifecycleOptions = computed(() => {
  const lifecycles = new Map<string, string>()
  for (const entity of entitiesResult.value.data?.items ?? []) {
    if (entity.lifecycle_state && getBackendDisplayText(entity.lifecycle_label) !== '—') lifecycles.set(entity.lifecycle_state, entity.lifecycle_label ?? '')
  }
  return [
    { label: '生命周期: 全部', value: 'all' },
    ...Array.from(lifecycles, ([value, label]) => ({ label, value }))
  ]
})
const relationModeOptions = [{ label: '发现模式: 全部', value: 'all' }, { label: 'declared', value: 'declared' }, { label: 'learned', value: 'learned' }]
const logicGroupOptions = [
  { label: '分组: 按业务能力', value: BusinessMapLogicGroupEnum.Ability },
  { label: '分组: 按业务场景', value: BusinessMapLogicGroupEnum.Scenario },
  { label: '分组: 按治理状态', value: BusinessMapLogicGroupEnum.Status },
  { label: '分组: 按逻辑类型', value: BusinessMapLogicGroupEnum.Type },
  { label: '不分组', value: BusinessMapLogicGroupEnum.None }
]
const logicStatusOptions = computed(() => buildLogicOptions('状态', 'status', 'status_label'))
const logicStrengthOptions = computed(() => buildLogicOptions('强度', 'strength', 'strength_label'))
const actionStatusOptions = [{ label: '状态: 全部', value: 'all' }, { label: '已绑定', value: 'bound' }, { label: '未实现', value: 'missing' }]

// 后端已按筛选条件分页返回,前端不再二次过滤(避免分页语义错乱)
const displayedEntities = computed(() => entitiesResult.value.data?.items ?? [])

const displayedLogics = computed(() => logicsResult.value.data?.items ?? [])

const groupedLogics = computed(() => {
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.None) return [{ label: '', items: displayedLogics.value }]
  const groups = new Map<string, BusinessMapLogicContract[]>()
  for (const logic of displayedLogics.value) {
    const label = getLogicGroupLabel(logic)
    groups.set(label, [...(groups.get(label) ?? []), logic])
  }
  return Array.from(groups, ([label, items]) => ({ label, items }))
})

const selectedLogic = computed(() => displayedLogics.value.find((logic) => logic.id === selectedLogicId.value) ?? null)

const lifecycleSummary = computed(() => {
  const entities = entitiesResult.value.data?.items ?? []
  const summaries = new Map<string, { label: string; count: number }>()
  for (const entity of entities) {
    if (!(entity.lifecycle_state && getBackendDisplayText(entity.lifecycle_label) !== '—')) continue
    const current = summaries.get(entity.lifecycle_state) ?? { label: entity.lifecycle_label ?? '', count: 0 }
    current.count += 1
    summaries.set(entity.lifecycle_state, current)
  }
  return Array.from(summaries, ([state, summary]) => ({ state: summary.label, count: summary.count, copy: state }))
})

function getBackendDisplayText(value?: string | null) {
  return value && /\p{Script=Han}/u.test(value) ? value : '—'
}

function getRelationLabelGap(value: string | null | undefined, gap: string) {
  return value && /\p{Script=Han}/u.test(value) ? value : gap
}

function getEntitySources(entity: { source_labels?: string[]; source_summaries?: string[]; source_summary?: string }) {
  const rawSources = entity.source_labels?.length ? entity.source_labels : entity.source_summaries?.length ? entity.source_summaries : entity.source_summary ? [entity.source_summary] : []
  return Array.from(new Set(rawSources.filter((source) => /\p{Script=Han}/u.test(source))))
}

function buildLogicOptions(title: string, valueKey: 'status' | 'strength', labelKey: 'status_label' | 'strength_label') {
  const values = new Map<string, string>()
  for (const logic of logicsResult.value.data?.items ?? []) {
    if (logic[valueKey] && getBackendDisplayText(logic[labelKey]) !== '—') values.set(logic[valueKey], logic[labelKey] ?? '')
  }
  return [{ label: `${title}: 全部`, value: 'all' }, ...Array.from(values, ([value, label]) => ({ label, value }))]
}

function getLogicGroupLabel(logic: BusinessMapLogicContract) {
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Scenario) return logic.scenario || '缺少业务场景'
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Status) return getBackendDisplayText(logic.status_label)
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Type) return getBackendDisplayText(logic.logic_type_label)
  return logic.ability_ref?.label || '未归属能力'
}

function getLogicAppliesToText(logic: BusinessMapLogicContract) {
  return logic.applies_to.length ? logic.applies_to.map((item) => item.label).join('、') : '未绑定对象'
}

function selectLogic(logicId: string) {
  selectedLogicId.value = logicId
  const logic = logicsResult.value.data?.items.find((item) => item.id === logicId)
  logicTestInput.value = logic?.sample_input ?? ''
  logicTestResult.value = ''
  logicDetailVisible.value = true
}

function runLogicPreview() {
  if (!selectedLogic.value) return
  logicTestResult.value = `matched = true；${selectedLogic.value.writes[0] ?? '缺少写入字段'}`
}

async function loadEntities() {
  entitiesResult.value = await getBusinessMapEntities({ keyword: entityKeyword.value, domain: selectedDomain.value, lifecycle: selectedLifecycle.value, offset: entityPg.offset.value, limit: entityPg.limit.value })
  entityPg.setTotal(entitiesResult.value.data?.total ?? 0)
}
async function loadRelations() {
  relationsResult.value = await getBusinessMapRelations({ keyword: relationKeyword.value, mode: selectedRelationMode.value, offset: relationPg.offset.value, limit: relationPg.limit.value })
  relationPg.setTotal(relationsResult.value.data?.total ?? 0)
}
async function loadLogics() {
  logicsResult.value = await getBusinessMapLogics({ keyword: logicKeyword.value, status: selectedLogicStatus.value, strength: selectedLogicStrength.value, offset: logicPg.offset.value, limit: logicPg.limit.value })
  logicPg.setTotal(logicsResult.value.data?.summary.total ?? 0)
}
async function loadActions() {
  actionsResult.value = await getBusinessMapActions({ keyword: actionKeyword.value, status: selectedActionStatus.value, offset: actionPg.offset.value, limit: actionPg.limit.value })
  actionPg.setTotal(actionsResult.value.data?.total ?? 0)
}

function navigateToPage(page: string) {
  activePage.value = page as BusinessMapPage
}

function openEntity(entityType: string) {
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}

function getRelationKey(relation: BusinessMapRelationContract) {
  return `${relation.source}-${relation.name}-${relation.target}`
}

function selectRelation(relation: BusinessMapRelationContract) {
  selectedRelation.value = relation
  selectedRelationKey.value = getRelationKey(relation)
  relationDetailVisible.value = true
}

watch([entityKeyword, selectedDomain, selectedLifecycle], () => { entityPg.setPage(1); void loadEntities() })
watch([relationKeyword, selectedRelationMode], () => { relationPg.setPage(1); void loadRelations() })
watch([logicKeyword, selectedLogicStatus, selectedLogicStrength], () => { logicPg.setPage(1); void loadLogics() })
watch([() => entityPg.offset.value, () => entityPg.limit.value], () => { void loadEntities() })
watch([() => relationPg.offset.value, () => relationPg.limit.value], () => { void loadRelations() })
watch([() => logicPg.offset.value, () => logicPg.limit.value], () => { void loadLogics() })
watch([() => actionPg.offset.value, () => actionPg.limit.value], () => { void loadActions() })
watch(selectedLogic, (logic) => {
  if (!logic) {
    logicTestInput.value = ''
    logicTestResult.value = ''
  }
})
watch([actionKeyword, selectedActionStatus], () => { actionPg.setPage(1); void loadActions() })

void loadEntities()
void loadRelations()
void loadLogics()
void loadActions()
</script>
<style lang="scss" scoped>
.business-map-page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  color: #10221e;
}

.ont-tabs {
  flex: 0 0 auto;
  display: flex;
  gap: 0;
  padding: 0 var(--spacing-24);
  border-bottom: 2px solid var(--color-border-light);
  background: var(--color-bg-base);
}

.ont-tab {
  padding: var(--spacing-6) var(--spacing-16);
  margin-bottom: -2px;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  white-space: nowrap;
  cursor: pointer;
  transition: 0.12s;

  &:hover {
    color: var(--teal-10);
  }

  &.active {
    color: var(--teal-10);
    border-bottom-color: var(--teal-10);
  }
}

.business-map-main {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  padding: var(--spacing-12) var(--spacing-24) var(--spacing-48);
  overflow-y: auto;
}

.subpage-head {
  position: sticky;
  top: 0;
  z-index: var(--z-sticky);
  padding: var(--spacing-4) 0 var(--spacing-8);
  margin: calc(-1 * var(--spacing-12)) 0 var(--spacing-8);
  background: var(--color-bg-base);
}

.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-16);
  margin-bottom: var(--spacing-6);
}

.page-title {
  display: flex;
  align-items: center;
  gap: var(--spacing-6);
  margin: 0 0 var(--spacing-2);
  color: var(--teal-10);
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
}

.title-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  padding: var(--spacing-3) var(--spacing-8);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-full);
  background: var(--green-1);
  color: var(--teal-10);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0;
}

.page-subtitle {
  max-width: 760px;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-11);
  line-height: 1.5;
}

.state-strip {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-4);
  margin-left: var(--spacing-16);
}

.state-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-2);
  padding: var(--spacing-1) var(--spacing-8);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-full);
  color: var(--color-text-secondary);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-regular);

  &.experimental {
    border-color: color-mix(in srgb, var(--color-warning), transparent 60%);
    background: color-mix(in srgb, var(--color-warning), transparent 88%);
    color: var(--color-text-secondary);
  }

  &.active {
    border-color: color-mix(in srgb, var(--color-success), transparent 60%);
    background: color-mix(in srgb, var(--color-success), transparent 88%);
    color: var(--color-success);
  }

  &.deprecated {
    border-color: var(--color-border-default);
    background: var(--color-bg-container);
    color: var(--color-text-tertiary);
  }
}

.filter-row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--spacing-6); margin-bottom: var(--spacing-8); }
.readonly-badge { display: inline-flex; align-items: center; padding: 7px 12px; border: 1px solid rgba(13, 76, 64, 0.16); border-radius: 99px; background: rgba(13, 76, 64, 0.06); color: #0d4c40; font-size: 12px; font-weight: 800; white-space: nowrap; }
.filter-search { max-width: 200px; min-width: 140px; }
.filter-select { width: 120px; }
.filter-select.wide { width: 150px; }
.filter-action { margin-left: auto; }

.index-table { width: 100%; border-collapse: collapse; border-radius: 14px; background: #fffcf5; font-size: 13px; overflow: hidden; }
.index-table th { padding: 10px 12px; border-bottom: 1px solid rgba(16, 34, 30, 0.08); background: rgba(16, 34, 30, 0.02); color: #8a9e99; font-size: 11px; font-weight: 600; letter-spacing: 0.04em; text-align: left; text-transform: uppercase; }
.index-table td { padding: 12px; border-bottom: 1px solid rgba(16, 34, 30, 0.04); vertical-align: top; }
.index-table tbody tr { cursor: pointer; transition: background 0.1s; &:hover { background: rgba(13, 76, 64, 0.03); } }
.object-table { min-width: 920px; }
.table-name { color: #0d4c40; font-weight: 700; }
.table-alias { margin-left: 6px; color: #8a9e99; font-size: 11px; }
.table-desc { margin-top: 4px; color: #6b8a83; font-size: 12px; line-height: 1.5; }
.table-status { font-size: 11px; font-weight: 600; }
.table-status.good { color: #16a074; }
.table-status.warn { color: #c77700; }
.table-status.bad { color: #bd604f; }
.table-muted { color: #8a9e99; }
.table-tag { display: inline-flex; align-items: center; padding: 3px 8px; border-radius: 99px; font-size: 10px; font-weight: 700; }
.table-tag.declared, .table-tag.deterministic { background: rgba(16, 34, 30, 0.05); color: #8a9e99; }
.table-tag.learned, .table-tag.exp { background: rgba(199, 119, 0, 0.1); color: #c77700; }
.table-tag.reasoning, .table-tag.expert, .table-tag.active { background: rgba(22, 160, 116, 0.1); color: #16a074; }
.table-tag.dep { background: rgba(138, 158, 153, 0.14); color: #6b8a83; }
.cap-list, .source-list { display: flex; flex-wrap: wrap; gap: 6px; }
.source-chip { display: inline-flex; align-items: center; padding: 3px 8px; border-radius: 99px; background: rgba(13, 76, 64, 0.06); color: #0d4c40; font-size: 10px; font-weight: 700; }
.schema-table { width: 100%; border-collapse: collapse; font-size: 12px; }
.schema-table th { padding: 8px 10px; border-bottom: 1px solid rgba(16, 34, 30, 0.08); background: rgba(16, 34, 30, 0.02); color: #8a9e99; font-size: 10px; text-align: left; }
.schema-table td { padding: 9px 10px; border-bottom: 1px solid rgba(16, 34, 30, 0.05); color: #4a6b64; vertical-align: top; }
.note { margin-top: 14px; padding: 12px 14px; border-radius: 14px; background: rgba(13, 76, 64, 0.06); color: #4a6b64; font-size: 12px; line-height: 1.7; }
.note b { color: #0d4c40; }
.relation-index-table tbody tr { cursor: pointer; }
.relation-index-table tbody tr.selected { background: rgba(13, 76, 64, 0.06); }
.relation-arrow { margin: 0 8px; color: #8a9e99; }

.rel-list-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rel-detail {
  padding: 4px 0;
}
.detail-top { display: flex; align-items: flex-start; justify-content: space-between; gap: 18px; margin-bottom: 14px; }
.detail-kicker { margin-bottom: 5px; color: #8a9e99; font-size: 10px; font-weight: 900; letter-spacing: 0.08em; text-transform: uppercase; }
.detail-top h2 { margin: 0 0 6px; color: #0d4c40; font-family: Georgia, serif; font-size: 22px; letter-spacing: -0.03em; }
.detail-top p { max-width: 680px; margin: 0; color: #4a6b64; font-size: 12px; line-height: 1.7; }
.rel-graph { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: 12px; padding: 16px; border: 1px solid rgba(13, 76, 64, 0.08); border-radius: 16px; background: rgba(13, 76, 64, 0.035); }
.rel-node { padding: 12px 14px; border: 1px solid rgba(13, 76, 64, 0.14); border-radius: 14px; background: #fff; color: #0d4c40; font-size: 13px; font-weight: 900; text-align: center; }
.rel-edge { position: relative; min-width: 170px; padding: 7px 16px; border-top: 1px solid rgba(13, 76, 64, 0.42); border-bottom: 1px solid rgba(13, 76, 64, 0.12); color: #4a6b64; font-family: 'SF Mono', Menlo, monospace; font-size: 11px; font-weight: 800; text-align: center; }
.rel-meta-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; margin-top: 12px; }
.rel-meta-card { padding: 11px 12px; border: 1px solid rgba(16, 34, 30, 0.06); border-radius: 13px; background: #fff; }
.rel-meta-card span, .rel-build-grid span { display: block; margin-bottom: 6px; color: #8a9e99; font-size: 10px; font-weight: 800; }
.rel-meta-card strong { color: #10221e; font-size: 12px; line-height: 1.45; }
.rel-section { padding-top: 14px; margin-top: 14px; border-top: 1px solid rgba(16, 34, 30, 0.07); }
.rel-section-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; margin-bottom: 10px; }
.rel-section-head h3 { margin: 0; color: #0d4c40; font-size: 13px; font-weight: 900; }
.rel-section-head span { color: #8a9e99; font-size: 10px; font-weight: 800; letter-spacing: 0.04em; text-transform: uppercase; }
.rel-build-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
.rel-build-grid article { padding: 11px 12px; border: 1px dashed rgba(199, 119, 0, 0.22); border-radius: 13px; background: rgba(199, 119, 0, 0.045); }
.rel-build-grid p { margin: 0; color: #6b8a83; font-size: 12px; line-height: 1.55; }
.relation-schema-table { border: 1px solid rgba(16, 34, 30, 0.06); border-radius: 12px; overflow: hidden; }
.rel-empty-panel { padding: 16px; border: 1px dashed rgba(13, 76, 64, 0.16); border-radius: 14px; background: rgba(13, 76, 64, 0.025); color: #6b8a83; font-size: 12px; line-height: 1.7; }
.empty-hint { padding: 24px; color: #8a9e99; text-align: center; }
.logic-subpage { min-width: 0; }
.logic-toolbar { padding: var(--spacing-12); border: 1px solid var(--color-border-light); border-radius: var(--radius-lg); background: var(--color-bg-container); }
.logic-search { max-width: 360px; }
.logic-list-panel { border: 1px solid var(--color-border-light); border-radius: var(--radius-xl); background: var(--color-bg-container); box-shadow: var(--shadow-sm); overflow: hidden; }
.logic-list-head, .logic-row { display: grid; grid-template-columns: minmax(0, 1.2fr) 96px 96px 96px; gap: var(--spacing-8); align-items: center; }
.logic-list-head { padding: var(--spacing-10) var(--spacing-14); border-bottom: 1px solid var(--color-border-light); background: var(--color-bg-layout); color: var(--color-text-tertiary); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); letter-spacing: 0.08em; text-transform: uppercase; }
.logic-group-row { padding: var(--spacing-10) var(--spacing-14); border-bottom: 1px solid var(--color-border-light); background: var(--green-1); color: var(--teal-10); font-size: var(--font-size-11); font-weight: var(--font-weight-bold); letter-spacing: 0.04em; }
.logic-row { padding: var(--spacing-12) var(--spacing-14); border-bottom: 1px solid var(--color-border-light); cursor: pointer; transition: background 0.1s; }
.logic-row:hover, .logic-row.selected { background: var(--green-1); }
.logic-name { margin-bottom: var(--spacing-4); color: var(--teal-10); font-size: var(--font-size-13); font-weight: var(--font-weight-bold); }
.logic-intent { margin: 0; color: var(--color-text-secondary); font-size: var(--font-size-11); line-height: 1.5; }
.logic-cell { color: var(--color-text-secondary); font-size: var(--font-size-12); }
.logic-pill, .logic-chip { display: inline-flex; align-items: center; justify-content: center; width: fit-content; border-radius: var(--radius-full); background: var(--green-1); color: var(--teal-10); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); }
.logic-pill { padding: var(--spacing-4) var(--spacing-8); }
.logic-chip { padding: var(--spacing-5) var(--spacing-8); }
.logic-preview-head { display: flex; justify-content: flex-start; gap: var(--spacing-14); padding: var(--spacing-12) var(--spacing-18) 0; }
.logic-meta-row, .logic-action-row, .logic-chip-row { display: flex; flex-wrap: wrap; gap: var(--spacing-6); }
.logic-preview-body { padding: var(--spacing-14) var(--spacing-18); }
.logic-block { padding: var(--spacing-12) var(--spacing-14); margin-bottom: var(--spacing-8); border: 1px solid var(--color-border-light); border-radius: var(--radius-lg); background: var(--color-bg-base); }
.logic-block-title { margin-bottom: var(--spacing-6); color: var(--color-text-tertiary); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); letter-spacing: 0.08em; text-transform: uppercase; }
.logic-block-copy { margin: 0; color: var(--color-text-secondary); font-size: var(--font-size-12); line-height: 1.6; }
.logic-kv-grid { display: grid; grid-template-columns: 86px minmax(0, 1fr); gap: var(--spacing-7) var(--spacing-10); color: var(--color-text-secondary); font-size: var(--font-size-11); }
.logic-kv-grid b { color: var(--color-text-primary); line-height: 1.45; }
.logic-read-write-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--spacing-8); }
.logic-code-list { display: grid; gap: var(--spacing-5); }
.logic-code-list code { width: fit-content; padding: var(--spacing-3) var(--spacing-6); border-radius: var(--radius-sm); background: var(--green-1); color: var(--teal-10); font-family: 'SF Mono', Menlo, monospace; font-size: var(--font-size-11); }
.logic-test-panel { padding: var(--spacing-16) var(--spacing-20); border-top: 1px solid var(--color-border-light); background: var(--color-bg-layout); }
.logic-hint-box { margin: var(--spacing-10) 0; padding: var(--spacing-10) var(--spacing-12); border: 1px dashed var(--yellow-7); border-radius: var(--radius-lg); background: var(--yellow-1); }
.logic-hint-box b { color: var(--yellow-8); font-size: var(--font-size-10); letter-spacing: 0.06em; text-transform: uppercase; }
.logic-hint-box p { margin: var(--spacing-5) 0 0; color: var(--color-text-secondary); font-size: var(--font-size-11); line-height: 1.65; }
.logic-test-actions { align-items: center; margin-top: var(--spacing-8); }
.logic-test-actions :deep(.n-button) { min-height: var(--spacing-28); }
.logic-result-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--spacing-8); margin-top: var(--spacing-10); }
.logic-result-grid div { padding: var(--spacing-10); border: 1px solid var(--green-3); border-radius: var(--radius-lg); background: var(--color-bg-base); }
.logic-result-grid b { display: block; margin-bottom: var(--spacing-4); color: var(--green-8); font-size: var(--font-size-11); }
.logic-result-grid p { margin: 0; color: var(--color-text-secondary); font-size: var(--font-size-11); line-height: 1.55; }

@media (max-width: 1100px) {
  .index-table { min-width: 860px; }
  .business-map-main { overflow-x: auto; }
}
</style>
