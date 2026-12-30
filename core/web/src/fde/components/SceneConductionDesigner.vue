<template>
  <section class="scd-root" aria-label="场景视图图传导设计画布">
    <!-- Top Compact Configuration & Perspective Strip -->
    <div class="scd-control-strip">
      <div class="scd-meta-fields">
        <label class="scd-inline-field name-field">
          <span>视图名称</span>
          <input
            v-model="draft.name"
            type="text"
            required
            maxlength="80"
            placeholder="例如：授信押品与敞口复核台"
          />
        </label>

        <label class="scd-inline-field">
          <span>主锚点对象</span>
          <select v-model="draft.entity" :disabled="Boolean(draft.id)" @change="emit('entity-change')">
            <option v-for="e in catalog.entities" :key="e.key" :value="e.key">
              {{ e.label }} · {{ e.key }}
            </option>
          </select>
        </label>

        <label class="scd-inline-field">
          <span>运行数据源</span>
          <select v-model="sourceModel" @change="emit('source-change')">
            <option value="sample">合成样例（只读核对）</option>
            <option value="instances">业务实例库（导通受控行动）</option>
          </select>
        </label>
      </div>

      <div class="scd-perspective-bar" aria-label="业务视角切换">
        <span class="scd-bar-label">视角 ({{ perspectiveList.length }}/6)</span>
        <div class="scd-persp-pills" role="tablist">
          <button
            v-for="(p, idx) in perspectiveList"
            :key="p.id"
            type="button"
            role="tab"
            class="scd-persp-pill"
            :class="{ active: activePerspIdx === idx }"
            :aria-selected="activePerspIdx === idx"
            @click="emit('select-perspective', idx)"
          >
            <span>{{ p.name || p.id }}</span>
            <b>{{ p.fields.length }}</b>
          </button>
          <button
            v-if="perspectiveList.length < 6"
            type="button"
            class="scd-persp-add"
            title="新增业务视角页签"
            @click="emit('add-perspective')"
          >
            <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3v10M3 8h10" /></svg>
            新增视角
          </button>
        </div>

        <div v-if="draft.perspectives?.length && currentPerspective" class="scd-persp-rename">
          <input
            v-model="currentPerspective.name"
            type="text"
            maxlength="40"
            aria-label="当前视角名称"
            placeholder="当前视角名称"
          />
          <button
            v-if="draft.perspectives.length > 1"
            type="button"
            class="scd-link-danger"
            @click="emit('remove-perspective', activePerspIdx)"
          >
            移除视角
          </button>
        </div>
      </div>
    </div>

    <!-- Conduction Summary & Legend Bar -->
    <div class="scd-telemetry-bar">
      <div class="scd-stats">
        <span class="scd-stat-chip ok">
          <i class="dot blue" aria-hidden="true" />
          主对象已选 <b>{{ activeFields.length }}</b> / {{ allFields.length }} 字段
        </span>
        <span class="scd-stat-chip" :class="{ ok: connectedLinks.length > 0 }">
          <i class="dot indigo" aria-hidden="true" />
          1 跳关联 <b>{{ connectedLinks.length }}</b> 组
        </span>
        <span
          class="scd-stat-chip"
          :class="brokenEnabledCheckCount > 0 ? 'warn' : enabledCheckCount > 0 ? 'ok' : ''"
        >
          <i class="dot amber" aria-hidden="true" />
          确定性体检 <b>{{ enabledCheckCount }}</b> 项
          <template v-if="brokenEnabledCheckCount > 0">
            （{{ brokenEnabledCheckCount }} 项待补齐上游）
          </template>
        </span>
        <span class="scd-stat-chip" :class="{ ok: enabledActionCount > 0 }">
          <i class="dot emerald" aria-hidden="true" />
          受控行动 <b>{{ enabledActionCount }}</b> 项
        </span>
      </div>

      <div class="scd-legend" aria-label="图传导图例">
        <span class="leg-item"><i class="line solid blue" /> 已导通供数</span>
        <span class="leg-item"><i class="line dashed amber" /> 待导通依赖（可一键补齐）</span>
        <span class="leg-item"><i class="line solid emerald" /> 行动门禁与写回</span>
      </div>
    </div>

    <ScenePublicationSummary
      class="scd-pub-diff"
      :fields="draft.fields"
      :published="publishedFields"
    />

    <!-- 4-Stage Interactive Ontology Conduction Graph Canvas -->
    <div
      ref="canvasEl"
      class="scd-canvas"
      @mouseleave="clearHover"
    >
      <!-- Live SVG Bezier Conduction Overlay -->
      <svg
        class="scd-wires-svg"
        :width="canvasSize.w"
        :height="canvasSize.h"
        aria-hidden="true"
      >
        <defs>
          <marker id="scd-arr-blue" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto">
            <path d="M0,1 L7,4 L0,7 Z" fill="#2563eb" />
          </marker>
          <marker id="scd-arr-indigo" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto">
            <path d="M0,1 L7,4 L0,7 Z" fill="#4f46e5" />
          </marker>
          <marker id="scd-arr-amber" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto">
            <path d="M0,1 L7,4 L0,7 Z" fill="#d97706" />
          </marker>
          <marker id="scd-arr-emerald" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5.5" markerHeight="5.5" orient="auto">
            <path d="M0,1 L7,4 L0,7 Z" fill="#059669" />
          </marker>
          <marker id="scd-arr-muted" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="5" markerHeight="5" orient="auto">
            <path d="M0,1 L7,4 L0,7 Z" fill="#94a3b8" />
          </marker>
        </defs>

        <g class="wires-group">
          <path
            v-for="wire in renderedWires"
            :key="wire.id"
            class="scd-wire"
            :class="[
              `tone-${wire.tone}`,
              wire.state,
              {
                spotlight: isWireSpotlighted(wire),
                dim: Boolean(hoverFocus) && !isWireSpotlighted(wire),
              },
            ]"
            :d="wire.d"
            :marker-end="wireMarker(wire)"
          />
        </g>
      </svg>

      <!-- =============================================================== -->
      <!-- STAGE 1: 1-HOP NEIGHBOR OBJECTS & LINK PROJECTION               -->
      <!-- =============================================================== -->
      <div class="scd-lane lane-links" aria-label="1跳关联对象输入层">
        <header class="scd-lane-head">
          <div class="lane-title-row">
            <svg viewBox="0 0 20 20" aria-hidden="true">
              <circle cx="5" cy="6" r="2.3" />
              <circle cx="15" cy="10" r="2.3" />
              <circle cx="5" cy="14" r="2.3" />
              <path d="m7.2 6.8 5.6 2.3m0 1.8-5.6 2.3" />
            </svg>
            <h3>关联对象供数</h3>
            <span class="lane-count">{{ uniqueRelations.length }}</span>
          </div>
          <p>沿本体关系拉入 1 跳邻居字段，分列展示并向右侧体检传导。</p>
        </header>

        <div v-if="!uniqueRelations.length" class="scd-lane-empty">
          当前主对象在本体中暂无已声明的 1 跳关系。
        </div>

        <div v-else class="scd-node-stack">
          <article
            v-for="rel in uniqueRelations"
            :key="relKey(rel)"
            :data-scd-node="`rel:${relKey(rel)}`"
            class="scd-node rel-node"
            :class="{
              active: Boolean(findConnectedLink(rel)),
              dim: Boolean(hoverFocus) && !isNodeInFocus(`rel:${relKey(rel)}`),
              highlighted: isNodeInFocus(`rel:${relKey(rel)}`) && Boolean(hoverFocus),
            }"
            @mouseenter="setHover(`rel:${relKey(rel)}`)"
          >
            <div class="node-head">
              <OntologyBadge :kind="rel.target_entity" resource="object" :size="22" />
              <div class="node-title-wrap">
                <strong>{{ relTargetLabel(rel) }}</strong>
                <code>{{ rel.target_entity }}</code>
              </div>
              <button
                type="button"
                class="node-toggle-btn"
                :class="{ connected: Boolean(findConnectedLink(rel)) }"
                :disabled="!findConnectedLink(rel) && connectedLinks.length >= 4"
                @click="toggleRelationNode(rel)"
              >
                {{ findConnectedLink(rel) ? '已接入' : '＋ 接入' }}
              </button>
            </div>

            <div class="rel-edge-tag">
              <span class="dir-pill">{{ rel.direction === 'inverse' ? '反向关联 ←' : '正向关联 →' }}</span>
              <span>{{ rel.label || rel.relation }}</span>
            </div>

            <!-- Connected Neighbor Fields -->
            <div v-if="findConnectedLink(rel)" class="rel-fields-box">
              <div class="rel-fields-caption">
                <span>投射字段（{{ findConnectedLink(rel)!.fields.length }}）</span>
                <small>至少保留 1 项</small>
              </div>
              <div class="rel-field-chips">
                <button
                  v-for="tf in targetEntityFields(rel.target_entity)"
                  :key="tf.path"
                  type="button"
                  class="rel-field-chip"
                  :class="{
                    checked: findConnectedLink(rel)!.fields.includes(tf.path),
                    conducts: neighborFieldFeedsChecks(rel, tf.path),
                  }"
                  :data-port-out="`rel-field:${relKey(rel)}:${tf.path}`"
                  @click="toggleNeighborField(rel, tf.path)"
                >
                  <span>{{ tf.label }}</span>
                  <i v-if="neighborFieldFeedsChecks(rel, tf.path)" class="port-pip" aria-hidden="true" />
                </button>
              </div>
            </div>

            <span
              class="port-anchor out"
              :data-port-out="`rel:${relKey(rel)}`"
              aria-hidden="true"
            />
          </article>
        </div>
      </div>

      <!-- =============================================================== -->
      <!-- STAGE 2: PRIMARY ANCHOR OBJECT & FIELD PROJECTION               -->
      <!-- =============================================================== -->
      <div class="scd-lane lane-primary" aria-label="主锚点对象与字段裁剪层">
        <header class="scd-lane-head">
          <div class="lane-title-row">
            <svg viewBox="0 0 20 20" aria-hidden="true">
              <rect x="3" y="3" width="14" height="14" rx="2.5" />
              <path d="M3 8h14M8 8v9" />
            </svg>
            <h3>主对象与字段裁剪</h3>
            <span class="lane-count">{{ activeFields.length }} / {{ allFields.length }}</span>
          </div>
          <p>勾选当前视角可见字段，右侧端口实时展示向下游体检和行动的传导关系。</p>
        </header>

        <article
          class="scd-node primary-node"
          :data-scd-node="`primary:${draft.entity}`"
        >
          <span
            class="port-anchor in primary-in"
            :data-port-in="`primary:${draft.entity}`"
            aria-hidden="true"
          />

          <div class="primary-hero">
            <OntologyBadge :kind="draft.entity" resource="object" :size="26" />
            <div class="node-title-wrap">
              <strong>{{ primaryEntityMeta?.label || draft.entity }}</strong>
              <code>{{ draft.entity }} · 当前视角「{{ currentPerspectiveName }}」</code>
            </div>
            <span class="primary-anchor-pill">主锚点</span>
          </div>

          <div class="primary-toolbar">
            <label class="scd-mini-search">
              <svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="9" cy="9" r="6" /><path d="m13.5 13.5 4.5 4.5" /></svg>
              <input
                v-model.trim="fieldSearch"
                type="search"
                aria-label="筛选主对象字段"
                placeholder="搜索字段或标识…"
              />
            </label>
            <div class="scd-mini-pills" role="group" aria-label="字段显示筛选">
              <button
                type="button"
                :class="{ active: fieldFilter === 'all' }"
                @click="fieldFilter = 'all'"
              >
                全部 {{ allFields.length }}
              </button>
              <button
                type="button"
                :class="{ active: fieldFilter === 'selected' }"
                @click="fieldFilter = 'selected'"
              >
                已选 {{ activeFields.length }}
              </button>
              <button
                v-if="conductingFieldSet.size > 0"
                type="button"
                :class="{ active: fieldFilter === 'conducting' }"
                @click="fieldFilter = 'conducting'"
              >
                传导源 {{ conductingFieldSet.size }}
              </button>
            </div>
          </div>

          <div v-if="!allFields.length" class="scd-lane-empty">
            该主对象暂无可用标量字段。
          </div>
          <div v-else-if="!visibleFieldGroups.length" class="scd-lane-empty">
            没有匹配当前筛选条件的字段。
          </div>

          <div v-else class="primary-groups">
            <section
              v-for="grp in visibleFieldGroups"
              :key="grp.name"
              class="field-group-block"
              :data-port-out="`group:${grp.name}`"
            >
              <div class="field-group-head">
                <span>{{ grp.name }}</span>
                <div class="group-actions">
                  <small>{{ grp.selectedCount }} / {{ grp.totalCount }}</small>
                  <button
                    type="button"
                    class="text-action"
                    @click="toggleGroupAll(grp.allPaths, grp.selectedCount < grp.totalCount)"
                  >
                    {{ grp.selectedCount < grp.totalCount ? '全选本组' : '清空本组' }}
                  </button>
                </div>
              </div>

              <div class="field-port-list">
                <div
                  v-for="f in grp.fields"
                  :key="f.path"
                  class="field-port-row"
                  :class="{
                    selected: isFieldSelected(f.path),
                    conducting: conductingFieldSet.has(f.path),
                    dim: Boolean(hoverFocus) && !isNodeInFocus(`field:${f.path}`),
                    highlighted: isNodeInFocus(`field:${f.path}`) && Boolean(hoverFocus),
                  }"
                  :data-scd-node="`field:${f.path}`"
                  @mouseenter="setHover(`field:${f.path}`)"
                >
                  <label class="field-check-hit">
                    <input
                      type="checkbox"
                      :checked="isFieldSelected(f.path)"
                      :disabled="draft.fields.length >= 128 && !isFieldSelected(f.path)"
                      @change="onToggleField(f.path, ($event.target as HTMLInputElement).checked)"
                    />
                    <span v-if="fieldOrderIndex(f.path) >= 0" class="order-badge">
                      {{ fieldOrderIndex(f.path) + 1 }}
                    </span>
                    <span class="field-names">
                      <strong>{{ f.label || f.path }}</strong>
                      <code>{{ f.path }}</code>
                    </span>
                  </label>

                  <div class="field-right-controls">
                    <div v-if="fieldOrderIndex(f.path) >= 0" class="order-arrows">
                      <button
                        type="button"
                        :aria-label="`上移 ${f.label || f.path}`"
                        :disabled="fieldOrderIndex(f.path) === 0"
                        title="上移显示顺序"
                        @click.stop="emit('move-field', fieldOrderIndex(f.path), -1)"
                      >
                        ↑
                      </button>
                      <button
                        type="button"
                        :aria-label="`下移 ${f.label || f.path}`"
                        :disabled="fieldOrderIndex(f.path) === activeFields.length - 1"
                        title="下移显示顺序"
                        @click.stop="emit('move-field', fieldOrderIndex(f.path), 1)"
                      >
                        ↓
                      </button>
                    </div>
                    <span class="type-tag">{{ f.type }}</span>
                    <span
                      v-if="fieldDownstreamCount(f.path) > 0"
                      class="conduct-count"
                      :title="`向 ${fieldDownstreamCount(f.path)} 项体检或行动供数`"
                    >
                      →{{ fieldDownstreamCount(f.path) }}
                    </span>
                  </div>

                  <span
                    class="port-anchor out field-out"
                    :class="{ live: isFieldSelected(f.path) && conductingFieldSet.has(f.path) }"
                    :data-port-out="`field:${f.path}`"
                    aria-hidden="true"
                  />
                </div>
              </div>
            </section>
          </div>

          <span
            class="port-anchor out primary-out"
            :data-port-out="`primary:${draft.entity}`"
            aria-hidden="true"
          />
        </article>
      </div>

      <!-- =============================================================== -->
      <!-- STAGE 3: DETERMINISTIC 3-STATE CHECKS (RULES & FUNCTIONS)       -->
      <!-- =============================================================== -->
      <div class="scd-lane lane-checks" aria-label="确定性规则与函数体检传导层">
        <header class="scd-lane-head">
          <div class="lane-title-row">
            <svg viewBox="0 0 20 20" aria-hidden="true">
              <path d="M10 2.5 3.5 5.5v4.5c0 4 2.8 7 6.5 8 3.7-1 6.5-4 6.5-8V5.5L10 2.5Zm-2.2 7.7 1.6 1.6 3.2-3.3" />
            </svg>
            <h3>规则与函数体检</h3>
            <span class="lane-count">{{ enabledCheckCount }} / {{ availableChecks.length }}</span>
          </div>
          <p>由左侧字段传导驱动计算，输出通过、风险提示或缺证停算三态。</p>
        </header>

        <div v-if="!availableChecks.length" class="scd-lane-empty">
          当前主对象暂无可绑定的确定性规则或计算函数。
        </div>

        <div v-else class="scd-node-stack">
          <article
            v-for="chk in availableChecks"
            :key="checkKey(chk)"
            :data-scd-node="`check:${checkKey(chk)}`"
            class="scd-node check-node"
            :class="{
              active: isCheckEnabled(chk),
              broken: isCheckEnabled(chk) && !checkStatus(chk).ready,
              dim: Boolean(hoverFocus) && !isNodeInFocus(`check:${checkKey(chk)}`),
              highlighted: isNodeInFocus(`check:${checkKey(chk)}`) && Boolean(hoverFocus),
            }"
            @mouseenter="setHover(`check:${checkKey(chk)}`)"
          >
            <span
              class="port-anchor in"
              :data-port-in="`check:${checkKey(chk)}`"
              aria-hidden="true"
            />

            <div class="node-topline">
              <span class="kind-pill" :class="chk.kind">
                {{ checkKindLabel(chk.kind) }}
              </span>
              <button
                type="button"
                class="node-toggle-btn"
                :class="{ connected: isCheckEnabled(chk) }"
                @click="onToggleCheck(chk)"
              >
                {{ isCheckEnabled(chk) ? '已挂载' : '＋ 挂载' }}
              </button>
            </div>
            <div class="node-title-wrap">
              <strong>{{ chk.label }}</strong>
              <code>{{ chk.ref }}{{ chk.version ? `@${chk.version}` : '' }}</code>
            </div>

            <code v-if="chk.formula" class="formula-box">{{ chk.formula }}</code>

            <div class="dep-ports">
              <span
                v-for="dep in checkStatus(chk).deps"
                :key="dep.input"
                class="dep-chip"
                :class="dep.satisfied ? 'ok' : 'missing'"
                :title="dep.hint"
              >
                <i class="dep-dot" aria-hidden="true" />
                {{ dep.display }}
              </span>
            </div>

            <div v-if="!checkStatus(chk).ready" class="autoconduct-bar">
              <span>缺 {{ checkStatus(chk).missingCount }} 项上游供数</span>
              <button
                type="button"
                class="autoconduct-btn"
                @click="autoConductCheck(chk)"
              >
                一键导通并挂载
              </button>
            </div>

            <span
              class="port-anchor out"
              :data-port-out="`check:${checkKey(chk)}`"
              aria-hidden="true"
            />
          </article>
        </div>
      </div>

      <!-- =============================================================== -->
      <!-- STAGE 4: GOVERNED ACTIONS & WRITE-BACK EXIT                     -->
      <!-- =============================================================== -->
      <div class="scd-lane lane-actions" aria-label="受控业务行动与写回层">
        <header class="scd-lane-head">
          <div class="lane-title-row">
            <svg viewBox="0 0 20 20" aria-hidden="true">
              <path d="M11 2.5 4.5 11h5l-.8 6.5L15.5 9h-5l.5-6.5Z" />
            </svg>
            <h3>受控行动出口</h3>
            <span class="lane-count">{{ enabledActionCount }} / {{ availableActions.length }}</span>
          </div>
          <p>承接前置规则门禁，运行态由真人预检差异后提交受控变更与留痕。</p>
        </header>

        <div v-if="!availableActions.length" class="scd-lane-empty">
          当前主对象在本体中暂无受控业务行动定义。
        </div>

        <div v-else class="scd-node-stack">
          <div v-if="sourceModel !== 'instances'" class="source-guard-banner">
            <span>当前为「合成样例」只读源，行动处于预览锁定态。</span>
            <button type="button" @click="switchToInstancesSource">切为业务实例库 →</button>
          </div>

          <article
            v-for="act in availableActions"
            :key="act.id"
            :data-scd-node="`action:${act.id}`"
            class="scd-node action-node"
            :class="{
              active: isActionEnabled(act.id),
              locked: sourceModel !== 'instances',
              broken: isActionEnabled(act.id) && !actionStatus(act).ready,
              dim: Boolean(hoverFocus) && !isNodeInFocus(`action:${act.id}`),
              highlighted: isNodeInFocus(`action:${act.id}`) && Boolean(hoverFocus),
            }"
            @mouseenter="setHover(`action:${act.id}`)"
          >
            <span
              class="port-anchor in"
              :data-port-in="`action:${act.id}`"
              aria-hidden="true"
            />

            <div class="node-topline">
              <span class="kind-pill action">
                {{ act.requires_approval ? 'L3 需审批' : '受控行动' }}
              </span>
              <button
                type="button"
                class="node-toggle-btn"
                :class="{ connected: isActionEnabled(act.id) }"
                @click="onToggleAction(act)"
              >
                {{
                  sourceModel !== 'instances'
                    ? '启用并挂载'
                    : isActionEnabled(act.id)
                      ? '已挂载'
                      : '＋ 挂载'
                }}
              </button>
            </div>
            <div class="node-title-wrap">
              <strong>{{ act.name || act.label || act.id }}</strong>
              <code>{{ act.id }}</code>
            </div>

            <p v-if="act.description" class="act-desc">{{ act.description }}</p>

            <div v-if="act.parameters?.length" class="act-params">
              <span>入参：</span>
              <code v-for="pm in act.parameters" :key="pm.name">{{ pm.name }}</code>
            </div>

            <div v-if="actionStatus(act).chips.length" class="dep-ports">
              <span
                v-for="cp in actionStatus(act).chips"
                :key="cp.key"
                class="dep-chip"
                :class="cp.satisfied ? 'ok' : 'missing'"
              >
                <i class="dep-dot" aria-hidden="true" />
                {{ cp.label }}
              </span>
            </div>

            <div v-if="sourceModel === 'instances' && !actionStatus(act).ready" class="autoconduct-bar">
              <span>缺 {{ actionStatus(act).missingFields.length }} 项写回/前置字段</span>
              <button type="button" class="autoconduct-btn" @click="autoConductAction(act)">
                一键导通并挂载
              </button>
            </div>
          </article>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import type {
  ActionOption,
  CheckOption,
  EntityRelationOption,
  LinkSectionSpec,
  PerspectiveSpec,
  SceneCatalog,
  SceneEntityMeta,
  SceneField,
  SceneSource,
  ViewDraft,
} from '../api/sceneViews.api'
import OntologyBadge from './OntologyBadge.vue'
import ScenePublicationSummary from './ScenePublicationSummary.vue'

