<template>
  <section class="mg-page">
    <!-- 页面标题只描述当前能力；观察视角属于工具栏控件。 -->
    <div class="page-header">
      <div class="ph-left">
        <h1>{{ t('cognitive.nav.metaGovernance') }}</h1>
        <p>{{ t('cognitive.metadataGovernance.headerSubtitle') }}</p>
      </div>
    </div>

    <div class="meta-toolbar">
      <span class="view-label">观察视角</span>
      <div class="view-switcher" role="group" aria-label="元数据观察视角">
        <button :class="{ active: currentView === 'overview' }" @click="switchView('overview')">{{ t('cognitive.metadataGovernance.viewOverview') }}</button>
        <button :class="{ active: currentView === 'source' }" @click="switchView('source')">{{ t('cognitive.metadataGovernance.viewSource') }}</button>
        <button :class="{ active: currentView === 'category' }" @click="switchView('category')">{{ t('cognitive.metadataGovernance.viewCategory') }}</button>
        <button :class="{ active: currentView === 'topology' }" @click="switchView('topology')">{{ t('cognitive.metadataGovernance.viewTopology') }}</button>
      </div>

      <template v-if="currentView !== 'overview'">
        <span class="tb-sep"></span>
        <span class="gap-label">{{ t('cognitive.metadataGovernance.gapLabel') }}</span>
      <button :class="['gpill', 'g-pending', { active: activeGap === 'pending' }]" @click="toggleGap('pending')">
        <span class="gdot"></span>{{ t('cognitive.metadataGovernance.gapPending') }}<b>{{ gapCounts.pending }}</b>
      </button>
      <button :class="['gpill', 'g-unmapped', { active: activeGap === 'unmapped' }]" @click="toggleGap('unmapped')">
        <span class="gdot"></span>{{ t('cognitive.metadataGovernance.gapUnmapped') }}<b>{{ gapCounts.unmapped }}</b>
      </button>
      <button :class="['gpill', 'g-unnamed', { active: activeGap === 'unnamed' }]" @click="toggleGap('unnamed')">
        <span class="gdot"></span>{{ t('cognitive.metadataGovernance.gapUnnamed') }}<b>{{ gapCounts.unnamed }}</b>
      </button>
      <button v-if="activeGap" class="gpill-clear" @click="activeGap = ''">{{ t('cognitive.metadataGovernance.clearFilter') }}</button>

      <!-- 来源视角：数据源 select 下拉 -->
      <template v-if="currentView === 'source'">
        <div class="src-select-wrap">
          <span class="src-select-lbl">{{ t('cognitive.metadataGovernance.dataSource') }}</span>
          <select class="src-select" :value="selectedSrc" @change="setSrc(($event.target as HTMLSelectElement).value)">
            <option value="all">{{ t('cognitive.metadataGovernance.allSources') }}</option>
            <template v-if="sourcesResult.state === ServiceStateEnum.Ready && sourcesResult.data">
              <option v-for="src in sourcesResult.data.sources" :key="src.id" :value="src.id">{{ srcIcon(src.category) }} {{ src.name }}</option>
            </template>
          </select>
          <span class="src-select-arrow">▾</span>
        </div>
      </template>
      <!-- 分类视角：业务域 select 下拉 -->
      <template v-else-if="currentView === 'category'">
        <div class="src-select-wrap">
          <span class="src-select-lbl">{{ t('cognitive.metadataGovernance.domain') }}</span>
          <select class="src-select" v-model="selectedDomain">
            <option value="all">{{ t('cognitive.metadataGovernance.allDomains') }}</option>
            <template v-if="domainsResult.state === ServiceStateEnum.Ready && domainsResult.data">
              <option v-for="d in domainsResult.data" :key="d.id" :value="d.id">{{ d.name }}</option>
            </template>
          </select>
          <span class="src-select-arrow">▾</span>
        </div>
      </template>

      <button class="ai-global-btn" @click="recommendBizGlobal">
        <span class="ai-badge">AI</span>{{ t('cognitive.metadataGovernance.aiGlobal') }}
      </button>
      </template>
    </div>

    <!-- 全局 AI 推荐结果面板 -->
    <div v-if="aiGlobalVisible && currentView !== 'overview'" class="ai-global-panel">
      <div class="agp-head">
        <span class="ai-badge">AI</span>{{ t('cognitive.metadataGovernance.aiGlobalTitle') }}
        <button class="agp-close" @click="aiGlobalVisible = false">×</button>
      </div>
      <ServiceGapState
        v-if="aiGlobalResult.state === ServiceStateEnum.Gap || aiGlobalResult.state === ServiceStateEnum.Error"
        :state="aiGlobalResult.state"
        :message="t('cognitive.metadataGovernance.recommendBizGap')" />
      <div v-else-if="aiGlobalResult.state === ServiceStateEnum.Loading" class="agp-loading">{{ t('cognitive.metadataGovernance.recommendLoading') }}</div>
      <div v-else-if="!aiGlobalGroups.length" class="agp-empty">{{ t('cognitive.metadataGovernance.recommendNoCandidates') }}</div>
      <div v-else>
        <div v-for="g in aiGlobalGroups" :key="g.entityId" class="agp-ent">
          <span class="agp-ent-name">{{ g.entityLabel }}</span>
          <span class="agp-ent-cnt">{{ g.suggestions.length }} {{ t('cognitive.metadataGovernance.fieldsUnit') }}</span>
          <div v-for="s in g.suggestions" :key="s.name + s.biz" class="ai-biz-row">
            <span class="ai-biz-fn">{{ s.name }}</span>
            <span class="ai-biz-arrow">→</span>
            <span class="ai-biz-suggest">{{ s.biz }}</span>
            <span class="ai-biz-conf">{{ Math.round(s.confidence * 100) }}%</span>
            <button class="ai-biz-adopt" @click="adoptGlobalSuggestion(g, s)">{{ t('cognitive.metadataGovernance.recommendAdopt') }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- 总览视角：分类画像运行日报 -->
    <div v-if="currentView === 'overview'" class="ov-pane">
      <div class="ov-head">
        <h2>{{ t('cognitive.metadataGovernance.ovTitle') }}</h2>
        <span class="ov-date">{{ classificationDateLabel }}</span>
        <button class="ov-run-btn" type="button" :disabled="classificationRunning" @click="generateClassification">
          {{ classificationRunning ? '正在生成' : '生成分类画像' }}
        </button>
        <div class="ov-rules">
          <span class="ov-rules-lbl">{{ t('cognitive.metadataGovernance.ovRulesLbl') }}</span>
          <button class="ov-rule-chip" @click="openOvRule('db')"><span class="ov-rule-ico">🗄</span>{{ t('cognitive.metadataGovernance.ovRuleDb') }}</button>
          <button class="ov-rule-chip" @click="openOvRule('file')"><span class="ov-rule-ico">📁</span>{{ t('cognitive.metadataGovernance.ovRuleFile') }}</button>
        </div>
      </div>

      <div class="ov-stats">
        <div class="ov-stat">
          <div class="ov-stat-k">{{ t('cognitive.metadataGovernance.ovStatItems') }}</div>
          <div class="ov-stat-v">{{ classificationReport?.stats.total ?? '—' }}</div>
        </div>
        <div class="ov-stat">
          <div class="ov-stat-k">{{ t('cognitive.metadataGovernance.ovStatAuto') }}</div>
          <div class="ov-stat-v good">{{ classificationReport?.stats.auto_classified ?? '—' }}</div>
        </div>
        <div class="ov-stat">
          <div class="ov-stat-k">{{ t('cognitive.metadataGovernance.ovStatPending') }}</div>
          <div class="ov-stat-v gap">{{ classificationReport?.stats.pending ?? '—' }}</div>
        </div>
        <div class="ov-stat">
          <div class="ov-stat-k">{{ t('cognitive.metadataGovernance.ovStatDecided') }}</div>
          <div class="ov-stat-v"><b class="good">{{ classificationReport?.stats.confirmed ?? '—' }}</b> / <b class="danger">{{ classificationReport?.stats.rejected ?? '—' }}</b></div>
        </div>
      </div>

      <ServiceGapState
        v-if="classificationResult.state !== ServiceStateEnum.Ready"
        :state="classificationResult.state"
        :message="classificationResult.message"
        @retry="loadClassification" />

      <div v-else-if="!classificationResult.data?.run_id" class="ov-card-gap">
        <b>尚未生成分类运行</b>
        <p>系统会读取当前真实数据源对象；没有运行结果时不展示推测数量。</p>
        <button class="ov-btn ok" type="button" :disabled="classificationRunning" @click="generateClassification">生成分类画像</button>
      </div>

      <!-- 库表数据源卡片 -->
      <div class="ov-grp-title">🗄 {{ t('cognitive.metadataGovernance.ovGrpDb') }}</div>
      <div v-if="classificationResult.data?.table_cards.length" class="ov-card-grid">
        <article v-for="card in tablePage.items" :key="card.id" class="ov-class-card">
          <div class="ov-card-head"><strong>{{ card.name }}</strong><span :class="['status-badge', cardStatusTone(card.status)]">{{ cardStatusLabel(card.status) }}</span></div>
          <div class="ov-card-source">{{ card.src }} · {{ card.src_type }}</div>
          <div class="ov-card-class">{{ card.classification || '未形成分类' }} <small v-if="card.confidence">{{ Math.round(card.confidence * 100) }}%</small></div>
          <div class="ov-card-method">{{ cardMethodLabel(card.method) }}</div>
          <div v-if="card.evidence?.length" class="ov-card-evidence">证据：{{ card.evidence.join('、') }}</div>
          <div v-else class="ov-card-evidence">{{ card.reason }}</div>
          <div v-if="card.status === 'pending' || card.status === 'auto'" class="ov-card-actions">
            <button type="button" @click="decideCard(card, 'confirm')">确认</button><button type="button" @click="openCardFix(card)">修正</button><button type="button" @click="decideCard(card, 'reject')">驳回</button>
          </div>
          <div v-else-if="card.status === 'unknown'" class="ov-card-actions"><button type="button" @click="openCardFix(card)">指定分类</button></div>
        </article>
      </div>
      <div v-else class="ov-card-gap compact">当前运行没有可分类的库表对象。</div>
      <ListPagination v-bind="tablePage.controls" label="库表分类结果分页" />

      <!-- 文件数据源卡片 -->
      <div class="ov-grp-title">📁 {{ t('cognitive.metadataGovernance.ovGrpFile') }}</div>
      <div v-if="classificationResult.data?.file_cards.length" class="ov-card-grid">
        <article v-for="card in filePage.items" :key="card.id" class="ov-class-card">
          <div class="ov-card-head"><strong>{{ card.name }}</strong><span :class="['status-badge', cardStatusTone(card.status)]">{{ cardStatusLabel(card.status) }}</span></div>
          <div class="ov-card-source">{{ card.src }} · {{ card.src_type }}</div>
          <div class="ov-card-class">{{ card.status === 'content_required' ? '需补正文或文件画像' : (card.classification || '未形成分类') }}</div>
          <div class="ov-card-method">{{ cardMethodLabel(card.method) }}</div>
          <div class="ov-card-evidence">{{ card.reason }}</div>
        </article>
      </div>
      <div v-else class="ov-card-gap compact">当前运行没有文件对象；没有正文的文件不会被强行分类。</div>
      <ListPagination v-bind="filePage.controls" label="文件分类结果分页" />

      <div class="ov-footnote">{{ t('cognitive.metadataGovernance.ovFootnote') }}</div>
    </div>

    <!-- 聚类算法说明弹窗 -->
    <div v-if="ovRuleVisible" class="ov-fix-mask" @click.self="ovRuleVisible = false">
      <div class="ov-fix-box" style="width:560px">
        <div class="ov-fix-title">{{ ovRuleTitle }}</div>
        <div class="ov-fix-ai" style="color:#2563EB;background:rgba(181,122,78,0.06);border-color:rgba(181,122,78,0.2)">{{ ovRuleSub }}</div>
        <div class="ov-rule-body">{{ ovRuleBody }}</div>
        <div class="ov-fix-foot"><button class="ov-btn ok" @click="ovRuleVisible = false">{{ t('cognitive.metadataGovernance.ovRuleClose') }}</button></div>
      </div>
    </div>

    <!-- 问答式修正弹窗（后端未实现 → 提交显 Gap） -->
    <div v-if="ovFixVisible" class="ov-fix-mask" @click.self="ovFixVisible = false">
      <div class="ov-fix-box">
        <div class="ov-fix-title">{{ t('cognitive.metadataGovernance.ovFixTitle') }}</div>
        <div class="ov-fix-ai">{{ t('cognitive.metadataGovernance.ovFixAiHint') }}</div>
        <div class="ov-fix-q">{{ t('cognitive.metadataGovernance.ovFixQ') }}</div>
        <div class="ov-fix-reason">
          <label v-for="r in ovFixReasons" :key="r.value">
            <input type="radio" name="ovreason" :value="r.value" v-model="ovFixReason">
            <span><span class="rt">{{ r.title }}</span><br><span class="rd">{{ r.desc }}</span></span>
          </label>
        </div>
        <input class="ov-fix-other" v-model="ovFixOther" :placeholder="t('cognitive.metadataGovernance.ovFixOtherPh')">
        <div class="ov-fix-row">
          <span>{{ t('cognitive.metadataGovernance.ovFixTo') }}</span>
          <select v-model="ovFixTo">
            <option value="">{{ t('cognitive.metadataGovernance.ovFixSelectPh') }}</option>
            <option v-for="target in classificationTargets" :key="target" :value="target">{{ target }}</option>
          </select>
        </div>
        <div class="ov-fix-foot">
          <button class="ov-btn" @click="ovFixVisible = false">{{ t('cognitive.metadataGovernance.ovFixCancel') }}</button>
          <button class="ov-btn ok" @click="submitOvFix">{{ t('cognitive.metadataGovernance.ovFixSubmit') }}</button>
        </div>
      </div>
    </div>

    <!-- 实体视角内容 -->
    <div v-if="currentView !== 'overview'" class="tab-panel active">
      <!-- 来源视角 / 缺口：flat list + detail -->
      <div v-if="currentView === 'source' || activeGap" class="entity-split">
        <div class="entity-list">
          <ServiceGapState
            v-if="objectsResult.state !== ServiceStateEnum.Ready"
            :state="objectsResult.state"
            :message="objectsResult.message"
            @retry="loadObjects" />
          <template v-else>
            <NEmpty v-if="!filteredObjects.length" :description="t('cognitive.businessTwin.service.emptyDescription')" />
            <div
              v-for="obj in sourcePage.items"
              :key="obj.id"
              :class="['entity-list-item', { active: selectedObjectId === obj.id, pending: !obj.biz }]"
              @click="selectObject(obj.id)">
              <span v-if="!obj.biz" class="eli-pending-badge">{{ t('cognitive.metadataGovernance.unnamed') }}</span>
              <div class="eli-raw">{{ srcIcon(obj.src_type) }} {{ obj.raw || obj.id }}</div>
              <div :class="['eli-biz', { empty: !obj.biz }]">{{ obj.biz || t('cognitive.metadataGovernance.unnamed') }}</div>
              <div class="eli-meta">
                <span class="eli-fields">{{ obj.field_count }} {{ t('cognitive.metadataGovernance.fieldsUnit') }}</span>
                <div class="eli-bar"><div class="eli-bar-fill" :style="{ width: mappedPct(obj) + '%' }" /></div>
                <span class="eli-pct">{{ mappedPct(obj) }}%</span>
              </div>
            </div>
            <ListPagination v-bind="sourcePage.controls" label="元数据画像来源列表分页" />
          </template>
        </div>
        <div class="entity-detail">
          <EntityDetailPanel
            :object="selectedObject"
            :detail-result="entityDetailResult"
            :patching="patching"
            :biz-recommend="bizRecommendResult"
            :metric-recommend="metricRecommendResult"
            :recommending="recommending"
            @retry="loadEntity"
            @patch-field="patchField"
            @patch-entity="patchEntity"
            @trigger-biz-recommend="recommendBiz"
            @trigger-metric-recommend="recommendMetrics"
            @adopt-biz="adoptBizSuggestion"
            @metric-action="onMetricAction" />
        </div>
      </div>

      <!-- 分类视角：树 + detail -->
      <div v-else-if="currentView === 'category'" class="entity-split">
        <div class="entity-list">
          <ServiceGapState
            v-if="domainsResult.state === ServiceStateEnum.Gap"
            :state="domainsResult.state"
            :message="t('cognitive.metadataGovernance.domainGap')" />
          <ServiceGapState
            v-else-if="domainsResult.state === ServiceStateEnum.Error"
            :state="domainsResult.state"
            :message="domainsResult.message"
            @retry="loadDomains" />
          <template v-else-if="domainsResult.state === ServiceStateEnum.Ready && domainsResult.data && domainsResult.data.length">
            <div
              v-for="d in domainsResult.data"
              :key="d.id"
              class="ctree-node">
              <div class="ctree-row parent" @click="toggleDomain(d.id)">
                <span class="ct-toggle">{{ expandedDomains.has(d.id) ? '▼' : '▶' }}</span>
                <span class="ct-icon">◈</span>
                <span class="ct-name">{{ d.name }}</span>
                <span class="ct-meta">{{ entitiesByDomain(d.id).length }}</span>
              </div>
              <div v-if="expandedDomains.has(d.id)" class="ctree-children">
                <div
                  v-for="obj in entitiesByDomain(d.id)"
                  :key="obj.id"
                  :class="['ctree-row', 'leaf', { selected: selectedObjectId === obj.id }]"
                  @click="selectObject(obj.id)">
                  <span class="ct-toggle"></span>
                  <span class="ct-icon">{{ srcIcon(obj.src_type) }}</span>
                  <span class="ct-name">{{ obj.biz || obj.raw || obj.id }}</span>
                </div>
                <div v-if="!entitiesByDomain(d.id).length" class="ctree-empty">{{ t('cognitive.metadataGovernance.noEntityInDomain') }}</div>
              </div>
            </div>
          </template>
          <NEmpty v-else :description="t('cognitive.metadataGovernance.domainEmpty')" />
        </div>
        <div class="entity-detail">
          <EntityDetailPanel
            :object="selectedObject"
            :detail-result="entityDetailResult"
            :patching="patching"
            :biz-recommend="bizRecommendResult"
            :metric-recommend="metricRecommendResult"
            :recommending="recommending"
            @retry="loadEntity"
            @patch-field="patchField"
            @patch-entity="patchEntity"
            @trigger-biz-recommend="recommendBiz"
            @trigger-metric-recommend="recommendMetrics"
            @adopt-biz="adoptBizSuggestion"
            @metric-action="onMetricAction" />
        </div>
      </div>

      <!-- 图谱视角：只显 topoGraph（html topology 时隐藏 entitySplit 左侧树） -->
      <div v-else class="topo-only">
        <div class="topo-wrap">
          <canvas ref="topoCanvas" class="topo-canvas"></canvas>
          <div class="topo-legend">
            <span class="tl-item"><span class="tl-dot tl-domain"></span>{{ t('cognitive.metadataGovernance.tlDomain') }}</span>
            <span class="tl-item"><span class="tl-dot tl-src"></span>{{ t('cognitive.metadataGovernance.tlEntity') }}</span>
            <span class="tl-item"><span class="tl-dot tl-unmapped"></span>{{ t('cognitive.metadataGovernance.tlUnmapped') }}</span>
            <span class="tl-item"><span class="tl-synline"></span>{{ t('cognitive.metadataGovernance.tlSynonym') }}</span>
            <label class="tl-toggle"><input type="checkbox" v-model="showFields">{{ t('cognitive.metadataGovernance.showFields') }}</label>
          </div>
          <div class="topo-info">{{ topoInfo }}</div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { t } from '@dintal/i18n'
import { createLogger } from '@dintal/common'
import { NEmpty, useMessage } from 'naive-ui'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { decideClassification, getClassificationReport, getMetadataGovernanceEntity, getMetadataGovernanceObjects, patchCognition, recommendBizNames, runClassification } from '../api/metaGovernance.api'
import { createAiForgeSession, discoverAiForgeMetrics } from '../api/aiWorkbench.api'
import { getBusinessDomains, getDatasourcesList } from '../api/businessMap.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import EntityDetailPanel from '../components/metadata/EntityDetailPanel.vue'
import {
  ServiceStateEnum,
  MetadataSourceTypeEnum,
  type ServiceResult,
  type BusinessDomainContract,
  type DatasourcesListContract,
  type MetadataGovernanceField,
  type MetadataGovernanceObject,
  type MetadataGovernanceObjectsContract,
  type MetadataGovernanceEntityDetail,
  type PatchCognitionRequest,
  type RecommendBizRequest,
  type RecommendBizResponse,
  type RecommendSuggestion,
  type AiForgeDiscoverMetricsResponse,
  type AiForgeMetricCandidate,
  type GovernanceClassifyReportContract,
  type GovernanceClassifyCardContract
} from '../types'

const logger = createLogger('MetaGovernance')
const message = useMessage()
const route = useRoute()

// ── State ──────────────────────────────────────────────────────────────
// 初始/复位用 Loading 态：加载完成前显示"加载中"，避免误显示"接口未实现"。
// 真实 Gap（接口 404/501）由 requestJson 返回值覆盖，不靠常量。
const LOADING_OBJECTS = { state: ServiceStateEnum.Loading, data: null, message: '' } as ServiceResult<MetadataGovernanceObjectsContract>
const LOADING_DETAIL = { state: ServiceStateEnum.Loading, data: null, message: '' } as ServiceResult<MetadataGovernanceEntityDetail>
const LOADING_SOURCES = { state: ServiceStateEnum.Loading, data: null, message: '' } as ServiceResult<DatasourcesListContract>
const LOADING_DOMAINS = { state: ServiceStateEnum.Loading, data: null, message: '' } as ServiceResult<BusinessDomainContract[]>
const LOADING_CLASSIFICATION = { state: ServiceStateEnum.Loading, data: null, message: '' } as ServiceResult<GovernanceClassifyReportContract>

const objectsResult = ref<ServiceResult<MetadataGovernanceObjectsContract>>({ ...LOADING_OBJECTS })
const entityDetailResult = ref<ServiceResult<MetadataGovernanceEntityDetail>>({ ...LOADING_DETAIL })
const sourcesResult = ref<ServiceResult<DatasourcesListContract>>({ ...LOADING_SOURCES })
const domainsResult = ref<ServiceResult<BusinessDomainContract[]>>({ ...LOADING_DOMAINS })
const classificationResult = ref<ServiceResult<GovernanceClassifyReportContract>>({ ...LOADING_CLASSIFICATION })
const classificationRunning = ref(false)

const currentView = ref<'overview' | 'source' | 'category' | 'topology'>('overview')
const selectedSrc = ref<string>('all')
const selectedObjectId = ref<string | null>(null)
const selectedDomain = ref<string>('all')
const activeGap = ref<'' | 'pending' | 'unnamed' | 'unmapped'>('')
const patching = ref(false)
const showFields = ref(false)

// ── AI 推荐状态 ────────────────────────────────────────────────────────
const GAP_BIZ: ServiceResult<RecommendBizResponse> = { state: ServiceStateEnum.Gap, data: null, message: '' }
const GAP_METRIC: ServiceResult<AiForgeDiscoverMetricsResponse> = { state: ServiceStateEnum.Gap, data: null, message: '' }
const bizRecommendResult = ref<ServiceResult<RecommendBizResponse>>({ ...GAP_BIZ })
const metricRecommendResult = ref<ServiceResult<AiForgeDiscoverMetricsResponse>>({ ...GAP_METRIC })
const metricSessionId = ref<string | null>(null)
const recommending = ref(false)

// ── 全局 AI 推荐（meta-toolbar 右侧按钮，批量） ──────────────────────
interface AiGlobalGroup { entityId: string; entityLabel: string; suggestions: RecommendSuggestion[] }
const aiGlobalVisible = ref(false)
const aiGlobalResult = ref<ServiceResult<{ groups: AiGlobalGroup[] }>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const aiGlobalGroups = computed<AiGlobalGroup[]>(() => aiGlobalResult.value.data?.groups ?? [])

// ── 总览日报：聚类算法弹窗 + 问答修正弹窗 ──────────────────────────────
const ovRuleVisible = ref(false)
const ovRuleTitle = ref('')
const ovRuleSub = ref('')
const ovRuleBody = ref('')
const ovFixVisible = ref(false)
const ovFixCard = ref<GovernanceClassifyCardContract | null>(null)
const ovFixReason = ref('')
const ovFixOther = ref('')
const ovFixTo = ref('')
const ovFixReasons = computed(() => [
  { value: 'boundary', title: t('cognitive.metadataGovernance.ovFixR1'), desc: t('cognitive.metadataGovernance.ovFixR1d') },
  { value: 'sample', title: t('cognitive.metadataGovernance.ovFixR2'), desc: t('cognitive.metadataGovernance.ovFixR2d') },
  { value: 'missing', title: t('cognitive.metadataGovernance.ovFixR3'), desc: t('cognitive.metadataGovernance.ovFixR3d') },
  { value: 'taxonomy', title: t('cognitive.metadataGovernance.ovFixR4'), desc: t('cognitive.metadataGovernance.ovFixR4d') },
])

function openOvRule(kind: 'db' | 'file') {
  if (kind === 'db') {
    ovRuleTitle.value = t('cognitive.metadataGovernance.ovRuleDbTitle')
    ovRuleSub.value = t('cognitive.metadataGovernance.ovRuleDbSub')
    ovRuleBody.value = t('cognitive.metadataGovernance.ovRuleDbBody')
  } else {
    ovRuleTitle.value = t('cognitive.metadataGovernance.ovRuleFileTitle')
    ovRuleSub.value = t('cognitive.metadataGovernance.ovRuleFileSub')
    ovRuleBody.value = t('cognitive.metadataGovernance.ovRuleFileBody')
  }
  ovRuleVisible.value = true
}

async function submitOvFix() {
  const runId = classificationResult.value.data?.run_id
  if (!runId || !ovFixCard.value) return
  if (!ovFixTo.value) {
    message.warning('请选择目标分类')
    return
  }
  if (!ovFixReason.value && !ovFixOther.value) {
    message.warning('请填写修正原因或目标分类')
    return
  }
  const result = await decideClassification({
    run_id: runId,
    card_id: ovFixCard.value.id,
    decision: 'confirm',
    target_classification: ovFixTo.value,
    reason: [ovFixReason.value, ovFixOther.value].filter(Boolean).join(': ')
  })
  if (result.state === ServiceStateEnum.Ready) {
    await loadClassification()
    message.success('修正已记录')
    ovFixVisible.value = false
  } else {
    message.error(result.message || '修正提交失败')
  }
}

function openCardFix(card: GovernanceClassifyCardContract) {
  ovFixCard.value = card
  ovFixReason.value = ''
  ovFixOther.value = ''
  ovFixTo.value = card.classification || ''
  ovFixVisible.value = true
}

const topoInfo = ref(t('cognitive.metadataGovernance.topoHint'))
const expandedDomains = ref(new Set<string>())

const allObjects = computed<MetadataGovernanceObject[]>(() => objectsResult.value.data?.items ?? [])

// ── 缺口计数 ────────────────────────────────────────────────────────────
const gapCounts = computed(() => ({
  pending: allObjects.value.filter(o => !o.biz).length,
  unnamed: allObjects.value.filter(o => !o.biz).length,
  unmapped: allObjects.value.filter(o => o.field_count > 0 && o.mapped_count < o.field_count).length
}))


// ── 过滤后的对象列表 ────────────────────────────────────────────────────
const filteredObjects = computed<MetadataGovernanceObject[]>(() => {
  let list = allObjects.value
  if (activeGap.value === 'pending' || activeGap.value === 'unnamed') {
    list = list.filter(o => !o.biz)
  } else if (activeGap.value === 'unmapped') {
    list = list.filter(o => o.field_count > 0 && o.mapped_count < o.field_count)
  }
  if (currentView.value === 'source' && selectedSrc.value !== 'all') {
    list = list.filter(o => o.src === selectedSrc.value)
  }
  return list
})

// ── 选中对象 ────────────────────────────────────────────────────────────
const sourcePage = useLocalList(() => filteredObjects.value, () => [selectedSrc.value, currentView.value, activeGap.value])
const selectedObject = computed<MetadataGovernanceObject | null>(() => {
  return allObjects.value.find(o => o.id === selectedObjectId.value) ?? null
})

// ── 业务域 → 实体 ───────────────────────────────────────────────────────
function entitiesByDomain(domainId: string): MetadataGovernanceObject[] {
  const d = domainsResult.value.data?.find(x => x.id === domainId)
  if (!d) return []
  return allObjects.value.filter(o => d.entity_type_ids.includes(o.id))
}

// ── Helpers ────────────────────────────────────────────────────────────
function srcIcon(type: string): string {
  switch (type) {
    case MetadataSourceTypeEnum.Db: return '🗄'
    case MetadataSourceTypeEnum.Api: return '🔌'
    case MetadataSourceTypeEnum.File: return '📁'
    case MetadataSourceTypeEnum.Mq: return '📨'
    case MetadataSourceTypeEnum.Upload: return '📤'
    default: return '◈'
  }
}
function mappedPct(o: MetadataGovernanceObject): number {
  return o.field_count ? Math.round((o.mapped_count / o.field_count) * 100) : 0
}

// ── Data loaders ───────────────────────────────────────────────────────
async function loadSources() {
  sourcesResult.value = await getDatasourcesList()
}
async function loadObjects(src?: string) {
  const effectiveSrc = src ?? selectedSrc.value
  const res = await getMetadataGovernanceObjects(effectiveSrc === 'all' ? undefined : effectiveSrc)
  objectsResult.value = res
  selectedObjectId.value = null
  entityDetailResult.value = { ...LOADING_DETAIL }
  if (res.state === ServiceStateEnum.Ready && res.data && res.data.items.length) {
    void selectObject(res.data.items[0]!.id)
  }
}
async function loadDomains() {
  domainsResult.value = await getBusinessDomains()
}
async function loadClassification() {
  classificationResult.value = await getClassificationReport()
}
async function generateClassification() {
  if (classificationRunning.value) return
  classificationRunning.value = true
  try {
    const run = await runClassification()
    if (run.state !== ServiceStateEnum.Ready) {
      classificationResult.value = { state: run.state, data: null, message: run.message }
      message.error(run.message || '分类运行失败')
      return
    }
    await loadClassification()
    message.success('分类画像已生成')
  } finally {
    classificationRunning.value = false
  }
}
async function decideCard(card: GovernanceClassifyCardContract, decision: 'confirm' | 'reject') {
  const runId = classificationResult.value.data?.run_id
  if (!runId) return
  const result = await decideClassification({ run_id: runId, card_id: card.id, decision })
  if (result.state === ServiceStateEnum.Ready) {
    await loadClassification()
    message.success(decision === 'confirm' ? '分类已确认' : '分类已驳回')
  } else {
    message.error(result.message || '决策提交失败')
  }
}

const classificationReport = computed(() => classificationResult.value.data)
const tablePage = useLocalList(() => classificationReport.value?.table_cards ?? [], () => classificationReport.value?.run_id)
const filePage = useLocalList(() => classificationReport.value?.file_cards ?? [], () => classificationReport.value?.run_id)
const classificationTargets = computed(() => {
  const cards = [...(classificationReport.value?.table_cards ?? []), ...(classificationReport.value?.file_cards ?? [])]
  const domains = domainsResult.value.data?.map(domain => domain.name) ?? []
  return [...new Set([...cards.map(card => card.classification), ...domains].filter(Boolean))].sort()
})
const classificationDateLabel = computed(() => {
  const value = classificationReport.value?.completed_at
  return value ? `最近运行 ${new Date(value).toLocaleString()}` : '尚未运行'
})
function cardStatusLabel(status: string): string {
  return ({ auto: '自动归类', pending: '待人裁', unknown: '待定', bound: '已绑定', confirmed: '已确认', rejected: '已驳回', content_required: '需补正文' } as Record<string, string>)[status] ?? status
}
function cardStatusTone(status: string): string {
  return status === 'auto' || status === 'bound' || status === 'confirmed' ? 'ready' : status === 'rejected' ? 'error' : 'pending'
}
function cardMethodLabel(method: string): string {
  return ({ rule_match: '规则匹配', ontology_binding: 'Ontology 来源绑定', content_profile: '文件正文画像' } as Record<string, string>)[method] ?? method
}
async function loadEntity() {
  if (!selectedObjectId.value) return
  const res = await getMetadataGovernanceEntity(selectedObjectId.value)
  entityDetailResult.value = res
}

// ── Actions ────────────────────────────────────────────────────────────
async function setSrc(src: string) {
  if (selectedSrc.value === src && objectsResult.value.state === ServiceStateEnum.Ready) return
  selectedSrc.value = src
  await loadObjects(src)
}
async function selectObject(id: string) {
  selectedObjectId.value = id
  await loadEntity()
}
function switchView(v: 'overview' | 'source' | 'category' | 'topology') {
  currentView.value = v
  if (v === 'category' && domainsResult.value.state === ServiceStateEnum.Loading) void loadDomains()
  if (v === 'topology') nextTick(() => drawTopo())
}
function toggleGap(g: 'pending' | 'unnamed' | 'unmapped') {
  activeGap.value = activeGap.value === g ? '' : g
}
function toggleDomain(id: string) {
  if (expandedDomains.value.has(id)) expandedDomains.value.delete(id)
  else expandedDomains.value.add(id)
}

// ── Field PATCH ────────────────────────────────────────────────────────
async function patchField(field: MetadataGovernanceField, body: PatchCognitionRequest, successMsg: string) {
  if (!selectedObject.value || patching.value) return
  const entityType = selectedObject.value.id
  const key = field.name
  patching.value = true
  try {
    const res = await patchCognition(entityType, key, body)
    if (res.state === ServiceStateEnum.Ready) {
      message.success(successMsg)
      await loadEntity()
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.metadataGovernance.saveFailed')}: ${res.message}`)
    } else {
      message.error(t('cognitive.metadataGovernance.saveFailed'))
    }
  } catch (err) {
    logger.error('patch cognition failed', err)
    message.error(t('cognitive.metadataGovernance.saveFailed'))
  } finally {
    patching.value = false
  }
}

// ── Entity-level PATCH (实体 biz/aliases) ──────────────────────────────
async function patchEntity(body: PatchCognitionRequest, successMsg: string) {
  if (!selectedObject.value || patching.value) return
  const entityType = selectedObject.value.id
  patching.value = true
  try {
    const res = await patchCognition(entityType, '__entity__', body)
    if (res.state === ServiceStateEnum.Ready) {
      message.success(successMsg)
      await loadObjects(selectedSrc.value)
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.metadataGovernance.entityEditGap'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.metadataGovernance.saveFailed')}: ${res.message}`)
    } else {
      message.error(t('cognitive.metadataGovernance.saveFailed'))
    }
  } catch (err) {
    logger.error('patch entity failed', err)
    message.error(t('cognitive.metadataGovernance.saveFailed'))
  } finally {
    patching.value = false
  }
}

// ── AI 推荐字段中文名 ──────────────────────────────────────────────────
function buildRecommendInput(): RecommendBizRequest | null {
  const obj = selectedObject.value
  const detail = entityDetailResult.value.data
  if (!obj || !detail) return null
  const named_fields: { name: string; biz: string }[] = []
  const candidates: RecommendBizRequest['candidates'] = []
  for (const f of detail.fields) {
    if (f.biz && f.biz !== f.name) {
      named_fields.push({ name: f.name, biz: f.biz })
    } else {
      candidates.push({
        name: f.name, type: f.type,
        top_vals: f.top_vals, null_pct: f.null_pct,
        unique_count: f.unique_count, mapped_to: f.mapped_to || null,
      })
    }
  }
  return { entity_id: obj.id, entity_biz: obj.biz, named_fields, candidates }
}

async function recommendBiz() {
  if (recommending.value) return
  const input = buildRecommendInput()
  if (!input) return
  if (!input.candidates.length) {
    message.info(t('cognitive.metadataGovernance.recommendNoCandidates'))
    return
  }
  recommending.value = true
  bizRecommendResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  try {
    const res = await recommendBizNames(input.entity_id, input)
    bizRecommendResult.value = res
    if (res.state === ServiceStateEnum.Ready && res.data) {
      const n = res.data.suggestions.length
      message.success(`${t('cognitive.metadataGovernance.recommendBiz')}：${n}`)
    } else if (res.state === ServiceStateEnum.Gap) {
      message.warning(t('cognitive.metadataGovernance.recommendBizGap'))
    } else if (res.state === ServiceStateEnum.Error) {
      message.error(`${t('cognitive.metadataGovernance.recommendBizGap')}: ${res.message}`)
    }
  } catch (err) {
    logger.error('recommend biz failed', err)
    bizRecommendResult.value = { state: ServiceStateEnum.Error, data: null, message: err instanceof Error ? err.message : 'network error' }
    message.error(t('cognitive.metadataGovernance.recommendBizGap'))
  } finally {
    recommending.value = false
  }
}

async function adoptBizSuggestion(field: MetadataGovernanceField, suggestion: RecommendSuggestion) {
  if (patching.value) return
  await patchField(field, { alias: suggestion.biz }, t('cognitive.metadataGovernance.recommendAdopted'))
  // 采纳后从推荐列表移除该字段
  if (bizRecommendResult.value.data) {
    const next = bizRecommendResult.value.data.suggestions.filter(s => s.name !== field.name)
    bizRecommendResult.value = { ...bizRecommendResult.value, data: { suggestions: next } }
  }
}

// ── AI 推荐指标（复用 discover-metrics）────────────────────────────────
async function ensureMetricSession(): Promise<string | null> {
  if (metricSessionId.value) return metricSessionId.value
  const res = await createAiForgeSession({ scenario: 'metric_design' })
  if (res.state === ServiceStateEnum.Ready && res.data) {
    metricSessionId.value = res.data.session_id
    return metricSessionId.value
  }
  return null
}

async function recommendMetrics() {
  if (recommending.value) return
  const obj = selectedObject.value
  if (!obj) return
  recommending.value = true
  metricRecommendResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  try {
    const sessionId = await ensureMetricSession()
    if (!sessionId) {
      metricRecommendResult.value = { state: ServiceStateEnum.Gap, data: null, message: 'session not ready' }
      message.warning(t('cognitive.metadataGovernance.recommendMetricGap'))
      return
    }
    const res = await discoverAiForgeMetrics(sessionId, { entity_ids: [obj.id], document_ids: [] })
    if (res.state === ServiceStateEnum.Ready && res.data) {
      const sorted = [...res.data.candidates].sort((a, b) => b.confidence - a.confidence).slice(0, 3)
      metricRecommendResult.value = { ...res, data: { candidates: sorted, proposal_id: res.data.proposal_id } }
      message.success(`${t('cognitive.metadataGovernance.recommendMetrics')}：${sorted.length}`)
    } else {
      metricRecommendResult.value = res
      if (res.state === ServiceStateEnum.Gap) message.warning(t('cognitive.metadataGovernance.recommendMetricGap'))
      else if (res.state === ServiceStateEnum.Error) message.error(`${t('cognitive.metadataGovernance.recommendMetricGap')}: ${res.message}`)
    }
  } catch (err) {
    logger.error('recommend metrics failed', err)
    metricRecommendResult.value = { state: ServiceStateEnum.Error, data: null, message: err instanceof Error ? err.message : 'network error' }
    message.error(t('cognitive.metadataGovernance.recommendMetricGap'))
  } finally {
    recommending.value = false
  }
}

// ── 全局 AI 推荐（批量推荐当前列表实体的待命名字段） ───────────────────
async function recommendBizGlobal() {
  // 切换显隐：再次点击关闭
  if (aiGlobalVisible.value && aiGlobalResult.value.state !== ServiceStateEnum.Loading) {
    aiGlobalVisible.value = false
    return
  }
  const objs = filteredObjects.value
  if (!objs.length) {
    message.info(t('cognitive.metadataGovernance.recommendNoCandidates'))
    return
  }
  aiGlobalVisible.value = true
  recommending.value = true
  aiGlobalResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  try {
    const groups: AiGlobalGroup[] = []
    let anyGap = false
    for (const obj of objs) {
      // 需要实体字段详情才能构造 input；逐个加载（若无 detail 跳过）
      const detailRes = await getMetadataGovernanceEntity(obj.id)
      if (detailRes.state !== ServiceStateEnum.Ready || !detailRes.data) continue
      const named: { name: string; biz: string }[] = []
      const candidates: RecommendBizRequest['candidates'] = []
      for (const f of detailRes.data.fields) {
        if (f.biz && f.biz !== f.name) named.push({ name: f.name, biz: f.biz })
        else candidates.push({ name: f.name, type: f.type, top_vals: f.top_vals, null_pct: f.null_pct, unique_count: f.unique_count, mapped_to: f.mapped_to || null })
      }
      if (!candidates.length) continue
      const res = await recommendBizNames(obj.id, { entity_id: obj.id, entity_biz: obj.biz, named_fields: named, candidates })
      if (res.state === ServiceStateEnum.Gap) { anyGap = true; continue }
      if (res.state !== ServiceStateEnum.Ready || !res.data) continue
      groups.push({ entityId: obj.id, entityLabel: obj.biz || obj.raw || obj.id, suggestions: res.data.suggestions })
    }
    if (anyGap && !groups.length) {
      aiGlobalResult.value = { state: ServiceStateEnum.Gap, data: null, message: 'recommend API not ready' }
      message.warning(t('cognitive.metadataGovernance.recommendBizGap'))
    } else {
      aiGlobalResult.value = { state: ServiceStateEnum.Ready, data: { groups }, message: '' }
      message.success(`${t('cognitive.metadataGovernance.aiGlobalTitle')}：${groups.reduce((s, g) => s + g.suggestions.length, 0)}`)
    }
  } catch (err) {
    logger.error('recommend biz global failed', err)
    aiGlobalResult.value = { state: ServiceStateEnum.Error, data: null, message: err instanceof Error ? err.message : 'network error' }
    message.error(t('cognitive.metadataGovernance.recommendBizGap'))
  } finally {
    recommending.value = false
  }
}

async function adoptGlobalSuggestion(group: AiGlobalGroup, suggestion: RecommendSuggestion) {
  if (patching.value) return
  const obj = allObjects.value.find(o => o.id === group.entityId)
  if (!obj) return
  // 取该实体的字段（需 detail）；用 name 构造 field 对象
  const field: MetadataGovernanceField = { name: suggestion.name, biz: '', type: '', mapped_to: '', status: '', synonyms: [], null_pct: null, unique_count: null, top_vals: [] }
  await patchField(field, { alias: suggestion.biz }, t('cognitive.metadataGovernance.recommendAdopted'))
  // 从全局面板移除该建议
  if (aiGlobalResult.value.data) {
    const groups = aiGlobalResult.value.data.groups.map(g =>
      g.entityId === group.entityId
        ? { ...g, suggestions: g.suggestions.filter(s => !(s.name === suggestion.name && s.biz === suggestion.biz)) }
        : g
    ).filter(g => g.suggestions.length)
    aiGlobalResult.value = { ...aiGlobalResult.value, data: { groups } }
  }
}

// ── 指标推荐 confirm/reject（后端无 confirm 接口 → Gap 提示） ──────────
function onMetricAction(action: 'confirm' | 'reject', _metric: AiForgeMetricCandidate) {
  message.warning(t('cognitive.metadataGovernance.metricActionGap'))
  logger.info('metric action', { action, name: _metric.name })
}

// 切换实体清空推荐结果
watch(selectedObjectId, () => {
  bizRecommendResult.value = { ...GAP_BIZ }
  metricRecommendResult.value = { ...GAP_METRIC }
})

// ── Canvas 拓扑图 ──────────────────────────────────────────────────────
const topoCanvas = ref<HTMLCanvasElement | null>(null)
let topoNodes: { id: string; x: number; y: number; vx: number; vy: number; type: 'domain' | 'src' | 'unmapped' | 'field'; label: string }[] = []
let topoEdges: { s: number; t: number; kind: 'category' | 'field' | 'synonym' }[] = []
let topoRaf = 0
let topoDragging = -1

function buildTopo() {
  topoNodes = []
  topoEdges = []
  const objs = allObjects.value
  // 实体节点
  objs.forEach((o, i) => {
    topoNodes.push({
      id: o.id,
      x: 200 + (i % 6) * 90 + Math.cos(i) * 30,
      y: 80 + Math.floor(i / 6) * 90,
      vx: 0, vy: 0,
      type: o.biz ? 'src' : 'unmapped',
      label: o.biz || o.id
    })
  })
  // 同义词连线（同名 biz 的实体）
  const byBiz = new Map<string, number[]>()
  objs.forEach((o, i) => {
    if (!o.biz) return
    if (!byBiz.has(o.biz)) byBiz.set(o.biz, [])
    byBiz.get(o.biz)!.push(i)
  })
  byBiz.forEach(ids => {
    for (let i = 1; i < ids.length; i++) topoEdges.push({ s: ids[0]!, t: ids[i]!, kind: 'synonym' })
  })
}

function drawTopo() {
  const canvas = topoCanvas.value
  if (!canvas) return
  buildTopo()
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const rect = canvas.getBoundingClientRect()
  canvas.width = rect.width
  canvas.height = rect.height
  const W = canvas.width
  const H = canvas.height

  const step = () => {
    if (!ctx) return
    ctx.clearRect(0, 0, W, H)
    // 力导向：简单排斥
    for (let i = 0; i < topoNodes.length; i++) {
      for (let j = i + 1; j < topoNodes.length; j++) {
        const a = topoNodes[i]!, b = topoNodes[j]!
        const dx = b.x - a.x, dy = b.y - a.y
        const d = Math.sqrt(dx * dx + dy * dy) || 1
        const f = 600 / (d * d)
        a.vx -= (dx / d) * f; a.vy -= (dy / d) * f
        b.vx += (dx / d) * f; b.vy += (dy / d) * f
      }
    }
    // 边吸引
    for (const e of topoEdges) {
      const a = topoNodes[e.s]!, b = topoNodes[e.t]!
      const dx = b.x - a.x, dy = b.y - a.y
      const d = Math.sqrt(dx * dx + dy * dy) || 1
      const f = (d - 120) * 0.01
      a.vx += (dx / d) * f; a.vy += (dy / d) * f
      b.vx -= (dx / d) * f; b.vy -= (dy / d) * f
    }
    // 中心吸引
    for (const n of topoNodes) {
      n.vx += (W / 2 - n.x) * 0.0008
      n.vy += (H / 2 - n.y) * 0.0008
      if (topoDragging !== topoNodes.indexOf(n)) {
        n.x += n.vx; n.y += n.vy
        n.vx *= 0.85; n.vy *= 0.85
      }
      n.x = Math.max(20, Math.min(W - 20, n.x))
      n.y = Math.max(20, Math.min(H - 20, n.y))
    }
    // 画边
    for (const e of topoEdges) {
      const a = topoNodes[e.s]!, b = topoNodes[e.t]!
      ctx.beginPath()
      ctx.moveTo(a.x, a.y)
      ctx.lineTo(b.x, b.y)
      ctx.strokeStyle = e.kind === 'synonym' ? 'rgba(167,139,250,0.4)' : 'rgba(181, 122, 78,0.25)'
      ctx.setLineDash(e.kind === 'synonym' ? [4, 4] : [])
      ctx.stroke()
      ctx.setLineDash([])
    }
    // 画节点
    for (const n of topoNodes) {
      ctx.beginPath()
      ctx.arc(n.x, n.y, n.type === 'unmapped' ? 7 : 9, 0, Math.PI * 2)
      if (n.type === 'unmapped') {
        ctx.strokeStyle = '#9CA3AF'; ctx.setLineDash([3, 3]); ctx.lineWidth = 1.5; ctx.stroke(); ctx.setLineDash([])
      } else {
        ctx.fillStyle = '#2563EB'; ctx.fill()
      }
      ctx.fillStyle = '#6B7280'
      ctx.font = '10px sans-serif'
      ctx.fillText(n.label.slice(0, 8), n.x + 10, n.y + 3)
    }
    topoRaf = requestAnimationFrame(step)
  }
  step()

  // 交互
  const onDown = (ev: MouseEvent) => {
    const rect = canvas.getBoundingClientRect()
    const x = ev.clientX - rect.left, y = ev.clientY - rect.top
    topoDragging = topoNodes.findIndex(n => Math.hypot(n.x - x, n.y - y) < 12)
    if (topoDragging >= 0) topoInfo.value = topoNodes[topoDragging]!.label
  }
  const onMove = (ev: MouseEvent) => {
    if (topoDragging < 0) return
    const rect = canvas.getBoundingClientRect()
    topoNodes[topoDragging]!.x = ev.clientX - rect.left
    topoNodes[topoDragging]!.y = ev.clientY - rect.top
  }
  const onUp = () => { topoDragging = -1 }
  canvas.onmousedown = onDown
  canvas.onmousemove = onMove
  canvas.onmouseup = onUp
  canvas.onmouseleave = onUp
}

watch(currentView, v => { if (v === 'topology') nextTick(() => drawTopo()) })
watch([allObjects, showFields], () => { if (currentView.value === 'topology') drawTopo() })
onUnmounted(() => { if (topoRaf) cancelAnimationFrame(topoRaf) })

// ── Init ───────────────────────────────────────────────────────────────
onMounted(async () => {
  const srcParam = route.query.src as string | undefined
  if (srcParam) selectedSrc.value = srcParam
  await Promise.all([loadSources(), loadObjects(selectedSrc.value), loadClassification(), loadDomains()])
  logger.info('mounted', { src: selectedSrc.value })
})
void message
</script>

<style lang="scss" scoped>
.mg-page { padding: 24px 32px 60px; color: #111827;
  :deep(.cph-title) { color: #111827; }
  :deep(.cph-subtitle) { color: #6B7280; }
  :deep(.n-empty__description) { color: #9CA3AF; }
  :deep(.n-result__title) { color: #111827; }
  :deep(.n-result__description) { color: #6B7280; }
}

/* page-header */
.page-header { display: flex; align-items: center; justify-content: space-between; gap: 18px; margin-bottom: 6px; }
.ph-left { display: flex; align-items: baseline; gap: 14px; min-width: 0; flex: 1; }
.page-header h1 { font-family: system-ui, sans-serif; font-size: 22px; line-height: 1.1; white-space: nowrap; color: #111827; margin: 0; }
.page-header p { font-size: 11px; color: #6B7280; line-height: 1.5; margin: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 520px; }

/* 当前能力的观察视角和缺口筛选 */
.meta-toolbar { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; padding: 10px 0 12px; border-bottom: 1px solid #E5E7EB; margin-bottom: 14px; }
.meta-toolbar .tb-sep { width: 1px; align-self: stretch; background: #E5E7EB; margin: 0 2px; }
.view-label { color: #9CA3AF; font-size: 9px; font-weight: 800; white-space: nowrap; }
.view-switcher { display: inline-flex; overflow: hidden; border: 1px solid #E5E7EB; border-radius: 7px; background: #FFFFFF; }
.view-switcher button { min-height: 29px; padding: 0 11px; border: 0; border-right: 1px solid #E5E7EB; background: transparent; color: #9CA3AF; font-size: 10px; font-weight: 750; cursor: pointer; font-family: inherit; }
.view-switcher button:last-child { border-right: 0; }
.view-switcher button:hover { color: #2563EB; background: #FCFAF8; }
.view-switcher button.active { color: #FFFFFF; background: #2563EB; }
.gap-label { font-size: 9px; font-weight: 700; color: #9CA3AF; text-transform: uppercase; letter-spacing: 1px; margin-right: 2px; white-space: nowrap; }
.gpill { display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 8px; border: 1px solid; font-size: 11px; font-weight: 600; transition: 0.15s; font-family: inherit; background: transparent; cursor: pointer;
  b { font-family: system-ui, sans-serif; font-size: 13px; font-weight: 700; line-height: 1; }
  &:hover { filter: brightness(1.2); }
  &.active { box-shadow: 0 0 0 2px rgba(46,46,46,0.06); }
  .gdot { width: 6px; height: 6px; border-radius: 50%; flex: none; }
  &.g-pending { border-color: rgba(166,106,46,0.3); color: #2563EB; background: rgba(166,106,46,0.06); .gdot { background: #2563EB; } }
  &.g-unmapped { border-color: rgba(168,155,140,0.3); color: #9CA3AF; background: rgba(168,155,140,0.06); .gdot { background: #9CA3AF; } }
  &.g-unnamed { border-color: rgba(199,107,91,0.25); color: #DC2626; background: rgba(199,107,91,0.05); .gdot { background: #DC2626; } }
}
.gpill-clear { font-size: 11px; color: #9CA3AF; cursor: pointer; text-decoration: underline; padding: 4px 8px; border: 0; background: none; font-family: inherit;
  &:hover { color: #6B7280; }
}

/* 来源/分类 picker：select 下拉 */
.src-select-wrap { display: flex; align-items: center; gap: 6px; position: relative; }
.src-select-lbl { font-size: 11px; font-weight: 700; color: #9CA3AF; white-space: nowrap; }
.src-select { appearance: none; -webkit-appearance: none; padding: 4px 26px 4px 10px; font-size: 12px; font-weight: 600; font-family: inherit; color: #111827; background: #FFFFFF; border: 1px solid #E5E7EB; border-radius: 6px; cursor: pointer; min-width: 140px; max-width: 280px;
  &:focus { outline: none; border-color: #2563EB; }
}
.src-select-arrow { position: absolute; right: 8px; pointer-events: none; font-size: 10px; color: #9CA3AF; }
/* 全局 AI 推荐按钮 + 面板 */
.ai-global-btn { margin-left: auto; display: inline-flex; align-items: center; gap: 5px; padding: 5px 12px; border-radius: 8px; border: 1px solid rgba(168,155,140,0.45); background: rgba(168,155,140,0.1); color: #9CA3AF; font-size: 11px; font-weight: 800; cursor: pointer; font-family: inherit; transition: 0.12s; white-space: nowrap;
  &:hover { background: rgba(168,155,140,0.2); }
}
.ai-badge { font-size: 9px; padding: 1px 6px; border-radius: 4px; background: rgba(168,155,140,0.2); color: #9CA3AF; font-weight: 800; }
.ai-global-panel { margin-bottom: 14px; border: 1px solid rgba(168,155,140,0.3); background: rgba(168,155,140,0.05); border-radius: 10px; padding: 10px 12px; }
.agp-head { display: flex; align-items: center; gap: 6px; font-size: 12px; font-weight: 800; color: #111827; margin-bottom: 8px; }
.agp-close { margin-left: auto; border: 0; background: none; font-size: 16px; color: #9CA3AF; cursor: pointer; font-family: inherit; line-height: 1; }
.agp-loading, .agp-empty { font-size: 11px; color: #9CA3AF; padding: 8px 0; }
.agp-ent { font-size: 11px; font-weight: 800; color: #111827; margin: 8px 0 4px; padding-bottom: 3px; border-bottom: 1px solid rgba(216,225,220,0.4);
  &:first-child { margin-top: 0; }
}
.agp-ent-name { color: #111827; }
.agp-ent-cnt { color: #9CA3AF; font-weight: 600; font-size: 10px; margin-left: 6px; }
.ai-biz-row { display: flex; align-items: center; gap: 8px; padding: 5px 0; font-size: 11px; }
.ai-biz-fn { font-family: 'SF Mono', Menlo, monospace; font-weight: 700; color: #2563EB; min-width: 90px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ai-biz-arrow { color: #9CA3AF; }
.ai-biz-suggest { color: #111827; font-weight: 600; flex: 1; min-width: 0; }
.ai-biz-conf { font-size: 10px; font-weight: 700; color: #2563EB; padding: 1px 5px; border-radius: 3px; background: rgba(166,106,46,0.1); }
.ai-biz-adopt { flex: none; padding: 2px 10px; border-radius: 5px; border: 1px solid #2563EB; background: transparent; color: #2563EB; font-size: 11px; font-weight: 700; cursor: pointer; font-family: inherit; transition: 0.12s;
  &:hover { background: #2563EB; color: #FFFFFF; }
}

/* 总览视角：分类 AI 推荐日报框架 */
.ov-pane { padding: 8px 0 20px; }
.ov-head { display: flex; align-items: baseline; gap: 14px; flex-wrap: wrap; margin-bottom: 14px; }
.ov-head h2 { font-family: system-ui, sans-serif; font-size: 18px; color: #111827; margin: 0; }
.ov-date { font-size: 11px; color: #9CA3AF; font-family: 'SF Mono', Menlo, monospace; }
.ov-run-btn { margin-left: auto; padding: 6px 12px; border: 1px solid #2563EB; border-radius: 7px; background: #2563EB; color: #FFFFFF; font: 700 11px/1.2 inherit; cursor: pointer; }
.ov-run-btn:disabled { cursor: wait; opacity: .58; }
.ov-rules { margin-left: auto; display: flex; align-items: center; gap: 8px; }
.ov-rules-lbl { font-size: 10px; color: #9CA3AF; font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; }
.ov-rule-chip { display: inline-flex; align-items: center; gap: 5px; font-size: 11px; padding: 4px 10px; border-radius: 7px; border: 1px solid rgba(181,122,78,0.35); background: rgba(181,122,78,0.06); color: #2563EB; font-weight: 700; cursor: pointer; transition: 0.12s; font-family: inherit;
  &:hover { background: rgba(181,122,78,0.16); border-color: #2563EB; }
}
.ov-rule-ico { font-size: 10px; opacity: 0.8; }
.ov-stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; margin-bottom: 18px; }
.ov-stat { background: #FFFFFF; border: 1px solid #E5E7EB; border-radius: 10px; padding: 10px 12px; }
.ov-stat-k { font-size: 10px; color: #9CA3AF; text-transform: uppercase; letter-spacing: 0.04em; font-weight: 700; }
.ov-stat-v { font-family: system-ui, sans-serif; font-size: 22px; color: #111827; margin-top: 3px;
  &.good { color: #2563EB; }
  &.gap { color: #2563EB; }
  b.good { color: #2563EB; } b.danger { color: #DC2626; }
}
.ov-grp-title { font-size: 12px; font-weight: 800; color: #111827; margin: 18px 0 10px; display: flex; align-items: center; gap: 8px; }
.ov-card-gap { border: 1px solid #E5E7EB; border-radius: 12px; background: #FFFFFF; padding: 20px 16px; margin-bottom: 10px; }
.ov-card-gap.compact { padding: 14px 16px; color: #9CA3AF; font-size: 11px; }
.ov-card-gap b { display: block; margin-bottom: 6px; color: #111827; font-size: 12px; }
.ov-card-gap p { margin: 0 0 12px; color: #6B7280; font-size: 11px; }
.ov-card-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 10px; }
.ov-class-card { min-width: 0; padding: 13px 14px; border: 1px solid #E5E7EB; border-radius: 10px; background: #FFFFFF; }
.ov-card-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.ov-card-head strong { min-width: 0; overflow: hidden; color: #111827; font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.ov-card-source { margin-top: 5px; overflow: hidden; color: #9CA3AF; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.ov-card-class { margin-top: 13px; color: #2563EB; font-size: 14px; font-weight: 800; }
.ov-card-class small { margin-left: 5px; color: #2563EB; font-size: 10px; }
.ov-card-method { margin-top: 7px; color: #6B7280; font-size: 10px; }
.ov-card-evidence { min-height: 31px; margin-top: 8px; color: #9CA3AF; font-size: 10px; line-height: 1.5; }
.ov-card-actions { display: flex; justify-content: flex-end; gap: 6px; margin-top: 10px; }
.ov-card-actions button { padding: 4px 9px; border: 1px solid #E5E7EB; border-radius: 5px; background: #FFFFFF; color: #6B7280; font: 700 10px/1.2 inherit; cursor: pointer; }
.ov-card-actions button:first-child { border-color: #2563EB; color: #2563EB; }
.ov-footnote { margin-top: 14px; padding: 9px 12px; border-radius: 9px; background: rgba(181,122,78,0.05); border: 1px solid rgba(181,122,78,0.15); font-size: 11px; color: #6B7280; line-height: 1.6; }

/* 弹窗（聚类算法说明 / 问答修正） */
.ov-fix-mask { position: fixed; inset: 0; background: rgba(46,46,46,0.45); z-index: 1000; display: flex; align-items: center; justify-content: center; }
.ov-fix-box { width: 460px; max-width: 92vw; background: #FFFFFF; border: 1px solid #E5E7EB; border-radius: 14px; padding: 18px 20px; box-shadow: 0 16px 40px rgba(46,46,46,0.2); }
.ov-fix-title { font-size: 14px; font-weight: 800; color: #111827; margin-bottom: 12px; }
.ov-fix-ai { font-size: 11px; color: #6B7280; background: rgba(168,155,140,0.06); border: 1px solid rgba(168,155,140,0.2); border-radius: 8px; padding: 9px 12px; margin-bottom: 12px; line-height: 1.6; }
.ov-fix-q { font-size: 12px; font-weight: 700; color: #111827; margin-bottom: 8px; }
.ov-fix-reason { display: flex; flex-direction: column; gap: 6px; margin-bottom: 10px; }
.ov-fix-reason label { display: flex; align-items: flex-start; gap: 8px; font-size: 11px; cursor: pointer; color: #6B7280;
  input { margin-top: 2px; }
  .rt { font-weight: 700; color: #111827; }
  .rd { font-size: 10px; color: #9CA3AF; }
}
.ov-fix-other { width: 100%; box-sizing: border-box; padding: 6px 9px; border: 1px solid #E5E7EB; border-radius: 6px; font-size: 11px; font-family: inherit; color: #111827; margin-bottom: 10px;
  &:focus { outline: none; border-color: #2563EB; }
}
.ov-fix-row { display: flex; align-items: center; gap: 8px; font-size: 11px; color: #6B7280; margin-bottom: 12px;
  select { flex: 1; padding: 4px 8px; border: 1px solid #E5E7EB; border-radius: 6px; font-size: 11px; font-family: inherit; color: #111827; background: #FFFFFF; }
}
.ov-fix-foot { display: flex; justify-content: flex-end; gap: 8px; }
.ov-btn { padding: 5px 14px; border-radius: 7px; border: 1px solid #E5E7EB; background: #FFFFFF; color: #6B7280; font-size: 11px; font-weight: 700; cursor: pointer; font-family: inherit;
  &.ok { background: #2563EB; color: #FFFFFF; border-color: #2563EB; }
}
.ov-rule-body { font-size: 11px; color: #6B7280; line-height: 1.7; white-space: pre-line; }

@media (max-width: 900px) {
  .ov-stats { grid-template-columns: repeat(2, 1fr); }
  .ov-run-btn { margin-left: 0; }
}

/* 实体视角内容容器 */
.tab-panel { display: block; margin-top: 22px; }

/* split */
.entity-split { display: grid; grid-template-columns: 260px 1fr; gap: 0; min-height: 500px; border: 1px solid #E5E7EB; border-radius: 12px; overflow: hidden; background: #FFFFFF; }
.entity-list { border-right: 1px solid #E5E7EB; overflow-y: auto; max-height: calc(100vh - 280px); }
.entity-detail { overflow-y: auto; max-height: calc(100vh - 280px); padding: 20px 22px; color: #111827; }

.entity-list-item { padding: 12px 14px; cursor: pointer; border-bottom: 1px solid #EFEAE3; position: relative; transition: background 0.1s;
  &:last-child { border-bottom: none; }
  &:hover { background: rgba(181, 122, 78,0.04); }
  &.active { background: rgba(181, 122, 78,0.08);
    &::before { content: ''; position: absolute; left: 0; top: 0; bottom: 0; width: 3px; background: #2563EB; }
  }
}
.eli-pending-badge { position: absolute; top: 10px; right: 10px; font-size: 9px; font-weight: 700; color: #2563EB; background: rgba(166, 106, 46,0.12); padding: 2px 6px; border-radius: 4px; }
.eli-raw { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; font-weight: 700; color: #2563EB; margin-bottom: 3px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.eli-biz { font-size: 12px; font-weight: 700; color: #111827; margin-bottom: 5px;
  &.empty { color: #2563EB; font-weight: 400; font-style: italic; }
}
.eli-meta { display: flex; align-items: center; gap: 8px; }
.eli-fields { font-size: 10px; color: #9CA3AF; white-space: nowrap; }
.eli-bar { flex: 1; height: 3px; border-radius: 2px; background: rgba(46, 46, 46, 0.08); overflow: hidden; }
.eli-bar-fill { height: 100%; border-radius: 2px; background: #2563EB; transition: width 0.3s; }
.eli-pct { font-size: 10px; color: #9CA3AF; white-space: nowrap; }

/* 分类/图谱树 (ctree 缩进 10/28) */
.ctree-node { user-select: none; }
.ctree-row { display: flex; align-items: center; gap: 6px; padding: 5px 10px; cursor: pointer; transition: background 0.1s; white-space: nowrap; position: relative; color: #6B7280;
  &:hover { background: rgba(181,122,78,0.04); color: #111827; }
  &.parent { font-weight: 700; color: #111827; }
  &.leaf { padding-left: 28px; font-weight: 600;
    .ct-toggle { visibility: hidden; }
  }
  &.selected { background: rgba(181, 122, 78,0.08); color: #2563EB;
    &::before { content: ''; position: absolute; left: 0; top: 2px; bottom: 2px; width: 2px; background: #2563EB; border-radius: 1px; }
  }
}
.ct-toggle { width: 14px; flex: none; text-align: center; font-size: 9px; color: #9CA3AF; line-height: 1; }
.ct-icon { font-size: 12px; flex: none; width: 14px; text-align: center; opacity: 0.8; }
.ct-name { font-size: 12px; font-weight: 600; color: inherit; overflow: hidden; text-overflow: ellipsis; }
.ct-meta { font-size: 10px; color: #9CA3AF; margin-left: auto; flex: none; padding-left: 8px; }
.ctree-children { }
.ctree-empty { padding: 8px 28px; font-size: 11px; color: #475569; }

/* 拓扑 (tl-dot 透明背景+border) */
.topo-only { margin-top: 22px; }
.topo-wrap { position: relative; border: 1px solid #E5E7EB; border-radius: 12px; background: #FFFFFF; overflow: hidden; min-height: 540px; }
.topo-canvas { display: block; width: 100%; height: 540px; cursor: grab;
  &:active { cursor: grabbing; }
}
.topo-legend { position: absolute; top: 12px; left: 12px; display: flex; gap: 12px; background: rgba(243, 239, 234,0.85); border: 1px solid #E5E7EB; border-radius: 8px; padding: 6px 10px; font-size: 10.5px; color: #6B7280; backdrop-filter: blur(4px); flex-wrap: wrap; max-width: 60%; }
.tl-item { display: flex; align-items: center; gap: 4px; white-space: nowrap; }
.tl-dot { width: 10px; height: 10px; border-radius: 50%; flex: none; background: transparent;
  &.tl-domain { border: 2px solid #e0a44a; }
  &.tl-src { border: 2px solid #2563EB; }
  &.tl-unmapped { border: 2px dashed #9CA3AF; }
}
.tl-synline { width: 16px; height: 0; border-top: 2px dashed #c08adb; flex: none; }
.tl-toggle { display: flex; align-items: center; gap: 5px; white-space: nowrap; cursor: pointer; font-size: 10.5px; color: #6B7280;
  input { accent-color: #2563EB; width: 13px; height: 13px; cursor: pointer; }
}
.topo-info { position: absolute; bottom: 12px; left: 12px; font-size: 11px; color: #9CA3AF; background: rgba(243, 239, 234,0.85); border: 1px solid #E5E7EB; border-radius: 8px; padding: 6px 12px; backdrop-filter: blur(4px); max-width: 70%; line-height: 1.6; }

@media (max-width: 900px) {
  .entity-split { grid-template-columns: 1fr; }
  .entity-list { border-right: none; border-bottom: 1px solid #E5E7EB; max-height: 200px; }
}

@media (max-width: 600px) {
  .mg-page { padding: 18px 14px 48px; }
  .page-header { align-items: flex-start; }
  .ph-left { align-items: flex-start; flex-direction: column; gap: 4px; }
  .page-header p {
    display: -webkit-box;
    max-width: 100%;
    overflow: hidden;
    line-height: 1.55;
    text-overflow: ellipsis;
    white-space: normal;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
  .ov-head { align-items: center; gap: 10px; }
  .ov-head h2 { flex: 0 0 100%; }
  .ov-date { min-width: 0; flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .ov-run-btn { flex: 0 0 auto; }
  .ov-rules { width: 100%; margin-left: 0; }
  .ov-rules-lbl { flex: 0 0 auto; white-space: nowrap; }
  .ov-rule-chip { min-width: 0; flex: 1; justify-content: center; gap: 3px; padding: 6px 5px; font-size: 10px; }
  .ov-stats { gap: 8px; }
  .ov-stat { min-width: 0; }
  .ov-card-grid { grid-template-columns: minmax(0, 1fr); }
  .ov-card-actions { flex-wrap: wrap; }
  .ov-fix-box { max-height: calc(100vh - 24px); box-sizing: border-box; overflow-y: auto; }
}
</style>
