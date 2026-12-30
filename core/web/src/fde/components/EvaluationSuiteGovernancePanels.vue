<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  datasetTiers,
  failureCategoryLabels,
  refOf,
  subjectOf,
  targetKey,
  targetName,
  verdicts,
  type Entry,
  type Link,
  type Subject
} from '../composables/evaluationLibrary'
import {
  trialJSON,
  type EvaluatorSpec,
  type Report,
  type TrialCase,
  type TrialTarget,
  type Values
} from '../composables/evaluationTrial'

const props = defineProps<{
  mode: 'evaluators' | 'reviews' | 'gates'
  embedded?: boolean
  writable: boolean
  busy: boolean
  builtinEvaluators: EvaluatorSpec[]
  customEvaluators: Entry[]
  reviews: Entry[]
  datasets: Entry[]
  catalog: TrialTarget[]
  currentSuite?: Entry
  latestRun?: Entry
  latestReport?: Report
}>()

const emit = defineEmits<{
  'save-evaluator': [payload: Omit<EvaluatorSpec, 'id' | 'revision' | 'builtin' | 'implemented'>]
  'archive-evaluator': [item: Entry]
  'create-review': [
    payload: {
      name: string
      failure_category: string
      decision: 'confirmed_issue' | 'needs_revision' | 'rejected_signal'
      production_diff: string
      reviewer_notes: string
      subject?: Subject
      proposed_case?: TrialCase
    }
  ]
  'promote-review': [payload: { review: Entry; target_dataset?: Link; dataset_name?: string }]
  'open-dataset': [link: Link]
}>()

const localError = ref('')

// 1. Custom Evaluator Form (Only implemented deterministic categories allowed)
const showEvaluatorForm = ref(false)
const evName = ref('')
const evCategory = ref<'function_recalc' | 'redline' | 'deterministic'>('function_recalc')
const evCondition = ref('独立复算函数输出与候选实际输出一致')
const evRefKey = ref('')
const evRedlinePort = ref('')
const evDesc = ref('')

const evRefTarget = computed(() => props.catalog.find(t => targetKey(t) === evRefKey.value))

const categoryLabels: Record<EvaluatorSpec['category'], string> = {
  deterministic: '标量端口精确匹配',
  redline: '布尔输出端口红线检查',
  function_recalc: '独立纯计算函数复算',
  ontology_diff: '本体模拟对象与行动差分',
  llm_semantic: '模型语义与多结论判分',
  human_rubric: '专家双盲标注与分歧裁决'
}

const implementedBuiltinsCount = computed(() => props.builtinEvaluators.filter(b => b.implemented).length)

function submitEvaluator() {
  localError.value = ''
  if (!evName.value.trim()) {
    localError.value = '请填写评测器名称'
    return
  }
  if (evCategory.value === 'function_recalc' && !evRefTarget.value) {
    localError.value = '独立函数复算评测器必须选择一个参考纯计算函数'
    return
  }
  emit('save-evaluator', {
    name: evName.value.trim(),
    description: evDesc.value.trim(),
    category: evCategory.value,
    passing_condition: evCondition.value.trim() || '满足全部判定条件',
    ...(evCategory.value === 'function_recalc' && evRefTarget.value
      ? { ref_function: subjectOf(evRefTarget.value) }
      : {}),
    ...(evCategory.value === 'redline' && evRedlinePort.value.trim()
      ? { redline_port: evRedlinePort.value.trim(), forbidden_bool: true }
      : {})
  })
  showEvaluatorForm.value = false
  evName.value = ''
  evDesc.value = ''
}

// 2. Review & Regression Promotion Form
const showReviewForm = ref(false)
const revName = ref('')
const revCategory = ref('logic_error')
const revDecision = ref<'confirmed_issue' | 'needs_revision' | 'rejected_signal'>('confirmed_issue')
const revDiff = ref('')
const revNotes = ref('')
const revTemplateKey = ref('')
const revCaseId = ref('CASE-REV-01')
const revCaseName = ref('')
const revInputsJson = ref('{}')
const revExpectedJson = ref('{}')
const promoteTargetByReview = ref<Record<string, string>>({})

const activeDatasets = computed(() => props.datasets.filter(d => !d.archived))

function openNewReviewForm() {
  const first = props.catalog[0]
  if (first) {
    revTemplateKey.value = targetKey(first)
    if (first.cases?.[0]) {
      revInputsJson.value = JSON.stringify(first.cases[0].inputs, null, 2)
      revExpectedJson.value = JSON.stringify(first.cases[0].expected, null, 2)
    }
  }
  showReviewForm.value = true
}

