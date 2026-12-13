<template>
  <div class="relation-details">
    <nav aria-label="关系详情">
      <button v-for="(name, key) in tabs" :key="key" :aria-current="tab === key ? 'page' : undefined"
        @click="tab = key">{{ name }}</button>
      <button class="governance" :aria-current="tab === 'governance' ? 'page' : undefined"
        @click="tab = 'governance'">证据与核验</button>
    </nav>
    <template v-if="tab === 'overview'">
      <section aria-label="方向与数量关系">
        <header><h3>方向与数量关系</h3><span>{{ directionLabel(relation.direction) }}</span></header>
        <div class="diagram">
          <div class="endpoint">
            <small>起点{{ endpointKeys(relation, 'source').length > 1 ? ' · 联合类型' : '' }}</small>
            <button v-for="key in endpointKeys(relation, 'source')" :key="key" :disabled="!entities.has(key)" @click="emit('entity', key)">
              <OntologyBadge :kind="key" :size="24" />
              <span class="ep-copy">
                <span class="ep-title"><strong>{{ label(key) }}</strong><code v-if="label(key) !== key">{{ key }}</code></span>
                <small v-if="entityKeys(key)" class="ep-pk">主键 <code>{{ entityKeys(key) }}</code><template v-if="entityDataSource(key)"> · 表 <code>{{ entityDataSource(key) }}</code></template></small>
              </span>
            </button>
          </div>

          <div class="bridge-stage">
            <div class="connector">
              <b>{{ cardinalityLabel(relation.cardinality) }}</b>
              <svg aria-hidden="true" viewBox="0 0 320 14">
                <path d="M1 7h318"/>
                <path v-if="relation.direction === 'directed' || relation.direction === 'bidirectional'" d="M311 2l8 5-8 5"/>
                <path v-if="relation.direction === 'bidirectional'" d="M9 2l-8 5 8 5"/>
              </svg>
            </div>

            <div class="datasource-node" :class="[carrierKind, { unbound: source === 'unconfigured' }]" aria-label="中间数据源与映射载体">
              <div class="ds-head">
                <span class="ds-badge">
                  <OntologyBadge v-if="mapping?.mode === 'backing_object' && mapping.bridge_entity" :kind="mapping.bridge_entity" :size="18" />
                  <svg v-else class="ds-icon" aria-hidden="true" viewBox="0 0 20 20">
                    <ellipse cx="10" cy="4.5" rx="6.5" ry="2.5" />
                    <path d="M3.5 4.5v5.5c0 1.4 2.9 2.5 6.5 2.5s6.5-1.1 6.5-2.5V4.5M3.5 10v5.5c0 1.4 2.9 2.5 6.5 2.5s6.5-1.1 6.5-2.5V10" />
                  </svg>
                  <span>{{ carrierTitle }}</span>
                </span>
                <span v-if="checkBadge" class="ds-status" :class="checkBadge.tone">{{ checkBadge.text }}</span>
              </div>

              <!-- Join Table Backing Datasource -->
              <template v-if="mapping?.mode === 'join_table'">
                <div class="ds-main">
                  <span class="ds-caption">数据集 / 中间表</span>
                  <code class="ds-name">{{ mapping.dataset || '未命名关联表' }}</code>
                </div>
                <div class="ds-cols">
                  <div class="ds-col">
                    <small>← 起点外键列</small>
                    <code>{{ mapping.source_field || '—' }}</code>
                    <span v-if="pkSummary('source')" class="pk-ref">映射 {{ pkSummary('source') }}</span>
                  </div>
                  <div class="ds-col right">
                    <small>终点外键列 →</small>
                    <code>{{ mapping.target_field || '—' }}</code>
                    <span v-if="pkSummary('target')" class="pk-ref">映射 {{ pkSummary('target') }}</span>
                  </div>
                </div>
              </template>

              <!-- Backing Bridge Object -->
              <template v-else-if="mapping?.mode === 'backing_object'">
                <div class="ds-main">
                  <span class="ds-caption">桥接业务对象</span>
                  <button type="button" class="ds-entity-link" :disabled="!entities.has(mapping.bridge_entity || '')" @click="emit('entity', mapping.bridge_entity!)">
                    <strong>{{ label(mapping.bridge_entity || '') }}</strong>
                    <code>{{ mapping.bridge_entity }}</code>
                  </button>
                </div>
                <div class="ds-cols">
                  <div class="ds-col">
                    <small>← 起点关系 (N:1)</small>
                    <code>{{ mapping.source_link || '—' }}</code>
                  </div>
                  <div class="ds-col right">
                    <small>终点关系 (N:1) →</small>
                    <code>{{ mapping.target_link || '—' }}</code>
                  </div>
                </div>
              </template>

              <!-- Foreign Key Direct Mapping -->
              <template v-else-if="mapping?.mode === 'foreign_key'">
                <div class="ds-main" v-if="fkCarrierSource">
                  <span class="ds-caption">承载数据表</span>
                  <code class="ds-name">{{ fkCarrierSource }}</code>
                </div>
                <div class="ds-cols">
                  <div class="ds-col">
                    <small>← 起点关联列</small>
                    <code>{{ relation.source }}.{{ mapping.source_field || '—' }}</code>
                  </div>
                  <div class="ds-col right">
                    <small>终点关联列 →</small>
                    <code>{{ relation.target }}.{{ mapping.target_field || '—' }}</code>
                  </div>
                </div>
              </template>

              <!-- Derived / API / Manual / Unconfigured -->
              <template v-else>
                <div class="ds-cols">
                  <div class="ds-col">
                    <small>← 起点标识键</small>
                    <code>{{ pkSummary('source') || '起点主键' }}</code>
                  </div>
                  <div class="ds-col right">
                    <small>终点标识键 →</small>
                    <code>{{ pkSummary('target') || '终点主键' }}</code>
                  </div>
                </div>
                <p class="ds-hint">
                  {{ source !== 'unconfigured' ? sourceHelp[source] : (relation.cardinality === 'M:N' ? '多对多关系需绑定含双端主键列的中间关联表或桥接对象。' : '尚未绑定外键列或关联数据集。') }}
                </p>
              </template>

              <div v-if="relation.relation_properties?.length" class="ds-props">
                <small>表内载荷属性 ({{ relation.relation_properties.length }})</small>
                <div class="ds-prop-chips">
                  <code v-for="rp in relation.relation_properties.slice(0, 4)" :key="rp.name" class="ds-prop-chip">
                    {{ rp.name }}<em v-if="relation.identity_props?.includes(rp.name)">*</em>
                  </code>
                  <span v-if="relation.relation_properties.length > 4" class="ds-more">+{{ relation.relation_properties.length - 4 }}</span>
                </div>
              </div>

              <div class="ds-foot">
                <small v-if="sampleSummary" class="ds-sample">{{ sampleSummary }}</small>
                <button
                  type="button"
                  class="ds-jump"
                  @click="source === 'unconfigured' && canChoose ? emit('choose-method') : (tab = 'sources')"
                >
                  {{ source === 'unconfigured' && canChoose ? '绑定中间数据源 ↗' : '数据源与列映射 ↗' }}
                </button>
              </div>
            </div>
          </div>

          <div class="endpoint">
            <small>终点{{ endpointKeys(relation, 'target').length > 1 ? ' · 联合类型' : '' }}</small>
            <button v-for="key in endpointKeys(relation, 'target')" :key="key" :disabled="!entities.has(key)" @click="emit('entity', key)">
              <OntologyBadge :kind="key" :size="24" />
              <span class="ep-copy">
                <span class="ep-title"><strong>{{ label(key) }}</strong><code v-if="label(key) !== key">{{ key }}</code></span>
                <small v-if="entityKeys(key)" class="ep-pk">主键 <code>{{ entityKeys(key) }}</code><template v-if="entityDataSource(key)"> · 表 <code>{{ entityDataSource(key) }}</code></template></small>
              </span>
            </button>
          </div>
        </div>
        <div class="directions">
          <div v-for="rev in [false,true]" :key="String(rev)">
            <small>{{ rev ? '反向' : '正向' }} · {{ rev ? right : left }} → {{ rev ? left : right }}</small>
            <strong>{{ directedName(relation, rev) }}</strong>
            <code>API　{{ (rev ? relation.reverse_api : relation.forward_api) || '—' }}</code>
          </div>
        </div>
        <p v-if="explanation">{{ explanation }}</p>
        <p v-else-if="!relation.cardinality">模型未填写两端可关联的对象数量，无法仅凭对象类型推断。</p>
        <details v-if="relation.description" class="description"><summary>业务说明</summary><p>{{ relation.description }}</p></details>
      </section>
      <section class="how">
        <RelationMethodDiagram v-if="method" :method="method" />
        <div>
          <h3>关联方式　{{ method ? methods[method] : source !== 'unconfigured' ? sources[source] : '—' }}</h3>
          <p v-if="method || source !== 'unconfigured'">{{ sourceHelp[source] }}</p>
          <p v-else-if="canChoose">通过外键、关联表或中间对象连接两端。</p>
          <p v-else-if="draft.can_write && relation.can_bind_source">可为联合类型绑定含两端对象 ID 的关联表。</p>
          <p v-else>模型未声明关联资源。</p>
        </div>
        <button v-if="canChoose && !method" @click="emit('choose-method')">选择关联方式 →</button>
        <button v-else @click="tab = 'sources'">查看数据来源 →</button>
      </section>
      <section v-if="draft.relation_design">
        <header><h3>关系属性 <small>{{ relation.relation_properties?.length || 0 }}</small></h3><span v-if="relation.timeline">记录时间线</span></header>
        <p v-if="relation.identity_props?.length">同一对对象之间，按 <code>{{ relation.identity_props.join(' + ') }}</code> 区分不同记录。</p>
        <div v-for="prop in properties.items" :key="prop.name" class="property">
          <span><code>{{ prop.name }}</code><small v-if="prop.description">{{ prop.description }}</small></span>
          <code>{{ prop.struct_ref ? prop.struct_ref + (prop.type === 'struct[]' ? '[]' : '') : prop.type }}{{ prop.enum?.length ? ' · ' + prop.enum.join(' / ') : '' }}</code>
          <span>{{ prop.required ? '必填' : '可选' }}{{ relation.identity_props?.includes(prop.name) ? ' · 身份' : '' }}</span>
        </div>
        <ListPagination v-bind="properties.controls" label="关系属性分页" />
      </section>
    </template>
    <section v-else-if="tab === 'permissions'">
      <h3>当前访问权限</h3>
      <p>共享草稿　{{ draft.can_write ? '可修改' : '只读' }}</p>
      <p v-if="relation.readonly">{{ readOnlyReason }}，结构须在完整模型包中编辑。</p>
      <p v-else-if="relation.structure_lock">{{ relation.structure_lock }}。结构已锁定，不能删除此关系。</p>
      <p v-else-if="draft.can_write">可以编辑关系定义。</p>
      <p v-if="draft.can_write && relation.can_bind_source">允许单独绑定关联表。</p>
      <p>这里只显示当前用户在本体草稿中的权限。数据集访问权限由数据目录校验。</p>
    </section>
    <section v-else-if="tab === 'sources'">
      <header><h3>数据来源</h3><span v-if="source !== 'unconfigured'">{{ sources[source] }}</span></header>
      <p v-if="mapping?.mode === 'join_table'">关联数据集 <code>{{ mapping.dataset }}</code>　起点列 <code>{{ mapping.source_field }}</code>　终点列 <code>{{ mapping.target_field }}</code></p>
      <p v-else-if="mapping?.mode === 'foreign_key'"><code>{{ relation.source }}.{{ mapping.source_field }}</code> = <code>{{ relation.target }}.{{ mapping.target_field }}</code></p>
      <p v-else-if="mapping?.mode === 'backing_object'">
        <button @click="emit('entity', mapping.bridge_entity!)">{{ label(mapping.bridge_entity || '') }}</button>
        <template v-for="key in [mapping.source_link, mapping.target_link]" :key="key">
          <button v-if="key && legs.has(key)" class="leg" @click="emit('relation', legs.get(key)!)">{{ legs.get(key)?.label }} · {{ key }}</button>
          <code v-else>{{ key }}</code>
        </template>
      </p>
      <p v-else-if="source === 'unconfigured' && canChoose"><button @click="emit('choose-method')">选择关联方式 →</button></p>
      <p v-else-if="source !== 'unconfigured'">{{ sourceHelp[source] }}</p>
      <p v-else-if="!relation.source_check">当前模型未声明数据来源。</p>
      <RelationSourceBinding v-if="relation.source_check" :key="relation.key + ':' + draft.revision" :draft="draft"
        :relation="relation" @saved="emit('saved', $event)" />
    </section>
    <RelationGovernance v-else-if="tab === 'governance'" :key="relation.key + ':' + draft.revision" :draft="draft"
      :relation="relation" @saved="emit('saved', $event)" />
    <template v-else>
      <section v-if="draft.relation_design">
        <header><h3>业务逻辑引用 <small>{{ relation.usages?.length || 0 }}</small></h3></header>
        <p v-if="!usages.items.length">当前模型没有声明直接引用此关系的业务逻辑。</p>
        <RouterLink v-for="u in usages.items" :key="u.key + u.role"
          :to="{name: 'CognitiveBusinessMap', query: {...workspaceQuery(route.query), page: 'logic', logic_id: u.key}}">
          {{ useLabel(u.role) }}　{{ u.label || u.key }} <code>{{ u.key }}</code>
        </RouterLink>
        <ListPagination v-bind="usages.controls" label="业务逻辑引用分页" />
      </section>
      <section>
        <header><h3>路径预览</h3>
          <div class="toggle">
            <button v-for="rev in [false,true]" :key="String(rev)" :aria-pressed="reverse === rev" @click="reverse = rev">{{ rev ? '反向' : '正向' }}</button>
          </div>
        </header>
        <p>按端点类型查找可继续访问的关系。路径只表示类型可以衔接，具体结论仍需实例和规则验证。</p>
        <div class="route">{{ start }} <b>{{ pathSymbol }} {{ directedName(relation, reverse) }} {{ pathSymbol }}</b> {{ end }}</div>
        <button v-for="(hop,i) in paths.items" :key="i" class="hop" :disabled="hop.link === relation" @click="emit('relation', hop.link)">
          <span class="hop-end"><OntologyBadge v-if="hop.via[0]" :kind="hop.via[0]" :size="18" />{{ hop.via.map(label).join(' / ') }}</span>
          <span>{{ hop.link.direction === 'directed' && hop.reverse ? '←' : directionSymbol(hop.link.direction) }} {{ directedName(hop.link, hop.reverse) }}<small>{{ hop.reverse ? '反向' : '正向' }} · {{ hop.link.key }}</small></span>
          <span class="hop-end"><OntologyBadge v-if="hop.to[0]" :kind="hop.to[0]" :size="18" />{{ hop.to.map(label).join(' / ') }}</span>
        </button>
        <p v-if="!paths.items.length">该方向暂无其他可衔接的关系。</p>
        <ListPagination v-bind="paths.controls" label="路径预览分页" />
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { DesignRelation, OntologyDraft } from '../api/ontologyDesign.api'
import { cardinalityDescription, cardinalityLabel, directedName, directionLabel, directionSymbol, endpointKeys, methods, nextHops, linkMethod, relationSource, sources, sourceHelp } from '../composables/relationDesign'
import OntologyBadge from './OntologyBadge.vue'
import RelationGovernance from './RelationGovernance.vue'
import RelationMethodDiagram from './RelationMethodDiagram.vue'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import RelationSourceBinding from './RelationSourceBinding.vue'