const props = defineProps<{
  catalog: SceneCatalog
  draft: ViewDraft
  activePerspIdx: number
  publishedFields?: string[]
}>()

const emit = defineEmits<{
  'entity-change': []
  'source-change': []
  'select-perspective': [idx: number]
  'add-perspective': []
  'remove-perspective': [idx: number]
  'toggle-field': [path: string, checked: boolean]
  'move-field': [index: number, delta: -1 | 1]
  'sync-union': []
}>()

const canvasEl = ref<HTMLElement>()
const canvasSize = reactive({ w: 1200, h: 680 })
const layoutTick = ref(0)
const fieldSearch = ref('')
const fieldFilter = ref<'all' | 'selected' | 'conducting'>('all')
const hoverFocus = ref('')

const sourceModel = computed<SceneSource>({
  get: () => props.draft.source || 'sample',
  set: val => {
    props.draft.source = val
  },
})

const primaryEntityMeta = computed<SceneEntityMeta | undefined>(() =>
  props.catalog.entities.find(e => e.key === props.draft.entity),
)

const allFields = computed<SceneField[]>(() => primaryEntityMeta.value?.fields ?? [])
const primaryFieldMap = computed(() => new Map(allFields.value.map(f => [f.path, f])))

const currentPerspective = computed<PerspectiveSpec | undefined>(() =>
  props.draft.perspectives?.[props.activePerspIdx],
)

