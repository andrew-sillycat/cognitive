<template>
  <section class="knowledge-pipeline-page">
    <nav class="ont-tabs">
      <button
        v-for="tab in subTabs"
        :key="tab.key"
        type="button"
        :class="['ont-tab', { active: activeTab === tab.key }]"
        @click="switchTab(tab)">
        {{ tab.label }}
      </button>
    </nav>

    <!-- 总览 -->
    <div v-if="activeTab === 'overview'" id="pane-overview">
      <h1 class="page-title">知识演进</h1>
      <p class="page-sub">
        各种入图候选的人工确认——LLM 从文档抽出的候选实体 / 关系 / 属性 / 事理，经你确认后才落入图谱。结构化源 field_map 映射是确定性直接入图，不在此裁决（去
        <router-link :to="{ name: 'CognitiveKnowledgeIntoGraph' }" class="page-link">知识入图</router-link>
        看映射任务）。
      </p>

      <div class="cfm-head"><h2>入图确认日报</h2><span class="cfm-date">由入图流水抽取生成 · 待人裁</span></div>

      <ServiceGapState
        v-if="statsResult.state !== ServiceStateEnum.Ready"
        :state="statsResult.state"
        :message="statsResult.message"
        @retry="loadAll" />
      <template v-else>
        <!-- 统计卡片 -->
        <div class="cfm-stats">
          <div class="cfm-stat">
            <div class="cfm-stat-k">入图候选</div>
            <div class="cfm-stat-v purple">{{ stats.total }}</div>
          </div>
          <div class="cfm-stat">
            <div class="cfm-stat-k">待人裁</div>
            <div class="cfm-stat-v gap">{{ stats.pending }}</div>
          </div>
          <div class="cfm-stat">
            <div class="cfm-stat-k">已确认</div>
            <div class="cfm-stat-v good">{{ stats.confirmed }}</div>
          </div>
          <div class="cfm-stat">
            <div class="cfm-stat-k">已驳回 / 质量隔离</div>
            <div class="cfm-stat-v no">{{ stats.rejected }}</div>
          </div>
        </div>

        <!-- 候选列表 -->
        <ServiceGapState
          v-if="candidatesResult.state !== ServiceStateEnum.Ready"
          :state="candidatesResult.state"
          :message="candidatesResult.message"
          @retry="loadCandidates" />
        <template v-else>
          <div v-for="group in candidateGroups" :key="group.key" class="cfm-grp">
            <div class="cfm-grp-title">
              <span class="cfm-grp-icon">{{ group.icon }}</span>
              {{ group.label }}
              <span class="cfm-grp-cnt">{{ group.items.length }} 条 · 待人裁 {{ group.pending }}</span>
            </div>
            <div
              v-for="cand in pagedItems(group)"
              :key="cand.id"
              :class="['cfm-card', { decided: cand.verdict != null }]">
              <div :class="['cfm-ico', group.icoClass]">{{ group.icon }}</div>
              <div class="cfm-cbody">
                <div class="cfm-claim">
                  <template v-if="group.key === 'relation'">
                    {{ cand.from_label }} <span class="rel-arrow">─[{{ cand.relation_label }}]→</span> {{ cand.to_label }}
                  </template>
                  <template v-else-if="group.key === 'attribute'">
                    {{ cand.subject_label }} . {{ cand.attr_name }} = <b class="attr-val">{{ cand.attr_value }}</b>
                  </template>
                  <template v-else>
                    {{ cand.name }} <span v-if="cand.type_label" class="tp">{{ cand.type_label }}</span>
                  </template>
                </div>
                <div class="cfm-meta">
                  <span class="src">来源：{{ cand.source_ref }}</span>
                  <template v-if="cand.detail_url">
                    · <router-link :to="cand.detail_url" class="cfm-link">查看详情 ↗</router-link>
                  </template>
                </div>
                <div v-if="cand.evidence_span" class="cfm-ev"><b>证据</b> {{ cand.evidence_span }}</div>
                <div v-if="cand.quality_issue" class="cfm-ev quality"><b>质量隔离</b> {{ cand.quality_issue }}</div>
              </div>
              <div class="cfm-side">
                <span :class="['cfm-conf', confClass(cand.confidence)]">{{ cand.confidence }}</span>
                <template v-if="cand.quality_issue">
                  <span class="cfm-verdict no">质量门禁未通过</span>
                </template>
                <template v-else-if="cand.verdict === 'confirmed'">
                  <span class="cfm-verdict ok">✓ 已入图</span>
                </template>
                <template v-else-if="cand.verdict === 'rejected'">
                  <span class="cfm-verdict no">✕ 已驳回</span>
                </template>
                <template v-else>
                  <div class="cfm-acts">
                    <button class="cfm-btn no" @click="decide(cand.id, 'rejected')">驳回</button>
                    <button class="cfm-btn fix" @click="openFix(cand)">修正</button>
                    <button class="cfm-btn ok" @click="decide(cand.id, 'confirmed')">确认入图</button>
                  </div>
                </template>
              </div>
            </div>
            <!-- 分页 -->
            <div v-if="totalPages(group) > 1" class="cfm-page">
              <span
                v-for="p in totalPages(group)"
                :key="p"
                :class="['pg', { active: currentPage(group.key) === p }]"
                @click="goPage(group.key, p)">{{ p }}</span>
              <span>{{ PAGE_SIZE }}/页</span>
            </div>
            <div v-if="!group.items.length" class="cfm-empty">暂无候选</div>
          </div>
        </template>

        <div class="cfm-tip">推荐来自入图流水的 LLM 抽取，结构化映射已确定性入图不在此列。确认 = 落图谱 L3 节点/边并挂 provenance；驳回/修正记 changelog，回流校正抽取。每条可「查看详情」进入图 lineage。</div>
      </template>
    </div>

    <!-- 修正弹窗 -->
    <n-modal v-model:show="fixModalVisible" preset="card" title="修正入图候选 · 问答" style="width: 500px; max-width: 96vw">
      <div v-if="fixTarget" class="kgfix-body">
        <div class="kgfix-ai">
          抽取候选：「{{ fixClaimText }}」，来自 {{ fixTarget.source_ref }}，置信 {{ fixTarget.confidence }}。
        </div>
        <div class="kgfix-q">这条为什么不能直接入图？(选一项或手填)</div>
        <n-radio-group v-model:value="fixReason" class="kgfix-reason">
          <label class="kgfix-opt">
            <n-radio value="抽取错误 — 实体/关系抽错了" />
            <span><span class="rt">抽取错误</span><br><span class="rd">LLM 抽出的实体或关系本身不对</span></span>
          </label>
          <label class="kgfix-opt">
            <n-radio value="重复 — 图谱中已存在" />
            <span><span class="rt">重复</span><br><span class="rd">该节点/边已在图谱里，无需重复入图</span></span>
          </label>
          <label class="kgfix-opt">
            <n-radio value="类型归属错 — 应归其他对象类型" />
            <span><span class="rt">类型归属错</span><br><span class="rd">类型判定错（如把单位判成人员）</span></span>
          </label>
          <label class="kgfix-opt">
            <n-radio value="证据不足 — source_span 不支撑该结论" />
            <span><span class="rt">证据不足</span><br><span class="rd">来源片段不足以支撑这条抽取</span></span>
          </label>
        </n-radio-group>
        <n-input v-model:value="fixOther" placeholder="其他原因(手填)" />
        <div class="kgfix-foot">
          <n-button @click="fixModalVisible = false">取消</n-button>
          <n-button type="primary" @click="submitFix">提交修正</n-button>
        </div>
      </div>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { NButton, NInput, NModal, NRadio, NRadioGroup } from 'naive-ui'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import ServiceGapState from '../components/ServiceGapState.vue'
