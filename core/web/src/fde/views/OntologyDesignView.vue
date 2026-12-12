<template>
  <section class="studio" aria-label="本体管理">
    <header class="bar">
      <div>
        <div class="crumb">{{ draft?.domain || '模型定义' }} <span v-if="draft">{{ draft.version }} · 生效模型 <code :title="draft.base">{{ draft.base.slice(0, 8) }}</code></span></div>
        <div class="title">
          <h1 v-if="!selected">{{ kind === 'struct' ? '结构体' : nouns[kind] + '类型' }}</h1>
          <button v-else type="button" class="text back" @click="setSelection(kind)">← 返回{{ nouns[kind] }}列表</button>
          <span v-if="draft" class="badge" :class="{ changed: draft.dirty }">
            {{ draft.can_write ? (draft.dirty ? '未发布' : '与生效模型一致') : '只读' }}
          </span>
        </div>
      </div>
      <div class="toolbar">
        <button :disabled="loading" @click="load()">刷新</button>
        <button v-if="draft?.can_write" :disabled="loading || downloading" @click="download">
          {{ downloading ? '导出中…' : '导出草稿 YAML' }}
        </button>
        <button v-if="!selected && draft?.can_write && (kind !== 'struct' || draft.structs.length)" class="primary" :disabled="loading || (kind === 'relation' && !canCreateRelation)" @click="create(kind)">
          ＋ 新建{{ nouns[kind] }}
        </button>
      </div>
    </header>
    <div v-if="error" role="alert" class="notice warn">{{ error }}</div>
    <div v-if="loading" class="notice" role="status">正在读取服务端草稿…</div>
    <template v-if="draft">
      <div class="status">
        <span>共享草稿 · 修订 <b>{{ draft.revision }}</b>　同一租户内共享，保存和导出不影响生效本体。</span>
        <button v-if="draft.dirty" class="text" @click="showChanges = !showChanges" :aria-expanded="showChanges">
          {{ showChanges ? '收起改动' : '查看改动' }} · {{ changes.length }}
        </button>
      </div>
      <div v-if="showChanges && draft.dirty" class="changes">
        <span v-for="c in changePage.items" :key="c">{{ c }}</span>
        <button v-if="draft.can_write" class="text red" @click="editor = { action: 'reset' }">重置共享草稿</button>
      </div>
      <ListPagination v-if="showChanges && draft.dirty" v-bind="changePage.controls" label="草稿改动分页" />
      <div class="workspace">
        <section v-if="!selected" class="catalog" :class="{ relations: kind === 'relation' }" aria-label="本体定义目录">
          <div class="catalog-bar">
            <label class="catalog-search">
              <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg>
              <input ref="searchBox" v-model="filters[kind]" type="search" :placeholder="kind === 'relation' ? '搜索关系、两端对象或 API 名称' : '搜索名称或标识'" aria-label="搜索名称或标识" />
            </label>
            <template v-if="kind === 'relation'">
              <select v-model="filters.links.model" aria-label="按关系建模筛选">
                <option value="">全部建模方式</option>
                <option v-for="(name, key) in models" :key="key" :value="key">{{ name }}</option>
              </select>
              <select v-model="filters.links.source" aria-label="按数据来源筛选">
                <option value="">全部数据来源</option>
                <option v-for="(name, key) in sources" :key="key" :value="key">{{ name }}</option>
              </select>
              <select v-model="filters.links.confirmation" aria-label="按确认机制筛选">
                <option value="">全部确认机制</option>
                <option v-for="(name, key) in confirmations" :key="key" :value="key">{{ name }}</option>
              </select>
              <select v-model="filters.links.status" aria-label="按关系状态筛选">
                <option value="">全部状态</option>
                <option v-for="state in ['阻止发布','来源 0 行','样本通过','已定义','待补定义','可编辑','结构锁定','只读']" :key="state">{{ state }}</option>
              </select>
              <button v-if="hasFilters" class="text" @click="clearLinkFilters">清除筛选</button>
            </template>
            <span class="muted" role="status">{{ hasFilters ? '匹配' : '共' }} {{ visible.length }} 项</span>
          </div>
          <div v-if="kind === 'relation'" class="quantities" role="group" aria-label="按数量关系筛选">
            <span>数量关系</span>
            <button v-for="choice in quantityFilters" :key="choice.value" type="button"
              :aria-pressed="filters.links.cardinality === choice.value" @click="filters.links.cardinality = choice.value">
              {{ choice.label }} <small>{{ choice.count }}</small>
            </button>
            <button v-if="blockedLinks" class="blocked-filter" type="button"
              :aria-pressed="filters.links.status === '阻止发布'" @click="toggleBlocked">
              来源检查未通过 {{ blockedLinks }} 项
            </button>
          </div>
          <p v-if="kind === 'relation' && draft.can_write && !canCreateRelation" class="notice">{{ upgradeNotice }}</p>
          <p v-if="selectionNotice" class="notice" role="status">{{ selectionNotice }}</p>
          <div v-if="visible.length" class="items">
            <div class="columns" aria-hidden="true">
              <span>{{ nouns[kind] }}名称</span>
              <span>{{ kind === 'entity' ? '主键' : kind === 'relation' ? '起点与终点' : '来源' }}</span>
              <span>{{ kind === 'entity' ? '属性' : kind === 'relation' ? '数量关系' : '字段' }}</span>
              <template v-if="kind === 'relation'">
                <span>关系建模</span><span>数据来源</span><span>确认机制</span>
              </template>
              <span>{{ kind === 'entity' ? '关联关系' : kind === 'relation' ? '状态' : '引用位置' }}</span>
            </div>
            <button v-for="(item, i) in catalogPage.items" :key="item.key + ':' + i" type="button" class="item"
              :data-index="catalogPage.offset + i" @click="openFromList(item, catalogPage.offset + i, $event)">
              <span class="name"><strong>{{ item.label }}</strong><span v-if="item.changed" class="badge changed">已修改</span><code v-if="item.key !== item.label">{{ item.key }}</code></span>
              <template v-if="'properties' in item">
                <code>{{ item.primary_keys.join(' + ') || '未指定' }}</code>
                <span>{{ item.properties.length }} 个属性</span>
                <span>{{ relationCounts.get(item.key) || 0 }} 条关系</span>
              </template>
              <template v-else-if="'cardinality' in item">
                <span class="ends">{{ endpoint(item, 'source') }} <span :aria-label="directionLabel(item.direction)">{{ directionSymbol(item.direction) }}</span> {{ endpoint(item, 'target') }}
                  <small>{{ directionLabel(item.direction) }}</small></span>
                <span :class="{ multiplicity: !!item.cardinality }">{{ cardinalityLabel(item.cardinality) }}</span>
                <span class="model-kind">{{ models[relationModel(item)] }}</span>
                <span class="source-kind" :class="{ bindable: item.can_bind_source && !item.mapping && draft.can_write }"
                  :title="item.source_check?.detail || sourceHelp[relationSource(item)]">{{ item.can_bind_source && !item.mapping && draft.can_write ? '配置关联表' : sources[relationSource(item)] }}</span>
                <span class="policy-kind" :title="confirmationHelp[confirmationMode(item)]">{{ confirmations[confirmationMode(item)] }}</span>
                <span class="link-state" :title="item.source_check?.detail">{{ relationStatus(item) }}<small>{{ item.readonly && item.can_bind_source && draft.can_write ? '结构只读' : access(item) }}</small></span>
              </template>
              <template v-else>
                <span>{{ item.builtin ? '内置 · 只读' : '自定义' }}</span>
                <span>{{ item.fields.length }} 个字段</span>
                <span>{{ item.references.length }} 处引用</span>
              </template>
              <svg class="arrow-icon" aria-hidden="true" viewBox="0 0 16 16"><path d="m6 3 5 5-5 5" /></svg>
            </button>
            <ListPagination v-bind="catalogPage.controls" :label="nouns[kind] + '目录分页'" />
          </div>
          <div v-else class="empty" role="status">
            <template v-if="hasFilters">
              <p>没有匹配的定义。</p>
            </template>
            <p v-else-if="kind === 'entity'">暂无对象类型。{{ draft.can_write ? '可从「新建对象」开始，先定义一条记录代表什么，再指定主键和属性。' : '' }}</p>
            <p v-else>暂无{{ nouns[kind] }}。</p>
          </div>
        </section>
        <article v-else class="details">
          <div class="summary">
            <div class="row">
              <div>
                <div class="crumb">{{ kind === 'struct' ? (struct?.builtin ? '内置结构体 · 只读' : '自定义结构体') : nouns[kind] + '类型' }} <span v-if="selected.changed" class="badge changed">草稿已改动</span></div>
                <h2 ref="detailHeading" tabindex="-1">{{ selected.label }}</h2>
                <code>{{ selected.key }}</code>
              </div>
              <div v-if="draft.can_write && !relation?.readonly && !struct?.builtin" class="toolbar">
                <button @click="editSelected">编辑{{ nouns[kind] }}</button>
                <button v-if="!struct?.references.length && !relation?.structure_lock" class="red" @click="remove(kind, selected)">删除</button>
              </div>
            </div>
            <p class="description">{{ selected.description || '尚未填写业务说明' }}</p>
            <div v-if="entity" class="identity">
              <span>主键　<code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code></span>
              <span v-if="entity.primary_display">标题属性　<code>{{ entity.primary_display }}</code></span>
              <span v-if="entity.data_source">逻辑来源　<code>{{ entity.data_source }}</code></span>
            </div>
          </div>

          <template v-if="entity">
            <div class="section-head">
              <h3>属性 <span>{{ entity.properties.length }}</span></h3>
              <button v-if="draft.can_write" class="text" @click="create('property')">＋ 新增属性</button>
            </div>
            <div class="table-wrap">
              <table aria-label="对象属性">
                <thead><tr><th>名称与标识</th><th v-if="entity.data_source">来源列</th><th>类型</th><th>约束</th><th v-if="draft.can_write">操作</th></tr></thead>
                <tbody v-for="p in detailProps.items" :key="p.key">
                  <tr>
                    <td>
                      <strong>{{ p.label }}</strong><code v-if="p.key !== p.label">{{ p.key }}</code>
                      <p v-if="p.description">{{ p.description }}</p>
                    </td>
                    <td v-if="entity.data_source"><code>{{ p.source_column || '未映射' }}</code></td>
                    <td>
                      <button v-if="p.type === 'struct'" class="text struct-toggle" type="button"
                        :aria-expanded="expandedProperty === p.key" :aria-controls="'struct-fields-' + p.key"
                        :aria-label="(p.struct_ref || '结构体') + ' 子字段 · ' + p.key"
                        @click="expandedProperty = expandedProperty === p.key ? undefined : p.key">
                        <svg aria-hidden="true" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6"><path d="m6 3 5 5-5 5" /></svg>
                        {{ p.struct_ref || '未解析' }}
                      </button>
                      <button v-else-if="p.struct_ref" class="text" @click="openDefinition('struct', p.struct_ref)">{{ p.struct_ref }}{{ p.type === 'struct[]' ? '[]' : '' }}</button>
                      <code v-else>{{ p.type }}</code>
                    </td>
                    <td><span v-if="entity.primary_keys.includes(p.key)" class="badge">主键</span>
                      <span v-else>{{ p.required ? '必填' : '可选' }}</span>
                      <span v-if="p.key === entity.primary_display" class="badge changed">标题</span></td>
                    <td v-if="draft.can_write">
                      <button class="text" :aria-label="'编辑属性 ' + p.key" @click="editProperty(p)">编辑</button>
                      <button v-if="!entity.primary_keys.includes(p.key) && !p.source_column && p.key !== entity.primary_display" class="text red"
                        :aria-label="'删除属性 ' + p.key" @click="remove('property', p)">删除</button>
                    </td>
                  </tr>
                  <tr v-if="p.type === 'struct'" v-show="expandedProperty === p.key" :id="'struct-fields-' + p.key" class="struct-row">
                    <td :colspan="propertyColumnCount">
                      <StructFieldSummary v-if="expandedProperty === p.key" :definition="draft.structs.find(s => s.key === p.struct_ref)"
                        :reference="p.struct_ref" :required="p.required">
                        <button type="button" class="text" @click="openDefinition('struct', p.struct_ref)">查看定义</button>
                      </StructFieldSummary>
                    </td>
                  </tr>
                </tbody>
                <tbody v-if="!entity.properties.length"><tr><td :colspan="propertyColumnCount" class="empty">暂无属性</td></tr></tbody>
              </table>
            </div>
            <ListPagination v-bind="detailProps.controls" label="对象属性分页" />
            <div class="section-head">
              <h3>关联关系 <span>{{ connected.length }}</span></h3>
              <button v-if="draft.can_write" class="text" :disabled="!canCreateRelation" @click="create('relation')">＋ 新建关系</button>
            </div>
            <p v-if="draft.can_write && !canCreateRelation" class="notice">{{ upgradeNotice }}</p>
            <div class="linked">
              <button v-for="(r, index) in detailLinks.items" :key="r.key + index" @click="openDefinition('relation', r.key, r)">
                <strong>{{ r.label }}</strong><span>{{ endpoint(r, 'source') }} {{ directionSymbol(r.direction) }} {{ endpoint(r, 'target') }}　{{ cardinalityLabel(r.cardinality) }}</span>
              </button>
              <p v-if="!connected.length" class="muted">还没有与此对象关联的关系。</p>
            </div>
            <ListPagination v-bind="detailLinks.controls" label="关联关系分页" />
          </template>
          <template v-if="struct">
            <div class="section-head"><h3>字段 <span>{{ struct.fields.length }}</span></h3></div>
            <div class="table-wrap">
              <table aria-label="结构体字段">
                <thead><tr><th>标识与说明</th><th>类型</th><th>约束</th></tr></thead>
                <tbody>
                  <tr v-for="f in detailFields.items" :key="f.key">
                    <td><strong>{{ f.key }}</strong><p v-if="f.description">{{ f.description }}</p></td>
                    <td>
                      <button v-if="f.struct_ref" class="text" @click="openDefinition('struct', f.struct_ref)">{{ f.struct_ref }}{{ f.type === 'struct[]' ? '[]' : '' }}</button>
                      <code v-else>{{ f.type }}</code>
                    </td>
                    <td>{{ f.required ? '必填' : '可选' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <ListPagination v-bind="detailFields.controls" label="结构体字段分页" />
            <div class="section-head"><h3>引用位置 <span>{{ struct.references.length }}</span></h3></div>
            <div class="linked">
              <code v-for="(ref, i) in detailRefs.items" :key="i">{{ ref }}</code>
              <p v-if="!struct.references.length" class="muted">暂无引用。可在对象的「新增属性」中选择此结构体。</p>
              <p v-else-if="!struct.builtin" class="muted">引用期间可补充可选字段和修改说明。删除前请先解除引用。</p>
            </div>
            <ListPagination v-bind="detailRefs.controls" label="结构体引用分页" />
          </template>
          <RelationDetails v-if="relation" ref="relationDetails" :relation="relation" :draft="draft"
            @saved="onSaved($event, { kind: 'relation', action: 'update', key: relation.key })"
            @entity="openDefinition('entity', $event)" @relation="openDefinition('relation', $event.key, $event)" />
        </article>
      </div>
      <ObjectTypeWizard v-if="draft.object_wizard && editor?.action === 'create' && editor.kind === 'entity'"
        :draft="draft" @close="editor = null" @saved="onSaved" @reviewed="onReviewed" />
      <RelationWizard v-else-if="draft.relation_design && editor && editor.action !== 'reset' && editor.kind === 'relation' && editor.action !== 'delete'"
        :draft="draft" :command="editor" @close="editor = null" @saved="onSaved" @reviewed="onReviewed" />
      <OntologyDesignEditor v-else-if="editor" :draft="draft" :command="editor" @close="editor = null"
        @saved="onSaved" @reviewed="onReviewed" />
    </template>
  </section>
</template>

<script setup lang="ts">
import RelationDetails from '../components/RelationDetails.vue'
import RelationWizard from '../components/RelationWizard.vue'
import { cardinalities, cardinalityFilterKey, cardinalityLabel, directionLabel, directionSymbol, endpointKeys, models, relationModel, relationSource, relationStatus, sources, sourceHelp, confirmationMode, confirmations, confirmationHelp } from '../composables/relationDesign'
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import OntologyDesignEditor from '../components/OntologyDesignEditor.vue'
import ObjectTypeWizard from '../components/ObjectTypeWizard.vue'
import StructFieldSummary from '../components/StructFieldSummary.vue'
import { catalogFiltersKey, definitionCategory, definitionCountsKey, emptyCatalogFilters } from '../composables/ontologyNavigation'
import { draftSelectionKey } from '../composables/draftSelection'
import { DesignError, downloadOntologyDraft, getOntologyDraft, type Command, type Definition, type DesignEntity, type DesignRelation, type DesignStruct,
  type DesignProperty, type Kind, type OntologyDraft } from '../api/ontologyDesign.api'

type CatalogKind = Exclude<Kind, 'property'>
type Entry = DesignEntity | DesignRelation | DesignStruct
const nouns = { entity: '对象', relation: '关系', struct: '结构体' }
const route = useRoute()
const router = useRouter()
const message = useMessage()
const draftSelection = inject(draftSelectionKey)
const draft = shallowRef<OntologyDraft>()
const counts = inject(definitionCountsKey)
watch(draft, doc => {
  if (counts) counts.value = doc
    ? { entity: doc.entities.length, relation: doc.relations.length, struct: doc.structs.length }
    : undefined
})
const selected = shallowRef<Entry>()
const expandedProperty = ref<string>()
const kind = ref<CatalogKind>(definitionCategory(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const searchBox = ref<HTMLInputElement>()
const detailHeading = ref<HTMLElement>()
let lastRow: { kind: CatalogKind; key: string; index: number; scroll: number } | undefined
const loading = ref(false)
const downloading = ref(false)
const error = ref('')
const editor = ref<Command | null>(null)
const showChanges = ref(false)
const selectionNotice = ref('')
let active = true
onBeforeUnmount(() => {
  active = false
  if (counts) counts.value = undefined
  if (draftSelection) draftSelection.value = undefined
})
const entity = computed(() => selected.value && 'properties' in selected.value ? selected.value : undefined)
const propertyColumnCount = computed(() => 3 + Number(!!entity.value?.data_source) + Number(!!draft.value?.can_write))
watch(expandedProperty, async key => {
  if (!key) return
  await nextTick()
  document.getElementById('struct-fields-' + key)?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
})
const relation = computed(() => selected.value && 'cardinality' in selected.value ? selected.value : undefined)
const ambiguousRelation = computed(() => !!relation.value && draft.value?.relations.filter(r => r.key === relation.value?.key).length !== 1)
const struct = computed(() => selected.value && 'fields' in selected.value ? selected.value : undefined)
const canCreateRelation = computed(() => !!(draft.value?.relation_design && draft.value.relation_contract))
const upgradeNotice = '当前服务无法保存完整的关系方向与双向名称。请升级本体服务后再新建关系。'
const quantityFilters = computed(() => {
  const links = matchingLinks.value
  const counts = new Map<string, number>()
  for (const link of links) {
    const code = cardinalityFilterKey(link.cardinality)
    counts.set(code, (counts.get(code) ?? 0) + 1)
  }
  const options = [{ value: '', label: '全部', count: links.length },
    ...Object.keys(cardinalities).map(value => ({ value, label: cardinalityLabel(value), count: counts.get(value) ?? 0 }))]
  if (counts.has('unset') || filters.links.cardinality === 'unset') {
    options.push({ value: 'unset', label: '待补数量关系', count: counts.get('unset') ?? 0 })
  }
  return options
})
const connected = computed(() => draft.value?.relations.filter(r =>
  [r.source, r.target].some(side => side.split(' / ').includes(entity.value?.key ?? ''))) ?? [])
const changes = computed(() => {
  const d = draft.value
  if (!d) return []
  return [
    ...d.entities.filter(e => e.changed).map(e => '对象 · ' + e.label),
    ...d.relations.filter(r => r.changed).map(r => '关系 · ' + r.label),
    ...d.structs.filter(s => s.changed).map(s => '结构体 · ' + s.label),
    ...d.removed_structs.map(k => '已删除结构体 · ' + k),
    ...d.removed_entities.map(k => '已删除对象 · ' + k),
    ...d.removed_relations.map(k => '已删除关系 · ' + k)
  ]
})
const list = (which: CatalogKind): Entry[] => (which === 'struct' ? draft.value?.structs : which === 'entity' ? draft.value?.entities : draft.value?.relations) ?? []
const entityLabels = computed(() => new Map(draft.value?.entities.map(e => [e.key, e.label])))
const endpoint = (r: DesignRelation, side: 'source' | 'target') =>
  endpointKeys(r, side).map(k => entityLabels.value.get(k) ?? k).join(' / ')
const access = (r: DesignRelation) => r.readonly || !draft.value?.can_write ? '只读' : r.structure_lock ? '结构锁定' : '可编辑'
const hasFilters = computed(() => !!filters[kind.value].trim() || (kind.value === 'relation' && Object.values(filters.links).some(Boolean)))
function clearLinkFilters() {
  filters.relation = ''
  filters.links = emptyCatalogFilters().links
}
const blockedLinks = computed(() => draft.value?.relations.filter(r => r.source_check?.status === 'blocked').length)
function toggleBlocked() {
  const on = filters.links.status === '阻止发布'
  clearLinkFilters()
  if (!on) filters.links.status = '阻止发布'
}
const matchingLinks = computed(() => {
  const term = filters.relation.trim().toLowerCase()
  const { model, source, confirmation, status } = filters.links
  return (draft.value?.relations ?? []).filter(item => {
    if (model && model !== relationModel(item)) return false
    if (source && source !== relationSource(item)) return false
    if (confirmation && confirmation !== confirmationMode(item)) return false
    if (status && status !== relationStatus(item) && status !== access(item)) return false
    return !term || [item.label, item.key, item.source, item.target, endpoint(item, 'source'), endpoint(item, 'target'),
      item.forward_label, item.reverse_label, item.forward_api, item.reverse_api, cardinalityLabel(item.cardinality),
      item.mapping?.dataset, models[relationModel(item)], sources[relationSource(item)], confirmations[confirmationMode(item)]].join(' ').toLowerCase().includes(term)
  })
})
const visible = computed<Entry[]>(() => {
  if (kind.value === 'relation') {
    const code = filters.links.cardinality
    return code ? matchingLinks.value.filter(item => code === cardinalityFilterKey(item.cardinality)) : matchingLinks.value
  }
  const term = filters[kind.value].trim().toLowerCase()
  return list(kind.value).filter(item => (item.label + ' ' + item.key).toLowerCase().includes(term))
})
function pageFor(category: CatalogKind) {
  return useLocalList(() => category === kind.value ? visible.value : [],
    () => category === 'relation' ? JSON.stringify([filters.relation, filters.links]) : filters[category], () => filters.pages[category])
}
const catalogs = { entity: pageFor('entity'), relation: pageFor('relation'), struct: pageFor('struct') }
const catalogPage = computed(() => catalogs[kind.value])
const changePage = useLocalList(() => changes.value, () => draft.value?.revision)
const detailProps = useLocalList(() => entity.value?.properties ?? [], () => entity.value?.key)
const detailLinks = useLocalList(() => connected.value, () => entity.value?.key)
const detailFields = useLocalList(() => struct.value?.fields ?? [], () => struct.value?.key)
const detailRefs = useLocalList(() => struct.value?.references ?? [], () => struct.value?.key)
watch([() => entity.value?.key, () => route.query.focusProperty], ([owner, field]) => {
  if (field && owner === route.query.copilotEntity) {
    detailProps.reveal(entity.value?.properties.findIndex(p => p.key === field) ?? -1)
  }
}, { flush: 'post' })


const relationCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const r of draft.value?.relations ?? []) {
    for (const key of new Set([...r.source.split(' / '), ...r.target.split(' / ')])) {
      counts.set(key, (counts.get(key) ?? 0) + 1)
    }
  }
  return counts
})

const relationDetails = ref<InstanceType<typeof RelationDetails>>()
async function openFromList(item: Entry, index: number, event: MouseEvent) {
  const configure = event.target instanceof Element && event.target.classList.contains('bindable')
  lastRow = { kind: kind.value, key: item.key, index, scroll: window.scrollY }
  openDefinition(kind.value, item.key, item)
  if (configure) {
    await nextTick()
    relationDetails.value?.configure()
  }
}

watch(selected, async (next, previous) => {
  if (loading.value || !draft.value || editor.value) return
  await nextTick()
  if (next) {
    if (previous && previous.key === next.key) return
    detailHeading.value?.focus({ preventScroll: true })
    window.scrollTo(0, 0)
  } else if (previous) {
    const row = lastRow?.kind === kind.value && visible.value[lastRow.index]?.key === lastRow.key ? lastRow : undefined
    const target = row && searchBox.value?.closest('.catalog')?.querySelector<HTMLButtonElement>('[data-index="' + row.index + '"]')
    window.scrollTo(0, row?.scroll ?? 0)
    const focusTarget = target ?? searchBox.value
    focusTarget?.focus({ preventScroll: true })
    lastRow = undefined
  }
})

function openDefinition(which: CatalogKind, key?: string, exact?: Entry) {
  if (exact) setSelection(which, exact, '', 'push')
  else select(which, key, 'push')
}

// Only deliberate navigation adds history. Refreshing, saving and normalising
// legacy actions must not reopen an editor when the user presses Back.
function select(which: CatalogKind, key?: string, history: 'push' | 'replace' = 'replace') {
  const matches = key ? list(which).filter(e => e.key === key) : []
  if (key && matches.length !== 1) {
    setSelection(which, undefined, '所选定义已删除或无法唯一定位，请在目录中重新选择。')
    return
  }
  setSelection(which, matches[0], '', history)
}

function setSelection(which: CatalogKind, entry?: Entry, notice = '', history: 'push' | 'replace' = 'replace') {
  expandedProperty.value = undefined
  if (notice) {
    filters[which] = ''
    if (which === 'relation') clearLinkFilters()
    lastRow = undefined
  }
  kind.value = which
  selectionNotice.value = notice
  selected.value = entry
  const id = entry?.key
  const ambiguous = ambiguousRelation.value
  if (draftSelection) {
    draftSelection.value = id && !ambiguous && which !== 'struct'
      ? { kind: which === 'entity' ? 'draft_entity' : 'draft_relation', id }
      : undefined
  }
  if (route.name === 'CognitiveOntologyDesign') {
    const location = { name: route.name, query: {
      ...route.query, add: undefined, property: undefined, edit: undefined,
      focusProperty: which === 'entity' && id && id === route.query.copilotEntity ? route.query.focusProperty : undefined,
      category: which, modelBase: draft.value?.base, copilotEntity: which === 'entity' ? id : undefined,
      copilotRelation: which === 'relation' && !ambiguous ? id : undefined,
      struct: which === 'struct' ? id : undefined
    } }
    void router[history](location)
  }
}

function routeSelection() {
  const { copilotEntity, copilotRelation, struct } = route.query
  const which = definitionCategory(route.query)
  return { which, id: which === 'struct' ? struct : which === 'entity' ? copilotEntity : copilotRelation }
}

watch(() => route.query, query => {
  if (route.name !== 'CognitiveOntologyDesign' || !draft.value) return
  const { which, id } = routeSelection()
  const request = query.add || query.edit || query.property
  const currentId = ambiguousRelation.value ? undefined : selected.value?.key
  if (!request && query.modelBase === draft.value.base && which === kind.value && id === currentId) return
  editor.value = null
  showRouteSelection(true)
})

// A legacy deep link can resolve to this same mounted view. Consume the
// requested action once and keep only the selected definition in the URL.
function showRouteSelection(openRequested: boolean) {
  const { add, edit, property, modelBase } = route.query
  const { which, id } = routeSelection()
  if (modelBase && modelBase !== draft.value?.base) {
    setSelection(which, undefined, '生效本体已切换，请在当前目录中重新选择定义。')
    return
  }
  if (Array.isArray(id)) {
    setSelection(which, undefined, selectionNotice.value || '请在当前目录中重新选择定义。')
    return
  }
  select(which, typeof id === 'string' ? id : undefined)
  if (!openRequested || !draft.value?.can_write || selectionNotice.value) return
  if (add === 'entity' || add === 'relation' || (add === 'struct' && draft.value.structs.length)) create(add)
  if (add === 'property' && id && entity.value?.key === id) create('property')
  if (edit === 'entity' && id && entity.value?.key === id) editSelected()
  if (property && entity.value) {
    const p = entity.value.properties.find(p => p.key === property)
    if (p) editProperty(p)
    else message.warning('草稿中未找到这条属性。')
  }
}

function create(which: Kind) {
  if (which === 'property' && !entity.value) return
  const fields = { action: 'create' as const, key: '', label: '', description: '' }
  if (which === 'entity') {
    editor.value = { ...fields, kind: which, primary_key: 'id', primary_type: 'string' }
  } else if (which === 'property') {
    editor.value = { ...fields, kind: which, owner: entity.value!.key, type: 'string', required: false }
  } else if (which === 'struct') {
    editor.value = { ...fields, kind: which, fields: [{ key: '', type: 'string', required: false, description: '' }] }
  } else {
    if (!canCreateRelation.value) {
      message.warning(upgradeNotice)
      return
    }
    if (!draft.value?.entities.length) {
      message.warning('请先创建一个对象。')
      return
    }
    editor.value = { ...fields, kind: which, source: entity.value?.key || '', target: '', cardinality: '' }
  }
}

function editSelected() {
  const current = selected.value
  if (!current) return
  const fields = { action: 'update' as const, key: current.key, label: current.label, description: current.description }
  if (struct.value) {
    editor.value = { ...fields, kind: 'struct', fields: struct.value.fields.map(f => ({ ...f })) }
    return
  }
  const r = relation.value
  editor.value = r ? { ...fields, kind: 'relation', source: r.source, target: r.target, cardinality: r.cardinality }
    : { ...fields, kind: 'entity' }
}

function editProperty(p: DesignProperty) {
  editor.value = { action: 'update', kind: 'property', owner: entity.value!.key, key: p.key, type: p.type,
    label: p.label, struct_ref: p.struct_ref, required: p.required, description: p.description }
}

function remove(which: Kind, item: Definition) {
  editor.value = { action: 'delete', kind: which, key: item.key, label: item.label,
    owner: which === 'property' ? entity.value?.key : undefined }
}

// Keep the editor mounted. Only a deliberate second save may submit the retained inputs.
function onReviewed(next: OntologyDraft) {
  draft.value = next
  if (selected.value) select(kind.value, selected.value.key)
}

function onSaved(next: OntologyDraft, change: Command) {
  draft.value = next
  editor.value = null
  showChanges.value = false
  const reset = change.action === 'reset'
  if (reset) select(kind.value, selected.value?.key)
  else if (change.kind === 'property') {
    select('entity', change.owner)
    if (entity.value?.properties.some(p => p.key === change.key && p.type === 'struct')) expandedProperty.value = change.key
  }
  else if (change.action === 'delete') setSelection(change.kind, undefined, '已从共享草稿删除该定义。请在目录中重新选择。')
  else {
    if (change.kind === 'relation' && hasFilters.value && !visible.value.some(r => r.key === change.key)) clearLinkFilters()
    select(change.kind, change.key)
    if (change.action === 'create' && change.kind === 'entity') {
      expandedProperty.value = entity.value?.properties.find(p => p.type === 'struct')?.key
    }
  }
  message.success((reset ? '共享草稿已重置' : '共享草稿已保存') + ' · 修订 ' + next.revision)
}

async function load(openRequested = false) {
  if (loading.value) return
  loading.value = true
  editor.value = null
  showChanges.value = false
  error.value = ''
  draft.value = undefined
  selected.value = undefined
  lastRow = undefined
  if (draftSelection) draftSelection.value = undefined
  try {
    const doc = await getOntologyDraft()
    if (!active || route.name !== 'CognitiveOntologyDesign') return
    if (filters.base !== doc.base) Object.assign(filters, emptyCatalogFilters(doc.base))
    draft.value = doc
    showRouteSelection(openRequested)
  } catch (reason) {
    error.value = reason instanceof DesignError && reason.status === 404
      ? '未找到生效本体。请确认服务已加载本体，再刷新以创建或编辑共享草稿。'
      : reason instanceof Error ? reason.message : '无法读取本体定义。'
  } finally {
    loading.value = false
  }
}

async function download() {
  if (!draft.value || downloading.value) return
  downloading.value = true
  try {
    await downloadOntologyDraft(draft.value)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '导出失败，请稍后重试。')
  } finally {
    downloading.value = false
  }
}

