<template>
  <section class="entity-workbench-page">
    <main class="workbench-main">
      <a class="back-link" href="#" @click.prevent="router.push({ name: 'CognitiveBusinessMap' })">← 返回对象列表</a>

      <header class="entity-header">
        <h1>{{ entityHeader.alias }} <span class="entity-code">{{ entityHeader.name }}</span></h1>
        <div class="semantic-row">
          <span class="semantic-label">同义词</span>
          <template v-if="entitySynonymEditing">
            <div class="semantic-editor">
              <span v-for="(tag, index) in entitySynonyms" :key="`${tag}-${index}`" class="semantic-tag">
                {{ tag }}
                <button type="button" class="semantic-remove" @click="removeEntitySynonym(index)">×</button>
              </span>
              <input v-model="entitySynonymDraft" class="semantic-add" placeholder="输入后回车添加" @keydown.enter.prevent="addEntitySynonym">
            </div>
            <button class="semantic-save" :disabled="savingEntitySemantics" @click="saveEntitySemantics">保存</button>
            <button class="semantic-cancel" @click="cancelEntitySynonymEdit">取消</button>
          </template>
          <template v-else>
            <div class="semantic-display">
              <span v-for="tag in entitySynonyms" :key="tag" class="semantic-tag readonly">{{ tag }}</span>
              <span v-if="!entitySynonyms.length" class="semantic-empty">暂无</span>
            </div>
            <button class="semantic-save" @click="startEntitySynonymEdit">编辑</button>
          </template>
          <span class="semantic-note">Backend 负责索引重建调度</span>
        </div>
        <p class="desc">{{ entityHeader.description }}</p>
        <div class="meta-row">
          <span>域: <strong>{{ entityHeader.domain }}</strong></span>
          <span>认知: <strong>{{ entityHeader.knowledgeCount }}</strong></span>
          <span>关联: <strong>{{ entityHeader.relationCount }}</strong></span>
          <span>来历: <strong>{{ entityHeader.sourcesSummary }}</strong></span>
        </div>
      </header>

      <div class="tabs">
        <span
          v-for="tab in tabs"
          :key="tab.key"
          :class="['tab', { active: activeTab === tab.key }]"
          @click="activeTab = tab.key">
          {{ tab.label }} ({{ tabCount(tab.key) }})
        </span>
        <span v-if="activeTab === 'cognition'" class="tab-action" @click="addKnowledgeVisible = true">+ 新增认知</span>
      </div>

      <!-- Pane: 认知 -->
      <div v-if="activeTab === 'cognition'" class="pane">
        <div class="know-list">
          <template v-for="group in knowledgeGroups" :key="group.systemKey || '_declared'">
            <!-- Group header -->
            <div :class="['know-group-header', { derived: !group.systemKey }]">
              <span class="kg-icon">{{ group.systemKey ? '🗄' : '◇' }}</span>
              <span class="kg-name">{{ group.systemAlias || '本体声明 / 引擎计算' }}</span>
              <span v-if="group.objectAlias" class="kg-object">{{ group.objectAlias }}</span>
              <span class="kg-meta">{{ group.schedule || '' }}{{ group.attrCount ? ` · ${group.attrCount} 项` : '' }}</span>
              <span v-if="group.identityMap" class="kg-pk">★ {{ Object.entries(group.identityMap).map(([k, v]) => `${k} → ${v}`).join(', ') }}</span>
            </div>
            <!-- Attr cards in this group -->
            <article
              v-for="card in group.cards"
              :key="card.key"
              :class="['know-card', { expert: card.isExpert }]">
              <div class="kc-center">
                <div class="kc-name">
                  <span v-if="card.label && card.label !== card.key" class="kc-alias">{{ card.label }}</span>
                  <span class="kc-key">{{ card.key }}</span>
                  <span :class="['kc-type-badge', { asset: card.type === 'asset_set' }]">{{ card.type }}</span>
                  <span :class="['kc-level-badge', card.level]">{{ card.level === 'instance' ? '实例级' : '类型级' }}</span>
                  <template v-if="editingAliasKey === card.key">
                    <input
                      :value="propertyAliasDrafts[card.key] ?? ''"
                      class="kc-alias-input"
                      placeholder="中文名，回车保存"
                      @input="setPropertyAliasDraft(card.key, ($event.target as HTMLInputElement).value)"
                      @keydown.enter.prevent="savePropertyAlias(card)"
                      @blur="editingAliasKey = ''">
                  </template>
                  <button v-else type="button" class="kc-alias-edit" @click="startAliasEdit(card)">{{ card.label && card.label !== card.key ? '改名' : '+ 中文名' }}</button>
                </div>
                <div v-if="card.description" class="kc-desc">{{ card.description }}</div>
                <div v-if="card.aiUsage" class="kc-usage"><strong>AI 用途:</strong> {{ card.aiUsage }}</div>
                <div v-if="savingPropertyKey === card.key" class="semantic-saving">保存中...</div>
                <div v-if="card.expertBlock" class="kc-expert-block">
                  <div class="kc-expert-quote">
                    <div class="kc-quote-text">"{{ card.expertBlock.quote }}"</div>
                    <div class="kc-quote-author">— {{ card.expertBlock.author }}</div>
                  </div>
                  <div class="kc-expert-status">确认: {{ card.expertBlock.confirmedBy }}</div>
                  <div class="kc-expert-version">表述记录: {{ card.expertBlock.versionCount }} 条</div>
                </div>
              </div>
              <div class="kc-syn">
                <span v-for="(tag, index) in card.synonyms" :key="`${tag}-${index}`" class="syn-tag">
                  {{ tag }}
                  <button type="button" class="syn-remove" @click="removePropertySynonym(card, index)">×</button>
                </span>
                <input
                  v-if="editingSynKey === card.key"
                  :value="propertySynonymDrafts[card.key] ?? ''"
                  class="syn-input"
                  placeholder="回车添加"
                  @input="setPropertySynonymDraft(card.key, ($event.target as HTMLInputElement).value)"
                  @keydown.enter.prevent="addPropertySynonym(card)"
                  @blur="editingSynKey = ''">
                <button v-else type="button" class="syn-add" @click="editingSynKey = card.key">+</button>
              </div>
              <div class="kc-right">
                <div class="kc-src-field">
                  <span>{{ card.source }}</span>
                </div>
                <span :class="['kc-tag', card.supplyKind]">{{ card.supplyKind }}</span>
              </div>
            </article>
          </template>
        </div>
      </div>
      <!-- Pane: 关联 -->
      <div v-else-if="activeTab === 'rel'" class="pane">
        <div class="rel-toolbar">
          <div>关系创建会直接完成连接定义；当前对象作为源对象锁定。</div>
          <div class="rel-toolbar-actions">
            <button
              v-if="relationCards.length > REL_COLLAPSE_THRESHOLD"
              type="button"
              class="mini-edit"
              @click="relExpanded = !relExpanded">
              {{ relExpanded ? '收起' : `展开全部 ${relationCards.length} 条` }}
            </button>
            <button class="mini-edit" @click="openCreateRelation">+ 创建关系</button>
          </div>
        </div>
        <div v-for="relation in visibleRelations" :key="relation.id" class="rel-card">
          <div class="rel-head">
            <span class="rel-direction">{{ relation.direction }}</span>
            <span class="rel-name">{{ relation.name }}</span>
            <span class="rel-target">{{ relation.target }}</span>
            <button class="mini-edit rel-edit" @click="startRelationEdit(relation)">编辑语义</button>
          </div>
          <div v-if="editingRelationId === relation.id" class="semantic-edit-panel rel-panel">
            <div class="semantic-field"><span>别名</span><input v-model="relationEditAlias" class="semantic-input"></div>
            <div class="semantic-field"><span>同义词</span><div class="semantic-editor compact"><span v-for="(tag, index) in relationEditSynonyms" :key="`${tag}-${index}`" class="semantic-tag">{{ tag }}<button type="button" class="semantic-remove" @click="removeRelationSynonym(index)">×</button></span><input v-model="relationSynonymDraft" class="semantic-add" placeholder="回车添加" @keydown.enter.prevent="addRelationSynonym"></div></div>
            <div class="semantic-actions"><button @click="cancelRelationEdit">取消</button><button :disabled="savingRelationSemantics" @click="saveRelationSemantics(relation)">保存</button></div>
          </div>
          <div v-else-if="relation.synonyms.length" class="kc-synonyms rel-synonyms"><span class="syn-label">同义词</span><span v-for="tag in relation.synonyms" :key="tag">{{ tag }}</span></div>
          <div v-if="relation.description" class="rel-desc">{{ relation.description }}</div>
          <div class="rel-meta">
            <span>基数: {{ relation.cardinality }}</span>
          </div>
        </div>
      </div>

      <!-- Pane: 判断 -->
      <div v-else-if="activeTab === 'logic'" class="pane">
        <div v-for="logic in logicCards" :key="logic.id" class="logic-card">
          <div class="logic-intent">{{ logic.intent }}</div>
          <div class="logic-desc">"{{ logic.description }}"</div>
          <div class="logic-meta">
            <span>Resolution: <strong>{{ logic.resolution }}</strong></span>
            <span>供给: {{ logic.supply }}</span>
            <span v-if="logic.relatedAction">关联行动: {{ logic.relatedAction }}</span>
          </div>
        </div>
      </div>

      <!-- Pane: 行动 -->
      <div v-else-if="activeTab === 'action'" class="pane">
        <div v-for="action in actionCards" :key="action.id" class="action-card">
          <div class="action-name">{{ action.name }}</div>
          <div class="action-desc">{{ action.description }}</div>
          <div class="action-meta">
            <span>Skill: {{ action.skill }}</span>
            <span class="action-bound">● {{ action.status }}</span>
            <span v-if="action.triggerSource">触发来源: {{ action.triggerSource }}</span>
          </div>
        </div>
      </div>

      <!-- Pane: 来历 -->
      <div v-else class="pane">
        <div class="supply-header">
          <div class="supply-title">来源图谱</div>
          <span class="tab-action" @click="addSourceVisible = true">+ 添加数据源</span>
        </div>

        <!-- Lineage: PK node + SVG lines + source cards -->
        <template v-if="lineageData">
          <div class="lineage-pk">
            <div class="lineage-pk-node">
              <span class="pk-star">★</span>
              <span class="pk-name">{{ lineageData.identity_field.key }}</span>
              <span class="pk-type">{{ lineageData.identity_field.type }} · {{ lineageData.identity_field.label }}</span>
            </div>
          </div>

          <svg v-if="lineageData.sources.length" class="lineage-lines" :viewBox="`0 0 ${lineageData.sources.length * 280} 50`" fill="none">
            <path
              v-for="(src, idx) in lineageData.sources"
              :key="src.key"
              :d="lineagePath(idx, lineageData.sources.length)"
              stroke="#B57A4E"
              stroke-width="1.5"
              fill="none" />
            <circle
              v-for="(src, idx) in lineageData.sources"
              :key="`dot-${src.key}`"
              :cx="lineageEndX(idx, lineageData.sources.length)"
              cy="48"
              r="3"
              fill="#B57A4E" />
          </svg>

          <div class="lineage-sources">
            <div
              v-for="source in lineageData.sources"
              :key="source.key"
              :class="['supply-card', { primary: source.is_primary }]">
              <div class="supply-head">
                <span class="supply-name">{{ source.name }}</span>
              </div>
              <div class="supply-desc">
                <strong>身份映射:</strong> {{ source.identity_map.source_field }} → {{ source.identity_map.target_field }}（{{ source.identity_map.label }}）<br>
                <strong>供给认知:</strong> {{ source.supplied_cognitions.join(', ') }} — {{ source.supplied_count }} 项<br>
                <strong>调度:</strong> {{ source.schedule }}{{ source.last_sync ? ` · 最近: ${source.last_sync}` : '' }}
              </div>
            </div>
          </div>
        </template>

        <div v-if="sourceGapText" class="supply-gap">{{ sourceGapText }}</div>
      </div>
    </main>

    <n-modal v-model:show="addKnowledgeVisible" preset="card" :title="`新增认知 · ${entityHeader.alias || entityType}`" style="width: 640px">
      <p>新增认知属性需要后端审批队列支持，当前版本仅展示入口。</p>
    </n-modal>

    <n-modal v-model:show="addSourceVisible" preset="card" title="添加数据源" style="width: 640px">
      <p>添加数据源绑定需要后端契约接口支持，当前版本仅展示入口。</p>
    </n-modal>
  </section>
