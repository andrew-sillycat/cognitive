<template>
  <main class="layout" :class="{ folded, open: drawer }" @keydown.esc="onEscape">
    <!-- Persistent Left Sidebar (Never unmounts across Home / List / 360° Profile) -->
    <aside class="object-nav" aria-label="对象探索导航">
      <template v-for="([navLabel, icon], i) in nav" :key="navLabel">
        <hr v-if="i === 3" />
        <button
          type="button"
          :aria-label="navLabel"
          :title="navLabel"
          :aria-current="!isProfileMode && tab === i ? 'page' : undefined"
          :class="{ active: tab === i }"
          @click="switchTab(i)"
        >
          <Icon :name="icon" />
          <span class="nav-text">{{ navLabel }}</span>
          <span v-if="counts[i] !== ''" class="count">{{ counts[i] }}</span>
        </button>
      </template>

      <button
        type="button"
        class="fold"
        :aria-label="folded ? '展开侧栏' : '收起侧栏'"
        @click="
          folded = !folded;
          drawer = false
        "
      >
        <Icon name="panel" />
        <span class="nav-text">收起侧栏</span>
      </button>
    </aside>

    <button type="button" class="scrim" aria-label="关闭侧栏" @click="drawer = false" />

    <section class="workspace" :inert="drawer || undefined">
      <!-- Mobile drawer trigger bar -->
      <div class="mobile-strip">
        <button type="button" class="mobile-btn" aria-label="打开侧栏" @click="drawer = true">
          <Icon name="panel" />
          <span>对象探索</span>
        </button>
      </div>

      <!-- Object Set Editor Modal (available in both List & 360° Profile modes) -->
      <ExplorerSetEditor
        v-if="editing !== undefined"
        :original="editing || undefined"
        :persistent="persistent"
        :sets="personal"
        :items="allSetCandidateItems"
        :initial="setEditorInitialKeys"
        @save="saveSet"
        @close="closeSetEditor"
      />

      <!-- 0. Invalid Route Link Recovery -->
      <div v-if="invalidReason" class="state-card" role="alert">
        <strong>链接参数不完整</strong>
        <p>{{ invalidReason }}</p>
        <button type="button" class="btn primary" @click="resetToHome">返回全部对象</button>
      </div>

      <!-- 0b. Loading / Error / Empty Service State inside persistent shell -->
      <div v-else-if="serviceState !== ServiceStateEnum.Ready" class="state-wrap">
        <ServiceGapState :state="serviceState" :message="serviceMessage" @retry="emit('refresh')" />
      </div>

      <!-- STAGE 3: PALANTIR 360° OBJECT VIEW (In-Shell Single-Instance Profile) -->
      <template v-else-if="isProfileMode">
        <ObjectView360Panel
          v-if="profileInstance"
          ref="profileRef"
          :instance="profileInstance"
          :type-def="profileTypeDef"
          :type-label="profileTypeLabel"
          :types="types"
          :node-index="index"
          :siblings="profileCohort"
          :starred="stars.has(nodeKey(profileInstance))"
          :back-label="profileBackLabel"
          :timeline-state="timelineState"
          :timeline-events="timelineEvents"
          :timeline-message="timelineMessage"
          @back="returnFromProfile"
          @step="stepProfileCohort"
          @toggle-star="toggleNodeStar(profileInstance)"
          @copy-ref="emit('copyRef', profileInstance)"
          @open-neighbor="openProfile($event, true)"
          @pivot-type="onPivotFrom360"
          @open-graph="goToGraphReasoning(profileInstance)"
          @save-as-set="openSetEditorWithKeys"
          @reload-timeline="emit('reloadTimeline')"
        />

        <div v-else class="state-card" role="alert">
          <strong>找不到指定的对象实例</strong>
          <p>
            当前可见范围内未找到实例
            <code>{{ activeInstanceId }}</code>
            （类型：<code>{{ activeTypeKey }}</code>）。{{ truncated ? '当前数据集已截断。' : '' }}
          </p>
          <div class="state-actions">
            <button v-if="activeTypeDef" type="button" class="btn primary" @click="selectEntityType(activeTypeKey)">
              查看 {{ activeTypeDef.alias || activeTypeDef.name }} 列表
            </button>
            <button type="button" class="btn" @click="resetToHome">返回全部对象</button>
          </div>
        </div>
      </template>

      <!-- TAB 2: EXPLORE LINKS (1-Hop Relationship Tree / List inside persistent shell) -->
      <template v-else-if="tab === 2">
        <div class="token-bar">
          <div class="token-left">
            <span class="token-pill type-token">直接关联</span>
            <label class="inline-select-label">
              <span>起点对象</span>
              <select aria-label="选择起点对象" :value="previewNode ? nodeKey(previewNode) : ''" @change="changeTreeRoot">
                <option v-for="n in allOrderedNodes" :key="nodeKey(n)" :value="nodeKey(n)">
                  {{ n.label }} ({{ n.instance_id }})
                </option>
              </select>
            </label>
          </div>
          <div class="token-right">
            <button type="button" class="btn" :disabled="!previewNode" @click="goToGraphReasoning(previewNode)">在关系探索中打开 →</button>
            <button v-if="previewNode" type="button" class="btn primary" @click="openProfile(previewNode)">
              360° 档案 ↗
            </button>
          </div>
        </div>

        <div v-if="previewNode" class="tree-card">
          <div class="tree-root-row">
            <Badge :kind="previewNode.entity_type_key" />
            <div>
              <strong>{{ previewNode.label }}</strong>
              <small>{{ typeLabelOf(previewNode) }} · {{ previewNode.instance_id }}</small>
            </div>
            <span class="muted-meta">
              {{ previewNeighbors.mergedList.length }} 个关联对象 · {{ previewNeighbors.totalEdges }} 条关系
            </span>
          </div>
          <div v-if="previewNeighbors.mergedList.length" class="tree-branches">
            <div v-for="item in previewNeighbors.mergedList" :key="item.key" class="tree-branch">
              <button
                type="button"
                class="tree-target"
                :disabled="item.isSelfLoop || !item.node.instance_id"
                @click="choosePreview(item.node)"
                @dblclick="openProfile(item.node)"
              >
                <span class="tree-name">
                  <Badge :kind="item.entityTypeKey" />
                  <strong>{{ item.node.label }}</strong>
                  <code v-if="item.node.instance_id">{{ item.node.instance_id }}</code>
                </span>
                <span class="tree-rels">
                  <span v-for="r in item.relations" :key="r" class="rel-chip">{{ r }}</span>
                </span>
              </button>
              <button
                v-if="!item.isSelfLoop && item.node.instance_id"
                type="button"
                class="link-action"
                @click="openProfile(item.node)"
              >
                查看档案 ↗
              </button>
            </div>
          </div>
          <div v-else class="empty-inline">当前起点暂无可见关联对象</div>
        </div>
        <div v-else class="state-card">
          <strong>暂无可探索的对象实例</strong>
        </div>
      </template>

      <!-- STAGE 1: CLEAN PALANTIR HOME HUB (Spotlight Search + Recent + Grouped Compact Type Cards) -->
      <div v-else-if="showHomeHub" class="home-hub" data-testid="explorer-home-hub">
        <div class="hub-top-row">
          <label class="spotlight-search">
            <Icon name="lens" />
            <input
              ref="hubSearchInput"
              v-model="query"
              type="search"
              aria-label="按名称、编号、类型或属性搜索对象"
              placeholder="按名称、编号、类型或属性搜索对象…"
            />
            <kbd class="kbd-hint" aria-hidden="true">⌘K</kbd>
          </label>
          <div class="hub-utilities">
            <span v-if="sample" class="sample-pill">{{ sample }}</span>
            <router-link class="quiet-link" :to="{ name: 'CognitiveObjectSets', query: context }">对象集工作台 ↗</router-link>
            <button type="button" class="btn" aria-label="刷新对象数据" @click="emit('refresh')">刷新</button>
          </div>
        </div>

        <div v-if="quickAccessNodes.length" class="recent-strip">
          <span class="recent-label">{{ recentNodes.length ? '最近查看' : '快捷直达' }}</span>
          <div class="recent-chips">
            <button
              v-for="item in quickAccessNodes"
              :key="nodeKey(item)"
              type="button"
              class="recent-chip"
              @click="openProfile(item)"
            >
              <i class="dot" :style="{ background: entityColor(item.entity_type_key) }" aria-hidden="true" />
              <span>{{ item.label }}</span>
              <code>{{ item.instance_id }}</code>
            </button>
          </div>
        </div>

        <div class="domain-groups">
          <section v-for="grp in groupedTypes" :key="grp.groupName" class="domain-section">
            <h2 class="domain-heading">{{ grp.groupName }}</h2>
            <div class="type-card-grid">
              <button
                v-for="t in grp.items"
                :key="t.name"
                type="button"
                class="compact-type-card"
                :data-entity-card="t.name"
                @click="selectEntityType(t.name)"
              >
                <Badge :kind="t.name" />
                <div class="type-card-copy">
                  <strong>{{ t.alias || t.name }}</strong>
                  <small>{{ shortTypeDesc(t) }}</small>
                </div>
                <span class="type-card-count">{{ countByType(t.name) }}</span>
              </button>
            </div>
          </section>
        </div>
      </div>

      <!-- STAGE 2: SINGLE-LINE TOKEN QUERY BAR + TYPED MULTI-COLUMN TABLE + RIGHT PREVIEW PANEL -->
      <div v-else class="list-workspace" data-testid="explorer-list-workspace">
        <!-- Object Sets Secondary Selector Strip (Only on tab === 1 对象集) -->
        <div v-if="tab === 1" class="sets-strip">
          <template v-if="personal.length">
            <span class="strip-label">我的对象集</span>
            <button
              v-for="item in personal"
              :key="item.id"
              type="button"
              class="set-pill"
              :class="{ active: item.id === activeSet?.id }"
              @click="openSet(item.id)"
            >
              {{ item.name }} · {{ resolve(item.members).length }}
            </button>
            <template v-if="activeSet">
              <button type="button" class="quiet-btn" @click="openEditActiveSet">编辑</button>
              <button type="button" class="quiet-btn danger" @click="deleteSet">删除</button>
            </template>
          </template>

          <template v-if="sets.size && !missingSet">
            <span class="strip-label">关系分组</span>
            <button
              v-for="[sName, ids] in sets"
              :key="sName"
              type="button"
              class="set-pill"
              :class="{ active: !activeSet && sName === setName }"
              @click="chooseGroup(sName)"
            >
              {{ sName }} · {{ ids.size }}
            </button>
          </template>

          <span v-if="missingSet" role="status" class="strip-warn">
            找不到该对象集。<button type="button" class="quiet-btn" @click="openSet()">查看默认分组</button>
          </span>
        </div>

        <!-- Unknown Type Guard (MoZi CE-10) -->
        <div v-if="activeTypeKey && !activeTypeDef" class="state-card" role="alert">
          <strong>未知对象类型</strong>
          <p>当前目录中不存在类型 <code>{{ activeTypeKey }}</code>。</p>
          <button type="button" class="btn primary" @click="resetToHome">返回全部对象</button>
        </div>

        <template v-else>
          <!-- Single 44px Unified Palantir Token Query & Action Bar -->
          <div class="token-bar">
            <div class="token-left">
              <!-- Pivot origin token -->
              <span v-if="pivotScope" class="token-pill pivot-token">
                <span>{{ pivotScope.originLabel }} →</span>
                <button type="button" aria-label="清除关联限定范围" @click="clearPivotScope">×</button>
              </span>

              <!-- Starting Object Type token -->
              <span v-if="activeTypeKey && activeTypeDef" class="token-pill type-token">
                <i class="dot" :style="{ background: entityColor(activeTypeKey) }" aria-hidden="true" />
                <span>{{ activeTypeDef.alias || activeTypeDef.name }} ({{ rows.length }})</span>
                <button type="button" aria-label="移除类型筛选返回首屏" @click="clearEntityType">×</button>
              </span>

              <!-- Quick Type Filter selector when in cross-type search / sets / favorites -->
              <select
                v-else-if="orderedTypes.length"
                class="inline-type-select"
                aria-label="按对象类型筛选"
                :value="localTypeFilter"
                @change="localTypeFilter = ($event.target as HTMLSelectElement).value"
              >
                <option value="">全部类型 ({{ baseRowsBeforeFacets.length }})</option>
                <option v-for="t in orderedTypes" :key="t.name" :value="t.name">
                  {{ t.alias || t.name }} ({{ countInBase(t.name) }})
                </option>
              </select>

              <!-- Active Property Filter Tokens -->
              <span v-for="[fKey, fVal] in activeFacetEntries" :key="fKey" class="token-pill facet-token">
                <span>{{ fKey }}: {{ fVal }}</span>
                <button type="button" :aria-label="`移除筛选 ${fKey}`" @click="removeFacetFilter(fKey)">×</button>
              </span>

              <!-- + 筛选 Facet Popover -->
              <div v-if="availableFacets.length" ref="facetMenuWrap" class="dropdown-anchor">
                <button
                  type="button"
                  class="add-filter-btn"
                  :aria-expanded="facetMenuOpen"
                  @click="facetMenuOpen = !facetMenuOpen"
                >
                  + 筛选
                </button>
                <div v-if="facetMenuOpen" class="popover-menu facet-popover" role="menu">
                  <div v-for="facet in availableFacets" :key="facet.propLabel" class="facet-group">
                    <div class="facet-group-title">{{ facet.propLabel }}</div>
                    <div class="facet-options">
                      <button
                        v-for="opt in facet.options"
                        :key="opt.value"
                        type="button"
                        :class="{ active: propFacets[facet.propLabel] === opt.value }"
                        @click="toggleFacetFilter(facet.propLabel, opt.value)"
                      >
                        <span>{{ opt.value }}</span>
                        <small>{{ opt.count }}</small>
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Inline keyword filter input -->
              <div class="inline-search-wrap">
                <input
                  ref="listSearchInput"
                  v-model="query"
                  type="search"
                  aria-label="输入关键词过滤"
                  placeholder="输入关键词过滤…"
                />
                <button
                  v-if="query"
                  type="button"
                  class="clear-input-btn"
                  aria-label="清空关键词"
                  @click="query = ''"
                >
                  ×
                </button>
              </div>
            </div>

            <div class="token-right">
              <!-- Palantir Pivot ("关联对象 ▾") Dropdown -->
              <div ref="pivotMenuWrap" class="dropdown-anchor">
                <button
                  type="button"
                  class="btn"
                  :disabled="!cohortPivotTargets.length"
                  :aria-expanded="pivotMenuOpen"
                  @click="pivotMenuOpen = !pivotMenuOpen"
                >
                  关联对象{{ cohortPivotTargets.length ? ` ▾` : '' }}
                </button>
                <div v-if="pivotMenuOpen && cohortPivotTargets.length" class="popover-menu pivot-popover" role="menu">
                  <div class="popover-caption">切换列表至当前 {{ rows.length }} 项关联的对象类型</div>
                  <button
                    v-for="target in cohortPivotTargets"
                    :key="target.entityTypeKey"
                    type="button"
                    role="menuitem"
                    class="pivot-option"
                    @click="applyCohortPivot(target)"
                  >
                    <i class="dot" :style="{ background: entityColor(target.entityTypeKey) }" aria-hidden="true" />
                    <span>{{ target.entityTypeLabel }}</span>
                    <code>{{ target.count }}</code>
                  </button>
                </div>
              </div>

              <button
                v-if="tab === 4 && recent.length"
                type="button"
                class="btn"
                @click="clearRecent"
              >
                清空记录
              </button>
              <button
                type="button"
                class="btn primary"
                :disabled="!rows.length"
                @click="openCreateSetFromRows"
              >
                保存对象集
              </button>
            </div>
          </div>

          <!-- 2-Pane Split: Left/Center High-Density Typed Data Table + Right Selection Preview Panel -->
          <div class="split-pane" :class="{ 'no-preview': !previewNode }">
            <!-- Left/Center Data Grid -->
            <div class="table-card">
              <div v-if="rows.length" class="grid-scroll">
                <table class="data-grid" aria-label="对象实例列表">
                  <thead>
                    <tr>
                      <th>名称</th>
                      <th>编号</th>
                      <th v-if="!effectiveSingleTypeKey">对象类型</th>
                      <th
                        v-for="col in typedColumns"
                        :key="col.id"
                        :class="{ 'num-col': col.isNumeric }"
                      >
                        {{ col.label }}
                      </th>
                      <th v-if="!typedColumns.length">核心属性</th>
                      <th class="num-col">关联</th>
                      <th>状态</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="n in rows"
                      :key="nodeKey(n)"
                      tabindex="0"
                      :data-object="nodeKey(n)"
                      :data-type="n.entity_type_key"
                      :data-instance="n.instance_id"
                      :class="{ selected: previewNode && nodeKey(previewNode) === nodeKey(n) }"
                      @click="choosePreview(n)"
                      @dblclick="openProfile(n)"
                      @keydown.enter.prevent="openProfile(n)"
                    >
                      <td class="cell-name">
                        <i class="dot" :style="{ background: entityColor(n.entity_type_key) }" aria-hidden="true" />
                        <strong>{{ n.label }}</strong>
                      </td>
                      <td class="cell-code">
                        <code>{{ n.instance_id }}</code>
                      </td>
                      <td v-if="!effectiveSingleTypeKey" class="cell-type">
                        {{ typeLabelOf(n) }}
                      </td>
                      <td
                        v-for="col in typedColumns"
                        :key="col.id"
                        :class="{ 'num-col': col.isNumeric }"
                      >
                        {{ getFormattedCellValue(n, col.id) }}
                      </td>
                      <td v-if="!typedColumns.length" class="cell-summary">
                        {{ fallbackRowSummary(n) }}
                      </td>
                      <td class="num-col">{{ neighborCountOf(n) }}</td>
                      <td>
                        <span class="status-text" :class="qualityToneClass(n.quality)">
                          <i aria-hidden="true" />{{ qualityDisplayLabel(n.quality) }}
                        </span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-else class="empty-table-state">
                <strong>{{ hasAnyActiveFilter ? '没有匹配筛选条件的对象' : emptyTabCopy }}</strong>
                <div class="state-actions">
                  <button v-if="hasAnyActiveFilter" type="button" class="btn" @click="clearAllListFilters">
                    清除筛选条件
                  </button>
                  <button v-if="activeTypeKey || tab !== 0" type="button" class="btn primary" @click="resetToHome">
                    返回全部对象首屏
                  </button>
                </div>
              </div>

              <footer class="table-footer">
                <span>共 {{ rows.length }} 条{{ truncated ? ' · 当前仅加载部分可见数据' : '' }}</span>
                <span v-if="rows.length" class="footer-hint">单击速览 · 双击行打开 360° 档案</span>
              </footer>
            </div>

            <!-- Right Compact Selection Preview Panel -->
            <aside v-if="previewNode" class="preview-panel" aria-label="选中对象速览">
              <header class="preview-head">
                <div class="preview-title-wrap">
                  <i class="dot lg" :style="{ background: entityColor(previewNode.entity_type_key) }" aria-hidden="true" />
                  <div class="preview-identity">
                    <strong ref="previewHeading" tabindex="-1">{{ previewNode.label }}</strong>
                    <code>{{ previewNode.instance_id }}</code>
                  </div>
                </div>
                <div class="preview-actions">
                  <button
                    type="button"
                    class="icon-btn"
                    :class="{ starred: stars.has(nodeKey(previewNode)) }"
                    :aria-pressed="stars.has(nodeKey(previewNode))"
                    :aria-label="stars.has(nodeKey(previewNode)) ? '取消收藏' : '收藏对象'"
                    @click="toggleNodeStar(previewNode)"
                  >
                    {{ stars.has(nodeKey(previewNode)) ? '★' : '☆' }}
                  </button>
                </div>
              </header>
              <div class="preview-steps">
                <button type="button" class="btn compact" @click="openProfile(previewNode)">查看档案</button>
                <button type="button" class="btn compact primary" @click="goToGraphReasoning(previewNode)">在关系探索中打开 →</button>
              </div>

              <div class="preview-section">
                <div class="preview-sec-title">属性</div>
                <dl class="preview-kv-list">
                  <div class="preview-kv-row">
                    <dt>对象类型</dt>
                    <dd>{{ typeLabelOf(previewNode) }}</dd>
                  </div>
                  <div class="preview-kv-row">
                    <dt>业务状态</dt>
                    <dd>
                      <span class="status-text" :class="qualityToneClass(previewNode.quality)">
                        <i aria-hidden="true" />
                        {{ qualityDisplayLabel(previewNode.quality) }}
                      </span>
                    </dd>
                  </div>
                  <div v-for="prop in previewFormattedProps.slice(0, 6)" :key="prop.rawKey" class="preview-kv-row">
                    <dt>{{ prop.label }}</dt>
                    <dd :class="{ mono: prop.isNumeric }">{{ prop.displayValue }}</dd>
                  </div>
                </dl>
              </div>

              <div class="preview-section">
                <div class="preview-sec-title">直接关联 ({{ previewNeighbors.mergedList.length }})</div>
                <div v-if="previewNeighbors.mergedList.length" class="preview-neighbors">
                  <button
                    v-for="nb in previewNeighbors.mergedList"
                    :key="nb.key"
                    type="button"
                    class="preview-nb-row"
                    :disabled="nb.isSelfLoop || !nb.node.instance_id"
                    @click="chooseOrOpenNeighbor(nb.node, nb.isSelfLoop)"
                  >
                    <div class="preview-nb-top">
                      <span class="preview-nb-name">
                        <i class="dot" :style="{ background: entityColor(nb.entityTypeKey) }" aria-hidden="true" />
                        <strong>{{ nb.node.label }}</strong>
                      </span>
                      <code v-if="nb.node.instance_id">{{ nb.node.instance_id }}</code>
                    </div>
                    <small class="preview-nb-rels">{{ nb.relations.map((r) => r.replace(/^[←→↔↻]\s*/, '')).join(' · ') }}</small>
                  </button>
                </div>
                <div v-else class="empty-inline">暂无可见关联对象</div>
              </div>
            </aside>
          </div>
        </template>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onClickOutside, useEventListener } from '@vueuse/core'
