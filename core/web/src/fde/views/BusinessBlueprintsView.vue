<template>
  <section class="blueprints-page" aria-label="方案设计器 Solution Designer">
    <!-- =================================================================== -->
    <!-- TOP BAR: ADAPTS TO SOLUTION DIRECTORY / WIZARD / SINGLE SOLUTION    -->
    <!-- =================================================================== -->
    <header class="top-bar">
      <div class="top-bar-primary">
        <!-- Detail Workbench Header (when viewing a single solution instance) -->
        <template v-if="activeBlueprint && !creatingNew">
          <div class="brand-cluster">
            <button
              type="button"
              class="btn small subtle"
              data-testid="back-to-blueprint-catalog"
              @click="backToCatalog"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 18 9 12l6-6" /></svg>
              <span>方案目录 ({{ blueprints.length }})</span>
            </button>

            <label v-if="blueprints.length > 1" class="bp-picker">
              <span class="sr-only">切换当前方案</span>
              <select :value="activeBlueprint.id" aria-label="切换当前方案" @change="onSelectBlueprint">
                <option v-for="bp in blueprints" :key="bp.id" :value="bp.id">{{ bp.name }}</option>
              </select>
            </label>
            <h1 v-else class="detail-title">{{ activeBlueprint.name }}</h1>

            <span class="anchor-chip">
              {{ activeBlueprint.anchor_mode === 'subject'
                ? `按单一${activeBlueprint.subject_entity_label || '客户主体'}跟踪`
                : `按每笔${activeBlueprint.tracked_entity_label || '业务事项'}独立跟踪` }}
            </span>

            <span
              class="gap-pill"
              :class="activeBlueprint.data_gap_count > 0 ? 'has-gap' : 'ready'"
              data-testid="blueprint-gap-pill"
            >
              <svg v-if="activeBlueprint.data_gap_count > 0" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M12 3 2.5 20h19L12 3Zm0 6v5m0 3.5h.01" />
              </svg>
              <svg v-else viewBox="0 0 24 24" aria-hidden="true">
                <path d="m5 12.5 4.5 4.5L19 7.5" />
              </svg>
              <span>{{ activeBlueprint.data_gap_count > 0 ? `${activeBlueprint.data_gap_count} 项待接源` : '四源供数已齐' }}</span>
            </span>
          </div>

          <div class="primary-right">
            <div class="view-switcher" role="tablist" aria-label="方案设计视角切换">
              <button
                type="button"
                role="tab"
                data-testid="tab-arch"
                :aria-selected="activeTab === 'arch'"
                :class="{ active: activeTab === 'arch' }"
                @click="switchTab('arch')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 4h6v5H3zM15 4h6v5h-6zM9 15h6v5H9zM9 6.5h6M6 9v3.5a2.5 2.5 0 0 0 2.5 2.5H9M18 9v3.5a2.5 2.5 0 0 1-2.5 2.5H15" /></svg>
                <span>全栈方案架构</span>
                <small
                  class="tab-count"
                  :class="archIssueCount(activeBlueprint) > 0 ? 'warn' : 'ok'"
                >
                  {{ archIssueCount(activeBlueprint) > 0
                    ? `${archIssueCount(activeBlueprint)} 异常`
                    : `活资源 ${activeBlueprint.arch_graph?.live_resource_count ?? 0}` }}
                </small>
              </button>
              <button
                type="button"
                role="tab"
                data-testid="tab-swimlane"
                :aria-selected="activeTab === 'swimlane'"
                :class="{ active: activeTab === 'swimlane' }"
                @click="switchTab('swimlane')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18v14H3zM3 10h18M3 15h18M9 5v14M15 5v14" /></svg>
                <span>人机协同泳道</span>
              </button>
              <button
                type="button"
                role="tab"
                data-testid="tab-projection"
                :aria-selected="activeTab === 'projection'"
                :class="{ active: activeTab === 'projection' }"
                @click="switchTab('projection')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5" /></svg>
                <span>供数与就绪台账</span>
                <small class="tab-count" :class="activeBlueprint.data_gap_count > 0 ? 'warn' : 'ok'">
                  {{ activeBlueprint.data_gap_count > 0 ? `${activeBlueprint.data_gap_count} 缺口` : '已齐' }}
                </small>
              </button>
            </div>

            <div class="toolbar-actions">
              <button
                v-if="activeTab === 'swimlane' && canWrite"
                type="button"
                class="btn small"
                :class="{ 'is-toggled': wireMode }"
                data-testid="toggle-wire-mode"
                @click="toggleWireMode"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6h4v4H6zM14 14h4v4h-4zM10 8h4v8h0" /></svg>
                <span>{{ wireMode ? '退出连线' : '连线编辑' }}</span>
              </button>

              <button
                v-if="activeTab === 'swimlane' && canWrite"
                type="button"
                class="btn small"
                data-testid="add-stage-btn"
                :disabled="saving"
                @click="addStage"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
                <span>新增阶段</span>
              </button>

              <button
                type="button"
                class="btn small"
                :class="{ 'is-toggled': drawerMode === 'critic' }"
                data-testid="open-aip-critic-btn"
                :disabled="critiquing"
                @click="toggleCriticDrawer"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3v3M6 8h12a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2Zm3 5.5h.01M15 13.5h.01" /></svg>
                <span>{{ critiquing ? '评审中…' : 'AIP Critic' }}</span>
              </button>

              <button
                type="button"
                class="btn small"
                data-testid="run-kb02-btn"
                :disabled="diagnosing"
                @click="runInlineDiagnose"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14Zm5 12 4 4" /></svg>
                <span>{{ diagnosing ? '诊断中…' : '缺口诊断' }}</span>
              </button>

              <button
                type="button"
                class="btn small"
                data-testid="export-solution-pack-btn"
                @click="exportActiveSolutionPack(activeBlueprint.id)"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3v12m0 0-4-4m4 4 4-4M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2" /></svg>
                <span>导出方案包</span>
              </button>

              <button
                v-if="canWrite"
                type="button"
                class="btn small danger-ghost"
                data-testid="delete-active-blueprint"
                :disabled="saving"
                @click="deleteBlueprintInstance(activeBlueprint)"
              >
                <span>删除方案</span>
              </button>

              <button
                v-if="canWrite && draft?.dirty"
                type="button"
                class="btn small primary"
                data-testid="open-publish-precheck"
                @click="publishingDraft = true"
              >
                <span>预检并发布</span>
              </button>
            </div>
          </div>
        </template>

        <!-- Create Wizard Header -->
        <template v-else-if="creatingNew">
          <div class="brand-cluster">
            <button
              type="button"
              class="btn small subtle"
              data-testid="cancel-create-blueprint"
              @click="cancelCreateWizard"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 18 9 12l6-6" /></svg>
              <span>返回方案目录</span>
            </button>
            <h1>AIP Architect · 新建业务方案</h1>
            <span class="subtitle-text">从业务描述、作业制度或手绘白板架构图一键推导全栈方案图、人机泳道与可执行场景工作台</span>
          </div>
        </template>

        <!-- Full-Page Reference Solution Library Header -->
        <template v-else-if="showingReferencesView">
          <div class="brand-cluster">
            <button
              type="button"
              class="btn small subtle"
              @click="backToCatalog"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 18 9 12l6-6" /></svg>
              <span>返回全部方案</span>
            </button>
            <h1>参考方案与行业模板库</h1>
            <span class="subtitle-text">基于仓库标准解决方案包（solutions/*/solution.yaml）与金融风控最佳实践模板一键派生工作区方案草稿</span>
          </div>
          <div class="toolbar-actions">
            <button type="button" class="btn small" :disabled="loadingReferences" @click="loadReferenceLibrary(true)">
              <span>{{ loadingReferences ? '刷新中…' : '刷新模板库' }}</span>
            </button>
            <button
              v-if="canWrite"
              type="button"
              class="btn small primary"
              @click="openCreateWizard()"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
              <span>AIP 新建方案</span>
            </button>
          </div>
        </template>

        <!-- Catalog Directory Header (Default Entry) -->
        <template v-else>
          <div class="brand-cluster">
            <h1>方案设计 · Solution Designer</h1>
            <span class="subtitle-text">端到端装配数据源、本体语义、AI 逻辑、可执行场景工作台（SceneView）与受控动作</span>
            <span v-if="draft" class="catalog-status-pill" :class="draft.dirty ? 'dirty' : 'ok'">
              <span>{{ blueprints.length }} 套业务方案</span>
              <span v-if="totalCatalogGaps > 0" class="warn-text">· {{ totalCatalogGaps }} 项待接源</span>
              <span>· {{ draft.can_write ? (draft.dirty ? `草稿修订 r${draft.revision}` : '与生效模型一致') : '只读' }}</span>
            </span>
          </div>

          <div class="toolbar-actions">
            <button
              type="button"
              class="btn small"
              :class="{ 'is-toggled': drawerMode === 'references' }"
              data-testid="open-reference-library-btn"
              @click="toggleReferenceDrawer"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 6C9 4 6 4 2 4v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2Zm0 0v15" /></svg>
              <span>参考方案库</span>
            </button>
            <router-link class="ghost-link" :to="{ name: 'CognitiveSceneViews', query: context }">
              场景视图 ↗
            </router-link>
            <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyDefinitionLibrary', query: context }">
              本体总览 ↗
            </router-link>
            <button
              v-if="canWrite && draft?.dirty"
              type="button"
              class="btn small"
              data-testid="open-publish-precheck"
              @click="publishingDraft = true"
            >
              <span>预检并发布</span>
            </button>
            <button type="button" class="btn small" :disabled="loading" @click="load">
              <span>{{ loading ? '读取中…' : '刷新' }}</span>
            </button>
            <button
              v-if="canWrite"
              type="button"
              class="btn small primary"
              data-testid="new-blueprint-btn"
              @click="openCreateWizard()"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
              <span>AIP 新建方案</span>
            </button>
          </div>
        </template>
      </div>

      <!-- Catalog Filter & Search Strip (Only in Catalog Mode when blueprints exist) -->
      <div v-if="!activeBlueprint && !creatingNew && !showingReferencesView && blueprints.length > 0" class="catalog-filter-row">
        <div class="filter-pills" role="group" aria-label="蓝图目录筛选">
          <button
            v-for="ft in catalogTabs"
            :key="ft.key"
            type="button"
            :class="{ active: catalogFilter === ft.key }"
            @click="setCatalogFilter(ft.key)"
          >
            <span>{{ ft.label }}</span>
            <small>{{ ft.count }}</small>
          </button>

          <template v-if="distinctAnchorEntities.length > 1">
            <span class="filter-divider" aria-hidden="true">|</span>
            <button
              v-for="ae in distinctAnchorEntities"
              :key="ae.key"
              type="button"
              :class="{ active: catalogEntityFilter === ae.key }"
              @click="catalogEntityFilter = catalogEntityFilter === ae.key ? '' : ae.key"
            >
              <span>{{ ae.label }}</span>
            </button>
          </template>
        </div>

        <label class="catalog-search">
          <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5" /><path d="m15.5 15.5 5 5" /></svg>
          <input
            v-model.trim="catalogQuery"
            type="search"
            placeholder="搜索蓝图名称、制度出处、跟踪事项或消费对象…"
            aria-label="搜索业务蓝图"
          />
        </label>
      </div>
    </header>

    <div v-if="errorBanner" class="alert-bar error" role="alert">
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 2.5 20h19L12 3Zm0 6v5m0 3.5h.01" /></svg>
      <span>{{ errorBanner }}</span>
      <button type="button" class="link-btn" @click="errorBanner = ''">关闭</button>
    </div>

    <!-- KB02 Inline Diagnostic Callout -->
    <div v-if="diagnosticReport && activeBlueprint && !creatingNew" class="diag-banner" :class="diagnosticReport.ready_to_publish ? 'ok' : 'warn'" data-testid="kb02-diagnostic-banner">
      <div class="diag-summary">
        <strong>
          {{ diagnosticReport.ready_to_publish
            ? `「${diagnosticReport.blueprint_name}」供数与门禁诊断通过（r${diagnosticReport.revision}）：0 项供数缺口，已过滤 ${diagnosticReport.filtered_tables_count} 张未消费物理表`
            : `「${diagnosticReport.blueprint_name}」供数与门禁诊断（r${diagnosticReport.revision}）：发现 ${diagnosticReport.data_gap_count} 项待消解供数缺口` }}
        </strong>
        <div v-if="diagnosticReport.items.length" class="diag-chips">
          <button
            v-for="(item, idx) in diagnosticReport.items"
            :key="idx"
            type="button"
            class="diag-jump-chip"
            @click="locateDiagnosticFinding(item)"
          >
            <span>{{ item.stage_name || item.stage_id }} · {{ item.title }}</span>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 17 17 7M9 7h8v8" /></svg>
          </button>
        </div>
      </div>
      <button type="button" class="link-btn" @click="diagnosticReport = undefined">收起</button>
    </div>

    <SolutionDrawerPanels
      v-if="drawerMode"
      :mode="drawerMode"
      :references="referenceTemplates"
      :loading-references="loadingReferences"
      :critique="critiqueReport"
      :critiquing="critiquing"
      :can-write="canWrite"
      :saving="saving"
      @close="drawerMode = ''"
      @load-reference="onLoadReferenceSolution"
      @refresh-critique="runSolutionCritique"
      @locate-critique="onLocateCritique"
    />

    <div v-if="loading && !draft" class="loading-box" role="status">正在读取当前工作空间的方案架构目录与运行态绑定状态…</div>

    <!-- =================================================================== -->
    <!-- MODE 0B: FULL-PAGE REFERENCE SOLUTION LIBRARY (?view=references)    -->
    <!-- =================================================================== -->
    <div v-else-if="showingReferencesView" class="references-page-shell" data-testid="solution-references-view">
      <div v-if="loadingReferences && !referenceTemplates.length" class="loading-box" role="status">
        正在读取行业参考方案包与内置架构模板…
      </div>
      <div v-else-if="!referenceTemplates.length" class="loading-box" role="status">
        当前环境未检出参考方案模板。
      </div>
      <div v-else class="ref-catalog-grid">
        <article
          v-for="tpl in referenceTemplates"
          :key="tpl.id"
          class="ref-page-card"
          :data-testid="`ref-page-card-${tpl.id}`"
        >
          <div class="ref-card-top">
            <div class="ref-card-titles">
              <div class="title-line">
                <h2>{{ tpl.name }}</h2>
                <code>{{ tpl.id }}@{{ tpl.version }}</code>
              </div>
              <div class="ref-badges">
                <span class="anchor-chip">{{ tpl.industry || '通用企业认知' }}</span>
                <span class="anchor-chip">
                  {{ tpl.source_kind === 'repo_solution_pack' ? '仓库标准方案包' : '平台内置范式' }}
                </span>
                <code v-if="tpl.manifest_path" class="manifest-code">{{ tpl.manifest_path }}</code>
              </div>
            </div>
            <button
              v-if="canWrite"
              type="button"
              class="btn small primary"
              :disabled="saving"
              @click="onLoadReferenceSolution(tpl)"
            >
              <span>载入为方案草稿 →</span>
            </button>
          </div>
          <p class="ref-summary">{{ tpl.summary }}</p>
          <div v-if="tpl.scenarios?.length" class="ref-scenarios">
            <span v-for="sc in tpl.scenarios" :key="sc" class="meta-pill">{{ sc }}</span>
          </div>
          <div class="ref-foot-stats">
            <span>{{ tpl.blueprint.stages?.length || 0 }} 个业务阶段</span>
            <span>·</span>
            <span>{{ tpl.blueprint.entities?.length || 0 }} 类核心对象</span>
            <span>·</span>
            <span>{{ tpl.blueprint.materials?.length || 0 }} 类举证材料</span>
            <span>·</span>
            <span>领域 <code>{{ tpl.domain }}</code></span>
          </div>
        </article>
      </div>
    </div>

    <!-- =================================================================== -->
    <!-- MODE 0: BLUEPRINT CATALOG DIRECTORY (SEPARATED BY BLUEPRINT ITEM)   -->
    <!-- =================================================================== -->
    <div v-else-if="!activeBlueprint && !creatingNew" class="catalog-shell" data-testid="blueprint-catalog-view">
      <!-- Empty Catalog State -->
      <div v-if="blueprints.length === 0" class="catalog-empty" data-testid="blueprint-catalog-empty">
        <div class="empty-hero">
          <OntologyBadge resource="blueprint" :size="36" />
          <div>
            <h2>当前工作空间尚未创建业务方案</h2>
            <p>
              在 Solution Designer 中按独立业务方案端到端装配数据源、本体语义、AI 提案助手、可执行场景工作台（SceneView）与受控动作。
              {{ draft?.entities.length === 0 ? '即使当前为 0 对象的空白空间，也可从参考方案库或制度白板草图直接起步。' : '' }}
            </p>
          </div>
          <div style="display:flex;gap:8px;flex-wrap:wrap;">
            <button
              type="button"
              class="btn"
              data-testid="empty-open-references-btn"
              @click="toggleReferenceDrawer"
            >
              <span>浏览参考方案库</span>
            </button>
            <button
              v-if="canWrite"
              type="button"
              class="btn primary"
              data-testid="empty-create-blueprint-btn"
              @click="openCreateWizard('credit')"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
              <span>AIP 新建第一套方案</span>
            </button>
          </div>
        </div>

        <div v-if="canWrite" class="starter-presets">
          <article
            v-for="preset in starterPresets"
            :key="preset.key"
            class="preset-card"
            :data-testid="`preset-card-${preset.key}`"
          >
            <div class="preset-top">
              <strong>{{ preset.title }}</strong>
              <span class="anchor-chip">{{ preset.scope }}</span>
            </div>
            <p>{{ preset.summary }}</p>
            <div class="preset-foot">
              <span class="preset-meta">{{ preset.stages }}</span>
              <button type="button" class="btn small subtle" @click="openCreateWizard(preset.key)">
                按此场景起草 →
              </button>
            </div>
          </article>
        </div>
      </div>

      <!-- Filtered Empty Search State -->
      <div v-else-if="filteredCatalogBlueprints.length === 0" class="loading-box" role="status">
        没有匹配当前筛选条件的业务蓝图。
        <button type="button" class="link-btn" @click="resetCatalogFilters">清除筛选</button>
      </div>

      <!-- Separated Blueprint Instance Cards Directory -->
      <div v-else class="catalog-grid">
        <article
          v-for="bp in filteredCatalogBlueprints"
          :key="bp.id"
          class="bp-catalog-card"
          data-testid="blueprint-catalog-card"
          :data-blueprint-id="bp.id"
        >
          <div class="bp-card-head">
            <div class="bp-card-title">
              <OntologyBadge :kind="bp.id" resource="blueprint" :size="28" />
              <div>
                <div class="title-line">
                  <h2>{{ bp.name }}</h2>
                  <code>{{ bp.id }}</code>
                  <span class="draft-state-tag" :class="bp.status || (bp.changed ? 'modified' : 'published')">
                    {{ bp.status === 'added' ? '草稿新增' : bp.changed ? '草稿已改' : '已生效' }}
                  </span>
                  <span class="gap-pill" :class="bp.data_gap_count > 0 ? 'has-gap' : 'ready'">
                    <span>{{ bp.data_gap_count > 0 ? `${bp.data_gap_count} 项待接源` : '四源供数已齐' }}</span>
                  </span>
                </div>
                <p v-if="bp.description" class="bp-desc">{{ bp.description }}</p>
              </div>
            </div>

            <div class="bp-card-actions">
              <button
                type="button"
                class="btn small primary"
                :data-testid="`open-arch-${bp.id}`"
                @click="openBlueprintInstance(bp.id, 'arch')"
              >
                <span>全栈方案架构 →</span>
              </button>
              <button
                type="button"
                class="btn small"
                :data-testid="`open-swimlane-${bp.id}`"
                @click="openBlueprintInstance(bp.id, 'swimlane')"
              >
                <span>人机泳道</span>
              </button>
              <button
                type="button"
                class="btn small"
                :data-testid="`open-projection-${bp.id}`"
                @click="openBlueprintInstance(bp.id, 'projection')"
              >
                <span>供数对账 ({{ bp.data_gap_count ? `${bp.data_gap_count} 缺口` : '已齐' }})</span>
              </button>
              <button
                v-if="bp.compiled_scene_views?.[0]"
                type="button"
                class="btn small subtle"
                :data-testid="`open-live-workbench-${bp.id}`"
                @click="navigateToResource(bp.compiled_scene_views[0].nav_target)"
              >
                <span>{{ bp.compiled_scene_views[0].status === 'live' ? '打开工作台 ↗' : '场景视图 ↗' }}</span>
              </button>
              <button
                v-if="canWrite"
                type="button"
                class="btn small ghost"
                :disabled="saving"
                @click="duplicateBlueprintInstance(bp)"
              >
                <span>复制</span>
              </button>
              <button
                v-if="canWrite"
                type="button"
                class="btn small danger-ghost"
                :data-testid="`delete-bp-${bp.id}`"
                :disabled="saving"
                @click="deleteBlueprintInstance(bp)"
              >
                <span>删除</span>
              </button>
            </div>
          </div>

          <!-- Per-Solution Three-State Footprint & Executable Workbench Status -->
          <div class="bp-scope-meta">
            <span class="meta-pill">
              跟踪粒度：{{ bp.anchor_mode === 'subject'
                ? `按单一「${bp.subject_entity_label || '客户主体'}」跟踪`
                : `按每笔「${bp.tracked_entity_label || '业务事项'}」独立跟踪（关联${bp.subject_entity_label || '客户主体'}）` }}
            </span>
            <span class="meta-pill">
              三态资源：活资源 {{ bp.arch_graph?.live_resource_count ?? 0 }} · 计划组件 {{ bp.arch_graph?.component_count ?? 0 }} · 概念 {{ bp.arch_graph?.concept_count ?? 0 }}
            </span>
            <span v-if="bp.compiled_scene_views?.[0]" class="meta-pill">
              场景工作台：{{ bp.compiled_scene_views[0].status === 'live' ? '已发布可执行 (Live)' : bp.compiled_scene_views[0].status === 'drift' ? '线上偏离 (Drift)' : '待随方案发布' }}
            </span>
            <span class="meta-pill">
              编译范围：{{ bp.compiled_entities.length }} 个对象 · {{ bp.compiled_materials.length }} 份凭证 · {{ bp.compiled_actions.length }} 项人类行动 · {{ bp.compiled_rules.length }} 条守卫规则
            </span>
          </div>

          <!-- Visual Stage Pipeline Strip for This Blueprint -->
          <div class="bp-stage-strip" role="list" aria-label="阶段概览">
            <button
              v-for="(st, idx) in bp.stages"
              :key="st.id"
              type="button"
              role="listitem"
              class="stage-mini-node"
              :class="{ 'has-gate': stageHasGate(st) }"
              @click="openBlueprintInstance(bp.id, 'swimlane')"
            >
              <div class="mini-top">
                <span class="mini-seq">{{ String(idx + 1).padStart(2, '0') }}</span>
                <span v-if="stageHasGate(st)" class="mini-gate-tag">异人门禁</span>
                <span v-else-if="(bp.stage_gap_counts?.[st.id] || 0) > 0" class="mini-gap-tag">
                  {{ bp.stage_gap_counts[st.id] }} 缺口
                </span>
              </div>
              <strong>{{ st.name }}</strong>
              <small>{{ summarizeStageRoles(st) }}</small>
            </button>
          </div>
        </article>
      </div>

      <!-- Bottom Workspace Delivery Summary Strip (keeps tall monitors balanced & informative) -->
      <footer v-if="blueprints.length > 0" class="catalog-summary-footer" aria-label="方案交付总览">
        <div class="cs-item">
          <span>已纳管业务方案</span>
          <b>{{ blueprints.length }} 套</b>
        </div>
        <div class="cs-item">
          <span>三态活体资源节点</span>
          <b>{{ totalLiveArchNodes }} 个</b>
        </div>
        <div class="cs-item">
          <span>待消解供数缺口</span>
          <b :class="{ 'warn-text': totalCatalogGaps > 0 }">{{ totalCatalogGaps }} 项</b>
        </div>
        <div class="cs-item">
          <span>参考行业方案包</span>
          <b>{{ referenceTemplates.length || '按需加载' }}</b>
        </div>
      </footer>
    </div>

    <!-- =================================================================== -->
    <!-- VIEW 1: ZERO-OBJECT COLD START & INSTITUTIONAL SOP EXTRACTION       -->
    <!-- =================================================================== -->
    <div v-else-if="creatingNew" class="coldstart-shell" data-testid="blueprint-coldstart">
      <div class="coldstart-grid">
        <section class="coldstart-main" aria-label="从业务制度或办事流程起草独立蓝图">
          <div class="coldstart-head">
            <div>
              <h2>从办事流程或作业制度起草一张独立业务蓝图</h2>
              <p>
                {{ draft?.entities.length === 0
                  ? '当前工作空间尚无任何业务对象（0 对象）。直接粘贴办事流程或制度章节，系统自动拆出阶段分工、按需编译业务对象并列出待接源清单。'
                  : `当前空间已有 ${blueprints.length} 张业务蓝图、${draft?.entities.length ?? 0} 个对象。新蓝图独立维护自身流程与供数账本，共享对象仅按需增量补充消费字段。` }}
              </p>
            </div>
            <div class="sample-pills">
              <button type="button" class="btn small subtle" data-testid="fill-credit-sample" @click="applyPreset('credit')">
                授信尽调样例
              </button>
              <button type="button" class="btn small subtle" data-testid="fill-supplychain-sample" @click="applyPreset('supply_chain')">
                供应链保理样例
              </button>
              <button type="button" class="btn small subtle" data-testid="fill-postloan-sample" @click="applyPreset('post_loan')">
                押品贷后重估样例
              </button>
            </div>
          </div>

          <div class="field-row">
            <label class="form-field">
              <span>业务蓝图名称</span>
              <input v-model.trim="wizard.name" type="text" placeholder="例如：对公授信尽调与押品核验蓝图" data-testid="coldstart-name" />
            </label>
            <label class="form-field">
              <span>制度或指导书出处（可选）</span>
              <input v-model.trim="wizard.sourceDocName" type="text" placeholder="例如：对公授信尽调作业指导书 v2.4" />
            </label>
          </div>

          <label class="form-field">
            <span>阶段分工与业务规则描述</span>
            <textarea
              v-model="wizard.prose"
              rows="5"
              data-testid="coldstart-prose"
              placeholder="按阶段描述谁受理、智能助手提取哪些单据、哪一步需要规则核算、哪一岗独立复核终审…"
            />
          </label>

          <!-- AIP Architect Whiteboard / Diagram Sketch Vision Upload -->
          <div class="sketch-upload-box" data-testid="whiteboard-sketch-box">
            <div class="sketch-info">
              <strong>导入白板手绘架构图 / 既有流程草图（可选）</strong>
              <span>支持上传 PNG / JPG / SVG 架构草图辅助 AIP Architect 生成三态节点（自动标记为 AI 草稿待人工核实）</span>
            </div>
            <label class="btn small subtle" style="cursor:pointer;">
              <input
                type="file"
                accept="image/png,image/jpeg,image/webp,image/svg+xml"
                class="sr-only"
                data-testid="upload-whiteboard-sketch"
                @change="onUploadWhiteboardSketch"
              />
              <span>{{ uploadedSketchName ? `已载入：${uploadedSketchName}` : '上传架构草图' }}</span>
            </label>
          </div>

          <!-- Plain-Language Business Concurrency Disambiguation Question -->
          <fieldset class="question-box" data-testid="concurrency-question-box">
            <legend>{{ previewResult?.disambiguation_question || '同一家客户主体是否可能同时在办多笔不同的该类业务申请？' }}</legend>
            <div class="radio-cards">
              <label class="radio-card" :class="{ selected: wizard.anchorMode === 'matter' }">
                <input v-model="wizard.anchorMode" type="radio" value="matter" name="anchorMode" />
                <div class="radio-copy">
                  <strong>会，按每笔业务事项分别跟踪（推荐）</strong>
                  <span>每笔融资、保理或重估工单各自流转阶段、各自归档核验材料，同时关联所属主体档案。</span>
                </div>
              </label>
              <label class="radio-card" :class="{ selected: wizard.anchorMode === 'subject' }">
                <input v-model="wizard.anchorMode" type="radio" value="subject" name="anchorMode" />
                <div class="radio-copy">
                  <strong>不会，直接按客户主体唯一档案跟踪</strong>
                  <span>同一时期每家主体仅维护一份主档案，办理进度直接记录在主体档案上。</span>
                </div>
              </label>
            </div>
          </fieldset>

          <label class="catalog-toggle">
            <input v-model="wizard.checkCatalog" type="checkbox" />
            <div>
              <strong>按需对照已注册只读数据源目录</strong>
              <span>
                {{ (draft?.catalog_tables_total ?? 0) > 0
                  ? `已检测到 ${draft?.catalog_tables_total} 张物理表：仅自动匹配本蓝图实际用到的字段，未消费的表一律过滤不入本体。`
                  : '仅匹配本蓝图实际消费的字段，绝不将整库中间表盲目导入为对象。' }}
              </span>
            </div>
          </label>

          <div class="coldstart-actions">
            <button
              type="button"
              class="btn"
              data-testid="preview-extract-btn"
              :disabled="extracting || !wizard.prose.trim()"
              @click="runPreviewExtract"
            >
              <span>{{ extracting ? '正在提取阶段分工…' : '提取权责泳道预览' }}</span>
            </button>

            <button
              v-if="canWrite"
              type="button"
              class="btn primary"
              data-testid="confirm-create-blueprint"
              :disabled="saving || !wizard.prose.trim()"
              @click="confirmCreateFromWizard"
            >
              <span>{{ saving ? '正在编译草稿…' : (previewResult ? '确认采用预览并生成蓝图草稿' : '直接生成业务蓝图草稿') }}</span>
            </button>

            <button
              v-if="canWrite"
              type="button"
              class="btn ghost"
              data-testid="start-blank-blueprint"
              :disabled="saving"
              @click="createBlankBlueprint"
            >
              <span>从空白画布开始</span>
            </button>
          </div>
        </section>

        <!-- Preview & Citations Rail -->
        <aside class="coldstart-preview" aria-label="草案提取预览">
          <template v-if="previewResult">
            <div class="preview-header">
              <h3>{{ previewResult.blueprint.name }} · 预览草案</h3>
              <span class="preview-note">未点确认前不会修改当前共享草稿</span>
            </div>

            <div class="preview-metrics">
              <div>
                <strong>{{ previewResult.blueprint.stages.length }}</strong>
                <span>业务阶段</span>
              </div>
              <div>
                <strong>{{ previewResult.blueprint.edges.length }}</strong>
                <span>权责流转线</span>
              </div>
              <div>
                <strong>{{ previewResult.data_gap_count }}</strong>
                <span>待接源缺口</span>
              </div>
            </div>

            <ol class="preview-stage-list">
              <li v-for="st in previewResult.blueprint.stages" :key="st.id">
                <div class="st-title">
                  <strong>{{ st.name }}</strong>
                  <span>{{ st.activities.length }} 项分工</span>
                </div>
                <p>{{ st.goal }}</p>
              </li>
            </ol>

            <div v-if="previewResult.citations.length" class="citation-list">
              <h4>制度条款溯源锚点</h4>
              <div v-for="(cit, idx) in previewResult.citations" :key="idx" class="citation-item">
                <strong>{{ cit.stage_name }}</strong>
                <p>{{ cit.excerpt }}</p>
              </div>
            </div>
          </template>
          <div v-else class="preview-placeholder">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18v14H3zM3 10h18M3 15h18M9 5v14M15 5v14" /></svg>
            <h3>每张蓝图独立隔离与共享本体协同</h3>
            <ul>
              <li><strong>蓝图之间按场景隔离</strong>：授信尽调、供应链保理、贷后重估各自拥有独立阶段画布、门禁与供数对账单。</li>
              <li><strong>Agent 数智员工边界</strong>：仅起草候选《待核实单》或同阶段只读初筛，零直写正式账权限。</li>
              <li><strong>共享核心业务对象</strong>：多张蓝图引用同一主体（如企业客户）时自动复用，删除单张蓝图绝不误伤其他蓝图仍消费的对象。</li>
            </ul>
          </div>
        </aside>
      </div>
    </div>

    <!-- =================================================================== -->
    <!-- VIEW 2A: FULL-STACK SOLUTION ARCHITECTURE GRAPH (PALANTIR BENCHMARK)-->
    <!-- =================================================================== -->
    <SolutionArchCanvas
      v-else-if="activeTab === 'arch' && activeBlueprint"
      :blueprint="activeBlueprint"
      :draft="draft"
      :can-write="canWrite"
      :saving="saving"
      :highlighted-node-id="highlightedArchNodeId"
      :highlighted-edge-id="highlightedArchEdgeId"
      @add-arch-node="onAddArchNode"
      @delete-arch-node="onDeleteArchNode"
      @verify-ai-node="onVerifyAiNode"
      @promote-concept-node="onPromoteConceptNode"
      @add-arch-edge="onAddArchEdge"
      @delete-arch-edge="onDeleteArchEdge"
      @navigate-resource="navigateToResource"
    />

    <!-- =================================================================== -->
    <!-- VIEW 2: HUMAN-CENTRIC GOVERNANCE SWIMLANE CANVAS (SINGLE BLUEPRINT) -->
    <!-- =================================================================== -->
    <div v-else-if="activeTab === 'swimlane' && activeBlueprint" class="swimlane-workspace" data-testid="blueprint-swimlane-view">
      <div v-if="wireMode" class="wire-banner" role="status">
        <span>
          {{ wirePendingFrom
            ? `已选起点「${activityNameById(wirePendingFrom)}」，请点击目标人类或 Agent 卡片完成连线（底部系统托底槽无需连线）。`
            : '连线编辑模式：依次点击两张「人类岗位」或「Agent」卡片可新增流转/提案/分流/退回连线；点击已有连线标签可删除。' }}
        </span>
        <div class="wire-controls">
          <label>
            连线类型
            <select v-model="newWireKind" aria-label="新建连线类型">
              <option value="flow">阶段主干流转</option>
              <option value="proposal">Agent 待核实单交接</option>
              <option value="branch">条件分流（带业务阈值）</option>
              <option value="return">门禁未通过退回虚线</option>
            </select>
          </label>
          <input
            v-if="newWireKind === 'branch'"
            v-model.trim="newWireCondition"
            type="text"
            placeholder="分流条件，如 LTV > 70%"
            aria-label="条件分流阈值"
          />
          <button v-if="wirePendingFrom" type="button" class="btn small subtle" @click="wirePendingFrom = ''">取消起点</button>
        </div>
      </div>

      <div class="swimlane-layout">
        <div ref="scrollWrap" class="swimlane-scroll" @scroll="scheduleMeasureConnectors">
          <div
            ref="canvasBoard"
            class="swimlane-board"
            :style="{ '--stage-count': String(activeBlueprint.stages.length) }"
          >
            <div class="corner-cell">
              <span>角色泳道 \ 业务阶段</span>
            </div>
            <div
              v-for="(stage, sIdx) in activeBlueprint.stages"
              :key="'head-' + stage.id"
              class="stage-head-cell"
              :class="{ highlighted: highlightedStageId === stage.id }"
            >
              <div class="stage-head-top">
                <span class="stage-seq">STAGE {{ String(sIdx + 1).padStart(2, '0') }}</span>
                <span
                  class="stage-supply-tag"
                  :class="(activeBlueprint.stage_gap_counts?.[stage.id] || 0) > 0 ? 'gap' : 'ok'"
                  @click="jumpToStageSupply(stage.id)"
                >
                  {{ (activeBlueprint.stage_gap_counts?.[stage.id] || 0) > 0
                    ? `${activeBlueprint.stage_gap_counts[stage.id]} 项待接源`
                    : '供数已齐' }}
                </span>
              </div>
              <h3>{{ stage.name }}</h3>
              <p v-if="stage.goal">{{ stage.goal }}</p>
            </div>

            <!-- ROW 1: HUMAN ROLES (DECISIONS & REVIEW GATES) -->
            <div class="lane-header lane-human">
              <div class="lane-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24"><path d="M16 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM4 20a8 6 0 0 1 16 0" /></svg>
              </div>
              <div>
                <strong>人类岗位</strong>
                <span>决断裁决与异人复核门禁</span>
              </div>
            </div>

            <div
              v-for="stage in activeBlueprint.stages"
              :key="'human-' + stage.id"
              class="lane-cell lane-human-cell"
            >
              <article
                v-for="act in laneActivities(stage, 'human')"
                :key="act.id"
                :data-act-id="act.id"
                class="act-card human-card"
                :class="{
                  'is-gate': act.kind === 'gate',
                  selected: selectedActivity?.id === act.id,
                  'wire-source': wirePendingFrom === act.id,
                  'wire-candidate': wireMode && wirePendingFrom && wirePendingFrom !== act.id,
                  pulsing: highlightedActivityId === act.id,
                }"
                tabindex="0"
                @click="onCardClick(stage, act)"
                @keydown.enter.prevent="onCardClick(stage, act)"
              >
                <div class="card-top">
                  <span class="role-badge" :class="{ 'gate-role': act.kind === 'gate' }">
                    <svg v-if="act.kind === 'gate'" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 21 12 12 21 3 12 12 3Z" /></svg>
                    <svg v-else viewBox="0 0 24 24" aria-hidden="true"><path d="M16 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM5 20a7 5 0 0 1 14 0" /></svg>
                    <span>{{ act.role || '业务经办岗' }}</span>
                  </span>
                  <span v-if="act.kind === 'gate'" class="sod-badge">异人复核 Checker ≠ Maker</span>
                  <span v-else-if="activityGapCount(act) > 0" class="card-gap-badge">
                    {{ activityGapCount(act) }} 待接源
                  </span>
                </div>

                <h4>{{ act.name }}</h4>
                <p v-if="act.description" class="card-desc">{{ act.description }}</p>

                <div v-if="act.check_items?.length || act.outputs?.length" class="element-tags">
                  <span
                    v-for="(item, idx) in act.check_items"
                    :key="'c-' + idx"
                    class="el-chip"
                    :class="{ 'is-gap': isElementGap(item) }"
                  >
                    核对 · {{ item.label }}
                  </span>
                  <span
                    v-for="(out, idx) in act.outputs"
                    :key="'o-' + idx"
                    class="el-chip output"
                  >
                    核定 · {{ out.label }}
                  </span>
                </div>
              </article>

              <button
                v-if="canWrite"
                type="button"
                class="cell-corner-add"
                title="在本阶段新增人类岗位活动"
                aria-label="新增人类岗位活动"
                @click="quickAddActivity(stage.id, 'human')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
              </button>
            </div>

            <!-- ROW 2: AGENT DIGITAL EMPLOYEES (PROPOSALS & READ-ONLY ASSIST ONLY) -->
            <div class="lane-header lane-agent">
              <div class="lane-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24"><path d="M9 3h6M12 3v3M5 9h14v10H5zM9 13h.01M15 13h.01M9 17h6" /></svg>
              </div>
              <div>
                <strong>Agent 数智员工</strong>
                <span>辅助起草提案 · 零直写账本</span>
              </div>
            </div>

            <div
              v-for="stage in activeBlueprint.stages"
              :key="'agent-' + stage.id"
              class="lane-cell lane-agent-cell"
            >
              <div v-if="stageHasGate(stage)" class="gate-lockout-box" data-testid="agent-gate-lockout">
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 11V8a5 5 0 0 1 10 0v3M5 11h14v10H5z" /></svg>
                <span>终审门禁禁止 Agent 代批</span>
              </div>

              <template v-else>
                <article
                  v-for="act in laneActivities(stage, 'agent')"
                  :key="act.id"
                  :data-act-id="act.id"
                  class="act-card agent-card"
                  :class="{
                    selected: selectedActivity?.id === act.id,
                    'wire-source': wirePendingFrom === act.id,
                    'wire-candidate': wireMode && wirePendingFrom && wirePendingFrom !== act.id,
                    pulsing: highlightedActivityId === act.id,
                  }"
                  tabindex="0"
                  @click="onCardClick(stage, act)"
                  @keydown.enter.prevent="onCardClick(stage, act)"
                >
                  <div class="card-top">
                    <span class="role-badge agent-role">
                      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3v3M5 9h14v10H5zM9 13h.01M15 13h.01" /></svg>
                      <span>{{ act.role || '智能助手' }}</span>
                    </span>
                    <span class="agent-mode-tag">
                      {{ act.kind === 'extract_proposal' ? '仅产待核实提案' : '同阶段只读参考' }}
                    </span>
                  </div>

                  <h4>{{ act.name }}</h4>
                  <p v-if="act.description" class="card-desc">{{ act.description }}</p>

                  <div v-if="act.input_materials?.length || act.outputs?.length" class="element-tags">
                    <span v-for="m in act.input_materials" :key="m" class="el-chip doc">
                      原件 · {{ m }}
                    </span>
                    <span v-for="(out, idx) in act.outputs" :key="'ao-' + idx" class="el-chip proposal">
                      交接 · {{ out.label }}
                    </span>
                  </div>
                </article>

                <button
                  v-if="canWrite"
                  type="button"
                  class="cell-corner-add"
                  title="在本阶段新增 Agent 辅助活动"
                  aria-label="新增 Agent 辅助"
                  @click="quickAddActivity(stage.id, 'agent')"
                >
                  <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
                </button>
              </template>
            </div>

            <!-- ROW 3: SYSTEM FOUNDATION TRAY (WIRE-FREE AUTOMATIC EXECUTION) -->
            <div class="lane-header lane-system">
              <div class="lane-icon" aria-hidden="true">
                <svg viewBox="0 0 24 24"><path d="M4 6h16v4H4zM4 14h16v4H4zM7 8h.01M7 16h.01" /></svg>
              </div>
              <div>
                <strong>系统底数与规则托底</strong>
                <span>自动执行 · 无需画调用线</span>
              </div>
            </div>

            <div
              v-for="stage in activeBlueprint.stages"
              :key="'sys-' + stage.id"
              class="lane-cell lane-system-cell"
              title="系统底数同步、规则守卫与封签落账在后台自动托底执行，无需手工连接流转线"
            >
              <div
                v-for="act in laneActivities(stage, 'system')"
                :key="act.id"
                class="sys-tray-chip"
                :class="{ selected: selectedActivity?.id === act.id }"
                tabindex="0"
                @click="selectInspector(stage, act)"
                @keydown.enter.prevent="selectInspector(stage, act)"
              >
                <svg v-if="act.kind === 'sync_ledger'" viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3Zm0 6c0 1.7 3.6 3 8 3s8-1.3 8-3M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6" />
                </svg>
                <svg v-else-if="act.kind === 'guard_rule'" viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M12 3 4 7v6c0 5 3.4 7.8 8 9 4.6-1.2 8-4 8-9V7l-8-4Zm-3 9 2 2 4-4" />
                </svg>
                <svg v-else viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M7 11V8a5 5 0 0 1 10 0v3M5 11h14v9H5z" />
                </svg>
                <div class="sys-chip-copy">
                  <strong>{{ act.name }}</strong>
                  <code v-if="act.rule_expr">{{ act.rule_expr }}</code>
                  <code v-else-if="act.sync_dataset">{{ act.sync_dataset }}</code>
                </div>
              </div>

              <button
                v-if="canWrite"
                type="button"
                class="cell-corner-add"
                title="在本阶段新增系统托底同步或规则"
                aria-label="新增托底规则或同步"
                @click="quickAddActivity(stage.id, 'system')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
              </button>
            </div>

            <!-- ORTHOGONAL GOVERNANCE SVG CONNECTOR OVERLAY (ROWS 1 & 2 ONLY) -->
            <svg
              v-if="renderedEdges.length"
              class="connector-overlay"
              :width="svgSize.width"
              :height="svgSize.height"
              aria-label="业务权责流转连线"
              data-testid="governance-connector-svg"
            >
              <defs>
                <marker id="bp-arrow-flow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                  <path d="M 1 1.5 L 8.5 5 L 1 8.5 z" fill="var(--wire-flow)" />
                </marker>
                <marker id="bp-arrow-proposal" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                  <path d="M 1 1.5 L 8.5 5 L 1 8.5 z" fill="var(--wire-proposal)" />
                </marker>
                <marker id="bp-arrow-branch" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                  <path d="M 1 1.5 L 8.5 5 L 1 8.5 z" fill="var(--wire-branch)" />
                </marker>
                <marker id="bp-arrow-return" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                  <path d="M 1 1.5 L 8.5 5 L 1 8.5 z" fill="var(--wire-return)" />
                </marker>
              </defs>

              <g v-for="re in renderedEdges" :key="re.edge.id" :data-edge-kind="re.edge.kind">
                <path
                  :d="re.d"
                  class="wire-path"
                  :class="`wire-${re.edge.kind}`"
                  :marker-end="`url(#bp-arrow-${re.edge.kind})`"
                />
              </g>
            </svg>

            <button
              v-for="re in renderedEdges.filter(e => e.label)"
              :key="'lbl-' + re.edge.id"
              type="button"
              class="wire-label-pill"
              :class="[`pill-${re.edge.kind}`, { deletable: wireMode && canWrite }]"
              :style="{ left: `${re.labelX}px`, top: `${re.labelY}px` }"
              :title="wireMode && canWrite ? '点击删除该连线' : re.label"
              @click.stop="onEdgeLabelClick(re.edge)"
            >
              <span>{{ re.label }}</span>
              <strong v-if="wireMode && canWrite" aria-hidden="true">×</strong>
            </button>
          </div>
        </div>

        <!-- Right Human-Language Activity & Stage Inspector Drawer -->
        <aside v-if="selectedActivity && selectedStage" class="inspector-drawer" aria-label="业务活动权责配置抽屉" data-testid="activity-inspector">
          <div class="drawer-head">
            <div>
              <span class="drawer-lane-tag">{{ laneDisplayName(selectedActivity.lane) }} · {{ selectedStage.name }}</span>
              <h3>{{ selectedActivity.name }}</h3>
            </div>
            <button type="button" class="icon-btn" aria-label="关闭抽屉" @click="closeInspector">
              <svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6 6 18" /></svg>
            </button>
          </div>

          <div class="drawer-body">
            <label class="form-field">
              <span>活动名称</span>
              <input v-model.trim="editForm.name" type="text" :disabled="!canWrite" />
            </label>

            <label v-if="selectedActivity.lane !== 'system'" class="form-field">
              <span>{{ selectedActivity.lane === 'human' ? '负责人类岗位（Maker / Checker）' : '数智员工角色名称' }}</span>
              <input v-model.trim="editForm.role" type="text" :disabled="!canWrite" placeholder="如：客户经理、授信审查岗" />
            </label>

            <label v-if="selectedActivity.lane === 'human'" class="form-field">
              <span>岗位职责性质</span>
              <select v-model="editForm.kind" :disabled="!canWrite">
                <option value="entry">经办受理与录入</option>
                <option value="adjudicate">事实核实与冲突裁决（Maker）</option>
                <option value="gate">独立复核终审门禁（Checker ≠ Maker）</option>
              </select>
            </label>

            <label v-else-if="selectedActivity.lane === 'agent'" class="form-field">
              <span>Agent 辅助模式（严禁直写正式账本）</span>
              <select v-model="editForm.kind" :disabled="!canWrite">
                <option value="extract_proposal">解析原件起草候选《待核实单》</option>
                <option value="assist_readonly">同阶段只读线索初筛</option>
              </select>
            </label>

            <label v-else class="form-field">
              <span>系统自动托底类型</span>
              <select v-model="editForm.kind" :disabled="!canWrite">
                <option value="sync_ledger">自动同步外部台账消费列</option>
                <option value="guard_rule">自动公式计算与红线守卫</option>
                <option value="seal_commit">门禁放行后自动封签落账</option>
              </select>
            </label>

            <template v-if="editForm.kind === 'gate'">
              <label class="form-field">
                <span>最大允许退回补查次数</span>
                <input v-model.number="editForm.maxReturns" type="number" min="1" max="10" :disabled="!canWrite" />
              </label>
            </template>

            <template v-if="selectedActivity.lane === 'system' && editForm.kind === 'guard_rule'">
              <label class="form-field">
                <span>业务红线说明</span>
                <input v-model.trim="editForm.ruleIntent" type="text" :disabled="!canWrite" placeholder="如：抵质押率不得超过 70%" />
              </label>
              <label class="form-field">
                <span>确定性守卫条件式</span>
                <input v-model.trim="editForm.ruleExpr" type="text" :disabled="!canWrite" placeholder="如：confirmed_ltv_bps <= 7000" />
              </label>
            </template>

            <template v-if="selectedActivity.lane === 'agent' && editForm.kind === 'extract_proposal'">
              <div class="chip-editor">
                <span>输入原件材料编码（自动分流为作业凭证 MaterialSpec）</span>
                <div class="chip-list">
                  <span v-for="(m, idx) in editForm.materials" :key="m" class="editable-chip">
                    {{ m }}
                    <button v-if="canWrite" type="button" aria-label="移除材料" @click="editForm.materials.splice(idx, 1)">×</button>
                  </span>
                </div>
                <div v-if="canWrite" class="inline-adder">
                  <input
                    v-model.trim="newMaterialInput"
                    type="text"
                    placeholder="输入凭证编码如 M78，回车添加"
                    @keydown.enter.prevent="appendMaterialChip"
                  />
                  <button type="button" class="btn small subtle" @click="appendMaterialChip">添加</button>
                </div>
              </div>
            </template>

            <template v-if="selectedActivity.lane === 'human' && editForm.kind !== 'gate'">
              <div class="chip-editor">
                <span>本步需核对的业务信息（未接源项自动列入本蓝图供数对账表）</span>
                <div class="chip-list">
                  <span v-for="(ci, idx) in editForm.checkItems" :key="ci.label + idx" class="editable-chip">
                    {{ ci.entity_label ? `${ci.entity_label}·` : '' }}{{ ci.label }}
                    <button v-if="canWrite" type="button" aria-label="移除核查项" @click="editForm.checkItems.splice(idx, 1)">×</button>
                  </span>
                </div>
                <div v-if="canWrite" class="inline-adder">
                  <input
                    v-model.trim="newCheckItemLabel"
                    type="text"
                    placeholder="输入业务词如 破租承诺状态，回车添加"
                    data-testid="add-check-item-input"
                    @keydown.enter.prevent="appendCheckItem"
                  />
                  <button type="button" class="btn small subtle" @click="appendCheckItem">添加</button>
                </div>
              </div>

              <div class="chip-editor">
                <span>本步人工核定写回的结论项</span>
                <div class="chip-list">
                  <span v-for="(out, idx) in editForm.outputs" :key="out.label + idx" class="editable-chip">
                    {{ out.label }}
                    <button v-if="canWrite" type="button" aria-label="移除核定项" @click="editForm.outputs.splice(idx, 1)">×</button>
                  </span>
                </div>
                <div v-if="canWrite" class="inline-adder">
                  <input
                    v-model.trim="newOutputLabel"
                    type="text"
                    placeholder="输入核定项如 核定抵质押率 LTV，回车添加"
                    @keydown.enter.prevent="appendOutputItem"
                  />
                  <button type="button" class="btn small subtle" @click="appendOutputItem">添加</button>
                </div>
              </div>
            </template>

            <div v-if="selectedActivity.source_excerpt" class="excerpt-box">
              <strong>制度原文依据</strong>
              <p>{{ selectedActivity.source_excerpt }}</p>
            </div>
          </div>

          <div v-if="canWrite" class="drawer-foot">
            <button type="button" class="btn small danger-ghost" :disabled="saving" @click="deleteSelectedActivity">
              删除此项
            </button>
            <button type="button" class="btn small primary" data-testid="save-activity-btn" :disabled="saving || !editForm.name" @click="saveActivityEdits">
              {{ saving ? '保存编译中…' : '保存并同步本体草稿' }}
            </button>
          </div>
        </aside>
      </div>
    </div>

    <!-- =================================================================== -->
    <!-- VIEW 3: ONTOLOGY & FOUR-SOURCE SUPPLY PROJECTION (SINGLE BLUEPRINT) -->
    <!-- =================================================================== -->
    <div v-else-if="activeBlueprint" class="projection-workspace" data-testid="blueprint-projection-view">
      <!-- Anti-Bloat Physical Table Filtering Banner -->
      <div class="antibloat-banner" data-testid="antibloat-banner">
        <div class="antibloat-copy">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18l-7 8v6l-4-2v-4L3 5Z" /></svg>
          <div>
            <strong>「{{ activeBlueprint.name }}」独立消费作用域 · 物理防膨胀已生效</strong>
            <p>
              <template v-if="activeBlueprint.catalog_tables_total > 0">
                已接入物理库表 <b>{{ activeBlueprint.catalog_tables_total }}</b> 张 → 本蓝图仅认领自身消费的 <b>{{ activeBlueprint.claimed_tables_count }}</b> 张底表，自动过滤其余 <b>{{ activeBlueprint.filtered_tables_count }}</b> 张未消费表不入本体；
              </template>
              <template v-else>
                本蓝图仅按需编译自身消费的 <b>{{ activeBlueprint.compiled_entities.length }}</b> 个业务对象与 <b>{{ activeBlueprint.compiled_materials.length }}</b> 份作业凭证；
              </template>
              原件材料已分流至作业凭证目录（MaterialSpec），零旧 Journey 生成。
            </p>
          </div>
        </div>
        <div class="antibloat-links">
          <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyDefinitionLibrary', query: context }">
            本体总览 ↗
          </router-link>
          <router-link class="ghost-link" :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } }">
            行动类型 ↗
          </router-link>
        </div>
      </div>

      <div class="projection-grid">
        <!-- Left Column: Compiled Ontology Skeleton Scoped to This Blueprint -->
        <section class="compiled-skeleton" aria-label="本蓝图编译产出的本体与治理契约">
          <div class="panel-header">
            <h2>本蓝图编译投影骨架</h2>
            <span>仅展示「{{ activeBlueprint.name }}」实际消费与产出的定义</span>
          </div>

          <div class="skeleton-group">
            <h3>涉及业务对象 <span>{{ activeBlueprint.compiled_entities.length }}</span></h3>
            <div class="compiled-card-list">
              <div v-for="ent in activeBlueprint.compiled_entities" :key="ent.key" class="compiled-card">
                <div class="compiled-card-top">
                  <div class="ent-title">
                    <OntologyBadge :kind="ent.key" resource="object" :size="22" />
                    <strong>{{ ent.label }}</strong>
                    <code>{{ ent.key }}</code>
                    <span class="scope-share-tag" :class="ent.shared_with_base ? 'shared' : 'exclusive'">
                      {{ ent.shared_with_base ? '跨场景共享对象' : '本蓝图新建对象' }}
                    </span>
                  </div>
                  <router-link
                    class="mini-link"
                    :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: ent.key } }"
                  >
                    精修对象 ↗
                  </router-link>
                </div>
                <div class="compiled-meta">
                  <span>主键 <code>{{ ent.primary_key }}</code></span>
                  <span>
                    · 本蓝图消费 <b>{{ ent.scoped_property_count ?? ent.property_count }}</b> 项属性
                    <template v-if="ent.shared_with_base && ent.property_count > (ent.scoped_property_count ?? ent.property_count)">
                      （对象全量 {{ ent.property_count }} 项）
                    </template>
                  </span>
                  <span v-if="ent.trace_stages?.length">· 涉及：{{ ent.trace_stages.join('、') }}</span>
                </div>
                <div v-if="ent.scoped_properties?.length" class="scoped-prop-chips">
                  <code v-for="sp in ent.scoped_properties" :key="sp">{{ sp }}</code>
                </div>
              </div>
            </div>
          </div>

          <div v-if="activeBlueprint.compiled_relations.length" class="skeleton-group">
            <h3>业务关联与承载关系 <span>{{ activeBlueprint.compiled_relations.length }}</span></h3>
            <div class="compiled-card-list">
              <div v-for="rel in activeBlueprint.compiled_relations" :key="rel.key" class="compiled-card">
                <div class="compiled-card-top">
                  <div class="ent-title">
                    <OntologyBadge :kind="rel.key" resource="relation" :size="22" />
                    <strong>{{ rel.label }}</strong>
                    <code>{{ rel.cardinality }}</code>
                  </div>
                  <span v-if="rel.backing_entity" class="backing-chip">
                    由「{{ rel.backing_entity_label || rel.backing_entity }}」承载多笔记录
                  </span>
                </div>
                <div class="compiled-meta">
                  <span><code>{{ rel.source_entity }}</code> → <code>{{ rel.target_entity }}</code></span>
                </div>
              </div>
            </div>
          </div>

          <div v-if="activeBlueprint.compiled_materials.length" class="skeleton-group">
            <h3>作业凭证契约（不污染商业实体图谱） <span>{{ activeBlueprint.compiled_materials.length }}</span></h3>
            <div class="compiled-card-list">
              <div v-for="mat in activeBlueprint.compiled_materials" :key="mat.code" class="compiled-card">
                <div class="compiled-card-top">
                  <div class="ent-title">
                    <span class="mat-code-badge">{{ mat.code }}</span>
                    <strong>{{ mat.name }}</strong>
                  </div>
                  <span class="slot-state" :class="mat.slot_bound ? 'ok' : 'gap'">
                    {{ mat.slot_bound ? '已绑上传槽位' : '待绑上传槽位' }}
                  </span>
                </div>
                <div class="compiled-meta">
                  <span>挂载对象 <code>{{ mat.target_entity }}</code></span>
                  <span v-if="mat.max_age_days">· 有效期 {{ mat.max_age_days }} 天</span>
                </div>
              </div>
            </div>
          </div>

          <div class="skeleton-group">
            <h3>受控人类行动与守卫规则 <span>{{ activeBlueprint.compiled_actions.length + activeBlueprint.compiled_rules.length }}</span></h3>
            <div class="compiled-card-list">
              <div v-for="act in activeBlueprint.compiled_actions" :key="act.key" class="compiled-card">
                <div class="compiled-card-top">
                  <div class="ent-title">
                    <OntologyBadge :kind="act.key" resource="action" :size="20" />
                    <strong>{{ act.label }}</strong>
                  </div>
                  <span class="sod-mini">仅限人类 · {{ act.checker_role ? `${act.maker_role || '经办'} → ${act.checker_role}复核` : '受控写入' }}</span>
                </div>
              </div>
              <div v-for="rule in activeBlueprint.compiled_rules" :key="rule.id" class="compiled-card">
                <div class="compiled-card-top">
                  <div class="ent-title">
                    <OntologyBadge :kind="rule.id" resource="logic" :size="20" />
                    <strong>{{ rule.name }}</strong>
                  </div>
                  <code>{{ rule.expression }}</code>
                </div>
                <div class="compiled-meta">
                  <span>{{ rule.intent }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- Right Column: Four-Source Supply & DataGap Reconciliation Table -->
        <section class="supply-ledger" aria-label="四源供数对账与缺口消解表">
          <div class="panel-header">
            <div>
              <h2>本蓝图四源供数对账表</h2>
              <span>全部消费字段与凭证收件槽须明确来源后方可发布生效本体</span>
            </div>
            <div class="supply-filters" role="group" aria-label="供数状态筛选">
              <button
                type="button"
                :class="{ active: supplyFilter === 'all' }"
                @click="supplyFilter = 'all'"
              >
                全部 {{ activeBlueprint.supply_items.length }}
              </button>
              <button
                type="button"
                data-testid="filter-gaps-only"
                :class="{ active: supplyFilter === 'gaps' }"
                @click="supplyFilter = 'gaps'"
              >
                待消解缺口 {{ activeBlueprint.data_gap_count }}
              </button>
              <button
                type="button"
                :class="{ active: supplyFilter === 'ready' }"
                @click="supplyFilter = 'ready'"
              >
                已就绪 {{ activeBlueprint.supply_items.length - activeBlueprint.data_gap_count }}
              </button>
            </div>
          </div>

          <div class="supply-list">
            <article
              v-for="item in filteredSupplyItems"
              :key="item.id"
              :data-binding-id="item.id"
              class="supply-row"
              :class="{ 'is-gap': item.is_gap, pulsing: highlightedBindingId === item.id }"
            >
              <div class="supply-main">
                <div class="supply-title-line">
                  <span v-if="item.target_kind === 'material'" class="mat-code-badge">{{ item.material_code }}</span>
                  <span v-else class="ent-tag">{{ item.entity_label || item.entity }}</span>
                  <strong>{{ item.label }}</strong>
                  <code class="type-pill">{{ item.target_kind === 'material' ? 'MaterialSpec' : item.property_type }}</code>
                  <span v-if="item.stage_name" class="stage-origin-tag">{{ item.stage_name }}</span>
                </div>

                <div class="supply-status-line">
                  <span class="source-badge" :class="item.is_gap ? 'gap' : `src-${item.supply_source}`">
                    {{ describeSupplyBadge(item) }}
                  </span>
                  <span v-if="item.is_gap" class="gap-reason">{{ item.gap_reason }}</span>
                  <span v-else class="ready-detail">{{ describeSupplyDetail(item) }}</span>
                </div>
              </div>

              <div v-if="canWrite" class="supply-actions">
                <template v-if="item.target_kind === 'material'">
                  <button
                    v-if="!item.slot_bound"
                    type="button"
                    class="btn small primary"
                    :data-testid="`bind-slot-${item.material_code}`"
                    :disabled="saving"
                    @click="bindMaterialUploadSlot(item)"
                  >
                    绑定案件上传槽位
                  </button>
                  <span v-else class="done-tag">槽位已就绪</span>
                </template>

                <template v-else>
                  <div class="action-cluster">
                    <select
                      v-if="availableMaterialCodes.length"
                      class="inline-select"
                      :aria-label="`将 ${item.label} 绑定文档抽取`"
                      :data-testid="`bind-doc-${item.property}`"
                      :value="item.supply_source === 'doc' ? item.doc_material_code : ''"
                      :disabled="saving"
                      @change="onBindDocSelect(item, $event)"
                    >
                      <option value="">绑文档抽取…</option>
                      <option v-for="m in availableMaterialCodes" :key="m.code" :value="m.code">
                        抽取 {{ m.code }} · {{ m.name }}
                      </option>
                    </select>

                    <button
                      type="button"
                      class="btn small"
                      :data-testid="`open-table-bind-${item.property}`"
                      :disabled="saving"
                      @click="openTableBindEditor(item)"
                    >
                      绑物理表列
                    </button>

                    <button
                      v-if="item.supply_source !== 'input'"
                      type="button"
                      class="btn small ghost"
                      :data-testid="`bind-input-${item.property}`"
                      :disabled="saving"
                      @click="bindPropertyAsHumanInput(item)"
                    >
                      设为人工录入
                    </button>
                  </div>
                </template>
              </div>

              <div v-if="editingTableBindingId === item.id" class="table-bind-box" data-testid="inline-table-binder">
                <template v-if="availableDatasets.length">
                  <label>
                    物理表
                    <select v-model="tableBindForm.dataset" @change="onPickCatalogDataset">
                      <option value="">选择物理表…</option>
                      <option v-for="ds in availableDatasets" :key="ds.id" :value="ds.id">
                        {{ ds.id }}（{{ ds.name }}）
                      </option>
                    </select>
                  </label>
                  <label>
                    源字段列
                    <select v-model="tableBindForm.column">
                      <option value="">选择列…</option>
                      <option v-for="col in selectedCatalogColumns" :key="col.name" :value="col.name">
                        {{ col.name }} ({{ col.type }}{{ col.sample ? ` · 例 ${col.sample}` : '' }})
                      </option>
                    </select>
                  </label>
                </template>
                <template v-else>
                  <label>
                    物理表标识
                    <input v-model.trim="tableBindForm.dataset" type="text" placeholder="如 t_credit_facility" />
                  </label>
                  <label>
                    源字段列
                    <input v-model.trim="tableBindForm.column" type="text" placeholder="如 exposure_amt" />
                  </label>
                </template>

                <label v-if="item.property_type === 'money_fen' || item.property_type === 'rate_bps'">
                  单位换算
                  <select v-model="tableBindForm.unitTransform">
                    <option value="">原值精确匹配</option>
                    <option v-if="item.property_type === 'money_fen'" value="yuan_to_fen">元 → 分 (×100)</option>
                    <option v-if="item.property_type === 'money_fen'" value="wanyuan_to_fen">万元 → 分 (×1000000)</option>
                    <option v-if="item.property_type === 'rate_bps'" value="percent_to_bps">百分比 → 基点 bps (×100)</option>
                  </select>
                </label>

                <div class="table-bind-btns">
                  <button
                    type="button"
                    class="btn small primary"
                    :disabled="saving || !tableBindForm.dataset || !tableBindForm.column"
                    @click="confirmTableBind(item)"
                  >
                    确认绑定
                  </button>
                  <button type="button" class="btn small ghost" @click="editingTableBindingId = ''">取消</button>
                </div>
              </div>
            </article>
          </div>
        </section>
      </div>
    </div>

    <OntologyPublishModal
      v-if="publishingDraft && draft"
      :draft="draft"
      @close="publishingDraft = false"
      @published="onPublished"
    />
  </section>
</template>

<script setup lang="ts">
import { useEventListener, useResizeObserver } from '@vueuse/core'
import { useMessage } from 'naive-ui'
import { computed, inject, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  critiqueSolution,
  DesignError,
  diagnoseBlueprint,
  downloadSolutionPack,
  extractBlueprintFromProse,
  getOntologyDraft,
  listSolutionReferences,
  saveOntologyDraft,
  type BlueprintActivityDef,
  type BlueprintActivityKind,
  type BlueprintAnchorMode,
  type BlueprintDef,
  type BlueprintDiagnosticItem,
  type BlueprintDiagnosticReport,
  type BlueprintEdgeDef,
  type BlueprintEdgeKind,
  type BlueprintElementRef,
  type BlueprintExtractResponse,
  type BlueprintLane,
  type BlueprintStageDef,
  type BlueprintSupplyItemView,
  type BlueprintView,
  type OntologyDraft,
  type PublishOntologyResponse,
  type ReferenceSolutionTemplate,
  type SolutionArchEdgeDef,
  type SolutionArchNodeDef,
  type SolutionCritiqueItem,
  type SolutionCritiqueReport,
  type SolutionResourceNavTarget,
} from '../api/ontologyDesign.api'
import OntologyBadge from '../components/OntologyBadge.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import SolutionArchCanvas from '../components/SolutionArchCanvas.vue'
import SolutionDrawerPanels from '../components/SolutionDrawerPanels.vue'
import { bindBlueprintCopilot } from '../composables/blueprintCopilot'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { solutionDirectoryKey } from '../composables/solutionNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

type PresetKey = 'credit' | 'supply_chain' | 'post_loan'

const PRESET_CONFIGS: Record<PresetKey, { name: string; sourceDocName: string; prose: string; anchorMode: BlueprintAnchorMode }> = {
  credit: {
    name: '对公授信尽调与押品核验蓝图',
    sourceDocName: '对公授信尽调作业指导书 v2.4',
    anchorMode: 'matter',
    prose: `1. 进件与底数核查：客户经理受理企业授信进件，核对借款企业统一社会信用代码、申请授信敞口金额与融资用途；关联筛查助手在同阶段只读初筛对外互保圈线索供客户经理参考；系统自动同步行内信贷底表消费列。
2. 押品与租赁穿透：材料提取助手解析不动产评估报告（M56）与押品租赁合同及破租承诺函（M78），起草候选《待核实单》交客户经理；客户经理逐项裁决押品评估净值与破租承诺状态，核定抵质押率 LTV；系统自动执行 LTV ≤ 70% 红线守卫核算。
3. 增信方案调整：若 LTV > 70%，分流至客户经理落实追加保证金或调降授信敞口方案；若 LTV ≤ 70%，直达独立审查。
4. 独立审查与封签：授信审查岗执行异人独立复核终审门禁（禁止客户经理自审自批、禁止 Agent 代批），未通过退回押品穿透阶段补查（限 2 次）；审查放行后系统自动封签案卷并落正式账本。`,
  },
  supply_chain: {
    name: '供应链应收账款保理准入蓝图',
    sourceDocName: '供应链保理业务操作规程 v1.8',
    anchorMode: 'matter',
    prose: `1. 贸易背景与核心额度初核：供应链客户经理受理供应商保理申请，核对供应商信用代码与申请保理融资金额，确认核心企业买方名称；系统自动同步客户主档消费列。
2. 发票查验与买方确权穿透：贸易单证提取助手解析增值税电子发票查验单（M31）及中登网应收账款转让登记证明（M34）产出《待核实单》；供应链客户经理裁决发票含税金额、核心买方确权状态并核定保理融资比例；系统执行融资成数 ≤ 80% 红线守卫。
3. 保理独立终审与封签：保理审查岗异人独立复核贸易真实性与唯一登记顺位，存疑退回补查（限 2 次），通过后自动封签并落保理正式账本。`,
  },
  post_loan: {
    name: '押品贷后重估与风险预警处置蓝图',
    sourceDocName: '押品贷后动态重估管理办法 v3.0',
    anchorMode: 'matter',
    prose: `1. 市价异动监测与任务立案：贷后管户经理根据市价异动监测登记贷后重估范围与触发原因；估值监测助手同阶段只读拉取周边近期成交均价供管户经理参考。
2. 现场查勘提取与重估裁决：材料提取助手解析贷后现场查勘与重估报告（M82）起草《待核实单》；贷后管户经理认定最新重估净值；系统校验重估净值有效性。
3. 风险资产独立复核封签：风险资产管理岗异人独立复核查勘依据与折价合理性，通过后自动封签并更新押品重估台账。`,
  },
}

const starterPresets = [
  {
    key: 'credit' as const,
    title: '对公授信尽调与押品核验',
    scope: '按每笔融资项跟踪',
    stages: '4 阶段 · 含 LTV 条件分流与异人终审',
    summary: '覆盖进件底数、评估与租赁合同（M56/M78）穿透、超 70% 增信分流及授信审查岗独立复核。',
  },
  {
    key: 'supply_chain' as const,
    title: '供应链应收账款保理准入',
    scope: '按每笔保理申请跟踪',
    stages: '3 阶段 · 含发票/中登登记（M31/M34）核验',
    summary: '覆盖供应商与核心买方额度初核、增值税发票与中登网确权穿透及保理审查岗独立终审。',
  },
  {
    key: 'post_loan' as const,
    title: '押品贷后重估与风险预警处置',
    scope: '按每笔贷后重估任务跟踪',
    stages: '3 阶段 · 含现场查勘报告（M82）复核',
    summary: '覆盖市价跌幅触发立案、现场查勘重估提取裁决及风险资产管理岗独立复核封签。',
  },
]

const route = useRoute()
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey, {})
const solutionDirectory = inject(solutionDirectoryKey)

const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const saving = ref(false)
const extracting = ref(false)
const diagnosing = ref(false)
const publishingDraft = ref(false)
const creatingNew = ref(false)
const errorBanner = ref('')

// Catalog directory filter state
const catalogFilter = ref<'all' | 'gaps' | 'ready' | 'changed'>('all')
const catalogEntityFilter = ref('')
const catalogQuery = ref('')

// Selected blueprint ID is strictly driven by URL query (?blueprint=<id>) so clicking left-nav "业务蓝图" always shows the Catalog list!
const selectedBlueprintKey = computed(() =>
  typeof route.query.blueprint === 'string' ? route.query.blueprint.trim() : '',
)
type SolutionDesignerTab = 'arch' | 'swimlane' | 'projection'
function parseRouteTab(raw: unknown): SolutionDesignerTab {
  if (raw === 'arch') return 'arch'
  if (raw === 'projection') return 'projection'
  return 'swimlane'
}
const activeTab = ref<SolutionDesignerTab>(parseRouteTab(route.query.tab))
const supplyFilter = ref<'all' | 'gaps' | 'ready'>('all')
const diagnosticReport = shallowRef<BlueprintDiagnosticReport>()
const drawerMode = ref<'' | 'references' | 'critic'>('')
const referenceTemplates = shallowRef<ReferenceSolutionTemplate[]>([])
const loadingReferences = ref(false)
const critiqueReport = shallowRef<SolutionCritiqueReport>()
const critiquing = ref(false)
const highlightedArchNodeId = ref('')
const highlightedArchEdgeId = ref('')
const uploadedSketchName = ref('')

// Cold-start wizard state
const wizard = reactive<{
  name: string
  sourceDocName: string
  prose: string
  anchorMode: BlueprintAnchorMode
  checkCatalog: boolean
}>({
  ...PRESET_CONFIGS.credit,
  checkCatalog: true,
})
const previewResult = shallowRef<BlueprintExtractResponse>()

// Wire editing state
const wireMode = ref(false)
const wirePendingFrom = ref('')
const newWireKind = ref<BlueprintEdgeKind>('flow')
const newWireCondition = ref('')

// Right activity inspector state
const selectedStageId = ref('')
const selectedActivityId = ref('')
const editForm = reactive<{
  name: string
  role: string
  kind: BlueprintActivityKind
  maxReturns: number
  ruleIntent: string
  ruleExpr: string
  materials: string[]
  checkItems: BlueprintElementRef[]
  outputs: BlueprintElementRef[]
}>({
  name: '',
  role: '',
  kind: 'adjudicate',
  maxReturns: 2,
  ruleIntent: '',
  ruleExpr: '',
  materials: [],
  checkItems: [],
  outputs: [],
})
const newMaterialInput = ref('')
const newCheckItemLabel = ref('')
const newOutputLabel = ref('')

// Highlighting & table binder state
const highlightedStageId = ref('')
const highlightedActivityId = ref('')
const highlightedBindingId = ref('')
const editingTableBindingId = ref('')
const tableBindForm = reactive({
  dataset: '',
  column: '',
  unitTransform: '',
})

const canWrite = computed(() => Boolean(draft.value?.can_write))
const blueprints = computed<BlueprintView[]>(() => draft.value?.blueprints ?? [])
const totalCatalogGaps = computed(() =>
  blueprints.value.reduce((sum, bp) => sum + (bp.data_gap_count || 0), 0),
)
const totalLiveArchNodes = computed(() =>
  blueprints.value.reduce((sum, bp) => sum + (bp.arch_graph?.live_resource_count || 0), 0),
)
const showingReferencesView = computed(
  () => !activeBlueprint.value && !creatingNew.value && route.query.view === 'references',
)
const availableDatasets = computed(() => draft.value?.available_datasets ?? [])
const selectedCatalogColumns = computed(() => {
  const ds = availableDatasets.value.find(d => d.id === tableBindForm.dataset)
  return ds?.columns ?? []
})

// Active blueprint is defined ONLY when selectedBlueprintKey matches an item in blueprints
const activeBlueprint = computed<BlueprintView | undefined>(() => {
  const key = selectedBlueprintKey.value
  if (!key) return undefined
  return blueprints.value.find(b => b.id === key)
})

const catalogTabs = computed(() => [
  { key: 'all' as const, label: '全部', count: blueprints.value.length },
  { key: 'gaps' as const, label: '待消解缺口', count: blueprints.value.filter(b => b.data_gap_count > 0).length },
  { key: 'ready' as const, label: '供数已齐', count: blueprints.value.filter(b => b.data_gap_count === 0).length },
  { key: 'changed' as const, label: '草稿变更', count: blueprints.value.filter(b => b.changed).length },
])

const distinctAnchorEntities = computed(() => {
  const map = new Map<string, string>()
  for (const bp of blueprints.value) {
    const key = bp.tracked_entity || bp.subject_entity
    const label = bp.tracked_entity_label || bp.subject_entity_label || key
    if (key && label && !map.has(key)) map.set(key, label)
  }
  return Array.from(map.entries()).map(([key, label]) => ({ key, label }))
})

const filteredCatalogBlueprints = computed(() => {
  const q = catalogQuery.value.toLowerCase()
  return blueprints.value.filter(bp => {
    if (catalogFilter.value === 'gaps' && bp.data_gap_count === 0) return false
    if (catalogFilter.value === 'ready' && bp.data_gap_count > 0) return false
    if (catalogFilter.value === 'changed' && !bp.changed) return false
    if (catalogEntityFilter.value) {
      const anchor = bp.tracked_entity || bp.subject_entity
      if (anchor !== catalogEntityFilter.value) return false
    }
    if (!q) return true
    const hay = [
      bp.name,
      bp.id,
      bp.description,
      bp.source_doc_name,
      bp.tracked_entity_label,
      bp.subject_entity_label,
      ...bp.compiled_entities.map(e => `${e.label} ${e.key}`),
    ]
      .filter(Boolean)
      .join(' ')
      .toLowerCase()
    return hay.includes(q)
  })
})

const availableMaterialCodes = computed(() => activeBlueprint.value?.compiled_materials ?? [])

const filteredSupplyItems = computed(() => {
  const items = activeBlueprint.value?.supply_items ?? []
  if (supplyFilter.value === 'gaps') return items.filter(i => i.is_gap)
  if (supplyFilter.value === 'ready') return items.filter(i => !i.is_gap)
  return items
})

const selectedStage = computed(() =>
  activeBlueprint.value?.stages.find(s => s.id === selectedStageId.value),
)
const selectedActivity = computed(() =>
  selectedStage.value?.activities.find(a => a.id === selectedActivityId.value),
)

function resetCatalogFilters() {
  setCatalogFilter('all')
  catalogEntityFilter.value = ''
  catalogQuery.value = ''
}

function setCatalogFilter(next: 'all' | 'gaps' | 'ready' | 'changed') {
  catalogFilter.value = next
  const targetRouteName = route.name === 'CognitiveBusinessBlueprints' ? 'CognitiveBusinessBlueprints' : 'CognitiveSolutionDesigner'
  void router.replace({
    name: targetRouteName,
    query: {
      ...context.value,
      ...(next === 'gaps' || next === 'ready' ? { filter: next } : {}),
    },
  })
}

function summarizeStageRoles(st: BlueprintStageDef): string {
  const roles = Array.from(
    new Set(
      (st.activities ?? [])
        .filter(a => a.lane !== 'system')
        .map(a => a.role || (a.lane === 'agent' ? '数智助手' : '经办岗')),
    ),
  )
  return roles.length ? roles.join(' · ') : '系统自动托底'
}

function syncNavCounts(doc?: OntologyDraft) {
  syncOntologyDraftCounts(doc, counts, resourceCounts)
  if (solutionDirectory && doc) {
    solutionDirectory.loaded = true
    solutionDirectory.canWrite = Boolean(doc.can_write)
    solutionDirectory.solutions = (doc.blueprints ?? []).map(bp => ({
      id: bp.id,
      name: bp.name,
      stageCount: bp.stages?.length ?? 0,
      gapCount: bp.data_gap_count ?? 0,
      liveNodeCount: bp.arch_graph?.live_resource_count ?? 0,
      changed: Boolean(bp.changed),
      status: bp.status || (bp.changed ? 'modified' : 'published'),
    }))
  }
}

function navigateToBlueprint(bpId: string, tab: SolutionDesignerTab = 'swimlane') {
  creatingNew.value = false
  activeTab.value = tab
  closeInspector()
  diagnosticReport.value = undefined
  const targetRouteName = route.name === 'CognitiveBusinessBlueprints' ? 'CognitiveBusinessBlueprints' : 'CognitiveSolutionDesigner'
  void router.replace({
    name: targetRouteName,
    query: {
      ...context.value,
      ...(bpId ? { blueprint: bpId, ...(tab !== 'swimlane' ? { tab } : {}) } : {}),
    },
  })
}

function openBlueprintInstance(bpId: string, tab: SolutionDesignerTab = 'swimlane') {
  navigateToBlueprint(bpId, tab)
}

function backToCatalog() {
  wireMode.value = false
  wirePendingFrom.value = ''
  navigateToBlueprint('')
}

let loadTicket = 0
async function load() {
  const id = ++loadTicket
  loading.value = true
  errorBanner.value = ''
  try {
    const doc = await getOntologyDraft()
    if (id !== loadTicket) return
    draft.value = doc
    syncNavCounts(doc)
    void loadReferenceLibrary()
    // If URL points to a deleted/non-existent blueprint, cleanly fall back to catalog directory
    if (selectedBlueprintKey.value && !doc.blueprints.some(b => b.id === selectedBlueprintKey.value)) {
      backToCatalog()
    }
    void scheduleMeasureConnectors()
  } catch (e) {
    if (id === loadTicket) {
      errorBanner.value = e instanceof Error ? e.message : '读取业务蓝图目录失败，请稍后重试。'
    }
  } finally {
    if (id === loadTicket) loading.value = false
  }
}

function cloneBlueprintDef(view: BlueprintView): BlueprintDef {
  return JSON.parse(JSON.stringify({
    id: view.id,
    name: view.name,
    description: view.description,
    solution_ref: view.solution_ref,
    solution_version: view.solution_version,
    source_doc_name: view.source_doc_name,
    source_prose: view.source_prose,
    concurrency_question: view.concurrency_question,
    anchor_mode: view.anchor_mode,
    tracked_entity: view.tracked_entity,
    tracked_entity_label: view.tracked_entity_label,
    subject_entity: view.subject_entity,
    subject_entity_label: view.subject_entity_label,
    check_catalog: view.check_catalog,
    entities: view.entities,
    relations: view.relations,
    materials: view.materials,
    stages: view.stages,
    edges: view.edges,
    supply_bindings: view.supply_bindings,
    arch_groups: view.arch_groups,
    arch_nodes: view.arch_nodes,
    arch_edges: view.arch_edges,
  }))
}

async function persistBlueprint(action: 'create' | 'update' | 'delete', bp: BlueprintDef, successNote?: string) {
  if (!draft.value) return false
  saving.value = true
  errorBanner.value = ''
  try {
    const next = await saveOntologyDraft(draft.value, {
      action,
      kind: 'blueprint',
      key: bp.id,
      label: bp.name,
      description: bp.description,
      ...(action !== 'delete' ? { blueprint: bp } : {}),
    })
    draft.value = next
    syncNavCounts(next)
    diagnosticReport.value = undefined
    if (successNote) message.success(successNote)
    if (action === 'create') {
      navigateToBlueprint(bp.id, 'swimlane')
    } else if (action === 'delete' && selectedBlueprintKey.value === bp.id) {
      backToCatalog()
    }
    await nextTick()
    void scheduleMeasureConnectors()
    return true
  } catch (e) {
    if (e instanceof DesignError && e.status === 409) {
      errorBanner.value = '共享草稿已被其他成员更新，正在刷新最新版本…'
      await load()
    } else {
      errorBanner.value = e instanceof Error ? e.message : '操作业务蓝图草稿失败。'
    }
    return false
  } finally {
    saving.value = false
  }
}

// Preset & Cold-start actions
function applyPreset(presetKey: PresetKey) {
  const cfg = PRESET_CONFIGS[presetKey]
  wizard.name = cfg.name
  wizard.sourceDocName = cfg.sourceDocName
  wizard.prose = cfg.prose
  wizard.anchorMode = cfg.anchorMode
  previewResult.value = undefined
}

function openCreateWizard(presetKey?: PresetKey, syncRoute = true) {
  previewResult.value = undefined
  if (presetKey) {
    applyPreset(presetKey)
  } else {
    // Default to the next unused preset so creating a 2nd or 3rd blueprint gives a distinct business scenario immediately
    const existingIds = new Set(blueprints.value.map(b => b.id))
    if (!existingIds.has('corporate_credit_due_diligence')) applyPreset('credit')
    else if (!existingIds.has('supply_chain_factoring_onboarding')) applyPreset('supply_chain')
    else applyPreset('post_loan')
  }
  creatingNew.value = true
  if (syncRoute && route.query.view !== 'create') {
    const targetRouteName = route.name === 'CognitiveBusinessBlueprints' ? 'CognitiveBusinessBlueprints' : 'CognitiveSolutionDesigner'
    void router.replace({
      name: targetRouteName,
      query: { ...context.value, view: 'create' },
    })
  }
}

function cancelCreateWizard() {
  creatingNew.value = false
  previewResult.value = undefined
  if (route.query.view === 'create') {
    backToCatalog()
  }
}

async function duplicateBlueprintInstance(bp: BlueprintView) {
  const cloned = cloneBlueprintDef(bp)
  cloned.id = uniqueBlueprintId(`${bp.id}_copy`)
  cloned.name = `${bp.name}（副本）`
  await persistBlueprint('create', cloned, `已复制为独立蓝图「${cloned.name}」`)
}

async function deleteBlueprintInstance(bp: BlueprintView) {
  const dummy = cloneBlueprintDef(bp)
  await persistBlueprint('delete', dummy, `已删除业务蓝图「${bp.name}」`)
}

async function runPreviewExtract() {
  if (!wizard.prose.trim()) return
  extracting.value = true
  errorBanner.value = ''
  try {
    previewResult.value = await extractBlueprintFromProse({
      name: wizard.name,
      source_doc_name: wizard.sourceDocName,
      prose: wizard.prose,
      anchor_mode: wizard.anchorMode,
      check_catalog: wizard.checkCatalog,
    })
  } catch (e) {
    errorBanner.value = e instanceof Error ? e.message : '提取流程阶段预览失败。'
  } finally {
    extracting.value = false
  }
}

function uniqueBlueprintId(candidate: string): string {
  const base = candidate || 'business_blueprint'
  const existing = new Set(blueprints.value.map(b => b.id))
  if (!existing.has(base)) return base
  let seq = 2
  while (existing.has(`${base}_${seq}`)) seq++
  return `${base}_${seq}`
}

async function confirmCreateFromWizard() {
  if (!wizard.prose.trim()) return
  let bp = previewResult.value?.blueprint
  if (!bp || bp.anchor_mode !== wizard.anchorMode) {
    await runPreviewExtract()
    bp = previewResult.value?.blueprint
  }
  if (!bp) return
  const payload: BlueprintDef = JSON.parse(JSON.stringify(bp))
  payload.id = uniqueBlueprintId(payload.id)
  if (wizard.name.trim()) payload.name = wizard.name.trim()
  if (uploadedSketchName.value) {
    payload.arch_nodes = [
      ...(payload.arch_nodes ?? []),
      {
        id: `arch_vision_${Date.now().toString(36)}`,
        tier: 'component',
        category: 'external_system',
        group_id: 'data_integration',
        label: `白板识别外部源 (${uploadedSketchName.value})`,
        description: '由 AIP Architect 依据上传架构草图识别出的外部集成节点，待人工架构师确认',
        ai_draft: true,
        verified: false,
      },
    ]
  }
  const ok = await persistBlueprint('create', payload, `已创建独立业务方案「${payload.name}」`)
  if (ok) {
    previewResult.value = undefined
    uploadedSketchName.value = ''
  }
}

async function createBlankBlueprint() {
  const id = uniqueBlueprintId('custom_business_blueprint')
  const blank: BlueprintDef = {
    id,
    name: wizard.name.trim() || `自定义业务权责蓝图 ${blueprints.value.length + 1}`,
    description: '手工编排的独立阶段人机分工与供数对账蓝图',
    anchor_mode: wizard.anchorMode,
    tracked_entity: 'BusinessMatter',
    tracked_entity_label: '业务申请项',
    subject_entity: 'CustomerOrg',
    subject_entity_label: '客户主体',
    stages: [
      {
        id: 'stage_01',
        order: 1,
        name: '受理与建档',
        goal: '经办岗建档录入核心申请要素',
        activities: [
          {
            id: 'act_s1_entry',
            lane: 'human',
            kind: 'entry',
            name: '业务进件建档',
            role: '业务经办岗',
            check_items: [{ entity: 'BusinessMatter', entity_label: '业务申请项', property: 'apply_amount_fen', label: '申请金额', property_type: 'money_fen' }],
          },
          { id: 'act_s1_sync', lane: 'system', kind: 'sync_ledger', name: '自动同步客户主档消费列', role: '系统自动托底' },
        ],
      },
      {
        id: 'stage_02',
        order: 2,
        name: '材料核实与裁决',
        goal: '智能提取附件待核实单，经办岗逐项裁决',
        activities: [
          {
            id: 'act_s2_agent',
            lane: 'agent',
            kind: 'extract_proposal',
            name: '解析附件起草待核实单',
            role: '材料提取助手',
            input_materials: ['M01'],
            outputs: [{ kind: 'deliverable', label: '《待核实单》' }],
          },
          {
            id: 'act_s2_maker',
            lane: 'human',
            kind: 'adjudicate',
            name: '核实材料并认定结论',
            role: '业务经办岗',
            outputs: [{ entity: 'BusinessMatter', entity_label: '业务申请项', property: 'verified_conclusion', label: '经办核实结论', property_type: 'string' }],
          },
        ],
      },
      {
        id: 'stage_03',
        order: 3,
        name: '独立复核与封签',
        goal: '异人独立终审（Checker ≠ Maker），通过后自动封签落账',
        activities: [
          {
            id: 'act_s3_gate',
            lane: 'human',
            kind: 'gate',
            name: '独立复核终审门禁',
            role: '独立复核岗',
            maker_activity_id: 'act_s2_maker',
            max_returns: 1,
          },
          { id: 'act_s3_seal', lane: 'system', kind: 'seal_commit', name: '放行后自动封签落账', role: '系统自动托底' },
        ],
      },
    ],
    edges: [
      { id: 'e_1_2', kind: 'flow', from_activity_id: 'act_s1_entry', to_activity_id: 'act_s2_maker', label: '主干流转' },
      { id: 'e_2_prop', kind: 'proposal', from_activity_id: 'act_s2_agent', to_activity_id: 'act_s2_maker', label: '《待核实单》' },
      { id: 'e_2_3', kind: 'flow', from_activity_id: 'act_s2_maker', to_activity_id: 'act_s3_gate', label: '提交复核' },
      { id: 'e_3_ret', kind: 'return', from_activity_id: 'act_s3_gate', to_activity_id: 'act_s2_maker', label: '未通过退回补查 · 限 1 次', max_returns: 1 },
    ],
    supply_bindings: [],
  }
  await persistBlueprint('create', blank, '已初始化空白权责画布草稿')
}

function onSelectBlueprint(ev: Event) {
  const nextId = (ev.target as HTMLSelectElement).value
  navigateToBlueprint(nextId, activeTab.value)
}

function switchTab(tab: SolutionDesignerTab) {
  if (!activeBlueprint.value) return
  navigateToBlueprint(activeBlueprint.value.id, tab)
  if (tab === 'swimlane') {
    void scheduleMeasureConnectors()
  }
}

function archIssueCount(bp: BlueprintView): number {
  const g = bp.arch_graph
  if (!g) return 0
  return (g.invalid_edge_count || 0) + (g.unverified_ai_count || 0) + (g.drift_node_count || 0)
}

function onUploadWhiteboardSketch(ev: Event) {
  const file = (ev.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadedSketchName.value = file.name
  const lower = file.name.toLowerCase()
  if (lower.includes('supply') || lower.includes('factor') || lower.includes('保理')) {
    applyPreset('supply_chain')
  } else if (lower.includes('post') || lower.includes('reval') || lower.includes('贷后')) {
    applyPreset('post_loan')
  }
  wizard.sourceDocName = `白板架构草图：${file.name}`
  message.info(`已载入架构草图「${file.name}」，生成方案时将同步附带待核实 AI 架构节点`)
}

async function loadReferenceLibrary(force = false) {
  if (!force && referenceTemplates.value.length > 0) {
    if (solutionDirectory) solutionDirectory.referenceCount = referenceTemplates.value.length
    return
  }
  loadingReferences.value = true
  try {
    referenceTemplates.value = await listSolutionReferences()
    if (solutionDirectory) solutionDirectory.referenceCount = referenceTemplates.value.length
  } catch (e) {
    if (force || drawerMode.value === 'references' || showingReferencesView.value) {
      errorBanner.value = e instanceof Error ? e.message : '读取参考方案库失败。'
    }
  } finally {
    loadingReferences.value = false
  }
}

async function toggleReferenceDrawer() {
  if (drawerMode.value === 'references') {
    drawerMode.value = ''
    return
  }
  drawerMode.value = 'references'
  await loadReferenceLibrary()
}

async function onLoadReferenceSolution(template: ReferenceSolutionTemplate) {
  if (!draft.value) return
  const bp: BlueprintDef = JSON.parse(JSON.stringify(template.blueprint))
  bp.id = uniqueBlueprintId(bp.id)
  const ok = await persistBlueprint('create', bp, `已从参考方案库载入「${bp.name}」`)
  if (ok) {
    drawerMode.value = ''
    navigateToBlueprint(bp.id, 'arch')
  }
}

async function runSolutionCritique(): Promise<SolutionCritiqueReport> {
  const target = activeBlueprint.value ?? blueprints.value[0]
  if (!target || !draft.value) {
    throw new Error('请先选择或创建一套业务方案')
  }
  critiquing.value = true
  try {
    const rep = await critiqueSolution(target.id, draft.value.revision)
    critiqueReport.value = rep
    return rep
  } finally {
    critiquing.value = false
  }
}

async function toggleCriticDrawer() {
  if (drawerMode.value === 'critic') {
    drawerMode.value = ''
    return
  }
  drawerMode.value = 'critic'
  try {
    await runSolutionCritique()
  } catch (e) {
    errorBanner.value = e instanceof Error ? e.message : '运行 AIP Critic 评审失败。'
  }
}

function onLocateCritique(item: SolutionCritiqueItem) {
  const target = activeBlueprint.value ?? blueprints.value[0]
  if (!target) return
  if (item.target_tab === 'projection' || item.binding_id) {
    navigateToBlueprint(target.id, 'projection')
    if (item.binding_id) {
      supplyFilter.value = 'gaps'
      pulseHighlight({ bindingId: item.binding_id })
    }
    return
  }
  if (item.target_tab === 'swimlane' || item.stage_id) {
    navigateToBlueprint(target.id, 'swimlane')
    pulseHighlight({ stageId: item.stage_id })
    return
  }
  navigateToBlueprint(target.id, 'arch')
  highlightedArchNodeId.value = item.node_id || ''
  highlightedArchEdgeId.value = item.edge_id || ''
  window.setTimeout(() => {
    highlightedArchNodeId.value = ''
    highlightedArchEdgeId.value = ''
  }, 2600)
}

async function exportActiveSolutionPack(bpId: string) {
  if (!draft.value) return
  try {
    await downloadSolutionPack(bpId, draft.value)
    message.success(`已导出方案资产包 solution-pack-${bpId}.yaml`)
  } catch (e) {
    errorBanner.value = e instanceof Error ? e.message : '导出方案包失败。'
  }
}

function navigateToResource(target: SolutionResourceNavTarget) {
  void router.push({
    name: target.route,
    query: {
      ...context.value,
      ...(target.query ?? {}),
    },
  })
}

async function onAddArchNode(node: SolutionArchNodeDef) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_nodes = [...(next.arch_nodes ?? []), node]
  await persistBlueprint('update', next, `已在方案架构图新增节点「${node.label}」`)
}

async function onDeleteArchNode(nodeId: string) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_nodes = (next.arch_nodes ?? []).filter(n => n.id !== nodeId)
  next.arch_edges = (next.arch_edges ?? []).filter(e => e.from_node_id !== nodeId && e.to_node_id !== nodeId)
  await persistBlueprint('update', next, '已移除自定义架构节点')
}

async function onVerifyAiNode(nodeId: string) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_nodes = (next.arch_nodes ?? []).map(n => (n.id === nodeId ? { ...n, verified: true } : n))
  await persistBlueprint('update', next, '已人工确认核实 AI 架构节点')
  if (drawerMode.value === 'critic') void runSolutionCritique()
}

async function onPromoteConceptNode(nodeId: string) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_nodes = (next.arch_nodes ?? []).map(n => (n.id === nodeId ? { ...n, tier: 'component' } : n))
  await persistBlueprint('update', next, '已将概念节点升级为计划平台组件')
  if (drawerMode.value === 'critic') void runSolutionCritique()
}

async function onAddArchEdge(edge: SolutionArchEdgeDef) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_edges = [...(next.arch_edges ?? []), edge]
  await persistBlueprint('update', next, '已更新方案架构依赖连线')
  if (drawerMode.value === 'critic') void runSolutionCritique()
}

async function onDeleteArchEdge(edgeId: string) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.arch_edges = (next.arch_edges ?? []).filter(e => e.id !== edgeId)
  await persistBlueprint('update', next, '已移除自定义架构连线')
  if (drawerMode.value === 'critic') void runSolutionCritique()
}

// Swimlane helpers
function laneActivities(stage: BlueprintStageDef, lane: BlueprintLane): BlueprintActivityDef[] {
  return (stage.activities ?? []).filter(a => a.lane === lane)
}

function stageHasGate(stage: BlueprintStageDef): boolean {
  return (stage.activities ?? []).some(a => a.lane === 'human' && a.kind === 'gate')
}

function laneDisplayName(lane: BlueprintLane): string {
  return lane === 'human' ? '人类岗位' : lane === 'agent' ? 'Agent 数智员工' : '系统底数与规则托底'
}

function isElementGap(el: BlueprintElementRef): boolean {
  const bp = activeBlueprint.value
  if (!bp || !el.property) return false
  const ent = el.entity || bp.tracked_entity || bp.subject_entity || ''
  const id = `${ent}.${el.property}`
  return bp.supply_items.some(s => s.id === id && s.is_gap)
}

function activityGapCount(act: BlueprintActivityDef): number {
  const bp = activeBlueprint.value
  if (!bp) return 0
  return bp.supply_items.filter(s => s.is_gap && s.activity_id === act.id).length
}

function activityNameById(actId: string): string {
  for (const st of activeBlueprint.value?.stages ?? []) {
    const found = st.activities.find(a => a.id === actId)
    if (found) return found.name
  }
  return actId
}

function jumpToStageSupply(stageId: string) {
  if (!activeBlueprint.value) return
  navigateToBlueprint(activeBlueprint.value.id, 'projection')
  const gapItem = activeBlueprint.value.supply_items.find(s => s.stage_id === stageId && s.is_gap)
  supplyFilter.value = gapItem ? 'gaps' : 'all'
  if (gapItem) {
    pulseHighlight({ bindingId: gapItem.id })
  }
}

function toggleWireMode() {
  wireMode.value = !wireMode.value
  wirePendingFrom.value = ''
}

async function onCardClick(stage: BlueprintStageDef, act: BlueprintActivityDef) {
  if (!wireMode.value || !canWrite.value) {
    selectInspector(stage, act)
    return
  }
  if (!wirePendingFrom.value) {
    wirePendingFrom.value = act.id
    return
  }
  if (wirePendingFrom.value === act.id) {
    wirePendingFrom.value = ''
    return
  }
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const edgeId = `edge_${Date.now().toString(36)}`
  const kind = newWireKind.value
  const label = kind === 'proposal'
    ? '《待核实单》'
    : kind === 'return'
      ? '未通过退回补查 · 限 1 次'
      : kind === 'branch'
        ? (newWireCondition.value || '条件分流')
        : '流转推进'
  next.edges.push({
    id: edgeId,
    kind,
    from_activity_id: wirePendingFrom.value,
    to_activity_id: act.id,
    label,
    condition: kind === 'branch' ? (newWireCondition.value || 'true') : undefined,
    max_returns: kind === 'return' ? 1 : undefined,
  })
  wirePendingFrom.value = ''
  newWireCondition.value = ''
  await persistBlueprint('update', next, '已新增权责流转连线')
}

async function onEdgeLabelClick(edge: BlueprintEdgeDef) {
  if (!wireMode.value || !canWrite.value || !activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  next.edges = next.edges.filter(e => e.id !== edge.id)
  await persistBlueprint('update', next, '已移除连线')
}

// Activity inspector editing
function selectInspector(stage: BlueprintStageDef, act: BlueprintActivityDef) {
  selectedStageId.value = stage.id
  selectedActivityId.value = act.id
  editForm.name = act.name
  editForm.role = act.role || ''
  editForm.kind = act.kind
  editForm.maxReturns = act.max_returns || 2
  editForm.ruleIntent = act.rule_intent || ''
  editForm.ruleExpr = act.rule_expr || ''
  editForm.materials = [...(act.input_materials ?? [])]
  editForm.checkItems = JSON.parse(JSON.stringify(act.check_items ?? []))
  editForm.outputs = JSON.parse(JSON.stringify(act.outputs ?? []))
}

function closeInspector() {
  selectedStageId.value = ''
  selectedActivityId.value = ''
}

function appendMaterialChip() {
  const code = newMaterialInput.value.trim().toUpperCase()
  if (!code) return
  if (!editForm.materials.includes(code)) editForm.materials.push(code)
  newMaterialInput.value = ''
}

function slugFromLabel(label: string, prefix: string): string {
  const ascii = label.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '')
  return ascii && /^[a-z]/.test(ascii) ? ascii : `${prefix}_${Date.now().toString(36).slice(-4)}`
}

function appendCheckItem() {
  const label = newCheckItemLabel.value.trim()
  if (!label || !activeBlueprint.value) return
  editForm.checkItems.push({
    entity: activeBlueprint.value.tracked_entity || activeBlueprint.value.subject_entity || 'BusinessMatter',
    entity_label: activeBlueprint.value.tracked_entity_label || activeBlueprint.value.subject_entity_label || '业务事项',
    property: slugFromLabel(label, 'check_field'),
    label,
  })
  newCheckItemLabel.value = ''
}

function appendOutputItem() {
  const label = newOutputLabel.value.trim()
  if (!label || !activeBlueprint.value) return
  editForm.outputs.push({
    entity: activeBlueprint.value.tracked_entity || activeBlueprint.value.subject_entity || 'BusinessMatter',
    entity_label: activeBlueprint.value.tracked_entity_label || activeBlueprint.value.subject_entity_label || '业务事项',
    property: slugFromLabel(label, 'decision_field'),
    label,
  })
  newOutputLabel.value = ''
}

async function saveActivityEdits() {
  if (!activeBlueprint.value || !selectedStageId.value || !selectedActivityId.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const st = next.stages.find(s => s.id === selectedStageId.value)
  const act = st?.activities.find(a => a.id === selectedActivityId.value)
  if (!act) return
  act.name = editForm.name
  act.role = editForm.role
  act.kind = editForm.kind
  if (act.kind === 'gate') {
    act.max_returns = Math.max(1, editForm.maxReturns || 1)
  }
  if (act.lane === 'system' && act.kind === 'guard_rule') {
    act.rule_intent = editForm.ruleIntent
    act.rule_expr = editForm.ruleExpr || 'true'
  }
  if (act.lane === 'agent') {
    act.input_materials = [...editForm.materials]
  }
  if (act.lane === 'human' && act.kind !== 'gate') {
    act.check_items = [...editForm.checkItems]
    act.outputs = [...editForm.outputs]
  }
  await persistBlueprint('update', next, '已更新活动分工并重编译共享草稿')
}

async function deleteSelectedActivity() {
  if (!activeBlueprint.value || !selectedStageId.value || !selectedActivityId.value) return
  const targetId = selectedActivityId.value
  const next = cloneBlueprintDef(activeBlueprint.value)
  const st = next.stages.find(s => s.id === selectedStageId.value)
  if (!st) return
  st.activities = st.activities.filter(a => a.id !== targetId)
  next.edges = next.edges.filter(e => e.from_activity_id !== targetId && e.to_activity_id !== targetId)
  closeInspector()
  await persistBlueprint('update', next, '已移除活动节点')
}

async function quickAddActivity(stageId: string, lane: BlueprintLane) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const st = next.stages.find(s => s.id === stageId)
  if (!st) return
  const id = `act_${stageId}_${lane}_${Date.now().toString(36).slice(-4)}`
  const newAct: BlueprintActivityDef = lane === 'human'
    ? { id, lane: 'human', kind: 'adjudicate', name: '新增人工核实活动', role: '客户经理', check_items: [], outputs: [] }
    : lane === 'agent'
      ? { id, lane: 'agent', kind: 'assist_readonly', name: '新增同阶段只读辅助', role: '核查助手' }
      : { id, lane: 'system', kind: 'guard_rule', name: '新增系统红线守卫', role: '系统自动托底', rule_intent: '满足阶段业务准入条件', rule_expr: 'true' }
  st.activities.push(newAct)
  const ok = await persistBlueprint('update', next, '已新增阶段活动')
  if (ok) {
    const updatedStage = activeBlueprint.value?.stages.find(s => s.id === stageId)
    const created = updatedStage?.activities.find(a => a.id === id)
    if (updatedStage && created) selectInspector(updatedStage, created)
  }
}

async function addStage() {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const num = next.stages.length + 1
  const sid = `stage_${String(num).padStart(2, '0')}_${Date.now().toString(36).slice(-3)}`
  next.stages.push({
    id: sid,
    order: num,
    name: `新增业务阶段 ${String(num).padStart(2, '0')}`,
    goal: '请补充本阶段业务目标与人机分工',
    activities: [
      { id: `act_${sid}_human`, lane: 'human', kind: 'adjudicate', name: '阶段业务经办核实', role: '客户经理' },
    ],
  })
  await persistBlueprint('update', next, '已新增业务阶段列')
}

// View 3: Inline Four-Source Supply & DataGap Resolution
async function bindMaterialUploadSlot(item: BlueprintSupplyItemView) {
  if (!activeBlueprint.value || !item.material_code) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  for (const m of next.materials ?? []) {
    if (m.code === item.material_code) m.slot_bound = true
  }
  for (const b of next.supply_bindings) {
    if (b.id === item.id || b.doc_material_code === item.material_code) {
      b.slot_bound = true
      if (b.id === item.id) b.supply_source = 'doc'
    }
  }
  await persistBlueprint('update', next, `已为凭证 ${item.material_code} 绑定案件上传收件槽位`)
}

async function onBindDocSelect(item: BlueprintSupplyItemView, ev: Event) {
  const code = (ev.target as HTMLSelectElement).value
  if (!code || !activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const target = next.supply_bindings.find(b => b.id === item.id)
  if (!target) return
  const mat = (next.materials ?? []).find(m => m.code === code)
  target.supply_source = 'doc'
  target.doc_material_code = code
  target.slot_bound = Boolean(mat?.slot_bound)
  target.dataset = ''
  target.column = ''
  await persistBlueprint('update', next, `已将「${item.label}」绑定至 ${code} 文档抽取`)
}

function openTableBindEditor(item: BlueprintSupplyItemView) {
  editingTableBindingId.value = item.id
  tableBindForm.dataset = item.dataset || availableDatasets.value[0]?.id || ''
  const firstCol = availableDatasets.value.find(d => d.id === tableBindForm.dataset)?.columns[0]?.name || ''
  tableBindForm.column = item.column || firstCol
  tableBindForm.unitTransform = item.unit_transform || (item.property_type === 'money_fen' ? 'yuan_to_fen' : '')
}

function onPickCatalogDataset() {
  const ds = availableDatasets.value.find(d => d.id === tableBindForm.dataset)
  tableBindForm.column = ds?.columns[0]?.name || ''
}

async function confirmTableBind(item: BlueprintSupplyItemView) {
  if (!activeBlueprint.value || !tableBindForm.dataset || !tableBindForm.column) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const target = next.supply_bindings.find(b => b.id === item.id)
  if (!target) return
  target.supply_source = 'table'
  target.dataset = tableBindForm.dataset
  target.column = tableBindForm.column
  target.unit_transform = tableBindForm.unitTransform
  target.doc_material_code = ''
  editingTableBindingId.value = ''
  await persistBlueprint('update', next, `已将「${item.label}」绑定至物理表 ${target.dataset}.${target.column}`)
}

async function bindPropertyAsHumanInput(item: BlueprintSupplyItemView) {
  if (!activeBlueprint.value) return
  const next = cloneBlueprintDef(activeBlueprint.value)
  const target = next.supply_bindings.find(b => b.id === item.id)
  if (!target) return
  target.supply_source = 'input'
  target.dataset = ''
  target.column = ''
  target.doc_material_code = ''
  await persistBlueprint('update', next, `已将「${item.label}」确认为当阶段人工录入`)
}

function describeSupplyBadge(item: BlueprintSupplyItemView): string {
  if (item.is_gap) return '待接源 DataGap'
  if (item.target_kind === 'material') return '案件上传收件槽'
  switch (item.supply_source) {
    case 'table': return '库表同步'
    case 'doc': return '文档抽取 + 人工确认'
    case 'action': return '阶段活动产出'
    case 'input': return '当阶段人工录入'
    default: return '已配置'
  }
}

function describeSupplyDetail(item: BlueprintSupplyItemView): string {
  if (item.target_kind === 'material') {
    return `已编译收件槽契约，挂载于 ${item.entity_label || item.entity}`
  }
  switch (item.supply_source) {
    case 'table':
      return `${item.dataset}.${item.column}${item.unit_transform ? `（换算：${item.unit_transform}）` : ''}`
    case 'doc':
      return `抽取自凭证 ${item.doc_material_code}，经 ${item.adjudicator_role || '经办岗'} 核实落账`
    case 'action':
      return `由阶段受控行动 ${item.action_ref} 核定写回`
    case 'input':
      return '由经办人员在当前阶段表单直接录入'
    default:
      return ''
  }
}

// KB02 Diagnostic & Highlight Jump (Supports both Detail mode and Catalog first-gap fallback)
async function runInlineDiagnose(): Promise<BlueprintDiagnosticReport> {
  const target = activeBlueprint.value ?? blueprints.value.find(b => b.data_gap_count > 0) ?? blueprints.value[0]
  if (!target || !draft.value) {
    throw new Error('请先创建业务蓝图草稿')
  }
  diagnosing.value = true
  try {
    const rep = await diagnoseBlueprint(target.id, draft.value.revision)
    if (activeBlueprint.value?.id === target.id) {
      diagnosticReport.value = rep
    }
    return rep
  } finally {
    diagnosing.value = false
  }
}

function pulseHighlight(opts: { stageId?: string; activityId?: string; bindingId?: string }) {
  highlightedStageId.value = opts.stageId || ''
  highlightedActivityId.value = opts.activityId || ''
  highlightedBindingId.value = opts.bindingId || ''
  void nextTick(() => {
    const selector = opts.bindingId
      ? `[data-binding-id="${CSS.escape(opts.bindingId)}"]`
      : opts.activityId
        ? `[data-act-id="${CSS.escape(opts.activityId)}"]`
        : ''
    if (selector) {
      document.querySelector<HTMLElement>(selector)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    }
  })
  window.setTimeout(() => {
    highlightedStageId.value = ''
    highlightedActivityId.value = ''
    highlightedBindingId.value = ''
  }, 2600)
}

function locateDiagnosticFinding(item: BlueprintDiagnosticItem) {
  const targetBP = activeBlueprint.value ?? blueprints.value.find(b => b.data_gap_count > 0) ?? blueprints.value[0]
  if (!targetBP) return
  if (item.binding_id) {
    navigateToBlueprint(targetBP.id, 'projection')
    supplyFilter.value = 'gaps'
    pulseHighlight({ bindingId: item.binding_id })
    return
  }
  navigateToBlueprint(targetBP.id, 'swimlane')
  pulseHighlight({ stageId: item.stage_id, activityId: item.activity_id })
}

// Bind KB01 / KB02 Copilot Bridge
const copilotBridge = reactive({
  get blueprintId() {
    return (activeBlueprint.value ?? blueprints.value[0])?.id ?? ''
  },
  get blueprintName() {
    if (activeBlueprint.value) return activeBlueprint.value.name
    return blueprints.value.length ? `目录共 ${blueprints.value.length} 张蓝图` : ''
  },
  get revision() {
    return draft.value?.revision ?? 0
  },
  get dataGapCount() {
    return activeBlueprint.value ? activeBlueprint.value.data_gap_count : totalCatalogGaps.value
  },
  skills: [
    { id: 'KB01' as const, label: 'AIP Architect 起草方案', hint: '从制度或描述推导全栈方案预览，需人工确认后写入目录' },
    { id: 'KB02' as const, label: '诊断四源供数与门禁缺口', hint: '只读核查当前方案未接源字段与复核门禁，一键定位缺口' },
    { id: 'KB03' as const, label: 'AIP Critic 全栈架构评审', hint: '评审连线合法性、承载关系、运行态偏离与场景工作台就绪度' },
  ],
  async runDraftFromProse(customProse?: string) {
    openCreateWizard()
    if (customProse && customProse.length > 18) {
      wizard.prose = customProse
    }
    await runPreviewExtract()
    const pv = previewResult.value
    return {
      skillId: 'KB01' as const,
      title: 'AIP Architect 方案预览草案已生成',
      summary: pv
        ? `已按制度说明推导独立方案草案「${pv.blueprint.name}」共 ${pv.blueprint.stages.length} 个阶段、${pv.blueprint.edges.length} 条权责连线（含 ${pv.data_gap_count} 项待核对供数缺口）。已在主页面展开预览卡片，请确认后点击「确认采用预览并生成蓝图草稿」。`
        : '已在主页面打开新建方案起草面板，请确认并发跟踪方式后保存。',
    }
  },
  async runDiagnose() {
    return runInlineDiagnose()
  },
  async runCritique() {
    return runSolutionCritique()
  },
  locateFinding(item: BlueprintDiagnosticItem) {
    locateDiagnosticFinding(item)
  },
  locateCritique(item: SolutionCritiqueItem) {
    onLocateCritique(item)
  },
})
bindBlueprintCopilot(copilotBridge)

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  syncNavCounts(next)
  diagnosticReport.value = undefined
  critiqueReport.value = undefined
  const svNote = next.provisioned_views?.length
    ? `，并已自动编译发布可执行场景工作台（${next.provisioned_views.join('、')}）`
    : ''
  message.success(`生效本体已原子发布至 ${next.version}（基线 ${next.base.slice(0, 8)}）${svNote}`)
  void scheduleMeasureConnectors()
}

// =========================================================================
// AUTO-ORTHOGONAL GOVERNANCE CONNECTOR GEOMETRY (ZERO CROSSING, ROWS 1 & 2)
// =========================================================================
interface RenderedEdge {
  edge: BlueprintEdgeDef
  d: string
  label: string
  labelX: number
  labelY: number
}

const scrollWrap = ref<HTMLElement>()
const canvasBoard = ref<HTMLElement>()
const svgSize = reactive({ width: 0, height: 0 })
const renderedEdges = shallowRef<RenderedEdge[]>([])

function roundedOrthogonalPath(pts: Array<[number, number]>, radius = 8): string {
  if (pts.length < 2) return ''
  let d = `M ${pts[0]![0]} ${pts[0]![1]}`
  for (let i = 1; i < pts.length - 1; i++) {
    const [x0, y0] = pts[i - 1]!
    const [x1, y1] = pts[i]!
    const [x2, y2] = pts[i + 1]!
    const dx1 = x1 - x0
    const dy1 = y1 - y0
    const len1 = Math.hypot(dx1, dy1)
    const dx2 = x2 - x1
    const dy2 = y2 - y1
    const len2 = Math.hypot(dx2, dy2)
    const r = Math.min(radius, len1 / 2, len2 / 2)
    if (r < 1) {
      d += ` L ${x1} ${y1}`
      continue
    }
    const sx = x1 - (dx1 / len1) * r
    const sy = y1 - (dy1 / len1) * r
    const ex = x1 + (dx2 / len2) * r
    const ey = y1 + (dy2 / len2) * r
    d += ` L ${sx} ${sy} Q ${x1} ${y1} ${ex} ${ey}`
  }
  const last = pts[pts.length - 1]!
  d += ` L ${last[0]} ${last[1]}`
  return d
}

function measureConnectors() {
  const board = canvasBoard.value
  const bp = activeBlueprint.value
  if (!board || !bp || activeTab.value !== 'swimlane' || creatingNew.value) {
    renderedEdges.value = []
    return
  }
  const boardRect = board.getBoundingClientRect()
  if (boardRect.width < 40) return
  svgSize.width = board.scrollWidth
  svgSize.height = board.scrollHeight

  const stageIdxByAct = new Map<string, number>()
  const laneByAct = new Map<string, BlueprintLane>()
  bp.stages.forEach((st, idx) => {
    st.activities.forEach(a => {
      stageIdxByAct.set(a.id, idx)
      laneByAct.set(a.id, a.lane)
    })
  })

  const boxOf = (actId: string) => {
    const el = board.querySelector<HTMLElement>(`[data-act-id="${CSS.escape(actId)}"]`)
    if (!el) return null
    const r = el.getBoundingClientRect()
    return {
      left: r.left - boardRect.left,
      right: r.right - boardRect.left,
      top: r.top - boardRect.top,
      bottom: r.bottom - boardRect.top,
      cx: r.left - boardRect.left + r.width / 2,
      cy: r.top - boardRect.top + r.height / 2,
    }
  }

  const firstHumanCell = board.querySelector<HTMLElement>('.lane-human-cell')
  const humanTop = firstHumanCell
    ? firstHumanCell.getBoundingClientRect().top - boardRect.top
    : 120

  const out: RenderedEdge[] = []
  let returnTrackIdx = 0
  let skipTrackIdx = 0
  let adjBranchTrackIdx = 0

  for (const edge of bp.edges ?? []) {
    const fromLane = laneByAct.get(edge.from_activity_id)
    const toLane = laneByAct.get(edge.to_activity_id)
    if (!fromLane || !toLane || fromLane === 'system' || toLane === 'system') continue
    const a = boxOf(edge.from_activity_id)
    const b = boxOf(edge.to_activity_id)
    if (!a || !b) continue

    const sFrom = stageIdxByAct.get(edge.from_activity_id) ?? 0
    const sTo = stageIdxByAct.get(edge.to_activity_id) ?? 0
    const rawLabel = edge.label || edge.condition || ''

    if (edge.kind === 'return') {
      const yTrack = Math.max(16, humanTop + 16 + returnTrackIdx * 22)
      returnTrackIdx++
      const startX = a.cx + 16
      const endX = b.cx - 18
      const pts: Array<[number, number]> = [
        [startX, a.top],
        [startX, yTrack],
        [endX, yTrack],
        [endX, b.top],
      ]
      out.push({
        edge,
        d: roundedOrthogonalPath(pts),
        label: rawLabel,
        labelX: (startX + endX) / 2,
        labelY: yTrack,
      })
      continue
    }

    if (sFrom === sTo) {
      const goingUp = a.cy > b.cy
      const startY = goingUp ? a.top : a.bottom
      const endY = goingUp ? b.bottom : b.top
      const pts: Array<[number, number]> = [
        [a.cx, startY],
        [b.cx, endY],
      ]
      out.push({
        edge,
        d: roundedOrthogonalPath(pts, 4),
        label: rawLabel,
        labelX: (a.cx + b.cx) / 2,
        labelY: (startY + endY) / 2,
      })
      continue
    }

    if (Math.abs(sTo - sFrom) > 1) {
      const yBypass = humanTop + 42 + skipTrackIdx * 22
      skipTrackIdx++
      const startX = a.cx + 6
      const endX = b.cx - 18
      const pts: Array<[number, number]> = [
        [startX, a.top],
        [startX, yBypass],
        [endX, yBypass],
        [endX, b.top],
      ]
      out.push({
        edge,
        d: roundedOrthogonalPath(pts),
        label: rawLabel,
        labelX: (startX + endX) / 2,
        labelY: yBypass,
      })
      continue
    }

    if (edge.kind === 'branch') {
      const yLower = Math.max(a.bottom, b.bottom) + 18 + adjBranchTrackIdx * 20
      adjBranchTrackIdx++
      const startX = a.cx + 24
      const endX = b.cx - 16
      const pts: Array<[number, number]> = [
        [startX, a.bottom],
        [startX, yLower],
        [endX, yLower],
        [endX, b.bottom],
      ]
      out.push({
        edge,
        d: roundedOrthogonalPath(pts),
        label: rawLabel,
        labelX: (startX + endX) / 2,
        labelY: yLower,
      })
      continue
    }

    const midX = (a.right + b.left) / 2
    const yStart = a.cy
    const yEnd = b.cy
    const pts: Array<[number, number]> = [
      [a.right, yStart],
      [midX, yStart],
      [midX, yEnd],
      [b.left, yEnd],
    ]
    out.push({
      edge,
      d: roundedOrthogonalPath(pts, 6),
      label: wireMode.value ? (rawLabel || '流转') : '',
      labelX: midX,
      labelY: (yStart + yEnd) / 2 - 12,
    })
  }

  renderedEdges.value = out
}

let rafId = 0
function scheduleMeasureConnectors() {
  if (rafId) cancelAnimationFrame(rafId)
  rafId = requestAnimationFrame(() => {
    rafId = 0
    measureConnectors()
  })
}

useResizeObserver(canvasBoard, () => scheduleMeasureConnectors())
useEventListener(window, 'resize', () => scheduleMeasureConnectors())

watch(() => route.query.tab, tab => {
  activeTab.value = parseRouteTab(tab)
})
watch(() => route.query.filter, f => {
  if (f === 'gaps' || f === 'ready' || f === 'changed') catalogFilter.value = f
  else catalogFilter.value = 'all'
}, { immediate: true })
watch(() => route.query.view, v => {
  if (v === 'create' && !selectedBlueprintKey.value) {
    if (!creatingNew.value) openCreateWizard(undefined, false)
  } else if (creatingNew.value && v !== 'create') {
    creatingNew.value = false
  }
  if (v === 'references') {
    void loadReferenceLibrary()
  }
}, { immediate: true })
watch(() => route.query.blueprint, bp => {
  if (!bp) {
    closeInspector()
    wireMode.value = false
    wirePendingFrom.value = ''
    if (drawerMode.value === 'critic') drawerMode.value = ''
  } else {
    creatingNew.value = false
  }
})
watch(() => JSON.stringify(context.value), () => {
  if (route.name === 'CognitiveSolutionDesigner' || route.name === 'CognitiveBusinessBlueprints') void load()
})
watch([activeBlueprint, activeTab, creatingNew], () => {
  void nextTick(() => scheduleMeasureConnectors())
})

onMounted(() => {
  void load()
})
onBeforeUnmount(() => {
  loadTicket++
  if (rafId) cancelAnimationFrame(rafId)
})
</script>

<style scoped>
.blueprints-page {
  --bg-page: #f3f6fb;
  --bg-surface: #ffffff;
  --bg-subtle: #f7f9fd;
  --bg-lane-human: #f8faff;
  --bg-lane-agent: #f4fbf9;
  --bg-lane-system: #f5f7fa;
  --ink-primary: #152033;
  --ink-secondary: #4c5c73;
  --ink-muted: #68778d;
  --line-border: #dce3ee;
  --line-strong: #c3cfdf;
  --brand: #1d4ed8;
  --brand-tint: #ebf1ff;
  --brand-ink: #163ea8;
  --teal: #0f766e;
  --teal-tint: #e6f7f5;
  --amber: #b45309;
  --amber-tint: #fef3c7;
  --amber-border: #f59e0b;
  --emerald: #047857;
  --emerald-tint: #e6f6ef;
  --crimson: #b91c1c;
  --crimson-tint: #fee2e2;
  --wire-flow: #3b66d4;
  --wire-proposal: #0f766e;
  --wire-branch: #b45309;
  --wire-return: #dc2626;

  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.6vw, 20px);
  background: var(--bg-page);
  color: var(--ink-primary);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Hiragino Sans GB', sans-serif;
  font-variant-numeric: tabular-nums;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

html[data-theme='dark'] .blueprints-page {
  --bg-page: #0f1623;
  --bg-surface: #182233;
  --bg-subtle: #131c2b;
  --bg-lane-human: #172338;
  --bg-lane-agent: #132829;
  --bg-lane-system: #141c29;
  --ink-primary: #e7eef8;
  --ink-secondary: #a7b7cd;
  --ink-muted: #8799b2;
  --line-border: #2a384e;
  --line-strong: #3b4d69;
  --brand: #6ea2ff;
  --brand-tint: #1d3158;
  --brand-ink: #b9d3ff;
  --teal: #4fd1c5;
  --teal-tint: #143837;
  --amber: #fbbf24;
  --amber-tint: #3b2a10;
  --amber-border: #d97706;
  --emerald: #34d399;
  --emerald-tint: #12362a;
  --crimson: #f87171;
  --crimson-tint: #3c181b;
  --wire-flow: #7aa7ff;
  --wire-proposal: #4fd1c5;
  --wire-branch: #fbbf24;
  --wire-return: #f87171;
}

.blueprints-page *,
.blueprints-page *::before,
.blueprints-page *::after {
  box-sizing: border-box;
}

.blueprints-page ::selection {
  background: var(--brand-tint);
  color: var(--brand-ink);
}

.sketch-upload-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px dashed var(--line-strong);
  background: var(--bg-subtle);
}

.sketch-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.sketch-info strong {
  font-size: 12.5px;
  color: var(--ink-primary);
}

.sketch-info span {
  font-size: 11.5px;
  color: var(--ink-muted);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}

h1, h2, h3, h4, p, ul, ol, fieldset {
  margin: 0;
}

svg {
  width: 15px;
  height: 15px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.75;
  stroke-linecap: round;
  stroke-linejoin: round;
  flex: none;
}

code {
  font: 11.5px/1.35 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

/* Top Bar */
.top-bar {
  padding: 12px 16px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
  display: grid;
  gap: 10px;
}

