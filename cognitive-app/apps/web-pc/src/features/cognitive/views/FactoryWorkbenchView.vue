<template>
  <section class="factory-page">
    <div v-if="feedback" class="feedback-toast" role="status">{{ feedback }} <span>✓</span></div>
    <header class="factory-header">
      <div class="brandline">
        <span class="brand-kicker">COGNITIVE FACTORY</span>
        <span class="slash">/</span>
        <span class="workspace-switch-wrap">
          <button class="workspace-switch" type="button" :aria-expanded="workspaceMenuOpen" @click="workspaceMenuOpen = !workspaceMenuOpen"><span class="workspace-name">{{ activeWorkspace.name }}</span><span class="workspace-caret">⌄</span></button>
          <div v-if="workspaceMenuOpen" class="workspace-menu">
            <span class="menu-label">切换工程工作区</span>
            <button v-for="workspace in workspaces" :key="workspace.id" type="button" :class="{ selected: workspace.id === activeWorkspace.id }" @click="selectWorkspace(workspace)"><span><b>{{ workspace.name }}</b><small>{{ workspace.meta || workspace.status || '工作区草稿' }}</small></span><i v-if="workspace.id === activeWorkspace.id">✓</i></button>
            <button class="new-workspace" type="button" @click="createWorkspace">＋ 新建工作区</button>
          </div>
        </span>
        <span class="workspace-state"><i />{{ journeyStageLabel }}</span>
      </div>
      <div class="header-actions">
        <button class="quiet-button copilot-trigger" type="button" :disabled="!hasWorkspace" @click="copilotOpen = true">✦ AI 对话</button>
        <button class="quiet-button" type="button" @click="toggleHistory">↺ 语义 Diff / 历史</button>
        <button class="quiet-button" type="button" :disabled="importingPack || !hasWorkspace" @click="importIndustryPack">{{ importingPack ? '导入中…' : '导入合同评审样例' }}</button>
        <button class="quiet-button" type="button" @click="saveWorkspace">保存草稿</button>
        <button class="quiet-button" type="button" :disabled="!hasWorkspace || !candidates.length" @click="commitWorkspaceDraft">提交检查点</button>
        <button class="publish-button" type="button" :disabled="!canPublish" @click="publishWorkspace">发布版本 <span>→</span></button>
      </div>
    </header>

    <FactoryCopilotDrawer
      :open="copilotOpen"
      :workspace-id="activeWorkspace.id"
      :workspace-name="activeWorkspace.name"
      :goal="goal"
      :materials="materials"
      @close="copilotOpen = false" />

    <div class="mode-switch" role="tablist" aria-label="工作台模式">
      <button :class="{ active: mode === 'build' }" type="button" @click="mode = 'build'">设计构建</button>
      <button :class="{ active: mode === 'delivery' }" type="button" @click="mode = 'delivery'">交付集成</button>
      <span class="mode-note">Factory 负责生成可验证资产，Harness 负责实际运行</span>
    </div>

    <nav v-if="mode === 'build'" class="project-tabs" aria-label="项目空间页签">
      <button v-for="(tab, index) in projectTabs" :key="tab.key" :class="{ active: activeProjectTab === tab.key }" type="button" @click="focusProjectTab(tab.key)"><span class="project-tab-index">{{ index + 1 }}</span><span>{{ tab.label }}</span></button>
    </nav>
    <div v-if="mode === 'build' && hasWorkspace" class="workspace-context-line" aria-label="项目状态"><span><b>Journey</b>{{ journeyStageLabel }}</span><span><b>草稿</b>{{ revision }}</span><span><b>来源</b>{{ materials.length }}</span><span class="context-next"><b>下一步</b>{{ journey?.next_actions[0] || '等待目标' }}</span></div>

    <section v-if="mode === 'build' && activeProjectTab === 'overview' && journey" id="project-overview" class="journey-strip" aria-label="项目 Journey">
      <div class="journey-strip-main">
        <div class="journey-strip-title"><span class="section-eyebrow">PROJECT JOURNEY</span><strong>{{ journey.stage_label }}</strong><span class="journey-percent">{{ journey.progress }}%</span></div>
        <div class="journey-progress"><i :style="{ width: `${journey.progress}%` }" /></div>
      </div>
      <div class="journey-strip-detail">
        <span v-if="journey.blocked.length" class="journey-blocked"><b>阻塞</b>{{ journey.blocked[0] }}</span>
        <span v-else class="journey-clear"><b>状态</b>当前阶段没有阻塞</span>
        <span class="journey-next"><b>下一步</b>{{ journey.next_actions[0] || '等待事件' }}</span>
      </div>
    </section>

    <section v-if="mode === 'build' && activeProjectTab === 'overview' && hasWorkspace && buildTasks.length" class="build-task-strip" aria-label="运行反馈形成的构建任务">
      <div class="build-task-strip-head"><span class="section-eyebrow">FEEDBACK → BUILD TASK</span><strong>{{ buildTasks.length }} 项运行反馈待处理</strong></div>
      <div class="build-task-list"><article v-for="task in buildTasks.slice(0, 3)" :key="task.build_task_id" class="build-task-row"><span class="build-task-mark">↻</span><div><strong>{{ task.title }}</strong><small>{{ task.detail }} · Release {{ task.release_id }}</small></div><span class="build-task-status">{{ task.status === 'open' ? '待处理' : task.status }}</span></article></div>
    </section>

    <template v-if="mode === 'build'">
      <section v-if="activeProjectTab === 'overview'" class="project-overview" aria-label="项目空间概览">
        <div class="project-view-heading">
          <div><span class="section-eyebrow">PROJECT WORKSPACE</span><h1>{{ activeWorkspace.name }}</h1><p>{{ activeWorkspace.description || '以一个业务目标开始，把材料转成可验证、可发布的语义变更。' }}</p></div>
          <div class="overview-actions"><button class="publish-button" type="button" @click="focusProjectTab('build')">开始构建 <span>→</span></button><button class="quiet-button" type="button" @click="copilotOpen = true">✦ 向 AI 描述目标</button></div>
        </div>
        <div class="overview-metrics"><div><strong>{{ snapshot.object }}</strong><span>对象</span></div><div><strong>{{ snapshot.relation }}</strong><span>关系</span></div><div><strong>{{ snapshot.logic }}</strong><span>逻辑</span></div><div><strong>{{ snapshot.journey }}</strong><span>Journey</span></div><div><strong>{{ materials.length }}</strong><span>材料来源</span></div></div>
        <div class="overview-columns">
          <section class="overview-section"><header><h2>下一步</h2><span>{{ journey?.next_actions[0] || '从业务目标开始' }}</span></header><button type="button" class="overview-link" @click="focusProjectTab('build')"><b>01</b><span><strong>定义业务目标</strong><small>告诉 AI 这次工程要让业务记住什么</small></span><i>→</i></button><button type="button" class="overview-link" @click="focusProjectTab('evidence')"><b>02</b><span><strong>补充材料与证据</strong><small>{{ materials.length ? `${materials.length} 个来源已绑定` : '绑定文件、数据集或来源连接' }}</small></span><i>→</i></button><button type="button" class="overview-link" @click="focusProjectTab('validation')"><b>03</b><span><strong>检查并评审</strong><small>{{ validationState === 'passed' ? '质量闸已通过' : '构建完成后运行结构与引用检查' }}</small></span><i>→</i></button></section>
          <section class="overview-section"><header><h2>当前版本</h2><span>{{ revision }}</span></header><div class="overview-release"><strong>{{ publishedReleaseId ? `v${runtimeVersion}` : '草稿' }}</strong><span>{{ publishedReleaseId ? `已发布至 ${releaseEnvironment}` : '尚未发布运行版本' }}</span></div><button type="button" class="overview-link" @click="focusProjectTab('version')"><b>↗</b><span><strong>查看版本与变更</strong><small>检查语义 Diff、提交记录与发布信息</small></span><i>→</i></button><div v-if="journey?.blocked.length" class="overview-blocked"><b>当前阻塞</b><span>{{ journey.blocked[0] }}</span></div></section>
        </div>
      </section>

      <section v-if="activeProjectTab === 'build'" id="project-build" class="goal-card">
        <div class="goal-copy">
          <span class="section-eyebrow">01 / 业务目标</span>
          <h1>告诉 Factory<br><em>你要让业务记住什么。</em></h1>
          <p>AI 会从目标和材料中提出原语变更；确认前不会改动已发布定义。</p>
        </div>
        <div class="goal-input-wrap">
          <textarea v-model="goal" aria-label="业务目标" placeholder="例如：让系统记住一单拟办事项走到哪一步、由谁负责、下一步需要什么证据。" @keydown.meta.enter="generateCandidates" @keydown.ctrl.enter="generateCandidates" />
          <div class="goal-input-footer">
            <div class="material-chips">
              <input v-model="materialDraft" class="material-input" :disabled="!hasWorkspace" placeholder="引用文件或数据集 ID" @keydown.enter.prevent="addMaterial" />
              <button class="material-chip" type="button" :disabled="!hasWorkspace" @click="addMaterial">＋ 引用 <b>{{ materials.length }}</b></button>
              <span v-for="material in materials" :key="material" class="material-tag">{{ material }} <button type="button" @click="removeMaterial(material)">×</button></span>
            </div>
            <button class="generate-button" type="button" :disabled="generating || !goal.trim()" @click="generateCandidates">
              <span v-if="generating" class="spinner" />
              {{ generating ? '正在生成候选…' : '生成原语候选' }} <span>✦</span>
            </button>
          </div>
        </div>
      </section>

      <section v-if="activeProjectTab === 'semantic' && hasWorkspace" id="project-semantic" class="semantic-preview" aria-label="项目语义预览">
        <header class="semantic-preview-head">
          <div><span class="section-eyebrow">PROJECT SEMANTIC MAP</span><h2>本次工程的语义预览</h2><p>只展示当前项目草稿投影出的对象、关系和来源，不会修改企业本体。</p></div>
          <span class="semantic-revision">{{ semanticProjection?.revision || revision }}</span>
        </header>
        <div v-if="semanticProjection?.nodes.length" class="semantic-preview-body">
          <div class="semantic-nodes"><span v-for="node in semanticProjection.nodes" :key="node.id" :class="['semantic-node', node.state]"><b>{{ node.title }}</b><small>{{ node.kind }} · {{ node.state === 'accepted' ? '已接受' : node.state === 'rejected' ? '已跳过' : '待确认' }}</small></span></div>
          <div v-if="semanticProjection.edges.length" class="semantic-edges"><span v-for="edge in semanticProjection.edges" :key="edge.id"><b>{{ edge.from }}</b><i>— {{ edge.label }} →</i><b>{{ edge.to }}</b></span></div>
          <div v-if="semanticProjection.sources.length" class="semantic-sources"><span>证据来源</span><b v-for="source in semanticProjection.sources" :key="source">{{ source }}</b></div>
        </div>
        <div v-else class="semantic-empty">接受或生成候选后，这里会显示项目级对象关系和来源证据。</div>
      </section>

      <section v-if="activeProjectTab === 'evidence' && hasWorkspace" id="project-evidence" class="evidence-context" aria-label="项目材料与证据">
        <div class="evidence-context-copy"><span class="section-eyebrow">PROJECT MATERIALS / EVIDENCE</span><h2>材料与证据</h2><p>项目只引用来源，不复制数据中心内容。AI 候选必须回指这里的材料或数据集。</p><router-link class="text-link" :to="{ name: 'CognitiveResearch', query: { workspace: activeWorkspace.id } }">管理本项目调研 →</router-link></div>
        <div class="evidence-context-body">
          <div v-if="sourceMaterials.length" class="evidence-source-list"><span v-for="material in sourceMaterials" :key="material" class="evidence-source"><b>▤</b>{{ material }}<button type="button" title="移除来源" @click="removeMaterial(material)">×</button></span></div>
          <div v-else-if="!datasetBindings.length" class="evidence-context-empty">还没有引用材料。先从数据中心选择文件、数据集或来源连接。</div>
          <div class="evidence-context-actions"><button class="outline-button" type="button" @click="openDatasetPicker">从数据中心选择数据集</button><router-link class="text-link" :to="{ name: 'CognitiveDataSourceWorkbench' }">管理数据源 →</router-link><span>{{ materials.length }} 个项目来源 · 候选来源由 AI 生成后可逐项核验</span></div>
          <div class="evidence-anchor-form"><input v-model="evidenceSource" placeholder="来源 ID" aria-label="来源 ID"><input v-model="evidenceLocator" placeholder="页码 / 行号 / 段落" aria-label="证据位置"><input v-model="evidenceExcerpt" placeholder="粘贴一段可核验原文" aria-label="证据摘录"><button class="outline-button compact" type="button" :disabled="evidenceSaving || !evidenceSource.trim() || !evidenceExcerpt.trim()" @click="saveEvidenceAnchor">{{ evidenceSaving ? '保存中…' : '保存证据锚点' }}</button></div>
          <div class="evidence-extract-form"><textarea v-model="evidenceContent" placeholder="也可以粘贴一段材料正文，系统会按非空行生成 line: 行号证据锚点" aria-label="材料正文"></textarea><div class="evidence-extract-actions"><button class="outline-button compact" type="button" :disabled="evidenceExtracting || !evidenceSource.trim() || !evidenceContent.trim()" @click="extractEvidenceAnchors">{{ evidenceExtracting ? '定位中…' : '自动定位正文' }}</button><label class="outline-button compact file-button" :class="{ disabled: evidenceParsing }">{{ evidenceParsing ? '解析中…' : '解析 PDF / PPTX / XLSX' }}<input type="file" accept=".pdf,.pptx,.xlsx,application/pdf,application/vnd.openxmlformats-officedocument.presentationml.presentation,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" :disabled="evidenceParsing" @change="parseEvidenceFile"></label></div></div>
          <div v-if="sourceEvidence.length" class="evidence-anchor-list"><label v-for="item in sourceEvidence" :key="item.id" class="evidence-anchor"><input v-model="selectedEvidenceIds" type="checkbox" :value="item.id" :aria-label="`选择证据 ${item.source_ref} ${item.locator || ''}`"><span><b>{{ item.source_ref }}</b><small>{{ item.locator || '未定位' }} · {{ item.excerpt }}</small></span></label></div>
          <small v-if="sourceEvidence.length" class="evidence-selection-hint">{{ selectedEvidenceCount ? `本次构建只使用 ${selectedEvidenceCount} 个已勾选证据锚点` : '未勾选时使用已选材料下的全部证据锚点' }}</small>
          <div v-if="datasetBindings.length" class="dataset-binding-list" aria-label="已绑定数据集版本"><span v-for="binding in datasetBindings" :key="binding.id" class="dataset-binding"><b>▤</b><span><strong>{{ binding.name }}</strong><small>{{ binding.id }}@{{ binding.revision || '未版本化' }}</small></span><button type="button" title="移除数据集" @click="removeDataset(binding.id)">×</button></span></div>
        </div>
      </section>

      <div v-if="activeProjectTab === 'build' || activeProjectTab === 'validation' || activeProjectTab === 'version'" :class="['build-layout', { 'single-panel-layout': activeProjectTab !== 'build', 'validation-layout': activeProjectTab === 'validation', 'version-layout': activeProjectTab === 'version' }]">
        <main v-if="activeProjectTab === 'build'" id="project-candidates" class="candidate-panel">
          <header class="panel-heading">
            <div>
              <span class="section-eyebrow">02 / AI 候选变更</span>
              <h2>这次要改变什么</h2>
            </div>
            <div class="heading-actions">
              <span class="count-pill">{{ pendingCount }} 待确认</span>
              <select v-model="candidateKindFilter" class="candidate-filter" aria-label="按定义类型筛选">
                <option value="all">全部类型</option>
                <option v-for="kind in candidateKindOptions" :key="kind" :value="kind">{{ kind }}（{{ candidateKindCount(kind) }}）</option>
              </select>
              <button v-if="filteredPendingCount" class="outline-button compact" type="button" @click="acceptVisibleCandidates">接受当前筛选</button>
              <button class="outline-button" type="button" @click="addManualPrimitive">＋ 人工新增</button>
            </div>
          </header>

          <div v-if="!candidates.length" class="empty-candidates">
            <div class="empty-mark">✦</div>
            <strong>从一个业务目标开始</strong>
            <p>AI 会把业务语言翻译成可审查的 Object、Relation、Policy、Action 和 Journey 变更。</p>
          </div>
          <div v-else class="candidate-list">
            <article v-for="candidate in visibleCandidates" :key="candidate.id" :class="['candidate-row', candidate.state]">
              <div class="candidate-mark" :class="candidate.kind.toLowerCase()">{{ kindMark(candidate.kind) }}</div>
              <div class="candidate-main">
                <div class="candidate-title"><strong>{{ candidate.title }}</strong><span class="kind-label">{{ candidate.kind }}</span><span v-if="candidate.origin === 'human'" class="human-label">人工</span></div>
                <p>{{ candidate.reason }}</p>
                <div class="candidate-meta"><span>依据 {{ candidate.source }}</span><span v-if="candidate.evidenceRefs?.length">证据锚点 {{ candidate.evidenceRefs.length }}</span><span>置信度 {{ candidate.confidence }}%</span><span v-if="candidate.impact">影响 {{ candidate.impact }}</span></div>
              </div>
              <div class="candidate-action">
                <span v-if="candidate.state === 'accepted'" class="state-label accepted">已接受</span>
                <span v-else-if="candidate.state === 'rejected'" class="state-label rejected">已跳过</span>
                <template v-else>
                  <button class="icon-action" type="button" title="编辑" @click="editCandidate(candidate)">✎</button>
                  <button class="reject-action" type="button" title="跳过" @click="rejectCandidate(candidate.id)">×</button>
                  <button class="accept-action" type="button" title="接受" @click="acceptCandidate(candidate.id)">✓</button>
                </template>
              </div>
            </article>
          </div>
          <div v-if="candidates.length && !visibleCandidates.length" class="empty-candidates filtered-empty">当前筛选没有候选。</div>

          <footer v-if="candidates.length" class="candidate-footer">
            <span><i class="source-dot" />所有 AI 候选都保留来源；接受后进入草稿工作区。<small v-if="builderInvocationId" class="invocation-id">构建审计 {{ builderInvocationId }}</small></span>
            <button class="text-button" type="button" @click="openDefinitions">打开定义编辑器 →</button>
          </footer>
        </main>

        <aside v-if="activeProjectTab === 'validation' || activeProjectTab === 'version'" class="control-column">
          <section v-if="activeProjectTab === 'validation'" id="project-validation" class="control-card verification-card">
            <div class="control-card-head"><span class="section-eyebrow">03 / 质量闸</span><span :class="['health-dot', validationState]" /></div>
            <h3>{{ validationState === 'passed' ? '草稿可以发布' : '还有内容需要确认' }}</h3>
            <p>{{ validationMessage }}</p>
            <div class="check-list">
              <div v-for="check in checks" :key="check.label" :class="['check-row', check.state]"><span>{{ check.state === 'passed' ? '✓' : check.state === 'warning' ? '!' : '·' }}</span><b>{{ check.label }}</b><small>{{ check.detail }}</small></div>
            </div>
            <button class="full-button" type="button" :disabled="validating || !candidates.length" @click="validateWorkspace">{{ validating ? '检查中…' : '运行结构与引用检查' }}</button>
          </section>

          <section v-if="activeProjectTab === 'validation'" class="control-card review-card">
            <div class="control-card-head"><span class="section-eyebrow">04 / 变更评审</span><span :class="['review-badge', reviewStatusClass]">{{ reviewStatusLabel }}</span></div>
            <h3>{{ reviewHeadline }}</h3>
            <p>{{ reviewMessage }}</p>
            <textarea v-model="reviewNote" class="review-note" placeholder="补充评审意见（可选）" />
            <div class="review-actions">
              <button v-if="review?.status === 'pending'" class="outline-button" type="button" :disabled="reviewBusy" @click="actReview('reject')">驳回</button>
              <button v-if="review?.status === 'pending'" class="full-button small" type="button" :disabled="reviewBusy || review.stale" @click="actReview('approve')">{{ reviewBusy ? '处理中…' : '通过评审' }}</button>
              <button v-else class="full-button small" type="button" :disabled="reviewBusy || !canSubmitReview" @click="actReview('submit')">{{ reviewBusy ? '提交中…' : review?.stale ? '重新提交当前草稿' : '提交人工评审' }}</button>
            </div>
          </section>

          <section class="control-card release-card">
            <div class="control-card-head"><span class="section-eyebrow">05 / 运行版本</span><span class="release-live"><i /> {{ releaseEnvironment }}</span></div>
            <div class="release-target"><label>发布环境<select v-model="releaseEnvironment" aria-label="发布环境"><option value="staging">staging · 试运行</option><option value="qa">qa · 验证</option><option value="production">production · 生产</option></select></label></div>
            <div class="release-target"><label>责任人<input v-model="releaseOwner" placeholder="生产发布必填" aria-label="发布责任人" @change="persistDraft" /></label></div>
            <div class="release-target"><label>验收标准<textarea v-model="acceptanceCriteriaText" placeholder="每行一条；生产发布必填" aria-label="发布验收标准" @change="persistDraft" /></label></div>
            <small v-if="releaseEnvironment === 'production' && !productionMetadataValid" class="release-gate-note">生产发布前请补齐责任人和至少一条验收标准。</small>
            <div class="release-version"><strong>v{{ runtimeVersion }}</strong><span>· {{ publishedReleaseId ? '已登记' : '待发布' }}</span></div>
            <div class="release-detail"><span>上次发布</span><b>{{ lastPublishedAtLabel }}</b></div>
            <div class="release-detail"><span>运行包</span><code>{{ runtimeName }}</code></div>
            <div v-if="publishedReleaseId" class="release-detail"><span>工作区 Release</span><code>{{ publishedReleaseId }}</code></div>
            <div v-if="publishedReleaseId" class="release-detail"><span>仓库提交</span><code>{{ publishedRepositoryCommit || '未配置 Gitea' }}</code></div>
            <div class="release-actions"><button class="outline-button" type="button" @click="openDelivery">查看交付</button><button class="full-button small" type="button" :disabled="!canPublish" @click="publishWorkspace">发布 {{ releaseEnvironment }}</button></div>
          </section>

          <section v-if="activeProjectTab === 'version'" class="control-card summary-card">
            <div class="control-card-head"><span class="section-eyebrow">工程快照</span><span class="revision">{{ revision }}</span></div>
            <div class="snapshot-grid"><div><strong>{{ snapshot.object }}</strong><small>对象</small></div><div><strong>{{ snapshot.relation }}</strong><small>关系</small></div><div><strong>{{ snapshot.logic }}</strong><small>逻辑</small></div><div><strong>{{ snapshot.journey }}</strong><small>Journey</small></div></div>
            <div class="solution-asset-strip"><span><b>{{ candidateKindCount('Metric') }}</b>指标</span><span><b>{{ candidateKindCount('AnalysisDefinition') }}</b>分析定义</span><span><b>{{ candidateKindCount('Policy') }}</b>规则</span></div>
            <button class="text-button" type="button" @click="openDefinitions">进入原语目录 →</button>
          </section>
        </aside>
      </div>

      <section v-if="activeProjectTab === 'version'" class="version-view" aria-label="版本与语义变更">
        <header class="project-view-heading compact"><div><span class="section-eyebrow">VERSION / TRACE</span><h2>版本与变更</h2><p>每次提交、评审和发布都绑定当前项目的语义快照。</p></div><button class="quiet-button" type="button" @click="toggleHistory">↺ 打开历史抽屉</button></header>
        <div class="version-columns"><section class="version-log"><h3>语义 Diff</h3><div v-if="diffLoading" class="diff-loading">正在读取语义 Diff…</div><template v-else-if="workspaceDiff"><div class="diff-summary"><span class="added">＋ {{ workspaceDiff.added }} 新增</span><span class="changed">~ {{ workspaceDiff.changed }} 修改</span><span class="removed">− {{ workspaceDiff.removed }} 移除</span><small>基线：{{ workspaceDiff.base_release_id || '尚无发布版本' }}</small></div><div v-if="workspaceDiff.items.length" class="diff-list"><div v-for="item in workspaceDiff.items.slice(0, 12)" :key="`inline-${item.status}-${item.id}`" class="diff-item"><b :class="item.status">{{ item.status === 'added' ? '+' : item.status === 'removed' ? '−' : '~' }}</b><div><strong>{{ item.title || item.id }}</strong><small>{{ item.kind }} · {{ item.detail }}<template v-if="item.source"> · {{ item.source }}</template></small></div></div></div><div v-else class="diff-empty">当前草稿与最近发布版本没有语义差异。</div></template><div v-else class="diff-empty">选择版本页签后读取当前项目 Diff。</div></section><section class="version-log"><h3>操作记录</h3><template v-if="history.length"><div class="history-item" v-for="item in history" :key="`inline-${item.id}`"><span class="history-time">{{ item.time }}</span><div><strong>{{ item.actor }}</strong><p>{{ item.text }}</p></div><span class="history-type">{{ item.type }}</span></div></template><div v-else class="diff-empty">当前项目还没有评审操作记录。</div></section></div>
      </section>
    </template>

    <template v-else>
      <section class="delivery-hero">
        <div><span class="section-eyebrow">DELIVERY / HARNESS INTEGRATION</span><h1>把已验证的语义资产交给外部 Harness</h1><p>CognitiveFactory 不承载生产运行。它输出版本化的本体、Journey、规则、证据契约和连接配置，由 Codex、Claude、DeepSeek、Gemini 或企业 Agent 平台执行。</p></div>
        <div class="delivery-status"><i />{{ publishedReleaseId ? `v${runtimeVersion} 已准备交付` : '尚未生成可交付版本' }}<small>{{ releaseEnvironment }} · {{ publishedReleaseId || '等待发布' }}</small></div>
      </section>
      <div class="delivery-grid">
        <section class="delivery-section"><header><div><span class="section-eyebrow">TARGET HARNESS</span><h2>目标 Harness</h2></div><span>同一份语义资产，多种执行环境</span></header><p class="harness-honest-note">HarnessAdapter 协议与能力探测尚未实现，以下为支持的交付目标；实际连接状态以系统设置中的配置为准。</p><div class="harness-list"><div class="harness-row"><b>⌘</b><span><strong>Codex / Authoring Harness</strong><small>代码、连接器和多模态工程</small></span><em class="not-connected">未接入</em></div><div class="harness-row"><b>◈</b><span><strong>Claude / Agent Runtime</strong><small>长任务推理和工具调用</small></span><em class="not-connected">未接入</em></div><div class="harness-row"><b>◇</b><span><strong>DeepSeek / 私有部署</strong><small>中文抽取、规则生成和本地模型</small></span><em class="not-connected">未接入</em></div><div class="harness-row"><b>✦</b><span><strong>企业自有 Agent 平台</strong><small>通过 MCP、API 或仓库导入</small></span><em class="not-connected">未接入</em></div></div></section>
        <section class="delivery-section"><header><div><span class="section-eyebrow">DELIVERY PACKAGE</span><h2>本次交付内容</h2></div><span>Release {{ publishedReleaseId || '未发布' }}</span></header><div class="delivery-assets"><div><strong>{{ snapshot.object }}</strong><span>对象与属性</span></div><div><strong>{{ snapshot.relation }}</strong><span>关系与事件</span></div><div><strong>{{ snapshot.logic }}</strong><span>Logic / Policy</span></div><div><strong>{{ snapshot.journey }}</strong><span>Journey</span></div></div><div class="delivery-actions"><button class="outline-button" type="button" @click="commitWorkspaceDraft">提交仓库检查点</button><button class="publish-button" type="button" :disabled="!canPublish" @click="publishWorkspace">发布交付包 <span>→</span></button></div><small class="delivery-note">交付包包含 manifest、语义定义、证据引用、评测结果和 Harness 连接说明，不包含生产执行状态。</small></section>
      </div>
    </template>

    <div v-if="showHistory" class="history-drawer"><div class="drawer-head"><div><span class="section-eyebrow">语义变更</span><h2>草稿与最近发布的差异</h2></div><button type="button" @click="showHistory = false">×</button></div><div v-if="diffLoading" class="diff-loading">正在读取语义 Diff…</div><template v-else-if="workspaceDiff"><div class="diff-summary"><span class="added">＋ {{ workspaceDiff.added }} 新增</span><span class="changed">~ {{ workspaceDiff.changed }} 修改</span><span class="removed">− {{ workspaceDiff.removed }} 移除</span><small>基线：{{ workspaceDiff.base_release_id || '尚无发布版本' }}</small></div><div v-if="workspaceDiff.items.length" class="diff-list"><div v-for="item in workspaceDiff.items" :key="`${item.status}-${item.id}`" class="diff-item"><b :class="item.status">{{ item.status === 'added' ? '+' : item.status === 'removed' ? '−' : '~' }}</b><div><strong>{{ item.title || item.id }}</strong><small>{{ item.kind }} · {{ item.detail }}<template v-if="item.source"> · {{ item.source }}</template></small></div></div></div><div v-else class="diff-empty">当前草稿与最近发布版本没有语义差异。</div></template><div v-else class="diff-empty">尚未读取 Diff。</div><div class="history-divider"><span>操作记录</span></div><template v-if="history.length"><div class="history-item" v-for="item in history" :key="item.id"><span class="history-time">{{ item.time }}</span><div><strong>{{ item.actor }}</strong><p>{{ item.text }}</p></div><span class="history-type">{{ item.type }}</span></div></template><div v-else class="diff-empty">当前项目还没有评审操作记录。</div></div>
    <div v-if="editorCandidate" class="modal-backdrop" @click.self="editorCandidate = null"><section class="edit-modal"><header><div><span class="section-eyebrow">人工校正</span><h2>{{ editorCandidate.title }}</h2></div><button type="button" @click="editorCandidate = null">×</button></header><label>变更说明<textarea v-model="editorNote" /></label><div class="modal-footer"><span>确认后仍会经过质量闸</span><button class="full-button" type="button" @click="saveEdit">保存校正</button></div></section></div>
    <div v-if="newWorkspaceOpen" class="modal-backdrop" @click.self="newWorkspaceOpen = false"><section class="edit-modal workspace-modal"><header><div><span class="section-eyebrow">新建工程工作区</span><h2>从一个业务目标开始</h2></div><button type="button" @click="newWorkspaceOpen = false">×</button></header><label>工作区名称<input v-model="newWorkspaceName" placeholder="例如：福田拟办" @keydown.enter="submitNewWorkspace" /></label><label>工作区说明<textarea v-model="newWorkspaceDescription" placeholder="描述这个方案要解决的业务问题" /></label><div class="modal-footer"><span>创建后进入空白草稿</span><button class="full-button" type="button" :disabled="creatingWorkspace || !newWorkspaceName.trim()" @click="submitNewWorkspace">{{ creatingWorkspace ? '创建中…' : '创建工作区' }}</button></div></section></div>
    <div v-if="datasetPickerOpen" class="modal-backdrop" @click.self="datasetPickerOpen = false"><section class="edit-modal dataset-picker-modal"><header><div><span class="section-eyebrow">DATA CENTER / DATASET</span><h2>选择数据集版本</h2><p>项目只引用数据中心的不可变批次，不复制数据内容。</p></div><button type="button" @click="datasetPickerOpen = false">×</button></header><div v-if="datasetPickerLoading" class="picker-empty">正在读取数据中心目录…</div><div v-else-if="datasetPickerError" class="picker-empty error">{{ datasetPickerError }}</div><div v-else-if="!availableDatasets.length" class="picker-empty"><strong>暂无可用数据集</strong><span>先在数据中心完成上传、解析和版本登记。</span><router-link class="text-link" :to="{ name: 'CognitiveDataSourceWorkbench' }">打开数据中心 →</router-link></div><div v-else class="dataset-picker-list"><button v-for="dataset in availableDatasets" :key="dataset.id" type="button" class="dataset-picker-row" :disabled="datasetBindings.some(binding => binding.id === dataset.id)" @click="attachDataset(dataset)"><span class="dataset-picker-mark">▤</span><span class="dataset-picker-copy"><strong>{{ dataset.name }}</strong><small>{{ dataset.id }} · {{ dataset.row_count }} 行 · {{ dataset.evaluation_case_count || 0 }} 个评测样例</small></span><span class="dataset-picker-version">{{ dataset.revision || '未版本化' }}<i>{{ datasetBindings.some(binding => binding.id === dataset.id) ? '已绑定' : '选择' }}</i></span></button></div><div class="modal-footer"><span>数据集版本会随项目草稿保存</span><button class="outline-button" type="button" @click="datasetPickerOpen = false">完成</button></div></section></div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createAiForgeSession, generateAiForgeCards, postAiForgeMessage } from '../api/aiWorkbench.api'