</template>
<script setup lang="ts">
import { NModal, useMessage } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getEntityWorkbenchProjection,
  getLineageGraph,
  updateEntityTypeSemantics,
  updatePropertySemantics,
  updateRelationSemantics
} from '../api/businessMap.api'
import { BackendStateEnum } from '../types'
import type {
  EntityWorkbenchProjectionContract,
  LineageGraphContract,
  WorkbenchAttrContract,
  WorkbenchCognitionGroupContract
} from '../types'

interface KnowledgeCard {
  key: string
  label: string
  type: string
  level: 'instance' | 'type'
  levelDetail?: string | null
  description: string
  aiUsage: string
  source: string
  supplyKind: string
  isExpert: boolean
  synonyms: string[]
  suggestion?: string | null
  fileLink?: string
  expertBlock?: {
    quote: string
    author: string
    confirmedBy: string
    versionCount: number
  }
}

interface KnowledgeGroup {
  systemKey: string | null
  systemAlias: string | null
  objectKey: string | null
  objectAlias: string | null
  identityMap: Record<string, string> | null
  schedule: string | null
  attrCount: number
  cards: KnowledgeCard[]
}

interface RelationCard {
  id: string
  direction: '→' | '←'
  name: string
  alias?: string
  synonyms: string[]
  target: string
  cardinality: string
  description?: string
}

