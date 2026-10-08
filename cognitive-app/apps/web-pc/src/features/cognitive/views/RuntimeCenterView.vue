<template>
  <section class="runtime-page">
    <header class="page-head">
      <div><h1>运行中心</h1><p>只查看已发布版本的实际执行。每个 Journey 实例、判断和行动都保留版本与证据。</p></div>
      <router-link class="quiet-link" :to="{ name: 'CognitiveProjects' }">回到项目空间 →</router-link>
    </header>

    <section class="runtime-hero">
      <div><h2>{{ runtimeStatus }}</h2><p>{{ runtimeDescription }}</p></div>
      <div class="hero-metric"><strong>{{ tasks.length }}</strong><span>当前任务</span></div>
    </section>

    <section class="runtime-grid">
      <article class="runtime-card"><span class="card-label">JOURNEY 实例</span><strong>{{ activeTasks }}</strong><small>正在推进或等待人工处理</small></article>
      <article class="runtime-card"><span class="card-label">待人工确认</span><strong>{{ waitingTasks }}</strong><small>需要业务人员继续推进</small></article>
      <article class="runtime-card"><span class="card-label">已发布方案</span><strong>{{ releases.length }}</strong><small>来自资产仓库的不可变版本</small></article>
      <article class="runtime-card"><span class="card-label">报告产物</span><strong>{{ artifacts.length || '—' }}</strong><small>{{ artifacts.length ? '已登记的 HTML / PPT 产物' : '当前没有已归档的 HTML / PPT 产物' }}</small></article>
    </section>

    <section class="task-panel">
      <div class="panel-head"><div><h2>运行任务</h2></div><span class="panel-note">固定 Release · 可回放</span></div>
      <div v-if="loading" class="empty-state"><span class="empty-mark">…</span><strong>正在连接运行时</strong><p>读取已发布方案的任务和执行记录。</p></div>
      <div v-else-if="!tasks.length" class="empty-state"><span class="empty-mark">▷</span><strong>暂无运行任务</strong><p>先在资产仓库发布一个不可变版本，再从项目或外部系统触发 Journey。</p><router-link class="quiet-link" :to="{ name: 'CognitiveProjects' }">查看项目空间 →</router-link></div>
      <div v-else class="task-list">
        <article v-for="task in tasks" :key="task.task_id" class="task-row">
          <div class="task-status" :class="task.status">{{ statusLabel(task.status) }}</div>
          <div class="task-main"><strong>{{ task.title }}</strong><p>{{ task.task_id }} · {{ task.updated_at || '时间未知' }}</p></div>
          <div class="task-chain">{{ task.routing_chain?.length || 0 }} 个处理节点</div>
          <button class="task-action" type="button" @click="showTrace(task)">查看回放</button>
        </article>
      </div>
    </section>

    <section class="journey-runtime-panel">
      <div class="panel-head"><div><h2>项目 Journey 实例</h2></div><span class="panel-note">只读 · 状态来自项目事件</span></div>
      <div v-if="!workspaceJourneys.length" class="release-empty">暂无项目 Journey 事件。</div>
      <div v-else class="journey-runtime-list">
        <article v-for="item in workspaceJourneys" :key="item.workspace_id" class="journey-runtime-row">
          <div class="journey-runtime-main"><strong>{{ item.workspace_name }}</strong><p>{{ item.journey.journey_id }} · {{ item.journey.revision || '未绑定修订' }}</p></div>
          <div class="journey-runtime-stage"><b>{{ item.journey.stage_label }}</b><span><i :style="{ width: `${item.journey.progress}%` }" /></span></div>
          <div class="journey-runtime-evidence">{{ item.journey.events.length }} 条事件 / {{ item.journey.events.filter(event => event.evidence_ref).length }} 条证据</div>
          <span :class="['journey-runtime-state', item.journey.blocked.length ? 'blocked' : 'ready']">{{ item.journey.blocked.length ? '有阻塞' : '可推进' }}</span>
        </article>
      </div>
    </section>

    <section class="agent-panel">
      <div class="panel-head"><div><h2>运行 Agent</h2></div><span class="panel-note">绑定 Journey · Action 白名单 · 风险上限</span></div>
      <div v-if="!agentProfiles.length" class="release-empty">暂无 Agent 配置。可通过项目 API 创建，运行时会把 Agent 修订钉入运行记录。</div>
      <div v-else class="agent-list"><article v-for="group in agentProfiles" :key="group.workspace_id" class="agent-group"><strong>{{ group.workspace_name }}</strong><div v-for="profile in group.profiles" :key="profile.id" class="agent-row"><span class="agent-state" :class="profile.status">{{ profile.status === 'active' ? '启用' : profile.status }}</span><div class="agent-main"><b>{{ profile.name }}</b><small>{{ profile.id }} · {{ profile.model || '默认模型' }}</small></div><span class="agent-scope">{{ profile.allowed_action_ids?.length ? `${profile.allowed_action_ids.length} 个 Action` : 'Action 不限' }} · 风险 {{ profile.risk_ceiling }}</span></div></article></div>
    </section>

    <section class="release-panel">
      <div class="panel-head"><div><h2>发布版本</h2></div><span class="panel-note">资产仓库 → 运行中心</span></div>
      <div v-if="releaseLoading" class="release-loading">正在读取发布清单…</div>
      <div v-else-if="!releases.length" class="release-empty">暂无已发布版本。先在项目空间完成验证，再从资产仓库发布。</div>
      <div v-else class="release-list">
        <article v-for="release in releases" :key="`${release.workspace_id}:${release.release_id}`" class="release-row">
          <div class="release-main">
            <strong>{{ release.workspace_name || release.workspace_id }}</strong>
            <p>{{ release.release_id }} · {{ release.published_at || '发布时间未知' }}</p>
          </div>
          <span class="release-tag">{{ release.environment }}</span>
          <span class="release-meta">{{ release.revision || '未标注版本' }} · {{ release.candidate_count }} 个定义</span>
          <span class="release-repo">{{ release.repository_commit ? `Gitea ${release.repository_commit.slice(0, 8)}` : '本地 manifest' }}</span>
          <span v-if="deploymentFor(release)" class="release-deployed">已绑定 {{ deploymentFor(release)?.deployed_at || '' }}</span>
          <button class="task-action" type="button" :disabled="deployingRelease === release.release_id" @click="deployRelease(release)">{{ deployingRelease === release.release_id ? '绑定中…' : (deployedReleases[release.release_id] ? '已绑定运行' : '绑定运行') }}</button>
          <select v-if="agentsFor(release).length" v-model="selectedAgentByWorkspace[release.workspace_id]" class="agent-select" aria-label="选择运行 Agent"><option value="">默认运行</option><option v-for="profile in agentsFor(release)" :key="profile.id" :value="profile.id">{{ profile.name }}</option></select>
          <button class="task-action run-action" type="button" :disabled="runningRelease === release.release_id || !deployedReleases[release.release_id]" :title="deployedReleases[release.release_id] ? '按固定 Release 创建一次运行实例' : '先绑定运行环境'" @click="runRelease(release)">{{ runningRelease === release.release_id ? '运行中…' : '运行一次' }}</button>
          <button class="task-action" type="button" :disabled="shadowBusy === release.release_id" @click="shadowCompare(release)">{{ shadowBusy === release.release_id ? '对比中…' : '影子对比' }}</button>
          <button class="task-action" type="button" @click="openShadowBatch(release)">批量影子</button>
          <button class="task-action" type="button" :disabled="rollbackBusy === release.release_id" @click="rollbackRelease(release)">{{ rollbackBusy === release.release_id ? '回滚中…' : '回滚到此版本' }}</button>
          <button class="task-action" type="button" @click="feedbackRelease = feedbackRelease === release.release_id ? '' : release.release_id">反馈问题</button>
          <form v-if="feedbackRelease === release.release_id" class="feedback-form" @submit.prevent="submitFeedback(release)">
            <select v-model="feedbackCategory" aria-label="问题类型"><option value="rule">规则判断</option><option value="data">数据质量</option><option value="action">行动执行</option><option value="other">其他</option></select>
            <input v-model="feedbackDetail" required placeholder="描述运行中发现的问题" aria-label="问题描述">
            <button type="submit" class="task-action" :disabled="feedbackSubmitting">{{ feedbackSubmitting ? '提交中…' : '形成变更' }}</button>
          </form>
        </article>
      </div>
    </section>

    <section class="shadow-panel">
      <div class="panel-head"><div><h2>版本影子对比</h2></div><span class="panel-note">同一输入 · 只读双跑 · 不执行 Action</span></div>
      <div v-if="!shadowRuns.length" class="release-empty">选择一个发布版本执行“影子对比”，系统会把当前版本与同工程的上一版本并行评估。</div>
      <div v-else class="shadow-list"><article v-for="item in shadowRuns" :key="item.shadow_run_id" class="shadow-row"><div><strong>{{ item.workspace_id }}</strong><p>{{ item.baseline_release_id }} → {{ item.candidate_release_id }} · {{ item.created_at }}</p></div><span class="release-tag">{{ item.differences.filter(diff => diff.changed).length }} 项变化</span><span class="release-deployed">{{ item.read_only ? '只读证据已保存' : item.status }}</span></article></div>
      <form v-if="shadowBatchRelease" class="shadow-batch-form" @submit.prevent="runShadowBatch">
        <div><b>批量影子双跑</b><small>{{ shadowBatchRelease.workspace_name }} · 每行一个输入，最多 100 行</small></div>
        <textarea v-model="shadowBatchInputs" rows="3" placeholder="合同 C-001&#10;合同 C-002&#10;合同 C-003" aria-label="影子双跑样本"></textarea>
        <div class="shadow-batch-actions"><button class="task-action" type="button" @click="shadowBatchRelease = null">取消</button><button class="task-action run-action" type="submit" :disabled="shadowBatchBusy">{{ shadowBatchBusy ? '批量运行中…' : '运行样本' }}</button></div>
      </form>
      <div v-if="shadowBatches.length" class="shadow-batch-list"><article v-for="item in shadowBatches.slice(0, 5)" :key="item.batch_id" class="shadow-batch-row"><div><strong>{{ item.batch_id }}</strong><p>{{ item.baseline_release_id }} → {{ item.candidate_release_id }} · {{ item.created_at }}</p></div><span class="release-tag">{{ item.changed_sample_count }}/{{ item.sample_count }} 个样本有差异</span><button class="task-action" type="button" :disabled="shadowAssessmentBusy === item.batch_id" @click="assessShadowBatch(item)">{{ shadowAssessmentBusy === item.batch_id ? '评估中…' : '评估并回灌' }}</button><small v-if="assessmentFor(item.batch_id)" class="shadow-assessment-state">{{ assessmentFor(item.batch_id)?.status === 'threshold_exceeded' ? `超过阈值，已生成反馈 ${assessmentFor(item.batch_id)?.feedback_id || ''}` : '通过阈值' }}</small></article></div>
    </section>

    <section class="run-ledger-panel">
      <div class="panel-head"><div><h2>Release 运行记录</h2></div><span class="panel-note">固定版本 · Journey 事件 · 证据回放</span></div>
      <div v-if="runMessage" class="run-message" role="status">{{ runMessage }}</div>
      <div v-if="runsLoading" class="release-loading">正在读取运行实例…</div>
      <div v-else-if="!runs.length" class="release-empty">还没有通过固定 Release 创建的运行实例。先绑定一个发布版本，再点击“运行一次”。</div>
      <div v-else class="run-ledger-list">
        <article v-for="run in runs" :key="run.run_id" class="run-ledger-row">
          <div class="run-ledger-main"><strong>{{ run.workspace_name }}</strong><p>{{ run.run_id }} · {{ run.release_id }} · {{ run.environment }}</p></div>
          <div class="run-ledger-stage"><b>{{ run.journey_stage }}</b><span>{{ run.journey_state }}</span></div>
          <div class="run-ledger-evidence"><b>{{ run.evidence.length }}</b><small>条证据</small></div>
          <div class="run-ledger-evidence"><b>{{ run.events.length }}</b><small>个事件</small></div>
          <span class="run-ledger-status">{{ run.status === 'completed' ? '已完成' : run.status }}</span>
          <button class="task-action" type="button" @click="selectedRun = selectedRun?.run_id === run.run_id ? null : run">{{ selectedRun?.run_id === run.run_id ? '收起' : '查看证据' }}</button>
          <div v-if="selectedRun?.run_id === run.run_id" class="run-ledger-detail">
            <p>输入：{{ run.input || '未记录' }} · 运行者：{{ run.actor || '未记录' }}</p>
            <div v-for="evidence in run.evidence" :key="evidence.evidence_id" class="run-evidence-item"><span>{{ evidence.verified ? '✓' : '?' }}</span><div><strong>{{ evidence.summary }}</strong><small>{{ evidence.kind }} · {{ evidence.source_ref || '无来源引用' }}</small></div></div>
            <div v-for="proposal in run.action_proposals" :key="proposal.action_id" class="run-proposal-item"><span>行动提案</span><div><strong>{{ proposal.title }}</strong><small>{{ proposal.status }} · Guard {{ proposal.guard_status }} · {{ proposal.external_write ? '可能产生外部写入，未执行' : '只读' }}</small></div><div v-if="proposal.status === 'proposed'" class="proposal-actions"><button type="button" class="task-action run-action" :disabled="actionDecisionBusy === `${run.run_id}:${proposal.action_id}`" @click="decideAction(run, proposal.action_id, 'approve')">批准</button><button type="button" class="task-action" :disabled="actionDecisionBusy === `${run.run_id}:${proposal.action_id}`" @click="decideAction(run, proposal.action_id, 'reject')">拒绝</button></div><div v-else-if="proposal.status === 'approved_pending_execution'" class="proposal-actions"><button type="button" class="task-action run-action" :disabled="actionDecisionBusy === `${run.run_id}:${proposal.action_id}`" @click="executeAction(run, proposal.action_id)">执行</button></div></div>
            <div v-for="receipt in (run.action_receipts || [])" :key="receipt.receipt_id" class="run-evidence-item"><span>✓</span><div><strong>行动决策：{{ receipt.action_id }}</strong><small>{{ receipt.decision === 'approve' ? '已批准，等待受控执行' : '已拒绝' }} · {{ receipt.actor || '未记录' }}{{ receipt.note ? ` · ${receipt.note}` : '' }}</small></div></div>
            <div v-for="receipt in (run.execution_receipts || [])" :key="receipt.receipt_id" class="run-evidence-item"><span>{{ receipt.status === 'execution_succeeded' ? '✓' : '!' }}</span><div><strong>执行回执：{{ receipt.action_id }}</strong><small>{{ receipt.status }}{{ receipt.external_ref ? ` · ${receipt.external_ref}` : '' }}{{ receipt.error ? ` · ${receipt.error}` : '' }}</small></div></div>
          </div>
        </article>
      </div>
    </section>

    <section class="artifact-panel">
      <div class="panel-head"><div><h2>报告产物</h2></div><span class="panel-note">由外部渲染器登记</span></div>
      <div v-if="!artifacts.length" class="release-empty">暂无已登记产物。完成一次只读运行后会自动生成 HTML 回放；PPT 由专用渲染器完成后登记到同一 Release。</div>
      <div v-else class="artifact-list"><a v-for="artifact in artifacts" :key="artifact.artifact_id" class="artifact-row" :href="artifact.uri" target="_blank" rel="noreferrer"><span class="artifact-format">{{ artifact.format.toUpperCase() }}</span><span class="artifact-main"><b>{{ artifact.title }}</b><small>{{ artifact.release_id }} · {{ artifact.created_at }}</small></span><span class="artifact-open">打开 →</span></a></div>
    </section>

    <section v-if="trace" class="trace-panel">
      <div class="panel-head"><div><h2>{{ trace.task.title }} · 回放</h2></div><button class="task-action" type="button" @click="trace = null">关闭</button></div>
      <div class="trace-summary">运行标识：{{ trace.task.run_id || '未提供' }} · 规则留痕 {{ trace.rule_traces.length }} 条 · 行动留痕 {{ trace.action_logs.length }} 条</div>
      <div class="trace-columns">
        <div><strong>规则判断</strong><div v-if="!trace.rule_traces.length" class="trace-empty">暂无规则留痕</div><div v-for="item in trace.rule_traces" :key="item.trace_id" class="trace-item"><b>{{ item.rule_name || item.trace_id }}</b><span>{{ item.status || 'unknown' }} · {{ item.occurred_at || '时间未知' }}</span><small>{{ item.reason || '未记录说明' }}</small></div></div>
        <div><strong>行动回执</strong><div v-if="!trace.action_logs.length" class="trace-empty">暂无行动留痕</div><div v-for="item in trace.action_logs" :key="item.log_id" class="trace-item"><b>{{ item.action_name || item.log_id }}</b><span>{{ item.status || 'unknown' }} / {{ item.verdict || '未裁决' }}</span><small>{{ item.reason || item.occurred_at || '未记录说明' }}</small></div></div>
      </div>
    </section>

    <p v-if="traceMessage" class="trace-message">{{ traceMessage }}</p>
    <p class="boundary-note"><b>运行边界：</b>运行中心不编辑本体定义；发现问题后回到项目空间创建变更，经过验证中心后再发布新版本。</p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { assessFactoryWorkspaceShadowBatch, decideFactoryRuntimeAction, deployFactoryWorkspaceRelease, executeFactoryRuntimeAction, getFactoryRuntimeTrace, getFactoryWorkspaceJourney, listFactoryRuntimeTasks, listFactoryWorkspaceAgents, listFactoryWorkspaceArtifacts, listFactoryWorkspaceDeployments, listFactoryWorkspaceReleases, listFactoryWorkspaceRuns, listFactoryWorkspaceShadowBatches, listFactoryWorkspaceShadowRuns, listFactoryWorkspaces, rollbackFactoryWorkspaceRelease, runFactoryWorkspaceRelease, runFactoryWorkspaceShadow, runFactoryWorkspaceShadowBatch, submitFactoryRuntimeFeedback, type FactoryAgentProfile, type FactoryArtifactRecord, type FactoryDeploymentRecord, type FactoryReleaseRecord, type FactoryRuntimeRunRecord, type FactoryRuntimeTask, type FactoryRuntimeTrace, type FactoryShadowBatchAssessment, type FactoryShadowBatchRecord, type FactoryShadowRunRecord, type FactoryWorkspaceJourney } from '../api/factoryWorkspace.api'
