<template>
  <dialog ref="modal" class="publish-dialog" aria-labelledby="publish-modal-title" @cancel.prevent="close">
    <form method="dialog" @submit.prevent="submit">
      <header class="modal-head">
        <div>
          <div class="kicker">{{ draft.domain }} · 共享草稿修订 {{ draft.revision }}</div>
          <h2 id="publish-modal-title">本体草稿发布预检</h2>
        </div>
        <button type="button" class="icon-close" aria-label="关闭发布预检" :disabled="publishing" @click="close">×</button>
      </header>

      <div v-if="loading" class="modal-body loading-state" role="status">
        正在核验元模型契约、数据来源与场景视图兼容性…
      </div>

      <div v-else-if="loadError" class="modal-body">
        <div class="alert error" role="alert">{{ loadError }}</div>
      </div>

      <div v-else-if="report" class="modal-body">
        <section class="version-bar" aria-label="发布版本配置">
          <div class="ver-info">
            <span>当前生效版本 <code>{{ report.current_version }}</code>（基线 <code>{{ report.base.slice(0, 8) }}</code>）</span>
            <span class="arrow">→</span>
            <label class="ver-input">
              目标版本号
              <input
                v-model.trim="targetVersion"
                aria-label="目标版本号"
                maxlength="64"
                :disabled="!report.can_publish || publishing"
                :placeholder="report.suggested_version"
              />
            </label>
          </div>
          <span class="summary-pill" :class="report.blocking_count ? 'blocked' : report.warning_count ? 'warn' : 'ok'">
            {{
              !report.dirty
                ? '无待发布改动'
                : report.blocking_count
                  ? `${report.blocking_count} 项阻断需修正`
                  : report.warning_count
                    ? `预检通过 · ${report.warning_count} 项提示`
                    : '全部门禁通过'
            }}
          </span>
        </section>

        <label class="summary-note-field">
          <span>版本发布说明（落入不可变历史快照库）</span>
          <input
            v-model.trim="releaseSummary"
            aria-label="版本发布说明"
            maxlength="200"
            :disabled="!report.can_publish || publishing"
            placeholder="记录本次模型演进重点，供后续版本对比与回滚查验"
          />
        </label>

        <section class="block" aria-label="发布门禁检查">
          <h3>发布门禁检查 <span>{{ report.gates.length }}</span></h3>
          <div class="gate-list">
            <div v-for="gate in report.gates" :key="gate.id" class="gate-row" :class="gate.status">
              <span class="gate-dot" aria-hidden="true">{{ gate.status === 'passed' ? '✓' : gate.status === 'blocked' ? '✕' : '!' }}</span>
              <div class="gate-copy">
                <strong>{{ gate.label }}</strong>
                <p>{{ gate.detail }}</p>
              </div>
              <span class="gate-tag">{{ gate.status === 'passed' ? '通过' : gate.status === 'blocked' ? '阻断' : '提示' }}</span>
            </div>
          </div>
        </section>

        <section class="block" aria-label="草稿变更清单">
          <h3>本次变更差异 <span>{{ report.diffs.length }}</span></h3>
          <div v-if="report.diffs.length" class="diff-list">
            <div v-for="item in report.diffs" :key="item.kind + ':' + item.key" class="diff-row">
              <OntologyBadge :kind="item.key" :resource="item.kind === 'entity' ? 'object' : item.kind === 'graph_template' ? 'logic' : item.kind === 'log_object_type' ? 'property' : item.kind" :size="24" />
              <div class="diff-copy">
                <div class="diff-title">
                  <span class="diff-action" :class="item.action">{{ actionLabel(item.action) }}</span>
                  <strong>{{ item.label }}</strong>
                  <code>{{ item.key }}</code>
                </div>
                <ul v-if="item.details?.length">
                  <li v-for="(d, idx) in item.details" :key="idx">{{ d }}</li>
                </ul>
              </div>
            </div>
          </div>
          <p v-else class="muted">当前共享草稿与生效模型没有差异。</p>
        </section>

        <section v-if="report.view_impacts.length" class="block" aria-label="场景视图影响试算">
          <h3>场景视图字段试算 <span>{{ report.view_impacts.length }}</span></h3>
          <div class="view-list">
            <div v-for="v in report.view_impacts" :key="v.id" class="view-row" :class="v.status">
              <OntologyBadge :kind="v.entity" :size="20" />
              <div class="view-copy">
                <div>
                  <strong>{{ v.name }}</strong>
                  <small> · {{ v.entity_label }} · {{ v.total_fields }} 个字段</small>
                </div>
                <div v-if="v.broken_fields?.length" class="broken-fields">
                  失效字段：<code v-for="bf in v.broken_fields" :key="bf">{{ bf }}</code>
                </div>
              </div>
              <span class="view-status" :class="v.status">
                {{ v.status === 'compatible' ? '自动延续' : '需重配字段' }}
              </span>
            </div>
          </div>
          <label v-if="hasImpactedViews && report.can_publish" class="ack-box">
            <input v-model="acknowledgedImpact" type="checkbox" />
            <span>我已核对受影响的场景视图，确认发布后前往「场景视图」更新失效字段。</span>
          </label>
        </section>

        <section class="block unscanned" aria-label="未自动扫描范围">
          <strong>尚未自动检查的外部边界：</strong>
          <span>{{ report.unscanned.join('；') }}。</span>
        </section>

        <p v-if="!report.can_publish" class="alert warn" role="status">
          当前账号或运行实例无在线替换生效本体的权限，你仍可核对上方预检结果并导出 YAML 交由平台管理员发布。
        </p>
        <p v-if="submitError" class="alert error" role="alert">{{ submitError }}</p>
      </div>

      <footer class="modal-foot">
        <button type="button" :disabled="publishing" @click="close">取消</button>
        <button v-if="loadError" type="button" class="primary" @click="runPrecheck">重新预检</button>
        <button
          v-else-if="report?.can_publish"
          type="submit"
          class="primary"
          :disabled="!canConfirmPublish"
        >
          {{ publishing ? '正在发布…' : '确认发布为生效本体' }}
        </button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  DesignError,
  precheckOntologyDraft,
  publishOntologyDraft,
  type DraftDiffItem,
  type OntologyDraft,
  type PrecheckReport,
  type PublishOntologyResponse,
} from '../api/ontologyDesign.api'
import OntologyBadge from './OntologyBadge.vue'