interface LogicCard {
  id: string
  intent: string
  description: string
  resolution: string
  supply: string
  relatedAction?: string
}

interface ActionCard {
  id: string
  name: string
  description: string
  skill: string
  status: 'bound' | 'unbound'
  triggerSource?: string
}

interface EntityHeader {
  name: string
  alias: string
  description: string
  domain: string
  knowledgeCount: number
  relationCount: number
  sourcesSummary: string
}

const router = useRouter()
const route = useRoute()
const message = useMessage()
const entityType = computed(() => String(route.params.entityType || 'Customer'))

const activeTab = ref<'cognition' | 'rel' | 'logic' | 'action' | 'supply'>('cognition')
const addKnowledgeVisible = ref(false)
const addSourceVisible = ref(false)

const entityHeader = ref<EntityHeader>({
  name: '', alias: '', description: '',
  domain: '', knowledgeCount: 0, relationCount: 0, sourcesSummary: ''
})
const knowledgeGroups = ref<KnowledgeGroup[]>([])
const relationCards = ref<RelationCard[]>([])
const logicCards = ref<LogicCard[]>([])
const actionCards = ref<ActionCard[]>([])
const lineageData = ref<LineageGraphContract | null>(null)
const sourceGapText = ref('')

const knowledgeCards = computed(() => knowledgeGroups.value.flatMap((g) => g.cards))
const entitySynonyms = ref<string[]>([])
const entitySynonymsSnapshot = ref<string[]>([])
const entitySynonymDraft = ref('')
const entitySynonymEditing = ref(false)
const savingEntitySemantics = ref(false)
const propertyAliasDrafts = ref<Record<string, string>>({})
const propertySynonymDrafts = ref<Record<string, string>>({})
const savingPropertyKey = ref('')
const editingAliasKey = ref('')
const editingSynKey = ref('')
const REL_COLLAPSE_THRESHOLD = 5
const relExpanded = ref(false)
const visibleRelations = computed(() =>
  relExpanded.value ? relationCards.value : relationCards.value.slice(0, REL_COLLAPSE_THRESHOLD)
)
const editingRelationId = ref('')
const relationEditAlias = ref('')
const relationEditSynonyms = ref<string[]>([])
const relationSynonymDraft = ref('')
const savingRelationSemantics = ref(false)