import { BackendStateEnum } from '../types'

const tasks = ref<FactoryRuntimeTask[]>([])
const loading = ref(true)
const runtimeStatus = ref('等待运行数据')
const runtimeDescription = ref('当前没有可展示的生产运行实例。')
const traceMessage = ref('')
const trace = ref<FactoryRuntimeTrace | null>(null)
const releases = ref<FactoryReleaseRecord[]>([])
const releaseLoading = ref(true)
const deployingRelease = ref('')
const deployedReleases = ref<Record<string, boolean>>({})
const deployments = ref<FactoryDeploymentRecord[]>([])
const workspaceJourneys = ref<Array<{ workspace_id: string; workspace_name: string; journey: FactoryWorkspaceJourney }>>([])
const agentProfiles = ref<Array<{ workspace_id: string; workspace_name: string; profiles: FactoryAgentProfile[] }>>([])
const selectedAgentByWorkspace = ref<Record<string, string>>({})
const artifacts = ref<FactoryArtifactRecord[]>([])
const feedbackRelease = ref('')
const feedbackCategory = ref('rule')
const feedbackDetail = ref('')
const feedbackSubmitting = ref(false)
const runs = ref<FactoryRuntimeRunRecord[]>([])
const runsLoading = ref(true)
const runningRelease = ref('')
const selectedRun = ref<FactoryRuntimeRunRecord | null>(null)
const runMessage = ref('')
const actionDecisionBusy = ref('')
const shadowRuns = ref<FactoryShadowRunRecord[]>([])
const shadowBatches = ref<FactoryShadowBatchRecord[]>([])
const shadowBusy = ref('')
const shadowBatchBusy = ref(false)
const shadowBatchRelease = ref<FactoryReleaseRecord | null>(null)
const shadowBatchInputs = ref('')
const shadowAssessmentBusy = ref('')
const shadowAssessments = ref<Record<string, FactoryShadowBatchAssessment>>({})
const rollbackBusy = ref('')
const activeTasks = computed(() => tasks.value.filter(task => ['pending', 'processing', 'returned'].includes(task.status)).length)
const waitingTasks = computed(() => tasks.value.filter(task => task.status === 'pending' || task.status === 'returned').length)

