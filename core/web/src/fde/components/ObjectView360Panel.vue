<template>
  <div class="ov-root" data-testid="object-view-360">
    <!-- Palantir Object View Header & Dynamic Tabs Card -->
    <header class="ov-header-card">
      <div class="ov-context-bar">
        <div class="ov-breadcrumbs">
          <button type="button" class="ov-back-btn" @click="emit('back')">
            ← {{ backLabel }}
          </button>
          <span class="ov-sep" aria-hidden="true">/</span>
          <strong class="ov-crumb-current">{{ instance.label }}</strong>
        </div>

        <div class="ov-context-tools">
          <div class="ov-stepper" role="group" aria-label="队列实例切换">
            <button
              type="button"
              aria-label="上一个对象"
              :disabled="siblings.length <= 1"
              @click="emit('step', -1)"
            >
              ◀
            </button>
            <span>{{ cohortPositionText }}</span>
            <button
              type="button"
              aria-label="下一个对象"
              :disabled="siblings.length <= 1"
              @click="emit('step', 1)"
            >
              ▶
            </button>
          </div>
          <button
            type="button"
            class="ov-tool-btn"
            :class="{ starred }"
            :aria-pressed="starred"
            :aria-label="starred ? '取消收藏' : '收藏对象'"
            @click="emit('toggleStar')"
          >
            {{ starred ? '★ 已收藏' : '☆ 收藏' }}
          </button>
          <button type="button" class="ov-tool-btn" @click="emit('copyRef')">复制引用</button>
        </div>
      </div>

      <div class="ov-identity-row">
        <div class="ov-identity-main">
          <span class="ov-entity-badge" :style="{ '--tone': entityColor(instance.entity_type_key) }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path :d="entityIconPath" />
            </svg>
          </span>
          <div class="ov-title-stack">
            <div class="ov-title-line">
              <h1 ref="titleHeading" tabindex="-1">{{ instance.label }}</h1>
              <code class="ov-id-chip">{{ instance.instance_id }}</code>
              <span class="ov-status-pill" :class="qualityTone">
                <i aria-hidden="true" />
                {{ qualityLabel }}{{ instance.health != null ? ` · ${instance.health}%` : '' }}
              </span>
            </div>
            <p class="ov-subtitle-line">
              <span>{{ typeLabel }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ groupLabel }}</span>
              <template v-if="identityCodeText">
                <span aria-hidden="true">·</span>
                <code class="ov-inline-code">{{ identityCodeText }}</code>
              </template>
            </p>
          </div>
        </div>

        <div class="ov-actions-bar">
          <button type="button" class="ov-btn" @click="emit('openGraph')">在关联分析中打开 ↗</button>
          <button type="button" class="ov-btn" @click="emit('openScene')">场景办案台 ↗</button>
          <div ref="actionMenuWrap" class="ov-action-dropdown">
            <button
              type="button"
              class="ov-btn primary"
              :aria-expanded="actionsOpen"
              @click="actionsOpen = !actionsOpen"
            >
              业务动作 ▾
            </button>
            <div v-if="actionsOpen" class="ov-dropdown-menu" role="menu">
              <button type="button" role="menuitem" @click="runMenuAction('graph')">
                <span>在关联分析中展开多跳拓扑</span>
                <small>送入画布执行穿透或互保检测</small>
              </button>
              <button type="button" role="menuitem" @click="runMenuAction('saveSet')">
                <span>保存本对象及 1 跳关联为对象集</span>
                <small>共 {{ 1 + nonSelfNeighbors.length }} 个关联实例</small>
              </button>
              <button type="button" role="menuitem" @click="runMenuAction('scene')">
                <span>前往场景办案台执行受控动作</span>
                <small>运行确定性三态体检与 L3 提案</small>
              </button>
              <button type="button" role="menuitem" @click="runMenuAction('copy')">
                <span>复制标准对象引用 URI</span>
                <small>object://{{ instance.entity_type_key }}/{{ instance.instance_id }}</small>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Palantir Dynamic Object View Tabs -->
      <nav class="ov-tabs" aria-label="对象 360 视图页签">
        <button
          type="button"
          :class="{ active: activeTab === 'overview' }"
          @click="activeTab = 'overview'"
        >
          360° 全景
        </button>
        <button
          type="button"
          :class="{ active: activeTab === 'properties' }"
          @click="activeTab = 'properties'"
        >
          属性 <small>{{ formattedProps.length }}</small>
        </button>
        <button
          v-for="grp in topLinkedTabs"
          :key="grp.entityTypeKey"
          type="button"
          :class="{ active: activeTab === `linked:${grp.entityTypeKey}` }"
          @click="activeTab = `linked:${grp.entityTypeKey}`"
        >
          {{ grp.entityTypeLabel }} <small>{{ grp.count }}</small>
        </button>
        <button
          type="button"
          :class="{ active: activeTab === 'evidence' }"
          @click="activeTab = 'evidence'"
        >
          证据原件 <small>{{ evidenceCards.length }}</small>
        </button>
        <button
          type="button"
          :class="{ active: activeTab === 'history' }"
          @click="openHistoryTab"
        >
          时序历史 <small v-if="timelineEvents.length">{{ timelineEvents.length }}</small>
        </button>
      </nav>
    </header>

    <!-- TAB 1: PALANTIR 360° BENTO MULTI-WIDGET OVERVIEW -->
    <div v-if="activeTab === 'overview'" class="ov-bento">
      <!-- Row 1: 4 Spotlight KPI & Micro-Chart Cards -->
      <section class="ov-kpi-strip" aria-label="核心指标与风险概览">
        <article v-for="card in spotlightCards" :key="card.id" class="ov-kpi-card">
          <div class="ov-kpi-top">
            <span class="ov-kpi-title">{{ card.title }}</span>
            <span v-if="card.badge" class="ov-chip" :class="card.badgeTone || 'neutral'">
              {{ card.badge }}
            </span>
          </div>
          <strong class="ov-kpi-val">{{ card.value }}</strong>

          <div v-if="card.kind === 'coverage'" class="ov-bar-track" aria-hidden="true">
            <span
              class="ov-bar-fill"
              :class="card.badgeTone === 'warn' ? 'warn' : 'good'"
              :style="{ width: `${card.ratioPct || 0}%` }"
            />
          </div>
          <div v-else-if="card.kind === 'segments' && card.segments?.length" class="ov-seg-bar" aria-hidden="true">
            <span
              v-for="seg in card.segments"
              :key="seg.label"
              :style="{ width: `${seg.pct}%`, background: seg.color }"
              :title="seg.label"
            />
          </div>
          <div v-else-if="card.kind === 'metric'" class="ov-spark-line" aria-hidden="true">
            <svg viewBox="0 0 120 20" preserveAspectRatio="none">
              <path d="M2 16 L32 13 L64 14 L92 8 L118 4" fill="none" stroke="currentColor" stroke-width="1.8" />
            </svg>
          </div>

          <p class="ov-kpi-sub" :class="{ warn: card.signalTone === 'warn' }">
            {{ card.subtext }}
          </p>
        </article>
      </section>

      <!-- Row 2: Left 7-col 360° Ego-Network Mini-Graph + Right 5-col Grouped Linked Objects -->
      <div class="ov-mid-grid">
        <section class="ov-card ov-graph-widget" aria-label="360度关系拓扑微图谱">
          <header class="ov-card-head">
            <div class="ov-head-left">
              <h2>360° 关系拓扑微图谱</h2>
              <div class="ov-mini-pills" role="group" aria-label="关系类别过滤">
                <button
                  type="button"
                  :class="{ active: graphFilter === 'all' }"
                  @click="graphFilter = 'all'"
                >
                  全部 {{ nonSelfNeighbors.length }}
                </button>
                <button
                  type="button"
                  :class="{ active: graphFilter === 'governance' }"
                  @click="graphFilter = 'governance'"
                >
                  股权治理
                </button>
                <button
                  type="button"
                  :class="{ active: graphFilter === 'finance' }"
                  @click="graphFilter = 'finance'"
                >
                  融资担保
                </button>
              </div>
            </div>
            <button type="button" class="ov-link-btn" @click="emit('openGraph')">全屏图谱 ↗</button>
          </header>

          <div class="ov-ego-canvas">
            <template v-if="egoNodes.length">
              <svg class="ov-ego-svg" viewBox="0 0 860 380" preserveAspectRatio="xMidYMid meet" aria-hidden="true">
                <g v-for="item in egoNodes" :key="`edge-${item.key}`">
                  <line
                    x1="430"
                    y1="190"
                    :x2="item.x"
                    :y2="item.y"
                    :class="['ov-ego-line', { risk: item.isRiskEdge }]"
                  />
                </g>
              </svg>

              <!-- Floating Edge Labels positioned at clean ray midpoints -->
              <span
                v-for="item in egoNodes"
                :key="`lbl-${item.key}`"
                class="ov-ego-edge-tag"
                :class="{ risk: item.isRiskEdge }"
                :title="item.edgeSummary"
                :style="{
                  left: `${(item.labelX / 860) * 100}%`,
                  top: `${(item.labelY / 380) * 100}%`,
                }"
              >
                {{ item.edgeSummary }}
              </span>

              <!-- Center Focus Node -->
              <div class="ov-ego-node center" :style="{ '--tone': entityColor(instance.entity_type_key) }">
                <strong>{{ instance.label }}</strong>
                <small>{{ instance.instance_id }} · 当前主体</small>
              </div>

              <!-- Radiating 360° Neighbor Nodes -->
              <button
                v-for="item in egoNodes"
                :key="`node-${item.key}`"
                type="button"
                class="ov-ego-node neighbor"
                :disabled="!item.node.instance_id || !item.node.entity_type_key"
                :style="{
                  '--tone': entityColor(item.entityTypeKey),
                  left: `${(item.x / 860) * 100}%`,
                  top: `${(item.y / 380) * 100}%`,
                }"
                @click="onSelectNeighbor(item.node)"
              >
                <strong>{{ item.node.label }}</strong>
                <small>{{ item.node.instance_id || item.entityTypeLabel }}</small>
              </button>
            </template>

            <div v-else class="ov-widget-empty">
              <p>{{ nonSelfNeighbors.length ? '当前筛选分类下暂无关联节点' : '当前实例暂无 1 跳可见关联对象' }}</p>
              <button v-if="nonSelfNeighbors.length && graphFilter !== 'all'" type="button" class="ov-btn" @click="graphFilter = 'all'">
                显示全部关联 ({{ nonSelfNeighbors.length }})
              </button>
            </div>
          </div>
        </section>

        <!-- Right: Palantir Grouped Linked Objects Matrix -->
        <section class="ov-card ov-links-widget" aria-label="按类型分组的关联对象">
          <header class="ov-card-head">
            <h2>关联对象</h2>
            <span class="ov-muted-count">{{ neighborData.byType.length }} 类实体 · {{ neighborData.totalEdges }} 条关系</span>
          </header>

          <div v-if="neighborData.byType.length" class="ov-type-groups">
            <div v-for="grp in neighborData.byType" :key="grp.entityTypeKey" class="ov-type-group">
              <div class="ov-group-bar">
                <button type="button" class="ov-group-toggle" @click="toggleGroup(grp.entityTypeKey)">
                  <span class="ov-chevron">{{ collapsedGroups.has(grp.entityTypeKey) ? '▸' : '▾' }}</span>
                  <i class="ov-type-dot" :style="{ background: entityColor(grp.entityTypeKey) }" aria-hidden="true" />
                  <strong>{{ grp.entityTypeLabel }}</strong>
                  <small>({{ grp.count }})</small>
                </button>
                <button
                  v-if="grp.entityTypeKey !== 'External' && grp.items.some((i) => !i.isSelfLoop)"
                  type="button"
                  class="ov-link-btn"
                  @click="pivotToGroup(grp)"
                >
                  列表打开 ↗
                </button>
              </div>

              <div v-if="!collapsedGroups.has(grp.entityTypeKey)" class="ov-group-cards">
                <button
                  v-for="item in grp.items"
                  :key="item.key"
                  type="button"
                  class="ov-linked-card"
                  :disabled="item.isSelfLoop || !item.node.instance_id"
                  :data-hop="item.key"
                  @click="onSelectNeighbor(item.node, item.isSelfLoop)"
                >
                  <div class="ov-linked-top">
                    <strong>{{ item.node.label }}</strong>
                    <code v-if="item.node.instance_id">{{ item.node.instance_id }}</code>
                  </div>
                  <div class="ov-rel-tags">
                    <span v-for="rel in item.relations" :key="rel" class="ov-rel-tag">{{ rel }}</span>
                  </div>
                  <small v-if="item.primaryMetric" class="ov-linked-metric">{{ item.primaryMetric }}</small>
                </button>
              </div>
            </div>
          </div>

          <div v-else class="ov-widget-empty">
            <p>当前范围内未检索到关联对象</p>
          </div>
        </section>
      </div>

      <!-- Row 3: Multi-Source Properties + Visual Artifact Thumbnails + Vertical Timeline -->
      <div class="ov-bottom-grid">
        <!-- Bottom Left: Multi-source Properties -->
        <section class="ov-card" aria-label="主档属性摘要">
          <header class="ov-card-head">
            <h2>主档属性</h2>
            <button type="button" class="ov-link-btn" @click="activeTab = 'properties'">
              全部 {{ formattedProps.length }} 项 →
            </button>
          </header>

          <div v-if="formattedProps.length" class="ov-prop-rows">
            <div v-for="prop in formattedProps.slice(0, 5)" :key="prop.rawKey" class="ov-prop-row">
              <span class="ov-prop-label">{{ prop.label }}</span>
              <div class="ov-prop-val-wrap">
                <strong :class="{ mono: prop.isNumeric }">{{ prop.displayValue }}</strong>
                <span class="ov-source-chip">{{ prop.source ? shortSource(prop.source) : '主档快照' }}</span>
                <span
                  v-if="prop.source || prop.confidence != null"
                  class="ov-clock"
                  :title="prop.source ? `来源：${prop.source}` : '已记录版本快照'"
                  aria-hidden="true"
                >
                  🕒
                </span>
              </div>
            </div>
          </div>
          <div v-else class="ov-widget-empty"><p>暂无已发布业务属性</p></div>
        </section>

        <!-- Bottom Center: Related Artifacts & Document Thumbnails -->
        <section class="ov-card" aria-label="关联原件与分析产物">
          <header class="ov-card-head">
            <h2>关联原件与分析产物</h2>
            <button type="button" class="ov-link-btn" @click="activeTab = 'evidence'">
              查看全部 ({{ evidenceCards.length + 1 }}) →
            </button>
          </header>

          <div class="ov-artifact-grid">
            <!-- Live Topology Snapshot Artifact Thumbnail -->
            <button type="button" class="ov-artifact-card" @click="emit('openGraph')">
              <div class="ov-thumb graph" aria-hidden="true">
                <svg viewBox="0 0 80 48">
                  <line x1="40" y1="24" x2="18" y2="12" stroke="currentColor" stroke-width="1.4" opacity="0.5" />
                  <line x1="40" y1="24" x2="64" y2="14" stroke="currentColor" stroke-width="1.4" opacity="0.5" />
                  <line x1="40" y1="24" x2="58" y2="38" stroke="currentColor" stroke-width="1.4" opacity="0.5" />
                  <circle cx="40" cy="24" r="4.5" fill="#2156c2" />
                  <circle cx="18" cy="12" r="3.2" fill="#be185d" />
                  <circle cx="64" cy="14" r="3.2" fill="#147154" />
                  <circle cx="58" cy="38" r="3.2" fill="#6d28d9" />
                </svg>
                <span class="ov-thumb-kind">GRAPH</span>
              </div>
              <strong>{{ instance.label }}关系子图</strong>
              <small>{{ neighborData.totalEdges }} 条关联边 · 点击推演</small>
            </button>

            <button
              v-for="ev in evidenceCards.slice(0, 2)"
              :key="ev.id"
              type="button"
              class="ov-artifact-card"
              @click="activeTab = 'evidence'"
            >
              <div class="ov-thumb" :class="ev.docKind" aria-hidden="true">
                <div class="ov-doc-lines"><i /><i /><i /></div>
                <span class="ov-thumb-kind">{{ ev.docKind === 'pdf' ? 'PDF' : ev.docKind === 'registry' ? 'REG' : 'DOC' }}</span>
              </div>
              <strong>{{ ev.docTitle }}</strong>
              <small>{{ ev.fieldLabel }} · {{ ev.fieldValue }}</small>
            </button>

            <button
              v-if="!evidenceCards.length"
              type="button"
              class="ov-artifact-card"
              @click="emit('openScene')"
            >
              <div class="ov-thumb registry" aria-hidden="true">
                <div class="ov-doc-lines"><i /><i /><i /></div>
                <span class="ov-thumb-kind">VIEW</span>
              </div>
              <strong>场景复核工作台</strong>
              <small>{{ typeLabel }}核查与行动</small>
            </button>
          </div>
        </section>

        <!-- Bottom Right: Chronological Timeline -->
        <section class="ov-card" aria-label="时序动态">
          <header class="ov-card-head">
            <h2>时序动态</h2>
            <button type="button" class="ov-link-btn" @click="openHistoryTab">完整记录 →</button>
          </header>

          <div class="ov-mini-timeline">
            <article v-for="evt in previewTimelineItems" :key="evt.id" class="ov-tl-item">
              <i class="ov-tl-dot" aria-hidden="true" />
              <div>
                <time>{{ evt.time }}</time>
                <strong>{{ evt.title }}</strong>
                <p>{{ evt.detail }}</p>
              </div>
            </article>
          </div>
        </section>
      </div>
    </div>

    <!-- TAB 2: FULL FORMATTED PROPERTIES TABLE -->
    <section v-else-if="activeTab === 'properties'" class="ov-card ov-tab-panel" aria-label="全量业务属性">
      <header class="ov-card-head">
        <h2>属性 ({{ filteredAllProps.length }})</h2>
        <input
          v-model="propSearch"
          type="search"
          class="ov-inline-search"
          aria-label="筛选属性"
          placeholder="搜索字段名、值或来源…"
        />
      </header>
      <div v-if="filteredAllProps.length" class="ov-table-wrap">
        <table class="ov-table">
          <thead>
            <tr>
              <th>字段</th>
              <th>值</th>
              <th>字段标识</th>
              <th>来源凭证</th>
              <th>置信度</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="prop in filteredAllProps" :key="prop.rawKey">
              <td class="ov-td-strong">{{ prop.label }}</td>
              <td :class="{ 'ov-td-mono': prop.isNumeric }">{{ prop.displayValue }}</td>
              <td><code>{{ prop.rawKey }}</code></td>
              <td>{{ prop.source || '主档发布快照' }}</td>
              <td class="ov-td-mono">{{ prop.confidence != null ? `${Math.round(prop.confidence * 100)}%` : '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="ov-widget-empty"><p>没有匹配的属性字段</p></div>
    </section>

    <!-- DYNAMIC TAB: LINKED OBJECTS OF SPECIFIC ENTITY TYPE -->
    <section
      v-else-if="activeLinkedGroup"
      class="ov-card ov-tab-panel"
      :aria-label="`${activeLinkedGroup.entityTypeLabel}关联列表`"
    >
      <header class="ov-card-head">
        <div class="ov-head-left">
          <i class="ov-type-dot" :style="{ background: entityColor(activeLinkedGroup.entityTypeKey) }" aria-hidden="true" />
          <h2>{{ activeLinkedGroup.entityTypeLabel }} ({{ activeLinkedGroup.count }})</h2>
        </div>
        <button
          v-if="activeLinkedGroup.entityTypeKey !== 'External'"
          type="button"
          class="ov-btn"
          @click="pivotToGroup(activeLinkedGroup)"
        >
          在对象列表中打开这 {{ activeLinkedGroup.count }} 项 ↗
        </button>
      </header>
      <div class="ov-table-wrap">
        <table class="ov-table">
          <thead>
            <tr>
              <th>关联对象</th>
              <th>编号</th>
              <th>关联关系</th>
              <th>关键业务指标</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in activeLinkedGroup.items" :key="item.key">
              <td class="ov-td-strong">{{ item.node.label }}</td>
              <td><code>{{ item.node.instance_id || '—' }}</code></td>
              <td>
                <div class="ov-rel-tags">
                  <span v-for="rel in item.relations" :key="rel" class="ov-rel-tag">{{ rel }}</span>
                </div>
              </td>
              <td>{{ item.primaryMetric || '—' }}</td>
              <td>{{ qualityDisplayLabel(item.node.quality) }}</td>
              <td>
                <button
                  v-if="!item.isSelfLoop && item.node.instance_id"
                  type="button"
                  class="ov-link-btn"
                  @click="onSelectNeighbor(item.node)"
                >
                  查看 360° →
                </button>
                <span v-else class="ov-muted-count">当前对象</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- TAB: EVIDENCE PROVENANCE -->
    <section v-else-if="activeTab === 'evidence'" class="ov-card ov-tab-panel" aria-label="证据原件与字段溯源">
      <header class="ov-card-head">
        <h2>证据原件 ({{ evidenceCards.length }})</h2>
        <span class="ov-muted-count">字段级来源锚点与核验置信度</span>
      </header>
      <div v-if="evidenceCards.length" class="ov-table-wrap">
        <table class="ov-table">
          <thead>
            <tr>
              <th>凭证来源</th>
              <th>支撑字段</th>
              <th>核验值 / 摘录</th>
              <th>定位信息</th>
              <th>置信度</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ev in evidenceCards" :key="ev.id">
              <td class="ov-td-strong">{{ ev.docTitle }}</td>
              <td>{{ ev.fieldLabel }}</td>
              <td>{{ ev.fieldValue }}</td>
              <td>{{ ev.locator || '主档映射' }}</td>
              <td class="ov-td-mono">{{ ev.confidencePct != null ? `${ev.confidencePct}%` : '已核验' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="ov-widget-empty">
        <p>当前实例暂未挂载独立原件锚点，属性值来自已发布的本体主档映射。</p>
      </div>
    </section>

    <!-- TAB: TIMELINE HISTORY -->
    <section v-else-if="activeTab === 'history'" class="ov-card ov-tab-panel" aria-label="时序历史">
      <header class="ov-card-head">
        <h2>时序历史</h2>
        <button type="button" class="ov-btn" @click="emit('reloadTimeline')">刷新记录</button>
      </header>
      <div v-if="timelineState === ServiceStateEnum.Loading" class="ov-widget-empty">
        <p>正在加载时序活动记录…</p>
      </div>
      <div v-else-if="timelineState === ServiceStateEnum.Error" class="ov-widget-empty">
        <p>{{ timelineMessage || '暂时无法读取时序记录' }}</p>
        <button type="button" class="ov-btn" @click="emit('reloadTimeline')">重试</button>
      </div>
      <div v-else class="ov-full-timeline">
        <article v-for="evt in previewTimelineItems" :key="evt.id" class="ov-tl-item">
          <i class="ov-tl-dot" aria-hidden="true" />
          <div>
            <time>{{ evt.time }}</time>
            <strong>{{ evt.title }}</strong>
            <p>{{ evt.detail }}</p>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onClickOutside } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import { ServiceStateEnum } from '../types'
import type {
  BusinessMapEntityContract,
  InstanceGraphNode,
  InstanceTimelineEvent,
  ServiceState,
} from '../types'
import {
  build360SpotlightCards,
  computeEgoGraphLayout,
  entityColor,
  extractEvidenceCards,
  formatNodeProperties,
  groupNeighborsByEntityAndType,
  qualityDisplayLabel,
  qualityToneClass,
  resolveTypeGroupLabel,
  type NeighborTypeGroup,
} from '../view-model/objectExplorerViewModel'

const props = defineProps<{
  instance: InstanceGraphNode
  typeDef?: BusinessMapEntityContract
  typeLabel: string
  types: BusinessMapEntityContract[]
  nodeIndex: Map<string, InstanceGraphNode>
  siblings: InstanceGraphNode[]
  starred: boolean
  backLabel: string
  timelineState: ServiceState
  timelineEvents: InstanceTimelineEvent[]
  timelineMessage?: string
}>()

const emit = defineEmits<{
  back: []
  step: [delta: -1 | 1]
  toggleStar: []
  copyRef: []
  openNeighbor: [node: InstanceGraphNode]
  pivotType: [entityTypeKey: string, targetKeys: string[]]
  openGraph: []
  openScene: []
  saveAsSet: [memberKeys: string[]]
  reloadTimeline: []
}>()

const activeTab = ref('overview')
const graphFilter = ref<'all' | 'governance' | 'finance'>('all')
const propSearch = ref('')
const actionsOpen = ref(false)
const actionMenuWrap = ref<HTMLElement>()
const titleHeading = ref<HTMLElement>()
const collapsedGroups = ref<Set<string>>(new Set())

onClickOutside(actionMenuWrap, () => {
  actionsOpen.value = false
})

watch(
  () => [props.instance.entity_type_key, props.instance.instance_id],
  () => {
    activeTab.value = 'overview'
    graphFilter.value = 'all'
    propSearch.value = ''
    actionsOpen.value = false
    collapsedGroups.value = new Set()
  },
)

const formattedProps = computed(() => formatNodeProperties(props.instance))
const neighborData = computed(() =>
  groupNeighborsByEntityAndType(props.instance, props.nodeIndex, props.types),
)
const nonSelfNeighbors = computed(() => neighborData.value.mergedList.filter((i) => !i.isSelfLoop))
const topLinkedTabs = computed(() =>
  neighborData.value.byType.filter((g) => g.entityTypeKey !== 'External').slice(0, 3),
)
const activeLinkedGroup = computed(() => {
  if (!activeTab.value.startsWith('linked:')) return undefined
  const key = activeTab.value.slice('linked:'.length)
  return neighborData.value.byType.find((g) => g.entityTypeKey === key)
})

const evidenceCards = computed(() => extractEvidenceCards(props.instance, formattedProps.value))
const spotlightCards = computed(() =>
  build360SpotlightCards(
    props.instance,
    props.typeLabel,
    formattedProps.value,
    neighborData.value.byType,
    neighborData.value.totalEdges,
    evidenceCards.value.length,
  ),
)
const egoNodes = computed(() => computeEgoGraphLayout(neighborData.value.mergedList, graphFilter.value, 8))

const qualityLabel = computed(() => qualityDisplayLabel(props.instance.quality))
const qualityTone = computed(() => qualityToneClass(props.instance.quality))
const groupLabel = computed(() =>
  props.typeDef ? resolveTypeGroupLabel(props.typeDef) : props.instance.domain || '业务对象',
)
const ENTITY_ICON_PATHS: Record<string, string> = {
  Organization: 'M2 21h20M4 21V4h11v17M15 9h5v12M8 8h3M8 12h3M8 16h3',
  NaturalPerson: 'M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2a8 6 0 0 1 16 0v2Z',
  Person: 'M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2a8 6 0 0 1 16 0v2Z',
  CreditFacility: 'M2 5h20v14H2ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M5 12h.2M19 12h-.2',
  FinancingItem: 'M2 5h20v14H2ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M5 12h.2M19 12h-.2',
  CollateralAsset: 'M3 21V6l6 4V6l6 4V3h5l1 18ZM7 15h1m3 0h1m3 0h1',
  BusinessContract: 'M5 2h10l4 4v16H5ZM14 2v6h5M9 12h6M9 16h5',
}
const entityIconPath = computed(
  () =>
    ENTITY_ICON_PATHS[props.instance.entity_type_key || ''] ||
    'M12 3l10 5-10 5L2 8zM2 12l10 5 10-5M2 16l10 5 10-5',
)
const identityCodeText = computed(() => {
  const codeProp = formattedProps.value.find(
    (p) => p.label.includes('信用代码') || p.label.includes('权证编号') || p.rawKey === 'credit_code',
  )
  return codeProp && codeProp.displayValue !== '—' ? codeProp.displayValue : ''
})

const cohortPositionText = computed(() => {
  const total = props.siblings.length
  if (!total) return '1 / 1'
  const idx = props.siblings.findIndex((s) => s.instance_id === props.instance.instance_id)
  return `${idx >= 0 ? idx + 1 : 1} / ${total}`
})

const filteredAllProps = computed(() => {
  const q = propSearch.value.trim().toLowerCase()
  if (!q) return formattedProps.value
  return formattedProps.value.filter((p) =>
    [p.label, p.displayValue, p.rawKey, p.source || ''].some((v) => v.toLowerCase().includes(q)),
  )
})

const previewTimelineItems = computed(() => {
  if (props.timelineEvents.length) {
    return props.timelineEvents.map((e) => {
      const d = new Date(e.occurred_at)
      const time = Number.isNaN(d.getTime())
        ? e.occurred_at
        : d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
      const detail = e.property_key
        ? `${e.property_key}: ${String(e.previous_value ?? '—')} → ${String(e.current_value ?? '—')}`
        : e.relation_key
          ? `${e.relation_key} · ${e.target_label || e.target_instance_id || ''}`
          : e.file_name || e.source || '实例动态记录'
      return {
        id: e.id,
        time,
        title: e.title || ({ property_changed: '属性核验更新', relation_added: '挂接关联关系', asset_changed: '凭证归档更新' } as Record<string, string>)[e.type] || e.type,
        detail,
      }
    })
  }
  return [
    {
      id: 'snap-current',
      time: '当前有效版本',
      title: `发布${props.typeLabel}主档快照`,
      detail: `含 ${formattedProps.value.length} 项结构化属性与 ${neighborData.value.totalEdges} 条关联关系`,
    },
    ...(evidenceCards.value[0]
      ? [
          {
            id: 'snap-ev',
            time: '凭证溯源绑定',
            title: `关联 ${evidenceCards.value[0].docTitle}`,
            detail: `${evidenceCards.value[0].fieldLabel}：${evidenceCards.value[0].fieldValue}`,
          },
        ]
      : []),
  ]
})

function shortSource(src: string): string {
  return src.length > 14 ? `${src.slice(0, 13)}…` : src
}

function toggleGroup(typeKey: string) {
  const next = new Set(collapsedGroups.value)
  if (next.has(typeKey)) next.delete(typeKey)
  else next.add(typeKey)
  collapsedGroups.value = next
}

function onSelectNeighbor(node: InstanceGraphNode, isSelf?: boolean) {
  if (isSelf || !node.instance_id || !node.entity_type_key) return
  emit('openNeighbor', node)
}

function pivotToGroup(grp: NeighborTypeGroup) {
  const keys = grp.items.filter((i) => !i.isSelfLoop).map((i) => i.key)
  if (keys.length) emit('pivotType', grp.entityTypeKey, keys)
}

function openHistoryTab() {
  activeTab.value = 'history'
  emit('reloadTimeline')
}

function runMenuAction(kind: 'graph' | 'saveSet' | 'scene' | 'copy') {
  actionsOpen.value = false
  if (kind === 'graph') emit('openGraph')
  else if (kind === 'scene') emit('openScene')
  else if (kind === 'copy') emit('copyRef')
  else if (kind === 'saveSet') {
    const selfKey = JSON.stringify([props.instance.entity_type_key, props.instance.instance_id])
    emit('saveAsSet', [selfKey, ...nonSelfNeighbors.value.map((n) => n.key)])
  }
}

defineExpose({ focusTitle: () => titleHeading.value?.focus({ preventScroll: true }) })
</script>

<style scoped>
.ov-root {
  --ov-bg: #f5f7fa;
  --ov-panel: #ffffff;
  --ov-subtle: #f8fafc;
  --ov-line: #dfe4eb;
  --ov-ink: #172235;
  --ov-body: #344156;
  --ov-muted: #5b687b;
  --ov-blue: #2156c2;
  --ov-blue-soft: #eef3ff;
  --ov-good: #147154;
  --ov-good-soft: #eaf6f1;
  --ov-warn: #945406;
  --ov-warn-soft: #fef5e7;
  --ov-mono: 'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace;

  display: grid;
  gap: 12px;
  color: var(--ov-ink);
  font-variant-numeric: tabular-nums;
}

html[data-theme='dark'] .ov-root {
  --ov-bg: #0d131f;
  --ov-panel: #151d2e;
  --ov-subtle: #1b2538;
  --ov-line: #273449;
  --ov-ink: #e8eef9;
  --ov-body: #c3cfe2;
  --ov-muted: #8a99b2;
  --ov-blue: #4f86f7;
  --ov-blue-soft: rgba(79, 134, 247, 0.16);
  --ov-good: #34d399;
  --ov-good-soft: rgba(52, 211, 153, 0.14);
  --ov-warn: #fbbf24;
  --ov-warn-soft: rgba(251, 191, 36, 0.14);
}

.ov-header-card,
.ov-card,
.ov-kpi-card {
  background: var(--ov-panel);
  border: 1px solid var(--ov-line);
  border-radius: 6px;
}

.ov-header-card {
  padding: 10px 16px 0;
}

.ov-context-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--ov-line);
}

.ov-breadcrumbs {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  font-size: 12px;
}

.ov-back-btn {
  padding: 4px 8px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  color: var(--ov-body);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.ov-back-btn:hover {
  border-color: var(--ov-blue);
  color: var(--ov-blue);
}

.ov-sep {
  color: var(--ov-muted);
}

.ov-crumb-current {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ov-ink);
  font-weight: 600;
}

.ov-context-tools {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ov-stepper {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  font-family: var(--ov-mono);
  font-size: 12px;
}

.ov-stepper button {
  height: 26px;
  padding: 0 8px;
  border: 0;
  background: transparent;
  color: var(--ov-body);
  cursor: pointer;
}

.ov-stepper button:disabled {
  opacity: 0.38;
  cursor: not-allowed;
}

.ov-stepper span {
  padding: 0 6px;
  border-inline: 1px solid var(--ov-line);
  color: var(--ov-muted);
}

.ov-tool-btn,
.ov-btn {
  height: 30px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 10px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-panel);
  color: var(--ov-body);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.ov-tool-btn:hover,
.ov-btn:hover {
  background: var(--ov-subtle);
  border-color: var(--ov-blue);
}

.ov-tool-btn.starred {
  color: var(--ov-warn);
  border-color: var(--ov-warn);
  background: var(--ov-warn-soft);
}

.ov-btn.primary {
  background: var(--ov-blue);
  border-color: var(--ov-blue);
  color: #ffffff;
}

.ov-btn.primary:hover {
  background: var(--ov-blue);
  border-color: var(--ov-blue);
  color: #ffffff;
  filter: brightness(1.06);
}

.ov-identity-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 0;
}

.ov-identity-main {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.ov-entity-badge {
  width: 38px;
  height: 38px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: 6px;
  background: color-mix(in srgb, var(--tone, #2156c2) 14%, var(--ov-panel));
  border: 1px solid color-mix(in srgb, var(--tone, #2156c2) 32%, var(--ov-line));
  color: var(--tone, #2156c2);
}

.ov-entity-badge svg {
  width: 19px;
  height: 19px;
}

.ov-title-stack {
  min-width: 0;
}

.ov-title-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.ov-title-line h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 650;
  line-height: 1.3;
  color: var(--ov-ink);
}

.ov-title-line h1:focus {
  outline: none;
}

.ov-id-chip,
.ov-inline-code {
  font-family: var(--ov-mono);
  font-size: 11px;
}

.ov-id-chip {
  padding: 2px 6px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  color: var(--ov-body);
}

.ov-status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
  background: var(--ov-subtle);
  color: var(--ov-body);
}

.ov-status-pill i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.ov-status-pill.good {
  background: var(--ov-good-soft);
  color: var(--ov-good);
}

.ov-status-pill.warn {
  background: var(--ov-warn-soft);
  color: var(--ov-warn);
}

.ov-subtitle-line {
  margin: 4px 0 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: var(--ov-muted);
  font-size: 12px;
}

.ov-actions-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.ov-action-dropdown {
  position: relative;
}

.ov-dropdown-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 4px);
  z-index: 35;
  width: 256px;
  padding: 4px;
  border: 1px solid var(--ov-line);
  border-radius: 6px;
  background: var(--ov-panel);
  display: grid;
  gap: 2px;
}

.ov-dropdown-menu button {
  display: grid;
  gap: 2px;
  padding: 8px 10px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  text-align: left;
  color: var(--ov-ink);
  cursor: pointer;
}

.ov-dropdown-menu button:hover {
  background: var(--ov-subtle);
}

.ov-dropdown-menu span {
  font-size: 12px;
  font-weight: 600;
}

.ov-dropdown-menu small {
  color: var(--ov-muted);
  font-size: 11px;
}

.ov-tabs {
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  border-top: 1px solid var(--ov-line);
}

.ov-tabs button {
  height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 12px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--ov-muted);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
}

.ov-tabs button:hover {
  color: var(--ov-ink);
}

.ov-tabs button.active {
  color: var(--ov-blue);
  border-bottom-color: var(--ov-blue);
}

.ov-tabs small {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--ov-subtle);
  font-family: var(--ov-mono);
  font-size: 11px;
}

/* 360° Bento Dashboard Grid */
.ov-bento {
  display: grid;
  gap: 12px;
}

.ov-kpi-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.ov-kpi-card {
  padding: 12px 14px;
  display: grid;
  align-content: space-between;
  gap: 8px;
}

.ov-kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.ov-kpi-title {
  color: var(--ov-muted);
  font-size: 12px;
  font-weight: 500;
}

.ov-chip {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
  background: var(--ov-subtle);
  color: var(--ov-muted);
  white-space: nowrap;
}

.ov-chip.good {
  background: var(--ov-good-soft);
  color: var(--ov-good);
}

.ov-chip.warn {
  background: var(--ov-warn-soft);
  color: var(--ov-warn);
}

.ov-chip.blue {
  background: var(--ov-blue-soft);
  color: var(--ov-blue);
}

.ov-kpi-val {
  font-family: var(--ov-mono);
  font-size: 16px;
  font-weight: 650;
  color: var(--ov-ink);
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.ov-bar-track,
.ov-seg-bar {
  height: 6px;
  border-radius: 3px;
  background: var(--ov-subtle);
  overflow: hidden;
  display: flex;
  gap: 2px;
}

.ov-bar-fill {
  height: 100%;
  border-radius: 3px;
  background: var(--ov-good);
}

.ov-bar-fill.warn {
  background: var(--ov-warn);
}

.ov-spark-line {
  height: 18px;
  color: var(--ov-good);
}

.ov-spark-line svg {
  width: 96px;
  height: 18px;
}

.ov-kpi-sub {
  margin: 0;
  color: var(--ov-muted);
  font-size: 11px;
}

.ov-kpi-sub.warn {
  color: var(--ov-warn);
  font-weight: 500;
}

.ov-mid-grid {
  display: grid;
  grid-template-columns: minmax(0, 7fr) minmax(300px, 5fr);
  gap: 12px;
}

.ov-bottom-grid {
  display: grid;
  grid-template-columns: minmax(0, 5fr) minmax(0, 4fr) minmax(220px, 3fr);
  gap: 12px;
}

.ov-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}

.ov-card-head {
  min-height: 40px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--ov-line);
}

