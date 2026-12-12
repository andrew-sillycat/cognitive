<template>
  <section v-if="definition" class="struct-fields" :aria-label="definition.key + ' 子字段'">
    <header>
      <strong>{{ definition.key }}</strong>
      <span v-if="definition.builtin" class="builtin">内置 · 只读</span>
      <slot />
    </header>
    <p class="scope">{{ required ? '此属性必填。' : '此属性可选。' }}{{ requiredCount ? '填写时须提供以下 ' + requiredCount + ' 个必填字段。' : '子字段均为可选。' }}</p>
    <ul>
      <li v-for="field in definition.fields" :key="field.key">
        <div>
          <b v-if="definition.builtin && definition.key === 'Money' && moneyLabels[field.key]">{{ moneyLabels[field.key] }}</b>
          <code>{{ field.key }}</code>
          <span class="field-type">{{ field.struct_ref || field.type }}{{ field.struct_ref && field.type === 'struct[]' ? '[]' : '' }}</span>
          <span class="constraint" :class="{ required: field.required }">{{ field.required ? '必填' : '可选' }}</span>
        </div>
        <p v-if="field.description">{{ field.description }}</p>
      </li>
    </ul>
  </section>
  <p v-else class="missing" role="alert">无法解析 {{ reference || '结构体引用' }}，请刷新本体。</p>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { DesignStruct } from '../api/ontologyDesign.api'

const props = defineProps<{ definition?: DesignStruct; reference?: string; required: boolean }>()
const requiredCount = computed(() => props.definition?.fields.filter(field => field.required).length ?? 0)
// The definition service supplies field keys and descriptions, but no short labels.
const moneyLabels: Record<string, string> = { currency: '币种', amount_fen: '金额（分）', raw_text: '证面原文' }
</script>

<style scoped>
.struct-fields, .missing {
  text-align: left;
  white-space: normal;
  overflow-wrap: anywhere;
  font-size: 13px;
  line-height: 1.5;
  color: var(--ink);
}
.struct-fields { background: var(--paper-2); border: 1px solid var(--line); border-radius: 8px; padding: 10px 14px; }
header, li div { display: flex; align-items: center; flex-wrap: wrap; gap: 4px 10px; }
header { min-height: 24px; }
header strong { font-size: 14px; }
header :slotted(button), .constraint { margin-left: auto; }
.builtin, p, .field-type, .constraint { color: var(--muted); font-size: 12px; }
p { margin: 2px 0 0; }
.scope { margin-bottom: 8px; }
ul { margin: 0; padding: 0; list-style: none; }
li { padding: 7px 0; border-top: 1px solid var(--line); }
li:last-child { padding-bottom: 0; }
code, .field-type { font: 12px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; }
.constraint { padding: 1px 6px; white-space: nowrap; }
.required { color: var(--blue); background: var(--accent-soft); border-radius: 4px; font-weight: 550; }
.missing { color: var(--danger); }
</style>