const currentPerspectiveName = computed(() =>
  currentPerspective.value?.name || '概览',
)

const perspectiveList = computed<Array<{ id: string; name: string; fields: string[] }>>(() => {
  if (props.draft.perspectives?.length) {
    return props.draft.perspectives
  }
  return [{ id: 'overview', name: '概览', fields: props.draft.fields }]
})

const activeFields = computed<string[]>(() =>
  currentPerspective.value ? currentPerspective.value.fields : props.draft.fields,
)

const connectedLinks = computed<LinkSectionSpec[]>(() =>
  currentPerspective.value?.links ?? [],
)

const allDraftLinks = computed<LinkSectionSpec[]>(() => {
  const out: LinkSectionSpec[] = []
  for (const p of props.draft.perspectives ?? []) {
    for (const l of p.links ?? []) out.push(l)
  }
  return out
})

const uniqueRelations = computed<EntityRelationOption[]>(() => {
  const raw = primaryEntityMeta.value?.relations ?? []
  const seen = new Set<string>()
  const out: EntityRelationOption[] = []
  for (const r of raw) {
    const k = relKey(r)
    if (!seen.has(k)) {
      seen.add(k)
      out.push(r)
    }
  }
  return out
})

const availableChecks = computed<CheckOption[]>(() =>
  primaryEntityMeta.value?.available_checks ?? [],
)

const availableActions = computed<ActionOption[]>(() =>
  primaryEntityMeta.value?.available_actions ?? [],
)

function relKey(rel: { relation: string; direction: string; target_entity: string }): string {
  return `${rel.relation}:${rel.direction}:${rel.target_entity}`
}

function checkKey(chk: { kind: string; ref: string }): string {
  return `${chk.kind}:${chk.ref}`
}

function checkKindLabel(kind: CheckOption['kind']): string {
  if (kind === 'function') return '函数'
  if (kind === 'rule') return '规则'
  return '内置体检'
}

function relTargetLabel(rel: EntityRelationOption): string {
  return (
    rel.target_label ||
    props.catalog.entities.find(e => e.key === rel.target_entity)?.label ||
    rel.target_entity
  )
}

function targetEntityFields(entityKey: string): SceneField[] {
  return props.catalog.entities.find(e => e.key === entityKey)?.fields ?? []
}

