<template>
  <section class="groups-page" aria-label="资产分组">
    <header class="bar">
      <div class="title-group">
        <h1>资产分组 <span v-if="!loading && !error">{{ groups.length }}</span></h1>
        <small class="sub">Groups · 按业务主题归集对象、关系、逻辑与行动</small>
      </div>
      <div class="bar-tools">
        <button type="button" class="btn" :disabled="loading" @click="load">刷新</button>
        <button type="button" class="btn primary" @click="edit()">＋ 新建分组</button>
      </div>
    </header>
    <div v-if="error" class="error-banner" role="alert">{{ error }} <button type="button" class="link-btn" @click="load">重试</button></div>
    <div v-else class="work" :class="{ emptyView: !groups.length }">
      <aside v-if="groups.length" class="group-rail" aria-label="分组列表">
        <label class="search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input v-model="search" type="search" placeholder="搜索分组…" aria-label="搜索分组" />
        </label>
        <div class="group-list">
          <button
            v-for="group in groupPage.items"
            :key="group.id"
            type="button"
            class="group-item"
            :class="{ active: selected?.id === group.id }"
            @click="selectedID = group.id"
          >
            <OntologyBadge :kind="group.id" resource="group" :size="24" />
            <span class="group-name">
              <b>{{ group.name }}</b>
              <small v-if="group.description">{{ group.description }}</small>
            </span>
            <span class="count">{{ group.members.length }}</span>
          </button>
        </div>
        <p v-if="!loading && !filtered.length" class="empty">没有匹配的分组。</p>
        <ListPagination v-bind="groupPage.controls" label="资产分组分页" />
      </aside>
      <main v-if="selected" class="group-detail">
        <div class="detail-head">
          <div class="detail-id">
            <OntologyBadge :kind="selected.id" resource="group" :size="36" />
            <div>
              <h2>{{ selected.name }}</h2>
              <p>{{ selected.description || '按业务域归集跨类型本体资产，一个定义可同时归属多个分组。' }}</p>
            </div>
          </div>
          <button type="button" class="btn" @click="edit(selected)">维护分组</button>
        </div>
        <nav class="kind-filters" aria-label="资产类型筛选">
          <button v-for="tab in tabs" :key="tab.kind" type="button" :class="{ active: kind === tab.kind }" @click="kind = tab.kind">
            {{ tab.name }} <small>{{ tab.kind === 'all' ? selected.members.length : selected.counts[tab.kind] || 0 }}</small>
          </button>
        </nav>
        <div v-if="members.length" class="table-wrap">
          <table>
            <thead><tr><th>资产标识</th><th>资产种类</th><th>版本</th><th>分组操作</th></tr></thead>
            <tbody>
              <tr v-for="member in memberPage.items" :key="JSON.stringify(member)">
                <td>
                  <router-link class="member-link" :to="memberRoute(member)">
                    <OntologyBadge :kind="member.id" :resource="badgeResource(member.kind)" :size="20" />
                    <span>{{ member.id }}</span>
                  </router-link>
                </td>
                <td>{{ kindName(member.kind) }}</td>
                <td><code>{{ member.version || '—' }}</code></td>
                <td><AssetGroups :asset="member" @changed="load" /></td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="empty">此分类下暂无资产。可在对应定义目录中使用「分组」添加成员。</p>
        <ListPagination v-bind="memberPage.controls" label="分组成员分页" />
      </main>
      <div v-else class="empty groups-empty" role="status">
        {{ loading ? '正在读取分组…' : groups.length ? '请选择左侧分组查看关联定义。' : '当前工作区暂无资产分组，可点击右上角「＋ 新建分组」按业务主题组织模型。' }}
      </div>
    </div>
    <n-modal v-model:show="editing" preset="card" :title="editingGroup ? '维护分组' : '新建分组'" style="width:min(480px,94vw)">
      <div class="modal-form">
        <label>分组名称<n-input v-model:value="form.name" maxlength="192" placeholder="如 授信尽调核心资产" /></label>
        <label>用途说明<n-input v-model:value="form.description" type="textarea" maxlength="2000" placeholder="说明该分组涵盖的业务边界…" /></label>
        <p v-if="saveError" role="alert" class="save-err">{{ saveError }}</p>
      </div>
      <template #footer>
        <div class="actions">
          <n-button v-if="editingGroup" type="error" secondary :loading="saving" @click="remove">移除分组</n-button>
          <span></span>
          <n-button @click="editing = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="save">保存</n-button>
        </div>
      </template>
    </n-modal>
  </section>