const props = defineProps<{ draft: OntologyDraft; relation: DesignRelation }>()
const emit = defineEmits<{'choose-method': []; entity: [key: string]; relation: [r: DesignRelation]; saved: [doc: OntologyDraft]}>()
const tabs = { overview: '概览', permissions: '权限', sources: '数据来源', usage: '使用情况' }
const tab = ref<keyof typeof tabs | 'governance'>('overview')
const legs = computed(() => new Map(props.draft.relations.map(r => [r.key, r])))
const route = useRoute()
const entities = computed(() => new Map(props.draft.entities.map(e => [e.key, e.label])))
const entityDefs = computed(() => new Map(props.draft.entities.map(e => [e.key, e])))
const label = (k: string) => entities.value.get(k) ?? k
const entityKeys = (k: string) => entityDefs.value.get(k)?.primary_keys.join(' + ') || ''
const entityDataSource = (k: string) => entityDefs.value.get(k)?.data_source || ''
const pkSummary = (side: 'source' | 'target') => {
  const pks = [...new Set(endpointKeys(props.relation, side).map(entityKeys).filter(Boolean))]
  return pks.join(' / ')
}
const sides = ['source', 'target'] as const
const canChoose = computed(() => props.draft.relation_design && props.draft.can_write && !props.relation.readonly &&
  !props.relation.structure_lock && !props.relation.usages?.length && props.relation.discovery !== 'explicit_human_only' &&
  relationSource(props.relation) !== 'derived')
