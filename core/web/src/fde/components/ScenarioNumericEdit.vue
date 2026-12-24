<template>
  <div class="numeric-edit">
    <label :for="prefix + '-property'">{{ label }}</label>
    <select :id="prefix + '-property'" v-model="field.propertyKey" :disabled="!properties.length">
      <option value="">请选择属性</option>
      <option v-for="p in properties" :key="p.key" :value="p.key">{{ p.label || p.key }}</option>
    </select>
    <template v-if="field.property">
      <div class="value">
        <span>当前值</span>
        <strong>{{ field.current === undefined ? '无法读取' : scenarioValue(field.current, field.valueType) }}</strong>
      </div>
      <div class="methods" role="group" aria-label="调整方式">
        <button type="button" :aria-pressed="field.percent" @click="field.changeMode = 'percent'">按比例</button>
        <button type="button" :aria-pressed="!field.percent" @click="field.changeMode = 'absolute'">
          {{ field.valueType === 'money_fen' ? '指定金额' : '指定新值' }}
        </button>
      </div>
      <label :for="inputId">{{ field.percent ? '变动比例（%）' : '调整后数值（' + (field.valueUnit || '整数') + '）' }}</label>
      <input :key="inputId" :id="inputId" v-model="field.amount" type="text" maxlength="24"
        inputmode="decimal" autocomplete="off" :aria-invalid="!!field.validation"
        :placeholder="field.percent ? '下降填负数，上升填正数' : '输入调整后的值'" />
      <span v-if="field.validation" role="alert">{{ field.validation }}</span>
      <div v-else-if="field.next !== undefined" class="value">
        <span>变动后</span>
        <strong>{{ scenarioValue(field.next, field.valueType) }}</strong>
      </div>
    </template>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import type { SkeletonPropertyMeta } from '../api/graphReasoning.api'
import { scenarioValue, type NumericChange } from '../composables/useScenarioInputs'

const props = defineProps<{ prefix: string; label: string; properties: SkeletonPropertyMeta[]; field: NumericChange }>()
const inputId = computed(() => props.prefix + (props.field.percent ? '-delta' : '-value'))
</script>
<style scoped>
.numeric-edit { display: grid; gap: 6px; min-width: 0; font-size: 12px; }
.value, .methods { display: flex; align-items: center; justify-content: space-between; gap: 5px; }
.methods button { flex: 1; padding: 5px; cursor: pointer; color: var(--gr-muted); }
.methods button[aria-pressed="true"] { color: var(--gr-primary); border-color: currentColor; font-weight: 600; }
select, input, button { min-width: 0; font: inherit; color: inherit; border: 1px solid var(--gr-border-strong); border-radius: 5px; background: var(--gr-surface); padding: 6px; }
[role="alert"] { color: var(--gr-danger, #b91c1c); }
</style>
