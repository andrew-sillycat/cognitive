<template>
  <dialog ref="modal" class="iface-dialog" aria-labelledby="iface-modal-title" @cancel.prevent="close">
    <form :inert="busy" :aria-busy="busy" @submit.prevent="submit">
      <header class="modal-head">
        <div>
          <div class="kicker">共享草稿 · 修订 {{ draft.revision }}</div>
          <h2 id="iface-modal-title">{{ modalTitle }}</h2>
        </div>
        <button type="button" class="close-btn" aria-label="关闭" :disabled="busy" @click="close">×</button>
      </header>

      <nav v-if="entity" class="mode-tabs" aria-label="接口操作切换">
        <button type="button" :class="{ active: mode === 'bind' }" @click="switchMode('bind')">
          为「{{ entity.label }}」绑定接口
        </button>
        <button type="button" :class="{ active: mode === 'catalog' || mode === 'define' }" @click="switchMode('catalog')">
          接口契约库 ({{ draft.interfaces.length }})
        </button>
      </nav>

      <!-- Mode 1: Bind Entity -> Interface & Shared Properties -->
      <div v-if="mode === 'bind' && entity" class="modal-body">
        <div v-if="!draft.interfaces.length" class="empty-box">
          <p>当前共享草稿尚未定义接口契约。请先新建接口并声明共享属性，再绑定到对象「{{ entity.label }}」。</p>
          <button type="button" class="primary" @click="startCreateInterface(true)">＋ 新建接口契约</button>
        </div>
        <template v-else>
          <div class="row-between">
            <label class="grow">
              目标接口契约
              <select v-model="bindKey" aria-label="目标接口契约" :disabled="lockedBindKey">
                <option value="" disabled>选择要实现的接口</option>
                <option v-for="iface in draft.interfaces" :key="iface.key" :value="iface.key">
                  {{ iface.label }} · {{ iface.key }}{{ isAlreadyBound(iface.key) ? '（已实现）' : '' }}
                </option>
              </select>
            </label>
            <button v-if="!lockedBindKey" type="button" class="ghost-btn" @click="startCreateInterface(true)">
              ＋ 新建接口
            </button>
          </div>

          <section v-if="selectedInterface" class="mapping-card" aria-label="共享属性映射">
            <div class="card-head">
              <div class="iface-id">
                <OntologyBadge :kind="selectedInterface.key" resource="interface" :size="24" />
                <div>
                  <strong>{{ selectedInterface.label }}</strong>
                  <code>{{ selectedInterface.key }}</code>
                </div>
              </div>
              <span class="meta-pill">{{ selectedInterface.shared_properties.length }} 项共享属性</span>
            </div>
            <p v-if="selectedInterface.description" class="desc">{{ selectedInterface.description }}</p>

            <div class="mapping-rows">
              <div v-for="sp in selectedInterface.shared_properties" :key="sp.key" class="mapping-row">
                <div class="shared-col">
                  <div class="sp-title">
                    <OntologyBadge :kind="sp.key" resource="shared" :size="18" />
                    <strong><code>{{ sp.key }}</code></strong>
                    <span class="type-pill">{{ sp.struct_ref ? (sp.type === 'struct[]' ? sp.struct_ref + '[]' : sp.struct_ref) : sp.type }}</span>
                    <span class="req-pill" :class="{ req: sp.required }">{{ sp.required ? '必填' : '可选' }}</span>
                  </div>
                </div>
                <span class="arrow" aria-hidden="true">→</span>
                <label class="prop-col">
                  <span class="sr-only">映射共享属性 {{ sp.key }}</span>
                  <select v-model="bindings[sp.key]" :aria-label="'映射共享属性 ' + sp.key" :required="sp.required">
                    <option value="">{{ sp.required ? '选择兼容的对象属性（必选）' : '暂不映射（可选）' }}</option>
                    <option v-for="p in compatibleProps(sp)" :key="p.key" :value="p.key">
                      {{ p.label }} · {{ p.key }} ({{ p.struct_ref || p.type }})
                    </option>
                  </select>
                  <small v-if="!compatibleProps(sp).length" class="warn-hint">
                    对象「{{ entity.label }}」暂无类型为 {{ sp.struct_ref || sp.type }} 的兼容属性，请先为对象新增对应属性。
                  </small>
                </label>
              </div>
            </div>
          </section>
        </template>
      </div>

      <!-- Mode 2: Interface Catalog inside Draft -->
      <div v-else-if="mode === 'catalog'" class="modal-body">
        <div class="row-between">
          <span class="muted">接口可供多个对象类型实现，统一声明跨对象的共享属性契约。</span>
          <button type="button" class="primary" @click="startCreateInterface(false)">＋ 新建接口契约</button>
        </div>
        <div v-if="draft.interfaces.length" class="catalog-list">
          <article v-for="iface in draft.interfaces" :key="iface.key" class="iface-item">
            <div class="iface-main">
              <OntologyBadge :kind="iface.key" resource="interface" :size="26" />
              <div class="iface-copy">
                <div class="iface-line">
                  <strong>{{ iface.label }}</strong>
                  <code>{{ iface.key }}</code>
                  <span v-if="iface.changed" class="changed-tag">已修改</span>
                </div>
                <p v-if="iface.description" class="desc">{{ iface.description }}</p>
                <div class="chips">
                  <span v-for="sp in iface.shared_properties" :key="sp.key" class="sp-chip">
                    {{ sp.key }}:{{ sp.struct_ref || sp.type }}{{ sp.required ? '*' : '' }}
                  </span>
                </div>
                <small class="muted">
                  {{ iface.implementations.length ? `已实现对象：${iface.implementations.map(i => i.entity_type).join('、')}` : '暂无对象实现' }}
                </small>
              </div>
            </div>
            <div class="iface-actions">
              <button v-if="entity" type="button" class="ghost-btn" @click="selectToBind(iface.key)">
                {{ isAlreadyBound(iface.key) ? '编辑映射' : '绑定到当前对象' }}
              </button>
              <button type="button" class="ghost-btn" :aria-label="'编辑接口契约 ' + iface.key" @click="startEditInterface(iface)">编辑契约</button>
              <button
                type="button"
                class="ghost-btn danger-text"
                :disabled="iface.references.length > 0"
                :title="iface.references.length ? `仍被 ${iface.references[0]} 引用` : '删除此接口契约'"
                :aria-label="'删除接口契约 ' + iface.key"
                @click="deleteInterface(iface)"
              >
                移除契约
              </button>
            </div>
          </article>
        </div>
        <div v-else class="empty-box">
          <p>当前共享草稿中尚未定义任何接口契约。</p>
        </div>
      </div>

      <!-- Mode 3: Create / Edit Interface Definition -->
      <div v-else class="modal-body">
        <div class="pair">
          <label>
            接口名称
            <input v-model.trim="ifaceForm.label" aria-label="接口名称" required maxlength="256" placeholder="例如，商事主体" />
          </label>
          <label>
            唯一标识
            <input
              v-model.trim="ifaceForm.key"
              aria-label="接口唯一标识"
              required
              maxlength="128"
              pattern="[A-Za-z_][A-Za-z0-9_]*"
              :disabled="ifaceForm.action === 'update'"
              placeholder="LegalSubject"
              title="使用字母、数字和下划线，且不能以数字开头"
            />
          </label>
        </div>
        <label>
          业务说明（选填）
          <textarea v-model.trim="ifaceForm.description" aria-label="接口业务说明" rows="2" maxlength="4096" placeholder="说明哪些对象应实现该接口及共享属性口径" />
        </label>

        <div class="sp-header">
          <strong>共享属性契约 · {{ ifaceForm.shared_properties.length }}</strong>
          <button type="button" class="ghost-btn" @click="addSharedProperty">＋ 新增共享属性</button>
        </div>
        <div class="sp-list">
          <div v-for="(sp, idx) in ifaceForm.shared_properties" :key="idx" class="sp-editor-row">
            <label>
              属性标识
              <input
                v-model.trim="sp.key"
                :aria-label="'共享属性标识 ' + (idx + 1)"
                required
                pattern="[A-Za-z_][A-Za-z0-9_]*"
                maxlength="128"
                placeholder="registration_no"
              />
            </label>
            <label>
              类型
              <select v-model="sp.type" :aria-label="'共享属性类型 ' + (idx + 1)" @change="onSharedTypeChange(sp)">
                <option v-for="t in availableTypes" :key="t" :value="t">{{ t }}</option>
              </select>
            </label>
            <label v-if="sp.type === 'struct' || sp.type === 'struct[]'">
              结构体
              <select v-model="sp.struct_ref" :aria-label="'共享属性结构体 ' + (idx + 1)" required>
                <option :value="undefined" disabled>选择结构体</option>
                <option v-for="s in draft.structs" :key="s.key" :value="s.key">{{ s.label }} · {{ s.key }}</option>
              </select>
            </label>
            <label class="inline-check">
              <input v-model="sp.required" type="checkbox" />必填
            </label>
            <button
              type="button"
              class="ghost-btn danger-text"
              :disabled="ifaceForm.shared_properties.length < 2"
              :aria-label="'移除共享属性 ' + (sp.key || idx + 1)"
              @click="ifaceForm.shared_properties.splice(idx, 1)"
            >
              移除
            </button>
          </div>
        </div>
      </div>

      <p v-if="error" class="alert-err" role="alert">{{ error }}</p>

      <footer class="modal-foot">
        <button v-if="mode === 'define'" type="button" :disabled="busy" @click="cancelDefine">返回</button>
        <button v-else type="button" :disabled="busy" @click="close">关闭</button>
        <button
          v-if="mode === 'bind' && selectedInterface"
          type="submit"
          class="primary"
          :disabled="busy || !canSubmitBind"
        >
          {{ busy ? '正在保存…' : isAlreadyBound(bindKey) ? '保存映射更新' : '确认绑定接口' }}
        </button>
        <button
          v-else-if="mode === 'define'"
          type="submit"
          class="primary"
          :disabled="busy || !canSubmitDefine"
        >
          {{ busy ? '正在保存…' : ifaceForm.action === 'update' ? '保存接口契约' : '创建接口契约' }}
        </button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { groupScope } from '../api/groups.api'