.top-bar-primary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}

.primary-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 10px;
}

.brand-cluster {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.brand-cluster h1 {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.brand-cluster h1.detail-title {
  font-size: 16px;
}

.bp-picker select {
  height: 30px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-primary);
  font: inherit;
  font-weight: 600;
}

.anchor-chip,
.catalog-status-pill {
  font-size: 12px;
  color: var(--ink-secondary);
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.warn-text {
  color: var(--amber);
  font-weight: 600;
}

.subtitle-text {
  color: var(--ink-secondary);
  font-size: 12.5px;
}

.gap-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}

.gap-pill.has-gap {
  background: var(--amber-tint);
  color: var(--amber);
  border: 1px solid color-mix(in srgb, var(--amber) 36%, transparent);
}

.gap-pill.ready {
  background: var(--emerald-tint);
  color: var(--emerald);
  border: 1px solid color-mix(in srgb, var(--emerald) 36%, transparent);
}

/* Catalog Filter & Search Strip */
.catalog-filter-row {
  padding-top: 10px;
  border-top: 1px solid var(--line-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.filter-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.filter-pills button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.filter-pills button.active {
  background: var(--brand-tint);
  border-color: var(--brand);
  color: var(--brand-ink);
  font-weight: 600;
}

.filter-divider {
  color: var(--line-strong);
  padding: 0 2px;
}

.catalog-search {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 32px;
  padding: 0 11px;
  min-width: min(300px, 100%);
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-muted);
}

.catalog-search input {
  flex: 1;
  border: 0;
  background: transparent;
  color: var(--ink-primary);
  font: inherit;
  outline: none;
}

/* ========================================================================= */
/* MODE 0: BLUEPRINT CATALOG DIRECTORY                                       */
/* ========================================================================= */
.catalog-shell {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.catalog-empty {
  display: grid;
  gap: 16px;
}

.empty-hero {
  padding: 22px 24px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
}

.empty-hero > div {
  flex: 1;
  min-width: 240px;
  display: grid;
  gap: 4px;
}

.empty-hero h2 {
  font-size: 16px;
  font-weight: 700;
}

.empty-hero p {
  color: var(--ink-secondary);
  max-width: 72ch;
}

.starter-presets {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(270px, 1fr));
  gap: 12px;
}

.preset-card {
  padding: 16px 18px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.preset-top,
.preset-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.preset-card p {
  color: var(--ink-secondary);
  font-size: 12.5px;
  flex: 1;
}

.preset-meta {
  font-size: 11.5px;
  color: var(--ink-muted);
}

.catalog-grid {
  display: grid;
  gap: 12px;
}

.bp-catalog-card {
  padding: 18px 20px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  display: grid;
  gap: 14px;
  transition: border-color 0.16s ease;
}

.bp-catalog-card:hover {
  border-color: var(--line-strong);
}

.bp-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 16px;
}

.bp-card-title {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  flex: 1;
  min-width: 260px;
}

.title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.title-line h2 {
  font-size: 16px;
  font-weight: 700;
}

.title-line code {
  color: var(--ink-muted);
}

.draft-state-tag {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
}

.draft-state-tag.added,
.draft-state-tag.modified {
  background: var(--brand-tint);
  color: var(--brand-ink);
}

.draft-state-tag.published {
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.bp-desc {
  margin-top: 4px;
  color: var(--ink-secondary);
  max-width: 78ch;
}

.bp-card-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.bp-scope-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.meta-pill {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 8px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.bp-stage-strip {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 8px;
}

.stage-mini-node {
  text-align: left;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-primary);
  font: inherit;
  display: grid;
  gap: 3px;
  cursor: pointer;
}

.stage-mini-node:hover {
  border-color: var(--brand);
}

.stage-mini-node.has-gate {
  border-color: color-mix(in srgb, var(--amber-border) 55%, var(--line-border));
  background: color-mix(in srgb, var(--amber-tint) 24%, var(--bg-surface));
}

.mini-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.mini-seq {
  font: 600 11px/1.2 ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--ink-muted);
}

.mini-gate-tag,
.mini-gap-tag {
  font-size: 10.5px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--amber-tint);
  color: var(--amber);
}

.stage-mini-node strong {
  font-size: 13px;
}

.stage-mini-node small {
  font-size: 11.5px;
  color: var(--ink-secondary);
}

.catalog-summary-footer {
  margin-top: auto;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 10px;
  padding: 13px 16px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
}
.cs-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 12px;
}
.cs-item span { color: var(--ink-secondary); }
.cs-item b { font-size: 13px; color: var(--ink-primary); }

