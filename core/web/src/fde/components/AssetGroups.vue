<template>
  <button type="button" class="asset-groups" @click.stop="open">调整分组</button>
  <n-modal v-model:show="visible" preset="card" title="调整分组" style="width:min(480px,94vw)">
    <p class="hint">{{ asset.id }} · 可加入多个分组，分组不改变定义和权限。</p>
    <p v-if="error" role="alert" class="error">{{ error }}</p>
    <n-checkbox-group v-model:value="selected" :disabled="loading || saving">
      <div v-for="group in groups" :key="group.id" class="option"><n-checkbox :value="group.id">{{ group.name }}</n-checkbox><span>{{ group.counts[asset.kind] || 0 }}</span></div>
    </n-checkbox-group>
    <p v-if="!loading && !groups.length">暂无分组，请先到管理与设置创建。</p>
    <template #footer><div class="actions"><router-link :to="{ name:'CognitiveGroups',query:scope }">管理分组 ↗</router-link><n-button @click="visible=false">取消</n-button><n-button type="primary" :disabled="loading || !!error" :loading="saving" @click="save">保存分组</n-button></div></template>
  </n-modal>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { NButton, NCheckbox, NCheckboxGroup, NModal } from 'naive-ui'
import { groupScope, listGroups, setAssetGroups, sameAsset, groupsChanged, type AssetGroup, type AssetRef } from '../api/groups.api'
const props = defineProps<{ asset: AssetRef }>(), emit = defineEmits<{ changed: [] }>()
const route = useRoute(), scope = computed(() => groupScope(route.query))
const visible=ref(false),loading=ref(false),saving=ref(false),error=ref(''),groups=ref<AssetGroup[]>([]),selected=ref<string[]>([])
async function open(){visible.value=true;loading.value=true;error.value='';try{groups.value=(await listGroups(scope.value)).items;selected.value=groups.value.filter(g=>g.members.some(m=>sameAsset(m,props.asset))).map(g=>g.id)}catch(e){error.value=String(e instanceof Error?e.message:e)}finally{loading.value=false}}
async function save(){saving.value=true;error.value='';try{
 const changes=groups.value.filter(g=>g.members.some(m=>sameAsset(m,props.asset))!==selected.value.includes(g.id)).map(g=>({id:g.id,revision:g.revision,selected:selected.value.includes(g.id)}))
 await setAssetGroups(scope.value,props.asset,changes)
 visible.value=false;groupsChanged();emit('changed')
}catch(e){error.value=String(e instanceof Error?e.message:e);groupsChanged()}finally{saving.value=false}}

</script>
<style scoped>
.asset-groups{padding:4px 9px;border:1px solid #dfe5ef;border-radius:7px;background:#fff;color:#547bb5;font:600 12px/1.3 inherit;cursor:pointer}
.asset-groups:hover{border-color:#225bda;color:#225bda}
html[data-theme='dark'] .asset-groups{background:#151d2a;border-color:#313e52;color:#9fb0c6}
html[data-theme='dark'] .asset-groups:hover{border-color:#7daeff;color:#7daeff}
.hint{font-size:12px;color:#8192aa;line-height:1.7}.option{display:flex;justify-content:space-between;padding:10px 0}.option>span{font-size:11px;color:#94a3b8}.actions{display:flex;gap:8px;align-items:center}.actions a{margin-right:auto;color:#2563eb;font-size:12px}.error{color:#b45309;font-size:12px}
</style>