onMounted(async () => {
  const [taskResult, workspaceResult] = await Promise.all([listFactoryRuntimeTasks(), listFactoryWorkspaces()])
  if (taskResult.state === BackendStateEnum.Ready && taskResult.data) {
    tasks.value = taskResult.data
    runtimeStatus.value = '运行数据已接入'
    runtimeDescription.value = '任务状态来自运行时接口，结果应始终绑定具体 Release。'
  }
  loading.value = false
  if (workspaceResult.state === BackendStateEnum.Ready && workspaceResult.data) {
    const journeyResults = await Promise.all(workspaceResult.data.map(async workspace => ({ workspace_id: workspace.id, workspace_name: workspace.name, result: await getFactoryWorkspaceJourney(workspace.id) })))
    workspaceJourneys.value = journeyResults.flatMap(item => item.result.state === BackendStateEnum.Ready && item.result.data ? [{ workspace_id: item.workspace_id, workspace_name: item.workspace_name, journey: item.result.data }] : [])
    const releaseResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceReleases(workspace.id)))
    releases.value = releaseResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : [])
    const deploymentResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceDeployments(workspace.id)))
    deployments.value = deploymentResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : [])
    for (const deployment of deployments.value) deployedReleases.value[deployment.release_id] = true
    const artifactResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceArtifacts(workspace.id)))
    artifacts.value = artifactResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : [])
    const runResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceRuns(workspace.id)))
    runs.value = runResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : []).sort((left, right) => right.created_at.localeCompare(left.created_at))
    const shadowResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceShadowRuns(workspace.id)))
    shadowRuns.value = shadowResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : []).sort((left, right) => right.created_at.localeCompare(left.created_at))
    const shadowBatchResults = await Promise.all(workspaceResult.data.map(workspace => listFactoryWorkspaceShadowBatches(workspace.id)))
    shadowBatches.value = shadowBatchResults.flatMap(result => result.state === BackendStateEnum.Ready && result.data ? result.data : []).sort((left, right) => right.created_at.localeCompare(left.created_at))
    const agentResults = await Promise.all(workspaceResult.data.map(async workspace => ({ workspace_id: workspace.id, workspace_name: workspace.name, result: await listFactoryWorkspaceAgents(workspace.id) })))
    agentProfiles.value = agentResults.flatMap(item => item.result.state === BackendStateEnum.Ready && item.result.data ? [{ workspace_id: item.workspace_id, workspace_name: item.workspace_name, profiles: item.result.data }] : [])
  }
  releaseLoading.value = false
  runsLoading.value = false
})