import { computed, h, nextTick, ref, toRefs, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ServiceStateEnum } from '../types'
import type {
  BusinessMapEntityContract,
  InstanceGraphNode as Node,
  InstanceTimelineEvent,
  ServiceState,
} from '../types'
import { useExplorerLibrary, type PersonalSet } from '../composables/useExplorerLibrary'
import { useExploration } from '../composables/explorationNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import ExplorerSetEditor from './ExplorerSetEditor.vue'
import ObjectView360Panel from './ObjectView360Panel.vue'
import ServiceGapState from './ServiceGapState.vue'
import {
  computeCohortPivotTargets,
  derivePropertyFacets,
  deriveTypedColumns,
  entityColor,
  formatNodeProperties,
  getFormattedCellValue,
  groupNeighborsByEntityAndType,
  nodeKey,
  qualityDisplayLabel,
  qualityToneClass,
  resolveTypeGroupLabel,
  stepCohortIndex,
  type PivotTargetSummary,
} from '../view-model/objectExplorerViewModel'

const props = defineProps<{
  libraryKey: string
  nodes: Node[]
  types: BusinessMapEntityContract[]
  sample: string
  truncated?: boolean
  serviceState: ServiceState
  serviceMessage: string
  routeMode: 'home' | 'list' | 'profile' | 'invalid'
  activeTypeKey: string
  activeInstanceId: string
  invalidReason: string
  timelineState: ServiceState
  timelineEvents: InstanceTimelineEvent[]
  timelineMessage?: string
}>()

