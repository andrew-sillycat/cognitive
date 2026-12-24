<template>
  <section class="verif-desk">
    <!-- 顶部：严肃核验门禁态势栏 -->
    <header class="desk-masthead">
      <div class="masthead-left">
        <div class="masthead-kicker">
          <span>PRUDENTIAL VERIFICATION DESK</span>
          <i>·</i>
          <code v-if="overview">{{ overview.domain }}@{{ overview.version }}</code>
          <code v-else>加载模型态势...</code>
          <span v-if="overview" :class="['risk-badge', riskClass]">
            {{ overview.risk_tier || 'UNSPECIFIED_TIER' }}
          </span>
        </div>
        <h1>核验作业空间与唯一提案写门禁工作台</h1>
        <p>
          案卷、收件原件、风险缺口单与受控变更提案物理隔离于独立作业空间，严禁污染客户商业图谱；领域真值仅允许经五锚点核验与异人复核（SoD）后单次授权落库。
        </p>
      </div>

      <div class="masthead-right">
        <div v-if="overview?.oidc_verified" class="oidc-identity-card">
          <span>已验签 OIDC 席位</span>
          <strong>{{ overview.caller_user_id }}</strong>
          <code>{{ overview.caller_tenant_id }} / {{ overview.caller_branch_org_id || 'no-org' }}</code>
        </div>

        <!-- M2 & M3: 仅在本地 Vite DEV 环境且非 OIDC 模式下才提供可选的开发演练沙盒开关，生产构建物理剔除 -->
        <div v-else-if="canUseDevSandbox" class="dev-sandbox-box">
          <div class="sandbox-toggle-row">
            <span class="persona-caption">DEV 本地门禁演练沙盒</span>
            <button type="button" class="sandbox-switch-btn" @click="toggleDevSandbox">
              {{ devSandboxOpen ? '收起沙盒' : '展开角色与门禁演练' }}
            </button>
          </div>
          <div v-if="devSandboxOpen" class="persona-buttons">
            <button
              v-for="p in SANDBOX_PERSONAS"
              :key="p.key"
              type="button"
              :class="['persona-btn', { active: activePersona?.key === p.key, warning: p.key === 'other_branch' }]"
              @click="switchPersona(p)"
            >
              <strong>{{ p.label }}</strong>
              <small>{{ p.roleBadge }}</small>
            </button>
          </div>
        </div>

        <div v-else-if="overview" class="oidc-identity-card">
          <span>当前网关会话席位</span>
          <strong>{{ overview.caller_user_id || '未注入用户身份' }}</strong>
          <code>{{ overview.caller_tenant_id || '-' }} / {{ overview.caller_branch_org_id || '-' }}</code>
        </div>
      </div>
    </header>

    <!-- 门禁实时状态条（Minor 3: 未加载完成时绝不显示反向结论） -->
    <div class="gate-strip">
      <template v-if="overview">
        <div class="gate-pill" :class="{ on: overview.requires_proposal_write_gate }">
          <span class="dot"></span>
          <span>
            唯一提案写门禁：
            <b>{{ overview.requires_proposal_write_gate ? '已物理锁死裸 CRUD' : '按包策略放行' }}</b>
          </span>
        </div>
        <div class="gate-pill" :class="{ on: overview.operational_spec.case_policy?.isolation_scope === 'branch_org' }">
          <span class="dot"></span>
          <span>隔离粒度：<b>{{ overview.operational_spec.case_policy?.isolation_scope || 'tenant' }}</b></span>
        </div>
        <div class="gate-pill" :class="{ on: overview.operational_spec.case_policy?.require_sod_reviewer }">
          <span class="dot"></span>
          <span>异人复核 SoD：<b>{{ overview.operational_spec.case_policy?.require_sod_reviewer ? '强制主管指派+独立审定' : '可选' }}</b></span>
        </div>
      </template>
      <div v-else class="gate-pill">
        <span class="dot"></span>
        <span>{{ overviewError ? `治理态势未就绪 (${overviewError})` : '正在读取本体核验治理态势...' }}</span>
      </div>

      <!-- M2: 仅在本地 DEV 且显式开启演练沙盒时展示探测与样板播种工具 -->
      <div v-if="canUseDevSandbox && devSandboxOpen" class="gate-actions">
        <button type="button" class="probe-btn" :disabled="probingGate" @click="runDirectWriteProbe">
          {{ probingGate ? '探测中...' : '⚡ 零副作用探测裸 /api/objects 门禁' }}
        </button>
        <button type="button" class="seed-btn" :disabled="seedingDemo" @click="confirmAndSeedDemoCase">
          {{ seedingDemo ? '正在写入本地开发库...' : '＋ 播种本地开发样板案卷' }}
        </button>
      </div>
    </div>

    <!-- 实时门禁审计回执通知条 -->
    <Transition name="fade">
      <div v-if="auditBanner" :class="['audit-banner', auditBanner.tone]" role="status">
        <div class="audit-banner-main">
          <span class="audit-code">{{ auditBanner.badge }}</span>
          <strong>{{ auditBanner.title }}</strong>
          <span>{{ auditBanner.detail }}</span>
        </div>
        <button type="button" class="audit-close" aria-label="关闭通知" @click="auditBanner = null">✕</button>
      </div>
    </Transition>

    <!-- 主体双栏工作区：左侧案卷账本 + 右侧尽调卷宗详情 -->
    <div class="desk-workspace">
      <!-- 左侧：尽调案卷账本 -->
      <aside class="case-ledger">
        <div class="ledger-head">
          <div>
            <span class="ledger-kicker">CASE LEDGER · 案卷账本</span>
            <h2>可见尽调案卷 ({{ filteredCases.length }})</h2>
          </div>
          <button type="button" class="btn-ink-sm" @click="openModal('createCase')">＋ 新建</button>
        </div>

        <div class="ledger-filter">
          <input v-model="caseSearch" type="search" aria-label="检索尽调案卷" placeholder="检索案卷号、标题或主体..." />
        </div>

        <div v-if="loadingCases" class="ledger-empty">正在读取案卷列表...</div>
        <div v-else-if="casesError" class="ledger-error">
          <strong>{{ errorHeading(casesErrorStatus) }}</strong>
          <p>{{ casesError }}</p>
        </div>
        <div v-else-if="!filteredCases.length" class="ledger-empty">
          <p>当前隔离域（<code>{{ currentBranchLabel }}</code>）暂无尽调案卷。</p>
          <small>点击右上角「＋ 新建」创建真实授信尽调案卷。</small>
        </div>

        <ul v-else class="case-list">
          <li
            v-for="item in filteredCases"
            :key="item.id"
            role="button"
            tabindex="0"
            :aria-current="selectedCaseId === item.id ? 'true' : undefined"
            :class="['case-row', { active: selectedCaseId === item.id, sealed: item.status === 'Sealed' }]"
            @click="selectCase(item.id)"
            @keydown.enter.prevent="selectCase(item.id)"
            @keydown.space.prevent="selectCase(item.id)"
          >
            <div class="case-row-top">
              <code>{{ item.id }}</code>
              <span :class="['case-status-tag', item.status.toLowerCase()]">{{ statusLabel(item.status) }}</span>
            </div>
            <div class="case-row-title">{{ item.title || '未命名尽调案卷' }}</div>
            <div class="case-row-meta">
              <span>主体: {{ item.subject_entity_id }}</span>
              <span>主办: {{ item.owner_actor_id }}</span>
            </div>
            <div v-if="item.reviewer_actor_id" class="case-row-reviewer">
              复核: <b>{{ item.reviewer_actor_id }}</b>
              <small v-if="item.reviewer_assigned_by">(由 {{ item.reviewer_assigned_by }} 指派)</small>
            </div>
          </li>
        </ul>
      </aside>

      <!-- 右侧：尽调卷宗主工作台 -->
      <main class="dossier-stage">
        <div v-if="loadingDossier" class="dossier-placeholder">正在加载案卷卷宗明细...</div>

        <div v-else-if="dossierError" :class="['dossier-denied', { notfound: dossierErrorStatus === 404 }]">
          <div class="denied-stamp">HTTP {{ dossierErrorStatus || 'ERR' }}</div>
          <h3>{{ errorHeading(dossierErrorStatus) }}</h3>
          <p>{{ dossierError }}</p>
          <small v-if="dossierErrorStatus === 403">
            当前席位所属机构 <code>{{ currentBranchLabel }}</code> 无权调阅或修改异支行案卷。
          </small>
        </div>

        <template v-else-if="dossier">
          <!-- 已封签案卷的不可篡改朱砂印鉴横幅 -->
          <div v-if="dossier.case.status === 'Sealed'" class="sealed-crimson-certificate">
            <div class="cert-stamp">已封签定稿 · SEALED</div>
            <div class="cert-body">
              <div class="cert-title">本尽调案卷已通过全部红线清零校验并永久只读锁定</div>
              <div class="cert-digest">
                <span>封签快照不可篡改摘要：</span>
                <code>{{ dossier.case.sealed_snapshot_digest }}</code>
              </div>
            </div>
            <div class="cert-time">{{ formatTime(dossier.case.sealed_at) }}</div>
          </div>

          <!-- 案卷抬头与五态进度流转 -->
          <section class="dossier-header-card">
            <div class="dh-top">
              <div>
                <div class="dh-meta-line">
                  <code>{{ dossier.case.id }}</code>
                  <span>·</span>
                  <span>支行机构: <b>{{ dossier.case.branch_org_id || 'tenant-wide' }}</b></span>
                  <span>·</span>
                  <span>主审对象: <code>{{ dossier.case.subject_entity_id }}</code></span>
                </div>
                <h2>{{ dossier.case.title || dossier.case.id }}</h2>
              </div>

              <div class="dh-actions">
                <button
                  v-if="dossier.case.status !== 'Sealed'"
                  type="button"
                  class="btn-outline-sm"
                  :disabled="busyAction !== null"
                  @click="openModal('assignReviewer')"
                >
                  ✎ 指派独立复核人
                </button>
                <button
                  v-for="nextSt in availableTransitions(dossier.case.status)"
                  :key="nextSt"
                  type="button"
                  class="btn-outline-sm"
                  :disabled="busyAction !== null"
                  @click="handleAdvanceStatus(nextSt)"
                >
                  {{ busyAction === `status:${nextSt}` ? '推进中...' : `流转至 ${statusLabel(nextSt)} ⟶` }}
                </button>
                <button
                  v-if="dossier.case.status !== 'Sealed'"
                  type="button"
                  class="btn-crimson-seal"
                  :disabled="!canCurrentCallerSeal || busyAction !== null"
                  @click="openModal('confirmSeal')"
                >
                  印 加盖不可篡改封签
                </button>
              </div>
            </div>

            <!-- 五态轨道 -->
            <div class="stage-track">
              <div
                v-for="st in CASE_STAGES"
                :key="st.key"
                :class="['stage-step', { current: dossier.case.status === st.key, passed: isStagePassed(dossier.case.status, st.key) }]"
              >
                <span class="step-index">{{ st.index }}</span>
                <span>{{ st.label }}</span>
              </div>
            </div>

            <!-- 职责分离与封签门禁三项红线仪 -->
            <div class="readiness-grid">
              <div class="sod-box">
                <div>
                  <small>主办客户经理 (Owner)</small>
                  <strong>{{ dossier.case.owner_actor_id }}</strong>
                </div>
                <span class="sod-divider">≠ SoD 异人分离 ≠</span>
                <div>
                  <small>独立复核审定人 (Reviewer)</small>
                  <strong :class="{ missing: !dossier.case.reviewer_actor_id }">
                    {{ dossier.case.reviewer_actor_id || '待主管指派' }}
                  </strong>
                  <em v-if="dossier.case.reviewer_assigned_by">指派人: {{ dossier.case.reviewer_assigned_by }}</em>
                </div>
              </div>

              <div class="seal-checklist">
                <div :class="['check-chip', { ok: dossier.seal_readiness.has_independent_reviewer }]">
                  <i>{{ dossier.seal_readiness.has_independent_reviewer ? '✓' : '✕' }}</i>
                  <span>独立复核人就位</span>
                </div>
                <div :class="['check-chip', { ok: dossier.seal_readiness.unresolved_blocking_issues === 0 }]">
                  <i>{{ dossier.seal_readiness.unresolved_blocking_issues === 0 ? '✓' : '✕' }}</i>
                  <span>阻断问题单清零 (未决 {{ dossier.seal_readiness.unresolved_blocking_issues }})</span>
                </div>
                <div :class="['check-chip', { ok: dossier.seal_readiness.inflight_proposals === 0 }]">
                  <i>{{ dossier.seal_readiness.inflight_proposals === 0 ? '✓' : '✕' }}</i>
                  <span>在途提案单清零 (未决 {{ dossier.seal_readiness.inflight_proposals }})</span>
                </div>
              </div>
            </div>

            <!-- Minor 6: 直接可见展示封签阻断原因（含当前操作席位是否为指派复核人提示） -->
            <div v-if="dossier.case.status !== 'Sealed' && visibleSealBlockers.length" class="seal-blockers-bar">
              <strong>封签前置条件待满足：</strong>
              <span>{{ visibleSealBlockers.join(' ； ') }}</span>
            </div>
          </section>

          <!-- 四大核心页签导航 -->
          <nav class="dossier-tabs" aria-label="尽调卷宗分项">
            <button
              type="button"
              :class="['d-tab', { active: activeTab === 'proposals' }]"
              @click="activeTab = 'proposals'"
            >
              受控变更提案单 (ChangeProposal)
              <span class="tab-badge">{{ dossier.proposals.length }}</span>
            </button>
            <button
              type="button"
              :class="['d-tab', { active: activeTab === 'issues' }]"
              @click="activeTab = 'issues'"
            >
              风险预警与缺口单 (IssueAlert)
              <span class="tab-badge" :class="{ warn: dossier.seal_readiness.unresolved_blocking_issues > 0 }">
                {{ dossier.issues.length }}
              </span>
            </button>
            <button
              type="button"
              :class="['d-tab', { active: activeTab === 'artifacts' }]"
              @click="activeTab = 'artifacts'"
            >
              收件文档原件库 (DocumentArtifact)
              <span class="tab-badge">{{ dossier.artifacts.length }}</span>
            </button>
            <button
              type="button"
              :class="['d-tab', { active: activeTab === 'metamodel' }]"
              @click="activeTab = 'metamodel'"
            >
              核验元模型与隔离契约
            </button>
          </nav>

          <!-- Tab 1: ChangeProposal 受控变更提案单 -->
          <section v-if="activeTab === 'proposals'" class="tab-panel">
            <div class="panel-toolbar">
              <div>
                <h3>唯一受控写门禁队列</h3>
                <p>提案审定通过后签发一次性原子绑定凭证 <code>ProposalWriteGrant</code> 穿过 ObjectGateway 写入领域库。</p>
              </div>
              <button
                v-if="dossier.case.status !== 'Sealed'"
                type="button"
                class="btn-ink-sm"
                :disabled="busyAction !== null"
                @click="openModal('submitProposal')"
              >
                ＋ 提交变更提案
              </button>
            </div>

            <div v-if="!dossier.proposals.length" class="panel-empty">
              暂无变更提案单。先在「收件文档原件库」登记证照原件，再提交带五锚点的受控变更提案。
            </div>

            <div v-else class="card-stack">
              <article
                v-for="prop in dossier.proposals"
                :key="prop.id"
                :class="['record-card', `st-${prop.status.toLowerCase()}`]"
              >
                <div class="rc-head">
                  <div class="rc-id-group">
                    <code>{{ prop.id }}</code>
                    <span class="target-pill">{{ prop.target_kind.toUpperCase() }} · {{ prop.target_type }}</span>
                    <span v-if="prop.blocking" class="blocking-pill">封签阻断项</span>
                  </div>
                  <span :class="['prop-status-badge', prop.status.toLowerCase()]">{{ prop.status }}</span>
                </div>

                <div class="rc-grid">
                  <div class="rc-diff-box">
                    <div class="box-caption">拟写入领域属性补丁 (PatchProps)</div>
                    <pre>{{ JSON.stringify({ identity: prop.identity_fields, patch: prop.patch_props, from: prop.relation_from_id, to: prop.relation_to_id }, null, 2) }}</pre>
                  </div>

                  <div class="rc-anchor-box">
                    <div class="box-caption">五锚点原文证据链 (SourceAnchor)</div>
                    <div v-if="prop.source_anchors?.length">
                      <div v-for="(anc, idx) in prop.source_anchors" :key="idx" class="anchor-item">
                        <div class="anc-meta">
                          <code>原件: {{ anc.artifact_id }}</code>
                          <span>{{ anc.page_or_sheet }}</span>
                          <span>{{ anc.region_or_cell }}</span>
                          <b :class="anc.readback_matched ? 'ok' : 'bad'">
                            {{ anc.readback_matched ? '✓ 回读100%吻合' : '✕ 回读未吻合' }}
                          </b>
                        </div>
                        <blockquote class="anc-quote">“{{ anc.raw_quote }}”</blockquote>
                        <div class="anc-hash">指纹: <code>{{ anc.content_hash }}</code></div>
                      </div>
                    </div>
                    <div v-else class="anc-missing">暂无原文定位。复核提交时，系统会校验原件与拟变更内容。</div>
                  </div>
                </div>

                <footer class="rc-foot">
                  <div class="rc-audit">
                    <span>发起: {{ prop.proposed_by_kind }}/{{ prop.proposed_by_id }}</span>
                    <span v-if="prop.adjudicated_by_id">
                      · 审定: <b>{{ prop.adjudicated_by_kind }}/{{ prop.adjudicated_by_id }}</b>
                      <template v-if="prop.adjudication_note"> ({{ prop.adjudication_note }})</template>
                    </span>
                    <span v-if="prop.applied_object_id" class="applied-receipt">
                      · 已落库实例: <code>{{ prop.applied_object_id }}</code> (v{{ prop.applied_version }})
                    </span>
                  </div>

                  <div
                    v-if="(prop.status === 'Pending' || prop.status === 'Applying') && dossier.case.status !== 'Sealed'"
                    class="rc-btns"
                  >
                    <button
                      type="button"
                      class="btn-outline-sm danger"
                      :disabled="busyAction !== null"
                      @click="handleRejectProposal(prop.id)"
                    >
                      {{ busyAction === `reject:${prop.id}` ? '驳回中...' : '驳回提案' }}
                    </button>
                    <button
                      type="button"
                      class="btn-ink-sm"
                      :disabled="busyAction !== null"
                      @click="handleAcceptProposal(prop.id)"
                    >
                      {{ busyAction === `accept:${prop.id}` ? '审定落库中...' : '✓ 独立复核采信并写入领域库' }}
                    </button>
                  </div>
                </footer>
              </article>
            </div>
          </section>

          <!-- Tab 2: IssueAlert 风险预警与缺口问题单 -->
          <section v-else-if="activeTab === 'issues'" class="tab-panel">
            <div class="panel-toolbar">
              <div>
                <h3>风险预警与核查缺口单</h3>
                <p>阻断级问题核销强制要求「防范/控制/化解」三层风控条款；特批豁免实时纳入规则豁免率遥测。</p>
              </div>
              <div class="toolbar-right">
                <div class="telemetry-probe">
                  <input v-model="telemetryRuleId" aria-label="规则编码" placeholder="输入规则ID查豁免率" />
                  <button
                    type="button"
                    class="btn-outline-sm"
                    :disabled="busyAction !== null"
                    @click="queryWaiverTelemetry"
                  >
                    遥测
                  </button>
                </div>
                <button
                  v-if="dossier.case.status !== 'Sealed'"
                  type="button"
                  class="btn-ink-sm"
                  :disabled="busyAction !== null"
                  @click="openModal('openIssue')"
                >
                  ＋ 登记问题单
                </button>
              </div>
            </div>

            <div v-if="waiverTelemetry" :class="['telemetry-card', { alert: waiverTelemetry.requires_policy_review }]">
              <strong>规则 {{ waiverTelemetry.rule_id }} 豁免率遥测：</strong>
              <span>已结案 {{ waiverTelemetry.total_closed }} 单 · 特批豁免 {{ waiverTelemetry.waived_count }} 单</span>
              <code>豁免率 {{ (waiverTelemetry.waiver_rate * 100).toFixed(1) }}% (阈值 {{ (waiverTelemetry.threshold * 100).toFixed(0) }}%)</code>
              <b v-if="waiverTelemetry.requires_policy_review">⚠ 已触发制度复核预警 (RequiresPolicyReview)</b>
              <em v-else>✓ 处于制度正常容忍区间</em>
            </div>

            <div v-if="!dossier.issues.length" class="panel-empty">本案当前无风险预警或核查缺口单。</div>

            <div v-else class="card-stack">
              <article v-for="iss in dossier.issues" :key="iss.id" class="record-card">
                <div class="rc-head">
                  <div class="rc-id-group">
                    <code>{{ iss.id }}</code>
                    <span :class="['gap-pill', iss.gap_kind.toLowerCase()]">{{ iss.gap_kind }}</span>
                    <span :class="['sev-pill', iss.severity]">{{ iss.severity.toUpperCase() }}</span>
                    <span v-if="iss.blocking" class="blocking-pill">封签阻断</span>
                    <code v-if="iss.rule_id" class="rule-ref" @click="checkRuleTelemetry(iss.rule_id)">
                      规则: {{ iss.rule_id }} ↗
                    </code>
                  </div>
                  <span :class="['prop-status-badge', iss.status.toLowerCase()]">{{ iss.status }}</span>
                </div>

                <p class="iss-desc">{{ iss.description }}</p>

                <div v-if="iss.mitigation" class="mitigation-triple">
                  <div><small>① 事前防范条款</small><p>{{ iss.mitigation.prevention_clause }}</p></div>
                  <div><small>② 事中控制条款</small><p>{{ iss.mitigation.control_clause }}</p></div>
                  <div><small>③ 事后化解条款</small><p>{{ iss.mitigation.resolution_clause }}</p></div>
                </div>

                <div v-if="iss.status === 'Waived'" class="waiver-box">
                  <strong>特批豁免签批 ({{ iss.waived_by_role }} / {{ iss.waived_by_actor_id }})：</strong>
                  <span>{{ iss.waiver_reason }}</span>
                </div>

                <footer class="rc-foot">
                  <div class="rc-audit">
                    <span>登记时间: {{ formatTime(iss.created_at) }}</span>
                    <span v-if="iss.resolved_by_actor_id"> · 核销人: {{ iss.resolved_by_actor_id }}</span>
                  </div>
                  <div
                    v-if="(iss.status === 'Open' || iss.status === 'Investigating') && dossier.case.status !== 'Sealed'"
                    class="rc-btns"
                  >
                    <button
                      type="button"
                      class="btn-outline-sm"
                      :disabled="busyAction !== null"
                      @click="openWaiveModal(iss.id)"
                    >
                      特批豁免 (Waive)
                    </button>
                    <button
                      type="button"
                      class="btn-ink-sm"
                      :disabled="busyAction !== null"
                      @click="openResolveModal(iss.id)"
                    >
                      绑定三层条款核销
                    </button>
                  </div>
                </footer>
              </article>
            </div>
          </section>

          <!-- Tab 3: DocumentArtifact 收件文档原件库 -->
          <section v-else-if="activeTab === 'artifacts'" class="tab-panel">
            <div class="panel-toolbar">
              <div>
                <h3>案卷收件原件与新鲜度台账</h3>
                <p>证照与报告原件只登记哈希、时效与存储指针，绝不拆片灌入商业图谱；跨案复用须同支行显式授权。</p>
              </div>
              <button
                v-if="dossier.case.status !== 'Sealed'"
                type="button"
                class="btn-ink-sm"
                :disabled="busyAction !== null"
                @click="openModal('registerArtifact')"
              >
                ＋ 登记收件原件
              </button>
            </div>

            <div v-if="!dossier.artifacts.length" class="panel-empty">本案尚未登记收件文档原件。</div>

            <div v-else class="artifact-grid">
              <article v-for="art in dossier.artifacts" :key="art.id" class="artifact-card">
                <div class="art-head">
                  <code>{{ art.id }}</code>
                  <span class="mat-badge">{{ art.material_code }}</span>
                  <span :class="['art-status', art.status.toLowerCase()]">{{ art.status }}</span>
                </div>
                <div class="art-row">
                  <span>内容哈希:</span>
                  <code>{{ art.content_hash }}</code>
                </div>
                <div class="art-row">
                  <span>存储位置:</span>
                  <code>{{ art.storage_uri }}</code>
                </div>
                <div class="art-row">
                  <span>采集 / 到期:</span>
                  <span>{{ formatTime(art.collected_at) }} ⟶ {{ art.expires_at ? formatTime(art.expires_at) : '长期有效' }}</span>
                </div>
                <div v-if="overview && (overview.operational_spec.case_policy?.required_materials?.includes(art.material_code) || overview.material_catalog?.some(m => m.code === art.material_code))" class="art-row">
                  <span v-if="art.metadata?.verified_by && art.metadata.verified_by === dossier.case.reviewer_actor_id">
                    复核人 {{ art.metadata.verified_by }} · {{ formatTime(art.metadata.verified_at) }}
                  </span>
                  <template v-else>
                    <span>待指定复核人核验</span>
                    <button
                      v-if="overview.oidc_verified && overview.caller_user_id === dossier.case.reviewer_actor_id && dossier.case.status !== 'Sealed'"
                      type="button"
                      class="btn-ink-sm"
                      :disabled="busyAction !== null"
                      @click="verifyArtifact(art)"
                    >
                      确认原件已核验
                    </button>
                  </template>
                </div>
                <div v-if="art.reuse_authorized_cases?.length" class="art-reuse">
                  已授权复用案卷: <code>{{ art.reuse_authorized_cases.join(', ') }}</code>
                  <small v-if="art.metadata?.last_reuse_authorized_by">
                    (由 {{ art.metadata.last_reuse_authorized_by }} 授权)
                  </small>
                </div>
                <div v-if="otherBranchCases.length && dossier.case.status !== 'Sealed'" class="art-auth-bar">
                  <select v-model="reuseTargetByArtifact[art.id]" aria-label="选择复用目标案卷">
                    <option value="">授权本支行其他案卷复用...</option>
                    <option v-for="c in otherBranchCases" :key="c.id" :value="c.id">{{ c.id }} · {{ c.title }}</option>
                  </select>
                  <button
                    type="button"
                    class="btn-outline-sm"
                    :disabled="!reuseTargetByArtifact[art.id] || busyAction !== null"
                    @click="handleAuthorizeReuse(art.id)"
                  >
                    {{ busyAction === `reuse:${art.id}` ? '授权中...' : '授权' }}
                  </button>
                </div>
              </article>
            </div>
          </section>

          <!-- Tab 4: 核验元模型与物理隔离契约透视 -->
          <section v-else class="tab-panel">
            <MetamodelContractPane :overview="overview" />
          </section>
        </template>

        <div v-else class="dossier-placeholder">
          <div class="placeholder-inner">
            <h3>选择左侧尽调案卷或透视核验元模型契约</h3>
            <p>您也可以直接查看当前激活本体包的严肃核验元模型结构与物理隔离边界：</p>
            <MetamodelContractPane :overview="overview" />
          </div>
        </div>
      </main>
    </div>

    <!-- 受控操作弹窗集合（M1: 操作目标严格绑定当前已渲染的 dossier.case.id） -->
    <OperationalModals
      :active-modal="activeModal"
      :submitting="modalSubmitting"
      :server-error="modalServerError"
      :overview="overview"
      :artifacts="dossier?.artifacts || []"
      :current-case-id="activeRenderedCaseId"
      :seal-target-case="dossier?.case || null"
      :issue-count="dossier?.issues.length || 0"
      :proposal-count="dossier?.proposals.length || 0"
      :default-waiver-role="effectivePersona?.waiverRole"
      @close="closeModal"
      @create-case="handleCreateCase"
      @assign-reviewer="handleAssignReviewer"
      @register-artifact="handleRegisterArtifact"
      @open-issue="handleOpenIssue"
      @resolve-issue="handleResolveIssue"
      @waive-issue="handleWaiveIssue"
      @submit-proposal="handleSubmitProposal"
      @confirm-seal="handleConfirmSealCase"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import MetamodelContractPane from '../components/operational/MetamodelContractPane.vue'