const props = defineProps<{ draft: OntologyDraft }>()
const emit = defineEmits<{
  close: []
  published: [result: PublishOntologyResponse]
}>()

const modal = ref<HTMLDialogElement>()
const loading = ref(true)
const loadError = ref('')
const submitError = ref('')
const publishing = ref(false)
const report = ref<PrecheckReport>()
const targetVersion = ref('')
const releaseSummary = ref('')
const acknowledgedImpact = ref(false)

const hasImpactedViews = computed(() =>
  (report.value?.view_impacts ?? []).some(v => v.status === 'impacted'),
)

const canConfirmPublish = computed(() => {
  const r = report.value
  if (!r || !r.ready || publishing.value || !targetVersion.value) return false
  if (hasImpactedViews.value && !acknowledgedImpact.value) return false
  return true
})

function actionLabel(action: DraftDiffItem['action']) {
  return action === 'added' ? '新增' : action === 'deleted' ? '删除' : '修改'
}

async function runPrecheck() {
  loading.value = true
  loadError.value = ''
  submitError.value = ''
  try {
    const res = await precheckOntologyDraft(props.draft)
    report.value = res
    targetVersion.value = res.suggested_version
  } catch (reason) {
    loadError.value = reason instanceof Error ? reason.message : '无法执行发布预检，请刷新后重试。'
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (!canConfirmPublish.value) return
  publishing.value = true
  submitError.value = ''
  try {
    const published = await publishOntologyDraft(props.draft, targetVersion.value, releaseSummary.value || undefined)
    emit('published', published)
  } catch (reason) {
    submitError.value = reason instanceof DesignError
      ? reason.message
      : reason instanceof Error ? reason.message : '发布失败，请刷新草稿后重试。'
  } finally {
    publishing.value = false
  }
}

function close() {
  if (publishing.value) return
  emit('close')
}

onMounted(() => {
  modal.value?.showModal()
  void runPrecheck()
})
</script>

<style scoped>
.publish-dialog {
  width: min(680px, 94vw);
  max-height: 88dvh;
  margin: auto;
  padding: 0;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 10px;
  background: var(--panel, #ffffff);
  color: var(--ink, #18263b);
  box-shadow: 0 20px 48px rgba(15, 23, 42, 0.22);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
}
.publish-dialog::backdrop {
  background: rgba(15, 23, 42, 0.42);
}
form {
  display: flex;
  flex-direction: column;
  max-height: 88dvh;
}
.modal-head, .modal-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px;
}
.modal-head {
  border-bottom: 1px solid var(--line, #dee4eb);
}
.modal-foot {
  justify-content: flex-end;
  border-top: 1px solid var(--line, #dee4eb);
  background: var(--paper-2, #f7f9fc);
}
.kicker {
  font-size: 11.5px;
  color: var(--muted, #54667a);
}
h2, h3, p {
  margin: 0;
}
h2 {
  font-size: 17px;
  font-weight: 680;
}
h3 {
  font-size: 13.5px;
  font-weight: 650;
  margin-bottom: 8px;
}
h3 span {
  color: var(--muted, #54667a);
  font-weight: 500;
  font-size: 12px;
  margin-left: 4px;
}
.icon-close {
  border: 0;
  background: transparent;
  color: var(--muted, #54667a);
  font-size: 20px;
  line-height: 1;
  padding: 4px 8px;
  border-radius: 5px;
  cursor: pointer;
}
.icon-close:hover {
  background: var(--paper-2, #f7f9fc);
  color: var(--ink, #18263b);
}
.modal-body {
  padding: 14px 18px;
  overflow-y: auto;
  display: grid;
  gap: 14px;
}
.loading-state {
  padding: 36px 18px;
  text-align: center;
  color: var(--muted, #54667a);
}
code {
  font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
}
.version-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 10px 12px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 7px;
  background: var(--paper-2, #f7f9fc);
}
.ver-info {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12.5px;
}
.ver-input {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
}
.ver-input input {
  width: 96px;
  padding: 4px 8px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 5px;
  background: var(--panel, #fff);
  color: var(--ink, #18263b);
  font: 600 12.5px/1.3 ui-monospace, SFMono-Regular, Consolas, monospace;
}
.summary-note-field {
  display: grid;
  gap: 5px;
  font-size: 12px;
  font-weight: 580;
  color: var(--ink, #18263b);
}
.summary-note-field input {
  width: 100%;
  box-sizing: border-box;
  height: 32px;
  padding: 0 10px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 6px;
  background: var(--panel, #fff);
  color: var(--ink, #18263b);
  font: 12.5px/1.4 inherit;
}
.summary-pill {
  padding: 3px 9px;
  border-radius: 5px;
  font-size: 11.5px;
  font-weight: 650;
}
.summary-pill.ok {
  background: color-mix(in srgb, #16a34a 14%, var(--panel, #fff));
  color: #15803d;
}
.summary-pill.warn {
  background: color-mix(in srgb, #f59e0b 16%, var(--panel, #fff));
  color: #b45309;
}
.summary-pill.blocked {
  background: color-mix(in srgb, #dc2626 14%, var(--panel, #fff));
  color: #b91c1c;
}
html[data-theme='dark'] .summary-pill.ok { color: #4ade80; }
html[data-theme='dark'] .summary-pill.warn { color: #fbbf24; }
html[data-theme='dark'] .summary-pill.blocked { color: #f87171; }
.gate-list, .diff-list, .view-list {
  display: grid;
  gap: 7px;
}
.gate-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 9px 12px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 7px;
}
.gate-dot {
  display: inline-grid;
  place-items: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  font-size: 11px;
  font-weight: 700;
  flex: none;
  margin-top: 1px;
}
.gate-row.passed .gate-dot { background: #dcfce7; color: #15803d; }
.gate-row.warning .gate-dot { background: #fef3c7; color: #b45309; }
.gate-row.blocked .gate-dot { background: #fee2e2; color: #b91c1c; }
.gate-copy {
  flex: 1;
  min-width: 0;
}
.gate-copy strong {
  font-size: 13px;
}
.gate-copy p {
  font-size: 12px;
  color: var(--muted, #54667a);
  margin-top: 1px;
}
.gate-tag {
  font-size: 11.5px;
  color: var(--muted, #54667a);
  flex: none;
}
.diff-row, .view-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 9px 12px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 7px;
}
.diff-copy, .view-copy {
  flex: 1;
  min-width: 0;
}
.diff-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.diff-action {
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 650;
}
.diff-action.added { background: color-mix(in srgb, #16a34a 14%, var(--panel, #fff)); color: #15803d; }
.diff-action.modified { background: var(--accent-soft, #eff6ff); color: var(--blue, #225bda); }
.diff-action.deleted { background: color-mix(in srgb, #dc2626 14%, var(--panel, #fff)); color: #b91c1c; }
html[data-theme='dark'] .diff-action.added { color: #4ade80; }
html[data-theme='dark'] .diff-action.deleted { color: #f87171; }
.diff-copy ul {
  margin: 5px 0 0;
  padding-left: 18px;
  color: var(--muted, #54667a);
  font-size: 12px;
}
.broken-fields {
  margin-top: 4px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  font-size: 11.5px;
  color: #b45309;
}
.broken-fields code {
  padding: 1px 5px;
  border-radius: 4px;
  background: color-mix(in srgb, #ef4444 12%, var(--panel, #fff));
  color: var(--danger, #b63737);
}
.view-status {
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 7px;
  border-radius: 4px;
}
.view-status.compatible {
  background: color-mix(in srgb, #16a34a 12%, var(--panel, #fff));
  color: #15803d;
}
.view-status.impacted {
  background: color-mix(in srgb, #f59e0b 15%, var(--panel, #fff));
  color: #b45309;
}
html[data-theme='dark'] .view-status.compatible { color: #4ade80; }
html[data-theme='dark'] .view-status.impacted { color: #fbbf24; }
.ack-box {
  margin-top: 8px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 6px;
  background: color-mix(in srgb, #f59e0b 10%, var(--panel, #fff));
  font-size: 12px;
  cursor: pointer;
}
.unscanned {
  padding: 9px 12px;
  border-radius: 6px;
  background: var(--paper-2, #f7f9fc);
  border: 1px dashed var(--line, #dee4eb);
  font-size: 12px;
  color: var(--muted, #54667a);
}
.unscanned strong {
  color: var(--ink, #18263b);
}
.alert {
  padding: 9px 12px;
  border-radius: 6px;
  font-size: 12.5px;
}
.alert.error {
  background: color-mix(in srgb, #dc2626 12%, var(--panel, #fff));
  color: var(--danger, #b63737);
}
.alert.warn {
  background: color-mix(in srgb, #f59e0b 12%, var(--panel, #fff));
  color: #b45309;
}
.muted {
  color: var(--muted, #54667a);
  font-size: 12.5px;
}
.modal-foot button {
  font: 550 12.5px/1.4 inherit;
  padding: 7px 14px;
  border-radius: 6px;
  border: 1px solid var(--line, #dee4eb);
  background: var(--panel, #fff);
  color: var(--ink, #18263b);
  cursor: pointer;
}
.modal-foot button.primary {
  background: var(--blue, #225bda);
  border-color: var(--blue, #225bda);
  color: #fff;
}
.modal-foot button:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