const emit = defineEmits<{
  refresh: []
  copyRef: [node: Node]
  reloadTimeline: []
}>()

const router = useRouter()
const route = useRoute()

const context = computed(() => ({
  ...workspaceQuery(route.query),
  ...(route.query.fixture === 'object-explorer-demo' ? { fixture: 'object-explorer-demo' } : {}),
}))

const nav = [
  ['全部对象', 'list'],
  ['对象集', 'all'],
  ['直接关联', 'tree'],
  ['我的收藏', 'star'],
  ['最近查看', 'clock'],
] as const

const drawer = ref(false)
const exploration = useExploration()
const { folded, group, query, localTypeFilter, propFacets, pivotScope, selectedPreviewKey } = toRefs(exploration.filters)
const facetMenuOpen = ref(false)
const pivotMenuOpen = ref(false)
const facetMenuWrap = ref<HTMLElement>()
const pivotMenuWrap = ref<HTMLElement>()
const hubSearchInput = ref<HTMLInputElement>()
const listSearchInput = ref<HTMLInputElement>()
const previewHeading = ref<HTMLElement>()
const profileRef = ref<InstanceType<typeof ObjectView360Panel>>()

onClickOutside(facetMenuWrap, () => {
  facetMenuOpen.value = false
})
onClickOutside(pivotMenuWrap, () => {
  pivotMenuOpen.value = false
})

