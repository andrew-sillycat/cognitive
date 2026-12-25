<template>
  <section class="dev-console-page" :class="{ 'in-catalog': !activeApp }" aria-label="开发者控制台">
    <!-- =================================================================== -->
    <!-- STATE 1: FULL-WIDTH OSDK & MCP APPLICATIONS CATALOG                 -->
    <!-- =================================================================== -->
    <div v-if="!activeApp" class="osdk-catalog-stage oma-page">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>开发者控制台</h1>
          <code class="oma-mono">
            {{ catalog?.ontologyDomain || 'njcb_corporate_credit_dd' }}@{{ catalog?.modelVersion || '2.1.0' }}
          </code>
          <span class="oma-count-text">共 {{ apps.length }} 个应用</span>
        </div>

        <div class="oma-tools">
          <div class="oma-pills" role="tablist" aria-label="应用状态筛选">
            <button
              v-for="ft in appFilterTabs"
              :key="ft.key"
              type="button"
              class="oma-pill"
              :class="{ active: appCatalogFilter === ft.key }"
              @click="appCatalogFilter = ft.key; appCatalogOffset = 0"
            >
              {{ ft.label }} <b>{{ ft.count }}</b>
            </button>
          </div>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="appCatalogQuery"
              type="search"
              aria-label="搜索 OSDK 应用"
              placeholder="搜索应用名称、NPM 包名或 App ID…"
              @input="appCatalogOffset = 0"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="loading" @click="loadWorkspace">刷新</button>
          <button type="button" class="oma-btn primary" data-testid="create-osdk-app-btn" @click="openCreateModal">
            ＋ 新建应用
          </button>
        </div>
      </header>

      <p v-if="errorMsg" role="alert" class="banner err catalog-banner">{{ errorMsg }}</p>
      <p v-if="noticeMsg" role="status" class="banner ok catalog-banner">{{ noticeMsg }}</p>

      <div class="oma-catalog-body">
        <div v-if="loading && !apps.length" class="oma-empty" role="status">
          正在读取工作区 OSDK 与 Ontology MCP 应用目录…
        </div>

        <div v-else-if="!apps.length" class="oma-empty">
          <strong>当前工作区暂无 OSDK 与 Ontology MCP 应用</strong>
          <span>按应用最小权限裁剪对象、关系、接口、函数、规则与行动子集，确定性生成强类型 TypeScript SDK、OpenAPI 3.1 契约及零越权 MCP 服务端点。</span>
          <button type="button" class="oma-btn primary" @click="openCreateModal">＋ 创建第一个 OSDK 应用</button>
        </div>

        <div v-else-if="!filteredCatalogApps.length" class="oma-empty">
          <strong>没有匹配筛选条件的 OSDK 应用</strong>
          <span>可清空搜索词或切换状态筛选查看全部应用。</span>
        </div>

        <template v-else>
          <table class="oma-table" aria-label="OSDK 应用目录">
            <thead>
              <tr>
                <th>应用名称 / 业务说明</th>
                <th>NPM 包名 / App ID</th>
                <th>授权本体范围</th>
                <th>Ontology MCP 端点</th>
                <th>状态与版本</th>
                <th class="num">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="app in pagedCatalogApps"
                :key="app.appId"
                tabindex="0"
                @click="onSelectApp(app.appId)"
                @keydown.enter.prevent="onSelectApp(app.appId)"
              >
                <td>
                  <div class="oma-cell-stack">
                    <strong>{{ app.name }}</strong>
                    <span class="osdk-desc-line">{{ app.description || '最小权限裁剪本体子集与 MCP 服务契约' }}</span>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <code>{{ app.packageName }}</code>
                    <small>{{ app.appId }}</small>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <strong>{{ countAppTotalResources(app) }} 项受控契约</strong>
                    <small>
                      {{ app.scopedObjectTypes?.length || 0 }} 对象 · {{ app.scopedLinkTypes?.length || 0 }} 关系 ·
                      {{ (app.scopedFunctions?.length || 0) + (app.scopedActionTypes?.length || 0) }} 函数/行动
                    </small>
                  </div>
                </td>
                <td>
                  <span class="oma-badge" :class="app.mcpEnabled ? 'ok' : ''">
                    {{ app.mcpEnabled ? `已启用 (${app.mcpToolNames?.length || 0} 工具)` : '未启用' }}
                  </span>
                </td>
                <td>
                  <span class="oma-badge" :class="app.status === 'active' ? 'ok' : 'pending'">
                    {{ app.status === 'active' ? '已生效' : '已停用' }} · r{{ app.revision }}
                  </span>
                </td>
                <td class="num" @click.stop>
                  <button type="button" class="oma-link-btn" @click="onSelectApp(app.appId)">
                    配置应用 →
                  </button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="oma-pager-bar">
            <ListPagination
              :total="filteredCatalogApps.length"
              :offset="appCatalogOffset"
              :limit="appCatalogLimit"
              label="OSDK 应用目录分页"
              @update:offset="appCatalogOffset = $event"
              @update:limit="appCatalogLimit = $event; appCatalogOffset = 0"
            />
          </div>
        </template>
      </div>
    </div>

    <!-- =================================================================== -->
    <!-- STATE 2: SINGLE APP BUILDER & CONFIGURATION WORKBENCH               -->
    <!-- =================================================================== -->
    <template v-else>
      <!-- Left Functional Rail -->
      <aside class="console-rail" aria-label="开发者控制台导航">
        <div class="rail-brand">
          <button
            type="button"
            class="oma-btn full-btn back-catalog-btn"
            data-testid="back-to-osdk-catalog"
            @click="backToAppCatalog"
          >
            ← 应用目录 ({{ apps.length }})
          </button>
        </div>

        <div class="app-selector-card">
          <div class="selector-head">
            <span>CURRENT SDK APP</span>
            <i v-if="activeApp" class="dot" :class="activeApp.status === 'active' ? 'ok' : 'off'" aria-hidden="true" />
          </div>
          <template v-if="apps.length">
            <label class="sr-only" for="osdk-app-select">选择 OSDK 应用</label>
            <select
              id="osdk-app-select"
              class="app-select"
              :value="activeAppId"
              aria-label="选择 OSDK 应用"
              @change="onSelectApp(($event.target as HTMLSelectElement).value)"
            >
              <option v-for="app in apps" :key="app.appId" :value="app.appId">
                {{ app.name }} ({{ app.packageName }})
              </option>
            </select>
            <div v-if="activeApp" class="selected-meta">
              <code>{{ activeApp.packageName }}</code>
              <small>{{ activeApp.appId }}</small>
            </div>
          </template>
          <button type="button" class="btn full-btn" @click="openCreateModal">＋ 新建应用</button>
        </div>

        <nav class="rail-nav" aria-label="控制台功能视图">
          <button
            v-for="tab in navTabs"
            :key="tab.id"
            type="button"
            class="rail-item"
            :class="{ active: activeView === tab.id }"
            :disabled="!activeApp"
            @click="switchView(tab.id)"
          >
            <span class="rail-label">{{ tab.label }}</span>
            <span v-if="tab.badge" class="rail-badge" :class="tab.badgeTone">{{ tab.badge }}</span>
          </button>
        </nav>

        <footer class="rail-footer">
          <span>Bound Model:</span>
          <code>{{ catalog?.ontologyDomain || activeApp?.ontologyDomain || '—' }}@{{ catalog?.modelVersion || '2.1.0' }}</code>
        </footer>
      </aside>

      <!-- Right Main Workspace -->
      <div class="console-workspace">
        <p v-if="errorMsg" role="alert" class="banner err">
          <span>{{ errorMsg }}</span>
          <button v-if="conflictReload" type="button" class="btn sm" @click="reloadActiveApp">重新加载最新修订</button>
        </p>
        <div v-if="missingDeps.length" role="alert" class="banner warn">
          <div class="warn-body">
            <strong>范围闭包校验未通过（缺少关联依赖）：</strong>
            <div class="dep-chips">
              <code v-for="dep in missingDeps" :key="dep">{{ dep }}</code>
            </div>
          </div>
          <button type="button" class="btn sm primary" @click="applyMissingDependencies">一键补齐勾选</button>
        </div>
        <p v-if="noticeMsg" role="status" class="banner ok">{{ noticeMsg }}</p>

        <template v-if="activeApp">
        <!-- Application Hero Header Card -->
        <header class="hero-card">
          <div class="hero-top">
            <div class="hero-titles">
              <div class="title-row">
                <h2>{{ activeApp.name }}</h2>
                <code class="pkg-pill">{{ activeApp.packageName }}@{{ catalog?.modelVersion || '2.1.0' }}</code>
                <span class="status-pill" :class="activeApp.status === 'active' ? 'ok' : 'muted'">
                  <i class="status-dot" aria-hidden="true" />
                  {{ activeApp.status === 'active' ? '已生效' : '已停用' }} · {{ totalScopedCount }} 项受控本体契约
                </span>
                <span class="mcp-pill" :class="{ on: draft.mcpEnabled }">
                  Ontology MCP {{ draft.mcpEnabled ? '已启用' : '未启用' }}
                </span>
              </div>
              <p class="hero-desc">
                {{ activeApp.description || '按应用最小权限裁剪本体子集，统一驱动强类型 SDK、REST v2 运行时与标准 MCP 工具集。' }}
              </p>
              <div class="hero-hashes">
                <span>App ID: <code>{{ activeApp.appId }}</code></span>
                <span>Revision: <code>r{{ activeApp.revision }}</code></span>
                <span v-if="activeApp.contractHash">Contract: <code>{{ shortHash(activeApp.contractHash) }}</code></span>
              </div>
            </div>

            <div class="hero-actions">
              <button type="button" class="btn" @click="switchView('docs')">实时 SDK 文档 ↗</button>
              <button type="button" class="btn" @click="downloadOpenAPI">导出 OpenAPI 3.1</button>
              <button type="button" class="btn" @click="downloadTypeScriptSDK">下载 TS SDK 包</button>
              <button
                type="button"
                class="btn primary"
                :disabled="saving || !isDirty"
                @click="saveScopeChanges"
              >
                {{ saving ? '保存中…' : isDirty ? '保存范围配置 *' : '保存范围配置' }}
              </button>
            </div>
          </div>

          <div v-if="activeApp.staleWarnings?.length" role="status" class="stale-bar">
            <span>⚠️ 上游契约变更提示：{{ activeApp.staleWarnings.join('；') }}</span>
            <button type="button" class="btn sm" @click="syncPinnedVersions">同步至最新激活版本</button>
          </div>

          <div v-if="isDirty" role="status" class="dirty-bar">
            <span>当前有未保存的应用范围或策略修改（Revision r{{ activeApp.revision }}）。</span>
            <div class="dirty-btns">
              <button type="button" class="btn sm" @click="resetDraftFromApp">放弃修改</button>
              <button type="button" class="btn sm primary" :disabled="saving" @click="saveScopeChanges">立即保存</button>
            </div>
          </div>
        </header>

        <!-- VIEW 1: Scoped Data Entities + Live Code/MCP Summary -->
        <div v-if="activeView === 'scope'" class="scope-two-col">
          <div class="card scope-main-card">
            <div class="card-head">
              <div>
                <h3>已授权本体资源范围 · Scoped Data Entities</h3>
                <small>勾选的资源同时决定 REST v2 可访问边界、生成的 TS 类型与 MCP 工具集；未勾选资源一律返回 403 OSDK_SCOPE_DENIED。</small>
              </div>
              <span class="count-chip">{{ totalScopedCount }} / {{ totalCatalogCount }} Contracts</span>
            </div>

            <!-- Policy & Status Bar -->
            <div class="policy-strip">
              <label class="toggle-inline">
                <input
                  type="checkbox"
                  :checked="draft.status === 'active'"
                  @change="draft.status = ($event.target as HTMLInputElement).checked ? 'active' : 'disabled'"
                />
                <span>应用启用状态（停用后拒绝一切数据面与 MCP 调用）</span>
              </label>
              <label class="toggle-inline">
                <input v-model="draft.allowActionExecution" type="checkbox" />
                <span>允许受控提交行动（需凭据具备 <code>actions:execute</code> 且高危行动走 202 提案门禁）</span>
              </label>
            </div>

            <!-- Section A: Object Types -->
            <section class="scope-section">
              <header class="sec-head">
                <h4>对象类型 OBJECT TYPES ({{ draft.scopedObjectTypes.length }} / {{ catalog?.objectTypes.length || 0 }})</h4>
              </header>
              <div class="entity-rows">
                <label
                  v-for="obj in catalog?.objectTypes || []"
                  :key="obj.key"
                  class="entity-row"
                  :class="{ checked: draft.scopedObjectTypes.includes(obj.key) }"
                >
                  <input
                    type="checkbox"
                    :checked="draft.scopedObjectTypes.includes(obj.key)"
                    @change="toggleStringItem(draft.scopedObjectTypes, obj.key)"
                  />
                  <span class="obj-badge" :class="entityHue(obj.key)">
                    {{ obj.name }} <code>{{ obj.key }}</code>
                  </span>
                  <span class="pk-tag">PK <code>{{ obj.primaryKey }}</code></span>
                  <span class="meta-chip">{{ countEntityLinks(obj.key) }} 关系 Links</span>
                  <span class="meta-chip">{{ countEntityActions(obj.key) }} 行动 Actions</span>
                  <span
                    v-for="iface in interfacesForEntity(obj.key)"
                    :key="iface"
                    class="iface-chip"
                  >
                    接口 {{ iface }}
                  </span>
                </label>
              </div>
            </section>

            <!-- Section B: Link Types & Interfaces -->
            <div class="sub-two-col">
              <section class="scope-section">
                <header class="sec-head">
                  <h4>关系类型 LINK TYPES ({{ draft.scopedLinkTypes.length }} / {{ catalog?.linkTypes.length || 0 }})</h4>
                </header>
                <div class="compact-checks">
                  <label
                    v-for="lnk in catalog?.linkTypes || []"
                    :key="lnk.key"
                    class="compact-item"
                    :class="{ checked: draft.scopedLinkTypes.includes(lnk.key) }"
                  >
                    <input
                      type="checkbox"
                      :checked="draft.scopedLinkTypes.includes(lnk.key)"
                      @change="toggleStringItem(draft.scopedLinkTypes, lnk.key)"
                    />
                    <div class="ci-body">
                      <strong>{{ lnk.name }}</strong>
                      <code>{{ lnk.key }}</code>
                      <small>{{ lnk.sourceTypes.join('/') }} → {{ lnk.targetTypes.join('/') }}</small>
                    </div>
                  </label>
                </div>
              </section>

              <section class="scope-section">
                <header class="sec-head">
                  <h4>多态接口 INTERFACES ({{ draft.scopedInterfaces.length }} / {{ catalog?.interfaces.length || 0 }})</h4>
                </header>
                <div class="compact-checks">
                  <label
                    v-for="ifc in catalog?.interfaces || []"
                    :key="ifc.key"
                    class="compact-item"
                    :class="{ checked: draft.scopedInterfaces.includes(ifc.key) }"
                  >
                    <input
                      type="checkbox"
                      :checked="draft.scopedInterfaces.includes(ifc.key)"
                      @change="toggleStringItem(draft.scopedInterfaces, ifc.key)"
                    />
                    <div class="ci-body">
                      <strong>{{ ifc.name }}</strong>
                      <code>{{ ifc.key }}</code>
                      <small>{{ ifc.sharedProperties.length }} 共享属性 · {{ ifc.implementations.join(', ') }}</small>
                    </div>
                  </label>
                </div>
              </section>
            </div>

            <!-- Section C: Action Types -->
            <section class="scope-section">
              <header class="sec-head">
                <h4>行动契约 ACTION TYPES ({{ draft.scopedActionTypes.length }} / {{ catalog?.actionTypes.length || 0 }})</h4>
              </header>
              <div class="action-rows">
                <div
                  v-for="act in catalog?.actionTypes || []"
                  :key="act.id"
                  class="action-row"
                  :class="{ checked: draft.scopedActionTypes.includes(act.id) }"
                >
                  <label class="act-main">
                    <input
                      type="checkbox"
                      :checked="draft.scopedActionTypes.includes(act.id)"
                      @change="toggleActionItem(act.id)"
                    />
                    <div>
                      <div class="act-title">
                        <code>{{ act.id }}</code>
                        <strong>{{ act.name }}</strong>
                        <span class="obj-badge sm" :class="entityHue(act.targetEntity)">{{ act.targetEntity }}</span>
                      </div>
                      <div class="act-sub">
                        <span v-for="g in act.ruleGates" :key="g.ruleId" class="gate-chip">
                          门禁 {{ g.expect ? g.ruleId : `!${g.ruleId}` }}
                        </span>
                        <span v-if="act.requiresApproval" class="gov-chip">需审批 · 生产返回 202</span>
                      </div>
                    </div>
                  </label>
                  <label v-if="draft.scopedActionTypes.includes(act.id) && draft.allowActionExecution" class="exec-check">
                    <input
                      type="checkbox"
                      :checked="draft.executableActions.includes(act.id)"
                      @change="toggleStringItem(draft.executableActions, act.id)"
                    />
                    <span>{{ draft.executableActions.includes(act.id) ? '校验+受控写回' : '仅沙箱校验' }}</span>
                  </label>
                  <span v-else class="exec-tag muted">仅沙箱校验</span>
                </div>
              </div>
            </section>

            <!-- Section D: Functions & Rules -->
            <section class="scope-section">
              <header class="sec-head">
                <h4>确定性函数与规则门禁 FUNCTIONS &amp; RULES ({{ draft.scopedFunctions.length + draft.scopedRules.length }})</h4>
              </header>
              <div class="fn-rule-grid">
                <label
                  v-for="fn in catalog?.functions || []"
                  :key="fn.id + '@' + fn.version"
                  class="compact-item"
                  :class="{ checked: hasFunctionScoped(fn.id) }"
                >
                  <input
                    type="checkbox"
                    :checked="hasFunctionScoped(fn.id)"
                    @change="toggleFunctionScoped(fn)"
                  />
                  <div class="ci-body">
                    <strong>fx {{ fn.apiName || fn.id }}@{{ fn.version }}</strong>
                    <span>{{ fn.displayName }}</span>
                    <small>({{ fn.inputs.map(i => i.type).join(', ') }}) → {{ fn.outputType }}</small>
                  </div>
                </label>

                <label
                  v-for="rl in catalog?.rules || []"
                  :key="rl.id"
                  class="compact-item"
                  :class="{ checked: hasRuleScoped(rl.id) }"
                >
                  <input
                    type="checkbox"
                    :checked="hasRuleScoped(rl.id)"
                    @change="toggleRuleScoped(rl)"
                  />
                  <div class="ci-body">
                    <strong>rule {{ rl.id }}</strong>
                    <span>{{ rl.name }} · 钉死 v{{ pinnedRuleVersion(rl.id) || rl.activeVersion }}</span>
                    <small v-if="rl.hostEntity">宿主 {{ rl.hostEntity }} · 激活 v{{ rl.activeVersion }}</small>
                  </div>
                </label>
              </div>
            </section>
          </div>

          <!-- Right Preview Column matching Stitch Prototype -->
          <div class="scope-side-col">
            <div class="card code-preview-card">
              <div class="card-head">
                <h3>强类型 OSDK 调用示例 · Typed Client Preview</h3>
              </div>
              <div class="mini-tabs" role="tablist">
                <button type="button" :class="{ active: snippetLang === 'ts' }" @click="snippetLang = 'ts'">TypeScript</button>
                <button type="button" :class="{ active: snippetLang === 'py' }" @click="snippetLang = 'py'">Python (REST)</button>
                <button type="button" :class="{ active: snippetLang === 'curl' }" @click="snippetLang = 'curl'">REST v2</button>
              </div>
              <pre class="code-box"><code>{{ overviewCodeSnippet }}</code></pre>
            </div>

            <div class="card mcp-summary-card">
              <div class="card-head">
                <h3>Ontology MCP 服务端点 · Agent Ready</h3>
                <span class="mcp-tag" :class="{ on: draft.mcpEnabled }">
                  {{ draft.mcpEnabled ? 'MCP ON' : 'MCP OFF' }}
                </span>
              </div>
              <label class="mcp-switch-row">
                <span>将该应用授权范围暴露为 MCP Server ({{ docsArtifact?.mcpTools?.length || activeApp.mcpToolNames?.length || 0 }} Tools)</span>
                <input v-model="draft.mcpEnabled" type="checkbox" aria-label="开启或关闭应用级 Ontology MCP" />
              </label>
              <div class="endpoint-box">
                <code>POST {{ mcpEndpointPath }}</code>
                <button type="button" class="btn sm" @click="copyText(mcpFullUrl, 'MCP 端点地址已复制')">复制</button>
              </div>
              <div class="preset-pills">
                <button type="button" class="pill-btn" @click="switchView('mcp')">T3 / Claude Code</button>
                <button type="button" class="pill-btn" @click="switchView('mcp')">DinTal Claw</button>
                <button type="button" class="pill-btn" @click="switchView('mcp')">FDE Workbench</button>
              </div>
              <p class="security-foot">
                🛡️ 租户由鉴权上下文强制注入 · v1 仅暴露只读与 <code>validate_*</code> 工具 · 未勾选资源拦截返回 <code>403 OSDK_SCOPE_DENIED</code>
              </p>
            </div>
          </div>
        </div>

        <!-- VIEW 2: SDK Generation & OpenAPI -->
        <div v-else-if="activeView === 'sdk'" class="card view-card">
          <div class="card-head">
            <div>
              <h3>强类型 SDK 生成与 OpenAPI 3.1 制品</h3>
              <small>所有制品由同一份 ResolvedApplication 纯函数确定性生成；输入契约不变时 SHA-256 字节级一致，数值与金额类型静态映射绝不随运行值跳变。</small>
            </div>
            <div class="head-btns">
              <button type="button" class="btn" @click="loadArtifacts()">重新核对指纹</button>
              <button type="button" class="btn" @click="downloadPackageJson">下载 package.json</button>
              <button type="button" class="btn" @click="downloadOpenAPI">下载 openapi.json</button>
              <button type="button" class="btn primary" @click="downloadTypeScriptSDK">下载 {{ tsArtifact?.filename || 'index.ts' }}</button>
            </div>
          </div>

          <div class="artifact-meta-grid">
            <div class="meta-tile">
              <span>NPM 包名</span>
              <code>{{ activeApp.packageName }}</code>
            </div>
            <div class="meta-tile">
              <span>契约哈希 (Contract Hash)</span>
              <code>{{ tsArtifact?.contractHash || activeApp.contractHash }}</code>
            </div>
            <div class="meta-tile">
              <span>制品确定性指纹 (SHA-256)</span>
              <code>{{ tsArtifact?.sha256 || '正在计算…' }}</code>
            </div>
          </div>

          <div class="mini-tabs" role="tablist">
            <button type="button" :class="{ active: sdkFileTab === 'dts' }" @click="sdkFileTab = 'dts'">index.d.ts (类型声明)</button>
            <button type="button" :class="{ active: sdkFileTab === 'ts' }" @click="sdkFileTab = 'ts'">index.ts (客户端实现)</button>
            <button type="button" :class="{ active: sdkFileTab === 'pkg' }" @click="sdkFileTab = 'pkg'">package.json</button>
            <button type="button" :class="{ active: sdkFileTab === 'openapi' }" @click="sdkFileTab = 'openapi'">openapi.json (OpenAPI 3.1)</button>
          </div>
          <pre class="code-box tall"><code>{{ currentSdkPreviewText }}</code></pre>
        </div>

        <!-- VIEW 3: Live Ontology API & SDK Documentation -->
        <div v-else-if="activeView === 'docs'" class="card view-card">
          <div class="card-head">
            <div>
              <h3>实时 API 与 SDK 文档 · Scoped Ontology Reference</h3>
              <small>仅展示当前应用已授权的对象、关系、接口、函数、规则与行动接口（Python 示例使用标准库调用 REST OpenAPI，TypeScript 使用强类型 OSDK 包）。</small>
            </div>
          </div>

          <div class="filter-bar">
            <div class="cat-pills" role="group" aria-label="按资源类别筛选文档">
              <button
                v-for="cat in docCategories"
                :key="cat.id"
                type="button"
                :class="{ active: docCategory === cat.id }"
                @click="docCategory = cat.id"
              >
                {{ cat.label }} <small>{{ countDocsByCategory(cat.id) }}</small>
              </button>
            </div>
            <input
              v-model="docKeyword"
              type="search"
              class="input search-input"
              aria-label="搜索 API 文档"
              placeholder="搜索资源名称、路由或方法…"
            />
          </div>

          <div v-if="!filteredDocOps.length" class="empty-inline">当前筛选条件下暂无已授权接口文档。</div>
          <div v-else class="doc-list">
            <article v-for="op in filteredDocOps" :key="op.id" class="doc-op-card">
              <header class="doc-op-head">
                <div class="doc-op-title">
                  <span class="http-badge" :class="op.method.toLowerCase()">{{ op.method }}</span>
                  <code>{{ op.path }}</code>
                  <strong>{{ op.title }}</strong>
                </div>
                <span class="cat-tag">{{ op.category }}</span>
              </header>
              <ul v-if="op.notes?.length" class="doc-notes">
                <li v-for="(note, idx) in op.notes" :key="idx">{{ note }}</li>
              </ul>
              <div class="mini-tabs">
                <button type="button" :class="{ active: snippetLang === 'ts' }" @click="snippetLang = 'ts'">TypeScript OSDK</button>
                <button type="button" :class="{ active: snippetLang === 'py' }" @click="snippetLang = 'py'">Python 标准库 HTTP</button>
                <button type="button" :class="{ active: snippetLang === 'curl' }" @click="snippetLang = 'curl'">cURL / REST</button>
              </div>
              <pre class="code-box"><code>{{ snippetLang === 'ts' ? op.typescriptSnippet : snippetLang === 'py' ? op.pythonSnippet : op.curlSnippet }}</code></pre>
            </article>
          </div>
        </div>

        <!-- VIEW 4: Scoped Sandbox Playground -->
        <div v-else-if="activeView === 'playground'" class="card view-card">
          <div class="card-head">
            <div>
              <h3>在线试调沙箱 · Scoped Runtime Playground</h3>
              <small>严格按「当前应用 Scope ∩ 当前登录身份数据权限」执行只读查询与 VALIDATE_ONLY 行动门禁预演，不产生任何数据库写入或提案消耗。</small>
            </div>
          </div>

          <div class="preset-strip">
            <span>快捷授信验收场景：</span>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('list_org')">查询企业列表</button>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('get_fin')">单查融资项 FIN-A</button>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('rev_link')">反向遍历押品</button>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('calc_ltv')">计算押品 LTV 函数</button>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('eval_rule')">评估 LTV 规则门禁</button>
            <button type="button" class="pill-btn" @click="applyPlaygroundPreset('val_action')">预演补保证金行动</button>
            <button type="button" class="pill-btn danger-pill" @click="applyPlaygroundPreset('unscoped_obj')">越权探测未选对象 (403)</button>
          </div>

          <div v-if="activeApp.status !== 'active'" role="status" class="banner warn">
            <span>当前应用处于已停用状态（<code>disabled</code>），请先前往「本体资源范围」启用并保存后再运行沙箱试调。</span>
          </div>

          <form class="playground-form" @submit.prevent="executePreview">
            <div class="form-grid">
              <label>
                <span>调用类型 (Operation)</span>
                <select v-model="previewForm.kind" class="input" aria-label="试调操作类型">
                  <option value="list_objects">分页查询对象 (list_objects)</option>
                  <option value="get_object">按主键读取对象 (get_object)</option>
                  <option value="traverse_link">关联关系遍历 (traverse_link)</option>
                  <option value="execute_query">确定性函数求值 (execute_query)</option>
                  <option value="evaluate_rule">评估规则逻辑 (evaluate_rule)</option>
                  <option value="validate_action">行动门禁预演 (validate_action · VALIDATE_ONLY)</option>
                </select>
              </label>

              <label v-if="['list_objects', 'get_object', 'traverse_link'].includes(previewForm.kind)">
                <span>对象类型 (objectType)</span>
                <input v-model="previewForm.objectType" class="input" placeholder="如 Organization 或 CreditFacility" />
              </label>

              <label v-if="['get_object', 'traverse_link', 'evaluate_rule', 'validate_action'].includes(previewForm.kind)">
                <span>目标实例主键 (primaryKey)</span>
                <input v-model="previewForm.primaryKey" class="input" placeholder="如 ORG-A 或 FIN-A" />
              </label>

              <label v-if="previewForm.kind === 'traverse_link'">
                <span>关系 API 名 (linkName)</span>
                <input v-model="previewForm.linkName" class="input" placeholder="如 facility_mitigation_inverse" />
              </label>

              <label v-if="previewForm.kind === 'execute_query'">
                <span>函数标识 (apiName)</span>
                <input v-model="previewForm.apiName" class="input" placeholder="如 calc_collateral_ltv_bps" />
              </label>

              <label v-if="previewForm.kind === 'evaluate_rule'">
                <span>规则标识 (ruleId)</span>
                <input v-model="previewForm.ruleId" class="input" placeholder="如 RULE_FACILITY_COLLATERAL_LTV" />
              </label>

              <label v-if="previewForm.kind === 'validate_action'">
                <span>行动标识 (actionId)</span>
                <input v-model="previewForm.actionId" class="input" placeholder="如 confirm_collateral_ltv_margin" />
              </label>
            </div>

            <label v-if="['execute_query', 'evaluate_rule', 'validate_action'].includes(previewForm.kind)" class="block-field">
              <span>输入参数 JSON (parameters / inputs)</span>
              <textarea v-model="previewForm.paramsText" rows="4" class="input mono-area" />
            </label>

            <div class="form-actions">
              <button type="submit" class="btn primary" :disabled="previewRunning || activeApp.status !== 'active'">
                {{ previewRunning ? '执行中…' : '▷ 运行沙箱试调' }}
              </button>
            </div>
          </form>

          <div v-if="previewError" role="alert" class="banner err">{{ previewError }}</div>
          <div v-if="previewResult" class="preview-output">
            <div
              v-if="previewResult.productionBehavior === 'PENDING_APPROVAL_202' || previewResult.requiresApproval"
              class="approval-callout"
            >
              ⚠️ <strong>高风险受控行动提示：</strong>当前沙箱返回 <code>200 VALIDATE_ONLY</code> 门禁预演结果；生产环境调用 <code>VALIDATE_AND_EXECUTE</code> 时需携带 <code>Idempotency-Key</code>，服务端将提交受控提案并返回 <code>202 PENDING_APPROVAL</code>（可通过 <code>GET .../actions/requests/{idempotencyKey}</code> 轮询审批终态）。
            </div>
            <pre class="code-box"><code>{{ JSON.stringify(previewResult, null, 2) }}</code></pre>
          </div>
        </div>

        <!-- VIEW 5: Ontology MCP Service -->
        <div v-else-if="activeView === 'mcp'" class="card view-card">
          <div class="card-head">
            <div>
              <h3>应用级 Ontology MCP 服务 · Scoped Agent Tools</h3>
              <small>将当前勾选的对象查询、双向关系遍历、确定性函数、钉死版本规则与行动门禁预演动态装配为标准 JSON-RPC 2.0 MCP Server。</small>
            </div>
            <label class="mcp-head-toggle">
              <input v-model="draft.mcpEnabled" type="checkbox" />
              <span>{{ draft.mcpEnabled ? 'MCP 已开启' : 'MCP 已关闭' }}</span>
            </label>
          </div>

          <div v-if="!activeApp.mcpEnabled || !draft.mcpEnabled" role="status" class="banner warn">
            <span>当前应用尚未开启（或尚未保存）Ontology MCP 开关。外部客户端发起 <code>initialize</code> 或 <code>tools/list</code> 将直接返回 <code>404 OSDK_MCP_DISABLED</code>；请开启开关并点击右上角「保存范围配置」。</span>
          </div>

          <div class="mcp-notice-box">
            <strong>安全与写操作边界说明（v1）：</strong>
            <ul>
              <li>MCP 协议面向外部 AI Agent 主体，v1 默认仅注册只读查询、确定性计算、规则评估与 <code>validate_&lt;Action&gt;</code> 行动预演工具，<strong>不注册 <code>submit_&lt;Action&gt;</code> 写工具</strong>。</li>
              <li>连接该端点必须使用包含 <code>mcp:connect</code> 权限的应用 Bearer 凭据（推荐使用「MCP Agent 安全预设」签发，不含 <code>actions:execute</code>，从凭据层物理阻断绕过 MCP 直调 REST 写接口）。</li>
            </ul>
          </div>

          <div class="endpoint-box large">
            <span>专属 MCP HTTP 端点：</span>
            <code>{{ mcpFullUrl }}</code>
            <button type="button" class="btn sm" @click="copyText(mcpFullUrl, 'MCP 完整 URL 已复制')">复制 URL</button>
            <button type="button" class="btn sm primary" @click="jumpToMintMcpToken">签发 MCP 专用凭据 →</button>
          </div>

          <div class="mini-tabs">
            <button type="button" :class="{ active: mcpClientPreset === 'dsh' }" @click="mcpClientPreset = 'dsh'">DeepSeek Harness (dsh)</button>
            <button type="button" :class="{ active: mcpClientPreset === 'claude' }" @click="mcpClientPreset = 'claude'">T3 / Claude Code</button>
            <button type="button" :class="{ active: mcpClientPreset === 'claw' }" @click="mcpClientPreset = 'claw'">DinTal Claw</button>
            <button type="button" :class="{ active: mcpClientPreset === 'fde' }" @click="mcpClientPreset = 'fde'">FDE Workbench</button>
          </div>
          <div class="code-with-copy">
            <pre class="code-box"><code>{{ mcpClientConfigSnippet }}</code></pre>
            <button type="button" class="btn sm copy-float" @click="copyText(mcpClientConfigSnippet, 'MCP 接入配置已复制')">复制配置</button>
          </div>

          <h4 class="sub-heading">当前暴露的 MCP 工具清单 ({{ mcpToolsDisplay.length }})</h4>
          <table class="data-table">
            <thead>
              <tr>
                <th>工具名 (Tool Name ≤ 64 chars)</th>
                <th>类别</th>
                <th>模式</th>
                <th>语义描述</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="tool in mcpToolsDisplay" :key="tool.name">
                <td><code>{{ tool.name }}</code></td>
                <td>{{ tool.category }}</td>
                <td><span class="ro-badge">只读 / 预演</span></td>
                <td>{{ tool.description }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- VIEW 6: Credentials & Granular Permissions -->
        <div v-else-if="activeView === 'credentials'" class="card view-card">
          <div class="card-head">
            <div>
              <h3>访问凭证与细粒度权限 · Credentials &amp; Scopes</h3>
              <small>凭据格式为 <code>osdk_&lt;credId&gt;.&lt;secret&gt;</code>；明文密钥仅在签发当次内存展示一次，服务端仅存 SHA-256 摘要并执行恒定时间比对。</small>
            </div>
          </div>

          <!-- One-Time Token Reveal Box (Memory Only!) -->
          <div v-if="justIssuedToken" role="status" class="one-time-token-box">
            <div class="ott-head">
              <strong>🔑 新凭据已签发（明文仅展示这一次，刷新或切换应用后立即清除）：</strong>
              <button type="button" class="btn sm" @click="justIssuedToken = ''">我已妥善保存，关闭明文</button>
            </div>
            <div class="ott-row">
              <code data-testid="issued-osdk-token">{{ justIssuedToken }}</code>
              <button type="button" class="btn sm primary" @click="copyText(justIssuedToken, 'Bearer Token 已复制')">复制 Token</button>
            </div>
          </div>

          <div v-if="activeApp.status !== 'active'" role="status" class="banner warn">
            <span>当前应用处于已停用状态（<code>disabled</code>），停用期间已自动吊销历史凭据并禁止签发新凭据。</span>
          </div>

          <form class="cred-form" @submit.prevent="handleIssueCredential">
            <div class="cred-form-top">
              <label class="grow">
                <span>凭据名称 / 用途标识 *</span>
                <input
                  v-model="credForm.name"
                  class="input"
                  required
                  placeholder="如：Claude Code 授信尽调 MCP 凭据 / FDE Workbench 后端服务"
                />
              </label>
              <label>
                <span>有效期</span>
                <select v-model.number="credForm.expiresInHours" class="input">
                  <option :value="24">24 小时</option>
                  <option :value="168">7 天</option>
                  <option :value="720">30 天</option>
                  <option :value="2160">90 天</option>
                </select>
              </label>
              <div class="preset-col">
                <span>权限快捷预设</span>
                <div class="btn-pair">
                  <button type="button" class="btn sm" @click="applyCredPreset('mcp_safe')">MCP Agent 安全预设</button>
                  <button type="button" class="btn sm" @click="applyCredPreset('service_full')">受控服务端全预设</button>
                </div>
              </div>
            </div>

            <div class="perm-checks" role="group" aria-label="细粒度凭据权限">
              <label v-for="perm in allPermissions" :key="perm.id" class="perm-chip" :class="{ high: perm.highRisk }">
                <input
                  type="checkbox"
                  :checked="credForm.permissions.includes(perm.id)"
                  @change="togglePermission(perm.id)"
                />
                <span><code>{{ perm.id }}</code> · {{ perm.label }}</span>
              </label>
            </div>

            <div class="form-actions">
              <button type="submit" class="btn primary" :disabled="issuingCred || activeApp.status !== 'active' || !credForm.name.trim() || !credForm.permissions.length">
                {{ issuingCred ? '签发中…' : '＋ 签发一次性 Bearer 凭据' }}
              </button>
            </div>
          </form>

          <h4 class="sub-heading">已签发凭据台账 ({{ credentials.length }})</h4>
          <div v-if="!credentials.length" class="empty-inline">当前应用尚未签发访问凭据。</div>
          <table v-else class="data-table">
            <thead>
              <tr>
                <th>凭据名称</th>
                <th>凭据 ID</th>
                <th>授予权限 (Permissions)</th>
                <th>签发人 / 创建时间</th>
                <th>过期时间 / 最近调用</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in credentials" :key="c.credentialId">
                <td><strong>{{ c.name || c.credentialId }}</strong></td>
                <td><code>{{ c.credentialId }}</code></td>
                <td>
                  <div class="perm-tags">
                    <code v-for="p in c.permissions" :key="p">{{ p }}</code>
                  </div>
                </td>
                <td>{{ c.createdBy || '—' }}<br /><small>{{ formatTime(c.createdAt) }}</small></td>
                <td>{{ formatTime(c.expiresAt) }}<br /><small>最近使用: {{ c.lastUsedAt ? formatTime(c.lastUsedAt) : '尚未使用' }}</small></td>
                <td>
                  <span class="cred-state" :class="c.revokedAt ? 'revoked' : 'active'">
                    {{ c.revokedAt ? '已撤销' : '有效' }}
                  </span>
                </td>
                <td>
                  <button
                    v-if="!c.revokedAt"
                    type="button"
                    class="btn sm danger"
                    @click="confirmRevokeTarget = c"
                  >
                    撤销
                  </button>
                  <small v-else>{{ formatTime(c.revokedAt) }}</small>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
    </template>

    <!-- Create OSDK Application Modal -->
    <div v-if="showCreateModal" class="modal-backdrop" role="dialog" aria-modal="true" aria-label="新建 OSDK 应用">
      <form class="modal-card" @submit.prevent="submitCreateApp">
        <h3>新建 OSDK 应用</h3>
        <p class="modal-sub">系统将自动分配不可变语义化应用标识（无需手填裸 ID），并绑定当前生效本体 <code>{{ catalog?.ontologyDomain || 'njcb_corporate_credit_dd' }}</code>。</p>

        <label class="block-field">
          <span>应用名称 *</span>
          <input
            v-model="createForm.name"
            class="input"
            required
            placeholder="如：供应链风控核验服务"
            @input="syncSuggestedPackageName"
          />
        </label>

        <div class="two-fields">
          <label class="block-field">
            <span>NPM 包名 (packageName) *</span>
            <input
              v-model="createForm.packageName"
              class="input"
              required
              placeholder="@cognitive/supply-risk-osdk"
              @input="packageTouched = true"
            />
          </label>
          <div class="block-field">
            <span>应用唯一标识 (App ID · 系统自动分配)</span>
            <div class="readonly-id">{{ previewAutoAppId }}</div>
          </div>
        </div>

        <label class="block-field">
          <span>业务用途说明</span>
          <textarea v-model="createForm.description" rows="2" class="input" placeholder="简述消费端系统或 Agent 的业务边界…" />
        </label>

        <label class="toggle-inline">
          <input v-model="createForm.mcpEnabled" type="checkbox" />
          <span>同时开启该应用的 Ontology MCP 服务端点</span>
        </label>

        <p v-if="createError" role="alert" class="modal-err">{{ createError }}</p>

        <div class="modal-actions">
          <button type="button" class="btn" @click="showCreateModal = false">取消</button>
          <button type="submit" class="btn primary" :disabled="creatingApp">
            {{ creatingApp ? '创建中…' : '创建并配置范围' }}
          </button>
        </div>
      </form>
    </div>

    <!-- Two-Step Credential Revocation Confirmation Modal -->
    <div v-if="confirmRevokeTarget" class="modal-backdrop" role="dialog" aria-modal="true" aria-label="确认撤销凭据">
      <div class="modal-card compact">
        <h3>确认撤销访问凭据？</h3>
        <p class="modal-sub">
          即将立即吊销凭据 <strong>{{ confirmRevokeTarget.name || confirmRevokeTarget.credentialId }}</strong>
          （<code>{{ confirmRevokeTarget.credentialId }}</code>）。撤销后不可恢复，所有使用该 Bearer Token 的外部服务或 MCP 客户端将立即收到 <code>401 OSDK_UNAUTHENTICATED</code>。
        </p>
        <div class="modal-actions">
          <button type="button" class="btn" @click="confirmRevokeTarget = null">取消</button>
          <button type="button" class="btn danger" :disabled="revokingCred" @click="executeRevokeCredential">
            {{ revokingCred ? '撤销中…' : '确认立即撤销' }}
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import ListPagination from '../components/ListPagination.vue'
import {
  createOSDKApp,
  fetchOSDKCatalog,
  fetchOSDKDocsArtifact,
  fetchOSDKOpenAPIArtifact,
  fetchOSDKTypeScriptArtifact,
  getOSDKApp,
  issueOSDKCredential,
  listOSDKApps,
  listOSDKCredentials,
  OSDKApiError,
  resolveOSDKScope,
  revokeOSDKCredential,
  runOSDKPreview,
  updateOSDKApp,
  type OSDKApplication,
  type OSDKCatalog,
  type OSDKCatalogFunction,
  type OSDKCatalogRule,
  type OSDKCredential,
  type OSDKDocsArtifact,
  type OSDKMCPToolDoc,
  type OSDKPermission,
  type OSDKPreviewKind,
  type OSDKScopedFunctionRef,
  type OSDKScopedRuleRef,
  type OSDKTypeScriptArtifact
} from '../api/osdk'

type ConsoleViewId = 'scope' | 'sdk' | 'docs' | 'playground' | 'mcp' | 'credentials'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const saving = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')
const conflictReload = ref(false)
const missingDeps = ref<string[]>([])

const catalog = ref<OSDKCatalog | null>(null)
const apps = ref<OSDKApplication[]>([])
const activeAppId = ref('')
const activeView = ref<ConsoleViewId>('scope')

const appCatalogQuery = ref('')
const appCatalogFilter = ref<'all' | 'active' | 'mcp' | 'disabled'>('all')
const appCatalogOffset = ref(0)
const appCatalogLimit = ref(20)

const appFilterTabs = computed(() => [
  { key: 'all' as const, label: '全部', count: apps.value.length },
  { key: 'active' as const, label: '已生效', count: apps.value.filter(a => a.status === 'active').length },
  { key: 'mcp' as const, label: 'MCP 已启用', count: apps.value.filter(a => a.mcpEnabled).length },
  { key: 'disabled' as const, label: '已停用', count: apps.value.filter(a => a.status !== 'active').length },
])

const filteredCatalogApps = computed(() => {
  const q = appCatalogQuery.value.toLowerCase()
  return apps.value.filter(a => {
    if (appCatalogFilter.value === 'active' && a.status !== 'active') return false
    if (appCatalogFilter.value === 'mcp' && !a.mcpEnabled) return false
    if (appCatalogFilter.value === 'disabled' && a.status === 'active') return false
    if (!q) return true
    return `${a.name} ${a.packageName} ${a.appId} ${a.description || ''}`.toLowerCase().includes(q)
  })
})

const pagedCatalogApps = computed(() =>
  filteredCatalogApps.value.slice(appCatalogOffset.value, appCatalogOffset.value + appCatalogLimit.value),
)

function countAppTotalResources(app: OSDKApplication): number {
  return (
    (app.scopedObjectTypes?.length || 0) +
    (app.scopedLinkTypes?.length || 0) +
    (app.scopedInterfaces?.length || 0) +
    (app.scopedActionTypes?.length || 0) +
    (app.scopedFunctions?.length || 0) +
    (app.scopedRules?.length || 0)
  )
}

const docsArtifact = ref<OSDKDocsArtifact | null>(null)
const tsArtifact = ref<OSDKTypeScriptArtifact | null>(null)
const openapiArtifact = ref<Record<string, unknown> | null>(null)
const credentials = ref<OSDKCredential[]>([])

const snippetLang = ref<'ts' | 'py' | 'curl'>('ts')
const sdkFileTab = ref<'dts' | 'ts' | 'pkg' | 'openapi'>('dts')
const docCategory = ref('all')
const docKeyword = ref('')
const mcpClientPreset = ref<'dsh' | 'claude' | 'claw' | 'fde'>('dsh')

// Editable draft state for activeApp
const draft = reactive({
  status: 'active' as string,
  mcpEnabled: false,
  allowActionExecution: false,
  executableActions: [] as string[],
  scopedObjectTypes: [] as string[],
  scopedLinkTypes: [] as string[],
  scopedInterfaces: [] as string[],
  scopedActionTypes: [] as string[],
  scopedFunctions: [] as OSDKScopedFunctionRef[],
  scopedRules: [] as OSDKScopedRuleRef[]
})

// Playground state
const previewRunning = ref(false)
const previewError = ref('')
const previewResult = ref<Record<string, unknown> | null>(null)
const previewForm = reactive({
  kind: 'list_objects' as OSDKPreviewKind,
  objectType: 'Organization',
  primaryKey: 'ORG-A',
  linkName: 'facility_mitigation_inverse',
  apiName: 'calc_collateral_ltv_bps',
  ruleId: 'RULE_FACILITY_COLLATERAL_LTV',
  actionId: 'confirm_collateral_ltv_margin',
  paramsText: '{\n  "exposure_amount_fen": 4500000000,\n  "appraised_value_fen": 6000000000\n}'
})

// Credentials state
const issuingCred = ref(false)
const revokingCred = ref(false)
const justIssuedToken = ref('')
const confirmRevokeTarget = ref<OSDKCredential | null>(null)
const credForm = reactive({
  name: 'Claude Code 授信尽调 MCP 凭据',
  expiresInHours: 168,
  permissions: ['objects:read', 'queries:execute', 'rules:evaluate', 'actions:validate', 'mcp:connect'] as OSDKPermission[]
})

const allPermissions: Array<{ id: OSDKPermission; label: string; highRisk?: boolean }> = [
  { id: 'objects:read', label: '读取对象与关联关系' },
  { id: 'evidence:read', label: '读取逐笔关系的证据引用（需同时授权读取对象）' },
  { id: 'queries:execute', label: '执行确定性函数' },
  { id: 'rules:evaluate', label: '评估规则逻辑' },
  { id: 'actions:validate', label: '行动门禁预演 (VALIDATE_ONLY)' },
  { id: 'mcp:connect', label: '连接应用级 Ontology MCP' },
  { id: 'actions:execute', label: '受控提交行动 (VALIDATE_AND_EXECUTE)', highRisk: true }
]

// Create modal state
const showCreateModal = ref(false)
const creatingApp = ref(false)
const createError = ref('')
const packageTouched = ref(false)
const createForm = reactive({
  name: '',
  packageName: '',
  description: '',
  mcpEnabled: true
})

let detailAbort: AbortController | null = null
let detailSeq = 0
let previewSeq = 0

const activeApp = computed(() => apps.value.find(a => a.appId === activeAppId.value) || null)

const totalScopedCount = computed(
  () =>
    draft.scopedObjectTypes.length +
    draft.scopedLinkTypes.length +
    draft.scopedInterfaces.length +
    draft.scopedActionTypes.length +
    draft.scopedFunctions.length +
    draft.scopedRules.length
)

const totalCatalogCount = computed(() => {
  const c = catalog.value
  if (!c) return totalScopedCount.value
  return (
    c.objectTypes.length +
    c.linkTypes.length +
    c.interfaces.length +
    c.actionTypes.length +
    c.functions.length +
    c.rules.length
  )
})

function canonicalDraftSignature(source: {
  status: string
  mcpEnabled: boolean
  allowActionExecution: boolean
  executableActions: string[]
  scopedObjectTypes: string[]
  scopedLinkTypes: string[]
  scopedInterfaces: string[]
  scopedActionTypes: string[]
  scopedFunctions: OSDKScopedFunctionRef[]
  scopedRules: OSDKScopedRuleRef[]
}): string {
  return JSON.stringify({
    status: source.status || 'active',
    mcpEnabled: Boolean(source.mcpEnabled),
    allowActionExecution: Boolean(source.allowActionExecution),
    executableActions: [...source.executableActions].sort(),
    scopedObjectTypes: [...source.scopedObjectTypes].sort(),
    scopedLinkTypes: [...source.scopedLinkTypes].sort(),
    scopedInterfaces: [...source.scopedInterfaces].sort(),
    scopedActionTypes: [...source.scopedActionTypes].sort(),
    scopedFunctions: [...source.scopedFunctions]
      .map(f => ({ id: f.id, version: f.version, revision: f.revision }))
      .sort((a, b) => a.id.localeCompare(b.id)),
    scopedRules: [...source.scopedRules]
      .map(r => ({ id: r.id, version: r.version }))
      .sort((a, b) => a.id.localeCompare(b.id))
  })
}

const isDirty = computed(() => {
  if (!activeApp.value) return false
  const baseline = canonicalDraftSignature({
    status: activeApp.value.status || 'active',
    mcpEnabled: activeApp.value.mcpEnabled,
    allowActionExecution: Boolean(activeApp.value.executionPolicy?.allowActionExecution),
    executableActions: activeApp.value.executionPolicy?.executableActions || [],
    scopedObjectTypes: activeApp.value.scopedObjectTypes || [],
    scopedLinkTypes: activeApp.value.scopedLinkTypes || [],
    scopedInterfaces: activeApp.value.scopedInterfaces || [],
    scopedActionTypes: activeApp.value.scopedActionTypes || [],
    scopedFunctions: activeApp.value.scopedFunctions || [],
    scopedRules: activeApp.value.scopedRules || []
  })
  return canonicalDraftSignature(draft) !== baseline
})

const navTabs = computed(() => [
  { id: 'scope' as ConsoleViewId, label: '本体资源范围', badge: activeApp.value ? String(totalScopedCount.value) : '', badgeTone: 'blue' },
  { id: 'sdk' as ConsoleViewId, label: 'SDK 生成与下载', badge: '', badgeTone: '' },
  { id: 'docs' as ConsoleViewId, label: '实时 API 与 SDK 文档', badge: docsArtifact.value ? String(docsArtifact.value.operations.length) : '', badgeTone: '' },
  { id: 'playground' as ConsoleViewId, label: '在线试调沙箱', badge: '', badgeTone: '' },
  {
    id: 'mcp' as ConsoleViewId,
    label: 'Ontology MCP 服务',
    badge: activeApp.value ? (draft.mcpEnabled ? '已启用' : '已关闭') : '',
    badgeTone: draft.mcpEnabled ? 'green' : 'muted'
  },
  { id: 'credentials' as ConsoleViewId, label: '访问凭证与权限', badge: credentials.value.length ? String(credentials.value.length) : '', badgeTone: '' }
])

const docCategories = [
  { id: 'all', label: '全部' },
  { id: 'object', label: '对象 Object' },
  { id: 'objectSet', label: '对象集 Object Set' },
  { id: 'link', label: '关系 Link' },
  { id: 'interface', label: '接口 Interface' },
  { id: 'function', label: '函数 Function' },
  { id: 'rule', label: '规则 Rule' },
  { id: 'action', label: '行动 Action' }
]

const filteredDocOps = computed(() => {
  const ops = docsArtifact.value?.operations || []
  const kw = docKeyword.value.trim().toLowerCase()
  return ops.filter(op => {
    if (docCategory.value !== 'all' && op.category !== docCategory.value) return false
    if (!kw) return true
    return (
      op.title.toLowerCase().includes(kw) ||
      op.path.toLowerCase().includes(kw) ||
      op.id.toLowerCase().includes(kw)
    )
  })
})

const mcpEndpointPath = computed(() =>
  activeApp.value ? `/api/osdk/v2/apps/${activeApp.value.appId}/mcp` : '/api/osdk/v2/apps/{appId}/mcp'
)

const mcpFullUrl = computed(() => {
  const origin = typeof window === 'undefined' ? 'http://127.0.0.1:5492' : window.location.origin
  return `${origin}${mcpEndpointPath.value}`
})

const mcpToolsDisplay = computed<OSDKMCPToolDoc[]>(() => {
  if (docsArtifact.value?.mcpTools?.length) return docsArtifact.value.mcpTools
  return (activeApp.value?.mcpToolNames || []).map(name => ({
    name,
    category: name.startsWith('validate_')
      ? 'action'
      : name.startsWith('query_')
        ? 'function'
        : name.startsWith('rule_')
          ? 'rule'
          : name.startsWith('traverse_')
            ? 'link'
            : 'object',
    description: `受控调用 ${name}`,
    readOnly: true
  }))
})

const mcpClientConfigSnippet = computed(() => {
  const tokenPlaceholder = justIssuedToken.value || '<YOUR_OSDK_MCP_BEARER_TOKEN>'
  const rawSlug = (activeApp.value?.appId || 'osdk')
    .toLowerCase()
    .replace(/^app_/, '')
    .replace(/_osdk$/, '')
    .replace(/[^a-z0-9_]+/g, '_')
    .replace(/^_+|_+$/g, '')
  const serverKey = `cognitive_${rawSlug || 'osdk'}`.slice(0, 32).replace(/_+$/g, '')
  if (mcpClientPreset.value === 'dsh') {
    return [
      '# 追加至 ~/.dsh/profiles/desktop/cordis.patch.yml（支持 HMR 热加载）',
      '- id: mcp-manager',
      '  name: "@deepseek-ai/dsh-mcp-manager"',
      '  config:',
      '    servers:',
      `      ${serverKey}:`,
      '        transport: streamable-http',
      `        url: ${mcpFullUrl.value}`,
      '        headers:',
      `          Authorization: "Bearer ${tokenPlaceholder}"`,
      '        enabled: true',
      '        toolLoading: eager',
    ].join('\n')
  }
  if (mcpClientPreset.value === 'claw') {
    return JSON.stringify(
      {
        dinTalClawMcp: {
          [serverKey]: {
            transport: 'streamable-http',
            url: mcpFullUrl.value,
            headers: { Authorization: `Bearer ${tokenPlaceholder}` }
          }
        }
      },
      null,
      2
    )
  }
  if (mcpClientPreset.value === 'fde') {
    return JSON.stringify(
      {
        osdkPackage: activeApp.value?.packageName || '@cognitive/osdk-app',
        contractHash: activeApp.value?.contractHash || '',
        mcpServerUrl: mcpFullUrl.value,
        authHeader: `Bearer ${tokenPlaceholder}`
      },
      null,
      2
    )
  }
  return JSON.stringify(
    {
      mcpServers: {
        [serverKey]: {
          type: 'http',
          url: mcpFullUrl.value,
          headers: {
            Authorization: `Bearer ${tokenPlaceholder}`
          }
        }
      }
    },
    null,
    2
  )
})

const overviewCodeSnippet = computed(() => {
  const firstOp = docsArtifact.value?.operations?.[0]
  if (firstOp) {
    return snippetLang.value === 'ts'
      ? firstOp.typescriptSnippet
      : snippetLang.value === 'py'
        ? firstOp.pythonSnippet
        : firstOp.curlSnippet
  }
  const pkg = activeApp.value?.packageName || '@cognitive/credit-dd-osdk'
  const domain = activeApp.value?.ontologyDomain || 'njcb_corporate_credit_dd'
  const obj = draft.scopedObjectTypes[0] || 'Organization'
  const fn = draft.scopedFunctions[0]?.id || 'calc_collateral_ltv_bps'
  const act = draft.scopedActionTypes[0] || 'confirm_collateral_ltv_margin'
  if (snippetLang.value === 'py') {
    return [
      'import json, os, urllib.request',
      '',
      `BASE = os.environ.get("COGNITIVE_URL", "http://127.0.0.1:5492") + "/api/osdk/v2/ontologies/${domain}"`,
      'HEADERS = {"Authorization": f"Bearer {os.environ[\'COGNITIVE_OSDK_TOKEN\']}", "Content-Type": "application/json"}',
      '',
      `req = urllib.request.Request(f"{BASE}/objects/${obj}?pageSize=20", headers=HEADERS)`,
      'with urllib.request.urlopen(req) as resp:',
      '    print(json.loads(resp.read().decode()))'
    ].join('\n')
  }
  if (snippetLang.value === 'curl') {
    return [
      `curl -sS "$COGNITIVE_URL/api/osdk/v2/ontologies/${domain}/objects/${obj}?pageSize=20" \\`,
      '  -H "Authorization: Bearer $COGNITIVE_OSDK_TOKEN"'
    ].join('\n')
  }
  return [
    `import { createClient } from '${pkg}'`,
    '',
    'const client = createClient({ baseUrl: window.location.origin, token: process.env.COGNITIVE_OSDK_TOKEN! })',
    '',
    `// 1. 强类型读取受控对象 (${obj})`,
    `const page = await client.fetchPage('${obj}', { pageSize: 20 })`,
    '',
    `// 2. 调用确定性函数 (${fn})`,
    `const calc = await client.executeQuery('${fn}', { exposure_amount_fen: 4500000000, appraised_value_fen: 6000000000 })`,
    '',
    `// 3. 预演受控行动门禁 (${act})`,
    `const check = await client.applyAction('${act}', { mode: 'VALIDATE_ONLY', target: { primaryKey: 'FIN-A' }, parameters: { supplement_margin_bps: 2500, adjusted_exposure_fen: 4000000000 } })`
  ].join('\n')
})

const currentSdkPreviewText = computed(() => {
  if (sdkFileTab.value === 'dts') return tsArtifact.value?.indexDts || '// 正在生成 TypeScript 类型声明…'
  if (sdkFileTab.value === 'ts') return tsArtifact.value?.indexTs || '// 正在生成 TypeScript 客户端代码…'
  if (sdkFileTab.value === 'pkg') return tsArtifact.value?.packageJson || '{}'
  return openapiArtifact.value ? JSON.stringify(openapiArtifact.value, null, 2) : '// 正在生成 OpenAPI 3.1 契约…'
})

const previewAutoAppId = computed(() => {
  const raw = createForm.packageName.split('/').pop() || createForm.name || 'custom'
  const slug = raw
    .replace(/-osdk$/i, '')
    .replace(/[^a-zA-Z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
    .toUpperCase()
  return `APP_${slug || 'CUSTOM'}_<系统分配6位码>`
})

function resetDraftFromApp(): void {
  const app = activeApp.value
  missingDeps.value = []
  conflictReload.value = false
  if (!app) return
  draft.status = app.status || 'active'
  draft.mcpEnabled = Boolean(app.mcpEnabled)
  draft.allowActionExecution = Boolean(app.executionPolicy?.allowActionExecution)
  draft.executableActions = [...(app.executionPolicy?.executableActions || [])]
  draft.scopedObjectTypes = [...(app.scopedObjectTypes || [])]
  draft.scopedLinkTypes = [...(app.scopedLinkTypes || [])]
  draft.scopedInterfaces = [...(app.scopedInterfaces || [])]
  draft.scopedActionTypes = [...(app.scopedActionTypes || [])]
  draft.scopedFunctions = (app.scopedFunctions || []).map(f => ({ ...f }))
  draft.scopedRules = (app.scopedRules || []).map(r => ({ ...r }))
}

function entityHue(key: string): string {
  const map: Record<string, string> = {
    Organization: 'hue-indigo',
    NaturalPerson: 'hue-pink',
    CreditFacility: 'hue-amber',
    CollateralAsset: 'hue-emerald',
    BusinessContract: 'hue-violet'
  }
  return map[key] || 'hue-slate'
}

function shortHash(hash: string): string {
  return hash.length > 22 ? `${hash.slice(0, 19)}…` : hash
}

function countEntityLinks(entityKey: string): number {
  return (catalog.value?.linkTypes || []).filter(
    l =>
      draft.scopedLinkTypes.includes(l.key) &&
      (l.sourceTypes.includes(entityKey) || l.targetTypes.includes(entityKey))
  ).length
}

function countEntityActions(entityKey: string): number {
  return (catalog.value?.actionTypes || []).filter(
    a => draft.scopedActionTypes.includes(a.id) && a.targetEntity === entityKey
  ).length
}

function interfacesForEntity(entityKey: string): string[] {
  return (catalog.value?.interfaces || [])
    .filter(i => draft.scopedInterfaces.includes(i.key) && i.implementations.includes(entityKey))
    .map(i => i.key)
}

function toggleStringItem(list: string[], item: string): void {
  const idx = list.indexOf(item)
  if (idx >= 0) list.splice(idx, 1)
  else list.push(item)
}

function toggleActionItem(actionId: string): void {
  toggleStringItem(draft.scopedActionTypes, actionId)
  if (!draft.scopedActionTypes.includes(actionId)) {
    const execIdx = draft.executableActions.indexOf(actionId)
    if (execIdx >= 0) draft.executableActions.splice(execIdx, 1)
  }
}

function hasFunctionScoped(fnId: string): boolean {
  return draft.scopedFunctions.some(f => f.id === fnId)
}

function toggleFunctionScoped(fn: OSDKCatalogFunction): void {
  const idx = draft.scopedFunctions.findIndex(f => f.id === fn.id)
  if (idx >= 0) draft.scopedFunctions.splice(idx, 1)
  else draft.scopedFunctions.push({ id: fn.id, version: fn.version, revision: fn.revision })
}

function hasRuleScoped(ruleId: string): boolean {
  return draft.scopedRules.some(r => r.id === ruleId)
}

function pinnedRuleVersion(ruleId: string): string {
  return draft.scopedRules.find(r => r.id === ruleId)?.version || ''
}

function toggleRuleScoped(rl: OSDKCatalogRule): void {
  const idx = draft.scopedRules.findIndex(r => r.id === rl.id)
  if (idx >= 0) draft.scopedRules.splice(idx, 1)
  else draft.scopedRules.push({ id: rl.id, version: rl.activeVersion || '1.0.0' })
}

function syncPinnedVersions(): void {
  if (!catalog.value) return
  for (const r of draft.scopedRules) {
    const latest = catalog.value.rules.find(cr => cr.id === r.id)
    if (latest?.activeVersion) r.version = latest.activeVersion
  }
  for (const f of draft.scopedFunctions) {
    const latest = catalog.value.functions.find(cf => cf.id === f.id)
    if (latest) {
      f.version = latest.version
      f.revision = latest.revision
    }
  }
  noticeMsg.value = '已将草稿中的规则与函数版本对齐至最新生效版本，请点击「保存范围配置」生效。'
}

function clearAppScopedState(): void {
  justIssuedToken.value = ''
  previewResult.value = null
  previewError.value = ''
  previewRunning.value = false
  previewSeq++
  tsArtifact.value = null
  openapiArtifact.value = null
  docsArtifact.value = null
  credentials.value = []
  missingDeps.value = []
  conflictReload.value = false
}

function applyMissingDependencies(): void {
  const c = catalog.value
  if (!c) return
  const unresolved: string[] = []
  let added = 0
  const tryMatchToken = (kindHint: string, rawToken: string): boolean => {
    const token = rawToken.trim()
    if (!token) return false
    const baseToken = token.includes('@') ? token.slice(0, token.indexOf('@')) : token
    if ((!kindHint || kindHint === 'object') && c.objectTypes.some(o => o.key === token)) {
      if (!draft.scopedObjectTypes.includes(token)) {
        draft.scopedObjectTypes.push(token)
        added++
      }
      return true
    }
    const link = (!kindHint || kindHint === 'link')
      ? c.linkTypes.find(l => l.key === token || l.forwardApi === token)
      : undefined
    if (link) {
      if (!draft.scopedLinkTypes.includes(link.key)) {
        draft.scopedLinkTypes.push(link.key)
        added++
      }
      return true
    }
    if ((!kindHint || kindHint === 'interface') && c.interfaces.some(i => i.key === token)) {
      if (!draft.scopedInterfaces.includes(token)) {
        draft.scopedInterfaces.push(token)
        added++
      }
      return true
    }
    const rule = (!kindHint || kindHint === 'rule') ? c.rules.find(r => r.id === baseToken) : undefined
    if (rule) {
      if (!hasRuleScoped(rule.id)) {
        draft.scopedRules.push({ id: rule.id, version: rule.activeVersion || '1.0.0' })
        added++
      }
      return true
    }
    const fn = (!kindHint || kindHint === 'function')
      ? c.functions.find(f => f.id === baseToken || f.apiName === baseToken)
      : undefined
    if (fn) {
      if (!hasFunctionScoped(fn.id)) {
        draft.scopedFunctions.push({ id: fn.id, version: fn.version, revision: fn.revision })
        added++
      }
      return true
    }
    return false
  }

  for (const raw of missingDeps.value) {
    const colonIdx = raw.indexOf(':')
    const prefix = colonIdx >= 0 ? raw.slice(0, colonIdx).trim() : ''
    const body = colonIdx >= 0 ? raw.slice(colonIdx + 1).trim() : raw.trim()
    const knownPrefix = ['object', 'link', 'interface', 'rule', 'function', 'action'].includes(prefix)
    let matched = false
    if (!knownPrefix && prefix) {
      // Multi-peer link dependency e.g. "actual_control: Organization | NaturalPerson"
      matched = tryMatchToken('link', prefix) || matched
    }
    const candidates = body.split('|').map(s => s.trim()).filter(Boolean)
    for (const cand of candidates) {
      if (tryMatchToken(knownPrefix ? prefix : '', cand)) {
        matched = true
        if (candidates.length > 1 && !knownPrefix) break
      }
    }
    if (!matched) unresolved.push(raw)
  }

  missingDeps.value = unresolved
  if (added > 0 && !unresolved.length) {
    noticeMsg.value = '已勾选缺失依赖，请核对后点击「保存范围配置」。'
  } else if (added > 0) {
    noticeMsg.value = '已补齐部分可识别依赖，剩余项请核对横幅提示。'
  }
}

function countDocsByCategory(catId: string): number {
  const ops = docsArtifact.value?.operations || []
  if (catId === 'all') return ops.length
  return ops.filter(o => o.category === catId).length
}

async function loadWorkspace(): Promise<void> {
  detailAbort?.abort()
  const controller = new AbortController()
  detailAbort = controller
  const seq = ++detailSeq
  loading.value = true
  errorMsg.value = ''
  clearAppScopedState()

  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const [catRes, appsRes] = await Promise.all([
      fetchOSDKCatalog(scope, controller.signal),
      listOSDKApps(scope, controller.signal)
    ])
    if (seq !== detailSeq) return
    catalog.value = catRes
    apps.value = appsRes.apps || []

    const queryApp = String(route.query.app || '')
    const target = queryApp ? apps.value.find(a => a.appId === queryApp) || null : null
    activeAppId.value = target?.appId || ''
    resetDraftFromApp()

    if (target) {
      await loadActiveAppResources(target.appId, controller.signal, seq)
    }
  } catch (err) {
    if (controller.signal.aborted || seq !== detailSeq) return
    errorMsg.value = err instanceof Error ? err.message : String(err)
  } finally {
    if (seq === detailSeq) loading.value = false
  }
}

async function loadActiveAppResources(appId: string, signal: AbortSignal, seq: number): Promise<void> {
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const [docs, creds] = await Promise.all([
      fetchOSDKDocsArtifact(scope, appId, signal),
      listOSDKCredentials(scope, appId, signal)
    ])
    if (seq !== detailSeq || signal.aborted) return
    docsArtifact.value = docs
    credentials.value = creds.credentials || []
    if (activeView.value === 'sdk') {
      await loadArtifacts(signal, seq)
    }
  } catch (err) {
    if (signal.aborted || seq !== detailSeq) return
    errorMsg.value = err instanceof Error ? err.message : String(err)
  }
}

async function loadArtifacts(signal?: AbortSignal, seq = detailSeq): Promise<void> {
  if (!activeApp.value) return
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const [tsRes, oaRes] = await Promise.all([
      fetchOSDKTypeScriptArtifact(scope, activeApp.value.appId, signal),
      fetchOSDKOpenAPIArtifact(scope, activeApp.value.appId, signal)
    ])
    if (seq !== detailSeq || signal?.aborted) return
    tsArtifact.value = tsRes
    openapiArtifact.value = oaRes
  } catch (err) {
    if (signal?.aborted || seq !== detailSeq) return
    errorMsg.value = err instanceof Error ? err.message : String(err)
  }
}