import OperationalModals, { type ModalKind } from '../components/operational/OperationalModals.vue'
import {
  OperationalApiError,
  operationalApi,
  SANDBOX_PERSONAS,
  type CaseDossierResponse,
  type ChangeProposalRecord,
  type DDCaseRecord,
  type DocumentArtifactRecord,
  type IssueAlertRecord,
  type OperationalOverviewResponse,
  type RuleWaiverTelemetry,
  type SandboxActorPersona,
  type ThreeLayerMitigation
} from '../api/operational.api'

const CASE_STAGES = [
  { key: 'Draft', index: '01', label: 'Draft · 建档' },
  { key: 'InReview', index: '02', label: 'InReview · 核查' },
  { key: 'Mitigating', index: '03', label: 'Mitigating · 缓释' },
  { key: 'ReadyToSeal', index: '04', label: 'ReadyToSeal · 待封签' },
  { key: 'Sealed', index: '05', label: 'Sealed · 封签锁定' }
] as const

const isViteDev = import.meta.env.DEV
const devSandboxOpen = ref(false)
const activePersona = ref<SandboxActorPersona | null>(SANDBOX_PERSONAS[0] ?? null)

const overview = ref<OperationalOverviewResponse | null>(null)
const overviewError = ref('')
const cases = ref<DDCaseRecord[]>([])
const loadingCases = ref(false)
const casesError = ref('')
const casesErrorStatus = ref(0)
const caseSearch = ref('')