useEventListener(window, 'keydown', (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    if (route.name !== 'CognitiveObjectExplorer') return
    e.preventDefault()
    if (hubSearchInput.value) hubSearchInput.value.focus()
    else if (listSearchInput.value) listSearchInput.value.focus()
  }
})

function onEscape() {
  drawer.value = false
  facetMenuOpen.value = false
  pivotMenuOpen.value = false
}

const { stars, recent, personal, persistent } = useExplorerLibrary(props.libraryKey)
const editing = ref<PersonalSet | null>()
const customSetKeys = ref<string[] | null>(null)

const tab = computed(() =>
  Math.max(
    0,
    nav.findIndex(([, icon]) => icon === route.query.view),
  ),
)

const isProfileMode = computed(() => props.routeMode === 'profile')

const kinds: Record<string, string> = {
  Organization: 'org',
  NaturalPerson: 'person',
  Person: 'person',
  CreditFacility: 'money',
  FinancingItem: 'money',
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
        .map((n) => [nodeKey(n), n]),
    ),
)

const allOrderedNodes = computed(() => Array.from(index.value.values()))
const allSetCandidateItems = computed(() =>
  Array.from(index.value, ([id, n]) => ({
    id,
    label: n.label,
    type: typeLabelOf(n),
    code: n.instance_id,
  })),
)
const setEditorInitialKeys = computed(() => {
  if (customSetKeys.value) return customSetKeys.value
  if (editing.value) return resolve(editing.value.members).map(nodeKey)
  return rows.value.map(nodeKey)
})

function resolve(ids: Iterable<string>) {
  return Array.from(ids).flatMap((id) => index.value.get(id) || [])
}

function typeLabelOf(n: Node): string {
  return props.types.find((t) => t.name === n.entity_type_key)?.alias || n.entity_type || n.entity_type_key || '对象'
}

const DEFAULT_TYPE_DESCRIPTIONS: Record<string, string> = {
  Organization: '借款企业、集团母公司与核心交易对手',
  NaturalPerson: '实际控制人、法定代表人及关联自然人',
  Person: '实际控制人、法定代表人及关联自然人',
  CreditFacility: '贷款、融资租赁与表内外授信敞口',
  FinancingItem: '贷款、融资租赁与表内外授信敞口',
  CollateralAsset: '工业厂房、商铺不动产与增信质押权利',
  BusinessContract: '上下游采购合同、担保协议与主从合同',
}

function shortTypeDesc(t: BusinessMapEntityContract): string {
  const raw = (t.description || '').trim() || DEFAULT_TYPE_DESCRIPTIONS[t.name] || '已发布业务对象类型'
  return raw.length > 26 ? `${raw.slice(0, 25)}…` : raw
}

function countByType(typeName: string): number {
  let c = 0
  for (const n of index.value.values()) {
    if (n.entity_type_key === typeName) c += 1
  }
  return c
}

const groupedTypes = computed(() => {
  const groups = new Map<string, BusinessMapEntityContract[]>()
  for (const t of orderedTypes.value) {
    const g = resolveTypeGroupLabel(t)
    const list = groups.get(g) || []
    list.push(t)
    groups.set(g, list)
  }
  return Array.from(groups.entries()).map(([groupName, items]) => ({ groupName, items }))
})

const recentNodes = computed(() => resolve(recent.value).slice(0, 4))
const quickAccessNodes = computed(() =>
  recentNodes.value.length ? recentNodes.value : allOrderedNodes.value.slice(0, 3),
)

function connections(n: Node) {
  return (n.relations || []).flatMap((r) => {
    if (!r.targetType || !r.targetId) return []
    const target = index.value.get(JSON.stringify([r.targetType, r.targetId]))
    if (!target || target === n) return []
    return [{ node: target, name: r.name }]
  })
}

const sets = computed(() => {
  const groups = new Map<string, Set<string>>()
  for (const n of index.value.values()) {
    for (const { node, name } of connections(n)) {
      const ids = groups.get(name) || new Set<string>()
      groups.set(name, ids.add(nodeKey(n)).add(nodeKey(node)))
    }
  }
  return groups
})

const setName = computed(() => (sets.value.has(group.value) ? group.value : sets.value.keys().next().value || ''))
const activeSet = computed(() => (tab.value === 1 ? personal.value.find((s) => s.id === route.query.saved) : undefined))
const missingSet = computed(() => tab.value === 1 && !!route.query.saved && !activeSet.value)

const counts = computed(() => [
  index.value.size,
  sets.value.size + personal.value.length,
  '',
  resolve(stars.value).length,
  resolve(recent.value).length,
])

const activeTypeDef = computed(() => props.types.find((t) => t.name === props.activeTypeKey))
const effectiveSingleTypeKey = computed(() => props.activeTypeKey || localTypeFilter.value)
const effectiveSingleTypeDef = computed(() =>
  props.types.find((t) => t.name === effectiveSingleTypeKey.value),
)

const showHomeHub = computed(
  () =>
    tab.value === 0 &&
    !props.activeTypeKey &&
    !query.value.trim() &&
    !pivotScope.value &&
    !localTypeFilter.value &&
    Object.keys(propFacets.value).length === 0,
)

// The home search becomes an inline filter once the first character is entered.
watch(showHomeHub, async home => {
  const previous = home ? listSearchInput.value : hubSearchInput.value
  if (!previous || previous !== document.activeElement) return
  const caret = previous.selectionStart
  await nextTick()
  const input = home ? hubSearchInput.value : listSearchInput.value
  input?.focus({ preventScroll: true })
  if (caret != null) input?.setSelectionRange(caret, caret)
})

const tabScopedIds = computed(() => {
  if (missingSet.value) return []
  if (tab.value === 1) return Array.from(activeSet.value?.members ?? sets.value.get(setName.value) ?? [])
  if (tab.value === 3) return Array.from(stars.value)
  if (tab.value === 4) return Array.from(recent.value)
  return Array.from(index.value.keys())
})

