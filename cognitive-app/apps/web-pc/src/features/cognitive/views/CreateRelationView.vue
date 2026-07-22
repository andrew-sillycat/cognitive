<template>
  <section class="create-relation-page">
    <BusinessMapLocalPanel
      active-section="relations"
      :show-entity-list="false"
      @navigate="navigateToSection"
      @select-entity="selectEntity" />

    <main class="create-main">
      <a class="back-link" href="#" @click.prevent="goBackToRelations">← 返回关系列表</a>

      <section class="hero-card">
        <div class="hero-badge">Schema Contract</div>
        <div class="eyebrow">Relation Definition</div>
        <h1 class="page-title">新建关系定义</h1>
        <p class="page-desc">
          这里只创建 <strong>RelationDef</strong>：先定义关系名、中文名、描述和可选属性，再选择左右对象并配置结构来源。SQL、规则、LLM、调度和审核都不在这里配置。
        </p>
      </section>

      <section class="panel-card">
        <div class="panel-title"><span>1</span>基本信息</div>
        <div class="form-grid">
          <label class="field">
            <span>关系 *</span>
            <n-input v-model:value="form.relationType" placeholder="contains" />
            <small>英文 type，写入 RelationDef.type。</small>
          </label>
          <label class="field">
            <span>中文名 *</span>
            <n-input v-model:value="form.label" placeholder="包含任务" />
            <small>业务用户看到的关系名称。</small>
          </label>
          <label class="field">
            <span>是否支持 timeline *</span>
            <n-select v-model:value="form.timeline" :options="timelineOptions" />
            <small>默认 false；可变关系才开启。</small>
          </label>
          <label class="field field-full">
            <span>关系描述 *</span>
            <n-input v-model:value="form.description" type="textarea" placeholder="专项包含多个任务，任务通过外键字段归属于某个专项。" :autosize="{ minRows: 3 }" />
          </label>
          <label class="field field-full">
            <span>AI 用途 *</span>
            <n-input v-model:value="form.aiUsage" type="textarea" placeholder="AI 可以用这个关系做什么判断" :autosize="{ minRows: 2 }" />
          </label>
          <div class="field field-full">
            <span>关系属性（可选）</span>
            <div v-for="(property, index) in form.properties" :key="index" class="property-row">
              <n-input v-model:value="property.key" placeholder="属性名，例如 role" />
              <n-input v-model:value="property.label" placeholder="中文名，例如 责任角色" />
              <n-select v-model:value="property.type" :options="propertyTypeOptions" />
              <n-input v-model:value="property.enumDraft" placeholder="枚举值，可选" />
              <n-button quaternary type="error" @click="removeProperty(index)">删除</n-button>
            </div>
            <n-button class="add-prop" @click="addProperty">+ 添加关系属性</n-button>
            <small>属性约束由 Backend governance 返回；属性过多或需要状态流转时，应改建中间实体。</small>
          </div>
          <div class="field field-full">
            <div class="constraints">timeline=false：Gateway 对同一 source/target/relation 直接 UPSERT；timeline=true：旧关系填 effective_to，新关系插入新记录，用于 assigned_to 这类可能换主办/协办的关系。</div>
          </div>
        </div>
      </section>

      <section class="panel-card">
        <div class="panel-title"><span>2</span>选择左右对象</div>
        <div class="entity-canvas">
          <article class="object-card">
            <div class="object-head">
              <div>
                <div class="object-label">{{ sourceMeta.label }}</div>
                <div class="object-key">{{ form.sourceEntity }}</div>
              </div>
              <span class="pill">左对象</span>
            </div>
            <n-select v-model:value="form.sourceEntity" :disabled="sourceLocked" :options="entitySelectOptions" filterable />
            <div class="id-row">
              <strong>主键字段：</strong>{{ sourcePrimaryKey }} 🔒<br>
              <strong>外键候选：</strong>{{ sourceFkCopy }}
            </div>
          </article>
          <div class="relation-rail">
            <div class="rail-type">
              <strong>{{ form.relationType || 'relation_type' }}</strong>
              <span>{{ form.label || '关系中文名' }}</span>
            </div>
            <div class="rail-line">{{ form.structuralMode === RelationStructuralModeEnum.Fk ? '────────→' : '↔' }}</div>
            <div class="direction-note">{{ directionNote }}</div>
          </div>
          <article class="object-card">
            <div class="object-head">
              <div>
                <div class="object-label">{{ targetMeta.label }}</div>
                <div class="object-key">{{ form.targetEntity }}</div>
              </div>
              <span class="pill">右对象</span>
            </div>
            <n-select v-model:value="form.targetEntity" :options="entitySelectOptions" filterable />
            <div class="id-row">
              <strong>主键字段：</strong>{{ targetPrimaryKey }} 🔒<br>
              <strong>外键候选：</strong>{{ targetFkCopy }}
            </div>
          </article>
        </div>
      </section>

      <section class="panel-card">
        <div class="panel-title"><span>3</span>配置结构来源</div>
        <div class="mode-grid">
          <button :class="['mode-card', { active: form.structuralMode === RelationStructuralModeEnum.Fk }]" type="button" @click="form.structuralMode = RelationStructuralModeEnum.Fk">
            <div class="mode-title">关联 / FK</div>
            <div class="mode-copy">适用于 1:N 或 N:1。选择哪边是主键、哪边是外键，系统自动推导基数。</div>
          </button>
          <button :class="['mode-card', 'mn-mode', { active: form.structuralMode === RelationStructuralModeEnum.ManyToMany }]" type="button" @click="form.structuralMode = RelationStructuralModeEnum.ManyToMany">
            <div class="mode-title">M:N 关联</div>
            <div class="mode-copy">两边只能都是主键，中间出现关联框：选择一个实体，或上传 dataset 做关联。</div>
          </button>
        </div>

        <div class="state-strip">
          <article class="state-chip"><span>mode</span><strong>{{ modeState }}</strong></article>
          <article class="state-chip"><span>cardinality</span><strong>{{ computedCardinality }}</strong></article>
          <article class="state-chip"><span>left side</span><strong>{{ leftStateField }}</strong></article>
          <article class="state-chip"><span>right side</span><strong>{{ rightStateField }}</strong></article>
        </div>

        <div v-if="form.structuralMode === RelationStructuralModeEnum.Fk" class="config-card">
          <div class="config-head">
            <div>
              <div class="config-title">关联 / FK 配置</div>
              <p>左边主键、右边外键 = 1:N；左边外键、右边主键 = N:1。</p>
            </div>
            <span class="badge">confidence = 1.0</span>
          </div>
          <div class="form-grid two-col">
            <label class="field">
              <span>推导方向 *</span>
              <n-select v-model:value="form.fkDirection" :options="fkDirectionOptions" />
            </label>
            <label class="field">
              <span>自动推导基数</span>
              <n-input :value="computedCardinality" disabled />
            </label>
          </div>
          <div class="fk-layout">
            <label class="field">
              <span>{{ form.fkDirection === 'left_pk' ? '左边主键 🔒' : '左边外键 *' }}</span>
              <n-input v-if="form.fkDirection === 'left_pk'" :value="`${form.sourceEntity}.${sourcePrimaryKey}`" disabled />
              <n-select v-else v-model:value="form.leftForeignKey" :options="sourceFkOptions" filterable tag placeholder="选择或输入左边外键" />
            </label>
            <div class="connector">→</div>
            <label class="field">
              <span>{{ form.fkDirection === 'left_pk' ? '右边外键 *' : '右边主键 🔒' }}</span>
              <n-select v-if="form.fkDirection === 'left_pk'" v-model:value="form.rightForeignKey" :options="targetFkOptions" filterable tag placeholder="选择或输入右边外键" />
              <n-input v-else :value="`${form.targetEntity}.${targetPrimaryKey}`" disabled />
            </label>
          </div>
          <div class="form-grid two-col output-grid">
            <label class="field">
              <span>fk_location</span>
              <n-input :value="form.fkDirection === 'left_pk' ? 'right' : 'left'" disabled />
            </label>
            <label class="field">
              <span>输出结构</span>
              <n-input :value="`${leftStateField} -> ${rightStateField}`" disabled />
            </label>
          </div>
          <div class="constraints">红线：FK 只表达结构连接，不创建关系事实；用户只选择外键缺口，主键由对象定义自动锁定。</div>
        </div>

        <div v-else class="config-card mn-card">
          <div class="config-head">
            <div>
              <div class="config-title gold">M:N 关联配置</div>
              <p>M:N 时左右两边只能都是主键，中间框负责承载关联来源。</p>
            </div>
            <span class="badge gold">cardinality = many_to_many</span>
          </div>
          <div class="fk-layout">
            <label class="field">
              <span>左边主键 🔒</span>
              <n-input :value="`${form.sourceEntity}.${sourcePrimaryKey}`" disabled />
            </label>
            <div class="connector">↔</div>
            <label class="field">
              <span>右边主键 🔒</span>
              <n-input :value="`${form.targetEntity}.${targetPrimaryKey}`" disabled />
            </label>
          </div>
          <div class="middle-box">
            <article class="object-card compact"><div class="object-label">{{ form.sourceEntity }}</div><div class="object-key">主键 {{ sourcePrimaryKey }} 🔒</div></article>
            <article class="middle-card"><div>{{ form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? '关联实体' : 'Dataset' }}</div><span>{{ form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? '选择或创建实体' : '上传并映射两边 ID 列' }}</span></article>
            <article class="object-card compact"><div class="object-label">{{ form.targetEntity }}</div><div class="object-key">主键 {{ targetPrimaryKey }} 🔒</div></article>
          </div>
          <n-radio-group v-model:value="form.mnSource" class="middle-tabs">
            <n-radio-button :value="RelationManyToManySourceEnum.BridgeEntity">A 选择一个实体</n-radio-button>
            <n-radio-button :value="RelationManyToManySourceEnum.Dataset">B 上传 dataset</n-radio-button>
          </n-radio-group>
          <div v-if="form.mnSource === RelationManyToManySourceEnum.BridgeEntity" class="form-grid four-col">
            <label class="field">
              <span>选择映射实体 *</span>
              <n-select v-model:value="form.bridgeEntity" :options="bridgeEntityOptions" filterable placeholder="选择承载 M:N 映射的实体" />
            </label>
            <label class="field">
              <span>映射实体主键 *</span>
              <n-select v-model:value="form.bridgePrimaryKey" :options="bridgePrimaryFieldOptions" filterable tag :placeholder="`${form.bridgeEntity || 'MappingEntity'}.id`" />
            </label>
            <label class="field">
              <span>映射实体 left_id *</span>
              <n-select v-model:value="form.bridgeLeftFk" :options="bridgeFieldOptions" filterable tag :placeholder="`${form.bridgeEntity || 'MappingEntity'}.${sourcePrimaryKey}`" />
            </label>
            <label class="field">
              <span>映射实体 right_id *</span>
              <n-select v-model:value="form.bridgeRightFk" :options="bridgeFieldOptions" filterable tag :placeholder="`${form.bridgeEntity || 'MappingEntity'}.${targetPrimaryKey}`" />
            </label>
          </div>
          <div v-else>
            <div class="form-grid three-col">
              <div class="field">
                <span>上传 dataset *</span>
                <n-upload :max="1" accept=".csv,.xlsx,.xls,.json,.jsonl" :default-upload="false" @change="handleDatasetFileChange">
                  <n-button>选择 dataset 文件</n-button>
                </n-upload>
                <small v-if="form.datasetName">已选择：{{ form.datasetName }}</small>
              </div>
              <label class="field">
                <span>左对象 ID 列 *</span>
                <n-input v-model:value="form.datasetLeftColumn" :placeholder="sourcePrimaryKey" />
              </label>
              <label class="field">
                <span>右对象 ID 列 *</span>
                <n-input v-model:value="form.datasetRightColumn" :placeholder="targetPrimaryKey" />
              </label>
            </div>
            <table class="dataset-preview">
              <thead><tr><th>{{ sourcePrimaryKey }}</th><th>{{ targetPrimaryKey }}</th><th>effective_date</th></tr></thead>
              <tbody><tr><td>LEFT001</td><td>RIGHT102</td><td>2026-06-01</td></tr><tr><td>LEFT001</td><td>RIGHT203</td><td>2026-06-03</td></tr></tbody>
            </table>
          </div>
          <div class="constraints gold">红线：M:N 不能配置单边外键；左右两边主键锁定，中间只允许「选择实体」或「上传 dataset」两种关联方式。</div>
        </div>
      </section>

      <section class="panel-card">
        <div class="panel-title"><span>4</span>交互契约</div>
        <div class="contract-list">
          <div><code>timeline</code> 必须显式声明；默认 <code>false</code>，只有同一对对象关系会随时间替换时才设为 <code>true</code>。</div>
          <div><code>FK</code> 模式：左主键 + 右外键自动推导 <code>one_to_many</code>；左外键 + 右主键自动推导 <code>many_to_one</code>。</div>
          <div><code>M:N</code> 模式：左右字段强制锁定为两边对象主键，中间框展示 <code>bridge_entity</code> 或 <code>dataset</code>。</div>
          <div>本页只处理结构来源；执行引擎、调度、试跑、审核在详情 / 逻辑页处理。</div>
        </div>
      </section>

      <div class="footer-note"><strong>创建页回答：</strong>关系基本信息、关系属性、左右对象，以及结构上是 FK 直连还是 M:N 中间承载。<br><strong>详情 / 逻辑 / 调度页回答：</strong>这些关系事实如何由 SQL、规则、LLM、导入、人工流程产生，以及如何试跑、审核和落库。</div>
      <div class="actions">
        <n-button @click="goBackToRelations">取消</n-button>
        <n-button type="primary" :loading="creating" @click="handleCreate">创建关系</n-button>
      </div>
    </main>
  </section>
