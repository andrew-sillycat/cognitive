<template>
  <section class="enterprise-library">
    <header class="library-head">
      <div class="title-block">

        <h1>资产仓库</h1>
        <p>查看企业语义资产的当前快照、来源和版本记录。</p>
        <div class="snapshot-line">
          <span class="snapshot-dot" aria-hidden="true" />
          <strong>{{ snapshot.domain || '当前运行快照' }}</strong>
          <span>@{{ snapshot.version || 'active' }}</span>
          <span class="snapshot-separator">·</span>
          <span>当前快照 · 可引用</span>
        </div>
      </div>
      <div class="head-actions">
        <button class="refresh-button" type="button" :disabled="loading" @click="loadLibrary">{{ loading ? '同步中…' : '刷新快照' }}</button>
      </div>
    </header>

    <div class="library-toolbar">
      <label class="search-box">
        <span aria-hidden="true">⌕</span>
        <input v-model="search" type="search" :placeholder="activeSection === 'assets' ? '搜索对象、关系或领域' : '搜索项目、版本或提交'" aria-label="搜索资产或版本" />
      </label>
      <label v-if="activeSection === 'assets' && activeKind === 'objects'" class="domain-select">
        <span>领域</span>
        <select v-model="domainFilter" aria-label="按领域筛选">
          <option value="all">全部领域</option>
          <option v-for="domain in domains" :key="domain.name" :value="domain.name">{{ domain.name }}</option>
        </select>
      </label>
      <div class="view-switch" aria-label="资产仓库视图">
        <button :class="{ active: activeSection === 'assets' }" type="button" @click="activeSection = 'assets'">语义资产</button>
        <button :class="{ active: activeSection === 'releases' }" type="button" @click="activeSection = 'releases'">版本历史</button>
      </div>
    </div>

    <div v-if="errorMessage && activeSection === 'assets'" class="library-alert" role="status">
      <span>!</span>
      <div><strong>资产快照暂时不可用</strong><small>{{ errorMessage }}</small></div>
      <button type="button" @click="loadLibrary">重试</button>
    </div>

    <section v-if="activeSection === 'assets'" class="metric-strip" aria-label="企业本体统计">
      <article v-for="metric in metrics" :key="metric.key" class="metric-card" :class="metric.tone">
        <span>{{ metric.label }}</span>
        <strong>{{ metric.value }}</strong>
        <small>{{ metric.note }}</small>
      </article>
    </section>

    <template v-if="activeSection === 'assets'">
    <section class="library-overview">
      <article class="panel domain-panel">
        <div class="panel-heading">
          <div><h2>企业知识域</h2></div>
          <span class="panel-count">{{ domains.length }} 个领域</span>
        </div>
        <div v-if="domains.length" class="domain-list">
          <button v-for="domain in domainPage.items" :key="domain.name" :class="['domain-row', { selected: domainFilter === domain.name }]" type="button" @click="domainFilter = domain.name">
            <span class="domain-name">{{ domain.name }}</span>
            <span class="domain-bar"><i :style="{ width: domainWidth(domain.entity_count) }" /></span>
            <b>{{ domain.entity_count }}</b>
          </button>
        </div>
        <div v-else class="empty-state">等待本体快照</div>
        <ListPagination v-bind="domainPage.controls" label="企业知识域分页" />
      </article>

      <article class="panel graph-panel">
        <div class="panel-heading">
          <div><h2>语义骨架</h2></div>
          <span class="graph-note">{{ graphLinks.length }} 条已声明关系</span>
        </div>
        <div v-if="graphNodes.length" class="graph-board">
          <svg viewBox="0 0 620 220" role="img" aria-label="企业本体关系预览">
            <defs><linearGradient id="library-link" x1="0" x2="1"><stop offset="0" stop-color="#b47d50" stop-opacity=".2" /><stop offset="1" stop-color="#16A34A" stop-opacity=".7" /></linearGradient></defs>
            <line v-for="link in graphLinks" :key="link.key" :x1="link.from.x" :y1="link.from.y" :x2="link.to.x" :y2="link.to.y" stroke="url(#library-link)" stroke-width="1.5" />
            <g v-for="node in graphNodes" :key="node.name" class="graph-node">
              <circle :cx="node.x" :cy="node.y" r="22" />
              <text :x="node.x" :y="node.y + 4" text-anchor="middle">{{ shortLabel(node.alias || node.name) }}</text>
              <text class="graph-node-meta" :x="node.x" :y="node.y + 39" text-anchor="middle">{{ node.name }}</text>
            </g>
          </svg>
          <p>查看当前快照中的对象和关系。</p>
        </div>
        <div v-else class="empty-state">暂无可预览的关系</div>
      </article>
    </section>

    </template>

    <section v-else class="panel release-panel">
      <div class="panel-heading registry-heading">
        <div><h2>版本与发布</h2></div>
        <span class="panel-count">{{ filteredReleases.length }} 个 Release</span>
      </div>
      <div class="release-intro">查看已发布版本、来源提交和运行环境。</div>
      <div v-if="releaseError" class="library-alert" role="alert"><div><strong>版本历史未完整加载</strong><small>{{ releaseError }}</small></div><button type="button" :disabled="loading" @click="loadLibrary">重试</button></div>
      <div v-if="loading" class="empty-state" role="status">正在读取版本历史…</div>
      <template v-else>
      <div v-if="releaseRows.length" class="compare-controls">
        <label>项目<select v-model="compareWorkspace"><option value="">选择项目</option><option v-for="project in releaseProjects" :key="project.id" :value="project.id">{{ project.name }}</option></select></label>
        <label>基线版本<select v-model="compareBase" :disabled="!compareWorkspace"><option value="">选择基线</option><option v-for="release in projectReleases" :key="release.release_id" :value="release.release_id">{{ release.revision }} · {{ release.release_id }}</option></select></label>
        <label>目标版本<select v-model="compareTarget" :disabled="!compareWorkspace"><option value="">当前草稿</option><option v-for="release in projectReleases" :key="release.release_id" :value="release.release_id">{{ release.revision }} · {{ release.release_id }}</option></select></label>
        <button class="refresh-button" type="button" :disabled="!compareBase || diffLoading" @click="compareVersions">{{ diffLoading ? '比较中…' : '比较定义' }}</button>
      </div>
      <p v-if="diffError" class="diff-error" role="alert">{{ diffError }}</p>
      <section v-if="versionDiff" class="version-diff" aria-label="版本语义差异">
        <p>{{ versionDiff.base_revision || versionDiff.base_release_id }} → {{ versionDiff.target_release_id ? versionDiff.revision : `当前草稿 ${versionDiff.revision}` }}：新增 {{ versionDiff.added }} · 修改 {{ versionDiff.changed }} · 移除 {{ versionDiff.removed }}</p>
        <details v-for="item in versionDiffPage.items" :key="item.id" class="diff-entry">
          <summary><span :class="['diff-status', item.status]">{{ item.status === 'added' ? '新增' : item.status === 'removed' ? '移除' : '修改' }}</span> {{ item.title || item.id }} <small>{{ item.kind }} · {{ item.id }}</small></summary>
          <p>{{ item.detail }}</p>
          <div class="diff-sides"><div><b>基线定义</b><pre>{{ item.before ? JSON.stringify(item.before, null, 2) : '此版本没有该定义' }}</pre></div><div><b>目标定义</b><pre>{{ item.after ? JSON.stringify(item.after, null, 2) : '此版本没有该定义' }}</pre></div></div>
        </details>
        <p v-if="!versionDiff.items.length">两个版本的定义相同。</p>
        <ListPagination v-bind="versionDiffPage.controls" label="版本差异分页" />
      </section>
      <div v-if="filteredReleases.length" class="release-list">
        <article v-for="release in releasePage.items" :key="`${release.workspace_id}-${release.release_id}`" class="release-row">
          <div class="release-main">
            <strong>{{ release.workspace_name }}</strong>
            <small>{{ release.release_id }} · revision {{ release.revision }}</small>
          </div>
          <div class="release-meta"><span>环境</span><b>{{ release.environment }}</b></div>
          <div class="release-meta"><span>候选定义</span><b>{{ release.candidate_count }}</b></div>
          <div class="release-meta"><span>发布</span><b>{{ formatDate(release.published_at) }}</b></div>
          <div class="release-commit" :title="release.repository_commit || '当前版本没有 Gitea 提交号'">
            <span>{{ release.repository_commit ? 'Gitea commit' : '本地 manifest' }}</span>
            <code>{{ release.repository_commit || release.digest.slice(0, 12) }}</code>
          </div>
        </article>
      </div>
      <div v-else-if="!releaseError" class="empty-state release-empty">{{ search ? '没有匹配的版本。' : '当前还没有已发布版本。' }}</div>
      <ListPagination v-bind="releasePage.controls" label="版本历史分页" />
      <section class="commit-history" aria-label="设计提交历史">
        <div class="commit-history-head"><div><h3>设计提交</h3><p>提交保存工作区草稿的语义检查点；只有通过验证和评审的 Release 才能部署运行。</p></div><span class="panel-count">{{ filteredCommits.length }} 个提交</span></div>
        <div v-if="commitRowsLoading" class="empty-state commit-empty" role="status">正在读取提交历史…</div>
        <div v-else-if="filteredCommits.length" class="commit-list">
          <article v-for="commit in commitPage.items" :key="`${commit.workspace_id}-${commit.commit_id}`" class="commit-row">
            <div class="commit-mark">●</div>
            <div class="commit-main"><strong>{{ commit.workspace_name }}</strong><small>{{ commit.commit_id }} · {{ commit.message }}</small></div>
            <div class="commit-meta"><span>分支</span><b>{{ commit.branch }}</b></div>
            <div class="commit-meta"><span>父提交</span><code>{{ commit.parent_commit_id || 'root' }}</code></div>
            <div class="commit-meta"><span>定义</span><b>{{ commit.candidate_count }}</b></div>
            <div class="commit-meta"><span>提交</span><b>{{ formatDate(commit.created_at) }}</b></div>
          </article>
        </div>
        <div v-else class="empty-state commit-empty">{{ search ? '没有匹配的设计提交。' : '当前还没有设计提交。' }}</div>
        <ListPagination v-bind="commitPage.controls" label="设计提交历史分页" />
        <div v-if="commitRows.length" class="compare-controls commit-compare-controls">
          <label>项目<select v-model="commitCompareWorkspace"><option value="">选择项目</option><option v-for="project in commitProjects" :key="project.id" :value="project.id">{{ project.name }}</option></select></label>
          <label>基线提交<select v-model="commitCompareBase" :disabled="!commitCompareWorkspace"><option value="">选择基线</option><option v-for="commit in projectCommits" :key="commit.commit_id" :value="commit.commit_id">{{ commit.revision }} · {{ commit.commit_id }}</option></select></label>
          <label>目标提交<select v-model="commitCompareTarget" :disabled="!commitCompareWorkspace"><option value="">选择目标</option><option v-for="commit in projectCommits" :key="commit.commit_id" :value="commit.commit_id">{{ commit.revision }} · {{ commit.commit_id }}</option></select></label>
          <button class="refresh-button" type="button" :disabled="!commitCompareBase || !commitCompareTarget || diffLoading" @click="compareCommits">{{ diffLoading ? '比较中…' : '比较提交' }}</button>
        </div>
        <section v-if="commitDiff" class="version-diff commit-diff" aria-label="设计提交语义差异">
          <p>{{ commitDiff.base_commit_id }} → {{ commitDiff.target_commit_id }}：新增 {{ commitDiff.added }} · 修改 {{ commitDiff.changed }} · 移除 {{ commitDiff.removed }}</p>
          <details v-for="item in commitDiffPage.items" :key="item.id" class="diff-entry">
            <summary><span :class="['diff-status', item.status]">{{ item.status === 'added' ? '新增' : item.status === 'removed' ? '移除' : '修改' }}</span> {{ item.title || item.id }} <small>{{ item.kind }} · {{ item.id }}</small></summary>
            <p>{{ item.detail }}</p>
            <div class="diff-sides"><div><b>基线提交</b><pre>{{ item.before ? JSON.stringify(item.before, null, 2) : '此提交没有该定义' }}</pre></div><div><b>目标提交</b><pre>{{ item.after ? JSON.stringify(item.after, null, 2) : '此提交没有该定义' }}</pre></div></div>
          </details>
          <p v-if="!commitDiff.items.length">两个设计提交的定义相同。</p>
          <ListPagination v-bind="commitDiffPage.controls" label="提交差异分页" />
        </section>
        <div v-if="commitRows.length" class="compare-controls merge-controls">
          <label>合并项目<select v-model="mergeWorkspace"><option value="">选择项目</option><option v-for="project in commitProjects" :key="project.id" :value="project.id">{{ project.name }}</option></select></label>
          <label>共同基线<select v-model="mergeBase" :disabled="!mergeWorkspace"><option value="">选择基线</option><option v-for="commit in mergeCommits" :key="commit.commit_id" :value="commit.commit_id">{{ commit.revision }} · {{ commit.commit_id }}</option></select></label>
          <label>我方提交<select v-model="mergeOurs" :disabled="!mergeWorkspace"><option value="">选择我方</option><option v-for="commit in mergeCommits" :key="commit.commit_id" :value="commit.commit_id">{{ commit.revision }} · {{ commit.commit_id }}</option></select></label>
          <label>对方提交<select v-model="mergeTheirs" :disabled="!mergeWorkspace"><option value="">选择对方</option><option v-for="commit in mergeCommits" :key="commit.commit_id" :value="commit.commit_id">{{ commit.revision }} · {{ commit.commit_id }}</option></select></label>
          <button class="refresh-button" type="button" :disabled="!mergeBase || !mergeOurs || !mergeTheirs || mergeLoading" @click="previewMerge">{{ mergeLoading ? '检查中…' : '检查合并' }}</button>
        </div>
        <section v-if="mergeResult" class="version-diff merge-result" aria-label="语义三方合并结果">
          <p><strong>{{ mergeResult.status === 'conflicted' ? '需要人工处理冲突' : '可以合并' }}</strong> · {{ mergeResult.merged_candidates?.length || 0 }} 个定义可合并</p>
          <div v-if="mergeResult.conflicts?.length" class="merge-conflicts">
            <article v-for="conflict in mergeResult.conflicts" :key="conflict.candidate_id" class="merge-conflict">
              <strong>{{ conflict.candidate_id }}</strong><span>{{ conflict.reason }}</span>
              <div class="diff-sides"><pre>{{ conflict.ours ? JSON.stringify(conflict.ours, null, 2) : '我方删除' }}</pre><pre>{{ conflict.theirs ? JSON.stringify(conflict.theirs, null, 2) : '对方删除' }}</pre></div>
            </article>
          </div>
          <p v-else>三方定义没有冲突。确认后可将合并结果写回当前项目草稿。</p>
          <button v-if="mergeResult.status === 'clean' && !mergeResult.applied" class="refresh-button" type="button" :disabled="mergeLoading" @click="applyMerge">应用到项目草稿</button>
          <span v-if="mergeResult.applied" class="merge-applied">已写入项目草稿 · {{ formatDate(mergeResult.applied_at || '') }}</span>
        </section>
      </section>
      </template>
    </section>

    <template v-if="activeSection === 'assets'">
    <section class="registry-layout">
      <article class="panel registry-panel">
        <div class="panel-heading registry-heading">
          <div><h2>{{ activeKind === 'objects' ? '对象定义' : '关系定义' }}</h2></div>
          <label class="domain-select">定义类型<select v-model="activeKind"><option value="objects">对象定义</option><option value="relations">关系定义</option></select></label>
          <span class="panel-count">{{ activeKind === 'objects' ? filteredEntities.length : filteredRelations.length }} 项</span>
        </div>
        <div v-if="loadedCount < definitionTotal" class="load-more">
          <span role="status">已加载 {{ loadedCount }} / {{ definitionTotal }} 项，筛选仅覆盖已加载内容。</span>
          <button type="button" class="refresh-button" :disabled="loading || loadingMore" @click="loadMore">{{ loadingMore ? '读取中…' : '继续加载' }}</button>
          <span v-if="loadMoreError" role="alert">{{ loadMoreError }}</span>
        </div>
        <div v-if="activeKind === 'objects'" :key="'objects-' + entityPage.offset" class="asset-list">
          <button v-for="entity in entityPage.items" :key="entity.name" :class="['asset-row', { selected: selectedEntity?.name === entity.name }]" type="button" @click="selectEntity(entity)">
            <span class="asset-mark object-mark">O</span>
            <span class="asset-main"><strong>{{ entity.alias || entity.name }}</strong><small>{{ entity.name }} · {{ entity.domain_label || entity.domain }}</small></span>
            <span class="asset-stat"><b>{{ entity.property_count }}</b><small>属性</small></span>
            <span class="asset-stat"><b>{{ entity.relation_count }}</b><small>关系</small></span>
            <span :class="['lifecycle', lifecycleTone(entity.lifecycle_state)]">{{ entity.lifecycle_label || entity.lifecycle_state || '未声明' }}</span>
            <span class="asset-arrow">→</span>
          </button>
          <div v-if="!filteredEntities.length" class="empty-state">没有匹配的对象定义</div>
        </div>
        <div v-else :key="'relations-' + relationPage.offset" class="asset-list">
          <button v-for="relation in relationPage.items" :key="relation.name" class="asset-row relation-row" type="button" @click="selectRelation(relation)">
            <span class="asset-mark relation-mark">R</span>
            <span class="asset-main"><strong>{{ relation.name }}</strong><small>{{ relation.source }} <i>→</i> {{ relation.target }}</small></span>
            <span class="relation-cardinality">{{ cardinalityLabel(relation.cardinality) }}</span>
            <span :class="['relation-mode', relation.discovery_mode]">{{ relation.discovery_mode_label }}</span>
            <span class="asset-arrow">→</span>
          </button>
          <div v-if="!filteredRelations.length" class="empty-state">没有匹配的关系定义</div>
        </div>
        <ListPagination v-if="activeKind === 'objects'" v-bind="entityPage.controls" label="对象定义分页" />
        <ListPagination v-else v-bind="relationPage.controls" label="关系定义分页" />
      </article>

      <aside class="panel detail-panel">
        <template v-if="selectedEntity">
          <div class="detail-kicker"><span class="asset-mark object-mark">O</span><span>OBJECT DEFINITION</span><button type="button" aria-label="关闭对象详情" @click="clearDetail">×</button></div>
          <h2>{{ selectedEntity.alias || selectedEntity.name }}</h2>
          <code>{{ selectedEntity.name }}</code>
          <div class="detail-badges"><span>{{ selectedEntity.domain_label || selectedEntity.domain }}</span><span :class="lifecycleTone(selectedEntity.lifecycle_state)">{{ selectedEntity.lifecycle_label || selectedEntity.lifecycle_state || '未声明' }}</span></div>
          <div class="detail-section"><span class="detail-label">资产摘要</span><p>{{ selectedEntity.source_summary || '该对象已进入企业本体快照，尚未绑定来源摘要。' }}</p></div>
          <div v-if="detailLoading" class="detail-loading">读取对象细节…</div>
          <template v-else-if="detail">
            <div class="detail-section">
              <span class="detail-label">属性（{{ detail.properties.length }}）</span>
              <div class="property-chips"><span v-for="property in propertyPage.items" :key="property.key">{{ property.label || property.key }}</span></div>
              <ListPagination v-bind="propertyPage.controls" label="对象属性分页" />
            </div>
            <div class="detail-section">
              <span class="detail-label">关联关系（{{ detail.relations.length }}）</span>
              <div class="detail-relations"><span v-for="relation in relatedPage.items" :key="relation.id">{{ relation.source_entity }} <i>→</i> {{ relation.target_entity }}</span></div>
              <ListPagination v-bind="relatedPage.controls" label="关联关系分页" />
            </div>
            <div class="detail-section">
              <span class="detail-label">数据来源绑定（{{ sourceBindings.length }}）</span>
              <div v-if="sourceBindings.length" class="binding-list"><div v-for="binding in bindingPage.items" :key="binding.key"><strong>{{ binding.descriptor.connector_ref }}</strong><small>{{ Object.keys(binding.field_map || {}).length }} 个字段映射</small><code v-if="binding.field_map">{{ formatFieldMap(binding.field_map) }}</code></div></div><p v-else>当前对象没有返回数据源绑定；可在数据中心继续建立字段到业务属性的映射。</p>
              <ListPagination v-bind="bindingPage.controls" label="数据来源绑定分页" />
            </div>
          </template>
          <router-link class="detail-entry" :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery($route.query), type: selectedEntity.name } }">查看完整对象目录 <span>↗</span></router-link>
        </template>
        <template v-else-if="selectedRelation">
          <div class="detail-kicker"><span class="asset-mark relation-mark">R</span><span>RELATION DEFINITION</span><button type="button" aria-label="关闭关系详情" @click="clearDetail">×</button></div>
          <h2>{{ selectedRelation.name }}</h2>
          <div class="relation-path"><strong>{{ selectedRelation.source }}</strong><span>→</span><strong>{{ selectedRelation.target }}</strong></div>
          <div class="detail-badges"><span>{{ cardinalityLabel(selectedRelation.cardinality) }}</span><span>{{ selectedRelation.discovery_mode_label }}</span></div>
          <div class="detail-section"><span class="detail-label">治理说明</span><p>{{ selectedRelation.discovery_mode === 'declared' ? '该关系由企业本体明确声明，可被方案直接引用。' : '该关系来自推断发现，需要在发布前由领域专家确认。' }}</p></div>
          <router-link class="detail-entry" :to="{ name: 'CognitiveBusinessMap', query: { page: 'relations' } }">进入关系目录 <span>↗</span></router-link>
        </template>
        <div v-else class="detail-empty"><span class="detail-orbit">◈</span><strong>选择一项资产</strong><p>查看定义、领域、属性、关系和来源摘要。</p></div>
      </aside>
    </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import { getBindings, getBusinessMapEntities, getBusinessMapRelations, getBusinessMapSummary, getObjectDetail } from '../api/businessMap.api'
