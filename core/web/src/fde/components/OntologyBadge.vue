<template>
  <span class="onto-ico" :style="badgeStyle" aria-hidden="true">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round">
      <path :d="path" />
    </svg>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { objectIconName, objectTone, ontologyIconPaths, type OntologyResourceKind } from '../composables/objectTone'

const props = withDefaults(defineProps<{
  kind?: string
  resource?: OntologyResourceKind
  size?: number
}>(), {
  kind: '',
  resource: 'object',
})

const hue = computed(() => objectTone(props.kind, props.resource))
const path = computed(() => ontologyIconPaths[objectIconName(props.kind, props.resource)] || ontologyIconPaths.all)
const badgeStyle = computed(() => ({
  '--hue': hue.value,
  ...(props.size ? { '--size': `${props.size}px` } : {}),
}))
</script>

<style scoped>
.onto-ico {
  display: inline-grid;
  place-items: center;
  width: var(--size, 22px);
  height: var(--size, 22px);
  border-radius: 5px;
  flex: none;
  background: var(--hue, #2563eb);
  color: #fff;
  vertical-align: middle;
}
.onto-ico svg {
  width: 70%;
  height: 70%;
  display: block;
}
</style>