function submitReview() {
  localError.value = ''
  try {
    if (!revName.value.trim()) throw new Error('请填写复核记录名称')
    const inputs = trialJSON<Values>(revInputsJson.value)
    const expected = trialJSON<Values>(revExpectedJson.value)
    const tmpl = props.catalog.find(t => targetKey(t) === revTemplateKey.value)
    emit('create-review', {
      name: revName.value.trim(),
      failure_category: revCategory.value,
      decision: revDecision.value,
      production_diff: revDiff.value.trim(),
      reviewer_notes: revNotes.value.trim(),
      subject: tmpl ? subjectOf(tmpl) : undefined,
      proposed_case: {
        id: revCaseId.value.trim() || 'CASE-REV-01',
        name: revCaseName.value.trim() || revName.value.trim(),
        inputs,
        expected
      }
    })
    showReviewForm.value = false
    revName.value = ''
    revDiff.value = ''
    revNotes.value = ''
  } catch (e) {
    localError.value = (e as Error).message
  }
}

function handlePromote(rev: Entry) {
  const picked = promoteTargetByReview.value[rev.id] || ''
  if (picked) {
    const ds = activeDatasets.value.find(d => `${d.id}:${d.revision}` === picked)
    if (ds) {
      emit('promote-review', { review: rev, target_dataset: refOf(ds) })
      return
    }
  }
  emit('promote-review', { review: rev, dataset_name: `${rev.name} · 回归样本集` })
}

// 3. Pending Release Gates Roadmap Items (No fake credential issuance!)
const pendingReleaseGateCapabilities = [
  {
    gate: '封存盲测集标准答案分权 (AE01 / AE08)',
    detail: '按数据管理员、独立评分员与开发者角色物理隔离封存标准答案（Sealed Holdout），防止执行身份与开发者读取 Gold 答案。'
  },
  {
    gate: '准入凭据签发与依赖换版失效核验 (AE05 / AE09)',
    detail: '由独立评测服务对满足全部门禁的候选版本签发数字准入凭据，并在底层依赖函数、规则或工具换版时自动拒用旧凭据。'
  },
  {
    gate: '函数、技能与方案发布接口强制门禁拦截 (AE07)',
    detail: '将评测中心准入核验接入函数发布、技能发布与方案交付接口，对受管场景未获有效准入凭据的版本实施硬性拦截。'
  },
  {
    gate: '多轮生成稳定性方差 pass@k 与行业报告 18 项指标门禁 (AE03 / AE04)',
    detail: '支持模型/智能体多轮重复执行方差阈值阻断，以及原件引用可追溯率、越权工具调用拦截率等全文场景验收门禁。'
  }
]

const stamp = (v: string) => new Date(v).toLocaleString('zh-CN', { hour12: false })
</script>