async function backToAppCatalog(): Promise<void> {
  if (isDirty.value && !window.confirm('当前应用有未保存的范围修改，确认放弃修改并返回应用目录？')) {
    return
  }
  detailAbort?.abort()
  activeAppId.value = ''
  clearAppScopedState()
  errorMsg.value = ''
  noticeMsg.value = ''
  const q = { ...route.query }
  delete q.app
  await router.push({ query: q })
}

async function onSelectApp(nextAppId: string): Promise<void> {
  if (!nextAppId) {
    await backToAppCatalog()
    return
  }
  if (nextAppId === activeAppId.value) return
  if (isDirty.value && !window.confirm('当前应用有未保存的范围修改，确认放弃修改并切换应用？')) {
    return
  }
  detailAbort?.abort()
  const controller = new AbortController()
  detailAbort = controller
  const seq = ++detailSeq

  activeAppId.value = nextAppId
  clearAppScopedState()
  errorMsg.value = ''
  noticeMsg.value = ''
  resetDraftFromApp()

  await router.push({ query: { ...route.query, app: nextAppId } })
  await loadActiveAppResources(nextAppId, controller.signal, seq)
}

async function switchView(viewId: ConsoleViewId): Promise<void> {
  activeView.value = viewId
  errorMsg.value = ''
  noticeMsg.value = ''
  if (viewId === 'sdk' && activeApp.value && !tsArtifact.value) {
    await loadArtifacts()
  }
}

