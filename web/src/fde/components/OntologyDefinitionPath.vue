<template>
  <nav class="definition-path" aria-label="定义库路径">
    <router-link :to="{ name: 'CognitiveOntologyDefinitionLibrary' }">
      <span aria-hidden="true">←</span>
      定义库
    </router-link>
    <span aria-hidden="true">/</span>
    <strong>{{ current }}</strong>
  </nav>
</template>

<script setup lang="ts">
defineProps<{
  current: string
}>()
</script>

<style lang="scss" scoped>
.definition-path {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 14px;
  color: var(--faint, #918980);
  font-size: 10px;
  line-height: 1.4;

  a {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--graph, #2563EB);
    font-weight: 800;
    text-decoration: none;

    &:hover { color: #7f4d2c; }
    &:focus-visible { outline: 2px solid rgba(173, 116, 72, 0.35); outline-offset: 3px; }
  }

  strong {
    overflow: hidden;
    color: var(--muted, #6B7280);
    font-weight: 800;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
