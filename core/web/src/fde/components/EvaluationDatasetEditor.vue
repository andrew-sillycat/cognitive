<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  computeWorldDiffLines,
  datasetTiers,
  formatTypedValueHint,
  importSamples,
  origins,
  portLabel,
  subjectKey,
  subjectOf,
  targetKey,
  targetName,
  type Entry,
  type Origin,
  type Subject
} from '../composables/evaluationLibrary'
import {
  draftCase,
  isBoolean,
  readCase,
  trialJSON,
  type CaseSpec,
  type DatasetTier,
  type TrialCase,
  type TrialTarget,
  type Values
} from '../composables/evaluationTrial'

const props = defineProps<{
  item?: Entry
  targets: TrialTarget[]
  initial?: TrialTarget
  autoSeed?: boolean
  defaultTier?: DatasetTier
  busy: boolean
  readonly: boolean
}>()

const emit = defineEmits<{
  cancel: []
  save: [
    data: {
      name: string
      description: string
      origin: Origin
      tier: DatasetTier
      template?: Subject
      cases: TrialCase[]
      case_specs?: Record<string, CaseSpec>
    }
  ]
}>()

const name = ref(props.item?.name ?? '')
const description = ref(props.item?.description ?? '')
const origin = ref<Origin>(props.item?.origin ?? 'manual')
const tier = ref<DatasetTier>((props.item?.tier as DatasetTier) ?? props.defaultTier ?? 'regression')
const error = ref('')
const sampleFilter = ref('')
const editMode = ref<'form' | 'json'>('form')
const upload = ref<HTMLInputElement>()
const template = ref(
  props.item?.template ? subjectKey(props.item.template) : props.initial ? targetKey(props.initial) : ''
)
const target = computed(() => props.targets.find(t => targetKey(t) === template.value))
const selected = ref(0)
const index = ref(0)

const specsMap = reactive<Record<string, CaseSpec>>(
  JSON.parse(JSON.stringify(props.item?.case_specs ?? {}))
)

const groups = computed(() => [
  {
    key: 'inputs' as const,
    title: '输入参数 (Inputs)',
    hint: '注入纯计算沙箱求值环境的标量输入',
    ports: target.value?.inputs || []
  },
  {
    key: 'expected' as const,
    title: '预期结果 (Expected Outputs)',
    hint: '用于输出端口精确匹配比对（封存答案按角色物理分权：待实现）',
    ports: target.value?.outputs || []
  }
])

function draft(c: TrialCase) {
  return {
    ...draftCase(c),
    raw: {
      inputs: JSON.stringify(c.inputs, null, 2),
      expected: JSON.stringify(c.expected, null, 2)
    }
  }
}

function blank() {
  return draft({ id: `CASE-${String(++index.value).padStart(2, '0')}`, name: '', inputs: {}, expected: {} })
}

const rows = ref(props.item?.cases?.map(draft) ?? [blank()])
const current = computed(() => rows.value[selected.value])

const currentSpec = computed<CaseSpec | undefined>(() => {
  if (!current.value) return undefined
  return specsMap[current.value.id]
})

const baseCaseRow = computed(() => {
  const baseId = currentSpec.value?.base_case_id
  if (!baseId) return undefined
  return rows.value.find(r => r.id === baseId)
})

const rootBaseCases = computed(() => rows.value.filter(r => !specsMap[r.id]?.base_case_id))

const orderedTreeRows = computed(() => {
  const q = sampleFilter.value.trim().toLowerCase()
  const matches = (r: ReturnType<typeof draft>) =>
    !q || `${r.id} ${r.name}`.toLowerCase().includes(q)

  const out: Array<{ row: ReturnType<typeof draft>; idx: number; isChild: boolean }> = []
  const placed = new Set<number>()

  rows.value.forEach((r, idx) => {
    if (specsMap[r.id]?.base_case_id) return
    const children: Array<{ row: ReturnType<typeof draft>; idx: number }> = []
    rows.value.forEach((cr, cIdx) => {
      if (specsMap[cr.id]?.base_case_id === r.id) {
        children.push({ row: cr, idx: cIdx })
      }
    })
    const showRoot = matches(r) || children.some(ch => matches(ch.row))
    if (showRoot) {
      out.push({ row: r, idx, isChild: false })
      placed.add(idx)
      for (const ch of children) {
        if (matches(ch.row) || matches(r)) {
          out.push({ row: ch.row, idx: ch.idx, isChild: true })
          placed.add(ch.idx)
        }
      }
    }
  })

  rows.value.forEach((r, idx) => {
    if (!placed.has(idx) && matches(r)) {
      out.push({ row: r, idx, isChild: Boolean(specsMap[r.id]?.base_case_id) })
    }
  })
  return out
})