function findConnectedLink(rel: EntityRelationOption): LinkSectionSpec | undefined {
  return connectedLinks.value.find(
    l =>
      l.relation === rel.relation &&
      l.direction === rel.direction &&
      l.target_entity === rel.target_entity,
  )
}

function findAnyDraftLink(rel: EntityRelationOption): LinkSectionSpec | undefined {
  return allDraftLinks.value.find(
    l =>
      l.relation === rel.relation &&
      l.direction === rel.direction &&
      l.target_entity === rel.target_entity,
  )
}

function ensurePerspectivesMode() {
  if (!props.draft.perspectives?.length) {
    props.draft.perspectives = [
      {
        id: 'overview',
        name: '核心概览',
        fact_lens: 'current',
        fields: [...props.draft.fields],
        links: [],
      },
    ]
  }
}

function sanitizeToken(raw: string): string {
  return raw.replace(/[^a-zA-Z0-9_-]+/g, '_').replace(/^[_-]+|[_-]+$/g, '') || 'rel'
}

function toggleRelationNode(rel: EntityRelationOption) {
  ensurePerspectivesMode()
  const persp = props.draft.perspectives?.[props.activePerspIdx]
  if (!persp) return
  if (!persp.links) persp.links = []
  const idx = persp.links.findIndex(
    l =>
      l.relation === rel.relation &&
      l.direction === rel.direction &&
      l.target_entity === rel.target_entity,
  )
  if (idx >= 0) {
    persp.links.splice(idx, 1)
  } else {
    if (persp.links.length >= 4) return
    const targetFields = targetEntityFields(rel.target_entity)
    const preferred = targetFields
      .filter(tf => neighborFieldFeedsChecks(rel, tf.path))
      .map(tf => tf.path)
    const initialFields = Array.from(
      new Set([...preferred, ...targetFields.slice(0, 3).map(f => f.path)]),
    ).slice(0, 6)
    if (!initialFields.length) return
    const baseId = `lnk_${sanitizeToken(persp.id)}_${sanitizeToken(rel.relation)}_${rel.direction === 'inverse' ? 'inv' : 'fwd'}_${sanitizeToken(rel.target_entity)}`.slice(0, 60)
    persp.links.push({
      id: baseId,
      label: `${relTargetLabel(rel)}（${rel.label || rel.relation}）`,
      relation: rel.relation,
      direction: rel.direction,
      target_entity: rel.target_entity,
      fields: initialFields,
      aggregate: 'none',
    })
  }
  syncCheckInputBindings()
  emit('sync-union')
  scheduleMeasure()
}

function toggleNeighborField(rel: EntityRelationOption, path: string) {
  const lnk = findConnectedLink(rel)
  if (!lnk) return
  const idx = lnk.fields.indexOf(path)
  if (idx >= 0) {
    if (lnk.fields.length <= 1) return
    lnk.fields.splice(idx, 1)
  } else if (lnk.fields.length < 32) {
    lnk.fields.push(path)
  }
  syncCheckInputBindings()
  scheduleMeasure()
}

function isFieldSelected(path: string): boolean {
  return activeFields.value.includes(path)
}

function fieldOrderIndex(path: string): number {
  return activeFields.value.indexOf(path)
}

function groupName(path: string): string {
  const group = primaryFieldMap.value.get(path)?.group
  const parent = path.includes('.') ? path.slice(0, path.lastIndexOf('.')) : ''
  return [parent, group].filter(Boolean).join(' · ') || '基础属性'
}

// Compute which primary fields & neighbor fields participate in downstream Checks / Actions
const fieldDownstreamMap = computed(() => {
  const map = new Map<string, number>()
  const bump = (p: string) => map.set(p, (map.get(p) ?? 0) + 1)
  for (const chk of availableChecks.value) {
    for (const inp of chk.inputs ?? chk.required_fields ?? []) {
      if (primaryFieldMap.value.has(inp)) bump(inp)
    }
  }
  for (const act of availableActions.value) {
    const reqs = new Set([...(act.required_fields ?? []), ...(act.touched_fields ?? [])])
    for (const f of reqs) {
      if (primaryFieldMap.value.has(f)) bump(f)
    }
  }
  return map
})

const conductingFieldSet = computed(() => new Set(fieldDownstreamMap.value.keys()))

function fieldDownstreamCount(path: string): number {
  return fieldDownstreamMap.value.get(path) ?? 0
}

function checkPermitsRelation(chk: CheckOption, rel: EntityRelationOption): boolean {
  const hostOk =
    !chk.host_entity ||
    chk.host_entity === props.draft.entity ||
    chk.host_entity === rel.target_entity
  const joinOk =
    !chk.joined_relations?.length || chk.joined_relations.includes(rel.relation)
  return hostOk && joinOk
}

function findCandidateRelationForInput(
  chk: CheckOption,
  inputName: string,
): EntityRelationOption | undefined {
  // Prefer already-connected link first
  for (const rel of uniqueRelations.value) {
    if (!checkPermitsRelation(chk, rel)) continue
    const lnk = findAnyDraftLink(rel)
    if (lnk && targetEntityFields(rel.target_entity).some(f => f.path === inputName)) {
      return rel
    }
  }
  for (const rel of uniqueRelations.value) {
    if (!checkPermitsRelation(chk, rel)) continue
    if (targetEntityFields(rel.target_entity).some(f => f.path === inputName)) {
      return rel
    }
  }
  return undefined
}

function neighborFieldFeedsChecks(rel: EntityRelationOption, fieldPath: string): boolean {
  for (const chk of availableChecks.value) {
    for (const inp of chk.inputs ?? chk.required_fields ?? []) {
      if (!primaryFieldMap.value.has(inp) && inp === fieldPath && checkPermitsRelation(chk, rel)) {
        return true
      }
    }
  }
  return false
}

const visibleFieldGroups = computed(() => {
  const q = fieldSearch.value.toLowerCase()
  const grouped = new Map<string, SceneField[]>()
  for (const f of allFields.value) {
    const g = groupName(f.path)
    if (!grouped.has(g)) grouped.set(g, [])
    grouped.get(g)!.push(f)
  }
  const out: Array<{
    name: string
    fields: SceneField[]
    allPaths: string[]
    selectedCount: number
    totalCount: number
  }> = []
  for (const [name, list] of grouped.entries()) {
    const allPaths = list.map(f => f.path)
    const selectedCount = allPaths.filter(p => isFieldSelected(p)).length
    const filtered = list.filter(f => {
      if (fieldFilter.value === 'selected' && !isFieldSelected(f.path)) return false
      if (fieldFilter.value === 'conducting' && !conductingFieldSet.value.has(f.path)) return false
      if (!q) return true
      return `${f.label} ${f.path} ${f.type}`.toLowerCase().includes(q)
    })
    if (filtered.length) {
      out.push({
        name,
        fields: filtered,
        allPaths,
        selectedCount,
        totalCount: list.length,
      })
    }
  }
  return out
})

function onToggleField(path: string, checked: boolean) {
  emit('toggle-field', path, checked)
  scheduleMeasure()
}

function toggleGroupAll(paths: string[], selectAll: boolean) {
  for (const p of paths) {
    if (selectAll && !isFieldSelected(p) && props.draft.fields.length < 128) {
      emit('toggle-field', p, true)
    } else if (!selectAll && isFieldSelected(p)) {
      emit('toggle-field', p, false)
    }
  }
  scheduleMeasure()
}

function isCheckEnabled(chk: CheckOption): boolean {
  return Boolean(props.draft.checks?.some(c => c.kind === chk.kind && c.ref === chk.ref))
}

interface CheckDepStatus {
  input: string
  display: string
  hint: string
  satisfied: boolean
  sourceKind: 'primary' | 'relation' | 'unknown'
  primaryPath?: string
  relation?: EntityRelationOption
}

function checkStatus(chk: CheckOption): {
  ready: boolean
  missingCount: number
  deps: CheckDepStatus[]
} {
  const inputs = chk.inputs ?? chk.required_fields ?? []
  const deps: CheckDepStatus[] = []
  let missingCount = 0
  for (const inp of inputs) {
    if (primaryFieldMap.value.has(inp)) {
      const f = primaryFieldMap.value.get(inp)!
      const ok = props.draft.fields.includes(inp)
      if (!ok) missingCount++
      deps.push({
        input: inp,
        display: f.label || inp,
        hint: ok ? `主对象字段 ${inp} 已导通` : `需勾选主对象字段 ${inp}`,
        satisfied: ok,
        sourceKind: 'primary',
        primaryPath: inp,
      })
    } else {
      const rel = findCandidateRelationForInput(chk, inp)
      if (rel) {
        const lnk = findAnyDraftLink(rel)
        const ok = Boolean(lnk && lnk.fields.includes(inp))
        if (!ok) missingCount++
        const tf = targetEntityFields(rel.target_entity).find(f => f.path === inp)
        deps.push({
          input: inp,
          display: `${relTargetLabel(rel)}.${tf?.label || inp}`,
          hint: ok
            ? `关联对象 ${relTargetLabel(rel)}.${inp} 已导通`
            : `需接入 1 跳关联「${relTargetLabel(rel)}」并勾选 ${inp}`,
          satisfied: ok,
          sourceKind: 'relation',
          relation: rel,
        })
      } else {
        missingCount++
        deps.push({
          input: inp,
          display: inp,
          hint: `未找到输入源 ${inp}`,
          satisfied: false,
          sourceKind: 'unknown',
        })
      }
    }
  }
  return {
    ready: missingCount === 0,
    missingCount,
    deps,
  }
}