</template>

<script setup lang="ts">
import { useLoading } from '@dintal/common'
import { NButton, NInput, NRadioButton, NRadioGroup, NSelect, NUpload, useMessage } from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import { computed, onMounted, reactive, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createRelation, getBusinessMapEntities } from '../api/businessMap.api'
import BusinessMapLocalPanel from '../components/BusinessMapLocalPanel.vue'
import {
  BackendStateEnum,
  RelationCardinalityEnum,
  RelationManyToManySourceEnum,
  RelationStructuralModeEnum,
  RelationTimelineEnum
} from '../types'
import type { RelationCreateRequest, RelationManyToManySource, RelationStructuralMode, RelationTimeline } from '../types'

interface EntityOption {
  label: string
  value: string
  primaryKey: string
  fields: string[]
  fkFields: string[]
}

const router = useRouter()
const route = useRoute()
const message = useMessage()
const { loading: creating, startLoading, stopLoading } = useLoading()

const defaultSourceEntity: EntityOption = { label: '专项', value: 'SpecialItem', primaryKey: 'GUID0', fields: ['GUID0', 'ITEM_NAME', 'OWNER_UNIT'], fkFields: ['ITEM_GUID', 'UNIT_GUID'] }
const defaultTargetEntity: EntityOption = { label: '任务', value: 'Task', primaryKey: 'TASK_GUID', fields: ['TASK_GUID', 'ITEM_GUID', 'UNIT_GUID'], fkFields: ['ITEM_GUID', 'UNIT_GUID'] }
const fallbackEntities: EntityOption[] = [
  defaultSourceEntity,
  defaultTargetEntity,
  { label: '医生', value: 'Doctor', primaryKey: 'doctor_id', fields: ['doctor_id', 'doctor_name', 'dept_id'], fkFields: ['dept_id', 'hospital_id'] },
  { label: '患者', value: 'Patient', primaryKey: 'patient_id', fields: ['patient_id', 'patient_name', 'doctor_id'], fkFields: ['doctor_id', 'case_id'] }
]