function statusLabel(status: string): string { return ({ pending: '待处理', processing: '处理中', returned: '已退回', completed: '已完成', failed: '失败' } as Record<string, string>)[status] || status }
async function showTrace(task: FactoryRuntimeTask): Promise<void> {
  traceMessage.value = ''
  const result = await getFactoryRuntimeTrace(task.task_id)
  if (result.state === BackendStateEnum.Ready && result.data) {
    trace.value = result.data
    return
  }
  traceMessage.value = `${task.task_id} 暂无可用的规则或行动留痕。`
}

function deploymentFor(release: FactoryReleaseRecord): FactoryDeploymentRecord | undefined {
  return deployments.value.find(item => item.release_id === release.release_id && item.environment === release.environment)
}

function agentsFor(release: FactoryReleaseRecord): FactoryAgentProfile[] {
  return agentProfiles.value.find(item => item.workspace_id === release.workspace_id)?.profiles.filter(profile => profile.status === 'active') || []
}

async function deployRelease(release: FactoryReleaseRecord): Promise<void> {
  if (deployingRelease.value) return
  deployingRelease.value = release.release_id
  const result = await deployFactoryWorkspaceRelease(release.workspace_id, release.release_id, release.environment || 'staging')
  if (result.state === BackendStateEnum.Ready && result.data) {
    deployedReleases.value = { ...deployedReleases.value, [release.release_id]: true }
    deployments.value = [...deployments.value.filter(item => !(item.environment === result.data!.environment && item.workspace_id === release.workspace_id)), { ...result.data, workspace_name: release.workspace_name }]
    traceMessage.value = `${release.release_id} 已绑定到 ${result.data.environment}；运行适配器可读取该绑定。`
  } else {
    traceMessage.value = `${release.release_id} 绑定运行失败：${result.message}`
  }
  deployingRelease.value = ''
}

