<template>
  <section class="definition-library-page">
    <header class="page-head">
      <div>

        <h1>定义库</h1>
        <p>统一进入企业本体中的可发布定义。类型决定编辑器与约束，领域、版本、状态、引用和权限由同一治理链路管理。</p>
      </div>
      <router-link class="ai-entry" :to="{ name: 'CognitiveOntologyAiDesign' }">
        <span aria-hidden="true">✦</span>
        AI 辅助设计
      </router-link>
    </header>

    <div class="definition-grid" aria-label="定义类型">
      <router-link
        v-for="item in definitionTypes"
        :key="item.key"
        :class="['definition-card', item.tone]"
        :to="item.to">
        <span class="type-mark" aria-hidden="true">{{ item.mark }}</span>
        <span class="type-meta">{{ item.technicalName }}</span>
        <strong>{{ item.label }}</strong>
        <p>{{ item.description }}</p>
        <span class="open-copy">
          <span class="def-count" :class="{ gap: resolveCount(item) === null }">
            <template v-if="summaryState === 'loading'">载入中…</template>
            <template v-else-if="resolveCount(item) === null">投影未就绪</template>
            <template v-else>{{ resolveCount(item) }} 项已发布</template>
          </span>
          <span class="open-copy-go">{{ item.openLabel }} <span aria-hidden="true">→</span></span>
        </span>
      </router-link>
    </div>

    <section class="registry-boundary" aria-label="定义库职责边界">
      <span class="boundary-mark" aria-hidden="true">i</span>
      <div>
        <strong>定义库只负责找到正确的定义与编辑器</strong>
        <p>定义的创建、校验和发布继续由确定性编辑器完成；AI 设计只形成 Proposal 或 Design ChangeSet，不会直接修改已发布 Schema。</p>
      </div>
    </section>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { getBusinessMapSummary } from '../api/businessMap.api'
import { BackendStateEnum, type BackendState } from '../types'

interface DefinitionTypeItem {
  key: string
  mark: string
  label: string
  technicalName: string
  description: string
  openLabel: string
  tone: 'term' | 'standard' | 'object' | 'relation' | 'logic' | 'action' | 'journey' | 'metric' | 'analysis'
  to: RouteLocationRaw
  // ONT-PRD §4.3 DefinitionLibraryCard: match tokens against summary card key/label
  countKeys: string[]
}

// ONT-PRD §7.2/§9.2 —— 6 卡必须显示真实投影计数,不得硬编码 0;后端缺失走诚实 Gap
const summaryState = ref<BackendState>(BackendStateEnum.Loading)
const counts = ref<Record<string, number>>({})

function resolveCount(item: DefinitionTypeItem): number | null {
  if (summaryState.value !== BackendStateEnum.Ready) return null
  return counts.value[item.key] ?? 0
}

onMounted(async () => {
  const res = await getBusinessMapSummary()
  summaryState.value = res.state
  if (res.state === BackendStateEnum.Ready && res.data?.cards) {
    for (const item of definitionTypes) {
      const card = res.data.cards.find(c =>
        item.countKeys.some(tok => c.key?.includes(tok) || c.label?.includes(tok)))
      if (card) counts.value[item.key] = card.value
    }
  }
})

const definitionTypes: DefinitionTypeItem[] = [
  {
    key: 'term',
    mark: 'T',
    label: '术语管理',
    technicalName: 'Term Definition',
    description: '维护标准词、释义、同义归一、领域范围与分类体系。',
    openLabel: '进入术语目录',
    countKeys: ['term','术语','glossary'],
    tone: 'term',
    to: { name: 'CognitiveGlossary' }
  },
  {
    key: 'standard',
    mark: 'S',
    label: '数据标准',
    technicalName: 'DataStandardDef',
    description: '定义数据元素的类型、格式、值域、业务口径与编码码表。',
    openLabel: '进入标准目录',
    countKeys: ['standard','标准','codeset'],
    tone: 'standard',
    to: { name: 'CognitiveDataStandards' }
  },
  {
    key: 'object',
    mark: 'O',
    label: '对象定义',
    technicalName: 'EntityTypeDef',
    description: '治理对象身份、属性、生命周期、联邦绑定与 Schema Revision。',
    openLabel: '进入对象目录',
    countKeys: ['entit','对象','object'],
    tone: 'object',
    to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } }
  },
  {
    key: 'relation',
    mark: 'R',
    label: '关系定义',
    technicalName: 'RelationDef',
    description: '维护关系端点、方向、基数、时间语义与跨领域契约。',
    openLabel: '进入关系目录',
    countKeys: ['relation','关系'],
    tone: 'relation',
    to: { name: 'CognitiveBusinessMap', query: { page: 'relations' } }
  },
  {
    key: 'logic',
    mark: 'L',
    label: '逻辑定义',
    technicalName: 'LogicDef',
    description: '治理判断、计算、推断、证据要求、冲突优先级与验证。',
    openLabel: '进入逻辑目录',
    countKeys: ['logic','逻辑','事理'],
    tone: 'logic',
    to: { name: 'CognitiveBusinessMap', query: { page: 'logic' } }
  },
  {
    key: 'action',
    mark: 'A',
    label: '行动定义',
    technicalName: 'ActionDef',
    description: '声明行动输入输出、执行边界、生产副作用与授权门禁。',
    openLabel: '进入行动目录',
    countKeys: ['action','行动'],
    tone: 'action',
    to: { name: 'CognitiveBusinessMap', query: { page: 'actions' } }
  },
  {
    key: 'journey',
    mark: 'J',
    label: 'Journey 定义',
    technicalName: 'JourneyDefinition',
    description: '定义长期业务目标、跟踪对象、阶段、证据、动作和完成条件。',
    openLabel: '进入 Journey 目录',
    countKeys: ['journey','场景'],
    tone: 'journey',
    to: { name: 'CognitiveJourneyDefinitions' }
  },
  {
    key: 'metric',
    mark: 'M',
    label: '指标定义',
    technicalName: 'Metric',
    description: '组合属性、Function、口径和证据，形成可复用的业务指标；指标属于方案资产，不扩展底层原语。',
    openLabel: '进入项目构建',
    countKeys: ['metric', '指标'],
    tone: 'metric',
    to: { name: 'CognitiveFactoryWorkbench', query: { focus: 'metric' } }
  },
  {
    key: 'analysis',
    mark: 'Σ',
    label: '分析定义',
    technicalName: 'AnalysisDefinition',
    description: '组合指标、分析方法、Logic、Evidence 和报告输出，指导 AI 生成可追溯的分析产物。',
    openLabel: '进入项目构建',
    countKeys: ['analysis_definition', 'analysisdefinition', '分析定义'],
    tone: 'analysis',
    to: { name: 'CognitiveFactoryWorkbench', query: { focus: 'analysis' } }
  }
]
</script>