const selectedCaseId = ref('')
const loadingDossier = ref(false)
const dossier = ref<CaseDossierResponse | null>(null)
const dossierError = ref('')
const dossierErrorStatus = ref(0)
let dossierReqSeq = 0

const activeTab = ref<'proposals' | 'issues' | 'artifacts' | 'metamodel'>('proposals')

const activeModal = ref<ModalKind>(null)
const modalSubmitting = ref(false)
const modalServerError = ref('')
const operatingIssueId = ref('')

// M5: 统一防止非弹窗变更动作连点重入
const busyAction = ref<string | null>(null)
const probingGate = ref(false)
const seedingDemo = ref(false)
const telemetryRuleId = ref('L_REVENUE_TAX_CROSSCHECK')
const waiverTelemetry = ref<RuleWaiverTelemetry | null>(null)
const reuseTargetByArtifact = reactive<Record<string, string>>({})

const auditBanner = ref<{
  tone: 'ok' | 'warn' | 'err'
  badge: string
  title: string
  detail: string
} | null>(null)

// M2 & M3: 仅在本地 DEV 且后端未处于 OIDC 强制认证时允许开启沙盒席位
const canUseDevSandbox = computed(() => isViteDev && overview.value !== null && !overview.value.oidc_verified)

const effectivePersona = computed<SandboxActorPersona | null>(() =>
  canUseDevSandbox.value && devSandboxOpen.value ? activePersona.value : null
)