import { ServiceStateEnum, type ServiceResult } from '../types'
import { requestJson, requestJsonWithMethod } from '../api/businessMap.api'

const router = useRouter()

type SubTab = 'overview' | 'into-graph' | 'graph'

const subTabs: { key: SubTab; label: string; route?: string }[] = [
  { key: 'overview', label: '总览' },
  { key: 'into-graph', label: '知识入图 ↗', route: 'CognitiveKnowledgeIntoGraph' },
  { key: 'graph', label: '知识图谱 ↗', route: 'CognitiveInstanceGraph' }
]

const activeTab = ref<SubTab>('overview')

function switchTab(tab: { key: SubTab; route?: string }) {
  if (tab.route) {
    router.push({ name: tab.route })
  } else {
    activeTab.value = tab.key
  }
}

// ── 分页 ──
const PAGE_SIZE = 5
const pageMap = reactive<Record<string, number>>({})

function currentPage(key: string) { return pageMap[key] || 1 }
function goPage(key: string, p: number) { pageMap[key] = p }

function totalPages(group: { items: Candidate[] }) {
  return Math.max(1, Math.ceil(group.items.length / PAGE_SIZE))
}

function pagedItems(group: { key: string; items: Candidate[] }) {
  const page = currentPage(group.key)
  const start = (page - 1) * PAGE_SIZE
  return group.items.slice(start, start + PAGE_SIZE)
}