.references-page-shell {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.ref-catalog-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  align-content: start;
  gap: 14px;
}
.ref-page-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
}
.ref-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.ref-card-titles { display: grid; gap: 7px; min-width: 0; }
.ref-badges { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.manifest-code {
  padding: 2px 7px;
  border-radius: 6px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-muted);
}
.ref-summary {
  color: var(--ink-secondary);
  font-size: 12.5px;
  line-height: 1.55;
}
.ref-scenarios { display: flex; flex-wrap: wrap; gap: 6px; }
.ref-foot-stats {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--line-border);
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--ink-secondary);
}

/* Segmented Dual-View Switcher */
.view-switcher {
  display: inline-flex;
  padding: 3px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  border-radius: 10px;
  gap: 3px;
}

.view-switcher button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 11px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--ink-secondary);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}

.view-switcher button.active {
  background: var(--bg-surface);
  color: var(--brand);
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
}

.tab-count {
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
}

.tab-count.warn {
  background: var(--amber-tint);
  color: var(--amber);
}

.tab-count.ok {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.toolbar-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

/* Standard Buttons */
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 33px;
  padding: 0 12px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.btn:hover:not(:disabled) {
  border-color: var(--line-strong);
  background: var(--bg-subtle);
}

.btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.btn.primary {
  background: #1d4ed8;
  border-color: #1d4ed8;
  color: #ffffff;
  font-weight: 600;
}

.btn.primary:hover:not(:disabled) {
  background: #1941b8;
}

.btn.subtle {
  background: var(--bg-subtle);
}

.btn.ghost {
  background: transparent;
}

.btn.danger-ghost {
  color: var(--crimson);
  border-color: color-mix(in srgb, var(--crimson) 35%, var(--line-border));
  background: transparent;
}

.btn.is-toggled {
  background: var(--brand-tint);
  border-color: var(--brand);
  color: var(--brand-ink);
  font-weight: 600;
}

.btn.small {
  height: 29px;
  padding: 0 10px;
  font-size: 12px;
}

.blueprints-page :is(button, input, select, textarea, a, [tabindex='0']):focus-visible {
  outline: 2px solid var(--brand);
  outline-offset: 1px;
}

/* Alerts & Diagnostic Banner */
.alert-bar,
.diag-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
}

