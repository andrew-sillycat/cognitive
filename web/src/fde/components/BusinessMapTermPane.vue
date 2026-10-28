<template>
  <section class="term-pane">
    <h1 class="page-title">术语 <span class="title-count">{{ totalCount }}</span></h1>
    <p class="page-lede">统一查看运行时可识别的业务词、属性别名、系统元词和操作元词。</p>

    <div class="term-tabs">
      <button
        v-for="tab in termTabs"
        :key="tab.kind"
        :class="['term-tab', { active: activeKind === tab.kind }]"
        @click="switchKind(tab.kind)">
        {{ tab.label }} {{ tab.count }}
      </button>
    </div>

    <div class="term-toolbar">
      <n-input v-model:value="searchKeyword" class="term-search" clearable placeholder="搜索当前分类..." />
      <n-button
        v-if="activeKind === VocabularyKindEnum.BusinessGlossary"
        type="primary"
        @click="openGlossaryDrawer">
        + 新增业务词汇
      </n-button>
      <n-button
        v-else-if="activeKind === VocabularyKindEnum.BusinessDomain"
        type="primary"
        @click="openDomainDrawer">
        + 新增业务领域
      </n-button>
    </div>

    <!-- 业务词汇 -->
    <div v-if="activeKind === VocabularyKindEnum.BusinessGlossary" class="card-list">
      <ServiceGapState
        v-if="glossaryResult.state !== ServiceStateEnum.Ready"
        :state="glossaryResult.state"
        :message="glossaryResult.message"
        @retry="loadGlossary" />
      <template v-else>
        <article v-for="item in filteredGlossary" :key="item.id" class="vocab-card glossary">
          <div class="card-head">
            <div class="term-name">{{ item.term }}</div>
            <span class="kind-badge">业务词汇</span>
          </div>
          <p class="card-summary">{{ item.definition }}</p>
          <div v-if="item.tags.length" class="card-tags">
            <span>标签</span>
            <code v-for="tag in item.tags" :key="tag">{{ tag }}</code>
          </div>
          <div class="card-actions">
            <span class="card-lock">可编辑解释</span>
            <button class="edit-btn" @click="editGlossary(item)">编辑口径</button>
          </div>
        </article>
        <div v-if="!filteredGlossary.length" class="empty-hint">没有匹配的业务词汇</div>
      </template>
    </div>

    <!-- 业务领域 -->
    <div v-else-if="activeKind === VocabularyKindEnum.BusinessDomain" class="card-list">
      <ServiceGapState
        v-if="domainResult.state !== ServiceStateEnum.Ready"
        :state="domainResult.state"
        :message="domainResult.message"
        @retry="loadDomains" />
      <template v-else>
        <div class="domain-grid">
          <article v-for="item in filteredDomains" :key="item.id" class="domain-card">
            <div class="domain-card-head">
              <span class="domain-card-name">{{ item.name }}</span>
              <button class="edit-btn" @click="editDomain(item)">编辑</button>
            </div>
            <p v-if="item.description" class="domain-card-desc">{{ item.description }}</p>
            <div v-if="item.entity_type_labels?.length" class="domain-card-entities">
              <code v-for="label in item.entity_type_labels" :key="label">{{ label }}</code>
            </div>
          </article>
        </div>
        <div v-if="!filteredDomains.length" class="empty-hint">没有匹配的业务领域</div>
      </template>
    </div>

    <!-- 属性别名 -->
    <div v-else-if="activeKind === VocabularyKindEnum.DomainModel" class="card-list">
      <ServiceGapState
        v-if="aliasResult.state !== ServiceStateEnum.Ready"
        :state="aliasResult.state"
        :message="aliasResult.message"
        @retry="loadAliases" />
      <template v-else>
        <div class="alias-grid">
          <article v-for="entity in filteredAliases" :key="entity.entity_type_id" class="alias-card">
            <div class="alias-card-head">
              <a class="alias-card-name" @click="$router.push({ name: 'CognitiveEntityWorkbench', params: { entityType: entity.entity_type_id } })">{{ entity.entity_label }}</a>
              <span class="alias-card-key">{{ entity.entity_type_id }}</span>
            </div>
            <div v-if="entity.entity_aliases.length" class="alias-card-section">
              <span class="alias-section-label">对象别名</span>
              <div class="alias-chips">
                <span v-for="a in entity.entity_aliases" :key="a" class="alias-tag">{{ a }}</span>
              </div>
            </div>
            <div v-for="prop in entity.properties" :key="prop.property_id" class="alias-card-section">
              <span class="alias-section-label">{{ prop.property_label || prop.property_id }}</span>
              <div class="alias-chips">
                <span v-for="a in prop.aliases" :key="a" class="alias-tag prop">{{ a }}</span>
              </div>
            </div>
            <div v-if="!entity.entity_aliases.length && !entity.properties.length" class="alias-card-empty">暂无别名</div>
          </article>
        </div>
        <div v-if="!filteredAliases.length" class="empty-hint">没有匹配的属性别名</div>
      </template>
    </div>

    <!-- 系统元词 -->
    <div v-else-if="activeKind === VocabularyKindEnum.SysMetaGlossary" class="card-list">
      <ServiceGapState
        v-if="sysMetaResult.state !== ServiceStateEnum.Ready"
        :state="sysMetaResult.state"
        :message="sysMetaResult.message"
        @retry="loadSysMeta" />
      <template v-else>
        <div class="sys-meta-grid">
          <article v-for="item in filteredSysMeta" :key="item.key" class="sys-meta-card">
            <div class="sys-meta-head">
              <span class="sys-meta-name">{{ item.label }}</span>
              <span class="sys-meta-badge">系统元词</span>
            </div>
            <div class="sys-meta-aliases">
              <span v-for="alias in item.aliases" :key="alias" class="sys-meta-alias">{{ alias }}</span>
            </div>
            <div class="sys-meta-footer">系统内置 · 只读</div>
          </article>
        </div>
        <div v-if="!filteredSysMeta.length" class="empty-hint">没有匹配的系统元词</div>
      </template>
    </div>

    <!-- 操作元词 -->
    <div v-else class="card-list">
      <ServiceGapState
        v-if="opsResult.state !== ServiceStateEnum.Ready"
        :state="opsResult.state"
        :message="opsResult.message"
        @retry="loadOps" />
      <template v-else>
        <div v-for="group in groupedOps" :key="group.label" class="ops-group">
          <div class="ops-group-head">
            <span class="ops-group-label">{{ group.label }}</span>
            <span class="ops-group-count">{{ group.items.length }}</span>
          </div>
          <div class="ops-grid">
            <article v-for="item in group.items" :key="item.key" class="ops-card">
              <div class="ops-key">{{ item.key }}</div>
            </article>
          </div>
        </div>
        <div v-if="!filteredOps.length" class="empty-hint">没有匹配的操作元词</div>
      </template>
    </div>

    <!-- 新增业务词汇抽屉 -->
    <n-drawer v-model:show="glossaryDrawerVisible" :width="400" placement="right">
      <n-drawer-content title="新增业务词汇">
        <template #header>
          <div>
            <div class="drawer-title">{{ editingGlossaryId ? '编辑业务词汇' : '新增业务词汇' }}</div>
            <div class="drawer-sub">只维护业务词汇解释口径；属性别名、系统元词、操作元词不在这里新增。</div>
          </div>
        </template>
        <div class="form-fields">
          <div class="field">
            <label>词汇名称</label>
            <n-input v-model:value="glossaryForm.term" placeholder="例如：交账、反馈率、销号" />
          </div>
          <div class="field">
            <label>解释口径</label>
            <n-input v-model:value="glossaryForm.definition" type="textarea" :rows="4" placeholder="输入业务解释..." />
            <div class="hint">解释事实由人填写，AI 只能润色表达。</div>
          </div>
          <div class="field">
            <label>全局标签</label>
            <div class="tag-box">
              <div class="tag-list">
                <span v-for="(tag, idx) in glossaryForm.tags" :key="`${tag}-${idx}`" class="tag-chip">
                  {{ tag }} <button type="button" class="tag-remove" @click="removeGlossaryTag(idx)">×</button>
                </span>
              </div>
              <div class="tag-input-row">
                <n-input v-model:value="glossaryTagDraft" size="small" placeholder="输入标签后回车" @keydown.enter.prevent="addGlossaryTag" />
              </div>
            </div>
            <div class="hint">每个业务词汇最多 10 个全局标签。</div>
          </div>
          <div v-if="polishResult" class="polish-box">
            <b>AI 润色建议</b>
            <p>{{ polishResult }}</p>
            <div class="polish-actions">
              <n-button size="small" @click="acceptPolish">采纳建议</n-button>
              <n-button size="small" :loading="polishing" @click="doPolish">重新润色</n-button>
            </div>
          </div>
          <n-button v-else size="small" :loading="polishing" :disabled="!glossaryForm.term || !glossaryForm.definition" @click="doPolish">AI 润色</n-button>
        </div>
        <template #footer>
          <div class="drawer-footer">
            <n-button @click="glossaryDrawerVisible = false">取消</n-button>
            <n-button @click="saveGlossaryDraft">存为草稿</n-button>
            <n-button type="primary" @click="saveGlossaryActive">保存并启用</n-button>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>

    <!-- 新增业务领域抽屉 -->
    <n-drawer v-model:show="domainDrawerVisible" :width="400" placement="right">
      <n-drawer-content title="新增业务领域">
        <template #header>
          <div>
            <div class="drawer-title">{{ editingDomainId ? '编辑业务领域' : '新增业务领域' }}</div>
            <div class="drawer-sub">业务领域用于给对象、关系和业务词汇分组；这里不维护对象结构，只选择已存在对象。</div>
          </div>
        </template>
        <div class="form-fields">
          <div class="field">
            <label>领域名称</label>
            <n-input v-model:value="domainForm.name" placeholder="例如：督办管理、营商环境" />
          </div>
          <div class="field">
            <label>领域说明</label>
            <n-input v-model:value="domainForm.description" type="textarea" :rows="4" placeholder="输入领域说明..." />
          </div>
          <div class="field">
            <label>绑定对象</label>
            <div class="tag-box">
              <div class="tag-list">
                <span v-for="(eid, idx) in domainForm.entity_type_ids" :key="eid" class="tag-chip">
                  {{ eid }} <button type="button" class="tag-remove" @click="removeDomainEntity(idx)">×</button>
                </span>
              </div>
              <div class="tag-input-row">
                <n-input v-model:value="domainEntityDraft" size="small" placeholder="搜索并添加已存在对象" @keydown.enter.prevent="addDomainEntity" />
              </div>
            </div>
            <div class="hint">只绑定已有对象类型；新建对象请回到"对象"页。</div>
          </div>
        </div>
        <template #footer>
          <div class="drawer-footer">
            <n-button @click="domainDrawerVisible = false">取消</n-button>
            <n-button type="primary" @click="saveDomain">保存领域</n-button>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>
  </section>
