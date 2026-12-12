<template>
  <dialog ref="dialog" aria-labelledby="relation-title" @cancel.prevent="close">
    <form :inert="busy" @submit.prevent="advance">
      <header>
        <div><small>共享草稿　/　修订 {{ draft.revision }}</small><h2 id="relation-title">{{ existing ? '编辑关系' : '新建关系' }}</h2></div>
        <button type="button" aria-label="关闭" @click="close">×</button>
      </header>
      <ol aria-label="关系设计步骤">
        <li v-for="(name,i) in steps" :key="name" :aria-current="i === step ? 'step' : undefined">
          <button type="button" :disabled="i >= step" @click="go(i)">{{ i + 1 }} {{ name }}</button>
        </li>
      </ol>
      <div class="body" ref="body">
        <fieldset v-if="step === 0">
          <legend>关系建模</legend>
          <div class="pair choices">
            <button v-for="(name, kind) in models" :key="kind" type="button" :aria-pressed="kind === model"
              :disabled="!!locked" @click="chooseModel(kind)">
              <strong>{{ name }}</strong><small>{{ modelHelp[kind] }}</small>
            </button>
          </div>
          <p v-if="locked">{{ locked }}。可修改名称与说明，关系结构和 API 标识已锁定。</p>
          <p v-if="!draft.relation_contract">当前服务仅支持保留原有方向。请升级本体服务后再修改方向。</p>
          <p v-else>起点、终点、关系方向和数量关系都必须填写。</p>
          <div class="pair">
            <label>起点对象
              <select v-model="form.source" aria-label="起点对象" :disabled="!!locked" required>
                <option value="" disabled>选择起点</option>
                <option v-for="e in draft.entities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
              </select>
            </label>
            <label>终点对象
              <select v-model="form.target" aria-label="终点对象" :disabled="!!locked" required>
                <option value="" disabled>选择终点</option>
                <option v-for="e in draft.entities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
              </select>
            </label>
          </div>
          <div class="pair">
            <label>关系方向
              <select v-model="form.direction" aria-label="关系方向" :disabled="!!locked || !draft.relation_contract" required>
                <option value="" disabled>选择方向</option>
                <option value="directed">有向 · 从起点指向终点</option>
                <option value="undirected">无向 · 两端不分先后</option>
                <option v-if="existing?.direction === 'bidirectional'" value="bidirectional">双向 · 沿用已有定义</option>
              </select>
            </label>
            <label>数量关系
              <select v-model="form.cardinality" aria-label="数量关系" :disabled="model === 'backing_object' || !!locked" required>
                <option value="" disabled>选择数量关系</option>
                <option v-for="code in allowed" :key="code" :value="code">{{ cardinalityLabel(code) }}</option>
              </select>
            </label>
          </div>
          <div v-if="source && target && form.cardinality" class="example">{{ explanation }}</div>
        </fieldset>

        <fieldset v-if="source && target && (step === 1 || (mapping.mode === 'join_table' && visitedMapping))"
          v-show="step === 1" :disabled="step !== 1 || !!locked">
          <legend>{{ source.label }} {{ directionSymbol(form.direction) }} {{ target.label }}　{{ cardinalityLabel(form.cardinality) }}</legend>
          <div class="pair axes">
            <label>数据来源
              <select aria-label="数据来源" :value="sourceMode" :disabled="derived || model === 'backing_object'"
                @change="changeSource(($event.target as HTMLSelectElement).value as RelationMapping['mode'])">
                <option v-if="model === 'backing_object'" value="backing_object">{{ sources.backing_object }}</option>
                <option v-else-if="derived" value="derived">{{ sources.derived }}</option>
                <template v-else>
                  <option value="unconfigured" :disabled="!!existing?.mapping && !draft.relation_axes">{{ sources.unconfigured }}</option>
                  <option v-if="existing?.mapping?.mode === 'direct'" value="direct">{{ sources.direct }}</option>
                  <option v-for="key in sourceChoices" :key="key" :value="key" :disabled="!supportsCardinality(key, form.cardinality)">
                    {{ sources[key] }}{{ supportsCardinality(key, form.cardinality) ? '' : key === 'join_table' ? '（仅 M:N）' : '（不适用 M:N）' }}
                  </option>
                </template>
              </select>
              <small>{{ sourceHelp[sourceMode] }}</small>
            </label>
            <label>确认机制
              <select v-model="confirmation" aria-label="确认机制" :disabled="!canSetPolicy">
                <option v-for="(name, key) in confirmations" :key="key" :value="key">{{ name }}</option>
              </select>
              <small v-if="!draft.relation_axes">当前服务不支持编辑确认机制。</small>
              <small v-else-if="!draft.relation_policy_enabled && !locked">请先在模型中设置治理风险等级。</small>
              <small v-else>{{ confirmationHelp[confirmation] }}</small>
            </label>
          </div>
          <p v-if="form.cardinality === 'M:N' && draft.relations.some(r => r.source_check)">
            {{ mapping.mode === 'join_table' ? '草稿可先保存。发布前将校验目录、两端 ID 列和样本，只有表头也可提交。' : '此方式可以保存草稿。当前仅能核验关联数据集，来源未通过检查时不能切换模型包。' }}
          </p>
          <p v-if="!supportsCardinality(mapping.mode, form.cardinality)" role="alert" class="error">原数据来源不适用于当前数量关系，请重新选择来源或返回上一步修改。</p>
          <RelationJoinMapping v-else-if="mapping.mode === 'join_table'" ref="join" v-model="mapping"
            :source="source" :target="target" :identity-props="identityProps" />
          <template v-else-if="mapping.mode === 'foreign_key'">
            <p>选取类型一致的两列。单值的一端使用主键，一对一关系至少一端使用主键。</p>
            <div class="pair">
              <label v-for="(e,i) in [source, target]" :key="i">
                {{ e.label }} · {{ i ? '终点字段' : '起点字段' }}
                <select v-model="mapping[i ? 'target_field' : 'source_field']" :aria-label="i ? '终点字段' : '起点字段'" required>
                  <option value="" disabled>选择属性</option>
                  <option v-for="p in fkOptions(e,i)" :key="p.key" :value="p.key">{{ p.label }} · {{ p.key }} ({{ p.type }}){{ isKey(e,p.key) ? ' 主键' : '' }}</option>
                </select>
                <small v-if="!fkOptions(e,i).length">该端没有可用的单字段{{ requiresKey(i) ? '主键' : '属性' }}。</small>
              </label>
            </div>
          </template>
          <template v-else-if="mapping.mode === 'backing_object'">
            <p>选用一个已有对象和两条从该对象出发、分别指向两端的多对一关系。</p>
            <label>中间对象
              <select v-model="mapping.bridge_entity" aria-label="中间对象" required @change="mapping.source_link = mapping.target_link = ''">
                <option disabled value="">选择中间对象</option>
                <option v-for="e in bridges" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
              </select>
            </label>
            <p v-if="!bridges.length" class="error">没有满足条件的中间对象。请先创建两条不同的 N:1 关系，或返回选择其他方式。</p>
            <div v-else class="pair">
              <label v-for="(e,i) in [source,target]" :key="i">指向{{ e.label }}的关系
                <select v-model="mapping[i ? 'target_link' : 'source_link']" :aria-label="i ? '终点关系' : '起点关系'" required>
                  <option disabled value="">选择关系</option>
                  <option v-for="r in legs(mapping.bridge_entity, e.key)" :key="r.key" :value="r.key">{{ r.label }} · {{ r.key }}</option>
                </select>
              </label>
            </div>
          </template>
          <template v-else>
            <p v-if="!derived && !locked">本页仅定义来源，不执行数据写入。规则推导需在完整模型包中配置。</p>
            <div class="pair">
              <div class="example" v-for="(e,i) in [source,target]" :key="i">{{ e.label }} · 主键 <code>{{ e.primary_keys.join(' + ') || '未指定' }}</code></div>
            </div>
            <p v-if="locked">{{ locked }}</p>
          </template>
        </fieldset>

        <fieldset v-if="step === 2">
          <legend>业务语义</legend>
          <p>关系名称、唯一标识、正向名称和反向名称必填。API 标识可选。</p>
          <div class="pair">
            <label>关系名称<input v-model.trim="form.label" aria-label="关系名称" required maxlength="256" placeholder="例如，任职" /></label>
            <label>唯一标识<input v-model.trim="form.key" aria-label="唯一标识" :disabled="!!existing" :pattern="pattern" required maxlength="128" placeholder="employment" /></label>
          </div>
          <p>正向从{{ source?.label }}查{{ target?.label }}，反向从{{ target?.label }}查{{ source?.label }}。请分别填写从两端查看时的业务名称。</p>
          <div class="pair">
            <label>正向名称<input v-model.trim="form.forward_label" required maxlength="256" placeholder="任职企业" /></label>
            <label>正向 API<input v-model.trim="form.forward_api" :disabled="!!locked" :pattern="pattern" maxlength="128" placeholder="employers" /></label>
            <label>反向名称<input v-model.trim="form.reverse_label" required maxlength="256" placeholder="任职人员" /></label>
            <label>反向 API<input v-model.trim="form.reverse_api" :disabled="!!locked" :pattern="pattern" maxlength="128" placeholder="employees" /></label>
          </div>
          <label>业务说明（选填）<textarea v-model.trim="form.description" rows="2" maxlength="8192" /></label>
          <div class="row">
            <strong>关系属性 · {{ rows.length }}</strong>
            <label class="check"><input type="checkbox" v-model="form.timeline" :disabled="!!locked" />记录时间线</label>
            <button type="button" :disabled="!!locked" @click="add">＋ 添加属性</button>
          </div>
          <p>同一对对象可有多条记录。勾选必填属性作为身份，例如用任职日期区分两段任期。</p>
          <div class="attribute" v-for="(p,i) in fields.items" :key="p.id">
            <div class="row">
              <label class="grow">属性标识<input v-model.trim="p.name" :aria-label="'属性标识 ' + (fields.offset+i+1)" :pattern="pattern" :disabled="!!locked" maxlength="128" required /></label>
              <label class="grow">类型
                <select v-model="p.type" :aria-label="'属性类型 ' + (fields.offset+i+1)" :disabled="!!locked" @change="resetType(p)">
                  <option v-for="type in types" :key="type">{{ type }}</option>
                </select>
              </label>
              <label class="check"><input type="checkbox" :aria-label="'必填 ' + (fields.offset+i+1)" v-model="p.required" :disabled="!!locked || p.identity" />必填</label>
              <label class="check"><input type="checkbox" :aria-label="'身份 ' + (fields.offset+i+1)" v-model="p.identity" :disabled="!!locked || !p.required || !scalar(p.type)" />身份</label>
              <button type="button" :disabled="!!locked" @click="rows.splice(fields.offset+i,1)">移除</button>
            </div>
            <label v-if="p.type === 'enum'">枚举选项，每行一个
              <textarea rows="2" v-model="p.choices" :disabled="!!locked" required />
            </label>
            <label v-if="p.type === 'struct' || p.type === 'struct[]'">引用结构体
              <select v-model="p.struct_ref" required :disabled="!!locked">
                <option v-for="t in draft.structs" :key="t.key" :value="t.key">{{ t.label }} · {{ t.key }}</option>
              </select>
            </label>
            <input v-model.trim="p.description" maxlength="8192" :aria-label="'属性说明 ' + (fields.offset+i+1)" placeholder="属性说明（选填）" />
          </div>
          <ListPagination v-bind="fields.controls" label="编辑关系属性分页"/>
        </fieldset>

        <fieldset v-if="step === 3">
          <legend>{{ form.label }} · {{ form.key }}</legend>
          <div class="example">{{ source?.label }}　{{ directionSymbol(form.direction) }}　{{ target?.label }}　·　{{ directionLabel(form.direction) }}　·　{{ cardinalityLabel(form.cardinality) }}</div>
          <dl>
            <dt>关系建模</dt><dd>{{ models[model] }}</dd>
            <dt>数据来源</dt><dd>{{ sources[sourceMode] }}　{{ mappingText }}</dd>
            <dt>确认机制</dt><dd>{{ confirmations[confirmation] }}</dd>
            <dt>正向访问</dt><dd>{{ form.forward_label }}　<code>{{ form.forward_api }}</code></dd>
            <dt>反向访问</dt><dd>{{ form.reverse_label }}　<code>{{ form.reverse_api }}</code></dd>
            <dt>关系属性</dt><dd>{{ rows.map(p => p.name).join('、') || '无' }}</dd>
            <dt>身份属性</dt><dd>{{ identityProps.join(' + ') || '未指定' }}</dd>
            <dt>时间线</dt><dd>{{ form.timeline ? '记录' : '不记录' }}</dd>
          </dl>
          <p v-if="mapping.mode === 'join_table' && identityProps.length">身份属性已变更时，可返回「来源与确认」按同名列再次核对样本。</p>
          <p>只保存到共享草稿。此操作不会发布本体、创建业务关系或执行推理。</p>
        </fieldset>
        <OntologyDraftConflict v-if="stale" :draft="draft" :command="form" :message="error" @reviewed="reviewed" />
      </div>
      <footer>
        <p v-if="error && !stale" role="alert" class="error">{{ error }}</p>
        <button type="button" @click="close">取消</button>
        <button type="button" v-if="step" @click="go(step-1)">上一步</button>
        <button v-if="!stale || step < 3" class="primary" :disabled="busy || (!locked && step === 1 && mapping.mode === 'join_table' && !!join?.validate())" type="submit">{{ busy ? '正在提交…' : step === 3 ? '保存草稿' : '下一步' }}</button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { DesignError, saveOntologyDraft, type Command, type DesignEntity, type DesignRelation, type Edit, type OntologyDraft,
  type Adjudication, type RelationMapping, type RelationProperty } from '../api/ontologyDesign.api'