.alert-bar.error {
  background: var(--crimson-tint);
  color: var(--crimson);
  border-color: color-mix(in srgb, var(--crimson) 38%, transparent);
}

.diag-banner.warn {
  background: var(--amber-tint);
  color: var(--ink-primary);
  border-color: color-mix(in srgb, var(--amber) 42%, transparent);
}

.diag-banner.ok {
  background: var(--emerald-tint);
  color: var(--ink-primary);
  border-color: color-mix(in srgb, var(--emerald) 40%, transparent);
}

.diag-summary {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.diag-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.diag-jump-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--line-strong);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.link-btn {
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.loading-box {
  padding: 40px 20px;
  text-align: center;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 12px;
  color: var(--ink-secondary);
}

/* ========================================================================= */
/* VIEW 1: ZERO-OBJECT COLD START                                            */
/* ========================================================================= */
.coldstart-shell {
  flex: 1;
}

.coldstart-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(290px, 0.95fr);
  gap: 16px;
  align-items: start;
}

.coldstart-main,
.coldstart-preview {
  padding: 20px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  display: grid;
  gap: 16px;
}

.coldstart-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.coldstart-head h2 {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.02em;
  margin-bottom: 4px;
}

.coldstart-head p {
  color: var(--ink-secondary);
  max-width: 68ch;
}