// M1: 一切卷宗内变更操作严格以当前已渲染的 dossier.case.id 为准，绝不误打到尚未加载完的 selectedCaseId
const activeRenderedCaseId = computed(() => dossier.value?.case.id || '')

const currentCallerActorId = computed(() =>
  effectivePersona.value ? effectivePersona.value.userId : overview.value?.caller_user_id || ''
)

const currentBranchLabel = computed(() =>
  effectivePersona.value
    ? effectivePersona.value.branchOrgId
    : overview.value?.caller_branch_org_id || 'current-scope'
)

const requireSoD = computed(() => Boolean(overview.value?.operational_spec.case_policy?.require_sod_reviewer))

// Minor 6: 判断当前调用者是否满足封签条件（含是否正是被指派的独立复核人）
const visibleSealBlockers = computed<string[]>(() => {
  if (!dossier.value) return []
  const list = [...dossier.value.seal_readiness.blockers]
  if (
    requireSoD.value &&
    dossier.value.case.reviewer_actor_id &&
    currentCallerActorId.value &&
    currentCallerActorId.value !== dossier.value.case.reviewer_actor_id
  ) {
    list.push(`需由本案独立复核人 (${dossier.value.case.reviewer_actor_id}) 本人执行封签（当前席位: ${currentCallerActorId.value}）`)
  }
  return list
})

const canCurrentCallerSeal = computed(() => {
  if (!dossier.value || !dossier.value.seal_readiness.ready) return false
  if (
    requireSoD.value &&
    currentCallerActorId.value &&
    dossier.value.case.reviewer_actor_id !== currentCallerActorId.value
  ) {
    return false
  }
  return true
})

const riskClass = computed(() => {
  const tier = overview.value?.risk_tier || ''
  if (tier.includes('L3')) return 'l3'
  if (tier.includes('L2')) return 'l2'
  return 'l1'
})

const filteredCases = computed(() => {
  const q = caseSearch.value.trim().toLowerCase()
  if (!q) return cases.value
  return cases.value.filter(
    (c) =>
      c.id.toLowerCase().includes(q) ||
      (c.title || '').toLowerCase().includes(q) ||
      c.subject_entity_id.toLowerCase().includes(q)
  )
})

const otherBranchCases = computed(() => {
  const curId = activeRenderedCaseId.value
  return cases.value.filter((c) => c.id !== curId && c.status !== 'Sealed')
})

function openModal(kind: ModalKind) {
  modalServerError.value = ''
  activeModal.value = kind
}

function closeModal() {
  modalServerError.value = ''
  activeModal.value = null
}

function notify(tone: 'ok' | 'warn' | 'err', title: string, detail: string, badge = '') {
  auditBanner.value = {
    tone,
    badge: badge || (tone === 'ok' ? '200 OK' : tone === 'warn' ? 'GATE BLOCKED' : 'REJECTED'),
    title,
    detail
  }
}

function formatErrorMsg(err: unknown): string {
  if (err instanceof OperationalApiError) {
    return `HTTP ${err.status}: ${err.message}`
  }
  return err instanceof Error ? err.message : String(err)
}

function handleApiFailure(actionLabel: string, err: unknown, insideModal = false) {
  const msg = formatErrorMsg(err)
  if (insideModal) {
    modalServerError.value = msg
  }
  if (err instanceof OperationalApiError) {
    const tone = err.status === 403 || err.status === 409 ? 'warn' : 'err'
    notify(tone, `${actionLabel}未通过`, err.message, `HTTP ${err.status}`)
  } else {
    notify('err', `${actionLabel}失败`, msg)
  }
}

function errorHeading(status: number): string {
  if (status === 403) return '权限或支行机构物理隔离拦截 (403 Forbidden)'
  if (status === 404) return '目标尽调案卷不存在 (404 Not Found)'
  if (status === 409) return '案卷状态冲突或已封签锁定 (409 Conflict)'
  return '作业空间服务请求异常'
}

async function toggleDevSandbox() {
  devSandboxOpen.value = !devSandboxOpen.value
  await refreshAll(true)
}