const loadedEntities = reactive<{ items: EntityOption[] }>({ items: [] })
const routeSourceEntity = computed(() => String(route.query.sourceEntity || ''))
const sourceLocked = computed(() => route.query.sourceLocked === 'true' && !!routeSourceEntity.value)
const entityOptions = computed(() => loadedEntities.items.length ? loadedEntities.items : fallbackEntities)
const entitySelectOptions = computed(() => entityOptions.value.map((entity) => ({ label: `${entity.value} · ${entity.label}`, value: entity.value })))

const form = reactive({
  relationType: 'contains',
  label: '包含任务',
  timeline: RelationTimelineEnum.Disabled as RelationTimeline,
  description: '专项包含多个任务，任务通过外键字段归属于某个专项。',
  aiUsage: '',
  sourceEntity: routeSourceEntity.value || defaultSourceEntity.value,
  targetEntity: defaultTargetEntity.value,
  structuralMode: RelationStructuralModeEnum.Fk as RelationStructuralMode,
  fkDirection: 'left_pk' as 'left_pk' | 'right_pk',
  leftForeignKey: '',
  rightForeignKey: '',
  mnSource: RelationManyToManySourceEnum.BridgeEntity as RelationManyToManySource,
  bridgeEntity: 'VisitRecord',
  bridgePrimaryKey: '',
  bridgeLeftFk: '',
  bridgeRightFk: '',
  datasetName: '',
  datasetLeftColumn: '',
  datasetRightColumn: '',
  properties: [{ key: '', label: '', type: 'string' as const, enumDraft: '' }]
})

