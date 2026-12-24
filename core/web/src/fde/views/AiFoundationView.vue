<template>
  <section class="ai-page">
    <CognitivePageHeader
      :title="t('cognitive.nav.aiFoundation')"
      :subtitle="t('cognitive.aiFoundation.headerSubtitle')" />
    <!-- Summary bar -->
    <div class="ai-summary-bar">
      <template v-if="summary">
        <div class="ai-sum-stat"><strong>{{ summary.total_models }}</strong> 已注册模型</div>
        <div class="ai-sum-stat good"><strong>{{ summary.online }}</strong> 在线</div>
        <div class="ai-sum-stat danger"><strong>{{ summary.offline }}</strong> 离线</div>
        <div class="ai-sum-sep"></div>
        <div class="ai-sum-stat"><strong>{{ summary.total_bindings }}</strong> 能力绑定</div>
        <div class="ai-sum-sep"></div>
        <div class="ai-sum-stat"><strong>{{ formatCalls(summary.calls_today) }}</strong> 今日调用</div>
        <div class="ai-sum-stat good"><strong>{{ summary.success_rate }}</strong> 成功率</div>
      </template>
      <template v-else>
        <div class="ai-sum-stat">加载中...</div>
      </template>
    </div>

    <!-- Inference traces -->
    <div v-if="traces" class="ai-traces">
      <div class="trace-card">
        <div class="trace-label">总调用量</div>
        <div class="trace-value">{{ formatCalls(traces.calls_today) }}</div>
        <div class="trace-delta up">较昨日 {{ traces.calls_delta }}</div>
      </div>
      <div class="trace-card">
        <div class="trace-label">平均延迟</div>
        <div class="trace-value">{{ traces.avg_latency }}</div>
        <div class="trace-sub">P99: {{ traces.p99_latency }}</div>
      </div>
      <div class="trace-card">
        <div class="trace-label">成功率</div>
        <div class="trace-value">{{ traces.success_rate }}</div>
        <div class="trace-sub">失败 {{ traces.failure_count }} 次</div>
      </div>
      <div class="trace-card">
        <div class="trace-label">Token 消耗</div>
        <div class="trace-value">{{ traces.tokens_used }}</div>
        <div class="trace-sub">月度预算 {{ traces.budget_percent }}%</div>
        <div class="trace-bar"><div class="trace-bar-fill" :style="{ width: traces.budget_percent + '%' }"></div></div>
      </div>
    </div>

    <!-- Model grid -->
    <h3 class="section-title">模型注册表</h3>
<!-- TEMPLATE_PART2 -->
    <div class="model-grid">
      <div
        v-for="model in modelPage.items"
        :key="model.id"
        :class="['model-card', { selected: selectedModelId === model.id, offline: model.status === 'offline' }]"
        @click="selectModel(model.id)">
        <div class="model-card-head">
          <span :class="['status-dot', model.status]"></span>
          <span class="model-name">{{ model.name }}</span>
          <span class="model-provider">{{ model.provider }}</span>
        </div>
        <div class="model-caps">
          <span v-for="cap in model.capabilities" :key="cap" class="cap-tag">{{ cap }}</span>
        </div>
        <div class="model-stats">
          <template v-if="model.status === 'online'">
            {{ formatCalls(model.calls_today) }} 调用 · {{ model.avg_latency }} · {{ model.success_rate }}
          </template>
          <template v-else>
            0 调用 · — · —
          </template>
        </div>
        <div class="model-sync">Claw 同步 · {{ model.last_synced }}</div>
      </div>
    </div>
    <ListPagination v-bind="modelPage.controls" label="模型注册表分页" />

    <!-- Model detail panel -->
    <div v-if="modelDetail" class="model-detail">
      <div class="md-header">
        <span :class="['status-dot', modelDetail.status]"></span>
        <h2>{{ modelDetail.name }}</h2>
        <span class="md-meta">{{ modelDetail.provider }} · {{ modelDetail.model_type }} · {{ modelDetail.version || modelDetail.model_version || modelDetail.id }} · {{ modelDetail.status === 'online' ? '在线' : '离线' }}</span>
      </div>
      <div v-if="modelDetail.status === 'offline' && modelDetail.offline_reason" class="md-offline">
        ⚠ {{ modelDetail.offline_reason }}
      </div>
      <div class="md-grid">
        <div class="md-item"><div class="md-item-label">模型版本</div><div class="md-item-value">{{ modelDetail.version || modelDetail.model_version || '—' }}</div></div>
        <div class="md-item"><div class="md-item-label">参数规模</div><div class="md-item-value">{{ modelDetail.params || modelDetail.param_scale || '—' }}</div></div>
        <div class="md-item"><div class="md-item-label">上下文窗口</div><div class="md-item-value">{{ modelDetail.context_window || '—' }}</div></div>
        <div class="md-item"><div class="md-item-label">能力标签</div><div class="md-item-value">{{ modelDetail.capabilities.join(', ') }}</div></div>
      </div>
      <div class="md-grid">
        <div class="md-item"><div class="md-item-label">今日调用</div><div class="md-item-value">{{ formatCalls(modelDetail.calls_today) }}</div></div>
        <div class="md-item"><div class="md-item-label">平均延迟</div><div class="md-item-value">{{ modelDetail.avg_latency || '—' }}</div></div>
        <div class="md-item"><div class="md-item-label">成功率</div><div class="md-item-value">{{ modelDetail.success_rate || '—' }}</div></div>
        <div class="md-item"><div class="md-item-label">Token 消耗</div><div class="md-item-value">{{ modelDetail.tokens_used || '—' }}</div></div>
      </div>
      <div v-if="modelDetail.bound_capabilities?.length" class="md-bindings">
        <div class="md-bind-title">绑定能力</div>
        <div v-for="b in capabilityPage.items" :key="b.capability" class="md-bind-item">
          <span class="md-bind-cap">{{ b.capability }}</span>
          <span class="md-bind-role">{{ b.role === 'primary' ? '主模型' : '备选' }}</span>
          <span class="md-bind-scene">{{ b.scenario }}</span>
        </div>
        <ListPagination v-bind="capabilityPage.controls" label="当前模型绑定能力分页" />
      </div>
      <div class="md-sync">数据来源：Claw 平台自动同步 · 最近同步 {{ modelDetail.last_synced }}</div>
    </div>

    <!-- Bindings table -->
    <h3 class="section-title">能力 × 模型绑定</h3>
    <table v-if="bindings.length" class="binding-table">
      <thead>
        <tr><th>认知能力</th><th>主模型</th><th>备选模型</th><th>场景</th><th>状态</th></tr>
      </thead>
      <tbody>
        <tr v-for="b in bindingPage.items" :key="b.capability">
          <td class="bt-cap">{{ b.capability }}</td>
          <td>{{ b.primary_model }}</td>
          <td>{{ b.fallback_model || '—' }}</td>
          <td>{{ b.scene }}</td>
          <td><span :class="['bt-status', b.status]">{{ bindingStatusLabel(b.status) }}</span></td>
        </tr>
      </tbody>
    </table>
    <div v-else class="ai-empty">尚无绑定配置</div>
    <ListPagination v-bind="bindingPage.controls" label="能力与模型绑定分页" />
  </section>