const baseRowsBeforeFacets = computed(() => {
  let list = resolve(tabScopedIds.value)
  if (props.activeTypeKey) {
    list = list.filter((n) => n.entity_type_key === props.activeTypeKey)
  }
  if (pivotScope.value && (!props.activeTypeKey || pivotScope.value.targetTypeKey === props.activeTypeKey)) {
    list = list.filter((n) => pivotScope.value!.allowedKeys.has(nodeKey(n)))
  }
  return list
})

function countInBase(typeName: string): number {
  return baseRowsBeforeFacets.value.filter((n) => n.entity_type_key === typeName).length
}

const typedColumns = computed(() => {
  if (!effectiveSingleTypeKey.value) return []
  const sampleRows = baseRowsBeforeFacets.value.filter(
    (n) => n.entity_type_key === effectiveSingleTypeKey.value,
  )
  return deriveTypedColumns(effectiveSingleTypeDef.value, sampleRows, 3)
})

const availableFacets = computed(() => {
  const statusCounts = new Map<string, number>()
  const targetRows = localTypeFilter.value
    ? baseRowsBeforeFacets.value.filter((n) => n.entity_type_key === localTypeFilter.value)
    : baseRowsBeforeFacets.value
  for (const n of targetRows) {
    const st = qualityDisplayLabel(n.quality)
    statusCounts.set(st, (statusCounts.get(st) || 0) + 1)
  }
  const statusFacet =
    statusCounts.size >= 1
      ? [
          {
            propLabel: '状态',
            options: Array.from(statusCounts.entries()).map(([value, count]) => ({ value, count })),
          },
        ]
      : []
  const propGroups = effectiveSingleTypeKey.value
    ? derivePropertyFacets(targetRows, typedColumns.value)
    : []
  return [...statusFacet, ...propGroups]
})

const activeFacetEntries = computed(() => Object.entries(propFacets.value))

const rows = computed(() => {
  const q = query.value.trim().toLowerCase()
  return baseRowsBeforeFacets.value.filter((n) => {
    if (!props.activeTypeKey && localTypeFilter.value && n.entity_type_key !== localTypeFilter.value) {
      return false
    }
    for (const [fLabel, fVal] of activeFacetEntries.value) {
      if (fLabel === '状态') {
        if (qualityDisplayLabel(n.quality) !== fVal) return false
      } else if (getFormattedCellValue(n, fLabel) !== fVal) {
        return false
      }
    }
    if (!q) return true
    const formatted = formatNodeProperties(n)
    const haystack = [
      n.label,
      n.instance_id,
      n.entity_type_key,
      typeLabelOf(n),
      ...formatted.flatMap((p) => [p.label, p.displayValue, p.rawValue]),
    ]
    return haystack.some((v) => String(v || '').toLowerCase().includes(q))
  })
})

const hasAnyActiveFilter = computed(
  () =>
    Boolean(query.value.trim()) ||
    Boolean(localTypeFilter.value) ||
    activeFacetEntries.value.length > 0 ||
    Boolean(pivotScope.value),
)

const emptyTabCopy = computed(() => {
  if (tab.value === 1) return missingSet.value ? '请选择其他对象集' : '当前对象集暂无可见成员'
  if (tab.value === 3) return '点击对象星标即可加入收藏'
  if (tab.value === 4) return '查看过的对象会自动记录在这里'
  return '当前范围内暂无可见对象实例'
})

const cohortPivotTargets = computed(() => computeCohortPivotTargets(rows.value, index.value, props.types))

const previewNode = computed(() => {
  if (tab.value === 2) {
    return index.value.get(selectedPreviewKey.value) || allOrderedNodes.value[0]
  }
  if (!rows.value.length) return undefined
  return rows.value.find((n) => nodeKey(n) === selectedPreviewKey.value) || rows.value[0]
})

const previewFormattedProps = computed(() => formatNodeProperties(previewNode.value))
const previewNeighbors = computed(() =>
  groupNeighborsByEntityAndType(previewNode.value, index.value, props.types),
)

// Stage 3 Profile Computed Context
const profileInstance = computed(() => {
  if (!isProfileMode.value) return undefined
  return index.value.get(JSON.stringify([props.activeTypeKey, props.activeInstanceId]))
})
function graphQuery(node?: Node) {
  return node?.instance_id && node.entity_type_key ? { focus: node.instance_id, focusType: node.entity_type_key } : {}
}

watchEffect(() => {
  if (route.name !== 'CognitiveObjectExplorer') return
  const preview = previewNode.value
  // The first row is previewed automatically. Only carry it if the user picked it.
  const chosen = !showHomeHub.value && preview && (tab.value === 2 || nodeKey(preview) === selectedPreviewKey.value)
  exploration.graphQuery = graphQuery(isProfileMode.value ? profileInstance.value : chosen ? preview : undefined)
})

const profileTypeDef = computed(() => props.types.find((t) => t.name === props.activeTypeKey))
const profileTypeLabel = computed(
  () => profileTypeDef.value?.alias || profileInstance.value?.entity_type || props.activeTypeKey,
)
const profileCohort = computed(() => {
  const sameTypeInRows = rows.value.filter((n) => n.entity_type_key === props.activeTypeKey)
  if (sameTypeInRows.some((n) => n.instance_id === props.activeInstanceId)) {
    return sameTypeInRows
  }
  return allOrderedNodes.value.filter((n) => n.entity_type_key === props.activeTypeKey)
})
const profileBackLabel = computed(() => `${profileTypeLabel.value} (${profileCohort.value.length || 1})`)

watch(
  [() => props.activeTypeKey, isProfileMode],
  ([newType, profile], [oldType, wasProfile]) => {
    if (!profile && !wasProfile && newType !== oldType) {
      propFacets.value = {}
      localTypeFilter.value = ''
      facetMenuOpen.value = false
      pivotMenuOpen.value = false
      if (pivotScope.value && pivotScope.value.targetTypeKey !== newType) {
        pivotScope.value = null
      }
    }
  },
)

function neighborCountOf(n: Node): number {
  return groupNeighborsByEntityAndType(n, index.value, props.types).mergedList.length
}

function fallbackRowSummary(n: Node): string {
  const items = formatNodeProperties(n).slice(0, 2)
  if (!items.length) return '—'
  return items.map((p) => `${p.label} ${p.displayValue}`).join(' · ')
}

function recordRecent(n: Node) {
  const id = nodeKey(n)
  recent.value = [id, ...recent.value.filter((k) => k !== id)].slice(0, 50)
}

function choosePreview(n: Node) {
  selectedPreviewKey.value = nodeKey(n)
  recordRecent(n)
}

function chooseOrOpenNeighbor(n: Node, isSelf?: boolean) {
  if (isSelf || !n.instance_id || !n.entity_type_key) return
  const inCurrentRows = rows.value.some((r) => nodeKey(r) === nodeKey(n))
  if (inCurrentRows) {
    choosePreview(n)
  } else {
    openProfile(n)
  }
}

function selectEntityType(typeName: string) {
  query.value = ''
  propFacets.value = {}
  pivotScope.value = null
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: typeName },
  })
}

function clearEntityType() {
  query.value = ''
  propFacets.value = {}
  pivotScope.value = null
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value },
  })
}

function resetToHome() {
  query.value = ''
  localTypeFilter.value = ''
  propFacets.value = {}
  pivotScope.value = null
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value },
  })
}

function clearPivotScope() {
  pivotScope.value = null
}

function clearAllListFilters() {
  query.value = ''
  localTypeFilter.value = ''
  propFacets.value = {}
  pivotScope.value = null
}