async function refreshAll(preserveSelection = true) {
  loadingCases.value = true
  casesError.value = ''
  casesErrorStatus.value = 0
  overviewError.value = ''
  try {
    overview.value = await operationalApi.getOverview(effectivePersona.value)
  } catch (err) {
    overview.value = null
    overviewError.value = formatErrorMsg(err)
    loadingCases.value = false
    return
  }

  try {
    const listRes = await operationalApi.listCases(effectivePersona.value)
    cases.value = listRes.cases || []

    if (preserveSelection && selectedCaseId.value) {
      await loadDossier(selectedCaseId.value)
    } else if (cases.value[0]) {
      await selectCase(cases.value[0].id)
    } else {
      dossierReqSeq++
      loadingDossier.value = false
      selectedCaseId.value = ''
      dossier.value = null
      dossierError.value = ''
    }
  } catch (err) {
    cases.value = []
    if (err instanceof OperationalApiError) {
      casesErrorStatus.value = err.status
      casesError.value = err.message
    } else {
      casesError.value = formatErrorMsg(err)
    }
  } finally {
    loadingCases.value = false
  }
}

async function selectCase(caseId: string) {
  selectedCaseId.value = caseId
  await loadDossier(caseId)
}

// M1: 单调递增序号守卫，彻底消除快速切换案卷时的陈旧响应错位
async function loadDossier(caseId: string) {
  const seq = ++dossierReqSeq
  loadingDossier.value = true
  dossierError.value = ''
  dossierErrorStatus.value = 0
  try {
    const res = await operationalApi.getCaseDossier(caseId, effectivePersona.value)
    if (seq !== dossierReqSeq) return
    dossier.value = res
  } catch (err) {
    if (seq !== dossierReqSeq) return
    dossier.value = null
    if (err instanceof OperationalApiError) {
      dossierErrorStatus.value = err.status
      dossierError.value = err.message
    } else {
      dossierError.value = formatErrorMsg(err)
    }
  } finally {
    if (seq === dossierReqSeq) {
      loadingDossier.value = false
    }
  }
}

async function switchPersona(p: SandboxActorPersona) {
  if (!canUseDevSandbox.value) return
  activePersona.value = p
  await refreshAll(true)
}

async function runDirectWriteProbe() {
  if (!overview.value) return
  const firstEnt =
    overview.value.entity_types?.find((e) => e.name === 'Organization') ||
    overview.value.entity_types?.[0]
  const entName = firstEnt?.name || 'Organization'
  const idField = firstEnt?.identity_fields?.[0] || 'id'
  probingGate.value = true
  try {
    await operationalApi.probeDirectObjectWrite(
      entName,
      idField,
      overview.value.requires_proposal_write_gate,
      effectivePersona.value
    )
    notify('warn', '网关直写未被拦截', '请检查模型写门禁配置', '201')
  } catch (err) {
    if (err instanceof OperationalApiError && err.status === 403) {
      notify(
        'ok',
        overview.value.requires_proposal_write_gate
          ? '唯一提案写门禁拦截成功（零脏数据落库）'
          : '保留作业对象隔离门禁拦截成功（零脏数据落库）',
        `裸调 POST /api/objects 已被物理阻断：${err.message}`,
        '403 BLOCKED ✓'
      )
    } else {
      handleApiFailure('门禁探测', err)
    }
  } finally {
    probingGate.value = false
  }
}

async function confirmAndSeedDemoCase() {
  if (!canUseDevSandbox.value || !devSandboxOpen.value) return
  if (!window.confirm('将在本地开发数据库中创建 1 份开发演练样板案卷（含原件、问题单与待审提案），是否继续？')) {
    return
  }
  seedingDemo.value = true
  const ownerP = SANDBOX_PERSONAS[0]!
  const managerP = SANDBOX_PERSONAS[1]!
  const reviewerP = SANDBOX_PERSONAS[2]!
  const tag = String(Date.now()).slice(-4)
  const caseId = `DD-DEV-${tag}`
  try {
    const ov = overview.value || (await operationalApi.getOverview(ownerP))
    const firstEnt =
      ov.entity_types?.find((e) => e.name === 'Organization') || ov.entity_types?.[0]
    const entName = firstEnt?.name || 'Organization'
    const idKey = firstEnt?.identity_fields?.[0] || 'id'
    const extraProp = firstEnt?.property_names?.find((k) => k !== idKey && !firstEnt.human_only_props.includes(k)) || idKey
    const matCode = ov.material_catalog?.[0]?.code || 'M01'

    await operationalApi.createCase(
      {
        id: caseId,
        title: `[DEV样板] 精密制造集团流动资金授信尽调 (${tag})`,
        subject_entity_id: `${entName}_${tag}`
      },
      ownerP
    )
    await operationalApi.assignReviewer(caseId, reviewerP.userId, managerP)
    await operationalApi.advanceCaseStatus(caseId, 'InReview', ownerP)
    const artHash = `sha256:dev_sample_m01_${tag}`
    const artId = `ART-${matCode}-${tag}`
    await operationalApi.registerArtifact(
      {
        id: artId,
        case_id: caseId,
        material_code: matCode,
        content_hash: artHash,
        storage_uri: `oss://dev-sandbox/${caseId}/${matCode}.pdf`
      },
      ownerP
    )
    await operationalApi.openIssue(
      {
        id: `ISS-GAP-${tag}`,
        case_id: caseId,
        gap_kind: 'ConflictGap',
        severity: 'high',
        rule_id: 'L_REVENUE_TAX_CROSSCHECK',
        description: '审计报告营业收入与增值税申报表全年应税销售额偏差超 10% 阈值，需补充三层缓释条款。'
      },
      ownerP
    )
    await operationalApi.submitProposal(
      {
        id: `PROP-ENT-${tag}`,
        case_id: caseId,
        target_kind: 'entity',
        target_type: entName,
        identity_fields: { [idKey]: `91440300DEV${tag}` },
        patch_props: {
          [idKey]: `91440300DEV${tag}`,
          [extraProp]: `深圳精工科技集团(${tag})`
        },
        proposed_by_kind: 'human',
        source_anchors: [
          {
            artifact_id: artId,
            page_or_sheet: 'Page 1',
            region_or_cell: 'bbox:112,88,438,128',
            raw_quote: `统一社会信用代码 91440300DEV${tag}`,
            content_hash: artHash,
            readback_matched: true
          }
        ]
      },
      ownerP
    )

    activePersona.value = reviewerP
    selectedCaseId.value = caseId
    await refreshAll(true)
    notify('ok', `本地演练样板案卷 ${caseId} 创建完成`, '当前已切至独立复核席位。', 'DEV SEEDED')
  } catch (err) {
    handleApiFailure('播种开发样板案卷', err)
  } finally {
    seedingDemo.value = false
  }
}