async function saveScopeChanges(): Promise<void> {
  if (!activeApp.value) return
  const targetAppId = activeApp.value.appId
  saving.value = true
  errorMsg.value = ''
  noticeMsg.value = ''
  missingDeps.value = []
  conflictReload.value = false
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const updated = await updateOSDKApp(scope, targetAppId, {
      name: activeApp.value.name,
      packageName: activeApp.value.packageName,
      description: activeApp.value.description,
      revision: activeApp.value.revision,
      status: draft.status,
      mcpEnabled: draft.mcpEnabled,
      scopedObjectTypes: draft.scopedObjectTypes,
      scopedLinkTypes: draft.scopedLinkTypes,
      scopedInterfaces: draft.scopedInterfaces,
      scopedActionTypes: draft.scopedActionTypes,
      scopedFunctions: draft.scopedFunctions,
      scopedRules: draft.scopedRules,
      executionPolicy: {
        allowActionExecution: draft.allowActionExecution,
        executableActions: draft.executableActions
      }
    })
    const idx = apps.value.findIndex(a => a.appId === updated.appId)
    if (idx >= 0) apps.value[idx] = updated
    if (activeAppId.value !== targetAppId) return
    if (updated.status !== 'active') justIssuedToken.value = ''
    resetDraftFromApp()
    tsArtifact.value = null
    openapiArtifact.value = null
    noticeMsg.value = `已保存范围与策略配置（Revision r${updated.revision}）。`
    detailAbort?.abort()
    const controller = new AbortController()
    detailAbort = controller
    const seq = ++detailSeq
    await loadActiveAppResources(updated.appId, controller.signal, seq)
  } catch (err) {
    if (activeAppId.value !== targetAppId) return
    if (err instanceof OSDKApiError) {
      errorMsg.value = err.message
      if (err.missingDependencies.length) missingDeps.value = err.missingDependencies
      if (err.status === 409) conflictReload.value = true
    } else {
      errorMsg.value = err instanceof Error ? err.message : String(err)
    }
  } finally {
    saving.value = false
  }
}