.ov-head-left {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.ov-card-head h2 {
  margin: 0;
  font-size: 13px;
  font-weight: 650;
  color: var(--ov-ink);
}

.ov-muted-count {
  color: var(--ov-muted);
  font-size: 11px;
}

.ov-link-btn {
  padding: 2px 4px;
  border: 0;
  background: transparent;
  color: var(--ov-blue);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.ov-link-btn:hover {
  text-decoration: underline;
}

.ov-mini-pills {
  display: inline-flex;
  padding: 2px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
}

.ov-mini-pills button {
  padding: 2px 8px;
  border: 0;
  border-radius: 3px;
  background: transparent;
  color: var(--ov-muted);
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
}

.ov-mini-pills button.active {
  background: var(--ov-panel);
  color: var(--ov-blue);
  font-weight: 600;
}

/* 360° Radial Ego-Network Canvas */
.ov-ego-canvas {
  position: relative;
  min-height: 356px;
  flex: 1;
  background-color: var(--ov-subtle);
  background-image: radial-gradient(var(--ov-line) 1px, transparent 1px);
  background-size: 16px 16px;
  overflow: hidden;
}

.ov-ego-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.ov-ego-line {
  stroke: var(--ov-blue);
  stroke-width: 1.4;
  stroke-opacity: 0.45;
}

.ov-ego-line.risk {
  stroke: var(--ov-warn);
  stroke-width: 1.6;
  stroke-dasharray: 5 4;
  stroke-opacity: 0.85;
}

.ov-ego-edge-tag {
  position: absolute;
  transform: translate(-50%, -50%);
  z-index: 5;
  max-width: 112px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 1px 6px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-panel);
  color: var(--ov-muted);
  font-size: 10px;
  pointer-events: none;
}

.ov-ego-edge-tag.risk {
  border-color: var(--ov-warn);
  color: var(--ov-warn);
  background: var(--ov-warn-soft);
}

.ov-ego-node {
  position: absolute;
  transform: translate(-50%, -50%);
  z-index: 3;
  max-width: 164px;
  display: grid;
  gap: 2px;
  padding: 7px 10px;
  border: 1px solid var(--ov-line);
  border-left: 3px solid var(--tone, #2156c2);
  border-radius: 4px;
  background: var(--ov-panel);
  color: var(--ov-ink);
  text-align: left;
}

.ov-ego-node strong {
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-ego-node small {
  font-family: var(--ov-mono);
  font-size: 10px;
  color: var(--ov-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-ego-node.center {
  left: 50%;
  top: 50%;
  z-index: 4;
  border-color: var(--ov-blue);
  border-left-width: 4px;
  background: var(--ov-blue-soft);
}

.ov-ego-node.neighbor {
  cursor: pointer;
}

.ov-ego-node.neighbor:hover:not(:disabled) {
  border-color: var(--ov-blue);
}

.ov-ego-node.neighbor:disabled {
  cursor: default;
}

/* Grouped Linked Objects Matrix */
.ov-type-groups {
  padding: 8px 12px;
  display: grid;
  gap: 10px;
  max-height: 340px;
  overflow-y: auto;
}

.ov-type-group {
  display: grid;
  gap: 6px;
}

.ov-group-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.ov-group-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 4px;
  border: 0;
  background: transparent;
  color: var(--ov-ink);
  font-size: 12px;
  cursor: pointer;
}

.ov-chevron {
  color: var(--ov-muted);
  font-size: 11px;
}

.ov-type-dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  flex: none;
}

.ov-group-toggle small {
  color: var(--ov-muted);
  font-family: var(--ov-mono);
}

.ov-group-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
  gap: 6px;
}

.ov-linked-card {
  display: grid;
  gap: 4px;
  padding: 8px 10px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  color: var(--ov-ink);
  text-align: left;
  cursor: pointer;
}

.ov-linked-card:hover:not(:disabled) {
  border-color: var(--ov-blue);
  background: var(--ov-panel);
}

.ov-linked-card:disabled {
  cursor: default;
  opacity: 0.85;
}

.ov-linked-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
}

.ov-linked-top strong {
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-linked-top code {
  color: var(--ov-muted);
  font-family: var(--ov-mono);
  font-size: 10px;
}

.ov-rel-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.ov-rel-tag {
  padding: 1px 5px;
  border: 1px solid var(--ov-line);
  border-radius: 3px;
  background: var(--ov-panel);
  color: var(--ov-body);
  font-size: 10px;
}

.ov-linked-metric {
  color: var(--ov-muted);
  font-size: 10px;
}

/* Bottom Row: Multi-Source Properties + Artifacts + Timeline */
.ov-prop-rows {
  display: grid;
}

.ov-prop-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 14px;
  border-bottom: 1px solid var(--ov-line);
  font-size: 12px;
}

.ov-prop-row:last-child {
  border-bottom: 0;
}

.ov-prop-label {
  color: var(--ov-muted);
  flex-shrink: 0;
}

.ov-prop-val-wrap {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  justify-content: flex-end;
}

.ov-prop-val-wrap strong {
  color: var(--ov-ink);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-prop-val-wrap strong.mono {
  font-family: var(--ov-mono);
}

.ov-source-chip {
  padding: 1px 5px;
  border: 1px solid var(--ov-line);
  border-radius: 3px;
  background: var(--ov-subtle);
  color: var(--ov-muted);
  font-size: 10px;
  white-space: nowrap;
}

.ov-clock {
  font-size: 11px;
  opacity: 0.72;
}

.ov-artifact-grid {
  padding: 10px 12px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.ov-artifact-card {
  display: grid;
  align-content: start;
  gap: 5px;
  padding: 8px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  text-align: left;
  color: var(--ov-ink);
  cursor: pointer;
}

.ov-artifact-card:hover {
  border-color: var(--ov-blue);
  background: var(--ov-panel);
}

.ov-thumb {
  position: relative;
  height: 54px;
  border: 1px solid var(--ov-line);
  border-radius: 3px;
  background: var(--ov-panel);
  display: grid;
  place-items: center;
  color: var(--ov-muted);
}

.ov-thumb svg {
  width: 68px;
  height: 40px;
}

.ov-doc-lines {
  width: 66%;
  display: grid;
  gap: 4px;
}

.ov-doc-lines i {
  display: block;
  height: 3px;
  border-radius: 2px;
  background: var(--ov-line);
}

.ov-doc-lines i:last-child {
  width: 62%;
}

.ov-thumb-kind {
  position: absolute;
  left: 5px;
  bottom: 4px;
  padding: 0 4px;
  border-radius: 2px;
  font-family: var(--ov-mono);
  font-size: 9px;
  font-weight: 700;
  background: var(--ov-blue-soft);
  color: var(--ov-blue);
}

.ov-thumb.pdf .ov-thumb-kind {
  background: rgba(181, 46, 55, 0.12);
  color: #b52e37;
}

.ov-artifact-card strong {
  font-size: 11px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-artifact-card small {
  color: var(--ov-muted);
  font-size: 10px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-mini-timeline,
.ov-full-timeline {
  padding: 10px 14px;
  display: grid;
  gap: 10px;
}

.ov-tl-item {
  position: relative;
  display: grid;
  grid-template-columns: 10px minmax(0, 1fr);
  gap: 8px;
}

.ov-tl-dot {
  width: 7px;
  height: 7px;
  margin-top: 5px;
  border-radius: 50%;
  background: var(--ov-blue);
}

.ov-tl-item time {
  display: block;
  color: var(--ov-muted);
  font-family: var(--ov-mono);
  font-size: 10px;
}

.ov-tl-item strong {
  display: block;
  margin-top: 1px;
  font-size: 12px;
  color: var(--ov-ink);
}

.ov-tl-item p {
  margin: 2px 0 0;
  color: var(--ov-muted);
  font-size: 11px;
  line-height: 1.45;
}

/* Sub-tab tables */
.ov-inline-search {
  width: 220px;
  height: 28px;
  padding: 0 9px;
  border: 1px solid var(--ov-line);
  border-radius: 4px;
  background: var(--ov-subtle);
  color: var(--ov-ink);
  font-size: 12px;
}

.ov-inline-search:focus {
  outline: 1px solid var(--ov-blue);
  border-color: var(--ov-blue);
}

.ov-table-wrap {
  overflow-x: auto;
}

.ov-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.ov-table th {
  height: 34px;
  padding: 0 14px;
  border-bottom: 1px solid var(--ov-line);
  background: var(--ov-subtle);
  color: var(--ov-muted);
  font-weight: 600;
  text-align: left;
  white-space: nowrap;
}

.ov-table td {
  height: 40px;
  padding: 6px 14px;
  border-bottom: 1px solid var(--ov-line);
  color: var(--ov-body);
  vertical-align: middle;
}

.ov-table tr:last-child td {
  border-bottom: 0;
}

.ov-td-strong {
  color: var(--ov-ink);
  font-weight: 600;
}

.ov-td-mono {
  font-family: var(--ov-mono);
}

.ov-table code {
  font-family: var(--ov-mono);
  font-size: 11px;
  color: var(--ov-muted);
}

.ov-widget-empty {
  min-height: 120px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  padding: 20px;
  color: var(--ov-muted);
  font-size: 12px;
  text-align: center;
}

.ov-widget-empty p {
  margin: 0;
}

@media (max-width: 1160px) {
  .ov-kpi-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .ov-mid-grid,
  .ov-bottom-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .ov-kpi-strip,
  .ov-artifact-grid {
    grid-template-columns: 1fr;
  }
}
</style>
