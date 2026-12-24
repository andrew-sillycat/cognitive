<template>
  <section class="file-pipeline-page" aria-label="原件解析与事实抽取流水线">
    <header class="top-bar">
      <div class="title-block">
        <div class="crumb">
          <router-link :to="{ name: 'CognitiveBusinessMap', query: context }">本体与业务地图</router-link>
          <span>/</span>
          <span>{{ entity?.label || entityType }}</span>
          <span>/</span>
          <code>{{ assetId }}</code>
        </div>
        <div class="heading-row">
          <OntologyBadge :kind="entityType" :size="30" />
          <h1>{{ matchedMaterial?.name || `作业原件 ${assetId}` }}</h1>
          <code class="code-pill">{{ assetId }}</code>
          <span class="trust-pill">五锚点证据溯源 · 需人工裁决落账</span>
        </div>
      </div>
      <div class="bar-actions">
        <router-link class="btn primary" :to="{ name: 'CognitiveFileCollector', query: context }">
          打开文件采集工作台 →
        </router-link>
        <router-link class="btn" :to="{ name: 'CognitiveSolutionDesigner', query: context }">
          方案供数对账 ↗
        </router-link>
        <router-link class="btn" :to="{ name: 'CognitiveBusinessMap', query: context }">
          返回业务总览
        </router-link>
      </div>
    </header>

    <div class="pipeline-strip" aria-label="原件抽取治理四阶段">
      <div v-for="step in pipelineStages" :key="step.title" class="stage-box">
        <div class="stage-head">
          <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="step.icon" /></svg>
          <strong>{{ step.title }}</strong>
        </div>
        <p>{{ step.desc }}</p>
      </div>
    </div>

    <div v-if="loading" class="state-box" role="status">正在读取目标对象与原件抽取契约…</div>
    <div v-else-if="error" class="state-box err" role="alert">{{ error }}</div>

    <div v-else class="work-grid">
      <div class="panel main-panel">
        <div class="panel-head">
          <h2>{{ entity?.label || entityType }} · 原件支撑字段抽取契约</h2>
          <span>匹配 {{ targetedProperties.length }} 项核实字段 / 对象共 {{ entity?.properties.length || 0 }} 项属性</span>
        </div>
        <p class="note">
          Agent 解析原件后仅生成带页码、原文摘录与坐标框的《待核实单》提案，严禁绕过业务经办或审查门禁直接覆写正式本体账本。
        </p>

        <div v-if="displayProperties.length" class="prop-table">
          <div class="prop-thead" aria-hidden="true">
            <span>目标属性</span>
            <span>值类型</span>
            <span>约束与溯源要求</span>
            <span>供数来源绑定</span>
          </div>
          <div
            v-for="row in displayProperties"
            :key="row.key"
            class="prop-trow"
            :class="{ highlighted: row.directMatch }"
          >
            <div class="col-name">
              <strong>{{ row.label }}</strong>
              <code>{{ row.key }}</code>
            </div>
            <div><code>{{ row.type }}</code></div>
            <div>
              <span class="tag" :class="{ match: row.directMatch }">
                {{ row.directMatch ? `原件 ${assetId} 直接举证` : row.required ? '必填契约' : '辅助核对' }}
              </span>
            </div>
            <div class="col-source">
              <code>{{ row.supplyNote }}</code>
            </div>
          </div>
        </div>
        <p v-else class="muted">当前模型尚未定义对象 <code>{{ entityType }}</code> 的抽取属性清单。</p>
      </div>

      <aside class="side-col" aria-label="原件时效与业务环节引用">
        <div class="panel">
          <h2>原件准入与时效规范</h2>
          <div class="kv-list">
            <div class="kv-item">
              <span>材料编码</span>
              <code>{{ assetId }}</code>
            </div>
            <div class="kv-item">
              <span>归属业务对象</span>
              <b>{{ entity?.label || entityType }}</b>
            </div>
            <div class="kv-item">
              <span>有效期上限</span>
              <b>{{ matchedMaterial?.max_age_days ? `${matchedMaterial.max_age_days} 天内有效` : '按具体业务方案门禁校验' }}</b>
            </div>
            <div class="kv-item">
              <span>卡槽强制校验</span>
              <b>{{ matchedMaterial?.slot_bound ? '必传卡槽（缺件阻断流转）' : '按需补充举证材料' }}</b>
            </div>
          </div>
        </div>

        <div class="panel grow-panel">
          <h2>关联方案阶段与核实岗位</h2>
          <div v-if="relatedBlueprints.length" class="bp-list">
            <router-link
              v-for="bp in relatedBlueprints"
              :key="bp.id"
              class="bp-card"
              :to="{ name: 'CognitiveSolutionDesigner', query: { ...context, blueprint: bp.id, tab: 'swimlane' } }"
            >
              <strong>{{ bp.name }}</strong>
              <span>{{ bp.stageSummary }}</span>
              <code>点击进入方案泳道核查 →</code>
            </router-link>
          </div>
          <p v-else class="muted">
            可在「方案设计 · Solution Designer」中将原件 <code>{{ assetId }}</code> 绑定至具体的 Agent 材料提取活动与人工裁决节点。
          </p>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import OntologyBadge from '../components/OntologyBadge.vue'
