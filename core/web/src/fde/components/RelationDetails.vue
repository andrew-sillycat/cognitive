<template>
  <div class="relation-details">
    <nav aria-label="关系详情">
      <button v-for="(name, key) in tabs" :key="key" :aria-current="tab === key ? 'page' : undefined"
        @click="tab = key">{{ name }}</button>
      <button class="governance" :aria-current="tab === 'governance' ? 'page' : undefined"
        @click="tab = 'governance'"><svg aria-hidden="true" class="gov-icon" viewBox="0 0 16 16"><path d="M8 1.6 2.8 3.8v3.9c0 3.4 2.2 5.8 5.2 6.7 3-.9 5.2-3.3 5.2-6.7V3.8L8 1.6Zm-1 8.6-2-2 1-1 1 1 2.6-2.6 1 1-3.6 3.6Z"/></svg>证据与核验</button>
    </nav>
    <template v-if="tab === 'overview'">
      <section aria-label="方向与数量关系" class="overview-section">
        <header class="topo-header">
          <div class="topo-title">
            <h3>方向与数量关系</h3>
            <span class="dir-pill">{{ directionLabel(relation.direction) }}</span>
          </div>
          <small class="topo-summary">{{ topologySummary }}</small>
        </header>

        <div class="diagram">
          <!-- Left Stage: Source Endpoints -->
          <div class="endpoint">
            <div class="stage-head">
              <i class="stage-dot" aria-hidden="true" />
              <small>起点 · {{ sourceEndpoints.length > 1 ? '联合类型' : '源类型' }} ({{ sourceEndpoints.length }})</small>
            </div>
            <div class="endpoint-box">
              <button v-for="key in sourceEndpoints" :key="key" :disabled="!entities.has(key)" @click="emit('entity', key)">
                <OntologyBadge :kind="key" :size="30" />
                <span class="ep-copy">
                  <strong>{{ label(key) }}</strong>
                  <code v-if="label(key) !== key" class="ep-key">{{ key }}</code>
                  <small v-if="entityKeys(key)" class="ep-pk">
                    主键 <code class="pk-chip" :style="{ '--pk-hue': objectTone(key, 'object') }">{{ entityKeys(key) }}</code>
                  </small>
                </span>
              </button>
            </div>
          </div>

          <!-- Middle Stage: Cardinality Connector + Intermediate Backing Datasource -->
          <div class="bridge-stage">
            <div class="connector">
              <b>{{ cardinalityLabel(relation.cardinality) }}</b>
              <svg aria-hidden="true" viewBox="0 0 320 14">
                <path d="M2 7h316"/>
                <path v-if="relation.direction === 'directed' || relation.direction === 'bidirectional'" d="M311 2.5L318 7l-7 4.5"/>
                <path v-if="relation.direction === 'bidirectional'" d="M9 2.5L2 7l7 4.5"/>
              </svg>
            </div>

            <div class="datasource-node" :class="[carrierKind, { unbound: source === 'unconfigured' }]" aria-label="中间数据源与映射载体">
              <div class="ds-head">
                <div class="ds-title-wrap">
                  <span class="ds-icon-tile">
                    <OntologyBadge v-if="mapping?.mode === 'backing_object' && mapping.bridge_entity" :kind="mapping.bridge_entity" :size="24" />
                    <svg v-else class="ds-icon" aria-hidden="true" viewBox="0 0 20 20">
                      <rect x="2.5" y="3.5" width="15" height="13" rx="2.5" />
                      <path d="M2.5 8h15M7.5 8v8.5" />
                    </svg>
                  </span>
                  <div class="ds-headings">
                    <strong class="ds-title">{{ carrierTitle }}</strong>
                    <div v-if="mapping?.mode === 'join_table'" class="ds-sub">
                      <span>数据集:</span>
                      <code class="ds-name">{{ mapping.dataset || '未命名关联表' }}</code>
                    </div>
                    <div v-else-if="mapping?.mode === 'backing_object'" class="ds-sub">
                      <span>桥接对象:</span>
                      <button type="button" class="ds-entity-link" :disabled="!entities.has(mapping.bridge_entity || '')" @click="emit('entity', mapping.bridge_entity!)">
                        <strong>{{ label(mapping.bridge_entity || '') }}</strong>
                        <code>{{ mapping.bridge_entity }}</code>
                      </button>
                    </div>
                    <div v-else-if="mapping?.mode === 'foreign_key'" class="ds-sub">
                      <span>承载数据表:</span>
                      <code class="ds-name">{{ fkCarrierSource || `${relation.source} ↔ ${relation.target}` }}</code>
                    </div>
                    <div v-else class="ds-sub">
                      <span>{{ source !== 'unconfigured' ? sources[source] : '尚未绑定中间关联表或外键列' }}</span>
                    </div>
                  </div>
                </div>
                <span v-if="checkBadge" class="ds-status" :class="checkBadge.tone">
                  <svg v-if="checkBadge.tone === 'ok'" aria-hidden="true" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6.2"/><path d="m5.3 8.1 1.8 1.8 3.6-3.7"/></svg>
                  {{ checkBadge.text }}
                </span>
              </div>

              <!-- Join Table Backing Datasource -->
              <div v-if="mapping?.mode === 'join_table'" class="ds-cols">
                <div class="ds-col">
                  <div class="col-top">
                    <small>← 起点外键列</small>
                    <span class="match-tag">{{ sourceEndpoints.length > 1 ? '联合匹配' : '精确匹配' }}</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.source_field || '—' }}</code>
                    <span class="fk-arrow" aria-hidden="true">→</span>
                  </div>
                  <div v-if="sourcePkChips.length" class="col-pks">
                    <template v-for="(item, idx) in sourcePkChips" :key="item.key + ':' + item.pk">
                      <span v-if="idx" class="pk-sep">/</span>
                      <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                    </template>
                  </div>
                </div>
                <div class="ds-col">
                  <div class="col-top">
                    <small>终点外键列 →</small>
                    <span class="match-tag">{{ targetEndpoints.length > 1 ? '联合匹配' : '精确匹配' }}</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.target_field || '—' }}</code>
                    <span class="fk-arrow" aria-hidden="true">→</span>
                  </div>
                  <div v-if="targetPkChips.length" class="col-pks">
                    <template v-for="(item, idx) in targetPkChips" :key="item.key + ':' + item.pk">
                      <span v-if="idx" class="pk-sep">/</span>
                      <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                    </template>
                  </div>
                </div>
              </div>

              <!-- Backing Bridge Object -->
              <div v-else-if="mapping?.mode === 'backing_object'" class="ds-cols">
                <div class="ds-col">
                  <div class="col-top">
                    <small>← 起点关系</small>
                    <span class="match-tag">N:1 桥接</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.source_link || '—' }}</code>
                    <span class="fk-arrow" aria-hidden="true">→</span>
                  </div>
                  <div v-if="sourcePkChips.length" class="col-pks">
                    <template v-for="(item, idx) in sourcePkChips" :key="item.key + ':' + item.pk">
                      <span v-if="idx" class="pk-sep">/</span>
                      <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                    </template>
                  </div>
                </div>
                <div class="ds-col">
                  <div class="col-top">
                    <small>终点关系 →</small>
                    <span class="match-tag">N:1 桥接</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.target_link || '—' }}</code>
                    <span class="fk-arrow" aria-hidden="true">→</span>
                  </div>
                  <div v-if="targetPkChips.length" class="col-pks">
                    <template v-for="(item, idx) in targetPkChips" :key="item.key + ':' + item.pk">
                      <span v-if="idx" class="pk-sep">/</span>
                      <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                    </template>
                  </div>
                </div>
              </div>

              <!-- Foreign Key Direct Mapping -->
              <div v-else-if="mapping?.mode === 'foreign_key'" class="ds-cols">
                <div class="ds-col">
                  <div class="col-top">
                    <small>← 起点关联列</small>
                    <span class="match-tag">{{ relation.source }}</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.source_field || '—' }}</code>
                    <span class="fk-arrow" aria-hidden="true">=</span>
                  </div>
                  <div v-if="sourcePkChips.length" class="col-pks">
                    <code v-for="item in sourcePkChips" :key="item.key" class="pk-chip" :style="{ '--pk-hue': item.hue }">主键 {{ item.pk }}</code>
                  </div>
                </div>
                <div class="ds-col">
                  <div class="col-top">
                    <small>终点关联列 →</small>
                    <span class="match-tag">{{ relation.target }}</span>
                  </div>
                  <div class="col-mid">
                    <code class="fk-pill">{{ mapping.target_field || '—' }}</code>
                  </div>
                  <div v-if="targetPkChips.length" class="col-pks">
                    <code v-for="item in targetPkChips" :key="item.key" class="pk-chip" :style="{ '--pk-hue': item.hue }">主键 {{ item.pk }}</code>
                  </div>
                </div>
              </div>

              <!-- Derived / API / Manual / Unconfigured -->
              <template v-else>
                <div class="ds-cols">
                  <div class="ds-col">
                    <div class="col-top">
                      <small>← 起点标识键</small>
                      <span class="match-tag">{{ sourceEndpoints.length > 1 ? '联合主键' : '源端主键' }}</span>
                    </div>
                    <div class="col-pks">
                      <template v-if="sourcePkChips.length">
                        <template v-for="(item, idx) in sourcePkChips" :key="item.key + ':' + item.pk">
                          <span v-if="idx" class="pk-sep">/</span>
                          <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                        </template>
                      </template>
                      <code v-else class="fk-pill">起点主键</code>
                    </div>
                  </div>
                  <div class="ds-col">
                    <div class="col-top">
                      <small>终点标识键 →</small>
                      <span class="match-tag">{{ targetEndpoints.length > 1 ? '联合主键' : '目标主键' }}</span>
                    </div>
                    <div class="col-pks">
                      <template v-if="targetPkChips.length">
                        <template v-for="(item, idx) in targetPkChips" :key="item.key + ':' + item.pk">
                          <span v-if="idx" class="pk-sep">/</span>
                          <code class="pk-chip" :style="{ '--pk-hue': item.hue }">{{ item.pk }}</code>
                        </template>
                      </template>
                      <code v-else class="fk-pill">终点主键</code>
                    </div>
                  </div>
                </div>
                <p class="ds-hint">
                  {{ source !== 'unconfigured' ? sourceHelp[source] : (relation.cardinality === 'M:N' ? '多对多关系需绑定含双端主键列的中间关联表或桥接对象。' : '尚未绑定外键列或关联数据集。') }}
                </p>
              </template>

              <div v-if="relation.relation_properties?.length" class="ds-props">
                <div class="ds-props-head">
                  <small>表内载荷属性 ({{ relation.relation_properties.length }})</small>
                  <small class="ds-props-note">随关系实例一同查询返回</small>
                </div>
                <div class="ds-prop-chips">
                  <span v-for="rp in relation.relation_properties.slice(0, 5)" :key="rp.name" class="ds-prop-chip">
                    <code>{{ rp.name }}<em v-if="relation.identity_props?.includes(rp.name)">*</em></code>
                    <span v-if="propBrief(rp)" class="prop-note">{{ propBrief(rp) }}</span>
                  </span>
                  <span v-if="relation.relation_properties.length > 5" class="ds-more">+{{ relation.relation_properties.length - 5 }}</span>
                </div>
              </div>

              <div class="ds-foot">
                <small v-if="sampleSummary" class="ds-sample">
                  <svg aria-hidden="true" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6.2"/><path d="m5.3 8.1 1.8 1.8 3.6-3.7"/></svg>
                  {{ sampleSummary }}
                </small>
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

          <!-- Right Stage: Target Endpoints -->
          <div class="endpoint">
            <div class="stage-head end">
              <small>终点 · {{ targetEndpoints.length > 1 ? '联合类型' : '目标类型' }} ({{ targetEndpoints.length }})</small>
              <i class="stage-dot" aria-hidden="true" />
            </div>
            <div class="endpoint-box">
              <button v-for="key in targetEndpoints" :key="key" :disabled="!entities.has(key)" @click="emit('entity', key)">
                <OntologyBadge :kind="key" :size="30" />
                <span class="ep-copy">
                  <strong>{{ label(key) }}</strong>
                  <code v-if="label(key) !== key" class="ep-key">{{ key }}</code>
                  <small v-if="entityKeys(key)" class="ep-pk">
                    主键 <code class="pk-chip" :style="{ '--pk-hue': objectTone(key, 'object') }">{{ entityKeys(key) }}</code>
                  </small>
                </span>
              </button>
            </div>
          </div>
        </div>

        <div class="directions">
          <div v-for="rev in [false, true]" :key="String(rev)" class="dir-card">
            <div class="dir-card-head">
              <span class="dir-tag" :class="{ rev }">{{ rev ? '反向' : '正向' }}</span>
              <small>{{ rev ? right : left }} → {{ rev ? left : right }}</small>
            </div>
            <strong>{{ directedName(relation, rev) }}</strong>
            <div class="api-row">
              <small>API</small>
              <code class="api-pill">{{ (rev ? relation.reverse_api : relation.forward_api) || '未配置 (—)' }}</code>
            </div>
            <template v-if="!rev">
              <p v-if="explanation" class="dir-desc">{{ explanation }}</p>
              <p v-else-if="!relation.cardinality" class="dir-desc">模型未填写两端可关联的对象数量，无法仅凭对象类型推断。</p>
              <details v-if="relation.description" class="description"><summary>业务说明</summary><p>{{ relation.description }}</p></details>
            </template>
            <p v-else class="dir-desc">{{ reverseExplanation }}</p>
          </div>
        </div>

        <div class="how">
          <span v-if="method" class="how-icon">
            <RelationMethodDiagram :method="method" />
          </span>
          <div class="how-body">
            <h3>关联方式 <span class="how-pill">{{ method ? methods[method] : source !== 'unconfigured' ? sources[source] : '—' }}</span></h3>
            <p v-if="method || source !== 'unconfigured'">{{ sourceHelp[source] }}</p>
            <p v-else-if="canChoose">通过外键、关联表或中间对象连接两端。</p>
            <p v-else-if="draft.can_write && relation.can_bind_source">可为联合类型绑定含两端对象 ID 的关联表。</p>
            <p v-else>模型未声明关联资源。</p>
          </div>
          <button v-if="canChoose && !method" @click="emit('choose-method')">选择关联方式 →</button>
          <button v-else @click="tab = 'sources'">查看数据来源 →</button>
        </div>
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
        <header><h3>规则逻辑引用 <small>{{ relation.usages?.length || 0 }}</small></h3></header>
        <p v-if="!usages.items.length">当前模型没有声明直接引用此关系的规则逻辑。</p>
        <RouterLink v-for="u in usages.items" :key="u.key + u.role"
          :to="{name: 'CognitiveBusinessMap', query: {...workspaceQuery(route.query), page: 'logic', logic_id: u.key}}">
          {{ useLabel(u.role) }}　{{ u.label || u.key }} <code>{{ u.key }}</code>
        </RouterLink>
        <ListPagination v-bind="usages.controls" label="规则逻辑引用分页" />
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
import type { DesignRelation, OntologyDraft, RelationProperty } from '../api/ontologyDesign.api'
import { objectTone } from '../composables/objectTone'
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
const sourceEndpoints = computed(() => endpointKeys(props.relation, 'source'))
const targetEndpoints = computed(() => endpointKeys(props.relation, 'target'))