</template>
<script setup lang="ts">
import { NButton, NDrawer, NDrawerContent, NInput, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import {
  createBusinessDomain,
  createGlossaryTerm,
  getBusinessDomains,
  getDomainModelAliases,
  getGlossaryTerms,
  getOperationKeys,
  getSysMetaGlossary,
  getVocabularySummary,
  polishGlossaryTerm,
  updateGlossaryTerm
} from '../api/businessMap.api'
import ServiceGapState from './ServiceGapState.vue'
import {
  ServiceStateEnum,
  GlossaryStatusEnum,
  VocabularyKindEnum,
  type ServiceResult,
  type BusinessDomainContract,
  type DomainModelAliasEntity,
  type GlossaryTermContract,
  type OperationKeyContract,
  type SysMetaGlossaryContract,
  type VocabularyKind,
  type VocabularySummaryItem
} from '../types'

const props = defineProps<{ totalCount: number }>()
const { totalCount } = props
const message = useMessage()

const activeKind = ref<VocabularyKind>(VocabularyKindEnum.BusinessGlossary)
const searchKeyword = ref('')

// Summary counts
const summaryResult = ref<ServiceResult<VocabularySummaryItem[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })

// Data per kind
const glossaryResult = ref<ServiceResult<GlossaryTermContract[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const domainResult = ref<ServiceResult<BusinessDomainContract[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const aliasResult = ref<ServiceResult<DomainModelAliasEntity[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const sysMetaResult = ref<ServiceResult<SysMetaGlossaryContract[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })
const opsResult = ref<ServiceResult<OperationKeyContract[]>>({ state: ServiceStateEnum.Gap, data: null, message: '' })

// Tabs
const termTabs = computed(() => {
  const counts = summaryResult.value.data ?? []
  function countFor(kind: VocabularyKind) {
    return counts.find((c) => c.kind === kind)?.count ?? 0
  }
  return [
    { kind: VocabularyKindEnum.BusinessGlossary, label: '业务词汇', count: countFor(VocabularyKindEnum.BusinessGlossary) },
    { kind: VocabularyKindEnum.BusinessDomain, label: '业务领域', count: countFor(VocabularyKindEnum.BusinessDomain) },
    { kind: VocabularyKindEnum.DomainModel, label: '属性别名', count: countFor(VocabularyKindEnum.DomainModel) },
    { kind: VocabularyKindEnum.SysMetaGlossary, label: '系统元词', count: countFor(VocabularyKindEnum.SysMetaGlossary) },
    { kind: VocabularyKindEnum.OperationKeys, label: '操作元词', count: countFor(VocabularyKindEnum.OperationKeys) }
  ]
})

// Filtered lists
function matchSearch(text: string) {
  const q = searchKeyword.value.trim().toLowerCase()
  return !q || text.toLowerCase().includes(q)
}

const filteredGlossary = computed(() => (glossaryResult.value.data ?? []).filter((i) => matchSearch(`${i.term} ${i.definition} ${i.tags.join(' ')}`)))
const filteredDomains = computed(() => (domainResult.value.data ?? []).filter((i) => matchSearch(`${i.name} ${i.description}`)))
const filteredAliases = computed(() => (aliasResult.value.data ?? []).filter((i) => matchSearch(`${i.entity_type_id} ${i.entity_label} ${i.entity_aliases.join(' ')}`)))
const filteredSysMeta = computed(() => (sysMetaResult.value.data ?? []).filter((i) => matchSearch(`${i.label} ${i.key} ${i.aliases.join(' ')}`)))
const filteredOps = computed(() => (opsResult.value.data ?? []).filter((i) => matchSearch(`${i.label} ${i.key} ${i.meaning}`)))

const groupedOps = computed(() => {
  const map = new Map<string, typeof filteredOps.value>()
  for (const item of filteredOps.value) {
    const group = map.get(item.label)
    if (group) group.push(item)
    else map.set(item.label, [item])
  }
  return [...map.entries()].map(([label, items]) => ({ label, items }))
})

// Glossary drawer
const glossaryDrawerVisible = ref(false)
const editingGlossaryId = ref('')
const glossaryForm = ref({ term: '', definition: '', tags: [] as string[] })
const glossaryTagDraft = ref('')
const polishResult = ref('')
const polishing = ref(false)

// Domain drawer
const domainDrawerVisible = ref(false)
const editingDomainId = ref('')
const domainForm = ref({ name: '', description: '', entity_type_ids: [] as string[] })
const domainEntityDraft = ref('')

// --- Actions ---

function switchKind(kind: VocabularyKind) {
  activeKind.value = kind
  searchKeyword.value = ''
}

function openGlossaryDrawer() {
  editingGlossaryId.value = ''
  glossaryForm.value = { term: '', definition: '', tags: [] }
  glossaryTagDraft.value = ''
  polishResult.value = ''
  glossaryDrawerVisible.value = true
}

function editGlossary(item: GlossaryTermContract) {
  editingGlossaryId.value = item.id
  glossaryForm.value = { term: item.term, definition: item.definition, tags: [...item.tags] }
  glossaryTagDraft.value = ''
  polishResult.value = ''
  glossaryDrawerVisible.value = true
}

function addGlossaryTag() {
  const tag = glossaryTagDraft.value.trim()
  if (!tag || glossaryForm.value.tags.includes(tag) || glossaryForm.value.tags.length >= 10) return
  glossaryForm.value.tags.push(tag)
  glossaryTagDraft.value = ''
}

function removeGlossaryTag(idx: number) {
  glossaryForm.value.tags.splice(idx, 1)
}

async function doPolish() {
  polishing.value = true
  const res = await polishGlossaryTerm({ term: glossaryForm.value.term, definition: glossaryForm.value.definition })
  polishing.value = false
  if (res.state === ServiceStateEnum.Ready && res.data) {
    polishResult.value = res.data.suggested_definition
  } else {
    message.error(res.message || 'AI 润色失败')
  }
}

function acceptPolish() {
  if (polishResult.value) {
    glossaryForm.value.definition = polishResult.value
    polishResult.value = ''
  }
}

async function saveGlossaryDraft() {
  await saveGlossary(GlossaryStatusEnum.Draft)
}

async function saveGlossaryActive() {
  await saveGlossary(GlossaryStatusEnum.Active)
}

async function saveGlossary(status: typeof GlossaryStatusEnum.Draft | typeof GlossaryStatusEnum.Active) {
  const body = { term: glossaryForm.value.term, definition: glossaryForm.value.definition, tags: glossaryForm.value.tags, status }
  const res = editingGlossaryId.value
    ? await updateGlossaryTerm(editingGlossaryId.value, body)
    : await createGlossaryTerm(body)
  if (res.state === ServiceStateEnum.Ready) {
    message.success('已保存')
    glossaryDrawerVisible.value = false
    void loadGlossary()
    void loadSummary()
  } else {
    message.error(res.message || '保存失败')
  }
}

function openDomainDrawer() {
  editingDomainId.value = ''
  domainForm.value = { name: '', description: '', entity_type_ids: [] }
  domainEntityDraft.value = ''
  domainDrawerVisible.value = true
}

function editDomain(item: BusinessDomainContract) {
  editingDomainId.value = item.id
  domainForm.value = { name: item.name, description: item.description, entity_type_ids: [...item.entity_type_ids] }
  domainEntityDraft.value = ''
  domainDrawerVisible.value = true
}

function addDomainEntity() {
  const eid = domainEntityDraft.value.trim()
  if (!eid || domainForm.value.entity_type_ids.includes(eid)) return
  domainForm.value.entity_type_ids.push(eid)
  domainEntityDraft.value = ''
}

function removeDomainEntity(idx: number) {
  domainForm.value.entity_type_ids.splice(idx, 1)
}

async function saveDomain() {
  const body = { name: domainForm.value.name, description: domainForm.value.description, entity_type_ids: domainForm.value.entity_type_ids }
  const res = await createBusinessDomain(body)
  if (res.state === ServiceStateEnum.Ready) {
    message.success('已保存')
    domainDrawerVisible.value = false
    void loadDomains()
    void loadSummary()
  } else {
    message.error(res.message || '保存失败')
  }
}

// --- Loaders ---

async function loadSummary() { summaryResult.value = await getVocabularySummary() }
async function loadGlossary() { glossaryResult.value = await getGlossaryTerms() }
async function loadDomains() { domainResult.value = await getBusinessDomains() }
async function loadAliases() { aliasResult.value = await getDomainModelAliases() }
async function loadSysMeta() { sysMetaResult.value = await getSysMetaGlossary() }
async function loadOps() { opsResult.value = await getOperationKeys() }

onMounted(() => {
  void loadSummary()
  void loadGlossary()
  void loadDomains()
  void loadAliases()
  void loadSysMeta()
  void loadOps()
})
</script>
<style lang="scss" scoped>
.page-title {
  display: flex;
  align-items: center;
  gap: var(--spacing-10);
  margin: 0 0 8px;
  color: var(--graph);
  font-family: system-ui, sans-serif;
  font-size: 28px;
  letter-spacing: -0.04em;
}

.title-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  padding: var(--spacing-3) var(--spacing-8);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-full);
  background: var(--green-1);
  color: var(--teal-10);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0;
}