import { actFactoryWorkspaceReview, addFactoryWorkspaceEvidence, addFactoryWorkspaceSource, commitFactoryWorkspaceDraft, createFactoryWorkspace, extractFactoryWorkspaceEvidence, generateFactoryWorkspaceCandidates, getFactoryWorkspaceCognition, getFactoryWorkspaceDiff, getFactoryWorkspaceDraft, getFactoryWorkspaceJourney, getFactoryWorkspaceReview, getFactoryWorkspaceSemantic, importFactoryWorkspacePack, listFactoryDatasets, listFactoryWorkspaceBuildTasks, listFactoryWorkspaceEvidence, listFactoryWorkspaceSources, listFactoryWorkspaces, parseFactoryWorkspaceEvidence, publishFactoryWorkspace, removeFactoryWorkspaceSource, saveFactoryWorkspaceDraft, validateFactoryWorkspace, type FactoryBuildTask, type FactoryDatasetCatalogItem, type FactoryDiffResponse, type FactoryReviewState, type FactorySemanticBuilderEvidence, type FactorySemanticProjection, type FactorySourceEvidence, type FactoryWorkspaceJourney, type FactoryWorkspaceRecord } from '../api/factoryWorkspace.api'
import { getActivePack, verifyActivePack } from '../api/modelPack.api'
import { BackendStateEnum } from '../types'
import FactoryCopilotDrawer from '../components/FactoryCopilotDrawer.vue'