</template>
<!-- SCRIPT_SECTION -->
<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { t } from '@dintal/i18n'
import { onMounted, ref } from 'vue'
import { getAiFoundationBindings, getAiFoundationModelDetail, getAiFoundationModels, getAiFoundationSummary, getAiFoundationTracesToday } from '../api/businessMap.api'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import { ServiceStateEnum } from '../types'
import type { AiBindingItemContract, AiFoundationSummaryContract, AiModelDetailContract, AiModelItemContract, AiTracesTodayContract } from '../types'

const summary = ref<AiFoundationSummaryContract | null>(null)
const traces = ref<AiTracesTodayContract | null>(null)
const models = ref<AiModelItemContract[]>([])
const bindings = ref<AiBindingItemContract[]>([])
const selectedModelId = ref('')
const modelDetail = ref<AiModelDetailContract | null>(null)

const modelPage = useLocalList(() => models.value, () => null)
const bindingPage = useLocalList(() => bindings.value, () => null)
const capabilityPage = useLocalList(() => modelDetail.value?.bound_capabilities ?? [], () => modelDetail.value?.id)

function formatCalls(n: number): string {
  if (n >= 10000) return (n / 1000).toFixed(1) + 'k'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'k'
  return String(n)
}

function bindingStatusLabel(status: string): string {
  return { active: '运行中', running: '运行中', fallback: '备选中', pending: '待启用', unavailable: '不可用' }[status] || status
}

async function loadSummary() {
  const res = await getAiFoundationSummary()
  if (res.state === ServiceStateEnum.Ready && res.data) summary.value = res.data
}

async function loadTraces() {
  const res = await getAiFoundationTracesToday()
  if (res.state === ServiceStateEnum.Ready && res.data) traces.value = res.data
}

async function loadModels() {
  const res = await getAiFoundationModels()
  if (res.state === ServiceStateEnum.Ready && res.data) models.value = res.data.models
}

async function loadBindings() {
  const res = await getAiFoundationBindings()
  if (res.state === ServiceStateEnum.Ready && res.data) bindings.value = res.data.bindings
}

async function selectModel(id: string) {
  selectedModelId.value = id
  const res = await getAiFoundationModelDetail(id)
  if (res.state === ServiceStateEnum.Ready && res.data) modelDetail.value = res.data
  else modelDetail.value = null
}

onMounted(() => {
  void loadSummary()
  void loadTraces()
  void loadModels()
  void loadBindings()
})
</script>
<!-- STYLE_SECTION -->
<style lang="scss" scoped>
.ai-page {
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  display: flex;
  flex-direction: column;
  padding: 20px 28px 32px;
  color: var(--ink);
}

