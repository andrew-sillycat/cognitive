<template>
  <section aria-label="关系治理">
    <h3>证据与核验</h3>
    <p v-if="relation.description">{{ relation.description }}</p>
    <dl>
      <template v-if="relation.discovery"><dt>发现方式</dt><dd>{{ discovery[relation.discovery] || relation.discovery }}</dd></template>
      <template v-if="relation.derivation"><dt>推导方式</dt><dd>{{ relation.derivation }}</dd></template>
      <template v-if="policy?.authority_order?.length"><dt>证据优先级</dt><dd>{{ policy.authority_order.join(' → ') }}</dd></template>
      <template v-if="policy?.resolution_strategy"><dt>冲突处理</dt><dd>{{ strategies[policy.resolution_strategy] || policy.resolution_strategy }}</dd></template>
      <template v-if="policy?.deviation_threshold"><dt>允许偏差比例</dt><dd>{{ policy.deviation_threshold }}</dd></template>
      <template v-if="policy?.max_source_age_days"><dt>材料有效期</dt><dd>{{ policy.max_source_age_days }} 天</dd></template>
      <template v-if="policy?.require_five_anchors"><dt>证据要求</dt><dd>五个证据锚点齐全，且原文回读一致</dd></template>
      <dt>确认机制</dt>
      <dd>
        <select v-if="canEdit" aria-label="确认机制" v-model="choice" :disabled="busy || conflict">
          <option v-for="(label,key) in confirmations" :key="key" :value="key">{{ label }}</option>
        </select>
        <strong v-else>{{ confirmations[choice] }}</strong>
        <p>{{ confirmationHelp[choice] }}</p>
      </dd>
    </dl>
    <p v-if="!canEdit">{{ reason }}</p>
    <button v-else :disabled="busy || conflict || choice === initial" @click="save">{{ busy ? '保存中…' : '保存核验设置' }}</button>
    <p v-if="error" role="alert">{{ error }}</p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { DesignError, saveOntologyDraft, type OntologyDraft, type DesignRelation } from '../api/ontologyDesign.api'
import { confirmationMode, confirmations, confirmationHelp } from '../composables/relationDesign'

const props = defineProps<{ draft: OntologyDraft; relation: DesignRelation }>()
const emit = defineEmits<{ saved: [doc: OntologyDraft] }>()
const policy = computed(() => props.relation.evidence_policy)
const strategies: Record<string,string> = { priority_with_check: '按优先级采信并交叉核对', conservative_max: '审慎取高', exact_consensus: '多源完全一致' }
const discovery: Record<string,string> = { explicit_human_only: '人工认定', explicit: '显式记录', rule: '规则推导', rule_based: '规则推导' }
const initial = confirmationMode(props.relation)
const choice = ref(initial)
const busy = ref(false)
const conflict = ref(false)
const error = ref('')
const reason = computed(() => {
  const { draft, relation: r } = props
  if (!draft.can_write) return '当前仅可查看核验设置。'
  if (r.structure_lock || r.readonly || r.discovery === 'explicit_human_only' || r.usages?.length) {
    return (r.structure_lock || '该关系受模型约束') + '。请在完整模型包中维护核验规则。'
  }
  if (!draft.relation_axes) return '当前服务仅支持读取核验设置。'
  if (!draft.relation_policy_enabled) return '请先在本体模型中设置治理风险等级。'
  return ''
})
const canEdit = computed(() => !reason.value)
async function save() {
  if (!canEdit.value || busy.value || conflict.value || choice.value === initial) return
  const { key, label, description, source, target, cardinality } = props.relation
  busy.value = true
  error.value = ''
  try {
    const next = await saveOntologyDraft(props.draft, { kind: 'relation', action: 'update', key, label, description,
      source, target, cardinality, adjudication_mode: choice.value })
    emit('saved', next)
  } catch (e) {
    conflict.value = e instanceof DesignError && [404, 409].includes(e.status)
    error.value = conflict.value ? '共享草稿已经更新。请记下本次选择，刷新后核对最新设置。' : e instanceof Error ? e.message : '核验设置保存失败。'
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
h3 { margin: 0; font-size: 15px; }
p,dt { color: var(--muted); margin: 6px 0; line-height: 1.7; }
dl { display: grid; grid-template-columns: max-content minmax(0,1fr); gap: 10px 24px; }
dd { margin: 0; align-self: center; }
select,button { font: inherit; background: var(--panel); color: var(--ink); border: 1px solid var(--line); border-radius: 6px; padding: 7px 10px; max-width: 100%; }
button { background: #205ccc; color: white; cursor: pointer; }
button:disabled { opacity: .55; cursor: default; }
[role=alert] { color: var(--danger); }
</style>