type Mode = 'build' | 'delivery'
type ProjectTabKey = 'overview' | 'build' | 'evidence' | 'semantic' | 'validation' | 'version'
type CandidateState = 'pending' | 'accepted' | 'rejected'
interface Candidate { id: string; title: string; kind: string; reason: string; source: string; confidence: number; impact: string; state: CandidateState; origin: 'ai' | 'human'; evidenceRefs?: string[]; backendCardId?: string; payload?: Record<string, unknown> }
interface DatasetBinding { id: string; name: string; revision?: string; digest?: string }

const router = useRouter()
const route = useRoute()
const mode = computed<Mode>({
  get: () => route.name === 'CognitiveDeliveryManagement' || route.query.mode === 'delivery' ? 'delivery' : 'build',
  set: (value) => {
    void router.push({ name: value === 'delivery' ? 'CognitiveDeliveryManagement' : 'CognitiveFactoryWorkbench', query: activeWorkspace.value.id ? { workspace: activeWorkspace.value.id } : {} })
  }
})
const projectTabs: Array<{ key: ProjectTabKey; label: string }> = [
  { key: 'overview', label: '概览' },
  { key: 'build', label: '构建' },
  { key: 'evidence', label: '材料与证据' },
  { key: 'semantic', label: '语义预览' },
  { key: 'validation', label: '验证' },
  { key: 'version', label: '版本' }
]
const activeProjectTab = ref<ProjectTabKey>('overview')
const goal = ref('')
const generating = ref(false)
const builderInvocationId = ref('')
const validating = ref(false)
const validationState = ref<'idle' | 'passed' | 'warning'>('idle')
const review = ref<FactoryReviewState | null>(null)
const reviewNote = ref('')
const reviewBusy = ref(false)
const activeStep = ref('goal')
const showHistory = ref(false)
const diffLoading = ref(false)
const workspaceDiff = ref<FactoryDiffResponse | null>(null)
const materials = ref<string[]>([])
const materialDraft = ref('')
const sourceEvidence = ref<FactorySourceEvidence[]>([])
// Empty means “use all evidence from the selected materials”. Once the user
// checks one or more anchors, the next build sends only those immutable IDs.
const selectedEvidenceIds = ref<string[]>([])
const evidenceSource = ref('')
const evidenceLocator = ref('')
const evidenceExcerpt = ref('')
const evidenceSaving = ref(false)
const evidenceContent = ref('')
const evidenceExtracting = ref(false)
const evidenceParsing = ref(false)
const datasetBindings = ref<DatasetBinding[]>([])
const datasetPickerOpen = ref(false)
const datasetPickerLoading = ref(false)
const datasetPickerError = ref('')
const availableDatasets = ref<FactoryDatasetCatalogItem[]>([])
const editorCandidate = ref<Candidate | null>(null)
const editorNote = ref('')
const revision = ref('draft·7f3a')
const forgeSessionId = ref('')
const copilotOpen = ref(false)
const feedback = ref('')
let feedbackTimer: number | undefined
const runtimeName = ref('pca-context-engine')
const runtimeVersion = ref('0.4.4')
const publishedReleaseId = ref('')
const publishedAt = ref('')
const publishedRepositoryCommit = ref('')
const releaseEnvironment = ref('staging')
const releaseOwner = ref('')
const acceptanceCriteriaText = ref('')
const workspaceMenuOpen = ref(false)
const newWorkspaceOpen = ref(false)
const newWorkspaceName = ref('')
const newWorkspaceDescription = ref('')
const creatingWorkspace = ref(false)
const importingPack = ref(false)
const workspaces = ref<FactoryWorkspaceRecord[]>([])
const activeWorkspace = ref<FactoryWorkspaceRecord>({ id: '', name: '未选择项目', description: '请先创建或选择项目空间' })
watch(() => route.query.workspace, async (id) => {
  const workspace = workspaces.value.find(item => item.id === id)
  if (workspace && workspace.id !== activeWorkspace.value.id) {
    activeWorkspace.value = workspace
    await loadWorkspaceDraft(workspace.id)
  }
})
const journey = ref<FactoryWorkspaceJourney | null>(null)
const buildTasks = ref<FactoryBuildTask[]>([])
const semanticProjection = ref<FactorySemanticProjection | null>(null)

const candidates = ref<Candidate[]>([])
const candidateKindFilter = ref('all')
const checks = ref([
  { label: '原语结构', detail: '等待草稿', state: 'pending' },
  { label: '引用完整', detail: 'AI 变更需要来源', state: 'pending' },
  { label: '关系端点', detail: '检查对象是否存在', state: 'pending' },
  { label: '运行契约', detail: '发布前自动检查', state: 'pending' }
])
const snapshot = ref({ object: 0, relation: 0, logic: 0, journey: 0 })
const history = ref<Array<{ id: string; time: string; actor: string; text: string; type: string }>>([])

const hasWorkspace = computed(() => Boolean(activeWorkspace.value.id))
const sourceMaterials = computed(() => materials.value.filter(item => !item.startsWith('dataset:')))
const selectedEvidenceCount = computed(() => selectedEvidenceIds.value.length)
const pendingCount = computed(() => candidates.value.filter(item => item.state === 'pending').length)
const candidateKindOptions = computed(() => Array.from(new Set(candidates.value.map(item => item.kind))).sort())
const visibleCandidates = computed(() => candidateKindFilter.value === 'all' ? candidates.value : candidates.value.filter(item => item.kind === candidateKindFilter.value))
const filteredPendingCount = computed(() => visibleCandidates.value.filter(item => item.state === 'pending').length)
const acceptedCount = computed(() => candidates.value.filter(item => item.state === 'accepted').length)
const reviewStatusClass = computed(() => review.value?.stale ? 'stale' : review.value?.status || 'draft')
const reviewStatusLabel = computed(() => {
  if (!review.value) return '未读取'
  if (review.value.stale) return '需重审'
  return ({ draft: '未提交', pending: '评审中', approved: '已通过', rejected: '已驳回' } as Record<string, string>)[review.value.status] || review.value.status
})
const reviewHeadline = computed(() => {
  if (!hasWorkspace.value) return '先选择项目空间'
  if (!review.value) return '等待评审服务'
  if (review.value.stale) return '当前草稿已经变化'
  if (review.value.status === 'approved') return '变更已通过评审'
  if (review.value.status === 'pending') return '等待人工确认'
  if (review.value.status === 'rejected') return '需要重新提交评审'
  return '发布前需要一次评审'
})
const reviewMessage = computed(() => {
  if (!hasWorkspace.value) return '项目空间会保存评审记录和对应草稿版本。'
  if (!review.value) return '无法读取服务端评审状态，暂不允许发布。'
  if (review.value.stale) return '评审记录对应旧版本；保存当前草稿后重新提交，旧批准不会沿用。'
  if (review.value.status === 'approved') return '当前草稿已获得人工确认，可以进入不可变 Release。'
  if (review.value.status === 'pending') return '评审人需要查看候选、证据和验证结果后决定。'
  return '评审状态由服务端保存，浏览器刷新或更换设备不会绕过这个闸门。'
})
const canSubmitReview = computed(() => hasWorkspace.value && candidates.value.length > 0 && pendingCount.value === 0 && acceptedCount.value > 0 && validationState.value === 'passed' && !!review.value && review.value.status !== 'pending' && !(review.value.status === 'approved' && !review.value.stale))
const productionMetadataValid = computed(() => releaseEnvironment.value !== 'production' || (releaseOwner.value.trim().length > 0 && acceptanceCriteriaText.value.split('\n').map(item => item.trim()).filter(Boolean).length > 0))
const canPublish = computed(() => acceptedCount.value > 0 && pendingCount.value === 0 && validationState.value === 'passed' && review.value?.status === 'approved' && !review.value.stale && productionMetadataValid.value)
const lastPublishedAtLabel = computed(() => publishedAt.value ? new Date(publishedAt.value).toLocaleString('zh-CN', { dateStyle: 'short', timeStyle: 'short' }) : '尚未发布')
const validationMessage = computed(() => validationState.value === 'passed' ? '所有引用和运行契约均已通过，可以生成新的 staging 版本。' : candidates.value.length ? '接受或跳过全部候选后运行检查，系统会把问题定位到具体变更。' : '先生成一组候选变更，再运行结构与引用检查。')
const journeyStageLabel = computed(() => journey.value?.stage_label || '立项')