async function handleCreateCase(payload: Partial<DDCaseRecord>) {
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    const created = await operationalApi.createCase(payload, effectivePersona.value)
    closeModal()
    selectedCaseId.value = created.id
    await refreshAll(true)
    notify('ok', `尽调案卷 ${created.id} 创建成功`, '请由主管指派异人独立复核人。')
  } catch (err) {
    handleApiFailure('创建案卷', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function handleAssignReviewer(reviewerId: string) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    await operationalApi.assignReviewer(targetCaseId, reviewerId, effectivePersona.value)
    closeModal()
    await refreshAll(true)
    notify('ok', '独立复核人指派成功', `已指派 ${reviewerId} 担任案卷 ${targetCaseId} 的独立复核审定人。`)
  } catch (err) {
    handleApiFailure('指派独立复核人', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function handleAdvanceStatus(nextStatus: string) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId || busyAction.value) return
  busyAction.value = `status:${nextStatus}`
  try {
    await operationalApi.advanceCaseStatus(targetCaseId, nextStatus, effectivePersona.value)
    await refreshAll(true)
    notify('ok', '案卷状态已更新', `案卷 ${targetCaseId} 当前状态：${nextStatus}`)
  } catch (err) {
    handleApiFailure('流转案卷状态', err)
  } finally {
    busyAction.value = null
  }
}

async function handleConfirmSealCase() {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId || modalSubmitting.value) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    const sealed = await operationalApi.sealCase(targetCaseId, effectivePersona.value)
    closeModal()
    await refreshAll(true)
    notify('ok', `案卷 ${sealed.id} 已完成不可篡改封签`, `快照摘要：${sealed.sealed_snapshot_digest}`, 'SEALED ✓')
  } catch (err) {
    handleApiFailure('案卷封签', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function handleRegisterArtifact(payload: Partial<DocumentArtifactRecord>) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    const art = await operationalApi.registerArtifact({ ...payload, case_id: targetCaseId }, effectivePersona.value)
    closeModal()
    activeTab.value = 'artifacts'
    await loadDossier(targetCaseId)
    notify('ok', `收件原件 ${art.id} 已入库`, `材料编码 ${art.material_code}，哈希已固化。`)
  } catch (err) {
    handleApiFailure('登记收件原件', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function verifyArtifact(art: DocumentArtifactRecord) {
  const id = activeRenderedCaseId.value
  if (!id || id !== art.case_id || busyAction.value) return
  if (!window.confirm(`确认已核对案卷 ${id} 的 ${art.material_code} 原件和内容哈希？\n${art.content_hash}`)) return
  busyAction.value = `verify:${art.id}`
  try {
    await operationalApi.verifyArtifact(art.id, id, art.content_hash)
    if (id === activeRenderedCaseId.value) await loadDossier(id)
    notify('ok', '原件核验已登记', `案卷 ${id} · ${art.id}`)
  } catch (err) {
    handleApiFailure('原件核验', err)
  } finally {
    busyAction.value = null
  }
}

async function handleAuthorizeReuse(artifactId: string) {
  const currentId = activeRenderedCaseId.value
  const targetCase = reuseTargetByArtifact[artifactId]
  if (!currentId || !targetCase || busyAction.value) return
  busyAction.value = `reuse:${artifactId}`
  try {
    await operationalApi.authorizeArtifactReuse(artifactId, targetCase, effectivePersona.value)
    reuseTargetByArtifact[artifactId] = ''
    await loadDossier(currentId)
    notify('ok', '跨案原件复用已授权', `原件 ${artifactId} 已授权同支行案卷 ${targetCase} 引用。`)
  } catch (err) {
    handleApiFailure('跨案原件复用授权', err)
  } finally {
    busyAction.value = null
  }
}

async function handleOpenIssue(payload: Partial<IssueAlertRecord>) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    const iss = await operationalApi.openIssue({ ...payload, case_id: targetCaseId }, effectivePersona.value)
    closeModal()
    activeTab.value = 'issues'
    await loadDossier(targetCaseId)
    notify('ok', `问题单 ${iss.id} 已登记`, `${iss.gap_kind} (${iss.severity})`)
  } catch (err) {
    handleApiFailure('登记问题单', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

function openResolveModal(issueId: string) {
  operatingIssueId.value = issueId
  openModal('resolveIssue')
}

function openWaiveModal(issueId: string) {
  operatingIssueId.value = issueId
  openModal('waiveIssue')
}

async function handleResolveIssue(mitigation: ThreeLayerMitigation) {
  const targetCaseId = activeRenderedCaseId.value
  if (!operatingIssueId.value || !targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    await operationalApi.resolveIssue(operatingIssueId.value, mitigation, effectivePersona.value)
    closeModal()
    await loadDossier(targetCaseId)
    notify('ok', `问题单 ${operatingIssueId.value} 已核销`, '防范 / 控制 / 化解三层风控条款已绑定存档。')
  } catch (err) {
    handleApiFailure('核销问题单', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function handleWaiveIssue(payload: { actor_role: string; reason: string }) {
  const targetCaseId = activeRenderedCaseId.value
  if (!operatingIssueId.value || !targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    await operationalApi.waiveIssue(operatingIssueId.value, payload.actor_role, payload.reason, effectivePersona.value)
    closeModal()
    await loadDossier(targetCaseId)
    notify('warn', `问题单 ${operatingIssueId.value} 已特批豁免`, '已记入规则豁免率遥测台账。', 'WAIVED')
  } catch (err) {
    handleApiFailure('特批豁免', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function checkRuleTelemetry(ruleId: string) {
  telemetryRuleId.value = ruleId
  await queryWaiverTelemetry()
}

async function queryWaiverTelemetry() {
  if (!telemetryRuleId.value.trim() || busyAction.value) return
  busyAction.value = 'telemetry'
  try {
    waiverTelemetry.value = await operationalApi.getWaiverTelemetry(telemetryRuleId.value.trim(), effectivePersona.value)
  } catch (err) {
    handleApiFailure('查询豁免率遥测', err)
  } finally {
    busyAction.value = null
  }
}

async function handleSubmitProposal(payload: Partial<ChangeProposalRecord>) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId) return
  modalSubmitting.value = true
  modalServerError.value = ''
  try {
    const prop = await operationalApi.submitProposal({ ...payload, case_id: targetCaseId }, effectivePersona.value)
    closeModal()
    activeTab.value = 'proposals'
    await loadDossier(targetCaseId)
    notify('ok', `变更提案单 ${prop.id} 已进入待审队列`, '需由本案指派的独立复核人审定后方可写入领域库。')
  } catch (err) {
    handleApiFailure('提交变更提案', err, true)
  } finally {
    modalSubmitting.value = false
  }
}

async function handleAcceptProposal(proposalId: string) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId || busyAction.value) return
  busyAction.value = `accept:${proposalId}`
  try {
    const accepted = await operationalApi.acceptProposal(
      proposalId,
      '同意按提案核定值办理',
      effectivePersona.value
    )
    await loadDossier(targetCaseId)
    notify(
      'ok',
      `提案 ${accepted.id} 已审定并写入领域库`,
      accepted.log_id
        ? `对象 ${accepted.applied_object_id} · 版本 ${accepted.applied_version} · 提交序号 ${accepted.tx_seq} · 日志 ${accepted.log_id}`
        : `对象 ${accepted.applied_object_id} · 版本 ${accepted.applied_version}`,
      'COMMITTED ✓'
    )
  } catch (err) {
    handleApiFailure('审定采信提案', err)
  } finally {
    busyAction.value = null
  }
}

async function handleRejectProposal(proposalId: string) {
  const targetCaseId = activeRenderedCaseId.value
  if (!targetCaseId || busyAction.value) return
  busyAction.value = `reject:${proposalId}`
  try {
    await operationalApi.rejectProposal(proposalId, '独立复核驳回：证据链不满足采信标准', effectivePersona.value)
    await loadDossier(targetCaseId)
    notify('warn', `提案 ${proposalId} 已驳回`, '未触发任何领域库写入。', 'REJECTED')
  } catch (err) {
    handleApiFailure('驳回提案', err)
  } finally {
    busyAction.value = null
  }
}

// Minor 5: 与后端 validCaseTransition 完整对齐（支持从 Mitigating / ReadyToSeal 退回 InReview）
function availableTransitions(status: DDCaseRecord['status']): string[] {
  switch (status) {
    case 'Draft':
      return ['InReview']
    case 'InReview':
      return ['Mitigating', 'ReadyToSeal']
    case 'Mitigating':
      return ['InReview', 'ReadyToSeal']
    case 'ReadyToSeal':
      return ['Mitigating', 'InReview']
    default:
      return []
  }
}

function isStagePassed(current: string, target: string): boolean {
  const order = ['Draft', 'InReview', 'Mitigating', 'ReadyToSeal', 'Sealed']
  return order.indexOf(current) > order.indexOf(target)
}

function statusLabel(st: string): string {
  const map: Record<string, string> = {
    Draft: '建档草稿',
    InReview: '交叉核查',
    Mitigating: '缓释整改',
    ReadyToSeal: '待封签',
    Sealed: '已封签'
  }
  return map[st] || st
}

function formatTime(raw?: string): string {
  if (!raw) return '-'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleString('zh-CN', { hour12: false })
}

onMounted(() => {
  refreshAll(false)
})
</script>

<style scoped lang="scss">
.verif-desk {
  min-height: 100%;
  padding: 20px 24px 32px;
  background: #f9f7f3;
  color: #181816;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.desk-masthead {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  padding-bottom: 12px;
  border-bottom: 2px solid #181816;
}

.masthead-left {
  flex: 1;
  min-width: 280px;

  h1 {
    margin: 3px 0 4px;
    font-size: 20px;
    font-weight: 800;
    letter-spacing: -0.01em;
    color: #141413;
  }
  p {
    margin: 0;
    font-size: 12px;
    line-height: 1.5;
    color: #5c564e;
  }
}

.masthead-kicker {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.09em;
  color: #7c7469;

  code {
    letter-spacing: 0;
    color: #1b365d;
    background: #eae5dc;
    padding: 1px 6px;
    border-radius: 3px;
  }
}

.risk-badge {
  padding: 2px 8px;
  border-radius: 3px;
  font-size: 10.5px;
  font-weight: 800;
  letter-spacing: 0.04em;

  &.l3 {
    background: #9b1c1c;
    color: #fff5f5;
  }
  &.l2 {
    background: #1b365d;
    color: #f8fafc;
  }
  &.l1 {
    background: #e2dcd3;
    color: #3a3630;
  }
}

.dev-sandbox-box {
  max-width: 470px;
  background: #ffffff;
  border: 1px dashed #94a3b8;
  border-radius: 6px;
  padding: 7px 10px;
}

.sandbox-toggle-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.sandbox-switch-btn {
  padding: 2px 8px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid #1b365d;
  border-radius: 3px;
  background: transparent;
  color: #1b365d;
  cursor: pointer;
}

.persona-caption {
  font-size: 10.5px;
  font-weight: 700;
  color: #64748b;
}

.persona-buttons {
  margin-top: 7px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.persona-btn {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  padding: 5px 9px;
  border: 1px solid #ded8cf;
  border-radius: 4px;
  background: #faf8f5;
  cursor: pointer;
  transition: all 0.14s ease;

  strong {
    font-size: 11.5px;
    color: #181816;
  }
  small {
    font-size: 10px;
    color: #7c7469;
  }
  &.active {
    background: #1b365d;
    border-color: #1b365d;
    strong,
    small {
      color: #ffffff;
    }
  }
  &.warning.active {
    background: #9a3412;
    border-color: #9a3412;
  }
}

.oidc-identity-card {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 9px 13px;
  background: #ffffff;
  border: 1px solid #d9d2c7;
  border-radius: 5px;
  font-size: 12px;
}

.gate-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  background: #f1ede5;
  border: 1px solid #ddd6ca;
  border-radius: 5px;
}

.gate-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #4a453e;
  padding: 3px 9px;
  background: #ffffff;
  border: 1px solid #dfd9ce;
  border-radius: 4px;

  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #9ca3af;
  }
  &.on .dot {
    background: #0f5132;
  }
}

.gate-actions {
  margin-left: auto;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.probe-btn,
.seed-btn {
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 700;
  border-radius: 4px;
  cursor: pointer;
}

.probe-btn {
  background: #ffffff;
  border: 1px solid #9b1c1c;
  color: #9b1c1c;
}

.seed-btn {
  background: #1b365d;
  border: 1px solid #1b365d;
  color: #ffffff;
}

.audit-banner {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border-radius: 5px;
  font-size: 12.5px;

  &.ok {
    background: #ecfdf5;
    border: 1px solid #a7f3d0;
    color: #064e3b;
  }
  &.warn {
    background: #fffbeb;
    border: 1px solid #fcd34d;
    color: #78350f;
  }
  &.err {
    background: #fef2f2;
    border: 1px solid #fecaca;
    color: #7f1d1d;
  }
}

.audit-banner-main {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
}

.audit-code {
  font-family: ui-monospace, 'SFMono-Regular', monospace;
  font-size: 11px;
  font-weight: 800;
  padding: 2px 7px;
  border-radius: 3px;
  background: rgba(0, 0, 0, 0.08);
}

.audit-close {
  border: 0;
  background: transparent;
  cursor: pointer;
  font-size: 13px;
  color: inherit;
}

.desk-workspace {
  display: grid;
  grid-template-columns: 265px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.case-ledger {
  background: #ffffff;
  border: 1px solid #dbd4c8;
  border-radius: 6px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ledger-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;

  h2 {
    margin: 2px 0 0;
    font-size: 14.5px;
    font-weight: 800;
  }
}

.ledger-kicker {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: #847b70;
}

.ledger-filter input {
  width: 100%;
  padding: 6px 9px;
  font-size: 12px;
  border: 1px solid #dcd5c9;
  border-radius: 4px;
  background: #faf8f5;
  color: inherit;
}

.case-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 7px;
  max-height: 640px;
  overflow-y: auto;
}

.case-row {
  padding: 10px 11px;
  border: 1px solid #eae4da;
  border-radius: 5px;
  background: #fcfbf9;
  cursor: pointer;
  transition: border-color 0.14s ease;

  &:hover,
  &:focus-visible {
    outline: none;
    border-color: #1b365d;
  }
  &.active {
    border-color: #1b365d;
    border-left: 4px solid #1b365d;
    background: #f4f7fb;
  }
  &.sealed {
    border-left: 4px solid #9b1c1c;
  }
}

.case-row-top {
  display: flex;
  justify-content: space-between;
  align-items: center;

  code {
    font-size: 11.5px;
    font-weight: 700;
    color: #1b365d;
  }
}

.case-status-tag {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 3px;
  background: #e5e7eb;
  color: #374151;

  &.inreview {
    background: #dbeafe;
    color: #1e40af;
  }
  &.mitigating {
    background: #fef3c7;
    color: #92400e;
  }
  &.readytoseal {
    background: #d1fae5;
    color: #065f46;
  }
  &.sealed {
    background: #9b1c1c;
    color: #ffffff;
  }
}

.case-row-title {
  margin: 5px 0 4px;
  font-size: 13px;
  font-weight: 700;
  color: #181816;
}

.case-row-meta,
.case-row-reviewer {
  font-size: 11px;
  color: #6b645b;
  display: flex;
  justify-content: space-between;
  gap: 6px;
}

.case-row-reviewer {
  margin-top: 4px;
  padding-top: 4px;
  border-top: 1px dashed #ebe5dc;
  justify-content: flex-start;
}

.ledger-empty,
.ledger-error {
  padding: 18px 12px;
  text-align: center;
  font-size: 12px;
  color: #6b645b;
  background: #faf8f5;
  border-radius: 4px;
}

.ledger-error {
  color: #9b1c1c;
  background: #fef2f2;
  border: 1px solid #fecaca;
}

.dossier-stage {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.sealed-crimson-certificate {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
  padding: 14px 18px;
  background: #fff8f6;
  border: 2px solid #9b1c1c;
  border-radius: 6px;
}

.cert-stamp {
  padding: 6px 12px;
  border: 2px solid #9b1c1c;
  color: #9b1c1c;
  font-weight: 900;
  font-size: 12px;
  letter-spacing: 0.08em;
  transform: rotate(-1.5deg);
  white-space: nowrap;
}

.cert-body {
  flex: 1;
  min-width: 220px;
}

.cert-title {
  font-size: 13.5px;
  font-weight: 800;
  color: #7f1d1d;
}

.cert-digest {
  margin-top: 3px;
  font-size: 11.5px;
  color: #5c564e;
  word-break: break-all;

  code {
    color: #9b1c1c;
    font-weight: 700;
  }
}

.cert-time {
  font-family: ui-monospace, 'SFMono-Regular', monospace;
  font-size: 11.5px;
  color: #7f1d1d;
  white-space: nowrap;
}

.dossier-header-card {
  background: #ffffff;
  border: 1px solid #dbd4c8;
  border-radius: 6px;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.dh-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 12px;

  h2 {
    margin: 4px 0 0;
    font-size: 18px;
    font-weight: 800;
  }
}

.dh-meta-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  font-size: 12px;
  color: #6b645b;
}

.dh-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.stage-track {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 6px;
}

.stage-step {
  padding: 6px 8px;
  border: 1px solid #e6e0d6;
  background: #faf8f5;
  border-radius: 4px;
  font-size: 11px;
  line-height: 1.3;
  color: #7c7469;
  display: flex;
  align-items: center;
  gap: 5px;

  .step-index {
    font-family: ui-monospace, 'SFMono-Regular', monospace;
    font-weight: 700;
  }
  &.passed {
    background: #eef5f0;
    border-color: #b7e4c7;
    color: #0f5132;
  }
  &.current {
    background: #1b365d;
    border-color: #1b365d;
    color: #ffffff;
    font-weight: 700;
  }
}

.readiness-grid {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding-top: 10px;
  border-top: 1px solid #ece7df;
}

.sod-box {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 12px;

  small {
    display: block;
    font-size: 10.5px;
    color: #7c7469;
  }
  strong.missing {
    color: #b45309;
  }
  em {
    font-style: normal;
    margin-left: 6px;
    font-size: 11px;
    color: #6b645b;
  }
}

.sod-divider {
  font-size: 11px;
  font-weight: 700;
  color: #1b365d;
  padding: 2px 7px;
  background: #eef2f7;
  border-radius: 3px;
}

.seal-checklist {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.check-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 9px;
  font-size: 11.5px;
  font-weight: 600;
  border-radius: 4px;
  background: #fef2f2;
  color: #991b1b;
  border: 1px solid #fecaca;

  &.ok {
    background: #ecfdf5;
    color: #065f46;
    border-color: #a7f3d0;
  }
}

.seal-blockers-bar {
  padding: 8px 11px;
  font-size: 11.5px;
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #92400e;
  border-radius: 4px;
}

.dossier-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  border-bottom: 1px solid #d9d2c7;
}

.d-tab {
  padding: 9px 15px;
  font-size: 12.5px;
  font-weight: 700;
  border: 1px solid transparent;
  border-bottom: 0;
  background: transparent;
  color: #6b645b;
  cursor: pointer;
  border-radius: 5px 5px 0 0;

  &.active {
    background: #ffffff;
    border-color: #d9d2c7;
    color: #141413;
  }
}

.tab-badge {
  margin-left: 5px;
  padding: 1px 6px;
  font-size: 11px;
  border-radius: 10px;
  background: #ebe6de;
  color: #3a3630;

  &.warn {
    background: #fee2e2;
    color: #991b1b;
  }
}

.tab-panel {
  background: #ffffff;
  border: 1px solid #dbd4c8;
  border-top: 0;
  border-radius: 0 0 6px 6px;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.panel-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 12px;

  h3 {
    margin: 0 0 2px;
    font-size: 15px;
    font-weight: 800;
  }
  p {
    margin: 0;
    font-size: 12px;
    color: #6b645b;
  }
}

.toolbar-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.telemetry-probe {
  display: flex;
  gap: 5px;

  input {
    padding: 4px 8px;
    font-size: 12px;
    border: 1px solid #d9d2c7;
    border-radius: 4px;
    width: 175px;
    background: transparent;
    color: inherit;
  }
}

.telemetry-card {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding: 9px 12px;
  font-size: 12px;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  color: #065f46;
  border-radius: 5px;

  &.alert {
    background: #fffbeb;
    border-color: #f59e0b;
    color: #78350f;
  }
}

.card-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.record-card {
  border: 1px solid #e3ddd3;
  border-radius: 5px;
  padding: 13px 15px;
  background: #fcfbf9;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rc-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
}

.rc-id-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  font-size: 12px;
}

.target-pill,
.gap-pill,
.sev-pill,
.blocking-pill {
  font-size: 10.5px;
  font-weight: 700;
  padding: 2px 7px;
  border-radius: 3px;
}

.target-pill {
  background: #e0e7ff;
  color: #1e3a8a;
}

.blocking-pill {
  background: #fee2e2;
  color: #991b1b;
}

.gap-pill {
  background: #fef3c7;
  color: #92400e;
}

.sev-pill {
  background: #f3f4f6;
  color: #374151;
  &.high,
  &.blocker {
    background: #991b1b;
    color: #ffffff;
  }
}

.rule-ref {
  cursor: pointer;
  color: #1b365d;
  text-decoration: underline;
}

.prop-status-badge {
  font-size: 11px;
  font-weight: 800;
  padding: 2px 8px;
  border-radius: 3px;
  background: #e5e7eb;
  color: #1f2937;

  &.pending,
  &.open {
    background: #fef3c7;
    color: #92400e;
  }
  &.accepted,
  &.resolved {
    background: #d1fae5;
    color: #065f46;
  }
  &.rejected,
  &.waived {
    background: #f3e8ff;
    color: #6b21a8;
  }
}

.rc-grid {
  display: grid;
  grid-template-columns: 1fr 1.25fr;
  gap: 12px;
}

.rc-diff-box,
.rc-anchor-box {
  padding: 10px;
  background: #ffffff;
  border: 1px solid #ebe6de;
  border-radius: 4px;

  pre {
    margin: 6px 0 0;
    font-size: 11.5px;
    white-space: pre-wrap;
    word-break: break-all;
    color: #1e293b;
  }
}

.box-caption {
  font-size: 10.5px;
  font-weight: 700;
  color: #7c7469;
  letter-spacing: 0.04em;
}

.anchor-item {
  margin-top: 6px;
  font-size: 11.5px;
}

.anc-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: #475569;

  b.ok {
    color: #065f46;
  }
  b.bad {
    color: #991b1b;
  }
}

.anc-quote {
  margin: 6px 0;
  padding: 6px 10px;
  background: #f8fafc;
  border-left: 3px solid #1b365d;
  color: #1e293b;
  font-style: italic;
}

.anc-hash {
  font-size: 11px;
  color: #64748b;
}

.iss-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.5;
}

.mitigation-triple {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  padding: 10px;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  color: #064e3b;
  border-radius: 4px;

  small {
    font-weight: 700;
    color: #065f46;
  }
  p {
    margin: 4px 0 0;
    font-size: 12px;
  }
}

.waiver-box {
  padding: 8px 10px;
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #78350f;
  border-radius: 4px;
  font-size: 12px;
}

.rc-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding-top: 8px;
  border-top: 1px dashed #e6e0d6;
  font-size: 11.5px;
  color: #6b645b;
}