function syncCheckInputBindings() {
  if (!props.draft.checks?.length) return
  for (const spec of props.draft.checks) {
    const opt = availableChecks.value.find(o => o.kind === spec.kind && o.ref === spec.ref)
    if (!opt) continue
    const inputs = opt.inputs ?? opt.required_fields ?? []
    let usesLink = false
    const bindings: Record<string, string> = {}
    for (const inp of inputs) {
      if (primaryFieldMap.value.has(inp)) {
        bindings[inp] = `$primary.${inp}`
      } else {
        const rel = findCandidateRelationForInput(opt, inp)
        const lnk = rel ? findAnyDraftLink(rel) : undefined
        if (lnk && lnk.fields.includes(inp)) {
          bindings[inp] = `$link.${lnk.id}.${inp}`
          usesLink = true
        }
      }
    }
    if (usesLink && Object.keys(bindings).length === inputs.length) {
      spec.inputs = bindings
    } else if (!usesLink) {
      delete spec.inputs
    }
  }
}

function ensureCheckMounted(chk: CheckOption) {
  if (!props.draft.checks) props.draft.checks = []
  if (!isCheckEnabled(chk)) {
    const cleanId = sanitizeToken(chk.id || `${chk.kind}_${chk.ref}`).slice(0, 60)
    props.draft.checks.push({
      id: cleanId,
      label: chk.label,
      kind: chk.kind,
      ref: chk.ref,
    })
  }
}

function autoConductCheck(chk: CheckOption) {
  const st = checkStatus(chk)
  for (const dep of st.deps) {
    if (dep.sourceKind === 'primary' && dep.primaryPath && !isFieldSelected(dep.primaryPath)) {
      emit('toggle-field', dep.primaryPath, true)
    } else if (dep.sourceKind === 'relation' && dep.relation) {
      let lnk = findAnyDraftLink(dep.relation)
      if (!lnk) {
        toggleRelationNode(dep.relation)
        lnk = findAnyDraftLink(dep.relation)
      }
      if (lnk && !lnk.fields.includes(dep.input) && lnk.fields.length < 32) {
        lnk.fields.push(dep.input)
      }
    }
  }
  ensureCheckMounted(chk)
  syncCheckInputBindings()
  emit('sync-union')
  scheduleMeasure()
}

function onToggleCheck(chk: CheckOption) {
  if (!props.draft.checks) props.draft.checks = []
  if (isCheckEnabled(chk)) {
    props.draft.checks = props.draft.checks.filter(
      c => !(c.kind === chk.kind && c.ref === chk.ref),
    )
  } else {
    autoConductCheck(chk)
    return
  }
  scheduleMeasure()
}

function isActionEnabled(actionId: string): boolean {
  return sourceModel.value === 'instances' && Boolean(props.draft.actions?.includes(actionId))
}

function switchToInstancesSource() {
  sourceModel.value = 'instances'
  emit('source-change')
  scheduleMeasure()
}

function actionStatus(act: ActionOption): {
  ready: boolean
  missingFields: string[]
  chips: Array<{ key: string; label: string; satisfied: boolean }>
} {
  const chips: Array<{ key: string; label: string; satisfied: boolean }> = []
  const missingFields: string[] = []
  for (const ruleId of act.gate_refs ?? []) {
    const ruleOpt = availableChecks.value.find(c => c.kind === 'rule' && c.ref === ruleId)
    const ruleOk = ruleOpt ? checkStatus(ruleOpt).ready : true
    chips.push({
      key: `gate:${ruleId}`,
      label: `门禁 · ${ruleOpt?.label || ruleId}`,
      satisfied: ruleOk,
    })
  }
  const reqSet = new Set([...(act.required_fields ?? []), ...(act.touched_fields ?? [])])
  for (const fPath of reqSet) {
    if (!primaryFieldMap.value.has(fPath)) continue
    const f = primaryFieldMap.value.get(fPath)!
    const ok = props.draft.fields.includes(fPath)
    if (!ok) missingFields.push(fPath)
    const isWrite = act.touched_fields?.includes(fPath)
    chips.push({
      key: `field:${fPath}`,
      label: `${isWrite ? '写回' : '前置'} · ${f.label || fPath}`,
      satisfied: ok,
    })
  }
  return {
    ready: missingFields.length === 0 && chips.every(c => c.satisfied),
    missingFields,
    chips,
  }
}

function autoConductAction(act: ActionOption) {
  if (sourceModel.value !== 'instances') {
    switchToInstancesSource()
  }
  for (const ruleId of act.gate_refs ?? []) {
    const ruleOpt = availableChecks.value.find(c => c.kind === 'rule' && c.ref === ruleId)
    if (ruleOpt) autoConductCheck(ruleOpt)
  }
  const reqSet = new Set([...(act.required_fields ?? []), ...(act.touched_fields ?? [])])
  for (const fPath of reqSet) {
    if (primaryFieldMap.value.has(fPath) && !isFieldSelected(fPath)) {
      emit('toggle-field', fPath, true)
    }
  }
  if (!props.draft.actions) props.draft.actions = []
  if (!props.draft.actions.includes(act.id)) {
    props.draft.actions.push(act.id)
  }
  emit('sync-union')
  scheduleMeasure()
}

function onToggleAction(act: ActionOption) {
  if (sourceModel.value !== 'instances') {
    autoConductAction(act)
    return
  }
  if (!props.draft.actions) props.draft.actions = []
  if (props.draft.actions.includes(act.id)) {
    props.draft.actions = props.draft.actions.filter(id => id !== act.id)
  } else {
    autoConductAction(act)
    return
  }
  scheduleMeasure()
}

const enabledCheckCount = computed(() => props.draft.checks?.length ?? 0)
const brokenEnabledCheckCount = computed(() =>
  availableChecks.value.filter(c => isCheckEnabled(c) && !checkStatus(c).ready).length,
)
const enabledActionCount = computed(() =>
  sourceModel.value === 'instances' ? (props.draft.actions?.length ?? 0) : 0,
)

// ============================================================================
// CONDUCTION GRAPH TOPOLOGY & LIVE SVG BEZIER WIRE ROUTING
// ============================================================================
interface LogicalEdge {
  id: string
  fromNode: string
  toNode: string
  fromPort: string
  fromFallbackPort: string
  toPort: string
  tone: 'blue' | 'indigo' | 'amber' | 'emerald' | 'muted'
  state: 'active' | 'missing' | 'dormant'
}