import { getFactoryWorkspaceDiff, listFactoryWorkspaceCommits, listFactoryWorkspaceReleases, listFactoryWorkspaces, mergeFactoryWorkspaceCommits, type FactoryCommitRecord, type FactoryDiffResponse, type FactoryMergeResponse, type FactoryReleaseRecord } from '../api/factoryWorkspace.api'
import { getKnowledgeIntoGraphOntologyTypes } from '../api/knowledgeIntoGraph.api'
import { cardinalityLabel } from '../composables/relationDesign'
import type { BusinessMapEntityContract, BusinessMapRelationContract, BusinessMapSummaryContract, ObjectDetailContract, SourceBindingContract } from '../types'

const loading = ref(false)
const errorMessage = ref('')
const search = ref('')
const domainFilter = ref('all')
const activeKind = ref<'objects' | 'relations'>('objects')
const activeSection = ref<'assets' | 'releases'>('assets')
const summary = ref<BusinessMapSummaryContract | null>(null)
const entities = ref<BusinessMapEntityContract[]>([])
const relations = ref<BusinessMapRelationContract[]>([])
const snapshot = ref({ domain: '', version: '' })
const selectedEntity = ref<BusinessMapEntityContract | null>(null)
const selectedRelation = ref<BusinessMapRelationContract | null>(null)
const detail = ref<ObjectDetailContract | null>(null)
const detailLoading = ref(false)
const sourceBindings = ref<SourceBindingContract[]>([])
const releaseRows = ref<FactoryReleaseRecord[]>([])
const commitRows = ref<Array<FactoryCommitRecord & { workspace_name: string }>>([])
const commitRowsLoading = ref(false)
const releaseError = ref('')
const compareWorkspace = ref('')
const compareBase = ref('')
const compareTarget = ref('')
const versionDiff = ref<FactoryDiffResponse | null>(null)
const commitCompareWorkspace = ref('')
const commitCompareBase = ref('')
const commitCompareTarget = ref('')
const commitDiff = ref<FactoryDiffResponse | null>(null)
const mergeWorkspace = ref('')
const mergeBase = ref('')
const mergeOurs = ref('')
const mergeTheirs = ref('')
const mergeResult = ref<FactoryMergeResponse | null>(null)
const mergeLoading = ref(false)
const diffLoading = ref(false)
const diffError = ref('')
let diffRequestId = 0
const releaseProjects = computed(() => Array.from(new Map(releaseRows.value.map(row => [row.workspace_id, { id: row.workspace_id, name: row.workspace_name }])).values()))
const projectReleases = computed(() => releaseRows.value.filter(row => row.workspace_id === compareWorkspace.value))
const commitProjects = computed(() => Array.from(new Map(commitRows.value.map(row => [row.workspace_id, { id: row.workspace_id, name: row.workspace_name }])).values()))
const projectCommits = computed(() => commitRows.value.filter(row => row.workspace_id === commitCompareWorkspace.value))
const mergeCommits = computed(() => commitRows.value.filter(row => row.workspace_id === mergeWorkspace.value))
const filteredReleases = computed(() => {
  const token = search.value.trim().toLowerCase()
  return releaseRows.value.filter(row => !token || `${row.workspace_name} ${row.release_id} ${row.revision} ${row.repository_commit || ''}`.toLowerCase().includes(token))
})
const filteredCommits = computed(() => {
  const token = search.value.trim().toLowerCase()
  return commitRows.value.filter(row => !token || `${row.workspace_name} ${row.commit_id} ${row.branch} ${row.message} ${row.revision} ${row.repository_commit || ''}`.toLowerCase().includes(token))
})
watch(compareWorkspace, () => { compareBase.value = ''; compareTarget.value = '' }, { flush: 'sync' })
watch(commitCompareWorkspace, () => { commitCompareBase.value = ''; commitCompareTarget.value = '' }, { flush: 'sync' })
watch(mergeWorkspace, () => { mergeBase.value = ''; mergeOurs.value = ''; mergeTheirs.value = ''; mergeResult.value = null }, { flush: 'sync' })
watch([compareWorkspace, compareBase, compareTarget], () => {
  diffRequestId++
  versionDiff.value = null
  diffError.value = ''
  diffLoading.value = false
}, { flush: 'sync' })
watch([commitCompareWorkspace, commitCompareBase, commitCompareTarget], () => {
  commitDiff.value = null
  diffError.value = ''
}, { flush: 'sync' })