interface EndpointPkChip {
  key: string
  pk: string
  hue: string
}
function buildPkChips(keys: string[]): EndpointPkChip[] {
  const seen = new Set<string>()
  const out: EndpointPkChip[] = []
  for (const key of keys) {
    const pk = entityKeys(key)
    if (!pk || seen.has(pk)) continue
    seen.add(pk)
    out.push({ key, pk, hue: objectTone(key, 'object') })
  }
  return out
}
const sourcePkChips = computed(() => buildPkChips(sourceEndpoints.value))
const targetPkChips = computed(() => buildPkChips(targetEndpoints.value))

const relationPropLabels: Record<string, string> = {
  control_kind: '控制类型',
  control_basis: '控制依据',
  beneficial_bps: '受益比例',
  lease_end_date: '租期截止',
  annual_rent_fen: '年租金',
  has_waiver_letter: '放弃优先权函',
  ownership_share_bps: '权属份额',
  revenue_share_bps: '营收占比',
  debt_share_bps: '负债占比',
  change_kind: '变动性质',
  contract_role: '合同角色',
  party_role: '义务角色',
  share_bps: '持股比例',
  paid_in_fen: '实缴金额',
  nature: '担保性质',
  amount_fen: '金额',
  resolution_verified: '决议已核',
  role_title: '职务名称',
  valid_from: '任职起始',
  valid_to: '任职截止',
  kinship_kind: '亲属关系',
  direction: '交易流向',
  annual_trade_fen: '年交易额',
}
function propBrief(rp: RelationProperty): string {
  if (rp.description && rp.description.trim().length <= 12) return rp.description.trim()
  return relationPropLabels[rp.name] || rp.struct_ref || rp.type || ''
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
const reverseExplanation = computed(() => {
  const revName = directedName(props.relation, true)
  return `从${right.value}反向溯源关联的${left.value}，支持按「${revName}」视角查询与多跳遍历。`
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
const topologySummary = computed(() => {
  const cardMap: Record<string, string> = { '1:1': '一对一关联', '1:N': '一对多关联', 'N:1': '多对一关联', 'M:N': '多对多关联' }
  const prefix = cardMap[props.relation.cardinality] || '端点关联契约'
  const st = props.relation.source_check?.status
  if (st === 'checked') return `${prefix} · 外键与主键映射已验证`
  if (st === 'empty') return `${prefix} · 数据表结构就绪`
  if (mapping.value?.mode === 'backing_object') return `${prefix} · 双侧 N:1 桥接对象映射`
  if (mapping.value?.mode === 'foreign_key') return `${prefix} · 对象外键字段直连`
  if (mapping.value?.mode === 'join_table') return `${prefix} · 中间关联表映射`
  return `${prefix} · 端点主键契约已声明`
})
const fkCarrierSource = computed(() => {
  if (mapping.value?.mode !== 'foreign_key') return ''
  return entityDataSource(props.relation.source) || entityDataSource(props.relation.target)
})
const checkBadge = computed<{ text: string; tone: string } | undefined>(() => {
  const st = props.relation.source_check?.status
  if (st === 'checked') return { text: '已核验', tone: 'ok' }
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
.description { margin-top: 8px; color: var(--muted); }
summary { cursor: pointer; font-weight: 550; color: var(--ink); }
nav { display: flex; gap: 4px 22px; flex-wrap: wrap; padding: 0 24px; border-bottom: 1px solid var(--line); }
nav button { display: inline-flex; align-items: center; gap: 5px; padding: 12px 0; border-bottom: 2px solid transparent; color: var(--muted); }
nav [aria-current] { color: var(--blue); border-color: currentColor; font-weight: 600; }
.gov-icon { width: 14px; height: 14px; fill: currentColor; opacity: 0.85; flex: none; }
.governance, .how button { margin-left: auto; }
.topo-header { justify-content: space-between; margin-bottom: 2px; }
.topo-title { display: inline-flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.dir-pill {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--paper-2, rgba(148, 163, 184, 0.1));
  color: var(--muted);
  font-size: 12px;
  font-weight: 560;
}
.topo-summary { font-size: 12px; color: var(--muted); }
.leg { margin-inline-start: 18px; }
@container (max-width: 539px) {
  nav { gap: 0 14px; padding: 0 14px; font-size: 12px; }
  .governance { margin-left: 0; }
}
.diagram {
  display: grid;
  grid-template-columns: minmax(175px, 0.88fr) minmax(260px, 1.48fr) minmax(175px, 0.88fr);
  align-items: stretch;
  gap: 14px;
  margin: 14px 0 16px;
  padding: 16px 18px 18px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background-color: color-mix(in srgb, var(--panel) 95%, var(--blue) 5%);
  background-image: radial-gradient(circle at 1px 1px, color-mix(in srgb, var(--line) 75%, transparent) 0.8px, transparent 1px);
  background-size: 16px 16px;
}
.endpoint, .bridge-stage {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.stage-head {
  display: flex;
  align-items: center;
  gap: 7px;
  min-height: 26px;
  padding-inline: 2px;
}
.stage-head.end { justify-content: flex-end; }
.stage-head small { font-size: 12px; font-weight: 560; color: var(--muted); }
.stage-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: var(--blue);
  flex: none;
}
.endpoint-box {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 10px;
  padding: 13px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: color-mix(in srgb, var(--panel) 78%, transparent);
  min-width: 0;
}
.endpoint button {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04);
  width: 100%;
  min-width: 0;
  text-decoration: none;
  transition: border-color 0.14s ease, box-shadow 0.14s ease;
}
.endpoint button :deep(.onto-ico) { border-radius: 8px; margin-top: 1px; }
.endpoint button:hover:not(:disabled) {
  border-color: var(--blue);
  box-shadow: 0 3px 10px rgba(34, 91, 218, 0.08);
  text-decoration: none;
}
.ep-copy { display: grid; gap: 2px; min-width: 0; }
.ep-copy strong { color: var(--ink); font-size: 13.5px; line-height: 1.35; }
.ep-key { font-size: 11.5px; line-height: 1.35; color: var(--muted); }
.ep-pk { display: flex; align-items: center; flex-wrap: wrap; gap: 5px; margin-top: 3px; font-size: 11.5px; color: var(--muted); }
.pk-chip {
  display: inline-block;
  padding: 1px 7px;
  border-radius: 5px;
  font-size: 11.5px;
  line-height: 1.45;
  font-weight: 600;
  color: var(--pk-hue, var(--blue));
  background: color-mix(in srgb, var(--pk-hue, var(--blue)) 11%, var(--panel));
}
.property span:first-child, .hop-end { display: flex; gap: 4px 8px; flex-wrap: wrap; align-items: center; }
strong { font-size: 14px; }
.connector {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 26px;
  color: var(--blue);
}
.connector b {
  position: relative;
  z-index: 1;
  padding: 2px 14px;
  border-radius: 999px;
  border: 1.25px solid color-mix(in srgb, var(--blue) 42%, var(--line));
  background: var(--panel);
  color: var(--blue);
  font-size: 12px;
  font-weight: 650;
  line-height: 1.45;
}
.connector svg {
  position: absolute;
  inset-inline: 0;
  top: 50%;
  transform: translateY(-50%);
  display: block;
  stroke: color-mix(in srgb, var(--blue) 68%, var(--line));
  stroke-width: 1.6;
  stroke-linecap: round;
  stroke-linejoin: round;
  fill: none;
  width: 100%;
  height: 14px;
}
.datasource-node {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 14px 16px;
  border: 1.5px solid color-mix(in srgb, var(--blue) 58%, var(--line));
  border-radius: 12px;
  background: var(--panel);
  box-shadow: 0 8px 22px rgba(34, 91, 218, 0.07);
  min-width: 0;
}
.datasource-node.unbound {
  border-style: dashed;
  border-color: var(--line);
  box-shadow: none;
}
.ds-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.ds-title-wrap {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.ds-icon-tile {
  display: inline-grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: var(--accent-soft, rgba(34, 91, 218, 0.1));
  color: var(--blue);
  flex: none;
}
.ds-icon {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.65;
}
.ds-headings { display: grid; gap: 1px; min-width: 0; }
.ds-title { font-size: 14px; font-weight: 700; color: var(--ink); line-height: 1.3; }
.ds-sub {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px;
  font-size: 12px;
  color: var(--muted);
}
.ds-name {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--blue);
}
.ds-entity-link {
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
}
.ds-entity-link strong { font-size: 12.5px; }
.ds-status {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 620;
  border: 1px solid var(--line);
}
.ds-status svg {
  width: 13px;
  height: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.65;
  flex: none;
}
.ds-status.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.28);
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
.ds-cols {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.ds-col {
  display: grid;
  align-content: start;
  gap: 7px;
  padding: 10px 11px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--paper-2, rgba(148, 163, 184, 0.06));
  min-width: 0;
}
.col-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}
.col-top small { font-size: 11.5px; font-weight: 560; color: var(--muted); }
.match-tag { font-size: 11px; color: var(--muted); }
.col-mid {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.fk-pill {
  display: inline-block;
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--ink);
  font-weight: 650;
  font-size: 12px;
  line-height: 1.45;
}
.fk-arrow { color: var(--muted); font-size: 12px; }
.col-pks {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}
.pk-sep { color: var(--muted); font-size: 11.5px; }
.ds-hint { margin-top: 0; font-size: 12px; line-height: 1.5; }
.ds-props {
  display: grid;
  gap: 7px;
  padding-top: 2px;
}
.ds-props-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.ds-props-head small { font-size: 11.5px; font-weight: 560; }
.ds-props-note { font-weight: 400; opacity: 0.85; }
.ds-prop-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.ds-prop-chip {
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--paper-2, rgba(148, 163, 184, 0.08));
  font-size: 11.5px;
}
.ds-prop-chip code { color: var(--ink); font-size: 11.5px; font-weight: 600; line-height: 1.35; }
.ds-prop-chip em { font-style: normal; color: var(--blue); margin-left: 2px; }
.prop-note { color: var(--muted); font-size: 11.5px; }
.ds-more { font-size: 11.5px; color: var(--muted); align-self: center; }
.ds-foot {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding-top: 9px;
  border-top: 1px solid var(--line);
}
.ds-sample {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  font-weight: 550;
  color: #059669;
}
.ds-sample svg {
  width: 13.5px;
  height: 13.5px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  flex: none;
}
.ds-jump { margin-left: auto; font-size: 12.5px; font-weight: 600; }
.directions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-items: stretch;
  gap: 14px;
  margin-top: 14px;
}
.dir-card {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  min-width: 0;
}
.dir-card-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.dir-tag {
  display: inline-block;
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--accent-soft, rgba(34, 91, 218, 0.1));
  color: var(--blue);
  font-size: 11.5px;
  font-weight: 620;
}
.dir-tag.rev {
  background: var(--paper-2, rgba(148, 163, 184, 0.14));
  color: var(--muted);
}
.dir-card > strong { font-size: 15px; color: var(--ink); }
.api-row {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}
.api-pill {
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--paper-2, rgba(148, 163, 184, 0.1));
  color: var(--muted);
  font-size: 11.5px;
}
.dir-desc { margin-top: 2px; line-height: 1.6; font-size: 12.5px; }
.how {
  display: flex;
  gap: 14px 18px;
  flex-wrap: wrap;
  align-items: center;
  margin-top: 14px;
  padding: 14px 18px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
}
.how-icon {
  display: inline-grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: var(--paper-2, rgba(148, 163, 184, 0.1));
  color: var(--muted);
  flex: none;
}
.how-icon :deep(svg) { width: 28px; height: auto; color: var(--muted); }
.how-body { flex: 1 1 220px; min-width: 0; }
.how-body h3 { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; font-size: 14px; }
.how-pill {
  display: inline-block;
  padding: 1px 9px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--paper-2, rgba(148, 163, 184, 0.1));
  color: var(--ink);
  font-size: 12px;
  font-weight: 560;
}
.how-body p { margin-top: 4px; font-size: 12.5px; }
.how > button { font-weight: 600; }
@container (max-width: 760px) {
  .diagram, .directions {
    grid-template-columns: minmax(0, 1fr);
  }
  .diagram { padding: 12px; }
  .stage-head.end { justify-content: flex-start; }
  .ds-cols { grid-template-columns: minmax(0, 1fr); }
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