async function reloadActiveApp(): Promise<void> {
  if (!activeAppId.value) return
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const fresh = await getOSDKApp(scope, activeAppId.value)
    const idx = apps.value.findIndex(a => a.appId === fresh.appId)
    if (idx >= 0) apps.value[idx] = fresh
    resetDraftFromApp()
    errorMsg.value = ''
    noticeMsg.value = `已同步最新修订 r${fresh.revision}。`
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : String(err)
  }
}

function triggerDownload(filename: string, content: string, mime = 'text/plain;charset=utf-8'): void {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

async function downloadTypeScriptSDK(): Promise<void> {
  if (!tsArtifact.value) await loadArtifacts()
  if (!tsArtifact.value) return
  triggerDownload(tsArtifact.value.filename || 'osdk-client.ts', tsArtifact.value.indexTs)
  noticeMsg.value = `已下载强类型 SDK：${tsArtifact.value.filename}（SHA-256: ${tsArtifact.value.sha256.slice(0, 16)}…）`
}

async function downloadPackageJson(): Promise<void> {
  if (!tsArtifact.value) await loadArtifacts()
  if (!tsArtifact.value) return
  triggerDownload('package.json', tsArtifact.value.packageJson, 'application/json;charset=utf-8')
  noticeMsg.value = '已下载 SDK package.json。'
}

async function downloadOpenAPI(): Promise<void> {
  if (!openapiArtifact.value) await loadArtifacts()
  if (!openapiArtifact.value || !activeApp.value) return
  const fname = `${activeApp.value.appId.toLowerCase()}-openapi.json`
  triggerDownload(fname, JSON.stringify(openapiArtifact.value, null, 2), 'application/json;charset=utf-8')
  noticeMsg.value = `已导出 OpenAPI 3.1 契约：${fname}`
}

function applyPlaygroundPreset(preset: string): void {
  previewError.value = ''
  previewResult.value = null
  if (preset === 'list_org') {
    previewForm.kind = 'list_objects'
    previewForm.objectType = 'Organization'
  } else if (preset === 'get_fin') {
    previewForm.kind = 'get_object'
    previewForm.objectType = 'CreditFacility'
    previewForm.primaryKey = 'FIN-A'
  } else if (preset === 'rev_link') {
    previewForm.kind = 'traverse_link'
    previewForm.objectType = 'CreditFacility'
    previewForm.primaryKey = 'FIN-A'
    previewForm.linkName = 'facility_mitigation_inverse'
  } else if (preset === 'calc_ltv') {
    previewForm.kind = 'execute_query'
    previewForm.apiName = 'calc_collateral_ltv_bps'
    previewForm.paramsText = JSON.stringify({ exposure_amount_fen: 4500000000, appraised_value_fen: 6000000000 }, null, 2)
  } else if (preset === 'eval_rule') {
    previewForm.kind = 'evaluate_rule'
    previewForm.ruleId = 'RULE_FACILITY_COLLATERAL_LTV'
    previewForm.primaryKey = 'FIN-A'
    previewForm.paramsText = JSON.stringify(
      { exposure_amount_fen: 4500000000, appraised_value_fen: 6000000000, lien_rank: 1 },
      null,
      2
    )
  } else if (preset === 'val_action') {
    previewForm.kind = 'validate_action'
    previewForm.actionId = 'confirm_collateral_ltv_margin'
    previewForm.primaryKey = 'FIN-A'
    previewForm.paramsText = JSON.stringify(
      { supplement_margin_bps: 2500, adjusted_exposure_fen: 4000000000 },
      null,
      2
    )
  } else if (preset === 'unscoped_obj') {
    previewForm.kind = 'list_objects'
    previewForm.objectType = 'BusinessContract'
  }
}

async function executePreview(): Promise<void> {
  if (!activeApp.value) return
  const targetAppId = activeApp.value.appId
  const pSeq = ++previewSeq
  const seq = detailSeq
  previewRunning.value = true
  previewError.value = ''
  previewResult.value = null
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)

  let parsedParams: Record<string, unknown> | undefined
  if (['execute_query', 'evaluate_rule', 'validate_action'].includes(previewForm.kind)) {
    try {
      parsedParams = previewForm.paramsText.trim() ? JSON.parse(previewForm.paramsText) : {}
    } catch {
      previewError.value = '输入参数 JSON 格式有误，请检查括号与引号。'
      previewRunning.value = false
      return
    }
  }

  try {
    const res = await runOSDKPreview(
      scope,
      targetAppId,
      {
        kind: previewForm.kind,
        objectType: previewForm.objectType.trim(),
        primaryKey: previewForm.primaryKey.trim(),
        linkName: previewForm.linkName.trim(),
        apiName: previewForm.apiName.trim(),
        ruleId: previewForm.ruleId.trim(),
        actionId: previewForm.actionId.trim(),
        parameters: parsedParams
      },
      detailAbort?.signal
    )
    if (seq !== detailSeq || pSeq !== previewSeq || activeAppId.value !== targetAppId) return
    previewResult.value = res
  } catch (err) {
    if (seq !== detailSeq || pSeq !== previewSeq || activeAppId.value !== targetAppId) return
    if (err instanceof OSDKApiError) {
      previewError.value = `${err.status} ${err.errorCode ? `[${err.errorCode}] ` : ''}${err.message}`
    } else {
      previewError.value = err instanceof Error ? err.message : String(err)
    }
  } finally {
    if (pSeq === previewSeq) previewRunning.value = false
  }
}

