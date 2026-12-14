<template>
  <main class="layout" :class="{ folded, open: drawer }" @keydown.esc="drawer = false">
    <aside aria-label="对象浏览功能">
      <template v-for="([label, en, icon], i) in nav" :key="label">
        <hr v-if="i === 3" />
        <button
          :aria-label="label"
          :title="label"
          :aria-current="tab === i ? 'page' : undefined"
          :class="{ active: tab === i }"
          @click="switchTab(i)"
        >
          <Icon :name="icon" /><span
            >{{ label }}<small>{{ en }}</small></span
          ><span class="count">{{ counts[i] }}</span>
        </button>
      </template>
      <button
        class="fold"
        :aria-label="folded ? '展开功能栏' : '收起功能栏'"
        @click="
          folded = !folded;
          drawer = false
        "
      >
        <Icon name="panel" /><span>收起功能栏</span>
      </button>
    </aside>
    <button class="scrim" aria-label="关闭功能栏" @click="drawer = false" />
    <section :inert="drawer || undefined">
      <div class="bar">
        <button class="mobile" aria-label="打开功能栏" @click="drawer = true"><Icon name="panel" /></button>
        <strong>{{ nav[tab]?.[0] }}</strong
        ><span class="sub">{{ rows.length }} 条记录</span> <span v-if="sample" class="sample">{{ sample }}</span
        ><span v-if="truncated">仅显示部分数据</span>
        <div class="tools">
          <router-link :to="{name: 'CognitiveObjectSets'}">对象集工作台</router-link>
          <router-link :to="{ query: { ...context, catalog: '1' } }">类型目录</router-link>
          <router-link :to="{ name: 'CognitiveInstanceGraph', query: workspaceQuery(route.query) }"
            >事实图谱</router-link
          >
          <router-link :to="{ name: 'CognitiveLineage', query: workspaceQuery(route.query) }">语义溯源</router-link>
          <button aria-label="刷新对象数据" @click="emit('refresh')">刷新</button>
        </div>
      </div>
      <label v-if="tab !== 2" class="search"
        ><Icon name="lens" /><input
          v-model="query"
          type="search"
          aria-label="搜索对象"
          placeholder="搜索对象名称、类型或编号"
          @input="resetPreview"
          @keydown.enter="rows[0] && choose(rows[0])"
      /></label>
      <div v-if="tab === 1 && personal.length" class="sets personal">
        <span class="sub">我的对象集</span>
        <button
          v-for="item in personal"
          :key="item.id"
          :class="{ active: item.id === activeSet?.id }"
          @click="openSet(item.id)"
        >
          {{ item.name }} · {{ resolve(item.members).length }}
        </button>
        <template v-if="activeSet"
          ><button @click="editing = activeSet">编辑成员与名称</button
          ><button @click="deleteSet">删除对象集</button></template
        >
      </div>
      <div v-if="missingSet" role="status" class="sets">
        此浏览器或工作区中找不到该对象集。<button @click="openSet()">查看关系分组</button>
      </div>
      <details v-if="tab === 1 && sets.size && !missingSet" :open="!activeSet">
        <summary v-if="activeSet">按关系分组 · {{ sets.size }}</summary>
        <div class="sets">
          <span v-if="!activeSet" class="sub">按关系分组</span>
          <button
            v-for="[name, ids] in sets"
            :key="name"
            :class="{ active: !activeSet && name === setName }"
            @click="chooseGroup(name)"
          >
            {{ name }} · {{ ids.size }}
          </button>
        </div>
      </details>
      <div v-if="tab !== 2" class="filters">
        <button :class="{ active: !type }" @click="filter('')">全部类型</button>
        <button v-for="t in orderedTypes" :key="t.name" :class="{ active: type === t.name }" @click="filter(t.name)">
          <Badge :kind="t.name" />{{ t.alias || t.name }}
        </button>
      </div>
      <div v-if="tab !== 2" class="library-tools">
        <select aria-label="结果排序" v-model="sort">
          <option value="default">默认顺序</option>
          <option value="name">按名称排序</option>
          <option value="links">关系多的在前</option>
        </select>
        <button v-if="type || query" @click="clear">清除筛选</button>
        <button v-if="tab === 4 && recent.length" @click="clearRecent">清空记录</button>
        <span class="sub">{{ persistent ? '仅保存在此浏览器' : '仅当前页面有效，无法持久保存' }}</span>
        <button class="save-set" :disabled="!rows.length" @click="editing = null">
          <Icon name="all" />保存为对象集
        </button>
      </div>
      <ExplorerSetEditor
        v-if="editing !== undefined"
        :original="editing || undefined"
        :persistent="persistent"
        :sets="personal"
        :items="Array.from(index, ([id, n]) => ({ id, label: n.label, type: label(n), code: n.instance_id }))"
        :initial="editing ? resolve(editing.members).map(key) : rows.map(key)"
        @save="saveSet"
        @close="editing = undefined"
      />
      <div class="work" :class="{ graph: tab === 2 && current, focus: !!selected || tab === 2, emptyView: !current }">
        <div class="results">
          <button
            v-for="n in rows"
            :key="key(n)"
            :data-object="key(n)"
            :class="{ active: n === root }"
            @click="choose(n)"
          >
            <Badge :kind="n.entity_type_key" /><span
              ><b>{{ n.label }}</b
              ><small>{{ label(n) }} · {{ n.instance_id }}</small></span
            ><Icon name="next" />
          </button>
          <div v-if="!rows.length" class="empty">
            {{
              query || type
                ? '没有匹配的对象'
                : [
                    '暂无可见对象',
                    missingSet ? '请选择其他对象集' : activeSet ? '此对象集暂无可见成员' : '暂无可见关系对象集',
                    '',
                    '点击对象名称旁的星标即可收藏',
                    '查看对象后，它会出现在这里',
                  ][tab]
            }}
            <button v-if="query || type" @click="clear">清除筛选</button
            ><button v-else-if="tab" @click="switchTab(0)">浏览全部对象</button>
          </div>
        </div>
        <div v-if="current" class="detail">
          <div v-if="selected" class="history">
            <button @click="back"><Icon name="back" />{{ route.query.via ? '上一级' : '返回列表' }}</button
            >{{ current.label }}
          </div>
          <div class="identity">
            <Badge :kind="current.entity_type_key" /><span
              ><b ref="heading" tabindex="-1">{{ current.label }}</b
              ><small
                ><span class="typeTag" :style="{ '--hue': tone(current.entity_type_key) }">{{ label(current) }}</span> ·
                {{ current.instance_id }}</small
              ></span
            >
            <select v-if="tab === 2" aria-label="选择起点" :value="key(current)" @change="changeRoot">
              <option v-for="n in rows" :key="key(n)" :value="key(n)">{{ n.label }}</option>
            </select>
            <button
              class="favorite"
              :aria-label="starred ? '取消收藏' : '收藏对象'"
              :aria-pressed="starred"
              @click="toggleStar"
            >
              <Icon name="star" />
            </button>
          </div>
          <div class="heading">
            <strong>关联对象</strong><span class="sub">{{ links.size }} 个 · {{ edges.length }} 条关系</span>
            <button class="more" @click="emit('open', current)">完整详情</button>
            <div class="modes">
              <button v-for="m in ['tree', 'list']" :key="m" :class="{ active: mode === m }" @click="mode = m">
                <Icon :name="m" />{{ m === 'tree' ? '图谱' : '列表' }}
              </button>
            </div>
          </div>
          <div :class="mode">
            <div v-if="mode === 'tree'" class="root"><Badge :kind="current.entity_type_key" />{{ current.label }}</div>
            <div v-for="({ node, reason }, i) in targets" :key="i" :class="{ branch: mode === 'tree' }">
              <button class="target" :data-target="key(node)" @click="choose(node, true)">
                <span class="name"><Badge :kind="node.entity_type_key" />{{ node.label }}</span
                ><span class="why">{{ reason }}</span
                ><Icon name="next" />
              </button>
            </div>
            <div v-if="!edges.length" class="empty">当前范围内没有可跳转的关联对象</div>
          </div>
        </div>
      </div>
    </section>
  </main>