const timelineOptions = [
  { label: '否：同一对只保留一条关系', value: RelationTimelineEnum.Disabled },
  { label: '是：同一对允许按时间段多条记录', value: RelationTimelineEnum.Enabled }
]
const fkDirectionOptions = [
  { label: '左边主键 → 右边外键（1:N）', value: 'left_pk' },
  { label: '左边外键 → 右边主键（N:1）', value: 'right_pk' }
]
const propertyTypeOptions = [
  { label: 'string', value: 'string' },
  { label: 'number', value: 'number' },
  { label: 'boolean', value: 'boolean' }
]

const sourceMeta = computed(() => findEntity(form.sourceEntity))
const targetMeta = computed(() => findEntity(form.targetEntity))
const sourcePrimaryKey = computed(() => sourceMeta.value.primaryKey)
const targetPrimaryKey = computed(() => targetMeta.value.primaryKey)
const sourceFkCopy = computed(() => sourceMeta.value.fkFields.map((field) => `${sourceMeta.value.value}.${field}`).join('、') || '—')
const targetFkCopy = computed(() => targetMeta.value.fkFields.map((field) => `${targetMeta.value.value}.${field}`).join('、') || '—')
const computedCardinality = computed(() => form.structuralMode === RelationStructuralModeEnum.ManyToMany ? RelationCardinalityEnum.ManyToMany : form.fkDirection === 'left_pk' ? RelationCardinalityEnum.OneToMany : RelationCardinalityEnum.ManyToOne)
const modeState = computed(() => form.structuralMode === RelationStructuralModeEnum.Fk ? '关联 / FK' : 'M:N 关联')
const sourceFkOptions = computed(() => buildFieldOptions(sourceMeta.value))
const targetFkOptions = computed(() => buildFieldOptions(targetMeta.value))
const bridgeMeta = computed(() => findEntity(form.bridgeEntity))
const bridgeEntityOptions = computed(() => entityOptions.value.map((entity) => ({ label: `${entity.value} · ${entity.label}`, value: entity.value })))
const bridgePrimaryFieldOptions = computed(() => buildAllFieldOptions(bridgeMeta.value))
const bridgeFieldOptions = computed(() => buildFieldOptions(bridgeMeta.value))
const leftStateField = computed(() => {
  if (form.structuralMode === RelationStructuralModeEnum.ManyToMany) return `${form.sourceEntity}.${sourcePrimaryKey.value}`
  return form.fkDirection === 'left_pk' ? `${form.sourceEntity}.${sourcePrimaryKey.value}` : form.leftForeignKey
})
const rightStateField = computed(() => {
  if (form.structuralMode === RelationStructuralModeEnum.ManyToMany) return `${form.targetEntity}.${targetPrimaryKey.value}`
  return form.fkDirection === 'left_pk' ? form.rightForeignKey : `${form.targetEntity}.${targetPrimaryKey.value}`
})
const directionNote = computed(() => {
  if (form.structuralMode === RelationStructuralModeEnum.ManyToMany) return 'M:N 时左右两边都是主键，中间框承载关联。'
  return form.fkDirection === 'left_pk' ? '左边主键、右边外键时，自动推导为 1:N。' : '左边外键、右边主键时，自动推导为 N:1。'
})