async function runRelease(release: FactoryReleaseRecord): Promise<void> {
  if (runningRelease.value || !deployedReleases.value[release.release_id]) return
  runningRelease.value = release.release_id
  runMessage.value = ''
  const result = await runFactoryWorkspaceRelease(release.workspace_id, { release_id: release.release_id, environment: release.environment, input: `人工触发：${release.workspace_name}`, agent_id: selectedAgentByWorkspace.value[release.workspace_id] || undefined })
  if (result.state === BackendStateEnum.Ready && result.data) {
    runs.value = [result.data, ...runs.value.filter(item => item.run_id !== result.data!.run_id)]
    selectedRun.value = result.data
    const artifactResult = await listFactoryWorkspaceArtifacts(release.workspace_id)
    if (artifactResult.state === BackendStateEnum.Ready && artifactResult.data) artifacts.value = [...artifactResult.data]
    runMessage.value = `${result.data.run_id} 已完成；Action 仅形成受 Guard 控制的提案，没有执行外部写入。`
  } else {
    runMessage.value = `运行失败：${result.message}`
  }
  runningRelease.value = ''
}

function previousRelease(release: FactoryReleaseRecord): FactoryReleaseRecord | undefined {
  return releases.value.filter(item => item.workspace_id === release.workspace_id && item.release_id !== release.release_id).sort((left, right) => right.published_at.localeCompare(left.published_at)).find(item => item.published_at < release.published_at)
}

function assessmentFor(batchId: string): FactoryShadowBatchAssessment | undefined {
  return shadowAssessments.value[batchId]
}

async function shadowCompare(release: FactoryReleaseRecord): Promise<void> {
  const baseline = previousRelease(release)
  if (!baseline) { runMessage.value = '当前工程没有可比较的上一版本。'; return }
  shadowBusy.value = release.release_id
  const result = await runFactoryWorkspaceShadow(release.workspace_id, { baseline_release_id: baseline.release_id, candidate_release_id: release.release_id, environment: release.environment || 'staging', input: `影子对比：${release.workspace_name || release.workspace_id}` })
  if (result.state === BackendStateEnum.Ready && result.data) {
    shadowRuns.value = [result.data, ...shadowRuns.value.filter(item => item.shadow_run_id !== result.data!.shadow_run_id)]
    runMessage.value = `${result.data.shadow_run_id} 已完成；只读差异已写入证据链。`
  } else runMessage.value = `影子对比失败：${result.message}`
  shadowBusy.value = ''
}

function openShadowBatch(release: FactoryReleaseRecord): void {
  if (!previousRelease(release)) { runMessage.value = '当前工程没有可比较的上一版本。'; return }
  shadowBatchRelease.value = release
  shadowBatchInputs.value = `影子对比：${release.workspace_name || release.workspace_id}\n`
}

async function runShadowBatch(): Promise<void> {
  const release = shadowBatchRelease.value
  const baseline = release ? previousRelease(release) : undefined
  const inputs = shadowBatchInputs.value.split(/\r?\n/).map(item => item.trim()).filter(Boolean).slice(0, 100)
  if (!release || !baseline || !inputs.length || shadowBatchBusy.value) return
  shadowBatchBusy.value = true
  const result = await runFactoryWorkspaceShadowBatch(release.workspace_id, { baseline_release_id: baseline.release_id, candidate_release_id: release.release_id, environment: release.environment || 'staging', inputs, agent_id: selectedAgentByWorkspace.value[release.workspace_id] || undefined })
  if (result.state === BackendStateEnum.Ready && result.data) {
    shadowBatches.value = [result.data, ...shadowBatches.value.filter(item => item.batch_id !== result.data!.batch_id)]
    runMessage.value = `${result.data.batch_id} 已完成；${result.data.changed_sample_count}/${result.data.sample_count} 个样本出现差异。`
    shadowBatchRelease.value = null
  } else runMessage.value = `批量影子运行失败：${result.message}`
  shadowBatchBusy.value = false
}

async function assessShadowBatch(batch: FactoryShadowBatchRecord): Promise<void> {
  if (shadowAssessmentBusy.value) return
  shadowAssessmentBusy.value = batch.batch_id
  const result = await assessFactoryWorkspaceShadowBatch(batch.workspace_id, batch.batch_id, { max_changed_ratio: 0.05 })
  if (result.state === BackendStateEnum.Ready && result.data) {
    shadowAssessments.value = { ...shadowAssessments.value, [batch.batch_id]: result.data }
    runMessage.value = result.data.status === 'threshold_exceeded' ? `影子评估超过阈值，已回灌为反馈 ${result.data.feedback_id || '待处理'}` : '影子评估通过，未生成变更反馈。'
  } else runMessage.value = `影子评估失败：${result.message}`
  shadowAssessmentBusy.value = ''
}