</template>
<script setup lang="ts">
import { computed, h, nextTick, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import type { BusinessMapEntityContract, InstanceGraphNode as Node } from '../types'
import ExplorerSetEditor from './ExplorerSetEditor.vue'
import { useExplorerLibrary, type PersonalSet } from '../composables/useExplorerLibrary'
import { workspaceQuery } from '../composables/workspaceQuery'
const props = defineProps<{
  libraryKey: string
  nodes: Node[]
  types: BusinessMapEntityContract[]
  sample: string
  truncated?: boolean
}>()
const emit = defineEmits<{ open: [node: Node]; refresh: [] }>()
const router = useRouter(),
  route = useRoute()
const context = computed(() => ({
  ...workspaceQuery(route.query),
  ...(route.query.fixture === 'object-explorer-demo' ? { fixture: 'object-explorer-demo' } : {}),
}))
const nav = [
  ['全部对象', 'All objects', 'list'],
  ['对象集', 'Object sets', 'all'],
  ['关系探索', 'Explore links', 'tree'],
  ['我的收藏', 'Favorites', 'star'],
  ['最近查看', 'Recent', 'clock'],
] as const
const drawer = ref(false),
  folded = ref(false),
  mode = ref('tree'),
  group = ref('')
const filters = ref(nav.map(() => ({ type: '', query: '' })))
const type = computed({
  get: () => filters.value[tab.value]!.type,
  set: (v) => {
    filters.value[tab.value]!.type = v
  },
})
const query = computed({
  get: () => filters.value[tab.value]!.query,
  set: (v) => {
    filters.value[tab.value]!.query = v
  },
})
const { stars, recent, personal, persistent } = useExplorerLibrary(props.libraryKey)
const editing = ref<PersonalSet | null>()
const sort = ref('default')
const activeSet = computed(() => (tab.value === 1 ? personal.value.find((s) => s.id === route.query.saved) : undefined))
const missingSet = computed(() => tab.value === 1 && !!route.query.saved && !activeSet.value)
function openSet(id?: string) {
  filters.value[1] = { type: '', query: '' }
  void router.push({ query: { ...context.value, view: 'all', saved: id } })
}
function saveSet(item: PersonalSet) {
  personal.value = [item, ...personal.value.filter((s) => s.id !== item.id)]
  editing.value = undefined
  openSet(item.id)
}
function deleteSet() {
  const item = activeSet.value
  if (!item || !window.confirm(`删除对象集「${item.name}」？不会删除业务对象。`)) return
  personal.value = personal.value.filter((s) => s.id !== item.id)
  openSet(personal.value[0]?.id)
}
function chooseGroup(name: string) {
  group.value = name
  openSet()
}
function clearRecent() {
  if (window.confirm('清空最近查看记录？')) {
    recent.value = []
    resetPreview()
  }
}
const heading = ref<HTMLElement>()
const tab = computed(() =>
  Math.max(
    0,
    nav.findIndex(([, , icon]) => icon === route.query.view),
  ),
)
function key(n: Node) {
  return JSON.stringify([n.entity_type_key, n.instance_id])
}
function label(n: Node) {
  return props.types.find((t) => t.name === n.entity_type_key)?.alias || n.entity_type_key
}
const kinds: Record<string, string> = {
  Organization: 'org',
  NaturalPerson: 'person',
  CreditFacility: 'money',
  CollateralAsset: 'asset',
  BusinessContract: 'doc',
}
const rank = (kind = '') => Object.keys(kinds).indexOf(kind) + 1 || 99
const orderedTypes = computed(() => [...props.types].sort((a, b) => rank(a.name) - rank(b.name)))
const index = computed(
  () =>
    new Map(
      props.nodes
        .filter((n) => n.instance_id && n.entity_type_key)
        .sort((a, b) => rank(a.entity_type_key) - rank(b.entity_type_key))
        .map((n) => [key(n), n]),
    ),
)
function resolve(ids: Iterable<string>) {
  return Array.from(ids).flatMap((id) => index.value.get(id) || [])
}
function connections(n: Node) {
  return (n.relations || []).flatMap((r) => {
    const node = index.value.get(JSON.stringify([r.targetType, r.targetId]))
    if (!node || n === node) return []
    return [
      {
        node,
        name: r.name,
        reason: `${r.direction === 'incoming' ? '←' : r.direction === 'outgoing' ? '→' : '↔'} ${r.name}`,
      },
    ]
  })
}
const sets = computed(() => {
  const groups = new Map<string, Set<string>>()
  for (const n of index.value.values())
    for (const { node, name } of connections(n)) {
      const ids = groups.get(name) || new Set<string>()
      groups.set(name, ids.add(key(n)).add(key(node)))
    }
  return groups
})
const setName = computed(() => (sets.value.has(group.value) ? group.value : sets.value.keys().next().value || ''))
const counts = computed(() => [
  index.value.size,
  sets.value.size + personal.value.length,
  '',
  resolve(stars.value).length,
  resolve(recent.value).length,
])
const rows = computed(() => {
  if (missingSet.value) return []
  const ids =
    tab.value === 1
      ? (activeSet.value?.members ?? sets.value.get(setName.value) ?? [])
      : tab.value === 3
        ? stars.value
        : tab.value === 4
          ? recent.value
          : index.value.keys()
  const q = query.value.trim().toLowerCase()
  const result = resolve(ids).filter(
    (n) =>
      (!type.value || n.entity_type_key === type.value) &&
      [n.label, n.instance_id, n.entity_type_key, label(n)].some((v) => v?.toLowerCase().includes(q)),
  )
  if (sort.value === 'name') result.sort((a, b) => a.label.localeCompare(b.label, 'zh-CN', { numeric: true }))
  if (sort.value === 'links') result.sort((a, b) => connections(b).length - connections(a).length)
  return result
})
const root = computed(() => rows.value.find((n) => key(n) === route.query.root) || rows.value[0])
const selected = computed(() => (missingSet.value ? undefined : index.value.get(String(route.query.pick || ''))))
const current = computed(() => selected.value || root.value)
const edges = computed(() => (current.value ? connections(current.value) : []))
const links = computed(() => {
  const grouped = new Map<Node, string[]>()
  for (const { node, reason } of edges.value) grouped.set(node, [...(grouped.get(node) || []), reason])
  return grouped
})
const targets = computed(() =>
  mode.value === 'list'
    ? edges.value
    : Array.from(links.value, ([node, labels]) => ({ node, reason: labels.join(' · ') })),
)
const starred = computed(() => !!current.value && stars.value.has(key(current.value)))
function toggleStar() {
  if (!current.value) return
  const id = key(current.value)
  if (starred.value) {
    stars.value.delete(id)
    if (tab.value === 3) resetPreview()
  } else stars.value.add(id)
}
const base = computed(() => ({ ...context.value, view: route.query.view, saved: route.query.saved }))
function resetPreview() {
  if (route.query.pick) void router.replace({ query: base.value })
}
function clear() {
  type.value = ''
  query.value = ''
  resetPreview()
}
function filter(name: string) {
  type.value = name
  resetPreview()
}
function switchTab(i: number) {
  drawer.value = false
  if (i === 1) {
    openSet(personal.value[0]?.id)
    return
  }
  void router.push({ query: { ...context.value, view: nav[i]?.[2] } })
}
function changeRoot(e: Event) {
  const n = index.value.get((e.target as HTMLSelectElement).value)
  if (n) choose(n)
}
function choose(n: Node, hop = false) {
  if (selected.value === n) return
  const id = key(n)
  recent.value = [id, ...recent.value.filter((k) => k !== id)].slice(0, 50)
  void router.push({
    query: { ...base.value, root: hop && root.value ? key(root.value) : id, pick: id, via: hop ? '1' : undefined },
    state: { previewBack: true },
  })
}
function back() {
  if (history.state?.previewBack) router.back()
  else resetPreview()
}
watch(selected, async (n, previous) => {
  await nextTick()
  if (previous) {
    const id = CSS.escape(key(previous))
    const target = document.querySelector<HTMLElement>(`.target[data-target="${id}"]`)
    if (target && target.offsetParent && history.state?.forward) {
      target.focus()
      return
    }
    if (!n) document.querySelector<HTMLElement>(`[data-object="${id}"]`)?.focus()
  }
  if (n) heading.value?.focus()
})
const paths: Record<string, string> = {
  panel: 'M3 4h18v16H3zM9 4v16m7-11-3 3 3 3',
  star: 'M12 2l3.1 6.4 7 .9-5 5 1.1 7L12 18l-6.2 3.3 1.1-7-5-5 7-.9z',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l4 2',
  apps: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
  lens: 'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0M15 15l6 6',
  org: 'M2 21h20M4 21V4h11v17M15 9h5v12M8 8h3M8 12h3M8 16h3',
  person: 'M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2a8 6 0 0 1 16 0v2Z',
  asset: 'M3 21V6l6 4V6l6 4V3h5l1 18ZM7 15h1m3 0h1m3 0h1',
  money: 'M2 5h20v14H2ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M5 12h.2M19 12h-.2',
  doc: 'M5 2h10l4 4v16H5ZM14 2v6h5M9 12h6M9 16h5',
  next: 'M9 6l6 6-6 6',
  back: 'M15 6l-6 6 6 6',
  tree: 'M3 3h6v6H3zM15 5h6v5h-6zM15 15h6v5h-6zM6 9v8.5h9M6 12h5V7.5h4',
  list: 'M4 6h1m4 0h11M4 12h1m4 0h11M4 18h1m4 0h11',
  all: 'M12 3l10 5-10 5L2 8zM2 12l10 5 10-5M2 16l10 5 10-5',
}
function Icon({ name }: { name: string }) {
  return h(
    'svg',
    {
      viewBox: '0 0 24 24',
      fill: 'none',
      stroke: 'currentColor',
      'stroke-width': 1.85,
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'aria-hidden': true,
    },
    [h('path', { d: paths[name] })],
  )
}
const palette: Record<string, string> = {
  org: '#2563eb',
  person: '#db2777',
  money: '#c56a00',
  asset: '#0d9488',
  doc: '#7c3aed',
}
function tone(kind = '') {
  return (
    palette[kinds[kind] || ''] || Object.values(palette)[Array.from(kind).reduce((n, c) => n + c.charCodeAt(0), 0) % 5]
  )
}
function Badge({ kind }: { kind?: string }) {
  return h('span', { class: 'ico', style: { '--hue': tone(kind) } }, [h(Icon, { name: kinds[kind || ''] || 'all' })])
}
</script>
<style scoped>
.layout {
  --paper: var(--card, #fff);
  --ink: var(--foreground, #18263b);
  --sub: var(--muted-foreground, #54667a);
  --line: var(--border, #dee4eb);
  --soft: var(--secondary, #f3f5f8);
  --blue: var(--chart-1, #225bda);
  --wash: color-mix(in srgb, var(--blue) 10%, var(--paper));
  --round: var(--radius, 8px);
}
* {
  box-sizing: border-box;
}
.layout {
  margin: 0;
  color: var(--ink);
  font: 13px/1.5 var(--font-sans, -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif);
  font-variant-numeric: tabular-nums;
}
button,
input {
  font: inherit;
  color: inherit;
  border: 0;
  background: none;
  padding: 0;
}
button {
  cursor: pointer;
  text-align: left;
}
button:hover {
  background: var(--soft);
}
button:focus-visible,
input:focus-visible {
  outline: 2px solid var(--blue);
  outline-offset: -2px;
}
:deep(svg) {
  width: 17px;
  height: 17px;
  flex: none;
  vertical-align: middle;
}
button,
.search,
.bar,
.identity,
.heading,
.history {
  display: flex;
  align-items: center;
  gap: 8px;
}
small,
.sub,
.label,
.count {
  color: var(--sub);
  font-size: 11px;
}
main button {
  border-radius: 5px;
}
main button.active {
  color: var(--blue);
  background: var(--wash);
  font-weight: 650;
}
.layout {
  display: grid;
  grid-template-columns: clamp(138px, 16%, 202px) minmax(0, 1fr);
}
aside {
  border-right: 1px solid var(--line);
  padding: 16px 10px 10px 0;
}
aside button {
  width: 100%;
  padding: 9px;
  gap: 9px;
  margin: 2px 0;
}
.label {
  font-weight: 600;
  margin: 20px 8px 7px;
}
.count {
  margin-left: auto;
}
section {
  min-width: 0;
  background: var(--soft);
  padding: clamp(11px, 1.7vw, 24px);
  border-radius: 0 0 var(--round) 0;
}
.search {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
  padding: 0 11px;
  color: var(--sub);
  height: 40px;
}
.search:focus-within {
  border-color: var(--blue);
}
.search input {
  flex: 1;
  min-width: 0;
  outline: 0;
  color: var(--ink);
  height: 100%;
}
.search input::placeholder {
  color: var(--sub);
}
.bar {
  margin: 14px 0 10px;
  flex-wrap: wrap;
}
.bar strong {
  font-size: 16px;
}
.bar button {
  font-size: 12px;
  color: var(--blue);
  margin-left: auto;
}
.work {
  display: grid;
  grid-template-columns: 34% minmax(0, 1fr);
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: var(--round);
  overflow: hidden;
  min-height: 490px;
}
.results {
  border-right: 1px solid var(--line);
}
.results button {
  width: 100%;
  padding: 11px 12px;
  border-bottom: 1px solid var(--line);
  border-radius: 0;
  gap: 10px;
  --size: 28px;
}
.results button.active {
  box-shadow: inset 3px 0 var(--blue);
}
.results button small,
.identity small {
  display: block;
  font-weight: 400;
}
.results button span,
.identity span {
  min-width: 0;
  overflow-wrap: anywhere;
}
.results button > :deep(svg) {
  margin-left: auto;
  width: 13px;
  color: var(--sub);
}
.detail {
  min-width: 0;
}
.identity {
  padding: 16px;
  --size: 40px;
  gap: 12px;
}
.identity b {
  font-size: 18px;
}
.history {
  padding: 8px 12px 0;
  gap: 3px;
  color: var(--sub);
  font-size: 12px;
  flex-wrap: wrap;
}
.history button {
  color: var(--blue);
  padding: 3px;
}
.heading {
  padding: 0 14px 12px;
  border-bottom: 1px solid var(--line);
  flex-wrap: wrap;
}
.modes {
  margin-left: auto;
  display: flex;
  border: 1px solid var(--line);
  border-radius: 6px;
}
.modes button {
  font-size: 12px;
  padding: 5px 8px;
  gap: 4px;
}
.modes :deep(svg) {
  width: 14px;
}
.tree {
  padding: 14px 14px 18px;
  background: radial-gradient(circle at 1px 1px, var(--line) 0.65px, transparent 1px) 0 0 / 15px 15px;
  min-height: 379px;
}
.root {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-weight: 650;
  padding: 6px 10px;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
}
.branch {
  position: relative;
  margin-left: 19px;
  padding: 9px 0 0 21px;
}
.branch:before,
.branch:after {
  content: '';
  position: absolute;
  left: 0;
  border-left: 1.5px solid var(--sub);
  top: 0;
  bottom: 0;
  opacity: 0.55;
}
.branch:after {
  width: 20px;
  bottom: calc(50% - 4px);
  border-bottom: 1.5px solid var(--sub);
  border-bottom-left-radius: 7px;
  border-left: 0;
  border-radius: 0;
}
.branch:last-child:before {
  bottom: calc(50% - 4px);
}
.target {
  width: 100%;
  background: var(--paper);
  border: 1px solid var(--line);
  min-height: 43px;
  padding: 7px 9px;
  gap: 7px;
  flex-wrap: wrap;
}
.target:hover {
  background: var(--wash);
  border-color: var(--blue);
}
.target .name {
  display: flex;
  gap: 7px;
  align-items: center;
  font-weight: 600;
}
.target .why {
  font-size: 11px;
  color: var(--sub);
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 4px;
}
.why :deep(svg) {
  width: 14px;
}
.target > :deep(svg) {
  width: 13px;
  color: var(--sub);
}
.list {
  padding: 0 12px;
}
.list .target {
  border: 0;
  border-radius: 0;
  border-bottom: 1px solid var(--line);
  min-height: 42px;
}
.empty {
  padding: 32px 15px;
  line-height: 2;
}
.empty button {
  color: var(--blue);
}
[hidden] {
  display: none !important;
}

@media (min-width: 980px) {
  .layout {
    font-size: 14px;
  }
  .results button {
    padding: 13px 18px;
    --size: 32px;
  }
  .target {
    padding: 9px 14px;
  }
  .target .why,
  small,
  .count,
  .sub,
  .label {
    font-size: 12px;
  }
  .tree {
    padding: 20px 24px;
  }
  .branch {
    padding-left: 42px;
  }
  .branch:after {
    width: 42px;
  }
  .identity {
    padding: 20px;
  }
  .work {
    min-height: 550px;
  }
}

@media (max-width: 820px) {
  .results button {
    padding: 10px 8px;
    gap: 6px;
    --size: 23px;
  }
  .results button > :deep(svg) {
    display: none;
  }
  .heading {
    gap: 4px;
    padding: 0 10px 10px;
  }
  .tree {
    padding: 12px 9px;
  }
  .target {
    padding: 6px 7px;
    gap: 5px;
  }
  .modes button {
    padding: 4px 6px;
  }
  .identity {
    padding: 13px 11px;
  }
  .branch {
    margin-left: 14px;
    padding-left: 15px;
  }
  .branch:after {
    width: 15px;
  }
  .target .why {
    font-size: 10.5px;
  }
}

@media (max-width: 680px) {
  .layout {
    display: block;
  }
  aside {
    display: flex;
    gap: 2px;
    overflow: auto;
    padding: 6px 0;
    border: 0;
  }
  aside .label,
  aside .count,
  header .context,
  kbd {
    display: none;
  }
  aside button {
    flex: none;
    width: auto;
    gap: 4px;
    font-size: 12px;
    padding: 5px 4px;
    --size: 17px;
  }
  .work {
    display: block;
    min-height: 0;
  }
  .results {
    border: 0;
  }
  .results button {
    height: 51px;
    padding: 7px 12px;
    --size: 28px;
  }
  .results button > :deep(svg) {
    display: block;
  }
  .results button small {
    display: inline;
    margin-left: 10px;
  }
  .work.focus .results,
  .work:not(.focus) .detail {
    display: none;
  }
  .tree {
    min-height: 0;
  }
  .history {
    display: flex;
  }
  section {
    padding: 10px 8px;
  }
  .bar {
    margin: 10px 1px;
  }
  .bar strong {
    font-size: 14px;
  }
  .bar .sub {
    font-size: 11px;
  }
  .modes button {
    font-size: 11px;
  }
}
@media (min-width: 681px) {
  .mobile {
    display: none;
  }
}

.identity .typeTag {
  background: color-mix(in srgb, var(--hue) 12%, var(--paper));
  padding: 2px 6px;
  border-radius: 4px;
  color: var(--ink);
  font-weight: 550;
}
.identity small {
  margin-top: 3px;
}
.results button.active b {
  color: var(--ink);
}

.layout {
  position: relative;
  grid-template-columns: clamp(148px, 16%, 208px) minmax(0, 1fr);
}
aside {
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 12px 8px;
  min-height: 475px;
}
aside button {
  padding: 9px 8px;
  gap: 10px;
}
aside button span {
  line-height: 1.4;
}
aside small {
  display: block;
  font-size: 10px;
  font-weight: 400;
}
aside button.active small {
  color: inherit;
}
aside hr {
  width: 100%;
  border: 0;
  border-top: 1px solid var(--line);
  margin: 9px 0;
}
aside .fold {
  margin-top: auto;
  color: var(--sub);
  font-size: 12px;
}
.filters,
.sets {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
  margin-top: 10px;
}
.filters button,
.sets button {
  padding: 5px 7px;
  gap: 5px;
  --size: 17px;
  font-size: 12px;
  border: 1px solid transparent;
}
.filters button.active,
.sets button.active {
  border-color: color-mix(in srgb, var(--blue) 22%, transparent);
}
.sets:empty {
  display: none;
}
.sets button {
  background: var(--paper);
  border-color: var(--line);
}
.favorite {
  margin-left: auto;
  padding: 7px;
  color: var(--sub);
}
.favorite[aria-pressed='true'] :deep(svg) {
  fill: #f9c555;
  color: #935700;
}
.bar {
  margin: 0 0 11px;
}
.bar .mobile {
  margin: 0;
  color: var(--ink);
}
.work {
  margin-top: 10px;
}
.work.graph {
  grid-template-columns: 100%;
}
.graph .results {
  display: none;
}
.identity select {
  margin-left: auto;
  max-width: 40%;
  padding: 5px;
  font: inherit;
  color: var(--ink);
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 5px;
}
.graph .favorite {
  margin-left: 0;
}
aside button :deep(svg) {
  color: var(--sub);
}
aside button.active :deep(svg) {
  color: inherit;
}
.scrim {
  display: none;
}
.work.emptyView {
  display: block;
  min-height: 220px;
}
.emptyView .results {
  border: 0;
}
.emptyView .empty button {
  width: auto;
  height: auto;
  padding: 5px 0;
  border: 0;
}
.emptyView .detail {
  display: none;
}

@media (min-width: 681px) {
  .layout.folded {
    grid-template-columns: 50px minmax(0, 1fr);
  }
  .folded aside button span {
    display: none;
  }
  .folded aside button {
    justify-content: center;
  }
  .folded .fold :deep(svg) {
    transform: rotate(180deg);
  }
}

@media (max-width: 680px) {
  .layout {
    display: block;
  }
  aside {
    display: none;
  }
  .layout.open {
    min-height: 380px;
  }
  .layout.open aside {
    display: flex;
    position: absolute;
    inset: 0 auto 0 0;
    width: 198px;
    min-height: 0;
    background: var(--paper);
    z-index: 3;
    overflow: auto;
    padding: 8px;
  }
  .layout.open .scrim {
    display: block;
    position: absolute;
    inset: 0;
    z-index: 2;
    background: #14203644;
  }
  aside button {
    width: 100%;
    font-size: 13px;
    gap: 10px;
    padding: 8px;
  }
  .layout aside .count {
    display: block;
  }
  .filters {
    gap: 2px;
  }
  .filters button {
    padding: 4px;
    font-size: 11px;
    --size: 15px;
  }
  .bar {
    margin: 0 0 9px;
  }
  .bar .mobile {
    padding: 4px;
  }
  .work.graph .detail,
  .work.emptyView .results {
    display: block;
  }
  .identity select {
    max-width: 31%;
    font-size: 11px;
  }
  .graph .identity {
    gap: 5px;
    --size: 28px;
  }
  .graph .identity b {
    font-size: 14px;
  }
  .graph .identity small {
    font-size: 10px;
  }
  .graph .identity .favorite {
    padding: 3px;
  }
}

.layout {
  background: white;
  min-height: calc(100dvh - 54px);
  --blue: #225bda;
  --soft: #f3f5f8;
  --paper: #fff;
  --line: #dee4eb;
  --ink: #18263b;
  --sub: #54667a;
}
.layout :deep(.ico) {
  display: inline-grid;
  place-items: center;
  width: var(--size, 22px);
  height: var(--size, 22px);
  border-radius: 5px;
  flex: none;
  background: var(--hue);
  color: white;
}
.layout :deep(.ico svg) {
  width: 70%;
  height: 70%;
}
.tools {
  margin-left: auto;
  display: flex;
  gap: 15px;
  align-items: center;
  font-size: 12px;
  color: var(--blue);
}
.sample {
  font-size: 12px;
  color: #92400e;
  background: #fef3c7;
  padding: 3px 7px;
  border-radius: 4px;
}
.more {
  color: var(--blue);
  font-size: 12px;
}
.identity,
.target,
.root {
  overflow-wrap: anywhere;
}
.identity {
  flex-wrap: wrap;
}
.results,
.detail {
  max-height: calc(100dvh - 245px);
  overflow: auto;
}
.bar a {
  color: var(--blue);
}
@media (max-width: 680px) {
  .results,
  .detail {
    max-height: none;
  }
  .results button {
    height: auto;
    min-height: 51px;
  }
  .tools {
    margin-left: 0;
  }
  .work.emptyView .results {
    display: block;
  }
}
details summary {
  cursor: pointer;
  color: var(--sub);
  margin-top: 10px;
  font-size: 12px;
}
.library-tools,
.sets {
  align-items: center;
}
.library-tools {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 12px;
  font-size: 12px;
  color: var(--blue);
}
.library-tools select {
  background: white;
  color: var(--ink);
  font: inherit;
  border: 1px solid var(--line);
  padding: 6px;
  border-radius: 5px;
}
.library-tools span {
  margin-left: auto;
}
.library-tools .save-set {
  color: white;
  background: var(--blue);
  padding: 7px 12px;
}
.save-set:disabled {
  opacity: 0.45;
  cursor: default;
}
.personal button {
  overflow-wrap: anywhere;
}
.personal button.active {
  color: var(--blue);
  background: var(--wash);
}
@media (max-width: 680px) {
  .library-tools span {
    order: 3;
    width: 100%;
  }
  .library-tools .save-set {
    margin-left: auto;
  }
}
</style>