function kindMark(kind: string) { return ({ Object: 'O', Property: 'P', Relation: 'R', Event: 'E', Function: 'ƒ', Logic: 'L', Policy: 'P', Action: 'A', Evidence: '◇', Journey: 'J', Metric: 'M', AnalysisDefinition: 'Σ' } as Record<string, string>)[kind] || '·' }
function candidateKindCount(kind: string) { return candidates.value.filter(item => item.kind === kind).length }
async function generateCandidates() {
  if (!hasWorkspace.value || !goal.value.trim() || generating.value) return
  generating.value = true
  const evidence = selectedEvidenceIds.value.length
    ? sourceEvidence.value.filter(item => selectedEvidenceIds.value.includes(item.id)).map<FactorySemanticBuilderEvidence>(item => ({ id: item.id, source_ref: item.source_ref, locator: item.locator, excerpt: item.excerpt, digest: item.digest }))
    : undefined
  const dataset = datasetBindings.value[0]
  const factoryResult = await generateFactoryWorkspaceCandidates(activeWorkspace.value.id, {
    goal: goal.value,
    materials: materials.value,
    evidence,
    dataset_id: dataset?.id,
    dataset_revision: dataset?.revision,
    dataset_digest: dataset?.digest
  })
  if (factoryResult.state === BackendStateEnum.Ready && factoryResult.data) {
    builderInvocationId.value = factoryResult.data.invocation_id || ''
    const directCandidates = factoryResult.data.candidates.map(candidate => ({
      id: candidate.id,
      title: candidate.title,
      kind: ({ object: 'Object', property: 'Property', relation: 'Relation', event: 'Event', function: 'Function', logic: 'Logic', policy: 'Policy', action: 'Action', evidence: 'Evidence', journey: 'Journey', metric: 'Metric', analysis_definition: 'AnalysisDefinition' } as Record<string, string>)[candidate.kind.toLowerCase()] || candidate.kind,
      reason: candidate.reason || '由 CognitiveFactory 语义构建器根据当前目标提出。',
      source: candidate.source,
      confidence: candidate.confidence,
      impact: candidate.impact || candidate.kind,
      evidenceRefs: candidate.evidence_refs || [],
      state: 'pending' as CandidateState,
      origin: 'ai' as const,
      payload: candidate.payload || {}
    }))
    if (directCandidates.length) {
      candidates.value = directCandidates
      candidateKindFilter.value = 'all'
      revision.value = 'draft·' + Math.random().toString(16).slice(2, 6)
      activeStep.value = 'candidates'
      validationState.value = 'idle'
      checks.value = checks.value.map(check => ({ ...check, state: 'pending', detail: check.label === '引用完整' ? 'AI 变更需要来源' : check.detail }))
      void persistDraft()
      generating.value = false
      if (factoryResult.data.warnings?.length) flash(`已生成 ${directCandidates.length} 项候选；${factoryResult.data.warnings.length} 项被安全过滤`)
      return
    }
    // Semantic Builder 已经给出确定响应但没有合格候选时，保持项目构建为空。
    // 不能再回退到旧 Capability 工作流，否则会把已淘汰的一级抽象重新带回主路径。
    candidates.value = []
    revision.value = 'draft·' + Math.random().toString(16).slice(2, 6)
    activeStep.value = 'candidates'
    validationState.value = 'idle'
    checks.value = checks.value.map(check => ({ ...check, state: 'pending', detail: check.label === '引用完整' ? '候选来源必须回指当前项目材料' : check.detail }))
    void persistDraft()
    generating.value = false
    flash(factoryResult.data.warnings?.length
      ? `未生成可接受候选：${factoryResult.data.warnings[0]}`
      : '当前目标没有生成可接受的语义候选，请补充材料或调整目标')
    return
  }
  let generatedFromBackend = false
  let backendAnswered = false
  try {
    const session = await createAiForgeSession({ scenario: 'ontology_modeling', title: goal.value.slice(0, 80), model_pack_id: 'futian-pca' })
    if (session.state === BackendStateEnum.Ready && session.data?.session_id) {
      backendAnswered = true
      forgeSessionId.value = session.data.session_id
      const response = await postAiForgeMessage(forgeSessionId.value, { content: goal.value, attachments: materials.value })
      if (response.state === BackendStateEnum.Ready) backendAnswered = true
      let cards = response.state === BackendStateEnum.Ready ? (response.data?.cards || []) : []
      if (!cards.length) {
        const generated = await generateAiForgeCards(forgeSessionId.value, {
          description: goal.value,
          context: { source: materials.value[0] || '业务目标' }
        })
        if (generated.state === BackendStateEnum.Ready) backendAnswered = true
        cards = generated.state === BackendStateEnum.Ready ? (generated.data?.cards || []) : []
      }
      if (cards.length) {
        const backendCandidates = cards.map((card, index) => {
          const payload = card.payload || {}
          const rawKind = String(payload.primitive_kind || payload.kind || card.type || 'Object')
          const kindAliases: Record<string, string> = { object: 'Object', property: 'Property', relation: 'Relation', event: 'Event', function: 'Function', logic: 'Logic', policy: 'Policy', action: 'Action', evidence: 'Evidence', journey: 'Journey', metric: 'Metric', analysis_definition: 'AnalysisDefinition', analysisdefinition: 'AnalysisDefinition' }
          const kind = kindAliases[rawKind.trim().toLowerCase()] || 'Object'
          return {
            id: card.id || `backend-${index}`,
            title: card.title || 'AI 原语候选',
            kind,
            reason: card.summary || String(payload.reason || '由 AI Workbench 根据当前目标提出。'),
            source: String(payload.source_ref || payload.source || materials.value[0] || '业务目标'),
            confidence: Math.round(Number(payload.confidence || 0.8) * 100),
            impact: String(payload.impact || kind),
            state: 'pending' as CandidateState,
            origin: 'ai' as const,
            backendCardId: card.id,
            payload
          }
        })
        candidates.value = backendCandidates
        candidateKindFilter.value = 'all'
        void persistDraft()
        generatedFromBackend = true
      }
    }
  } catch {
    // The local candidate path keeps the workbench usable when the optional
    // backend route is unavailable during local development.
  }
  if (generatedFromBackend) {
    revision.value = 'draft·' + Math.random().toString(16).slice(2, 6)
    activeStep.value = 'candidates'
    generating.value = false
    validationState.value = 'idle'
    checks.value = checks.value.map(check => ({ ...check, state: 'pending', detail: check.label === '引用完整' ? 'AI 变更需要来源' : check.detail }))
    void persistDraft()
    return
  }
  candidates.value = []
  candidateKindFilter.value = 'all'
  revision.value = 'draft·' + Math.random().toString(16).slice(2, 6)
  activeStep.value = 'candidates'
  generating.value = false
  validationState.value = 'idle'
  checks.value = checks.value.map(check => ({ ...check, state: 'pending', detail: check.label === '引用完整' ? '等待真实候选来源' : check.detail }))
  void persistDraft()
  flash(backendAnswered
    ? '当前材料未匹配到已发布能力，请补充上下文或先定义能力'
    : 'AI 建模服务暂不可用，未生成演示候选；请检查后端连接')
}
function acceptCandidate(id: string) { const row = candidates.value.find(item => item.id === id); if (row) { row.state = 'accepted'; validationState.value = 'idle'; void persistDraft() } }
function rejectCandidate(id: string) { const row = candidates.value.find(item => item.id === id); if (row) { row.state = 'rejected'; validationState.value = 'idle'; void persistDraft() } }
function acceptVisibleCandidates() {
  const count = filteredPendingCount.value
  for (const row of visibleCandidates.value) if (row.state === 'pending') row.state = 'accepted'
  validationState.value = 'idle'
  void persistDraft()
  flash(`已接受 ${count} 项候选`)
}
function addManualPrimitive() {
  candidates.value.unshift({ id: `manual-${Date.now()}`, title: '人工新增业务属性', kind: 'Object', reason: '由工程师直接补充定义，发布前与 AI 候选一起验证。', source: '人工校正', confidence: 100, impact: 'Object', state: 'pending', origin: 'human', payload: {} })
  activeStep.value = 'review'
  void persistDraft()
}
function editCandidate(candidate: Candidate) { editorCandidate.value = candidate; editorNote.value = candidate.reason }
function saveEdit() { if (editorCandidate.value) { editorCandidate.value.reason = editorNote.value.trim() || editorCandidate.value.reason; editorCandidate.value.state = 'accepted'; editorCandidate.value = null; validationState.value = 'idle'; void persistDraft() } }
async function validateWorkspace() {
  if (!hasWorkspace.value || !candidates.value.length || validating.value) return
  validating.value = true
  await persistDraft()

  // The browser check is a fallback for an offline builder. When the API is
  // available, persist the authoritative server-side validation record so a
  // later release, review, or audit can use the exact same draft revision.
  const dataset = datasetBindings.value[0]
  const serverResult = await validateFactoryWorkspace(activeWorkspace.value.id, 'eval', {
    revision: revision.value,
    datasetId: dataset?.id,
    datasetRevision: dataset?.revision,
    datasetDigest: dataset?.digest
  })
  if (serverResult.state === BackendStateEnum.Ready && serverResult.data) {
    const serverChecks = new Map(serverResult.data.checks.map(check => [check.key, check]))
    const labels: Array<[string, string]> = [['draft', '草稿可读取'], ['structure', '原语结构'], ['sources', '引用完整'], ['relations', '关系端点'], ['runtime', '运行契约'], ['dataset', '规则或数据集评测']]
    checks.value = labels.map(([key, label]) => {
      const check = serverChecks.get(key)
      return { label, state: check?.state || 'warning', detail: check?.detail || '服务端未返回检查结果' }
    })
    const blocking = labels.some(([key]) => serverChecks.get(key)?.state !== 'passed')
    validationState.value = blocking ? 'warning' : 'passed'
    activeStep.value = 'verify'
    validating.value = false
    flash(blocking ? '服务端验证发现需要修正的内容' : '服务端验证已记录；评测为只读，不产生外部写入')
    return
  }

  await new Promise(resolve => window.setTimeout(resolve, 360))
  const runtimeCheck = await verifyActivePack()
  const runtimeReady = runtimeCheck.state === BackendStateEnum.Ready
  const accepted = candidates.value.filter(item => item.state === 'accepted')
  const structureValid = accepted.length > 0 && accepted.every(item => item.id.trim() && item.title.trim() && item.kind.trim())
  const sourcesValid = accepted.length > 0 && accepted.every(item => item.source.trim())
  const relationCandidates = accepted.filter(item => item.kind.toLowerCase() === 'relation')
  const relationsValid = relationCandidates.length === 0 || relationCandidates.every(item => {
    const sourceRef = String(item.payload?.source_ref || '').trim()
    const targetRef = String(item.payload?.target_ref || '').trim()
    return sourceRef.length > 0 && targetRef.length > 0
  })
  checks.value = checks.value.map(check => {
    if (check.label === '原语结构') return { ...check, state: structureValid ? 'passed' : 'warning', detail: structureValid ? `${accepted.length} 项已接受变更结构有效` : '至少接受一项，并补齐 id、名称和类型' }
    if (check.label === '引用完整') return { ...check, state: sourcesValid ? 'passed' : 'warning', detail: sourcesValid ? '所有已接受候选都有来源' : '仍有已接受候选缺少来源' }
    if (check.label === '关系端点') return { ...check, state: relationsValid ? 'passed' : 'warning', detail: relationCandidates.length === 0 ? '本次没有关系变更' : relationsValid ? '关系端点均已声明' : '关系必须声明 source_ref 和 target_ref' }
    return runtimeReady
      ? { ...check, state: 'passed', detail: '当前运行包核对通过' }
      : { ...check, state: 'warning', detail: '运行包接口暂不可用，已完成本地结构检查' }
  })
  validationState.value = structureValid && sourcesValid && relationsValid && runtimeReady ? 'passed' : 'warning'
  activeStep.value = 'verify'
  validating.value = false
  flash(runtimeReady ? '结构、引用与运行契约检查通过' : '本地检查通过，运行包校验待后端恢复')
}
async function publishWorkspace() {
  if (!hasWorkspace.value || !canPublish.value) return
  // Persist the release metadata immediately before the server-side gate so
  // a last-minute owner/acceptance edit cannot be lost to a click race.
  await persistDraft()
  const nextRevision = revision.value.startsWith('v') ? revision.value : 'v0.4.5'
  const result = await publishFactoryWorkspace(activeWorkspace.value.id, nextRevision, releaseEnvironment.value)
  if (result.state !== BackendStateEnum.Ready || !result.data) {
    flash(result.message || '发布失败，请检查工作区草稿和后端连接')
    return
  }
  activeStep.value = 'release'
  revision.value = result.data.revision
  publishedReleaseId.value = result.data.release_id
  publishedAt.value = result.data.published_at
  publishedRepositoryCommit.value = result.data.repository_commit || ''
  releaseEnvironment.value = result.data.environment
  runtimeVersion.value = result.data.runtime_binding.pack_version || runtimeVersion.value
  await loadWorkspaceSemantic(activeWorkspace.value.id)
  flash(`已发布 ${result.data.revision} 到 ${result.data.environment}`)
}
async function actReview(action: 'submit' | 'approve' | 'reject') {
  if (!hasWorkspace.value || reviewBusy.value) return
  reviewBusy.value = true
  const result = await actFactoryWorkspaceReview(activeWorkspace.value.id, { action, note: reviewNote.value.trim() })
  reviewBusy.value = false
  if (result.state !== BackendStateEnum.Ready || !result.data) {
    flash(result.message || '评审操作失败，请检查当前草稿状态')
    return
  }
  review.value = result.data
  history.value = (result.data.history || []).map((event, index) => ({
    id: `${event.at}-${index}`,
    time: event.at ? new Date(event.at).toLocaleString('zh-CN', { hour: '2-digit', minute: '2-digit' }) : '—',
    actor: event.actor || '未知操作者',
    text: event.note || ({ submit: '提交变更评审', approve: '通过变更评审', reject: '驳回变更评审', reopen: '重新打开变更' } as Record<string, string>)[event.action] || event.action,
    type: '评审'
  }))
  reviewNote.value = ''
  activeStep.value = action === 'approve' ? 'release' : 'review'
  flash(action === 'submit' ? '已提交人工评审' : action === 'approve' ? '评审已通过，可以发布' : '评审已驳回，请修改后重新提交')
}
async function saveWorkspace() {
  if (!hasWorkspace.value) {
    flash('请先创建或选择项目空间')
    return
  }
  const persisted = await persistDraft()
  if (persisted.state === BackendStateEnum.Ready || persisted.state === BackendStateEnum.Empty) {
    flash('草稿已保存到工作区')
    return
  }
  flash('后端未连接，已保存到本地草稿')
}
async function importIndustryPack() {
  if (!hasWorkspace.value || importingPack.value) return
  importingPack.value = true
  let result = await importFactoryWorkspacePack(activeWorkspace.value.id, 'huasheng-contract-review')
  if (result.state !== BackendStateEnum.Ready && result.message?.includes('already has a draft') && window.confirm('当前项目已有草稿。是否用合同评审样例替换当前草稿？')) {
    result = await importFactoryWorkspacePack(activeWorkspace.value.id, 'huasheng-contract-review', true)
  }
  importingPack.value = false
  if (result.state !== BackendStateEnum.Ready || !result.data) {
    flash(result.message || '合同评审样例导入失败')
    return
  }
  await loadWorkspaceDraft(activeWorkspace.value.id)
  flash(`已导入合同评审样例：${result.data.candidate_count} 项候选，等待确认`)
}
async function commitWorkspaceDraft() {
  if (!hasWorkspace.value || !candidates.value.length) return
  const persisted = await persistDraft()
  if (persisted.state !== BackendStateEnum.Ready && persisted.state !== BackendStateEnum.Empty) {
    flash('草稿尚未保存，无法创建提交检查点')
    return
  }
  const result = await commitFactoryWorkspaceDraft(activeWorkspace.value.id, { branch: 'main', message: `保存 ${revision.value} 语义检查点` })
  if (result.state !== BackendStateEnum.Ready || !result.data) {
    flash(result.message || '提交检查点失败，请检查后端连接')
    return
  }
  flash(`已提交 ${result.data.commit_id} · ${result.data.branch}`)
}
function draftPayload() { return { goal: goal.value, owner: releaseOwner.value.trim(), acceptance_criteria: acceptanceCriteriaText.value.split('\n').map(item => item.trim()).filter(Boolean), builder_invocation_id: builderInvocationId.value, materials: materials.value, dataset_bindings: datasetBindings.value, candidates: candidates.value, revision: revision.value } }
async function persistDraft() {
  const draft = draftPayload()
  const persisted = await saveFactoryWorkspaceDraft(activeWorkspace.value.id, draft)
  if (persisted.state === BackendStateEnum.Ready || persisted.state === BackendStateEnum.Empty) {
    void loadWorkspaceJourney(activeWorkspace.value.id)
    void loadWorkspaceSemantic(activeWorkspace.value.id)
    void loadWorkspaceReview(activeWorkspace.value.id)
    return persisted
  }
  try {
    window.localStorage.setItem(`cognitive-factory-workspace-draft:${activeWorkspace.value.id}`, JSON.stringify(draft))
  } catch { /* browser storage is optional */ }
  return persisted
}
async function addMaterial() {
  if (!hasWorkspace.value) return
  const sourceId = materialDraft.value.trim()
  if (!sourceId || materials.value.includes(sourceId)) return
  materials.value.push(sourceId)
  materialDraft.value = ''
  const result = await addFactoryWorkspaceSource(activeWorkspace.value.id, sourceId)
  if (result.state !== BackendStateEnum.Ready && result.state !== BackendStateEnum.Empty) flash('来源已加入本地草稿，数据中心引用尚未登记')
  void persistDraft()
}
async function openDatasetPicker(): Promise<void> {
  if (!hasWorkspace.value) return
  datasetPickerOpen.value = true
  datasetPickerError.value = ''
  if (availableDatasets.value.length) return
  datasetPickerLoading.value = true
  const result = await listFactoryDatasets()
  datasetPickerLoading.value = false
  if (result.state === BackendStateEnum.Ready && result.data) availableDatasets.value = result.data.items || []
  else datasetPickerError.value = result.message || '无法读取数据中心目录'
}
async function attachDataset(dataset: FactoryDatasetCatalogItem): Promise<void> {
  if (datasetBindings.value.some(binding => binding.id === dataset.id)) return
  const binding: DatasetBinding = { id: dataset.id, name: dataset.name, revision: dataset.revision, digest: dataset.digest }
  datasetBindings.value.push(binding)
  const sourceId = `dataset:${dataset.id}@${dataset.revision || 'unversioned'}`
  if (!materials.value.includes(sourceId)) {
    materials.value.push(sourceId)
    const result = await addFactoryWorkspaceSource(activeWorkspace.value.id, sourceId)
    if (result.state !== BackendStateEnum.Ready && result.state !== BackendStateEnum.Empty) flash('数据集已加入草稿，但来源登记尚未完成')
  }
  void persistDraft()
}
async function removeDataset(datasetId: string): Promise<void> {
  const binding = datasetBindings.value.find(item => item.id === datasetId)
  datasetBindings.value = datasetBindings.value.filter(item => item.id !== datasetId)
  if (binding) await removeMaterial(`dataset:${binding.id}@${binding.revision || 'unversioned'}`)
}
async function removeMaterial(material: string) {
  if (!hasWorkspace.value) return
  materials.value = materials.value.filter(item => item !== material)
  await removeFactoryWorkspaceSource(activeWorkspace.value.id, material)
  void persistDraft()
}
function openDefinitions() { router.push({ name: 'CognitiveOntologyDefinitionLibrary' }) }
function openDelivery() { mode.value = 'delivery' }
function focusProjectTab(tab: ProjectTabKey) {
  activeProjectTab.value = tab
  if (tab === 'version') {
    void loadWorkspaceDiff(activeWorkspace.value.id)
  }
}
function flash(text: string) { feedback.value = text; if (feedbackTimer) window.clearTimeout(feedbackTimer); feedbackTimer = window.setTimeout(() => { feedback.value = '' }, 2800) }
async function toggleHistory() {
  showHistory.value = !showHistory.value
  if (showHistory.value) await loadWorkspaceDiff(activeWorkspace.value.id)
}
async function loadWorkspaceDiff(workspaceId: string) {
  diffLoading.value = true
  const result = await getFactoryWorkspaceDiff(workspaceId)
  workspaceDiff.value = result.state === BackendStateEnum.Ready ? result.data : null
  diffLoading.value = false
}
async function loadWorkspaceDraft(workspaceId: string) {
  if (!workspaceId) {
    journey.value = null
    buildTasks.value = []
    semanticProjection.value = null
    candidates.value = []
    candidateKindFilter.value = 'all'
    materials.value = []
    sourceEvidence.value = []
    selectedEvidenceIds.value = []
    datasetBindings.value = []
    review.value = null
    history.value = []
    snapshot.value = { object: 0, relation: 0, logic: 0, journey: 0 }
    return
  }
  goal.value = ''
  materials.value = []
  sourceEvidence.value = []
  selectedEvidenceIds.value = []
  datasetBindings.value = []
  candidates.value = []
  candidateKindFilter.value = 'all'
  activeStep.value = 'goal'
  validationState.value = 'idle'
  review.value = null
  reviewNote.value = ''
  history.value = []
  snapshot.value = { object: 0, relation: 0, logic: 0, journey: 0 }
  publishedReleaseId.value = ''
  publishedAt.value = ''
  publishedRepositoryCommit.value = ''
  buildTasks.value = []
  workspaceDiff.value = null
  releaseEnvironment.value = 'staging'
  releaseOwner.value = ''
  acceptanceCriteriaText.value = ''
  const result = await getFactoryWorkspaceDraft(workspaceId)
  let rawDraft: string | undefined
  if (result.state === BackendStateEnum.Ready && result.data?.cognitions?.length) {
    rawDraft = result.data.cognitions.find(item => item.key === 'primitive_draft')?.value
  }
  if (!rawDraft) {
    try { rawDraft = window.localStorage.getItem(`cognitive-factory-workspace-draft:${workspaceId}`) || undefined } catch { /* browser storage is optional */ }
  }
  if (rawDraft) {
    try {
      const draft = JSON.parse(rawDraft) as { goal?: string; owner?: string; acceptance_criteria?: string[]; builder_invocation_id?: string; materials?: string[]; dataset_bindings?: DatasetBinding[]; candidates?: Candidate[]; revision?: string }
      goal.value = draft.goal || ''
      releaseOwner.value = draft.owner || ''
      acceptanceCriteriaText.value = Array.isArray(draft.acceptance_criteria) ? draft.acceptance_criteria.join('\n') : ''
      builderInvocationId.value = draft.builder_invocation_id || ''
      materials.value = Array.isArray(draft.materials) ? draft.materials : []
      datasetBindings.value = Array.isArray(draft.dataset_bindings) ? draft.dataset_bindings : []
      candidates.value = Array.isArray(draft.candidates) ? draft.candidates : []
      revision.value = draft.revision || revision.value
      activeStep.value = candidates.value.length ? 'candidates' : 'goal'
      validationState.value = 'idle'
      flash(`已加载 ${activeWorkspace.value.name} 的工作区草稿`)
    } catch {
      flash('工作区草稿格式需要人工修复')
    }
  }
  const sourceResult = await listFactoryWorkspaceSources(workspaceId)
  if (sourceResult.state === BackendStateEnum.Ready && sourceResult.data?.sources?.length) materials.value = sourceResult.data.sources
  const evidenceResult = await listFactoryWorkspaceEvidence(workspaceId)
  sourceEvidence.value = evidenceResult.state === BackendStateEnum.Ready && evidenceResult.data ? evidenceResult.data : []
  selectedEvidenceIds.value = []
  const activeRelease = result.state === BackendStateEnum.Ready
    ? result.data?.cognitions?.find(item => item.key === 'active_release')?.value
    : undefined
  if (activeRelease) await loadPublishedRelease(workspaceId, activeRelease)
  await loadWorkspaceJourney(workspaceId)
  const taskResult = await listFactoryWorkspaceBuildTasks(workspaceId)
  buildTasks.value = taskResult.state === BackendStateEnum.Ready && taskResult.data ? taskResult.data : []
  await loadWorkspaceSemantic(workspaceId)
  await loadWorkspaceReview(workspaceId)
}