.applied-receipt {
  color: #065f46;
  font-weight: 700;
}

.rc-btns {
  display: flex;
  gap: 8px;
}

.artifact-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
}

.artifact-card {
  padding: 12px 14px;
  border: 1px solid #e3ddd3;
  border-radius: 5px;
  background: #fcfbf9;
  display: flex;
  flex-direction: column;
  gap: 7px;
  font-size: 12px;
}

.art-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mat-badge {
  padding: 1px 6px;
  background: #1b365d;
  color: #ffffff;
  font-size: 10.5px;
  font-weight: 700;
  border-radius: 3px;
}

.art-status {
  margin-left: auto;
  font-weight: 700;
  color: #065f46;
}

.art-row {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  color: #5c564e;

  code {
    word-break: break-all;
  }
}

.art-auth-bar {
  display: flex;
  gap: 6px;
  margin-top: 4px;

  select {
    flex: 1;
    font-size: 11.5px;
    padding: 4px 6px;
    border: 1px solid #d9d2c7;
    border-radius: 4px;
    background: transparent;
    color: inherit;
  }
}

.dossier-denied {
  padding: 36px 24px;
  text-align: center;
  background: #fff5f5;
  border: 2px solid #9b1c1c;
  border-radius: 6px;

  &.notfound {
    background: #f8fafc;
    border-color: #64748b;
    .denied-stamp,
    h3 {
      border-color: #64748b;
      color: #334155;
    }
  }

  .denied-stamp {
    display: inline-block;
    padding: 4px 12px;
    border: 2px solid #9b1c1c;
    color: #9b1c1c;
    font-weight: 900;
    letter-spacing: 0.08em;
    margin-bottom: 10px;
  }
  h3 {
    margin: 0 0 6px;
    color: #7f1d1d;
  }
}