async function compareVersions(): Promise<void> {
  if (!compareWorkspace.value || !compareBase.value) return
  const requestId = ++diffRequestId
  diffLoading.value = true
  diffError.value = ''
  versionDiff.value = null
  const result = await getFactoryWorkspaceDiff(compareWorkspace.value, compareBase.value, compareTarget.value)
  if (requestId !== diffRequestId) return
  diffLoading.value = false
  if (result.state === 'ready' && result.data) versionDiff.value = result.data
  else diffError.value = result.message || '无法读取所选版本，请重试。'
}

async function compareCommits(): Promise<void> {
  if (!commitCompareWorkspace.value || !commitCompareBase.value || !commitCompareTarget.value || diffLoading.value) return
  diffLoading.value = true
  diffError.value = ''
  commitDiff.value = null
  const result = await getFactoryWorkspaceDiff(commitCompareWorkspace.value, '', '', commitCompareBase.value, commitCompareTarget.value)
  diffLoading.value = false
  if (result.state === 'ready' && result.data) commitDiff.value = result.data
  else diffError.value = result.message || '无法读取所选提交，请重试。'
}

async function previewMerge(): Promise<void> {
  if (!mergeWorkspace.value || !mergeBase.value || !mergeOurs.value || !mergeTheirs.value || mergeLoading.value) return
  mergeLoading.value = true
  mergeResult.value = null
  const result = await mergeFactoryWorkspaceCommits(mergeWorkspace.value, { base_commit_id: mergeBase.value, ours_commit_id: mergeOurs.value, theirs_commit_id: mergeTheirs.value })
  mergeLoading.value = false
  if (result.state === 'ready' && result.data) mergeResult.value = result.data
  else diffError.value = result.message || '无法检查语义合并，请重试。'
}