/* Summary bar */
.ai-summary-bar { display: flex; align-items: center; gap: 16px; padding: 14px 20px; border-radius: 12px; background: var(--panel); border: 1px solid var(--line-soft); margin-bottom: 20px; flex-wrap: wrap; }
.ai-sum-stat { font-size: 13px; color: var(--muted); strong { font-size: 18px; font-weight: 800; color: var(--ink); margin-right: 2px; } &.good strong { color: var(--good); } &.danger strong { color: var(--danger); } }
.ai-sum-sep { width: 1px; height: 24px; background: var(--line-soft); }

/* Traces */
.ai-traces { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 24px; }
.trace-card { padding: 16px; border-radius: 12px; background: var(--panel); border: 1px solid var(--line-soft); }
.trace-label { font-size: 11px; font-weight: 600; color: var(--faint); text-transform: uppercase; margin-bottom: 6px; }
.trace-value { font-size: 22px; font-weight: 800; color: var(--ink); margin-bottom: 4px; }
.trace-delta { font-size: 11px; &.up { color: var(--good); } &.down { color: var(--danger); } }
.trace-sub { font-size: 11px; color: var(--faint); }
.trace-bar { height: 4px; border-radius: 2px; background: rgba(181, 122, 78, 0.08); margin-top: 8px; overflow: hidden; }
.trace-bar-fill { height: 100%; border-radius: 2px; background: var(--graph); }

/* Section title */
.section-title { font-size: 14px; font-weight: 700; margin-bottom: 14px; margin-top: 8px; }

/* Model grid */
.model-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 14px; margin-bottom: 24px; }
.model-card { padding: 16px; border-radius: 12px; background: var(--panel); border: 1px solid var(--line-soft); cursor: pointer; transition: all 0.12s; &:hover { border-color: rgba(181, 122, 78, 0.3); } &.selected { border-color: var(--graph); box-shadow: 0 0 0 2px rgba(181, 122, 78, 0.12); } &.offline { opacity: 0.7; } }
.model-card-head { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
.model-name { font-size: 14px; font-weight: 700; }
.model-provider { font-size: 11px; color: var(--faint); margin-left: auto; }
.status-dot { width: 8px; height: 8px; border-radius: 50%; &.online { background: var(--good); } &.offline { background: var(--danger); } }
.model-caps { display: flex; flex-wrap: wrap; gap: 4px; margin-bottom: 8px; }
.cap-tag { font-size: 10px; font-weight: 600; padding: 2px 6px; border-radius: 4px; background: rgba(181, 122, 78, 0.06); color: var(--graph); }
.model-stats { font-size: 12px; color: var(--muted); margin-bottom: 4px; }
.model-sync { font-size: 10px; color: var(--faint); }

/* Model detail */
.model-detail { border: 1px solid var(--line-soft); border-radius: 12px; background: var(--panel); padding: 20px; margin-bottom: 24px; }
.md-header { display: flex; align-items: center; gap: 10px; margin-bottom: 12px; flex-wrap: wrap; h2 { font-size: 18px; font-weight: 700; font-family: system-ui, sans-serif; } }
.md-meta { font-size: 11px; color: var(--faint); }
.md-offline { background: rgba(199, 107, 91, 0.06); border: 1px solid rgba(199, 107, 91, 0.2); border-radius: 8px; padding: 10px 14px; font-size: 12px; color: var(--danger); margin-bottom: 14px; }
.md-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin-bottom: 14px; }
.md-item { }
.md-item-label { font-size: 10px; font-weight: 600; color: var(--faint); text-transform: uppercase; margin-bottom: 2px; }
.md-item-value { font-size: 13px; font-weight: 600; color: var(--ink); }
.md-bindings { border-top: 1px solid var(--line-soft); padding-top: 12px; margin-top: 4px; }
.md-bind-title { font-size: 12px; font-weight: 700; margin-bottom: 8px; }
.md-bind-item { display: flex; gap: 12px; font-size: 12px; padding: 4px 0; }
.md-bind-cap { font-weight: 600; }
.md-bind-role { color: var(--faint); }
.md-bind-scene { color: var(--faint); }
.md-sync { font-size: 10px; color: var(--faint); margin-top: 12px; border-top: 1px solid var(--line-soft); padding-top: 10px; }

/* Binding table */
.binding-table { width: 100%; border-collapse: collapse; font-size: 12px; background: var(--panel); border: 1px solid var(--line-soft); border-radius: 12px; overflow: hidden; th { text-align: left; padding: 10px 14px; font-size: 10px; font-weight: 700; color: var(--faint); text-transform: uppercase; background: rgba(0, 0, 0, 0.015); border-bottom: 1px solid var(--line-soft); } td { padding: 10px 14px; border-bottom: 1px solid rgba(0, 0, 0, 0.03); } }
.bt-cap { font-weight: 600; }
.bt-status { font-size: 10px; font-weight: 600; padding: 2px 8px; border-radius: 4px; &.running { background: rgba(181, 122, 78, 0.08); color: var(--good); } &.fallback { background: rgba(166, 106, 46, 0.1); color: var(--gap); } &.pending { background: rgba(100, 116, 139, 0.08); color: var(--faint); } &.unavailable { background: rgba(199, 107, 91, 0.08); color: var(--danger); } }

.ai-empty { text-align: center; padding: 40px; color: var(--faint); font-size: 13px; }
</style>




