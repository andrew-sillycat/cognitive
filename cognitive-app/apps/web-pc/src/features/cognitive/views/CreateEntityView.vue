<template>
  <section class="create-entity-page">
    <BusinessMapLocalPanel
      active-section="entities"
      :show-entity-list="false"
      @navigate="navigateToSection"
      @select-entity="selectEntity" />

    <main class="create-main">
      <a class="back-link" href="#" @click.prevent="goBackToEntities">← 返回对象列表</a>

      <section class="hero-card">
        <div class="eyebrow">Object Shell</div>
        <h1 class="page-title">创建对象</h1>
        <p class="page-desc">
          先创建业务世界中的一个<strong>对象入口</strong>，再定义用于聚合同一实例的<strong>主键</strong>。数据源接入、字段映射、认知定义和关系配置，进入对象详情页后逐步补齐。
        </p>
      </section>

      <section class="panel-card">
        <div class="card-title">对象信息</div>
        <div class="form-grid">
          <label class="field">
            <span>对象 *</span>
            <n-input v-model:value="form.key" placeholder="UnitHolder" />
            <small>英文 key，用于系统内识别对象。</small>
          </label>
          <label class="field">
            <span>中文名 *</span>
            <n-input v-model:value="form.label" placeholder="责任单位" />
          </label>
          <label class="field">
            <span>业务领域</span>
            <n-select v-model:value="form.domain" :options="domainOptions" clearable placeholder="选择业务领域" />
          </label>
          <label class="field field-full">
            <span>对象别名 / 同义词（可选）</span>
            <div class="tag-input">
              <span v-for="(tag, index) in form.synonyms" :key="`${tag}-${index}`" class="tag-chip">
                {{ tag }}<button type="button" @click="removeEntitySynonym(index)">×</button>
              </span>
              <input v-model="entitySynonymDraft" placeholder="输入后回车添加" @keydown.enter.prevent="addEntitySynonym">
            </div>
          </label>
          <label class="field field-full">
            <span>对象描述 *</span>
            <n-input v-model:value="form.description" type="textarea" placeholder="这个对象在业务世界中代表什么？" :autosize="{ minRows: 3 }" />
          </label>
        </div>
      </section>

      <section class="panel-card key-card">
        <div class="card-title">主键信息</div>
        <div class="form-grid key-grid">
          <label class="field">
            <span>主键 *</span>
            <n-input v-model:value="form.primaryKey.key" placeholder="unit_code" />
            <small>英文 key，用来定义对象实例的聚合口径。</small>
          </label>
          <label class="field">
            <span>主键名称 *</span>
            <n-input v-model:value="form.primaryKey.label" placeholder="责任单位编码" />
            <small>主键的中文业务名称。</small>
          </label>
          <label class="field">
            <span>主键类型 *</span>
            <n-select v-model:value="form.primaryKey.type" :options="primaryKeyTypeOptions" />
          </label>
          <label class="field field-full">
            <span>主键别名 / 同义词（可选）</span>
            <div class="tag-input">
              <span v-for="(tag, index) in form.primaryKey.synonyms" :key="`pk-${tag}-${index}`" class="tag-chip">
                {{ tag }}<button type="button" @click="removePrimaryKeySynonym(index)">×</button>
              </span>
              <input v-model="primaryKeySynonymDraft" placeholder="输入后回车添加" @keydown.enter.prevent="addPrimaryKeySynonym">
            </div>
          </label>
          <label class="field field-full">
            <span>业务描述 *</span>
            <n-input v-model:value="form.primaryKey.description" type="textarea" placeholder="用于聚合同一个对象在不同系统、表或文件中的实例记录..." :autosize="{ minRows: 3 }" />
          </label>
        </div>
        <div class="reminder"><strong>提醒：</strong>主键先在这里定义，因为对象本质是多源信息的聚合；具体哪些数据源字段映射到这个主键，进入对象详情页接入数据源时配置。</div>
      </section>

      <section class="next-card">
        <div class="next-title">创建后进入对象详情页继续补充</div>
        <div class="next-grid">
          <article class="next-item"><strong>数据源</strong><span>接入系统、表、文件资产或 API。</span></article>
          <article class="next-item"><strong>字段映射</strong><span>把来源字段映射到主键。</span></article>
          <article class="next-item"><strong>认知定义</strong><span>治理认知、AI 用途和来源证据。</span></article>
          <article class="next-item"><strong>关系配置</strong><span>连接其他对象并补充关系证据。</span></article>
        </div>
        <div class="reminder"><strong>创建页回答：</strong>这个对象叫什么、代表什么、用哪个主键聚合实例。<br><strong>详情页回答：</strong>数据从哪里来、字段如何映射到主键、有哪些认知和关系。</div>
      </section>

      <div class="actions">
        <n-button @click="goBackToEntities">取消</n-button>
        <n-button type="primary" :loading="creating" @click="handleCreate">创建并进入详情补充</n-button>
      </div>
    </main>
  </section>