function applyCredPreset(kind: 'mcp_safe' | 'service_full'): void {
  if (kind === 'mcp_safe') {
    credForm.permissions = ['objects:read', 'queries:execute', 'rules:evaluate', 'actions:validate', 'mcp:connect']
  } else {
    credForm.permissions = [
      'objects:read',
      'queries:execute',
      'rules:evaluate',
      'actions:validate',
      'actions:execute',
      'mcp:connect'
    ]
  }
}

function togglePermission(perm: OSDKPermission): void {
  const idx = credForm.permissions.indexOf(perm)
  if (idx >= 0) credForm.permissions.splice(idx, 1)
  else credForm.permissions.push(perm)
}

function jumpToMintMcpToken(): void {
  applyCredPreset('mcp_safe')
  credForm.name = `${activeApp.value?.name || 'OSDK'} MCP Agent 凭据`
  activeView.value = 'credentials'
}

async function handleIssueCredential(): Promise<void> {
  if (!activeApp.value) return
  const targetAppId = activeApp.value.appId
  issuingCred.value = true
  errorMsg.value = ''
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const res = await issueOSDKCredential(scope, targetAppId, {
      name: credForm.name.trim(),
      permissions: credForm.permissions,
      expiresInHours: credForm.expiresInHours
    })
    if (activeAppId.value !== targetAppId) return
    justIssuedToken.value = res.token
    credentials.value = [res.credential, ...credentials.value]
    noticeMsg.value = '访问凭据已签发，请立即复制保存明文 Token。'
  } catch (err) {
    if (activeAppId.value !== targetAppId) return
    errorMsg.value = err instanceof Error ? err.message : String(err)
  } finally {
    issuingCred.value = false
  }
}