async function rollbackRelease(release: FactoryReleaseRecord): Promise<void> {
  rollbackBusy.value = release.release_id
  const result = await rollbackFactoryWorkspaceRelease(release.workspace_id, release.release_id, release.environment || 'staging')
  if (result.state === BackendStateEnum.Ready && result.data) {
    deployments.value = [...deployments.value.filter(item => !(item.workspace_id === release.workspace_id && item.environment === result.data!.environment)), { workspace_id: release.workspace_id, workspace_name: release.workspace_name, release_id: result.data.release_id, environment: result.data.environment, manifest_environment: release.environment, status: 'ready', deployed_at: result.data.rolled_back_at }]
    deployedReleases.value = { ...deployedReleases.value, [release.release_id]: true }
    runMessage.value = `${result.data.environment} 已回滚到 ${result.data.release_id}；前一版本为 ${result.data.previous_release_id || '无'}`
  } else runMessage.value = `回滚失败：${result.message}`
  rollbackBusy.value = ''
}

async function decideAction(run: FactoryRuntimeRunRecord, actionId: string, decision: 'approve' | 'reject'): Promise<void> {
  const key = `${run.run_id}:${actionId}`
  if (actionDecisionBusy.value) return
  actionDecisionBusy.value = key
  const result = await decideFactoryRuntimeAction(run.workspace_id, run.run_id, actionId, { decision })
  if (result.state === BackendStateEnum.Ready && result.data) {
    const updated = result.data
    runs.value = runs.value.map(item => item.run_id === updated.run_id ? updated : item)
    selectedRun.value = updated
    runMessage.value = decision === 'approve' ? '行动已记录为批准，等待受控执行器产生真正回执。' : '行动已记录为拒绝，当前 Release 未被修改。'
  } else {
    runMessage.value = `行动决策失败：${result.message}`
  }
  actionDecisionBusy.value = ''
}

async function executeAction(run: FactoryRuntimeRunRecord, actionId: string): Promise<void> {
  const key = `${run.run_id}:${actionId}`
  if (actionDecisionBusy.value) return
  actionDecisionBusy.value = key
  const result = await executeFactoryRuntimeAction(run.workspace_id, run.run_id, actionId)
  if (result.state === BackendStateEnum.Ready && result.data) {
    runs.value = runs.value.map(item => item.run_id === result.data!.run_id ? result.data! : item)
    selectedRun.value = result.data
    runMessage.value = 'ResourceBinding 已返回执行回执。'
  } else {
    runMessage.value = `执行未完成：${result.message}`
  }
  actionDecisionBusy.value = ''
}

async function submitFeedback(release: FactoryReleaseRecord): Promise<void> {
  if (feedbackSubmitting.value) return
  feedbackSubmitting.value = true
  const result = await submitFactoryRuntimeFeedback(release.workspace_id, { release_id: release.release_id, category: feedbackCategory.value, detail: feedbackDetail.value })
  if (result.state === BackendStateEnum.Ready && result.data) {
    traceMessage.value = `问题已形成构建任务 ${result.data.build_task_id || result.data.feedback_id}，不会修改当前生产版本；回到项目空间继续处理。`
    feedbackDetail.value = ''
    feedbackRelease.value = ''
  } else {
    traceMessage.value = `问题反馈提交失败：${result.message}`
  }
  feedbackSubmitting.value = false
}
</script>