async function applyMerge(): Promise<void> {
  if (!mergeWorkspace.value || !mergeBase.value || !mergeOurs.value || !mergeTheirs.value || mergeLoading.value) return
  mergeLoading.value = true
  const result = await mergeFactoryWorkspaceCommits(mergeWorkspace.value, { base_commit_id: mergeBase.value, ours_commit_id: mergeOurs.value, theirs_commit_id: mergeTheirs.value, apply: true })
  mergeLoading.value = false
  if (result.state === 'ready' && result.data) mergeResult.value = result.data
  else diffError.value = result.message || '无法应用语义合并，请重试。'
}
let detailRequestId = 0

const domains = computed(() => summary.value?.domains ?? [])
const metrics = computed(() => [
  { key: 'objects', label: '对象定义', value: summary.value?.cards.find(card => card.key === 'entities')?.value ?? '—', note: '企业统一身份', tone: 'object' },
  { key: 'relations', label: '关系定义', value: summary.value?.cards.find(card => card.key === 'relations')?.value ?? '—', note: '跨对象语义连接', tone: 'relation' },
  { key: 'logic', label: '事理定义', value: summary.value?.cards.find(card => card.key === 'logic')?.value ?? '—', note: '判断与计算', tone: 'logic' },
  { key: 'actions', label: '行动定义', value: summary.value?.cards.find(card => card.key === 'actions')?.value ?? '—', note: '可授权业务动作', tone: 'action' }
])
const filteredEntities = computed(() => {
  const token = search.value.trim().toLowerCase()
  return entities.value.filter(entity => {
    const matchesDomain = domainFilter.value === 'all' || entity.domain === domainFilter.value
    const haystack = `${entity.name} ${entity.alias} ${entity.domain} ${entity.domain_label}`.toLowerCase()
    return matchesDomain && (!token || haystack.includes(token))
  })
})
const filteredRelations = computed(() => {
  const token = search.value.trim().toLowerCase()
  return relations.value.filter(relation => {
    const haystack = `${relation.name} ${relation.source} ${relation.target}`.toLowerCase()
    return !token || haystack.includes(token)
  })
})
const releasePage = useLocalList(() => filteredReleases.value, () => search.value)
const commitPage = useLocalList(() => filteredCommits.value, () => search.value)
const versionDiffPage = useLocalList(() => versionDiff.value?.items ?? [], () => versionDiff.value)
const commitDiffPage = useLocalList(() => commitDiff.value?.items ?? [], () => commitDiff.value)
const domainPage = useLocalList(() => domains.value, () => summary.value)
const entityPage = useLocalList(() => filteredEntities.value, () => [search.value, domainFilter.value])
const relationPage = useLocalList(() => filteredRelations.value, () => search.value)
const propertyPage = useLocalList(() => detail.value?.properties ?? [], () => selectedEntity.value)
const relatedPage = useLocalList(() => detail.value?.relations ?? [], () => selectedEntity.value)
const bindingPage = useLocalList(() => sourceBindings.value, () => selectedEntity.value)