</template>
<script setup lang="ts">
import { useLoading } from '@dintal/common'
import { NButton, NInput, NSelect, useMessage } from 'naive-ui'
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createEntityType } from '../api/businessMap.api'
import BusinessMapLocalPanel from '../components/BusinessMapLocalPanel.vue'
import { BackendStateEnum, EntityPrimaryKeyTypeEnum } from '../types'
import type { EntityCreateRequest, EntityPrimaryKeyType } from '../types'

const router = useRouter()
const message = useMessage()
const { loading: creating, startLoading, stopLoading } = useLoading()

const form = reactive({
  key: '',
  label: '',
  domain: null as string | null,
  description: '',
  synonyms: [] as string[],
  primaryKey: {
    key: '',
    label: '',
    type: EntityPrimaryKeyTypeEnum.String as EntityPrimaryKeyType,
    description: '',
    synonyms: [] as string[]
  }
})

const entitySynonymDraft = ref('')
const primaryKeySynonymDraft = ref('')

const domainOptions = [
  { label: '督办管理', value: 'supervision_management' },
  { label: '审核', value: 'review_audit' },
  { label: '组织', value: 'organization' },
  { label: '未分组', value: 'unassigned' }
]

const primaryKeyTypeOptions = [
  { label: 'string', value: EntityPrimaryKeyTypeEnum.String },
  { label: 'int', value: EntityPrimaryKeyTypeEnum.Int },
  { label: 'number', value: EntityPrimaryKeyTypeEnum.Number },
  { label: 'uuid', value: EntityPrimaryKeyTypeEnum.Uuid }
]

function addUniqueSynonym(list: string[], value: string): string[] {
  const tag = value.trim()
  if (!tag || list.includes(tag)) return list
  return [...list, tag]
}

function addEntitySynonym() {
  form.synonyms = addUniqueSynonym(form.synonyms, entitySynonymDraft.value)
  entitySynonymDraft.value = ''
}

function removeEntitySynonym(index: number) {
  form.synonyms = form.synonyms.filter((_, i) => i !== index)
}

function addPrimaryKeySynonym() {
  form.primaryKey.synonyms = addUniqueSynonym(form.primaryKey.synonyms, primaryKeySynonymDraft.value)
  primaryKeySynonymDraft.value = ''
}

function removePrimaryKeySynonym(index: number) {
  form.primaryKey.synonyms = form.primaryKey.synonyms.filter((_, i) => i !== index)
}

function navigateToSection(section: string) {
  router.push({ name: 'CognitiveBusinessMap', hash: `#${section}` })
}

function selectEntity(entityType: string) {
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}

function goBackToEntities() {
  router.push({ name: 'CognitiveBusinessMap', hash: '#entities' })
}

function buildRequestBody(): EntityCreateRequest {
  return {
    key: form.key.trim(),
    label: form.label.trim(),
    domain: form.domain || undefined,
    description: form.description.trim(),
    synonyms: form.synonyms,
    lifecycle_state: 'Experimental',
    primary_key: {
      key: form.primaryKey.key.trim(),
      label: form.primaryKey.label.trim(),
      type: form.primaryKey.type,
      description: form.primaryKey.description.trim(),
      synonyms: form.primaryKey.synonyms
    }
  }
}

async function handleCreate() {
  startLoading()
  const body = buildRequestBody()
  const result = await createEntityType(body)
  stopLoading()

  if (result.state !== BackendStateEnum.Ready || !result.data) {
    message.error(result.message || '创建对象失败')
    return
  }

  const entityType = result.data.key || result.data.entity_type || result.data.id || body.key
  message.success('对象已创建，进入详情补充')
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}
</script>
<style lang="scss" scoped>
.create-entity-page {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  min-height: calc(100vh - 36px);
  color: var(--color-text-primary);
}

