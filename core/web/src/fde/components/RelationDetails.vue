<template>
  <div class="relation-details">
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
              <strong>{{ label(key) }}</strong><code v-if="label(key) !== key">{{ key }}</code>
            </button>
          </div>
        </template>
      </div>
      <div class="directions">
        <span>正向　{{ directedName(relation, false) }} <code>{{ relation.forward_api }}</code></span>
        <span>反向　{{ directedName(relation, true) }} <code>{{ relation.reverse_api }}</code></span>
      </div>
      <p v-if="explanation">{{ explanation }}</p>
      <p v-else-if="!relation.cardinality">模型未填写两端可关联的对象数量，无法仅凭对象类型推断。</p>
      <p v-if="relation.readonly">{{ readOnlyReason }}，结构须在完整模型包中编辑。</p>
      <p v-else-if="relation.structure_lock">{{ relation.structure_lock }}。结构已锁定，不能删除此关系。</p>
    </section>
    <section v-if="draft.relation_design">
      <header><h3>关系建模与来源</h3></header>
      <RelationSourceBinding v-if="relation.source_check" ref="binding" :key="relation.key + ':' + draft.revision" :draft="draft"
        :relation="relation" @saved="emit('saved', $event)" />
      <dl class="axes">
        <div><dt>关系建模</dt><dd>{{ models[model] }}</dd><dd class="help">{{ modelHelp[model] }}</dd></div>
        <div><dt>数据来源</dt><dd>{{ sources[source] }}</dd><dd class="help">{{ sourceHelp[source] }}</dd></div>
        <div><dt>确认机制</dt><dd>{{ confirmations[confirmation] }}</dd><dd class="help">{{ confirmationHelp[confirmation] }}</dd></div>
      </dl>
      <p v-if="mapping?.mode === 'join_table'">关联数据集 <code>{{ mapping.dataset }}</code>　起点 ID 列 <code>{{ mapping.source_field }}</code>　终点 ID 列 <code>{{ mapping.target_field }}</code></p>
      <p v-else-if="mapping?.mode === 'foreign_key'"><code>{{ relation.source }}.{{ mapping.source_field }}</code> = <code>{{ relation.target }}.{{ mapping.target_field }}</code></p>
      <p v-else-if="mapping?.mode === 'backing_object'">中间对象　{{ label(mapping.bridge_entity || '') }}　<code>{{ mapping.source_link }}</code> 与 <code>{{ mapping.target_link }}</code></p>
      <p v-if="relation.derivation">推导方式　<code>{{ relation.derivation }}</code></p>
      <p v-if="mapping && mapping.mode !== 'direct'">此处展示模型定义。保存草稿不会导入记录、调用接口或执行推理。</p>
      <details v-if="model === 'ordinary' && cardinalityCode(relation.cardinality) === 'M:N'" class="many-example">
        <summary>多对多如何记录？</summary>
        <p>示例 · 每行是一条独立关系。甲关联两个终点，A 也关联两个起点。</p>
        <div class="example-records"><span v-for="pair in ['甲 → A','甲 → B','乙 → A']" :key="pair">{{ pair }}</span></div>
      </details>
    </section>
    <section v-if="draft.relation_design">
      <header><h3>关系属性 <small>{{ relation.relation_properties?.length || 0 }}</small></h3><span v-if="relation.timeline">记录时间线</span></header>
      <p v-if="relation.identity_props?.length">同一对对象之间，按 <code>{{ relation.identity_props.join(' + ') }}</code> 区分不同记录。</p>
      <p v-else>未指定额外的身份属性。</p>
      <div v-for="prop in properties.items" :key="prop.name" class="property">
        <span><code>{{ prop.name }}</code><small v-if="prop.description">{{ prop.description }}</small></span>
        <code>{{ prop.struct_ref ? prop.struct_ref + (prop.type === 'struct[]' ? '[]' : '') : prop.type }}{{ prop.enum?.length ? ' · ' + prop.enum.join(' / ') : '' }}</code>
        <span>{{ prop.required ? '必填' : '可选' }}{{ relation.identity_props?.includes(prop.name) ? ' · 身份' : '' }}</span>
      </div>
      <ListPagination v-bind="properties.controls" label="关系属性分页" />
    </section>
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
        <span>{{ hop.via.map(label).join(' / ') }}</span>
        <span>{{ hop.link.direction === 'directed' && hop.reverse ? '←' : directionSymbol(hop.link.direction) }} {{ directedName(hop.link, hop.reverse) }}<small>{{ hop.reverse ? '反向' : '正向' }} · {{ hop.link.key }}</small></span>
        <span>{{ hop.to.map(label).join(' / ') }}</span>
      </button>
      <p v-if="!paths.items.length">该方向暂无其他可衔接的关系。</p>
      <ListPagination v-bind="paths.controls" label="路径预览分页" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { DesignRelation, OntologyDraft } from '../api/ontologyDesign.api'
import { cardinalityDescription, cardinalityLabel, directedName, directionLabel, directionSymbol, endpointKeys, cardinalityCode, models, modelHelp, nextHops, relationModel, relationSource, sources, sourceHelp, confirmationMode, confirmations, confirmationHelp } from '../composables/relationDesign'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import RelationSourceBinding from './RelationSourceBinding.vue'

const props = defineProps<{ draft: OntologyDraft; relation: DesignRelation }>()
const emit = defineEmits<{entity: [key: string]; relation: [r: DesignRelation]; saved: [doc: OntologyDraft]}>()
const binding = ref<InstanceType<typeof RelationSourceBinding>>()
defineExpose({ configure: () => binding.value?.configure() })
const route = useRoute()
const entities = computed(() => new Map(props.draft.entities.map(e => [e.key, e.label])))
const label = (k: string) => entities.value.get(k) ?? k
const sides = ['source', 'target'] as const
const model = computed(() => relationModel(props.relation))
const source = computed(() => relationSource(props.relation))
const confirmation = computed(() => confirmationMode(props.relation))
const readOnlyReason = computed(() => {
  const r = props.relation
  if (r.source_types?.length || r.target_types?.length) return '此关系使用联合类型'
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
const start = computed(() => endpointKeys(props.relation, reverse.value ? 'target' : 'source').map(label).join(' / '))
const end = computed(() => endpointKeys(props.relation, reverse.value ? 'source' : 'target').map(label).join(' / '))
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
.axes { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 12px 22px; margin: 12px 0 0; }
.axes dt, .axes .help { font-size: 12px; color: var(--muted); }
.axes dd { margin: 4px 0 0; font-weight: 600; }
.axes .help { line-height: 1.6; font-weight: 400; }
.many-example { margin-top: 14px; }
.many-example summary { cursor: pointer; color: var(--blue); width: fit-content; }
.example-records { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 8px; }
.example-records span { padding: 4px 12px; border: 1px solid var(--line); border-radius: 4px; }
@container (max-width: 650px) { .axes { grid-template-columns: 1fr; } }
.diagram { display: grid; grid-template-columns: minmax(0,1fr) minmax(72px,18%) minmax(0,1fr); align-items: center; gap: 12px; margin: 14px 0; }
.endpoint { display: grid; gap: 6px; align-self: stretch; padding: 12px 16px; border: 1px solid var(--line); background: var(--paper-2); border-radius: 7px; }
.endpoint button, .property span:first-child { display: flex; gap: 2px 10px; flex-wrap: wrap; align-items: center; }
strong { font-size: 15px; }
.connector { color: var(--blue); text-align: center; }
svg { display: block; stroke: currentColor; fill: none; width: 100%; margin-top: 4px; }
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