const graphNodes = computed(() => {
  const positions = [{ x: 90, y: 88 }, { x: 230, y: 45 }, { x: 390, y: 68 }, { x: 520, y: 45 }, { x: 190, y: 165 }, { x: 380, y: 170 }]
  return entities.value.slice(0, positions.length).map((entity, index) => ({ ...entity, ...positions[index]! }))
})
const graphLinks = computed(() => relations.value.map((relation, index) => {
  const from = graphNodes.value.find(node => node.alias === relation.source || node.name === relation.source)
  const to = graphNodes.value.find(node => node.alias === relation.target || node.name === relation.target)
  return from && to ? { key: `${relation.name}-${index}`, from, to } : null
}).filter((link): link is { key: string; from: typeof graphNodes.value[number]; to: typeof graphNodes.value[number] } => Boolean(link)).slice(0, 8))

function domainWidth(count: number): string {
  const max = Math.max(...domains.value.map(domain => domain.entity_count), 1)
  return `${Math.max(9, (count / max) * 100)}%`
}

function shortLabel(value: string): string {
  return value.length > 5 ? `${value.slice(0, 5)}…` : value
}

function lifecycleTone(value?: string): string {
  return value === 'active' ? 'active' : value === 'deprecated' ? 'deprecated' : 'experimental'
}

function formatDate(value: string): string {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
}

function formatFieldMap(fieldMap?: Record<string, string>): string {
  if (!fieldMap) return ''
  const pairs = Object.entries(fieldMap).slice(0, 3).map(([property, field]) => `${property} ← ${field}`)
  return pairs.join(' · ') || '已登记但暂无字段映射'
}

const entityTotal = ref(0)
const relationTotal = ref(0)
const definitionTotal = computed(() => activeKind.value === 'objects' ? entityTotal.value : relationTotal.value)
const loadedCount = computed(() => activeKind.value === 'objects' ? entities.value.length : relations.value.length)
const loadingMore = ref(false)
const loadMoreError = ref('')
let definitionRequestId = 0
function resetLoadMore() {
  definitionRequestId++
  loadingMore.value = false
  loadMoreError.value = ''
}
watch(activeKind, resetLoadMore, { flush: 'sync' })

async function loadMore() {
  if (loading.value || loadingMore.value || loadedCount.value >= definitionTotal.value) return
  const requestId = ++definitionRequestId
  const params = { offset: loadedCount.value, limit: 200 }
  loadingMore.value = true
  loadMoreError.value = ''
  const result = activeKind.value === 'objects'
    ? { kind: 'objects' as const, ...await getBusinessMapEntities(params) }
    : { kind: 'relations' as const, ...await getBusinessMapRelations(params) }
  if (requestId !== definitionRequestId) return
  loadingMore.value = false
  if (!result.data?.items.length || result.data.total !== definitionTotal.value) {
    loadMoreError.value = '未能继续读取定义，请刷新快照。'
  } else if (result.kind === 'objects') entities.value.push(...result.data.items)
  else relations.value.push(...result.data.items)
}