.create-main {
  max-width: 1160px;
  padding: var(--spacing-28) var(--spacing-36) var(--spacing-64);
}

.back-link {
  @apply f-col-center;
  display: inline-flex;
  margin-bottom: var(--spacing-20);
  color: var(--color-text-tertiary);
  font-size: var(--font-size-12);
  text-decoration: none;
  cursor: pointer;

  &:hover {
    color: var(--green-10);
  }
}

.hero-card,
.panel-card,
.next-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  background: var(--color-bg-container);
  box-shadow: var(--shadow-xs);
}

.hero-card {
  margin-bottom: var(--spacing-20);
  padding: var(--spacing-28) var(--spacing-30);
}

.eyebrow,
.card-title {
  color: var(--green-9);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.eyebrow {
  margin-bottom: var(--spacing-10);
}

.page-title {
  margin: 0 0 var(--spacing-12);
  color: var(--green-10);
  font-family: Georgia, 'Times New Roman', serif;
  font-size: var(--font-size-30);
  line-height: var(--line-height-30);
}

.page-desc {
  max-width: 720px;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-14);
  line-height: 1.85;

  strong {
    color: var(--green-10);
  }
}

.panel-card {
  margin-bottom: var(--spacing-18);
  padding: var(--spacing-24) var(--spacing-26);
}

.key-card {
  border-color: var(--green-2);
  background: linear-gradient(180deg, var(--green-1), var(--color-bg-container));
}

.card-title {
  margin-bottom: var(--spacing-18);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--spacing-16);
}

.key-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.field {
  display: grid;
  gap: var(--spacing-6);

  span {
    color: var(--color-text-secondary);
    font-size: var(--font-size-12);
    font-weight: var(--font-weight-semibold);
  }

  small {
    color: var(--color-text-tertiary);
    font-size: var(--font-size-11);
    line-height: 1.5;
  }
}

.field-full {
  grid-column: 1 / -1;
}

.tag-input {
  @apply f-row;
  min-height: 45px;
  align-items: center;
  gap: var(--spacing-6);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  padding: var(--spacing-6) var(--spacing-8);

  input {
    flex: 1;
    min-width: 160px;
    border: 0;
    outline: 0;
    color: var(--color-text-primary);
    font-size: var(--font-size-12);
  }
}

.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-4);
  border-radius: var(--radius-full);
  background: var(--green-1);
  color: var(--green-10);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-4) var(--spacing-8);

  button {
    border: 0;
    background: transparent;
    color: var(--color-text-tertiary);
    cursor: pointer;
    font-size: var(--font-size-12);
    line-height: 1;
  }
}

.reminder {
  margin-top: var(--spacing-16);
  border: 1px solid var(--yellow-3);
  border-radius: var(--radius-lg);
  background: var(--yellow-1);
  color: var(--yellow-10);
  font-size: var(--font-size-12);
  line-height: 1.7;
  padding: var(--spacing-12) var(--spacing-14);

  strong {
    color: var(--yellow-10);
  }
}

.next-card {
  margin-bottom: var(--spacing-22);
  padding: var(--spacing-18) var(--spacing-20);
}

.next-title {
  margin-bottom: var(--spacing-12);
  color: var(--green-10);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
}

.next-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--spacing-10);
}

.next-item {
  display: grid;
  gap: var(--spacing-4);
  border: 1px dashed var(--green-3);
  border-radius: var(--radius-lg);
  background: var(--green-1);
  padding: var(--spacing-12) var(--spacing-10);

  strong {
    color: var(--green-10);
    font-size: var(--font-size-12);
  }

  span {
    color: var(--color-text-secondary);
    font-size: var(--font-size-11);
    line-height: 1.5;
  }
}

.actions {
  @apply f-row;
  justify-content: flex-end;
  gap: var(--spacing-10);
}

@media (max-width: 980px) {
  .form-grid,
  .key-grid,
  .next-grid {
    grid-template-columns: 1fr;
  }

  .create-main {
    padding-right: var(--spacing-22);
  }
}
</style>