.page-lede {
  margin-bottom: 18px;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.6;
}

.term-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
}

.term-tab {
  padding: 8px 12px;
  border: 1px solid rgba(255, 255, 255, 0.09);
  border-radius: 12px;
  background: rgba(243, 239, 234, 0.78);
  color: var(--muted);
  font-size: 12px;
  font-weight: 800;
  cursor: pointer;
  transition: all 0.12s;

  &:hover { border-color: var(--graph); color: var(--graph); }
  &.active { background: var(--graph); border-color: var(--graph); color: #F3F4F6; }
}

.term-toolbar {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-bottom: 16px;
}

.term-search { max-width: 300px; min-width: 180px; }

.card-list { display: grid; gap: 12px; }

.vocab-card {
  position: relative;
  padding: 12px 15px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 14px;
  background: rgba(243, 239, 234, 0.9);
  overflow: hidden;

  &::before {
    content: "";
    position: absolute;
    inset: 0 auto 0 0;
    width: 4px;
    background: var(--graph);
    opacity: 0.58;
  }

  &.meta::before { background: var(--muted); }
  &.operation::before { background: var(--gap); }
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 6px;
}

.term-name { font-size: 17px; font-weight: 850; color: var(--graph); }

.kind-badge {
  flex-shrink: 0;
  padding: 4px 8px;
  border-radius: 99px;
  background: rgba(181, 122, 78, 0.06);
  color: var(--graph);
  font-size: 10px;
  font-weight: 850;

  &.domain { background: rgba(181, 122, 78, 0.06); }
  &.meta { background: rgba(127, 140, 141, 0.09); color: var(--muted); }
  &.operation { background: rgba(166, 106, 46, 0.09); color: var(--gap); }
}

.card-summary { color: var(--muted); font-size: 12px; line-height: 1.58; margin-bottom: 8px; }

.card-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: var(--faint);
  font-size: 11px;

  code {
    padding: 2px 6px;
    border-radius: 6px;
    background: rgba(181, 122, 78, 0.05);
    border: 1px solid rgba(181, 122, 78, 0.08);
    color: var(--graph);
    font-size: 10px;
  }
}