async function saveEvidenceAnchor() {
  if (!hasWorkspace.value || evidenceSaving.value || !evidenceSource.value.trim() || !evidenceExcerpt.value.trim()) return
  evidenceSaving.value = true
  const result = await addFactoryWorkspaceEvidence(activeWorkspace.value.id, { source_ref: evidenceSource.value.trim(), locator: evidenceLocator.value.trim(), excerpt: evidenceExcerpt.value.trim() })
  if (result.state === BackendStateEnum.Ready && result.data) {
    sourceEvidence.value = [...sourceEvidence.value, result.data]
    if (!materials.value.includes(result.data.source_ref)) materials.value.push(result.data.source_ref)
    evidenceLocator.value = ''
    evidenceExcerpt.value = ''
    flash('证据锚点已保存，下一次 AI 构建会自动带入')
  } else flash(`证据锚点保存失败：${result.message}`)
  evidenceSaving.value = false
}

async function extractEvidenceAnchors() {
  if (!hasWorkspace.value || evidenceExtracting.value || !evidenceSource.value.trim() || !evidenceContent.value.trim()) return
  evidenceExtracting.value = true
  const result = await extractFactoryWorkspaceEvidence(activeWorkspace.value.id, { source_ref: evidenceSource.value.trim(), content: evidenceContent.value.trim(), media_type: 'text/plain' })
  if (result.state === BackendStateEnum.Ready && result.data) {
    const existing = new Set(sourceEvidence.value.map(item => item.id))
    sourceEvidence.value = [...sourceEvidence.value, ...result.data.filter(item => !existing.has(item.id))]
    if (!materials.value.includes(evidenceSource.value.trim())) materials.value.push(evidenceSource.value.trim())
    evidenceContent.value = ''
    flash(`已生成 ${result.data.length} 个行级证据锚点，下一次 AI 构建会自动带入`)
  } else flash(`材料定位失败：${result.message}`)
  evidenceExtracting.value = false
}

async function parseEvidenceFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !hasWorkspace.value || evidenceParsing.value) return
  evidenceParsing.value = true
  try {
    const bytes = new Uint8Array(await file.arrayBuffer())
    if (bytes.byteLength > 12 * 1024 * 1024) {
      flash('文件超过 12 MiB，请通过数据中心上传后再引用')
      return
    }
    let binary = ''
    for (let offset = 0; offset < bytes.length; offset += 0x8000) binary += String.fromCharCode(...bytes.subarray(offset, offset + 0x8000))
    const result = await parseFactoryWorkspaceEvidence(activeWorkspace.value.id, { source_ref: file.name, media_type: file.type || file.name.split('.').pop() || 'application/octet-stream', content_base64: btoa(binary) })
    if (result.state === BackendStateEnum.Ready && result.data) {
      const existing = new Set(sourceEvidence.value.map(item => item.id))
      sourceEvidence.value = [...sourceEvidence.value, ...result.data.filter(item => !existing.has(item.id))]
      if (!materials.value.includes(file.name)) materials.value.push(file.name)
      evidenceSource.value = file.name
      flash(`已解析 ${file.name}，生成 ${result.data.length} 个页/表格证据锚点`)
    } else flash(`文件解析失败：${result.message}`)
  } catch (error) {
    flash(`文件解析失败：${error instanceof Error ? error.message : '读取文件失败'}`)
  } finally {
    evidenceParsing.value = false
  }
}

async function loadWorkspaceReview(workspaceId: string) {
  if (!workspaceId) {
    review.value = null
    return
  }
  const result = await getFactoryWorkspaceReview(workspaceId)
  review.value = result.state === BackendStateEnum.Ready ? result.data : null
  history.value = result.state === BackendStateEnum.Ready && result.data
    ? (result.data.history || []).map((event, index) => ({
      id: `${event.at}-${index}`,
      time: event.at ? new Date(event.at).toLocaleString('zh-CN', { hour: '2-digit', minute: '2-digit' }) : '—',
      actor: event.actor || '未知操作者',
      text: event.note || ({ submit: '提交变更评审', approve: '通过变更评审', reject: '驳回变更评审', reopen: '重新打开变更' } as Record<string, string>)[event.action] || event.action,
      type: '评审'
    }))
    : []
}