.sample-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.field-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
}

.form-field {
  display: grid;
  gap: 6px;
}

.form-field > span {
  font-weight: 600;
  font-size: 12.5px;
  color: var(--ink-secondary);
}

.form-field input,
.form-field textarea,
.form-field select {
  width: 100%;
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-primary);
  font: inherit;
}

.form-field textarea {
  resize: vertical;
  line-height: 1.55;
}

.question-box {
  border: 1px solid var(--line-border);
  border-radius: 12px;
  padding: 14px;
  background: var(--bg-subtle);
}

.question-box legend {
  padding: 0 6px;
  font-weight: 700;
  color: var(--ink-primary);
}

.radio-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
  gap: 10px;
  margin-top: 8px;
}

.radio-card {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  cursor: pointer;
}

.radio-card.selected {
  border-color: var(--brand);
  background: var(--brand-tint);
}

.radio-copy {
  display: grid;
  gap: 3px;
}

.radio-copy span {
  font-size: 12px;
  color: var(--ink-secondary);
}

.catalog-toggle {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  cursor: pointer;
}

.catalog-toggle div {
  display: grid;
  gap: 2px;
}

.catalog-toggle span {
  font-size: 12px;
  color: var(--ink-secondary);
}

.coldstart-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.preview-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.preview-header h3 {
  font-size: 15px;
  font-weight: 700;
}