import {
  saveOntologyDraft,
  type Command,
  type DesignEntity,
  type DesignInterface,
  type OntologyDraft,
  type SharedProperty,
} from '../api/ontologyDesign.api'
import { compatibleInterfaceProperty } from '../composables/typeCompatibility'
import OntologyBadge from './OntologyBadge.vue'

type ModalMode = 'bind' | 'catalog' | 'define'

const props = defineProps<{
  draft: OntologyDraft
  entity?: DesignEntity
  initialMode?: ModalMode
  initialInterfaceKey?: string
}>()

const emit = defineEmits<{
  close: []
  saved: [draft: OntologyDraft, change: Command]
}>()

const route = useRoute()
const modal = ref<HTMLDialogElement>()
const mode = ref<ModalMode>(props.initialMode ?? (props.entity ? 'bind' : 'catalog'))
const returnToBindAfterCreate = ref(false)
const busy = ref(false)
const error = ref('')

const scalarTypes = ['string', 'text', 'int', 'int64', 'float', 'decimal', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp']
const availableTypes = computed(() => props.draft.structs.length ? [...scalarTypes, 'struct', 'struct[]'] : scalarTypes)

const lockedBindKey = computed(() => !!(props.initialMode === 'bind' && props.initialInterfaceKey && isAlreadyBound(props.initialInterfaceKey)))
const bindKey = ref(props.initialInterfaceKey || props.draft.interfaces[0]?.key || '')
const bindings = reactive<Record<string, string>>({})

const ifaceForm = reactive<{
  action: 'create' | 'update'
  key: string
  label: string
  description: string
  shared_properties: SharedProperty[]
}>({
  action: 'create',
  key: '',
  label: '',
  description: '',
  shared_properties: [{ key: '', type: 'string', required: true }],
})

const selectedInterface = computed(() => props.draft.interfaces.find(i => i.key === bindKey.value))

function isAlreadyBound(ifaceKey: string): boolean {
  return !!props.entity?.implements?.some(impl => impl.key === ifaceKey)
}

function compatibleProps(sp: SharedProperty) {
  return (props.entity?.properties ?? []).filter(p => compatibleInterfaceProperty(sp, p))
}

function populateBindings(iface?: DesignInterface) {
  for (const k of Object.keys(bindings)) delete bindings[k]
  if (!iface || !props.entity) return
  const existing = props.entity.implements?.find(impl => impl.key === iface.key)?.property_bindings || {}
  for (const sp of iface.shared_properties) {
    if (existing[sp.key]) {
      bindings[sp.key] = existing[sp.key]!
      continue
    }
    const sameNamed = props.entity.properties.find(p => p.key === sp.key && compatibleInterfaceProperty(sp, p))
    bindings[sp.key] = sameNamed ? sameNamed.key : ''
  }
}

watch(selectedInterface, iface => populateBindings(iface), { immediate: true })

const modalTitle = computed(() => {
  if (mode.value === 'define') return ifaceForm.action === 'update' ? `编辑接口契约 · ${ifaceForm.key}` : '新建接口契约'
  if (mode.value === 'bind' && props.entity) return `实现接口与共享属性绑定 · ${props.entity.label}`
  return '本体接口契约管理'
})

const canSubmitBind = computed(() => {
  const iface = selectedInterface.value
  if (!iface || !props.entity) return false
  return iface.shared_properties.every(sp => !sp.required || !!bindings[sp.key])
})

const canSubmitDefine = computed(() => {
  if (!ifaceForm.key.trim() || !ifaceForm.label.trim() || !ifaceForm.shared_properties.length) return false
  return ifaceForm.shared_properties.every(sp =>
    !!sp.key.trim() && !!sp.type && ((sp.type !== 'struct' && sp.type !== 'struct[]') || !!sp.struct_ref),
  )
})

function switchMode(next: ModalMode) {
  error.value = ''
  mode.value = next
}

function selectToBind(ifaceKey: string) {
  error.value = ''
  bindKey.value = ifaceKey
  mode.value = 'bind'
  populateBindings(props.draft.interfaces.find(i => i.key === ifaceKey))
}

function startCreateInterface(fromBind: boolean) {
  error.value = ''
  returnToBindAfterCreate.value = fromBind
  ifaceForm.action = 'create'
  ifaceForm.key = ''
  ifaceForm.label = ''
  ifaceForm.description = ''
  ifaceForm.shared_properties = [{ key: '', type: 'string', required: true }]
  mode.value = 'define'
}

function startEditInterface(iface: DesignInterface) {
  error.value = ''
  returnToBindAfterCreate.value = false
  ifaceForm.action = 'update'
  ifaceForm.key = iface.key
  ifaceForm.label = iface.label
  ifaceForm.description = iface.description
  ifaceForm.shared_properties = iface.shared_properties.map(sp => ({ ...sp }))
  mode.value = 'define'
}

function cancelDefine() {
  error.value = ''
  mode.value = returnToBindAfterCreate.value && props.entity ? 'bind' : 'catalog'
}

function addSharedProperty() {
  ifaceForm.shared_properties.push({ key: '', type: 'string', required: false })
}

function onSharedTypeChange(sp: SharedProperty) {
  if (sp.type !== 'struct' && sp.type !== 'struct[]') {
    delete sp.struct_ref
  }
}

async function deleteInterface(iface: DesignInterface) {
  if (busy.value || iface.references.length > 0) return
  busy.value = true
  error.value = ''
  try {
    const command: Command = { action: 'delete', kind: 'interface', key: iface.key, label: iface.label }
    const saved = await saveOntologyDraft(props.draft, command, groupScope(route.query))
    if (bindKey.value === iface.key) bindKey.value = saved.interfaces[0]?.key || ''
    emit('saved', saved, command)
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '删除接口契约失败，请重试。'
  } finally {
    busy.value = false
  }
}

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    if (mode.value === 'define') {
      const createdKey = ifaceForm.key.trim()
      const command: Command = {
        action: ifaceForm.action,
        kind: 'interface',
        key: createdKey,
        label: ifaceForm.label.trim(),
        description: ifaceForm.description.trim(),
        shared_properties: ifaceForm.shared_properties.map(sp => ({
          key: sp.key.trim(),
          type: sp.type,
          ...(sp.type === 'struct' || sp.type === 'struct[]' ? { struct_ref: sp.struct_ref } : {}),
          required: sp.required,
        })),
      }
      const saved = await saveOntologyDraft(props.draft, command, groupScope(route.query))
      emit('saved', saved, command)
      if (returnToBindAfterCreate.value && props.entity) {
        bindKey.value = createdKey
        mode.value = 'bind'
        populateBindings(saved.interfaces.find(i => i.key === createdKey))
      } else {
        mode.value = 'catalog'
      }
      return
    }

    if (mode.value === 'bind' && props.entity && selectedInterface.value) {
      const cleanBindings: Record<string, string> = {}
      for (const sp of selectedInterface.value.shared_properties) {
        const val = (bindings[sp.key] || '').trim()
        if (val) cleanBindings[sp.key] = val
      }
      const command: Command = {
        action: isAlreadyBound(bindKey.value) ? 'update' : 'create',
        kind: 'entity_interface',
        owner: props.entity.key,
        key: bindKey.value,
        property_bindings: cleanBindings,
      }
      const saved = await saveOntologyDraft(props.draft, command, groupScope(route.query))
      emit('saved', saved, command)
      emit('close')
    }
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '保存接口配置失败，请重试。'
  } finally {
    busy.value = false
  }
}