// ── 入图确认统计 ──
interface PendingStats {
  total: number
  auto_accept: number
  pending: number
  confirmed: number
  rejected: number
}

const statsResult = ref<ServiceResult<PendingStats>>({ state: ServiceStateEnum.Gap, data: null, message: 'GET /api/knowledge-evolution/into-graph/pending-stats' })

const stats = computed<PendingStats>(() => statsResult.value.data ?? { total: 0, auto_accept: 0, pending: 0, confirmed: 0, rejected: 0 })

// ── 入图候选 ──
type ClaimType = 'entity' | 'relation' | 'attribute' | 'logic'
type Verdict = 'confirmed' | 'rejected' | null

interface Candidate {
  id: string
  claim_type: ClaimType
  name: string
  type_label?: string
  from_label?: string
  relation_label?: string
  to_label?: string
  subject_label?: string
  attr_name?: string
  attr_value?: string
  source_ref: string
  confidence: number
  evidence_span?: string
  detail_url?: string
  quality_issue?: string
  verdict: Verdict
}

interface CandidatesResponse {
  items: Candidate[]
}

const candidatesResult = ref<ServiceResult<CandidatesResponse>>({ state: ServiceStateEnum.Gap, data: null, message: 'GET /api/knowledge-evolution/into-graph/candidates' })

const candidateGroups = computed(() => {
  const items = candidatesResult.value.data?.items ?? []
  const groups: { key: ClaimType; icon: string; icoClass: string; label: string; items: Candidate[]; pending: number }[] = [
    { key: 'entity', icon: '●', icoClass: 'ent', label: '候选实体入图', items: [], pending: 0 },
    { key: 'relation', icon: '◆', icoClass: 'rel', label: '候选关系入图', items: [], pending: 0 },
    { key: 'attribute', icon: '▨', icoClass: 'attr', label: '候选属性入图', items: [], pending: 0 },
    { key: 'logic', icon: '⬡', icoClass: 'logic', label: '候选事理入图', items: [], pending: 0 }
  ]
  for (const cand of items) {
    const g = groups.find(gr => gr.key === cand.claim_type)
    if (g) {
      g.items.push(cand)
      if (cand.verdict == null) g.pending++
    }
  }
  return groups.filter(g => g.items.length > 0)
})

function confClass(c: number) {
  if (c >= 0.9) return 'hi'
  if (c >= 0.7) return 'mid'
  return 'lo'
}

async function loadStats() {
  statsResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  statsResult.value = await requestJson<PendingStats>('/api/knowledge-evolution/into-graph/pending-stats')
}

async function loadCandidates() {
  candidatesResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  candidatesResult.value = await requestJson<CandidatesResponse>('/api/knowledge-evolution/into-graph/candidates')
}

function loadAll() {
  void loadStats()
  void loadCandidates()
}

async function decide(id: string, verdict: 'confirmed' | 'rejected') {
  const result = await requestJsonWithMethod<unknown>(`/api/knowledge-evolution/into-graph/candidates/${encodeURIComponent(id)}/decide`, 'POST', { verdict })
  if (result.state === ServiceStateEnum.Ready) loadAll()
}

// ── 修正弹窗 ──
const fixModalVisible = ref(false)
const fixTarget = ref<Candidate | null>(null)
const fixReason = ref('')
const fixOther = ref('')

const fixClaimText = computed(() => {
  const c = fixTarget.value
  if (!c) return ''
  if (c.claim_type === 'relation') return `${c.from_label} ─[${c.relation_label}]→ ${c.to_label}`
  if (c.claim_type === 'attribute') return `${c.subject_label} . ${c.attr_name} = ${c.attr_value}`
  return c.name
})