.card-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
}

.card-lock { color: var(--faint); font-size: 11px; }

.edit-btn {
  padding: 6px 10px;
  border: 1px solid rgba(181, 122, 78, 0.16);
  border-radius: 8px;
  background: rgba(181, 122, 78, 0.04);
  color: var(--graph);
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
}

.empty-hint { padding: 24px; color: var(--faint); font-size: 13px; text-align: center; }

/* Domain cards */
.domain-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 14px;
}

.domain-card {
  padding: 12px 14px;
  border: 1px solid rgba(181, 122, 78, 0.1);
  border-radius: 12px;
  border-left: 4px solid rgba(181, 122, 78, 0.4);
  background: rgba(243, 239, 234, 0.92);
  transition: box-shadow 0.12s;

  &:hover { box-shadow: 0 4px 14px rgba(181, 122, 78, 0.06); }
}

.domain-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.domain-card-name {
  color: var(--graph);
  font-size: 14px;
  font-weight: 850;
}

.domain-card-desc {
  color: var(--muted);
  font-size: 11px;
  line-height: 1.5;
  margin-bottom: 8px;
}

.domain-card-entities {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;

  code {
    padding: 2px 6px;
    border-radius: 6px;
    background: rgba(181, 122, 78, 0.05);
    border: 1px solid rgba(181, 122, 78, 0.08);
    color: var(--graph);
    font-size: 10px;
  }
}