function close() {
  if (!busy.value) emit('close')
}

onMounted(() => modal.value?.showModal())
</script>

<style scoped>
.iface-dialog {
  --panel: #ffffff;
  --paper-2: #f6f8fb;
  --ink: #18263b;
  --muted: #54667a;
  --line: #dee4eb;
  --blue: #225bda;
  --danger: #c62828;
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: min(680px, 94vw);
  max-height: 90dvh;
  background: var(--panel);
  color: var(--ink);
  border: 1px solid var(--line);
  border-radius: 12px;
  box-shadow: 0 24px 80px rgba(15, 23, 42, 0.24);
  font: 13.5px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
}
html[data-theme='dark'] .iface-dialog {
  --panel: #1b2433;
  --paper-2: #141c28;
  --ink: #e6edf6;
  --muted: #a3b2c7;
  --line: #313e52;
  --blue: #8cb4ff;
  --danger: #f87171;
}
.iface-dialog::backdrop { background: rgba(15, 23, 42, 0.45); }
* { box-sizing: border-box; }
form {
  display: flex;
  flex-direction: column;
  max-height: 90dvh;
}
.modal-head, .modal-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--line);
}
.modal-foot {
  border-bottom: 0;
  border-top: 1px solid var(--line);
  justify-content: flex-end;
}
.kicker { font-size: 12px; color: var(--muted); }
h2 { margin: 2px 0 0; font-size: 17px; font-weight: 680; }
.close-btn {
  width: 30px;
  height: 30px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--panel);
  color: var(--muted);
  font-size: 18px;
  cursor: pointer;
}
.mode-tabs {
  display: flex;
  gap: 6px;
  padding: 8px 20px;
  background: var(--paper-2);
  border-bottom: 1px solid var(--line);
}
.mode-tabs button {
  padding: 5px 12px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--muted);
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.mode-tabs button.active {
  background: var(--panel);
  border-color: var(--line);
  color: var(--blue);
  font-weight: 650;
}
.modal-body {
  padding: 16px 20px;
  overflow-y: auto;
  display: grid;
  gap: 14px;
}
.row-between {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.grow { flex: 1; min-width: 200px; }
.pair { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
label { display: grid; gap: 5px; font-size: 12.5px; font-weight: 560; min-width: 0; }
input:not([type='checkbox']), select, textarea {
  width: 100%;
  min-width: 0;
  padding: 7px 10px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--panel);
  color: var(--ink);
  font: 13px/1.4 inherit;
}
input:focus-visible, select:focus-visible, textarea:focus-visible {
  outline: 2px solid var(--blue);
  outline-offset: -1px;
}
.mapping-card, .empty-box, .iface-item {
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--paper-2);
  padding: 13px 14px;
}
.empty-box {
  display: grid;
  gap: 10px;
  justify-items: start;
  color: var(--muted);
}
.empty-box p, .desc { margin: 0; font-size: 12.5px; color: var(--muted); }
.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}
.iface-id { display: flex; align-items: center; gap: 9px; }
.iface-id code, .iface-line code {
  margin-left: 6px;
  font-size: 12px;
  color: var(--muted);
}
.meta-pill, .type-pill, .req-pill, .sp-chip, .changed-tag {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 11.5px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--muted);
}
.req-pill.req {
  color: var(--blue);
  border-color: color-mix(in srgb, var(--blue) 35%, var(--line));
}
.changed-tag {
  color: #b45309;
  border-color: rgba(217, 119, 6, 0.35);
}
.mapping-rows, .catalog-list, .sp-list { display: grid; gap: 10px; }
.mapping-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1.15fr);
  align-items: start;
  gap: 10px;
  padding: 9px 10px;
  border-radius: 7px;
  background: var(--panel);
  border: 1px solid var(--line);
}
.sp-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-height: 32px;
}
.arrow { color: var(--muted); padding-top: 6px; }
.warn-hint { color: var(--danger); font-size: 11.5px; font-weight: 450; }
.iface-item {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  background: var(--panel);
}
.iface-main { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.iface-copy { display: grid; gap: 5px; min-width: 0; }
.iface-line { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.chips { display: flex; flex-wrap: wrap; gap: 5px; }
.iface-actions { display: flex; flex-wrap: wrap; gap: 6px; flex: none; }
.sp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.sp-editor-row {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr) auto auto;
  gap: 8px;
  align-items: end;
  padding: 10px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--paper-2);
}
.inline-check {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 34px;
  white-space: nowrap;
}
button {
  padding: 7px 13px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--panel);
  color: var(--ink);
  font: 550 12.5px/1.3 inherit;
  cursor: pointer;
}
button.primary {
  background: var(--blue);
  border-color: var(--blue);
  color: #ffffff;
}
html[data-theme='dark'] button.primary {
  color: #0f172a;
}
button:disabled { opacity: 0.52; cursor: not-allowed; }
.ghost-btn { padding: 5px 10px; font-size: 12px; }
.danger-text { color: var(--danger); }
.muted { color: var(--muted); font-size: 12px; }
.alert-err {
  margin: 0 20px 8px;
  padding: 8px 11px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--danger) 10%, var(--panel));
  border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--line));
  color: var(--danger);
  font-size: 12.5px;
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}
@media (max-width: 600px) {
  .pair, .mapping-row, .sp-editor-row {
    grid-template-columns: minmax(0, 1fr);
  }
  .arrow { display: none; }
  .iface-item { flex-direction: column; }
}
</style>
