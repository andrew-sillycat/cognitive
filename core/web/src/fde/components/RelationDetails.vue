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
          <template v-for="(side, i) in sides" :key="side">
            <div v-if="i" class="connector">
              <b>{{ cardinalityLabel(relation.cardinality) }}</b>
              <svg aria-hidden="true" viewBox="0 0 100 12">
                <path d="M0 6h99"/>
                <path v-if="relation.direction === 'directed' || relation.direction === 'bidirectional'" d="M92 1l7 5-7 5"/>
                <path v-if="relation.direction === 'bidirectional'" d="M8 1l-7 5 7 5"/>
              </svg>
            </div>
            <div class="endpoint">
              <small>{{ i ? '终点' : '起点' }}{{ endpointKeys(relation, side).length > 1 ? ' · 联合类型' : '' }}</small>
              <button v-for="key in endpointKeys(relation, side)" :key="key" :disabled="!entities.has(key)" @click="emit('entity', key)">
                <OntologyBadge :kind="key" :size="22" />
                <strong>{{ label(key) }}</strong><code v-if="label(key) !== key">{{ key }}</code>
              </button>
            </div>
          </template>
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
const label = (k: string) => entities.value.get(k) ?? k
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
  grid-template-columns: minmax(0,1fr) minmax(72px,18%) minmax(0,1fr);
  align-items: center;
  gap: 12px;
  margin: 14px 0;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: radial-gradient(circle at 1px 1px, var(--line) 0.65px, transparent 1px) 0 0 / 15px 15px;
}
.endpoint { display: grid; gap: 6px; align-self: stretch; padding: 12px 14px; border: 1px solid var(--line); background: var(--panel); border-radius: 7px; }
.endpoint button, .property span:first-child, .hop-end { display: flex; gap: 4px 8px; flex-wrap: wrap; align-items: center; }
strong { font-size: 15px; }
.connector { color: var(--blue); text-align: center; }
.connector svg { display: block; stroke: currentColor; fill: none; width: 100%; margin-top: 4px; }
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