.preview-note {
  font-size: 12px;
  color: var(--amber);
}

.preview-metrics {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

.preview-metrics > div {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  display: grid;
  gap: 2px;
}

.preview-metrics strong {
  font-size: 18px;
  color: var(--brand);
}

.preview-metrics span {
  font-size: 12px;
  color: var(--ink-secondary);
}

.preview-stage-list {
  padding-left: 18px;
  display: grid;
  gap: 10px;
}

.st-title {
  display: flex;
  justify-content: space-between;
  gap: 8px;
}

.st-title span,
.preview-stage-list p {
  font-size: 12px;
  color: var(--ink-secondary);
}

.citation-list {
  display: grid;
  gap: 8px;
  padding-top: 10px;
  border-top: 1px solid var(--line-border);
}

.citation-list h4 {
  font-size: 12.5px;
  color: var(--ink-secondary);
}

.citation-item {
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 12px;
}

.citation-item p {
  color: var(--ink-secondary);
  margin-top: 2px;
}

.preview-placeholder {
  display: grid;
  gap: 12px;
  color: var(--ink-secondary);
}

.preview-placeholder svg {
  width: 26px;
  height: 26px;
  color: var(--brand);
}

.preview-placeholder h3 {
  font-size: 15px;
  color: var(--ink-primary);
}

.preview-placeholder ul {
  padding-left: 18px;
  display: grid;
  gap: 8px;
}

/* ========================================================================= */
/* VIEW 2: HUMAN-CENTRIC GOVERNANCE SWIMLANE CANVAS                          */
/* ========================================================================= */
.swimlane-workspace {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1;
  min-height: 0;
}

.wire-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--brand-tint);
  border: 1px solid color-mix(in srgb, var(--brand) 38%, transparent);
  color: var(--brand-ink);
}