/* System meta grid cards */
.sys-meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 14px;
}

.sys-meta-card {
  padding: 14px 16px;
  border: 1px solid rgba(127, 140, 141, 0.12);
  border-radius: 14px;
  border-left: 4px solid rgba(127, 140, 141, 0.45);
  background: rgba(243, 239, 234, 0.92);
  transition: box-shadow 0.12s;

  &:hover { box-shadow: 0 6px 18px rgba(127, 140, 141, 0.08); }
}

.sys-meta-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}

.sys-meta-name {
  color: var(--graph);
  font-size: 15px;
  font-weight: 850;
}

.sys-meta-badge {
  flex-shrink: 0;
  padding: 3px 8px;
  border-radius: 99px;
  background: rgba(127, 140, 141, 0.09);
  color: var(--muted);
  font-size: 10px;
  font-weight: 850;
}

.sys-meta-aliases {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 10px;
}

.sys-meta-alias {
  padding: 3px 8px;
  border-radius: 8px;
  background: rgba(127, 140, 141, 0.06);
  color: var(--muted);
  font-size: 11px;
  font-weight: 600;
}

.sys-meta-footer {
  color: var(--faint);
  font-size: 10px;
}

/* Operation keys grid cards */
.ops-group {
  margin-bottom: 18px;
}