import { computed, onMounted, ref, shallowRef } from 'vue'
import { useRoute } from 'vue-router'
import { getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const entityType = computed(() => String(route.params.entityType ?? ''))
const assetId = computed(() => String(route.params.assetId ?? ''))

const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')

const pipelineStages = [
  {
    title: '原件入库与版式解析',
    desc: '校验文件哈希、签章页码与材料有效期，保留不可篡改原件快照。',
    icon: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M9 13h6M9 17h4',
  },
  {
    title: '五锚点候选事实抽取',
    desc: '绑定文档 ID、页码、段落摘录、抽取模型版本与置信度生成候选值。',
    icon: 'M4 5h16v14H4zM8 9h8M8 13h5M17 15l3 3',
  },
  {
    title: '底表与多源交叉对账',
    desc: '与外部征信、工商及信贷核心底表做偏差比对，自动高亮矛盾证据。',
    icon: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7',
  },
  {
    title: '人工裁决门禁落账',
    desc: '经办岗位确认或异人复核（Checker ≠ Maker）通过后，经 Action 写入正式本体。',
    icon: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10zm-3-10 2 2 4-4',
  },
]

const entity = computed(() => draft.value?.entities.find(e => e.key === entityType.value))

const matchedMaterial = computed(() => {
  const code = assetId.value.toUpperCase()
  for (const bp of draft.value?.blueprints ?? []) {
    const found = bp.compiled_materials?.find(m => m.code.toUpperCase() === code)
    if (found) return found
  }
  return undefined
})

const displayProperties = computed(() => {
  const ent = entity.value
  if (!ent) return []
  const code = assetId.value.toUpperCase()
  const supplyByProp = new Map<string, string>()
  for (const bp of draft.value?.blueprints ?? []) {
    for (const s of bp.supply_items ?? []) {
      if (s.entity === ent.key && s.property) {
        if (s.doc_material_code?.toUpperCase() === code || s.material_code?.toUpperCase() === code) {
          supplyByProp.set(s.property, `原件 ${code} 抽取 (${s.adjudicator_role || '经办核实'})`)
        } else if (!supplyByProp.has(s.property) && s.dataset) {
          supplyByProp.set(s.property, `${s.dataset}.${s.column || s.property}`)
        }
      }
    }
  }
  return ent.properties.map(p => {
    const inDesc = Boolean(p.description?.toUpperCase().includes(code))
    const supply = supplyByProp.get(p.key)
    const directMatch = inDesc || Boolean(supply?.includes(code))
    return {
      key: p.key,
      label: p.label,
      type: p.struct_ref || p.type,
      required: p.required || ent.primary_keys.includes(p.key),
      directMatch,
      supplyNote: supply || (p.source_column ? `${ent.data_source || 'dataset'}.${p.source_column}` : inDesc ? `原件 ${code} 提取` : '草稿字段契约'),
    }
  }).sort((a, b) => Number(b.directMatch) - Number(a.directMatch))
})

const targetedProperties = computed(() => displayProperties.value.filter(p => p.directMatch))

const relatedBlueprints = computed(() => {
  const code = assetId.value.toUpperCase()
  return (draft.value?.blueprints ?? [])
    .filter(bp =>
      bp.compiled_materials?.some(m => m.code.toUpperCase() === code) ||
      bp.compiled_entities?.some(e => e.key === entityType.value),
    )
    .map(bp => ({
      id: bp.id,
      name: bp.name,
      stageSummary: `${bp.stages.length} 个业务阶段 · ${bp.compiled_materials?.length || 0} 类原件纳入供数对账`,
    }))
})

onMounted(async () => {
  loading.value = true
  try {
    draft.value = await getOntologyDraft()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '无法加载原件抽取契约'
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.file-pipeline-page {
  --bg: #f3f5f8;
  --card: #ffffff;
  --card-2: #f7f9fc;
  --ink: #18263b;
  --sub: #54667a;
  --line: #dee4eb;
  --accent: #225bda;
  --tint: color-mix(in srgb, var(--accent) 10%, var(--card));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--bg);
  color: var(--ink);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .file-pipeline-page {
  --bg: #111827;
  --card: #1b2433;
  --card-2: #151e2c;
  --ink: #e6edf6;
  --sub: #a3b2c7;
  --line: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
h1, h2, p { margin: 0; }
code { font: 12px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--sub); }

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 16px 20px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
}
.crumb { display: flex; align-items: center; gap: 7px; font-size: 12px; color: var(--sub); margin-bottom: 6px; }
.crumb a { color: var(--accent); text-decoration: none; }
.heading-row { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
h1 { font-size: 19px; font-weight: 700; }
h2 { font-size: 15px; font-weight: 670; }
.code-pill { padding: 2px 9px; border-radius: 6px; border: 1px solid var(--line); background: var(--card-2); }
.trust-pill {
  padding: 3px 10px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.28);
  color: #059669;
  font-size: 11.5px;
  font-weight: 630;
}
html[data-theme='dark'] .trust-pill { color: #34d399; }

.bar-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.btn {
  display: inline-flex;
  align-items: center;
  padding: 7px 13px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--card-2);
  color: var(--ink);
  text-decoration: none;
  font-size: 12.5px;
  font-weight: 600;
}
.btn:hover { border-color: var(--accent); color: var(--accent); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn.primary:hover { filter: brightness(0.95); color: #fff; }

.pipeline-strip {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
}
.stage-box {
  display: grid;
  gap: 6px;
  padding: 14px 16px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
}
.stage-head { display: flex; align-items: center; gap: 8px; color: var(--accent); }
.stage-head svg { width: 17px; height: 17px; fill: none; stroke: currentColor; stroke-width: 1.75; stroke-linecap: round; stroke-linejoin: round; flex: none; }
.stage-head strong { color: var(--ink); font-size: 13.5px; }
.stage-box p { font-size: 12px; color: var(--sub); line-height: 1.48; }

.state-box {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
  color: var(--sub);
}
.state-box.err { color: #b63737; }

.work-grid {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 980px) {
  .work-grid { grid-template-columns: minmax(0, 1fr) 336px; }
}
.side-col { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
.panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
}
.main-panel, .grow-panel { flex: 1; }
.panel-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.panel-head span, .note, .muted { font-size: 12px; color: var(--sub); line-height: 1.5; }

.prop-table {
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: hidden;
}
.prop-thead, .prop-trow {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(80px, 0.8fr) minmax(110px, 1fr) minmax(0, 1.2fr);
  gap: 12px;
  align-items: center;
  padding: 10px 14px;
}
.prop-thead { background: var(--card-2); font-size: 11.5px; font-weight: 640; color: var(--sub); }
.prop-trow { border-top: 1px solid var(--line); }
.prop-trow.highlighted { background: color-mix(in srgb, var(--accent) 5%, var(--card)); }
.col-name strong { display: block; font-size: 13px; }
.col-name code { display: block; font-size: 11px; }
.tag {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--card-2);
  font-size: 11.5px;
  color: var(--sub);
}
.tag.match {
  background: var(--tint);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--line));
  color: var(--accent);
  font-weight: 630;
}

.kv-list, .bp-list { display: grid; gap: 8px; }
.kv-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--card-2);
  font-size: 12px;
}
.kv-item span { color: var(--sub); }
.bp-card {
  display: grid;
  gap: 4px;
  padding: 11px 13px;
  border-radius: 9px;
  border: 1px solid var(--line);
  background: var(--card-2);
  text-decoration: none;
  color: var(--ink);
}
.bp-card:hover { border-color: var(--accent); }
.bp-card span { font-size: 12px; color: var(--sub); }
.bp-card code { color: var(--accent); font-weight: 620; }
</style>