function openFix(cand: Candidate) {
  fixTarget.value = cand
  fixReason.value = ''
  fixOther.value = ''
  fixModalVisible.value = true
}

async function submitFix() {
  if (!fixTarget.value) return
  const reason = fixOther.value.trim() || fixReason.value
  if (!reason) return
  const result = await requestJsonWithMethod<unknown>(
    `/api/knowledge-evolution/into-graph/candidates/${encodeURIComponent(fixTarget.value.id)}/decide`,
    'POST',
    { verdict: 'rejected', reason }
  )
  if (result.state === ServiceStateEnum.Ready) {
    fixModalVisible.value = false
    loadAll()
  }
}

onMounted(loadAll)
</script>

<style lang="scss" scoped>
.knowledge-pipeline-page {
  min-height: calc(100vh - var(--spacing-36));
  padding: var(--spacing-24) var(--spacing-30) var(--spacing-48);
  color: var(--ink);
}

.ont-tabs {
  display: flex;
  gap: 0;
  border-bottom: 2px solid var(--line);
  margin-bottom: 24px;
}

.ont-tab {
  padding: 9px 18px;
  font-size: 13px;
  font-weight: 700;
  color: var(--muted);
  border: none;
  background: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -2px;
  cursor: pointer;
  transition: 0.12s;
  white-space: nowrap;
  font-family: inherit;

  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

.page-title {
  font-family: system-ui, sans-serif;
  font-size: 28px;
  color: var(--graph);
  margin-bottom: 6px;
}

.page-sub {
  font-size: 13px;
  color: var(--muted);
  line-height: 1.7;
  max-width: 760px;
  margin-bottom: 22px;
}

.page-link {
  color: var(--graph);
  text-decoration: none;

  &:hover { text-decoration: underline; }
}

.cfm-head {
  display: flex;
  align-items: baseline;
  gap: 14px;
  flex-wrap: wrap;
  margin-bottom: 14px;

  h2 { font-family: system-ui, sans-serif; font-size: 18px; color: var(--ink); }
}

.cfm-date {
  font-size: 11px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
}

// ── 统计卡片 ──
.cfm-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 10px;
  margin-bottom: 18px;
}

.cfm-stat {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 11px 13px;
}