<style lang="scss" scoped>
.definition-library-page {
  min-height: 100vh;
  padding: 26px clamp(18px, 3.4vw, 42px) 52px;
  color: var(--ink);
}

.page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 22px;

  h1 {
    margin: 4px 0 7px;
    font-family: system-ui, sans-serif;
    font-size: 29px;
    line-height: 1.15;
  }

  p {
    max-width: 780px;
    margin: 0;
    color: var(--muted);
    font-size: 12px;
    line-height: 1.7;
  }
}

.eyebrow,
.type-meta {
  color: var(--graph);
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 0;
  text-transform: uppercase;
}

.ai-entry {
  min-height: 36px;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  flex: 0 0 auto;
  padding: 8px 12px;
  border: 1px solid #ccb9a8;
  border-radius: 7px;
  background: rgba(255, 255, 255, 0.74);
  color: #805033;
  font-size: 11px;
  font-weight: 850;
  text-decoration: none;

  &:hover { border-color: var(--graph); background: #fff; }
  &:focus-visible { outline: 2px solid rgba(173, 116, 72, 0.38); outline-offset: 2px; }
}

.definition-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.definition-card {
  --type-color: #9b633d;
  --type-soft: #f2e7dc;
  min-height: 174px;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr);
  grid-template-rows: 18px auto 1fr auto;
  column-gap: 12px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.8);
  color: inherit;
  text-decoration: none;
  transition: border-color 140ms ease, background 140ms ease, box-shadow 140ms ease, transform 140ms ease;

  &:hover {
    transform: translateY(-2px);
    border-color: color-mix(in srgb, var(--type-color) 46%, var(--line));
    background: #fff;
    box-shadow: 0 9px 24px rgba(66, 48, 34, 0.07);
  }

  &:focus-visible { outline: 2px solid color-mix(in srgb, var(--type-color) 44%, transparent); outline-offset: 2px; }

  &.standard { --type-color: #4f7381; --type-soft: #e6eff1; }
  &.object { --type-color: #526f5d; --type-soft: #e6eee8; }
  &.relation { --type-color: #8a5d7d; --type-soft: #f0e7ed; }
  &.logic { --type-color: #806f42; --type-soft: #f1ecdd; }
  &.action { --type-color: #8d554d; --type-soft: #f3e6e3; }
  &.journey { --type-color: #4f7563; --type-soft: #e7f0ea; }
  &.metric { --type-color: #55708a; --type-soft: #e6eef5; }
  &.analysis { --type-color: #715b86; --type-soft: #eee8f3; }

  strong {
    grid-column: 2;
    margin-top: 1px;
    font-size: 14px;
  }

  p {
    grid-column: 2;
    margin: 7px 0 0;
    color: var(--muted);
    font-size: 11px;
    line-height: 1.6;
  }
}

.type-mark {
  grid-row: 1 / 3;
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 7px;
  background: var(--type-soft);
  color: var(--type-color);
  font-family: system-ui, sans-serif;
  font-size: 12px;
  font-weight: 900;
}

.type-meta { grid-column: 2; color: color-mix(in srgb, var(--type-color) 72%, #777); }

.open-copy {
  grid-column: 1 / -1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 15px;
  padding-top: 12px;
  border-top: 1px solid var(--line-soft);
  color: var(--type-color);
  font-size: 10px;
  font-weight: 900;
}

.def-count {
  color: color-mix(in srgb, var(--type-color) 78%, #555);
  &.gap { color: var(--muted); font-weight: 700; }
}

.open-copy-go { display: inline-flex; align-items: center; gap: 4px; }

.registry-boundary {
  display: grid;
  grid-template-columns: 26px minmax(0, 1fr);
  gap: 11px;
  align-items: start;
  margin-top: 16px;
  padding: 13px 15px;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);

  strong { font-size: 11px; }
  p { margin: 4px 0 0; color: var(--muted); font-size: 10px; line-height: 1.6; }
}

.boundary-mark {
  width: 24px;
  height: 24px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: #f0e5da;
  color: var(--graph);
  font-family: system-ui, sans-serif;
  font-size: 11px;
  font-weight: 900;
}

@media (max-width: 980px) {
  .definition-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

@media (max-width: 640px) {
  .definition-library-page { padding: 18px 13px 40px; }
  .page-head { align-items: flex-start; flex-direction: column; }
  .definition-grid { grid-template-columns: 1fr; }
  .definition-card { min-height: 158px; }
}

@media (prefers-reduced-motion: reduce) {
  .definition-card { transition: none; }
}
</style>