async function loadWorkspaceJourney(workspaceId: string) {
  const result = await getFactoryWorkspaceJourney(workspaceId)
  journey.value = result.state === BackendStateEnum.Ready ? result.data : null
}
async function loadWorkspaceSemantic(workspaceId: string) {
  if (!workspaceId) {
    semanticProjection.value = null
    return
  }
  const result = await getFactoryWorkspaceSemantic(workspaceId)
  semanticProjection.value = result.state === BackendStateEnum.Ready ? result.data : null
  if (result.state === BackendStateEnum.Ready && result.data) {
    const projection = result.data
    const kindCount = (kind: string) => projection.nodes.filter(node => node.kind.toLowerCase() === kind).length
    snapshot.value = {
      object: kindCount('object'),
      relation: projection.edges.length + kindCount('relation'),
      logic: kindCount('logic'),
      journey: kindCount('journey')
    }
  }
}
async function loadPublishedRelease(workspaceId: string, releaseId: string) {
  const result = await getFactoryWorkspaceCognition(workspaceId, releaseId)
  if (result.state !== BackendStateEnum.Ready) return
  publishedRepositoryCommit.value = result.data?.cognitions?.find(item => item.key === 'repository_commit')?.value || ''
  const manifest = result.data?.cognitions?.find(item => item.key === 'release_manifest')?.value
  if (!manifest) return
  try {
    const parsed = JSON.parse(manifest) as { environment?: string; published_at?: string; runtime_binding?: { pack_version?: string } }
    publishedReleaseId.value = releaseId
    publishedAt.value = parsed.published_at || ''
    releaseEnvironment.value = parsed.environment || releaseEnvironment.value
    runtimeVersion.value = parsed.runtime_binding?.pack_version || runtimeVersion.value
  } catch {
    flash('Release 记录格式需要人工修复')
  }
}
async function selectWorkspace(workspace: FactoryWorkspaceRecord) { activeWorkspace.value = workspace; workspaceMenuOpen.value = false; const routeName = route.name === 'CognitiveDeliveryManagement' ? 'CognitiveDeliveryManagement' : 'CognitiveFactoryWorkbench'; await router.replace({ name: routeName, query: { workspace: workspace.id } }); await loadWorkspaceDraft(workspace.id); flash(`已切换到 ${workspace.name}`) }
function createWorkspace() { if (!newWorkspaceOpen.value) { newWorkspaceName.value = ''; newWorkspaceDescription.value = ''; newWorkspaceOpen.value = true; return } }
async function submitNewWorkspace() {
  if (!newWorkspaceName.value.trim() || creatingWorkspace.value) return
  creatingWorkspace.value = true
  const result = await createFactoryWorkspace(newWorkspaceName.value.trim(), newWorkspaceDescription.value.trim())
  if (result.state === BackendStateEnum.Ready && result.data) {
    workspaces.value = [result.data, ...workspaces.value]
    activeWorkspace.value = result.data
    newWorkspaceOpen.value = false
    workspaceMenuOpen.value = false
    goal.value = ''
    materials.value = []
    sourceEvidence.value = []
    selectedEvidenceIds.value = []
    datasetBindings.value = []
    materialDraft.value = ''
    candidates.value = []
    candidateKindFilter.value = 'all'
    journey.value = null
    buildTasks.value = []
    review.value = null
    history.value = []
    snapshot.value = { object: 0, relation: 0, logic: 0, journey: 0 }
    revision.value = 'draft·new'
    activeStep.value = 'goal'
    flash(`已创建工作区：${result.data.name}`)
  } else {
    flash('工作区创建失败，请检查后端连接')
  }
  creatingWorkspace.value = false
}

onMounted(async () => {
  const workspaceResult = await listFactoryWorkspaces()
  if (workspaceResult.state === BackendStateEnum.Ready && workspaceResult.data?.length) {
    workspaces.value = workspaceResult.data
    const requestedWorkspace = String(route.query.workspace || '')
    activeWorkspace.value = workspaces.value.find(workspace => workspace.id === requestedWorkspace) || workspaces.value[0]!
    await loadWorkspaceDraft(activeWorkspace.value.id)
  } else await loadWorkspaceDraft('')
  const active = await getActivePack()
  if (active.state === BackendStateEnum.Ready && active.data) {
    runtimeName.value = active.data.id || active.data.name || runtimeName.value
    runtimeVersion.value = active.data.version || runtimeVersion.value
  }
})
</script>