.dossier-placeholder {
  background: #ffffff;
  border: 1px solid #dbd4c8;
  border-radius: 6px;
  padding: 20px;
}

.panel-empty {
  padding: 26px;
  text-align: center;
  color: #847b70;
  font-size: 12.5px;
  background: #faf8f5;
  border-radius: 4px;
}

.btn-ink-sm,
.btn-outline-sm,
.btn-crimson-seal {
  padding: 5px 11px;
  font-size: 12px;
  font-weight: 700;
  border-radius: 4px;
  cursor: pointer;
  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
}

.btn-ink-sm {
  background: #181816;
  border: 1px solid #181816;
  color: #ffffff;
}

.btn-outline-sm {
  background: #ffffff;
  border: 1px solid #cbc4b9;
  color: #2b2926;
  &.danger {
    color: #991b1b;
    border-color: #fca5a5;
  }
}

.btn-crimson-seal {
  background: #9b1c1c;
  border: 1px solid #9b1c1c;
  color: #ffffff;
}

@media (max-width: 860px) {
  .desk-masthead {
    flex-direction: column;
  }
  .desk-workspace,
  .rc-grid,
  .mitigation-triple {
    grid-template-columns: 1fr;
  }
}

:global([data-theme='dark']) .verif-desk,
:global(.dark) .verif-desk {
  background: #131518;
  color: #e7e4de;

  .desk-masthead {
    border-bottom-color: #383c44;
  }
  .masthead-kicker code {
    background: #252a33;
    color: #93c5fd;
  }
  .masthead-left h1,
  .ledger-head h2,
  .dh-top h2,
  .panel-toolbar h3,
  .case-row-title {
    color: #f3f1ec;
  }
  .masthead-left p,
  .panel-toolbar p,
  .case-row-meta,
  .case-row-reviewer,
  .dh-meta-line,
  .art-row,
  .rc-foot {
    color: #b4afa6;
  }
  .dev-sandbox-box,
  .oidc-identity-card,
  .case-ledger,
  .dossier-header-card,
  .tab-panel,
  .rc-diff-box,
  .rc-anchor-box,
  .dossier-placeholder {
    background: #1b1e23;
    border-color: #2f343d;
    color: #e7e4de;
  }
  .gate-strip,
  .gate-pill,
  .case-row,
  .record-card,
  .artifact-card,
  .stage-step,
  .persona-btn,
  .ledger-empty,
  .panel-empty,
  .ledger-filter input,
  .btn-outline-sm {
    background: #22262d;
    border-color: #363c47;
    color: #e2dfd9;
  }
  .sandbox-switch-btn {
    color: #93c5fd;
    border-color: #60a5fa;
  }
  .btn-ink-sm {
    background: #2563eb;
    border-color: #2563eb;
  }
  .persona-btn strong {
    color: #f3f1ec;
  }
  .persona-btn.active {
    background: #2563eb;
    border-color: #2563eb;
  }
  .case-row.active {
    background: #1e293b;
    border-color: #3b82f6;
  }
  .case-row-top code,
  .rule-ref {
    color: #93c5fd;
  }
  .d-tab {
    color: #a8a299;
    &.active {
      background: #1b1e23;
      border-color: #2f343d;
      color: #f3f1ec;
    }
  }
  .sealed-crimson-certificate,
  .dossier-denied {
    background: #2a1517;
    border-color: #dc2626;
    .cert-title,
    .cert-time,
    h3 {
      color: #fecaca;
    }
    .cert-digest {
      color: #e5e7eb;
    }
  }
  .seal-blockers-bar,
  .waiver-box {
    background: #2b2112;
    border-color: #b45309;
    color: #fde68a;
  }
  .mitigation-triple,
  .telemetry-card {
    background: #10261c;
    border-color: #15803d;
    color: #d1fae5;
    small {
      color: #6ee7b7;
    }
  }
  .rc-diff-box pre,
  .anc-quote {
    background: #14171b;
    color: #e2e8f0;
  }
}
</style>