const variantCount = computed(() => rows.value.filter(r => Boolean(specsMap[r.id]?.base_case_id)).length)

const liveInputDiff = computed(() => {
  if (!current.value || !baseCaseRow.value) return []
  return computeWorldDiffLines(baseCaseRow.value.inputs, current.value.inputs, currentSpec.value?.note)
})

const pristine = computed(
  () =>
    rows.value.length === 1 &&
    !current.value?.name &&
    !Object.keys(current.value?.inputs ?? {}).length &&
    !Object.keys(current.value?.expected ?? {}).length &&
    current.value?.raw.inputs === '{}' &&
    current.value?.raw.expected === '{}'
)

function ensureSpec(caseId: string): CaseSpec {
  if (!specsMap[caseId]) {
    specsMap[caseId] = {}
  }
  return specsMap[caseId]
}

function syncRawFromFields(row: ReturnType<typeof draft>) {
  if (!target.value) return
  try {
    const parsed = readCase(row, target.value)
    row.raw.inputs = JSON.stringify(parsed.inputs, null, 2)
    row.raw.expected = JSON.stringify(parsed.expected, null, 2)
  } catch {
    // Keep last raw string until valid
  }
}

function switchEditMode(mode: 'form' | 'json') {
  if (mode === 'json' && current.value && target.value) {
    syncRawFromFields(current.value)
  } else if (mode === 'form' && current.value && target.value) {
    try {
      const inVals = trialJSON<Values>(current.value.raw.inputs)
      const exVals = trialJSON<Values>(current.value.raw.expected)
      const rebuilt = draft({ id: current.value.id, name: current.value.name, inputs: inVals, expected: exVals })
      current.value.inputs = rebuilt.inputs
      current.value.expected = rebuilt.expected
      error.value = ''
    } catch {
      error.value = '当前 JSON 语法无效，请修正后再切回表单视图'
      return
    }
  }
  editMode.value = mode
}

function replace(samples: TrialCase[], source: Origin, nextSpecs?: Record<string, CaseSpec>, skipConfirm = false) {
  if (!skipConfirm && !pristine.value && !window.confirm('替换当前编辑区的全部样本？已保存的历史修订版不受影响。')) {
    return false
  }
  origin.value = source
  selected.value = 0
  rows.value = samples.map(draft)
  for (const k of Object.keys(specsMap)) delete specsMap[k]
  if (nextSpecs) {
    for (const [k, v] of Object.entries(nextSpecs)) {
      specsMap[k] = JSON.parse(JSON.stringify(v))
    }
  }
  error.value = ''
  return true
}

function pickTemplate(event: Event) {
  const input = event.target as HTMLSelectElement
  const nextVal = input.value
  if (!nextVal) {
    template.value = ''
    editMode.value = 'json'
    return
  }
  if (replace([blank()], 'manual')) {
    template.value = nextVal
    editMode.value = 'form'
  } else {
    input.value = template.value
  }
}

function loadTests(skipConfirm = false) {
  const t = target.value
  if (!t?.cases?.length) return
  if (!replace(t.cases, t.source === 'example' ? 'example' : 'unit_tests', undefined, skipConfirm)) return
  if (!name.value) name.value = `${t.name}样本集`
  if (!description.value) {
    description.value = `${origins[origin.value]} · ${t.function_id}@${t.version} (r${t.revision})`
  }
}

function addSample() {
  if (rows.value.length >= 64) return
  rows.value.push(blank())
  selected.value = rows.value.length - 1
}

