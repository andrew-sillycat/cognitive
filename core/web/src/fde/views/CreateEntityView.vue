<template>
  <section class="create-entity-page">
    <main class="create-main">
      <a class="back-link" href="#" @click.prevent="goBackToEntities">← 返回 Object Types</a>

      <section class="hero-card">

        <h1 class="page-title">新建 Object Type</h1>
        <p class="page-desc">
          先确认它为什么是<strong>独立业务对象</strong>，再建立稳定<strong>主身份</strong>。属性、联邦绑定、对象视图和消费投影进入对象工作台后逐步补齐。
        </p>
      </section>

      <section class="panel-card">
        <div class="card-title"><span class="step-index">01</span>对象边界</div>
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
            <span>业务边界 *</span>
            <n-input v-model:value="form.description" type="textarea" placeholder="这个对象代表什么，何时开始和结束？" :autosize="{ minRows: 3 }" />
            <small>不要写“某张表中的一行”。对象定义业务身份与治理边界，不定义统一存储结构。</small>
          </label>
        </div>
      </section>

      <section class="panel-card">
        <div class="card-title"><span class="step-index">02</span>业务自治判断</div>
        <div class="autonomy-list">
          <label v-for="item in autonomyItems" :key="item.key" class="autonomy-item">
            <input v-model="autonomy[item.key]" type="checkbox">
            <span><strong>{{ item.label }}</strong><small>{{ item.description }}</small></span>
            <em>对象依据</em>
          </label>
        </div>
        <div :class="['autonomy-result', { warn: autonomyCount < 2 }]">
          {{ autonomyCount }} / 4 项成立。至少两项成立时通常值得建立独立对象；存储位置、数据量和文件形态不作为拆分依据。
        </div>
      </section>

      <section class="panel-card key-card">
        <div class="card-title"><span class="step-index">03</span>最小身份契约</div>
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
        <div class="reminder"><strong>身份门禁：</strong>主身份发布为单值、对象内保存的稳定属性。来源身份、组合身份、实体解析和冲突策略进入对象工作台后继续补充。</div>
      </section>

      <section class="next-card">
        <div class="next-title">创建后进入对象工作台继续补充</div>
        <div class="next-grid">
          <article class="next-item"><strong>01 对象边界</strong><span>完善公开契约与拆分判断。</span></article>
          <article class="next-item"><strong>02 身份契约</strong><span>补充来源身份与解析策略。</span></article>
          <article class="next-item"><strong>03 属性定义</strong><span>声明模态、基数、时态与承载。</span></article>
          <article class="next-item"><strong>04 联邦绑定</strong><span>绑定逻辑连接、定位和查询能力。</span></article>
          <article class="next-item"><strong>05 对象视图</strong><span>按角色选择属性与完整性。</span></article>
          <article class="next-item"><strong>06 消费投影</strong><span>配置图、搜索、时序和向量副本。</span></article>
          <article class="next-item"><strong>07 发布检查</strong><span>验证兼容性、权限和外部依赖。</span></article>
        </div>
        <div class="reminder"><strong>职责边界：</strong>关系、逻辑和行动在企业本体对应功能中独立定义；对象工作台只展示其引用影响。</div>
      </section>

      <div class="actions">
        <n-button @click="goBackToEntities">取消</n-button>
        <n-button type="primary" :loading="creating" @click="handleCreate">创建草稿</n-button>
      </div>
    </main>
  </section>
</template>
<script setup lang="ts">
import { useLoading } from '@dintal/common'
import { NButton, NInput, NSelect, useMessage } from 'naive-ui'
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createEntityType } from '../api/businessMap.api'
import { ServiceStateEnum, EntityPrimaryKeyTypeEnum } from '../types'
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
type AutonomyKey = 'identity' | 'lifecycle' | 'governance' | 'behavior'
const autonomy = reactive<Record<AutonomyKey, boolean>>({ identity: true, lifecycle: true, governance: true, behavior: true })
const autonomyItems: Array<{ key: AutonomyKey; label: string; description: string }> = [
  { key: 'identity', label: '有独立业务身份', description: '会被跨系统或跨流程稳定引用。' },
  { key: 'lifecycle', label: '有独立生命周期', description: '创建、变更和失效可独立发生。' },
  { key: 'governance', label: '需要独立权限或审计', description: '有自己的可见范围、责任人与审计记录。' },
  { key: 'behavior', label: '会独立参与关系或行动', description: '能被关联、认领、审批或执行行动。' }
]
const autonomyCount = computed(() => Object.values(autonomy).filter(Boolean).length)