import { cardinalities, cardinalityCode, cardinalityDescription, cardinalityLabel, directionLabel, directionSymbol, models, modelHelp, relationSource, sources, sourceHelp, confirmationMode, confirmations, confirmationHelp, supportsCardinality } from '../composables/relationDesign'
import { useLocalList } from '../composables/useLocalList'
import ListPagination from './ListPagination.vue'
import RelationJoinMapping from './RelationJoinMapping.vue'
import OntologyDraftConflict from './OntologyDraftConflict.vue'

const props = defineProps<{ draft: OntologyDraft; command: Edit }>()
const emit = defineEmits<{ close: []; saved: [draft: OntologyDraft, change: Command]; reviewed: [draft: OntologyDraft] }>()
const existing = props.command.action === 'update' ? props.draft.relations.find(r => r.key === props.command.key) : undefined
const form = ref({
  ...props.command, direction: existing?.direction || '', cardinality: cardinalityCode(props.command.cardinality || ''),
  forward_label: existing?.forward_label || '', reverse_label: existing?.reverse_label || '',
  forward_api: existing?.forward_api || '', reverse_api: existing?.reverse_api || '', timeline: !!existing?.timeline
})
const mapping = ref<RelationMapping>(existing?.mapping ? { ...existing.mapping } : { mode: 'unconfigured' })
const derived = !!existing && relationSource(existing) === 'derived'
const model = computed(() => mapping.value.mode === 'backing_object' ? 'backing_object' : 'ordinary')
const sourceMode = computed(() => derived ? 'derived' : mapping.value.mode)
const initialConfirmation = existing ? confirmationMode(existing) : 'unconfigured'
const confirmation = ref<Adjudication>(initialConfirmation)
const canSetPolicy = computed(() => props.draft.relation_axes && props.draft.relation_policy_enabled && !locked)
const sourceChoices = computed<RelationMapping['mode'][]>(() => props.draft.relation_axes
  ? ['foreign_key', 'join_table', 'manual', 'api'] : ['foreign_key', 'join_table'])
