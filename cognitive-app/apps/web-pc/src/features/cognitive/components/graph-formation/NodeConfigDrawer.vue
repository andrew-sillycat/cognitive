<template>
  <aside v-if="node" class="node-inspector" aria-label="算子配置检查器">
    <header class="inspector-head">
      <div class="drawer-heading">
        <span>{{ node.descriptor.category }} · {{ node.descriptor.kind }}</span>
        <strong>{{ node.label }}</strong>
        <code>{{ node.operatorRef }}</code>
      </div>
      <button class="inspector-close" type="button" aria-label="关闭算子详情" @click="$emit('close')">×</button>
    </header>

    <div class="drawer-tabs">
      <button :class="{ active: activeTab === 'config' }" type="button" @click="activeTab = 'config'">配置</button>
      <button :class="{ active: activeTab === 'contract' }" type="button" @click="activeTab = 'contract'">端口</button>
      <button :class="{ active: activeTab === 'runtime' }" type="button" @click="activeTab = 'runtime'">运行契约</button>
    </div>

    <div class="inspector-body">
      <section v-if="activeTab === 'config'" class="config-panel">
        <p class="operator-description">{{ node.descriptor.description }}</p>
        <div v-if="!fields.length" class="empty-config">这个算子没有用户配置，运行时只解析已发布契约。</div>
        <label v-for="field in fields" :key="field.key" class="config-field">
          <span>{{ field.label }} <i v-if="field.required">必填</i></span>
          <NInput
            v-if="field.type === 'text' || field.type === 'resource'"
            :value="String(draft[field.key] ?? '')"
            :placeholder="field.placeholder"
            size="small"
            @update:value="value => setDraft(field.key, value)" />
          <NInput
            v-else-if="field.type === 'textarea'"
            :value="String(draft[field.key] ?? '')"
            :placeholder="field.placeholder"
            type="textarea"
            :autosize="{ minRows: 3, maxRows: 8 }"
            size="small"
            @update:value="value => setDraft(field.key, value)" />
          <NSelect
            v-else-if="field.type === 'select'"
            :value="typeof draft[field.key] === 'string' ? draft[field.key] : null"
            :options="selectOptions(field.key, field.options ?? [])"
            size="small"
            @update:value="value => setDraft(field.key, value)" />
          <NInputNumber
            v-else-if="field.type === 'number'"
            :value="typeof draft[field.key] === 'number' ? draft[field.key] : null"
            size="small"
            @update:value="value => setDraft(field.key, value)" />
          <NSwitch
            v-else-if="field.type === 'boolean'"
            :value="Boolean(draft[field.key])"
            @update:value="value => setDraft(field.key, value)" />
          <small v-if="field.help">{{ field.help }}</small>
          <small v-else-if="field.type === 'resource'">只保存资源引用，连接凭据由运行环境解析。</small>
        </label>
      </section>

      <section v-else-if="activeTab === 'contract'" class="contract-panel">
        <div class="port-column">
          <h3>输入端口</h3>
          <div v-if="!node.inputs.length" class="port-empty">无输入</div>
          <div v-for="port in node.inputs" :key="port.name" class="port-row">
            <b>{{ port.name }}</b><code>{{ port.type }}</code><span>{{ port.multiple ? '多路' : '单路' }}{{ port.required ? ' · 必填' : '' }}</span>
          </div>
        </div>
        <div class="port-column">
          <h3>输出端口</h3>
          <div v-if="!node.outputs.length" class="port-empty">无输出</div>
          <div v-for="port in node.outputs" :key="port.name" class="port-row">
            <b>{{ port.name }}</b><code>{{ port.type }}</code><span>{{ port.required ? '主输出' : '可选输出' }}</span>
          </div>
        </div>
      </section>

      <section v-else class="runtime-panel">
        <div><span>实现引用</span><code>{{ node.descriptor.implementation }}</code></div>
        <div><span>配置 Schema</span><code>{{ node.descriptor.schema_ref }}</code></div>
        <div><span>Definition 节点</span><code>{{ node.id }}</code></div>
        <p>PipelineDefinition 只锁定契约引用、配置与布局；运行时实现由 Operator Registry 解析。</p>
      </section>
    </div>

    <footer class="inspector-actions">
      <NPopconfirm @positive-click="$emit('remove', node.id)">
        <template #trigger><NButton type="error" secondary size="small">删除</NButton></template>
        删除节点时会一并移除相连的连线，确定继续？
      </NPopconfirm>
      <NButton size="small" secondary @click="$emit('duplicate', node.id)">复制</NButton>
      <span />
      <NButton size="small" @click="restoreDefaults">恢复</NButton>
      <NButton type="primary" size="small" @click="$emit('save', node.id, { ...draft })">应用配置</NButton>
    </footer>
  </aside>
</template>

