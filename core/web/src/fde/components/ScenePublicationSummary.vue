<template>
  <div class="impact">
    <p v-if="!fields.length">至少选择一个字段才能发布。</p>
    <p v-else>发布后，视图和助手可读取 {{ fields.length }} 个字段及其证据。本体定义和业务记录不变。</p>
    <details v-if="published?.length && (added.length || removed.length)">
      <summary>与已发布版相比，新增 {{ added.length }} 个字段，移除 {{ removed.length }} 个字段</summary>
      <div class="paths">
        <p v-for="path in added" :key="path">新增　<code>{{ path }}</code></p>
        <p v-for="path in removed" :key="path">移除　<code>{{ path }}</code></p>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ fields: string[]; published?: string[] }>()
const added = computed(() => props.fields.filter(path => !props.published?.includes(path)))
const removed = computed(() => props.published?.filter(path => !props.fields.includes(path)) ?? [])
</script>

<style scoped>
.impact { overflow-wrap: anywhere; }
p { margin: 0; }
summary { width: fit-content; color: var(--sv-blue); cursor: pointer; margin-top: 4px; }
.paths { max-height: 12em; overflow: auto; padding: 6px 0; }
code { font-size: 12px; }
</style>