function deriveVariantFromCurrent() {
  if (!current.value || rows.value.length >= 64) return
  const baseRow = currentSpec.value?.base_case_id
    ? rows.value.find(r => r.id === currentSpec.value?.base_case_id) ?? current.value
    : current.value
  const siblingCount = rows.value.filter(r => specsMap[r.id]?.base_case_id === baseRow.id).length + 1
  const newId = `${baseRow.id}-V${siblingCount}`
  const cloned: ReturnType<typeof draft> = {
    id: newId,
    name: `${baseRow.name || baseRow.id}（参数变体 ${siblingCount}）`,
    inputs: { ...baseRow.inputs },
    expected: { ...baseRow.expected },
    raw: { ...baseRow.raw }
  }
  specsMap[newId] = { base_case_id: baseRow.id }
  rows.value.push(cloned)
  selected.value = rows.value.length - 1
}

function removeCurrent() {
  if (rows.value.length <= 1 || !current.value) return
  const removedId = current.value.id
  delete specsMap[removedId]
  for (const sp of Object.values(specsMap)) {
    if (sp.base_case_id === removedId) {
      delete sp.base_case_id
    }
  }
  rows.value.splice(selected.value, 1)
  selected.value = Math.max(0, selected.value - 1)
}

function isRowComplete(row: ReturnType<typeof draft>): boolean {
  if (!row.id.trim()) return false
  if (target.value && editMode.value === 'form') {
    const inReady = target.value.inputs.every(p => !p.required || (row.inputs[p.name] !== undefined && row.inputs[p.name] !== ''))
    const outReady = target.value.outputs.every(p => row.expected[p.name] !== undefined && row.expected[p.name] !== '')
    return inReady && outReady
  }
  return row.raw.expected.trim() !== '{}' && row.raw.expected.trim() !== ''
}

async function importFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    if (file.size > 1024 * 1024) throw new Error('导入文件不能超过 1 MiB')
    const rawText = await file.text()
    const samples = importSamples(rawText)
    let importedSpecs: Record<string, CaseSpec> | undefined
    try {
      const parsedObj = trialJSON<{ case_specs?: Record<string, CaseSpec>; tier?: DatasetTier }>(rawText)
      if (parsedObj && !Array.isArray(parsedObj)) {
        importedSpecs = parsedObj.case_specs
        if (parsedObj.tier && parsedObj.tier in datasetTiers) tier.value = parsedObj.tier
      }
    } catch {
      // Standard array JSON
    }
    if (!replace(samples, 'json', importedSpecs)) return
    if (!name.value) name.value = file.name.replace(/\.json$/i, '')
  } catch (e) {
    error.value = (e as Error).message
  }
}

