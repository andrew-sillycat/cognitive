<template>
  <div class="harvest-layout">
    <header class="harvest-header">
      <span style="font-size:20px;margin-right:8px">🚗</span>
      <h1>汽车零售数据大师</h1>
      <div style="margin-left:auto;display:flex;gap:8px">
        <button class="harvest-tab" :class="{active: tab==='query'}" @click="tab='query'">查询</button>
        <button class="harvest-tab" :class="{active: tab==='entities'}" @click="tab='entities'">实体库</button>
        <button class="harvest-tab" :class="{active: tab==='review'}" @click="tab='review'">审核</button>
        <button class="harvest-tab" :class="{active: tab==='sources'}" @click="tab='sources'">来源</button>
      </div>
    </header>
    <div class="harvest-content">
      <QueryPanel v-if="tab==='query'" />
      <EntityPanel v-else-if="tab==='entities'" />
      <ReviewPanel v-else-if="tab==='review'" />
      <SourcePanel v-else-if="tab==='sources'" />
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import QueryPanel from './QueryPanel.vue'
import EntityPanel from './EntityPanel.vue'
import ReviewPanel from './ReviewPanel.vue'
import SourcePanel from './SourcePanel.vue'

const tab = ref('query')
</script>

<style scoped>
.harvest-tab {
  padding: 6px 12px;
  border: 1px solid var(--harvest-border);
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  color: var(--harvest-text-secondary);
  transition: all 0.2s;
}
.harvest-tab.active {
  background: var(--harvest-primary);
  color: #fff;
  border-color: var(--harvest-primary);
}
</style>
