<template>
  <section class="prop-detail-page" aria-label="属性契约与血缘工作台">
    <header class="top-bar">
      <div class="title-block">
        <div class="crumb">
          <router-link :to="{ name: 'CognitiveOntologyProperties', query: context }">属性目录</router-link>
          <span>/</span>
          <router-link
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entityType, modelBase: draft?.base } }"
          >
            {{ entity?.label || entityType }}
          </router-link>
          <span>/</span>
          <code>{{ propertyKey }}</code>
        </div>
        <div class="heading-row">
          <OntologyBadge :kind="entityType" :size="30" />
          <h1>{{ property?.label || propertyKey }}</h1>
          <code class="api-pill">{{ entityType }}.{{ propertyKey }}</code>
          <span v-if="isPrimaryKey" class="badge pk">主键标识</span>
          <span v-else-if="property?.required" class="badge req">必填契约</span>
          <span v-else class="badge">可选字段</span>
        </div>
      </div>
      <div class="bar-actions">
        <router-link
          v-if="draft"
          class="btn primary"
          :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entityType, focusProperty: propertyKey, modelBase: draft.base } }"
        >
          在对象设计器中编辑 →
        </router-link>
        <router-link
          class="btn"
          :to="{ name: 'CognitiveEntityWorkbench', params: { entityType }, query: context }"
        >
          返回实体工作台
        </router-link>
      </div>
    </header>

    <div v-if="loading" class="state-box" role="status">正在加载属性契约与血缘定义…</div>
    <div v-else-if="error" class="state-box err" role="alert">{{ error }}</div>
    <div v-else-if="!entity || !property" class="state-box" role="status">
      <p>当前模型草稿中未找到属性 <code>{{ entityType }}.{{ propertyKey }}</code>。</p>
      <router-link class="btn" :to="{ name: 'CognitiveOntologyProperties', query: context }">返回属性目录浏览全部字段</router-link>
    </div>

    <div v-else class="detail-grid">
      <div class="main-col">
        <div class="panel">
          <h2>字段语义与物理供数契约</h2>
          <p class="desc">{{ property.description || '尚未补充该属性的业务口径说明。建议在对象设计器中记录计算口径与核实依据。' }}</p>

          <div class="meta-grid">
            <div class="meta-cell">
              <span>数据类型</span>
              <code>{{ property.struct_ref ? `${property.struct_ref}${property.type === 'struct[]' ? '[]' : ''}` : property.type }}</code>
            </div>
            <div class="meta-cell">
              <span>逻辑数据集</span>
              <code>{{ entity.data_source || '尚未绑定物理底表' }}</code>
            </div>
            <div class="meta-cell">
              <span>来源底表列</span>
              <code>{{ property.source_column || '未映射列名' }}</code>
            </div>
            <div class="meta-cell">
              <span>标准业务术语</span>
              <router-link
                v-if="property.term_ref"
                class="inline-link"
                :to="{ name: 'CognitiveGlossary', query: { ...context, tab: 'compliance' } }"
              >
                {{ property.term_ref }} ↗
              </router-link>
              <code v-else>未绑定术语</code>
            </div>
          </div>

          <div v-if="structDef" class="sub-block">
            <div class="sub-bar">
              <h3>复合结构体字段 ({{ structDef.label }})</h3>
              <span>{{ structDef.fields.length }} 个子字段</span>
            </div>
            <div class="sub-list">
              <div v-for="field in structDef.fields" :key="field.key" class="sub-row">
                <div>
                  <strong>{{ field.key }}</strong>
                  <small v-if="field.description">{{ field.description }}</small>
                </div>
                <div class="sub-tags">
                  <code>{{ field.struct_ref || field.type }}</code>
                  <span class="badge">{{ field.required ? '必填' : '可选' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="panel grow-panel">
          <h2>消费、多态映射与写回血缘</h2>
          <div class="lineage-sections">
            <div class="lineage-box">
              <div class="sub-bar">
                <strong>方案供数绑定 (Solution Designer)</strong>
                <span>{{ blueprintBindings.length }} 处</span>
              </div>
              <div v-if="blueprintBindings.length" class="chip-stack">
                <router-link
                  v-for="b in blueprintBindings"
                  :key="b.blueprintId + ':' + b.id"
                  class="lineage-item"
                  :to="{ name: 'CognitiveSolutionDesigner', query: { ...context, blueprint: b.blueprintId, tab: 'projection' } }"
                >
                  <b>{{ b.blueprintName }}</b>
                  <span>供数方式：{{ supplyLabel(b.supply_source) }} · {{ b.stage_name || b.stage_id || '全局' }}</span>
                </router-link>
              </div>
              <p v-else class="muted">尚未在业务方案蓝图中声明专项供数对账规则。</p>
            </div>

            <div class="lineage-box">
              <div class="sub-bar">
                <strong>行动写回与状态流转 (Actions)</strong>
                <span>{{ writingActions.length }} 项</span>
              </div>
              <div v-if="writingActions.length" class="chip-stack">
                <router-link
                  v-for="act in writingActions"
                  :key="act.key"
                  class="lineage-item"
                  :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } }"
                >
                  <b>{{ act.label }}</b>
                  <code>{{ act.key }} · {{ act.requires_approval ? '需人工审批门禁' : '受控直执' }}</code>
                </router-link>
              </div>
              <p v-else class="muted">暂无业务行动直接覆写此属性，字段值由数据同步或建档维护。</p>
            </div>

            <div class="lineage-box">
              <div class="sub-bar">
                <strong>多态接口与场景视图消费</strong>
                <span>{{ interfaceBindings.length + referencingUsages.length }} 处</span>
              </div>
              <div v-if="interfaceBindings.length || referencingUsages.length" class="chip-stack">
                <div v-for="ib in interfaceBindings" :key="ib.ifaceKey + ':' + ib.sharedProp" class="lineage-item">
                  <b>接口 {{ ib.ifaceLabel }}</b>
                  <code>共享属性 {{ ib.sharedProp }} → {{ propertyKey }}</code>
                </div>
                <div v-for="u in referencingUsages" :key="u.kind + ':' + u.key" class="lineage-item">
                  <b>{{ u.label }}</b>
                  <code>{{ u.kind }} · {{ u.key }}</code>
                </div>
              </div>
              <p v-else class="muted">暂无多态接口绑定或已发布的专项视图直接指定该字段。</p>
            </div>
          </div>
        </div>
      </div>

      <aside class="side-col" aria-label="同对象属性导航">
        <div class="panel full-panel">
          <div class="sub-bar">
            <h2>{{ entity.label }} 全部属性</h2>
            <span>{{ entity.properties.length }} 项</span>
          </div>
          <div class="sibling-list">
            <router-link
              v-for="p in entity.properties"
              :key="p.key"
              class="sibling-item"
              :class="{ active: p.key === propertyKey }"
              :to="{ name: 'CognitivePropertyDetail', params: { entityType, propertyKey: p.key }, query: context }"
            >
              <div class="sib-main">
                <strong>{{ p.label }}</strong>
                <code>{{ p.key }}</code>
              </div>
              <div class="sib-right">
                <code>{{ p.struct_ref || p.type }}</code>
                <span v-if="entity.primary_keys.includes(p.key)" class="dot-pk">PK</span>
              </div>
            </router-link>
          </div>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import OntologyBadge from '../components/OntologyBadge.vue'