.ops-group-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.ops-group-label {
  color: var(--gap);
  font-size: 13px;
  font-weight: 800;
  text-transform: capitalize;
}

.ops-group-count {
  padding: 2px 7px;
  border-radius: 99px;
  background: rgba(166, 106, 46, 0.09);
  color: var(--gap);
  font-size: 10px;
  font-weight: 800;
}

.ops-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 10px;
}

.ops-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 10px;
  background: rgba(243, 239, 234, 0.9);
  border-left: 3px solid rgba(166, 106, 46, 0.4);
  transition: box-shadow 0.12s;

  &:hover { box-shadow: 0 4px 12px rgba(181, 122, 78, 0.06); }
}

.ops-key {
  color: var(--ink);
  font-size: 13px;
  font-weight: 700;
}

/* Alias cards */
.alias-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

.alias-card {
  padding: 14px 16px;
  border: 1px solid rgba(127, 140, 141, 0.1);
  border-radius: 14px;
  border-left: 4px solid rgba(127, 140, 141, 0.35);
  background: rgba(243, 239, 234, 0.92);
  max-height: 260px;
  overflow-y: auto;
  transition: box-shadow 0.12s;

  &:hover { box-shadow: 0 6px 18px rgba(127, 140, 141, 0.08); }
}

.alias-card-head {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin-bottom: 12px;
}

