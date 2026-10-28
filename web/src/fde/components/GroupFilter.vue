<template>
  <div class="group-filter">
    <n-select :value="selected" :options="options" :loading="loading" :disabled="!!error" multiple clearable placeholder="分组：全部" aria-label="按分组筛选" @update:value="select" />
    <router-link :to="{ name: 'CognitiveGroups', query: scope }">管理分组 ↗</router-link>
    <span v-if="error" class="error" role="alert">{{ error }} <button type="button" @click="load">重试</button></span>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NSelect } from 'naive-ui'
import { groupScope, listGroups, type AssetGroup, type AssetKind } from '../api/groups.api'
const props = defineProps<{ kind: AssetKind }>()
const route = useRoute(), router = useRouter(), groups = ref<AssetGroup[]>([]), loading = ref(false), error = ref('')
const scope = computed(() => groupScope(route.query))
const selected = computed(() => String(route.query.group || '').split(',').filter(Boolean))
const options = computed(() => [{ label: '未分组', value: 'ungrouped' }, ...groups.value.map(g => ({ label: `${g.name} (${g.counts[props.kind] || 0})`, value: g.id }))])
let requestID = 0
async function load() { const id = ++requestID; loading.value = true; error.value = ''; try { const result = await listGroups(scope.value); if (id === requestID) groups.value = result.items } catch (e) { if (id === requestID) { groups.value = []; error.value = String(e instanceof Error ? e.message : e) } } finally { if (id === requestID) loading.value = false } }
function select(value: string[]) { void router.replace({ query: { ...route.query, group: value.length ? value.join(',') : undefined } }) }
watch(scope, load)
onMounted(() => { void load(); window.addEventListener('cognitive-groups-changed', load) })
onBeforeUnmount(() => { requestID++; window.removeEventListener('cognitive-groups-changed', load) })
</script>
<style scoped>
.group-filter{display:flex;align-items:center;gap:10px;flex-wrap:wrap;min-width:220px}.group-filter :deep(.n-select){width:240px}.group-filter a{font-size:12px;color:#2563eb;text-decoration:none;white-space:nowrap}.error{font-size:11px;color:#b45309}.error button{border:0;background:none;color:#2563eb;cursor:pointer}
</style>
