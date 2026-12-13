<template>
  <div class="ox-table-wrap">
    <table class="ox-instance-table">
      <thead>
        <tr><th v-if="showType">对象类型</th><th>实例</th><th>状态</th><th>关键字段</th><th aria-label="打开"></th></tr>
      </thead>
      <tbody>
        <tr v-for="item in items" :key="item.id" :data-instance="item.instance_id" :data-type="item.entity_type_key" tabindex="0" role="link" :aria-label="`打开对象 ${item.label}`" @click="$emit('open', item)" @keydown.enter="$emit('open', item)" @keydown.space.prevent="$emit('open', item)">
          <td v-if="showType"><span class="ox-type-chip">{{ item.entity_type || item.entity_type_key || '—' }}</span></td>
          <td><code class="ox-instance-id">{{ item.instance_id || item.id }}</code><b class="ox-instance-name">{{ item.label }}</b></td>
          <td><span :class="['ox-quality', qualityTone(item.quality)]">{{ qualityLabel(item.quality) }}</span></td>
          <td><span class="ox-key-fields">{{ keyFields(item) }}</span></td>
          <td class="ox-row-open">›</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import type { InstanceGraphNode } from '../types'

defineProps<{ items: InstanceGraphNode[]; showType?: boolean }>()
defineEmits<{ open: [item: InstanceGraphNode] }>()

function keyFields(item: InstanceGraphNode) {
  return (item.properties || []).slice(0, 3).map(property => `${property.key} ${property.value}`).join(' · ') || '—'
}

function qualityTone(quality?: string) {
  const value = String(quality || '').toLowerCase()
  if (value === 'active' || value === 'verified' || value.includes('确认')) return 'good'
  if (value.includes('draft') || value.includes('pending') || value.includes('候选')) return 'warn'
  return 'neutral'
}

function qualityLabel(quality?: string) {
  return ({ verified: '已验证', pending_review: '待审核', active: '有效', published: '已发布', draft: '草稿' } as Record<string, string>)[String(quality || '').toLowerCase()] || quality || '未知'
}
</script>

<style lang="scss" scoped>
.ox-table-wrap { overflow: auto; border: 1px solid #dce2e5; border-radius: 7px; background: #fff; }
.ox-instance-table { width: 100%; min-width: 760px; border-collapse: collapse; }
.ox-instance-table th { height: 38px; padding: 9px 12px; border-bottom: 1px solid #dce2e5; background: #f8fafb; color: #64727a; font-size: 10px; font-weight: 800; text-align: left; }
.ox-instance-table td { min-height: 60px; padding: 11px 12px; border-bottom: 1px solid #e9edef; color: #46545c; font-size: 11px; vertical-align: middle; }
.ox-instance-table tr:last-child td { border-bottom: 0; }
.ox-instance-table tbody tr { cursor: pointer; }
.ox-instance-table tbody tr:hover,.ox-instance-table tbody tr:focus-visible { outline: none; background: #f1f7f9; box-shadow: inset 3px 0 0 #176a82; }
.ox-type-chip { display: inline-flex; padding: 4px 7px; border-radius: 4px; background: #eef2f4; color: #4f5e66; font-size: 10px; font-weight: 700; }
.ox-instance-id { display: block; color: #849198; font-size: 9px; line-height: 1.2; }
.ox-instance-name { display: block; margin-top: 4px; color: #243038; font-size: 12px; line-height: 1.4; }
.ox-quality { display: inline-flex; align-items: center; gap: 6px; font-size: 10px; }
.ox-quality:before { content: ""; width: 6px; height: 6px; flex: none; border-radius: 50%; background: #7c898f; }
.ox-quality.good:before { background: #3f8a63; }
.ox-quality.warn:before { background: #c07935; }
.ox-key-fields { display: block; max-width: 430px; color: #5f6e76; line-height: 1.6; }
.ox-row-open { color: #176a82; text-align: right; font-size: 17px; }
@media (max-width: 720px) {
  .ox-instance-table { display: block; min-width: 0; }
  thead { display: none; }
  tbody { display: block; }
  tr { display: grid; position: relative; padding: 12px 28px 12px 14px; border-bottom: 1px solid #e9edef; gap: 5px; }
  .ox-instance-table td { border: none; padding: 0; min-height: 0; overflow-wrap: anywhere; }
  .ox-row-open { position: absolute; right: 12px; top: 40%; }
  .ox-instance-name { font-size: 15px; }
}
</style>