const logicalEdges = computed<LogicalEdge[]>(() => {
  const edges: LogicalEdge[] = []
  const pKey = `primary:${props.draft.entity}`

  // 1. Relation -> Primary Object (1-hop link projection)
  for (const rel of uniqueRelations.value) {
    const rk = relKey(rel)
    const connected = Boolean(findConnectedLink(rel))
    edges.push({
      id: `e-rel-${rk}`,
      fromNode: `rel:${rk}`,
      toNode: pKey,
      fromPort: `rel:${rk}`,
      fromFallbackPort: `rel:${rk}`,
      toPort: pKey,
      tone: connected ? 'indigo' : 'muted',
      state: connected ? 'active' : 'dormant',
    })
  }

  // 2. Primary Fields / Neighbor Fields -> Checks
  for (const chk of availableChecks.value) {
    const ck = checkKey(chk)
    const enabled = isCheckEnabled(chk)
    const st = checkStatus(chk)
    for (const dep of st.deps) {
      if (dep.sourceKind === 'primary' && dep.primaryPath) {
        const gName = groupName(dep.primaryPath)
        const state: LogicalEdge['state'] =
          enabled && dep.satisfied
            ? 'active'
            : enabled && !dep.satisfied
              ? 'missing'
              : dep.satisfied
                ? 'dormant'
                : 'dormant'
        edges.push({
          id: `e-fld-${dep.primaryPath}-chk-${ck}`,
          fromNode: `field:${dep.primaryPath}`,
          toNode: `check:${ck}`,
          fromPort: `field:${dep.primaryPath}`,
          fromFallbackPort: `group:${gName}`,
          toPort: `check:${ck}`,
          tone: state === 'missing' ? 'amber' : enabled ? 'blue' : 'muted',
          state,
        })
      } else if (dep.sourceKind === 'relation' && dep.relation) {
        const rk = relKey(dep.relation)
        const state: LogicalEdge['state'] =
          enabled && dep.satisfied
            ? 'active'
            : enabled && !dep.satisfied
              ? 'missing'
              : 'dormant'
        edges.push({
          id: `e-rel-${rk}-${dep.input}-chk-${ck}`,
          fromNode: `rel:${rk}`,
          toNode: `check:${ck}`,
          fromPort: `rel-field:${rk}:${dep.input}`,
          fromFallbackPort: `rel:${rk}`,
          toPort: `check:${ck}`,
          tone: state === 'missing' ? 'amber' : enabled ? 'indigo' : 'muted',
          state,
        })
      }
    }
  }

  // 3. Rules & Primary Fields -> Governed Actions
  for (const act of availableActions.value) {
    const actEnabled = isActionEnabled(act.id)
    for (const ruleId of act.gate_refs ?? []) {
      const ruleOpt = availableChecks.value.find(c => c.kind === 'rule' && c.ref === ruleId)
      if (ruleOpt) {
        const ck = checkKey(ruleOpt)
        const ruleReady = checkStatus(ruleOpt).ready
        const state: LogicalEdge['state'] =
          actEnabled && ruleReady ? 'active' : actEnabled ? 'missing' : 'dormant'
        edges.push({
          id: `e-chk-${ck}-act-${act.id}`,
          fromNode: `check:${ck}`,
          toNode: `action:${act.id}`,
          fromPort: `check:${ck}`,
          fromFallbackPort: `check:${ck}`,
          toPort: `action:${act.id}`,
          tone: state === 'missing' ? 'amber' : actEnabled ? 'emerald' : 'muted',
          state,
        })
      }
    }
    const reqSet = new Set([...(act.required_fields ?? []), ...(act.touched_fields ?? [])])
    if (reqSet.size > 0) {
      for (const fPath of reqSet) {
        if (!primaryFieldMap.value.has(fPath)) continue
        const ok = props.draft.fields.includes(fPath)
        const state: LogicalEdge['state'] =
          actEnabled && ok ? 'active' : actEnabled ? 'missing' : 'dormant'
        edges.push({
          id: `e-fld-${fPath}-act-${act.id}`,
          fromNode: `field:${fPath}`,
          toNode: `action:${act.id}`,
          fromPort: `field:${fPath}`,
          fromFallbackPort: pKey,
          toPort: `action:${act.id}`,
          tone: state === 'missing' ? 'amber' : actEnabled ? 'emerald' : 'muted',
          state,
        })
      }
    } else {
      // Fallback anchor edge from Primary Object -> Action when action has only runtime input parameters
      edges.push({
        id: `e-pri-act-${act.id}`,
        fromNode: pKey,
        toNode: `action:${act.id}`,
        fromPort: pKey,
        fromFallbackPort: pKey,
        toPort: `action:${act.id}`,
        tone: actEnabled ? 'emerald' : 'muted',
        state: actEnabled ? 'active' : 'dormant',
      })
    }
  }

  return edges
})

// Focus graph traversal (1-2 hop upstream/downstream neighborhood on hover)
const focusedNodeSet = computed<Set<string>>(() => {
  const focus = hoverFocus.value
  const set = new Set<string>()
  if (!focus) return set
  set.add(focus)
  // Forward & backward traversal across logicalEdges
  for (let pass = 0; pass < 2; pass++) {
    for (const e of logicalEdges.value) {
      if (set.has(e.fromNode) || set.has(e.toNode)) {
        // Only expand second hop along direct check->action or field->check chains
        if (pass === 0 || (e.fromNode.startsWith('check:') && set.has(e.fromNode)) || (e.toNode.startsWith('check:') && set.has(e.toNode))) {
          set.add(e.fromNode)
          set.add(e.toNode)
        }
      }
    }
  }
  return set
})

function setHover(nodeId: string) {
  hoverFocus.value = nodeId
}

function clearHover() {
  hoverFocus.value = ''
}

function isNodeInFocus(nodeId: string): boolean {
  return focusedNodeSet.value.has(nodeId)
}

function isWireSpotlighted(wire: LogicalEdge): boolean {
  if (!hoverFocus.value) return false
  return focusedNodeSet.value.has(wire.fromNode) && focusedNodeSet.value.has(wire.toNode)
}

interface RenderedWire extends LogicalEdge {
  d: string
}

const renderedWires = computed<RenderedWire[]>(() => {
  // Touch layoutTick so DOM coordinate measurement re-evaluates cleanly
  void layoutTick.value
  const root = canvasEl.value
  if (!root) return []
  const rootRect = root.getBoundingClientRect()
  if (rootRect.width === 0) return []

  const findPortCenter = (attr: 'data-port-out' | 'data-port-in', key: string, fallbackKey?: string) => {
    let el = root.querySelector<HTMLElement>(`[${attr}="${CSS.escape(key)}"]`)
    if (!el && fallbackKey) {
      el = root.querySelector<HTMLElement>(`[${attr}="${CSS.escape(fallbackKey)}"]`)
    }
    if (!el) return null
    const r = el.getBoundingClientRect()
    if (r.width === 0 && r.height === 0) return null
    return {
      x: (attr === 'data-port-out' ? r.right : r.left) - rootRect.left,
      y: r.top + r.height / 2 - rootRect.top,
    }
  }

  const out: RenderedWire[] = []
  for (const edge of logicalEdges.value) {
    // Hide completely dormant edges unless hovered in focus or connected to selected check/action, keeping canvas clean
    const inFocus =
      hoverFocus.value &&
      (edge.fromNode === hoverFocus.value ||
        edge.toNode === hoverFocus.value ||
        (focusedNodeSet.value.has(edge.fromNode) && focusedNodeSet.value.has(edge.toNode)))
    if (edge.state === 'dormant' && !inFocus) {
      continue
    }
    const p1 = findPortCenter('data-port-out', edge.fromPort, edge.fromFallbackPort)
    const p2 = findPortCenter('data-port-in', edge.toPort)
    if (!p1 || !p2) continue
    const dx = Math.max(38, Math.abs(p2.x - p1.x) * 0.46)
    const d = `M ${p1.x.toFixed(1)} ${p1.y.toFixed(1)} C ${(p1.x + dx).toFixed(1)} ${p1.y.toFixed(1)}, ${(p2.x - dx).toFixed(1)} ${p2.y.toFixed(1)}, ${p2.x.toFixed(1)} ${p2.y.toFixed(1)}`
    out.push({
      ...edge,
      tone: inFocus && edge.state === 'dormant' ? 'amber' : edge.tone,
      d,
    })
  }
  return out
})

function wireMarker(wire: RenderedWire): string {
  if (wire.tone === 'indigo') return 'url(#scd-arr-indigo)'
  if (wire.tone === 'amber') return 'url(#scd-arr-amber)'
  if (wire.tone === 'emerald') return 'url(#scd-arr-emerald)'
  if (wire.tone === 'blue') return 'url(#scd-arr-blue)'
  return 'url(#scd-arr-muted)'
}

let rafId = 0
let resizeObs: ResizeObserver | undefined

function measureNow() {
  const el = canvasEl.value
  if (!el) return
  canvasSize.w = el.scrollWidth || el.clientWidth || 1200
  canvasSize.h = el.scrollHeight || el.clientHeight || 680
  layoutTick.value++
}

function scheduleMeasure() {
  if (rafId) cancelAnimationFrame(rafId)
  rafId = requestAnimationFrame(() => {
    rafId = 0
    measureNow()
  })
}

watch(
  () => [
    props.draft.entity,
    props.draft.source,
    props.activePerspIdx,
    props.draft.fields.length,
    props.draft.checks?.length,
    props.draft.actions?.length,
    connectedLinks.value.length,
    fieldFilter.value,
    fieldSearch.value,
    hoverFocus.value,
  ],
  async () => {
    await nextTick()
    scheduleMeasure()
  },
  { deep: false },
)

onMounted(() => {
  scheduleMeasure()
  if (typeof ResizeObserver !== 'undefined' && canvasEl.value) {
    resizeObs = new ResizeObserver(() => scheduleMeasure())
    resizeObs.observe(canvasEl.value)
  }
  window.addEventListener('resize', scheduleMeasure)
})

onBeforeUnmount(() => {
  if (rafId) cancelAnimationFrame(rafId)
  resizeObs?.disconnect()
  window.removeEventListener('resize', scheduleMeasure)
})
</script>

