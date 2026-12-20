<template>
  <section class="gr-page" :inert="Boolean(drawerState)" aria-label="关系探索工作台">
    <!-- 1. Integrated Subgraph Document & Mode Topbar (Stitch V2 Palantir Vertex Design) -->
    <header class="gr-topbar">
      <div class="gr-doc-cluster">
        <div class="gr-app-mark" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="6" cy="6" r="2.5" />
            <circle cx="18" cy="6" r="2.5" />
            <circle cx="6" cy="18" r="2.5" />
            <circle cx="18" cy="18" r="2.5" />
            <path d="M8.5 6h7M6 8.5v7M18 8.5v7M8.5 18h7" />
          </svg>
        </div>
        <h1>关系探索</h1>
        <span class="gr-divider" aria-hidden="true" />

        <!-- Active Subgraph Instance Selector & Document Status -->
        <div v-if="overview" class="gr-doc-selector">
          <select
            aria-label="切换当前子图实例"
            :value="currentInstance?.id || '__draft__'"
            @change="onSelectSubgraphId($event)"
          >
            <option value="__draft__">
              ◆ {{ draftGraphTitle }}{{ isCanvasDirty ? ' *' : '' }} (临时画布)
            </option>
            <optgroup v-if="instanceGraphs.length" label="已保存子图实例">
              <option v-for="g in instanceGraphs" :key="g.id" :value="g.id">
                ◆ {{ g.name }}{{ currentInstance?.id === g.id && isCanvasDirty ? ' *' : '' }} (v{{ g.revision }})
              </option>
            </optgroup>
          </select>

          <span
            v-if="currentInstance"
            class="gr-rev-pill"
            :class="{ dirty: isCanvasDirty || isViewingHistoricalRevision }"
          >
            <template v-if="isViewingHistoricalRevision">
              v{{ currentInstance.revision }} · 历史快照 (最新 v{{ latestInstanceRevision }})
            </template>
            <template v-else>
              v{{ currentInstance.revision }} · {{ isCanvasDirty ? '已修改' : '已保存' }}
            </template>
          </span>
          <span v-else class="gr-rev-pill" :class="{ dirty: isCanvasDirty }">
            未保存
          </span>

          <span v-if="currentInstance" class="gr-share-pill">
            {{ currentInstance.shared ? '组织共享' : '个人底稿' }}
          </span>
        </div>

        <!-- Document Persistence Actions -->
        <div v-if="overview?.canWriteGraphs" class="gr-doc-actions">
          <button
            v-if="currentInstance?.mine && !isViewingHistoricalRevision"
            ref="saveVersionBtn"
            type="button"
            class="gr-doc-btn primary"
            :disabled="savingGraph || !canvasGraph.nodes.length || (!isCanvasDirty && !(hasAnyUnmergedVerifyResults && !isSandboxMode))"
            @click="quickSaveCurrentVersion"
          >
            {{ savingGraph ? '保存中…' : '保存版本' }}
          </button>
          <button
            type="button"
            class="gr-doc-btn"
            :class="{ primary: !currentInstance?.mine || isViewingHistoricalRevision }"
            :disabled="savingGraph || !canvasGraph.nodes.length"
            @click="openGraphSaveModal('branch')"
          >
            {{ currentInstance ? '另存副本' : '保存子图' }}
          </button>
          <button
            type="button"
            class="gr-doc-btn"
            :disabled="savingGraph"
            @click="openGraphSaveModal('template')"
          >
            存为模板
          </button>
          <button type="button" class="gr-doc-btn" @click="createNewBlankSubgraph()">
            ＋ 新建子图
          </button>
        </div>
      </div>

      <div class="gr-top-actions">
        <router-link
          class="gr-action-btn"
          :to="{ name: 'CognitiveObjectSets', query: workspaceQuery(route.query) }"
        >
          <span>对象集工作台</span>
          <b class="gr-count-chip">{{ availableSets.length }}</b>
        </router-link>
        <button
          v-if="overview?.canWriteSets && displayGraph.nodes.length"
          type="button"
          class="gr-action-btn"
          @click="openExportBar('subgraph')"
        >
          另存对象集
        </button>
        <router-link
          v-if="primaryHandoffLink"
          class="gr-action-btn handoff"
          :to="primaryHandoffLink"
        >
          打开场景视图 →
        </router-link>
        <button
          type="button"
          class="gr-icon-btn"
          title="同步最新事实与规则核验"
          aria-label="刷新图谱"
          :disabled="loadingOverview || runningQuery || hydratingGraph"
          @click="refreshCurrentFacts"
        >
          ↻
        </button>
      </div>
    </header>

    <!-- Handoff / Notice / Error / Stale Hydration Strips -->
    <div v-if="linkedRouteSet && !handoffDismissed" class="gr-strip info" role="status">
      <div class="gr-strip-body">
        <strong>已从对象集工作台带入：{{ linkedRouteSet.name }} · v{{ linkedRouteSet.revision }}</strong>
        <span>对象类型「{{ entityTypeLabel(linkedRouteSet.output) }}」，可一键追加并入当前子图或单独构图。</span>
      </div>
      <div class="gr-strip-btns">
        <button type="button" class="gr-cta-inline" :disabled="runningQuery" @click="runLinkedObjectSetExpand">
          载入对象集构图
        </button>
      </div>
    </div>

    <div v-if="staleNodeIds.length || staleEdgeIds.length" class="gr-strip warn" role="status">
      <div class="gr-strip-body">
        <strong>本体同步提示：</strong>
        <span>
          <template v-if="staleNodeIds.length">
            子图存档中有 {{ staleNodeIds.length }} 个实体（<code>{{ staleNodeIds.join(', ') }}</code>）
          </template>
          <template v-if="staleNodeIds.length && staleEdgeIds.length">及 </template>
          <template v-if="staleEdgeIds.length">
            {{ staleEdgeIds.length }} 条关联边
          </template>
          在本体实例库中已归档或无权限，已自动从当前视图过滤。
        </span>
      </div>
      <button type="button" class="gr-text-btn" @click="dismissStaleBanner">知道了</button>
    </div>

    <div v-if="errorMsg && overview" class="gr-strip error" role="alert">
      <div class="gr-strip-body">
        <strong>{{ errorTitle }}：</strong>
        <span>{{ errorMsg }}</span>
      </div>
      <button type="button" class="gr-text-btn" @click="errorMsg = ''">关闭</button>
    </div>

    <div v-if="statusNotice" class="gr-strip ok" role="status">
      <div class="gr-strip-body">
        <strong>{{ statusNotice }}</strong>
        <router-link
          v-if="lastSavedSet"
          class="gr-inline-link"
          :to="{
            name: 'CognitiveObjectSets',
            query: { ...workspaceQuery(route.query), id: lastSavedSet.id }
          }"
        >
          前往对象集工作台查看 →
        </router-link>
      </div>
      <button type="button" class="gr-text-btn" @click="clearStatusNotice">关闭</button>
    </div>

    <!-- Inline Save Subgraph / Template Bar -->
    <div v-if="graphSaveBarOpen" class="gr-modal-bar" role="region" :aria-label="graphSaveMode === 'template' ? '保存为参数化子图模板' : '保存子图实例'">
      <div class="gr-export-fields">
        <label class="grow">
          <span>{{ graphSaveMode === 'template' ? '子图模板名称' : '子图实例名称' }}</span>
          <input
            v-model.trim="graphFormName"
            type="text"
            maxlength="64"
            :placeholder="graphSaveMode === 'template' ? '例如：授信集团 3 跳担保与实控标准模板' : '例如：青川集团互保排查底稿'"
            aria-label="子图名称"
          />
        </label>
        <label class="grow">
          <span>研判说明（可选）</span>
          <input
            v-model.trim="graphFormDesc"
            type="text"
            maxlength="240"
            placeholder="记录排查目的、口径或风险结论摘要"
            aria-label="研判说明"
          />
        </label>
        <template v-if="graphSaveMode === 'template'">
          <label>
            <span>适用起点角色 / 对象类型</span>
            <select v-model="templateRootSpec" aria-label="模板输入根对象类型">
              <optgroup v-if="skeletonInterfaces.length" label="通用业务角色">
                <option v-for="ifc in skeletonInterfaces" :key="`iface:${ifc.name}`" :value="`iface:${ifc.name}`">
                  ◈ {{ ifc.label }}
                </option>
              </optgroup>
              <optgroup label="具体对象类型">
                <option v-for="et in overview?.entityTypes ?? []" :key="`type:${et.key}`" :value="`type:${et.key}`">
                  {{ et.label }}
                </option>
              </optgroup>
            </select>
          </label>
          <label v-if="subgraphPresets.length">
            <span>套用后自动分析</span>
            <select v-model="templateAnalysis" aria-label="套用后自动分析">
              <option value="">不执行</option>
              <option v-for="p in subgraphPresets" :key="p.id" :value="p.id">{{ p.label }}</option>
            </select>
          </label>
          <label>
            <span>展开跳数</span>
            <select v-model.number="templateMaxHops" aria-label="模板展开跳数">
              <option :value="1">1 跳</option>
              <option :value="2">2 跳</option>
              <option :value="3">3 跳</option>
              <option :value="4">4 跳</option>
            </select>
          </label>
        </template>
        <label class="gr-export-share">
          <input v-model="graphFormShared" type="checkbox" />
          <span>组织共享</span>
        </label>
        <label v-if="graphSaveMergeResultsAvailable" class="gr-export-share">
          <input v-model="graphSaveMergeResults" type="checkbox" />
          <span>保存时一并并入查证结果（{{ saveMergeResultsSummary }}）</span>
        </label>
      </div>
      <div class="gr-export-actions">
        <small v-if="graphSaveMode === 'template'">
          保存为本体参数化模板：后续绑定任意符合 <code>{{ templateRootDisplayLabel }}</code> 契约的实体即可一键展开并自动求值挂载规则
        </small>
        <small v-else>
          将持久化当前画布 {{ canvasGraph.nodes.length }} 个实体、{{ canvasGraph.edges.length }} 条关系、{{ canvasAnnotations.length }} 条批注与 {{ canvasScenarios.length }} 个假设情景（打开时自动按最新本体事实与规则求值）
        </small>
        <button type="button" class="gr-action-btn compact" @click="graphSaveBarOpen = false">取消</button>
        <button
          type="button"
          class="gr-primary-btn compact"
          :disabled="savingGraph || !graphFormName"
          @click="submitGraphSave"
        >
          {{ savingGraph ? '保存中…' : graphSaveMode === 'template' ? '确认保存模板' : '确认保存子图' }}
        </button>
      </div>
    </div>

    <div
      v-if="saveConfirmOpen"
      class="gr-save-confirm"
      role="region"
      aria-label="保存前确认"
    >
      <div class="gr-save-confirm-body">
        <strong>保存前确认</strong>
        <span>{{ saveConfirmSummary }}</span>
      </div>
      <div class="gr-save-confirm-actions">
        <button
          ref="saveConfirmPrimaryBtn"
          type="button"
          class="gr-primary-btn compact"
          @click="confirmMergeAndQuickSave"
        >
          并入并保存
        </button>
        <button type="button" class="gr-action-btn compact" :disabled="!isCanvasDirty" @click="confirmSaveCanvasOnly">
          仅保存底稿
        </button>
        <button type="button" class="gr-action-btn compact" @click="cancelSaveConfirm">
          取消
        </button>
      </div>
    </div>

    <GraphObjectPicker
      v-if="overview && pickerType !== null"
      :overview="overview"
      :nodes="canvasGraph.nodes"
      :initial-type="pickerType"
      :color="entityColor"
      :tint="entityTintBg"
      :type-label="entityTypeLabel"
      @close="pickerType = null"
      @add="addObjects"
      @import-set="appendObjectSetToCanvas"
    />

    <!-- Inline Save-as-Object-Set Bar -->
    <div v-if="exportBarOpen" class="gr-modal-bar" role="region" aria-label="另存为对象集">
      <div class="gr-export-fields">
        <label>
          <span>对象类型</span>
          <select v-model="exportEntityType" aria-label="导出对象类型">
            <option v-for="opt in exportTypeOptions" :key="opt.entityType" :value="opt.entityType">
              {{ entityTypeLabel(opt.entityType) }} ({{ opt.ids.length }} 个)
            </option>
          </select>
        </label>
        <label class="grow">
          <span>对象集名称</span>
          <input
            v-model.trim="exportSetName"
            type="text"
            maxlength="64"
            placeholder="输入对象集名称"
            aria-label="导出对象集名称"
          />
        </label>
        <label class="gr-export-share">
          <input v-model="exportShared" type="checkbox" />
          <span>组织共享</span>
        </label>
      </div>
      <div class="gr-export-actions">
        <small>将固定保存 {{ currentExportIds.length }} 个「{{ entityTypeLabel(exportEntityType) }}」对象</small>
        <button type="button" class="gr-action-btn compact" @click="exportBarOpen = false">取消</button>
        <button
          type="button"
          class="gr-primary-btn compact"
          :disabled="savingSet || !exportSetName || !currentExportIds.length"
          @click="confirmSaveObjectSet"
        >
          {{ savingSet ? '保存中…' : '确认保存对象集' }}
        </button>
      </div>
    </div>

    <!-- Honest Loading & Overview Failure States -->
    <div v-if="loadingOverview && !overview" class="gr-state-box" role="status">
      <p>正在装载图谱目录与风险核验规则…</p>
    </div>

    <div v-else-if="overviewLoadFailed && !overview" class="gr-state-box error" role="alert">
      <h2>无法加载关系探索工作台</h2>
      <p>{{ errorMsg || '关系探索后端服务暂时不可用，请检查服务连接后重试。' }}</p>
      <button type="button" class="gr-primary-btn compact" @click="loadOverview">重新加载</button>
    </div>

    <!-- 2. Main 3-Column Full-Bleed Workbench Body -->
    <div v-else-if="overview" class="gr-workbench" :class="{ vacant: !selectedNode }">
      <!-- LEFT COLUMN: icon rail + collapsible context panel (底稿 | 筛选 | 分析) -->
      <aside class="gr-left-rail" :class="{ 'is-collapsed': leftRailCollapsed }" aria-label="子图管理与推演控制栏">
        <div class="gr-rail-icons">
          <div class="gr-rail-tablist" role="tablist" aria-label="左栏工具面板">
            <button
              type="button"
              role="tab"
              class="gr-rail-icon-btn"
              aria-label="底稿"
              :aria-selected="!leftRailCollapsed && leftTab === 'library'"
              :class="{ active: leftTab === 'library' }"
              :ref="el => setRailTabButton('library', el)"
              @click="selectLeftTab('library')"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M7 3h7l4 4v14H7z" />
                <path d="M14 3v4h4" />
                <path d="M10 12h6M10 16h6" />
              </svg>
              <span>底稿</span>
            </button>
            <button
              type="button"
              role="tab"
              class="gr-rail-icon-btn"
              aria-label="筛选"
              :aria-selected="!leftRailCollapsed && leftTab === 'histogram'"
              :class="{ active: leftTab === 'histogram' }"
              :ref="el => setRailTabButton('histogram', el)"
              @click="selectLeftTab('histogram')"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M4 5h16l-6 7v6l-4 2v-8z" />
              </svg>
              <span>筛选</span>
            </button>
            <button
              type="button"
              role="tab"
              class="gr-rail-icon-btn"
              aria-label="模板"
              :aria-selected="!leftRailCollapsed && leftTab === 'templates'"
              :class="{ active: leftTab === 'templates' }"
              :ref="el => setRailTabButton('templates', el)"
              @click="selectLeftTab('templates')"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <rect x="4" y="4" width="16" height="16" rx="2" />
                <path d="M4 9h16M9 9v11" />
              </svg>
              <span>模板</span>
            </button>
            <button
              type="button"
              role="tab"
              class="gr-rail-icon-btn"
              aria-label="图例"
              :aria-selected="!leftRailCollapsed && leftTab === 'legend'"
              :class="{ active: leftTab === 'legend' }"
              :ref="el => setRailTabButton('legend', el)"
              @click="selectLeftTab('legend')"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M4 6h10M4 12h10M4 18h10" />
                <circle cx="18.5" cy="6" r="1.6" />
                <circle cx="18.5" cy="12" r="1.6" />
                <circle cx="18.5" cy="18" r="1.6" />
              </svg>
              <span>图例</span>
            </button>
            <button
              v-if="isSandboxMode"
              type="button"
              role="tab"
              class="gr-rail-icon-btn scenario"
              aria-label="情景参数"
              :aria-selected="!leftRailCollapsed && leftTab === 'scenario'"
              :class="{ active: leftTab === 'scenario' }"
              :ref="el => setRailTabButton('scenario', el)"
              @click="selectLeftTab('scenario')"
            >
              <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M12 3v3M12 18v3M3 12h3M18 12h3" />
                <circle cx="12" cy="12" r="5" />
                <path d="M12 9.5v3l2 1.5" />
              </svg>
              <span>情景</span>
            </button>
          </div>
          <button
            type="button"
            class="gr-rail-collapse"
            :aria-label="leftRailCollapsed ? '展开面板' : '收起面板'"
            :aria-expanded="!leftRailCollapsed"
            @click="leftRailCollapsed = !leftRailCollapsed"
          >
            <svg v-if="!leftRailCollapsed" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M11 6l-5 6 5 6M19 6l-5 6 5 6" />
            </svg>
            <svg v-else viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M13 6l5 6-5 6M5 6l5 6-5 6" />
            </svg>
          </button>
        </div>

        <div v-if="!leftRailCollapsed" class="gr-rail-panel">
          <header class="gr-rail-panel-head">
            <div class="gr-rail-panel-title-wrap">
              <h2>{{ railPanelTitle }}</h2>
              <span v-if="leftTab === 'scenario'" class="gr-sandbox-tag">只读推演</span>
            </div>
            <button
              type="button"
              class="gr-rail-panel-close"
              aria-label="关闭面板"
              @click="closeRailPanel"
            >
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M6 6l12 12M18 6L6 18" />
              </svg>
            </button>
          </header>

        <!-- Left Tab 1: Saved Subgraph Instances & Parameterized Templates -->
        <div v-if="leftTab === 'library'" class="gr-rail-scroll">
          <div class="gr-lib-section">
            <div class="gr-label-line">
              <span class="gr-section-kicker">我的子图 / 组织共享</span>
              <code class="gr-val-pill">{{ instanceGraphs.length }}</code>
            </div>

            <p v-if="!instanceGraphs.length" class="gr-hint">
              暂无子图。添加对象后即可保存。
            </p>
            <div v-else class="gr-lib-cards">
              <button
                v-for="g in instanceGraphs"
                :key="g.id"
                type="button"
                class="gr-lib-card"
                :class="{ active: currentInstance?.id === g.id }"
                @click="openSubgraphInstance(g.id)"
              >
                <div class="gr-lib-card-top">
                  <strong>◆ {{ g.name }}</strong>
                  <span class="gr-mini-tag">{{ g.mine ? '我的' : '共享' }}</span>
                </div>
                <small>
                  v{{ g.revision }} · {{ g.nodeCount }}实体 {{ g.edgeCount }}关系
                  <template v-if="g.scenarios?.length"> · {{ g.scenarios.length }}个情景</template>
                  <template v-if="g.annotations?.length"> · {{ g.annotations.length }}条批注</template>
                </small>
              </button>
            </div>

            <!-- Active Instance Version History & Archive Controls -->
            <div v-if="currentInstance && instanceHistory.length" class="gr-instance-gov">
              <div class="gr-label-line">
                <label class="gr-label" for="gr-inst-rev">当前子图历史版本</label>
                <button
                  v-if="currentInstance.mine && overview.canWriteGraphs"
                  type="button"
                  class="gr-danger-link"
                  :disabled="savingGraph"
                  @click="archiveCurrentSubgraph"
                >
                  归档此子图
                </button>
              </div>
              <select
                id="gr-inst-rev"
                :value="currentInstance.revision"
                @change="onSelectRevision($event)"
              >
                <option v-for="h in instanceHistory" :key="h.revision" :value="h.revision">
                  v{{ h.revision }} · {{ h.nodeCount }}节点 ({{ h.shared ? '共享' : '私有' }})
                </option>
              </select>
            </div>
          </div>

          <div class="gr-lib-section">
            <div class="gr-label-line">
              <span class="gr-section-kicker">子图模板</span>
              <code class="gr-val-pill">{{ templateGraphs.length }}</code>
            </div>

            <p v-if="!templateGraphs.length" class="gr-hint">
              可将常用多跳排查规则保存为参数化模板，一键套用到任意目标主体。
            </p>
            <div v-else class="gr-lib-cards">
              <div v-for="tpl in templateGraphs" :key="tpl.id" class="gr-tpl-card">
                <div class="gr-lib-card-top">
                  <strong>❖ {{ tpl.name }}</strong>
                  <code>v{{ tpl.revision }}</code>
                </div>
                <small>
                  起点 · {{ templateContractLabel(tpl.template) }} ·
                  展开 {{ tpl.template?.maxHops || 2 }} 跳
                </small>
                <small v-if="tpl.template?.boundRuleIds?.length || tpl.template?.boundFunctionIds?.length">
                  自动核验 {{ tpl.template?.boundRuleIds?.length || 0 }} 条风控规则 · {{ tpl.template?.boundFunctionIds?.length || 0 }} 项指标
                </small>
                <div class="gr-tpl-apply">
                  <select
                    :aria-label="`选择套用模板 ${tpl.name} 的根对象`"
                    :value="templateTargetMap[tpl.id] || defaultRootForTemplate(tpl.template)"
                    @change="templateTargetMap[tpl.id] = ($event.target as HTMLSelectElement).value"
                  >
                    <option
                      v-for="cand in nodesForTemplate(tpl.template)"
                      :key="cand.id"
                      :value="cand.id"
                    >
                      {{ cand.id }} · {{ cand.label }} ({{ shortTypeLabel(cand.entityType) }})
                    </option>
                  </select>
                  <button
                    type="button"
                    class="gr-action-btn compact"
                    :disabled="hydratingGraph"
                    @click="applyGraphTemplate(tpl)"
                  >
                    套用
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Left Tab 2: Palantir Vertex Property Histogram Filter -->
        <template v-else-if="leftTab === 'histogram'">
          <div class="gr-rail-scroll">
            <p class="gr-hint">
              {{ canvasGraph.nodes.length ? '匹配任一条件的对象都会选中，操作可撤销。' : '先在画布中添加对象。' }}
            </p>

            <div v-for="group in histogramGroups" :key="group.key" class="gr-hist-group">
              <div class="gr-label-line">
                <span class="gr-section-kicker">{{ group.label }}</span>
                <code>{{ group.buckets.length }} 类</code>
              </div>
              <div class="gr-hist-bars">
                <button
                  v-for="b in group.buckets"
                  :key="b.id"
                  type="button"
                  class="gr-hist-row"
                  :class="{ selected: selectedHistogramBuckets.includes(b.id) }"
                  :aria-pressed="selectedHistogramBuckets.includes(b.id)"
                  @click="toggleHistogramBucket(b.id)"
                >
                  <span class="gr-hist-name">{{ b.label }}</span>
                  <span class="gr-hist-track">
                    <i :style="{ width: `${b.pct}%`, background: b.color }" />
                  </span>
                  <b class="gr-hist-count">{{ b.nodeIds.length }}</b>
                </button>
              </div>
            </div>
          </div>

          <footer class="gr-rail-footer">
            <div class="gr-hist-actions">
              <small>已选 {{ selectedHistogramBuckets.length }} 项（命中 {{ histogramMatchedNodeIds.size }} 节点）</small>
              <div class="gr-hist-btns">
                <button
                  type="button"
                  class="gr-primary-btn compact"
                  :disabled="!histogramMatchedNodeIds.size"
                  @click="applyHistogramFilter('keep')"
                >
                  仅保留
                </button>
                <button
                  type="button"
                  class="gr-action-btn compact"
                  :disabled="!histogramMatchedNodeIds.size"
                  @click="applyHistogramFilter('remove')"
                >
                  移出画布
                </button>
              </div>
            </div>
          </footer>
        </template>

        <template v-else-if="leftTab === 'templates'">
          <div class="gr-rail-scroll">
            <div class="gr-label-line">
              <span class="gr-section-kicker">分析模板（{{ libraryPresets.length }}）</span>
              <button v-if="overview.canWriteGraphs" class="gr-action-btn compact" :disabled="runningQuery" @click="templateManagerOpen = true">管理模板</button>
            </div>
            <div class="gr-analysis-library">
              <button v-for="p in libraryPresets" :key="p.id" type="button"
                :title="p.description" :disabled="runningQuery" @click="launchTemplate(p)">
                <strong>{{ p.label }}</strong><small>{{ algorithmNames[p.algorithm as AnalysisAlgorithm] }}</small>
              </button>
              <p v-if="!libraryPresets.length" class="gr-hint">暂无已发布的分析模板。</p>
            </div>
            <div class="gr-label-line"><span class="gr-section-kicker">子图模板（{{ templateGraphs.length }}）</span></div>
            <p v-if="!templateGraphs.length" class="gr-hint">
              可将常用多跳排查规则保存为参数化模板，一键套用到任意目标主体。
            </p>
            <div v-else class="gr-lib-cards">
              <div v-for="tpl in templateGraphs" :key="tpl.id" class="gr-tpl-card">
                <div class="gr-lib-card-top">
                  <strong>❖ {{ tpl.name }}</strong>
                  <code>v{{ tpl.revision }}</code>
                </div>
                <small>
                  起点 · {{ templateContractLabel(tpl.template) }} ·
                  展开 {{ tpl.template?.maxHops || 2 }} 跳 · {{ tpl.edgeCount }} 条关系
                </small>
                <div class="gr-tpl-apply">
                  <select
                    :aria-label="`选择套用模板 ${tpl.name} 的根对象`"
                    :value="templateTargetMap[tpl.id] || defaultRootForTemplate(tpl.template)"
                    @change="templateTargetMap[tpl.id] = ($event.target as HTMLSelectElement).value"
                  >
                    <option
                      v-for="cand in nodesForTemplate(tpl.template)"
                      :key="cand.id"
                      :value="cand.id"
                    >
                      {{ cand.id }} · {{ cand.label }} ({{ shortTypeLabel(cand.entityType) }})
                    </option>
                  </select>
                  <button
                    type="button"
                    class="gr-action-btn compact"
                    :disabled="hydratingGraph"
                    @click="applyGraphTemplate(tpl)"
                  >
                    套用
                  </button>
                </div>
              </div>
            </div>
          </div>
        </template>

        <template v-else-if="leftTab === 'legend'">
          <div class="gr-rail-scroll">
            <div class="gr-legend-section">
              <span class="gr-section-kicker">对象类型与颜色</span>
              <p v-if="!legendEntityTypes.length" class="gr-hint">画布中暂无对象。</p>
              <div v-else class="gr-legend-rows">
                <span v-for="et in legendEntityTypes" :key="et.key" class="gr-legend-row">
                  <i class="dot" :style="{ background: entityColor(et.key) }" />
                  {{ et.label }}
                  <code>{{ et.count }}</code>
                </span>
              </div>
            </div>
            <div class="gr-legend-section">
              <span class="gr-section-kicker">关系线型</span>
              <div class="gr-legend-rows">
                <span class="gr-legend-row">
                  <i class="line solid" />
                  实控 / 授信关联
                </span>
                <span class="gr-legend-row">
                  <i class="line dashed" />
                  对外担保 / 互保环
                </span>
              </div>
            </div>
            <div class="gr-legend-section">
              <span class="gr-section-kicker">节点状态标记</span>
              <div class="gr-legend-rows">
                <span class="gr-legend-row">
                  <i class="marker risk" />
                  风险点（命中风控规则）
                </span>
                <span class="gr-legend-row">
                  <i class="marker note" />
                  研判批注
                </span>
                <span class="gr-legend-row">
                  <i class="marker pending" />
                  待并入预览（查证 / 推演虚线框）
                </span>
              </div>
            </div>
          </div>
        </template>

        <!-- Left Tab: Scenario Parameters (What-If Read-Only Simulation) -->
        <template v-else-if="leftTab === 'scenario'">
          <div class="gr-rail-scroll">
            <div class="gr-sandbox-rail-box">
              <div class="gr-control-group">
                <span class="gr-label">冲击传导方式</span>
                <div class="gr-seg-track two" role="group" aria-label="冲击传导方式">
                  <button
                    type="button"
                    :aria-pressed="shockKind === 'collateral'"
                    :class="{ active: shockKind === 'collateral' }"
                    @click="shockKind = 'collateral'"
                  >
                    属性假设冲击
                  </button>
                  <button
                    type="button"
                    :aria-pressed="shockKind === 'contagion'"
                    :class="{ active: shockKind === 'contagion' }"
                    @click="shockKind = 'contagion'"
                  >
                    主体违约传染
                  </button>
                </div>
              </div>

              <div class="gr-control-group">
                <span class="gr-label">快速情景预设</span>
                <select
                  v-if="simulatePresets.length > 1"
                  class="gr-scenario-preset-select"
                  aria-label="情景推演方案"
                  :value="simulatePreset?.id ?? ''"
                  @change="selectSimulatePreset(($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="preset in simulatePresets" :key="preset.id" :value="preset.id">{{ preset.label }}</option>
                </select>
                <div class="gr-scenario-stack">
                  <button
                    v-for="scenario in simulatePreset?.scenarios ?? []"
                    :key="scenario.id"
                    type="button"
                    class="gr-scenario-card"
                    :aria-pressed="activeShockPreset === scenario.id"
                    :class="{ active: activeShockPreset === scenario.id }"
                    @click="applyScenario(scenario.id)"
                  >
                    <div class="gr-sc-top">
                      <strong>{{ scenario.label }}</strong>
                      <span v-if="activeShockPreset === scenario.id" class="gr-sc-check">✓</span>
                    </div>
                    <small v-if="scenario.description">{{ scenario.description }}</small>
                  </button>
                </div>
              </div>

              <template v-if="shockKind === 'collateral'">
                <div class="gr-control-group">
                  <label class="gr-label" for="gr-sim-entity">{{ reasoningLabel('simulate', 'propertyShock', '受冲击对象') }}</label>
                  <select id="gr-sim-entity" v-model="shockEntityId" @change="syncShockPropertyForEntity">
                    <option v-for="n in numericShockCandidateNodes" :key="n.id" :value="n.id">
                      {{ n.id }} · {{ n.label }} ({{ shortTypeLabel(n.entityType) }})
                    </option>
                  </select>
                </div>

                <div class="gr-control-group">
                  <label class="gr-label" for="gr-sim-prop">{{ reasoningLabel('simulate', 'propertyLabel', '假设调整的属性') }}</label>
                  <select id="gr-sim-prop" v-model="shockPropertyKey">
                    <option v-for="prop in shockEntityNumericProps" :key="prop.key" :value="prop.key">
                      {{ prop.label }}
                    </option>
                  </select>
                </div>

                <div class="gr-control-group">
                  <div class="gr-label-line">
                    <label class="gr-label" for="gr-sim-delta">{{ reasoningLabel('simulate', 'deltaLabel', '假设变动幅度 (%)') }}</label>
                    <code class="gr-val-pill" :class="{ danger: shockDeltaPct < 0 }">
                      {{ shockDeltaPct > 0 ? `+${shockDeltaPct}%` : `${shockDeltaPct}%` }}
                    </code>
                  </div>
                  <input
                    id="gr-sim-delta"
                    v-model.number="shockDeltaPct"
                    type="range"
                    min="-80"
                    max="0"
                    step="5"
                    class="gr-range"
                  />
                  <div class="gr-range-ticks">
                    <span v-if="shockSliderPreviewText" class="gr-shock-preview-line">{{ shockSliderPreviewText }}</span>
                    <template v-else>
                      <span>-80%</span>
                      <span>-40%</span>
                      <span>0%</span>
                    </template>
                  </div>
                </div>
              </template>

              <template v-else>
                <div class="gr-control-group">
                  <label class="gr-label" for="gr-sim-contagion-source">{{ reasoningLabel('simulate', 'sourceLabel', '风险源对象') }}</label>
                  <select id="gr-sim-contagion-source" v-model="shockContagionEntityId">
                    <option v-for="n in shockSourceNodes" :key="n.id" :value="n.id">
                      {{ n.id }} · {{ n.label }} ({{ shortTypeLabel(n.entityType) }})
                    </option>
                  </select>
                </div>
                <div v-if="availableSets.length" class="gr-control-group">
                  <label class="gr-label" for="gr-sim-set">{{ reasoningLabel('simulate', 'setSourceLabel', '或按对象集批量作为风险源') }}</label>
                  <select id="gr-sim-set" v-model="shockSetKey">
                    <option value="">按上方单个风险源</option>
                    <option v-for="a in availableSets" :key="`${a.id}@${a.revision}`" :value="`${a.id}@${a.revision}`">
                      {{ a.name }} · v{{ a.revision }}
                    </option>
                  </select>
                </div>
              </template>

              <div class="gr-control-group">
                <div class="gr-label-line">
                  <span class="gr-label">{{ reasoningLabel('simulate', 'hopsLabel', '传导跳数上限') }}</span>
                  <code class="gr-val-pill">{{ shockMaxHops }} 跳</code>
                </div>
                <div class="gr-hop-grid" role="group" :aria-label="reasoningLabel('simulate', 'hopsLabel', '传导跳数上限')">
                  <button
                    v-for="h in [1, 2, 3, 4]"
                    :key="h"
                    type="button"
                    :disabled="simulatePreset?.lockedParameters?.includes('max_hops')"
                    :aria-pressed="shockMaxHops === h"
                    :class="{ active: shockMaxHops === h }"
                    @click="shockMaxHops = h"
                  >
                    {{ h }} 跳
                  </button>
                </div>
              </div>
            </div>
          </div>

          <footer class="gr-rail-footer">
            <button
              type="button"
              class="gr-primary-btn sandbox"
              :disabled="runningQuery || (shockKind === 'collateral' ? (!shockEntityId || !shockPropertyKey) : (!shockContagionEntityId && !shockSetAsset))"
              @click="executeSimulate()"
            >
              {{ runningQuery ? '正在推演…' : '▷ 运行情景推演' }}
            </button>
            <button
              v-if="simulationReport && overview.canWriteGraphs"
              type="button"
              class="gr-action-btn full-width"
              :disabled="savingGraph || runningQuery"
              @click="saveScenarioAndPersistDraft"
            >
              {{ savingGraph ? '保存中…' : currentInstance?.mine && !isViewingHistoricalRevision ? '保存情景至底稿' : '保存底稿与情景' }}
            </button>

            <div class="gr-rail-caption">
              <span>只读推演 · 不改写真实数据</span>
            </div>
          </footer>
        </template>

        </div>
      </aside>

      <!-- CENTER COLUMN: Vertex Incremental Canvas Toolbar + Directed SVG + Saved Scenarios & Evidence -->
      <div class="gr-center-stage">
        <div class="gr-canvas-area" :class="{ 'is-sandbox': isSandboxMode }">
          <!-- Explicit Amber Sandbox Boundary Banner (ONLY in Sandbox What-If Mode) -->
          <div
            v-if="isSandboxMode"
            class="gr-sandbox-banner"
            role="status"
            aria-label="情景推演警示条"
          >
            <div class="gr-sandbox-banner-text">
              <span class="gr-sandbox-dot" aria-hidden="true" />
              <strong>情景推演中 · {{ activeSandboxBannerText }}</strong>
              <span>（只读假设推演 · 零真实事实变更）</span>
            </div>
            <div class="gr-sandbox-banner-actions">
              <button
                v-if="simulationReport && overview.canWriteGraphs"
                type="button"
                class="gr-sandbox-mini-btn"
                :disabled="savingGraph || runningQuery"
                @click="saveScenarioAndPersistDraft"
              >
                {{ savingGraph ? '保存中…' : '保存情景' }}
              </button>
              <button
                type="button"
                class="gr-sandbox-mini-btn exit"
                @click="exitSandboxMode"
              >
                × 退出情景推演
              </button>
            </div>
          </div>

          <!-- Vertex-Style Incremental Canvas Action & Status Toolbar -->
          <div class="gr-canvas-toolbar" aria-label="子图增量编辑与视图工具栏">
            <div class="gr-canvas-edit-group">
              <button type="button" v-if="displayGraph.nodes.length || stageView !== 'canvas'" class="gr-primary-btn compact gr-add-btn" :disabled="runningQuery" @click="openPicker()">
                <svg class="gr-add-icon" viewBox="0 0 20 20" aria-hidden="true">
                  <path d="M10 4v12M4 10h12" />
                </svg>
                <span class="gr-add-label">＋ 添加对象</span>
              </button>
              <button
                type="button"
                class="gr-tool-pill"
                aria-label="探索关联"
                aria-haspopup="menu"
                :aria-disabled="expandUnavailableReason ? 'true' : undefined"
                :aria-describedby="verifyHint ? 'gr-verify-hint' : undefined"
                :disabled="runningQuery"
                @click="onExploreClick($event)"
              >
                探索关联 ▾
              </button>
              <span v-if="stageView === 'table'" class="gr-toolbar-count" aria-label="明细计数">
                {{ displayGraph.nodes.length }} 主体 · {{ displayGraph.edges.length }} 关系<em v-if="isGraphTruncated">已截断</em>
              </span>
              <div class="gr-undo-group" role="group" aria-label="撤销与重做">
                <button type="button" :disabled="!undoStack.length" title="撤销上一步画布变更" aria-label="撤销" @click="undoCanvas">
                  <svg viewBox="0 0 20 20" aria-hidden="true">
                    <path d="M7.2 5.4 3.4 9.2l3.8 3.8" />
                    <path d="M3.4 9.2h7.1a5 5 0 0 1 0 10h-.9" />
                  </svg>
                </button>
                <button type="button" :disabled="!redoStack.length" title="重做画布变更" aria-label="重做" @click="redoCanvas">
                  <svg viewBox="0 0 20 20" aria-hidden="true">
                    <path d="m12.8 5.4 3.8 3.8-3.8 3.8" />
                    <path d="M16.6 9.2H9.5a5 5 0 0 0 0 10h.9" />
                  </svg>
                </button>
              </div>
            </div>

            <div class="gr-verify-group" role="group" aria-label="关系查证">
              <button
                v-for="btn in toolbarButtons"
                :title="btn.label"
                :key="btn.presetId || btn.mode"
                type="button"
                class="gr-tool-pill verify"
                :class="{ active: activeMode === btn.mode && verifyButtonActive(btn) }"
                :aria-pressed="activeMode === btn.mode && verifyButtonActive(btn)"
                :aria-disabled="verifyUnavailableReason || (btn.mode === 'paths' && pathSelectionBlocked) ? 'true' : undefined"
                :aria-describedby="verifyHint ? 'gr-verify-hint' : undefined"
                :disabled="runningQuery"
                @click="onVerifyClick(btn.mode, btn.presetId)"
              >
                {{ btn.label }}
              </button>
              <button v-if="morePresets.length" ref="moreTrigger" class="gr-tool-pill verify" type="button"
                aria-haspopup="menu" :aria-expanded="verifyFoldOpen && moreOnly"
                :class="{ active: morePresets.some(p => p.id === activePresetId && p.algorithm === activeMode) }"
                @click="onVerifyFoldClick($event, true)">更多分析 ▾</button>
            </div>

            <div class="gr-verify-fold-group">
              <button
                ref="verifyFoldTrigger"
                type="button"
                class="gr-tool-pill verify-fold"
                aria-haspopup="menu"
                :aria-expanded="verifyFoldOpen ? 'true' : 'false'"
                :aria-pressed="verifyParamMode ? 'true' : 'false'"
                :class="{ active: !!verifyParamMode }"
                @click="onVerifyFoldClick"
              >
                查证 ▾
              </button>
            </div>

            <div class="gr-canvas-view-group">
              <div class="gr-view-toggle" role="group" aria-label="画布展示形式">
                <button
                  type="button"
                  aria-label="关系画布"
                  title="关系画布"
                  :aria-pressed="stageView === 'canvas'"
                  :class="{ active: stageView === 'canvas' }"
                  @click="stageView = 'canvas'"
                >
                  <svg viewBox="0 0 20 20" aria-hidden="true">
                    <rect x="2.2" y="2.2" width="6.6" height="6.6" rx="1.6" />
                    <rect x="11.2" y="2.2" width="6.6" height="6.6" rx="1.6" />
                    <rect x="2.2" y="11.2" width="6.6" height="6.6" rx="1.6" />
                    <rect x="11.2" y="11.2" width="6.6" height="6.6" rx="1.6" />
                  </svg>
                </button>
                <button
                  type="button"
                  aria-label="明细清单"
                  title="明细清单"
                  :aria-pressed="stageView === 'table'"
                  :class="{ active: stageView === 'table' }"
                  @click="stageView = 'table'"
                >
                  <svg viewBox="0 0 20 20" aria-hidden="true">
                    <path d="M3 5h14M3 10h14M3 15h14" />
                  </svg>
                </button>
              </div>
            </div>

            <div v-if="scenarioEntry" class="gr-canvas-scenario-group">
              <button
                type="button"
                class="gr-tool-pill scenario"
                :aria-pressed="isSandboxMode"
                :aria-disabled="!canvasGraph.nodes.length ? 'true' : undefined"
                :title="isSandboxMode ? `退出${scenarioEntry.label}` : canvasScenarios.length ? `底稿已存 ${canvasScenarios.length} 个情景` : scenarioEntry.label"
                @click="onScenarioToolbarClick"
              >
                {{ scenarioEntry.label }}
                <b v-if="canvasScenarios.length" class="gr-scenario-count">{{ canvasScenarios.length }}</b>
              </button>
            </div>
          </div>

          <div v-if="copilotExpansion && activeMode === 'expand'" class="gr-pb-row" role="status">
            助手展开预览 · {{ copilotExpansion.result.graph.nodes.length }} 个对象，{{ copilotExpansion.result.graph.edges.length }} 条关系
            <button type="button" class="gr-pb-btn primary" @click="mergeCopilotExpansion(copilotExpansion)">并入画布</button>
            <button type="button" class="gr-pb-btn" @click="copilotExpansion = undefined">取消预览</button>
          </div>
          <p v-if="verifyHint" id="gr-verify-hint" class="gr-verify-hint" role="status">{{ verifyHint }}</p>

          <div
            v-if="!isSandboxMode && (verifyParamMode || expandParamOpen)"
            class="gr-param-bar"
            role="region"
            :aria-label="expandParamOpen ? '展开参数' : `${verifyModeLabel}参数`"
          >
            <div v-if="expandParamOpen" class="gr-pb-row">
              <span class="gr-pb-group" role="group" aria-label="展开来源">
                <span class="gr-pb-label">来源</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="expandSourceKind === 'seeds'" :class="{ active: expandSourceKind === 'seeds' }" @click="expandSourceKind = 'seeds'">选中对象</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="expandSourceKind === 'set'" :class="{ active: expandSourceKind === 'set' }" @click="expandSourceKind = 'set'">对象集</button>
              </span>
              <span v-if="expandSourceKind === 'seeds'" class="gr-pb-field">
                <span class="gr-pb-label">起点</span>
                <span v-if="aroundMenuMulti && expandSeedChipIds.length" class="gr-pb-seed-chips">
                  <span v-for="id in expandSeedChipIds" :key="id" class="gr-pb-seed-chip">
                    {{ nodeDisplayLabel(id) }}
                    <button type="button" class="gr-pb-seed-remove" :aria-label="`移除起点 ${id}`" @click="removeExpandSeed(id)">×</button>
                  </span>
                </span>
                <code v-else class="gr-val-pill" aria-label="展开起点">{{ expandParamSeedText }}</code>
              </span>
              <label v-else class="gr-pb-field">
                <span class="gr-pb-label">对象集</span>
                <select id="gr-pb-expand-set" v-model="selectedSetKey">
                  <option value="">请选择对象集…</option>
                  <option v-for="a in availableSets" :key="`${a.id}@${a.revision}`" :value="`${a.id}@${a.revision}`">
                    {{ a.name }} · v{{ a.revision }} ({{ entityTypeLabel(a.output) }})
                  </option>
                </select>
              </label>
              <span class="gr-pb-group" role="group" aria-label="展开跳数上限">
                <span class="gr-pb-label">跳数</span>
                <button v-for="h in [1, 2, 3, 4]" :key="h" type="button" class="gr-pb-chip" :aria-pressed="maxHops === h" :class="{ active: maxHops === h }" @click="maxHops = h">{{ h }}</button>
              </span>
              <span class="gr-pb-group gr-pb-relations" role="group" aria-label="关系">
                <span class="gr-pb-label">关系</span>
                <label v-for="rel in relationCatalog" :key="rel.key" class="gr-pb-rel">
                  <input v-model="selectedRelations" type="checkbox" :value="rel.key" />
                  <span>{{ rel.label || rel.key }}</span>
                </label>
              </span>
              <span class="gr-pb-group" role="group" aria-label="画布合成策略">
                <span class="gr-pb-label">方式</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="expandMergeIntoCanvas" :class="{ active: expandMergeIntoCanvas }" @click="expandMergeIntoCanvas = true">并入画布</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="!expandMergeIntoCanvas" :class="{ active: !expandMergeIntoCanvas }" @click="expandMergeIntoCanvas = false">按条件重绘</button>
              </span>
              <span class="gr-pb-actions gr-pb-expand-actions">
                <button type="button" class="gr-pb-btn primary" :disabled="runningQuery || !selectedRelations.length || (expandSourceKind === 'set' ? !selectedSetAsset : !expandRequestSeedIds.length)" @click="executeExpand">▷ 展开</button>
                <button type="button" class="gr-pb-btn" aria-label="关闭探索参数" @click="expandParamOpen = false">×</button>
              </span>
            </div>
            <div v-else-if="verifyParamMode === 'paths'" class="gr-pb-row gr-pb-path">
              <label class="gr-pb-field">
                <span class="gr-pb-label">起点</span>
                <span class="gr-pb-combo">
                  <input
                    id="gr-pb-path-source"
                    :value="searchFields.pathSource.query"
                    placeholder="搜索或点选对象"
                    :title="searchFields.pathSource.query"
                    type="text"
                    role="combobox"
                    aria-label="起点"
                    aria-autocomplete="list"
                    :aria-expanded="searchFields.pathSource.open && searchFields.pathSource.results.length > 0"
                    @input="onComboInput('pathSource', ($event.target as HTMLInputElement).value)"
                    @focus="onComboFocus('pathSource')"
                    @keydown="onComboKeydown('pathSource', $event)"
                    @blur="onComboBlur('pathSource')"
                  />
                  <ul v-if="searchFields.pathSource.open && searchFields.pathSource.results.length" class="gr-pb-listbox" role="listbox">
                    <li
                      v-for="(n, i) in searchFields.pathSource.results"
                      :key="n.id"
                      role="option"
                      :aria-selected="i === searchFields.pathSource.activeIndex"
                      :class="{ active: i === searchFields.pathSource.activeIndex }"
                      @click.prevent="selectComboNode('pathSource', n)"
                    >
                      {{ n.id }} · {{ n.label }}
                    </li>
                  </ul>
                </span>
              </label>
              <button type="button" class="gr-pb-icon" aria-label="交换起终点" title="交换起终点" @click="swapPathEndpoints">⇅</button>
              <label class="gr-pb-field">
                <span class="gr-pb-label">终点</span>
                <span class="gr-pb-combo">
                  <input
                    id="gr-pb-path-target"
                    :value="searchFields.pathTarget.query"
                    placeholder="搜索或点选对象"
                    :title="searchFields.pathTarget.query"
                    type="text"
                    role="combobox"
                    aria-label="终点"
                    aria-autocomplete="list"
                    :aria-expanded="searchFields.pathTarget.open && searchFields.pathTarget.results.length > 0"
                    @input="onComboInput('pathTarget', ($event.target as HTMLInputElement).value)"
                    @focus="onComboFocus('pathTarget')"
                    @keydown="onComboKeydown('pathTarget', $event)"
                    @blur="onComboBlur('pathTarget')"
                  />
                  <ul v-if="searchFields.pathTarget.open && searchFields.pathTarget.results.length" class="gr-pb-listbox" role="listbox">
                    <li
                      v-for="(n, i) in searchFields.pathTarget.results"
                      :key="n.id"
                      role="option"
                      :aria-selected="i === searchFields.pathTarget.activeIndex"
                      :class="{ active: i === searchFields.pathTarget.activeIndex }"
                      @click.prevent="selectComboNode('pathTarget', n)"
                    >
                      {{ n.id }} · {{ n.label }}
                    </li>
                  </ul>
                </span>
              </label>
              <span class="gr-pb-group gr-path-steps" role="group" aria-label="跳数">
                <span class="gr-pb-label">跳数</span>
                <button v-for="h in [2, 3, 4, 5]" :key="h" type="button" class="gr-pb-chip" :aria-pressed="pathMaxHops === h" :class="{ active: pathMaxHops === h }" @click="pathMaxHops = h">{{ h }}</button>
              </span>
              <select v-model="pathMaxHops" class="gr-path-compact" aria-label="跳数">
                <option v-for="h in [2, 3, 4, 5]" :key="h" :value="h">{{ h }} 跳</option>
              </select>
              <span class="gr-pb-group gr-path-steps" role="group" aria-label="方向">
                <span class="gr-pb-label">方向</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="pathDirection === 'both'" :class="{ active: pathDirection === 'both' }" @click="pathDirection = 'both'">双向</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="pathDirection === 'outbound'" :class="{ active: pathDirection === 'outbound' }" @click="pathDirection = 'outbound'">正向</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="pathDirection === 'inbound'" :class="{ active: pathDirection === 'inbound' }" @click="pathDirection = 'inbound'">反向</button>
              </span>
              <select v-model="pathDirection" class="gr-path-compact" aria-label="方向">
                <option value="both">双向</option>
                <option value="outbound">正向</option>
                <option value="inbound">反向</option>
              </select>
              <GraphRelationPicker v-model="pathRelations" :relations="relationCatalog" />
              <span class="gr-pb-group gr-path-scope" role="group" aria-label="查询数据范围">
                <span class="gr-pb-label">数据范围</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="!queryWithinSubgraph" :class="{ active: !queryWithinSubgraph }" @click="setQueryScope(false)">全库</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="queryWithinSubgraph" :class="{ active: queryWithinSubgraph }" @click="setQueryScope(true)">仅画布对象</button>
              </span>
              <select
                class="gr-path-compact gr-path-scope-select"
                aria-label="查询数据范围"
                :value="queryWithinSubgraph ? 'canvas' : 'all'"
                @change="setQueryScope(($event.target as HTMLSelectElement).value === 'canvas')"
              >
                <option value="all">全库</option>
                <option value="canvas">仅画布对象</option>
              </select>
            </div>

            <div v-else-if="verifyParamMode === 'penetrate'" class="gr-pb-row">
              <label class="gr-pb-field">
                <span class="gr-pb-label">{{ traceTargetLabel }}</span>
                <span class="gr-pb-combo">
                  <input
                    id="gr-pb-pen-target"
                    :value="searchFields.penTarget.query"
                    type="text"
                    role="combobox"
                    :aria-label="traceTargetLabel"
                    aria-autocomplete="list"
                    :aria-expanded="searchFields.penTarget.open && searchFields.penTarget.results.length > 0"
                    @input="onComboInput('penTarget', ($event.target as HTMLInputElement).value)"
                    @focus="onComboFocus('penTarget')"
                    @keydown="onComboKeydown('penTarget', $event)"
                    @blur="onComboBlur('penTarget')"
                  />
                  <ul v-if="searchFields.penTarget.open && searchFields.penTarget.results.length" class="gr-pb-listbox" role="listbox">
                    <li
                      v-for="(n, i) in searchFields.penTarget.results"
                      :key="n.id"
                      role="option"
                      :aria-selected="i === searchFields.penTarget.activeIndex"
                      :class="{ active: i === searchFields.penTarget.activeIndex }"
                      @click.prevent="selectComboNode('penTarget', n)"
                    >
                      {{ n.id }} · {{ n.label }}
                    </li>
                  </ul>
                </span>
              </label>
              <label class="gr-pb-field narrow">
                <span class="gr-pb-label">认定阈值 (%)</span>
                <input
                  id="gr-pb-pen-threshold"
                  v-model.number="penetrateThresholdPct"
                  :disabled="traceLocks.includes('threshold_bps')"
                  type="number"
                  min="1"
                  max="100"
                  step="0.5"
                  class="gr-pb-number"
                />
              </label>
              <span class="gr-pb-group" role="group" aria-label="最大层级">
                <span class="gr-pb-label">层级</span>
                <button v-for="h in [2, 3, 4, 5]" :key="h" type="button" class="gr-pb-chip" :disabled="traceLocks.includes('max_hops')" :aria-pressed="penetrateMaxHops === h" :class="{ active: penetrateMaxHops === h }" @click="penetrateMaxHops = h">{{ h }}</button>
              </span>
              <span class="gr-pb-group" role="group" aria-label="查询数据范围">
                <span class="gr-pb-label">数据范围</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="!queryWithinSubgraph" :class="{ active: !queryWithinSubgraph }" @click="setQueryScope(false)">全库</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="queryWithinSubgraph" :class="{ active: queryWithinSubgraph }" @click="setQueryScope(true)">仅画布对象</button>
              </span>
            </div>

            <div v-else class="gr-pb-row">
              <label v-if="cycleVariants.length > 1 && !cycleLocks.includes('relations')" class="gr-pb-field narrow">
                <span class="gr-pb-label">预设</span>
                <select id="gr-pb-cycle-preset" :value="activeCyclePreset" @change="selectCyclePreset(($event.target as HTMLSelectElement).value)">
                  <option v-for="variant in cycleVariants" :key="variant.id" :value="variant.id">{{ variant.label }}</option>
                </select>
              </label>
              <span class="gr-pb-group" role="group" aria-label="最大节点数">
                <span class="gr-pb-label">节点数</span>
                <button v-for="h in [3, 4, 5, 6]" :key="h" type="button" class="gr-pb-chip" :disabled="cycleLocks.includes('max_hops')" :aria-pressed="cycleMaxLen === h" :class="{ active: cycleMaxLen === h }" @click="cycleMaxLen = h">{{ h }}</button>
              </span>
              <span class="gr-pb-group gr-pb-relations" role="group" aria-label="关系">
                <span class="gr-pb-label">关系</span>
                <label v-for="rel in relationCatalog" :key="rel.key" class="gr-pb-rel">
                  <input
                    type="checkbox"
                    :value="rel.key"
                    :disabled="cycleLocks.includes('relations')"
                    :checked="cycleRelations.includes(rel.key)"
                    @change="toggleCycleRelation(rel.key, ($event.target as HTMLInputElement).checked)"
                  />
                  <span>{{ rel.label || rel.key }}</span>
                </label>
              </span>
              <span class="gr-pb-group" role="group" aria-label="查询数据范围">
                <span class="gr-pb-label">数据范围</span>
                <button type="button" class="gr-pb-chip" :aria-pressed="!queryWithinSubgraph" :class="{ active: !queryWithinSubgraph }" @click="setQueryScope(false)">全库</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="queryWithinSubgraph" :class="{ active: queryWithinSubgraph }" @click="setQueryScope(true)">仅画布对象</button>
              </span>
              <span class="gr-pb-group" role="group" aria-label="闭环范围">
                <span class="gr-pb-label">闭环筛选</span>
                <button type="button" class="gr-pb-chip" :disabled="!cycleAnchorId" :aria-pressed="cycleScope === 'anchor'" :class="{ active: cycleScope === 'anchor' }" @click="cycleScope = 'anchor'; selectedCycleIndex = 0">仅看选中主体相关</button>
                <button type="button" class="gr-pb-chip" :aria-pressed="cycleScope === 'all'" :class="{ active: cycleScope === 'all' }" @click="cycleScope = 'all'; selectedCycleIndex = 0">全部闭环</button>
              </span>
            </div>

            <div v-if="!expandParamOpen && verifyParamMode" class="gr-pb-picking" :class="{ 'is-idle': !picking }">
              <span role="status">{{ pickingHintText }}</span>
              <button v-if="picking" type="button" class="gr-pb-btn" @click="cancelPicking">取消选点</button>
            </div>

            <div v-if="!expandParamOpen && verifyParamMode" class="gr-pb-actions">
              <span v-if="currentVerifyHasResult && currentVerifyParamsDirty" class="gr-pb-dirty">● 参数已修改，未生效</span>
              <span v-if="verifyParamMode === 'cycles' && modeResponses.cycles?.truncated" class="gr-pb-trunc" role="status">闭环结果已截断</span>
              <button
                v-if="verifyParamMode === 'paths'"
                type="button"
                class="gr-pb-btn"
                :disabled="runningQuery"
                @click="reselectPathEndpoints"
              >
                重新选点
              </button>
              <button
                type="button"
                class="gr-pb-btn"
                :disabled="recomputeDisabled"
                @click="recomputeCurrent"
              >
                重新计算
              </button>
              <button
                v-if="currentVerifyUnmergedCount > 0"
                type="button"
                class="gr-pb-btn primary"
                @click="mergeCurrentVerifyResultIntoCanvas"
              >
                并入底稿（{{ currentVerifyUnmergedCount }}）
              </button>
              <button type="button" class="gr-pb-btn" @click="exitToFactCanvas">返回画布</button>
            </div>
          </div>

          <div v-if="showBulkSelectionBar" class="gr-bulk-bar" role="region" aria-label="多选操作">
            <span class="gr-bulk-count">已选 {{ selectionIds.length }} 个对象</span>
            <button v-if="!isSandboxMode" type="button" class="gr-bulk-btn" @click="removeSelectionFromSubgraph">移出子图</button>
            <button v-if="overview?.canWriteSets" type="button" class="gr-bulk-btn" @click="saveSelectionAsObjectSet">另存为对象集</button>
            <button type="button" class="gr-bulk-btn" @click="clearNodeSelection">取消选择</button>
            <button type="button" class="gr-bulk-close" aria-label="关闭多选操作条" @click="dismissBulkBar">×</button>
          </div>

          <div v-if="activeWarnings.length" class="gr-canvas-warnings" role="status">
            <span v-for="(w, idx) in activeWarnings" :key="idx">⚠ {{ w }}</span>
          </div>

          <!-- Interactive Draggable SVG Directed Graph Viewport (pan background + wheel zoom + drag nodes) -->
          <div
            v-if="stageView === 'canvas'"
            class="gr-svg-scroll"
            :class="{ panning: isPanningCanvas, 'node-dragging': Boolean(draggingNodeId), 'is-picking': Boolean(picking) }"
            aria-label="有向关系推演图谱"
            @pointerdown="onCanvasPointerDown"
            @pointermove="onCanvasPointerMove"
            @pointerup="onCanvasPointerUp"
            @pointercancel="onCanvasPointerUp"
            @wheel.prevent="onCanvasWheel"
          >
            <div v-if="!displayGraph.nodes.length" class="gr-empty-canvas" @pointerdown.stop>
              <div class="gr-empty-card">
                <h3>开始图谱探索</h3>
                <p>添加对象或对象集，再从节点展开关联。</p>
                <div class="gr-empty-actions">
                  <button type="button" class="gr-primary-btn" :disabled="runningQuery" @click="openPicker()">＋ 添加对象</button>
                </div>
                <div v-if="quickRootCandidates.length" class="gr-empty-seeds">
                  <span>快速开始</span>
                  <button
                    v-for="cand in quickRootCandidates"
                    :key="cand.id"
                    type="button"
                    class="gr-seed-quick-chip"
                    :disabled="runningQuery" @click="addObjects([cand])"
                  >
                    <i :style="{ background: entityColor(cand.entityType) }" /> {{ cand.label }}
                  </button>
                </div>
              </div>
            </div>

            <svg
              v-else
              ref="svgRef"
              class="gr-svg"
              preserveAspectRatio="xMidYMid meet"
              :viewBox="svgViewBox"
              role="group"
              aria-label="实例与关系推演拓扑图"
            >
              <defs>
                <marker id="gr-arrow-default" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.2" markerHeight="6.2" orient="auto-start-reverse">
                  <path d="M 0 1.2 L 9 5 L 0 8.8 z" fill="#64748b" />
                </marker>
                <marker id="gr-arrow-path" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.8" markerHeight="6.8" orient="auto-start-reverse">
                  <path d="M 0 1.2 L 9 5 L 0 8.8 z" fill="#2563eb" />
                </marker>
                <marker id="gr-arrow-cycle" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.8" markerHeight="6.8" orient="auto-start-reverse">
                  <path d="M 0 1.2 L 9 5 L 0 8.8 z" fill="#ba1a1a" />
                </marker>
                <marker id="gr-arrow-danger" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.8" markerHeight="6.8" orient="auto-start-reverse">
                  <path d="M 0 1.2 L 9 5 L 0 8.8 z" fill="#d97706" />
                </marker>
              </defs>

              <!-- Edges Layer -->
              <g class="gr-edges-layer">
                <g
                  v-for="edge in layoutGraph.edges"
                  :key="edge.id"
                  class="gr-edge-group"
                  :class="[`tone-${edge.tone}`, { dimmed: edge.dimmed, 'is-preview': edge.isPreview }]"
                >
                  <path
                    :d="edge.pathD"
                    fill="none"
                    :stroke="edgeStroke(edge.tone)"
                    :stroke-width="edge.tone === 'default' ? 1.45 : 2.15"
                    :stroke-dasharray="edge.isPreview ? '4,3' : edge.dashed ? '5,4' : undefined"
                    :marker-end="`url(#gr-arrow-${edge.tone})`"
                  />
                  <g v-if="edge.badgeText && !edge.dimmed" :transform="`translate(${edge.labelX}, ${edge.labelY})`">
                    <rect
                      :x="-edge.badgeWidth / 2"
                      y="-10"
                      :width="edge.badgeWidth"
                      height="20"
                      rx="10"
                      class="gr-edge-pill-bg"
                      :stroke="edgePillBorder(edge.tone)"
                    />
                    <text
                      text-anchor="middle"
                      dominant-baseline="central"
                      class="gr-edge-pill-text"
                      :fill="edgePillText(edge.tone)"
                    >
                      {{ edge.badgeText }}
                    </text>
                  </g>
                </g>
              </g>

              <!-- Nodes Layer: Clean Two-Line Fact Cards + Micro Indicators + Sandbox/Diagnostic Delta Capsules -->
              <g class="gr-nodes-layer">
                <g
                  v-for="node in layoutGraph.nodes"
                  :key="node.id"
                  :data-node-id="node.id"
                  class="gr-node-card"
                  :class="{
                    selected: selectionIdSet.has(node.id),
                    primary: selectedNodeId === node.id,
                    dimmed: node.dimmed,
                    dragging: draggingNodeId === node.id,
                    'is-preview': node.isPreview
                  }"
                  :transform="`translate(${node.x - NODE_W / 2}, ${node.y - NODE_H / 2})`"
                  tabindex="0"
                  role="button"
                  :aria-label="`选择或拖拽节点 ${node.id} ${node.label}`"
                  @pointerdown.stop="onNodePointerDown($event, node)"
                  @click.stop="onNodeClick(node.id, $event)"
                  @contextmenu.prevent.stop="showAround($event, node.id)"
                  @keydown.enter.prevent="onNodeKeyActivate(node.id, $event)"
                  @keydown.space.prevent="onNodeKeyActivate(node.id, $event)"
                >
                  <title>{{ node.id }} · {{ node.label }}{{ node.isPreview ? '（待并入预览）' : '' }}</title>
                  <rect
                    v-if="selectionIdSet.has(node.id)"
                    x="-2.5"
                    y="-2.5"
                    :width="NODE_W + 5"
                    :height="NODE_H + 5"
                    rx="7"
                    fill="none"
                    :stroke="selectedNodeId === node.id ? 'rgba(33, 86, 194, 0.18)' : 'rgba(33, 86, 194, 0.12)'"
                    :stroke-width="selectedNodeId === node.id ? 3 : 2.5"
                  />
                  <rect
                    :width="NODE_W"
                    :height="NODE_H"
                    rx="5"
                    class="gr-node-rect"
                    :stroke="nodeBorderColor(node)"
                    :stroke-width="selectedNodeId === node.id ? 1.8 : selectionIdSet.has(node.id) ? 1.4 : node.highlighted || node.isPreview ? 1.5 : 1"
                    :stroke-dasharray="node.isPreview ? '5,3' : isSandboxMode && node.highlighted ? '4,2' : undefined"
                  />
                  <rect
                    x="0.5"
                    y="1"
                    width="3.2"
                    :height="NODE_H - 2"
                    rx="1.5"
                    :fill="entityColor(node.entityType)"
                  />
                  <text x="12" y="22" class="gr-node-title">{{ truncateText(node.label, 12) }}</text>
                  <text x="12" y="40" class="gr-node-subtitle">{{ truncateText(node.subtitle, 21) }}</text>

                  <!-- Micro Note Indicator (Replaces bulky yellow sticky note underneath node) -->
                  <g
                    v-if="node.annotationText"
                    class="gr-node-note-icon"
                    :transform="`translate(${node.riskDotColor && showRiskMarkers ? NODE_W - 28 : NODE_W - 16}, 15.5)`"
                  >
                    <title>研判批注：{{ node.annotationText }}</title>
                    <rect x="-5.5" y="-5.5" width="11" height="11" rx="2" fill="#fffbeb" stroke="#fcd34d" />
                    <path d="M-2.8 -1.5h5.6M-2.8 1.5h3.8" stroke="#b45309" stroke-width="1.1" stroke-linecap="round" />
                  </g>

                  <!-- Micro Risk Dot Indicator (Replaces text plaster pill in Fact Mode) -->
                  <circle
                    v-if="showRiskMarkers && node.riskDotColor"
                    :cx="NODE_W - 12"
                    cy="15.5"
                    r="4.2"
                    class="gr-node-risk-dot"
                    :fill="node.riskDotColor"
                  >
                    <title>{{ node.primaryBadge || '命中风险规则' }}</title>
                  </circle>

                  <!-- Analytical Focus or Sandbox Before->After Delta Capsule (NEVER rendered in default Fact Mode) -->
                  <g v-if="node.badge" class="gr-node-delta-pill" :transform="`translate(${NODE_W}, -19)`">
                    <rect
                      :x="-node.badgeWidth"
                      y="0"
                      :width="node.badgeWidth"
                      height="17"
                      rx="4"
                      :fill="statusBadgeBg(node.statusTone)"
                      :stroke="statusBadgeStroke(node.statusTone)"
                      :stroke-dasharray="isSandboxMode ? '3,2' : undefined"
                    />
                    <text
                      :x="-node.badgeWidth / 2"
                      y="9"
                      text-anchor="middle"
                      dominant-baseline="central"
                      class="gr-node-status-text"
                      :fill="statusBadgeText(node.statusTone)"
                    >
                      {{ node.badge }}
                    </text>
                  </g>

                  <g
                    v-if="node.isPreview"
                    class="gr-node-preview-tag"
                    :transform="`translate(${NODE_W - 44}, ${NODE_H - 18})`"
                  >
                    <rect width="38" height="14" rx="3" />
                    <text x="19" y="7.2" text-anchor="middle" dominant-baseline="central">待并入</text>
                  </g>

                  <g
                    v-if="picking?.mode === 'paths' && pathSourceId === node.id"
                    class="gr-node-pick-origin"
                    :transform="`translate(${NODE_W - 16}, ${NODE_H - 15})`"
                  >
                    <title>路径起点</title>
                    <circle r="9" fill="#2156c2" />
                    <text text-anchor="middle" dominant-baseline="central" fill="#ffffff" font-size="10" font-weight="700">起</text>
                  </g>
                </g>
              </g>
            </svg>
          </div>

          <!-- Entity List Alternative View -->
          <div v-else class="gr-node-table-scroll" aria-label="当前子图明细清单">
            <table class="gr-table">
              <thead>
                <tr>
                  <th>主体名称</th>
                  <th>编码</th>
                  <th>对象类型</th>
                  <th>核心事实指标</th>
                  <th>规则核验</th>
                  <th>研判批注</th>
                  <th class="num">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="n in displayGraph.nodes"
                  :key="n.id"
                  :class="{ selected: selectedNodeId === n.id }"
                  tabindex="0"
                  @click="selectNode(n.id)"
                  @keydown.enter.prevent="selectNode(n.id)"
                >
                  <td>
                    <strong>{{ n.label }}</strong>
                    <span v-if="!canvasNodeIdSet.has(n.id)" class="gr-badge warn gr-inline-preview-pill">待并入</span>
                  </td>
                  <td><code class="pk-code">{{ n.id }}</code></td>
                  <td>{{ entityTypeLabel(n.entityType) }}</td>
                  <td class="mono">{{ conciseNodeFactMetric(n) || '—' }}</td>
                  <td>
                    <span v-if="n.riskStatus === 'violation'" class="gr-badge danger">{{ n.primaryBadge || '规则阻断' }}</span>
                    <span v-else-if="n.riskStatus === 'missing_evidence'" class="gr-badge warn">待补证据</span>
                    <span v-else class="gr-badge safe">核验通过</span>
                  </td>
                  <td>{{ annotationByNodeId(n.id)?.label || '—' }}</td>
                  <td class="num">
                    <button type="button" class="gr-text-btn" @click.stop="openAroundForNode($event, n.id)">
                      增量展开
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Bottom Floating Compact Legend Bar -->
          <footer v-if="stageView === 'canvas' && displayGraph.nodes.length" class="gr-legend-bar" aria-label="图例">
            <div class="gr-legend-items">
              <span v-for="et in legendEntityTypes" :key="et.key" class="gr-legend-item">
                <i class="dot" :style="{ background: entityColor(et.key) }" />
                {{ et.label }} ({{ et.count }})
              </span>
              <span class="gr-legend-item">
                <i class="line dashed" />
                对外担保 / 互保环
              </span>
              <span class="gr-legend-item">
                <i class="line solid" />
                实控 / 授信关联
              </span>
            </div>
            <div class="gr-legend-right">
              <span class="gr-legend-tip">空白处拖拽平移 · 滚轮缩放 · 节点按住可自由拖拽</span>
              <div class="gr-legend-actions">
                <div v-if="displayGraph.nodes.length" class="gr-stats-pill">
                  <span><strong>{{ displayGraph.nodes.length }}</strong> 主体</span>
                  <i>·</i>
                  <span><strong>{{ displayGraph.edges.length }}</strong> 关系</span>
                  <template v-if="isSandboxMode && currentModeResponse?.simulation">
                    <i>·</i>
                    <span class="breach-stat">红线突破 <strong>{{ redlineBreachCount }}</strong></span>
                  </template>
                  <span v-if="isGraphTruncated" class="trunc-stat">已截断</span>
                </div>
                <button
                  v-if="stageView === 'canvas' && displayGraph.nodes.length && !isSandboxMode"
                  type="button"
                  class="gr-risk-toggle"
                  :class="{ active: showRiskMarkers }"
                  :aria-pressed="showRiskMarkers"
                  @click="showRiskMarkers = !showRiskMarkers"
                >
                  <i aria-hidden="true" />
                  风险角标
                </button>
                <div v-if="stageView === 'canvas' && displayGraph.nodes.length" class="gr-zoom-pill">
                  <button type="button" aria-label="缩小画布" @click="adjustZoom(-0.15)">−</button>
                  <button type="button" aria-label="重置画布缩放与平移" @click="resetCanvasViewport">
                    {{ Math.round(zoom * 100) }}%
                  </button>
                  <button type="button" aria-label="放大画布" @click="adjustZoom(0.15)">＋</button>
                  <button type="button" title="居中复位画布与节点排布" aria-label="复位画布视图" @click="resetCanvasAndLayout">
                    ⊡ 复位
                  </button>
                </div>
              </div>
            </div>
          </footer>
        </div>

        <!-- Draggable Horizontal Splitter Between Graph Preview Canvas & Fixed-Height Bottom Table -->
        <div
          v-show="displayGraph.nodes.length || activeMode !== 'expand'"
          class="gr-split-resizer"
          :class="{ resizing: isResizingSplit }"
          role="separator"
          aria-orientation="horizontal"
          aria-label="上下拖拽调整底部明细面板高度"
          title="上下拖拽调整图谱预览与底部明细高度（双击复位）"
          @pointerdown="onSplitterPointerDown"
          @dblclick="resetSplitterHeight"
        >
          <span class="gr-split-grip" aria-hidden="true" />
          <span class="gr-split-hint">拖拽调整高度</span>
          <button
            type="button"
            class="gr-split-collapse-btn"
            @pointerdown.stop
            @click.stop="resultsCollapsed = !resultsCollapsed"
          >
            {{ resultsCollapsed ? `▲ 展开关系明细表（${displayGraph.edges.length} 条已核事实关系）` : '▼ 收起明细' }}
          </button>
        </div>

        <!-- Bottom Half: Fixed-Height Scrollable Evidence Panel (Sandbox Scenarios Strip strictly isolated to Sandbox Mode) -->
        <section
          v-show="displayGraph.nodes.length || activeMode !== 'expand'"
          id="gr-results-panel"
          class="gr-results"
          :class="{ collapsed: resultsCollapsed, 'sandbox-results': isSandboxMode }"
          :style="{ '--gr-results-h': resultsCollapsed ? '0px' : `${resultsPanelHeight}px` }"
          role="region"
          :aria-label="resultPanelTitle"
        >
          <!-- Saved Subgraph Scenarios Pill Bar (STRICTLY ONLY in Sandbox What-If Mode) -->
          <div v-if="isSandboxMode" class="gr-scenarios-strip" aria-label="底稿已存情景">
            <span class="gr-scenarios-label">已存情景：</span>
            <span
              v-for="(sc, idx) in canvasScenarios"
              :key="sc.id"
              class="gr-scenario-pill-group"
              :class="{ active: activeSavedScenarioId === sc.id }"
            >
              <button
                type="button"
                class="gr-scenario-pill"
                :class="{ active: activeSavedScenarioId === sc.id }"
                @click="runSavedScenario(sc)"
              >
                情景 {{ idx + 1 }}：{{ sc.name }}
                <em v-if="staleScenarioIds.includes(sc.id)" class="gr-scen-subtag stale">失效</em>
                <em v-else-if="sc.actionSimulation" class="gr-scen-subtag act">含行动</em>
              </button>
              <button
                v-if="overview.canWriteGraphs"
                type="button"
                class="gr-scenario-remove-btn"
                :aria-label="`移除情景 ${sc.name}`"
                title="移除此情景"
                @click="removeSavedScenario(sc.id)"
              >
                ×
              </button>
            </span>
            <button
              v-if="simulationReport && overview.canWriteGraphs && activeSavedScenarioId && activeScenarioNeedsUpdate"
              type="button"
              class="gr-scenario-add-btn update"
              :disabled="savingGraph || runningQuery"
              @click="updateActiveScenarioInDraft"
            >
              更新当前情景
            </button>
            <button
              v-if="simulationReport && overview.canWriteGraphs"
              type="button"
              class="gr-scenario-add-btn"
              :disabled="savingGraph || runningQuery"
              @click="stageNewScenarioInDraft"
            >
              ＋ 加入情景列表
            </button>
            <button
              v-if="overview.canWriteGraphs && (isCanvasDirty || simulationReport)"
              type="button"
              class="gr-primary-btn compact gr-save-all-scenarios-btn"
              :disabled="savingGraph || runningQuery"
              @click="saveScenarioAndPersistDraft"
            >
              {{ savingGraph ? '保存中…' : '一次保存全部情景' }}
            </button>
          </div>

          <!-- Mutual Guarantee Loop Risk Amplification Strip -->
          <div
            v-if="activeMode === 'simulate' && simulationReport?.cycleAmplified"
            class="gr-cycle-alert"
            role="alert"
          >
            <div class="gr-cycle-alert-text">
              <span class="warn-glyph" aria-hidden="true">⚠</span>
              <code v-if="cycleAlertNodes.length">
                {{ cycleAlertNodes.join(' ⇄ ') }}
              </code>
              <span>{{ reasoningLabel('simulate', 'cycleBanner', '受影响对象之间存在闭环，风险将在环内循环放大') }}</span>
            </div>
            <span class="gr-solid-danger-tag">高风险闭环</span>
          </div>

          <div ref="resultsBody" class="gr-results-body">
            <!-- Mode: Paths -->
            <template v-if="activeMode === 'paths'">
              <header class="gr-results-head">
                <div>
                  <h3>多跳路径检出清单</h3>
                  <small>点击任一路径可在上方拓扑画布高亮完整传导链条</small>
                </div>
                <div class="gr-head-actions">
                  <span class="gr-meta-pill scope-pill" data-testid="verify-scope-badge">{{ executedVerifyScopeLabel('paths') }}</span>
                  <span class="gr-meta-pill" :class="{ warn: currentModeResponse?.truncated }">
                    <template v-if="currentModeResponse?.truncated && !pathResults.length">结果不完整</template>
                    <template v-else>{{ currentModeResponse?.truncated ? '已返回 ' : '' }}{{ pathResults.length }} 条路径</template>
                  </span>
                  <button v-if="shortestOnly" type="button" class="gr-action-btn compact" @click="shortestOnly = false">
                    查看全部 {{ modeResponses.paths?.paths.length }} 条
                  </button>
                  <button
                    v-if="pathUnmergedCount > 0"
                    type="button"
                    class="gr-action-btn compact"
                    @click="mergeVerifyResultIntoCanvas('paths')"
                  >
                    并入底稿（{{ pathUnmergedCount }}）
                  </button>
                </div>
              </header>

              <p v-if="!pathResults.length" class="gr-empty-note">
                {{ currentModeResponse?.truncated ? '结果不完整，无法判断是否存在路径。' : currentModeResponse ? '在指定跳数与方向约束下未找到连通路径。' : '选择起终点并点击画布工具条「查找路径」枚举全部有效关联链。' }}
              </p>
              <div v-else class="gr-card-list">
                <article
                  v-for="(p, idx) in pathResults"
                  :key="idx"
                  class="gr-result-card clickable"
                  :class="{ active: selectedPathIndex === idx }"
                  tabindex="0"
                  @click="selectedPathIndex = idx"
                  @keydown.enter.prevent="selectedPathIndex = idx"
                >
                  <div class="gr-result-top">
                    <strong>路径 #{{ idx + 1 }} · {{ p.hops }} 跳</strong>
                  </div>
                  <div class="gr-chain-flow">
                    <template v-for="(nid, nIdx) in p.nodeIds" :key="`${nid}-${nIdx}`">
                      <button type="button" class="gr-chain-node" @click.stop="selectNode(nid)">
                        {{ nid }} ({{ nodeLabelById(nid) }})
                      </button>
                      <span v-if="nIdx < p.nodeIds.length - 1" class="gr-chain-arrow">
                        {{ chainArrow(nid, p.edgeIds?.[nIdx]) }}
                      </span>
                    </template>
                  </div>
                  <p v-if="p.summary" class="gr-card-summary">{{ p.summary }}</p>
                </article>
              </div>
            </template>

            <!-- Mode: Cycles -->
            <template v-else-if="activeMode === 'cycles'">
              <header class="gr-results-head">
                <div>
                  <h3>{{ reasoningLabel('cycles', 'title', `${reasoningPresetFor('cycles')?.label ?? ''}检出结果`) }}</h3>
                  <small>{{ reasoningLabel('cycles', 'subtitle', '自动按环内最小单笔计量值估计风险下界，消除重复旋转环') }}</small>
                </div>
                <div class="gr-head-actions">
                  <span class="gr-meta-pill scope-pill" data-testid="verify-scope-badge">{{ executedVerifyScopeLabel('cycles') }}</span>
                  <span class="gr-meta-pill" :class="{ warn: currentModeResponse?.truncated || visibleCycleResults.length > 0 }">
                    <template v-if="currentModeResponse?.truncated && !visibleCycleResults.length">结果不完整</template>
                    <template v-else>{{ currentModeResponse?.truncated ? '已返回 ' : '' }}{{ visibleCycleResults.length }} {{ reasoningLabel('cycles', 'unit', '个闭环') }}</template>
                  </span>
                  <button
                    v-if="cycleUnmergedCount > 0"
                    type="button"
                    class="gr-action-btn compact"
                    @click="mergeVerifyResultIntoCanvas('cycles')"
                  >
                    并入底稿（{{ cycleUnmergedCount }}）
                  </button>
                  <button
                    v-if="overview.canWriteSets && activeCycle"
                    type="button"
                    class="gr-action-btn compact"
                    @click="openExportBar('cycle')"
                  >
                    {{ reasoningLabel('cycles', 'export', '另存环内对象为对象集') }}
                  </button>
                </div>
              </header>

              <p v-if="!visibleCycleResults.length" class="gr-empty-note">
                {{ currentModeResponse?.truncated ? '结果不完整，无法排除闭环。' : currentModeResponse ? reasoningLabel('cycles', 'emptyResult', '所选关系类型下未检出有向闭环。') : reasoningLabel('cycles', 'emptyIdle', `点击画布工具条「${reasoningPresetFor('cycles')?.label ?? ''}」检出所选关系下的有向闭环。`) }}
              </p>
              <div v-else class="gr-card-list">
                <article
                  v-for="(c, idx) in visibleCycleResults"
                  :key="idx"
                  class="gr-result-card clickable warn-border"
                  :class="{ active: selectedCycleIndex === idx }"
                  tabindex="0"
                  @click="selectedCycleIndex = idx"
                  @keydown.enter.prevent="selectedCycleIndex = idx"
                >
                  <div class="gr-result-top">
                    <div class="gr-title-inline">
                      <span class="gr-badge warn">{{ c.minAmountFen > 0 ? reasoningLabel('cycles', 'measured', '带计量值闭环') : reasoningLabel('cycles', 'unmeasured', '有向闭环') }}</span>
                      <strong>闭环 #{{ idx + 1 }} · {{ c.length }} 节点成环</strong>
                    </div>
                    <div class="gr-metric-badges">
                      <span v-if="c.minAmountFen" class="gr-meta-pill warn">
                        {{ reasoningLabel('cycles', 'minAmount', '环内最小计量值') }} {{ formatFenToWan(c.minAmountFen) }}
                      </span>
                      <span v-if="c.totalAmountFen" class="gr-meta-pill">
                        {{ reasoningLabel('cycles', 'totalAmount', '环内累计计量值') }} {{ formatFenToWan(c.totalAmountFen) }}
                      </span>
                    </div>
                  </div>
                  <div class="gr-chain-flow">
                    <template v-for="(nid, nIdx) in closedCycleDisplayNodes(c.nodeIds)" :key="`${nid}-${nIdx}`">
                      <button type="button" class="gr-chain-node" @click.stop="selectNode(nid)">
                        {{ nid }} · {{ nodeLabelById(nid) }}
                      </button>
                      <span v-if="nIdx < closedCycleDisplayNodes(c.nodeIds).length - 1" class="gr-chain-arrow warn">
                        {{ chainArrow(nid, c.edgeIds?.[nIdx], c.relations?.[nIdx]) }}
                      </span>
                    </template>
                  </div>
                  <p v-if="c.summary" class="gr-card-summary">{{ c.summary }}</p>
                </article>
              </div>
            </template>

            <!-- Mode: Penetration -->
            <template v-else-if="activeMode === 'penetrate'">
              <header class="gr-results-head">
                <div>
                  <h3>
                    {{ reasoningLabel('penetrate', 'title', `${reasoningPresetFor('penetrate')?.label ?? ''}结果表`) }}
                    <template v-if="penetrationReport">
                      · 目标 <code>{{ penetrationReport.targetId }}</code>
                    </template>
                  </h3>
                  <small>
                    {{ reasoningLabel('penetrate', 'threshold', '认定阈值') }}：<code>{{ formatBps(penetrationReport?.thresholdBps ?? validPenetrateThresholdBps) }}</code>
                    · {{ reasoningLabel('penetrate', 'subtitle', '多层路径权重乘积与分支累加核验') }}
                  </small>
                </div>
                <div class="gr-head-actions">
                  <span class="gr-meta-pill scope-pill" data-testid="verify-scope-badge">{{ executedVerifyScopeLabel('penetrate') }}</span>
                  <button
                    v-if="penetrateUnmergedCount > 0"
                    type="button"
                    class="gr-action-btn compact"
                    @click="mergeVerifyResultIntoCanvas('penetrate')"
                  >
                    并入底稿（{{ penetrateUnmergedCount }}）
                  </button>
                  <button
                    v-if="overview.canWriteSets && penetrationHolders.length"
                    type="button"
                    class="gr-action-btn compact"
                    @click="openExportBar('penetration')"
                  >
                    {{ reasoningLabel('penetrate', 'export', '另存穿透来源为对象集') }}
                  </button>
                </div>
              </header>

              <p v-if="!penetrationHolders.length" class="gr-empty-note">
                {{ currentModeResponse?.truncated ? '返回的路径不全，无法核定持股比例。' : currentModeResponse ? reasoningLabel('penetrate', 'emptyResult', '目标对象在当前范围内无上游所选关系。') : reasoningLabel('penetrate', 'emptyIdle', `选择目标对象并点击画布工具条「${reasoningPresetFor('penetrate')?.label ?? ''}」查看直接与间接权重汇总。`) }}
              </p>
              <div v-else class="gr-table-box">
                <table class="gr-table" :aria-label="reasoningLabel('penetrate', 'title', '穿透计算结果表')">
                  <thead>
                    <tr>
                      <th>{{ reasoningLabel('penetrate', 'holder', '来源主体') }}</th>
                      <th>主体类型</th>
                      <th class="num">{{ reasoningLabel('penetrate', 'direct', '直接权重') }}</th>
                      <th class="num">{{ reasoningLabel('penetrate', 'indirect', '间接权重') }}</th>
                      <th class="num">{{ reasoningLabel('penetrate', 'total', '合计权重') }}</th>
                      <th>{{ reasoningLabel('penetrate', 'verification', '权重与人工认定交叉核验') }}</th>
                      <th>{{ reasoningLabel('penetrate', 'paths', '路径拆解') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="h in penetrationHolders"
                      :key="h.holderId"
                      :class="{ highlight: !currentModeResponse?.truncated && h.exceedsControlThreshold }"
                      tabindex="0"
                      @click="selectNode(h.holderId)"
                      @keydown.enter.prevent="selectNode(h.holderId)"
                    >
                      <td>
                        <strong>{{ h.holderLabel || nodeLabelById(h.holderId) }}</strong>
                        <code class="pk-code">{{ h.holderId }}</code>
                      </td>
                      <td>{{ entityTypeLabel(h.holderType || nodeTypeById(h.holderId)) }}</td>
                      <td class="num mono">{{ formatBps(h.directBps) }}</td>
                      <td class="num mono">{{ formatBps(h.indirectBps) }}</td>
                      <td class="num mono">
                        <strong class="primary-num">{{ formatBps(h.totalBps) }}</strong>
                      </td>
                      <td>
                        <div class="gr-verdict-cell">
                          <span v-if="currentModeResponse?.truncated" class="gr-badge">仅统计已返回路径</span>
                          <span v-else-if="h.verificationState === 'verified_match'" class="gr-badge controller">
                            {{ reasoningLabel('penetrate', 'verifiedMatch', '达阈值 · 与人工认定一致') }}
                          </span>
                          <span v-else-if="h.verificationState === 'verified_human_only'" class="gr-badge controller">
                            {{ reasoningLabel('penetrate', 'verifiedOnly', '人工已认定') }}
                          </span>
                          <span v-else-if="h.exceedsControlThreshold" class="gr-badge warn">
                            {{ reasoningLabel('penetrate', 'aboveThreshold', '达阈值 · 待人工认定') }}
                          </span>
                          <span v-else class="gr-badge muted">{{ reasoningLabel('penetrate', 'belowThreshold', '未达阈值关联') }}</span>
                          <small v-if="h.humanControlBasis" class="bps-sub">{{ h.humanControlBasis }}</small>
                        </div>
                      </td>
                      <td>
                        <ul v-if="h.paths?.length" class="gr-formula-list">
                          <li v-for="(p, pIdx) in h.paths" :key="pIdx">
                            <code>{{ p.nodeIds.join(' → ') }}</code>：
                            <span class="mono">{{ p.formula || formatPenetrationFormula(p) }}</span>
                          </li>
                        </ul>
                        <span v-else>{{ reasoningLabel('penetrate', 'noPath', '无中间路径') }}</span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>

            <!-- Mode: Simulation / What-If & Ontology Action Sandbox -->
            <template v-else-if="activeMode === 'simulate'">
              <header class="gr-results-head">
                <div>
                  <h3>假设冲击对比、规则跃迁与修复模拟</h3>
                  <small v-if="simulationReport">
                    {{ cleanBusinessText(simulationReport.shockSummary) }}
                    <template v-if="simulationReport.actionSummary"> · <strong>{{ cleanBusinessText(simulationReport.actionSummary) }}</strong></template>
                    · 波及 <strong>{{ simulationReport.impactedCount }}</strong> 个实体 ·
                    受险敞口 <strong>{{ formatFenToWan(simulationReport.totalAtRiskExposureFen) }}</strong>
                  </small>
                  <small v-else>点击上方已存的底稿情景胶囊，或点击画布工具条「情景推演」运行情景推演</small>
                </div>
                <div class="gr-head-actions">
                  <button
                    v-if="simulatedActionSpec"
                    type="button"
                    class="gr-action-btn compact"
                    :disabled="runningQuery"
                    @click="clearSimulatedAction"
                  >
                    ↺ 清除行动模拟
                  </button>
                  <button
                    v-if="overview.canWriteSets && simulationImpacts.length"
                    type="button"
                    class="gr-action-btn compact"
                    @click="openExportBar('simulation')"
                  >
                    另存受影响主体为对象集
                  </button>
                </div>
              </header>

              <!-- Three-State Comparison Strip: ① 现状基线 → ② 冲击后（无应对） → ③ 叠加行动后 -->
              <section
                v-if="simulationReport && simulationThreeStages.length === 3"
                class="gr-three-stage-panel"
                aria-label="情景三态对比"
              >
                <article
                  v-for="(stg, sIdx) in simulationThreeStages"
                  :key="stg.stage"
                  class="gr-stage-card"
                  :data-stage="stg.stage"
                  :class="[`tone-${stg.tone}`, { pending: !stg.applied }]"
                >
                  <div class="gr-stage-head">
                    <span class="gr-stage-step">{{ sIdx + 1 }}. {{ stg.label }}</span>
                    <span class="gr-badge" :class="stg.badgeClass">{{ stg.badgeText }}</span>
                  </div>
                  <div class="gr-stage-kpi">
                    <strong>{{ stg.primaryMetric }}</strong>
                    <small v-if="stg.deltaText" :class="stg.deltaTone">{{ stg.deltaText }}</small>
                  </div>
                  <p class="gr-stage-sub">{{ stg.secondaryText }}</p>
                </article>
              </section>

              <!-- Ontology Action Simulation & Remediation Loop Cards -->
              <div v-if="simulationActionProposals.length" class="gr-action-proposals" aria-label="可执行本体行动模拟提案">
                <div
                  v-for="prop in simulationActionProposals"
                  :key="`${prop.actionId}:${prop.targetId}`"
                  class="gr-action-prop-card"
                  :class="{ resolved: prop.simulated && prop.resolvedViolation }"
                >
                  <div class="gr-action-prop-main">
                    <div class="gr-title-inline">
                      <span class="gr-badge" :class="prop.simulated ? 'safe' : prop.requiresApproval ? 'warn' : 'controller'">
                        {{ prop.simulated && prop.resolvedViolation ? '✓ 模拟已消除阻断' : prop.simulated ? '✓ 已模拟执行' : prop.requiresApproval ? '增信修复预案' : '风险缓释预案' }}
                      </span>
                      <strong>{{ prop.label }}</strong>
                      <code class="pk-code">{{ prop.targetId }} · {{ prop.targetLabel }}</code>
                    </div>
                    <small>{{ cleanBusinessText(prop.effectPreview) }}</small>
                  </div>
                  <div class="gr-action-prop-btns">
                    <button
                      v-if="!prop.simulated"
                      type="button"
                      class="gr-primary-btn compact"
                      :disabled="runningQuery"
                      @click="simulateOntologyAction(prop)"
                    >
                      ⚡ 模拟执行行动验证修复
                    </button>
                    <button
                      v-else
                      type="button"
                      class="gr-action-btn compact"
                      :disabled="runningQuery"
                      @click="clearSimulatedAction"
                    >
                      ↺ 还原行动前冲击态
                    </button>
                    <router-link
                      v-if="sceneLinkForEntity(prop.targetEntity, prop.targetId)"
                      class="gr-action-btn compact"
                      :to="sceneLinkForEntity(prop.targetEntity, prop.targetId)!"
                    >
                      打开场景视图 →
                    </router-link>
                  </div>
                </div>
              </div>

              <!-- Baseline vs Scenario Rule Transitions -->
              <div v-if="simulationRuleTransitions.length" class="gr-table-box">
                <table class="gr-table" aria-label="本体规则状态跃迁对比表">
                  <thead>
                    <tr>
                      <th>实体对象</th>
                      <th>挂载本体规则</th>
                      <th>严重级</th>
                      <th>判决跃迁 (基线 → 推演后)</th>
                      <th>规则归因结论</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="rt in simulationRuleTransitions"
                      :key="`${rt.nodeId}:${rt.ruleId}`"
                      :class="{ danger: rt.afterState === 'violation' }"
                      tabindex="0"
                      @click="selectNode(rt.nodeId)"
                      @keydown.enter.prevent="selectNode(rt.nodeId)"
                    >
                      <td>
                        <strong>{{ rt.nodeLabel }}</strong>
                        <code class="pk-code">{{ rt.nodeId }}</code>
                      </td>
                      <td>{{ cleanBusinessText(rt.ruleName) }}</td>
                      <td><span class="gr-badge muted">{{ severityLabel(rt.severity) }}</span></td>
                      <td>
                        <span class="gr-badge" :class="ruleStateBadgeClass(rt.beforeState)">{{ ruleStateLabel(rt.beforeState) }}</span>
                        <template v-if="simulatedActionSpec && rt.shockedState && (rt.shockedState !== rt.beforeState || rt.shockedState !== rt.afterState)">
                          <span> → </span>
                          <span class="gr-badge" :class="ruleStateBadgeClass(rt.shockedState)">{{ ruleStateLabel(rt.shockedState) }}</span>
                        </template>
                        <span> → </span>
                        <span class="gr-badge" :class="ruleStateBadgeClass(rt.afterState)">{{ ruleStateLabel(rt.afterState) }}</span>
                      </td>
                      <td>{{ cleanBusinessText(rt.summary) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-if="simulationFacilities.length" class="gr-table-box">
                <table class="gr-table" :aria-label="`${simFacilityLabel}${simRatioLabel}重算表`">
                  <thead>
                    <tr>
                      <th>{{ simFacilityLabel }}</th>
                      <th class="num">风险敞口 (基线 → 推演后)</th>
                      <th class="num">{{ simCollateralLabel }} (推演前 → 后)</th>
                      <th class="num">{{ simRatioLabel }} (推演前 → 后)</th>
                      <th class="num">本体规则判决</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="fac in simulationFacilities"
                      :key="fac.facilityId"
                      :class="{ danger: fac.afterState === 'breach' }"
                      tabindex="0"
                      @click="selectNode(fac.facilityId)"
                      @keydown.enter.prevent="selectNode(fac.facilityId)"
                    >
                      <td>
                        <strong class="facility-code">{{ fac.facilityId }}</strong>
                        <span class="sub-name">{{ fac.facilityLabel }}</span>
                      </td>
                      <td class="num mono">
                        <template v-if="fac.afterExposureFen !== undefined && fac.afterExposureFen !== fac.exposureAmountFen">
                          {{ formatFenToWan(fac.exposureAmountFen) }} → <strong>{{ formatFenToWan(fac.afterExposureFen) }}</strong>
                        </template>
                        <template v-else>{{ formatFenToWan(fac.exposureAmountFen) }}</template>
                      </td>
                      <td class="num mono">
                        {{ formatFenToWan(fac.beforeCollateralFen) }} →
                        <strong :class="{ 'crimson-num': fac.afterCollateralFen < fac.beforeCollateralFen }">
                          {{ formatFenToWan(fac.afterCollateralFen) }}
                        </strong>
                      </td>
                      <td class="num mono">
                        <template v-if="simulatedActionSpec && fac.shockedLtvBps !== undefined">
                          {{ formatBps(fac.beforeLtvBps) }} →
                          <span :class="{ 'crimson-num': fac.shockedState === 'breach' }">{{ formatBps(fac.shockedLtvBps) }}</span> →
                          <strong :class="{ 'crimson-num': fac.afterState === 'breach' }">
                            {{ formatBps(fac.afterLtvBps) }}
                          </strong>
                        </template>
                        <template v-else>
                          {{ formatBps(fac.beforeLtvBps) }} →
                          <strong :class="{ 'crimson-num': fac.afterState === 'breach' }">
                            {{ formatBps(fac.afterLtvBps) }}
                          </strong>
                        </template>
                      </td>
                      <td class="num">
                        <span v-if="fac.afterState === 'breach'" class="gr-badge danger">突破红线 · 阻断</span>
                        <span v-else-if="fac.afterState === 'warn'" class="gr-badge warn">预警区间</span>
                        <span v-else-if="fac.afterState === 'unknown'" class="gr-badge muted">缺证停算</span>
                        <span v-else class="gr-badge safe">规则通过</span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <p v-if="!simulationImpacts.length" class="gr-empty-note">
                {{ currentModeResponse ? '当前冲击条件下未产生下游波及或红线突破。' : '点击底稿情景胶囊或画布工具条「情景推演」运行情景推演生成波及报告。' }}
              </p>
              <div v-else class="gr-table-box">
                <table class="gr-table" aria-label="风险冲击波及清单">
                  <thead>
                    <tr>
                      <th>受影响对象</th>
                      <th>类型</th>
                      <th>传导跳数与路径</th>
                      <th class="num">关联受险敞口</th>
                      <th>严重度</th>
                      <th>传导归因说明</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="imp in simulationImpacts"
                      :key="imp.nodeId"
                      :class="{ danger: imp.severity === 'critical' }"
                      tabindex="0"
                      @click="selectNode(imp.nodeId)"
                      @keydown.enter.prevent="selectNode(imp.nodeId)"
                    >
                      <td>
                        <strong>{{ imp.label || nodeLabelById(imp.nodeId) }}</strong>
                        <code class="pk-code">{{ imp.nodeId }}</code>
                      </td>
                      <td>{{ entityTypeLabel(imp.entityType) }}</td>
                      <td>
                        第 {{ imp.hop }} 跳
                        <code v-if="imp.viaPath?.length" class="path-code">{{ imp.viaPath.join(' → ') }}</code>
                      </td>
                      <td class="num mono">
                        {{ imp.atRiskExposureFen > 0 ? formatFenToWan(imp.atRiskExposureFen) : '—' }}
                      </td>
                      <td>
                        <span v-if="imp.severity === 'critical'" class="gr-badge danger">突破红线</span>
                        <span v-else-if="imp.severity === 'source'" class="gr-badge warn">冲击源</span>
                        <span v-else-if="imp.severity === 'high'" class="gr-badge warn">高危波及</span>
                        <span v-else class="gr-badge muted">关联波及</span>
                      </td>
                      <td>{{ cleanBusinessText(imp.reason) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>

            <!-- Mode: Canvas Exploration (Subgraph Ontology Relation Evidence Table) -->
            <template v-else>
              <header class="gr-results-head">
                <div>
                  <h3>当前子图本体关系与批注底稿明细</h3>
                  <small>已核准本体关系载荷（出资比例、担保责任金额、人工核准实控认定等契约事实）</small>
                </div>
                <span class="gr-meta-pill">{{ displayGraph.edges.length }} 条有向关系</span>
              </header>

              <p v-if="!displayGraph.edges.length" class="gr-empty-note">当前子图暂无关联关系边。</p>
              <div v-else class="gr-table-box">
                <table class="gr-table" aria-label="子图关系边明细表">
                  <thead>
                    <tr>
                      <th>起点实体</th>
                      <th>本体关系类型</th>
                      <th>终点实体</th>
                      <th>关系契约载荷</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="e in displayGraph.edges" :key="e.id">
                      <td>
                        <button type="button" class="gr-node-link" @click="selectNode(e.from)">
                          <code class="pk-code">{{ e.from }}</code> {{ nodeLabelById(e.from) }}
                        </button>
                      </td>
                      <td>
                        <strong>{{ e.label || relationLabel(e.relationType) }}</strong>
                        <span v-if="e.humanOnly" class="gr-iface-pill mini">人工核准</span>
                      </td>
                      <td>
                        <button type="button" class="gr-node-link" @click="selectNode(e.to)">
                          <code class="pk-code">{{ e.to }}</code> {{ nodeLabelById(e.to) }}
                        </button>
                      </td>
                      <td class="mono">{{ summarizeEdgePayload(e) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>
        </section>
      </div>

      <!-- RIGHT COLUMN (316px): Progressive 3-Section Business Inspector (Clean Financial Language · Zero TBox Leaks) -->
      <aside v-if="selectedNode" class="gr-right-rail" aria-label="对象详情与风险研判面板" :key="selectedNode.id">
        <div class="gr-inspector-top">
          <div class="gr-inspector-meta">
            <div class="gr-inspector-id-group">
              <span
                class="gr-semantic-badge"
                :style="{
                  '--sem-color': entityColor(selectedNode.entityType),
                  '--sem-bg': entityTintBg(selectedNode.entityType)
                }"
              >
                <i aria-hidden="true" />
                {{ entityTypeLabel(selectedNode.entityType) }}
              </span>
              <code class="gr-inspector-code">{{ selectedNode.id }}</code>
            </div>
            <div class="gr-inspector-top-tools">
              <button
                v-if="previewScene"
                ref="drawerTriggerBtn"
                type="button"
                class="gr-evidence-btn"
                :disabled="drawerLoading"
                @click="openSceneDrawerForNode(selectedNode)"
              >
                {{ drawerLoading ? '读取中…' : '预览场景' }}
              </button>
              <button
                type="button"
                class="gr-close-rail-btn"
                aria-label="收起详情面板"
                title="收起详情面板"
                @click="clearNodeSelection"
              >
                ×
              </button>
            </div>
          </div>

          <div class="gr-inspector-heading">
            <h2 class="gr-inspector-title">{{ selectedNode.label }}</h2>
            <router-link :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery(route.query), type: selectedNode.entityType, instance: selectedNode.id } }">
              查看档案 →
            </router-link>
          </div>

          <div v-if="inspectorPresets.length" class="gr-inspector-presets">
            <button v-for="p in inspectorPresets" :key="p.id" class="gr-mini-btn accent" :disabled="runningQuery" @click="launchTemplate(p)">{{ p.label }}</button>
          </div>
          <div
            class="gr-inspector-btns"
            :class="{ single: !sceneLinkForEntity(selectedNode.entityType, selectedNode.id) }"
          >
            <button
              type="button"
              class="gr-mini-btn accent-fill"
              aria-haspopup="menu"
              :disabled="runningQuery"
              @click="showAround($event, selectedNode.id, { forceSingle: true })"
            >
              探索关联 ▾
            </button>
            <router-link
              v-if="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)"
              class="gr-mini-btn accent"
              :to="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)!"
            >
              打开场景视图 →
            </router-link>
          </div>
        </div>

        <!-- Sandbox Top Priority Block: Before -> After Delta Comparison (ONLY in Sandbox Mode) -->
        <section
          v-if="isSandboxMode && selectedNodeSandboxImpact"
          class="gr-inspector-block sandbox-impact-box"
          aria-label="本情景推演影响"
        >
          <div class="gr-block-head">
            <h3>本情景推演影响（假设对比）</h3>
            <span class="gr-sandbox-tag">情景推演</span>
          </div>
          <dl class="gr-kv-table sandbox-kv">
            <div v-for="row in selectedNodeSandboxImpact.rows" :key="row.label" class="gr-kv-row">
              <dt>{{ row.label }}</dt>
              <dd :class="{ 'crimson-dd': row.critical }">{{ row.value }}</dd>
            </div>
          </dl>
          <router-link
            v-if="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)"
            class="gr-sandbox-handoff-btn"
            :to="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)!"
          >
            打开场景视图 →
          </router-link>
        </section>

        <!-- Section 1: Core Fact Attributes (Default Expanded in Fact Mode, Collapsible in Sandbox Mode) -->
        <section class="gr-inspector-block" aria-label="核心事实属性">
          <button
            v-if="isSandboxMode && selectedNodeSandboxImpact"
            type="button"
            class="gr-accordion-head"
            :aria-expanded="!inspectorFactsCollapsedInSandbox"
            @click="inspectorFactsCollapsedInSandbox = !inspectorFactsCollapsedInSandbox"
          >
            <span>{{ inspectorFactsCollapsedInSandbox ? '▸' : '▾' }} 核心事实属性（现状未变）</span>
            <code>{{ selectedNodeFactRows.length }} 项</code>
          </button>
          <div v-else class="gr-block-head">
            <h3>核心事实属性</h3>
            <code>{{ selectedNodeFactRows.length }} 项</code>
          </div>

          <dl
            v-if="!(isSandboxMode && selectedNodeSandboxImpact && inspectorFactsCollapsedInSandbox)"
            class="gr-kv-table"
          >
            <div v-for="row in selectedNodeFactRows" :key="row.key" class="gr-kv-row">
              <dt>{{ row.label }}</dt>
              <dd :class="{ 'crimson-dd': row.danger }">{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <!-- Section 2: Progressive Risk Rule Hits (1-Line Summary by Default -> Expand for Clause & Case Handoff) -->
        <section
          v-if="selectedNodeAlertVerdicts.length"
          class="gr-inspector-block"
          aria-label="风险规则命中"
        >
          <div class="gr-block-head">
            <h3>风险规则命中 ({{ selectedNodeAlertVerdicts.length }})</h3>
          </div>

          <div class="gr-rule-disclosure" :class="`tone-${selectedNodeAlertVerdicts[0]!.state}`">
            <button
              type="button"
              class="gr-rule-summary-btn"
              :aria-expanded="inspectorRuleExpanded"
              @click="inspectorRuleExpanded = !inspectorRuleExpanded"
            >
              <div class="gr-rule-summary-main">
                <span class="gr-rule-dot" aria-hidden="true" />
                <strong>{{ cleanBusinessText(selectedNodeAlertVerdicts[0]!.name) }}</strong>
              </div>
              <div class="gr-rule-summary-meta">
                <span class="gr-badge" :class="ruleStateBadgeClass(selectedNodeAlertVerdicts[0]!.state)">
                  {{ ruleStateLabel(selectedNodeAlertVerdicts[0]!.state, selectedNodeAlertVerdicts[0]!.severity) }}
                </span>
                <span class="gr-chevron" aria-hidden="true">{{ inspectorRuleExpanded ? '▴' : '▾' }}</span>
              </div>
            </button>

            <div v-if="!inspectorRuleExpanded" class="gr-rule-collapsed-hint" @click="inspectorRuleExpanded = true">
              点击展开条款与核验依据
            </div>

            <div v-else class="gr-rule-expanded-body">
              <div v-for="rv in selectedNodeAlertVerdicts" :key="rv.ruleId" class="gr-rule-detail-item">
                <strong v-if="selectedNodeAlertVerdicts.length > 1">{{ cleanBusinessText(rv.name) }}</strong>
                <p>{{ cleanBusinessText(rv.summary) }}</p>
              </div>
              <div v-if="selectedNode.candidateActions?.length && !isSandboxMode" class="gr-rule-sim-tip">
                <button
                  type="button"
                  class="gr-text-btn"
                  :disabled="runningQuery"
                  @click="launchActionSandboxFromInspector(selectedNode, selectedNode.candidateActions[0]!)"
                >
                  在情景推演中模拟增信修复效果 →
                </button>
              </div>
            </div>
          </div>

          <router-link
            v-if="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)"
            class="gr-handoff-outline-btn"
            :to="sceneLinkForEntity(selectedNode.entityType, selectedNode.id)!"
          >
            打开场景视图 →
          </router-link>
        </section>

        <!-- Section 3: Progressive Research Annotation (1-Line Quote by Default -> Click Edit to Open Textarea) -->
        <section class="gr-inspector-block" aria-label="研判批注">
          <div class="gr-block-head">
            <h3>研判批注{{ annotationByNodeId(selectedNode.id) ? ' (1)' : '' }}</h3>
            <button
              v-if="!inspectorNoteEditing"
              type="button"
              class="gr-text-btn"
              :aria-expanded="false"
              @click="openNoteEditor"
            >
              {{ annotationByNodeId(selectedNode.id) ? '编辑' : '＋ 添加批注' }}
            </button>
          </div>

          <div
            v-if="!inspectorNoteEditing && annotationByNodeId(selectedNode.id)"
            class="gr-note-summary-card"
            @click="openNoteEditor"
          >
            <span>“{{ annotationByNodeId(selectedNode.id)!.label }}”</span>
          </div>
          <p v-else-if="!inspectorNoteEditing" class="gr-hint">
            暂无批注，可记录针对该主体的风险结论或待核查线索。
          </p>
          <template v-else>
            <textarea
              ref="noteTextareaRef"
              v-model.trim="annotationDraftText"
              rows="2"
              maxlength="200"
              placeholder="添加针对该主体的风险研判结论或核查待办…"
              aria-label="节点研判批注内容"
              class="gr-note-textarea"
            />
            <div class="gr-note-actions">
              <button
                v-if="annotationByNodeId(selectedNode.id)"
                type="button"
                class="gr-danger-link"
                @click="clearSelectedNodeAnnotation"
              >
                清除批注
              </button>
              <button
                type="button"
                class="gr-action-btn compact"
                @click="cancelNoteEditor"
              >
                取消
              </button>
              <button
                type="button"
                class="gr-primary-btn compact"
                :disabled="!annotationDraftText"
                @click="applySelectedNodeAnnotation"
              >
                应用批注至子图
              </button>
            </div>
          </template>
        </section>
      </aside>
    </div>

    <div ref="aroundMenu" popover="manual" @focusout="closeAroundOnBlur" class="gr-around" aria-label="探索关联">
      <template v-if="selectedNode">
        <strong v-if="aroundMenuMulti">已选 {{ selectionIds.length }} 个对象</strong>
        <strong v-else>{{ selectedNode.label }}</strong>
        <template v-if="!aroundMenuMulti">
          <button v-for="p in objectMenuPresets" :key="p.id" :disabled="runningQuery" @click="aroundMenu?.hidePopover(); launchTemplate(p)">{{ p.label }}</button>
        </template>
        <button :disabled="runningQuery" @click="aroundMenu?.hidePopover(); incrementalExpandSelectedNode()">
          {{ aroundMenuMulti ? `展开全部直接关联（${selectionIds.length} 个起点 · 1 跳）` : '展开全部直接关联' }}
        </button>
        <small v-if="aroundMenuMulti ? loadingMultiNeighbors : loadingNeighbors">正在查询关联…</small>
        <small v-else-if="aroundMenuMulti ? multiNeighborFailed : neighborFailed">查询失败，可重试展开。</small>
        <small v-else-if="!aroundMenuGroupSuppressed && !aroundRelationGroups.length">暂无更多可见关联</small>
        <button v-for="group in aroundRelationGroups" v-else :key="group.relationType"
          :disabled="runningQuery" @click="aroundMenu?.hidePopover(); mergeRelationGroup(group.relationType)">
          {{ group.label }} <span>{{ group.count }} 条</span>
        </button>
        <button :disabled="runningQuery" @click="aroundMenu?.hidePopover(); openExpandParam()">按关系与跳数展开…</button>
        <button v-if="canvasGraph.nodes.length > 1 && (aroundMenuMulti ? selectionIds.length > 0 : canvasGraph.nodes.some(n => n.id === selectedNodeId))"
          @click="aroundMenu?.hidePopover(); aroundMenuMulti ? removeSelectionFromSubgraph() : removeSelectedNodeFromSubgraph()">移出子图</button>
      </template>
    </div>

    <div ref="verifyFoldMenu" popover="manual" @focusout="closeVerifyFoldOnBlur" class="gr-verify-menu" aria-label="查证">
      <button
        v-for="btn in menuButtons"
        :key="btn.presetId || btn.mode"
        type="button"
        :class="{ active: activeMode === btn.mode && verifyButtonActive(btn) }"
        :aria-pressed="activeMode === btn.mode && verifyButtonActive(btn)"
        :aria-disabled="verifyUnavailableReason ? 'true' : undefined"
        :disabled="runningQuery"
        @click="onVerifyMenuPick(btn.mode, btn.presetId)"
      >
        {{ btn.label }}
      </button>
      <button v-for="p in moreSimulations" :key="p.id" :disabled="runningQuery" @click="verifyFoldMenu?.hidePopover(); verifyFoldOpen = false; launchTemplate(p)">
        {{ p.label }}
      </button>
    </div>

    <GraphTemplateManager
      v-if="templateManagerOpen"
      :nodes="selectableNodes"
      @close="templateManagerOpen = false"
      @published="refreshTemplates"
    />

    <!-- Reusable SceneViewPanel Slide-Over Drawer (Teleported to body + Escape & Focus Management) -->
    <Teleport to="body">
      <div v-if="drawerState" class="gr-drawer-shade" @click.self="closeDrawer">
        <aside class="gr-drawer" role="dialog" aria-modal="true" :aria-label="drawerState.title">
          <header class="gr-drawer-head">
            <div>
              <small>{{ drawerState.subtitle }}</small>
              <h2>{{ drawerState.title }}</h2>
            </div>
            <button
              ref="drawerCloseBtn"
              type="button"
              aria-label="关闭对象面板"
              @click="closeDrawer"
            >
              ×
            </button>
          </header>
          <div class="gr-drawer-body">
            <SceneViewPanel
              :view="drawerState.view"
              :base="scenes?.base || overview?.base || ''"
              :entity-meta="drawerState.entityMeta"
              :related-entities="relatedSceneEntities"
              :record="drawerState.record"
              :linked="drawerState.linked"
              :check-results="drawerState.checkResults"
              :source-kind="overview?.sample ? 'synthetic_seed' : 'tenant_instances'"
              :sample="overview?.sample"
              :can-execute-actions="false"
              mode="panel"
              :use-published="true"
              :show-builder-links="false"
            />
          </div>
        </aside>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import type { ComponentPublicInstance } from 'vue'
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from 'vue-router'
import { bindGraphCopilot } from '../composables/graphCopilot'
import type { GraphPreview } from '../api/copilot.api'
import GraphTemplateManager from '../components/GraphTemplateManager.vue'
import { algorithmNames, appliesTo, defaultHops, placements, type AnalysisAlgorithm } from '../composables/graphTemplates'
import GraphObjectPicker from '../components/GraphObjectPicker.vue'
import GraphRelationPicker from '../components/GraphRelationPicker.vue'
import SceneViewPanel from '../components/SceneViewPanel.vue'
import { publishedInstanceViews, sceneEntry } from '../composables/sceneNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import { setsRequest, type Asset as ObjectSetAsset } from '../api/objectSets'
import {
  sceneCatalog,
  scenePublishedView,
  sceneRecordDetail,
  type CheckResult,
  type LinkedSectionData,
  type SceneCatalog,
  type SceneEntityMeta,
  type SceneRecord,
  type SceneView
} from '../api/sceneViews.api'
import {
  formatBps,
  formatFenToWan,
  formatGraphValue,
  GraphReasoningError,
  graphHydrate,
  graphNeighborhood,
  graphOverview,
  graphQuery,
  graphSave,
  graphSearchNodes,
  type GraphActionProposal,
  type GraphActionSimulationInput,
  type GraphAnnotation,
  type GraphCycleResult,
  type GraphData,
  type GraphDirection,
  type GraphEdge,
  type GraphInstance,
  type GraphNode,
  type GraphNodePosition,
  type GraphOverview,
  type GraphPathResult,
  type GraphPlacement,
  type GraphPenetrationHolder,
  type GraphPenetrationPath,
  type GraphQueryRequest,
  type GraphQueryResponse,
  type GraphReasoningLabels,
  type GraphReasoningMode,
  type GraphReasoningPreset,
  type GraphRuleTransition,
  type GraphSavedScenario,
  type GraphSimulationStageSnapshot,
  type GraphTemplateSpec,
  type NodeActionCandidate,
  type NodeRuleVerdict,
  type SkeletonEntityType,
  type SkeletonInterfaceMeta,
  type SkeletonPropertyMeta,
  type SkeletonRelationType
} from '../api/graphReasoning.api'

const NODE_W = 180
const NODE_H = 54

const route = useRoute()

const entityPalette: Record<string, string> = {
  Organization: '#2563eb',
  NaturalPerson: '#db2777',
  CreditFacility: '#7c3aed',
  CollateralAsset: '#059669',
  BusinessContract: '#d97706'
}

const entityTintPalette: Record<string, string> = {
  Organization: '#eff6ff',
  NaturalPerson: '#fdf2f8',
  CreditFacility: '#f5f3ff',
  CollateralAsset: '#ecfdf5',
  BusinessContract: '#fffbeb'
}

const propLabels: Record<string, string> = {
  legal_name: '法定名称',
  org_name: '企业名称',
  name: '名称',
  masked_name: '脱敏姓名',
  person_name: '姓名',
  credit_code: '统一社会信用代码',
  unified_social_credit_code: '统一社会信用代码',
  net_assets_fen: '净资产',
  net_worth_fen: '个人净资产',
  annual_revenue_fen: '年营业收入',
  approved_amount_fen: '批复授信额度',
  nominal_amount_fen: '名义授信额度',
  exposure_amount_fen: '授信风险敞口',
  principal_fen: '授信本金敞口',
  outstanding_fen: '当前用信余额',
  appraised_value_fen: '评估公允价值',
  discount_cap_bps: '折扣上限',
  margin_ratio_bps: '保证金比例',
  lien_rank: '抵押顺位',
  scope: '纳入口径',
  inclusion_scope: '纳入口径',
  collateral_kind: '押品类别',
  collateral_name: '押品名称',
  contract_kind: '合同类型',
  amount_fen: '合同金额',
  settlement_mode: '结算方式',
  is_lgfv: '城投平台属性',
  ownership_nature: '所有制性质',
  track: '行业赛道',
  credit_overdue_cnt: '近24个月征信逾期次数',
  asset_cert_no: '权属证书/中登编号',
  facility_id: '融资契约唯一标识',
  contract_no: '合同编号',
  id_hash: '证件脱敏摘要'
}

// Core Data & Stateful Subgraph Canvas
const overview = shallowRef<GraphOverview>()
const scenes = shallowRef<SceneCatalog>()
const overviewLoadFailed = ref(false)
const loadingOverview = ref(false)
const hydratingGraph = ref(false)
const runningQuery = ref(false)
const savingGraph = ref(false)

const errorTitle = ref('请求未完成')
const errorMsg = ref('')
const statusNotice = ref('')

const leftTab = ref<'library' | 'histogram' | 'templates' | 'legend' | 'scenario'>('library')
const leftRailCollapsed = ref(false)
const railTabBeforeScenario = ref<'library' | 'histogram' | 'templates' | 'legend' | 'scenario' | null>(null)

function selectLeftTab(tab: 'library' | 'histogram' | 'templates' | 'legend' | 'scenario') {
  leftTab.value = tab
  leftRailCollapsed.value = false
}

const railPanelTitle = computed(() => {
  switch (leftTab.value) {
    case 'library':
      return `底稿库（${instanceGraphs.value.length}）`
    case 'histogram':
      return '筛选对象'
    case 'templates':
      return '模板'
    case 'legend':
      return '图例'
    case 'scenario':
      return '情景参数'
    default:
      return '底稿库'
  }
})

const railTabButtonEls: Record<'library' | 'histogram' | 'templates' | 'legend' | 'scenario', HTMLButtonElement | null> = {
  library: null,
  histogram: null,
  templates: null,
  legend: null,
  scenario: null,
}

function setRailTabButton(tab: 'library' | 'histogram' | 'templates' | 'legend' | 'scenario', el: Element | ComponentPublicInstance | null) {
  railTabButtonEls[tab] = el instanceof HTMLButtonElement ? el : null
}

async function closeRailPanel() {
  leftRailCollapsed.value = true
  await nextTick()
  railTabButtonEls[leftTab.value]?.focus()
}

const activeMode = ref<GraphReasoningMode>('expand')
const stageView = ref<'canvas' | 'table'>('canvas')
const showRiskMarkers = ref(true)
const inspectorRuleExpanded = ref(false)
const inspectorNoteEditing = ref(false)
const inspectorFactsCollapsedInSandbox = ref(true)
const noteTextareaRef = ref<HTMLTextAreaElement>()
const zoom = ref(1)
const panX = ref(0)
const panY = ref(0)
const svgRef = ref<SVGSVGElement | null>(null)

// Fixed-height bottom preview/evidence panel + draggable split resizer
const DEFAULT_RESULTS_HEIGHT = 224
const resultsPanelHeight = ref(DEFAULT_RESULTS_HEIGHT)
const resultsCollapsed = ref(true)
const isResizingSplit = ref(false)

// Interactive canvas pan & node drag state
const isPanningCanvas = ref(false)
const draggingNodeId = ref<string | null>(null)
let suppressNextNodeClick = false
let canvasDragState:
  | { kind: 'pan'; pointerId: number; startClientX: number; startClientY: number; startPanX: number; startPanY: number }
  | {
      kind: 'node'
      pointerId: number
      nodeId: string
      startClientX: number
      startClientY: number
      origX: number
      origY: number
      moved: boolean
    }
  | null = null

// Active Persisted Subgraph Document State
const currentInstance = shallowRef<GraphInstance | null>(null)
const instanceHistory = shallowRef<GraphInstance[]>([])
const draftGraphTitle = ref('新建研判子图')
const staleNodeIds = ref<string[]>([])
const staleEdgeIds = ref<string[]>([])
const staleScenarioIds = ref<string[]>([])

interface CanvasSnapshot {
  graph: GraphData
  annotations: GraphAnnotation[]
  scenarios: GraphSavedScenario[]
  positions: Record<string, GraphNodePosition>
}

const canvasGraph = shallowRef<GraphData>({ nodes: [], edges: [], truncated: false })
const canvasAnnotations = ref<GraphAnnotation[]>([])
const canvasScenarios = ref<GraphSavedScenario[]>([])
const canvasPositions = ref<Record<string, GraphNodePosition>>({})
const previewPositions = ref<Record<string, GraphNodePosition>>({})
const baselineSignature = ref('')

const undoStack = ref<CanvasSnapshot[]>([])
const redoStack = ref<CanvasSnapshot[]>([])

// Per-mode query responses (fixes P2-1: switching modes preserves each mode's last response)
const modeResponses = reactive<Partial<Record<GraphReasoningMode, GraphQueryResponse>>>({})
const lastRequestKeys = reactive<Partial<Record<GraphReasoningMode, string>>>({})
const executedScopeByMode = reactive<Partial<Record<VerifyMode, { withinSubgraph: boolean; count: number }>>>({})
const executedShockBadgeSuffix = ref('')
const activeSavedScenarioId = ref('')
const queryWithinSubgraph = ref(false)

// Subgraph Save / Template Modal Bar
const graphSaveBarOpen = ref(false)
const graphSaveMode = ref<'branch' | 'template'>('branch')
const graphFormName = ref('')
const graphFormDesc = ref('')
const graphFormShared = ref(false)
const graphSaveMergeResults = ref(true)
const saveConfirmOpen = ref(false)
const saveConfirmPrimaryBtn = ref<HTMLButtonElement>()
const saveVersionBtn = ref<HTMLButtonElement>()
const templateManagerOpen = ref(false)
const templateAnalysis = ref('')
const templateRootSpec = ref('iface:CreditSubject')
const templateMaxHops = ref(3)
const templateTargetMap = reactive<Record<string, string>>({})

const pickerType = ref<string | null>(null)
const aroundMenu = ref<HTMLElement>()
const verifyFoldMenu = ref<HTMLElement>()
const verifyFoldTrigger = ref<HTMLElement>()
const moreTrigger = ref<HTMLElement>()
const moreOnly = ref(false)
const verifyFoldOpen = ref(false)
const neighborFailed = ref(false)

// Histogram Selection
const selectedHistogramBuckets = ref<string[]>([])

// Expand controls (default merge into canvas; left rail can switch to redraw)
const expandMergeIntoCanvas = ref(true)
const expandSourceKind = ref<'seeds' | 'set'>('seeds')
const primarySeedId = ref('')
const expandSeedIds = ref<string[]>([])
const selectedSetKey = ref('')
const maxHops = ref(2)
const direction = ref<GraphDirection>('both')
const selectedRelations = ref<string[]>([])
const expandParamOpen = ref(false)

// Path controls
const pathSourceId = ref('')
const pathTargetId = ref('')
const pathMaxHops = ref(3)
const pathDirection = ref<GraphDirection>('both')
const pathRelations = ref<string[]>([])
const selectedPathIndex = ref(0)

// Cycle controls
const activeCyclePreset = ref('')
const cycleRelations = ref<string[]>([])
const cycleRelationsTouched = ref(false)
const cycleMaxLen = ref(5)
const selectedCycleIndex = ref(0)
const cycleAnchorId = ref('')

// Penetration controls
const penetrateTargetId = ref('')
const penetrateThresholdPct = ref(50)
const penetrateMaxHops = ref(4)

type VerifyMode = 'paths' | 'cycles' | 'penetrate'
type PickStep = 'source' | 'target' | 'company'
type ComboKey = 'pathSource' | 'pathTarget' | 'penTarget'
interface ComboState {
  query: string
  open: boolean
  results: GraphNode[]
  activeIndex: number
  focused: boolean
  loading: boolean
}
function freshCombo(): ComboState {
  return { query: '', open: false, results: [], activeIndex: -1, focused: false, loading: false }
}
const searchFields = reactive<Record<ComboKey, ComboState>>({
  pathSource: freshCombo(),
  pathTarget: freshCombo(),
  penTarget: freshCombo()
})
const comboAbort: Partial<Record<ComboKey, AbortController>> = {}
const comboTimers: Partial<Record<ComboKey, ReturnType<typeof setTimeout>>> = {}
const picking = ref<{ mode: VerifyMode; step: PickStep; notice?: string } | null>(null)
let pickingEndpointBackup: {
  pathSource: string
  pathTarget: string
  penetrateTarget: string
} | null = null
const verifyHint = ref('')
let verifyHintTimer: ReturnType<typeof setTimeout> | null = null
const cycleScope = ref<'anchor' | 'all'>('all')
const reasoningPresets = computed(() =>
  [...(overview.value?.reasoningPresets ?? [])].sort((a, b) => (a.presentation?.order ?? 0) - (b.presentation?.order ?? 0))
)
const libraryPresets = computed(() => reasoningPresets.value.filter(p =>
  placements(p).some(k => k === 'toolbar' || k === 'more' || k === 'scenario')
))
const objectMenuPresets = computed(() => forSelectedObject('object_menu'))
const inspectorPresets = computed(() => forSelectedObject('inspector'))
const subgraphPresets = computed(() => reasoningPresets.value.filter(p =>
  placements(p).includes('subgraph') && (!templateRootSpec.value.startsWith('type:') || appliesTo(p, templateRootSpec.value.slice(5)))
))
function forSelectedObject(place: GraphPlacement) {
  const node = selectedNode.value
  return !node || isSandboxMode.value ? [] : reasoningPresets.value.filter(p =>
    p.algorithm !== 'simulate' && placements(p).includes(place) && appliesTo(p, node.entityType)
  )
}
function launchTemplate(p: GraphReasoningPreset) {
  if (p.algorithm === 'simulate') {
    if (!canvasGraph.value.nodes.length) return flashVerifyHint('画布为空，请先添加对象')
    selectSimulatePreset(p.id)
    enterSandboxMode()
  } else if (p.algorithm === 'cycles' || p.algorithm === 'penetrate') {
    onVerifyClick(p.algorithm, p.id)
  }
}

async function refreshTemplates(version: string) {
  templateManagerOpen.value = false
  cancelInFlightCanvasRequests()
  clearModeResponses()
  activeMode.value = 'expand'
  resultsCollapsed.value = true
  try {
    overview.value = await graphOverview()
    statusNotice.value = '模型 ' + version + ' 已发布，分析模板已更新'
  } catch (err) {
    reportError('发布已成功，请刷新以加载新的分析模板', err)
  }
}

const activePresetId = ref('')
const presetResultCache = new Map<string, {
  response: GraphQueryResponse
  requestKey: string
  scope?: { withinSubgraph: boolean; count: number }
}>()
function reasoningPresetFor(mode: string) {
  return (
    reasoningPresets.value.find(preset => preset.id === activePresetId.value && preset.algorithm === mode) ??
    reasoningPresets.value.find(preset => preset.algorithm === mode)
  )
}
function verifyButtonActive(btn: { mode: VerifyMode; presetId: string }) {
  return !btn.presetId || activePresetId.value === btn.presetId
}
function forgetPresetResults(mode: VerifyMode) {
  for (const preset of reasoningPresets.value.filter(item => item.algorithm === mode)) {
    presetResultCache.delete(preset.id)
  }
  if (reasoningPresets.value.some(preset => preset.id === activePresetId.value && preset.algorithm === mode)) {
    activePresetId.value = ''
  }
}
function applyReasoningPreset(mode: VerifyMode, presetId: string) {
  if (!presetId || activePresetId.value === presetId) return false
  activePresetId.value = presetId
  const cached = presetResultCache.get(presetId)
  if (cached) {
    modeResponses[mode] = cached.response
    lastRequestKeys[mode] = cached.requestKey
  } else {
    delete modeResponses[mode]
    delete lastRequestKeys[mode]
  }
  delete executedScopeByMode[mode]
  if (cached?.scope) executedScopeByMode[mode] = cached.scope
  previewPositions.value = {}
  const preset = reasoningPresetFor(mode)
  if (preset?.algorithm === 'cycles') {
    activeCyclePreset.value = cycleVariants.value[0]?.id ?? ''
    cycleRelations.value = cycleDefaultRelations.value.slice()
    selectedCycleIndex.value = 0
    cycleRelationsTouched.value = false
    cycleMaxLen.value = defaultHops(preset)
  }
  if (preset?.algorithm === 'penetrate') {
    penetrateThresholdPct.value = (preset.thresholdBps || 5000) / 100
    penetrateMaxHops.value = defaultHops(preset)
  }
  return true
}
function applySimulatePreset(presetId: string) {
  const preset = simulatePresets.value.find(item => item.id === presetId)
  if (!preset) return false
  activeSimulatePresetId.value = preset.id
  const cached = presetResultCache.get(preset.id)
  if (cached) {
    modeResponses.simulate = cached.response
    lastRequestKeys.simulate = cached.requestKey
  } else {
    delete modeResponses.simulate
    delete lastRequestKeys.simulate
  }
  activeShockPreset.value = ''
  simulatedActionSpec.value = null
  lastExecutedSimSnapshot.value = null
  executedShockBadgeSuffix.value = ''
  activeSavedScenarioId.value = ''
  shockMaxHops.value = defaultHops(preset)
  return true
}
function selectSimulatePreset(presetId: string) {
  if (!presetId || presetId === activeSimulatePresetId.value) return
  if (applySimulatePreset(presetId) && !modeResponses.simulate) {
    primeDefaultScenarioHighlight()
  }
}
function reasoningLabel(mode: string, key: keyof GraphReasoningLabels, fallback: string) {
  if (mode === 'simulate') return simulatePreset.value?.labels?.[key] || fallback
  return reasoningPresetFor(mode)?.labels?.[key] || fallback
}
const cycleDefaultRelations = computed(
  () => {
    const declared = reasoningPresetFor('cycles')?.relations ?? []
    return declared.length ? declared : cycleVariants.value[0]?.relations ?? []
  }
)
const cycleVariants = computed(() =>
  (reasoningPresetFor('cycles')?.variants ?? []).map(variant => ({
    id: variant.id,
    label: variant.label,
    relations: variant.relations ?? []
  }))
)
const verifyButtons = computed<{ mode: VerifyMode; label: string; presetId: string }[]>(() => [
  { mode: 'paths' as VerifyMode, label: '查找路径', presetId: '' },
  ...reasoningPresets.value
    .filter(preset => preset.algorithm === 'penetrate' || preset.algorithm === 'cycles')
    .map(preset => ({
      mode: preset.algorithm as VerifyMode,
      label: preset.label,
      presetId: preset.id
    }))
])

const pinnedPresets = computed(() => reasoningPresets.value.filter(p =>
  p.algorithm !== 'simulate' && placements(p).includes('toolbar')
).slice(0, 2))
const morePresets = computed(() => reasoningPresets.value.filter(p =>
  placements(p).includes('more') || (placements(p).includes('toolbar') && !pinnedPresets.value.includes(p))
))
const moreSimulations = computed(() => morePresets.value.filter(p => p.algorithm === 'simulate'))
const toolbarButtons = computed(() => verifyButtons.value.filter(b =>
  !b.presetId || pinnedPresets.value.some(p => p.id === b.presetId)
))
const menuButtons = computed(() => verifyButtons.value.filter(b =>
  (!moreOnly.value && toolbarButtons.value.includes(b)) || morePresets.value.some(p => p.id === b.presetId)
))
const scenarioEntry = computed(() => isSandboxMode.value ? simulatePreset.value :
  simulatePresets.value.find(p => placements(p).includes('scenario')))
const cycleLocks = computed(() => reasoningPresetFor('cycles')?.lockedParameters ?? [])
const traceLocks = computed(() => reasoningPresetFor('penetrate')?.lockedParameters ?? [])

// Simulation controls
const activeShockPreset = ref('')
const shockKind = ref<'collateral' | 'contagion'>('collateral')
const shockEntityId = ref('')
const shockPropertyKey = ref('')
const shockContagionEntityId = ref('')
const shockSetKey = ref('')
const shockDeltaPct = ref(-25)
const shockMaxHops = ref(3)
const simulatedActionSpec = shallowRef<GraphActionSimulationInput | null>(null)
const lastExecutedSimSnapshot = shallowRef<{
  shockKind: 'property' | 'contagion'
  entityId?: string
  objectSet?: { id: string; revision: number }
  property?: string
  deltaPctBps?: number
  actionSimulation?: GraphActionSimulationInput
  maxHops: number
} | null>(null)

// Node Selection, Annotation Editor, & Search Around Neighbor Probe
const selectionIds = ref<string[]>([])
const selectedNodeId = computed(() => selectionIds.value.at(-1) ?? '')
const selectionIdSet = computed(() => new Set(selectionIds.value))
const bulkBarDismissed = ref(false)
const showBulkSelectionBar = computed(
  () => selectionIds.value.length >= 2 && !bulkBarDismissed.value
)
const annotationDraftText = ref('')
const loadingNeighbors = ref(false)
const probedNeighborGraph = shallowRef<GraphData | null>(null)
const aroundMenuMulti = ref(false)
const multiProbedNeighborGraph = shallowRef<GraphData | null>(null)
const multiNeighborFailed = ref(false)
const loadingMultiNeighbors = ref(false)
const multiProbeKey = ref('')
let multiProbeSeq = 0
let multiProbeAbort: AbortController | null = null

// Export to OSS Object Set
const exportBarOpen = ref(false)
const exportScope = ref<'subgraph' | 'cycle' | 'penetration' | 'simulation'>('subgraph')
const exportSelectionOverride = shallowRef<GraphNode[] | null>(null)
const exportEntityType = ref('')
const exportSetName = ref('')
const exportShared = ref(false)
const savingSet = ref(false)
const lastSavedSet = shallowRef<ObjectSetAsset>()
const handoffDismissed = ref(false)

// Drawer state & focus management
interface DrawerState {
  title: string
  subtitle: string
  view: SceneView
  entityMeta?: SceneEntityMeta
  record: SceneRecord
  linked?: Record<string, LinkedSectionData>
  checkResults?: CheckResult[]
}
const drawerLoading = ref(false)
const drawerState = shallowRef<DrawerState | null>(null)
const drawerCloseBtn = ref<HTMLButtonElement>()
const drawerTriggerBtn = ref<HTMLButtonElement>()

// Async sequence guards
let overviewSeq = 0
let overviewAbort: AbortController | null = null
let hydrateSeq = 0
let hydrateAbort: AbortController | null = null
let querySeq = 0
let queryAbort: AbortController | null = null
let probeSeq = 0
let probeAbort: AbortController | null = null
let drawerSeq = 0
let drawerAbort: AbortController | null = null

const latestInstanceRevision = computed<number>(
  () => instanceHistory.value[0]?.revision ?? currentInstance.value?.revision ?? 0
)
const isViewingHistoricalRevision = computed<boolean>(() =>
  Boolean(currentInstance.value && latestInstanceRevision.value > currentInstance.value.revision)
)

const availableSets = computed<ObjectSetAsset[]>(() => overview.value?.objectSets ?? [])
const savedGraphs = computed<GraphInstance[]>(() => overview.value?.graphs ?? [])
const instanceGraphs = computed<GraphInstance[]>(() =>
  savedGraphs.value.filter(g => g.kind !== 'template')
)
const templateGraphs = computed<GraphInstance[]>(() =>
  savedGraphs.value.filter(g => g.kind === 'template')
)
const relationCatalog = computed(() => overview.value?.relationTypes ?? [])
const skeletonEntityTypes = computed<SkeletonEntityType[]>(() => overview.value?.skeleton?.entityTypes ?? [])
const skeletonInterfaces = computed<SkeletonInterfaceMeta[]>(() => overview.value?.skeleton?.interfaces ?? [])
const skeletonRelations = computed<SkeletonRelationType[]>(() => overview.value?.skeleton?.relations ?? [])
const isSandboxMode = computed(() => activeMode.value === 'simulate')

const verifyParamMode = computed<VerifyMode | ''>(() => {
  const mode = activeMode.value
  return mode === 'paths' || mode === 'cycles' || mode === 'penetrate' ? mode : ''
})
const verifyModeLabel = computed(() =>
  verifyParamMode.value === 'paths' ? '查找路径' : reasoningPresetFor(verifyParamMode.value)?.label ?? ''
)
const currentVerifyMode = computed<VerifyMode | ''>(() => verifyParamMode.value)
const currentVerifyHasResult = computed(() => {
  const mode = currentVerifyMode.value
  return Boolean(mode && modeResponses[mode])
})
const currentVerifyRequestValid = computed(() => {
  const mode = currentVerifyMode.value
  if (mode === 'paths') {
    return Boolean(pathRelations.value.length && pathSourceId.value && pathTargetId.value && pathSourceId.value !== pathTargetId.value)
  }
  if (mode === 'penetrate') {
    return Boolean(penetrateTargetId.value) && isPenetrateThresholdValid.value
  }
  if (mode === 'cycles') {
    return cycleRelations.value.length > 0
  }
  return false
})
const currentVerifyParamsDirty = computed(() => {
  const mode = currentVerifyMode.value
  if (!mode) return false
  if (!modeResponses[mode]) return true
  return !cachedRequestMatches(mode)
})
const recomputeDisabled = computed(
  () =>
    runningQuery.value ||
    Boolean(picking.value) ||
    !currentVerifyRequestValid.value ||
    !currentVerifyParamsDirty.value
)
const verifyUnavailableReason = computed(() => {
  if (isSandboxMode.value) return '情景推演中不可查证，请先退出'
  if (!canvasGraph.value.nodes.length) return '画布为空，请先添加对象'
  return ''
})
const pathSelectionBlocked = computed(() => selectionIds.value.length >= 3)
function expandBlockReason(id?: string) {
  if (isSandboxMode.value) return '情景推演中不可展开关联，请先退出情景推演'
  if (!canvasGraph.value.nodes.length) return '画布为空，请先添加对象'
  if (!(id || selectedNodeId.value)) return '请先在画布上单击选中一个对象'
  return ''
}
const expandUnavailableReason = computed(() => expandBlockReason())
const expandSeedChipIds = computed(() => {
  const canvasIds = new Set(canvasGraph.value.nodes.map(n => n.id))
  return expandSeedIds.value.filter(id => canvasIds.has(id))
})
const expandRequestSeedIds = computed(() => {
  const canvasIds = new Set(canvasGraph.value.nodes.map(n => n.id))
  const seeds = expandSeedIds.value.filter(id => canvasIds.has(id))
  if (seeds.length) return seeds
  return primarySeedId.value && canvasIds.has(primarySeedId.value) ? [primarySeedId.value] : []
})
const expandParamSeedText = computed(() => {
  const canvasIds = new Set(canvasGraph.value.nodes.map(n => n.id))
  const ids = (expandSeedIds.value.length
    ? expandSeedIds.value
    : selectedNodeId.value
      ? [selectedNodeId.value]
      : []
  ).filter(id => canvasIds.has(id))
  return ids.length ? ids.map(id => nodeDisplayLabel(id)).join('、') : '未选择'
})
const pickingHintText = computed(() => {
  const flow = picking.value
  if (!flow) return ''
  if (flow.mode === 'paths') {
    return flow.step === 'source'
      ? '单击画布中的对象作为起点 · 也可在上方搜索 · Esc 取消'
      : '单击画布中的对象作为终点 · 也可在上方搜索 · Esc 取消'
  }
  return flow.notice || penetratePickHint()
})

function clearVerifyHint() {
  if (verifyHintTimer) {
    clearTimeout(verifyHintTimer)
    verifyHintTimer = null
  }
  verifyHint.value = ''
}

function flashVerifyHint(message: string) {
  verifyHint.value = message
  if (verifyHintTimer) clearTimeout(verifyHintTimer)
  verifyHintTimer = setTimeout(() => {
    verifyHint.value = ''
    verifyHintTimer = null
  }, 3000)
}

const templateRootDisplayLabel = computed(() => {
  if (templateRootSpec.value.startsWith('iface:')) {
    const iname = templateRootSpec.value.slice(6)
    return interfaceLabelByName(iname)
  }
  const et = templateRootSpec.value.replace(/^type:/, '')
  return entityTypeLabel(et)
})

function filteredPositionsForNodes(
  nodes: GraphNode[],
  posMap: Record<string, GraphNodePosition>
): Record<string, GraphNodePosition> {
  const valid = new Set(nodes.map(n => n.id))
  const out: Record<string, GraphNodePosition> = {}
  for (const id of Array.from(valid).sort()) {
    const pt = posMap[id]
    if (pt && Number.isFinite(pt.x) && Number.isFinite(pt.y)) {
      out[id] = { x: Math.round(pt.x), y: Math.round(pt.y) }
    }
  }
  return out
}

function computeCanvasSignature(
  g: GraphData,
  notes: GraphAnnotation[],
  scens: GraphSavedScenario[],
  posMap: Record<string, GraphNodePosition> = {}
): string {
  const nids = g.nodes.map(n => n.id).slice().sort()
  const eids = g.edges.map(e => e.id).slice().sort()
  const pos = filteredPositionsForNodes(g.nodes, posMap)
  return JSON.stringify({ nids, eids, notes, scens, pos })
}

const isCanvasDirty = computed(() => {
  if (!baselineSignature.value) return false
  return (
    computeCanvasSignature(
      canvasGraph.value,
      canvasAnnotations.value,
      canvasScenarios.value,
      canvasPositions.value
    ) !== baselineSignature.value
  )
})

const currentModeResponse = computed<GraphQueryResponse | undefined>(
  () => modeResponses[activeMode.value]
)

const canvasNodeIdSet = computed<Set<string>>(() => new Set(canvasGraph.value.nodes.map(n => n.id)))
const canvasEdgeIdSet = computed<Set<string>>(() => new Set(canvasGraph.value.edges.map(e => e.id)))

const copilotExpansion = shallowRef<GraphPreview>()
const activeOverlayGraph = computed<GraphData | undefined>(() => {
  if (picking.value) return undefined
  if (activeMode.value === 'expand') return copilotExpansion.value?.result.graph
  if (
    activeMode.value === 'paths' ||
    activeMode.value === 'cycles' ||
    activeMode.value === 'penetrate'
  ) {
    return mergeableGraphForMode(activeMode.value)
  }
  if (activeMode.value === 'simulate') {
    return modeResponses.simulate?.graph
  }
  return undefined
})

// Single-canvas truth: always keep 100% of canvasGraph nodes & edges on screen, overlaying unmerged discoveries as dashed preview items!
const displayGraph = computed<GraphData>(() => {
  const base = canvasGraph.value
  const overlay = activeOverlayGraph.value
  if (!overlay) return base

  const overlayNodeMap = new Map(overlay.nodes.map(n => [n.id, n]))
  const mergedNodes: GraphNode[] = base.nodes.map(n =>
    activeMode.value === 'simulate' ? (overlayNodeMap.get(n.id) ?? n) : n
  )
  const seenNodeIds = new Set(base.nodes.map(n => n.id))
  if (!queryWithinSubgraph.value) {
    for (const n of overlay.nodes) {
      if (!seenNodeIds.has(n.id)) {
        seenNodeIds.add(n.id)
        mergedNodes.push(n)
      }
    }
  }

  const mergedEdges: GraphEdge[] = base.edges.slice()
  const seenEdgeIds = new Set(base.edges.map(e => e.id))
  for (const e of overlay.edges) {
    if (!seenEdgeIds.has(e.id) && seenNodeIds.has(e.from) && seenNodeIds.has(e.to)) {
      seenEdgeIds.add(e.id)
      mergedEdges.push(e)
    }
  }

  return {
    nodes: mergedNodes,
    edges: mergedEdges,
    truncated: Boolean(base.truncated || overlay.truncated)
  }
})

function unmergedCountsForGraph(graph?: GraphData): { nodes: number; edges: number } {
  if (!graph) return { nodes: 0, edges: 0 }
  const existingNodes = new Set(canvasGraph.value.nodes.map(n => n.id))
  const existingEdges = new Set(canvasGraph.value.edges.map(e => e.id))
  return {
    nodes: graph.nodes.filter(n => !existingNodes.has(n.id)).length,
    edges: graph.edges.filter(e => !existingEdges.has(e.id)).length
  }
}

function unmergedDisplayCount(counts: { nodes: number; edges: number }): number {
  return counts.nodes > 0 ? counts.nodes : counts.edges
}

const isGraphTruncated = computed(() =>
  Boolean(currentModeResponse.value?.truncated || displayGraph.value.truncated)
)

const activeWarnings = computed(() => currentModeResponse.value?.warnings ?? [])

const selectableNodes = computed<GraphNode[]>(() => {
  const map = new Map<string, GraphNode>()
  for (const n of canvasGraph.value.nodes) map.set(n.id, n)
  for (const n of overview.value?.seedNodes ?? []) {
    if (!map.has(n.id)) map.set(n.id, n)
  }
  for (const n of overview.value?.initialGraph?.nodes ?? []) {
    if (!map.has(n.id)) map.set(n.id, n)
  }
  return Array.from(map.values())
})

const quickRootCandidates = computed<GraphNode[]>(() => {
  const rank = (t: string) =>
    t === 'Organization' ? 0 : t === 'NaturalPerson' ? 1 : t === 'CreditFacility' ? 2 : 3
  return selectableNodes.value
    .slice()
    .sort((a, b) => rank(a.entityType) - rank(b.entityType) || a.id.localeCompare(b.id))
    .slice(0, 4)
})

const activeScopeCandidateNodes = computed<GraphNode[]>(() =>
  queryWithinSubgraph.value && canvasGraph.value.nodes.length
    ? canvasGraph.value.nodes
    : selectableNodes.value
)

const simulatePresets = computed(() => reasoningPresets.value.filter(preset => preset.algorithm === 'simulate'))
const activeSimulatePresetId = ref('')
const simulatePreset = computed(
  () =>
    simulatePresets.value.find(preset => preset.id === activeSimulatePresetId.value) ??
    simulatePresets.value[0]
)
const simFacilityLabel = computed(() => reasoningLabel('simulate', 'facilityLabel', '关联设施'))
const simCollateralLabel = computed(() => reasoningLabel('simulate', 'collateralLabel', '缓释价值'))
const simRatioLabel = computed(() => reasoningLabel('simulate', 'ratioLabel', '覆盖比'))
const simNoFacilityLabel = computed(() => reasoningLabel('simulate', 'noFacilityLabel', `无受波及${simFacilityLabel.value}`))
function defaultShockProperty() {
  return simulatePreset.value?.scenarios?.find(scenario => scenario.shock?.property)?.shock?.property ?? ''
}
const shockSourceNodes = computed(() => {
  const targetTypes = simulatePreset.value?.targetTypes ?? []
  return activeScopeCandidateNodes.value.filter(n => !targetTypes.length || targetTypes.includes(n.entityType))
})

const cycleAlertNodes = computed(() => {
  const targetTypes = simulatePreset.value?.targetTypes ?? []
  const byType = simulationReport.value?.impactedByType ?? {}
  return Object.keys(byType)
    .filter(type => !targetTypes.length || targetTypes.includes(type))
    .flatMap(type => byType[type] ?? [])
})

const mitigantNodes = computed(() => {
  const mitigantEntity = simulatePreset.value?.finance?.mitigantEntity
  return mitigantEntity
    ? activeScopeCandidateNodes.value.filter(n => n.entityType === mitigantEntity)
    : []
})

function numericPropsForEntityType(entityType: string): SkeletonPropertyMeta[] {
  const sk = skeletonEntityTypes.value.find(e => e.key === entityType)
  if (sk) {
    return sk.properties.filter(p => p.numeric && !p.identity)
  }
  const finance = simulatePreset.value?.finance
  if (finance && entityType === finance.mitigantEntity) {
    const props = [
      { key: finance.mitigantValueProperty, label: '缓释价值', type: 'money_fen', required: true, numeric: true, identity: false, enum: [] }
    ]
    if (finance.mitigantCapProperty) {
      props.push({ key: finance.mitigantCapProperty, label: '缓释折算上限', type: 'rate_bps', required: false, numeric: true, identity: false, enum: [] })
    }
    return props
  }
  return []
}

const numericShockCandidateNodes = computed<GraphNode[]>(() => {
  const mitigantEntity = simulatePreset.value?.finance?.mitigantEntity
  const rank = (t: string) => (mitigantEntity && t === mitigantEntity ? 0 : 1)
  return activeScopeCandidateNodes.value
    .filter(n => numericPropsForEntityType(n.entityType).some(p => typeof n.properties?.[p.key] === 'number'))
    .slice()
    .sort((a, b) => rank(a.entityType) - rank(b.entityType) || a.id.localeCompare(b.id))
})

const shockEntityNumericProps = computed<SkeletonPropertyMeta[]>(() => {
  const target = numericShockCandidateNodes.value.find(n => n.id === shockEntityId.value)
  if (!target) return []
  return numericPropsForEntityType(target.entityType).filter(
    p => typeof target.properties?.[p.key] === 'number'
  )
})

const isPenetrateThresholdValid = computed(
  () =>
    Number.isFinite(penetrateThresholdPct.value) &&
    penetrateThresholdPct.value >= 1 &&
    penetrateThresholdPct.value <= 100
)

const validPenetrateThresholdBps = computed(() =>
  isPenetrateThresholdValid.value ? Math.round(penetrateThresholdPct.value * 100) : 5000
)

const selectedSetAsset = computed(() => {
  if (!selectedSetKey.value) return undefined
  return availableSets.value.find(a => `${a.id}@${a.revision}` === selectedSetKey.value)
})

const shockSetAsset = computed(() => {
  if (!shockSetKey.value) return undefined
  return availableSets.value.find(a => `${a.id}@${a.revision}` === shockSetKey.value)
})

const linkedRouteSet = computed(() => {
  const setId = typeof route.query.setId === 'string' ? route.query.setId.trim() : ''
  if (!setId) return undefined
  const rev = Number(route.query.setRevision || route.query.revision || 0)
  return availableSets.value.find(a => a.id === setId && (rev === 0 || a.revision === rev))
})

const resultPanelTitle = computed(() => {
  switch (activeMode.value) {
    case 'paths':
      return '路径清单'
    case 'cycles':
      return '闭环清单'
    case 'penetrate':
      return '穿透结果'
    case 'simulate':
      return '冲击对比'
    case 'expand':
      return '关系明细'
    default:
      return '关系探索'
  }
})

const resultsBody = ref<HTMLElement>()
const shortestOnly = ref(false)
const pathResults = computed<GraphPathResult[]>(() => {
  const paths = modeResponses.paths?.paths ?? []
  return shortestOnly.value ? paths.filter(p => p.hops === paths[0]?.hops) : paths
})
const cycleResults = computed<GraphCycleResult[]>(() => modeResponses.cycles?.cycles ?? [])
const visibleCycleResults = computed<GraphCycleResult[]>(() => {
  if (cycleScope.value === 'anchor' && cycleAnchorId.value) {
    return cycleResults.value.filter(c => c.nodeIds.includes(cycleAnchorId.value))
  }
  return cycleResults.value
})
const activeCycle = computed<GraphCycleResult | undefined>(
  () => visibleCycleResults.value[selectedCycleIndex.value] ?? visibleCycleResults.value[0]
)
const penetrationReport = computed(() => modeResponses.penetrate?.penetration)
const penetrationHolders = computed<GraphPenetrationHolder[]>(
  () => penetrationReport.value?.holders ?? []
)
const unmergedVerifyGroups = computed(() =>
  verifyButtons.value
    .filter(b => !b.presetId || reasoningPresetFor(b.mode)?.id === b.presetId)
    .map(b => ({ ...b, ...unmergedCountsForGraph(mergeableGraphForMode(b.mode)) }))
    .filter(g => g.nodes > 0 || g.edges > 0)
)
const hasAnyUnmergedVerifyResults = computed(() => unmergedVerifyGroups.value.length > 0)
const pathUnmergedCount = computed(() =>
  unmergedDisplayCount(unmergedCountsForGraph(mergeableGraphForMode('paths')))
)
const cycleUnmergedCount = computed(() =>
  unmergedDisplayCount(unmergedCountsForGraph(mergeableGraphForMode('cycles')))
)
const penetrateUnmergedCount = computed(() =>
  unmergedDisplayCount(unmergedCountsForGraph(mergeableGraphForMode('penetrate')))
)
const currentVerifyUnmergedCount = computed(() => {
  const mode = currentVerifyMode.value
  return mode ? unmergedDisplayCount(unmergedCountsForGraph(mergeableGraphForMode(mode))) : 0
})
const saveMergeResultsSummary = computed(() =>
  unmergedVerifyGroups.value
    .map(g => `${g.label} ${g.nodes} 个对象${g.edges ? `、${g.edges} 条关系` : ''}`)
    .join('、')
)
const saveConfirmSummary = computed(() => {
  const groups = unmergedVerifyGroups.value
  if (!groups.length) return ''
  return `有 ${groups.length} 项查证结果尚未并入底稿：${saveMergeResultsSummary.value}。`
})
const graphSaveMergeResultsAvailable = computed(
  () =>
    graphSaveMode.value === 'branch' && !isSandboxMode.value && unmergedVerifyGroups.value.length > 0
)
const simulationReport = computed(() => modeResponses.simulate?.simulation)
const simulationFacilities = computed(() => simulationReport.value?.facilityImpacts ?? [])
const simulationImpacts = computed(() => simulationReport.value?.impactedNodes ?? [])
const simulationRuleTransitions = computed<GraphRuleTransition[]>(
  () => simulationReport.value?.ruleTransitions ?? []
)
const simulationActionProposals = computed<GraphActionProposal[]>(
  () => simulationReport.value?.actionProposals ?? []
)

interface ThreeStageCardVM {
  stage: string
  label: string
  applied: boolean
  tone: 'neutral' | 'danger' | 'warn' | 'safe'
  badgeClass: string
  badgeText: string
  primaryMetric: string
  deltaText?: string
  deltaTone?: string
  secondaryText: string
}

const simulationThreeStages = computed<ThreeStageCardVM[]>(() => {
  const rep = simulationReport.value
  if (!rep) return []
  const rawStages: GraphSimulationStageSnapshot[] =
    rep.stages && rep.stages.length === 3
      ? rep.stages
      : (() => {
          const facs = simulationFacilities.value
          const count = facs.length
          const sum = (fn: (f: (typeof facs)[number]) => number) =>
            facs.reduce((acc, f) => acc + (fn(f) || 0), 0)
          const bExp = sum(f => f.exposureAmountFen)
          const sExp = sum(f => f.shockedExposureFen ?? f.afterExposureFen ?? f.exposureAmountFen)
          const aExp = sum(f => f.afterExposureFen ?? f.exposureAmountFen)
          const bCol = sum(f => f.beforeCollateralFen)
          const sCol = sum(f => f.shockedCollateralFen ?? f.afterCollateralFen)
          const aCol = sum(f => f.afterCollateralFen)
          const ratio = (exp: number, col: number) =>
            count === 0 ? 0 : exp <= 0 ? 0 : col <= 0 ? 999900 : Math.round((exp * 10000) / col)
          const applied = Boolean(rep.actionSummary || simulatedActionSpec.value)
          return [
            {
              stage: 'baseline',
              label: '现状基线',
              applied: true,
              applicableFacilityCount: count,
              atRiskExposureFen: bExp,
              totalCollateralFen: bCol,
              totalShortfallFen: sum(f => f.beforeShortfallFen ?? 0),
              aggregateLtvBps: ratio(bExp, bCol),
              facilityBreachCount: facs.filter(f => f.beforeState === 'breach').length,
              ruleViolationCount: simulationRuleTransitions.value.filter(r => r.beforeState === 'violation').length
            },
            {
              stage: 'shocked',
              label: '冲击后（无应对）',
              applied: true,
              applicableFacilityCount: count,
              atRiskExposureFen: sExp,
              totalCollateralFen: sCol,
              totalShortfallFen: sum(f => f.shockedShortfallFen ?? f.afterShortfallFen ?? 0),
              aggregateLtvBps: ratio(sExp, sCol),
              facilityBreachCount: facs.filter(f => (f.shockedState ?? f.afterState) === 'breach').length,
              ruleViolationCount: simulationRuleTransitions.value.filter(
                r => (r.shockedState ?? r.afterState) === 'violation'
              ).length
            },
            {
              stage: 'remediated',
              label: '叠加行动后',
              applied,
              applicableFacilityCount: count,
              atRiskExposureFen: aExp,
              totalCollateralFen: aCol,
              totalShortfallFen: sum(f => f.afterShortfallFen ?? 0),
              aggregateLtvBps: ratio(aExp, aCol),
              facilityBreachCount: facs.filter(f => f.afterState === 'breach').length,
              ruleViolationCount: simulationRuleTransitions.value.filter(r => r.afterState === 'violation').length
            }
          ]
        })()

  const [baseStg, shockStg, remStg] = rawStages
  if (!baseStg || !shockStg || !remStg) return []

  const buildAppliedCard = (
    stg: GraphSimulationStageSnapshot,
    prev?: GraphSimulationStageSnapshot
  ): ThreeStageCardVM => {
    const hasFac = stg.applicableFacilityCount > 0
    const breaches = stg.facilityBreachCount + (hasFac ? 0 : stg.ruleViolationCount)
    const isDanger = hasFac ? stg.facilityBreachCount > 0 : stg.ruleViolationCount > 0
    const tone: ThreeStageCardVM['tone'] = !hasFac
      ? stg.ruleViolationCount > 0
        ? 'danger'
        : 'neutral'
      : isDanger
        ? 'danger'
        : 'safe'
    const badgeClass = !hasFac
      ? stg.ruleViolationCount > 0
        ? 'danger'
        : 'muted'
      : isDanger
        ? 'danger'
        : 'safe'
    const badgeText = !hasFac
      ? stg.ruleViolationCount > 0
        ? `规则阻断 ${stg.ruleViolationCount} 项`
        : simNoFacilityLabel.value
      : stg.facilityBreachCount > 0
        ? `红线阻断 ${stg.facilityBreachCount} 笔`
        : stg.stage === 'remediated'
          ? '✓ 恢复合规'
          : '规则通过'

    const primaryMetric = hasFac ? `LTV ${formatBps(stg.aggregateLtvBps)}` : `—（${simNoFacilityLabel.value}）`
    let deltaText: string | undefined
    let deltaTone: string | undefined
    if (hasFac && prev && prev.applicableFacilityCount > 0) {
      const diffBps = stg.aggregateLtvBps - prev.aggregateLtvBps
      if (diffBps !== 0) {
        const prefix = diffBps > 0 ? '+' : ''
        deltaText = `${prefix}${formatBps(diffBps)}`
        deltaTone = diffBps > 0 ? 'delta-up' : 'delta-down'
      }
    } else if (!hasFac && prev && stg.ruleViolationCount !== prev.ruleViolationCount) {
      const diffV = stg.ruleViolationCount - prev.ruleViolationCount
      deltaText = diffV > 0 ? `阻断 +${diffV}` : `阻断 ${diffV}`
      deltaTone = diffV > 0 ? 'delta-up' : 'delta-down'
    }

    const secondaryParts: string[] = []
    if (hasFac) {
      secondaryParts.push(`敞口 ${formatFenToWan(stg.atRiskExposureFen)}`)
      secondaryParts.push(`${simCollateralLabel.value} ${formatFenToWan(stg.totalCollateralFen)}`)
      if (stg.totalShortfallFen > 0) {
        secondaryParts.push(`缺口 ${formatFenToWan(stg.totalShortfallFen)}`)
      } else if (stg.stage === 'remediated' && (prev?.totalShortfallFen ?? 0) > 0) {
        secondaryParts.push('缺口清零')
      }
    } else {
      secondaryParts.push(`波及主体 ${rep.impactedCount} 个`)
      secondaryParts.push(`规则阻断 ${breaches} 项`)
    }

    return {
      stage: stg.stage,
      label: stg.label,
      applied: true,
      tone,
      badgeClass,
      badgeText,
      primaryMetric,
      deltaText,
      deltaTone,
      secondaryText: secondaryParts.join(' · ')
    }
  }

  const card1 = buildAppliedCard(baseStg)
  const card2 = buildAppliedCard(shockStg, baseStg)
  const card3: ThreeStageCardVM = remStg.applied
    ? buildAppliedCard(remStg, shockStg)
    : {
        stage: remStg.stage,
        label: remStg.label,
        applied: false,
        tone: 'neutral',
        badgeClass: 'muted',
        badgeText: '未叠加行动',
        primaryMetric: '待叠加缓释行动',
        secondaryText: simulationActionProposals.value.length
          ? '点击下方「⚡ 模拟执行行动验证修复」生成三态对比'
          : '当前冲击下暂无自动缓释行动提案'
      }

  return [card1, card2, card3]
})
const redlineBreachCount = computed(
  () =>
    simulationFacilities.value.filter(f => f.afterState === 'breach').length ||
    simulationRuleTransitions.value.filter(r => r.afterState === 'violation').length ||
    simulationImpacts.value.filter(n => n.severity === 'critical').length
)

const selectedNode = computed<GraphNode | undefined>(() =>
  displayGraph.value.nodes.find(n => n.id === selectedNodeId.value) ||
  canvasGraph.value.nodes.find(n => n.id === selectedNodeId.value) ||
  selectableNodes.value.find(n => n.id === selectedNodeId.value)
)

const previewScene = computed(() => {
  const matches = publishedInstanceViews(scenes.value, selectedNode.value?.entityType || '')
  return matches.length === 1 ? matches[0] : undefined
})

const primaryHandoffLink = computed(() => {
  if (!selectedNode.value) return undefined
  return sceneLinkForEntity(selectedNode.value.entityType, selectedNode.value.id)
})

const activeSandboxBannerText = computed(() => {
  const saved = canvasScenarios.value.find(s => s.id === activeSavedScenarioId.value)
  if (saved) return `情景：${saved.name}`
  if (simulationReport.value?.shockSummary) return cleanBusinessText(simulationReport.value.shockSummary)
  return reasoningLabel('simulate', 'idleBanner', `${simulatePreset.value?.label ?? ''}假设推演`)
})

const shockSliderPreviewText = computed(() => {
  if (shockKind.value !== 'collateral' || !shockEntityId.value || !shockPropertyKey.value) return ''
  const target = numericShockCandidateNodes.value.find(n => n.id === shockEntityId.value)
  const raw = target ? numProp(target.properties, shockPropertyKey.value) : undefined
  if (raw === undefined) return ''
  const nextVal = Math.round(raw * (1 + shockDeltaPct.value / 100))
  if (shockPropertyKey.value.endsWith('_fen')) {
    return `${formatFenToWan(raw)} → ${formatFenToWan(nextVal)}`
  }
  if (shockPropertyKey.value.endsWith('_bps')) {
    return `${formatBps(raw)} → ${formatBps(Math.min(10000, Math.max(0, nextVal)))}`
  }
  return ''
})

const selectedNodeFactRows = computed<{ key: string; label: string; value: string; danger?: boolean }[]>(() => {
  const node = selectedNode.value
  if (!node) return []
  const rows: { key: string; label: string; value: string; danger?: boolean }[] = []
  const seenLabels = new Set<string>()

  for (const m of node.functionMetrics ?? []) {
    const label = cleanBusinessLabel(m.name)
    const val = m.state === 'computed' ? cleanBusinessText(m.display) : '待补证据'
    if (!label || !val) continue
    const isDanger =
      node.riskStatus === 'violation' &&
      (m.functionId.includes('ltv') || m.outputKey.includes('ltv') || m.functionId.includes('debt'))
    rows.push({ key: `fn:${m.functionId}`, label, value: val, danger: isDanger })
    seenLabels.add(label)
  }

  for (const [k, v] of sortedNodeProperties(node)) {
    const formatted = cleanBusinessText(formatEntityPropertyValue(node.entityType, k, v))
    if (!formatted || formatted === node.label || formatted === node.id) continue
    const label = cleanBusinessLabel(entityPropertyLabel(node.entityType, k))
    if (!label || seenLabels.has(label)) continue
    rows.push({ key: `prop:${k}`, label, value: formatted })
    seenLabels.add(label)
  }
  return rows
})

const selectedNodeAlertVerdicts = computed<NodeRuleVerdict[]>(() =>
  (selectedNode.value?.ruleVerdicts ?? []).filter(
    rv => rv.state === 'violation' || rv.state === 'missing_evidence'
  )
)

const selectedNodeSandboxImpact = computed<{ rows: { label: string; value: string; critical?: boolean }[] } | null>(() => {
  if (!isSandboxMode.value || !selectedNode.value || !simulationReport.value) return null
  const id = selectedNode.value.id
  const fac = simulationFacilities.value.find(f => f.facilityId === id)
  if (fac) {
    const hasAction = Boolean(simulatedActionSpec.value && fac.shockedLtvBps !== undefined)
    const collVal =
      hasAction && fac.shockedCollateralFen !== undefined && fac.shockedCollateralFen !== fac.afterCollateralFen
        ? `${formatFenToWan(fac.beforeCollateralFen)} → ${formatFenToWan(fac.shockedCollateralFen)} → ${formatFenToWan(fac.afterCollateralFen)}`
        : `${formatFenToWan(fac.beforeCollateralFen)} → ${formatFenToWan(fac.afterCollateralFen)}`
    const ltvVal = hasAction
      ? `${formatBps(fac.beforeLtvBps)} → ${formatBps(fac.shockedLtvBps!)} → ${formatBps(fac.afterLtvBps)}`
      : `${formatBps(fac.beforeLtvBps)} → ${formatBps(fac.afterLtvBps)}`
    const rows: { label: string; value: string; critical?: boolean }[] = [
      {
        label: '押品估值 (推演前 → 后)',
        value: collVal,
        critical: fac.afterCollateralFen < fac.beforeCollateralFen
      }
    ]
    if (fac.afterExposureFen !== undefined && fac.afterExposureFen !== fac.exposureAmountFen) {
      rows.push({
        label: '风险敞口 (修复前 → 后)',
        value: `${formatFenToWan(fac.exposureAmountFen)} → ${formatFenToWan(fac.afterExposureFen)}`
      })
    }
    rows.push(
      {
        label: hasAction ? '模拟抵质押率 (基线 → 冲击 → 行动后)' : '模拟抵质押率 (前 → 后)',
        value: ltvVal,
        critical: fac.afterState === 'breach'
      },
      {
        label: '推演规则判决',
        value:
          fac.afterState === 'breach'
            ? '突破红线 · 阻断'
            : fac.afterState === 'warn'
              ? '预警区间'
              : '规则通过',
        critical: fac.afterState === 'breach'
      }
    )
    return { rows }
  }
  const imp = simulationImpacts.value.find(i => i.nodeId === id)
  if (imp) {
    const rows: { label: string; value: string; critical?: boolean }[] = [
      {
        label: '情景波及定位',
        value:
          imp.severity === 'source'
            ? `假设冲击源${executedShockBadgeSuffix.value}`
            : imp.severity === 'critical'
              ? '红线突破主体'
              : `关联波及（第 ${imp.hop} 跳）`,
        critical: imp.severity === 'critical'
      }
    ]
    if (imp.atRiskExposureFen > 0) {
      rows.push({
        label: '关联受险敞口',
        value: formatFenToWan(imp.atRiskExposureFen),
        critical: imp.severity === 'critical'
      })
    }
    if (imp.viaPath && imp.viaPath.length > 1) {
      rows.push({
        label: '传导路径',
        value: imp.viaPath.join(' → ')
      })
    }
    if (imp.reason) {
      rows.push({
        label: '传导归因',
        value: cleanBusinessText(imp.reason)
      })
    }
    return { rows }
  }
  return null
})

// Unmerged Database Neighbors for Palantir Vertex "Search Around"
const unmergedRelationGroups = computed(() => {
  if (!selectedNode.value || !probedNeighborGraph.value) return []
  const existingEdgeIds = new Set(canvasGraph.value.edges.map(e => e.id))
  const existingNodeIds = new Set(canvasGraph.value.nodes.map(n => n.id))
  const byRel = new Map<string, { relationType: string; label: string; edges: GraphEdge[]; newPeerIds: string[] }>()

  for (const e of probedNeighborGraph.value.edges) {
    if (e.from !== selectedNode.value.id && e.to !== selectedNode.value.id) continue
    if (existingEdgeIds.has(e.id)) continue
    const peer = e.from === selectedNode.value.id ? e.to : e.from
    const grp = byRel.get(e.relationType) ?? {
      relationType: e.relationType,
      label: e.label || relationLabel(e.relationType),
      edges: [],
      newPeerIds: []
    }
    grp.edges.push(e)
    if (!existingNodeIds.has(peer) && !grp.newPeerIds.includes(peer)) {
      grp.newPeerIds.push(peer)
    }
    byRel.set(e.relationType, grp)
  }
  return Array.from(byRel.values())
})

const aroundMenuSeedIds = computed<string[]>(() =>
  aroundMenuMulti.value
    ? selectionIds.value.slice()
    : selectedNodeId.value
      ? [selectedNodeId.value]
      : []
)

const aroundMenuGroupSuppressed = computed(
  () => aroundMenuMulti.value && selectionIds.value.length > 50
)

const multiRelationGroups = computed(() => {
  if (!multiProbedNeighborGraph.value || !selectionIds.value.length) return []
  const seedSet = new Set(selectionIds.value)
  const existingEdgeIds = new Set(canvasGraph.value.edges.map(e => e.id))
  const byRel = new Map<
    string,
    { relationType: string; label: string; edges: GraphEdge[]; peerIds: Set<string> }
  >()
  for (const e of multiProbedNeighborGraph.value.edges) {
    if (!seedSet.has(e.from) && !seedSet.has(e.to)) continue
    if (existingEdgeIds.has(e.id)) continue
    const peer = seedSet.has(e.from) ? e.to : e.from
    const grp = byRel.get(e.relationType) ?? {
      relationType: e.relationType,
      label: e.label || relationLabel(e.relationType),
      edges: [],
      peerIds: new Set<string>()
    }
    grp.edges.push(e)
    grp.peerIds.add(peer)
    byRel.set(e.relationType, grp)
  }
  return Array.from(byRel.values()).map(grp => ({
    relationType: grp.relationType,
    label: grp.label,
    edges: grp.edges,
    count: grp.peerIds.size
  }))
})

const aroundRelationGroups = computed(() => {
  if (aroundMenuMulti.value) {
    return aroundMenuGroupSuppressed.value ? [] : multiRelationGroups.value
  }
  return unmergedRelationGroups.value.map(grp => ({
    relationType: grp.relationType,
    label: grp.label,
    edges: grp.edges,
    count: grp.edges.length
  }))
})

// Palantir Vertex Property Histogram Computation over Canvas Nodes
interface HistogramBucket {
  id: string
  label: string
  color: string
  nodeIds: string[]
  pct: number
}

const histogramGroups = computed<{ key: string; label: string; buckets: HistogramBucket[] }[]>(() => {
  const nodes = canvasGraph.value.nodes
  const edges = canvasGraph.value.edges
  const total = Math.max(1, nodes.length)

  // 0. Ontology Rule Verdict Buckets
  const violationIds = nodes.filter(n => n.riskStatus === 'violation').map(n => n.id)
  const missingIds = nodes.filter(n => n.riskStatus === 'missing_evidence').map(n => n.id)
  const passIds = nodes
    .filter(n => n.riskStatus !== 'violation' && n.riskStatus !== 'missing_evidence' && (n.ruleVerdicts?.length ?? 0) > 0)
    .map(n => n.id)
  const ruleBuckets: HistogramBucket[] = [
    {
      id: 'rule:violation',
      label: '命中本体规则阻断/红线',
      color: '#ba1a1a',
      nodeIds: violationIds,
      pct: Math.round((violationIds.length / total) * 100)
    },
    {
      id: 'rule:missing',
      label: '缺证停算待补件',
      color: '#d97706',
      nodeIds: missingIds,
      pct: Math.round((missingIds.length / total) * 100)
    },
    {
      id: 'rule:pass',
      label: '本体规则核验通过',
      color: '#059669',
      nodeIds: passIds,
      pct: Math.round((passIds.length / total) * 100)
    }
  ].filter(b => b.nodeIds.length > 0)

  // 1. Entity Type Buckets
  const byType = new Map<string, string[]>()
  for (const n of nodes) {
    const list = byType.get(n.entityType) ?? []
    list.push(n.id)
    byType.set(n.entityType, list)
  }
  const typeBuckets: HistogramBucket[] = Array.from(byType.entries()).map(([et, ids]) => ({
    id: `type:${et}`,
    label: entityTypeLabel(et),
    color: entityColor(et),
    nodeIds: ids,
    pct: Math.round((ids.length / total) * 100)
  }))

  const byRelation = new Map<string, Set<string>>()
  for (const edge of edges) {
    const ids = byRelation.get(edge.relationType) ?? new Set<string>()
    ids.add(edge.from).add(edge.to)
    byRelation.set(edge.relationType, ids)
  }
  const relationBuckets = Array.from(byRelation, ([key, ids]) => ({
    id: `relation:${key}`,
    label: relationLabel(key),
    color: '#2563eb',
    nodeIds: [...ids],
    pct: Math.round(ids.size / total * 100)
  }))
  const annotatedIds = canvasAnnotations.value
    .filter(a => a.targetKind === 'node')
    .map(a => a.targetId)
    .filter(id => nodes.some(n => n.id === id))

  const roleBuckets: HistogramBucket[] = [
    {
      id: 'role:annotated',
      label: '带人工研判批注',
      color: '#d97706',
      nodeIds: annotatedIds,
      pct: Math.round((annotatedIds.length / total) * 100)
    }
  ].filter(b => b.nodeIds.length > 0)

  // 3. Monetary Scale Buckets
  const highScale: string[] = []
  const midScale: string[] = []
  const otherScale: string[] = []
  for (const n of nodes) {
    const fen =
      numProp(n.properties, 'net_assets_fen') ??
      numProp(n.properties, 'exposure_amount_fen') ??
      numProp(n.properties, 'appraised_value_fen') ??
      numProp(n.properties, 'net_worth_fen') ??
      numProp(n.properties, 'amount_fen') ??
      0
    if (fen >= 5_000_000_000) highScale.push(n.id)
    else if (fen >= 1_000_000_000) midScale.push(n.id)
    else otherScale.push(n.id)
  }
  const scaleBuckets: HistogramBucket[] = [
    {
      id: 'scale:high',
      label: '>= 5,000 万元',
      color: '#2563eb',
      nodeIds: highScale,
      pct: Math.round((highScale.length / total) * 100)
    },
    {
      id: 'scale:mid',
      label: '1,000 ~ 5,000 万元',
      color: '#059669',
      nodeIds: midScale,
      pct: Math.round((midScale.length / total) * 100)
    },
    {
      id: 'scale:low',
      label: '< 1,000 万元 / 其他',
      color: '#64748b',
      nodeIds: otherScale,
      pct: Math.round((otherScale.length / total) * 100)
    }
  ].filter(b => b.nodeIds.length > 0)

  return [
    { key: 'rules', label: '本体规则实时判决', buckets: ruleBuckets },
    { key: 'types', label: `对象类型 (${nodes.length})`, buckets: typeBuckets },
    { key: 'relations', label: '关系两端的对象', buckets: relationBuckets },
    { key: 'roles', label: '批注', buckets: roleBuckets },
    { key: 'scale', label: '资产 / 敞口规模', buckets: scaleBuckets }
  ].filter(g => g.buckets.length > 0)
})

const histogramMatchedNodeIds = computed<Set<string>>(() => {
  const out = new Set<string>()
  if (!selectedHistogramBuckets.value.length) return out
  for (const grp of histogramGroups.value) {
    for (const b of grp.buckets) {
      if (selectedHistogramBuckets.value.includes(b.id)) {
        b.nodeIds.forEach(id => out.add(id))
      }
    }
  }
  return out
})

const legendEntityTypes = computed(() => {
  const counts = new Map<string, number>()
  for (const n of displayGraph.value.nodes) {
    counts.set(n.entityType, (counts.get(n.entityType) || 0) + 1)
  }
  return Array.from(counts.entries()).map(([key, count]) => ({
    key,
    label: shortTypeLabel(key),
    count
  }))
})

const relatedSceneEntities = computed<Record<string, SceneEntityMeta>>(() => {
  const map: Record<string, SceneEntityMeta> = {}
  for (const e of scenes.value?.entities ?? []) {
    map[e.key] = e
  }
  return map
})

// Export candidate computation
const exportCandidatesByScope = computed<GraphNode[]>(() => {
  if (exportSelectionOverride.value) return exportSelectionOverride.value
  const nodeMap = new Map(displayGraph.value.nodes.map(n => [n.id, n]))
  for (const n of selectableNodes.value) {
    if (!nodeMap.has(n.id)) nodeMap.set(n.id, n)
  }

  if (exportScope.value === 'cycle' && activeCycle.value) {
    const uniq = Array.from(new Set(activeCycle.value.nodeIds))
    return uniq.map(id => nodeMap.get(id)).filter((n): n is GraphNode => Boolean(n))
  }
  if (exportScope.value === 'penetration' && penetrationHolders.value.length) {
    return penetrationHolders.value
      .map(h => nodeMap.get(h.holderId))
      .filter((n): n is GraphNode => Boolean(n))
  }
  if (exportScope.value === 'simulation' && simulationImpacts.value.length) {
    const uniq = Array.from(new Set(simulationImpacts.value.map(i => i.nodeId)))
    return uniq.map(id => nodeMap.get(id)).filter((n): n is GraphNode => Boolean(n))
  }
  return displayGraph.value.nodes
})

const exportTypeOptions = computed(() => {
  const grouped = new Map<string, string[]>()
  for (const n of exportCandidatesByScope.value) {
    const arr = grouped.get(n.entityType) ?? []
    if (!arr.includes(n.id)) arr.push(n.id)
    grouped.set(n.entityType, arr)
  }
  return Array.from(grouped.entries()).map(([entityType, ids]) => ({ entityType, ids }))
})

const currentExportIds = computed(
  () => exportTypeOptions.value.find(o => o.entityType === exportEntityType.value)?.ids ?? []
)

// Deterministic Directed Graph Layout Engine
interface PositionedNode extends GraphNode {
  x: number
  y: number
  subtitle: string
  riskDotColor?: string
  highlighted: boolean
  dimmed: boolean
  isPreview: boolean
  badge?: string
  badgeWidth: number
  statusTone?: 'path' | 'cycle' | 'controller' | 'danger' | 'shock'
  annotationText?: string
}

interface PositionedEdge {
  id: string
  from: string
  to: string
  pathD: string
  labelX: number
  labelY: number
  badgeText: string
  badgeWidth: number
  tone: 'default' | 'path' | 'cycle' | 'danger'
  dashed: boolean
  dimmed: boolean
  isPreview: boolean
}

const layoutGraph = computed<{
  width: number
  height: number
  nodes: PositionedNode[]
  edges: PositionedEdge[]
}>(() => {
  const rawNodes = displayGraph.value.nodes
  const rawEdges = displayGraph.value.edges
  if (!rawNodes.length) {
    return { width: 820, height: 360, nodes: [], edges: [] }
  }

  const highlightNodes = new Set<string>()
  const highlightEdges = new Set<string>()
  const nodeBadges = new Map<string, { text: string; tone: PositionedNode['statusTone'] }>()
  let activeTone: 'default' | 'path' | 'cycle' | 'danger' = 'default'

  if (activeMode.value === 'paths' && pathResults.value[selectedPathIndex.value]) {
    const p = pathResults.value[selectedPathIndex.value]!
    activeTone = 'path'
    p.nodeIds.forEach((id, idx) => {
      highlightNodes.add(id)
      if (idx === 0) nodeBadges.set(id, { text: '起点', tone: 'path' })
      else if (idx === p.nodeIds.length - 1) nodeBadges.set(id, { text: '终点', tone: 'path' })
    })
    p.edgeIds?.forEach(eid => highlightEdges.add(eid))
    if (!highlightEdges.size) {
      for (let i = 0; i < p.nodeIds.length - 1; i++) {
        const a = p.nodeIds[i]
        const b = p.nodeIds[i + 1]
        const match = rawEdges.find(
          e => (e.from === a && e.to === b) || (e.from === b && e.to === a)
        )
        if (match) highlightEdges.add(match.id)
      }
    }
  } else if (activeMode.value === 'cycles' && activeCycle.value) {
    const c = activeCycle.value
    activeTone = 'cycle'
    const ringIds = closedCycleUniqueNodes(c.nodeIds)
    ringIds.forEach(id => {
      highlightNodes.add(id)
      nodeBadges.set(id, { text: reasoningPresetFor('cycles')?.label || '闭环', tone: 'cycle' })
    })
    c.edgeIds?.forEach(eid => highlightEdges.add(eid))
    if (!highlightEdges.size) {
      const closed = closedCycleDisplayNodes(c.nodeIds)
      for (let i = 0; i < closed.length - 1; i++) {
        const match = rawEdges.find(e => e.from === closed[i] && e.to === closed[i + 1])
        if (match) highlightEdges.add(match.id)
      }
    }
  } else if (activeMode.value === 'penetrate' && penetrationReport.value) {
    activeTone = 'path'
    const targetId = penetrationReport.value.targetId
    highlightNodes.add(targetId)
    nodeBadges.set(targetId, { text: '穿透目标', tone: 'path' })
    for (const h of penetrationHolders.value) {
      highlightNodes.add(h.holderId)
      if (currentModeResponse.value?.truncated) {
        nodeBadges.set(h.holderId, { text: '路径不完整', tone: 'path' })
      } else if (h.humanControlVerified && h.exceedsControlThreshold) {
        nodeBadges.set(h.holderId, {
          text: `穿透+实控 ${formatBps(h.totalBps)}`,
          tone: 'controller'
        })
      } else if (h.exceedsControlThreshold) {
        nodeBadges.set(h.holderId, {
          text: `穿透 ${formatBps(h.totalBps)}`,
          tone: 'cycle'
        })
      } else {
        nodeBadges.set(h.holderId, { text: formatBps(h.totalBps), tone: 'path' })
      }
      for (const p of h.paths ?? []) {
        p.nodeIds.forEach(id => highlightNodes.add(id))
        p.edgeIds?.forEach(eid => highlightEdges.add(eid))
        for (let i = 0; i < p.nodeIds.length - 1; i++) {
          const match = rawEdges.find(e => e.from === p.nodeIds[i] && e.to === p.nodeIds[i + 1])
          if (match) highlightEdges.add(match.id)
        }
      }
    }
  } else if (activeMode.value === 'simulate' && simulationReport.value) {
    activeTone = 'danger'
    const facMap = new Map(simulationFacilities.value.map(f => [f.facilityId, f]))
    for (const imp of simulationImpacts.value) {
      highlightNodes.add(imp.nodeId)
      const fac = facMap.get(imp.nodeId)
      if (imp.severity === 'source' || imp.hop === 0) {
        nodeBadges.set(imp.nodeId, { text: `冲击源${executedShockBadgeSuffix.value}`, tone: 'shock' })
      } else if (fac?.afterState === 'pass' && simulatedActionSpec.value) {
        nodeBadges.set(imp.nodeId, {
          text: `修复通过 ${formatBps(fac.afterLtvBps)}`,
          tone: 'path'
        })
      } else if (imp.severity === 'critical' || fac?.afterState === 'breach') {
        nodeBadges.set(imp.nodeId, {
          text: fac
            ? `LTV ${formatBps(fac.beforeLtvBps)} → ${formatBps(fac.afterLtvBps)}`
            : '突破红线',
          tone: 'danger'
        })
      } else {
        nodeBadges.set(imp.nodeId, { text: `担保波及 H${imp.hop}`, tone: 'cycle' })
      }
      const pathIds = imp.viaPath ?? []
      for (let i = 0; i < pathIds.length - 1; i++) {
        const a = pathIds[i]
        const b = pathIds[i + 1]
        const match = rawEdges.find(
          e => (e.from === a && e.to === b) || (e.to === a && e.from === b)
        )
        if (match) highlightEdges.add(match.id)
      }
    }
  }

  const hasFocus = highlightNodes.size > 0
  const coords = new Map<string, { x: number; y: number }>()
  let canvasW = 860
  let canvasH = 420

  const ringNodeIds =
    activeMode.value === 'cycles' && activeCycle.value
      ? closedCycleUniqueNodes(activeCycle.value.nodeIds).filter(id =>
          rawNodes.some(n => n.id === id)
        )
      : []

  if (ringNodeIds.length >= 2) {
    const others = rawNodes.filter(n => !ringNodeIds.includes(n.id))
    const radius = Math.max(176, ringNodeIds.length * 56)
    const cx = others.length ? 335 : 440
    const cy = Math.max(245, radius + 86)
    ringNodeIds.forEach((id, idx) => {
      const angle = -Math.PI / 2 + (2 * Math.PI * idx) / ringNodeIds.length
      coords.set(id, {
        x: Math.round(cx + radius * Math.cos(angle)),
        y: Math.round(cy + radius * Math.sin(angle))
      })
    })
    others.forEach((n, idx) => {
      const col = Math.floor(idx / 5)
      const row = idx % 5
      coords.set(n.id, {
        x: cx + radius + 245 + col * 230,
        y: 84 + row * 98
      })
    })
    canvasW = Math.max(820, others.length ? cx + radius + 370 + Math.floor(others.length / 5) * 230 : 880)
    canvasH = Math.max(cy + radius + 94, 100 + Math.min(others.length, 5) * 98)
  } else {
    const colOf = (n: GraphNode): number => {
      if (activeMode.value === 'paths' && pathResults.value[selectedPathIndex.value]) {
        const idx = pathResults.value[selectedPathIndex.value]!.nodeIds.indexOf(n.id)
        if (idx >= 0) return idx
      }
      if (activeMode.value === 'penetrate' && penetrationReport.value) {
        if (n.id === penetrationReport.value.targetId) return 2
        const holder = penetrationHolders.value.find(h => h.holderId === n.id)
        if (holder) return holder.indirectBps > 0 && holder.directBps === 0 ? 0 : holder.holderType === 'NaturalPerson' ? 0 : 1
      }
      if (activeMode.value === 'simulate' && simulationReport.value) {
        const imp = simulationImpacts.value.find(i => i.nodeId === n.id)
        if (imp) return Math.min(4, Math.max(0, imp.hop))
      }
      if (typeof n.hop === 'number' && n.hop > 0) {
        return Math.min(4, n.hop)
      }
      if (n.isSeed) return 0
      switch (n.entityType) {
        case 'NaturalPerson':
          return 0
        case 'Organization':
          return 1
        case 'CreditFacility':
        case 'BusinessContract':
          return 2
        case 'CollateralAsset':
          return 3
        default:
          return 1
      }
    }

    const buckets = new Map<number, GraphNode[]>()
    for (const n of rawNodes) {
      const c = colOf(n)
      const list = buckets.get(c) ?? []
      list.push(n)
      buckets.set(c, list)
    }
    const sortedCols = Array.from(buckets.keys()).sort((a, b) => a - b)
    const maxRows = Math.max(1, ...Array.from(buckets.values()).map(v => v.length))
    const colGap = 288
    const rowGap = 114
    canvasW = Math.max(840, 240 + (sortedCols.length - 1) * colGap + 160)
    canvasH = Math.max(400, maxRows * rowGap + 120)

    sortedCols.forEach((colKey, colIdx) => {
      const list = (buckets.get(colKey) ?? []).slice().sort((a, b) => a.id.localeCompare(b.id))
      const totalH = (list.length - 1) * rowGap
      const startY = Math.round(canvasH / 2 - totalH / 2) + 8
      const x = 148 + colIdx * colGap
      list.forEach((node, rowIdx) => {
        coords.set(node.id, { x, y: startY + rowIdx * rowGap })
      })
    })
  }

  // Preserve user-dragged canvasPositions (and temporary previewPositions) across single-canvas overlays
  const ringSet = new Set(ringNodeIds)
  for (const n of rawNodes) {
    if (ringSet.has(n.id)) continue
    const custom = canvasPositions.value[n.id] ?? previewPositions.value[n.id]
    if (custom) {
      coords.set(n.id, { x: custom.x, y: custom.y })
    }
  }

  const noteMap = new Map(
    canvasAnnotations.value
      .filter(a => a.targetKind === 'node')
      .map(a => [a.targetId, a.label])
  )

  const baseNodesSet = canvasNodeIdSet.value
  const baseEdgesSet = canvasEdgeIdSet.value

  const positionedNodes: PositionedNode[] = rawNodes.map(n => {
    const pt = coords.get(n.id) ?? { x: 140, y: 120 }
    const badgeInfo = nodeBadges.get(n.id)
    const badgeText = badgeInfo?.text
    const riskDotColor =
      n.riskStatus === 'violation'
        ? '#b52e37'
        : n.riskStatus === 'missing_evidence'
          ? '#d97706'
          : undefined
    return {
      ...n,
      x: pt.x,
      y: pt.y,
      subtitle: conciseNodeSubtitle(n),
      riskDotColor,
      highlighted: highlightNodes.has(n.id),
      dimmed: hasFocus && !highlightNodes.has(n.id),
      isPreview: !baseNodesSet.has(n.id),
      badge: badgeText,
      badgeWidth: badgeText ? estimateTextWidth(badgeText) + 14 : 0,
      statusTone: badgeInfo?.tone,
      annotationText: noteMap.get(n.id)
    }
  })

  const pairGroups = new Map<string, GraphEdge[]>()
  for (const e of rawEdges) {
    if (!coords.has(e.from) || !coords.has(e.to)) continue
    const pairKey = e.from < e.to ? `${e.from}|${e.to}` : `${e.to}|${e.from}`
    const arr = pairGroups.get(pairKey) ?? []
    arr.push(e)
    pairGroups.set(pairKey, arr)
  }

  const positionedEdges: PositionedEdge[] = []
  for (const e of rawEdges) {
    const p1 = coords.get(e.from)
    const p2 = coords.get(e.to)
    if (!p1 || !p2 || e.from === e.to) continue

    const pairKey = e.from < e.to ? `${e.from}|${e.to}` : `${e.to}|${e.from}`
    const siblings = pairGroups.get(pairKey) ?? [e]
    const idxInPair = siblings.findIndex(s => s.id === e.id)

    const canonA = e.from < e.to ? p1 : p2
    const canonB = e.from < e.to ? p2 : p1
    const cdx = canonB.x - canonA.x
    const cdy = canonB.y - canonA.y
    const clen = Math.hypot(cdx, cdy) || 1
    const nx = -cdy / clen
    const ny = cdx / clen

    let centeredOffset =
      siblings.length === 1 ? 0 : (idxInPair - (siblings.length - 1) / 2) * 38

    if (centeredOffset === 0 && Math.abs(p2.x - p1.x) > 360) {
      const avgY = (p1.y + p2.y) / 2
      const sign = ny >= 0 ? 1 : -1
      centeredOffset = (avgY >= canvasH / 2 ? 68 : -72) * sign
    }

    const midX = (p1.x + p2.x) / 2 + nx * centeredOffset
    const midY = (p1.y + p2.y) / 2 + ny * centeredOffset

    const start = clipBoxBorder(p1.x, p1.y, midX, midY, NODE_W / 2 + 3, NODE_H / 2 + 3)
    const end = clipBoxBorder(p2.x, p2.y, midX, midY, NODE_W / 2 + 6, NODE_H / 2 + 6)

    const pathD =
      centeredOffset === 0
        ? `M ${start.x} ${start.y} L ${end.x} ${end.y}`
        : `M ${start.x} ${start.y} Q ${midX} ${midY} ${end.x} ${end.y}`

    const labelX =
      centeredOffset === 0
        ? Math.round((start.x + end.x) / 2)
        : Math.round(0.25 * start.x + 0.5 * midX + 0.25 * end.x)
    const labelY =
      centeredOffset === 0
        ? Math.round((start.y + end.y) / 2)
        : Math.round(0.25 * start.y + 0.5 * midY + 0.25 * end.y)

    const isHighlighted = highlightEdges.has(e.id)
    const isIncidentToSelected =
      Boolean(selectedNodeId.value) &&
      (e.from === selectedNodeId.value || e.to === selectedNodeId.value)
    const tone: PositionedEdge['tone'] = isHighlighted
      ? e.relationType === 'external_guarantee'
        ? 'cycle'
        : activeTone
      : isIncidentToSelected && activeMode.value === 'expand'
        ? 'path'
        : 'default'
    const showEdgePill =
      activeMode.value !== 'expand' || rawEdges.length <= 8 || isIncidentToSelected
    const badgeText = showEdgePill ? conciseEdgeLabel(e) : ''

    positionedEdges.push({
      id: e.id,
      from: e.from,
      to: e.to,
      pathD,
      labelX,
      labelY,
      badgeText,
      badgeWidth: badgeText ? estimateTextWidth(badgeText) + 14 : 0,
      tone,
      dashed: e.relationType === 'external_guarantee',
      dimmed: hasFocus && !isHighlighted,
      isPreview: !baseEdgesSet.has(e.id)
    })
  }

  return {
    width: canvasW,
    height: canvasH,
    nodes: positionedNodes,
    edges: positionedEdges
  }
})

const svgViewBox = computed(() => {
  const vw = Math.max(240, Math.round(layoutGraph.value.width / zoom.value))
  const vh = Math.max(160, Math.round(layoutGraph.value.height / zoom.value))
  const minX = Math.round((layoutGraph.value.width - vw) / 2 - panX.value)
  const minY = Math.round((layoutGraph.value.height - vh) / 2 - panY.value)
  return `${minX} ${minY} ${vw} ${vh}`
})

function cloneScenarioItem(s: GraphSavedScenario): GraphSavedScenario {
  return {
    ...s,
    objectSet: s.objectSet ? { ...s.objectSet } : undefined,
    actionSimulation: s.actionSimulation
      ? {
          actionId: s.actionSimulation.actionId,
          targetId: s.actionSimulation.targetId,
          parameters: s.actionSimulation.parameters ? { ...s.actionSimulation.parameters } : undefined
        }
      : undefined
  }
}

// Pure Helpers
function cloneSnapshot(): CanvasSnapshot {
  return {
    graph: {
      nodes: canvasGraph.value.nodes.map(n => ({ ...n, properties: { ...n.properties } })),
      edges: canvasGraph.value.edges.map(e => ({ ...e, properties: { ...e.properties } })),
      truncated: canvasGraph.value.truncated
    },
    annotations: canvasAnnotations.value.map(a => ({ ...a })),
    scenarios: canvasScenarios.value.map(cloneScenarioItem),
    positions: filteredPositionsForNodes(canvasGraph.value.nodes, canvasPositions.value)
  }
}

function recordUndoPoint() {
  undoStack.value = [...undoStack.value.slice(-19), cloneSnapshot()]
  redoStack.value = []
}

function undoCanvas() {
  const prev = undoStack.value.at(-1)
  if (!prev) return
  redoStack.value = [...redoStack.value, cloneSnapshot()]
  undoStack.value = undoStack.value.slice(0, -1)
  canvasGraph.value = prev.graph
  canvasAnnotations.value = prev.annotations
  canvasScenarios.value = prev.scenarios
  canvasPositions.value = { ...prev.positions }
  restoreSelection()
}

function redoCanvas() {
  const next = redoStack.value.at(-1)
  if (!next) return
  undoStack.value = [...undoStack.value, cloneSnapshot()]
  redoStack.value = redoStack.value.slice(0, -1)
  canvasGraph.value = next.graph
  canvasAnnotations.value = next.annotations
  canvasScenarios.value = next.scenarios
  canvasPositions.value = { ...next.positions }
  restoreSelection()
}

function restoreSelection() {
  selectedHistogramBuckets.value = []
  if (!selectionIds.value.length) return
  const surviving = selectionIds.value.filter(id =>
    canvasGraph.value.nodes.some(n => n.id === id)
  )
  if (!surviving.length) {
    clearNodeSelection()
    return
  }
  selectionIds.value = surviving
  if (surviving.length < 2) aroundMenuMulti.value = false
  resetMultiNeighborProbe()
  syncAnnotationDraft()
}

function mergeIntoCanvas(incoming: GraphData): { addedNodes: number; addedEdges: number } {
  const MAX_CANVAS_NODES = 300
  const nodeMap = new Map(canvasGraph.value.nodes.map(n => [n.id, n]))
  const prevNodeCount = nodeMap.size
  let capped = false
  for (const n of incoming.nodes) {
    if (!nodeMap.has(n.id) && nodeMap.size >= MAX_CANVAS_NODES) {
      capped = true
      continue
    }
    nodeMap.set(n.id, n)
  }
  const edgeMap = new Map(canvasGraph.value.edges.map(e => [e.id, e]))
  const prevEdgeCount = edgeMap.size
  for (const e of incoming.edges) {
    if (nodeMap.has(e.from) && nodeMap.has(e.to)) {
      edgeMap.set(e.id, e)
    }
  }
  const addedNodes = nodeMap.size - prevNodeCount
  const addedEdges = edgeMap.size - prevEdgeCount
  if (addedNodes === 0 && addedEdges === 0) {
    if (capped) {
      statusNotice.value = `单张研判子图上限为 ${MAX_CANVAS_NODES} 个节点，请先通过筛选或移出无关节点`
    }
    return { addedNodes: 0, addedEdges: 0 }
  }
  recordUndoPoint()
  const nextPreviewPos = { ...previewPositions.value }
  const nextCanvasPos = { ...canvasPositions.value }
  let migratedPos = false
  for (const n of incoming.nodes) {
    if (nextPreviewPos[n.id]) {
      if (!nextCanvasPos[n.id]) {
        nextCanvasPos[n.id] = nextPreviewPos[n.id]!
        migratedPos = true
      }
      delete nextPreviewPos[n.id]
    }
  }
  previewPositions.value = nextPreviewPos
  if (migratedPos) {
    canvasPositions.value = nextCanvasPos
  }
  canvasGraph.value = {
    nodes: Array.from(nodeMap.values()),
    edges: Array.from(edgeMap.values()),
    truncated: incoming.truncated || capped
  }
  if (capped) {
    statusNotice.value = `子图节点已达 ${MAX_CANVAS_NODES} 上限，超出部分未并入`
  }
  return { addedNodes, addedEdges }
}

function replaceCanvas(
  graph: GraphData,
  notes: GraphAnnotation[] = [],
  scens: GraphSavedScenario[] = [],
  resetBaseline = false,
  positions: Record<string, GraphNodePosition> = {},
  keepUndoHistory = false
) {
  selectedHistogramBuckets.value = []
  panX.value = 0
  panY.value = 0
  canvasGraph.value = {
    nodes: graph.nodes.slice(),
    edges: graph.edges.slice(),
    truncated: graph.truncated
  }
  canvasAnnotations.value = notes.map(n => ({ ...n }))
  canvasScenarios.value = scens.map(cloneScenarioItem)
  canvasPositions.value = filteredPositionsForNodes(graph.nodes, positions)
  previewPositions.value = {}
  if (!keepUndoHistory) {
    undoStack.value = []
    redoStack.value = []
  }
  if (resetBaseline) {
    baselineSignature.value = computeCanvasSignature(
      canvasGraph.value,
      canvasAnnotations.value,
      canvasScenarios.value,
      canvasPositions.value
    )
  }
  const survivingSelection = selectionIds.value.filter(id =>
    graph.nodes.some(n => n.id === id)
  )
  if (!graph.nodes.length || !survivingSelection.length) {
    clearNodeSelection()
    probedNeighborGraph.value = null
  } else {
    selectionIds.value = survivingSelection
    bulkBarDismissed.value = false
    probedNeighborGraph.value = deriveLocalNeighborGraph(selectedNodeId.value)
  }
  syncAnnotationDraft()
}

function clearSandboxState() {
  delete modeResponses.simulate
  delete lastRequestKeys.simulate
  for (const preset of simulatePresets.value) presetResultCache.delete(preset.id)
  simulatedActionSpec.value = null
  lastExecutedSimSnapshot.value = null
  executedShockBadgeSuffix.value = ''
  activeSavedScenarioId.value = ''
  activeShockPreset.value = ''
}

function enterSandboxMode() {
  saveConfirmOpen.value = false
  stageView.value = 'canvas'
  activeMode.value = 'simulate'
  expandParamOpen.value = false
  resultsCollapsed.value = false
  resultsPanelHeight.value = Math.max(resultsPanelHeight.value, 312)
  inspectorFactsCollapsedInSandbox.value = true
  errorMsg.value = ''
  if (!activeSimulatePresetId.value && simulatePresets.value[0]) {
    activeSimulatePresetId.value = simulatePresets.value[0].id
  }
  if (shockKind.value === 'collateral' && !shockEntityId.value) {
    shockEntityId.value = mitigantNodes.value[0]?.id || numericShockCandidateNodes.value[0]?.id || ''
    syncShockPropertyForEntity()
  }
  if (!activeShockPreset.value && !modeResponses.simulate) {
    primeDefaultScenarioHighlight()
  }
}

function primeDefaultScenarioHighlight() {
  const scenario = simulatePreset.value?.scenarios?.[0]
  if (!scenario) {
    shockKind.value = 'contagion'
    shockSetKey.value = ''
    shockContagionEntityId.value = shockSourceNodes.value[0]?.id || ''
    return
  }
  activeShockPreset.value = scenario.id
  const hops = simulatePreset.value?.maxHops || 3
  shockMaxHops.value = hops
  if (scenario.shock?.property) {
    shockKind.value = 'collateral'
    const asset = mitigantNodes.value[0] || numericShockCandidateNodes.value[0]
    if (asset) {
      shockEntityId.value = asset.id
      shockPropertyKey.value = scenario.shock.property
      syncShockPropertyForEntity()
    }
    shockDeltaPct.value = (scenario.shock.deltaPctBps ?? 0) / 100
  } else {
    shockKind.value = 'contagion'
    const source = shockSourceNodes.value[1] || shockSourceNodes.value[0] || activeScopeCandidateNodes.value[0]
    if (source) {
      shockSetKey.value = ''
      shockContagionEntityId.value = source.id
    }
  }
}

function onScenarioToolbarClick() {
  if (!canvasGraph.value.nodes.length) {
    flashVerifyHint('画布为空，请先添加对象')
    return
  }
  if (isSandboxMode.value) exitSandboxMode()
  else if (scenarioEntry.value) launchTemplate(scenarioEntry.value)
}

function exitSandboxMode() {
  clearVerifyHint()
  clearSandboxState()
  activeMode.value = 'expand'
  resultsCollapsed.value = true
  errorMsg.value = ''
}

function exitToFactCanvas() {
  clearVerifyHint()
  clearSandboxState()
  activeMode.value = 'expand'
  resultsCollapsed.value = true
  errorMsg.value = ''
}

function clearNodeSelection() {
  aroundMenu.value?.hidePopover()
  selectionIds.value = []
  aroundMenuMulti.value = false
  resetMultiNeighborProbe()
  bulkBarDismissed.value = false
  inspectorRuleExpanded.value = false
  inspectorNoteEditing.value = false
}

function openNoteEditor() {
  syncAnnotationDraft()
  inspectorNoteEditing.value = true
  void nextTick(() => noteTextareaRef.value?.focus())
}

function cancelNoteEditor() {
  syncAnnotationDraft()
  inspectorNoteEditing.value = false
}

function dismissStaleBanner() {
  staleNodeIds.value = []
  staleEdgeIds.value = []
}

function cancelInFlightCanvasRequests() {
  querySeq++
  queryAbort?.abort()
  runningQuery.value = false
  probeSeq++
  probeAbort?.abort()
  loadingNeighbors.value = false
}

function confirmDiscardDirty(actionLabel: string): boolean {
  if (!isCanvasDirty.value) return true
  return window.confirm(`当前子图有未保存的画布、批注或情景更改，确定放弃未保存修改并${actionLabel}吗？`)
}

function clearModeResponses() {
  copilotExpansion.value = undefined
  cancelPicking()
  previewPositions.value = {}
  presetResultCache.clear()
  activePresetId.value = ''
  activeSimulatePresetId.value = ''
  delete modeResponses.expand
  delete modeResponses.paths
  delete modeResponses.cycles
  delete modeResponses.penetrate
  delete executedScopeByMode.paths
  delete executedScopeByMode.cycles
  delete executedScopeByMode.penetrate
  delete lastRequestKeys.expand
  delete lastRequestKeys.paths
  delete lastRequestKeys.cycles
  delete lastRequestKeys.penetrate
  delete lastRequestKeys.simulate
  clearSandboxState()
}

function reportError(title: string, err: unknown) {
  errorTitle.value = title
  errorMsg.value = err instanceof Error ? err.message : String(err)
}

function clearStatusNotice() {
  statusNotice.value = ''
  lastSavedSet.value = undefined
}

function annotationByNodeId(nodeId: string): GraphAnnotation | undefined {
  return canvasAnnotations.value.find(a => a.targetKind === 'node' && a.targetId === nodeId)
}

function syncAnnotationDraft() {
  annotationDraftText.value = annotationByNodeId(selectedNodeId.value)?.label ?? ''
}

function applySelectedNodeAnnotation() {
  if (!selectedNodeId.value || !annotationDraftText.value) return
  recordUndoPoint()
  const rest = canvasAnnotations.value.filter(
    a => !(a.targetKind === 'node' && a.targetId === selectedNodeId.value)
  )
  canvasAnnotations.value = [
    ...rest,
    {
      targetId: selectedNodeId.value,
      targetKind: 'node',
      label: annotationDraftText.value,
      tone: 'warn'
    }
  ]
  inspectorNoteEditing.value = false
}

function clearSelectedNodeAnnotation() {
  if (!selectedNodeId.value) return
  recordUndoPoint()
  canvasAnnotations.value = canvasAnnotations.value.filter(
    a => !(a.targetKind === 'node' && a.targetId === selectedNodeId.value)
  )
  annotationDraftText.value = ''
  inspectorNoteEditing.value = false
}

// Subgraph Instance Lifecycle Operations
async function openSubgraphInstance(
  id: string,
  revision?: number,
  skipDirtyConfirm = false,
  preserveResults = false
) {
  if (!skipDirtyConfirm && !confirmDiscardDirty('切换子图或版本')) return
  saveConfirmOpen.value = false
  const switchingGraph = currentInstance.value?.id !== id
  cancelInFlightCanvasRequests()
  const seq = ++hydrateSeq
  hydrateAbort?.abort()
  hydrateAbort = new AbortController()
  hydratingGraph.value = true
  errorMsg.value = ''

  try {
    const res = await graphHydrate(id, { revision }, hydrateAbort.signal)
    if (seq !== hydrateSeq) return
    if (switchingGraph) clearNodeSelection()
    else {
      inspectorRuleExpanded.value = false
      inspectorNoteEditing.value = false
    }
    currentInstance.value = res.instance
    instanceHistory.value = res.history
    staleNodeIds.value = res.staleNodeIds ?? []
    staleEdgeIds.value = res.staleEdgeIds ?? []
    staleScenarioIds.value = res.staleScenarioIds ?? []
    const keepResults = preserveResults && activeMode.value !== 'simulate'
    if (keepResults) {
      cancelPicking()
      clearSandboxState()
    } else {
      clearModeResponses()
      activeMode.value = 'expand'
      resultsCollapsed.value = true
    }
    expandParamOpen.value = false
    replaceCanvas(
      res.hydrated,
      res.instance.annotations ?? [],
      res.instance.scenarios ?? [],
      true,
      res.instance.positions ?? {}
    )
  } catch (err) {
    if (hydrateAbort.signal.aborted || seq !== hydrateSeq) return
    reportError('加载子图实例失败', err)
  } finally {
    if (seq === hydrateSeq) hydratingGraph.value = false
  }
}

function onSelectSubgraphId(e: Event) {
  const selectEl = e.target as HTMLSelectElement
  const val = selectEl.value
  const currentVal = currentInstance.value?.id || '__draft__'
  if (val === currentVal) return
  if (!confirmDiscardDirty('切换子图')) {
    selectEl.value = currentVal
    return
  }
  if (val === '__draft__') {
    createNewBlankSubgraph(true)
    return
  }
  void openSubgraphInstance(val, undefined, true)
}

function onSelectRevision(e: Event) {
  if (!currentInstance.value) return
  const selectEl = e.target as HTMLSelectElement
  const rev = Number(selectEl.value)
  if (rev === currentInstance.value.revision) return
  if (!confirmDiscardDirty('切换历史版本')) {
    selectEl.value = String(currentInstance.value.revision)
    return
  }
  void openSubgraphInstance(currentInstance.value.id, rev, true)
}

function createNewBlankSubgraph(skipDirtyConfirm = false) {
  if (!skipDirtyConfirm && !confirmDiscardDirty('新建子图')) return
  saveConfirmOpen.value = false
  cancelInFlightCanvasRequests()
  clearStatusNotice()
  errorMsg.value = ''
  currentInstance.value = null
  instanceHistory.value = []
  staleNodeIds.value = []
  staleEdgeIds.value = []
  staleScenarioIds.value = []
  draftGraphTitle.value = '新建研判子图'
  clearModeResponses()
  clearNodeSelection()
  activeMode.value = 'expand'
  resultsCollapsed.value = true
  selectLeftTab('library')
  stageView.value = 'canvas'
  expandMergeIntoCanvas.value = true
  expandParamOpen.value = false
  replaceCanvas({ nodes: [], edges: [], truncated: false }, [], [], true)
}

function openPicker(spec = '') {
  graphSaveBarOpen.value = false
  exportBarOpen.value = false
  pickerType.value = spec
}

function addObjects(nodes: GraphNode[]) {
  const { addedNodes } = mergeIntoCanvas({ nodes, edges: [], truncated: false })
  if (!addedNodes) return
  stageView.value = 'canvas'
  activeMode.value = 'expand'
  resetCanvasViewport()
  selectNode(nodes[0]!.id)
}

function closeAroundOnBlur(event: FocusEvent) {
  if (!aroundMenu.value?.contains(event.relatedTarget as Node | null)) aroundMenu.value?.hidePopover()
}

function closeVerifyFoldOnBlur(event: FocusEvent) {
  const target = event.relatedTarget as Node | null
  if (verifyFoldTrigger.value?.contains(target) || moreTrigger.value?.contains(target)) return
  if (!verifyFoldMenu.value?.contains(target)) {
    verifyFoldMenu.value?.hidePopover()
    verifyFoldOpen.value = false
  }
}

function onVerifyFoldClick(event: MouseEvent, onlyMore = false) {
  moreOnly.value = onlyMore
  const menu = verifyFoldMenu.value
  if (!menu) return
  if (menu.matches(':popover-open')) {
    menu.hidePopover()
    verifyFoldOpen.value = false
    return
  }
  const rect = (event.currentTarget as Element).getBoundingClientRect()
  menu.style.left = `${Math.max(8, Math.min(rect.left, window.innerWidth - 264))}px`
  menu.style.top = `${Math.max(8, Math.min(rect.bottom + 4, window.innerHeight - 320))}px`
  menu.showPopover()
  verifyFoldOpen.value = true
  void nextTick(() => menu.querySelector('button')?.focus())
}

function onVerifyMenuPick(mode: VerifyMode, presetId = '') {
  verifyFoldMenu.value?.hidePopover()
  verifyFoldOpen.value = false
  onVerifyClick(mode, presetId)
}

function showAround(event: MouseEvent, id: string, options: { forceSingle?: boolean } = {}) {
  if (picking.value) return
  const reason = expandBlockReason(id)
  if (reason) {
    flashVerifyHint(reason)
    return
  }
  const multi = !options.forceSingle && selectionIds.value.length >= 2 && selectionIds.value.includes(id)
  aroundMenuMulti.value = multi
  if (multi) {
    ensureMultiNeighborProbe(selectionIds.value.slice())
  } else if (id !== selectedNodeId.value) {
    selectNode(id)
  } else if (neighborFailed.value || overview.value?.initialGraph?.truncated) {
    void probeSelectedNodeNeighbors(id)
  }
  const menu = aroundMenu.value
  if (!menu) return
  const rect = (event.currentTarget as Element).getBoundingClientRect()
  const x = event.type === 'contextmenu' ? event.clientX : rect.left
  const y = event.type === 'contextmenu' ? event.clientY : rect.bottom + 4
  menu.style.left = `${Math.max(8, Math.min(x, window.innerWidth - 264))}px`
  menu.style.top = `${Math.max(8, Math.min(y, window.innerHeight - 320))}px`
  if (!menu.matches(':popover-open')) menu.showPopover()
  void nextTick(() => menu.querySelector('button')?.focus())
}

function onExploreClick(event: MouseEvent) {
  if (runningQuery.value) return
  showAround(event, selectedNodeId.value)
}

function openExpandParam() {
  if (isSandboxMode.value) return
  const seeds = aroundMenuSeedIds.value.slice()
  if (seeds.length) {
    primarySeedId.value = seeds.at(-1) ?? seeds[0]!
    expandSeedIds.value = seeds
    expandSourceKind.value = 'seeds'
  }
  expandParamOpen.value = true
}

function removeExpandSeed(id: string) {
  expandSeedIds.value = expandSeedIds.value.filter(x => x !== id)
  if (primarySeedId.value === id) {
    primarySeedId.value = expandSeedIds.value.at(-1) ?? ''
  }
}

function openAroundForNode(event: MouseEvent, nodeId: string) {
  showAround(event, nodeId, { forceSingle: true })
}

function interfaceLabelByName(name: string): string {
  return skeletonInterfaces.value.find(i => i.name === name)?.label || name
}

function templateContractLabel(tpl?: GraphTemplateSpec): string {
  if (!tpl) return '授信关联主体'
  if (tpl.rootInterface) {
    return `◈ ${interfaceLabelByName(tpl.rootInterface)}`
  }
  return entityTypeLabel(tpl.rootEntityType || 'Organization')
}

function nodesForTemplate(tpl?: GraphTemplateSpec): GraphNode[] {
  if (!tpl) return selectableNodes.value
  if (tpl.rootInterface) {
    const ifc = skeletonInterfaces.value.find(i => i.name === tpl.rootInterface)
    const allowed = new Set(ifc?.implementers ?? [])
    const matches = selectableNodes.value.filter(
      n => allowed.has(n.entityType) || n.interfaces?.includes(tpl.rootInterface!)
    )
    return matches.length ? matches : selectableNodes.value
  }
  if (tpl.rootEntityType) {
    const list = selectableNodes.value.filter(n => n.entityType === tpl.rootEntityType)
    return list.length ? list : selectableNodes.value
  }
  return selectableNodes.value
}

function defaultRootForTemplate(tpl?: GraphTemplateSpec): string {
  return nodesForTemplate(tpl)[0]?.id || ''
}

async function applyGraphTemplate(tpl: GraphInstance) {
  const rootId = templateTargetMap[tpl.id] || defaultRootForTemplate(tpl.template)
  if (!rootId) return
  if (!confirmDiscardDirty('套用子图模板')) return
  cancelInFlightCanvasRequests()
  const seq = ++hydrateSeq
  hydrateAbort?.abort()
  hydrateAbort = new AbortController()
  hydratingGraph.value = true
  errorMsg.value = ''

  try {
    const res = await graphHydrate(tpl.id, { rootId }, hydrateAbort.signal)
    if (seq !== hydrateSeq) return
    currentInstance.value = null
    instanceHistory.value = []
    staleNodeIds.value = []
    staleEdgeIds.value = []
    staleScenarioIds.value = []
    draftGraphTitle.value = `${nodeLabelById(rootId)} · ${tpl.name}`
    clearModeResponses()
    clearNodeSelection()
    activeMode.value = 'expand'
    resultsCollapsed.value = true
    stageView.value = 'canvas'
    replaceCanvas(res.hydrated, [], [], false)
    baselineSignature.value = 'template-unsaved'
    statusNotice.value = `已按模板「${tpl.name}」围绕 ${rootId} 实例化生成 ${res.hydrated.nodes.length} 个实体子图，并完成挂载规则求值`
    const analysisId = res.instance.template?.analysisPreset
    if (analysisId) {
      const p = reasoningPresets.value.find(item => item.id === analysisId && placements(item).includes('subgraph'))
      const root = resolveNode(rootId)
      if (!p || !root || !appliesTo(p, root.entityType)) {
        statusNotice.value += '，关联的分析模板不可用或不适用，已跳过'
      } else if (p.algorithm === 'cycles' || p.algorithm === 'penetrate') {
        queryWithinSubgraph.value = true
        applyReasoningPreset(p.algorithm, p.id)
        if (p.algorithm === 'penetrate') {
          penetrateTargetId.value = rootId
          executePenetrateRequest()
        } else {
          cycleAnchorId.value = ''
          cycleScope.value = 'all'
          await executeCyclesRequest()
        }
      }
    }
  } catch (err) {
    if (hydrateAbort.signal.aborted || seq !== hydrateSeq) return
    reportError('套用子图模板失败', err)
  } finally {
    if (seq === hydrateSeq) hydratingGraph.value = false
  }
}

function openGraphSaveModal(mode: 'branch' | 'template') {
  saveConfirmOpen.value = false
  graphSaveMode.value = mode
  graphSaveBarOpen.value = true
  pickerType.value = null
  exportBarOpen.value = false
  graphFormShared.value = false
  if (mode === 'template') {
    templateAnalysis.value = ''
    graphFormName.value = `${templateRootDisplayLabel.value.split(' ')[0]} ${templateMaxHops.value} 跳研判模板`
    graphFormDesc.value = '基于本体类型/多态接口与关系骨架的参数化多跳排查模板'
  } else {
    graphSaveMergeResults.value = true
    graphFormName.value = currentInstance.value
      ? `${currentInstance.value.name} · 副本`
      : draftGraphTitle.value
    graphFormDesc.value = currentInstance.value?.description || ''
  }
}

async function quickSaveCurrentVersion() {
  if (!currentInstance.value?.mine || isViewingHistoricalRevision.value) {
    openGraphSaveModal('branch')
    return
  }
  if (!isSandboxMode.value && unmergedVerifyGroups.value.length) {
    saveConfirmOpen.value = true
    await nextTick()
    saveConfirmPrimaryBtn.value?.focus()
    return
  }
  await performQuickSaveCurrentVersion()
}

async function performQuickSaveCurrentVersion() {
  if (!currentInstance.value?.mine || isViewingHistoricalRevision.value) {
    openGraphSaveModal('branch')
    return
  }
  savingGraph.value = true
  errorMsg.value = ''
  try {
    const saved = await graphSave('save', {
      id: currentInstance.value.id,
      revision: currentInstance.value.revision,
      name: currentInstance.value.name,
      description: currentInstance.value.description,
      kind: 'instance',
      shared: currentInstance.value.shared,
      nodeIds: canvasGraph.value.nodes.map(n => n.id),
      edgeIds: canvasGraph.value.edges.map(e => e.id),
      positions: filteredPositionsForNodes(canvasGraph.value.nodes, canvasPositions.value),
      annotations: canvasAnnotations.value,
      scenarios: canvasScenarios.value
    })
    await refreshGraphsList()
    const keepSim = isSandboxMode.value && Boolean(modeResponses.simulate)
    const savedSimResp = modeResponses.simulate
    const savedSimKey = lastRequestKeys.simulate
    const savedAction = simulatedActionSpec.value
    const savedSnap = lastExecutedSimSnapshot.value
    const savedBadge = executedShockBadgeSuffix.value
    const savedActiveScenId = activeSavedScenarioId.value
    await openSubgraphInstance(saved.id, undefined, true, true)
    if (keepSim && savedSimResp) {
      activeMode.value = 'simulate'
      resultsCollapsed.value = false
      modeResponses.simulate = savedSimResp
      if (savedSimKey) lastRequestKeys.simulate = savedSimKey
      simulatedActionSpec.value = savedAction
      lastExecutedSimSnapshot.value = savedSnap
      executedShockBadgeSuffix.value = savedBadge
      activeSavedScenarioId.value = savedActiveScenId
    }
    statusNotice.value = `已保存子图「${saved.name}」新版本 v${saved.revision}${saved.scenarios?.length ? `（含 ${saved.scenarios.length} 个情景）` : ''}`
  } catch (err) {
    reportError('保存子图版本失败', err)
  } finally {
    savingGraph.value = false
  }
}

async function confirmMergeAndQuickSave() {
  saveConfirmOpen.value = false
  if (isSandboxMode.value) return
  mergeAllUnmergedVerifyResults()
  await performQuickSaveCurrentVersion()
}

async function confirmSaveCanvasOnly() {
  saveConfirmOpen.value = false
  await performQuickSaveCurrentVersion()
}

function focusSaveVersionButton() {
  void nextTick(() => saveVersionBtn.value?.focus())
}

function cancelSaveConfirm() {
  if (!saveConfirmOpen.value) return
  saveConfirmOpen.value = false
  focusSaveVersionButton()
}

async function submitGraphSave() {
  if (!graphFormName.value) return
  savingGraph.value = true
  errorMsg.value = ''
  try {
    if (
      graphSaveMode.value === 'branch' &&
      graphSaveMergeResults.value &&
      !isSandboxMode.value
    ) {
      mergeAllUnmergedVerifyResults()
    }
    const payload =
      graphSaveMode.value === 'template'
        ? {
            name: graphFormName.value,
            description: graphFormDesc.value,
            kind: 'template' as const,
            shared: graphFormShared.value,
            nodeIds: [],
            edgeIds: [],
            annotations: [],
            scenarios: [],
            template: templateRootSpec.value.startsWith('iface:')
              ? {
                  rootInterface: templateRootSpec.value.slice(6),
                  analysisPreset: subgraphPresets.value.find(p => p.id === templateAnalysis.value)?.id,
                  maxHops: templateMaxHops.value,
                  relations: selectedRelations.value,
                  direction: 'both' as GraphDirection
                }
              : {
                  rootEntityType: templateRootSpec.value.replace(/^type:/, ''),
                  analysisPreset: subgraphPresets.value.find(p => p.id === templateAnalysis.value)?.id,
                  maxHops: templateMaxHops.value,
                  relations: selectedRelations.value,
                  direction: 'both' as GraphDirection
                }
          }
        : {
            name: graphFormName.value,
            description: graphFormDesc.value,
            kind: 'instance' as const,
            shared: graphFormShared.value,
            nodeIds: canvasGraph.value.nodes.map(n => n.id),
            edgeIds: canvasGraph.value.edges.map(e => e.id),
            positions: filteredPositionsForNodes(canvasGraph.value.nodes, canvasPositions.value),
            annotations: canvasAnnotations.value,
            scenarios: canvasScenarios.value
          }
    const saved = await graphSave('save', payload)
    graphSaveBarOpen.value = false
    await refreshGraphsList()
    if (saved.kind === 'instance') {
      const keepSim = isSandboxMode.value && Boolean(modeResponses.simulate)
      const savedSimResp = modeResponses.simulate
      const savedSimKey = lastRequestKeys.simulate
      const savedAction = simulatedActionSpec.value
      const savedSnap = lastExecutedSimSnapshot.value
      const savedBadge = executedShockBadgeSuffix.value
      const savedActiveScenId = activeSavedScenarioId.value
      await openSubgraphInstance(saved.id, undefined, true, true)
      if (keepSim && savedSimResp) {
        activeMode.value = 'simulate'
        resultsCollapsed.value = false
        modeResponses.simulate = savedSimResp
        if (savedSimKey) lastRequestKeys.simulate = savedSimKey
        simulatedActionSpec.value = savedAction
        lastExecutedSimSnapshot.value = savedSnap
        executedShockBadgeSuffix.value = savedBadge
        activeSavedScenarioId.value = savedActiveScenId
      }
      statusNotice.value = `已持久化保存子图实例「${saved.name} · v${saved.revision}」`
    } else {
      selectLeftTab('library')
      statusNotice.value = `已保存参数化子图模板「${saved.name} · v${saved.revision}」`
    }
  } catch (err) {
    reportError('保存子图失败', err)
  } finally {
    savingGraph.value = false
  }
}

async function archiveCurrentSubgraph() {
  if (!currentInstance.value?.mine) return
  const headRev = latestInstanceRevision.value || currentInstance.value.revision
  if (
    !window.confirm(
      `确定归档子图「${currentInstance.value.name}」吗？归档后该子图将从目录移除，未保存更改也将丢弃。`
    )
  ) {
    return
  }
  savingGraph.value = true
  errorMsg.value = ''
  try {
    const archivedName = currentInstance.value.name
    await graphSave('archive', {
      id: currentInstance.value.id,
      revision: headRev,
      name: currentInstance.value.name
    })
    await refreshGraphsList()
    if (instanceGraphs.value[0]) {
      await openSubgraphInstance(instanceGraphs.value[0].id, undefined, true)
    } else {
      createNewBlankSubgraph(true)
    }
    statusNotice.value = `已归档子图「${archivedName}」`
  } catch (err) {
    reportError('归档子图失败', err)
  } finally {
    savingGraph.value = false
  }
}

async function refreshGraphsList() {
  const refreshed = await graphOverview().catch(() => undefined)
  if (refreshed && overview.value) {
    overview.value = {
      ...overview.value,
      graphs: refreshed.graphs,
      objectSets: refreshed.objectSets
    }
  }
}

// Incremental Canvas Operations (Add / Search Around / Prune / Histogram Filter)
async function resolveObjectSetMemberIds(
  asset: ObjectSetAsset,
  signal: AbortSignal
): Promise<{ ids: Set<string>; total: number }> {
  const fixed = asset.definition?.ids
  if (Array.isArray(fixed) && fixed.length) return { ids: new Set(fixed), total: fixed.length }
  const pageSize = 100
  const memberLimit = 300
  const ids = new Set<string>()
  let total = 0
  for (let offset = 0; offset < memberLimit; offset += pageSize) {
    const page = await setsRequest<{ total?: number; entities?: { primaryKey: string }[] }>(
      { action: 'execute', asset: { id: asset.id, revision: asset.revision }, limit: pageSize, offset },
      '',
      signal
    )
    if (typeof page.total === 'number') total = page.total
    const entities = page.entities ?? []
    for (const member of entities) {
      if (member.primaryKey) ids.add(member.primaryKey)
    }
    if (entities.length < pageSize || offset + pageSize >= total) break
  }
  return { ids, total }
}

async function appendObjectSetToCanvas(asset: ObjectSetAsset, expandAll = false) {
  const seq = ++querySeq
  queryAbort?.abort()
  queryAbort = new AbortController()
  const abort = queryAbort
  runningQuery.value = true
  try {
    const resolved = expandAll ? null : await resolveObjectSetMemberIds(asset, abort.signal)
    const resp = await graphQuery(
      {
        mode: 'expand',
        objectSet: { id: asset.id, revision: asset.revision },
        maxHops: 1,
        direction: 'both'
      },
      abort.signal
    )
    if (seq !== querySeq) return
    let incoming = resp.graph
    if (resolved) {
      const memberIds = new Set(resp.graph.nodes.filter(node => resolved.ids.has(node.id)).map(node => node.id))
      incoming = {
        nodes: resp.graph.nodes.filter(node => memberIds.has(node.id)),
        edges: resp.graph.edges.filter(edge => memberIds.has(edge.from) && memberIds.has(edge.to)),
        truncated: resp.graph.truncated
      }
    }
    mergeIntoCanvas(incoming)
    activeMode.value = 'expand'
    stageView.value = 'canvas'
    resetCanvasViewport()
    if (expandAll) {
      if (!selectedNode.value && canvasGraph.value.nodes.length) selectNode(canvasGraph.value.nodes[0]!.id)
      if (!canvasGraph.value.truncated) statusNotice.value = `已加入「${asset.name}」及其直接关联`
    } else {
      const memberIds = incoming.nodes.map(node => node.id)
      if (memberIds.length) applyNodeSelection(memberIds)
      const total = resolved ? resolved.total : memberIds.length
      if (total > 300) {
        statusNotice.value = `对象集共有 ${total} 个成员，已载入前 ${memberIds.length} 个`
      } else if (!incoming.truncated) {
        statusNotice.value = `已加入「${asset.name}」的 ${memberIds.length} 个成员`
      }
    }
  } catch (err) {
    if (abort.signal.aborted || seq !== querySeq) return
    reportError('并入对象集失败', err)
  } finally {
    if (seq === querySeq) runningQuery.value = false
  }
}

async function incrementalExpandSelectedNode(seedIds: string[] = aroundMenuSeedIds.value) {
  const seeds = seedIds.filter(Boolean)
  if (!seeds.length) return
  const seq = ++querySeq
  queryAbort?.abort()
  queryAbort = new AbortController()
  runningQuery.value = true
  try {
    const resp = await graphQuery(
      {
        mode: 'expand',
        seedIds: seeds,
        maxHops: 1,
        direction: 'both'
      },
      queryAbort.signal
    )
    if (seq !== querySeq) return
    mergeIntoCanvas(resp.graph)
    activeMode.value = 'expand'
    if (seeds.length === 1 && selectedNodeId.value === seeds[0]) {
      void probeSelectedNodeNeighbors(seeds[0]!)
    }
  } catch (err) {
    if (queryAbort.signal.aborted || seq !== querySeq) return
    reportError('增量展开失败', err)
  } finally {
    if (seq === querySeq) runningQuery.value = false
  }
}

function mergeRelationGroup(relType: string, seedIds: string[] = aroundMenuSeedIds.value) {
  const seeds = seedIds.filter(Boolean)
  const graph = seeds.length > 1 ? multiProbedNeighborGraph.value : probedNeighborGraph.value
  if (!graph || !seeds.length) return
  const seedSet = new Set(seeds)
  const targetEdges = graph.edges.filter(
    e => e.relationType === relType && (seedSet.has(e.from) || seedSet.has(e.to))
  )
  const peerIds = new Set<string>()
  targetEdges.forEach(e => {
    peerIds.add(e.from)
    peerIds.add(e.to)
  })
  const targetNodes = graph.nodes.filter(n => peerIds.has(n.id))
  mergeIntoCanvas({ nodes: targetNodes, edges: targetEdges, truncated: false })
  activeMode.value = 'expand'
}

function removeSelectedNodeFromSubgraph() {
  if (!selectedNodeId.value || canvasGraph.value.nodes.length <= 1) return
  recordUndoPoint()
  const target = selectedNodeId.value
  const remainingNodes = canvasGraph.value.nodes.filter(n => n.id !== target)
  const remainingEdges = canvasGraph.value.edges.filter(e => e.from !== target && e.to !== target)
  canvasGraph.value = {
    nodes: remainingNodes,
    edges: remainingEdges,
    truncated: canvasGraph.value.truncated
  }
  restoreSelection()
}

function removeSelectionFromSubgraph() {
  const removeSet = new Set(selectionIds.value)
  if (!removeSet.size || canvasGraph.value.nodes.length <= 1) return
  const remainingNodes = canvasGraph.value.nodes.filter(n => !removeSet.has(n.id))
  if (!remainingNodes.length) return
  recordUndoPoint()
  const remainingEdges = canvasGraph.value.edges.filter(
    e => !removeSet.has(e.from) && !removeSet.has(e.to)
  )
  canvasGraph.value = {
    nodes: remainingNodes,
    edges: remainingEdges,
    truncated: canvasGraph.value.truncated
  }
  restoreSelection()
}

function saveSelectionAsObjectSet() {
  const nodes = selectionIds.value
    .map(id => resolveNode(id))
    .filter((n): n is GraphNode => Boolean(n))
  if (!nodes.length) return
  openExportBar('subgraph', nodes)
}

function cycleMergeGraph(): GraphData | undefined {
  const graph = modeResponses.cycles?.graph
  if (!graph) return undefined
  if (cycleScope.value !== 'anchor' || !cycleAnchorId.value) return graph
  const nodeIds = new Set<string>()
  const edgeIds = new Set<string>()
  for (const c of visibleCycleResults.value) {
    c.nodeIds.forEach(id => nodeIds.add(id))
    c.edgeIds?.forEach(id => edgeIds.add(id))
  }
  const nodes = graph.nodes.filter(n => nodeIds.has(n.id))
  const edges = edgeIds.size
    ? graph.edges.filter(e => edgeIds.has(e.id))
    : graph.edges.filter(e => nodeIds.has(e.from) && nodeIds.has(e.to))
  return { nodes, edges, truncated: graph.truncated }
}

function mergeableGraphForMode(mode: VerifyMode): GraphData | undefined {
  if (mode === 'cycles') return cycleMergeGraph()
  const graph = modeResponses[mode]?.graph
  if (mode !== 'paths' || !shortestOnly.value || !graph) return graph
  const nodes = new Set(pathResults.value.flatMap(p => p.nodeIds))
  const edges = new Set(pathResults.value.flatMap(p => p.edgeIds))
  return { nodes: graph.nodes.filter(n => nodes.has(n.id)), edges: graph.edges.filter(e => edges.has(e.id)), truncated: graph.truncated }
}

function mergeVerifyResultIntoCanvas(mode: VerifyMode) {
  const graph = mergeableGraphForMode(mode)
  if (!graph) return
  const { addedNodes, addedEdges } = mergeIntoCanvas(graph)
  statusNotice.value = `已并入底稿：新增 ${addedNodes} 个对象、${addedEdges} 条关系（保存后生效）`
}

function mergeCurrentVerifyResultIntoCanvas() {
  if (currentVerifyMode.value) mergeVerifyResultIntoCanvas(currentVerifyMode.value)
}

function mergeAllUnmergedVerifyResults() {
  for (const mode of new Set(verifyButtons.value.map(b => b.mode))) {
    const counts = unmergedCountsForGraph(mergeableGraphForMode(mode))
    if (counts.nodes === 0 && counts.edges === 0) continue
    const graph = mergeableGraphForMode(mode)
    if (graph) mergeIntoCanvas(graph)
  }
}

function toggleHistogramBucket(id: string) {
  if (selectedHistogramBuckets.value.includes(id)) {
    selectedHistogramBuckets.value = selectedHistogramBuckets.value.filter(x => x !== id)
  } else {
    selectedHistogramBuckets.value = [...selectedHistogramBuckets.value, id]
  }
}

function applyHistogramFilter(mode: 'keep' | 'remove') {
  const matched = histogramMatchedNodeIds.value
  if (!matched.size) return
  const nextNodes = canvasGraph.value.nodes.filter(n =>
    mode === 'keep' ? matched.has(n.id) : !matched.has(n.id)
  )
  if (!nextNodes.length) {
    reportError('过滤已拦截', new Error('过滤后子图将无剩余节点，请调整直方图勾选项'))
    return
  }
  recordUndoPoint()
  const keepSet = new Set(nextNodes.map(n => n.id))
  const nextEdges = canvasGraph.value.edges.filter(e => keepSet.has(e.from) && keepSet.has(e.to))
  canvasGraph.value = {
    nodes: nextNodes,
    edges: nextEdges,
    truncated: canvasGraph.value.truncated
  }
  selectedHistogramBuckets.value = []
  activeMode.value = 'expand'
  if (!keepSet.has(selectedNodeId.value)) {
    selectNode(nextNodes[0]!.id)
  }
}

function syncShockPropertyForEntity() {
  const props = shockEntityNumericProps.value
  if (!props.length) return
  if (!props.some(p => p.key === shockPropertyKey.value)) {
    shockPropertyKey.value = props[0]!.key
  }
}

function normalizeScenarioFingerprint(sc: Omit<GraphSavedScenario, 'id' | 'name'>): string {
  const kind = sc.shockKind === 'collateral' ? 'property' : sc.shockKind
  const act = sc.actionSimulation
    ? {
        actionId: sc.actionSimulation.actionId,
        targetId: sc.actionSimulation.targetId,
        parameters: sc.actionSimulation.parameters
          ? Object.fromEntries(
              Object.entries(sc.actionSimulation.parameters).sort(([a], [b]) => a.localeCompare(b))
            )
          : undefined
      }
    : undefined
  return JSON.stringify({
    shockKind: kind,
    entityId: kind === 'contagion' && sc.objectSet ? undefined : sc.entityId || undefined,
    objectSet: kind === 'contagion' && sc.objectSet ? { id: sc.objectSet.id, revision: sc.objectSet.revision } : undefined,
    property: kind === 'property' ? sc.property || defaultShockProperty() || undefined : undefined,
    deltaPctBps: kind === 'property' ? sc.deltaPctBps ?? 0 : undefined,
    actionSimulation: act,
    maxHops: sc.maxHops || 3
  })
}

function buildScenarioFromExecuted(existingId?: string, preserveName?: string): GraphSavedScenario | null {
  if (!simulationReport.value) return null
  const snap = lastExecutedSimSnapshot.value
  const isProp = snap ? snap.shockKind === 'property' : shockKind.value === 'collateral'
  const setRef = !isProp
    ? snap?.objectSet ??
      (shockSetAsset.value && !queryWithinSubgraph.value
        ? { id: shockSetAsset.value.id, revision: shockSetAsset.value.revision }
        : undefined)
    : undefined
  const entityId = isProp
    ? snap?.entityId || shockEntityId.value
    : setRef
      ? undefined
      : snap?.entityId || shockContagionEntityId.value
  if (isProp && !entityId) return null
  if (!isProp && !entityId && !setRef) return null

  const propKey = snap?.property || shockPropertyKey.value || defaultShockProperty()
  const deltaBps = snap?.deltaPctBps ?? Math.round(shockDeltaPct.value * 100)
  const pct = Math.round(deltaBps / 100)
  const hops = snap?.maxHops ?? shockMaxHops.value
  const actSpec = snap?.actionSimulation ?? simulatedActionSpec.value ?? undefined
  const actClone: GraphActionSimulationInput | undefined = actSpec
    ? {
        actionId: actSpec.actionId,
        targetId: actSpec.targetId,
        parameters: actSpec.parameters ? { ...actSpec.parameters } : undefined
      }
    : undefined

  let generatedName = preserveName?.trim() || ''
  if (!generatedName) {
    const basePart = isProp
      ? `${nodeLabelById(entityId!)}${entityPropertyLabel(nodeTypeById(entityId!), propKey)} ${pct}%`
      : setRef
        ? `${availableSets.value.find(a => a.id === setRef.id)?.name || setRef.id}批量违约传染`
        : `${nodeLabelById(entityId!)}违约传染`
    const actMeta = actClone
      ? overview.value?.skeleton?.actions?.find(a => a.id === actClone.actionId)?.label || '叠加缓释行动'
      : ''
    generatedName = actMeta ? `${basePart} + ${actMeta}` : basePart
  }

  return {
    id: existingId || `SCEN_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
    name: generatedName.slice(0, 60),
    shockKind: isProp ? 'property' : 'contagion',
    entityId,
    objectSet: setRef,
    property: isProp ? propKey : undefined,
    deltaPctBps: isProp ? deltaBps : undefined,
    actionSimulation: actClone,
    maxHops: hops
  }
}

const activeScenarioNeedsUpdate = computed<boolean>(() => {
  if (!activeSavedScenarioId.value || !simulationReport.value) return false
  const existing = canvasScenarios.value.find(s => s.id === activeSavedScenarioId.value)
  if (!existing) return false
  const current = buildScenarioFromExecuted(existing.id)
  if (!current) return false
  return normalizeScenarioFingerprint(existing) !== normalizeScenarioFingerprint(current)
})

// Saved Subgraph Scenarios
function runSavedScenario(sc: GraphSavedScenario) {
  if (!simulatePreset.value) return flashVerifyHint('当前模型没有已发布的情景推演模板')
  activeSavedScenarioId.value = sc.id
  activeMode.value = 'simulate'
  resultsCollapsed.value = false
  inspectorFactsCollapsedInSandbox.value = true
  selectLeftTab('scenario')
  shockMaxHops.value = simulatePreset.value?.lockedParameters?.includes('max_hops')
    ? defaultHops(simulatePreset.value) : sc.maxHops || 3
  if (sc.shockKind === 'collateral' || sc.shockKind === 'property') {
    shockKind.value = 'collateral'
    shockEntityId.value = sc.entityId || ''
    shockPropertyKey.value = sc.property || defaultShockProperty()
    shockDeltaPct.value = Math.round((sc.deltaPctBps ?? -2500) / 100)
  } else {
    shockKind.value = 'contagion'
    if (sc.objectSet?.id) {
      shockSetKey.value = `${sc.objectSet.id}@${sc.objectSet.revision}`
      shockContagionEntityId.value = ''
    } else {
      shockSetKey.value = ''
      shockContagionEntityId.value = sc.entityId || ''
    }
  }
  const restoredAction: GraphActionSimulationInput | null = sc.actionSimulation
    ? {
        actionId: sc.actionSimulation.actionId,
        targetId: sc.actionSimulation.targetId,
        parameters: sc.actionSimulation.parameters ? { ...sc.actionSimulation.parameters } : undefined
      }
    : null
  executeSimulate(restoredAction)
}

function stageNewScenarioInDraft(): GraphSavedScenario | null {
  const built = buildScenarioFromExecuted()
  if (!built) return null
  const dup = canvasScenarios.value.find(
    s => normalizeScenarioFingerprint(s) === normalizeScenarioFingerprint(built)
  )
  if (dup) {
    activeSavedScenarioId.value = dup.id
    statusNotice.value = `情景「${dup.name}」已在底稿情景列表中`
    return dup
  }
  recordUndoPoint()
  canvasScenarios.value = [...canvasScenarios.value, built]
  activeSavedScenarioId.value = built.id
  statusNotice.value = `已加入情景「${built.name}」，点击「一次保存全部情景」或顶部「保存版本」即可一并落库`
  return built
}

function updateActiveScenarioInDraft(): GraphSavedScenario | null {
  if (!activeSavedScenarioId.value) return stageNewScenarioInDraft()
  const idx = canvasScenarios.value.findIndex(s => s.id === activeSavedScenarioId.value)
  if (idx < 0) return stageNewScenarioInDraft()
  const built = buildScenarioFromExecuted(activeSavedScenarioId.value)
  if (!built) return null
  recordUndoPoint()
  const next = canvasScenarios.value.slice()
  next[idx] = built
  canvasScenarios.value = next
  statusNotice.value = `已更新情景「${built.name}」配置`
  return built
}

async function saveScenarioAndPersistDraft() {
  if (simulationReport.value) {
    if (activeSavedScenarioId.value && activeScenarioNeedsUpdate.value) {
      updateActiveScenarioInDraft()
    } else {
      const candidate = buildScenarioFromExecuted()
      if (candidate) {
        const match = canvasScenarios.value.find(
          s => normalizeScenarioFingerprint(s) === normalizeScenarioFingerprint(candidate)
        )
        if (match) {
          activeSavedScenarioId.value = match.id
        } else {
          recordUndoPoint()
          canvasScenarios.value = [...canvasScenarios.value, candidate]
          activeSavedScenarioId.value = candidate.id
        }
      }
    }
  }
  if (currentInstance.value?.mine && !isViewingHistoricalRevision.value) {
    if (!isCanvasDirty.value) {
      statusNotice.value = `底稿与全部 ${canvasScenarios.value.length} 个情景已是最新保存状态`
      return
    }
    await performQuickSaveCurrentVersion()
    return
  }
  openGraphSaveModal('branch')
}

function removeSavedScenario(id: string) {
  recordUndoPoint()
  canvasScenarios.value = canvasScenarios.value.filter(s => s.id !== id)
  if (activeSavedScenarioId.value === id) {
    activeSavedScenarioId.value = ''
  }
}

// Neighbor Probe (GET-only on initial page entry! Only probes from initialGraph on mount, and probes 1-hop on explicit user node click)
function deriveLocalNeighborGraph(nodeId: string, full = overview.value?.initialGraph): GraphData | null {
  if (!full) return null
  const edges = full.edges.filter(e => e.from === nodeId || e.to === nodeId)
  const peerIds = new Set<string>([nodeId])
  edges.forEach(e => {
    peerIds.add(e.from)
    peerIds.add(e.to)
  })
  const nodes = full.nodes.filter(n => peerIds.has(n.id))
  return { nodes, edges, truncated: full.truncated }
}

async function probeSelectedNodeNeighbors(nodeId: string, allowPost = true) {
  neighborFailed.value = false
  probedNeighborGraph.value = deriveLocalNeighborGraph(nodeId)
  const seq = ++probeSeq
  probeAbort?.abort()
  loadingNeighbors.value = false
  if (!nodeId || !allowPost || !overview.value?.initialGraph?.truncated) return
  probeAbort = new AbortController()
  loadingNeighbors.value = true
  try {
    const resp = await graphQuery(
      { mode: 'expand', seedIds: [nodeId], maxHops: 1, direction: 'both' },
      probeAbort.signal
    )
    if (seq !== probeSeq) return
    probedNeighborGraph.value = resp.graph
  } catch {
    if (seq === probeSeq) neighborFailed.value = true
  } finally {
    if (seq === probeSeq) loadingNeighbors.value = false
  }
}

function resetMultiNeighborProbe() {
  multiProbeSeq++
  multiProbeAbort?.abort()
  multiProbeAbort = null
  multiProbeKey.value = ''
  multiProbedNeighborGraph.value = null
  multiNeighborFailed.value = false
  loadingMultiNeighbors.value = false
}

function ensureMultiNeighborProbe(seedIds: string[]) {
  if (seedIds.length < 2 || seedIds.length > 50) return
  const key = seedIds.join('|')
  if (multiProbeKey.value === key && (multiProbedNeighborGraph.value || loadingMultiNeighbors.value)) {
    return
  }
  void probeMultiSelectedNeighbors(seedIds)
}

async function probeMultiSelectedNeighbors(seedIds: string[]) {
  const key = seedIds.join('|')
  multiProbeKey.value = key
  multiNeighborFailed.value = false
  multiProbedNeighborGraph.value = null
  const seq = ++multiProbeSeq
  multiProbeAbort?.abort()
  multiProbeAbort = new AbortController()
  loadingMultiNeighbors.value = true
  try {
    const resp = await graphQuery(
      { mode: 'expand', seedIds: seedIds.slice(), maxHops: 1, direction: 'both' },
      multiProbeAbort.signal
    )
    if (seq !== multiProbeSeq) return
    multiProbedNeighborGraph.value = resp.graph
  } catch {
    if (seq === multiProbeSeq) {
      multiNeighborFailed.value = true
      multiProbedNeighborGraph.value = null
    }
  } finally {
    if (seq === multiProbeSeq) loadingMultiNeighbors.value = false
  }
}

// Formatting & Geometry Helpers
function clipBoxBorder(
  cx: number,
  cy: number,
  tx: number,
  ty: number,
  halfW: number,
  halfH: number
): { x: number; y: number } {
  const dx = tx - cx
  const dy = ty - cy
  if (dx === 0 && dy === 0) return { x: cx, y: cy }
  const scaleX = dx !== 0 ? halfW / Math.abs(dx) : Number.POSITIVE_INFINITY
  const scaleY = dy !== 0 ? halfH / Math.abs(dy) : Number.POSITIVE_INFINITY
  const s = Math.min(scaleX, scaleY)
  return {
    x: Math.round(cx + dx * s),
    y: Math.round(cy + dy * s)
  }
}

function estimateTextWidth(text: string): number {
  let w = 0
  for (const ch of text) {
    w += ch.charCodeAt(0) > 255 ? 11.2 : 6.5
  }
  return Math.ceil(w)
}

function truncateText(text: string, maxChars: number): string {
  if (!text) return ''
  return text.length > maxChars ? text.slice(0, maxChars) + '…' : text
}

function entityColor(entityType: string): string {
  return entityPalette[entityType] || '#2563eb'
}

function entityTintBg(entityType: string): string {
  return entityTintPalette[entityType] || '#eff6ff'
}

function entityTypeLabel(entityType: string): string {
  const hit = overview.value?.entityTypes?.find(t => t.key === entityType)
  if (hit?.label) return hit.label
  return entityType
}

function shortTypeLabel(entityType: string): string {
  const shortMap: Record<string, string> = {
    Organization: '企业',
    NaturalPerson: '自然人',
    CreditFacility: '授信',
    CollateralAsset: '押品',
    BusinessContract: '合同'
  }
  if (shortMap[entityType]) return shortMap[entityType]
  const hit = overview.value?.entityTypes?.find(t => t.key === entityType)
  if (hit?.label) return hit.label.length > 5 ? hit.label.slice(0, 5) : hit.label
  return entityType
}

function relationLabel(relKey?: string): string {
  if (!relKey) return '关联'
  const hit = relationCatalog.value.find(r => r.key === relKey)
  return hit?.label || relKey
}

function conciseEdgeLabel(e: GraphEdge): string {
  const base = e.label || relationLabel(e.relationType)
  const bps =
    numProp(e.properties, 'share_bps') ??
    numProp(e.properties, 'equity_bps') ??
    numProp(e.properties, 'beneficial_bps')
  if (bps && bps > 0) {
    return `${base} ${formatBps(bps)}`
  }
  const fen =
    numProp(e.properties, 'guarantee_amount_fen') ??
    numProp(e.properties, 'amount_fen') ??
    numProp(e.properties, 'pledged_value_fen')
  if (fen && fen > 0) {
    const wan = Math.round(fen / 1_000_000)
    return `${base} ${wan.toLocaleString('zh-CN')}万`
  }
  return base
}

function cleanBusinessText(text?: string): string {
  if (!text) return ''
  return text
    .replace(/\s*[（(]\s*-?\d+\s*bps\s*[)）]/gi, '')
    .replace(/\bfx\s+/gi, '')
    .replace(/\s*[（(]分[)）]/g, '')
    .replace(/\s*[（(]bps[)）]/gi, '')
    .trim()
}

function cleanBusinessLabel(raw: string): string {
  return cleanBusinessText(raw)
    .replace(/_fen$/i, '金额')
    .replace(/_bps$/i, '比例')
}

function severityLabel(severity?: string): string {
  if (severity === 'HIGH_REDLINE') return '红线拦截'
  if (severity === 'BLOCK_APPROVAL') return '阻断审批'
  return '风险预警'
}

function formatCompactWan(fen: number): string {
  const wan = Math.round(fen / 1_000_000)
  return `${wan.toLocaleString('zh-CN')}万`
}

function conciseNodeFactMetric(n: GraphNode): string {
  const p = n.properties
  if (!p) return ''
  if (n.entityType === 'CreditFacility') {
    const exp =
      numProp(p, 'exposure_amount_fen') ??
      numProp(p, 'outstanding_fen') ??
      numProp(p, 'principal_fen') ??
      numProp(p, 'approved_amount_fen')
    if (exp !== undefined && exp > 0) return `敞口 ${formatCompactWan(exp)}`
  }
  if (n.entityType === 'CollateralAsset') {
    const app = numProp(p, 'appraised_value_fen')
    if (app !== undefined && app > 0) return `评估 ${formatCompactWan(app)}`
  }
  if (n.entityType === 'Organization') {
    const na = numProp(p, 'net_assets_fen')
    if (na !== undefined && na > 0) return `净资产 ${formatCompactWan(na)}`
    const rev = numProp(p, 'annual_revenue_fen')
    if (rev !== undefined && rev > 0) return `营收 ${formatCompactWan(rev)}`
  }
  if (n.entityType === 'NaturalPerson') {
    const nw = numProp(p, 'net_worth_fen')
    if (nw !== undefined && nw > 0) return `净值 ${formatCompactWan(nw)}`
  }
  if (n.entityType === 'BusinessContract') {
    const amt = numProp(p, 'amount_fen')
    if (amt !== undefined && amt > 0) return `金额 ${formatCompactWan(amt)}`
  }
  return ''
}

function conciseNodeSubtitle(n: GraphNode): string {
  const typeName = shortTypeLabel(n.entityType)
  const metric = conciseNodeFactMetric(n)
  return metric ? `${typeName} · ${metric}` : `${typeName} · ${n.id}`
}

function relationPropertyMeta(relType: string, key: string): SkeletonPropertyMeta | undefined {
  return skeletonRelations.value.find(r => r.key === relType)?.properties.find(p => p.key === key)
}

function summarizeEdgePayload(e: GraphEdge): string {
  const parts: string[] = []
  if (e.properties) {
    for (const [k, v] of Object.entries(e.properties)) {
      if (v === null || v === undefined || v === '') continue
      const meta = relationPropertyMeta(e.relationType, k)
      const label = meta?.label || propLabels[k] || k
      parts.push(`${label} ${formatGraphValue(k, v, meta?.type)}`)
    }
  }
  return parts.length ? parts.join(' · ') : '已核准关联契约'
}

function numProp(props: Record<string, unknown> | undefined, key: string): number | undefined {
  if (!props) return undefined
  const v = props[key]
  if (typeof v === 'number' && Number.isFinite(v)) return v
  if (typeof v === 'string' && v.trim() !== '' && Number.isFinite(Number(v))) return Number(v)
  return undefined
}

function nodeLabelById(id: string): string {
  return (
    displayGraph.value.nodes.find(n => n.id === id)?.label ||
    selectableNodes.value.find(n => n.id === id)?.label ||
    id
  )
}

function nodeTypeById(id: string): string {
  return (
    displayGraph.value.nodes.find(n => n.id === id)?.entityType ||
    selectableNodes.value.find(n => n.id === id)?.entityType ||
    'Organization'
  )
}

function chainArrow(from: string, edgeId?: string, relation?: string) {
  const edge = displayGraph.value.edges.find(e => e.id === edgeId)
  const label = relationLabel(relation || edge?.relationType)
  if (!edge) return `—[${label}]—`
  return edge.from === from ? `—[${label}]→` : `←[${label}]—`
}

function edgeStroke(tone: PositionedEdge['tone']): string {
  if (tone === 'path') return '#2563eb'
  if (tone === 'cycle') return '#ba1a1a'
  if (tone === 'danger') return '#d97706'
  return '#64748b'
}

function edgePillBorder(tone: PositionedEdge['tone']): string {
  if (tone === 'path') return '#93c5fd'
  if (tone === 'cycle') return '#fca5a5'
  if (tone === 'danger') return '#fcd34d'
  return '#cbd5e1'
}

function edgePillText(tone: PositionedEdge['tone']): string {
  if (tone === 'path') return '#1d4ed8'
  if (tone === 'cycle') return '#ba1a1a'
  if (tone === 'danger') return '#b45309'
  return '#334155'
}

function nodeBorderColor(node: PositionedNode): string {
  if (selectedNodeId.value === node.id) return '#2563eb'
  if (node.statusTone === 'danger') return '#ba1a1a'
  if (node.statusTone === 'shock') return '#f87171'
  if (node.statusTone === 'cycle') return '#d97706'
  if (node.statusTone === 'controller' || node.statusTone === 'path') return '#2563eb'
  return '#cbd5e1'
}

function statusBadgeBg(tone?: PositionedNode['statusTone']): string {
  if (tone === 'danger') return '#ba1a1a'
  if (tone === 'shock') return '#ffdad6'
  if (tone === 'controller') return '#2563eb'
  if (tone === 'cycle') return '#fef3c7'
  return '#dbe1ff'
}

function statusBadgeStroke(tone?: PositionedNode['statusTone']): string {
  if (tone === 'danger') return '#ba1a1a'
  if (tone === 'shock') return '#fca5a5'
  if (tone === 'controller') return '#2563eb'
  if (tone === 'cycle') return '#fcd34d'
  return '#93c5fd'
}

function statusBadgeText(tone?: PositionedNode['statusTone']): string {
  if (tone === 'danger' || tone === 'controller') return '#ffffff'
  if (tone === 'shock') return '#93000a'
  if (tone === 'cycle') return '#92400e'
  return '#003ea8'
}

function closedCycleUniqueNodes(ids: string[]): string[] {
  if (ids.length > 1 && ids[0] === ids[ids.length - 1]) {
    return ids.slice(0, -1)
  }
  return ids
}

function closedCycleDisplayNodes(ids: string[]): string[] {
  if (!ids.length) return []
  return ids[0] === ids[ids.length - 1] ? ids : [...ids, ids[0]!]
}

function formatPenetrationFormula(p: GraphPenetrationPath): string {
  if (p.stepWeightsBps?.length) {
    const chain = p.stepWeightsBps.map(b => formatBps(b)).join(' × ')
    return `${chain} = ${formatBps(p.effectiveBps)}`
  }
  return formatBps(p.effectiveBps)
}

function entityPropertyMeta(entityType: string, key: string): SkeletonPropertyMeta | undefined {
  return skeletonEntityTypes.value.find(e => e.key === entityType)?.properties.find(p => p.key === key)
}

function entityPropertyLabel(entityType: string, key: string): string {
  return entityPropertyMeta(entityType, key)?.label || propLabels[key] || key
}

function formatEntityPropertyValue(entityType: string, key: string, val: unknown): string {
  const meta = entityPropertyMeta(entityType, key)
  return formatGraphValue(key, val, meta?.type)
}

function ruleStateLabel(state: string, severity?: string): string {
  switch (state) {
    case 'violation':
      if (severity === 'HIGH_REDLINE') return '红线拦截'
      if (severity === 'BLOCK_APPROVAL') return '阻断审批'
      return '规则阻断'
    case 'pass':
      return '核验通过'
    case 'missing_evidence':
      return '缺证停算'
    case 'inactive_draft':
      return '待激活草稿'
    default:
      return state
  }
}

function ruleStateBadgeClass(state: string): string {
  switch (state) {
    case 'violation':
      return 'danger'
    case 'pass':
      return 'safe'
    case 'missing_evidence':
      return 'warn'
    default:
      return 'muted'
  }
}

function sceneLinkForEntity(entityType: string, recordId: string) {
  return sceneEntry(route.query, scenes.value, entityType, recordId)?.to
}

function sortedNodeProperties(node: GraphNode): [string, unknown][] {
  return Object.entries(node.properties || {})
    .filter(([k, v]) => k !== 'provenance' && k !== 'evidence' && v !== null && v !== undefined && v !== '' && typeof v !== 'object')
    .sort(([a], [b]) => a.localeCompare(b))
}

function adjustZoom(delta: number) {
  zoom.value = Math.min(2.0, Math.max(0.55, Math.round((zoom.value + delta) * 100) / 100))
}

function resetCanvasViewport() {
  zoom.value = 1
  panX.value = 0
  panY.value = 0
}

function resetCanvasAndLayout() {
  resetCanvasViewport()
  if (Object.keys(canvasPositions.value).length > 0) {
    recordUndoPoint()
    canvasPositions.value = {}
  }
}

function svgScreenScale(): number {
  const ctm = svgRef.value?.getScreenCTM()
  return ctm && ctm.a > 0 ? ctm.a : zoom.value
}

function onCanvasWheel(e: WheelEvent) {
  adjustZoom(e.deltaY < 0 ? 0.12 : -0.12)
}

function onCanvasPointerDown(e: PointerEvent) {
  if (e.button !== 0 || !displayGraph.value.nodes.length) return
  const el = e.currentTarget as HTMLElement
  el.setPointerCapture?.(e.pointerId)
  isPanningCanvas.value = true
  canvasDragState = {
    kind: 'pan',
    pointerId: e.pointerId,
    startClientX: e.clientX,
    startClientY: e.clientY,
    startPanX: panX.value,
    startPanY: panY.value
  }
}

function onNodePointerDown(e: PointerEvent, node: PositionedNode) {
  if (e.button !== 0) return
  canvasDragState = {
    kind: 'node',
    pointerId: e.pointerId,
    nodeId: node.id,
    startClientX: e.clientX,
    startClientY: e.clientY,
    origX: node.x,
    origY: node.y,
    moved: false
  }
}

function onCanvasPointerMove(e: PointerEvent) {
  if (!canvasDragState || canvasDragState.pointerId !== e.pointerId) return
  const dxScreen = e.clientX - canvasDragState.startClientX
  const dyScreen = e.clientY - canvasDragState.startClientY
  const scale = svgScreenScale()

  if (canvasDragState.kind === 'pan') {
    panX.value = Math.round(canvasDragState.startPanX + dxScreen / scale)
    panY.value = Math.round(canvasDragState.startPanY + dyScreen / scale)
    return
  }

  const isBaseCanvasNode = canvasNodeIdSet.value.has(canvasDragState.nodeId)
  if (!canvasDragState.moved && Math.hypot(dxScreen, dyScreen) > 4) {
    canvasDragState.moved = true
    draggingNodeId.value = canvasDragState.nodeId
    const host = e.currentTarget as HTMLElement
    host.setPointerCapture?.(e.pointerId)
    if (isBaseCanvasNode) {
      recordUndoPoint()
    }
  }
  if (canvasDragState.moved) {
    const nextPt = {
      x: Math.round(canvasDragState.origX + dxScreen / scale),
      y: Math.round(canvasDragState.origY + dyScreen / scale)
    }
    if (isBaseCanvasNode) {
      canvasPositions.value = {
        ...canvasPositions.value,
        [canvasDragState.nodeId]: nextPt
      }
    } else {
      previewPositions.value = {
        ...previewPositions.value,
        [canvasDragState.nodeId]: nextPt
      }
    }
  }
}

function onCanvasPointerUp(e: PointerEvent) {
  if (!canvasDragState || canvasDragState.pointerId !== e.pointerId) return
  const el = e.currentTarget as HTMLElement
  el.releasePointerCapture?.(e.pointerId)
  const movedDist = Math.hypot(
    e.clientX - canvasDragState.startClientX,
    e.clientY - canvasDragState.startClientY
  )
  if (canvasDragState.kind === 'node' && canvasDragState.moved) {
    suppressNextNodeClick = true
    setTimeout(() => {
      suppressNextNodeClick = false
    }, 0)
  } else if (
    canvasDragState.kind === 'pan' &&
    movedDist < 4 &&
    !picking.value &&
    !(e.target as Element | null)?.closest?.('.gr-node-card')
  ) {
    clearNodeSelection()
  }
  isPanningCanvas.value = false
  draggingNodeId.value = null
  canvasDragState = null
}

function onNodeClick(id: string, event?: MouseEvent) {
  if (suppressNextNodeClick) {
    suppressNextNodeClick = false
    return
  }
  if (picking.value) {
    handlePickNode(id)
    return
  }
  if (event && (event.shiftKey || event.metaKey)) {
    toggleNodeSelection(id)
    return
  }
  selectNode(id)
}

function onNodeKeyActivate(id: string, event?: KeyboardEvent) {
  if (picking.value) {
    handlePickNode(id)
    return
  }
  if (event && event.shiftKey) {
    toggleNodeSelection(id)
    return
  }
  selectNode(id)
}

function onSplitterPointerDown(e: PointerEvent) {
  if (e.button !== 0) return
  const handle = e.currentTarget as HTMLElement
  handle.setPointerCapture?.(e.pointerId)
  const startY = e.clientY
  const startH = resultsCollapsed.value ? DEFAULT_RESULTS_HEIGHT : resultsPanelHeight.value
  resultsCollapsed.value = false
  isResizingSplit.value = true

  const onMove = (ev: PointerEvent) => {
    const delta = startY - ev.clientY
    const maxH = Math.max(260, Math.round(window.innerHeight * 0.62))
    resultsPanelHeight.value = Math.min(maxH, Math.max(116, Math.round(startH + delta)))
  }
  const onUp = (ev: PointerEvent) => {
    handle.releasePointerCapture?.(ev.pointerId)
    isResizingSplit.value = false
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onUp)
  }
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
  window.addEventListener('pointercancel', onUp)
}

function resetSplitterHeight() {
  resultsCollapsed.value = false
  resultsPanelHeight.value = DEFAULT_RESULTS_HEIGHT
}

function applyNodeSelection(nextIds: string[], allowPost = true) {
  const prevPrimary = selectedNodeId.value
  selectionIds.value = nextIds
  aroundMenuMulti.value = false
  resetMultiNeighborProbe()
  const primary = nextIds.at(-1) ?? ''
  if (primary !== prevPrimary) {
    aroundMenu.value?.hidePopover()
    inspectorRuleExpanded.value = false
    inspectorNoteEditing.value = false
    inspectorFactsCollapsedInSandbox.value = true
  }
  bulkBarDismissed.value = false
  syncAnnotationDraft()
  if (primary) void probeSelectedNodeNeighbors(primary, allowPost)
}

function selectNode(id: string) {
  if (!id) {
    clearNodeSelection()
    return
  }
  applyNodeSelection([id])
}

function toggleNodeSelection(id: string) {
  if (!id) return
  const current = selectionIds.value
  const next = current.includes(id)
    ? current.filter(x => x !== id)
    : [...current, id]
  if (!next.length) {
    clearNodeSelection()
    return
  }
  applyNodeSelection(next)
}

function dismissBulkBar() {
  bulkBarDismissed.value = true
}

function swapPathEndpoints() {
  const tmp = pathSourceId.value
  pathSourceId.value = pathTargetId.value
  pathTargetId.value = tmp
}

function applyScenario(id: string) {
  const preset = simulatePreset.value
  const scenario = preset?.scenarios?.find(item => item.id === id)
  if (!preset || !scenario) return
  activeShockPreset.value = scenario.id
  activeSavedScenarioId.value = ''
  simulatedActionSpec.value = null
  const hops = preset.maxHops || 3
  if (scenario.shock?.property) {
    const asset = mitigantNodes.value[0] || numericShockCandidateNodes.value[0]
    if (asset) {
      shockKind.value = 'collateral'
      shockEntityId.value = asset.id
      shockPropertyKey.value = scenario.shock.property
      syncShockPropertyForEntity()
      shockDeltaPct.value = (scenario.shock.deltaPctBps ?? 0) / 100
      shockMaxHops.value = hops
      void executeSimulate()
    }
    return
  }
  const source = shockSourceNodes.value[1] || shockSourceNodes.value[0] || activeScopeCandidateNodes.value[0]
  if (source) {
    shockKind.value = 'contagion'
    shockSetKey.value = ''
    shockContagionEntityId.value = source.id
    shockMaxHops.value = hops
    void executeSimulate()
  }
}

function hydrateDefaults(data: GraphOverview) {
  const allRels = (data.relationTypes ?? []).map(r => r.key)
  if (!selectedRelations.value.length) {
    selectedRelations.value = allRels
  }
  if (!pathRelations.value.length) {
    pathRelations.value = allRels.slice()
  }
  const firstCycleVariant = cycleVariants.value[0]
  activeCyclePreset.value = firstCycleVariant?.id ?? ''
  cycleRelations.value = cycleDefaultRelations.value.length ? cycleDefaultRelations.value.slice() : allRels.slice()
  cycleRelationsTouched.value = false
  if (data.skeleton?.interfaces?.[0]) {
    templateRootSpec.value = `iface:${data.skeleton.interfaces[0].name}`
  } else if (data.entityTypes?.[0]) {
    templateRootSpec.value = `type:${data.entityTypes[0].key}`
  }

  const nodes = data.initialGraph?.nodes?.length ? data.initialGraph.nodes : data.seedNodes ?? []
  const orgs = nodes.filter(n => n.entityType === 'Organization')
  const persons = nodes.filter(n => n.entityType === 'NaturalPerson')
  const facilities = nodes.filter(n => n.entityType === 'CreditFacility')
  const collaterals = nodes.filter(n => n.entityType === 'CollateralAsset')

  if (!primarySeedId.value) {
    primarySeedId.value = orgs[0]?.id || nodes[0]?.id || ''
    if (primarySeedId.value) expandSeedIds.value = [primarySeedId.value]
  }
  if (!pathSourceId.value) pathSourceId.value = persons[0]?.id || orgs[1]?.id || nodes[0]?.id || ''
  if (!pathTargetId.value) pathTargetId.value = facilities[0]?.id || orgs[0]?.id || nodes[1]?.id || ''
  if (!penetrateTargetId.value) penetrateTargetId.value = nodes.find(isPenetrateTarget)?.id || ''
  if (!shockEntityId.value) {
    shockEntityId.value = collaterals[0]?.id || ''
    syncShockPropertyForEntity()
  }
  if (!shockContagionEntityId.value) shockContagionEntityId.value = orgs[1]?.id || orgs[0]?.id || nodes[0]?.id || ''
}

const routeFocus = computed(() => {
  const { seed, focus } = route.query
  return (typeof seed === 'string' && seed.trim()) || (typeof focus === 'string' && focus.trim()) || ''
})
function matchesFocus(node: GraphNode) {
  return node.id === routeFocus.value && (!route.query.focusType || node.entityType === route.query.focusType)
}

async function initialCanvas(ov: GraphOverview, signal: AbortSignal): Promise<GraphData> {
  const empty = { nodes: [], edges: [], truncated: false }
  if (!routeFocus.value) return ov.initialGraph
  if (!ov.initialGraph.truncated && ov.initialGraph.nodes.some(matchesFocus)) {
    return deriveLocalNeighborGraph(routeFocus.value, ov.initialGraph) ?? empty
  }
  try {
    const entity = typeof route.query.focusType === 'string' ? route.query.focusType : ''
    const direct = await graphNeighborhood(routeFocus.value, entity, signal)
    return direct.nodes.some(matchesFocus) ? direct : empty
  } catch (error) {
    if (error instanceof GraphReasoningError && error.status === 404) return empty
    throw error
  }
}

function applyRouteQuerySelection() {
  const target = canvasGraph.value.nodes.find(matchesFocus)
  if (routeFocus.value && !target) {
    errorTitle.value = '未找到指定对象'
    errorMsg.value = '当前图谱中没有这个对象，请返回对象探索确认，或手动添加其他对象。'
    clearNodeSelection()
  } else if (target) {
    primarySeedId.value = target.id
    expandSeedIds.value = [target.id]
    pathSourceId.value = target.id
    if (pathTargetId.value === target.id) pathTargetId.value = ''
    if (isPenetrateTarget(target)) penetrateTargetId.value = target.id
    applyNodeSelection([target.id], false)
  }
  if (route.query.setId && !linkedRouteSet.value) {
    errorTitle.value = '对象集不可用'
    errorMsg.value = '找不到指定版本的对象集，请在对象集工作台重新选择。'
  }
  if (linkedRouteSet.value) {
    expandSourceKind.value = 'set'
    selectedSetKey.value = `${linkedRouteSet.value.id}@${linkedRouteSet.value.revision}`
    expandParamOpen.value = true
  }
}

async function loadOverview() {
  const seq = ++overviewSeq
  overviewAbort?.abort()
  overviewAbort = new AbortController()
  querySeq++
  queryAbort?.abort()
  loadingOverview.value = true
  overviewLoadFailed.value = false
  errorMsg.value = ''

  try {
    const [ov, sc] = await Promise.all([
      graphOverview(overviewAbort.signal),
      sceneCatalog(overviewAbort.signal).catch(() => undefined)
    ])
    if (seq !== overviewSeq) return
    // An explicit object or set takes priority over the default workpaper.
    const requestedGraphId = typeof route.query.graphId === 'string' ? route.query.graphId.trim() : ''
    const firstInstance = routeFocus.value || route.query.setId
      ? undefined
      : ov.graphs?.find(g => requestedGraphId ? g.id === requestedGraphId : g.kind !== 'template')

    const hydrated = firstInstance
      ? await graphHydrate(firstInstance.id, undefined, overviewAbort.signal)
      : undefined
    const initial = hydrated ? hydrated.hydrated : await initialCanvas(ov, overviewAbort.signal)
    if (seq !== overviewSeq) return
    overview.value = ov
    scenes.value = sc
    clearModeResponses()
    hydrateDefaults(ov)
    if (hydrated) {
      currentInstance.value = hydrated.instance
      instanceHistory.value = hydrated.history
      staleNodeIds.value = hydrated.staleNodeIds ?? []
      staleEdgeIds.value = hydrated.staleEdgeIds ?? []
      staleScenarioIds.value = hydrated.staleScenarioIds ?? []
      replaceCanvas(
        hydrated.hydrated,
        hydrated.instance.annotations ?? [],
        hydrated.instance.scenarios ?? [],
        true,
        hydrated.instance.positions ?? {}
      )
    } else {
      currentInstance.value = null
      instanceHistory.value = []
      staleNodeIds.value = []
      staleEdgeIds.value = []
      staleScenarioIds.value = []
      const focus = initial.nodes.find(matchesFocus)
      draftGraphTitle.value = focus ? `${focus.label} · 直接关联` : '新建研判子图'
      const invalidSet = route.query.setId && !linkedRouteSet.value
      replaceCanvas(invalidSet ? { nodes: [], edges: [], truncated: false } : initial, [], [], true)
    }
    applyRouteQuerySelection()
    if (!hydrated && routeFocus.value && selectedNodeId.value) probedNeighborGraph.value = initial
  } catch (err) {
    if (overviewAbort.signal.aborted || seq !== overviewSeq) return
    overviewLoadFailed.value = true
    reportError('加载关系探索总览失败', err)
  } finally {
    if (seq === overviewSeq) loadingOverview.value = false
  }
}

async function refreshCurrentFacts() {
  if (!confirmDiscardDirty('重新同步本体事实')) return
  if (currentInstance.value) {
    await refreshGraphsList()
    await openSubgraphInstance(currentInstance.value.id, currentInstance.value.revision, true)
    statusNotice.value = '已同步当前子图最新本体实体属性、核准关系与规则判决'
    return
  }
  await loadOverview()
}

function storeQueryResponse(req: GraphQueryRequest, resp: GraphQueryResponse) {
  if (req.mode === 'paths') shortestOnly.value = false
  modeResponses[req.mode] = resp
  lastRequestKeys[req.mode] = requestSignature(req)
  if (req.mode === 'paths' || req.mode === 'cycles' || req.mode === 'penetrate') {
    executedScopeByMode[req.mode] = {
      withinSubgraph: Boolean(req.scopeNodeIds?.length),
      count: req.scopeNodeIds?.length ?? canvasGraph.value.nodes.length
    }
  }
  if (req.preset) {
    if (req.mode === 'simulate') {
      activeSimulatePresetId.value = req.preset
    } else {
      activePresetId.value = req.preset
    }
    presetResultCache.set(req.preset, {
      response: resp,
      requestKey: lastRequestKeys[req.mode]!,
      scope: executedScopeByMode[req.mode as VerifyMode]
    })
  }
}

async function runQuery(req: Parameters<typeof graphQuery>[0], badgeShockSuffix = '') {
  const seq = ++querySeq
  queryAbort?.abort()
  queryAbort = new AbortController()
  runningQuery.value = true
  errorMsg.value = ''
  let succeeded = false
  const mergeExpandIntoCanvas = expandMergeIntoCanvas.value

  try {
    if (queryWithinSubgraph.value && req.mode !== 'expand' && !canvasGraph.value.nodes.length) {
      flashVerifyHint('画布为空，请先添加对象或明确选择全库')
      return false
    }
    const payload = buildPayload(req)
    const resp = await graphQuery(payload, queryAbort.signal)
    if (seq !== querySeq) return false
    copilotExpansion.value = undefined
    storeQueryResponse(payload, resp)
    if (req.mode === 'simulate') {
      executedShockBadgeSuffix.value = badgeShockSuffix
      simulatedActionSpec.value = payload.actionSimulation ?? null
      const actClone = payload.actionSimulation
        ? {
            actionId: payload.actionSimulation.actionId,
            targetId: payload.actionSimulation.targetId,
            parameters: payload.actionSimulation.parameters
              ? { ...payload.actionSimulation.parameters }
              : undefined
          }
        : undefined
      lastExecutedSimSnapshot.value = payload.shock
        ? {
            shockKind: 'property',
            entityId: payload.shock.entityId,
            property: payload.shock.property,
            deltaPctBps: payload.shock.deltaPctBps,
            actionSimulation: actClone,
            maxHops: payload.maxHops ?? shockMaxHops.value
          }
        : payload.objectSet
          ? {
              shockKind: 'contagion',
              objectSet: { id: payload.objectSet.id, revision: payload.objectSet.revision },
              actionSimulation: actClone,
              maxHops: payload.maxHops ?? shockMaxHops.value
            }
          : {
              shockKind: 'contagion',
              entityId: payload.seedIds?.[0] ?? shockContagionEntityId.value,
              actionSimulation: actClone,
              maxHops: payload.maxHops ?? shockMaxHops.value
            }
    }
    if (req.mode === 'expand') {
      activeMode.value = 'expand'
      stageView.value = 'canvas'
      if (mergeExpandIntoCanvas) {
        const { addedNodes, addedEdges } = mergeIntoCanvas(resp.graph)
        if (addedNodes === 0 && addedEdges === 0) {
          statusNotice.value = `增量查询完成：命中的 ${resp.graph.nodes.length} 节点 / ${resp.graph.edges.length} 边均已在当前子图中（如需按新条件收缩画布请选「按条件重绘」）`
        } else {
          statusNotice.value = `增量并入完成：新增 ${addedNodes} 节点、${addedEdges} 条有向边（当前共 ${canvasGraph.value.nodes.length} 节点 / ${canvasGraph.value.edges.length} 边）`
        }
      } else {
        recordUndoPoint()
        replaceCanvas(
          resp.graph,
          canvasAnnotations.value,
          canvasScenarios.value,
          false,
          {},
          true
        )
        const seedDesc = req.objectSet
          ? `对象集`
          : `起点 ${(req.seedIds ?? []).join(', ') || primarySeedId.value}`
        statusNotice.value = `邻域构图已重绘（${seedDesc} · ${req.maxHops ?? maxHops.value} 跳 · ${selectedRelations.value.length} 类关系）：实时生成 ${resp.graph.nodes.length} 个节点、${resp.graph.edges.length} 条有向边`
      }
      const singleSeed = req.seedIds?.length === 1 ? req.seedIds[0] : undefined
      if (singleSeed && resp.graph.nodes.some(n => n.id === singleSeed)) {
        selectNode(singleSeed)
      }
    }
    if (req.mode !== 'expand') {
      resultsCollapsed.value = false
    }
    selectedPathIndex.value = 0
    selectedCycleIndex.value = 0
    if (
      (req.mode === 'expand' || req.mode === 'simulate') &&
      selectedNodeId.value &&
      resp.graph?.nodes?.length &&
      !resp.graph.nodes.some(n => n.id === selectedNodeId.value)
    ) {
      selectNode(resp.graph.nodes[0]!.id)
    }
    succeeded = true
  } catch (err) {
    if (queryAbort.signal.aborted || seq !== querySeq) return false
    reportError('推演执行未完成', err)
  } finally {
    if (seq === querySeq) runningQuery.value = false
  }
  return succeeded
}

function buildRequest(mode: GraphReasoningMode): Parameters<typeof graphQuery>[0] | null {
  if (mode === 'expand') {
    if (expandSourceKind.value === 'set' && selectedSetAsset.value) {
      return {
        mode: 'expand',
        objectSet: { id: selectedSetAsset.value.id, revision: selectedSetAsset.value.revision },
        relations: selectedRelations.value,
        direction: direction.value,
        maxHops: maxHops.value
      }
    }
    const seeds = expandRequestSeedIds.value
    return {
      mode: 'expand',
      seedIds: seeds,
      relations: selectedRelations.value,
      direction: direction.value,
      maxHops: maxHops.value
    }
  }
  if (mode === 'paths') {
    return {
      mode: 'paths',
      sourceId: pathSourceId.value,
      targetId: pathTargetId.value,
      relations: pathRelations.value,
      direction: pathDirection.value,
      maxHops: pathMaxHops.value
    }
  }
  if (mode === 'cycles') {
    const req: Parameters<typeof graphQuery>[0] = {
      mode: 'cycles',
      preset: reasoningPresetFor('cycles')?.id,
      maxHops: cycleMaxLen.value
    }
    if (cycleRelationsTouched.value) {
      req.relations = cycleRelations.value
    }
    return req
  }
  if (mode === 'penetrate') {
    if (!isPenetrateThresholdValid.value) return null
    return {
      mode: 'penetrate',
      preset: reasoningPresetFor('penetrate')?.id,
      targetId: penetrateTargetId.value,
      thresholdBps: validPenetrateThresholdBps.value,
      maxHops: penetrateMaxHops.value
    }
  }
  if (mode === 'simulate') {
    if (shockKind.value === 'collateral') {
      return {
        mode: 'simulate',
        preset: simulatePreset.value?.id,
        maxHops: shockMaxHops.value,
        shock: {
          entityId: shockEntityId.value,
          property: shockPropertyKey.value || defaultShockProperty(),
          deltaPctBps: Math.round(shockDeltaPct.value * 100)
        }
      }
    }
    if (shockSetAsset.value && !queryWithinSubgraph.value) {
      return {
        mode: 'simulate',
        preset: simulatePreset.value?.id,
        maxHops: shockMaxHops.value,
        objectSet: { id: shockSetAsset.value.id, revision: shockSetAsset.value.revision }
      }
    }
    return {
      mode: 'simulate',
      preset: simulatePreset.value?.id,
      maxHops: shockMaxHops.value,
      seedIds: [shockContagionEntityId.value]
    }
  }
  return null
}

function buildPayload(req: Parameters<typeof graphQuery>[0]): Parameters<typeof graphQuery>[0] {
  const payload = { ...req }
  if (req.mode !== 'expand' && queryWithinSubgraph.value) {
    payload.scopeNodeIds = canvasGraph.value.nodes.map(n => n.id)
  }
  return payload
}

function requestSignature(req: Parameters<typeof graphQuery>[0]): string {
  const norm: Parameters<typeof graphQuery>[0] = { ...req }
  if (Array.isArray(norm.relations)) norm.relations = [...norm.relations].sort()
  if (Array.isArray(norm.scopeNodeIds)) norm.scopeNodeIds = [...norm.scopeNodeIds].sort()
  return JSON.stringify(norm)
}

function cachedRequestMatches(mode: GraphReasoningMode): boolean {
  const req = buildRequest(mode)
  if (!req || !modeResponses[mode]) return false
  return lastRequestKeys[mode] === requestSignature(buildPayload(req))
}

function snapshotPickingEndpoints() {
  if (picking.value) return
  pickingEndpointBackup = {
    pathSource: pathSourceId.value,
    pathTarget: pathTargetId.value,
    penetrateTarget: penetrateTargetId.value
  }
}

function syncComboQueriesFromEndpoints() {
  const sync = (key: ComboKey, id: string) => {
    const state = searchFields[key]
    state.query = id ? nodeDisplayLabel(id) : ''
    state.open = false
    state.results = []
    state.activeIndex = -1
  }
  sync('pathSource', pathSourceId.value)
  sync('pathTarget', pathTargetId.value)
  sync('penTarget', penetrateTargetId.value)
}

function resetPickingState() {
  if (!picking.value) return
  picking.value = null
  if (pickingEndpointBackup) {
    pathSourceId.value = pickingEndpointBackup.pathSource
    pathTargetId.value = pickingEndpointBackup.pathTarget
    penetrateTargetId.value = pickingEndpointBackup.penetrateTarget
    pickingEndpointBackup = null
    syncComboQueriesFromEndpoints()
  }
}

function beginPicking(mode: VerifyMode, step: PickStep, notice?: string) {
  picking.value = { mode, step, notice }
  stageView.value = 'canvas'
  resultsCollapsed.value = true
  errorMsg.value = ''
}

function cancelPicking() {
  if (!picking.value) return
  resetPickingState()
  if (modeResponses[activeMode.value]) {
    resultsCollapsed.value = false
  } else {
    activeMode.value = 'expand'
    resultsCollapsed.value = true
  }
}

function nodeDisplayLabel(id: string): string {
  if (!id) return ''
  const hit =
    canvasGraph.value.nodes.find(n => n.id === id) ||
    selectableNodes.value.find(n => n.id === id)
  return hit ? `${hit.id} · ${hit.label}` : id
}

function resolveNode(id: string): GraphNode | undefined {
  return (
    canvasGraph.value.nodes.find(n => n.id === id) ||
    displayGraph.value.nodes.find(n => n.id === id) ||
    selectableNodes.value.find(n => n.id === id)
  )
}

function startPathFlow(ids: string[]) {
  snapshotPickingEndpoints()
  activeMode.value = 'paths'
  errorMsg.value = ''
  if (ids.length >= 2) {
    pathSourceId.value = ids[0]!
    pathTargetId.value = ids[1]!
    picking.value = null
    executePathRequest()
    return
  }
  if (ids.length === 1) {
    pathSourceId.value = ids[0]!
    pathTargetId.value = ''
    beginPicking('paths', 'target')
    return
  }
  pathSourceId.value = ''
  pathTargetId.value = ''
  beginPicking('paths', 'source')
}

function handlePickNode(id: string) {
  const flow = picking.value
  if (!flow) {
    selectNode(id)
    return
  }
  if (flow.mode === 'paths') {
    if (flow.step === 'source') {
      pathSourceId.value = id
      pathTargetId.value = ''
      flow.step = 'target'
      return
    }
    if (id === pathSourceId.value) {
      flashVerifyHint('起点和终点不能相同')
      return
    }
    pathTargetId.value = id
    picking.value = null
    executePathRequest()
    return
  }
  const node = resolveNode(id)
  if (!isPenetrateTarget(node)) {
    flashVerifyHint(penetrateTargetHint())
    return
  }
  penetrateTargetId.value = id
  picking.value = null
  executePenetrateRequest()
}

function executePathRequest() {
  if (!pathSourceId.value || !pathTargetId.value || pathSourceId.value === pathTargetId.value) return
  if (!pathRelations.value.length) {
    flashVerifyHint('请至少选择一种关系，再重新计算')
    return
  }
  activeMode.value = 'paths'
  if (cachedRequestMatches('paths')) {
    resultsCollapsed.value = false
    return
  }
  const req = buildRequest('paths')
  if (!req) return
  void runQuery(req)
}

function executePenetrateRequest() {
  if (!penetrateTargetId.value || !isPenetrateThresholdValid.value) return
  activeMode.value = 'penetrate'
  if (cachedRequestMatches('penetrate')) {
    resultsCollapsed.value = false
    return
  }
  const req = buildRequest('penetrate')
  if (!req) return
  void runQuery(req)
}

function applyCycleAnchorView() {
  if (activeMode.value !== 'cycles' || !modeResponses.cycles) return
  if (cycleScope.value === 'anchor' && cycleAnchorId.value) {
    if (cycleResults.value.some(c => c.nodeIds.includes(cycleAnchorId.value))) {
      selectedCycleIndex.value = 0
      return
    }
    selectedCycleIndex.value = 0
    const label = nodeDisplayLabel(cycleAnchorId.value) || cycleAnchorId.value
    flashVerifyHint(`本次结果未发现包含「${label}」的闭环`)
    return
  }
  if (selectedCycleIndex.value >= visibleCycleResults.value.length) {
    selectedCycleIndex.value = 0
  }
}

async function executeCyclesRequest() {
  activeMode.value = 'cycles'
  if (cachedRequestMatches('cycles')) {
    resultsCollapsed.value = false
    applyCycleAnchorView()
    return
  }
  const req = buildRequest('cycles')
  if (!req) return
  const ok = await runQuery(req)
  if (ok) applyCycleAnchorView()
}

function handlePathsClick() {
  if (selectionIds.value.length >= 3) {
    flashVerifyHint(`查找路径只需 2 个对象，当前选中 ${selectionIds.value.length} 个`)
    return
  }
  if (selectionIds.value.length === 2) {
    startPathFlow(selectionIds.value.slice())
    return
  }
  const selected = selectedNodeId.value
  if (selected && selected === pathSourceId.value && pathTargetId.value && pathResults.value.length) {
    activeMode.value = 'paths'
    resultsCollapsed.value = false
    errorMsg.value = ''
    return
  }
  startPathFlow(selected ? [selected] : [])
}

const traceTargetLabel = computed(() => {
  const types = penetrateTargetTypes()
  return types.length === 1 ? '目标' + shortTypeLabel(types[0]!) : '目标对象'
})
function penetrateTargetTypes() {
  return reasoningPresetFor('penetrate')?.targetTypes ?? []
}
function isPenetrateTarget(node: GraphNode | undefined) {
  const targetTypes = penetrateTargetTypes()
  return Boolean(node) && (!targetTypes.length || targetTypes.includes(node!.entityType))
}
function penetrateTargetHint() {
  const types = penetrateTargetTypes()
    .map(entityTypeLabel)
    .filter(Boolean)
    .join('、')
  return `请选择${types || '画布中的对象'}作为穿透目标`
}
function penetratePickHint() {
  return (
    reasoningPresetFor('penetrate')?.labels?.pickHint ??
    '单击画布中的对象作为目标 · 也可在上方搜索 · Esc 取消'
  )
}

function handlePenetrateClick() {
  const targetTypes = penetrateTargetTypes()
  const pickHint = penetratePickHint()
  const selected = selectedNode.value
  if (selected && (!targetTypes.length || targetTypes.includes(selected.entityType))) {
    penetrateTargetId.value = selected.id
    executePenetrateRequest()
    return
  }
  snapshotPickingEndpoints()
  activeMode.value = 'penetrate'
  if (selected) {
    beginPicking('penetrate', 'company', `当前选中的是${entityTypeLabel(selected.entityType)}，${pickHint}`)
    return
  }
  if (modeResponses.penetrate) {
    resultsCollapsed.value = false
    return
  }
  beginPicking('penetrate', 'company')
}

async function handleCyclesClick() {
  cycleAnchorId.value = selectedNodeId.value || ''
  cycleScope.value = cycleAnchorId.value ? 'anchor' : 'all'
  await executeCyclesRequest()
}

function onVerifyClick(mode: VerifyMode, presetId = '') {
  expandParamOpen.value = false
  const reason = verifyUnavailableReason.value
  if (reason) {
    flashVerifyHint(reason)
    return
  }
  const switched = applyReasoningPreset(mode, presetId)
  if (picking.value) {
    if (!switched && picking.value.mode === mode) {
      cancelPicking()
      return
    }
    cancelPicking()
  }
  if (mode === 'paths') handlePathsClick()
  else if (mode === 'penetrate') handlePenetrateClick()
  else void handleCyclesClick()
}

function reselectPathEndpoints() {
  snapshotPickingEndpoints()
  pathSourceId.value = ''
  pathTargetId.value = ''
  activeMode.value = 'paths'
  beginPicking('paths', 'source')
}

function executedVerifyScopeLabel(mode: VerifyMode): string {
  const exec = executedScopeByMode[mode]
  const within = exec ? exec.withinSubgraph : queryWithinSubgraph.value
  const cnt = exec?.withinSubgraph ? exec.count : canvasGraph.value.nodes.length
  return within ? `范围：仅画布对象（${cnt}）` : '范围：全库'
}

function clearVerifyModeResult(mode: VerifyMode) {
  delete modeResponses[mode]
  delete lastRequestKeys[mode]
  delete executedScopeByMode[mode]
  forgetPresetResults(mode)
  previewPositions.value = {}
}

function setQueryScope(withinCanvas: boolean) {
  if (queryWithinSubgraph.value === withinCanvas) return
  const prevSource = pathSourceId.value
  const prevTarget = pathTargetId.value
  const prevPenTarget = penetrateTargetId.value
  queryWithinSubgraph.value = withinCanvas
  const mode = currentVerifyMode.value
  if (!mode) return
  if (mode === 'cycles') {
    if (!picking.value && cycleRelations.value.length > 0) {
      void executeCyclesRequest()
    } else {
      clearVerifyModeResult('cycles')
    }
    return
  }
  const inCanvas = (id: string) => Boolean(id && canvasNodeIdSet.value.has(id))
  if (withinCanvas) {
    if (mode === 'paths') {
      if (!inCanvas(prevSource)) {
        clearVerifyModeResult('paths')
        pathSourceId.value = ''
        pathTargetId.value = ''
        beginPicking('paths', 'source', '已切换至「仅画布对象」，请单击画布中的对象作为起点')
        return
      }
      if (!inCanvas(prevTarget) || prevTarget === prevSource) {
        clearVerifyModeResult('paths')
        pathSourceId.value = prevSource
        pathTargetId.value = ''
        beginPicking('paths', 'target', '已切换至「仅画布对象」，请单击画布中的对象作为终点')
        return
      }
    } else if (mode === 'penetrate') {
      const node = canvasGraph.value.nodes.find(n => n.id === prevPenTarget)
      if (!isPenetrateTarget(node)) {
        clearVerifyModeResult('penetrate')
        penetrateTargetId.value = ''
        beginPicking('penetrate', 'company', `已切换至「仅画布对象」，${penetratePickHint()}`)
        return
      }
    }
  }
  if (!picking.value && currentVerifyRequestValid.value) {
    recomputeCurrent()
  }
}

function recomputeCurrent() {
  const mode = currentVerifyMode.value
  if (!mode || picking.value) return
  if (mode === 'paths') executePathRequest()
  else if (mode === 'penetrate') executePenetrateRequest()
  else void executeCyclesRequest()
}

function selectCyclePreset(id: string) {
  const variant = cycleVariants.value.find(item => item.id === id)
  if (!variant) return
  activeCyclePreset.value = variant.id
  cycleRelations.value = variant.relations.slice()
  cycleRelationsTouched.value = true
}

function toggleCycleRelation(key: string, checked: boolean) {
  const next = cycleRelations.value.filter(item => item !== key)
  if (checked) next.push(key)
  cycleRelations.value = next
  cycleRelationsTouched.value = true
}

function scheduleComboSearch(key: ComboKey) {
  if (comboTimers[key]) clearTimeout(comboTimers[key])
  comboTimers[key] = setTimeout(() => {
    void runComboSearch(key)
  }, 250)
}

async function runComboSearch(key: ComboKey) {
  const state = searchFields[key]
  const query = state.query.trim()
  const entityTypes = key === 'penTarget' ? penetrateTargetTypes() : []
  comboAbort[key]?.abort()
  if (queryWithinSubgraph.value) {
    const qLower = query.toLowerCase()
    state.results = canvasGraph.value.nodes
      .filter(n => (!entityTypes.length || entityTypes.includes(n.entityType)))
      .filter(
        n =>
          !qLower ||
          n.id.toLowerCase().includes(qLower) ||
          n.label.toLowerCase().includes(qLower)
      )
      .slice(0, 8)
    state.activeIndex = state.results.length ? 0 : -1
    state.open = true
    state.loading = false
    return
  }
  const controller = new AbortController()
  comboAbort[key] = controller
  state.loading = true
  try {
    const res = await graphSearchNodes(query, entityTypes[0] ?? '', '', controller.signal)
    if (controller.signal.aborted) return
    state.results = (res.nodes ?? [])
      .filter(n => !entityTypes.length || entityTypes.includes(n.entityType))
      .slice(0, 8)
    state.activeIndex = state.results.length ? 0 : -1
    state.open = true
  } catch {
    if (!controller.signal.aborted) {
      state.results = []
      state.activeIndex = -1
    }
  } finally {
    if (!controller.signal.aborted) state.loading = false
  }
}

function onComboInput(key: ComboKey, value: string) {
  searchFields[key].query = value
  searchFields[key].open = true
  scheduleComboSearch(key)
}

function onComboFocus(key: ComboKey) {
  searchFields[key].focused = true
  if (searchFields[key].results.length) searchFields[key].open = true
}

function onComboBlur(key: ComboKey) {
  searchFields[key].focused = false
  setTimeout(() => {
    if (!searchFields[key].focused) searchFields[key].open = false
  }, 220)
}

function onComboKeydown(key: ComboKey, event: KeyboardEvent) {
  const state = searchFields[key]
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (state.results.length) {
      state.activeIndex = (state.activeIndex + 1) % state.results.length
      state.open = true
    }
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (state.results.length) {
      state.activeIndex = (state.activeIndex - 1 + state.results.length) % state.results.length
      state.open = true
    }
    return
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    const node = state.results[state.activeIndex]
    if (node) selectComboNode(key, node)
    return
  }
  if (event.key === 'Escape') {
    if (state.open) {
      event.preventDefault()
      event.stopPropagation()
      state.open = false
    }
  }
}

function selectComboNode(key: ComboKey, node: GraphNode) {
  const state = searchFields[key]
  state.open = false
  state.results = []
  state.activeIndex = -1
  state.query = `${node.id} · ${node.label}`
  if (key === 'pathSource') {
    pathSourceId.value = node.id
    if (picking.value?.mode === 'paths' && picking.value.step === 'source') {
      picking.value.step = 'target'
    }
    return
  }
  if (key === 'pathTarget') {
    if (node.id === pathSourceId.value) {
      flashVerifyHint('起点和终点不能相同')
      return
    }
    pathTargetId.value = node.id
    if (picking.value?.mode === 'paths') picking.value = null
    if (pathSourceId.value) executePathRequest()
    return
  }
  if (!isPenetrateTarget(node)) {
    flashVerifyHint(penetrateTargetHint())
    return
  }
  penetrateTargetId.value = node.id
  if (picking.value?.mode === 'penetrate') picking.value = null
  executePenetrateRequest()
}

function executeExpand() {
  if (expandSourceKind.value === 'set' && selectedSetAsset.value) {
    void runQuery({
      mode: 'expand',
      objectSet: { id: selectedSetAsset.value.id, revision: selectedSetAsset.value.revision },
      relations: selectedRelations.value,
      direction: direction.value,
      maxHops: maxHops.value
    })
    return
  }
  const seeds = expandRequestSeedIds.value
  void runQuery({
    mode: 'expand',
    seedIds: seeds,
    relations: selectedRelations.value,
    direction: direction.value,
    maxHops: maxHops.value
  })
}

function runLinkedObjectSetExpand() {
  if (!linkedRouteSet.value) return
  handoffDismissed.value = true
  activeMode.value = 'expand'
  expandSourceKind.value = 'set'
  selectedSetKey.value = `${linkedRouteSet.value.id}@${linkedRouteSet.value.revision}`
  const previousMergeIntoCanvas = expandMergeIntoCanvas.value
  expandMergeIntoCanvas.value = false
  executeExpand()
  expandMergeIntoCanvas.value = previousMergeIntoCanvas
}

function simulateOntologyAction(prop: GraphActionProposal) {
  executeSimulate({
    actionId: prop.actionId,
    targetId: prop.targetId,
    parameters: prop.suggestedParameters
  })
}

function clearSimulatedAction() {
  executeSimulate(null)
}

function launchActionSandboxFromInspector(node: GraphNode, act: NodeActionCandidate) {
  activeMode.value = 'simulate'
  expandParamOpen.value = false
  resultsCollapsed.value = false
  resultsPanelHeight.value = Math.max(resultsPanelHeight.value, 312)
  inspectorFactsCollapsedInSandbox.value = true
  stageView.value = 'canvas'
  if (shockKind.value === 'collateral' && !shockEntityId.value) {
    shockEntityId.value = mitigantNodes.value[0]?.id || numericShockCandidateNodes.value[0]?.id || ''
    syncShockPropertyForEntity()
  }
  executeSimulate({
    actionId: act.actionId,
    targetId: node.id,
    parameters: act.suggestedParameters
  })
}

function executeSimulate(actionOverride?: GraphActionSimulationInput | null) {
  const activeAction =
    actionOverride === undefined ? undefined : actionOverride === null ? undefined : actionOverride
  if (shockKind.value === 'collateral') {
    const suffix = ` ${shockDeltaPct.value}%`
    void runQuery(
      {
        mode: 'simulate',
        preset: simulatePreset.value?.id,
        maxHops: shockMaxHops.value,
        shock: {
          entityId: shockEntityId.value,
          property: shockPropertyKey.value || defaultShockProperty(),
          deltaPctBps: Math.round(shockDeltaPct.value * 100)
        },
        actionSimulation: activeAction
      },
      suffix
    )
    return
  }
  if (shockSetAsset.value && !queryWithinSubgraph.value) {
    void runQuery(
      {
        mode: 'simulate',
        preset: simulatePreset.value?.id,
        maxHops: shockMaxHops.value,
        objectSet: {
          id: shockSetAsset.value.id,
          revision: shockSetAsset.value.revision
        },
        actionSimulation: activeAction
      },
      ''
    )
    return
  }
  void runQuery(
    {
      mode: 'simulate',
      preset: simulatePreset.value?.id,
      maxHops: shockMaxHops.value,
      seedIds: [shockContagionEntityId.value],
      actionSimulation: activeAction
    },
    ''
  )
}

// Export result entities to OSS Object Set Service
function openExportBar(
  scope: 'subgraph' | 'cycle' | 'penetration' | 'simulation',
  selectionNodes?: GraphNode[]
) {
  exportSelectionOverride.value = selectionNodes ?? null
  saveConfirmOpen.value = false
  exportScope.value = scope
  exportBarOpen.value = true
  graphSaveBarOpen.value = false
  pickerType.value = null
  const firstOpt = exportTypeOptions.value[0]
  exportEntityType.value = firstOpt?.entityType || ''
  if (scope === 'cycle') {
    exportSetName.value = (reasoningPresetFor('cycles')?.label || '闭环') + '风险主体集'
  } else if (scope === 'simulation') {
    exportSetName.value = `情景推演受影响${entityTypeLabel(exportEntityType.value)}集`
  } else if (scope === 'penetration') {
    exportSetName.value = [penetrateTargetId.value, reasoningPresetFor('penetrate')?.label, '关联对象集'].join(' · ')
  } else {
    exportSetName.value = `关系探索${entityTypeLabel(exportEntityType.value)}子集`
  }
}

async function confirmSaveObjectSet() {
  if (!exportEntityType.value || !exportSetName.value || !currentExportIds.value.length) return
  savingSet.value = true
  errorMsg.value = ''
  try {
    const saved = await setsRequest<ObjectSetAsset>({
      action: 'save',
      asset: {
        name: exportSetName.value,
        shared: exportShared.value,
        definition: {
          entityType: exportEntityType.value,
          ids: currentExportIds.value
        }
      }
    })
    lastSavedSet.value = saved
    statusNotice.value = `已保存固定成员对象集「${saved.name} · v${saved.revision}」（共 ${currentExportIds.value.length} 个实例）`
    exportBarOpen.value = false
    exportSelectionOverride.value = null
    await refreshGraphsList()
  } catch (err) {
    reportError('保存对象集失败', err)
  } finally {
    savingSet.value = false
  }
}

// Slide-Over SceneViewPanel Drawer Bridge + Focus & Escape Management
async function openSceneDrawerForNode(node: GraphNode) {
  const targetView = previewScene.value
  const base = scenes.value?.base
  if (!targetView || !base) return
  const seq = ++drawerSeq
  drawerAbort?.abort()
  drawerAbort = new AbortController()
  drawerLoading.value = true
  try {
    const [envelope, detail] = await Promise.all([
      scenePublishedView(drawerAbort.signal, targetView.id, base, targetView.published_revision),
      sceneRecordDetail(
        drawerAbort.signal,
        base,
        targetView.id,
        targetView.published_revision,
        node.id
      )
    ])
    if (seq !== drawerSeq || selectedNodeId.value !== node.id) return
    const fullView = envelope.view
    drawerState.value = {
      title: `${node.label} (${node.id})`,
      subtitle: `已发布场景视图 · ${fullView.published_name || fullView.name} v${fullView.published_revision || targetView.published_revision}`,
      view: fullView,
      entityMeta: envelope.entity || relatedSceneEntities.value[node.entityType],
      record: detail.record,
      linked: detail.linked,
      checkResults: detail.check_results
    }
    await nextTick()
    drawerCloseBtn.value?.focus()
  } catch (err) {
    if (drawerAbort.signal.aborted || seq !== drawerSeq) return
    reportError('读取场景摘要失败', err)
  } finally {
    if (seq === drawerSeq) drawerLoading.value = false
  }
}

function closeDrawer() {
  if (!drawerState.value) return
  drawerAbort?.abort()
  drawerState.value = null
  void nextTick(() => drawerTriggerBtn.value?.focus())
}

useEventListener(window, 'pointerdown', e => {
  if (aroundMenu.value?.matches(':popover-open') && !e.composedPath().includes(aroundMenu.value)) {
    aroundMenu.value.hidePopover()
  }
  if (
    verifyFoldMenu.value?.matches(':popover-open') &&
    !e.composedPath().includes(verifyFoldMenu.value) &&
    !(verifyFoldTrigger.value && e.composedPath().includes(verifyFoldTrigger.value)) &&
    !(moreTrigger.value && e.composedPath().includes(moreTrigger.value))
  ) {
    verifyFoldMenu.value.hidePopover()
    verifyFoldOpen.value = false
  }
})

useEventListener(window, 'keydown', (e: KeyboardEvent) => {
  if (templateManagerOpen.value) return
  if (e.key === 'Escape' && aroundMenu.value?.matches(':popover-open')) {
    aroundMenu.value.hidePopover()
    return
  }
  if (e.key === 'Escape' && verifyFoldMenu.value?.matches(':popover-open')) {
    verifyFoldMenu.value.hidePopover()
    verifyFoldOpen.value = false
    return
  }
  if (e.key === 'Escape') {
    if (drawerState.value) {
      e.stopPropagation()
      closeDrawer()
    } else if (saveConfirmOpen.value) {
      e.preventDefault()
      cancelSaveConfirm()
    } else if (picking.value) {
      cancelPicking()
    } else if (graphSaveBarOpen.value || exportBarOpen.value) {
      graphSaveBarOpen.value = false
      exportBarOpen.value = false
    }
  }
})

// Realign analytical mode target IDs when switching between Current Subgraph vs Whole DB (DeepSeek O3)
watch(
  [queryWithinSubgraph, () => canvasGraph.value.nodes.length],
  () => {
    if (!queryWithinSubgraph.value) return
    const candidates = canvasGraph.value.nodes
    if (!candidates.length) return
    const has = (id: string) => candidates.some(n => n.id === id)
    if (!has(pathSourceId.value)) pathSourceId.value = candidates[0]!.id
    if (!has(pathTargetId.value) || pathTargetId.value === pathSourceId.value) {
      pathTargetId.value = candidates.find(n => n.id !== pathSourceId.value)?.id ?? candidates[0]!.id
    }
    const penetrateTargets = candidates.filter(isPenetrateTarget)
    if (penetrateTargets.length && !penetrateTargets.some(n => n.id === penetrateTargetId.value)) {
      penetrateTargetId.value = penetrateTargets[0]!.id
    } else if (!has(penetrateTargetId.value)) {
      penetrateTargetId.value = candidates[0]!.id
    }
    const numericCands = candidates.filter(n =>
      numericPropsForEntityType(n.entityType).some(p => typeof n.properties?.[p.key] === 'number')
    )
    if (numericCands.length && !numericCands.some(n => n.id === shockEntityId.value)) {
      shockEntityId.value = numericCands[0]!.id
      syncShockPropertyForEntity()
    }
    if (!has(shockContagionEntityId.value)) {
      shockContagionEntityId.value = candidates[0]!.id
    }
  }
)

watch(activeMode, mode => {
  if (mode !== 'expand') copilotExpansion.value = undefined
  if (picking.value && mode !== picking.value.mode) {
    resetPickingState()
  }
})

watch(isSandboxMode, active => {
  if (active) {
    if (leftTab.value !== 'scenario') railTabBeforeScenario.value = leftTab.value
    leftTab.value = 'scenario'
    leftRailCollapsed.value = false
    saveConfirmOpen.value = false
  } else {
    if (leftTab.value === 'scenario') {
      const previous = railTabBeforeScenario.value
      leftTab.value = previous && previous !== 'scenario' ? previous : 'library'
    }
    railTabBeforeScenario.value = null
  }
})

watch(hasAnyUnmergedVerifyResults, has => {
  if (!has) saveConfirmOpen.value = false
})

function mergeCopilotExpansion(preview: GraphPreview) {
  if (preview !== copilotExpansion.value || activeMode.value !== 'expand') return
  const { addedNodes, addedEdges } = mergeIntoCanvas(preview.result.graph)
  copilotExpansion.value = undefined
  statusNotice.value = `已并入 ${addedNodes} 个对象、${addedEdges} 条关系，尚未保存`
}

function showCopilotPreview(preview: GraphPreview, index = 0, shortest = false) {
  const { request: q, result } = preview
  if (q.mode === 'simulate' || q.mode !== result.mode || isSandboxMode.value || runningQuery.value) return
  resetPickingState()
  expandParamOpen.value = false
  stageView.value = 'canvas'
  errorMsg.value = ''
  activeMode.value = q.mode
  if (q.mode === 'expand') {
    copilotExpansion.value = preview
    resultsCollapsed.value = true
    return
  }
  applyReasoningPreset(q.mode, q.preset ?? '')
  if (q.mode === 'paths') {
    pathSourceId.value = q.sourceId ?? ''
    pathTargetId.value = q.targetId ?? ''
    pathMaxHops.value = q.maxHops ?? 3
    pathDirection.value = q.direction ?? 'both'
    pathRelations.value = q.relations ?? []
    selectedPathIndex.value = index
  } else if (q.mode === 'cycles') {
    cycleMaxLen.value = q.maxHops ?? 5
    cycleRelations.value = q.relations ?? cycleDefaultRelations.value.slice()
    cycleRelationsTouched.value = !!q.relations?.length
    cycleAnchorId.value = preview.anchor ?? ''
    cycleScope.value = preview.anchor ? 'anchor' : 'all'
    selectedCycleIndex.value = index
  } else {
    penetrateTargetId.value = q.targetId ?? ''
    penetrateMaxHops.value = q.maxHops ?? 4
    penetrateThresholdPct.value = (q.thresholdBps ?? 5000) / 100
  }
  storeQueryResponse(q, result)
  if (q.mode === 'paths') shortestOnly.value = shortest
  syncComboQueriesFromEndpoints()
  resultsCollapsed.value = false
  void nextTick(() => resultsBody.value?.querySelector('.gr-result-card.active')?.scrollIntoView({ block: 'nearest' }))
}

bindGraphCopilot({
  get documentKey() {
    return JSON.stringify([overview.value?.domain, overview.value?.modelVersion, currentInstance.value?.id,
      currentInstance.value?.revision, isSandboxMode.value, hydratingGraph.value, loadingOverview.value])
  },
  get skills() { return isSandboxMode.value ? [] : overview.value?.skills ?? [] },
  get nodes() { return queryWithinSubgraph.value ? canvasGraph.value.nodes : displayGraph.value.nodes },
  get blocked() {
    if (isSandboxMode.value) return '情景推演中，退出后可用事实查询技能'
    if (!overview.value || loadingOverview.value || hydratingGraph.value || runningQuery.value) return '正在更新画布，请稍候'
    return ''
  },
  snapshot() {
    const analysis = activeMode.value === 'cycles' || activeMode.value === 'penetrate'
      ? buildRequest(activeMode.value) : null
    const set = expandSourceKind.value === 'set' ? selectedSetAsset.value : undefined
    return {
      domain: overview.value?.domain ?? '', version: overview.value?.modelVersion ?? '',
      graphId: currentInstance.value?.id, revision: currentInstance.value?.revision,
      selected: selectionIds.value.slice(), canvasOnly: queryWithinSubgraph.value,
      canvas: queryWithinSubgraph.value ? canvasGraph.value.nodes.map(n => n.id) : undefined,
      paths: { sourceId: activeMode.value === 'paths' ? pathSourceId.value : undefined,
        targetId: activeMode.value === 'paths' ? pathTargetId.value : undefined, maxHops: pathMaxHops.value,
        direction: pathDirection.value, relations: pathRelations.value.slice() },
      expand: { maxHops: maxHops.value, direction: direction.value, relations: selectedRelations.value.slice() },
      analysis: analysis ? { preset: analysis.preset, maxHops: analysis.maxHops, thresholdBps: analysis.thresholdBps,
        targetId: analysis.targetId, relations: analysis.relations?.slice() } : {},
      objectSet: set && { id: set.id, revision: set.revision }
    }
  },
  show: showCopilotPreview
})

onBeforeRouteLeave(() => {
  return confirmDiscardDirty('离开当前页面')
})

watch(pathSourceId, value => {
  if (searchFields.pathSource.focused) return
  searchFields.pathSource.query = nodeDisplayLabel(value)
})
watch(pathTargetId, value => {
  if (searchFields.pathTarget.focused) return
  searchFields.pathTarget.query = nodeDisplayLabel(value)
})
watch(penetrateTargetId, value => {
  if (searchFields.penTarget.focused) return
  searchFields.penTarget.query = nodeDisplayLabel(value)
})

onBeforeRouteUpdate(() => confirmDiscardDirty('切换探索对象'))

onMounted(() => {
  void loadOverview()
})

onBeforeUnmount(() => {
  overviewSeq++
  hydrateSeq++
  querySeq++
  probeSeq++
  multiProbeSeq++
  drawerSeq++
  overviewAbort?.abort()
  hydrateAbort?.abort()
  queryAbort?.abort()
  probeAbort?.abort()
  multiProbeAbort?.abort()
  drawerAbort?.abort()
})
</script>

<style scoped lang="scss">
.gr-page {
  --gr-bg: #f5f7fa;
  --gr-surface: #ffffff;
  --gr-surface-low: #eef1f5;
  --gr-border: #dfe4eb;
  --gr-border-strong: #bbc5d2;
  --gr-ink: #172235;
  --gr-muted: #344156;
  --gr-faint: #5b687b;
  --gr-primary: #2156c2;
  --gr-primary-deep: #18439c;
  --gr-primary-tint: #e6eeff;
  --gr-danger: #b52e37;
  --gr-danger-tint: #fdebec;
  --gr-amber: #d97706;
  --gr-amber-ink: #945406;
  --gr-amber-tint: #fffbeb;
  --gr-emerald: #147154;
  --gr-emerald-tint: #e7f6f0;
  --gr-mono: 'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;

  color-scheme: light;
  container-type: inline-size;
  height: var(--app-content-height, calc(100dvh - 54px));
  max-height: var(--app-content-height, calc(100dvh - 54px));
  overflow: hidden;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  background: var(--gr-bg);
  color: var(--gr-ink);
  font-size: 13px;
  font-variant-numeric: tabular-nums;

  select {
    color-scheme: light;
    appearance: none;
    -webkit-appearance: none;
    background-color: var(--gr-surface);
    background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12' fill='none' stroke='%235b687b' stroke-width='1.6' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M3 4.5 6 7.5 9 4.5'/%3E%3C/svg%3E");
    background-repeat: no-repeat;
    background-position: right 7px center;
    padding-right: 24px !important;
    color: var(--gr-ink);
    line-height: 1.25;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

/* 1. Integrated Subgraph Document & Mode Topbar */
.gr-topbar {
  position: sticky;
  top: 0;
  z-index: 25;
  min-height: 48px;
  padding: 6px 12px;
  box-sizing: border-box;
  background: var(--gr-surface);
  border-bottom: 1px solid var(--gr-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.gr-doc-cluster {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  min-width: 0;

  h1 {
    margin: 0;
    font-size: 14.5px;
    font-weight: 700;
    letter-spacing: -0.015em;
    white-space: nowrap;
  }
}

.gr-app-mark {
  width: 25px;
  height: 25px;
  border-radius: 6px;
  background: var(--gr-primary);
  color: #ffffff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}

.gr-divider {
  width: 1px;
  height: 15px;
  background: var(--gr-border);
}

.gr-doc-selector {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  min-width: 0;

  select {
    height: 28px;
    max-width: min(176px, 64vw);
    padding: 0 7px;
    border-radius: 6px;
    border: 1px solid var(--gr-border-strong);
    background: var(--gr-surface);
    color: var(--gr-ink);
    font: inherit;
    font-size: 12px;
    font-weight: 650;
  }
}

.gr-rev-pill {
  padding: 2px 6px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);
  font-family: var(--gr-mono);
  font-size: 10.5px;
  font-weight: 600;
  color: var(--gr-muted);
  white-space: nowrap;

  &.dirty {
    background: #eff6ff;
    border-color: #93c5fd;
    color: var(--gr-primary-deep);
  }
}

.gr-share-pill {
  padding: 2px 6px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  font-size: 10.5px;
  color: var(--gr-muted);
  white-space: nowrap;
}

.gr-doc-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}

.gr-doc-btn {
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 550;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: var(--gr-surface-low);
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  &.primary {
    background: var(--gr-primary);
    border-color: var(--gr-primary);
    color: #ffffff;
    font-weight: 650;

    &:hover:not(:disabled) {
      background: var(--gr-primary-deep);
    }
  }
}

.gr-top-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.gr-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  color: var(--gr-ink);
  font: inherit;
  font-size: 12px;
  font-weight: 550;
  text-decoration: none;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: var(--gr-surface-low);
  }

  &.compact {
    height: 27px;
    padding: 0 8px;
    font-size: 11.5px;
  }

  &.handoff {
    background: var(--gr-primary-tint);
    border-color: #b7ccf8;
    color: var(--gr-primary-deep);
    font-weight: 650;

    &:hover:not(:disabled) {
      background: #d8e5ff;
    }
  }

  &.full-width {
    width: 100%;
    justify-content: center;
  }
}

.gr-count-chip {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--gr-primary-tint);
  color: #00174b;
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 650;
}

.gr-icon-btn {
  width: 30px;
  height: 30px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  color: var(--gr-muted);
  font-size: 14px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

/* Strips & Inline Bars */
.gr-strip {
  padding: 8px 16px;
  border-bottom: 1px solid var(--gr-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 12.5px;

  &.info {
    background: #eff6ff;
    color: #1e3a8a;
  }

  &.warn {
    background: #fffbeb;
    color: #92400e;
  }

  &.error {
    background: #fef2f2;
    color: #991b1b;
  }

  &.ok {
    background: #ecfdf5;
    color: #065f46;
  }
}

.gr-strip-body,
.gr-strip-btns {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.gr-cta-inline {
  height: 28px;
  padding: 0 11px;
  border-radius: 6px;
  border: 0;
  background: var(--gr-primary);
  color: #ffffff;
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.gr-inline-link {
  color: inherit;
  font-weight: 700;
  text-decoration: underline;
}

.gr-text-btn,
.gr-danger-link {
  padding: 0;
  border: 0;
  background: transparent;
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.gr-text-btn {
  color: var(--gr-primary);
}

.gr-danger-link {
  color: var(--gr-danger);
}

.gr-modal-bar {
  padding: 10px 16px;
  background: #eff6ff;
  border-bottom: 1px solid #bfdbfe;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.gr-save-confirm {
  padding: 10px 16px;
  background: #fffbeb;
  border-bottom: 1px solid #fcd34d;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.gr-save-confirm-body {
  display: flex;
  flex-direction: column;
  gap: 3px;
  flex: 1 1 320px;

  strong {
    font-size: 12.5px;
    color: #92400e;
  }

  span {
    font-size: 12px;
    color: #78350f;
  }
}

.gr-save-confirm-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}

.gr-export-fields {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  flex-wrap: wrap;

  label {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11.5px;
    font-weight: 600;

    &.grow {
      flex: 1 1 210px;
    }

    select,
    input[type='text'],
    input[type='search'] {
      height: 30px;
      padding: 0 9px;
      border-radius: 6px;
      border: 1px solid #93c5fd;
      background: #ffffff;
      color: #181c20;
      font: inherit;
      font-size: 12.5px;
    }
  }

  .gr-export-share {
    flex-direction: row;
    align-items: center;
    gap: 5px;
    padding-bottom: 5px;
  }
}

.gr-around {
  position: fixed;
  inset: auto;
  margin: 0;
  width: min(256px, 94vw);
  max-height: min(304px, 90dvh);
  box-sizing: border-box;
  border: 1px solid var(--gr-border);
  border-radius: 10px;
  padding: 6px;
  color: var(--gr-ink);
  box-shadow: 0 8px 30px #15234924;
  strong, small { display: block; padding: 8px; overflow-wrap: anywhere; }
  strong { border-bottom: 1px solid var(--gr-border); }
  small, span { color: var(--gr-faint); }
  button {
    width: 100%; display: flex; justify-content: space-between; cursor: pointer;
    padding: 9px; border: 0; background: transparent; font: inherit; border-radius: 5px;
    &:hover { background: var(--gr-surface-low); color: var(--gr-primary); }
  }
}

.gr-analysis-library {
  display: grid;
  gap: 6px;
  margin: 10px 0 18px;
  button {
    display: flex; justify-content: space-between; align-items: center; gap: 6px;
    text-align: left; padding: 10px; border: 1px solid var(--gr-border);
    border-radius: 6px; color: var(--gr-ink); font: inherit;
    background: var(--gr-surface); cursor: pointer;
    &:hover { color: var(--gr-primary); border-color: var(--gr-primary); }
  }
  small { color: var(--gr-faint); white-space: nowrap; }
  strong { overflow-wrap: anywhere; }
}

.gr-inspector-presets { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 8px; }

.gr-verify-menu {
  max-height: min(310px, 80dvh);
  overflow-y: auto;
  position: fixed;
  inset: auto;
  margin: 0;
  width: min(200px, 94vw);
  box-sizing: border-box;
  border: 1px solid var(--gr-border);
  border-radius: 10px;
  padding: 6px;
  color: var(--gr-ink);
  box-shadow: 0 8px 30px #15234924;
  button {
    width: 100%; display: flex; align-items: center; justify-content: space-between;
    padding: 9px; border: 0; background: transparent; font: inherit; border-radius: 5px; cursor: pointer;
    &:hover { background: var(--gr-surface-low); color: var(--gr-primary); }
    &.active { background: var(--gr-primary-tint); color: var(--gr-primary-deep); font-weight: 700; }
    &[aria-disabled='true'] { opacity: 0.5; cursor: not-allowed; }
    &:disabled { opacity: 0.48; cursor: not-allowed; }
  }
}

@container (min-width: 861px) {
  .gr-workbench.vacant .gr-center-stage { grid-column: 2 / -1; }
}

.gr-seed-quick-chip i { display: inline-block; width: 8px; height: 8px; border-radius: 50%; }

.gr-export-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;

  small {
    margin-right: auto;
    color: #1e3a8a;
    font-size: 11.5px;
  }
}

.gr-state-box {
  margin: 28px auto;
  max-width: 480px;
  padding: 24px;
  border-radius: 10px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface);
  text-align: center;

  h2 {
    margin: 0 0 8px;
    font-size: 16px;
  }

  p {
    margin: 0 0 14px;
    color: var(--gr-muted);
  }

  &.error {
    border-color: #fecaca;
  }
}

/* 2. Full-Bleed 3-Column Viewport-Locked Workbench */
.gr-workbench {
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) 312px;
  min-width: 0;
}

/* LEFT RAIL (scrollable body + pinned bottom CTA button) */
.gr-left-rail {
  background: var(--gr-surface);
  border-right: 1px solid var(--gr-border);
  display: flex;
  flex-direction: row;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  min-width: 0;
}

.gr-rail-icons {
  flex: 0 0 52px;
  width: 52px;
  display: flex;
  flex-direction: column;
  padding: 8px 0;
  border-right: 1px solid var(--gr-border);
  background: var(--gr-surface);

  .gr-left-rail.is-collapsed & {
    border-right: 0;
  }
}

.gr-rail-tablist {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.gr-rail-icon-btn {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  padding: 8px 0;
  border: 0;
  border-left: 2px solid transparent;
  background: transparent;
  color: var(--gr-muted);
  font: inherit;
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1;
  cursor: pointer;

  svg {
    display: block;
  }

  &:hover {
    color: var(--gr-primary);
    background: var(--gr-surface-low);
  }

  &.active {
    color: var(--gr-primary);
    border-left-color: var(--gr-primary);
    background: var(--gr-surface-low);
  }

  &.scenario {
    color: var(--gr-amber-ink);

    &.active {
      color: var(--gr-amber-ink);
      border-left-color: #d97706;
      background: #fef3c7;
    }
  }
}

.gr-rail-collapse {
  margin-top: auto;
  width: 100%;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: transparent;
  color: var(--gr-faint);
  cursor: pointer;

  &:hover {
    color: var(--gr-primary);
    background: var(--gr-surface-low);
  }
}

.gr-rail-panel {
  width: 268px;
  flex: 0 0 268px;
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  background: var(--gr-surface);
}

.gr-rail-panel-head {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 10px 10px 12px;
  border-bottom: 1px solid var(--gr-border);

  h2 {
    margin: 0;
    font-size: 13.5px;
    font-weight: 700;
    color: var(--gr-ink);
  }
}

.gr-rail-panel-title-wrap {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.gr-rail-panel-close {
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--gr-muted);
  cursor: pointer;

  &:hover {
    color: var(--gr-primary);
    background: var(--gr-surface-low);
  }
}

.gr-rail-scroll {
  flex: 1 1 0;
  min-height: 0;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow-y: auto;

  > * {
    flex-shrink: 0;
  }
}

.gr-lib-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--gr-border);

  &:last-child {
    border-bottom: 0;
  }
}

.gr-section-kicker {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--gr-muted);
}

.gr-lib-cards {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.gr-lib-card,
.gr-tpl-card {
  width: 100%;
  padding: 9px 10px;
  box-sizing: border-box;
  border-radius: 8px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  text-align: left;
  font: inherit;
  display: flex;
  flex-direction: column;
  gap: 4px;

  small {
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }
}

.gr-lib-card {
  cursor: pointer;

  &:hover {
    background: var(--gr-surface-low);
  }

  &.active {
    border: 1.5px solid var(--gr-primary);
    background: #f5f8ff;

    strong {
      color: var(--gr-primary-deep);
    }
  }
}

.gr-lib-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;

  strong {
    font-size: 12.5px;
    font-weight: 650;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  code,
  .gr-mini-tag {
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--gr-surface-low);
    font-family: var(--gr-mono);
    font-size: 10.5px;
    color: var(--gr-muted);
    flex: none;
  }
}

.gr-instance-gov {
  margin-top: 4px;
  padding: 8px;
  border-radius: 7px;
  background: var(--gr-surface-low);
  display: flex;
  flex-direction: column;
  gap: 6px;

  select {
    height: 30px;
    padding: 0 7px;
    border-radius: 5px;
    border: 1px solid var(--gr-border-strong);
    background: var(--gr-surface);
    font-family: var(--gr-mono);
    font-size: 11.5px;
  }
}

.gr-tpl-apply {
  margin-top: 4px;
  display: flex;
  gap: 6px;

  select {
    flex: 1;
    min-width: 0;
    height: 27px;
    padding: 0 6px;
    border-radius: 5px;
    border: 1px solid var(--gr-border-strong);
    background: var(--gr-surface);
    font-family: var(--gr-mono);
    font-size: 11px;
  }
}

/* Histogram */
.gr-hist-group {
  display: flex;
  flex-direction: column;
  gap: 6px;

  code {
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }
}

.gr-hist-bars {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.gr-hist-row {
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(56px, 0.9fr) 26px;
  align-items: center;
  gap: 7px;
  padding: 6px 8px;
  border-radius: 6px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface);
  font: inherit;
  text-align: left;
  cursor: pointer;

  &:hover {
    background: var(--gr-surface-low);
  }

  &.selected {
    border-color: var(--gr-primary);
    background: #eff6ff;
  }
}

.gr-hist-name {
  font-size: 11.5px;
  font-weight: 550;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.gr-hist-track {
  height: 6px;
  border-radius: 999px;
  background: var(--gr-surface-low);
  overflow: hidden;

  i {
    display: block;
    height: 100%;
    border-radius: 999px;
  }
}

.gr-hist-count {
  font-family: var(--gr-mono);
  font-size: 11.5px;
  text-align: right;
}

.gr-hist-actions {
  display: flex;
  flex-direction: column;
  gap: 7px;

  small {
    font-size: 11.5px;
    color: var(--gr-muted);
  }
}

.gr-hist-btns {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

/* Algorithm Form Controls */
.gr-rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;

  h2 {
    margin: 0;
    font-size: 13.5px;
    font-weight: 700;
  }

  code {
    font-family: var(--gr-mono);
    font-size: 10.5px;
    color: var(--gr-faint);
  }
}

.gr-control-group {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;

  select,
  input[type='number'] {
    width: 100%;
    height: 33px;
    padding: 0 8px;
    box-sizing: border-box;
    border-radius: 7px;
    border: 1px solid var(--gr-border-strong);
    background: var(--gr-surface);
    color: var(--gr-ink);
    font-family: var(--gr-mono);
    font-size: 12px;
  }
}

.gr-label-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.gr-label {
  font-size: 12px;
  font-weight: 550;
  color: var(--gr-muted);
}

.gr-val-pill {
  padding: 2px 7px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--gr-ink);

  &.danger {
    color: var(--gr-danger);
    background: #fef2f2;
    border-color: #fecaca;
  }
}

.gr-seg-track {
  display: grid;
  padding: 2px;
  border-radius: 7px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);

  &.two {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  &.three {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  button {
    padding: 4px 5px;
    border-radius: 5px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--gr-muted);
    font: inherit;
    font-size: 11.5px;
    font-weight: 550;
    cursor: pointer;

    &.active {
      background: var(--gr-surface);
      border-color: var(--gr-border);
      color: var(--gr-primary-deep);
      font-weight: 650;
    }
  }
}

.gr-hop-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 5px;

  button {
    height: 28px;
    border-radius: 6px;
    border: 1px solid var(--gr-border-strong);
    background: var(--gr-surface);
    color: var(--gr-muted);
    font-family: var(--gr-mono);
    font-size: 11px;
    cursor: pointer;

    &.active {
      border-color: var(--gr-primary);
      background: #eff6ff;
      color: var(--gr-primary-deep);
      font-weight: 650;
    }
  }
}

.gr-scenario-stack {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-scenario-card {
  width: 100%;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  text-align: left;
  font: inherit;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 3px;

  &.active {
    border: 1.5px solid var(--gr-primary);
    background: #f5f8ff;
  }

  .gr-sc-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  strong {
    font-size: 12px;
    font-weight: 650;
  }

  .gr-sc-check {
    width: 15px;
    height: 15px;
    border-radius: 50%;
    background: var(--gr-primary);
    color: #ffffff;
    font-size: 10px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  small {
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }
}

.gr-range {
  width: 100%;
  accent-color: var(--gr-primary);
  cursor: pointer;
}

.gr-range-ticks {
  display: flex;
  justify-content: space-between;
  font-family: var(--gr-mono);
  font-size: 10.5px;
  color: var(--gr-faint);
}

.gr-hint {
  margin: 0;
  font-size: 11.5px;
  line-height: 1.45;
  color: var(--gr-faint);
}

.gr-rail-footer {
  padding: 11px 13px;
  border-top: 1px solid var(--gr-border);
  background: #fafbfd;
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.gr-primary-btn {
  width: 100%;
  height: 35px;
  padding: 0 12px;
  border-radius: 7px;
  border: 0;
  background: var(--gr-primary);
  color: #ffffff;
  font: inherit;
  font-size: 12.5px;
  font-weight: 650;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: var(--gr-primary-deep);
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  &.compact {
    width: auto;
    height: 29px;
    font-size: 12px;
  }

  &.sandbox {
    background: #b45309;

    &:hover:not(:disabled) {
      background: #92400e;
    }
  }
}

.gr-sandbox-rail-box {
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 10px;
  border-radius: 8px;
  border: 1px dashed #d97706;
  background: #fffdf5;
}

.gr-sandbox-tag {
  padding: 2px 7px;
  border-radius: 4px;
  border: 1px dashed #d97706;
  background: #fef3c7;
  color: #92400e;
  font-size: 10.5px;
  font-weight: 700;
  white-space: nowrap;
}

.gr-shock-preview-line {
  width: 100%;
  text-align: right;
  font-weight: 650;
  color: #92400e;
}

.gr-rail-caption {
  text-align: center;
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-faint);
}

/* CENTER STAGE (Upper Fixed-Flex Graph Canvas + Draggable Split Handle + Fixed-Height Scrollable Table) */
.gr-center-stage {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  min-width: 0;
  background: var(--gr-bg);
}

.gr-canvas-area {
  position: relative;
  flex: 1 1 0;
  min-height: 170px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background-color: var(--gr-bg);
  background-image: radial-gradient(#cfd7e3 1px, transparent 1px);
  background-size: 16px 16px;
  box-sizing: border-box;

  &.is-sandbox {
    background-color: #fdfaf2;
    outline: 2px dashed #d97706;
    outline-offset: -3px;
  }
}

.gr-sandbox-banner {
  padding: 6px 12px;
  background: #fffbeb;
  border-bottom: 1px dashed #d97706;
  color: #945406;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 12px;
}

.gr-sandbox-banner-text {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  min-width: 0;

  strong {
    font-weight: 700;
    color: #78350f;
  }
}

.gr-sandbox-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #d97706;
  flex: none;
}

.gr-sandbox-banner-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.gr-sandbox-mini-btn {
  height: 24px;
  padding: 0 9px;
  border-radius: 5px;
  border: 1px solid #f59e0b;
  background: #ffffff;
  color: #92400e;
  font: inherit;
  font-size: 11.5px;
  font-weight: 650;
  cursor: pointer;
  white-space: nowrap;

  &:hover {
    background: #fef3c7;
  }

  &.exit {
    border-color: #d97706;
    background: #fef3c7;
    color: #78350f;
  }
}

.gr-canvas-toolbar {
  padding: 6px 12px 4px;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: nowrap;
  overflow-x: auto;
  container: gr-toolbar / inline-size;
}

.gr-canvas-edit-group,
.gr-canvas-view-group,
.gr-canvas-scenario-group {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  flex-wrap: nowrap;
  flex-shrink: 0;
}

.gr-canvas-scenario-group {
  margin-left: auto;
  position: sticky;
  right: 0;
  padding-left: 8px;
  background: var(--gr-bg);
}

.gr-verify-fold-group {
  display: none;
  flex-shrink: 0;
}

.gr-add-icon {
  display: none;
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
}

.gr-verify-group {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  flex-wrap: nowrap;
  flex-shrink: 0;
}

.gr-tool-pill.verify {
  max-width: 112px;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 0 9px;

  &[aria-disabled='true'] {
    opacity: 0.5;
    cursor: not-allowed;
  }

  &.active {
    background: var(--gr-primary-tint);
    border-color: #93c5fd;
    color: var(--gr-primary-deep);
    font-weight: 700;
  }
}

.gr-tool-pill.verify-fold {
  padding: 0 9px;

  &.active {
    background: var(--gr-primary-tint);
    border-color: #93c5fd;
    color: var(--gr-primary-deep);
    font-weight: 700;
  }
}

@container gr-toolbar (max-width: 760px) {
  .gr-verify-group:has(button:nth-child(4)) {
    display: none;
    + .gr-verify-fold-group { display: flex; }
  }
}

@container gr-toolbar (max-width: 616px) {
  .gr-verify-group {
    display: none;
  }

  .gr-verify-fold-group {
    display: flex;
  }
}

@container gr-toolbar (max-width: 436px) {
  .gr-primary-btn.compact.gr-add-btn {
    position: relative;
    width: 29px;
    min-width: 29px;
    flex-shrink: 0;
    padding: 0;
  }

  .gr-canvas-toolbar .gr-undo-group button {
    min-width: 28px;
    padding: 0 6px;
  }

  .gr-canvas-toolbar .gr-tool-pill.verify-fold {
    padding: 0 6px;
  }

  .gr-add-icon {
    display: block;
  }

  .gr-add-label {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    clip-path: inset(50%);
    white-space: nowrap;
    border: 0;
  }
}

.gr-toolbar-count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid var(--gr-border);
  color: var(--gr-muted);
  font-size: 11.5px;
  white-space: nowrap;

  em {
    font-style: normal;
    color: var(--gr-amber-ink);
    font-weight: 700;
  }
}

.gr-verify-hint {
  margin: 0 12px 2px;
  padding: 4px 10px;
  border-radius: 5px;
  background: var(--gr-amber-tint);
  border: 1px solid #fcd34d;
  color: var(--gr-amber-ink);
  font-size: 12px;
  line-height: 1.4;
}

.gr-param-bar {
  margin: 0 12px 6px;
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid var(--gr-border);
  background: rgba(255, 255, 255, 0.94);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-pb-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
}

.gr-param-bar:has(.gr-pb-path) {
  container: path-bar / inline-size;
}

.gr-pb-path {
  flex-wrap: nowrap;
  gap: 8px;

  .gr-pb-group, .gr-pb-icon {
    flex: none;
    flex-wrap: nowrap;
  }

  .gr-pb-field {
    min-width: 0;
    flex: 1 1 0;
    max-width: 260px;
  }

  .gr-pb-combo {
    min-width: 0;
    flex: 1;
    input { width: 100%; min-width: 0; text-overflow: ellipsis; }
  }

  .gr-path-compact {
    display: none;
    height: 26px;
    padding-left: 7px;
    border: 1px solid var(--gr-border-strong);
    border-radius: 5px;
    font: inherit;
    font-size: 12px;
    cursor: pointer;
  }
}

@container path-bar (max-width: 965px) {
  .gr-pb-path {
    gap: 6px;
    .gr-path-steps { display: none; }
    .gr-path-compact:not(.gr-path-scope-select) { display: block; }
  }
}

@container path-bar (max-width: 730px) {
  .gr-pb-path {
    .gr-path-scope { display: none; }
    .gr-path-scope-select { display: block; }
  }
}

@container path-bar (max-width: 570px) {
  .gr-pb-path {
    flex-wrap: wrap;
    gap: 6px 4px;
    .gr-pb-field { flex-basis: calc(50% - 18px); max-width: none; }
  }
}

.gr-pb-field {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--gr-muted);

  &.narrow input,
  &.narrow select {
    width: 92px;
  }

  select,
  input {
    height: 26px;
    padding: 0 7px;
    border-radius: 5px;
    border: 1px solid var(--gr-border-strong);
    background: #ffffff;
    font: inherit;
    font-size: 12px;
    color: var(--gr-ink);
  }
}

.gr-pb-label {
  color: var(--gr-faint);
  font-size: 11.5px;
  white-space: nowrap;
}

.gr-pb-seed-chips {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
}

.gr-pb-seed-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 4px 2px 7px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--gr-ink);
}

.gr-pb-seed-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  padding: 0;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--gr-faint);
  font-size: 12px;
  line-height: 1;
  cursor: pointer;

  &:hover {
    background: var(--gr-border);
    color: var(--gr-ink);
  }
}

.gr-pb-combo {
  position: relative;
  display: inline-flex;

  input {
    width: 168px;
  }
}

.gr-pb-number {
  width: 68px;
}

.gr-pb-listbox {
  position: absolute;
  z-index: 40;
  top: calc(100% + 3px);
  left: 0;
  min-width: 100%;
  max-height: 220px;
  overflow-y: auto;
  margin: 0;
  padding: 4px;
  list-style: none;
  border-radius: 7px;
  border: 1px solid var(--gr-border-strong);
  background: #ffffff;
  box-shadow: 0 12px 34px rgba(18, 32, 62, 0.18);

  li {
    padding: 5px 8px;
    border-radius: 5px;
    font-size: 12px;
    color: var(--gr-ink);
    cursor: pointer;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;

    &.active,
    &:hover {
      background: var(--gr-primary-tint);
    }
  }
}

.gr-pb-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}

.gr-pb-chip {
  height: 24px;
  min-width: 24px;
  padding: 0 8px;
  border-radius: 5px;
  border: 1px solid var(--gr-border-strong);
  background: #ffffff;
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  &.active {
    background: var(--gr-primary-tint);
    border-color: #93c5fd;
    color: var(--gr-primary-deep);
  }

  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
}

.gr-pb-relations {
  max-width: 100%;
}

.gr-pb-rel {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11.5px;
  color: var(--gr-muted);
  cursor: pointer;

  input {
    accent-color: var(--gr-primary);
  }
}

.gr-pb-picking {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 8px;
  border-radius: 5px;
  background: var(--gr-primary-tint);
  color: var(--gr-primary-deep);
  font-size: 12px;

  &.is-idle {
    padding: 0;
    gap: 0;
    background: transparent;
  }
}

.gr-pb-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.gr-pb-expand-actions {
  margin-left: auto;
}

.gr-pb-dirty {
  font-size: 11.5px;
  color: var(--gr-amber-ink);
  font-weight: 600;
}

.gr-pb-trunc {
  font-size: 11.5px;
  color: var(--gr-amber-ink);
  font-weight: 600;
}

.gr-pb-btn {
  height: 26px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: #ffffff;
  color: var(--gr-ink);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: #eff6ff;
    border-color: #93c5fd;
  }

  &:disabled {
    opacity: 0.48;
    cursor: not-allowed;
  }

  &.primary {
    background: var(--gr-emerald-tint);
    border-color: rgba(0, 98, 67, 0.3);
    color: var(--gr-emerald);
  }
}

.gr-pb-icon {
  height: 26px;
  width: 28px;
  border-radius: 5px;
  border: 1px solid var(--gr-border-strong);
  background: #ffffff;
  color: var(--gr-ink);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}

.gr-tool-pill {
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: rgba(255, 255, 255, 0.96);
  color: var(--gr-ink);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: #eff6ff;
    border-color: #93c5fd;
  }

  &:disabled {
    opacity: 0.48;
    cursor: not-allowed;
  }

  &.accent {
    color: var(--gr-primary-deep);
    border-color: #93c5fd;
  }

  &.merge {
    background: var(--gr-emerald-tint);
    border-color: rgba(0, 98, 67, 0.3);
    color: var(--gr-emerald);
  }

  &.danger-hover:hover:not(:disabled) {
    background: #fef2f2;
    border-color: #fca5a5;
    color: var(--gr-danger);
  }

  &.scenario {
    border-color: #f59e0b;
    background: var(--gr-amber-tint);
    color: var(--gr-amber-ink);
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    gap: 5px;

    &:hover:not(:disabled) {
      background: #fef3c7;
      border-color: #d97706;
    }

    &[aria-pressed='true'] {
      background: #fde68a;
      border-color: #d97706;
    }

    &[aria-disabled='true'] {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }
}

.gr-scenario-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 999px;
  background: #d97706;
  color: #ffffff;
  font-family: var(--gr-mono);
  font-size: 10px;
  font-weight: 700;
}

.gr-undo-group {
  display: inline-flex;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: rgba(255, 255, 255, 0.96);
  overflow: hidden;

  button {
    height: 26px;
    min-width: 32px;
    padding: 0 8px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 0;
    border-right: 1px solid var(--gr-border);
    background: transparent;
    color: var(--gr-ink);
    font: inherit;
    font-size: 13px;
    cursor: pointer;
    white-space: nowrap;

    svg {
      width: 15px;
      height: 15px;
      fill: none;
      stroke: currentColor;
      stroke-width: 1.8;
      stroke-linecap: round;
      stroke-linejoin: round;
    }

    &:last-child {
      border-right: 0;
    }

    &:disabled {
      opacity: 0.42;
      cursor: not-allowed;
    }
  }
}

.gr-stats-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  padding: 4px 10px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.96);
  border: 1px solid var(--gr-border-strong);
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-muted);

  strong {
    color: var(--gr-ink);
  }

  i {
    font-style: normal;
    color: #cbd5e1;
  }

  .breach-stat {
    color: var(--gr-danger);
    font-weight: 650;

    strong {
      color: var(--gr-danger);
    }
  }

  .trunc-stat {
    color: #b45309;
    font-weight: 650;
  }
}

.gr-view-toggle {
  display: inline-flex;
  padding: 0;
  border-radius: 6px;
  background: var(--gr-surface);
  border: 1px solid var(--gr-border-strong);
  overflow: hidden;

  button {
    width: 28px;
    height: 26px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border-radius: 0;
    border: 0;
    background: transparent;
    color: var(--gr-muted);
    font: inherit;
    cursor: pointer;

    svg {
      width: 14px;
      height: 14px;
    }

    svg rect,
    svg path {
      fill: none;
      stroke: currentColor;
      stroke-width: 1.5;
      stroke-linecap: round;
      stroke-linejoin: round;
    }

    &.active {
      background: #eff6ff;
      color: var(--gr-primary-deep);
      font-weight: 650;
    }
  }
}

.gr-risk-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding: 0 9px;
  border-radius: 6px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  color: var(--gr-muted);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  i {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #94a3b8;
  }

  &.active {
    border-color: #f5c2c7;
    background: #fff8f8;
    color: var(--gr-ink);

    i {
      background: var(--gr-danger);
    }
  }
}

.gr-zoom-pill {
  display: inline-flex;
  border-radius: 6px;
  background: var(--gr-surface);
  border: 1px solid var(--gr-border-strong);
  overflow: hidden;

  button {
    padding: 3px 7px;
    border: 0;
    border-right: 1px solid var(--gr-border);
    background: transparent;
    color: var(--gr-ink);
    font-family: var(--gr-mono);
    font-size: 11px;
    cursor: pointer;

    &:last-child {
      border-right: 0;
    }
  }
}

.gr-bulk-bar {
  align-self: center;
  margin: 6px auto 0;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: calc(100% - 24px);
  padding: 5px 8px 5px 12px;
  border-radius: 8px;
  background: var(--gr-surface);
  border: 1px solid var(--gr-border);
  box-shadow: 0 6px 20px rgba(15, 23, 42, 0.18);
  font-size: 12px;
  color: var(--gr-ink);
  white-space: nowrap;
}

.gr-bulk-count {
  font-weight: 650;
  color: var(--gr-primary-deep);
}

.gr-bulk-btn {
  height: 24px;
  padding: 0 9px;
  border-radius: 5px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface-low);
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  &:hover {
    background: var(--gr-primary-tint);
    border-color: var(--gr-primary);
    color: var(--gr-primary-deep);
  }
}

.gr-bulk-close {
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--gr-muted);
  font: inherit;
  font-size: 15px;
  line-height: 1;
  cursor: pointer;

  &:hover {
    background: var(--gr-surface-low);
    color: var(--gr-ink);
  }
}

.gr-canvas-warnings {
  margin: 6px 12px 0;
  padding: 6px 10px;
  border-radius: 6px;
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #92400e;
  font-size: 11.5px;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.gr-svg-scroll {
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: grab;
  user-select: none;
  touch-action: none;

  &.panning {
    cursor: grabbing;
  }

  &.node-dragging {
    cursor: move;
  }

  &.is-picking {
    cursor: crosshair;
  }
}

.gr-svg {
  display: block;
  width: 100%;
  height: 100%;
}

.gr-edge-group.dimmed,
.gr-node-card.dimmed {
  opacity: 0.25;
}

.gr-edge-pill-bg {
  fill: #ffffff;
  stroke-width: 1;
}

.gr-edge-pill-text {
  font-family: var(--gr-mono);
  font-size: 10.5px;
  font-weight: 600;
}

.gr-node-card {
  cursor: grab;

  &.dragging {
    cursor: grabbing;
  }

  &:focus-visible {
    outline: none;

    .gr-node-rect {
      stroke: var(--gr-primary);
      stroke-width: 2.4;
    }
  }
}

.gr-node-rect {
  fill: #ffffff;
}

.gr-node-title {
  font-size: 12.5px;
  font-weight: 650;
  fill: var(--gr-ink);
}

.gr-node-subtitle {
  font-size: 10.5px;
  font-weight: 500;
  fill: var(--gr-faint);
}

.gr-node-status-text {
  font-family: var(--gr-mono);
  font-size: 10px;
  font-weight: 700;
}

.gr-node-table-scroll {
  flex: 1;
  overflow: auto;
  margin: 8px 12px;
  background: var(--gr-surface);
  border: 1px solid var(--gr-border);
  border-radius: 8px;
}

.gr-legend-bar {
  margin: 0 12px 9px;
  padding: 5px 12px;
  border-radius: 7px;
  background: rgba(255, 255, 255, 0.95);
  border: 1px solid var(--gr-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 11.5px;
  color: var(--gr-muted);
}

.gr-legend-items {
  display: flex;
  align-items: center;
  gap: 13px;
  flex-wrap: wrap;
}

.gr-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;

  .dot {
    width: 9px;
    height: 9px;
    border-radius: 2px;
    display: inline-block;
  }

  .line {
    width: 15px;
    display: inline-block;

    &.dashed {
      border-top: 2px dashed var(--gr-danger);
    }

    &.solid {
      border-top: 2px solid #2563eb;
    }
  }
}

.gr-legend-tip {
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-faint);
}

.gr-legend-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-left: auto;
}

.gr-legend-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.gr-legend-section {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--gr-border);

  &:last-child {
    border-bottom: 0;
    padding-bottom: 0;
  }
}

.gr-legend-rows {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-legend-row {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: var(--gr-ink);

  code {
    margin-left: auto;
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }

  .dot {
    width: 9px;
    height: 9px;
    border-radius: 2px;
    display: inline-block;
    flex: none;
  }

  .line {
    width: 18px;
    display: inline-block;
    flex: none;

    &.dashed {
      border-top: 2px dashed var(--gr-danger);
    }

    &.solid {
      border-top: 2px solid #2563eb;
    }
  }

  .marker {
    width: 9px;
    height: 9px;
    display: inline-block;
    flex: none;
    border-radius: 50%;

    &.risk {
      background: var(--gr-danger);
    }

    &.note {
      background: #fcd34d;
      border-radius: 2px;
    }

    &.pending {
      background: transparent;
      border: 1.5px dashed var(--gr-amber);
      border-radius: 2px;
    }
  }
}

/* Draggable Horizontal Split Resizer */
.gr-split-resizer {
  flex: none;
  height: 24px;
  padding: 0 12px;
  background: var(--gr-surface-low);
  border-top: 1px solid var(--gr-border);
  border-bottom: 1px solid var(--gr-border);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: row-resize;
  user-select: none;
  touch-action: none;
  position: relative;

  &:hover,
  &.resizing {
    background: #e8f0fe;
    border-color: #93c5fd;

    .gr-split-grip {
      background: var(--gr-primary);
    }
  }
}

.gr-split-grip {
  width: 36px;
  height: 3.5px;
  border-radius: 999px;
  background: #94a3b8;
  transition: background 0.15s ease;
}

.gr-split-hint {
  font-size: 10.5px;
  color: var(--gr-faint);
  pointer-events: none;
}

.gr-split-collapse-btn {
  position: absolute;
  right: 10px;
  height: 20px;
  padding: 0 7px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--gr-muted);
  font: inherit;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;

  &:hover {
    color: var(--gr-primary-deep);
    background: rgba(33, 86, 194, 0.08);
  }
}

/* Bottom Fixed-Height Scrollable Saved Scenarios & Evidence Panel */
.gr-results {
  flex: none;
  height: var(--gr-results-h, 224px);
  min-height: 0;
  overflow: hidden;
  background: var(--gr-surface);
  display: flex;
  flex-direction: column;

  &.collapsed {
    height: 0;
    border-top: 0;

    .gr-results-body,
    .gr-scenarios-strip,
    .gr-cycle-alert {
      display: none;
    }
  }

  &.sandbox-results {
    border-top: 1px dashed #d97706;
  }
}

.gr-scenarios-strip {
  padding: 8px 14px;
  border-bottom: 1px solid var(--gr-border);
  background: #f8fafc;
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.gr-scenarios-label {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--gr-muted);
}

.gr-scenario-pill-group {
  display: inline-flex;
  align-items: center;
  height: 26px;
  border-radius: 999px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  overflow: hidden;

  &:hover {
    border-color: var(--gr-primary);
  }

  &.active {
    background: var(--gr-primary);
    border-color: var(--gr-primary);
  }
}

.gr-scenario-pill {
  display: inline-flex;
  align-items: center;
  height: 100%;
  padding: 0 9px;
  border: none;
  background: transparent;
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;

  &.active {
    color: #ffffff;
  }
}

.gr-scenario-remove-btn {
  height: 100%;
  padding: 0 7px 0 3px;
  border: none;
  background: transparent;
  color: inherit;
  opacity: 0.75;
  cursor: pointer;
  font: inherit;
  font-size: 12px;

  .gr-scenario-pill-group.active & {
    color: #ffffff;
  }

  &:hover {
    opacity: 1;
  }
}

.gr-scenario-add-btn {
  height: 26px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px dashed #93c5fd;
  background: #eff6ff;
  color: var(--gr-primary-deep);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;

  &.update {
    border-style: solid;
    border-color: #fcd34d;
    background: #fffbeb;
    color: #92400e;
  }
}

.gr-scen-subtag {
  margin-left: 5px;
  padding: 0 5px;
  border-radius: 999px;
  font-style: normal;
  font-size: 10px;
  font-weight: 650;
  line-height: 1.45;

  &.act {
    background: rgba(16, 185, 129, 0.16);
    color: #065f46;
  }

  &.stale {
    background: rgba(217, 119, 6, 0.18);
    color: #92400e;
  }

  .gr-scenario-pill.active & {
    background: rgba(255, 255, 255, 0.22);
    color: #ffffff;
  }
}

.gr-save-all-scenarios-btn {
  margin-left: auto;
}

.gr-node-card.is-preview {
  .gr-node-rect {
    fill: #f8fbff;
  }
}

.gr-node-preview-tag {
  pointer-events: none;

  rect {
    fill: #eff6ff;
    stroke: #93c5fd;
    stroke-width: 1;
    stroke-dasharray: 2.5, 1.5;
  }

  text {
    font-size: 9.5px;
    font-weight: 700;
    fill: #1d4ed8;
  }
}

.gr-inline-preview-pill {
  margin-left: 6px;
}

.gr-meta-pill.scope-pill {
  background: #eff6ff;
  border-color: #bfdbfe;
  color: var(--gr-primary-deep);
}

.gr-three-stage-panel {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.gr-stage-card {
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface);
  display: flex;
  flex-direction: column;
  gap: 5px;

  &.tone-danger {
    border-color: #fca5a5;
    background: #fffafa;
  }

  &.tone-safe {
    border-color: #6ee7b7;
    background: #f3fcf8;
  }

  &.pending {
    border-style: dashed;
    background: var(--gr-surface-low);
  }
}

.gr-stage-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.gr-stage-step {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--gr-muted);
}

.gr-stage-kpi {
  display: flex;
  align-items: baseline;
  gap: 7px;
  flex-wrap: wrap;

  strong {
    font-family: var(--gr-mono);
    font-size: 15px;
    font-weight: 750;
    color: var(--gr-ink);
  }

  small {
    font-family: var(--gr-mono);
    font-size: 11px;
    font-weight: 700;

    &.delta-up {
      color: var(--gr-danger);
    }

    &.delta-down {
      color: var(--gr-emerald);
    }
  }
}

.gr-stage-sub {
  margin: 0;
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-faint);
  line-height: 1.45;
}

@container (max-width: 760px) {
  .gr-three-stage-panel {
    grid-template-columns: minmax(0, 1fr);
  }
}

.gr-cycle-alert {
  padding: 8px 14px;
  background: #fff1f0;
  border-bottom: 1px solid #fecaca;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.gr-cycle-alert-text {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 12.5px;
  color: #93000a;

  code {
    font-family: var(--gr-mono);
    font-weight: 700;
  }
}

.gr-solid-danger-tag {
  padding: 2px 8px;
  border-radius: 4px;
  background: var(--gr-danger);
  color: #ffffff;
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 650;
}

.gr-results-body {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  padding: 10px 14px 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;

  > * {
    flex-shrink: 0;
  }
}

.gr-results-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;

  h3 {
    margin: 0;
    font-size: 13.5px;
    font-weight: 700;
  }

  small {
    display: block;
    margin-top: 2px;
    font-size: 11.5px;
    color: var(--gr-faint);
  }
}

.gr-head-actions,
.gr-title-inline,
.gr-metric-badges {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.gr-meta-pill {
  padding: 2px 8px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--gr-muted);

  &.warn {
    background: #fffbeb;
    border-color: #fde68a;
    color: #92400e;
  }
}

.gr-empty-note {
  margin: 0;
  padding: 16px;
  border-radius: 7px;
  background: var(--gr-surface-low);
  color: var(--gr-faint);
  font-size: 12px;
  text-align: center;
}

.gr-empty-canvas {
  padding: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: default;
}

.gr-empty-card {
  max-width: 420px;
  padding: 28px 20px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.96);
  border: 1px solid var(--gr-border);
  box-shadow: 0 6px 20px rgba(15, 23, 42, 0.04);
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 12px;

  h3 {
    margin: 0;
    font-size: 19px;
    font-weight: 700;
    color: var(--gr-ink);
  }

  p {
    margin: 0;
    font-size: 12.5px;
    line-height: 1.55;
    color: var(--gr-muted);
  }
}

.gr-empty-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  flex-wrap: wrap;
}

.gr-empty-seeds {
  padding-top: 10px;
  border-top: 1px solid var(--gr-border);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: 11.5px;
  color: var(--gr-faint);
}

.gr-seed-quick-chip {
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface-low);
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;

  &:hover {
    border-color: var(--gr-primary);
    background: #eff6ff;
    color: var(--gr-primary-deep);
  }
}

.gr-card-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.gr-result-card {
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface);

  &.clickable {
    cursor: pointer;

    &:hover {
      border-color: #93c5fd;
    }
  }

  &.warn-border {
    border-left: 3px solid #d97706;
  }

  &.active {
    border-color: var(--gr-primary);
    background: #f8faff;
  }
}

.gr-result-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 7px;
}

.gr-chain-flow {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  font-size: 12px;
  line-height: 1.6;
}

.gr-chain-node {
  padding: 2px 7px;
  border-radius: 5px;
  background: var(--gr-surface-low);
  border: 1px solid var(--gr-border);
  font-family: var(--gr-mono);
  font-size: 11.5px;
  color: var(--gr-ink);
  cursor: pointer;

  &:hover {
    border-color: var(--gr-primary);
    color: var(--gr-primary);
  }
}

.gr-chain-arrow {
  color: var(--gr-faint);
  font-size: 11px;

  &.warn {
    color: #b45309;
    font-weight: 600;
  }
}

.gr-card-summary {
  margin: 6px 0 0;
  font-size: 11.5px;
  color: var(--gr-muted);
}

/* Evidence Data Tables */
.gr-table-box {
  overflow-x: auto;
  border: 1px solid var(--gr-border);
  border-radius: 8px;
}

.gr-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;

  th,
  td {
    padding: 8px 10px;
    border-bottom: 1px solid var(--gr-border);
    text-align: left;
    vertical-align: middle;
  }

  th {
    background: var(--gr-surface-low);
    font-family: var(--gr-mono);
    font-size: 11px;
    font-weight: 600;
    color: var(--gr-muted);
    white-space: nowrap;
  }

  th.num,
  td.num {
    text-align: right;
    white-space: nowrap;
  }

  td.mono,
  .mono {
    font-family: var(--gr-mono);
  }

  tbody tr {
    cursor: pointer;

    &:hover {
      background: var(--gr-surface-low);
    }

    &.selected,
    &.highlight {
      background: #f3f7ff;
    }

    &.danger {
      background: #fff9f9;
    }

    &:last-child td {
      border-bottom: 0;
    }
  }

  .pk-code,
  .path-code {
    display: inline-block;
    margin-left: 5px;
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--gr-surface-low);
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-muted);
  }

  .facility-code {
    font-family: var(--gr-mono);
    color: #7c3aed;
    margin-right: 6px;
  }

  .sub-name {
    color: var(--gr-muted);
    font-size: 11.5px;
  }

  .crimson-num {
    color: var(--gr-danger);
    font-weight: 700;
  }

  .primary-num {
    color: var(--gr-primary-deep);
  }

  .bps-sub {
    display: block;
    font-size: 10.5px;
    color: var(--gr-faint);
  }
}

.gr-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 650;
  white-space: nowrap;

  &.danger {
    background: var(--gr-danger-tint);
    color: #93000a;
  }

  &.warn {
    background: #fef3c7;
    color: #92400e;
  }

  &.safe {
    background: var(--gr-emerald-tint);
    color: var(--gr-emerald);
  }

  &.controller {
    background: var(--gr-primary-tint);
    color: #00174b;
  }

  &.muted {
    background: var(--gr-surface-low);
    color: var(--gr-faint);
  }
}

.gr-formula-list {
  margin: 0;
  padding-left: 15px;
  font-size: 11.5px;
  line-height: 1.5;
}

.gr-node-link {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--gr-ink);
  font: inherit;
  cursor: pointer;
  text-align: left;

  &:hover {
    color: var(--gr-primary);
    text-decoration: underline;
  }
}

/* RIGHT RAIL (independent internal scroll) */
.gr-right-rail {
  background: var(--gr-surface);
  border-left: 1px solid var(--gr-border);
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow-y: auto;
  min-width: 0;
}

.gr-inspector-top {
  padding: 13px 14px;
  border-bottom: 1px solid var(--gr-border);
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.gr-inspector-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.gr-inspector-id-group,
.gr-inspector-top-tools {
  display: flex;
  align-items: center;
  gap: 6px;
}

.gr-inspector-code {
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-faint);
}

.gr-evidence-btn {
  height: 25px;
  padding: 0 8px;
  border-radius: 5px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface);
  color: var(--gr-muted);
  font: inherit;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    background: var(--gr-surface-low);
    color: var(--gr-ink);
  }
}

.gr-close-rail-btn {
  width: 25px;
  height: 25px;
  border-radius: 5px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--gr-faint);
  font-size: 16px;
  line-height: 1;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;

  &:hover {
    background: var(--gr-surface-low);
    color: var(--gr-ink);
  }
}

.gr-semantic-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px;
  border-radius: 5px;
  background: var(--sem-bg, #eff6ff);
  color: var(--sem-color, #2563eb);
  font-family: var(--gr-mono);
  font-size: 11px;
  font-weight: 650;

  i {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--sem-color, #2563eb);
  }
}

.gr-live-pill {
  padding: 2px 7px;
  border-radius: 4px;
  background: var(--gr-emerald-tint);
  color: var(--gr-emerald);
  font-size: 11px;
  font-weight: 650;
}

.gr-inspector-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  a { flex: none; color: var(--gr-primary-deep); text-decoration: none; font-size: 12px; }
  a:hover { text-decoration: underline; }
}

.gr-inspector-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.35;
  overflow-wrap: anywhere;
}

.gr-inspector-btns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;

  &.single {
    grid-template-columns: minmax(0, 1fr);
  }
}

.gr-mini-btn {
  height: 30px;
  padding: 0 6px;
  border-radius: 7px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface-low);
  color: var(--gr-ink);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    border-color: #93c5fd;
    background: #eff6ff;
  }

  &.accent {
    background: #eff6ff;
    border-color: #bfdbfe;
    color: var(--gr-primary-deep);
  }

  &.accent-fill {
    background: var(--gr-primary);
    border-color: var(--gr-primary);
    color: #ffffff;
  }
}

.gr-inspector-block {
  padding: 12px 14px;
  border-bottom: 1px solid var(--gr-border);
  display: flex;
  flex-direction: column;
  gap: 8px;

  &.sandbox-impact-box {
    margin: 10px 12px 2px;
    padding: 11px 12px;
    border-radius: 8px;
    border: 1.5px dashed #d97706;
    background: #fffbeb;
  }
}

.gr-sandbox-handoff-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 30px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid #d97706;
  background: #ffffff;
  color: #92400e;
  font-size: 11.5px;
  font-weight: 700;
  text-decoration: none;

  &:hover {
    background: #fef3c7;
  }
}

.gr-accordion-head {
  width: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--gr-ink);
  font: inherit;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  cursor: pointer;

  span {
    font-size: 12.5px;
    font-weight: 700;
  }

  code {
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }
}

.gr-rule-disclosure {
  border-radius: 7px;
  border: 1px solid var(--gr-border-strong);
  background: var(--gr-surface-low);
  overflow: hidden;

  &.tone-violation {
    border-color: #f3b5ba;
    background: #fff8f8;
  }

  &.tone-missing_evidence {
    border-color: #fcd34d;
    background: #fffdf4;
  }
}

.gr-rule-summary-btn {
  width: 100%;
  padding: 8px 10px;
  border: 0;
  background: transparent;
  color: var(--gr-ink);
  font: inherit;
  text-align: left;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.gr-rule-summary-main {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;

  strong {
    font-size: 12px;
    font-weight: 650;
    line-height: 1.35;
  }
}

.gr-rule-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--gr-danger);
  flex: none;

  .tone-missing_evidence & {
    background: #d97706;
  }
}

.gr-rule-summary-meta {
  display: flex;
  align-items: center;
  gap: 5px;
  flex: none;
}

.gr-chevron {
  font-size: 11px;
  color: var(--gr-faint);
}

.gr-rule-collapsed-hint {
  padding: 0 10px 8px 23px;
  font-size: 11px;
  color: var(--gr-faint);
  cursor: pointer;
}

.gr-rule-expanded-body {
  padding: 8px 10px 10px;
  border-top: 1px solid rgba(181, 46, 55, 0.14);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-rule-detail-item {
  display: flex;
  flex-direction: column;
  gap: 2px;

  strong {
    font-size: 11.5px;
  }

  p {
    margin: 0;
    font-size: 11.5px;
    line-height: 1.5;
    color: var(--gr-muted);
  }
}

.gr-rule-sim-tip {
  padding-top: 2px;
}

.gr-handoff-outline-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 30px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid #b7ccf8;
  background: var(--gr-primary-tint);
  color: var(--gr-primary-deep);
  font-size: 11.5px;
  font-weight: 650;
  text-decoration: none;

  &:hover {
    background: #d8e5ff;
  }
}

.gr-note-summary-card {
  padding: 7px 10px;
  border-radius: 6px;
  border: 1px solid #fde68a;
  background: #fffdf4;
  color: #78350f;
  font-size: 12px;
  line-height: 1.45;
  cursor: pointer;

  &:hover {
    background: #fef9c3;
  }
}

.gr-block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;

  h3 {
    margin: 0;
    font-size: 12.5px;
    font-weight: 700;
  }

  code {
    font-family: var(--gr-mono);
    font-size: 11px;
    color: var(--gr-faint);
  }
}

.gr-note-textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 7px 9px;
  border-radius: 6px;
  border: 1px solid #fde047;
  background: #fefce8;
  color: #422006;
  font: inherit;
  font-size: 12px;
  resize: vertical;
}

.gr-note-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

.gr-unmerged-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-unmerged-card {
  padding: 7px 9px;
  border-radius: 7px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface-low);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;

  strong {
    display: block;
    font-size: 12px;
  }

  small {
    display: block;
    font-family: var(--gr-mono);
    font-size: 10.5px;
    color: var(--gr-faint);
  }
}

.gr-kv-table {
  margin: 0;
  display: flex;
  flex-direction: column;
}

.gr-kv-row {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 10px;
  padding: 6px 0;
  border-bottom: 1px solid var(--gr-surface-low);

  &:last-child {
    border-bottom: 0;
  }

  dt {
    font-size: 12px;
    color: var(--gr-muted);
    min-width: 0;
  }

  dd {
    margin: 0;
    font-family: var(--gr-mono);
    font-size: 12px;
    font-weight: 600;
    color: var(--gr-ink);
    text-align: right;
    overflow-wrap: anywhere;
  }
}

.gr-edge-cards {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.gr-edge-card {
  padding: 7px 9px;
  border-radius: 7px;
  border: 1px solid var(--gr-border);
  background: var(--gr-surface-low);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 3px;

  &:hover {
    border-color: var(--gr-primary);
  }
}

.gr-edge-card-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.gr-edge-card-title {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;

  .dir-tag {
    padding: 1px 5px;
    border-radius: 4px;
    background: var(--gr-surface);
    border: 1px solid var(--gr-border);
    font-family: var(--gr-mono);
    font-size: 10px;
    color: var(--gr-muted);
  }

  strong {
    font-size: 12px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

.gr-edge-metric {
  font-family: var(--gr-mono);
  font-size: 11.5px;
  font-weight: 650;
}

.gr-edge-endpoints {
  font-family: var(--gr-mono);
  font-size: 11px;
  color: var(--gr-faint);
}


/* Dark Theme Adaptation */
html[data-theme='dark'] .gr-page {
  --gr-bg: #0f172a;
  --gr-surface: #1e293b;
  --gr-surface-low: #162032;
  --gr-border: #334155;
  --gr-border-strong: #475569;
  --gr-ink: #f8fafc;
  --gr-muted: #cbd5e1;
  --gr-faint: #94a3b8;
  --gr-primary: #3b82f6;
  --gr-primary-deep: #93c5fd;
  --gr-primary-tint: rgba(59, 130, 246, 0.18);
  --gr-danger: #f87171;
  --gr-danger-tint: rgba(239, 68, 68, 0.2);
  --gr-amber: #f59e0b;
  --gr-amber-ink: #fcd34d;
  --gr-amber-tint: rgba(245, 158, 11, 0.16);
  --gr-emerald: #34d399;
  --gr-emerald-tint: rgba(16, 185, 129, 0.18);
  color-scheme: dark;

  .gr-scenarios-strip {
    background: #162032;
  }

  .gr-stage-card.tone-danger {
    border-color: rgba(248, 113, 113, 0.45);
    background: rgba(127, 29, 29, 0.22);
  }

  .gr-stage-card.tone-safe {
    border-color: rgba(52, 211, 153, 0.45);
    background: rgba(6, 78, 59, 0.22);
  }

  .gr-badge {
    &.danger {
      background: rgba(239, 68, 68, 0.24);
      color: #fecaca;
    }

    &.warn {
      background: rgba(245, 158, 11, 0.22);
      color: #fde68a;
    }

    &.controller {
      background: rgba(59, 130, 246, 0.24);
      color: #bfdbfe;
    }
  }

  .gr-action-prop-card {
    background: rgba(30, 58, 138, 0.26);
    border-color: rgba(96, 165, 250, 0.4);

    &.resolved {
      background: rgba(6, 78, 59, 0.26);
      border-color: rgba(52, 211, 153, 0.45);
    }
  }

  .gr-node-rect {
    fill: #1e293b;
  }

  .gr-node-card.is-preview .gr-node-rect {
    fill: #172554;
  }

  .gr-node-preview-tag {
    rect {
      fill: rgba(30, 58, 138, 0.72);
      stroke: #60a5fa;
    }

    text {
      fill: #dbeafe;
    }
  }

  .gr-meta-pill.scope-pill {
    background: rgba(59, 130, 246, 0.2);
    border-color: rgba(96, 165, 250, 0.45);
    color: #bfdbfe;
  }

  .gr-scenario-add-btn {
    background: rgba(59, 130, 246, 0.16);
    border-color: rgba(96, 165, 250, 0.45);
    color: #bfdbfe;

    &.update {
      background: rgba(245, 158, 11, 0.18);
      border-color: rgba(251, 191, 36, 0.48);
      color: #fde68a;
    }
  }

  .gr-edge-pill-bg {
    fill: #1e293b;
  }

  .gr-empty-card {
    background: rgba(30, 41, 59, 0.96);
  }

  .gr-canvas-area {
    background-color: var(--gr-bg);
    background-image: radial-gradient(#334155 1px, transparent 1px);

    &.is-sandbox {
      background-color: #131c2e;
    }
  }

  .gr-sandbox-banner {
    background: rgba(120, 53, 15, 0.28);
    border-bottom-color: rgba(245, 158, 11, 0.55);
    color: #fde68a;

    .gr-sandbox-banner-text strong {
      color: #fef3c7;
    }
  }

  .gr-sandbox-mini-btn {
    background: rgba(30, 41, 59, 0.95);
    border-color: rgba(245, 158, 11, 0.55);
    color: #fde68a;

    &.exit {
      background: rgba(120, 53, 15, 0.45);
      color: #fef3c7;
    }
  }

  .gr-sandbox-rail-box {
    background: rgba(120, 53, 15, 0.14);
    border-color: rgba(245, 158, 11, 0.48);
  }

  .gr-sandbox-tag {
    background: rgba(120, 53, 15, 0.45);
    border-color: rgba(245, 158, 11, 0.6);
    color: #fde68a;
  }

  .gr-rail-icon-btn.scenario.active {
    background: rgba(245, 158, 11, 0.16);
    color: #fcd34d;
  }

  .gr-rail-footer {
    background: var(--gr-surface-low);
  }

  .gr-scenario-card.active,
  .gr-lib-card.active,
  .gr-hist-row.selected,
  .gr-hop-grid button.active,
  .gr-view-toggle button.active,
  .gr-result-card.active {
    background: rgba(59, 130, 246, 0.18);
    border-color: var(--gr-primary);
  }

  .gr-val-pill.danger {
    background: rgba(239, 68, 68, 0.18);
    border-color: rgba(248, 113, 113, 0.45);
    color: #fca5a5;
  }

  .gr-shock-preview-line {
    color: #fcd34d;
  }

  .gr-tool-pill,
  .gr-undo-group,
  .gr-stats-pill,
  .gr-legend-bar,
  .gr-param-bar,
  .gr-toolbar-count,
  .gr-pb-chip,
  .gr-pb-btn,
  .gr-pb-icon,
  .gr-pb-listbox {
    background: rgba(30, 41, 59, 0.94);
    border-color: var(--gr-border-strong);
    color: var(--gr-ink);
  }

  .gr-pb-chip.active {
    background: var(--gr-primary-tint);
    border-color: #60a5fa;
    color: var(--gr-primary-deep);
  }

  .gr-pb-btn.primary {
    background: var(--gr-emerald-tint);
    border-color: rgba(52, 211, 153, 0.45);
    color: var(--gr-emerald);
  }

  .gr-tool-pill.scenario {
    background: rgba(120, 53, 15, 0.35);
    border-color: rgba(245, 158, 11, 0.65);
    color: #fcd34d;

    &[aria-pressed='true'] {
      background: rgba(180, 83, 9, 0.45);
      border-color: #f59e0b;
      color: #fef3c7;
    }
  }

  .gr-risk-toggle.active {
    background: rgba(127, 29, 29, 0.32);
    border-color: rgba(248, 113, 113, 0.45);
  }

  .gr-edge-pill-text {
    fill: #e2e8f0;
  }

  .gr-cycle-alert {
    background: rgba(127, 29, 29, 0.28);
    border-bottom-color: rgba(248, 113, 113, 0.4);

    .gr-cycle-alert-text {
      color: #fecaca;
    }
  }

  .gr-strip.ok {
    background: rgba(6, 78, 59, 0.36);
    color: #a7f3d0;
  }

  .gr-strip.info,
  .gr-modal-bar {
    background: rgba(30, 58, 138, 0.28);
    border-bottom-color: rgba(96, 165, 250, 0.36);
    color: #dbeafe;
  }

  .gr-strip.warn,
  .gr-save-confirm,
  .gr-canvas-warnings {
    background: rgba(120, 53, 15, 0.3);
    border-color: rgba(245, 158, 11, 0.42);
    color: #fde68a;
  }

  .gr-table tbody tr.selected,
  .gr-table tbody tr.highlight {
    background: rgba(59, 130, 246, 0.14);
  }

  .gr-table tbody tr.danger {
    background: rgba(127, 29, 29, 0.18);
  }
}

/* Container Queries */
@container (max-width: 1180px) {
  .gr-workbench {
    grid-template-columns: auto minmax(0, 1fr) 248px;
  }

  .gr-rail-panel {
    width: 236px;
    flex-basis: 236px;
  }
}

@container (max-width: 860px) {
  .gr-workbench {
    overflow-y: auto;
    grid-auto-rows: max-content;
    grid-template-columns: minmax(0, 1fr);
  }

  .gr-left-rail,
  .gr-center-stage,
  .gr-right-rail {
    height: auto;
    overflow: visible;
  }

  .gr-left-rail {
    flex-direction: column;
    border-right: 0;
    border-bottom: 1px solid var(--gr-border);

    &.is-collapsed {
      border-bottom: 0;
    }
  }

  .gr-rail-icons {
    flex: 0 0 auto;
    width: 100%;
    flex-direction: row;
    align-items: center;
    padding: 0 8px;
    border-right: 0;
  }

  .gr-left-rail:not(.is-collapsed) .gr-rail-icons {
    border-bottom: 1px solid var(--gr-border);
  }

  .gr-rail-tablist {
    flex-direction: row;
    flex: 1 1 auto;
    min-width: 0;
    gap: 2px;
  }

  .gr-rail-icon-btn {
    flex: 0 0 auto;
    width: auto;
    height: 50px;
    flex-direction: row;
    gap: 5px;
    padding: 0 10px;
    border-left: 0;
    border-bottom: 2px solid transparent;

    &.active {
      border-left-color: transparent;
      border-bottom-color: var(--gr-primary);
    }
  }

  .gr-rail-collapse {
    flex: 0 0 auto;
    width: auto;
    height: 50px;
    margin-top: 0;
    margin-left: auto;
    padding: 0 10px;
  }

  .gr-rail-panel {
    flex: 1 1 auto;
    width: auto;
  }

  .gr-rail-scroll {
    flex: none;
    max-height: 28dvh;
  }

  .gr-canvas-area {
    min-height: 470px;
  }

  .gr-split-resizer {
    display: none;
  }

  .gr-results {
    height: auto;
    max-height: 360px;
    overflow-y: auto;
  }

  .gr-right-rail {
    border-left: 0;
    border-top: 1px solid var(--gr-border);
  }
}

@container (max-width: 560px) {
  .gr-legend-tip, .gr-divider {
    display: none;
  }
}

/* Teleported Slide-Over Drawer */
.gr-drawer-shade {
  --ink: #111827;
  --muted: #6b7280;
  --paper: #f3f4f6;
  --paper-2: #f9fafb;
  --panel: #ffffff;
  --line: #dfe4eb;
  --line-soft: #eef1f5;
  position: fixed;
  inset: 0;
  z-index: 1400;
  background: rgba(15, 23, 42, 0.36);
  display: flex;
  justify-content: flex-end;
}

.gr-drawer {
  width: min(560px, 100vw);
  height: 100dvh;
  background: var(--panel, #ffffff);
  color: var(--ink, #111827);
  border-left: 1px solid var(--line, #dfe4eb);
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
}

.gr-drawer-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px;
  border-bottom: 1px solid var(--line, #dfe4eb);

  small {
    display: block;
    font-size: 11px;
    color: var(--muted, #6b7280);
  }

  h2 {
    margin: 2px 0 0;
    font-size: 15px;
  }

  button {
    width: 30px;
    height: 30px;
    border-radius: 6px;
    border: 1px solid var(--line, #dfe4eb);
    background: transparent;
    font-size: 18px;
    line-height: 1;
    cursor: pointer;
  }
}

.gr-drawer-body {
  flex: 1;
  overflow-y: auto;
  padding: 14px 18px 24px;
}

.gr-iface-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  border-radius: 999px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1d4ed8;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;

  &.mini {
    margin-left: 5px;
    padding: 1px 6px;
    font-size: 10px;
  }
}

.crimson-dd {
  color: var(--gr-danger) !important;
}

.gr-verdict-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
}

.gr-action-proposals {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.gr-action-prop-card {
  padding: 9px 12px;
  border-radius: 8px;
  border: 1px solid #93c5fd;
  background: #eff6ff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;

  &.resolved {
    border-color: #6ee7b7;
    background: #ecfdf5;
  }
}

.gr-action-prop-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;

  small {
    font-family: var(--gr-mono);
    font-size: 11.5px;
    color: var(--gr-muted);
  }
}

.gr-action-prop-btns {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
</style>

<style lang="scss">
html[data-theme='dark'] .cognitive-main .gr-page input:not([type='checkbox']):not([type='radio']):not([type='range']) {
  border-color: #475569 !important;
  background: #0f172a !important;
  color: #f8fafc !important;
}

html[data-theme='dark'] .cognitive-main .gr-page select {
  border-color: #475569 !important;
  background: #0f172a url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12' fill='none' stroke='%2394a3b8' stroke-width='1.6' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M3 4.5 6 7.5 9 4.5'/%3E%3C/svg%3E") no-repeat right 7px center !important;
  color: #f8fafc !important;
}

html[data-theme='dark'] .cognitive-main .gr-page textarea.gr-note-textarea {
  border-color: rgba(251, 191, 36, 0.5) !important;
  background: rgba(120, 53, 15, 0.25) !important;
  color: #fef3c7 !important;
}
</style>