.cfm-stat-k {
  font-size: 10px;
  font-weight: 800;
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.cfm-stat-v {
  font-family: system-ui, sans-serif;
  font-size: 26px;
  line-height: 1.1;
  margin-top: 3px;

  &.purple { color: #9CA3AF; }
  &.good { color: var(--good); }
  &.gap { color: var(--gap); }
  &.no { color: var(--danger); }
  &.split { font-size: 18px; }
  &.split .ok { color: var(--good); }
  &.split .no { color: var(--danger); }
}

// ── 候选分组 ──
.cfm-grp {
  margin-bottom: 20px;
}

.cfm-grp-title {
  font-size: 13px;
  font-weight: 800;
  color: var(--muted);
  margin-bottom: 10px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.cfm-grp-icon {
  font-size: 14px;
}

.cfm-grp-cnt {
  font-size: 11px;
  color: var(--faint);
  font-weight: 600;
}

.cfm-card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 11px;
  padding: 12px 14px;
  margin-bottom: 8px;
  display: flex;
  align-items: flex-start;
  gap: 12px;

  &.decided { opacity: 0.55; }
}

.cfm-ico {
  width: 26px;
  height: 26px;
  border-radius: 7px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  flex-shrink: 0;

  &.ent { background: rgba(181, 122, 78, 0.14); color: var(--graph); }
  &.rel { background: rgba(168, 155, 140, 0.14); color: #9CA3AF; }
  &.attr { background: rgba(181, 122, 78, 0.14); color: var(--good); }
  &.logic { background: rgba(224, 148, 75, 0.14); color: var(--gap); }
}

.cfm-cbody {
  flex: 1;
  min-width: 0;
}

.cfm-claim {
  font-size: 13px;
  color: var(--ink);
  font-weight: 600;
  margin-bottom: 4px;

  .rel-arrow {
    color: #9CA3AF;
    font-family: 'SF Mono', Menlo, monospace;
    font-size: 11px;
    margin: 0 5px;
  }

  .tp {
    font-size: 10px;
    color: var(--faint);
    font-weight: 600;
    margin-left: 6px;
    font-family: 'SF Mono', Menlo, monospace;
  }

  .attr-val { color: var(--good); }
}

.cfm-meta {
  font-size: 11px;
  color: var(--faint);
  line-height: 1.6;

  .src { color: var(--muted); }
}

.cfm-link {
  font-size: 10px;
  color: var(--graph);
  text-decoration: none;

  &:hover { text-decoration: underline; }
}

.cfm-ev {
  font-size: 10px;
  color: var(--muted);
  margin-top: 5px;
  padding: 6px 9px;
  background: var(--line-soft);
  border-radius: 6px;
  line-height: 1.5;
  border-left: 2px solid rgba(168, 155, 140, 0.4);

  b { color: var(--ink); }

  &.quality { border-left-color: var(--danger); background: rgba(199, 107, 91, .06); }
  &.quality b { color: var(--danger); }
}

.cfm-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 7px;
  flex-shrink: 0;
}

.cfm-conf {
  font-size: 11px;
  font-weight: 800;
  font-family: 'SF Mono', Menlo, monospace;

  &.hi { color: var(--good); }
  &.mid { color: var(--gap); }
  &.lo { color: var(--danger); }
}

.cfm-verdict {
  font-size: 11px;
  font-weight: 800;

  &.ok { color: var(--good); }
  &.no { color: var(--danger); }
}

.cfm-acts {
  display: flex;
  gap: 6px;
}

.cfm-btn {
  font-size: 11px;
  font-weight: 700;
  padding: 4px 11px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--line-soft);
  color: var(--muted);
  cursor: pointer;
  font-family: inherit;

  &.ok { border-color: rgba(181, 122, 78, 0.4); color: var(--good); }
  &.ok:hover { background: rgba(181, 122, 78, 0.12); }
  &.no { border-color: rgba(199, 107, 91, 0.4); color: var(--danger); }
  &.no:hover { background: rgba(199, 107, 91, 0.1); }
  &.fix { border-color: rgba(168, 155, 140, 0.4); color: #9CA3AF; }
  &.fix:hover { background: rgba(168, 155, 140, 0.1); }
}

// ── 分页 ──
.cfm-page {
  font-size: 10px;
  color: var(--faint);
  margin-top: 6px;
  display: flex;
  gap: 4px;
  align-items: center;
}

.pg {
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--line);
  cursor: pointer;
  color: var(--muted);

  &.active {
    background: var(--graph);
    color: #fff;
    border-color: var(--graph);
  }
}

.cfm-empty {
  padding: 18px;
  text-align: center;
  font-size: 12px;
  color: var(--faint);
  border: 1px dashed var(--line);
  border-radius: 9px;
}

.cfm-tip {
  margin-top: 14px;
  padding: 9px 12px;
  border-radius: 9px;
  background: rgba(181, 122, 78, 0.05);
  border: 1px solid rgba(181, 122, 78, 0.15);
  font-size: 11px;
  color: var(--muted);
  line-height: 1.6;
}

// ── 修正弹窗 ──
.kgfix-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.kgfix-ai {
  font-size: 12px;
  color: #9CA3AF;
  background: rgba(168, 155, 140, 0.06);
  border: 1px solid rgba(168, 155, 140, 0.2);
  border-radius: 9px;
  padding: 9px 12px;
  line-height: 1.6;
}

.kgfix-q {
  font-size: 12px;
  font-weight: 800;
  color: var(--ink);
  margin: 14px 0 8px;
}

.kgfix-reason {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.kgfix-opt {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  font-size: 12px;
  color: var(--muted);
  cursor: pointer;
  padding: 6px 8px;
  border-radius: 7px;

  &:hover { background: rgba(181, 122, 78, 0.05); }

  .rt { color: var(--ink); font-weight: 600; }
  .rd { color: var(--faint); font-size: 11px; margin-left: 18px; line-height: 1.5; }
}

.kgfix-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 18px;
}

@media (max-width: 1100px) {
  .cfm-stats { grid-template-columns: repeat(2, 1fr); }
}

@media (max-width: 860px) {
  .knowledge-pipeline-page { padding: var(--spacing-16); }
  .cfm-stats { grid-template-columns: 1fr; }
}
</style>