import { computed, inject, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey)

const entityType = computed(() => String(route.params.entityType ?? ''))
const propertyKey = computed(() => String(route.params.propertyKey ?? ''))

const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')

const entity = computed(() => draft.value?.entities.find(e => e.key === entityType.value))
const property = computed(() => entity.value?.properties.find(p => p.key === propertyKey.value))
const isPrimaryKey = computed(() => Boolean(entity.value?.primary_keys.includes(propertyKey.value)))
const structDef = computed(() =>
  property.value?.struct_ref ? draft.value?.structs.find(s => s.key === property.value?.struct_ref) : undefined,
)

const interfaceBindings = computed(() => {
  const list: Array<{ ifaceKey: string; ifaceLabel: string; sharedProp: string }> = []
  for (const impl of entity.value?.implements ?? []) {
    for (const [sharedProp, targetProp] of Object.entries(impl.property_bindings ?? {})) {
      if (targetProp === propertyKey.value) {
        list.push({ ifaceKey: impl.key, ifaceLabel: impl.label, sharedProp })
      }
    }
  }
  return list
})

const referencingUsages = computed(() =>
  (entity.value?.usages ?? []).filter(u =>
    u.fields?.some(f => f === propertyKey.value || f.startsWith(propertyKey.value + '.')),
  ),
)