function toggleFacetFilter(propLabel: string, value: string) {
  const next = { ...propFacets.value }
  if (next[propLabel] === value) delete next[propLabel]
  else next[propLabel] = value
  propFacets.value = next
  facetMenuOpen.value = false
}

function removeFacetFilter(propLabel: string) {
  const next = { ...propFacets.value }
  delete next[propLabel]
  propFacets.value = next
}

function applyCohortPivot(target: PivotTargetSummary) {
  const sourceName = activeTypeDef.value?.alias || activeTypeDef.value?.name || nav[tab.value]?.[0] || '筛选结果'
  pivotScope.value = {
    originLabel: `${sourceName} (${rows.value.length})`,
    targetTypeKey: target.entityTypeKey,
    allowedKeys: new Set(target.targetKeys),
  }
  pivotMenuOpen.value = false
  query.value = ''
  propFacets.value = {}
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: target.entityTypeKey },
  })
}

function onPivotFrom360(targetTypeKey: string, targetKeys: string[]) {
  const originName = profileInstance.value?.label || profileTypeLabel.value
  pivotScope.value = {
    originLabel: originName,
    targetTypeKey,
    allowedKeys: new Set(targetKeys),
  }
  query.value = ''
  propFacets.value = {}
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: targetTypeKey },
  })
}

function openProfile(n: Node, fromHop = false) {
  if (!n.instance_id || !n.entity_type_key) return
  recordRecent(n)
  selectedPreviewKey.value = nodeKey(n)
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: {
      ...context.value,
      ...(route.query.view ? { view: String(route.query.view) } : {}),
      ...(route.query.saved ? { saved: String(route.query.saved) } : {}),
      type: n.entity_type_key,
      instance: n.instance_id,
    },
    state: { oxFromList: !fromHop, oxHop: fromHop },
  })
}

function returnFromProfile() {
  if (history.state?.oxHop || history.state?.oxFromList) {
    router.back()
    return
  }
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, ...(exploration.listQuery ?? { type: props.activeTypeKey }) },
  })
}

function stepProfileCohort(delta: -1 | 1) {
  const list = profileCohort.value
  if (list.length <= 1 || !profileInstance.value) return
  const curIdx = list.findIndex((item) => item.instance_id === profileInstance.value!.instance_id)
  const nextIdx = stepCohortIndex(curIdx, list.length, delta)
  const target = list[nextIdx]
  if (!target?.instance_id || !target.entity_type_key) return
  recordRecent(target)
  void router.replace({
    name: 'CognitiveObjectExplorer',
    query: {
      ...context.value,
      type: target.entity_type_key,
      instance: target.instance_id,
    },
  })
}

function toggleNodeStar(n: Node) {
  const id = nodeKey(n)
  if (stars.value.has(id)) stars.value.delete(id)
  else stars.value.add(id)
}

function switchTab(i: number) {
  drawer.value = false
  query.value = ''
  localTypeFilter.value = ''
  propFacets.value = {}
  pivotScope.value = null
  if (i === 1) {
    openSet(personal.value[0]?.id)
    return
  }
  const viewParam = i === 0 ? undefined : nav[i]?.[1]
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, ...(viewParam ? { view: viewParam } : {}) },
  })
}

function changeTreeRoot(e: Event) {
  const val = (e.target as HTMLSelectElement).value
  const n = index.value.get(val)
  if (n) choosePreview(n)
}

function openSet(id?: string) {
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, view: 'all', ...(id ? { saved: id } : {}) },
  })
}

function chooseGroup(name: string) {
  group.value = name
  openSet()
}

function openCreateSetFromRows() {
  customSetKeys.value = null
  editing.value = null
}

function openEditActiveSet() {
  if (!activeSet.value) return
  customSetKeys.value = null
  editing.value = activeSet.value
}

function openSetEditorWithKeys(keys: string[]) {
  customSetKeys.value = keys
  editing.value = null
}

function closeSetEditor() {
  editing.value = undefined
  customSetKeys.value = null
}

function saveSet(item: PersonalSet) {
  personal.value = [item, ...personal.value.filter((s) => s.id !== item.id)]
  closeSetEditor()
  openSet(item.id)
}

function deleteSet() {
  const item = activeSet.value
  if (!item || !window.confirm(`删除对象集「${item.name}」？不会删除业务对象。`)) return
  personal.value = personal.value.filter((s) => s.id !== item.id)
  openSet(personal.value[0]?.id)
}

function clearRecent() {
  if (window.confirm('清空最近查看记录？')) {
    recent.value = []
  }
}

function goToGraphReasoning(focusNode?: Node) {
  void router.push({
    name: 'CognitiveGraphReasoning',
    query: {
      ...workspaceQuery(route.query),
      ...graphQuery(focusNode),
    },
  })
}

const paths: Record<string, string> = {
  panel: 'M3 4h18v16H3zM9 4v16m7-11-3 3 3 3',
  star: 'M12 2l3.1 6.4 7 .9-5 5 1.1 7L12 18l-6.2 3.3 1.1-7-5-5 7-.9z',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l4 2',
  lens: 'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0M15 15l6 6',
  org: 'M2 21h20M4 21V4h11v17M15 9h5v12M8 8h3M8 12h3M8 16h3',
  person: 'M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2a8 6 0 0 1 16 0v2Z',
  asset: 'M3 21V6l6 4V6l6 4V3h5l1 18ZM7 15h1m3 0h1m3 0h1',
  money: 'M2 5h20v14H2ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M5 12h.2M19 12h-.2',
  doc: 'M5 2h10l4 4v16H5ZM14 2v6h5M9 12h6M9 16h5',
  tree: 'M3 3h6v6H3zM15 5h6v5h-6zM15 15h6v5h-6zM6 9v8.5h9M6 12h5V7.5h4',
  list: 'M4 6h1m4 0h15M4 12h1m4 0h15M4 18h1m4 0h15',
  all: 'M12 3l10 5-10 5L2 8zM2 12l10 5 10-5M2 16l10 5 10-5',
}

function Icon({ name }: { name: string }) {
  return h(
    'svg',
    {
      viewBox: '0 0 24 24',
      fill: 'none',
      stroke: 'currentColor',
      'stroke-width': 1.8,
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'aria-hidden': true,
    },
    [h('path', { d: paths[name] || paths.all })],
  )
}

function Badge({ kind }: { kind?: string }) {
  return h(
    'span',
    {
      class: 'entity-ico',
      style: { '--hue': entityColor(kind) },
    },
    [h(Icon, { name: kinds[kind || ''] || 'all' })],
  )
}

defineExpose({
  focusProfileTitle: () => profileRef.value?.focusTitle(),
})
</script>

<style scoped>
.layout {
  --paper: #ffffff;
  --canvas: #f5f7fa;
  --soft: #f8fafc;
  --ink: #172235;
  --body: #344156;
  --sub: #5b687b;
  --line: #dfe4eb;
  --blue: #2156c2;
  --wash: #eef3ff;
  --good: #147154;
  --warn: #945406;
  --danger: #b52e37;
  --mono: 'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace;

  min-height: var(--app-content-height);
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  background: var(--canvas);
  color: var(--ink);
  font: 13px/1.5 'Noto Sans SC', -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}

html[data-theme='dark'] .layout {
  --paper: #151d2e;
  --canvas: #0d131f;
  --soft: #1b2538;
  --ink: #e8eef9;
  --body: #c3cfe2;
  --sub: #8a99b2;
  --line: #273449;
  --blue: #4f86f7;
  --wash: rgba(79, 134, 247, 0.16);
  --good: #34d399;
  --warn: #fbbf24;
  --danger: #f87171;
}

.layout * {
  box-sizing: border-box;
}

.layout.folded {
  grid-template-columns: 56px minmax(0, 1fr);
}

/* Left Persistent Sidebar */
.object-nav {
  position: sticky;
  top: var(--app-header-height);
  height: var(--app-content-height);
  display: flex;
  flex-direction: column;
  padding: 12px 8px;
  background: var(--paper);
  border-right: 1px solid var(--line);
}