watch(entityOptions, (options) => {
  form.sourceEntity = routeSourceEntity.value || options[0]?.value || ''
  form.targetEntity = options.find((item) => item.value !== form.sourceEntity)?.value || form.sourceEntity
  syncDefaultJoinFields()
}, { immediate: true })
watch([() => form.sourceEntity, () => form.targetEntity, () => form.fkDirection, () => form.structuralMode], syncDefaultJoinFields)
watch(() => form.bridgeEntity, () => {
  form.bridgePrimaryKey = ''
  form.bridgeLeftFk = ''
  form.bridgeRightFk = ''
  syncDefaultJoinFields()
})

function findEntity(value: string): EntityOption {
  return entityOptions.value.find((entity) => entity.value === value) || defaultSourceEntity
}

function buildFieldOptions(entity: EntityOption) {
  const values = entity.fkFields.length ? entity.fkFields : entity.fields
  return values.map((field) => ({ label: `${entity.value}.${field} · string`, value: `${entity.value}.${field}` }))
}

function buildAllFieldOptions(entity: EntityOption) {
  return entity.fields.map((field) => ({ label: `${entity.value}.${field} · string`, value: `${entity.value}.${field}` }))
}

function syncDefaultJoinFields() {
  if (form.structuralMode === RelationStructuralModeEnum.ManyToMany) {
    const bridgePrefix = form.bridgeEntity || 'MappingEntity'
    form.bridgePrimaryKey = form.bridgePrimaryKey || `${bridgePrefix}.${bridgeMeta.value.primaryKey}`
    form.bridgeLeftFk = form.bridgeLeftFk || bridgeFieldOptions.value.find((field) => field.value.endsWith(sourcePrimaryKey.value))?.value || `${bridgePrefix}.${sourcePrimaryKey.value}`
    form.bridgeRightFk = form.bridgeRightFk || bridgeFieldOptions.value.find((field) => field.value.endsWith(targetPrimaryKey.value))?.value || `${bridgePrefix}.${targetPrimaryKey.value}`
    form.datasetLeftColumn = form.datasetLeftColumn || sourcePrimaryKey.value
    form.datasetRightColumn = form.datasetRightColumn || targetPrimaryKey.value
    return
  }
  if (form.fkDirection === 'left_pk') {
    form.rightForeignKey = form.rightForeignKey || targetFkOptions.value[0]?.value || ''
    return
  }
  form.leftForeignKey = form.leftForeignKey || sourceFkOptions.value[0]?.value || ''
}

function addProperty() {
  form.properties.push({ key: '', label: '', type: 'string', enumDraft: '' })
}

function removeProperty(index: number) {
  form.properties = form.properties.filter((_, i) => i !== index)
}