const method = computed(() => linkMethod(props.relation))
const source = computed(() => relationSource(props.relation))
const readOnlyReason = computed(() => {
  const r = props.relation
  if (sides.some(side => endpointKeys(r, side).length > 1)) return '此关系使用联合类型'
  if (props.draft.relations.filter(other => other.key === r.key).length > 1) return '当前模型存在重复的关系标识'
  return '此关系使用接口或当前编辑器不支持的端点'
})
const explanation = computed(() => {
  const r = props.relation
  const single = sides.every(side => endpointKeys(r, side).length === 1)
  return cardinalityDescription(r.cardinality, single ? label(r.source) : '起点对象', single ? label(r.target) : '终点对象')
})
const mapping = computed(() => props.relation.mapping)
const carrierKind = computed(() => mapping.value?.mode || source.value)
const carrierTitle = computed(() => {
  switch (mapping.value?.mode) {
    case 'join_table': return '中间关联表 · Join Table'
    case 'backing_object': return '中间桥接对象 · Backing Object'
    case 'foreign_key': return '外键直连映射 · Foreign Key'
    default:
      return source.value !== 'unconfigured' ? `关系供给载体 · ${sources[source.value]}` : '中间数据源 · 待绑定'
  }
})
const fkCarrierSource = computed(() => {
  if (mapping.value?.mode !== 'foreign_key') return ''
  return entityDataSource(props.relation.source) || entityDataSource(props.relation.target)
})
const checkBadge = computed<{ text: string; tone: string } | undefined>(() => {
  const st = props.relation.source_check?.status
  if (st === 'checked') return { text: '✓ 已核验', tone: 'ok' }
  if (st === 'empty') return { text: '空表就绪', tone: 'neutral' }
  if (st === 'warning') return { text: '待复核', tone: 'warn' }
  if (st === 'blocked' && mapping.value?.mode) return { text: '映射待修正', tone: 'warn' }
  return undefined
})
const sampleSummary = computed(() => {
  const detail = props.relation.source_check?.detail || ''
  if (props.relation.source_check?.status === 'checked') {
    const m = detail.match(/来源共\s*\d+\s*行/)
    return m ? `${m[0]} · 列映射已通过` : '列映射及样本已校验'
  }
  if (props.relation.source_check?.status === 'empty') return '表结构有效（当前 0 行样本）'
  return ''
})
const useLabel = (role: string) => role === 'reads' ? '读取' : role === 'writes' ? '写入' : '规则引用'
const reverse = ref(false)
const pathSymbol = computed(() => directionSymbol(props.relation.direction))
watch(() => props.relation, () => { reverse.value = false })
const left = computed(() => endpointKeys(props.relation, 'source').map(label).join(' / '))
const right = computed(() => endpointKeys(props.relation, 'target').map(label).join(' / '))
const start = computed(() => reverse.value ? right.value : left.value)
const end = computed(() => reverse.value ? left.value : right.value)
const properties = useLocalList(() => props.relation.relation_properties ?? [], () => props.relation)
const usages = useLocalList(() => props.relation.usages ?? [], () => props.relation)
const paths = useLocalList(() => nextHops(props.relation, reverse.value, props.draft.relations), () => [props.relation, reverse.value])
</script>