function exportCurrentJson() {
  try {
    const cases = collectValidatedCases()
    const cleanSpecs = collectCleanSpecs(cases)
    const blob = new Blob(
      [
        JSON.stringify(
          {
            name: name.value || 'dataset',
            origin: origin.value,
            tier: tier.value,
            cases,
            ...(Object.keys(cleanSpecs).length ? { case_specs: cleanSpecs } : {})
          },
          null,
          2
        )
      ],
      { type: 'application/json' }
    )
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${name.value.trim() || 'evaluation-dataset'}.json`
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 1000)
  } catch (e) {
    error.value = (e as Error).message
  }
}

function parseJsonBlock(id: string, label: string, text: string): Values {
  try {
    const value = trialJSON<Values>(text)
    if (
      !value ||
      typeof value !== 'object' ||
      Array.isArray(value) ||
      Object.values(value).some(v => !['number', 'string', 'boolean'].includes(typeof v))
    ) {
      throw new Error('需要扁平标量 JSON 对象')
    }
    return value
  } catch (e) {
    throw new Error(`${id} · ${label}：${(e as Error).message}`)
  }
}

function collectValidatedCases(): TrialCase[] {
  const ids = new Set<string>()
  return rows.value.map((row, i) => {
    const id = row.id.trim()
    if (!id || ids.has(id)) throw new Error(`第 ${i + 1} 条样本编号为空或存在重复：${id || '空'}`)
    ids.add(id)
    if (target.value && editMode.value === 'form') {
      return readCase({ ...row, id }, target.value)
    }
    const expected = parseJsonBlock(id, '预期结果', row.raw.expected)
    if (!Object.keys(expected).length) throw new Error(`${id} · 请填写至少一个预期输出字段`)
    const built = { id, name: row.name.trim(), inputs: parseJsonBlock(id, '输入参数', row.raw.inputs), expected }
    if (target.value) {
      return readCase(draftCase(built), target.value)
    }
    return built
  })
}

function collectCleanSpecs(cases: TrialCase[]): Record<string, CaseSpec> {
  const validIds = new Set(cases.map(c => c.id))
  const out: Record<string, CaseSpec> = {}
  for (const c of cases) {
    const sp = specsMap[c.id]
    if (!sp) continue
    const base = sp.base_case_id?.trim()
    if (base && (!validIds.has(base) || base === c.id)) continue
    if (base || sp.note?.trim()) {
      out[c.id] = {
        ...(base ? { base_case_id: base } : {}),
        ...(sp.note?.trim() ? { note: sp.note.trim() } : {})
      }
    }
  }
  return out
}

function submit() {
  error.value = ''
  try {
    if (!name.value.trim()) throw new Error('请填写数据集名称')
    const cases = collectValidatedCases()
    const cleanSpecs = collectCleanSpecs(cases)
    emit('save', {
      name: name.value.trim(),
      description: description.value.trim(),
      origin: origin.value,
      tier: tier.value,
      template: target.value && subjectOf(target.value),
      cases,
      ...(Object.keys(cleanSpecs).length ? { case_specs: cleanSpecs } : {})
    })
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(() => {
  if (props.autoSeed && !props.item && target.value?.cases?.length) {
    loadTests(true)
  }
  if (!target.value) {
    editMode.value = 'json'
  }
})
</script>

<template>
  <form class="ds-studio" @submit.prevent="submit">
    <header class="oma-topbar">
      <div class="oma-title-wrap">
        <h1>{{ readonly ? `${item?.name || '评测数据集快照'}` : item ? `编辑数据集 · ${item.name}` : '新建评测数据集' }}</h1>
        <span v-if="item" class="oma-badge ok">v{{ item.revision }} · {{ readonly ? '只读快照' : '保存后生成 v' + (item.revision + 1) }}</span>
        <span class="oma-badge pending">
          {{ origins[origin] || origin }} · {{ rows.length }} 条样本<template v-if="variantCount">（含 {{ variantCount }} 条派生变体）</template>
        </span>
      </div>

      <div class="oma-tools">
        <div class="oma-pills" role="group" aria-label="数据集分层">
          <button
            v-for="(meta, key) in datasetTiers"
            :key="key"
            type="button"
            class="oma-pill"
            :class="{ active: tier === key }"
            :disabled="readonly || busy"
            :title="meta.hint"
            @click="tier = key"
          >
            {{ meta.label }}
          </button>
          <button
            type="button"
            class="oma-pill"
            disabled
            title="待实现：标准答案按独立复核角色物理分权隔离存储尚未实现"
          >
            Sealed Holdout 封存盲测集 <b>待实现</b>
          </button>
        </div>

        <input ref="upload" type="file" accept=".json,application/json" hidden @change="importFile" />
        <button v-if="!readonly" type="button" class="oma-btn" :disabled="busy" @click="upload?.click()">
          导入 JSON
        </button>
        <button type="button" class="oma-btn" :disabled="busy" @click="exportCurrentJson">
          导出 JSON
        </button>
        <button type="button" class="oma-btn" :disabled="busy" @click="emit('cancel')">
          {{ readonly ? '返回' : '取消' }}
        </button>
        <button v-if="!readonly" type="submit" class="oma-btn primary" :disabled="busy">
          {{ item ? `保存新修订版 v${item.revision + 1}` : '保存数据集 v1' }}
        </button>
      </div>
    </header>

    <div v-if="error" class="ev-banner is-error" role="alert">
      <span class="ev-banner-main">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9" /><path d="M12 8v5M12 16h.01" /></svg>
        <span>{{ error }}</span>
      </span>
    </div>

    <!-- Dataset Identity & Function Port Contract Strip -->
    <fieldset class="ds-meta-strip" :disabled="busy || readonly">
      <label class="ev-field">
        <span class="ev-field-label">数据集名称</span>
        <input v-model="name" class="ev-input" required maxlength="128" placeholder="填写数据集名称" />
      </label>

      <label class="ev-field">
        <span class="ev-field-label">
          <span>强类型端口契约模板</span>
          <span class="ev-field-hint">{{ datasetTiers[tier].badge }}</span>
        </span>
        <div class="ds-template-row">
          <select :value="template" class="ev-select" @change="pickTemplate">
            <option value="">自由标量 JSON（不绑定特定函数）</option>
            <option v-for="t in targets" :key="targetKey(t)" :value="targetKey(t)">{{ targetName(t) }}</option>
          </select>
          <button
            v-if="!readonly && target?.cases?.length"
            type="button"
            class="oma-btn"
            @click="loadTests(false)"
          >
            复制该函数用例 ({{ target.cases.length }})
          </button>
        </div>
      </label>

      <label class="ev-field">
        <span class="ev-field-label">来源与备注说明（选填）</span>
        <input v-model="description" class="ev-input" maxlength="512" placeholder="说明样本来源或覆盖边界（请勿填入真实未脱敏生产数据）" />
      </label>
    </fieldset>

    <!-- Two-Pane Split: Left Sample List | Right Typed Port Form & Real Input Diff -->
    <div class="ds-split">
      <aside class="ds-case-rail" aria-label="测试样本列表">
        <div class="ds-rail-toolbar">
          <label class="oma-search ds-rail-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input v-model="sampleFilter" type="search" placeholder="筛选样本编号或名称…" aria-label="检索测试样本" />
          </label>
          <button
            v-if="!readonly"
            type="button"
            class="oma-btn sm"
            :disabled="busy || rows.length >= 64"
            @click="addSample"
          >
            ＋ 新增
          </button>
          <button
            v-if="!readonly && current"
            type="button"
            class="oma-btn sm"
            :disabled="busy || rows.length >= 64"
            title="复制当前样本并记录参数变化对照关系"
            @click="deriveVariantFromCurrent"
          >
            ＋ 派生变体
          </button>
        </div>

        <div class="ds-case-list" role="listbox" aria-label="样本序列">
          <button
            v-for="{ row, idx, isChild } in orderedTreeRows"
            :key="`${idx}-${row.id}`"
            type="button"
            role="option"
            class="ds-case-item"
            :class="{ 'is-active': selected === idx, 'is-child': isChild }"
            :aria-selected="selected === idx"
            @click="selected = idx"
          >
            <div class="ds-case-item-top">
              <span class="ds-case-id-group">
                <span v-if="isChild" class="ds-cf-branch" aria-hidden="true">└</span>
                <code class="ds-case-code">{{ row.id || `CASE-${idx + 1}` }}</code>
                <span v-if="isChild" class="ds-cf-tag">参数变体</span>
              </span>
              <span class="ev-verdict" :class="isRowComplete(row) ? 'passed' : 'incomplete'">
                {{ isRowComplete(row) ? '完备' : '待填' }}
              </span>
            </div>
            <span class="ds-case-name">{{ row.name || '未命名样本' }}</span>
          </button>
        </div>
      </aside>

      <div v-if="current" class="ds-editor-main">
        <div class="ds-editor-head">
          <fieldset class="ds-case-id-grid" :disabled="busy || readonly">
            <label class="ev-field">
              <span class="ev-field-label">样本编号 (Case ID)</span>
              <input v-model="current.id" class="ev-input is-mono" required maxlength="64" placeholder="CASE-01" />
            </label>
            <label class="ev-field">
              <span class="ev-field-label">样本场景名称</span>
              <input v-model="current.name" class="ev-input" maxlength="128" placeholder="说明该条样本检验的输入边界" />
            </label>
          </fieldset>

          <div class="ds-editor-actions">
            <div v-if="target" class="oma-pills" role="group" aria-label="录入模式切换">
              <button
                type="button"
                class="oma-pill"
                :class="{ active: editMode === 'form' }"
                @click="switchEditMode('form')"
              >
                强类型表单
              </button>
              <button
                type="button"
                class="oma-pill"
                :class="{ active: editMode === 'json' }"
                @click="switchEditMode('json')"
              >
                JSON 源码
              </button>
            </div>
            <button
              v-if="!readonly"
              type="button"
              class="oma-btn sm danger"
              :disabled="busy || rows.length <= 1"
              @click="removeCurrent"
            >
              移除
            </button>
          </div>
        </div>

        <!-- Real Scalar Parameter Diff vs Base Sample (+ Explicit Pending Ontology World Note) -->
        <fieldset class="oma-card ds-cf-panel" :disabled="busy || readonly">
          <div class="oma-card-head">
            <strong>基准样本参数对照</strong>
            <span class="oma-badge pending">本体对象环境快照与模拟沙箱反事实推演：待实现</span>
          </div>

          <div class="ds-cf-body">
            <div class="ds-cf-controls">
              <label class="ev-field">
                <span class="ev-field-label">关联基准样本（可选，自动对比标量输入参数差异）</span>
                <select
                  :value="currentSpec?.base_case_id || ''"
                  class="ev-select"
                  @change="
                    ($event.target as HTMLSelectElement).value
                      ? (ensureSpec(current.id).base_case_id = ($event.target as HTMLSelectElement).value)
                      : currentSpec && delete currentSpec.base_case_id
                  "
                >
                  <option value="">独立样本（不关联基准样本）</option>
                  <option
                    v-for="b in rootBaseCases.filter(r => r.id !== current?.id)"
                    :key="b.id"
                    :value="b.id"
                  >
                    对照基准：{{ b.id }} · {{ b.name || '未命名样本' }}
                  </option>
                </select>
              </label>

              <label v-if="currentSpec?.base_case_id" class="ev-field">
                <span class="ev-field-label">变体说明（选填）</span>
                <input
                  :value="currentSpec.note || ''"
                  class="ev-input"
                  maxlength="128"
                  placeholder="记录改动了哪项输入前提"
                  @input="ensureSpec(current.id).note = ($event.target as HTMLInputElement).value"
                />
              </label>
            </div>

            <div v-if="liveInputDiff.length" class="ds-diff-lines" aria-label="与关联基准样本的实际参数差异">
              <div
                v-for="(line, lIdx) in liveInputDiff"
                :key="lIdx"
                class="ds-diff-line"
                :class="`is-${line.tone}`"
              >
                <code>{{ line.text }}</code>
              </div>
            </div>
          </div>
        </fieldset>

        <!-- Typed Port Form Mode -->
        <fieldset v-if="target && editMode === 'form'" class="ds-port-groups" :disabled="busy || readonly">
          <div v-for="group in groups" :key="group.key" class="oma-card">
            <div class="oma-card-head">
              <strong>{{ group.title }}</strong>
              <span class="ev-field-hint">{{ group.hint }}</span>
            </div>

            <div class="ds-port-table">
              <div v-for="port in group.ports" :key="port.name" class="ds-port-row">
                <div class="ds-port-meta">
                  <span class="ds-port-title">
                    <strong>{{ portLabel(port.name) }}</strong>
                  </span>
                  <span class="ds-port-sub">
                    <code>{{ port.name }}</code>
                    <span class="ev-port-tag"><em>{{ port.type }}</em></span>
                  </span>
                </div>

                <div class="ds-port-control">
                  <select
                    v-if="isBoolean(port.type)"
                    v-model="current[group.key][port.name]"
                    class="ev-select"
                  >
                    <option value="">请选择布尔值…</option>
                    <option value="true">是 (true)</option>
                    <option value="false">否 (false)</option>
                  </select>
                  <input
                    v-else
                    v-model="current[group.key][port.name]"
                    class="ev-input is-mono"
                    :placeholder="`输入 ${port.type} 值`"
                    autocomplete="off"
                  />
                  <span
                    v-if="formatTypedValueHint(port.type, current[group.key][port.name])"
                    class="ds-value-hint"
                  >
                    折算核对：{{ formatTypedValueHint(port.type, current[group.key][port.name]) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </fieldset>

        <!-- Raw JSON Mode -->
        <fieldset v-else class="ds-json-grid" :disabled="busy || readonly">
          <label class="ev-field">
            <span class="ev-field-label">
              <span>输入参数 JSON (inputs)</span>
              <span class="ev-field-hint">扁平标量键值</span>
            </span>
            <textarea v-model="current.raw.inputs" class="ev-textarea is-mono" rows="10" spellcheck="false" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">
              <span>预期结果 JSON (expected)</span>
              <span class="ev-field-hint">扁平标量键值</span>
            </span>
            <textarea v-model="current.raw.expected" class="ev-textarea is-mono" rows="10" spellcheck="false" />
          </label>
        </fieldset>
      </div>
    </div>
  </form>
</template>

<style scoped>
.ds-studio {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.ds-meta-strip {
  display: grid;
  grid-template-columns: 1fr 1.45fr 1.15fr;
  gap: 12px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
}

.ds-template-row {
  display: flex;
  gap: 8px;
}

.ds-template-row .ev-select {
  flex: 1;
  min-width: 0;
}

.ds-split {
  flex: 1;
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  min-height: 0;
}

.ds-case-rail {
  border-right: 1px solid var(--om-border);
  background: var(--om-surface-2);
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.ds-rail-toolbar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--om-border);
}

.ds-rail-search {
  flex: 1;
  width: auto !important;
  min-width: 0;
}

.ds-case-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.ds-case-item {
  width: 100%;
  border: 0;
  border-bottom: 1px solid var(--om-border);
  background: transparent;
  padding: 10px 14px;
  text-align: left;
  display: grid;
  gap: 4px;
  cursor: pointer;
  color: var(--om-ink);
  font: inherit;
}

.ds-case-item.is-child {
  padding-left: 24px;
  background: rgba(148, 163, 184, 0.05);
}

.ds-case-item:hover {
  background: var(--om-hover);
}

.ds-case-item.is-active {
  background: var(--om-wash);
}

.ds-case-item-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.ds-case-id-group {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.ds-cf-branch {
  font-family: var(--om-mono);
  color: var(--ev-muted-ink);
  font-size: 12px;
}

.ds-case-code {
  font-family: var(--om-mono);
  font-size: 11.5px;
  font-weight: 640;
  color: var(--om-ink);
}

.ds-case-item.is-active .ds-case-code {
  color: var(--om-accent);
}

.ds-cf-tag {
  font-size: 10.5px;
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--om-wash);
  color: var(--om-accent);
  border: 1px solid rgba(37, 99, 235, 0.25);
  white-space: nowrap;
}

.ds-case-name {
  font-size: 12px;
  color: var(--ev-muted-ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ds-editor-main {
  padding: 16px 22px 24px;
  background: var(--om-surface);
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.ds-editor-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.ds-case-id-grid {
  flex: 1;
  min-width: 280px;
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  gap: 12px;
}

.ds-editor-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.ds-cf-body {
  padding: 12px 14px;
  display: grid;
  gap: 10px;
}

.ds-cf-controls {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.ds-diff-lines {
  display: grid;
  gap: 5px;
}

.ds-diff-line {
  padding: 6px 10px;
  border-radius: 4px;
  border: 1px solid var(--om-border);
  font-family: var(--om-mono);
  font-size: 11.5px;
}

.ds-diff-line.is-remove {
  background: var(--ev-fail-bg);
  border-color: var(--ev-fail-bd);
  color: var(--ev-fail);
}

.ds-diff-line.is-add {
  background: var(--ev-pass-bg);
  border-color: var(--ev-pass-bd);
  color: var(--ev-pass);
}

.ds-diff-line.is-change {
  background: var(--om-wash);
  border-color: rgba(37, 99, 235, 0.25);
  color: var(--om-accent);
}

.ds-port-groups {
  display: grid;
  gap: 14px;
}

.ds-port-table {
  display: grid;
  padding: 10px 14px;
  gap: 8px;
}

.ds-port-row {
  display: grid;
  grid-template-columns: minmax(210px, 36%) minmax(0, 1fr);
  align-items: start;
  gap: 14px;
  padding: 8px 10px;
  border: 1px solid var(--om-border);
  border-radius: 5px;
  background: var(--om-surface-2);
}

.ds-port-meta {
  display: grid;
  gap: 3px;
}

.ds-port-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
}

.ds-port-sub {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-family: var(--om-mono);
  font-size: 11px;
  color: var(--ev-muted-ink);
}

.ds-port-control {
  display: grid;
  gap: 5px;
}

.ds-value-hint {
  font-size: 11.5px;
  color: var(--om-accent);
  font-weight: 530;
}

.ds-json-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

@container (max-width: 980px) {
  .ds-meta-strip,
  .ds-split,
  .ds-case-id-grid,
  .ds-cf-controls,
  .ds-json-grid,
  .ds-port-row {
    grid-template-columns: 1fr;
  }
  .ds-case-rail {
    border-right: 0;
    border-bottom: 1px solid var(--om-border);
    max-height: 280px;
  }
}
</style>