onMounted(() => load(true))
</script>

<style scoped>
.studio {
  --muted: #566579;
  --danger: #b63737;
  --blue: #2058bd;
  container-type: inline-size;
  box-sizing: border-box;
  min-height: 100vh;
  padding: clamp(14px, 2.2vw, 30px);
  background: var(--paper);
  color: var(--ink);
  font-size: 14px;
  line-height: 1.5;
}
html[data-theme="dark"] .studio {
  --muted: #b3bfd2;
  --danger: #ff9b97;
  --blue: #92baff;
  --paper: #101620;
  --panel: #192230;
  --paper-2: #141d2a;
  --ink: #e6edf6;
  --line: #344153;
  --accent-soft: #213656;
  color-scheme: dark;
}
h1,h2,h3,p { margin: 0; }
h1 { font-size: 25px; font-weight: 680; }
h2 { font-size: 22px; margin: 6px 0 1px; font-weight: 650; }
h3 { font-size: 15px; }
h3 span, .tabs b { margin-left: 5px; font-weight: 500; font-size: 12px; color: var(--muted); }
.bar, .row, .toolbar, .title, .status, .section-head, .changes { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.bar, .status, .row, .section-head { justify-content: space-between; }
.crumb, .status, .muted, .empty, small { font-size: 13px; color: var(--muted); }
.crumb { overflow-wrap: anywhere; }
.crumb span { margin-left: 5px; }
.status { margin: 12px 0 18px; min-height: 28px; }
.status b { color: var(--ink); }
code { font: 12px/1.6 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--muted); overflow-wrap: anywhere; }
.badge { display: inline-flex; padding: 3px 8px; border-radius: 5px; color: var(--muted); background: var(--paper-2); border: 1px solid var(--line); font-size: 12px; }
.changed { color: var(--blue); background: var(--accent-soft); border-color: transparent; }
button, input, select { font: inherit; line-height: 1.5; border: 1px solid var(--line); border-radius: 7px; padding: 7px 13px; background: var(--panel); color: var(--ink); }
button { cursor: pointer; font-size: 13px; font-weight: 550; }
button:hover:not(:disabled) { color: var(--blue); border-color: var(--blue); }
:focus-visible { outline: 2px solid var(--blue); outline-offset: -2px; }
button:disabled { cursor: default; }
.primary, button.primary:hover { border-color: #1f5ad1; color: #fff; background: #205ccc; }
button.primary:hover:not(:disabled) { background: #1a49a1; color: #fff; }
.text { border: 0; color: var(--blue); padding: 5px; background: transparent; }
.text:hover { text-decoration: underline; }
.red, .red:hover:not(:disabled) { color: var(--danger); }
.notice,.changes { margin: 12px 0; padding: 12px 16px; border: 1px solid var(--line); background: var(--panel); border-radius: 8px; font-size: 13px; }
.warn { color: var(--danger); }
.changes span { background: var(--paper-2); border-radius: 5px; padding: 4px 7px; overflow-wrap: anywhere; }
.overview { font-size: 13px; color: var(--blue); text-decoration: none; padding: 7px 4px; }
.overview:hover { text-decoration: underline; }
.back { font-size: 15px; padding-left: 0; }
.catalog, .details { min-width: 0; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; overflow: hidden; }
.catalog-bar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 20px; border-bottom: 1px solid var(--line); }
.catalog-search { position: relative; display: flex; align-items: center; width: min(320px, 72%); }
.catalog-search svg { position: absolute; left: 10px; width: 16px; height: 16px; stroke: var(--muted); fill: none; stroke-width: 1.8; }
.catalog-search input { font-size: 13px; padding-left: 33px; width: 100%; min-width: 0; box-sizing: border-box; }
.catalog .notice { margin: 12px 20px; }
.item, .columns { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1.45fr) minmax(80px, .8fr) minmax(80px, .8fr) 16px; gap: 16px; padding: 10px 22px; align-items: center; color: var(--muted); }
.columns { background: var(--paper-2); font-size: 12px; }
.item { text-align: left; width: 100%; min-height: 66px; font-weight: 400; border: 0; border-radius: 0; border-top: 1px solid var(--line); overflow-wrap: anywhere; }
button.item:hover:not(:disabled) { background: var(--paper-2); color: var(--muted); border-color: var(--line); }
.name strong { color: var(--ink); font-size: 14px; font-weight: 600; }
.name .badge { padding: 1px 5px; margin-left: 8px; }
.item:hover strong, .item:focus-visible strong { color: var(--blue); }
.arrow-icon { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.5; }
.summary h2:focus { outline: 0; }
.name code,td:first-child code { display: block; margin-top: 2px; }
.summary { padding: 22px 24px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
.description { white-space: pre-line; margin: 12px 0 0; color: var(--muted); }
.identity { display: flex; flex-wrap: wrap; gap: 10px 22px; font-size: 13px; margin-top: 15px; }
.identity code { color: var(--blue); background: var(--accent-soft); padding: 3px 6px; border-radius: 4px; }
.section-head { padding: 13px 22px; }
.table-wrap { overflow-x: auto; border-bottom: 1px solid var(--line); }
table { width: 100%; border-collapse: collapse; text-align: left; font-size: 13px; }
th, td { padding: 12px; vertical-align: middle; border-top: 1px solid var(--line); white-space: nowrap; }
th { font-weight: 500; background: var(--paper-2); color: var(--muted); font-size: 12px; padding-block: 9px; }
th:first-child,td:first-child { padding-left: 23px; }
td:first-child { white-space: normal; min-width: 110px; overflow-wrap: anywhere; }
td p { font-size: 12px; color: var(--muted); margin-top: 4px; }
th:last-child,td:last-child { text-align: right; padding-right: 19px; }
.struct-toggle { display: inline-flex; align-items: center; gap: 3px; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; }
.struct-toggle[aria-expanded="true"] svg { transform: rotate(90deg); }
.struct-row { scroll-margin-block: 16px; }
.struct-row td { border-top: 0; padding-block: 0 14px; white-space: normal; text-align: left; }
.linked { display: grid; padding: 0 22px 20px; gap: 8px; }
.linked button { font-weight: 400; text-align: left; display: flex; align-items: center; gap: 8px; justify-content: space-between; overflow-wrap: anywhere; }
.linked span { font-size: 12px; color: var(--muted); }
.empty { text-align: center; padding: 30px 12px; }
.relations .catalog-bar { flex-wrap: wrap; justify-content: flex-start; gap: 8px; }
.relations .catalog-search { flex: 1 1 220px; max-width: 420px; min-width: 0; }
.relations select { padding: 7px 8px; font-size: 13px; height: 36px; max-width: 142px; }
.relations .catalog-bar select:has(option:not([value=""]):checked) { border-color: var(--blue); color: var(--blue); }
.relations .catalog-bar .muted { margin-left: auto; }
.quantities { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; padding: 10px 20px; font-size: 13px; color: var(--muted); }
.quantities span { margin-right: 6px; }
.quantities .blocked-filter { margin-left: auto; color: var(--danger); }
.relations .bindable { color: var(--blue); }
.quantities button { padding: 5px 9px; }
.quantities small { margin-left: 4px; font-size: 12px; }
.quantities [aria-pressed=true] { background: var(--accent-soft); color: var(--blue); border-color: currentColor; }
.quantities [aria-pressed=true] small { color: inherit; }
.relations .ends span { color: var(--blue); }
.relations .ends small { display: block; font-size: 11px; }
button.primary:disabled, button.text:disabled { opacity: .6; }
.relations .name code { font-size: 11.5px; }
.multiplicity { font-weight: 550; color: var(--blue); font-variant-numeric: tabular-nums; }
.link-state small { display: block; font-size: 11px; }
@container (min-width: 930px) {
  .relations .item, .relations .columns {
    grid-template-columns: minmax(135px,1.4fr) minmax(160px,1.8fr) minmax(81px,.78fr) minmax(80px,.78fr) minmax(78px,.85fr) minmax(82px,.91fr) minmax(55px,.54fr) 12px;
    gap: 12px; padding-inline: 18px;
  }
}
@container (max-width: 929px) {
  .relations .catalog-search { flex-basis: 100%; max-width: none; }
  .relations .columns { display: none; }
  .relations .item { display: grid; grid-template-columns: minmax(120px,1.1fr) minmax(0,1.9fr) 96px 62px 12px; gap: 6px 12px; padding: 13px 16px; }
  .relations .ends { grid-column: 2; grid-row: 1; }
  .relations .name { grid-row: 1; }
  .relations .multiplicity { grid-column: 3; grid-row: 1; }
  .relations .link-state { grid-column: 4; grid-row: 1; }
  .relations .arrow-icon { grid-column: 5; grid-row: 1; }
  .relations .model-kind { grid-column: 1; }
  .relations .source-kind { grid-column: 2; }
  .relations .policy-kind { grid-column: 3 / 5; }
  .relations .model-kind, .relations .source-kind, .relations .policy-kind { font-size: 12px; }
  .relations .source-kind::before { content: "来源 · "; }
  .relations .policy-kind::before { content: "确认 · "; }
}
@container (max-width: 539px) {
  .quantities { padding-inline: 14px; }
  .quantities span { width: 100%; }
  .quantities button { font-size: 12px; padding: 5px 7px; }
  .relations .ends { width: 100%; }
  .relations .ends small { display: inline; margin-left: 6px; }
  .link-state small { display: inline; margin-left: 6px; }
  .relations select { flex: 1 0 45%; min-width: 0; max-width: calc(50% - 4px); font-size: 12px; padding-inline: 4px; }
  .relations .item { display: flex; padding: 14px 32px 14px 14px; }
  .relations .item .ends { order: 0; }
  .relations .link-state { width: 100%; }
}
@container (max-width: 710px) {
  .catalog-bar { padding: 12px 14px; }
  .bar .toolbar { gap: 6px; }
  .bar .toolbar button { padding-inline: 9px; }
  .item, .columns {
    grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr) 66px 70px 16px;
    gap: 10px;
    padding-inline: 14px;
  }
  .summary { padding: 16px; }
  .section-head { padding: 12px 14px; }
}
@container (max-width: 539px) {
  .columns { display: none; }
  .item { display: flex; flex-wrap: wrap; padding: 14px 34px 14px 14px; position: relative; gap: 6px 14px; font-size: 12px; }
  .name { width: 100%; }
  .arrow-icon { position: absolute; right: 12px; }
}
@container (max-width: 440px) {
  thead { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  table,tbody { display: block; }
  tr { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; padding: 12px 14px; border-top: 1px solid var(--line); }
  td,td:first-child,td:last-child { border: 0; padding: 0; }
  td:first-child { flex-basis: 100%; }
  td:last-child { margin-left: auto; }
  .struct-row { border-top: 0; padding-top: 0; }
  .linked button { flex-wrap: wrap; }
}
</style>