function handleDatasetFileChange(data: { fileList: UploadFileInfo[] }) {
  const file = data.fileList[0]?.file
  form.datasetName = file?.name || ''
}

function requireValue(value: string, copy: string): boolean {
  if (value.trim()) return true
  message.warning(copy)
  return false
}

function buildRequestBody(): RelationCreateRequest | null {
  if (!requireValue(form.relationType, '请填写关系')) return null
  if (!requireValue(form.label, '请填写中文名')) return null
  if (!requireValue(form.sourceEntity, '请选择左对象')) return null
  if (!requireValue(form.targetEntity, '请选择右对象')) return null
  if (!requireValue(form.description, '请填写关系描述')) return null

  const properties = form.properties
    .filter((property) => property.key.trim() && property.label.trim())
    .map((property) => ({
      key: property.key.trim(),
      label: property.label.trim(),
      type: property.type,
      enum_values: property.enumDraft.split(',').map((item) => item.trim()).filter(Boolean)
    }))

  if (form.structuralMode === RelationStructuralModeEnum.Fk) {
    const sourceField = form.fkDirection === 'left_pk' ? `${form.sourceEntity}.${sourcePrimaryKey.value}` : form.leftForeignKey.trim()
    const targetField = form.fkDirection === 'left_pk' ? form.rightForeignKey.trim() : `${form.targetEntity}.${targetPrimaryKey.value}`
    if (!requireValue(sourceField, '请填写左边外键')) return null
    if (!requireValue(targetField, '请填写右边外键')) return null

    return {
      relation_type: form.relationType.trim(),
      label: form.label.trim(),
      source_entity: form.sourceEntity,
      target_entity: form.targetEntity,
      cardinality: computedCardinality.value,
      timeline: form.timeline === RelationTimelineEnum.Enabled,
      connection_key: `${sourceField} -> ${targetField}`,
      description: form.description.trim(),
      ai_usage: form.aiUsage.trim(),
      properties_schema: properties,
      structural_source: {
        mode: RelationStructuralModeEnum.Fk,
        fk_location: form.fkDirection === 'left_pk' ? 'right' : 'left',
        source_field: sourceField,
        target_field: targetField
      }
    }
  }

  if (form.mnSource === RelationManyToManySourceEnum.BridgeEntity) {
    if (!requireValue(form.bridgeEntity, '请选择映射实体')) return null
    if (!requireValue(form.bridgePrimaryKey, '请选择映射实体主键')) return null
    if (!requireValue(form.bridgeLeftFk, '请选择映射实体 left_id')) return null
    if (!requireValue(form.bridgeRightFk, '请选择映射实体 right_id')) return null
  }
  if (form.mnSource === RelationManyToManySourceEnum.Dataset && !requireValue(form.datasetName, '请上传 dataset')) return null

  const sourceField = `${form.sourceEntity}.${sourcePrimaryKey.value}`
  const targetField = `${form.targetEntity}.${targetPrimaryKey.value}`
  return {
    relation_type: form.relationType.trim(),
    label: form.label.trim(),
    source_entity: form.sourceEntity,
    target_entity: form.targetEntity,
    cardinality: RelationCardinalityEnum.ManyToMany,
    timeline: form.timeline === RelationTimelineEnum.Enabled,
    connection_key: `${sourceField} <-> ${targetField}`,
    description: form.description.trim(),
    ai_usage: form.aiUsage.trim(),
    properties_schema: properties,
    structural_source: {
      mode: RelationStructuralModeEnum.ManyToMany,
      source: form.mnSource,
      bridge_entity: form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? form.bridgeEntity.trim() : undefined,
      bridge_primary_field: form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? form.bridgePrimaryKey.trim() : undefined,
      dataset_name: form.mnSource === RelationManyToManySourceEnum.Dataset ? form.datasetName.trim() : undefined,
      source_field: form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? form.bridgeLeftFk.trim() || `${form.bridgeEntity}.${sourcePrimaryKey.value}` : form.datasetLeftColumn.trim() || sourcePrimaryKey.value,
      target_field: form.mnSource === RelationManyToManySourceEnum.BridgeEntity ? form.bridgeRightFk.trim() || `${form.bridgeEntity}.${targetPrimaryKey.value}` : form.datasetRightColumn.trim() || targetPrimaryKey.value
    }
  }
}

async function handleCreate() {
  const body = buildRequestBody()
  if (!body) return
  startLoading()
  const result = await createRelation(body)
  stopLoading()
  if (result.state !== BackendStateEnum.Ready) {
    message.error(result.message || '创建关系失败')
    return
  }
  message.success('关系已创建')
  goBackToRelations()
}

function goBackToRelations() {
  router.push({ name: 'CognitiveBusinessMap', query: { page: 'relations' } })
}