<style scoped>
.relation-details { font-size: 13px; overflow-wrap: anywhere; }
section { padding: 18px 24px; }
section + section { border-top: 1px solid var(--line); }
header, .directions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 22px; }
h3, p { margin: 0; }
h3 { font-size: 15px; }
code, p, small, header span { color: var(--muted); }
code { font: 12px/1.6 ui-monospace, monospace; }
p, a { display:block; margin-top: 8px; }
button, a { font: inherit; color: var(--blue); border: 0; background: transparent; cursor: pointer; padding: 0; text-align: left; }
button:disabled { cursor: default; color: var(--ink); }
button:hover:not(:disabled), a:hover { text-decoration: underline; }
button:focus-visible { outline: 2px solid var(--blue); }
.description { margin-top: 12px; color: var(--muted); }
summary { cursor: pointer; }
nav { display: flex; gap: 4px 22px; flex-wrap: wrap; padding: 0 24px; border-bottom: 1px solid var(--line); }
nav button { padding: 12px 0; border-bottom: 2px solid transparent; color: var(--muted); }
nav [aria-current] { color: var(--blue); border-color: currentColor; font-weight: 600; }
.governance, .how button { margin-left: auto; }
.how { display: flex; gap: 12px 22px; flex-wrap: wrap; align-items: center; }
.how svg { color: var(--muted); }
.leg { margin-inline-start: 18px; }
.directions > div { display: grid; gap: 5px; flex: 1 1 220px; padding: 6px 0; }
@container (max-width: 539px) {
  nav { gap: 0 14px; padding: 0 14px; font-size: 12px; }
  .governance { margin-left: 0; }
}
.diagram {
  display: grid;
  grid-template-columns: minmax(175px, 0.92fr) minmax(245px, 1.35fr) minmax(175px, 0.92fr);
  align-items: stretch;
  gap: 12px;
  margin: 14px 0;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: radial-gradient(circle at 1px 1px, var(--line) 0.7px, transparent 1px) 0 0 / 15px 15px;
}
.endpoint {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  background: var(--panel);
  border-radius: 8px;
  min-width: 0;
}
.endpoint button {
  display: flex;
  gap: 9px;
  align-items: flex-start;
  padding: 7px 9px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--paper-2, rgba(148, 163, 184, 0.07));
  width: 100%;
  min-width: 0;
  text-decoration: none;
}
.endpoint button:hover:not(:disabled) {
  border-color: var(--blue);
  text-decoration: none;
}
.ep-copy { display: grid; gap: 2px; min-width: 0; }
.ep-title { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 7px; }
.ep-pk { font-size: 11px; color: var(--muted); }
.ep-pk code { font-size: 11px; color: var(--ink); }
.property span:first-child, .hop-end { display: flex; gap: 4px 8px; flex-wrap: wrap; align-items: center; }
strong { font-size: 14px; }
.bridge-stage {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  min-width: 0;
}
.connector { color: var(--blue); text-align: center; font-size: 12.5px; }
.connector svg { display: block; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; fill: none; width: 100%; height: auto; margin-top: 3px; }
.datasource-node {
  display: grid;
  gap: 8px;
  padding: 11px 13px;
  border: 1px solid color-mix(in srgb, var(--blue) 34%, var(--line));
  border-top: 3px solid var(--blue);
  border-radius: 8px;
  background: var(--panel);
  box-shadow: 0 4px 14px rgba(15, 23, 42, 0.05);
  min-width: 0;
}
.datasource-node.unbound {
  border-style: dashed;
  border-top-width: 2px;
  border-color: var(--line);
  box-shadow: none;
}
.ds-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.ds-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  font-weight: 650;
  color: var(--ink);
}
.ds-icon {
  width: 15px;
  height: 15px;
  fill: none;
  stroke: var(--blue);
  stroke-width: 1.6;
  flex: none;
}
.ds-status {
  padding: 1px 7px;
  border-radius: 99px;
  font-size: 11px;
  font-weight: 600;
  border: 1px solid var(--line);
}
.ds-status.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.3);
}
.ds-status.warn {
  color: #b45309;
  background: rgba(245, 158, 11, 0.12);
  border-color: rgba(245, 158, 11, 0.32);
}
.ds-status.neutral {
  color: var(--muted);
  background: var(--paper-2, rgba(148, 163, 184, 0.1));
}
.ds-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding: 5px 8px;
  border-radius: 6px;
  background: var(--accent-soft, rgba(34, 91, 218, 0.08));
}
.ds-caption { font-size: 11px; color: var(--muted); }
.ds-name {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--blue);
}
.ds-entity-link {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
}
.ds-entity-link strong { font-size: 13px; }
.ds-cols {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}
.ds-col {
  display: grid;
  gap: 2px;
  padding: 6px 8px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--paper-2, rgba(148, 163, 184, 0.06));
  min-width: 0;
}
.ds-col.right { text-align: right; }
.ds-col small { font-size: 10.5px; }
.ds-col code { color: var(--ink); font-weight: 600; font-size: 11.5px; }
.pk-ref { font-size: 10.5px; color: var(--muted); }
.ds-hint { margin-top: 0; font-size: 11.5px; line-height: 1.45; }
.ds-props {
  display: grid;
  gap: 4px;
  padding-top: 6px;
  border-top: 1px dashed var(--line);
}
.ds-props small { font-size: 11px; }
.ds-prop-chips { display: flex; flex-wrap: wrap; gap: 4px; }
.ds-prop-chip {
  padding: 1px 6px;
  border-radius: 4px;
  border: 1px solid var(--line);
  background: var(--paper-2, rgba(148, 163, 184, 0.08));
  color: var(--ink);
  font-size: 11px;
}
.ds-prop-chip em { font-style: normal; color: var(--blue); margin-left: 2px; }
.ds-more { font-size: 11px; color: var(--muted); align-self: center; }
.ds-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding-top: 4px;
}
.ds-sample { font-size: 11px; color: #059669; }
.ds-jump { margin-left: auto; font-size: 12px; font-weight: 560; }
@container (max-width: 760px) {
  .diagram {
    grid-template-columns: minmax(0, 1fr);
    padding: 12px;
  }
  .ds-col.right { text-align: left; }
}
.property, .hop { display: grid; grid-template-columns: 1.25fr 1fr .7fr; gap: 8px; align-items: center; padding: 10px 0; border-bottom: 1px solid var(--line); }
.property span:last-child { text-align: right; }
.hop { width: 100%; grid-template-columns: 1fr 1.3fr 1fr; color: var(--ink); }
.hop span:nth-child(2) { color: var(--blue); }
.hop small { display: block; }
.toggle { margin-left: auto; display: flex; border: 1px solid var(--line); border-radius: 6px; overflow: hidden; }
.toggle button { padding: 4px 12px; color: var(--muted); }
.toggle [aria-pressed=true], .route { background: var(--accent-soft); color: var(--blue); }
.route { margin-top: 12px; padding: 12px; border-radius: 6px; }
@container (max-width: 539px) {
  section { padding: 14px; }
  .endpoint { padding: 8px; }
  .diagram { gap: 6px; }
}
</style>