<style lang="scss" scoped>
.factory-page { position:relative; min-height:100vh; padding:24px clamp(18px, 3vw, 44px) 64px; color:var(--ink); background:transparent; }
.feedback-toast { position:fixed; top:18px; right:24px; z-index:40; padding:10px 13px; border:1px solid #c7dacb; border-radius:6px; background:#f1f8f1; color:#4c6d56; box-shadow:0 8px 22px rgba(48,74,57,.12); font-size:11px; font-weight:700; animation:toast-in 180ms ease-out; }.feedback-toast span { margin-left:8px; }
.factory-header { display:flex; align-items:center; justify-content:space-between; gap:20px; margin-bottom:16px; }
.brandline { display:flex; align-items:center; gap:10px; color:var(--muted); font-size:11px; }
.brand-kicker,.section-eyebrow { color:var(--graph); font-size:10.5px; font-weight:700; letter-spacing:.12em; }
.slash { color:#c5b9ae; }.workspace-switch-wrap { position:relative; }.workspace-switch { display:inline-flex; align-items:center; gap:6px; padding:4px 7px; border:1px solid transparent; border-radius:5px; background:transparent; color:inherit; cursor:pointer; }.workspace-switch:hover,.workspace-switch[aria-expanded='true'] { border-color:#E5E7EB; background:#fffaf6; }.workspace-name { color:var(--ink); font-weight:700; }.workspace-caret { color:var(--faint); font-size:11px; }.workspace-menu { position:absolute; top:32px; left:0; z-index:15; width:220px; padding:8px; border:1px solid var(--line); border-radius:7px; background:#FFFFFF; box-shadow:0 12px 30px rgba(54,40,29,.14); }.menu-label { display:block; padding:5px 7px 7px; color:var(--faint); font-size:10.5px; font-weight:700; }.workspace-menu > button { display:flex; align-items:center; justify-content:space-between; width:100%; padding:8px 7px; border:0; border-radius:5px; background:transparent; color:var(--ink); text-align:left; cursor:pointer; }.workspace-menu > button:hover,.workspace-menu > button.selected { background:#EFF6FF; }.workspace-menu b,.workspace-menu small { display:block; }.workspace-menu b { font-size:10px; }.workspace-menu small { margin-top:3px; color:var(--faint); font-size:10px; }.workspace-menu i { color:var(--good); font-size:11px; }.workspace-menu .new-workspace { margin-top:5px; border-top:1px solid var(--line-soft); border-radius:0; color:var(--graph); font-size:10px; font-weight:700; }.workspace-state { display:inline-flex; align-items:center; gap:5px; color:var(--good); font-size:10px; }.workspace-state i,.release-live i { width:6px; height:6px; border-radius:50%; background:var(--good); box-shadow:0 0 0 3px rgba(93,121,101,.12); }
.header-actions,.heading-actions,.release-actions { display:flex; align-items:center; gap:8px; }.quiet-button,.outline-button,.publish-button,.generate-button,.full-button,.text-button { border:0; font:inherit; cursor:pointer; }.quiet-button { padding:8px 10px; background:transparent; color:var(--muted); font-size:11px; }.quiet-button:hover { color:var(--ink); }.quiet-button:disabled { opacity:.45; cursor:not-allowed; }.outline-button { padding:8px 11px; border:1px solid var(--line); border-radius:6px; background:#fffaf6; color:var(--ink); font-size:11px; font-weight:700; }.outline-button.compact { padding:6px 8px; font-size:10.5px; }.outline-button:hover { border-color:var(--graph); }.publish-button,.generate-button,.full-button { padding:9px 14px; border-radius:6px; background:#2563EB; color:#fff; font-size:11px; font-weight:700; box-shadow:0 5px 14px rgba(47,76,67,.16); }.publish-button:disabled,.generate-button:disabled,.full-button:disabled { opacity:.45; cursor:not-allowed; box-shadow:none; }.publish-button span,.generate-button span { margin-left:7px; }
.mode-switch { display:flex; align-items:center; gap:2px; margin-bottom:18px; border-bottom:1px solid var(--line); }.mode-switch button { padding:8px 13px 10px; border:0; border-bottom:2px solid transparent; background:transparent; color:var(--muted); font:inherit; font-size:12px; font-weight:700; cursor:pointer; }.mode-switch button.active { border-color:var(--graph); color:var(--ink); }.mode-note { margin-left:12px; color:var(--faint); font-size:10px; }
.project-tabs { display:flex; align-items:center; gap:3px; margin:-8px 0 18px; padding:3px; border:1px solid var(--line); border-radius:7px; background:rgba(255,255,255,.58); overflow:auto; }.project-tabs button { flex:0 0 auto; padding:7px 12px; border:0; border-radius:5px; background:transparent; color:var(--muted); font-size:10px; font-weight:700; cursor:pointer; white-space:nowrap; }.project-tabs button.active { background:#FFFFFF; color:var(--graph); box-shadow:0 2px 5px rgba(70,47,29,.08); }
.journey-strip { display:grid; grid-template-columns:minmax(220px,.78fr) minmax(320px,1.22fr); gap:20px; align-items:center; margin:-6px 0 18px; padding:11px 14px; border:1px solid #dfd4c8; border-radius:7px; background:rgba(255,253,250,.8); }.journey-strip-main { min-width:0; }.journey-strip-title { display:flex; align-items:baseline; gap:8px; }.journey-strip-title strong { color:var(--ink); font-family:system-ui,sans-serif; font-size:16px; }.journey-percent { color:var(--graph); font-family:monospace; font-size:10px; }.journey-strip .journey-progress { height:4px; margin-top:8px; overflow:hidden; border-radius:3px; background:#ebe5de; }.journey-strip .journey-progress i { display:block; height:100%; border-radius:3px; background:var(--graph); transition:width 220ms ease; }.journey-strip-detail { display:flex; align-items:center; justify-content:flex-end; gap:18px; min-width:0; color:var(--muted); font-size:10px; }.journey-strip-detail span { min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.journey-strip-detail b { margin-right:6px; color:var(--faint); font-size:10.5px; font-weight:700; }.journey-blocked { color:#DC2626; }.journey-clear { color:#16A34A; }.journey-next { color:var(--ink); }
.build-task-strip { margin:-7px 0 18px; padding:11px 14px; border:1px solid #cfdde3; border-radius:7px; background:#F9FAFB; }.build-task-strip-head { display:flex; align-items:center; justify-content:space-between; gap:12px; color:#2563EB; }.build-task-strip-head strong { font-size:10px; }.build-task-list { display:flex; flex-direction:column; gap:5px; margin-top:8px; }.build-task-row { display:flex; align-items:center; gap:8px; padding:7px 8px; border-top:1px solid #d9e5e7; }.build-task-mark { display:grid; place-items:center; width:20px; height:20px; border-radius:5px; background:#e1edf0; color:#2563EB; font-size:11px; }.build-task-row > div { min-width:0; flex:1; }.build-task-row strong,.build-task-row small { display:block; }.build-task-row strong { overflow:hidden; color:#3f5c6b; font-size:10px; text-overflow:ellipsis; white-space:nowrap; }.build-task-row small { margin-top:2px; overflow:hidden; color:#7f8f96; font-size:10.5px; text-overflow:ellipsis; white-space:nowrap; }.build-task-status { padding:4px 6px; border-radius:4px; background:#e7f1f3; color:#2563EB; font-size:10px; font-weight:700; }
.goal-card { display:grid; grid-template-columns:minmax(250px,.72fr) minmax(360px,1.5fr); gap:28px; padding:28px 30px; border:1px solid #E5E7EB; border-radius:10px; background:linear-gradient(120deg,rgba(255,251,246,.95),rgba(249,243,235,.84)); box-shadow:0 12px 32px rgba(67,49,35,.055); }.goal-copy h1 { margin:10px 0 10px; font-family:system-ui,sans-serif; font-size:18px; font-weight:700; line-height:1.14; letter-spacing:-.03em; }.goal-copy h1 em { color:var(--graph); font-style:normal; }.goal-copy p { max-width:330px; margin:0; color:var(--muted); font-size:12px; line-height:1.7; }.goal-input-wrap { display:flex; flex-direction:column; justify-content:space-between; min-height:170px; padding:15px; border:1px solid #E5E7EB; border-radius:8px; background:#FFFFFF; }.goal-input-wrap textarea { width:100%; min-height:100px; resize:none; border:0; outline:0; background:transparent; color:var(--ink); font:16px/1.65 system-ui,sans-serif; }.goal-input-wrap textarea::placeholder { color:#9CA3AF; }.goal-input-footer { display:flex; justify-content:space-between; align-items:center; gap:10px; }.material-chips { display:flex; align-items:center; flex-wrap:wrap; gap:5px; } .material-input { width:125px; min-height:26px; padding:0 7px; border:1px solid #E5E7EB; border-radius:5px; outline:0; background:#FFFFFF; color:var(--ink); font-size:10px; } .material-input::placeholder { color:#9CA3AF; }.material-chip { padding:6px 8px; border:1px dashed #cbb9a8; border-radius:5px; background:transparent; color:var(--graph); font-size:10px; cursor:pointer; }.material-chip b { margin-left:4px; }.material-tag { padding:5px 7px; border-radius:4px; background:#EFF6FF; color:#805b41; font-size:10px; }.material-tag button { border:0; background:transparent; color:inherit; cursor:pointer; }
.progress-strip { display:grid; grid-template-columns:repeat(6,1fr); gap:0; margin:18px 0; padding:13px 16px; border:1px solid var(--line); border-radius:8px; background:rgba(255,255,255,.64); }.progress-step { position:relative; display:flex; align-items:center; gap:8px; min-width:0; color:var(--faint); cursor:pointer; }.progress-step.active { color:var(--ink); }.step-index { display:grid; place-items:center; flex:0 0 23px; width:23px; height:23px; border:1px solid #d9cec3; border-radius:50%; color:var(--muted); font-size:10.5px; font-weight:700; }.progress-step.done .step-index { border-color:#78917d; background:#e9f0e9; color:#16A34A; }.progress-step.active .step-index { border-color:var(--graph); background:#FEF3C7; color:var(--graph); }.progress-step b,.progress-step small { display:block; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }.progress-step b { font-size:10px; }.progress-step small { margin-top:2px; font-size:10.5px; color:inherit; }.step-line { flex:1; height:1px; margin:0 12px; background:#E5E7EB; }
.semantic-preview { margin:0 0 16px; padding:16px 18px; border:1px solid #d7e1df; border-radius:8px; background:linear-gradient(115deg,#f4f8f7,#FFFFFF 70%); }.semantic-preview-head { display:flex; align-items:flex-start; justify-content:space-between; gap:16px; }.semantic-preview h2 { margin:5px 0 4px; font-family:system-ui,sans-serif; font-size:18px; }.semantic-preview-head p { margin:0; color:var(--muted); font-size:10px; }.semantic-revision { color:var(--graph); font-family:monospace; font-size:10.5px; }.semantic-preview-body { display:flex; flex-direction:column; gap:9px; margin-top:13px; }.semantic-nodes { display:flex; flex-wrap:wrap; gap:7px; }.semantic-node { display:flex; flex-direction:column; gap:3px; min-width:105px; padding:7px 9px; border:1px solid #dfe9e6; border-radius:5px; background:#fff; }.semantic-node b { overflow:hidden; color:var(--ink); font-size:10px; text-overflow:ellipsis; white-space:nowrap; }.semantic-node small { color:var(--faint); font-size:10px; }.semantic-node.accepted { border-color:#bcd3c1; background:#f7fbf7; }.semantic-node.rejected { opacity:.48; }.semantic-edges { display:flex; flex-wrap:wrap; gap:6px 14px; padding-top:9px; border-top:1px solid #dfe9e6; }.semantic-edges span { color:var(--muted); font-size:10.5px; }.semantic-edges i { margin:0 4px; color:var(--graph); font-style:normal; }.semantic-sources { display:flex; flex-wrap:wrap; align-items:center; gap:6px; padding-top:8px; color:var(--faint); font-size:10.5px; }.semantic-sources b { padding:3px 6px; border-radius:3px; background:#EFF6FF; color:#805b41; font-size:10px; font-weight:650; }.semantic-empty { margin-top:12px; padding:13px; border:1px dashed #dfe3dd; border-radius:5px; color:var(--faint); font-size:10px; }
.evidence-extract-form { display:flex; align-items:flex-start; gap:6px; margin-top:8px; }.evidence-extract-form textarea { min-height:54px; flex:1; resize:vertical; padding:7px 8px; border:1px solid #e1d5c8; border-radius:5px; background:#fff; color:var(--ink); font:inherit; font-size:10.5px; line-height:1.5; }.evidence-extract-actions { display:flex; flex-direction:column; gap:5px; }.evidence-extract-form .outline-button { margin-top:1px; }.file-button { position:relative; overflow:hidden; cursor:pointer; }.file-button.disabled { opacity:.6; cursor:wait; }.file-button input { position:absolute; inset:0; width:100%; height:100%; opacity:0; cursor:pointer; }
.evidence-anchor-list { display:flex; flex-direction:column; gap:5px; max-height:240px; margin-top:10px; overflow:auto; }.evidence-anchor { display:flex; align-items:flex-start; gap:7px; padding:7px 8px; border:1px solid #ece3da; border-radius:5px; background:#FFFFFF; cursor:pointer; }.evidence-anchor:hover { border-color:#cbb9a8; background:#F9FAFB; }.evidence-anchor input { flex:0 0 auto; margin-top:2px; accent-color:var(--graph); }.evidence-anchor span { min-width:0; }.evidence-anchor b,.evidence-anchor small { display:block; }.evidence-anchor b { overflow:hidden; color:var(--graph); font-size:10.5px; text-overflow:ellipsis; white-space:nowrap; }.evidence-anchor small { margin-top:3px; overflow:hidden; color:var(--muted); font-size:10.5px; line-height:1.45; text-overflow:ellipsis; white-space:nowrap; }.evidence-selection-hint { display:block; margin-top:6px; color:var(--faint); font-size:10.5px; }
.invocation-id { display:inline-block; margin-left:8px; color:var(--faint); font-family:monospace; font-size:10px; }
.build-layout { display:grid; grid-template-columns:minmax(0,1fr) 320px; gap:16px; align-items:start; }.candidate-panel,.control-card { border:1px solid var(--line); border-radius:8px; background:rgba(255,255,255,.78); }.candidate-panel { min-height:470px; }.panel-heading { display:flex; justify-content:space-between; align-items:flex-end; gap:16px; padding:20px 22px 15px; border-bottom:1px solid var(--line-soft); }.panel-heading h2,.control-card h3,.runtime-card h2 { margin:6px 0 0; font-family:system-ui,sans-serif; font-size:20px; }.count-pill { padding:5px 8px; border-radius:4px; background:#EFF6FF; color:#85583c; font-size:10px; font-weight:700; }.count-pill.high { background:#f5e2dc; color:#DC2626; }.candidate-filter { min-width:112px; padding:6px 7px; border:1px solid var(--line); border-radius:5px; background:#fffaf6; color:var(--ink); font-size:10.5px; }.candidate-list { padding:4px 10px; }.candidate-row { display:flex; align-items:center; gap:12px; padding:15px 12px; border-bottom:1px solid var(--line-soft); transition:background 150ms; }.candidate-row:hover { background:#F9FAFB; }.candidate-row.accepted { background:#f8fbf7; }.candidate-row.rejected { opacity:.48; }.candidate-mark { display:grid; place-items:center; flex:0 0 31px; width:31px; height:31px; border-radius:7px; background:#edf1eb; color:#16A34A; font-size:12px; font-weight:700; }.candidate-mark.relation { background:#f0e8ee; color:#8a5d7d; }.candidate-mark.journey { background:#f0e9dc; color:#806f42; }.candidate-mark.policy { background:#f3e5e1; color:#98584f; }.candidate-main { min-width:0; flex:1; }.candidate-title { display:flex; align-items:center; gap:7px; }.candidate-title strong { font-size:12px; }.kind-label,.human-label { padding:2px 5px; border-radius:3px; background:#f2eee9; color:var(--muted); font-size:10px; font-weight:700; }.human-label { background:#e4eff0; color:#4f7381; }.candidate-main p { margin:5px 0 7px; color:var(--muted); font-size:11px; line-height:1.5; }.candidate-meta { display:flex; gap:12px; color:var(--faint); font-size:10.5px; }.candidate-action { display:flex; align-items:center; gap:5px; }.icon-action,.reject-action,.accept-action { width:25px; height:25px; border:1px solid var(--line); border-radius:5px; background:#fff; color:var(--muted); cursor:pointer; }.accept-action { border-color:#b8ceb9; background:#eef6ee; color:#16A34A; }.reject-action:hover { color:var(--danger); border-color:#d7aaa4; }.state-label { padding:6px 7px; border-radius:4px; font-size:10.5px; font-weight:700; }.state-label.accepted { background:#DCFCE7; color:#16A34A; }.state-label.rejected { background:#f0ece8; color:#8b837d; }.candidate-footer { display:flex; align-items:center; justify-content:space-between; padding:13px 22px; color:var(--faint); font-size:10px; }.source-dot { display:inline-block; width:6px; height:6px; margin-right:5px; border-radius:50%; background:var(--source); }.text-button { padding:0; background:transparent; color:var(--graph); font-size:10px; font-weight:700; }.empty-candidates { display:flex; flex-direction:column; align-items:center; justify-content:center; min-height:340px; color:var(--muted); text-align:center; }.empty-candidates.filtered-empty { min-height:180px; }.empty-mark { display:grid; place-items:center; width:48px; height:48px; margin-bottom:12px; border:1px solid #dcc9b5; border-radius:50%; color:var(--graph); font-size:20px; }.empty-candidates strong { color:var(--ink); font-family:system-ui,sans-serif; font-size:17px; }.empty-candidates p { max-width:320px; margin:8px 0; font-size:11px; line-height:1.6; }
.control-column { display:flex; flex-direction:column; gap:12px; }.control-card { padding:17px; }.control-card-head { display:flex; justify-content:space-between; align-items:center; }.health-dot { width:7px; height:7px; border-radius:50%; background:#c9bfb5; }.health-dot.passed { background:var(--good); box-shadow:0 0 0 4px rgba(93,121,101,.1); }.health-dot.warning { background:var(--gap); }.control-card h3 { font-size:17px; }.control-card p { margin:7px 0 14px; color:var(--muted); font-size:10px; line-height:1.55; }.check-list { display:flex; flex-direction:column; gap:9px; margin-bottom:15px; }.check-row { display:grid; grid-template-columns:18px 1fr; column-gap:6px; align-items:center; color:var(--muted); }.check-row > span { display:grid; place-items:center; width:16px; height:16px; border-radius:50%; background:#f0ebe6; color:#9e958d; font-size:10px; }.check-row.passed > span { background:#DCFCE7; color:#16A34A; }.check-row b { font-size:10px; }.check-row small { grid-column:2; color:var(--faint); font-size:10.5px; }.full-button { width:100%; }.full-button.small { padding:8px 9px; }.review-badge { padding:4px 6px; border-radius:4px; background:#f0ebe6; color:var(--muted); font-size:10px; font-weight:700; }.review-badge.pending { background:#FEF3C7; color:#91623e; }.review-badge.approved { background:#DCFCE7; color:#16A34A; }.review-badge.rejected,.review-badge.stale { background:#FEE2E2; color:#DC2626; }.review-note { width:100%; min-height:48px; margin:0 0 10px; padding:8px; resize:vertical; border:1px solid var(--line); border-radius:5px; outline:0; background:#FFFFFF; color:var(--ink); font:10px/1.5 inherit; }.review-note::placeholder { color:var(--faint); }.review-actions { display:flex; align-items:center; gap:7px; }.review-actions .full-button { flex:1; }.release-gate-note { display:block; margin-top:7px; color:#DC2626; font-size:10.5px; line-height:1.4; }.release-target { margin-top:8px; }.release-target label { display:flex; flex-direction:column; gap:4px; color:var(--faint); font-size:10.5px; }.release-target input,.release-target select,.release-target textarea { width:100%; box-sizing:border-box; padding:7px 8px; border:1px solid var(--line); border-radius:5px; background:#FFFFFF; color:var(--ink); font:10px/1.4 inherit; outline:0; }.release-target textarea { min-height:42px; resize:vertical; }.release-live { display:inline-flex; align-items:center; gap:5px; color:var(--good); font-size:10.5px; font-weight:700; }.release-version { display:flex; align-items:baseline; gap:8px; margin:13px 0 12px; }.release-version strong { font-family:system-ui,sans-serif; font-size:25px; }.release-version span { color:var(--good); font-size:10px; }.release-detail { display:flex; justify-content:space-between; padding:7px 0; border-top:1px solid var(--line-soft); color:var(--faint); font-size:10.5px; }.release-detail b,.release-detail code { color:var(--muted); font-size:10.5px; }.release-actions { margin-top:10px; }.release-actions .outline-button,.release-actions .full-button { flex:1; }.revision { color:var(--faint); font-family:monospace; font-size:10.5px; }.snapshot-grid { display:grid; grid-template-columns:repeat(4,1fr); gap:6px; margin:14px 0; }.snapshot-grid div { padding:8px 5px; border-radius:5px; background:#F9FAFB; text-align:center; }.snapshot-grid strong,.snapshot-grid small { display:block; }.snapshot-grid strong { color:var(--ink); font-family:system-ui,sans-serif; font-size:17px; }.snapshot-grid small { margin-top:3px; color:var(--faint); font-size:10px; }
.run-hero { display:flex; align-items:flex-end; justify-content:space-between; gap:20px; padding:28px 30px; border:1px solid #d5dfd8; border-radius:10px; background:linear-gradient(110deg,#f6faf6,#edf4ef); }.run-hero h1 { margin:8px 0; font-family:system-ui,sans-serif; font-size:18px; font-weight:700; }.run-hero p { margin:0; color:var(--muted); font-size:12px; }.run-status { min-width:205px; padding:14px; border:1px solid #ccddd0; border-radius:7px; background:rgba(255,255,255,.7); }.run-status strong,.run-status small { display:block; }.run-status strong { color:#486551; font-size:12px; }.run-status small { margin-top:5px; color:var(--muted); font-size:10.5px; }.pulse { display:inline-block; width:7px; height:7px; margin-right:6px; border-radius:50%; background:#638a6b; box-shadow:0 0 0 4px rgba(99,138,107,.11); }.runtime-grid { display:grid; grid-template-columns:1.15fr 1fr; gap:14px; margin-top:16px; }.runtime-card { padding:20px; border:1px solid var(--line); border-radius:8px; background:rgba(255,255,255,.78); }.runtime-card header { display:flex; align-items:flex-start; justify-content:space-between; gap:10px; margin-bottom:12px; }.runtime-card h2 { font-size:18px; }.live-count { padding:5px 7px; border-radius:4px; background:#DCFCE7; color:#16A34A; font-size:10.5px; font-weight:700; }.runtime-empty { padding:24px 0; border-top:1px solid var(--line-soft); color:var(--faint); font-size:10px; }.journey-card { grid-row:span 2; }.journey-row,.evidence-row,.action-row { display:flex; align-items:center; gap:10px; padding:13px 0; border-top:1px solid var(--line-soft); }.journey-id,.evidence-kind { flex:0 0 auto; color:var(--faint); font-family:monospace; font-size:10.5px; }.journey-copy,.evidence-row > div,.action-row > div:nth-child(2) { min-width:0; flex:1; }.journey-copy strong,.journey-copy small,.evidence-row strong,.evidence-row small,.action-row strong,.action-row small { display:block; }.journey-copy strong,.evidence-row strong,.action-row strong { overflow:hidden; color:var(--ink); font-size:11px; text-overflow:ellipsis; white-space:nowrap; }.journey-copy small,.evidence-row small,.action-row small { margin-top:4px; color:var(--faint); font-size:10.5px; }.journey-progress { flex:0 0 100px; }.journey-progress span { display:block; height:4px; border-radius:3px; background:#ebe4de; }.journey-progress i { display:block; height:100%; border-radius:3px; background:var(--graph); }.journey-progress b { display:block; margin-top:5px; color:var(--muted); font-size:10px; font-weight:700; }.row-arrow { border:0; background:transparent; color:var(--graph); cursor:pointer; }.evidence-kind { min-width:30px; color:var(--source); }.evidence-state { flex:0 0 auto; padding:4px 6px; border-radius:4px; font-size:10px; font-weight:700; }.evidence-state.verified { background:#DCFCE7; color:#16A34A; }.evidence-state.pending { background:#FEF3C7; color:#91623e; }.risk-mark { display:grid; place-items:center; width:22px; height:22px; border-radius:50%; background:#f0ebe6; color:var(--muted); }.risk-mark.high { background:#FEE2E2; color:#DC2626; }.action-row .outline-button { padding:6px 8px; font-size:10.5px; }
.history-drawer { position:fixed; top:0; right:0; z-index:20; width:min(390px,92vw); height:100vh; padding:26px 22px; border-left:1px solid var(--line); background:#FFFFFF; box-shadow:-12px 0 32px rgba(49,37,27,.12); overflow:auto; }.drawer-head { display:flex; justify-content:space-between; align-items:flex-start; margin-bottom:20px; }.drawer-head h2,.edit-modal h2 { margin:6px 0 0; font-family:system-ui,sans-serif; font-size:22px; }.drawer-head button,.edit-modal header button { border:0; background:transparent; color:var(--muted); font-size:22px; cursor:pointer; }.history-item { display:grid; grid-template-columns:45px 1fr auto; gap:9px; padding:13px 0; border-top:1px solid var(--line-soft); }.history-time,.history-type { color:var(--faint); font-size:10.5px; }.history-item strong { font-size:11px; }.history-item p { margin:4px 0 0; color:var(--muted); font-size:10px; line-height:1.45; }.history-type { color:var(--graph); }.diff-loading,.diff-empty { padding:12px 0; color:var(--muted); font-size:10px; line-height:1.5; }.diff-summary { display:flex; flex-wrap:wrap; align-items:center; gap:8px; padding:10px; border:1px solid var(--line-soft); border-radius:6px; background:#F9FAFB; font-size:10px; }.diff-summary .added,.diff-item b.added { color:#4d7a5c; }.diff-summary .changed,.diff-item b.changed { color:#9a6b32; }.diff-summary .removed,.diff-item b.removed { color:#aa5a4e; }.diff-summary small { flex-basis:100%; color:var(--faint); font-size:10.5px; }.diff-list { margin-top:7px; }.diff-item { display:grid; grid-template-columns:18px 1fr; gap:7px; padding:9px 0; border-bottom:1px solid var(--line-soft); }.diff-item b { font-size:14px; }.diff-item strong,.diff-item small { display:block; }.diff-item strong { font-size:10px; }.diff-item small { margin-top:3px; color:var(--muted); font-size:10.5px; line-height:1.4; }.history-divider { margin:19px 0 0; padding:12px 0 1px; border-top:1px solid var(--line); color:var(--faint); font-size:10.5px; font-weight:700; letter-spacing:.08em; }
.modal-backdrop { position:fixed; inset:0; z-index:30; display:grid; place-items:center; background:rgba(52,40,31,.22); }.edit-modal { width:min(510px,92vw); padding:22px; border:1px solid var(--line); border-radius:9px; background:#FFFFFF; box-shadow:0 20px 60px rgba(43,32,24,.18); }.edit-modal header { display:flex; justify-content:space-between; align-items:flex-start; }.edit-modal label { display:block; margin-top:20px; color:var(--muted); font-size:10px; font-weight:700; }.edit-modal textarea { display:block; width:100%; min-height:110px; margin-top:8px; padding:10px; resize:vertical; border:1px solid var(--line); border-radius:6px; outline:0; color:var(--ink); font:12px/1.6 inherit; }.modal-footer { display:flex; align-items:center; justify-content:space-between; gap:12px; margin-top:16px; color:var(--faint); font-size:10.5px; }.modal-footer .full-button { width:auto; }
.spinner { display:inline-block; width:10px; height:10px; margin-right:5px; border:1px solid rgba(255,255,255,.45); border-top-color:#fff; border-radius:50%; animation:spin .7s linear infinite; }.modal-footer .full-button:disabled { opacity:.4; } @keyframes spin { to { transform:rotate(360deg); } } @keyframes toast-in { from { opacity:0; transform:translateY(-5px); } to { opacity:1; transform:translateY(0); } }
@media (max-width: 1000px) { .goal-card { grid-template-columns:1fr; }.evidence-context { grid-template-columns:1fr; gap:10px; }.evidence-anchor-form { grid-template-columns:1fr 1fr; }.evidence-anchor-form input:nth-child(3) { grid-column:1 / -1; }.build-layout { grid-template-columns:1fr; }.control-column { display:grid; grid-template-columns:repeat(3,1fr); }.runtime-grid { grid-template-columns:1fr; }.journey-card { grid-row:auto; }.journey-strip { grid-template-columns:1fr; gap:9px; }.journey-strip-detail { justify-content:flex-start; } }
.solution-asset-strip { display:flex; gap:5px; margin:0 0 12px; }.solution-asset-strip span { flex:1; padding:6px 3px; border-radius:5px; background:#f7f1eb; color:var(--muted); font-size:10px; text-align:center; }.solution-asset-strip b { display:block; margin-bottom:2px; color:var(--ink); font-size:12px; }
@media (max-width: 720px) { .factory-header,.goal-input-footer,.run-hero { align-items:flex-start; flex-direction:column; }.header-actions { flex-wrap:wrap; }.progress-strip { overflow:auto; grid-template-columns:repeat(6,145px); }.control-column { display:flex; }.runtime-grid { grid-template-columns:1fr; }.candidate-meta { flex-wrap:wrap; gap:5px 10px; }.candidate-action { align-self:flex-start; }.mode-note { display:none; }.journey-strip-detail { align-items:flex-start; flex-direction:column; gap:6px; } }
/* Project space: one focused view at a time, with the project context kept in the shell. */
.project-tabs { gap:0; margin:0 0 30px; padding:0; border:0; border-bottom:1px solid #dfe5ec; border-radius:0; background:transparent; }
.project-tabs button { position:relative; display:flex; align-items:center; justify-content:center; gap:8px; min-width:126px; padding:12px 14px 13px; border-radius:0; color:#8795a8; font-size:11px; font-weight:700; }
.project-tabs button + button::before { position:absolute; left:0; width:1px; height:14px; background:#e4e9ef; content:''; }
.project-tabs button.active { color:#19243a; box-shadow:none; }
.project-tabs button.active::after { position:absolute; right:12px; bottom:-1px; left:12px; height:2px; background:#2563EB; content:''; }
.project-tab-index { display:grid; place-items:center; width:21px; height:21px; border:1px solid #d3dce6; border-radius:50%; color:#93a0b1; font-size:10.5px; font-weight:650; }
.project-tabs button.active .project-tab-index { border-color:#2563EB; background:#eef5f1; color:#2563EB; }
.workspace-context-line { display:flex; align-items:center; gap:22px; margin:-16px 0 26px; color:#7f8da0; font-size:10px; }
.workspace-context-line span { display:inline-flex; align-items:center; gap:6px; }
.workspace-context-line b { color:#a1adbb; font-size:10.5px; font-weight:650; }
.workspace-context-line .context-next { min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.workspace-context-line .context-next b { color:#2563EB; }
.project-overview { max-width:1180px; margin:0 auto; }
.project-view-heading { display:flex; align-items:flex-end; justify-content:space-between; gap:28px; margin:4px 0 28px; }
.project-view-heading h1,.project-view-heading h2 { margin:7px 0 8px; color:#111827; font-family:system-ui,sans-serif; font-size:16px; font-weight:700; letter-spacing:-.025em; }
.project-view-heading h2 { font-size:15px; }
.project-view-heading p { max-width:700px; margin:0; color:#718097; font-size:12px; line-height:1.7; }
.project-view-heading.compact { align-items:center; margin-top:30px; margin-bottom:18px; }
.overview-actions { display:flex; align-items:center; gap:10px; white-space:nowrap; }
.overview-metrics { display:grid; grid-template-columns:repeat(5,1fr); border-top:1px solid #dfe5ec; border-bottom:1px solid #dfe5ec; }
.overview-metrics div { padding:17px 20px; border-right:1px solid #e4e9ef; }
.overview-metrics div:last-child { border-right:0; }
.overview-metrics strong,.overview-metrics span { display:block; }
.overview-metrics strong { color:#13978d; font-family:system-ui,sans-serif; font-size:25px; font-weight:500; }
.overview-metrics span { margin-top:4px; color:#718097; font-size:10px; }
.overview-columns { display:grid; grid-template-columns:minmax(0,1.15fr) minmax(320px,.85fr); gap:56px; margin-top:34px; }
.overview-section { border-top:1px solid #dfe5ec; }
.overview-section header { display:flex; align-items:baseline; justify-content:space-between; gap:12px; padding:16px 0 9px; }
.overview-section h2 { margin:0; color:#111827; font-size:16px; }
.overview-section header span { color:#8b98aa; font-size:10px; }
.overview-link { display:flex; align-items:center; gap:14px; width:100%; padding:14px 0; border:0; border-top:1px solid #edf0f4; background:transparent; color:#111827; text-align:left; cursor:pointer; }
.overview-link:hover { background:#fafcfd; }
.overview-link > b { flex:0 0 24px; color:#13978d; font-family:monospace; font-size:11px; }
.overview-link > span { min-width:0; flex:1; }
.overview-link strong,.overview-link small { display:block; }
.overview-link strong { font-size:12px; }
.overview-link small { margin-top:4px; color:#7a8799; font-size:10px; }
.overview-link i { color:#13978d; font-size:16px; font-style:normal; }
.overview-release { display:flex; align-items:baseline; gap:10px; padding:15px 0 18px; }
.overview-release strong { color:#111827; font-family:system-ui,sans-serif; font-size:27px; font-weight:500; }
.overview-release span { color:#718097; font-size:10px; }
.overview-blocked { display:flex; gap:12px; padding:14px 0; border-top:1px solid #edf0f4; color:#9a6256; font-size:10px; line-height:1.5; }
.overview-blocked b { flex:0 0 auto; font-size:10.5px; }
.single-panel-layout { display:block; max-width:1180px; margin:4px auto 0; }
.single-panel-layout .control-column { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:28px; }
.single-panel-layout.version-layout .control-column { grid-template-columns:minmax(0,1fr) minmax(300px,.65fr); }
.single-panel-layout .control-card { padding:18px 0 0; border:0; border-top:1px solid #dfe5ec; border-radius:0; background:transparent; }
.candidate-panel { border:0; border-top:1px solid #dfe5ec; border-bottom:1px solid #dfe5ec; border-radius:0; background:transparent; }
.goal-card { border:0; border-bottom:1px solid #dfe5ec; border-radius:0; background:transparent; box-shadow:none; }
.semantic-preview,.evidence-context { border:0; border-top:1px solid #dfe5ec; border-radius:0; background:transparent; box-shadow:none; }
.version-view { max-width:1180px; margin:0 auto; }
.version-columns { display:grid; grid-template-columns:minmax(0,1.15fr) minmax(320px,.85fr); gap:56px; }
.version-log { border-top:1px solid #dfe5ec; }
.version-log h3 { margin:16px 0 12px; color:#111827; font-size:15px; }
.version-log .diff-summary { border:0; border-bottom:1px solid #edf0f4; border-radius:0; background:transparent; padding:8px 0 14px; }
@media (max-width: 900px) { .project-view-heading { align-items:flex-start; flex-direction:column; gap:22px; }.overview-columns,.version-columns { grid-template-columns:1fr; gap:28px; }.overview-metrics { grid-template-columns:repeat(3,1fr); }.overview-metrics div:nth-child(3) { border-right:0; }.overview-metrics div:nth-child(n+4) { border-top:1px solid #e4e9ef; }.single-panel-layout .control-column,.single-panel-layout.version-layout .control-column { grid-template-columns:1fr; }.project-tabs { overflow-x:auto; }.project-tabs button { min-width:110px; } }
@media (max-width: 560px) { .factory-page { padding:18px 16px 48px; }.project-tabs button { min-width:102px; padding-inline:8px; }.project-tab-index { width:18px; height:18px; }.workspace-context-line { align-items:flex-start; flex-wrap:wrap; gap:8px 14px; }.workspace-context-line .context-next { flex-basis:100%; }.overview-metrics { grid-template-columns:repeat(2,1fr); }.overview-metrics div:nth-child(3) { border-right:1px solid #e4e9ef; }.overview-metrics div:nth-child(even) { border-right:0; }.overview-metrics div:nth-child(n+3) { border-top:1px solid #e4e9ef; }.overview-actions { align-items:flex-start; flex-direction:column; }.project-view-heading h1 { font-size:25px; } }
.delivery-hero { display:flex; align-items:flex-end; justify-content:space-between; gap:28px; max-width:1180px; margin:4px auto 30px; padding:10px 0 26px; border-bottom:1px solid #dfe5ec; }
.delivery-hero h1 { margin:8px 0 9px; color:#111827; font-family:system-ui,sans-serif; font-size:16px; font-weight:700; letter-spacing:-.025em; }
.delivery-hero p { max-width:760px; margin:0; color:#718097; font-size:12px; line-height:1.7; }
.delivery-status { min-width:190px; padding:8px 0 8px 20px; border-left:1px solid #dfe5ec; color:#2563EB; font-size:11px; font-weight:700; }
.delivery-status i { display:inline-block; width:7px; height:7px; margin-right:7px; border-radius:50%; background:#16A34A; box-shadow:0 0 0 4px rgba(93,121,101,.1); }
.delivery-status small { display:block; margin:8px 0 0 14px; color:#8290a1; font-size:10.5px; font-weight:500; }
.delivery-grid { display:grid; grid-template-columns:minmax(0,1.05fr) minmax(360px,.95fr); gap:56px; max-width:1180px; margin:0 auto; }
.delivery-section { border-top:1px solid #dfe5ec; }
.delivery-section header { display:flex; align-items:baseline; justify-content:space-between; gap:14px; padding:16px 0 10px; }
.delivery-section h2 { margin:0; color:#111827; font-size:16px; }
.delivery-section header > span { color:#8795a8; font-size:10px; }
.harness-row { display:flex; align-items:center; gap:13px; padding:15px 0; border-top:1px solid #edf0f4; }
.harness-row > b { display:grid; place-items:center; width:26px; height:26px; border-radius:7px; background:#eef5f1; color:#2563EB; font-size:13px; }
.harness-row > span { min-width:0; flex:1; }.harness-row strong,.harness-row small { display:block; }.harness-row strong { color:#111827; font-size:12px; }.harness-row small { margin-top:4px; color:#7a8799; font-size:10px; }.harness-row em { color:#9ca3af; font-size:10px; font-style:normal; font-weight:650; }
.harness-honest-note { margin:0 0 4px; color:#9ca3af; font-size:11px; }
.delivery-assets { display:grid; grid-template-columns:repeat(4,1fr); border-top:1px solid #edf0f4; border-bottom:1px solid #edf0f4; }
.delivery-assets div { padding:14px 10px; border-right:1px solid #edf0f4; }.delivery-assets div:last-child { border-right:0; }.delivery-assets strong,.delivery-assets span { display:block; }.delivery-assets strong { color:#13978d; font-family:system-ui,sans-serif; font-size:22px; font-weight:500; }.delivery-assets span { margin-top:4px; color:#7a8799; font-size:10.5px; }
.delivery-actions { display:flex; justify-content:flex-end; gap:9px; margin-top:18px; }.delivery-note { display:block; margin-top:14px; color:#8795a8; font-size:10.5px; line-height:1.55; }
@media (max-width: 900px) { .delivery-hero { align-items:flex-start; flex-direction:column; }.delivery-status { width:100%; padding:12px 0 0; border-top:1px solid #dfe5ec; border-left:0; }.delivery-grid { grid-template-columns:1fr; gap:28px; } }
</style>