async function loadLibrary(): Promise<void> {
  if (loading.value) return
  resetLoadMore()
  loading.value = true
  errorMessage.value = ''
  releaseError.value = ''
  releaseRows.value = []
  commitRows.value = []
  commitRowsLoading.value = true
  compareWorkspace.value = ''
  commitCompareWorkspace.value = ''
  commitCompareBase.value = ''
  commitCompareTarget.value = ''
  commitDiff.value = null
  mergeWorkspace.value = ''
  mergeBase.value = ''
  mergeOurs.value = ''
  mergeTheirs.value = ''
  mergeResult.value = null
  const [summaryResult, entitiesResult, relationsResult, snapshotResult, workspacesResult] = await Promise.all([
    getBusinessMapSummary(),
    getBusinessMapEntities({ limit: 200 }),
    getBusinessMapRelations({ limit: 200 }),
    getKnowledgeIntoGraphOntologyTypes(),
    listFactoryWorkspaces()
  ])
  if (summaryResult.data) summary.value = summaryResult.data
  if (entitiesResult.data) {
    entities.value = entitiesResult.data.items
    entityTotal.value = entitiesResult.data.total
  }
  if (relationsResult.data) {
    relations.value = relationsResult.data.items
    relationTotal.value = relationsResult.data.total
  }
  if (snapshotResult.data) snapshot.value = snapshotResult.data.snapshot
  if (workspacesResult.data) {
    const [releaseResults, commitResults] = await Promise.all([
      Promise.all(workspacesResult.data.map(workspace => listFactoryWorkspaceReleases(workspace.id))),
      Promise.all(workspacesResult.data.map(workspace => listFactoryWorkspaceCommits(workspace.id)))
    ])
    releaseRows.value = releaseResults.flatMap((result, index) => result.data?.map(release => ({ ...release, workspace_name: release.workspace_name || workspacesResult.data![index]!.name })) ?? [])
      .sort((left, right) => right.published_at.localeCompare(left.published_at))
    commitRows.value = commitResults.flatMap((result, index) => result.data?.map(commit => ({ ...commit, workspace_name: workspacesResult.data![index]!.name })) ?? [])
      .sort((left, right) => right.created_at.localeCompare(left.created_at))
    const failures = releaseResults.flatMap((result, index) => result.state === 'ready' ? [] : [workspacesResult.data![index]!.name])
    if (failures.length) releaseError.value = `${failures.join('、')} 的版本读取失败；当前仅显示成功读取的项目。`
  } else {
    releaseError.value = workspacesResult.message || '无法读取项目列表。'
  }
  const failed = [summaryResult, entitiesResult, relationsResult].find(result => result.state !== 'ready')
  if (failed && !summary.value && !entities.value.length) errorMessage.value = failed.message || '后端没有返回可用的企业本体快照。'
  commitRowsLoading.value = false
  loading.value = false
}

async function selectEntity(entity: BusinessMapEntityContract): Promise<void> {
  const requestId = ++detailRequestId
  selectedRelation.value = null
  selectedEntity.value = entity
  detail.value = null
  sourceBindings.value = []
  detailLoading.value = true
  const [detailResult, bindingResult] = await Promise.all([getObjectDetail(entity.name), getBindings(entity.name)])
  if (requestId !== detailRequestId) return
  detail.value = detailResult.data
  sourceBindings.value = bindingResult.data ?? []
  detailLoading.value = false
}

function selectRelation(relation: BusinessMapRelationContract): void {
  detailRequestId += 1
  selectedEntity.value = null
  sourceBindings.value = []
  detail.value = null
  selectedRelation.value = relation
}

function clearDetail(): void {
  detailRequestId += 1
  selectedEntity.value = null
  selectedRelation.value = null
  sourceBindings.value = []
  detail.value = null
  detailLoading.value = false
}

onMounted(loadLibrary)
</script>