async function executeRevokeCredential(): Promise<void> {
  if (!activeApp.value || !confirmRevokeTarget.value) return
  const targetAppId = activeApp.value.appId
  revokingCred.value = true
  const target = confirmRevokeTarget.value
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    await revokeOSDKCredential(scope, targetAppId, target.credentialId)
    const fresh = await listOSDKCredentials(scope, targetAppId)
    if (activeAppId.value !== targetAppId) return
    credentials.value = fresh.credentials || []
    confirmRevokeTarget.value = null
    noticeMsg.value = `凭据 ${target.credentialId} 已成功撤销。`
  } catch (err) {
    if (activeAppId.value !== targetAppId) return
    errorMsg.value = err instanceof Error ? err.message : String(err)
  } finally {
    revokingCred.value = false
  }
}

function openCreateModal(): void {
  if (isDirty.value && !window.confirm('当前应用有未保存的范围修改，确认放弃修改并新建应用？')) {
    return
  }
  createForm.name = ''
  createForm.packageName = ''
  createForm.description = ''
  createForm.mcpEnabled = true
  packageTouched.value = false
  createError.value = ''
  showCreateModal.value = true
}

function syncSuggestedPackageName(): void {
  if (packageTouched.value) return
  const ascii = createForm.name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  createForm.packageName = `@cognitive/${ascii || 'custom-app'}-osdk`
}