<style scoped>
.scd-root {
  display: flex;
  flex-direction: column;
  min-height: calc(100dvh - 106px);
  background: var(--om-canvas, #ffffff);
  color: var(--om-ink, #0f172a);
  font-family: var(--om-font, -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif);
}

/* Top Configuration & Perspective Bar */
.scd-control-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 20px;
  padding: 10px 20px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
}

.scd-meta-fields {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px 14px;
}

.scd-inline-field {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  font-weight: 560;
  color: var(--om-sub, #64748b);
}

.scd-inline-field :is(input, select) {
  height: 30px;
  min-height: 30px;
  padding: 0 9px;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  border-radius: 5px;
  background: var(--om-surface, #ffffff);
  color: var(--om-ink, #0f172a);
  font: 500 12.5px/1.2 inherit;
}

.scd-inline-field.name-field input {
  width: 196px;
}

.scd-perspective-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 10px;
}

.scd-bar-label {
  font-size: 12px;
  font-weight: 560;
  color: var(--om-sub, #64748b);
  font-variant-numeric: tabular-nums;
}

.scd-persp-pills {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}

.scd-persp-pill,
.scd-persp-add {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  min-height: 28px;
  padding: 0 9px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 5px;
  background: var(--om-surface, #ffffff);
  color: var(--om-ink-2, #334155);
  font: 550 12px/1 inherit;
  cursor: pointer;
}

.scd-persp-pill.active {
  border-color: var(--om-accent, #2563eb);
  background: var(--om-wash, #eff6ff);
  color: var(--om-accent, #2563eb);
  font-weight: 640;
}

.scd-persp-pill b {
  font-variant-numeric: tabular-nums;
}

.scd-persp-add svg {
  width: 12px;
  height: 12px;
  stroke: currentColor;
  stroke-width: 1.8;
  fill: none;
}

.scd-persp-rename {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.scd-persp-rename input {
  width: 118px;
  height: 28px;
  min-height: 28px;
  padding: 0 8px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 5px;
  font-size: 12px;
  background: var(--om-surface, #ffffff);
  color: var(--om-ink, #0f172a);
}

.scd-link-danger {
  height: 28px;
  min-height: 28px;
  padding: 0 6px;
  border: 0;
  background: transparent;
  color: #dc2626;
  font-size: 12px;
  cursor: pointer;
}

/* Telemetry & Legend Strip */
.scd-telemetry-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding: 7px 20px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface, #ffffff);
  font-size: 12px;
}

.scd-stats {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.scd-stat-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 9px;
  border-radius: 4px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  color: var(--om-sub, #64748b);
  font-variant-numeric: tabular-nums;
}

.scd-stat-chip.ok {
  color: var(--om-ink-2, #334155);
  border-color: var(--om-border-strong, #d0d7e2);
}

.scd-stat-chip.warn {
  color: #b45309;
  background: rgba(245, 158, 11, 0.1);
  border-color: rgba(245, 158, 11, 0.3);
}

.scd-stat-chip .dot {
  width: 6.5px;
  height: 6.5px;
  border-radius: 50%;
}
.dot.blue { background: #2563eb; }
.dot.indigo { background: #4f46e5; }
.dot.amber { background: #d97706; }
.dot.emerald { background: #059669; }

.scd-legend {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  color: var(--om-sub, #64748b);
  font-size: 11.5px;
}

.leg-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.leg-item .line {
  width: 18px;
  height: 0;
  border-top-width: 2px;
}
.line.solid.blue { border-top-style: solid; border-top-color: #2563eb; }
.line.dashed.amber { border-top-style: dashed; border-top-color: #d97706; }
.line.solid.emerald { border-top-style: solid; border-top-color: #059669; }

.scd-pub-diff {
  margin: 0;
  padding: 6px 20px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  font-size: 12px;
}

/* Main 4-Stage Conduction Graph Surface */
.scd-canvas {
  position: relative;
  flex: 1;
  display: grid;
  grid-template-columns: minmax(174px, 0.88fr) minmax(248px, 1.28fr) minmax(206px, 1.02fr) minmax(192px, 0.92fr);
  gap: 22px;
  padding: 16px 16px 32px;
  align-items: start;
  background-color: var(--om-canvas, #ffffff);
  background-image: radial-gradient(rgba(100, 116, 139, 0.14) 1px, transparent 1px);
  background-size: 20px 20px;
  overflow-x: auto;
}

.scd-wires-svg {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 2;
}

.scd-wire {
  fill: none;
  stroke-width: 1.75;
  transition: opacity 0.16s ease, stroke-width 0.16s ease;
}
.scd-wire.tone-blue { stroke: #2563eb; }
.scd-wire.tone-indigo { stroke: #4f46e5; }
.scd-wire.tone-amber { stroke: #d97706; }
.scd-wire.tone-emerald { stroke: #059669; }
.scd-wire.tone-muted { stroke: #94a3b8; }

.scd-wire.active {
  opacity: 0.78;
}
.scd-wire.missing {
  stroke-dasharray: 5 4;
  opacity: 0.92;
}
.scd-wire.dormant {
  stroke-dasharray: 3 4;
  opacity: 0.55;
}
.scd-wire.spotlight {
  stroke-width: 2.4;
  opacity: 1;
}
.scd-wire.dim {
  opacity: 0.14;
}

/* Stage Lanes */
.scd-lane {
  position: relative;
  z-index: 3;
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.scd-lane-head {
  padding: 0 2px 6px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
}

.lane-title-row {
  display: flex;
  align-items: center;
  gap: 7px;
}

.lane-title-row svg {
  width: 16px;
  height: 16px;
  fill: none;
  stroke: var(--om-sub, #64748b);
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
  flex: none;
}

.lane-title-row h3 {
  margin: 0;
  font-size: 13px;
  font-weight: 660;
  color: var(--om-ink, #0f172a);
}

.lane-count {
  margin-left: auto;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--om-surface-2, #f8fafc);
  border: 1px solid var(--om-border, #e5e9f0);
  color: var(--om-sub, #64748b);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.scd-lane-head p {
  margin: 4px 0 0;
  font-size: 11.5px;
  line-height: 1.4;
  color: var(--om-sub, #64748b);
}

.scd-lane-empty {
  padding: 16px 12px;
  border: 1px dashed var(--om-border-strong, #d0d7e2);
  border-radius: 8px;
  background: var(--om-surface, #ffffff);
  color: var(--om-sub, #64748b);
  font-size: 12px;
  line-height: 1.45;
  text-align: center;
}

.scd-node-stack {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* Ontology Graph Node Cards */
.scd-node {
  position: relative;
  padding: 11px 12px;
  border-radius: 10px;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  background: var(--om-surface, #ffffff);
  transition: border-color 0.14s ease, opacity 0.14s ease, background-color 0.14s ease;
}

.scd-node.dim {
  opacity: 0.62;
}

.scd-node.highlighted {
  border-color: var(--om-accent, #2563eb);
}

.rel-node.active {
  border-color: #4f46e5;
  background: rgba(79, 70, 229, 0.03);
}

.check-node.active {
  border-color: #2563eb;
  background: rgba(37, 99, 235, 0.03);
}

.check-node.broken,
.action-node.broken {
  border-color: #d97706;
  background: rgba(245, 158, 11, 0.04);
}

.action-node.active {
  border-color: #059669;
  background: rgba(5, 150, 105, 0.03);
}

.action-node.locked {
  border-style: dashed;
}

/* Port Anchors */
.port-anchor {
  position: absolute;
  top: 50%;
  width: 8px;
  height: 8px;
  margin-top: -4px;
  border-radius: 50%;
  border: 1.5px solid var(--om-border-strong, #cbd5e1);
  background: var(--om-surface, #ffffff);
  pointer-events: none;
}

.port-anchor.in {
  left: -5px;
}

.port-anchor.out {
  right: -5px;
}

.scd-node.active > .port-anchor,
.port-anchor.live {
  border-color: #2563eb;
  background: #2563eb;
}

.rel-node.active > .port-anchor {
  border-color: #4f46e5;
  background: #4f46e5;
}

.action-node.active > .port-anchor {
  border-color: #059669;
  background: #059669;
}

.primary-in {
  top: 26px;
}

.primary-out {
  top: 26px;
}

/* Node Header */
.node-head {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.node-topline {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.node-title-wrap {
  flex: 1;
  min-width: 0;
  display: grid;
  gap: 2px;
}

.node-title-wrap strong {
  font-size: 12.5px;
  font-weight: 640;
  line-height: 1.35;
  color: var(--om-ink, #0f172a);
  overflow-wrap: break-word;
}

.node-title-wrap code {
  font: 11px/1.3 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  color: var(--om-sub, #64748b);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-toggle-btn {
  flex: none;
  height: 25px;
  min-height: 25px;
  padding: 0 8px;
  border-radius: 5px;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  background: var(--om-surface, #ffffff);
  color: var(--om-ink-2, #334155);
  font: 600 11.5px/1 inherit;
  white-space: nowrap;
  cursor: pointer;
}

.node-toggle-btn:hover:not(:disabled) {
  border-color: var(--om-accent, #2563eb);
  color: var(--om-accent, #2563eb);
}

.node-toggle-btn.connected {
  border-color: var(--om-accent, #2563eb);
  background: var(--om-wash, #eff6ff);
  color: var(--om-accent, #2563eb);
}

.action-node .node-toggle-btn.connected {
  border-color: #059669;
  background: rgba(16, 185, 129, 0.12);
  color: #059669;
}

.rel-edge-tag {
  margin-top: 7px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 11.5px;
  color: var(--om-sub, #64748b);
}

.dir-pill {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--om-surface-2, #f8fafc);
  border: 1px solid var(--om-border, #e5e9f0);
  font-size: 10.5px;
  font-weight: 560;
}

/* Connected Neighbor Field Chips */
.rel-fields-box {
  margin-top: 9px;
  padding-top: 8px;
  border-top: 1px dashed var(--om-border, #e5e9f0);
}

.rel-fields-caption {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: var(--om-sub, #64748b);
  margin-bottom: 6px;
}

.rel-field-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.rel-field-chip {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 23px;
  min-height: 23px;
  padding: 0 7px;
  border-radius: 4px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface, #ffffff);
  color: var(--om-sub, #64748b);
  font: 500 11px/1 inherit;
  cursor: pointer;
}

.rel-field-chip.checked {
  border-color: #4f46e5;
  background: rgba(79, 70, 229, 0.09);
  color: #3730a3;
  font-weight: 600;
}

html[data-theme='dark'] .rel-field-chip.checked {
  color: #c7d2fe;
}

.port-pip {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #4f46e5;
}

/* Stage 2: Primary Object Hero Card */
.primary-node {
  padding: 0;
  border-color: var(--om-accent, #2563eb);
  overflow: visible;
}

.primary-hero {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 11px 13px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-wash, #eff6ff);
  border-radius: 9px 9px 0 0;
}

.primary-anchor-pill {
  padding: 2px 7px;
  border-radius: 4px;
  background: var(--om-accent, #2563eb);
  color: #ffffff;
  font-size: 10.5px;
  font-weight: 640;
  white-space: nowrap;
}

.primary-toolbar {
  display: grid;
  gap: 6px;
  padding: 8px 11px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface, #ffffff);
}

.scd-mini-search {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex: 1;
  min-width: 120px;
  height: 27px;
  padding: 0 8px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 5px;
  background: var(--om-surface-2, #f8fafc);
  color: var(--om-sub, #64748b);
}

.scd-mini-search svg {
  width: 13px;
  height: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.8;
  flex: none;
}

.scd-mini-search input {
  width: 100%;
  min-height: 0;
  height: 100%;
  padding: 0;
  border: 0;
  outline: 0;
  background: transparent;
  font-size: 12px;
  color: var(--om-ink, #0f172a);
}

.scd-mini-pills {
  display: inline-flex;
  gap: 3px;
}

.scd-mini-pills button {
  height: 25px;
  min-height: 25px;
  padding: 0 7px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 4px;
  background: var(--om-surface, #ffffff);
  color: var(--om-sub, #64748b);
  font: 550 11px/1 inherit;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
}

.scd-mini-pills button.active {
  border-color: var(--om-accent, #2563eb);
  background: var(--om-wash, #eff6ff);
  color: var(--om-accent, #2563eb);
}

.primary-groups {
  display: flex;
  flex-direction: column;
}

.field-group-block + .field-group-block {
  border-top: 1px solid var(--om-border, #e5e9f0);
}

.field-group-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 12px;
  background: var(--om-surface-2, #f8fafc);
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  font-size: 11px;
  font-weight: 650;
  color: var(--om-sub, #64748b);
}

.group-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-variant-numeric: tabular-nums;
}

.text-action {
  height: auto;
  min-height: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--om-accent, #2563eb);
  font: 560 11px/1.2 inherit;
  cursor: pointer;
}

.field-port-list {
  display: flex;
  flex-direction: column;
}

.field-port-row {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 5px 12px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  transition: background-color 0.12s ease, opacity 0.12s ease;
}

.field-port-row:last-child {
  border-bottom: 0;
}

.field-port-row:hover,
.field-port-row.highlighted {
  background: var(--om-hover, #f4f7fb);
}

.field-port-row.selected {
  background: rgba(37, 99, 235, 0.04);
}

.field-port-row.dim {
  opacity: 0.62;
}

.field-check-hit {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  cursor: pointer;
}

.field-check-hit input[type='checkbox'] {
  width: 14px;
  height: 14px;
  min-height: 14px;
  margin: 0;
  padding: 0;
  flex: none;
  accent-color: var(--om-accent, #2563eb);
  cursor: pointer;
}

.order-badge {
  flex: none;
  min-width: 17px;
  height: 17px;
  padding: 0 4px;
  border-radius: 4px;
  background: var(--om-accent, #2563eb);
  color: #ffffff;
  font-size: 10.5px;
  font-weight: 660;
  line-height: 17px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.field-names {
  min-width: 0;
  display: grid;
}

.field-names strong {
  font-size: 12px;
  font-weight: 560;
  line-height: 1.25;
  color: var(--om-ink, #0f172a);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.field-names code {
  font: 10.5px/1.2 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  color: var(--om-sub, #64748b);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.field-right-controls {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.order-arrows {
  display: inline-flex;
  gap: 1px;
  opacity: 0;
  transition: opacity 0.12s ease;
}

.field-port-row:hover .order-arrows,
.field-port-row:focus-within .order-arrows {
  opacity: 1;
}

.order-arrows button {
  width: 19px;
  height: 19px;
  min-height: 19px;
  padding: 0;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 3px;
  background: var(--om-surface, #ffffff);
  color: var(--om-sub, #64748b);
  font-size: 11px;
  line-height: 1;
  cursor: pointer;
}

.type-tag {
  font: 10.5px/1.2 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  color: var(--om-sub, #64748b);
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--om-surface-2, #f8fafc);
}

.conduct-count {
  padding: 1px 5px;
  border-radius: 3px;
  background: rgba(37, 99, 235, 0.1);
  color: #2563eb;
  font: 640 10.5px/1.2 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  font-variant-numeric: tabular-nums;
}

/* Stage 3 & Stage 4 Node Details */
.kind-pill {
  flex: none;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 650;
  white-space: nowrap;
}
.kind-pill.builtin {
  background: rgba(37, 99, 235, 0.1);
  color: #2563eb;
}
.kind-pill.function {
  background: rgba(79, 70, 229, 0.12);
  color: #4338ca;
}
.kind-pill.rule {
  background: rgba(217, 119, 6, 0.13);
  color: #b45309;
}
.kind-pill.action {
  background: rgba(5, 150, 105, 0.12);
  color: #059669;
}

html[data-theme='dark'] .kind-pill.function { color: #a5b4fc; }
html[data-theme='dark'] .kind-pill.rule { color: #fcd34d; }
html[data-theme='dark'] .kind-pill.action { color: #34d399; }

.formula-box {
  display: block;
  margin-top: 7px;
  padding: 5px 7px;
  border-radius: 5px;
  background: var(--om-surface-2, #f8fafc);
  border: 1px solid var(--om-border, #e5e9f0);
  font: 11px/1.35 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  color: var(--om-ink-2, #334155);
  overflow-wrap: anywhere;
}

.dep-ports {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.dep-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
  border: 1px solid transparent;
}

.dep-chip.ok {
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.25);
  color: #047857;
}

.dep-chip.missing {
  background: rgba(245, 158, 11, 0.11);
  border-color: rgba(245, 158, 11, 0.3);
  color: #b45309;
}

html[data-theme='dark'] .dep-chip.ok { color: #6ee7b7; }
html[data-theme='dark'] .dep-chip.missing { color: #fcd34d; }

.dep-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
}

.autoconduct-bar {
  margin-top: 8px;
  padding-top: 7px;
  border-top: 1px dashed var(--om-border, #e5e9f0);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 11px;
  color: #b45309;
}

.autoconduct-btn {
  height: 23px;
  min-height: 23px;
  padding: 0 8px;
  border-radius: 4px;
  border: 1px solid rgba(217, 119, 6, 0.45);
  background: rgba(245, 158, 11, 0.12);
  color: #b45309;
  font: 620 11px/1 inherit;
  white-space: nowrap;
  cursor: pointer;
}

html[data-theme='dark'] :is(.autoconduct-bar, .autoconduct-btn) {
  color: #fcd34d;
}

.source-guard-banner {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px dashed rgba(217, 119, 6, 0.45);
  background: rgba(245, 158, 11, 0.08);
  font-size: 11.5px;
  line-height: 1.4;
  color: var(--om-ink-2, #334155);
}

.source-guard-banner button {
  height: 24px;
  min-height: 24px;
  padding: 0 8px;
  border-radius: 4px;
  border: 1px solid var(--om-border-strong, #d0d7e2);
  background: var(--om-surface, #ffffff);
  color: var(--om-accent, #2563eb);
  font: 600 11px/1 inherit;
  white-space: nowrap;
  cursor: pointer;
}

.act-desc {
  margin: 6px 0 0;
  font-size: 11.5px;
  line-height: 1.4;
  color: var(--om-sub, #64748b);
}

.act-params {
  margin-top: 6px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  font-size: 11px;
  color: var(--om-sub, #64748b);
}

.act-params code {
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--om-surface-2, #f8fafc);
  border: 1px solid var(--om-border, #e5e9f0);
  font-size: 10.5px;
}

@media (max-width: 1180px) {
  .scd-canvas {
    grid-template-columns: repeat(2, minmax(260px, 1fr));
  }
  .scd-wires-svg {
    display: none;
  }
}

@media (max-width: 720px) {
  .scd-canvas {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