const locked = existing?.structure_lock || ((derived || existing?.discovery === 'explicit_human_only' || existing?.usages?.length)
  ? '此关系有规则或人工确认要求' : '')
const steps = ['关系建模','来源与确认','关系语义','核对保存']
const pattern = '[A-Za-z_][A-Za-z0-9_]{0,127}'
const idPattern = new RegExp('^' + pattern + '$')
const dialog = ref<HTMLDialogElement>()
const body = ref<HTMLElement>()
const join = ref<InstanceType<typeof RelationJoinMapping>>()
const step = ref(0)
const visitedMapping = ref(false)
const busy = ref(false)
const stale = ref(false)
const error = ref('')
const source = computed(() => props.draft.entities.find(e => e.key === form.value.source))
const target = computed(() => props.draft.entities.find(e => e.key === form.value.target))
const allowed = computed(() => model.value === 'backing_object' ? ['M:N'] : Object.keys(cardinalities))
const explanation = computed(() => cardinalityDescription(form.value.cardinality, source.value?.label || '起点对象', target.value?.label || '终点对象'))
function endpointError() {
  if (!source.value || !target.value) return '请选择关系两端的对象。'
  const { direction, cardinality } = form.value
  const compatible = direction === 'bidirectional' && direction === existing?.direction
  if (props.draft.relation_contract && !compatible && !['directed', 'undirected'].includes(direction)) {
    return locked ? '此关系已锁定，请先在完整模型包中补充方向。' : '请选择关系方向。'
  }
  if (!allowed.value.includes(cardinality)) {
    return locked ? '此关系已锁定，请先在完整模型包中补充数量关系。' : '请选择适用于当前关联方式的数量关系。'
  }
  return ''
}
function chooseModel(kind: keyof typeof models) {
  if (kind === model.value || locked) return
  const backing = kind === 'backing_object'
  mapping.value = { mode: backing ? 'backing_object' : 'unconfigured' }
  if (backing) form.value.cardinality = 'M:N'
  visitedMapping.value = false
}
function changeSource(mode: RelationMapping['mode']) {
  if (locked || mode === mapping.value.mode) return
  mapping.value = { mode }
  error.value = ''
  initializeMapping()
}
function initializeMapping() {
  const m = mapping.value
  if (!locked && m.mode === 'foreign_key' && source.value && target.value) {
    m.source_field ??= requiresKey(0) ? fkOptions(source.value,0)[0]?.key ?? '' : ''
    m.target_field ??= requiresKey(1) ? fkOptions(target.value,1)[0]?.key ?? '' : ''
  }
  if (!locked && m.mode === 'backing_object') {
    m.bridge_entity ??= ''
    m.source_link ??= ''
    m.target_link ??= ''
  }
}
function isKey(e: DesignEntity, key?: string) { return e.primary_keys.length === 1 && e.primary_keys[0] === key }
function requiresKey(i: number) { return form.value.cardinality === (i ? 'N:1' : '1:N') }
function scalar(t: string) {
  return ['string','text','integer','int','int64','long','float','double','number','decimal','money_fen','rate_bps','boolean','bool','date','datetime','timestamp','enum'].includes(t)
}
function fkOptions(e: DesignEntity, i: number) {
  return e.properties.filter(p => scalar(p.type) && (!requiresKey(i) || isKey(e, p.key)))
}
// Index only eligible legs. A model can contain thousands of objects and links.
const legIndex = computed(() => {
  const index = new Map<string, Map<string, DesignRelation[]>>()
  for (const r of props.draft.relations) {
    if (r.readonly || r.key === form.value.key || cardinalityCode(r.cardinality) !== 'N:1') continue
    const byTarget = index.get(r.source) ?? new Map<string, DesignRelation[]>()
    const links = byTarget.get(r.target) ?? []
    links.push(r)
    byTarget.set(r.target, links)
    index.set(r.source, byTarget)
  }
  return index
})
const legs = (bridge?: string, end?: string) => legIndex.value.get(bridge ?? '')?.get(end ?? '') ?? []
const bridges = computed(() => props.draft.entities.filter(e => {
  const left = legs(e.key, form.value.source)
  const right = legs(e.key, form.value.target)
  return left.length && right.length && (left !== right || left.length > 1)
}))
const mappingText = computed(() => {
  const m = mapping.value
  if (m.mode === 'foreign_key') return form.value.source + '.' + m.source_field + ' = ' + form.value.target + '.' + m.target_field
  if (m.mode === 'join_table') return m.dataset + ' · ' + m.source_field + ' → ' + m.target_field
  if (m.mode === 'backing_object') return m.bridge_entity + ' · ' + m.source_link + ' / ' + m.target_link
  return ''
})
watch(() => [form.value.source, form.value.target, form.value.cardinality], () => {
  mapping.value = { mode: mapping.value.mode }
  visitedMapping.value = false
})
function mappingError() {
  const a = source.value, b = target.value, m = mapping.value
  if (!a || !b) return '请重新选择有效的起点与终点。'
  if (!supportsCardinality(m.mode, form.value.cardinality)) return '请重新选择与数量关系相符的数据来源。'
  if (m.mode === 'unconfigured' && existing?.mapping && !props.draft.relation_axes) return '当前服务不支持清除数据来源，请重新选择。'
  if (m.mode === 'join_table') return join.value?.validate() ?? '请核对关联表。'
  if (m.mode === 'foreign_key') {
    const left = fkOptions(a,0).find(p => p.key === m.source_field)
    const right = fkOptions(b,1).find(p => p.key === m.target_field)
    if (!left || !right || left.type !== right.type) return '请选择两个类型相同的属性。'
    if (!isKey(a,left.key) && !isKey(b,right.key)) return '至少一端应为单字段主键。'
  }
  if (m.mode === 'backing_object' && (!legs(m.bridge_entity,a.key).some(r => r.key === m.source_link) ||
    !legs(m.bridge_entity,b.key).some(r => r.key === m.target_link) || m.source_link === m.target_link)) return '请选择两条有效且不同的多对一关系。'
  return ''
}