.object-nav hr {
  width: 100%;
  border: 0;
  border-top: 1px solid var(--line);
  margin: 8px 0;
}

.object-nav button {
  width: 100%;
  height: 36px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 10px;
  margin: 1px 0;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--body);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
  text-align: left;
}

.object-nav button:hover {
  background: var(--soft);
  color: var(--ink);
}

.object-nav button.active {
  background: var(--wash);
  color: var(--blue);
  font-weight: 600;
}

.object-nav button :deep(svg) {
  width: 16px;
  height: 16px;
  flex: none;
}

.nav-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.count {
  margin-left: auto;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--sub);
}

.object-nav button.active .count {
  color: var(--blue);
}

.fold {
  margin-top: auto;
  border-top: 1px solid var(--line);
  border-radius: 0;
  padding-top: 8px;
  color: var(--sub);
}

.layout.folded .nav-text,
.layout.folded .count {
  display: none;
}

.layout.folded .object-nav button {
  justify-content: center;
  padding: 0;
}

.scrim,
.mobile-strip {
  display: none;
}

/* Main Workspace */
.workspace {
  min-width: 0;
  display: flex;
  flex-direction: column;
  padding: 14px 18px 24px;
  background: var(--canvas);
}

/* Shared Buttons & Dots */
.btn {
  height: 30px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 11px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
  color: var(--body);
  font: inherit;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
}

.btn:hover:not(:disabled) {
  border-color: var(--blue);
  color: var(--ink);
  background: var(--soft);
}

.btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.btn.primary {
  background: var(--blue);
  border-color: var(--blue);
  color: #ffffff;
}

.btn.primary:hover:not(:disabled) {
  background: var(--blue);
  border-color: var(--blue);
  filter: brightness(1.06);
  color: #ffffff;
}

.btn.compact {
  height: 26px;
  padding: 0 8px;
  font-size: 11px;
}

.dot {
  width: 7px;
  height: 7px;
  flex: none;
  border-radius: 50%;
  display: inline-block;
}

.dot.lg {
  width: 9px;
  height: 9px;
}

:deep(.entity-ico) {
  width: 34px;
  height: 34px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: 6px;
  color: var(--hue, var(--blue));
  background: color-mix(in srgb, var(--hue, var(--blue)) 12%, var(--paper));
  border: 1px solid color-mix(in srgb, var(--hue, var(--blue)) 24%, var(--line));
}

:deep(.entity-ico svg) {
  width: 17px;
  height: 17px;
}

/* STAGE 1: CLEAN HOME HUB */
.home-hub {
  width: 100%;
  box-sizing: border-box;
  flex: 1;
  align-content: start;
  padding: 8px 10px;
  display: grid;
  gap: 16px;
}

.hub-top-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.spotlight-search {
  flex: 1;
  min-width: min(280px, 100%);
  height: 42px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
  color: var(--sub);
}

.spotlight-search:focus-within {
  border-color: var(--blue);
}

.spotlight-search :deep(svg) {
  width: 16px;
  height: 16px;
  flex: none;
}

.spotlight-search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ink);
  font: inherit;
  font-size: 13px;
}

.spotlight-search input::placeholder {
  color: var(--sub);
}

.kbd-hint {
  padding: 2px 6px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--soft);
  color: var(--sub);
  font-family: var(--mono);
  font-size: 11px;
}

.hub-utilities {
  display: flex;
  align-items: center;
  gap: 12px;
}

.quiet-link {
  color: var(--sub);
  font-size: 12px;
  text-decoration: none;
  white-space: nowrap;
}

.quiet-link:hover {
  color: var(--blue);
}

.sample-pill {
  padding: 2px 7px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--soft);
  color: var(--sub);
  font-size: 11px;
}

.recent-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
}

.recent-label {
  color: var(--sub);
  font-size: 12px;
}

.recent-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.recent-chip {
  height: 28px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0 10px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
  color: var(--ink);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.recent-chip:hover {
  border-color: var(--blue);
  color: var(--blue);
}

.recent-chip code {
  color: var(--sub);
  font-family: var(--mono);
  font-size: 11px;
}

.domain-groups {
  display: grid;
  gap: 20px;
  margin-top: 4px;
}

.domain-section {
  display: grid;
  gap: 10px;
}

.domain-heading {
  margin: 0;
  color: var(--sub);
  font-size: 12px;
  font-weight: 600;
}

.type-card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: 12px;
}

.compact-type-card {
  min-height: 68px;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--paper);
  color: var(--ink);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.compact-type-card:hover {
  border-color: var(--blue);
  background: var(--soft);
}

.type-card-copy {
  min-width: 0;
  display: grid;
  gap: 2px;
}

.type-card-copy strong {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.type-card-copy small {
  color: var(--sub);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.type-card-count {
  font-family: var(--mono);
  font-size: 14px;
  font-weight: 600;
  color: var(--body);
  padding-left: 8px;
}

/* STAGE 2: SINGLE-ROW TOKEN QUERY BAR + TABLE + PREVIEW */
.list-workspace {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sets-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
}

.strip-label {
  color: var(--sub);
  font-size: 11px;
  font-weight: 600;
  margin-right: 4px;
}

.set-pill {
  height: 26px;
  padding: 0 9px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--soft);
  color: var(--body);
  font-size: 12px;
  cursor: pointer;
}

.set-pill.active {
  border-color: var(--blue);
  background: var(--wash);
  color: var(--blue);
  font-weight: 600;
}

.quiet-btn {
  padding: 2px 6px;
  border: 0;
  background: transparent;
  color: var(--blue);
  font-size: 12px;
  cursor: pointer;
}

.quiet-btn.danger {
  color: var(--danger);
}

.strip-warn {
  color: var(--warn);
  font-size: 12px;
}

.token-bar {
  min-height: 44px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  padding: 6px 10px;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
}

.token-left {
  flex: 1;
  min-width: 260px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.token-right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.token-pill {
  height: 26px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}

.token-pill button {
  padding: 0 2px;
  border: 0;
  background: transparent;
  color: inherit;
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
  opacity: 0.75;
}

.token-pill button:hover {
  opacity: 1;
}

.type-token {
  background: var(--wash);
  border: 1px solid color-mix(in srgb, var(--blue) 28%, var(--line));
  color: var(--blue);
  font-weight: 600;
}

.pivot-token {
  background: var(--soft);
  border: 1px dashed var(--blue);
  color: var(--body);
}

.facet-token {
  background: var(--soft);
  border: 1px solid var(--line);
  color: var(--ink);
}

.inline-type-select,
.inline-select-label select {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--soft);
  color: var(--ink);
  font: inherit;
  font-size: 12px;
}

.inline-select-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--sub);
  font-size: 12px;
}

.add-filter-btn {
  height: 26px;
  padding: 0 8px;
  border: 1px dashed var(--line);
  border-radius: 4px;
  background: transparent;
  color: var(--sub);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.add-filter-btn:hover {
  border-color: var(--blue);
  color: var(--blue);
}

.inline-search-wrap {
  flex: 1;
  min-width: 150px;
  display: flex;
  align-items: center;
}

.inline-search-wrap input {
  width: 100%;
  height: 28px;
  padding: 0 6px;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ink);
  font: inherit;
  font-size: 12px;
}

.inline-search-wrap input::placeholder {
  color: var(--sub);
}

.clear-input-btn {
  border: 0;
  background: transparent;
  color: var(--sub);
  font-size: 14px;
  cursor: pointer;
}

.dropdown-anchor {
  position: relative;
}

.popover-menu {
  position: absolute;
  top: calc(100% + 5px);
  z-index: 40;
  min-width: 230px;
  padding: 8px;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
  display: grid;
  gap: 8px;
}