const writingActions = computed(() =>
  (draft.value?.actions ?? []).filter(a => {
    if (a.target_entity !== entityType.value) return false
    const touchesEffect = a.effects.some(ef => ef.target === propertyKey.value || ef.target.endsWith('.' + propertyKey.value))
    const touchesState = a.state_transitions.some(st => st.property === propertyKey.value)
    return touchesEffect || touchesState
  }),
)

const blueprintBindings = computed(() =>
  (draft.value?.blueprints ?? []).flatMap(bp =>
    (bp.supply_items ?? [])
      .filter(s => s.entity === entityType.value && s.property === propertyKey.value)
      .map(s => ({ ...s, blueprintId: bp.id, blueprintName: bp.name })),
  ),
)

function supplyLabel(src?: string): string {
  const map: Record<string, string> = {
    table: '物理底表直连',
    doc: '原件抽取 + 人工核实',
    action: '业务行动落账',
    input: '作业表单录入',
  }
  return (src && map[src]) || '待绑定供数源'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const doc = await getOntologyDraft()
    draft.value = doc
    syncOntologyDraftCounts(doc, counts, resourceCounts)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '无法加载属性契约定义'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => [entityType.value, propertyKey.value], () => {
  if (!draft.value) void load()
})
</script>

<style scoped>
.prop-detail-page {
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
html[data-theme='dark'] .prop-detail-page {
  --bg: #111827;
  --card: #1b2433;
  --card-2: #151e2c;
  --ink: #e6edf6;
  --sub: #a3b2c7;
  --line: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
h1, h2, h3, p { margin: 0; }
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
.crumb a:hover { text-decoration: underline; }
.heading-row { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
h1 { font-size: 19px; font-weight: 700; }
h2 { font-size: 15px; font-weight: 670; }
h3 { font-size: 13.5px; font-weight: 650; }
.api-pill { padding: 2px 8px; border-radius: 6px; border: 1px solid var(--line); background: var(--card-2); }
.badge {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--card-2);
  color: var(--sub);
  font-size: 11.5px;
  font-weight: 620;
}
.badge.pk { background: var(--tint); color: var(--accent); border-color: color-mix(in srgb, var(--accent) 28%, var(--line)); }
.badge.req { background: rgba(154, 52, 18, 0.12); color: #9a3412; border-color: rgba(154, 52, 18, 0.25); }
html[data-theme='dark'] .badge.req { background: rgba(249, 115, 22, 0.2); color: #fdba74; }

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

.state-box {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 32px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
  color: var(--sub);
}
.state-box.err { color: #b63737; }

.detail-grid {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 980px) {
  .detail-grid { grid-template-columns: minmax(0, 1fr) 330px; }
}
.main-col, .side-col { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
.panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 12px;
}
.grow-panel, .full-panel { flex: 1; }
.desc, .muted { color: var(--sub); font-size: 12.5px; line-height: 1.55; }

.meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 10px;
}
.meta-cell {
  display: grid;
  gap: 4px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--card-2);
}
.meta-cell span { font-size: 11.5px; color: var(--sub); }
.meta-cell code { color: var(--ink); font-weight: 620; }
.inline-link { color: var(--accent); text-decoration: none; font-weight: 620; font-size: 12.5px; }

.sub-block, .lineage-sections { display: grid; gap: 10px; }
.sub-bar { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.sub-bar span { font-size: 11.5px; color: var(--sub); }
.sub-list, .chip-stack { display: grid; gap: 7px; }
.sub-row, .lineage-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--card-2);
  text-decoration: none;
  color: var(--ink);
}
a.lineage-item:hover { border-color: var(--accent); }
.sub-row small { display: block; color: var(--sub); font-size: 11.5px; }
.sub-tags { display: inline-flex; align-items: center; gap: 6px; }
.lineage-box {
  display: grid;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--card-2);
}
.lineage-box .lineage-item { background: var(--card); }

.sibling-list { display: grid; gap: 6px; overflow-y: auto; max-height: 640px; }
.sibling-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--card-2);
  text-decoration: none;
  color: var(--ink);
}
.sibling-item:hover { border-color: var(--accent); }
.sibling-item.active {
  background: var(--tint);
  border-color: var(--accent);
}
.sib-main strong { display: block; font-size: 12.5px; font-weight: 630; }
.sib-main code { display: block; font-size: 11px; }
.sib-right { display: inline-flex; align-items: center; gap: 5px; }
.dot-pk {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--tint);
  color: var(--accent);
  font-size: 10.5px;
  font-weight: 700;
}
</style>