let rowId = 0
function newRow(p: RelationProperty) {
  return { ...p, id: ++rowId, choices: p.enum?.join('\n') ?? '', identity: existing?.identity_props?.includes(p.name) ?? false }
}
const rows = ref((existing?.relation_properties ?? []).map(newRow))
const fields = useLocalList(() => rows.value, () => existing?.key)
const types = Array.from(new Set(['string','text','int','int64','float','decimal','money_fen','rate_bps','boolean','date','datetime','enum',
  ...(props.draft.structs.length ? ['struct','struct[]'] : []), ...rows.value.map(p => p.type)]))
const identityProps = computed(() => {
  const keys = rows.value.filter(p => p.identity).map(p => p.name)
  const prior = existing?.identity_props ?? []
  return [...prior.filter(k => keys.includes(k)), ...keys.filter(k => !prior.includes(k))]
})
async function add() {
  rows.value.push(newRow({name:'', type:'string', required:false}))
  fields.reveal(rows.value.length - 1)
  await nextTick()
  body.value?.querySelector<HTMLInputElement>('[aria-label="属性标识 ' + rows.value.length + '"]')?.focus()
}
function resetType(p: ReturnType<typeof newRow>) {
  p.choices = ''
  delete p.enum
  delete p.struct_ref
  if (!scalar(p.type)) p.identity = false
}
function properties(): RelationProperty[] {
  return rows.value.map(p => ({
    name: p.name, type: p.type, description: p.description, required: !!p.required, struct_ref: p.struct_ref,
    enum: p.type === 'enum' && p.choices !== p.enum?.join('\n') ? p.choices.split('\n').map(v => v.trim()) : p.enum
  }))
}
function semanticError() {
  if (!form.value.key.trim() || !form.value.label?.trim()) return '请填写关系名称和标识。'
  if (!form.value.forward_label.trim() || !form.value.reverse_label.trim()) return '请分别填写正向名称和反向名称。'
  if (!existing && props.draft.relations.some(r => r.key === form.value.key)) return '关系标识已被使用，请换一个标识。'
  if (form.value.forward_api && form.value.forward_api === form.value.reverse_api) return '正向和反向 API 名称不能相同。'
  const names = new Set<string>()
  for (const [i, p] of properties().entries()) {
    if (!idPattern.test(p.name) || names.has(p.name) || (p.enum && (p.enum.includes('') || new Set(p.enum).size !== p.enum.length)) ||
      (['struct','struct[]'].includes(p.type) && !p.struct_ref)) {
      fields.reveal(i)
      return '请检查第 ' + (i + 1) + ' 个属性的标识、枚举选项或结构体引用。标识和选项不能重复。'
    }
    names.add(p.name)
  }
  return ''
}
function close() { if (!busy.value) emit('close') }
function reviewed(doc: OntologyDraft) {
  emit('reviewed', doc)
  stale.value = false
  error.value = ''
}
function go(i: number) {
  if (busy.value) return
  error.value = ''
  step.value = i
  if (i === 1) {
    visitedMapping.value = true
    initializeMapping()
  }
  if (body.value) body.value.scrollTop = 0
}
async function advance() {
  if (busy.value || (stale.value && step.value === 3)) return
  error.value = ''
  if (step.value === 0 || step.value === 3) error.value = endpointError()
  if (!error.value && !locked && (step.value === 1 || step.value === 3)) error.value = mappingError()
  if (!error.value && (step.value === 2 || step.value === 3)) error.value = semanticError()
  if (error.value) return
  if (step.value < 3) return go(step.value + 1)
  busy.value = true
  try {
    const edit: Edit = {
      ...form.value,
      mapping: locked ? existing?.mapping : mapping.value.mode !== 'unconfigured' || existing?.mapping ? mapping.value : undefined,
      adjudication_mode: canSetPolicy.value && confirmation.value !== initialConfirmation ? confirmation.value : undefined,
      relation_properties: properties(), identity_props: identityProps.value,
      cardinality: existing && cardinalityCode(existing.cardinality) === form.value.cardinality ? existing.cardinality : form.value.cardinality
    }
    const saved = await saveOntologyDraft(props.draft, edit)
    emit('saved', saved, edit)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存失败，请核对后重试。'
    stale.value = e instanceof DesignError && [404,409].includes(e.status)
  } finally {
    busy.value = false
  }
}
onMounted(() => dialog.value?.showModal())
</script>