<script setup lang="ts">
import { NButton, NInput, NInputNumber, NPopconfirm, NSelect, NSwitch } from 'naive-ui'
import { computed, reactive, ref, watch } from 'vue'
import type { PipelineNode } from '../../composables/usePipelineGraph'

const props = defineProps<{ node: PipelineNode | null }>()
defineEmits<{
  (e: 'close'): void
  (e: 'duplicate', nodeId: string): void
  (e: 'remove', nodeId: string): void
  (e: 'save', nodeId: string, config: Record<string, unknown>): void
}>()

const activeTab = ref<'config' | 'contract' | 'runtime'>('config')
const draft = reactive<Record<string, any>>({})
const fields = computed(() => props.node?.descriptor.config_fields ?? [])

function resetDraft(config: Record<string, unknown>) {
  Object.keys(draft).forEach(key => delete draft[key])
  Object.assign(draft, JSON.parse(JSON.stringify(config)))
}

function restoreDefaults() {
  const defaults = Object.fromEntries(fields.value.filter(field => field.default !== undefined).map(field => [field.key, field.default]))
  resetDraft(defaults)
}

function setDraft(key: string, value: unknown) {
  draft[key] = value
}

function selectOptions(key: string, options: string[]) {
  const values = [...options]
  const current = typeof draft[key] === 'string' ? draft[key] : ''
  if (current && !values.includes(current)) values.unshift(current)
  return values.map(value => ({ label: value, value }))
}

watch(() => props.node?.id, () => {
  activeTab.value = 'config'
  resetDraft(props.node?.config ?? {})
}, { immediate: true })
</script>

<style lang="scss" scoped>
.node-inspector {
  display: flex;
  width: 330px;
  max-height: clamp(520px, 66vh, 760px);
  flex: 0 0 330px;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  box-shadow: 0 8px 24px rgba(57, 43, 33, 0.07);
}

.inspector-head {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 13px 13px 11px;
  border-bottom: 1px solid var(--line);
  background: #FFFFFF;
}

.drawer-heading {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 2px;

  span { color: var(--graph); font-size: 8px; font-weight: 800; letter-spacing: 0.06em; text-transform: uppercase; }
  strong { color: var(--ink); font-family: system-ui, sans-serif; font-size: 16px; }
  code { overflow: hidden; color: var(--faint); font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
}

.inspector-close {
  border: 0;
  padding: 0 3px;
  background: none;
  color: var(--faint);
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
}

.drawer-tabs {
  display: flex;
  border-bottom: 1px solid var(--line);

  button { flex: 1; border: 0; border-bottom: 2px solid transparent; padding: 8px 5px; background: none; color: var(--faint); font: inherit; font-size: 10px; font-weight: 700; cursor: pointer; }
  button.active { border-bottom-color: var(--graph); color: var(--graph); }
}

.inspector-body { min-height: 0; flex: 1; overflow: auto; padding: 14px; }
.operator-description { margin: 0 0 14px; color: var(--muted); font-size: 10px; line-height: 1.65; }
.config-panel { display: flex; flex-direction: column; gap: 13px; }
.config-field {
  display: flex;
  flex-direction: column;
  gap: 5px;

  > span { color: var(--ink); font-size: 10px; font-weight: 750; }
  i { margin-left: 5px; color: var(--danger); font-size: 8px; font-style: normal; }
  small { color: var(--faint); font-size: 8px; line-height: 1.5; }
}

.empty-config,
.port-empty { border: 1px dashed var(--line); border-radius: 8px; padding: 18px; color: var(--faint); font-size: 9px; text-align: center; }
.contract-panel { display: grid; grid-template-columns: 1fr; gap: 13px; }
.port-column h3 { margin: 0 0 7px; color: var(--faint); font-size: 9px; }
.port-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 3px 8px;
  margin-bottom: 5px;
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 8px;
  background: var(--paper-2);

  b { color: var(--ink); font-size: 10px; }
  code { color: var(--graph); font-size: 8px; }
  span { grid-column: 1 / -1; color: var(--faint); font-size: 8px; }
}

.runtime-panel {
  display: flex;
  flex-direction: column;
  gap: 7px;

  > div { display: grid; grid-template-columns: 74px minmax(0, 1fr); gap: 7px; border-bottom: 1px solid var(--line-soft); padding: 8px 0; }
  span { color: var(--faint); font-size: 9px; }
  code { overflow-wrap: anywhere; color: var(--ink); font-size: 8px; }
  p { border-radius: 8px; padding: 9px; background: var(--line-soft); color: var(--muted); font-size: 9px; line-height: 1.55; }
}

.inspector-actions {
  display: grid;
  grid-template-columns: auto auto 1fr auto auto;
  gap: 6px;
  padding: 9px 10px;
  border-top: 1px solid var(--line);
  background: #FFFFFF;
}

@media (max-width: 1180px) {
  .node-inspector { width: 286px; flex-basis: 286px; }
}
</style>