const tabs = [
  { key: 'cognition' as const, label: '认知' },
  { key: 'rel' as const, label: '关联' },
  { key: 'logic' as const, label: '判断' },
  { key: 'action' as const, label: '行动' },
  { key: 'supply' as const, label: '来历' }
]

function tabCount(key: string): number {
  if (key === 'cognition') return knowledgeCards.value.length
  if (key === 'rel') return relationCards.value.length
  if (key === 'logic') return logicCards.value.length
  if (key === 'action') return actionCards.value.length
  if (key === 'supply') return lineageData.value?.sources?.length ?? 0
  return 0
}

function normalizeSynonym(value: string): string {
  return value.trim()
}

function addUniqueSynonym(list: string[], value: string): string[] {
  const tag = normalizeSynonym(value)
  if (!tag || list.includes(tag)) return list
  return [...list, tag]
}

function showIndexStatus(status?: string) {
  if (status === 'queued' || status === 'running') {
    message.success('已保存，Backend 正在调度语义索引更新')
    return
  }
  if (status === 'failed') {
    message.warning('已保存，语义索引更新由 Backend 重试')
    return
  }
  message.success('已保存')
}

function startEntitySynonymEdit() {
  entitySynonymsSnapshot.value = [...entitySynonyms.value]
  entitySynonymDraft.value = ''
  entitySynonymEditing.value = true
}

function cancelEntitySynonymEdit() {
  entitySynonyms.value = [...entitySynonymsSnapshot.value]
  entitySynonymDraft.value = ''
  entitySynonymEditing.value = false
}

function addEntitySynonym() {
  entitySynonyms.value = addUniqueSynonym(entitySynonyms.value, entitySynonymDraft.value)
  entitySynonymDraft.value = ''
}

function removeEntitySynonym(index: number) {
  entitySynonyms.value = entitySynonyms.value.filter((_, i) => i !== index)
}

async function saveEntitySemantics() {
  savingEntitySemantics.value = true
  const res = await updateEntityTypeSemantics(entityType.value, { synonyms: entitySynonyms.value })
  savingEntitySemantics.value = false
  if (res.state === BackendStateEnum.Ready) {
    entitySynonymsSnapshot.value = [...entitySynonyms.value]
    entitySynonymEditing.value = false
    showIndexStatus(res.data?.index_status)
  }
  else message.error(res.message || '保存实体同义词失败')
}

function setPropertyAliasDraft(propertyKey: string, value: string) {
  propertyAliasDrafts.value = { ...propertyAliasDrafts.value, [propertyKey]: value }
}

function setPropertySynonymDraft(propertyKey: string, value: string) {
  propertySynonymDrafts.value = { ...propertySynonymDrafts.value, [propertyKey]: value }
}

async function persistPropertySemantics(card: KnowledgeCard, alias: string, synonyms: string[]) {
  savingPropertyKey.value = card.key
  const res = await updatePropertySemantics(entityType.value, card.key, { alias, synonyms })
  savingPropertyKey.value = ''
  if (res.state === BackendStateEnum.Ready) {
    card.label = alias || card.key
    card.synonyms = [...synonyms]
    propertyAliasDrafts.value = { ...propertyAliasDrafts.value, [card.key]: card.label }
    showIndexStatus(res.data?.index_status)
  } else {
    message.error(res.message || '保存认知语义失败')
  }
}

async function savePropertyAlias(card: KnowledgeCard) {
  const alias = normalizeSynonym(propertyAliasDrafts.value[card.key] ?? card.label)
  await persistPropertySemantics(card, alias, card.synonyms)
  editingAliasKey.value = ''
}

function startAliasEdit(card: KnowledgeCard) {
  propertyAliasDrafts.value = { ...propertyAliasDrafts.value, [card.key]: card.label && card.label !== card.key ? card.label : '' }
  editingAliasKey.value = card.key
}

async function addPropertySynonym(card: KnowledgeCard) {
  const nextSynonyms = addUniqueSynonym(card.synonyms, propertySynonymDrafts.value[card.key] ?? '')
  propertySynonymDrafts.value = { ...propertySynonymDrafts.value, [card.key]: '' }
  if (nextSynonyms === card.synonyms) return
  await persistPropertySemantics(card, propertyAliasDrafts.value[card.key] ?? card.label, nextSynonyms)
}

async function removePropertySynonym(card: KnowledgeCard, index: number) {
  const nextSynonyms = card.synonyms.filter((_, i) => i !== index)
  await persistPropertySemantics(card, propertyAliasDrafts.value[card.key] ?? card.label, nextSynonyms)
}

function startRelationEdit(relation: RelationCard) {
  editingRelationId.value = relation.id
  relationEditAlias.value = relation.alias || relation.name
  relationEditSynonyms.value = [...relation.synonyms]
  relationSynonymDraft.value = ''
}

function cancelRelationEdit() {
  editingRelationId.value = ''
  relationEditAlias.value = ''
  relationEditSynonyms.value = []
  relationSynonymDraft.value = ''
}