<style scoped>
dialog { position: fixed; inset: 0; margin: auto; padding: 0; width: min(718px,95vw); max-width: 95vw; max-height: 94dvh; background: var(--panel); color: var(--ink); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 24px 90px #0003; }
dialog::backdrop { background: #0f172a65; }
form { display: grid; grid-template-columns: minmax(0,1fr); grid-template-rows: auto auto minmax(0,1fr) auto; max-height: 92dvh; font-size: 13px; }
header, footer, .row { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 10px; }
header { padding: 18px 24px 12px; }
h2, p, dl { margin: 0; }
h2 { font-size: 20px; }
ol { margin: 0; padding: 0 22px; list-style: none; display: grid; grid-template-columns: repeat(4,1fr); border-bottom: 1px solid var(--line); }
small, p, dt { color: var(--muted); font-size: 12px; font-weight: 400; }
ol button { width: 100%; min-height: 42px; color: var(--muted); border: 0; border-bottom: 2px solid transparent; border-radius: 0; padding: 4px; }
[aria-current=step] button { color: var(--blue); border-color: currentColor; font-weight: 650; opacity: 1; }
.body { overflow-y: auto; padding: 20px 24px; overflow-wrap: anywhere; }
fieldset { display: grid; min-width: 0; grid-template-columns: minmax(0,1fr); padding: 0; border: none; margin: 0; gap: 14px; }
legend { font-size: 15px; font-weight: 600; padding: 0 0 12px; }
.pair { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 12px; }
button, input, select, textarea { font: inherit; color: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 6px; padding: 8px 10px; }
input:not([type=checkbox]), select, textarea { min-width: 0; width: 100%; box-sizing: border-box; }
button { cursor: pointer; }
button:disabled, :disabled { cursor: default; opacity: .7; }
button:hover:not(:disabled), button[aria-pressed=true] { color: var(--blue); border-color: var(--blue); }
button[aria-pressed=true] { background: var(--accent-soft); }
:focus-visible { outline: 2px solid var(--blue); outline-offset: 1px; }
ol button:disabled { opacity: 1; }
.axes { align-items: start; }
.axes small { line-height: 1.55; }
.choices button { display: grid; text-align: left; gap: 3px; padding: 12px; }
label { display: grid; gap: 5px; min-width: 0; }
.example, .attribute { border-radius: 6px; background: var(--paper-2); padding: 12px; }
.attribute { display: grid; gap: 10px; }
.attribute .row { align-items: end; }
.grow { flex: 1 1 125px; }
.check { display: flex; align-items: center; min-height: 36px; }
dl { display: grid; grid-template-columns: max-content minmax(0,1fr); gap: 10px 20px; }
dd { margin: 0; }
footer { padding: 14px 24px; justify-content: flex-end; border-top: 1px solid var(--line); }
footer .error { width: 100%; max-height: 10dvh; overflow: auto; overflow-wrap: anywhere; }
.error { color: var(--danger); }
button.primary, button.primary:hover:not(:disabled) { background: #205ccc; border-color: #205ccc; color: white; min-width: 86px; }
@media(max-width: 560px) {
  header, footer, .body { padding: 12px 14px; }
  ol { padding: 0 8px; font-size: 12px; }
  .pair { grid-template-columns: minmax(0,1fr); gap: 8px; }
  .choices { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .choices button { padding: 8px; }
}
</style>