.alias-card-name {
  color: var(--graph);
  font-size: 15px;
  font-weight: 850;
  cursor: pointer;
  text-decoration: none;

  &:hover { text-decoration: underline; }
}

.alias-card-key {
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 11px;
}

.alias-card-section {
  margin-bottom: 10px;

  &:last-child { margin-bottom: 0; }
}

.alias-section-label {
  display: block;
  margin-bottom: 6px;
  color: var(--muted);
  font-size: 10px;
  font-weight: 700;
}

.alias-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.alias-tag {
  padding: 3px 8px;
  border-radius: 8px;
  background: rgba(127, 140, 141, 0.07);
  color: var(--muted);
  font-size: 11px;
  font-weight: 600;

  &.prop {
    background: rgba(181, 122, 78, 0.06);
    color: var(--graph);
  }
}

.alias-card-empty {
  color: var(--faint);
  font-size: 11px;
}

/* Drawer */
.drawer-title { color: var(--graph); font-size: 18px; font-weight: 900; }
.drawer-sub { margin-top: 3px; color: var(--faint); font-size: 11px; line-height: 1.5; }

.form-fields { display: grid; gap: 14px; }

.field {
  label {
    display: block;
    margin-bottom: 6px;
    color: var(--muted);
    font-size: 12px;
    font-weight: 850;
  }
}

.hint { margin-top: 5px; color: var(--faint); font-size: 10px; line-height: 1.45; }

.tag-box {
  padding: 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  background: var(--panel);
}

.tag-list { display: flex; flex-wrap: wrap; gap: 7px; margin-bottom: 9px; }

.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 8px;
  border-radius: 99px;
  background: rgba(181, 122, 78, 0.06);
  color: var(--graph);
  font-size: 11px;
  font-weight: 800;
}

.tag-remove {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--faint);
  font-size: 13px;
  font-weight: 900;
  cursor: pointer;
}

.tag-input-row { display: flex; gap: 8px; }

.polish-box {
  padding: 10px;
  border: 1px dashed rgba(181, 122, 78, 0.2);
  border-radius: 12px;
  background: rgba(181, 122, 78, 0.035);

  b { display: block; color: var(--graph); font-size: 12px; margin-bottom: 5px; }
  p { color: var(--muted); font-size: 12px; line-height: 1.55; margin-bottom: 8px; }
}

.polish-actions { display: flex; gap: 8px; }

.drawer-footer { display: flex; justify-content: flex-end; gap: 8px; }
</style>