function addRelationSynonym() {
  relationEditSynonyms.value = addUniqueSynonym(relationEditSynonyms.value, relationSynonymDraft.value)
  relationSynonymDraft.value = ''
}

function removeRelationSynonym(index: number) {
  relationEditSynonyms.value = relationEditSynonyms.value.filter((_, i) => i !== index)
}

async function saveRelationSemantics(relation: RelationCard) {
  savingRelationSemantics.value = true
  const res = await updateRelationSemantics(relation.id, { alias: relationEditAlias.value, synonyms: relationEditSynonyms.value })
  savingRelationSemantics.value = false
  if (res.state === BackendStateEnum.Ready) {
    relation.alias = relationEditAlias.value || undefined
    relation.synonyms = [...relationEditSynonyms.value]
    cancelRelationEdit()
    showIndexStatus(res.data?.index_status)
  } else {
    message.error(res.message || '保存关系语义失败')
  }
}

function openCreateRelation() {
  router.push({
    name: 'CognitiveCreateRelation',
    query: { sourceEntity: entityType.value, sourceLocked: 'true' }
  })
}

function mapAttrToCard(attr: WorkbenchAttrContract, group: WorkbenchCognitionGroupContract): KnowledgeCard {
  const sourceDisplay = attr.source_attr
    ? `${attr.source_attr.alias} (${attr.source_attr.key})`
    : group.system?.alias || ''
  return {
    key: attr.attr.key,
    label: attr.attr.alias || attr.attr.key,
    type: attr.type,
    level: attr.level,
    levelDetail: null,
    description: attr.description || '',
    aiUsage: attr.ai_usage || '',
    source: sourceDisplay,
    supplyKind: attr.supply_kind || 'none',
    isExpert: attr.supply_kind === 'expert',
    synonyms: attr.aliases ?? [],
    expertBlock: attr.expert ? {
      quote: attr.expert.quote,
      author: attr.expert.author,
      confirmedBy: attr.expert.confirmed_by,
      versionCount: attr.expert.version_count
    } : undefined
  }
}

function mapCognitionGroup(group: WorkbenchCognitionGroupContract): KnowledgeGroup {
  return {
    systemKey: group.system?.key ?? null,
    systemAlias: group.system?.alias ?? null,
    objectKey: group.object?.key ?? null,
    objectAlias: group.object?.alias ?? null,
    identityMap: group.identity_map,
    schedule: group.schedule,
    attrCount: group.attr_count,
    cards: group.attrs.map((attr) => mapAttrToCard(attr, group))
  }
}

function mapProjectionRelation(r: EntityWorkbenchProjectionContract['relations'][number], index: number): RelationCard {
  return {
    id: `rel-${index}`,
    direction: r.direction === 'incoming' ? '←' : '→',
    name: r.name,
    synonyms: [],
    target: `${r.source_entity} → ${r.target_entity}`,
    cardinality: r.cardinality,
    description: r.description
  }
}

async function loadWorkbench() {
  const et = entityType.value

  // Primary data source: projection endpoint
  const projRes = await getEntityWorkbenchProjection(et)

  if (projRes.state === BackendStateEnum.Ready && projRes.data) {
    const proj = projRes.data

    // Total attr count across all groups
    const totalAttrs = proj.cognitions.reduce((sum, g) => sum + g.attr_count, 0)
    const sourceNames = proj.cognitions
      .map((g) => g.system?.alias)
      .filter((n): n is string => !!n)

    // Entity header from projection profile
    entityHeader.value = {
      name: proj.entity_type,
      alias: proj.profile.alias || proj.entity_type,
      description: proj.profile.description || '',
      domain: '',
      knowledgeCount: totalAttrs,
      relationCount: proj.relations.length,
      sourcesSummary: [...new Set(sourceNames)].join(' · ') || '—'
    }

    // Synonyms from semantic.aliases
    entitySynonyms.value = proj.profile.semantic?.aliases ?? []

    // Cognition groups
    knowledgeGroups.value = proj.cognitions.map(mapCognitionGroup)
    propertyAliasDrafts.value = Object.fromEntries(knowledgeGroups.value.flatMap((group) => group.cards.map((card) => [card.key, card.label])))
    propertySynonymDrafts.value = {}

    // Relations
    relationCards.value = proj.relations.map(mapProjectionRelation)

    // Rules → logicCards
    logicCards.value = proj.rules.map((r, i) => ({
      id: r.id || `r${i}`,
      intent: r.intent || '',
      description: r.description || '',
      resolution: r.resolution || '',
      supply: 'declared'
    }))
  }

  // Lineage graph (still separate — not part of projection)
  const lineageRes = await getLineageGraph(et)
  if (lineageRes.state === BackendStateEnum.Ready && lineageRes.data) {
    lineageData.value = lineageRes.data
    sourceGapText.value = lineageRes.data.gaps.map((g) => `${g.cognition_key} — ${g.message}`).join('\n')
    if (lineageRes.data.sources.length) {
      entityHeader.value.sourcesSummary = lineageRes.data.sources.map((s) => s.name).join(' · ')
    }
  }

  // Actions — no dedicated endpoint; leave empty
  actionCards.value = []
}