<template>
  <div class="gov-panel">
    <div v-if="localError" class="ev-banner is-error" role="alert">
      <span>{{ localError }}</span>
    </div>

    <!-- =================================================================== -->
    <!-- MODE 1: EVALUATORS (如实区分已实现确定性评测器 vs 待实现评测器)         -->
    <!-- =================================================================== -->
    <template v-if="mode === 'evaluators'">
      <header v-if="!embedded" class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>评测器</h1>
          <span class="oma-count">
            ({{ implementedBuiltinsCount + customEvaluators.length }} 可用 · {{ builtinEvaluators.length - implementedBuiltinsCount }} 待实现)
          </span>
          <span class="oma-badge">服务端静态防循环自评校验</span>
        </div>
        <div class="oma-tools">
          <button
            v-if="writable"
            type="button"
            class="oma-btn primary"
            :disabled="busy"
            @click="showEvaluatorForm = !showEvaluatorForm"
          >
            {{ showEvaluatorForm ? '收起表单' : '＋ 注册独立复算/布尔红线评测器' }}
          </button>
        </div>
      </header>

      <form v-if="showEvaluatorForm" class="gov-inline-form" @submit.prevent="submitEvaluator">
        <div class="gov-form-grid">
          <label class="ev-field">
            <span class="ev-field-label">评测器名称</span>
            <input v-model="evName" class="ev-input" required maxlength="128" placeholder="填写自定义评测器名称" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">评测器类别（仅列已实现类型）</span>
            <select v-model="evCategory" class="ev-select">
              <option value="function_recalc">独立纯计算函数复算</option>
              <option value="redline">布尔输出端口红线检查</option>
              <option value="deterministic">标量端口精确匹配</option>
            </select>
          </label>
          <label v-if="evCategory === 'function_recalc'" class="ev-field">
            <span class="ev-field-label">绑定独立复算函数（严禁与被测函数同名）</span>
            <select v-model="evRefKey" class="ev-select" required>
              <option value="">选择工作区或内置纯计算函数…</option>
              <option v-for="t in catalog" :key="targetKey(t)" :value="targetKey(t)">{{ targetName(t) }}</option>
            </select>
          </label>
          <label v-else-if="evCategory === 'redline'" class="ev-field">
            <span class="ev-field-label">监控布尔输出端口名（命中 true 即否决）</span>
            <input v-model="evRedlinePort" class="ev-input is-mono" placeholder="填写布尔输出端口名" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">通过条件说明</span>
            <input v-model="evCondition" class="ev-input" required maxlength="256" />
          </label>
        </div>
        <div class="gov-form-foot">
          <input v-model="evDesc" class="ev-input" maxlength="256" placeholder="备注说明（选填）" />
          <div class="oma-tools">
            <button type="button" class="oma-btn" @click="showEvaluatorForm = false">取消</button>
            <button type="submit" class="oma-btn primary" :disabled="busy">保存评测器</button>
          </div>
        </div>
      </form>

      <div class="oma-table-wrap">
        <table class="oma-table" aria-label="评测器清单">
          <thead>
            <tr>
              <th>评测器名称与标识</th>
              <th>类型</th>
              <th>实现状态</th>
              <th>执行机制 / 未实现说明</th>
              <th class="col-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ev in builtinEvaluators" :key="ev.id" :class="{ 'gov-pending-row': !ev.implemented }">
              <td class="ev-col-primary">
                <div class="ev-cell-stack">
                  <strong>{{ ev.name }}</strong>
                  <code class="oma-mono">{{ ev.id }}</code>
                </div>
              </td>
              <td class="ev-nowrap">
                <span class="oma-badge">{{ categoryLabels[ev.category] || ev.category }}</span>
              </td>
              <td class="ev-nowrap">
                <span v-if="ev.implemented" class="ev-verdict passed">
                  <i class="ev-dot" aria-hidden="true" />
                  已实现
                </span>
                <span v-else class="ev-verdict incomplete">
                  <i class="ev-dot" aria-hidden="true" />
                  待实现
                </span>
              </td>
              <td>
                <div class="ev-cell-stack">
                  <span>{{ ev.implemented ? ev.description : ev.pending_reason }}</span>
                  <code v-if="ev.implemented" class="oma-mono">判据: {{ ev.passing_condition }}</code>
                </div>
              </td>
              <td class="col-right">
                <span class="ev-field-hint">{{ ev.implemented ? '套件可绑定' : '待实现' }}</span>
              </td>
            </tr>

            <tr v-for="item in customEvaluators" :key="`${item.id}-${item.revision}`">
              <td class="ev-col-primary">
                <div class="ev-cell-stack">
                  <strong>{{ item.name }}</strong>
                  <code class="oma-mono">{{ item.id }} · v{{ item.revision }}</code>
                </div>
              </td>
              <td class="ev-nowrap">
                <span class="oma-badge">{{ categoryLabels[item.origin as EvaluatorSpec['category']] || item.origin }}</span>
              </td>
              <td class="ev-nowrap">
                <span class="ev-verdict passed">
                  <i class="ev-dot" aria-hidden="true" />
                  已实现 · 自定义
                </span>
              </td>
              <td>
                <div class="ev-cell-stack">
                  <span>{{ item.dataset_name }}</span>
                  <code v-if="item.subject" class="oma-mono">
                    参考函数: {{ item.subject.function_id }}@{{ item.subject.candidate.version }}
                  </code>
                </div>
              </td>
              <td class="col-right">
                <button
                  v-if="writable"
                  type="button"
                  class="oma-btn sm"
                  :disabled="busy"
                  @click="emit('archive-evaluator', item)"
                >
                  {{ item.archived ? '恢复' : '归档' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- =================================================================== -->
    <!-- MODE 2: REVIEW & REGRESSION PROMOTION (单人归因沉淀已实现，双盲待实现) -->
    <!-- =================================================================== -->
    <template v-else-if="mode === 'reviews'">
      <header v-if="!embedded" class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>复核与回归沉淀</h1>
          <span class="oma-count">({{ reviews.length }})</span>
          <span class="oma-badge ok">单人失败归因与追加回归集：已实现</span>
          <span class="oma-badge pending">双人独立盲标与第三人分歧仲裁：待实现</span>
        </div>
        <div class="oma-tools">
          <button
            v-if="writable"
            type="button"
            class="oma-btn primary"
            :disabled="busy"
            @click="showReviewForm ? (showReviewForm = false) : openNewReviewForm()"
          >
            {{ showReviewForm ? '收起表单' : '＋ 手工登记失败/修正案例' }}
          </button>
        </div>
      </header>

      <form v-if="showReviewForm" class="gov-inline-form" @submit.prevent="submitReview">
        <div class="gov-form-grid">
          <label class="ev-field">
            <span class="ev-field-label">记录名称</span>
            <input v-model="revName" class="ev-input" required placeholder="填写失败或人工修正案例标题" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">根因分类</span>
            <select v-model="revCategory" class="ev-select">
              <option v-for="(label, key) in failureCategoryLabels" :key="key" :value="key">{{ label }}</option>
            </select>
          </label>
          <label class="ev-field">
            <span class="ev-field-label">复核结论</span>
            <select v-model="revDecision" class="ev-select">
              <option value="confirmed_issue">确认为有效回归案例</option>
              <option value="needs_revision">待补充核实</option>
              <option value="rejected_signal">驳回（不沉淀入库）</option>
            </select>
          </label>
          <label class="ev-field">
            <span class="ev-field-label">关联函数端口契约（可选）</span>
            <select v-model="revTemplateKey" class="ev-select">
              <option value="">不绑定特定函数</option>
              <option v-for="t in catalog" :key="targetKey(t)" :value="targetKey(t)">{{ targetName(t) }}</option>
            </select>
          </label>
        </div>

        <div class="gov-form-grid">
          <label class="ev-field">
            <span class="ev-field-label">差异现象说明</span>
            <input v-model="revDiff" class="ev-input" placeholder="记录候选输出与预期判断的具体差异" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">样本编号</span>
            <input v-model="revCaseId" class="ev-input is-mono" required placeholder="CASE-REV-01" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">输入参数 JSON</span>
            <textarea v-model="revInputsJson" class="ev-textarea is-mono" rows="3" spellcheck="false" />
          </label>
          <label class="ev-field">
            <span class="ev-field-label">预期输出 JSON</span>
            <textarea v-model="revExpectedJson" class="ev-textarea is-mono" rows="3" spellcheck="false" />
          </label>
        </div>

        <div class="gov-form-foot">
          <input v-model="revNotes" class="ev-input" placeholder="备注说明（选填）" />
          <div class="oma-tools">
            <button type="button" class="oma-btn" @click="showReviewForm = false">取消</button>
            <button type="submit" class="oma-btn primary" :disabled="busy">保存复核记录</button>
          </div>
        </div>
      </form>

      <div v-if="!reviews.length" class="oma-empty">
        <strong>暂无复核与回归沉淀记录</strong>
        <span>可在运行报告右侧对失败样本登记归因并追加至回归数据集，或点击右上角手工录入。</span>
      </div>

      <div v-else class="oma-table-wrap">
        <table class="oma-table" aria-label="复核与回归沉淀列表">
          <thead>
            <tr>
              <th>记录名称与样本编号</th>
              <th>根因分类</th>
              <th>差异与复核说明</th>
              <th>沉淀状态</th>
              <th>操作人 / 时间</th>
              <th class="col-right">沉淀至回归集</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="rev in reviews" :key="`${rev.id}-${rev.revision}`">
              <td class="ev-col-primary">
                <div class="ev-cell-stack">
                  <strong>{{ rev.name }}</strong>
                  <code class="oma-mono">
                    {{ rev.review?.case_id || rev.id.slice(0, 10) }}
                    <template v-if="rev.review?.run_id"> · 运行 #{{ rev.review.run_id.slice(0, 8) }}</template>
                  </code>
                </div>
              </td>
              <td class="ev-nowrap">
                <span class="oma-badge">{{ failureCategoryLabels[rev.origin] || rev.origin }}</span>
              </td>
              <td>
                <div class="ev-cell-stack">
                  <span v-if="rev.review?.production_diff">{{ rev.review.production_diff }}</span>
                  <span v-if="rev.review?.reviewer_notes" class="ev-field-hint">{{ rev.review.reviewer_notes }}</span>
                </div>
              </td>
              <td class="ev-nowrap">
                <button
                  v-if="rev.dataset"
                  type="button"
                  class="ev-dataset-link"
                  @click="emit('open-dataset', rev.dataset)"
                >
                  <span>已入回归集 v{{ rev.dataset.revision }} ↗</span>
                </button>
                <span v-else-if="rev.dataset_name === 'rejected_signal'" class="ev-verdict">已驳回</span>
                <span v-else class="ev-verdict incomplete">待沉淀</span>
              </td>
              <td class="ev-nowrap">{{ rev.actor }} · {{ stamp(rev.updated_at) }}</td>
              <td class="col-right">
                <div v-if="writable && !rev.dataset && rev.dataset_name === 'confirmed_issue'" class="oma-row-actions">
                  <select v-model="promoteTargetByReview[rev.id]" class="oma-select gov-mini-select">
                    <option value="">新建回归集 v1</option>
                    <option
                      v-for="ds in activeDatasets"
                      :key="`${ds.id}:${ds.revision}`"
                      :value="`${ds.id}:${ds.revision}`"
                    >
                      追加至 {{ ds.name }} (v{{ ds.revision }}→v{{ ds.revision + 1 }})
                    </option>
                  </select>
                  <button type="button" class="oma-btn sm primary" :disabled="busy" @click="handlePromote(rev)">
                    沉淀入库
                  </button>
                </div>
                <span v-else class="ev-field-hint">{{ rev.dataset ? '已沉淀' : '—' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- =================================================================== -->
    <!-- MODE 3: RELEASE GATES (诚实标注待实现，绝不伪造签发准入凭据)           -->
    <!-- =================================================================== -->
    <template v-else-if="mode === 'gates'">
      <header v-if="!embedded" class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>发布准入门禁</h1>
          <span class="ev-verdict incomplete">
            <i class="ev-dot" aria-hidden="true" />
            待实现
          </span>
          <span class="oma-badge">当前开发评测不签发正式准入凭据，尚未拦截线上函数或方案发布</span>
        </div>
      </header>

      <div class="gov-gate-bench">
        <!-- If inside a suite that has an actual run, show real local checks honestly -->
        <div v-if="currentSuite && latestReport" class="oma-card gov-card-gap">
          <div class="oma-card-head">
            <strong>当前套件本地开发/回归运行核对（仅开发参考，非正式发布准入凭据）</strong>
            <code class="oma-mono">
              运行 #{{ latestReport.id.slice(0, 10) }} · {{ datasetTiers[latestReport.dataset_tier || 'development'].label }}
            </code>
          </div>
          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="当前套件已实现的本地检查项">
              <thead>
                <tr>
                  <th>本地已实现检查项</th>
                  <th>实测数据</th>
                  <th>当前结果</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="dim in latestReport.dimensions || []" :key="dim.key">
                  <td><strong>{{ dim.label }}</strong></td>
                  <td><code>{{ dim.metric }}</code> · <span class="ev-field-hint">{{ dim.detail }}</span></td>
                  <td class="ev-nowrap">
                    <span class="ev-verdict" :class="dim.verdict">
                      <i class="ev-dot" aria-hidden="true" />
                      {{ verdicts[dim.verdict] }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Explicit Pending Implementation Table -->
        <div class="oma-card">
          <div class="oma-card-head">
            <strong>正式发布准入与门禁能力清单（架构规划 AI.15 P2/P3）</strong>
            <span class="oma-badge pending">全部标注真实状态，不提供模拟签发</span>
          </div>
          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="发布准入门禁待实现清单">
              <thead>
                <tr>
                  <th>门禁能力</th>
                  <th>状态</th>
                  <th>待建设内容说明</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in pendingReleaseGateCapabilities" :key="item.gate" class="gov-pending-row">
                  <td class="ev-col-primary"><strong>{{ item.gate }}</strong></td>
                  <td class="ev-nowrap">
                    <span class="ev-verdict incomplete">
                      <i class="ev-dot" aria-hidden="true" />
                      待实现
                    </span>
                  </td>
                  <td>{{ item.detail }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.gov-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.gov-inline-form {
  padding: 14px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
  display: grid;
  gap: 12px;
}

.gov-form-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.gov-form-foot {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 12px;
  align-items: center;
}

.gov-mini-select {
  height: 26px !important;
  font-size: 12px !important;
  max-width: 210px;
}

.gov-gate-bench {
  padding: 16px 20px;
  display: grid;
  gap: 16px;
}

.gov-card-gap {
  margin-bottom: 4px;
}

.gov-pending-row {
  opacity: 0.88;
}

@container (max-width: 980px) {
  .gov-form-grid,
  .gov-form-foot {
    grid-template-columns: 1fr;
  }
}
</style>