</template>
<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import type { OntologyResourceKind } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { computed, inject, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NButton, NInput, NModal, useDialog } from 'naive-ui'
import AssetGroups from '../components/AssetGroups.vue'
import { createGroup, deleteGroup, groupsChanged, groupScope, listGroups, updateGroup, type AssetGroup, type AssetKind, type AssetRef } from '../api/groups.api'
const route = useRoute(), dialog = useDialog(), scope = computed(() => groupScope(route.query))
const groups = ref<AssetGroup[]>([]), selectedID = ref(''), search = ref(''), loading = ref(false), error = ref(''), saving = ref(false), saveError = ref(''), editing = ref(false), editingGroup = ref<AssetGroup | null>(null), kind = ref<AssetKind | 'all'>('all')
const form = reactive({ name: '', description: '' })
const tabs: Array<{ kind: AssetKind | 'all'; name: string }> = [
  { kind: 'all', name: '全部' },
  { kind: 'object_type', name: '对象类型' },
  { kind: 'link_type', name: '关系类型' },
  { kind: 'value_type', name: '值类型' },
  { kind: 'logic', name: '规则逻辑' },
  { kind: 'action_type', name: '行动类型' },
  { kind: 'function', name: '函数' },
  { kind: 'terminology', name: '术语' },
]
function badgeResource(k: AssetKind): OntologyResourceKind {
  const map: Record<AssetKind, OntologyResourceKind> = {
    object_type: 'object',
    link_type: 'relation',
    value_type: 'value_type',
    logic: 'logic',
    action_type: 'action',
    function: 'function',
    terminology: 'property',
  }
  return map[k] || 'group'
}
const filtered = computed(() => groups.value.filter(g => (g.name + ' ' + g.description).toLowerCase().includes(search.value.toLowerCase())))
const groupPage = useLocalList(() => filtered.value, () => [search.value, scope.value])
const selected = computed(() => groupPage.items.find(g => g.id === selectedID.value) ?? groupPage.items[0])
const members = computed(() => selected.value?.members.filter(m => kind.value === 'all' || kind.value === m.kind) || [])
const memberPage = useLocalList(() => members.value, () => [selected.value?.id, kind.value])
function kindName(k: string) { return tabs.find(t => t.kind === k)?.name || k }
function memberRoute(m: AssetRef) {
  const names: Record<string, string> = { terminology: 'CognitiveGlossary', value_type: 'CognitiveDataStandards', object_type: 'CognitiveOntologyDesign', logic: 'CognitiveBusinessMap', link_type: 'CognitiveOntologyDesign', action_type: 'CognitiveBusinessMap', function: 'CognitiveFunctions' }
  const extra: Record<string, Record<string, string>> = {
    object_type: { category: 'entity', copilotEntity: m.id },
    link_type: { category: 'relation', copilotRelation: m.id },
    logic: { page: 'logic' },
    action_type: { page: 'actions' },
  }
  return { name: names[m.kind], query: { ...scope.value, group: selected.value?.id, ...(extra[m.kind] || {}) } }
}
const counts = inject(resourceCountsKey)
watch([groups, loading, error], () => {
  if (counts) counts.groups = loading.value || error.value ? undefined : groups.value.length
})
let requestID = 0
onBeforeUnmount(() => { requestID++ })
async function load() { const id = ++requestID; loading.value = true; error.value = ''; try { const result = await listGroups(scope.value); if (id === requestID) groups.value = result.items } catch (e) { if (id === requestID) { groups.value = []; error.value = String(e instanceof Error ? e.message : e) } } finally { if (id === requestID) loading.value = false } }
function edit(g?: AssetGroup) { editingGroup.value = g || null; form.name = g?.name || ''; form.description = g?.description || ''; saveError.value = ''; editing.value = true }
async function save() { saving.value = true; saveError.value = ''; try { const g = editingGroup.value ? await updateGroup(scope.value, editingGroup.value.id, { ...form, revision: editingGroup.value.revision }) : await createGroup(scope.value, form); selectedID.value = g.id; editing.value = false; groupsChanged(); await load() } catch (e) { saveError.value = String(e instanceof Error ? e.message : e) } finally { saving.value = false } }
function remove() { const g = editingGroup.value; if (!g) return; dialog.warning({ title: '移除分组', content: '仅移除分组及成员关联，保留所有资产定义。', positiveText: '移除', negativeText: '取消', onPositiveClick: async () => { saving.value = true; try { await deleteGroup(scope.value, g); editing.value = false; groupsChanged(); await load() } catch (e) { saveError.value = String(e instanceof Error ? e.message : e) } finally { saving.value = false } } }) }
watch(scope, () => {
  selectedID.value = search.value = ''
  kind.value = 'all'
  groups.value = []
  editing.value = false
  void load()
})
onMounted(load)
</script>
<style scoped>
.groups-page {
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .groups-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
h1, h2, p { margin: 0; }
.bar, .title-group, .bar-tools, .detail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.bar { margin-bottom: 12px; }
h1 { font-size: 18px; font-weight: 680; }
h1 span {
  display: inline-block;
  margin-left: 6px;
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--surface);
  border: 1px solid var(--border);
  font-size: 12px;
  font-weight: 550;
  color: var(--ink-sub);
}
.sub { color: var(--ink-sub); font-size: 12px; }
.btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.btn:hover:enabled { border-color: var(--accent); color: var(--accent); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #fff; }
.link-btn { border: 0; background: none; color: var(--accent); cursor: pointer; font: inherit; }
.error-banner {
  padding: 10px 14px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: #b45309;
  font-size: 12.5px;
}
.work {
  display: grid;
  grid-template-columns: minmax(220px, 30%) minmax(0, 1fr);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  min-height: 440px;
}
.work.emptyView {
  display: block;
  min-height: 0;
}
.group-rail {
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
}
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 42px;
  padding: 0 12px;
  border-bottom: 1px solid var(--border);
  color: var(--ink-sub);
}
.search svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: inherit;
}
.group-list { flex: 1; overflow: auto; }
.group-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 12px;
  border: 0;
  border-bottom: 1px solid var(--border);
  background: transparent;
  color: var(--ink-main);
  text-align: left;
  font: inherit;
  cursor: pointer;
}
.group-item:hover { background: var(--surface-2); }
.group-item.active {
  background: var(--wash);
  color: var(--accent);
  box-shadow: inset 3px 0 var(--accent);
}
.group-name { flex: 1; min-width: 0; }
.group-name b { display: block; font-size: 13.5px; font-weight: 640; color: var(--ink-main); }
.group-name small { display: block; font-size: 11.5px; color: var(--ink-sub); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.count { font-size: 11.5px; color: var(--ink-sub); }
.group-detail { min-width: 0; }
.detail-head { padding: 16px 18px; border-bottom: 1px solid var(--border); }
.detail-id { display: flex; align-items: center; gap: 12px; min-width: 0; }
.detail-id h2 { font-size: 17px; font-weight: 660; }
.detail-id p { font-size: 12px; color: var(--ink-sub); margin-top: 2px; }
.kind-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  padding: 8px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
}
.kind-filters button {
  border: 1px solid transparent;
  background: transparent;
  color: var(--ink-sub);
  padding: 4px 8px;
  border-radius: 5px;
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.kind-filters button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 22%, transparent);
  font-weight: 600;
}
.table-wrap { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; font-size: 13px; }
th, td { padding: 10px 18px; text-align: left; border-bottom: 1px solid var(--border); }
th { background: var(--surface-2); color: var(--ink-sub); font-size: 11.5px; font-weight: 600; padding-block: 8px; }
.member-link { display: inline-flex; align-items: center; gap: 8px; color: var(--accent); text-decoration: none; font-weight: 550; }
.member-link:hover { text-decoration: underline; }
code { font: 11.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }
.empty { padding: 32px 16px; text-align: center; color: var(--ink-sub); font-size: 12.5px; }
.groups-empty { padding: 44px 16px; }
.modal-form { display: grid; gap: 12px; }
.modal-form label { display: block; font-size: 12px; color: var(--ink-sub); }
.modal-form label :deep(.n-input) { margin-top: 6px; }
.save-err { color: #b63737; font-size: 12px; }
.actions { display: flex; gap: 8px; }
.actions span { flex: 1; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
@container (max-width: 740px) {
  .work { grid-template-columns: minmax(0, 1fr); }
  .group-rail { border-right: 0; border-bottom: 1px solid var(--border); max-height: 250px; }
}
</style>