async function submitCreateApp(): Promise<void> {
  creatingApp.value = true
  createError.value = ''
  const scope = resolveOSDKScope(route.query as Record<string, unknown>)
  try {
    const defaultObj = catalog.value?.objectTypes[0]?.key
    const created = await createOSDKApp(scope, {
      name: createForm.name.trim(),
      packageName: createForm.packageName.trim(),
      description: createForm.description.trim(),
      mcpEnabled: createForm.mcpEnabled,
      scopedObjectTypes: defaultObj ? [defaultObj] : []
    })
    apps.value = [created, ...apps.value]
    activeAppId.value = created.appId
    activeView.value = 'scope'
    showCreateModal.value = false
    clearAppScopedState()
    resetDraftFromApp()
    noticeMsg.value = `已创建应用 ${created.name}（系统分配标识 ${created.appId}）。`
    await router.replace({ query: { ...route.query, app: created.appId } })
    detailAbort?.abort()
    const controller = new AbortController()
    detailAbort = controller
    const seq = ++detailSeq
    await loadActiveAppResources(created.appId, controller.signal, seq)
  } catch (err) {
    createError.value = err instanceof Error ? err.message : String(err)
  } finally {
    creatingApp.value = false
  }
}

async function copyText(text: string, tip: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text)
    noticeMsg.value = tip
  } catch {
    noticeMsg.value = tip
  }
}

function formatTime(iso?: string): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toISOString().replace('T', ' ').slice(0, 16)
}

onBeforeRouteLeave(() => {
  return !isDirty.value || window.confirm('有未保存的 OSDK 应用范围配置，确认放弃修改并离开？')
})

onBeforeRouteUpdate((to, from) => {
  if (to.query.scope === from.query.scope && to.query.workspace_id === from.query.workspace_id) return true
  return !isDirty.value || window.confirm('切换工作区将丢弃未保存的 OSDK 应用范围配置，确认继续？')
})

watch(
  () => route.query.app,
  nextApp => {
    const queryApp = typeof nextApp === 'string' ? nextApp : ''
    if (!queryApp && activeAppId.value) {
      activeAppId.value = ''
      clearAppScopedState()
    } else if (queryApp && queryApp !== activeAppId.value && apps.value.some(a => a.appId === queryApp)) {
      void onSelectApp(queryApp)
    }
  }
)

watch(
  () => [route.query.scope, route.query.workspace_id],
  () => {
    void loadWorkspace()
  }
)

onMounted(() => {
  void loadWorkspace()
})

onBeforeUnmount(() => {
  detailAbort?.abort()
})
</script>

