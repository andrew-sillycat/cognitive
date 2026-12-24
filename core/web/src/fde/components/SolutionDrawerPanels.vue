<template>
  <!-- Reference Solutions Library Panel (Reference Diagrams from solutions/ & Builtins) -->
  <section
    v-if="mode === 'references'"
    class="sd-panel"
    aria-label="参考方案库"
    data-testid="reference-solutions-panel"
  >
    <header class="sd-panel-head">
      <div>
        <h2>参考方案库 · Reference Diagrams</h2>
        <p>读取仓库 <code>solutions/solutions/*</code> 行业方案包与标准架构基线，一键载入到方案设计器按需裁剪。</p>
      </div>
      <button type="button" class="sd-close-btn" @click="emit('close')">收起</button>
    </header>

    <div v-if="loadingReferences" class="sd-empty">正在读取仓库参考方案包…</div>
    <div v-else class="ref-grid">
      <article
        v-for="refItem in references"
        :key="refItem.id"
        class="ref-card"
        :data-testid="`ref-solution-card-${refItem.id}`"
      >
        <div class="ref-card-top">
          <div class="ref-title-wrap">
            <h3>{{ refItem.name }}</h3>
            <span class="ref-source-badge" :class="refItem.source_kind">
              {{ refItem.source_kind === 'repo_solution_pack' ? '仓库方案包 solutions/' : '平台标准架构' }}
            </span>
          </div>
          <code>v{{ refItem.version }}</code>
        </div>

        <p class="ref-summary">{{ refItem.summary }}</p>

        <div v-if="refItem.manifest_path" class="ref-manifest">
          <code>{{ refItem.manifest_path }}</code>
        </div>

        <div v-if="refItem.scenarios?.length" class="ref-tags">
          <span v-for="sc in refItem.scenarios.slice(0, 4)" :key="sc">{{ sc }}</span>
        </div>

        <div class="ref-foot">
          <small>
            {{ refItem.blueprint.entities?.length ?? 0 }} 个对象 · {{ refItem.blueprint.stages?.length ?? 0 }} 个阶段
          </small>
          <button
            v-if="canWrite"
            type="button"
            class="sd-primary-btn"
            :disabled="saving"
            :data-testid="`load-ref-solution-${refItem.id}`"
            @click="emit('loadReference', refItem)"
          >
            载入此参考方案 →
          </button>
        </div>
      </article>
    </div>
  </section>

  <!-- AIP Critic Six-Dimension Architecture Review Panel -->
  <section
    v-else-if="mode === 'critic' && critique"
    class="sd-panel"
    aria-label="AIP Critic 全栈方案架构评审"
    data-testid="aip-critic-panel"
  >
    <header class="sd-panel-head">
      <div class="critic-head-main">
        <div class="score-badge" :class="critique.ready_to_publish ? 'ok' : 'warn'" data-testid="aip-critic-score">
          <strong>{{ critique.readiness_score }}</strong>
          <span>/100</span>
        </div>
        <div>
          <h2>AIP Critic 架构评审 · {{ critique.blueprint_name }}</h2>
          <p>
            修订 r{{ critique.revision }} · 阻断项 {{ critique.blocking_count }} 项 · 架构建议 {{ critique.warning_count }} 项 · 通过 {{ critique.passed_count }} 项 · 活资源 {{ critique.live_resource_count }} 个
          </p>
        </div>
      </div>
      <div class="critic-head-btns">
        <button type="button" class="sd-ghost-btn" :disabled="critiquing" @click="emit('refreshCritique')">
          {{ critiquing ? '评审中…' : '重新评审' }}
        </button>
        <button type="button" class="sd-close-btn" @click="emit('close')">收起</button>
      </div>
    </header>

    <div class="critic-list">
      <article
        v-for="item in critique.items"
        :key="item.id"
        class="critic-item"
        :class="item.severity"
        :data-testid="`critic-item-${item.dimension}-${item.severity}`"
      >
        <div class="critic-item-main">
          <div class="critic-title-row">
            <span class="sev-pill" :class="item.severity">
              {{ item.severity === 'blocking' ? '发布阻断' : item.severity === 'warning' ? '架构建议' : '核验通过' }}
            </span>
            <span class="dim-pill">{{ dimensionLabel(item.dimension) }}</span>
            <strong>{{ item.title }}</strong>
          </div>
          <p class="critic-detail">{{ item.detail }}</p>
          <p v-if="item.recommendation" class="critic-rec">{{ item.recommendation }}</p>
        </div>
        <button
          v-if="item.severity !== 'pass'"
          type="button"
          class="sd-ghost-btn small"
          @click="emit('locateCritique', item)"
        >
          定位处理 →
        </button>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import type {
  ReferenceSolutionTemplate,
  SolutionCritiqueItem,
  SolutionCritiqueReport,
} from '../api/ontologyDesign.api'

defineProps<{
  mode: '' | 'references' | 'critic'
  references: ReferenceSolutionTemplate[]
  loadingReferences: boolean
  critique?: SolutionCritiqueReport
  critiquing: boolean
  canWrite: boolean
  saving: boolean
}>()

const emit = defineEmits<{
  close: []
  loadReference: [template: ReferenceSolutionTemplate]
  refreshCritique: []
  locateCritique: [item: SolutionCritiqueItem]
}>()

function dimensionLabel(dim: string) {
  const labels: Record<string, string> = {
    edge_validity: '架构连线语法 Edge Validity',
    data_supply: '四源供数完整性',
    governance_sod: '人机权责与异人门禁',
    ontology_modeling: '本体与承载对象建模',
    executable_sceneview: '可执行场景工作台',
    runtime_drift: '设计态 vs 运行态偏离',
  }
  return labels[dim] ?? dim
}
</script>

<style scoped>
.sd-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 12px;
  border: 1px solid var(--line-strong);
  background: var(--bg-surface);
}

.sd-panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.sd-panel-head h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: var(--ink-primary);
}

.sd-panel-head p {
  margin: 3px 0 0;
  font-size: 12.5px;
  color: var(--ink-secondary);
}

.sd-empty {
  padding: 18px;
  text-align: center;
  color: var(--ink-muted);
}

.ref-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}

.ref-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
}

.ref-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.ref-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.ref-card h3 {
  margin: 0;
  font-size: 13.5px;
  font-weight: 700;
  color: var(--ink-primary);
}

.ref-source-badge {
  align-self: flex-start;
  padding: 1.5px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: var(--brand-tint);
  color: var(--brand-ink);
}

.ref-source-badge.repo_solution_pack {
  background: var(--teal-tint);
  color: var(--teal);
}

.ref-summary {
  margin: 0;
  font-size: 12px;
  color: var(--ink-secondary);
  line-height: 1.5;
}

.ref-manifest code {
  font-size: 11px;
  color: var(--ink-muted);
}

.ref-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.ref-tags span {
  padding: 1.5px 7px;
  border-radius: 6px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  font-size: 11px;
  color: var(--ink-secondary);
}

.ref-foot {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid var(--line-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.ref-foot small {
  font-size: 11.5px;
  color: var(--ink-muted);
}

.critic-head-main {
  display: flex;
  align-items: center;
  gap: 12px;
}

.score-badge {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  padding: 6px 12px;
  border-radius: 10px;
  border: 1px solid var(--amber-border);
  background: var(--amber-tint);
  color: var(--amber);
}

.score-badge.ok {
  border-color: color-mix(in srgb, var(--emerald) 40%, transparent);
  background: var(--emerald-tint);
  color: var(--emerald);
}

.score-badge strong {
  font-size: 19px;
  font-weight: 800;
}

.score-badge span {
  font-size: 11.5px;
}

.critic-head-btns {
  display: flex;
  align-items: center;
  gap: 8px;
}

.critic-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.critic-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
}

.critic-item.blocking {
  border-color: var(--amber-border);
  background: color-mix(in srgb, var(--amber-tint) 45%, var(--bg-subtle));
}

.critic-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.sev-pill,
.dim-pill {
  padding: 1.5px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
}

.sev-pill.blocking {
  background: var(--crimson-tint);
  color: var(--crimson);
}

.sev-pill.warning {
  background: var(--amber-tint);
  color: var(--amber);
}

.sev-pill.pass {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.dim-pill {
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-muted);
}

.critic-detail {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--ink-secondary);
}

.critic-rec {
  margin: 3px 0 0;
  font-size: 11.5px;
  color: var(--brand-ink);
}

.sd-primary-btn,
.sd-ghost-btn,
.sd-close-btn {
  height: 30px;
  padding: 0 11px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.sd-primary-btn {
  border: 1px solid var(--brand);
  background: var(--brand);
  color: #ffffff;
}

.sd-ghost-btn,
.sd-close-btn {
  border: 1px solid var(--line-strong);
  background: var(--bg-surface);
  color: var(--ink-primary);
}

.sd-ghost-btn.small {
  flex-shrink: 0;
}
</style>