.wire-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.wire-controls select,
.wire-controls input {
  height: 30px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--line-strong);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font: inherit;
}

.swimlane-layout {
  display: flex;
  gap: 14px;
  align-items: flex-start;
  min-height: 0;
}

.swimlane-scroll {
  flex: 1;
  min-width: 0;
  overflow-x: auto;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  scrollbar-width: thin;
}

.swimlane-board {
  position: relative;
  display: grid;
  grid-template-columns: 168px repeat(var(--stage-count, 4), minmax(248px, 1fr));
  min-width: min-content;
}

.corner-cell {
  position: sticky;
  left: 0;
  z-index: 4;
  padding: 14px 12px;
  background: var(--bg-subtle);
  border-right: 1px solid var(--line-border);
  border-bottom: 1px solid var(--line-border);
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
  display: flex;
  align-items: flex-end;
}

.stage-head-cell {
  padding: 12px 16px;
  background: var(--bg-subtle);
  border-right: 1px solid var(--line-border);
  border-bottom: 1px solid var(--line-border);
  display: grid;
  gap: 4px;
}

.stage-head-cell.highlighted {
  background: var(--amber-tint);
}

.stage-head-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.stage-seq {
  font: 600 11px/1.2 ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--ink-muted);
}

.stage-supply-tag {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
}