<style lang="scss" scoped>
.load-more { display:flex; align-items:center; gap:10px; flex-wrap:wrap; padding:8px 18px; color:var(--muted); font-size:12px; }
.compare-controls { display:flex; flex-wrap:wrap; align-items:flex-end; gap:12px; padding:18px; }
.compare-controls label { display:grid; flex:1 1 180px; gap:6px; min-width:0; color:var(--muted); font-size:12px; }
.compare-controls select { width:100%; padding:9px; border:1px solid var(--line); border-radius:6px; color:var(--ink); background:var(--panel); }
.version-diff { margin:0 18px 18px; padding:14px; border:1px solid var(--line); border-radius:8px; font-size:12px; }
.version-diff > p { color:var(--muted); line-height:1.6; }
.diff-entry { border-top:1px solid var(--line); padding:12px 0; }
.diff-entry summary { cursor:pointer; line-height:1.8; }
.diff-entry small { color:var(--muted); }
.diff-status { padding:3px 6px; border-radius:4px; background:#FEF3C7; color:#855424; }
.diff-status.added { background:#DCFCE7; color:#41664c; }.diff-status.removed { background:#f9e6e3; color:#994c43; }
.diff-sides { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:12px; }
.diff-sides pre { max-height:360px; overflow:auto; padding:12px; border-radius:6px; background:#f4f1ec; font-size:11px; white-space:pre-wrap; overflow-wrap:anywhere; }
.diff-error { margin:14px 18px; color:#994c43; font-size:12px; }
@media (max-width:620px) { .diff-sides { grid-template-columns:1fr; } }
.enterprise-library { min-height:100vh; padding:28px clamp(20px,4vw,58px) 56px; color:var(--ink); }
.eyebrow { color:var(--graph); font-size:10.5px; font-weight:700; letter-spacing:.14em; }
.library-head { display:flex; align-items:flex-end; justify-content:space-between; gap:30px; padding:27px 30px; border:1px solid #E5E7EB; border-radius:12px; background:linear-gradient(118deg,#FFFFFF 0%,#f6ede4 74%,#edf2ef 100%); box-shadow:0 14px 32px rgba(70,47,29,.06); }
.title-block { max-width:760px; }.title-block h1 { margin:8px 0 9px; font:700 clamp(29px,3.4vw,43px)/1.1 system-ui,sans-serif; letter-spacing:-.045em; }.title-block p { max-width:700px; margin:0; color:var(--muted); font-size:12px; line-height:1.75; }.snapshot-line { display:flex; align-items:center; gap:8px; margin-top:18px; color:var(--faint); font-size:10px; }.snapshot-line strong { color:var(--ink); }.snapshot-dot { width:7px; height:7px; border-radius:50%; background:var(--green); box-shadow:0 0 0 4px rgba(93,121,101,.13); }.snapshot-separator { color:#cfbbaa; }.head-actions { display:flex; align-items:center; gap:9px; flex:0 0 auto; }.refresh-button { display:inline-flex; align-items:center; gap:8px; min-height:35px; padding:9px 12px; border-radius:7px; font-size:10px; font-weight:700; text-decoration:none; }.refresh-button { border:1px solid #E5E7EB; background:#FFFFFF; color:#2563EB; cursor:pointer; }.refresh-button:disabled { cursor:wait; opacity:.6; }
.library-toolbar { display:flex; align-items:center; gap:10px; margin:16px 0 12px; }.search-box { display:flex; align-items:center; gap:8px; flex:1; min-height:36px; padding:0 12px; border:1px solid var(--line); border-radius:7px; background:rgba(255,255,255,.78); color:var(--graph); }.search-box input { width:100%; border:0; outline:0; background:transparent; color:var(--ink); font-size:11px; }.domain-select { display:flex; align-items:center; gap:7px; min-height:36px; padding:0 10px; border:1px solid var(--line); border-radius:7px; background:rgba(255,255,255,.78); color:var(--faint); font-size:10px; }.domain-select select { border:0; outline:0; background:transparent; color:var(--ink); font-size:10px; }.view-switch { display:flex; padding:3px; border:1px solid var(--line); border-radius:7px; background:#E5E7EB; }.view-switch button { min-height:29px; padding:0 10px; border:0; border-radius:5px; background:transparent; color:var(--muted); font-size:10px; font-weight:700; cursor:pointer; }.view-switch button.active { background:#FFFFFF; color:var(--graph); box-shadow:0 2px 5px rgba(70,47,29,.08); }
.library-alert { display:flex; align-items:center; gap:10px; margin:0 0 12px; padding:10px 13px; border:1px solid #e2c3b8; border-radius:7px; background:#fff4f0; color:#9b5548; }.library-alert > span { display:grid; place-items:center; width:20px; height:20px; border-radius:50%; background:#f0d6cd; font-weight:700; }.library-alert div { flex:1; }.library-alert strong,.library-alert small { display:block; }.library-alert strong { font-size:10px; }.library-alert small { margin-top:3px; font-size:10.5px; }.library-alert button { border:0; background:transparent; color:#9b5548; font-size:10px; font-weight:700; cursor:pointer; }
.metric-strip { display:grid; grid-template-columns:repeat(4,1fr); gap:10px; margin-bottom:16px; }.metric-card { padding:14px 15px; border:1px solid var(--line); border-top:3px solid var(--graph); border-radius:8px; background:rgba(255,255,255,.78); }.metric-card.relation { border-top-color:#8b6380; }.metric-card.logic { border-top-color:#8a7848; }.metric-card.action { border-top-color:#2563EB; }.metric-card span,.metric-card small { display:block; color:var(--faint); font-size:10.5px; }.metric-card strong { display:block; margin:4px 0 3px; font:700 24px system-ui,sans-serif; }.metric-card small { color:var(--muted); }
.library-overview,.registry-layout { display:grid; grid-template-columns:minmax(240px,.78fr) minmax(0,1.45fr); gap:13px; margin-bottom:16px; }.panel { border:1px solid var(--line); border-radius:9px; background:rgba(255,255,255,.8); overflow:hidden; }.panel-heading { display:flex; align-items:flex-end; justify-content:space-between; gap:15px; padding:17px 18px 13px; border-bottom:1px solid var(--line); }.panel-heading h2 { margin:5px 0 0; font:700 20px system-ui,sans-serif; }.panel-count,.graph-note { color:var(--faint); font-size:10.5px; }.domain-list { padding:10px 18px 13px; }.domain-row { display:grid; grid-template-columns:minmax(0,1fr) 1.2fr 27px; align-items:center; gap:9px; width:100%; padding:10px 0; border:0; border-bottom:1px solid #F3F4F6; background:transparent; color:var(--muted); text-align:left; cursor:pointer; }.domain-row:last-child { border-bottom:0; }.domain-row.selected .domain-name { color:var(--graph); font-weight:700; }.domain-name { overflow:hidden; font-size:10px; text-overflow:ellipsis; white-space:nowrap; }.domain-bar { height:4px; border-radius:4px; background:#E5E7EB; overflow:hidden; }.domain-bar i { display:block; height:100%; border-radius:4px; background:linear-gradient(90deg,#d0a27a,var(--graph)); }.domain-row b { color:var(--ink); font:700 13px system-ui,sans-serif; text-align:right; }.graph-board { padding:9px 18px 15px; }.graph-board svg { display:block; width:100%; height:auto; min-height:190px; border-radius:7px; background:linear-gradient(135deg,#fbf8f3,#f1f5f1); }.graph-node circle { fill:#FFFFFF; stroke:#c6966e; stroke-width:1.4; }.graph-node text { fill:var(--ink); font-size:10.5px; font-weight:700; }.graph-node .graph-node-meta { fill:var(--faint); font-family:ui-monospace,SFMono-Regular,Menlo,monospace; font-size:7px; font-weight:500; }.graph-board p { margin:9px 0 0; color:var(--faint); font-size:10.5px; line-height:1.5; }.empty-state { display:grid; place-items:center; min-height:120px; color:var(--faint); font-size:10px; }
.registry-layout { grid-template-columns:minmax(0,1.45fr) minmax(280px,.75fr); align-items:start; }.asset-list { max-height:470px; overflow:auto; }.asset-row { display:grid; grid-template-columns:30px minmax(0,1fr) 42px 42px 57px 18px; align-items:center; gap:10px; width:100%; padding:12px 18px; border:0; border-bottom:1px solid #F3F4F6; background:transparent; color:inherit; text-align:left; cursor:pointer; }.asset-row:hover,.asset-row.selected { background:#F9FAFB; }.asset-mark { display:grid; place-items:center; width:25px; height:25px; border-radius:7px; font:900 10px ui-monospace,SFMono-Regular,Menlo,monospace; }.object-mark { background:#EFF6FF; color:var(--graph); }.relation-mark { background:#EFF6FF; color:var(--blue); }.asset-main { min-width:0; }.asset-main strong,.asset-main small { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.asset-main strong { font-size:11px; }.asset-main small { margin-top:3px; color:var(--faint); font:9px ui-monospace,SFMono-Regular,Menlo,monospace; }.asset-stat { text-align:right; }.asset-stat b,.asset-stat small { display:block; }.asset-stat b { font:700 14px system-ui,sans-serif; }.asset-stat small { color:var(--faint); font-size:10px; }.lifecycle,.relation-mode,.relation-cardinality { overflow:hidden; padding:4px 5px; border-radius:4px; font-size:10px; text-align:center; text-overflow:ellipsis; white-space:nowrap; }.lifecycle.active { background:#DCFCE7; color:#55725e; }.lifecycle.experimental { background:#FEF3C7; color:#99643f; }.lifecycle.deprecated { background:#eeeae6; color:#888078; }.relation-row { grid-template-columns:30px minmax(0,1fr) 82px 62px 18px; }.relation-cardinality { color:var(--muted); background:#f2eee9; }.relation-mode.declared { color:#55725e; background:#DCFCE7; }.relation-mode.learned { color:#946740; background:#FEF3C7; }.asset-arrow { color:var(--graph); font-size:15px; text-align:right; }
.release-panel { margin-bottom:16px; }.release-intro { margin:0 18px; padding:13px 0; color:var(--muted); font-size:10px; line-height:1.65; border-bottom:1px solid var(--line); }.release-list { display:grid; }.release-row { display:grid; grid-template-columns:minmax(190px,1.4fr) 90px 90px 100px minmax(135px,.8fr); align-items:center; gap:14px; padding:14px 18px; border-bottom:1px solid #F3F4F6; }.release-row:last-child { border-bottom:0; }.release-main { min-width:0; }.release-main strong,.release-main small { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.release-main strong { font-size:11px; }.release-main small { margin-top:4px; color:var(--faint); font:9px ui-monospace,SFMono-Regular,Menlo,monospace; }.release-meta span,.release-meta b { display:block; }.release-meta span { color:var(--faint); font-size:10px; }.release-meta b { margin-top:4px; color:var(--muted); font-size:10px; }.release-commit span,.release-commit code { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.release-commit span { color:var(--faint); font-size:10px; }.release-commit code { margin-top:4px; color:var(--muted); font:9px ui-monospace,SFMono-Regular,Menlo,monospace; }.release-empty { min-height:200px; }
.commit-history { margin:0 18px 18px; border-top:1px solid var(--line); }.commit-history-head { display:flex; align-items:flex-end; justify-content:space-between; gap:14px; padding:17px 0 12px; }.commit-history-head h3 { margin:5px 0 0; font:700 18px system-ui,sans-serif; }.commit-history-head p { margin:5px 0 0; color:var(--muted); font-size:10px; line-height:1.5; }.commit-list { display:grid; border-top:1px solid #F3F4F6; }.commit-row { display:grid; grid-template-columns:22px minmax(180px,1.4fr) 105px minmax(130px,1fr) 60px 95px; align-items:center; gap:12px; padding:12px 0; border-bottom:1px solid #F3F4F6; }.commit-mark { color:var(--graph); font-size:13px; }.commit-main { min-width:0; }.commit-main strong,.commit-main small,.commit-meta span,.commit-meta b,.commit-meta code { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.commit-main strong { font-size:10px; }.commit-main small { margin-top:3px; color:var(--muted); font-size:10.5px; }.commit-meta span { color:var(--faint); font-size:10px; }.commit-meta b,.commit-meta code { margin-top:3px; color:var(--muted); font-size:10.5px; }.commit-meta code { font-family:ui-monospace,SFMono-Regular,Menlo,monospace; }.commit-empty { min-height:100px; }.merge-controls { margin-top:12px; }.merge-result { margin-top:12px; }.merge-conflicts { display:grid; gap:8px; }.merge-conflict { padding:10px; border:1px solid #FECACA; background:#FEF2F2; }.merge-conflict strong { margin-right:8px; }.merge-conflict span { color:var(--muted); font-size:10px; }.merge-conflict .diff-sides { margin-top:8px; }.merge-conflict pre { min-height:48px; }.merge-applied { margin-left:10px; color:var(--graph); font-size:10px; }
.detail-panel { position:sticky; top:18px; min-height:360px; padding:18px; }.detail-kicker { display:flex; align-items:center; gap:8px; color:var(--faint); font:900 9px ui-monospace,SFMono-Regular,Menlo,monospace; letter-spacing:.06em; }.detail-kicker button { margin-left:auto; border:0; background:transparent; color:var(--faint); font-size:19px; cursor:pointer; }.detail-panel h2 { margin:17px 0 5px; font:700 16px system-ui,sans-serif; }.detail-panel code { color:var(--faint); font-size:10.5px; }.detail-badges { display:flex; gap:6px; margin-top:13px; }.detail-badges span { padding:5px 7px; border-radius:4px; background:#F3F4F6; color:var(--muted); font-size:10.5px; }.detail-badges .active { background:#DCFCE7; color:#55725e; }.detail-badges .experimental { background:#FEF3C7; color:#99643f; }.detail-section { margin-top:19px; padding-top:14px; border-top:1px solid var(--line); }.detail-label { display:block; color:var(--faint); font-size:10.5px; font-weight:700; letter-spacing:.06em; }.detail-section p { margin:7px 0 0; color:var(--muted); font-size:10px; line-height:1.65; }.property-chips { display:flex; flex-wrap:wrap; gap:5px; margin-top:8px; }.property-chips span { padding:4px 6px; border:1px solid #e2d8cd; border-radius:4px; background:#FFFFFF; color:var(--muted); font-size:10.5px; }.detail-relations { display:grid; gap:6px; margin-top:8px; color:var(--muted); font-size:10.5px; }.detail-relations i,.relation-path span { color:var(--graph); font-style:normal; }.detail-loading { margin-top:20px; color:var(--faint); font-size:10px; }.detail-entry { display:flex; justify-content:space-between; margin-top:23px; color:var(--graph); font-size:10px; font-weight:700; text-decoration:none; }.relation-path { display:flex; align-items:center; gap:8px; margin-top:18px; color:var(--muted); font-size:11px; }.detail-empty { display:flex; flex-direction:column; align-items:center; justify-content:center; min-height:325px; color:var(--faint); text-align:center; }.detail-orbit { display:grid; place-items:center; width:48px; height:48px; border:1px solid #d9c8b7; border-radius:50%; color:var(--graph); font-size:23px; }.detail-empty strong { margin-top:14px; color:var(--muted); font-size:12px; }.detail-empty p { max-width:180px; margin:6px 0 0; font-size:10px; line-height:1.6; }
@media (max-width:900px) { .library-head { align-items:flex-start; flex-direction:column; }.head-actions { width:100%; }.library-toolbar { flex-wrap:wrap; }.search-box { min-width:100%; }.library-overview,.registry-layout { grid-template-columns:1fr; }.release-row { grid-template-columns:minmax(0,1fr) 75px 75px; }.release-meta:nth-of-type(3),.release-commit { display:none; }.commit-row { grid-template-columns:22px minmax(0,1fr) 90px; }.commit-meta:nth-of-type(n+3) { display:none; }.detail-panel { position:static; }.metric-strip { grid-template-columns:repeat(2,1fr); } }
@media (max-width:620px) { .enterprise-library { padding:18px 14px 40px; }.library-head { padding:21px; }.snapshot-line { flex-wrap:wrap; }.metric-strip { grid-template-columns:1fr 1fr; }.asset-row { grid-template-columns:28px minmax(0,1fr) 18px; }.asset-stat,.lifecycle,.relation-cardinality,.relation-mode { display:none; }.relation-row { grid-template-columns:28px minmax(0,1fr) 18px; }.release-row { grid-template-columns:minmax(0,1fr); }.release-meta { display:none; } }
.binding-list { display:grid; gap:7px; margin-top:8px; }.binding-list > div { padding:8px; border:1px solid #e2d8cd; border-radius:5px; background:#FFFFFF; }.binding-list strong,.binding-list small,.binding-list code { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.binding-list strong { color:var(--ink); font-size:10.5px; }.binding-list small { margin-top:4px; color:var(--faint); font-size:10px; }.binding-list code { margin-top:4px; color:var(--muted); font-size:10px; }
</style>