const domainOptions = [
  { label: '督办管理', value: 'supervision_management' },
  { label: '审核', value: 'review_audit' },
  { label: '组织', value: 'organization' },
  { label: '未分组', value: 'unassigned' }
]

const primaryKeyTypeOptions = [
  { label: 'string', value: EntityPrimaryKeyTypeEnum.String },
  { label: 'int', value: EntityPrimaryKeyTypeEnum.Int }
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

function goBackToEntities() {
  router.push({ name: 'CognitiveBusinessMap', query: { page: 'entities' } })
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
  if (!/^[A-Z][A-Za-z0-9]*$/.test(form.key.trim())) {
    message.warning('对象 key 必须使用 PascalCase，例如 Task')
    return
  }
  if (!form.label.trim() || !form.domain || !form.description.trim()) {
    message.warning('请完整填写对象名称、所属领域与业务边界')
    return
  }
  if (autonomyCount.value < 2) {
    message.warning('当前业务自治依据不足，更适合作为已有对象的属性')
    return
  }
  if (!form.primaryKey.key.trim() || !form.primaryKey.label.trim() || !form.primaryKey.description.trim()) {
    message.warning('请完整定义主身份字段')
    return
  }
  startLoading()
  const body = buildRequestBody()
  const result = await createEntityType(body)
  stopLoading()

  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    message.error(result.message || '创建对象失败')
    return
  }

  if (result.data.status === 'pending_approval') {
    message.success('已提交对象提案，等待审批。提案编号 ' + (result.data.approval_id || body.key))
    goBackToEntities()
    return
  }
  const entityType = result.data.key || result.data.entity_type || result.data.id || body.key
  message.success('对象已创建，进入详情补充')
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}
</script>
<style lang="scss" scoped>
.create-entity-page {
  display: block;
  min-height: calc(100vh - 36px);
  background: #f3f6f5;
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
  border-radius: 8px;
  background: var(--color-bg-container);
  box-shadow: none;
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
  font-family: system-ui, sans-serif;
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
  background: var(--color-bg-container);
}

.card-title {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-18);
}

.step-index {
  display: inline-grid;
  width: 23px;
  height: 23px;
  place-items: center;
  border-radius: 5px;
  background: var(--green-9);
  color: #fff;
  font-size: 9px;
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

.autonomy-list {
  border-top: 1px solid var(--color-border-light);
}

.autonomy-item {
  display: grid;
  grid-template-columns: 18px minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--spacing-10);
  border-bottom: 1px solid var(--color-border-light);
  padding: var(--spacing-12) 0;

  input { accent-color: var(--green-9); }
  strong { display: block; font-size: var(--font-size-12); }
  small { display: block; margin-top: var(--spacing-2); color: var(--color-text-tertiary); font-size: var(--font-size-11); }
  em { border-radius: 4px; background: var(--green-1); color: var(--green-10); font-size: 9px; font-style: normal; font-weight: 800; padding: 4px 7px; }
}

.autonomy-result {
  margin-top: var(--spacing-14);
  border-left: 3px solid var(--green-8);
  background: var(--green-1);
  color: var(--green-10);
  font-size: var(--font-size-11);
  line-height: 1.6;
  padding: var(--spacing-10) var(--spacing-12);

  &.warn { border-left-color: var(--yellow-8); background: var(--yellow-1); color: var(--yellow-10); }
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
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--spacing-10);
}

.next-item {
  display: grid;
  gap: var(--spacing-4);
  border: 1px dashed var(--green-3);
  border-radius: 6px;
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

@media (max-width: 620px) {
  .create-main { padding: var(--spacing-18) var(--spacing-14) var(--spacing-48); }
  .autonomy-item { grid-template-columns: 18px minmax(0, 1fr); }
  .autonomy-item em { grid-column: 2; justify-self: start; }
  .actions { align-items: stretch; flex-direction: column; }
}
</style>