<style lang="scss" scoped>
.runtime-page { min-height:100vh; padding:30px 36px 56px; background:#f5f1eb; color:#111827; }.page-head,.runtime-hero,.runtime-grid,.task-panel,.boundary-note,.trace-message { max-width:1120px; margin-right:auto; margin-left:auto; }.page-head { display:flex; justify-content:space-between; align-items:flex-end; gap:24px; margin-bottom:22px; }.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.16em; } h1 { margin:7px 0 8px; font-family:system-ui,sans-serif; font-size:31px; }.page-head p { max-width:660px; margin:0; color:#6B7280; font-size:12px; line-height:1.7; }.quiet-link { color:#2563EB; font-size:11px; font-weight:700; text-decoration:none; }
.runtime-hero { display:flex; justify-content:space-between; align-items:center; gap:22px; padding:23px; border:1px solid #cfdde3; border-radius:9px; background:linear-gradient(115deg,#eef4f4,#FFFFFF 65%); }.runtime-hero h2 { margin:7px 0 5px; font-family:system-ui, sans-serif; font-size:22px; }.runtime-hero p { margin:0; color:#6B7280; font-size:11px; }.hero-metric { min-width:110px; padding-left:22px; border-left:1px solid #cfdde3; text-align:center; }.hero-metric strong { display:block; font-family:system-ui, sans-serif; font-size:34px; }.hero-metric span { color:#6B7280; font-size:10px; }
.runtime-grid { display:grid; grid-template-columns:repeat(4,1fr); gap:8px; margin-top:13px; }.runtime-card { padding:15px; border:1px solid #E5E7EB; border-radius:8px; background:rgba(255,255,255,.72); }.card-label { color:#9CA3AF; font-size:10.5px; font-weight:700; letter-spacing:.1em; }.runtime-card strong { display:block; margin:7px 0 4px; font-family:system-ui, sans-serif; font-size:24px; }.runtime-card small { color:#9CA3AF; font-size:10px; }
.task-panel { margin-top:14px; border:1px solid #E5E7EB; border-radius:9px; background:#fff; overflow:hidden; }.panel-head { display:flex; justify-content:space-between; align-items:flex-end; gap:16px; padding:20px 22px 15px; border-bottom:1px solid #E5E7EB; }.panel-head h2 { margin:6px 0 0; font-family:system-ui, sans-serif; font-size:20px; }.panel-note { color:#9CA3AF; font-size:10px; }.task-list { padding:4px 10px; }.task-row { display:flex; align-items:center; gap:12px; padding:15px 12px; border-bottom:1px solid #E5E7EB; }.task-status { min-width:54px; padding:5px 7px; border-radius:4px; background:#f3eee9; color:#6B7280; font-size:10.5px; font-weight:700; text-align:center; }.task-status.processing { background:#DCFCE7; color:#16A34A; }.task-status.failed { background:#f5e2dc; color:#DC2626; }.task-main { min-width:0; flex:1; }.task-main strong { font-size:12px; }.task-main p { margin:4px 0 0; color:#9CA3AF; font-size:10px; }.task-chain { color:#9CA3AF; font-size:10px; }.task-action { padding:7px 9px; border:1px solid #cfdde3; border-radius:5px; background:#fff; color:#2563EB; font-size:10px; font-weight:700; cursor:pointer; }.task-action:disabled { cursor:not-allowed; opacity:.48; }.run-action { border-color:#b8ceb9; color:#16A34A; }.empty-state { display:flex; flex-direction:column; align-items:center; justify-content:center; min-height:260px; padding:30px; text-align:center; }.empty-mark { display:grid; place-items:center; width:46px; height:46px; margin-bottom:10px; border:1px solid #cfdde3; border-radius:50%; color:#2563EB; font-size:20px; }.empty-state strong { font-family:system-ui, sans-serif; font-size:17px; }.empty-state p { max-width:350px; margin:8px 0 12px; color:#6B7280; font-size:11px; line-height:1.6; }.trace-message,.boundary-note { margin-top:12px; color:#6B7280; font-size:10px; line-height:1.6; }.trace-message { padding:10px 12px; border:1px solid #cfdde3; border-radius:6px; background:#F9FAFB; color:#2563EB; }
.journey-runtime-panel { max-width:1120px; margin:14px auto 0; border:1px solid #E5E7EB; border-radius:9px; background:#fff; overflow:hidden; }.journey-runtime-list { padding:4px 10px; }.journey-runtime-row { display:flex; align-items:center; gap:14px; padding:13px 12px; border-bottom:1px solid #E5E7EB; }.journey-runtime-row:last-child { border-bottom:0; }.journey-runtime-main { min-width:200px; flex:1; }.journey-runtime-main strong { font-size:12px; }.journey-runtime-main p { margin:4px 0 0; color:#9CA3AF; font-size:10px; }.journey-runtime-stage { width:170px; }.journey-runtime-stage b { display:block; color:#2563EB; font-size:10px; }.journey-runtime-stage span { display:block; height:4px; margin-top:6px; border-radius:4px; background:#E5E7EB; overflow:hidden; }.journey-runtime-stage i { display:block; height:100%; border-radius:4px; background:#16A34A; }.journey-runtime-evidence { color:#6B7280; font-size:10px; white-space:nowrap; }.journey-runtime-state { padding:4px 7px; border-radius:4px; font-size:10.5px; font-weight:700; }.journey-runtime-state.ready { background:#DCFCE7; color:#16A34A; }.journey-runtime-state.blocked { background:#f5e2dc; color:#DC2626; }.agent-panel { max-width:1120px; margin:14px auto 0; border:1px solid #d5dfd8; border-radius:9px; background:#fbfdfb; overflow:hidden; }.agent-list { padding:10px 22px 14px; }.agent-group { padding:8px 0; }.agent-group > strong { display:block; margin-bottom:6px; color:#2563EB; font-size:10px; }.agent-row { display:flex; align-items:center; gap:10px; padding:8px 0; border-top:1px solid #e6eee8; }.agent-state { min-width:34px; padding:4px 6px; border-radius:4px; font-size:10.5px; text-align:center; }.agent-state.active { background:#DCFCE7; color:#16A34A; }.agent-main { min-width:170px; flex:1; }.agent-main b,.agent-main small { display:block; }.agent-main b { font-size:11px; }.agent-main small,.agent-scope { color:#9CA3AF; font-size:10.5px; }.agent-select { max-width:130px; padding:6px 7px; border:1px solid #cfdde3; border-radius:5px; background:#fff; color:#2563EB; font-size:10px; }
.release-panel { max-width:1120px; margin:14px auto 0; border:1px solid #E5E7EB; border-radius:9px; background:#fff; overflow:hidden; }.release-loading,.release-empty { padding:28px 22px; color:#9CA3AF; font-size:11px; }.release-list { padding:4px 10px; }.release-row { display:flex; align-items:center; gap:12px; padding:14px 12px; border-bottom:1px solid #E5E7EB; }.release-row:last-child { border-bottom:0; }.release-main { min-width:220px; flex:1; }.release-main strong { font-size:12px; }.release-main p { margin:4px 0 0; color:#9CA3AF; font-size:10px; }.release-tag { padding:4px 7px; border-radius:4px; background:#DCFCE7; color:#16A34A; font-size:10.5px; font-weight:700; }.release-meta,.release-repo { color:#6B7280; font-size:10px; white-space:nowrap; }.release-repo { color:#2563EB; }.release-deployed { color:#16A34A; font-size:10px; white-space:nowrap; }
.artifact-panel { max-width:1120px; margin:14px auto 0; border:1px solid #E5E7EB; border-radius:9px; background:#fff; overflow:hidden; }.artifact-list { padding:4px 10px; }.artifact-row { display:flex; align-items:center; gap:12px; padding:13px 12px; border-bottom:1px solid #E5E7EB; color:#111827; text-decoration:none; }.artifact-row:last-child { border-bottom:0; }.artifact-format { min-width:38px; padding:5px 6px; border-radius:4px; background:#DCFCE7; color:#16A34A; font-size:10.5px; font-weight:700; text-align:center; }.artifact-main { min-width:0; flex:1; }.artifact-main b,.artifact-main small { display:block; }.artifact-main b { font-size:11px; }.artifact-main small { margin-top:4px; color:#9CA3AF; font-size:10.5px; }.artifact-open { color:#2563EB; font-size:10px; font-weight:700; }
.run-ledger-panel { max-width:1120px; margin:14px auto 0; border:1px solid #d5dfd8; border-radius:9px; background:#fbfdfb; overflow:hidden; }.run-ledger-list { padding:4px 10px; }.run-message { margin:12px 22px 0; padding:9px 11px; border:1px solid #cfdde3; border-radius:6px; background:#F9FAFB; color:#2563EB; font-size:10px; }.run-ledger-row { display:flex; align-items:center; flex-wrap:wrap; gap:14px; padding:14px 12px; border-bottom:1px solid #e6eee8; }.run-ledger-row:last-child { border-bottom:0; }.run-ledger-main { min-width:250px; flex:1; }.run-ledger-main strong { font-size:11px; }.run-ledger-main p { margin:4px 0 0; color:#9CA3AF; font:9px ui-monospace,SFMono-Regular,Menlo,monospace; }.run-ledger-stage b,.run-ledger-stage span,.run-ledger-evidence b,.run-ledger-evidence small { display:block; }.run-ledger-stage b { color:#16A34A; font-size:10px; }.run-ledger-stage span,.run-ledger-evidence small { margin-top:3px; color:#9CA3AF; font-size:10.5px; }.run-ledger-evidence { min-width:45px; text-align:center; }.run-ledger-evidence b { color:#111827; font:700 14px system-ui, sans-serif; }.run-ledger-status { padding:4px 7px; border-radius:4px; background:#DCFCE7; color:#16A34A; font-size:10.5px; font-weight:700; }.run-ledger-detail { flex-basis:100%; margin:3px 0 0; padding:11px 12px; border-left:3px solid #b8ceb9; background:#f4faf5; }.run-ledger-detail > p { margin:0 0 7px; color:#6B7280; font-size:10.5px; }.run-evidence-item,.run-proposal-item { display:flex; gap:8px; align-items:flex-start; padding:7px 0; border-top:1px solid #e0ebe2; }.run-evidence-item > span { color:#16A34A; font-weight:700; }.run-evidence-item strong,.run-evidence-item small,.run-proposal-item strong,.run-proposal-item small { display:block; }.run-evidence-item strong,.run-proposal-item strong { color:#111827; font-size:10px; }.run-evidence-item small,.run-proposal-item small { margin-top:3px; color:#6B7280; font-size:10.5px; }.run-proposal-item > span { min-width:58px; color:#2563EB; font-size:10.5px; font-weight:700; } .proposal-actions { display:flex; gap:5px; margin-left:auto; }
.feedback-form { display:flex; flex-basis:100%; gap:7px; margin:2px 0 0; padding:8px 0 0 0; border-top:1px solid #E5E7EB; }.feedback-form select,.feedback-form input { min-height:29px; border:1px solid #E5E7EB; border-radius:5px; background:#FFFFFF; color:#514a43; font:inherit; font-size:10px; padding:0 8px; }.feedback-form input { min-width:260px; flex:1; }
.shadow-batch-form { display:grid; grid-template-columns:1.1fr 2fr auto; gap:9px; align-items:center; margin:10px 0 0; padding:10px 12px; border-top:1px solid #d9e5e7; background:#F9FAFB; }.shadow-batch-form b,.shadow-batch-form small { display:block; }.shadow-batch-form b { color:#2563EB; font-size:10px; }.shadow-batch-form small { margin-top:3px; color:#9CA3AF; font-size:10.5px; }.shadow-batch-form textarea { min-height:54px; resize:vertical; padding:7px 8px; border:1px solid #cfdde3; border-radius:5px; background:#fff; color:#111827; font:10px/1.5 inherit; }.shadow-batch-actions { display:flex; gap:5px; }.shadow-batch-list { padding:4px 10px 10px; }.shadow-batch-row { display:flex; align-items:center; justify-content:space-between; gap:10px; padding:9px 12px; border-top:1px solid #E5E7EB; }.shadow-batch-row strong,.shadow-batch-row p { display:block; }.shadow-batch-row strong { color:#2563EB; font:10px ui-monospace,SFMono-Regular,Menlo,monospace; }.shadow-batch-row p { margin:3px 0 0; color:#9CA3AF; font-size:10.5px; }
.trace-panel { max-width:1120px; margin:14px auto 0; border:1px solid #cfdde3; border-radius:9px; background:#F9FAFB; overflow:hidden; }.trace-panel .panel-head { border-bottom-color:#d9e5e7; }.trace-summary { padding:12px 22px; border-bottom:1px solid #d9e5e7; color:#2563EB; font-size:10px; }.trace-columns { display:grid; grid-template-columns:1fr 1fr; gap:20px; padding:18px 22px 22px; }.trace-columns > div > strong { display:block; margin-bottom:9px; font-size:11px; }.trace-item { display:flex; flex-direction:column; gap:3px; padding:9px 0; border-bottom:1px solid #d9e5e7; }.trace-item b { font-size:11px; }.trace-item span,.trace-item small,.trace-empty { color:#6B7280; font-size:10px; }.trace-item small { line-height:1.5; }.trace-empty { padding:8px 0; }
@media (max-width:720px) { .runtime-page { padding:22px 16px 40px; }.page-head { align-items:flex-start; flex-direction:column; }.runtime-hero { align-items:flex-start; flex-direction:column; }.hero-metric { width:100%; padding:12px 0 0; border-top:1px solid #cfdde3; border-left:0; }.runtime-grid { grid-template-columns:1fr 1fr; }.task-row { align-items:flex-start; flex-wrap:wrap; }.task-main { flex-basis:calc(100% - 70px); }.task-chain { margin-left:66px; }.feedback-form,.shadow-batch-form { align-items:stretch; flex-direction:column; }.feedback-form input { min-width:0; }.shadow-batch-form { display:flex; }.shadow-batch-form textarea { width:100%; box-sizing:border-box; } }
</style>