.facet-popover {
  left: 0;
  min-width: 260px;
}

.pivot-popover {
  right: 0;
  min-width: 220px;
}

.popover-caption,
.facet-group-title {
  color: var(--sub);
  font-size: 11px;
  font-weight: 600;
}

.facet-group {
  display: grid;
  gap: 5px;
}

.facet-options {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.facet-options button {
  height: 25px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 8px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--soft);
  color: var(--body);
  font-size: 11px;
  cursor: pointer;
}

.facet-options button.active {
  border-color: var(--blue);
  background: var(--wash);
  color: var(--blue);
  font-weight: 600;
}

.facet-options small {
  color: var(--sub);
  font-family: var(--mono);
}

.pivot-option {
  height: 32px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--ink);
  font-size: 12px;
  cursor: pointer;
  text-align: left;
}

.pivot-option:hover {
  background: var(--soft);
}

.pivot-option code {
  margin-left: auto;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--sub);
}

/* Split Data Table + Preview Panel */
.split-pane {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 330px;
  gap: 12px;
  align-items: stretch;
}

.split-pane.no-preview {
  grid-template-columns: minmax(0, 1fr);
}

.table-card,
.preview-panel,
.tree-card,
.state-card {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 6px;
}

.table-card {
  min-width: 0;
  display: flex;
  flex-direction: column;
  min-height: 520px;
  overflow: hidden;
}

.grid-scroll {
  flex: 1;
  overflow-x: auto;
}

.data-grid {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.data-grid th {
  height: 36px;
  padding: 0 12px;
  border-bottom: 1px solid var(--line);
  background: var(--soft);
  color: var(--sub);
  font-weight: 600;
  text-align: left;
  white-space: nowrap;
}

.data-grid td {
  height: 42px;
  padding: 6px 12px;
  border-bottom: 1px solid var(--line);
  color: var(--body);
  vertical-align: middle;
}

.data-grid tbody tr {
  cursor: pointer;
}

.data-grid tbody tr:hover {
  background: var(--soft);
}

.data-grid tbody tr.selected {
  background: var(--wash);
  box-shadow: inset 3px 0 0 var(--blue);
}

.data-grid tbody tr:focus-visible {
  outline: 2px solid var(--blue);
  outline-offset: -2px;
}

.cell-name {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ink);
  white-space: nowrap;
}

.cell-name strong {
  font-weight: 600;
}

.cell-code code {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--sub);
}

.cell-type {
  white-space: nowrap;
}

.cell-summary {
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.num-col {
  text-align: right !important;
  font-family: var(--mono);
  white-space: nowrap;
}

.status-text {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  white-space: nowrap;
  color: var(--body);
}

.status-text i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.status-text.good {
  color: var(--good);
}

.status-text.warn {
  color: var(--warn);
}

.table-footer {
  height: 32px;
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 12px;
  border-top: 1px solid var(--line);
  background: var(--soft);
  color: var(--sub);
  font-size: 11px;
}

.footer-hint {
  color: var(--sub);
}

/* Right Selection Preview Panel */
.preview-panel {
  position: sticky;
  top: calc(var(--app-header-height) + 12px);
  display: grid;
  overflow: hidden;
}

.preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--line);
}

.preview-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.preview-identity {
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 6px;
}

.preview-identity strong {
  font-size: 14px;
  font-weight: 650;
  color: var(--ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-identity strong:focus {
  outline: none;
}

.preview-identity code {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--sub);
}

.preview-steps {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 14px 0;
}

.preview-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
}

.icon-btn {
  width: 26px;
  height: 26px;
  display: grid;
  place-items: center;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
  color: var(--sub);
  font-size: 13px;
  cursor: pointer;
}

.icon-btn:hover {
  border-color: var(--blue);
  color: var(--blue);
}

.icon-btn.starred {
  color: var(--warn);
  border-color: var(--warn);
}

.preview-section {
  padding: 10px 14px;
  border-bottom: 1px solid var(--line);
}

.preview-section:last-child {
  border-bottom: 0;
}

.preview-sec-title {
  margin-bottom: 6px;
  color: var(--sub);
  font-size: 11px;
  font-weight: 600;
}

.preview-kv-list {
  margin: 0;
  display: grid;
}

.preview-kv-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 0;
  border-bottom: 1px solid var(--line);
  font-size: 12px;
}

.preview-kv-row:last-child {
  border-bottom: 0;
}

.preview-kv-row dt {
  color: var(--sub);
  flex-shrink: 0;
}

.preview-kv-row dd {
  margin: 0;
  color: var(--ink);
  font-weight: 500;
  text-align: right;
  overflow-wrap: anywhere;
}

.preview-kv-row dd.mono {
  font-family: var(--mono);
}

.preview-neighbors {
  display: grid;
  max-height: 260px;
  overflow-y: auto;
}

.preview-nb-row {
  display: grid;
  gap: 2px;
  padding: 8px 4px;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: transparent;
  color: var(--ink);
  text-align: left;
  cursor: pointer;
}

.preview-nb-row:last-child {
  border-bottom: 0;
}

.preview-nb-row:hover:not(:disabled) {
  background: var(--soft);
}

.preview-nb-row:disabled {
  cursor: default;
}

.preview-nb-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.preview-nb-name {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.preview-nb-name strong {
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-nb-top code {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--sub);
}

.preview-nb-rels {
  padding-left: 14px;
  color: var(--sub);
  font-size: 11px;
}

/* Tab 2 Tree & Generic State Cards */
.tree-card {
  padding: 14px;
  display: grid;
  gap: 12px;
}

.tree-root-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--line);
}

.tree-root-row small,
.muted-meta {
  display: block;
  color: var(--sub);
  font-size: 12px;
}

.muted-meta {
  margin-left: auto;
}

.tree-branches {
  display: grid;
  gap: 6px;
}

.tree-branch {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: var(--soft);
}

.tree-target {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border: 0;
  background: transparent;
  color: var(--ink);
  cursor: pointer;
}

.tree-name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.tree-name code {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--sub);
}

.tree-rels {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.rel-chip {
  padding: 2px 6px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--paper);
  color: var(--body);
  font-size: 11px;
}

.link-action {
  border: 0;
  background: transparent;
  color: var(--blue);
  font-size: 12px;
  white-space: nowrap;
  cursor: pointer;
}

.empty-table-state,
.state-card {
  min-height: 220px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 10px;
  padding: 28px;
  text-align: center;
}

.state-card p {
  margin: 0;
  color: var(--sub);
  font-size: 12px;
}

.state-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.empty-inline {
  padding: 14px 4px;
  color: var(--sub);
  font-size: 12px;
  text-align: center;
}

@media (max-width: 1080px) {
  .split-pane {
    grid-template-columns: minmax(0, 1fr);
  }
  .preview-panel {
    position: static;
  }
}

@media (max-width: 780px) {
  .layout,
  .layout.folded {
    grid-template-columns: minmax(0, 1fr);
  }
  .object-nav {
    position: fixed;
    left: 0;
    top: var(--app-header-height);
    bottom: 0;
    z-index: 50;
    width: 220px;
    height: auto;
    transform: translateX(-102%);
    transition: transform 0.16s ease;
  }
  .layout.open .object-nav {
    transform: none;
  }
  .layout.open .scrim {
    display: block;
    position: fixed;
    inset: var(--app-header-height) 0 0;
    z-index: 45;
    border: 0;
    background: rgba(15, 23, 42, 0.35);
  }
  .mobile-strip {
    display: flex;
    margin-bottom: 10px;
  }
  .mobile-btn {
    height: 32px;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 0 10px;
    border: 1px solid var(--line);
    border-radius: 5px;
    background: var(--paper);
    color: var(--ink);
    font-size: 12px;
  }
  .mobile-btn :deep(svg) {
    width: 15px;
    height: 15px;
  }
}
</style>
