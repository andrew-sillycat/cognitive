<template>
  <section class="definition-library-page">
    <header class="overview-head">
      <h1>本体总览</h1>
    </header>
    <nav class="tool-links" aria-label="本体定义与工具">
      <router-link v-for="item in tools" :key="item.label"
        :to="{ name: item.name, query: { ...context, page: item.page } }">{{ item.label }}</router-link>
    </nav>
    <SchemaGraphPanel />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import SchemaGraphPanel from '../components/SchemaGraphPanel.vue'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const tools = [
  { label: '已发布对象', name: 'CognitiveBusinessMap', page: 'entities' },
  { label: '已发布关系', name: 'CognitiveBusinessMap', page: 'relations' },
  { label: '管理分组', name: 'CognitiveGroups' }
]
</script>

<style scoped>
.definition-library-page { padding: clamp(14px, 2.2vw, 30px); min-height: 100vh; color: var(--ink); }
.overview-head, .tool-links { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 20px; }
.overview-head { justify-content: space-between; }
h1 { margin: 0; font-size: 23px; }
.tool-links { margin: 10px 0 16px; }
a { color: var(--blue); font-size: 13px; text-decoration: none; padding-block: 7px; }
a:hover { text-decoration: underline; }
</style>
