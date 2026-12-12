<template>
  <nav class="definition-path" aria-label="本体管理路径">
    <router-link :to="{ name: 'CognitiveOntologyDefinitionLibrary', query: workspaceQuery(route.query) }">
      <span aria-hidden="true">←</span>
      本体总览
    </router-link>
    <span aria-hidden="true">/</span>
    <strong>{{ current }}</strong>
  </nav>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import { workspaceQuery } from '../composables/workspaceQuery'
const route = useRoute()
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
  color: var(--faint, #94a3b8);
  font-size: 12px;
  line-height: 1.4;

  a {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--graph, #2563EB);
    font-weight: 500;
    text-decoration: none;

    &:hover { color: #1d4ed8; }
    &:focus-visible { outline: 2px solid rgba(37, 99, 235, 0.35); outline-offset: 3px; }
  }

  strong {
    overflow: hidden;
    color: var(--muted, #6B7280);
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