function lineagePath(idx: number, total: number): string {
  const width = total * 280
  const centerX = width / 2
  const endX = lineageEndX(idx, total)
  return `M${centerX},0 L${centerX},16 Q${centerX},24 ${(centerX + endX) / 2},24 L${endX},24 Q${endX},24 ${endX},32 L${endX},48`
}

function lineageEndX(idx: number, total: number): number {
  const width = total * 280
  const spacing = width / (total + 1)
  return spacing * (idx + 1)
}

watch(() => route.params.entityType, () => {
  activeTab.value = 'cognition'
  void loadWorkbench()
})

onMounted(() => { void loadWorkbench() })
</script>
<style lang="scss" scoped>
.entity-workbench-page {
  min-height: calc(100vh - 36px);
  color: var(--color-text-primary);
}

.workbench-main {
  padding: var(--spacing-16) var(--spacing-20) var(--spacing-40);
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-bottom: var(--spacing-8);
  color: var(--color-text-tertiary);
  font-size: var(--font-size-12);
  text-decoration: none;
  cursor: pointer;

  &:hover { color: var(--graph); }
}

.entity-header {
  margin-bottom: 16px;

  h1 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    color: var(--graph);
    font-family: Georgia, serif;
    font-size: var(--font-size-16);
    font-weight: var(--font-weight-bold);
  }

  .desc {
    margin-top: 4px;
    color: var(--color-text-secondary);
    font-size: var(--font-size-11);
    line-height: 1.5;
  }

  .entity-code {
    color: var(--color-text-tertiary);
    font-family: 'SF Mono', Menlo, monospace;
    font-size: var(--font-size-12);
    font-weight: var(--font-weight-medium);
  }

  .semantic-row {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 6px;
    color: var(--color-text-tertiary);
    font-size: var(--font-size-12);
  }

  .semantic-label {
    font-weight: var(--font-weight-bold);
    color: var(--color-text-secondary);
  }

  .semantic-editor,
  .semantic-display {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    min-height: 28px;
    padding: 3px 8px;
    border: 1px solid var(--color-border-light);
    border-radius: var(--radius-sm);
    background: var(--color-bg-base);

    &.compact {
      min-height: 26px;
      padding: 2px 6px;
    }
  }

  .semantic-display {
    border-color: transparent;
    background: transparent;
    padding-left: 0;
  }

  .semantic-empty {
    color: var(--faint);
    font-size: 11px;
  }

  .semantic-tag,
  .kc-synonyms span:not(.syn-label) {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 7px;
    border-radius: 99px;
    background: rgba(181, 122, 78, 0.1);
    color: var(--graph);
    font-size: 11px;
    font-weight: 600;
  }

  .semantic-remove {
    border: 0;
    padding: 0;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
    font-size: 12px;
    line-height: 1;
  }

  .semantic-add {
    flex: 1;
    min-width: 110px;
    border: 0;
    outline: none;
    color: var(--ink);
    font-size: 12px;
  }

  .semantic-save,
  .semantic-cancel,
  .mini-edit,
  .semantic-actions button {
    border: 1px solid rgba(181, 122, 78, 0.3);
    border-radius: 7px;
    background: var(--panel);
    color: var(--graph);
    cursor: pointer;
    font-size: 11px;
    font-weight: 700;
  }

  .semantic-save,
  .semantic-cancel {
    padding: 7px 12px;
  }

  .semantic-note {
    color: var(--faint);
    font-size: 11px;
  }

  .property-semantic-box {
    display: grid;
    gap: 6px;
    margin-top: 8px;
    padding: 8px 10px;
    border: 1px solid rgba(181, 122, 78, 0.15);
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.5);
  }

  .semantic-saving {
    margin-top: 4px;
    color: var(--faint);
    font-size: 11px;
  }

  .semantic-edit-panel {
    display: grid;
    gap: 8px;
    margin: 8px 0;
    padding: 10px;
    border: 1px dashed rgba(181, 122, 78, 0.25);
    border-radius: 10px;
    background: rgba(181, 122, 78, 0.03);
  }

  .semantic-field {
    display: flex;
    align-items: center;
    gap: 8px;

    &.inline {
      align-items: flex-start;

      > span {
        padding-top: 7px;
      }
    }

    > span {
      width: 70px;
      color: var(--muted);
      font-size: 11px;
      font-weight: 700;
      text-align: right;
    }
  }

  .semantic-input {
    flex: 1;
    padding: 6px 8px;
    border: 1px solid rgba(127, 140, 141, 0.15);
    border-radius: 7px;
    color: var(--ink);
    font-size: 12px;
  }

  .semantic-actions {
    display: flex;
    justify-content: flex-end;
    gap: 6px;

    button {
      padding: 5px 10px;
    }
  }

  .meta-row {
    display: flex;
    gap: 20px;
    margin-top: 8px;
    color: var(--color-text-tertiary);
    font-size: var(--font-size-12);

    strong { color: var(--color-text-primary); }
  }
}

.health {
  padding: 4px 10px;
  border-radius: 99px;
  font-size: 12px;
  font-weight: 600;

  &.good { background: rgba(181, 122, 78, 0.12); color: var(--good); }
}

.tabs {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
  border-bottom: 1px solid rgba(127, 140, 141, 0.15);
}