<style scoped lang="scss">
.dev-console-page {
  display: grid;
  grid-template-columns: 232px minmax(0, 1fr);
  min-height: var(--app-content-height, calc(100dvh - 54px));
  background: var(--paper, #f4f6fb);
  color: var(--ink, #111827);
  box-sizing: border-box;
}

.dev-console-page.in-catalog {
  grid-template-columns: minmax(0, 1fr);
  background: var(--om-surface, #ffffff);
}

.osdk-catalog-stage {
  min-height: var(--app-content-height, calc(100dvh - 54px));
}

.catalog-banner {
  margin: 12px 20px 0;
}

.osdk-desc-line {
  font-size: 12px;
  color: var(--om-sub, #64748b);
  max-width: 360px;
}

.back-catalog-btn {
  justify-content: flex-start !important;
  font-weight: 620 !important;
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}

.console-rail {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px 14px;
  background: var(--panel, #ffffff);
  border-right: 1px solid var(--line, #e2e8f0);
  box-sizing: border-box;
}

.rail-brand {
  padding: 0 4px;
  .rail-eyebrow {
    display: block;
    font: 600 10px/1.3 'JetBrains Mono', ui-monospace, monospace;
    letter-spacing: 0.06em;
    color: var(--muted, #64748b);
  }
  h1 {
    margin: 2px 0 0;
    font-size: 16px;
    font-weight: 700;
    color: var(--ink, #0f172a);
  }
}

.app-selector-card {
  padding: 11px;
  border-radius: 10px;
  border: 1px solid var(--line, #e2e8f0);
  background: var(--paper-2, #f8fafc);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.selector-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font: 600 10px/1.2 'JetBrains Mono', ui-monospace, monospace;
  color: var(--muted, #64748b);
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    &.ok { background: #16a34a; }
    &.off { background: #94a3b8; }
  }
}

.app-select {
  width: 100%;
  min-width: 0;
  padding: 6px 8px;
  border-radius: 7px;
  border: 1px solid var(--line, #cbd5e1);
  background: var(--panel, #fff);
  color: var(--ink, #0f172a);
  font-size: 12.5px;
  font-weight: 600;
}

.selected-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  code {
    font-size: 11px;
    color: var(--blue, #2563eb);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small {
    font: 500 10.5px/1.3 'JetBrains Mono', ui-monospace, monospace;
    color: var(--muted, #64748b);
  }
}

.no-app-hint {
  margin: 0;
  font-size: 12px;
  color: var(--muted, #64748b);
}

.rail-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.rail-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--ink, #334155);
  font-size: 12.5px;
  font-weight: 500;
  text-align: left;
  cursor: pointer;
  &:hover:not(:disabled) {
    background: var(--paper, #f1f5f9);
  }
  &.active {
    background: var(--accent-soft, #eff6ff);
    color: var(--blue, #2563eb);
    font-weight: 650;
  }
  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
}

.rail-badge {
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  background: #e2e8f0;
  color: #334155;
  &.blue { background: #2563eb; color: #ffffff; }
  &.green { background: #dcfce7; color: #15803d; }
  &.muted { background: #f1f5f9; color: #64748b; }
}

.rail-footer {
  padding-top: 10px;
  border-top: 1px solid var(--line, #e2e8f0);
  display: flex;
  flex-direction: column;
  gap: 3px;
  font-size: 11px;
  color: var(--muted, #64748b);
  code {
    font-size: 11px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.console-workspace {
  padding: 18px 22px 32px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.card, .hero-card {
  background: var(--panel, #ffffff);
  border: 1px solid var(--line, #e2e8f0);
  border-radius: 12px;
  padding: 16px 18px;
  box-sizing: border-box;
  min-width: 0;
}

.hero-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.hero-titles {
  min-width: 0;
  flex: 1;
}

.title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  h2 {
    margin: 0;
    font-size: 19px;
    font-weight: 700;
  }
}

.pkg-pill {
  padding: 3px 9px;
  border-radius: 6px;
  background: var(--paper, #f1f5f9);
  border: 1px solid var(--line, #e2e8f0);
  font-size: 12px;
}

.status-pill, .mcp-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}

.status-pill.ok {
  background: #dcfce7;
  color: #166534;
  .status-dot { width: 7px; height: 7px; border-radius: 50%; background: #16a34a; }
}
.status-pill.muted {
  background: #f1f5f9;
  color: #475569;
  .status-dot { width: 7px; height: 7px; border-radius: 50%; background: #94a3b8; }
}

.mcp-pill {
  background: #f1f5f9;
  color: #475569;
  &.on { background: #eff6ff; color: #1d4ed8; border: 1px solid #bfdbfe; }
}

.hero-desc {
  margin: 8px 0 6px;
  font-size: 12.5px;
  color: var(--muted, #64748b);
}

.hero-hashes {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 11.5px;
  color: var(--muted, #64748b);
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.stale-bar, .dirty-bar {
  margin-top: 12px;
  padding: 9px 12px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 12px;
}
.stale-bar {
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #92400e;
}
.dirty-bar {
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1e40af;
  .dirty-btns { display: flex; gap: 8px; }
}

.scope-two-col {
  display: grid;
  grid-template-columns: minmax(0, 7fr) minmax(0, 5fr);
  gap: 14px;
  align-items: start;
}

.scope-side-col {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
  h3 {
    margin: 0;
    font-size: 14.5px;
    font-weight: 700;
  }
  small {
    display: block;
    margin-top: 3px;
    font-size: 12px;
    color: var(--muted, #64748b);
  }
}

.count-chip {
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--paper, #f1f5f9);
  font: 600 11.5px/1.4 'JetBrains Mono', ui-monospace, monospace;
}

.policy-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  padding: 10px 12px;
  margin-bottom: 14px;
  border-radius: 8px;
  background: var(--paper-2, #f8fafc);
  border: 1px solid var(--line, #e2e8f0);
  font-size: 12px;
}

.toggle-inline {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  cursor: pointer;
}

.scope-section {
  margin-top: 14px;
  .sec-head h4 {
    margin: 0 0 8px;
    font-size: 11.5px;
    font-weight: 700;
    letter-spacing: 0.03em;
    color: var(--muted, #64748b);
  }
}

.entity-rows, .action-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.entity-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 9px 11px;
  border-radius: 9px;
  border: 1px solid var(--line, #e2e8f0);
  cursor: pointer;
  &.checked {
    border-color: #93c5fd;
    background: rgba(37, 99, 235, 0.03);
  }
}

.obj-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 650;
  &.sm { padding: 2px 7px; font-size: 11px; }
  &.hue-indigo { background: #eef2ff; color: #3730a3; border: 1px solid #c7d2fe; }
  &.hue-pink { background: #fdf2f8; color: #9d174d; border: 1px solid #fbcfe8; }
  &.hue-amber { background: #fffbeb; color: #b45309; border: 1px solid #fde68a; }
  &.hue-emerald { background: #ecfdf5; color: #047857; border: 1px solid #a7f3d0; }
  &.hue-violet { background: #f5f3ff; color: #6d28d9; border: 1px solid #ddd6fe; }
  &.hue-slate { background: #f1f5f9; color: #334155; border: 1px solid #cbd5e1; }
}

.pk-tag, .meta-chip, .iface-chip, .gate-chip, .gov-chip {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11.5px;
  background: var(--paper, #f1f5f9);
  color: var(--ink, #334155);
}
.iface-chip { background: #eff6ff; color: #1d4ed8; }
.gate-chip { font-family: 'JetBrains Mono', ui-monospace, monospace; font-size: 11px; }
.gov-chip { background: #fef3c7; color: #92400e; font-weight: 600; }

.sub-two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.compact-checks, .fn-rule-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 8px;
}

.compact-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--line, #e2e8f0);
  cursor: pointer;
  font-size: 12px;
  &.checked { border-color: #93c5fd; background: rgba(37, 99, 235, 0.03); }
  .ci-body {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    code, small { color: var(--muted, #64748b); font-size: 11px; word-break: break-all; }
  }
}

.action-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 9px 12px;
  border-radius: 9px;
  border: 1px solid var(--line, #e2e8f0);
  &.checked { border-color: #93c5fd; background: rgba(37, 99, 235, 0.03); }
  .act-main {
    display: flex;
    align-items: flex-start;
    gap: 9px;
    cursor: pointer;
    flex: 1;
    min-width: 0;
  }
  .act-title {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 7px;
    font-size: 12.5px;
  }
  .act-sub {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 4px;
  }
}

.exec-check {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 999px;
  background: #dcfce7;
  color: #166534;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}
.exec-tag.muted {
  padding: 3px 9px;
  border-radius: 999px;
  background: #f1f5f9;
  color: #64748b;
  font-size: 11.5px;
}

.mini-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 8px;
  button {
    padding: 5px 10px;
    border-radius: 6px;
    border: 1px solid var(--line, #e2e8f0);
    background: var(--paper-2, #f8fafc);
    color: var(--ink, #334155);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    &.active {
      background: #2563eb;
      border-color: #2563eb;
      color: #ffffff;
    }
  }
}

.code-box {
  margin: 0;
  padding: 12px 14px;
  border-radius: 9px;
  background: #0f172a;
  color: #e2e8f0;
  font: 400 12px/1.55 'JetBrains Mono', ui-monospace, monospace;
  overflow-x: auto;
  max-width: 100%;
  &.tall { max-height: 480px; overflow-y: auto; }
}

.mcp-switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 11px;
  border-radius: 8px;
  background: var(--paper-2, #f8fafc);
  border: 1px solid var(--line, #e2e8f0);
  font-size: 12.5px;
  font-weight: 600;
  margin-bottom: 10px;
}

.endpoint-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding: 8px 11px;
  border-radius: 8px;
  background: var(--paper, #f1f5f9);
  border: 1px solid var(--line, #e2e8f0);
  margin-bottom: 10px;
  code {
    font-size: 11.5px;
    word-break: break-all;
    flex: 1;
    min-width: 160px;
  }
  &.large { padding: 11px 14px; }
}

.preset-pills, .preset-strip, .cat-pills {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 10px;
  font-size: 12px;
}

.pill-btn, .cat-pills button {
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--line, #cbd5e1);
  background: var(--panel, #ffffff);
  color: var(--ink, #334155);
  font-size: 12px;
  cursor: pointer;
  &:hover, &.active {
    background: #eff6ff;
    border-color: #2563eb;
    color: #1d4ed8;
  }
  &.danger-pill {
    border-color: #fecaca;
    color: #b91c1c;
  }
}

.security-foot {
  margin: 8px 0 0;
  padding: 8px 10px;
  border-radius: 8px;
  background: #eff6ff;
  color: #1e40af;
  font-size: 11.5px;
  line-height: 1.45;
}

.artifact-meta-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 10px;
  margin-bottom: 12px;
}

.meta-tile {
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--paper-2, #f8fafc);
  border: 1px solid var(--line, #e2e8f0);
  span { display: block; font-size: 11px; color: var(--muted, #64748b); margin-bottom: 4px; }
  code { font-size: 11.5px; word-break: break-all; }
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}

.doc-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.doc-op-card {
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line, #e2e8f0);
  background: var(--paper-2, #f8fafc);
}

.doc-op-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}

.doc-op-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
}

.http-badge {
  padding: 2px 7px;
  border-radius: 5px;
  font: 700 11px/1.3 'JetBrains Mono', ui-monospace, monospace;
  background: #dbeafe;
  color: #1d4ed8;
  &.post { background: #dcfce7; color: #15803d; }
}

.doc-notes {
  margin: 0 0 8px;
  padding-left: 18px;
  font-size: 12px;
  color: var(--muted, #475569);
}

.playground-form, .cred-form {
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line, #e2e8f0);
  background: var(--paper-2, #f8fafc);
  margin-bottom: 12px;
}

.form-grid, .cred-form-top {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 10px;
  margin-bottom: 10px;
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 12px;
    font-weight: 600;
  }
}

.block-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 10px;
  font-size: 12px;
  font-weight: 600;
}

.input {
  width: 100%;
  box-sizing: border-box;
  padding: 7px 10px;
  border-radius: 7px;
  border: 1px solid var(--line, #cbd5e1);
  background: var(--panel, #ffffff);
  color: var(--ink, #0f172a);
  font-size: 12.5px;
}
.search-input { max-width: 260px; }
.mono-area { font-family: 'JetBrains Mono', ui-monospace, monospace; font-size: 12px; }

.approval-callout, .mcp-notice-box, .one-time-token-box {
  padding: 10px 13px;
  border-radius: 9px;
  margin-bottom: 12px;
  font-size: 12px;
  line-height: 1.5;
}
.approval-callout {
  background: #fffbeb;
  border: 1px solid #fcd34d;
  color: #92400e;
}
.mcp-notice-box {
  background: #f8fafc;
  border: 1px solid #cbd5e1;
  ul { margin: 6px 0 0; padding-left: 18px; }
}
.one-time-token-box {
  background: #ecfdf5;
  border: 1px solid #6ee7b7;
  color: #065f46;
  .ott-head, .ott-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
  }
  .ott-row {
    margin-top: 8px;
    code {
      padding: 6px 10px;
      border-radius: 6px;
      background: #ffffff;
      border: 1px solid #a7f3d0;
      word-break: break-all;
      flex: 1;
    }
  }
}

.perm-checks {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
}

.perm-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border-radius: 7px;
  border: 1px solid var(--line, #cbd5e1);
  background: var(--panel, #fff);
  font-size: 12px;
  cursor: pointer;
  &.high { border-color: #fcd34d; background: #fffbeb; }
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  th, td {
    padding: 9px 10px;
    border-bottom: 1px solid var(--line, #e2e8f0);
    text-align: left;
    vertical-align: top;
  }
  th { color: var(--muted, #64748b); font-weight: 600; background: var(--paper-2, #f8fafc); }
}

.perm-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  code {
    padding: 1px 6px;
    border-radius: 4px;
    background: var(--paper, #f1f5f9);
    font-size: 11px;
  }
}

.cred-state {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  &.active { background: #dcfce7; color: #166534; }
  &.revoked { background: #fee2e2; color: #991b1b; }
}

.code-with-copy {
  position: relative;
  margin-bottom: 14px;
  .copy-float {
    position: absolute;
    top: 8px;
    right: 8px;
  }
}

.banner {
  margin: 0;
  padding: 10px 14px;
  border-radius: 9px;
  font-size: 12.5px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  &.err { background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; }
  &.ok { background: #f0fdf4; border: 1px solid #bbf7d0; color: #166534; }
  &.warn { background: #fffbeb; border: 1px solid #fde68a; color: #92400e; }
}

.dep-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 4px;
  code { padding: 2px 6px; border-radius: 4px; background: #fef3c7; }
}

.btn {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--line, #cbd5e1);
  background: var(--panel, #ffffff);
  color: var(--ink, #1e293b);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  &.primary { background: #2563eb; border-color: #2563eb; color: #ffffff; }
  &.danger { background: #dc2626; border-color: #dc2626; color: #ffffff; }
  &.sm { padding: 4px 9px; font-size: 11.5px; }
  &.full-btn { width: 100%; justify-content: center; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.btn-pair, .head-btns {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.empty-hero {
  flex: 1;
  display: flex;
  flex-direction: column;
  .empty-box {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 20px;
    background: var(--panel, #fff);
    border: 1px solid var(--line, #e2e8f0);
    border-radius: 14px;
    padding: 26px 28px;
    h2 { margin: 0 0 6px; font-size: 18px; }
    p { margin: 0; max-width: 72ch; font-size: 13px; color: var(--muted, #64748b); line-height: 1.55; }
  }
  .empty-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 16px;
  }
  .empty-pillars {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
    gap: 12px;
    margin-top: auto;
  }
  .pillar-card {
    display: grid;
    gap: 6px;
    padding: 16px 18px;
    border-radius: 11px;
    border: 1px solid var(--line, #e2e8f0);
    background: var(--paper-2, #f8fafc);
    strong { font-size: 13.5px; }
    span { font-size: 12px; color: var(--muted, #64748b); line-height: 1.52; }
  }
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1200;
  background: rgba(15, 23, 42, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.modal-card {
  width: min(560px, 100%);
  background: var(--panel, #ffffff);
  border: 1px solid var(--line, #e2e8f0);
  border-radius: 14px;
  padding: 20px 22px;
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.18);
  &.compact { width: min(440px, 100%); }
  h3 { margin: 0 0 6px; font-size: 16px; }
  .modal-sub { margin: 0 0 14px; font-size: 12.5px; color: var(--muted, #64748b); line-height: 1.5; }
}

.two-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 10px;
}

.readonly-id {
  padding: 7px 10px;
  border-radius: 7px;
  background: var(--paper, #f1f5f9);
  border: 1px dashed var(--line, #cbd5e1);
  font: 600 12px/1.4 'JetBrains Mono', ui-monospace, monospace;
  color: var(--muted, #475569);
}

.modal-err {
  color: #dc2626;
  font-size: 12px;
  margin: 6px 0;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}

@media (max-width: 1120px) {
  .scope-two-col, .sub-two-col {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 820px) {
  .dev-console-page {
    grid-template-columns: minmax(0, 1fr);
  }
  .console-rail {
    border-right: none;
    border-bottom: 1px solid var(--line, #e2e8f0);
  }
  .rail-nav {
    flex-direction: row;
    flex-wrap: wrap;
  }
  .console-workspace {
    padding: 14px 12px 24px;
  }
  .data-table {
    display: block;
    overflow-x: auto;
  }
}
</style>