function navigateToSection(section: string) {
  router.push({ name: 'CognitiveBusinessMap', query: { page: section } })
}

function selectEntity(entityType: string) {
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}

onMounted(async () => {
  const result = await getBusinessMapEntities({})
  if (result.state !== BackendStateEnum.Ready || !result.data) return
  loadedEntities.items = result.data.items.map((entity) => ({
    label: entity.alias || entity.name,
    value: entity.name,
    primaryKey: 'id',
    fields: ['id'],
    fkFields: ['id']
  }))
})
</script>

<style lang="scss" scoped>
.create-relation-page {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  min-height: calc(100vh - 36px);
  color: var(--color-text-primary);
}

.create-main {
  max-width: 1160px;
  padding: var(--spacing-30) var(--spacing-36) var(--spacing-64);
}

.back-link {
  display: inline-block;
  margin-bottom: var(--spacing-18);
  color: var(--color-text-secondary);
  font-size: var(--font-size-12);
  text-decoration: none;
}

.hero-card,
.panel-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-2xl);
  background: var(--color-bg-container);
  box-shadow: var(--shadow-sm);
  margin-bottom: var(--spacing-18);
}

.hero-card {
  position: relative;
  overflow: hidden;
  padding: var(--spacing-28) var(--spacing-30);
}

.hero-badge {
  position: absolute;
  top: var(--spacing-24);
  right: var(--spacing-26);
  border: 1px solid var(--green-2);
  border-radius: var(--radius-full);
  background: var(--color-bg-container);
  color: var(--green-10);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-6) var(--spacing-12);
}

.eyebrow,
.panel-title {
  color: var(--green-10);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.page-title {
  margin: var(--spacing-10) 0;
  color: var(--green-10);
  font-family: Georgia, 'Times New Roman', serif;
  font-size: var(--font-size-30);
  line-height: var(--line-height-30);
}

.page-desc {
  max-width: 820px;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-14);
  line-height: 1.85;

  strong {
    color: var(--green-10);
  }
}

.panel-card {
  padding: var(--spacing-24) var(--spacing-26);
}

.panel-title {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-16);

  span {
    display: inline-grid;
    width: var(--spacing-22);
    height: var(--spacing-22);
    place-items: center;
    border-radius: var(--radius-full);
    background: var(--green-10);
    color: var(--color-bg-container);
  }
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--spacing-14);

  &.two-col {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  &.three-col {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

.field {
  display: grid;
  gap: var(--spacing-6);

  span {
    color: var(--color-text-secondary);
    font-size: var(--font-size-11);
    font-weight: var(--font-weight-bold);
  }

  small {
    color: var(--color-text-tertiary);
    font-size: var(--font-size-10);
    line-height: 1.5;
  }
}

.field-full {
  grid-column: 1 / -1;
}

.property-row {
  display: grid;
  grid-template-columns: 1fr 1fr 110px 1fr 72px;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-8);
}

.add-prop {
  width: fit-content;
  margin: var(--spacing-8) 0;
}

.entity-canvas {
  display: grid;
  grid-template-columns: minmax(220px, 1fr) 250px minmax(220px, 1fr);
  align-items: center;
  gap: var(--spacing-18);
}

.object-card {
  display: grid;
  gap: var(--spacing-12);
  border: 1px solid var(--green-2);
  border-radius: var(--radius-xl);
  background: var(--color-bg-container);
  padding: var(--spacing-18);

  &.compact {
    min-height: 108px;
    align-content: center;
  }
}

.object-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-12);
}

.object-label {
  color: var(--green-10);
  font-size: var(--font-size-18);
  font-weight: var(--font-weight-bold);
}

.object-key,
.id-row,
.direction-note,
.mode-copy,
.contract-list,
.config-head p {
  color: var(--color-text-secondary);
  font-size: var(--font-size-11);
  line-height: 1.65;
}

.pill,
.badge {
  border-radius: var(--radius-full);
  background: var(--green-1);
  color: var(--green-10);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-4) var(--spacing-8);
  white-space: nowrap;

  &.gold {
    background: var(--yellow-1);
    color: var(--yellow-10);
  }
}

.id-row {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--spacing-10);
}

.relation-rail {
  text-align: center;
}

.rail-type {
  display: inline-flex;
  min-width: 150px;
  flex-direction: column;
  gap: var(--spacing-2);
  border: 2px solid var(--green-2);
  border-radius: var(--radius-full);
  background: var(--color-bg-container);
  color: var(--green-10);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-8) var(--spacing-16);

  span {
    color: var(--color-text-tertiary);
    font-size: var(--font-size-10);
  }
}

.rail-line {
  margin: var(--spacing-8) 0 var(--spacing-10);
  color: var(--green-10);
  font-size: var(--font-size-22);
  letter-spacing: -2px;
}