.tab {
  padding: 10px 18px;
  margin-bottom: -1px;
  border-bottom: 2px solid transparent;
  color: var(--muted);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.1s;

  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

.tab-action {
  margin-left: auto;
  padding: 7px 14px;
  border: 1px solid rgba(181, 122, 78, 0.3);
  border-radius: 8px;
  color: var(--graph);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.12s;

  &:hover { background: var(--graph); color: #FAF9F6; }
}

/* Knowledge Cards */
.know-list {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 14px;
}

/* Group header */
.know-group-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 16px;
  background: rgba(181, 122, 78, 0.05);
  border-bottom: 1px solid rgba(127, 140, 141, 0.15);

  &.derived { background: rgba(181, 122, 78, 0.05); }
  &.expert { background: rgba(166, 106, 46, 0.05); }
}

.kg-icon { font-size: 14px; }
.kg-name { font-size: 13px; font-weight: 700; color: var(--graph); }
.kg-object { font-size: 12px; color: var(--muted); font-weight: 500; }
.kg-meta { font-size: 10px; color: var(--muted); }
.kg-pk { margin-left: auto; font-size: 11px; font-weight: 600; color: var(--graph); font-family: 'SF Mono', Menlo, monospace; }

.know-card {
  display: grid;
  grid-template-columns: 1fr 180px 200px;
  border-bottom: 1px solid rgba(127, 140, 141, 0.1);
  background: var(--panel);
  transition: background 0.1s;
  min-height: 44px;

  &:last-child { border-bottom: none; }
  &:hover { background: rgba(181, 122, 78, 0.03); }
  &.expert { background: rgba(166, 106, 46, 0.03); &:hover { background: rgba(166, 106, 46, 0.06); } }
}

.kc-center {
  padding: 6px 14px;
}

.kc-name {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 2px;
  color: var(--graph);
  font-size: 13px;
  font-weight: 700;
}

.kc-alias {
  color: var(--graph);
  font-size: 14px;
  font-weight: 800;
}

.kc-key {
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 5px;
  background: rgba(127, 140, 141, 0.08);
  padding: 2px 6px;
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.rel-code {
  margin-left: 6px;
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 11px;
  font-weight: 500;
}

.kc-type-badge {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(127, 140, 141, 0.1);
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 10px;
  font-weight: 600;

  &.asset { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
}

.kc-level-badge {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 600;

  &.instance { background: rgba(181, 122, 78, 0.1); color: var(--graph); }
  &.type { background: rgba(166, 106, 46, 0.12); color: var(--source); }
}

.kc-alias-edit {
  border: 1px dashed rgba(181, 122, 78, 0.3);
  border-radius: 99px;
  background: transparent;
  padding: 2px 7px;
  color: var(--muted);
  font-size: 10px;
  font-weight: 700;
  cursor: pointer;

  &:hover { background: rgba(181, 122, 78, 0.06); color: var(--graph); }
}

.kc-alias-input {
  width: 120px;
  padding: 2px 8px;
  border: 1px solid rgba(181, 122, 78, 0.35);
  border-radius: 7px;
  background: var(--panel);
  color: var(--ink);
  font-size: 12px;
  outline: none;
}

.kc-desc {
  margin-bottom: 3px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.45;
}

.kc-usage {
  color: var(--muted);
  font-size: 11px;
  line-height: 1.4;

  strong { font-weight: 600; }
}

.kc-synonyms {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  margin: 4px 0;

  .syn-label {
    color: var(--faint);
    font-size: 10px;
    font-weight: 700;
  }
}

.mini-edit {
  width: fit-content;
  padding: 4px 8px;
  margin-top: 4px;
}

.rel-edit {
  margin-left: auto;
}

.rel-panel {
  margin: 8px 0 10px 28px;
}

.rel-synonyms {
  margin-left: 28px;
}

.kc-file {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  color: var(--graph);
  font-size: 11px;

  a { color: var(--graph); font-weight: 600; text-decoration: none; &:hover { text-decoration: underline; } }
}

.kc-suggestion {
  margin-top: 6px;
  padding: 6px 10px;
  border-radius: 6px;
  background: rgba(166, 106, 46, 0.08);
  color: var(--gap);
  font-size: 11px;
}

.kc-expert-block {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid rgba(127, 140, 141, 0.1);
}

.kc-expert-quote {
  padding: 10px 14px;
  margin-bottom: 8px;
  border-left: 3px solid rgba(166, 106, 46, 0.4);
  border-radius: 0 8px 8px 0;
  background: rgba(166, 106, 46, 0.05);
}

.kc-quote-text { color: var(--ink); font-size: 13px; font-style: italic; line-height: 1.6; }
.kc-quote-author { margin-top: 6px; color: var(--source); font-size: 11px; font-style: normal; }
.kc-expert-status { margin-bottom: 4px; color: var(--good); font-size: 11px; }
.kc-expert-version { color: var(--faint); font-size: 11px; a { color: var(--graph); text-decoration: none; &:hover { text-decoration: underline; } } }

.kc-right {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 4px;
  padding: 6px 14px;
  border-left: 1px solid rgba(127, 140, 141, 0.08);
}

.kc-source { color: var(--ink); font-size: 12px; font-weight: 600; }

.kc-tag {
  display: inline-block;
  width: fit-content;
  padding: 2px 7px;
  border-radius: 99px;
  font-size: 10px;

  &.sourced { background: rgba(181, 122, 78, 0.12); color: var(--good); }
  &.derived { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
  &.declared { background: rgba(127, 140, 141, 0.1); color: var(--faint); }
  &.none { background: rgba(199, 107, 91, 0.12); color: var(--danger); }
  &.expert { background: rgba(166, 106, 46, 0.12); color: var(--source); }
  &.file { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
}

/* Col 3: Synonyms */
.kc-syn {
  display: flex;
  flex-wrap: wrap;
  align-content: center;
  gap: 5px;
  padding: 6px 12px;
  border-left: 1px solid rgba(127, 140, 141, 0.08);

  .syn-tag {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 10px;
    font-weight: 600;
    color: var(--graph);
    padding: 2px 7px;
    border: 1px solid rgba(181, 122, 78, 0.15);
    border-radius: 99px;
    background: rgba(181, 122, 78, 0.05);
  }

  .syn-remove {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 0;
    padding: 0;
    background: transparent;
    color: var(--muted);
    cursor: pointer;
    font-size: 12px;
    line-height: 1;

    &:hover { color: var(--danger); }
  }

  .syn-add {
    font-size: 10px;
    font-weight: 700;
    color: var(--graph);
    cursor: pointer;
    padding: 3px 8px;
    border: 1px dashed rgba(181, 122, 78, 0.3);
    border-radius: 99px;
    background: transparent;

    &:hover { background: rgba(181, 122, 78, 0.06); }
  }

  .syn-input {
    width: 88px;
    padding: 3px 8px;
    border: 1px solid rgba(181, 122, 78, 0.35);
    border-radius: 99px;
    background: var(--panel);
    color: var(--ink);
    font-size: 10px;
    outline: none;
  }

  .syn-empty { font-size: 10px; color: var(--faint); font-style: italic; }
}

/* Col 4: Source field */
.kc-src-field {
  font-size: 11px;
  font-weight: 600;
  color: var(--ink);
}

/* Relation cards */
.rel-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  border: 1px solid rgba(181, 122, 78, 0.25);
  border-radius: var(--radius-lg);
  background: rgba(181, 122, 78, 0.05);
  color: var(--color-text-secondary);
  font-size: var(--font-size-12);
  padding: var(--spacing-10) var(--spacing-12);
}

.rel-toolbar-actions {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  flex-shrink: 0;
}

.rel-card {
  padding: 14px 18px;
  margin-bottom: 10px;
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 14px;
  background: var(--panel);
}

.rel-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
}

.rel-direction { color: var(--graph); font-size: 18px; }
.rel-name { color: var(--graph); font-size: 14px; font-weight: 700; }
.rel-target { color: var(--ink); font-size: 13px; }
.rel-desc { color: var(--muted); font-size: 12px; line-height: 1.5; margin-bottom: 6px; }
.rel-meta { display: flex; gap: 14px; color: var(--muted); font-size: 12px; }
.pending-review { color: var(--gap); }

/* Logic cards */
.logic-card {
  padding: 14px 18px;
  margin-bottom: 10px;
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 14px;
  background: var(--panel);
}

.logic-intent { color: var(--ink); font-size: 14px; font-weight: 700; margin-bottom: 4px; }
.logic-desc { color: var(--muted); font-size: 13px; line-height: 1.5; margin-bottom: 8px; }
.logic-meta { display: flex; flex-wrap: wrap; gap: 14px; color: var(--muted); font-size: 12px; }

/* Action cards */
.action-card {
  padding: 14px 18px;
  margin-bottom: 10px;
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 14px;
  background: var(--panel);
}

.action-name { color: var(--ink); font-size: 14px; font-weight: 700; margin-bottom: 4px; }
.action-desc { color: var(--muted); font-size: 13px; margin-bottom: 8px; }
.action-meta { display: flex; gap: 14px; color: var(--muted); font-size: 12px; }
.action-bound { color: var(--good); font-weight: 600; }

/* Supply / Source cards */
.supply-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}

.supply-title { color: var(--graph); font-size: 13px; font-weight: 700; }

.supply-card {
  padding: 16px 18px;
  margin-bottom: 12px;
  border: 1px solid rgba(127, 140, 141, 0.15);
  border-radius: 14px;
  background: var(--panel);

  &.pending-confirm { border-color: rgba(166, 106, 46, 0.3); }
}

.supply-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.supply-name { color: var(--graph); font-size: 15px; font-weight: 700; }
.supply-desc { color: var(--muted); font-size: 12px; line-height: 1.5; }
.supply-gap { padding: 20px; color: var(--faint); font-size: 13px; text-align: center; }

/* Lineage graph */
.lineage-pk { display: flex; justify-content: center; margin-bottom: 12px; }
.lineage-pk-node { display: flex; align-items: center; gap: 10px; padding: 10px 18px; border: 2px solid var(--graph); border-radius: 12px; background: linear-gradient(135deg, rgba(181, 122, 78, 0.12), rgba(181, 122, 78, 0.04)); box-shadow: 0 4px 16px rgba(181, 122, 78, 0.15); }
.pk-star { font-size: 16px; }
.pk-name { font: 700 14px/1 'SF Mono', Menlo, monospace; color: var(--graph); }
.pk-type { font-size: 10px; color: var(--muted); }
.lineage-lines { display: block; width: 100%; height: 50px; margin-bottom: 8px; }
.lineage-sources { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 12px; }
.supply-card.primary { border-color: rgba(181, 122, 78, 0.4); }
</style>