.stage-supply-tag.gap {
  background: var(--amber-tint);
  color: var(--amber);
}

.stage-supply-tag.ok {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.stage-head-cell h3 {
  font-size: 14.5px;
  font-weight: 700;
}

.stage-head-cell p {
  font-size: 12px;
  color: var(--ink-secondary);
}

.lane-header {
  position: sticky;
  left: 0;
  z-index: 3;
  padding: 18px 12px;
  border-right: 1px solid var(--line-border);
  border-bottom: 1px solid var(--line-border);
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.lane-header div:last-child {
  display: grid;
  gap: 3px;
}

.lane-header strong {
  font-size: 13px;
}

.lane-header span {
  font-size: 11.5px;
  color: var(--ink-secondary);
  line-height: 1.35;
}

.lane-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  flex: none;
}

.lane-human {
  background: var(--bg-lane-human);
}
.lane-human .lane-icon {
  background: var(--brand-tint);
  color: var(--brand);
}

.lane-agent {
  background: var(--bg-lane-agent);
}
.lane-agent .lane-icon {
  background: var(--teal-tint);
  color: var(--teal);
}

.lane-system {
  background: var(--bg-lane-system);
}
.lane-system .lane-icon {
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.lane-cell {
  position: relative;
  z-index: 1;
  padding: 16px 18px;
  border-right: 1px solid var(--line-border);
  border-bottom: 1px solid var(--line-border);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.lane-human-cell {
  padding-top: 66px;
  padding-bottom: 38px;
  background: color-mix(in srgb, var(--bg-lane-human) 55%, var(--bg-surface));
}

.lane-agent-cell {
  padding-top: 24px;
  padding-bottom: 18px;
  background: color-mix(in srgb, var(--bg-lane-agent) 50%, var(--bg-surface));
}

.lane-system-cell {
  padding-block: 12px;
  background: var(--bg-lane-system);
}

.cell-corner-add {
  position: absolute;
  right: 8px;
  bottom: 8px;
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: 1px dashed var(--line-strong);
  background: var(--bg-surface);
  color: var(--ink-muted);
  display: grid;
  place-items: center;
  cursor: pointer;
  opacity: 0.48;
  transition: opacity 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.lane-cell:hover .cell-corner-add,
.cell-corner-add:focus-visible {
  opacity: 1;
}

.cell-corner-add:hover {
  border-color: var(--brand);
  color: var(--brand);
}

.cell-corner-add svg {
  width: 13px;
  height: 13px;
}

.act-card {
  padding: 12px 13px;
  border-radius: 12px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  display: grid;
  gap: 8px;
  cursor: pointer;
  transition: border-color 0.16s ease, transform 0.16s ease;
}

.act-card:hover {
  border-color: var(--brand);
}

.act-card.selected {
  border-color: var(--brand);
  background: color-mix(in srgb, var(--brand-tint) 38%, var(--bg-surface));
}

.act-card.is-gate {
  border-color: color-mix(in srgb, var(--amber-border) 65%, var(--line-border));
  background: color-mix(in srgb, var(--amber-tint) 32%, var(--bg-surface));
}

.act-card.wire-source {
  border-color: var(--brand);
  outline: 2px dashed var(--brand);
}

.act-card.wire-candidate:hover {
  border-color: var(--teal);
}

.act-card.pulsing,
.supply-row.pulsing {
  border-color: var(--amber-border);
  background: color-mix(in srgb, var(--amber-tint) 48%, var(--bg-surface));
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}

.role-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--brand-tint);
  color: var(--brand-ink);
  font-size: 11.5px;
  font-weight: 600;
}

.role-badge svg {
  width: 13px;
  height: 13px;
}

.role-badge.gate-role {
  background: var(--amber-tint);
  color: var(--amber);
}

.role-badge.agent-role {
  background: var(--teal-tint);
  color: var(--teal);
}

.sod-badge,
.agent-mode-tag,
.card-gap-badge {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: 999px;
  font-weight: 600;
}

.sod-badge,
.card-gap-badge {
  background: var(--amber-tint);
  color: var(--amber);
}

.agent-mode-tag {
  background: var(--bg-subtle);
  color: var(--ink-secondary);
  border: 1px solid var(--line-border);
}

.act-card h4 {
  font-size: 13.5px;
  font-weight: 650;
  line-height: 1.35;
}

.card-desc {
  font-size: 12px;
  color: var(--ink-secondary);
}

.element-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.el-chip {
  font-size: 11.5px;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.el-chip.is-gap {
  background: var(--amber-tint);
  border-color: color-mix(in srgb, var(--amber) 45%, transparent);
  color: var(--amber);
  font-weight: 600;
}

.el-chip.output {
  background: var(--brand-tint);
  color: var(--brand-ink);
  border-color: transparent;
}

.el-chip.doc,
.el-chip.proposal {
  background: var(--teal-tint);
  color: var(--teal);
  border-color: transparent;
}

.gate-lockout-box {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 76px;
  padding: 10px;
  border-radius: 10px;
  border: 1px dashed var(--line-strong);
  color: var(--ink-muted);
  font-size: 12px;
  font-weight: 500;
}

.sys-tray-chip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  cursor: pointer;
}

.sys-tray-chip.selected {
  border-color: var(--brand);
}

.sys-tray-chip svg {
  color: var(--ink-secondary);
}

.sys-chip-copy {
  display: grid;
  gap: 1px;
  min-width: 0;
}

.sys-chip-copy strong {
  font-size: 12px;
  font-weight: 600;
}

.sys-chip-copy code {
  color: var(--ink-muted);
  font-size: 11px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.connector-overlay {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  overflow: visible;
}

.wire-path {
  fill: none;
  stroke-width: 1.85;
}

.wire-flow {
  stroke: var(--wire-flow);
}

.wire-proposal {
  stroke: var(--wire-proposal);
}

.wire-branch {
  stroke: var(--wire-branch);
}

.wire-return {
  stroke: var(--wire-return);
  stroke-dasharray: 5 4;
}

.wire-label-pill {
  position: absolute;
  z-index: 3;
  transform: translate(-50%, -50%);
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 999px;
  font: inherit;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-secondary);
  cursor: default;
}

.wire-label-pill.deletable {
  cursor: pointer;
}

.pill-proposal {
  border-color: color-mix(in srgb, var(--teal) 45%, var(--line-border));
  color: var(--teal);
}

.pill-branch {
  border-color: color-mix(in srgb, var(--amber) 45%, var(--line-border));
  color: var(--amber);
}

.pill-return {
  border-color: color-mix(in srgb, var(--crimson) 45%, var(--line-border));
  background: var(--bg-surface);
  color: var(--crimson);
}

/* Right Activity Inspector Drawer */
.inspector-drawer {
  width: 340px;
  flex: none;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.07);
  display: flex;
  flex-direction: column;
  max-height: calc(100vh - 150px);
}

.drawer-head {
  padding: 14px 16px;
  border-bottom: 1px solid var(--line-border);
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.drawer-lane-tag {
  font-size: 11.5px;
  font-weight: 600;
  color: var(--brand);
}

.drawer-head h3 {
  font-size: 15px;
  margin-top: 2px;
}

.icon-btn {
  width: 28px;
  height: 28px;
  border-radius: 7px;
  border: 1px solid var(--line-border);
  background: transparent;
  color: var(--ink-secondary);
  display: grid;
  place-items: center;
  cursor: pointer;
}

.drawer-body {
  padding: 14px 16px;
  overflow-y: auto;
  display: grid;
  gap: 13px;
}

.chip-editor {
  display: grid;
  gap: 7px;
}

.chip-editor > span {
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-secondary);
}

.chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.editable-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: 7px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 12px;
}

.editable-chip button {
  border: 0;
  background: transparent;
  color: var(--ink-muted);
  cursor: pointer;
  padding: 0 2px;
  font-size: 13px;
}

.inline-adder {
  display: flex;
  gap: 6px;
}

.inline-adder input {
  flex: 1;
  min-width: 0;
  height: 30px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  color: var(--ink-primary);
  font: inherit;
}

.excerpt-box {
  padding: 10px 12px;
  border-radius: 9px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 12px;
}

.excerpt-box p {
  color: var(--ink-secondary);
  margin-top: 3px;
}

.drawer-foot {
  padding: 12px 16px;
  border-top: 1px solid var(--line-border);
  display: flex;
  justify-content: space-between;
  gap: 8px;
}

/* ========================================================================= */
/* VIEW 3: ONTOLOGY & FOUR-SOURCE SUPPLY PROJECTION                          */
/* ========================================================================= */
.projection-workspace {
  display: grid;
  gap: 14px;
}

.antibloat-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 14px 18px;
  border-radius: 12px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
}

.antibloat-copy {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.antibloat-copy svg {
  width: 20px;
  height: 20px;
  color: var(--teal);
  margin-top: 2px;
}

.antibloat-copy p {
  color: var(--ink-secondary);
  margin-top: 2px;
  max-width: 82ch;
}

.antibloat-links {
  display: flex;
  gap: 10px;
}

.ghost-link,
.mini-link {
  color: var(--brand);
  text-decoration: none;
  font-weight: 600;
  font-size: 12.5px;
  white-space: nowrap;
}

.projection-grid {
  display: grid;
  grid-template-columns: minmax(300px, 0.92fr) minmax(0, 1.38fr);
  gap: 16px;
  align-items: start;
}

.compiled-skeleton,
.supply-ledger {
  padding: 18px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  border-radius: 14px;
  display: grid;
  gap: 16px;
}

.panel-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.panel-header h2 {
  font-size: 16px;
  font-weight: 700;
}

.panel-header span {
  font-size: 12px;
  color: var(--ink-secondary);
}

.skeleton-group {
  display: grid;
  gap: 8px;
}

.skeleton-group h3 {
  font-size: 13px;
  font-weight: 650;
  color: var(--ink-secondary);
  display: flex;
  align-items: center;
  gap: 6px;
}

.skeleton-group h3 span {
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  font-size: 11.5px;
}

.compiled-card-list {
  display: grid;
  gap: 8px;
}

.compiled-card {
  padding: 11px 13px;
  border-radius: 10px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  display: grid;
  gap: 6px;
}

.compiled-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.ent-title {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.scope-share-tag {
  font-size: 11px;
  font-weight: 600;
  padding: 1px 7px;
  border-radius: 999px;
}

.scope-share-tag.shared {
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.scope-share-tag.exclusive {
  background: var(--teal-tint);
  color: var(--teal);
}

.scoped-prop-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.scoped-prop-chips code {
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.compiled-meta {
  font-size: 12px;
  color: var(--ink-secondary);
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.backing-chip,
.sod-mini {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--brand-tint);
  color: var(--brand-ink);
}

.mat-code-badge {
  font: 700 11px/1.3 ui-monospace, SFMono-Regular, Menlo, monospace;
  padding: 2px 7px;
  border-radius: 5px;
  background: var(--teal-tint);
  color: var(--teal);
}

.slot-state {
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
}

.slot-state.ok {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.slot-state.gap {
  background: var(--amber-tint);
  color: var(--amber);
}

.supply-filters {
  display: inline-flex;
  padding: 3px;
  border-radius: 9px;
  background: var(--bg-subtle);
  border: 1px solid var(--line-border);
  gap: 3px;
}

.supply-filters button {
  height: 28px;
  padding: 0 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--ink-secondary);
  font: inherit;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}

.supply-filters button.active {
  background: var(--bg-surface);
  color: var(--brand);
  font-weight: 600;
}

.supply-list {
  display: grid;
  gap: 10px;
}

.supply-row {
  padding: 12px 14px;
  border-radius: 11px;
  border: 1px solid var(--line-border);
  background: var(--bg-subtle);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}

.supply-row.is-gap {
  border-color: color-mix(in srgb, var(--amber-border) 55%, var(--line-border));
  background: color-mix(in srgb, var(--amber-tint) 26%, var(--bg-surface));
}

.supply-main {
  display: grid;
  gap: 5px;
  min-width: 220px;
  flex: 1;
}

.supply-title-line,
.supply-status-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}

.ent-tag,
.stage-origin-tag,
.type-pill {
  font-size: 11.5px;
  padding: 1px 7px;
  border-radius: 6px;
  background: var(--bg-surface);
  border: 1px solid var(--line-border);
  color: var(--ink-secondary);
}

.source-badge {
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
}

.source-badge.gap {
  background: var(--amber-tint);
  color: var(--amber);
}

.source-badge.src-table {
  background: var(--brand-tint);
  color: var(--brand-ink);
}

.source-badge.src-doc {
  background: var(--teal-tint);
  color: var(--teal);
}

.source-badge.src-action,
.source-badge.src-input {
  background: var(--emerald-tint);
  color: var(--emerald);
}

.gap-reason {
  font-size: 12px;
  color: var(--amber);
}

.ready-detail,
.done-tag {
  font-size: 12px;
  color: var(--ink-secondary);
}

.action-cluster {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.inline-select {
  height: 28px;
  padding: 0 8px;
  border-radius: 8px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font: inherit;
  font-size: 12px;
}

.table-bind-box {
  width: 100%;
  padding-top: 10px;
  border-top: 1px solid var(--line-border);
  display: flex;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}

.table-bind-box label {
  display: grid;
  gap: 4px;
  font-size: 11.5px;
  color: var(--ink-secondary);
  flex: 1;
  min-width: 150px;
}

.table-bind-box input,
.table-bind-box select {
  height: 30px;
  padding: 0 8px;
  border-radius: 7px;
  border: 1px solid var(--line-border);
  background: var(--bg-surface);
  color: var(--ink-primary);
  font: inherit;
}

.table-bind-btns {
  display: flex;
  gap: 6px;
}

@media (max-width: 1180px) {
  .coldstart-grid,
  .projection-grid {
    grid-template-columns: 1fr;
  }

  .swimlane-layout {
    flex-direction: column;
  }

  .inspector-drawer {
    width: 100%;
    max-height: none;
  }
}

@media (max-width: 640px) {
  .top-bar {
    padding: 10px 12px;
  }

  .view-switcher {
    width: 100%;
  }

  .view-switcher button {
    flex: 1;
    justify-content: center;
  }

  .swimlane-board {
    grid-template-columns: 118px repeat(var(--stage-count, 4), minmax(224px, 1fr));
  }
}
</style>