.mode-grid,
.state-strip,
.middle-box {
  display: grid;
  gap: var(--spacing-14);
}

.mode-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.mode-card {
  border: 2px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  background: var(--color-bg-container);
  cursor: pointer;
  padding: var(--spacing-18);
  text-align: left;

  &.active {
    border-color: var(--green-10);
    background: linear-gradient(180deg, var(--green-1), var(--color-bg-container));
  }

  &.mn-mode .mode-title {
    color: var(--yellow-10);
  }

  &.mn-mode.active {
    border-color: var(--yellow-5);
    background: linear-gradient(180deg, var(--yellow-1), var(--color-bg-container));
  }
}

.mode-title,
.config-title {
  color: var(--green-10);
  font-weight: var(--font-weight-bold);

  &.gold {
    color: var(--yellow-10);
  }
}

.mode-title {
  margin-bottom: var(--spacing-6);
  font-size: var(--font-size-16);
}

.state-strip {
  grid-template-columns: repeat(4, minmax(0, 1fr));
  margin: var(--spacing-14) 0;
}

.state-chip {
  border: 1px solid var(--green-2);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  padding: var(--spacing-10);

  span {
    color: var(--color-text-tertiary);
    font-size: var(--font-size-10);
    font-weight: var(--font-weight-bold);
    text-transform: uppercase;
  }

  strong {
    display: block;
    margin-top: var(--spacing-4);
    color: var(--green-10);
    font-size: var(--font-size-11);
  }
}

.config-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  background: var(--color-bg-layout);
  padding: var(--spacing-18);

  &.mn-card {
    border-color: var(--yellow-3);
  }
}

.config-head {
  @apply f-row;
  justify-content: space-between;
  gap: var(--spacing-16);
  margin-bottom: var(--spacing-14);
}

.fk-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 68px minmax(0, 1fr);
  align-items: end;
  gap: var(--spacing-12);
  margin-top: var(--spacing-14);
}

.connector {
  color: var(--green-10);
  font-size: var(--font-size-24);
  font-weight: var(--font-weight-bold);
  text-align: center;
}

.output-grid {
  margin-top: var(--spacing-14);
}

.middle-box {
  grid-template-columns: 1fr 190px 1fr;
  align-items: center;
  margin-top: var(--spacing-14);
}

.middle-card {
  border: 1px dashed var(--yellow-5);
  border-radius: var(--radius-xl);
  background: var(--yellow-1);
  color: var(--yellow-10);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-16);
  text-align: center;

  span {
    display: block;
    margin-top: var(--spacing-6);
    color: var(--color-text-secondary);
    font-size: var(--font-size-10);
  }
}

.middle-tabs {
  display: flex;
  gap: var(--spacing-8);
  margin: var(--spacing-12) 0;
}

.dataset-preview {
  width: 100%;
  margin-top: var(--spacing-12);
  border-collapse: collapse;
  overflow: hidden;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  background: var(--color-bg-container);
  font-size: var(--font-size-11);

  th,
  td {
    border-bottom: 1px solid var(--color-border-light);
    padding: var(--spacing-8) var(--spacing-10);
    text-align: left;
  }

  th {
    color: var(--color-text-tertiary);
    font-size: var(--font-size-10);
    text-transform: uppercase;
  }
}

.constraints,
.footer-note {
  margin-top: var(--spacing-12);
  border-left: 3px solid var(--green-3);
  border-radius: 0 var(--radius-lg) var(--radius-lg) 0;
  background: var(--green-1);
  color: var(--color-text-secondary);
  font-size: var(--font-size-12);
  line-height: 1.75;
  padding: var(--spacing-10) var(--spacing-12);

  &.gold {
    border-left-color: var(--yellow-5);
    background: var(--yellow-1);
  }

  strong,
  code {
    color: var(--green-10);
  }
}

.contract-list {
  display: grid;
  gap: var(--spacing-8);

  code {
    border-radius: var(--radius-sm);
    background: var(--color-bg-layout);
    padding: var(--spacing-2) var(--spacing-4);
  }
}

.footer-note {
  margin-bottom: var(--spacing-18);
  border-color: var(--yellow-5);
  background: var(--yellow-1);
}

.actions {
  @apply f-row;
  justify-content: flex-end;
  gap: var(--spacing-10);
}

@media (max-width: 980px) {
  .create-relation-page,
  .form-grid,
  .form-grid.two-col,
  .form-grid.three-col,
  .property-row,
  .entity-canvas,
  .mode-grid,
  .state-strip,
  .fk-layout,
  .middle-box {
    grid-template-columns: 1fr;
  }

  .hero-badge {
    position: static;
    display: inline-block;
    margin-bottom: var(--spacing-10);
  }
}
</style>
