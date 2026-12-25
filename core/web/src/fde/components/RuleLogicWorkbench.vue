<template>
  <section class="rule-logic-page oma-page" aria-label="规则逻辑">
    <!-- ======================================================================= -->
    <!-- STATE 1: PALANTIR OMA FULL-WIDTH BORDERLESS CATALOG TABLE               -->
    <!-- ======================================================================= -->
    <template v-if="!inDetail">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>规则逻辑</h1>
          <span class="oma-count">({{ filteredRules.length }})</span>
          <span class="oma-badge" :class="activeCount > 0 ? 'ok' : 'pending'">
            {{ activeCount }} 条已生效
          </span>
        </div>

        <div class="oma-tools">
          <select v-model="categoryFilter" class="oma-select" aria-label="按规则类型筛选">
            <option v-for="tab in categoryTabs" :key="tab.key" :value="tab.key">
              {{ tab.key === 'all' ? '全部规则分类' : tab.label }} ({{ tab.count }})
            </option>
          </select>

          <label class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model="keyword"
              type="search"
              aria-label="搜索规则名称、ID 或对象"
              placeholder="搜索规则名称、ID 或宿主对象…"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="loading" @click="loadAll">刷新</button>
          <button type="button" class="oma-btn primary" @click="showCreateModal = true">＋ 新建规则逻辑</button>
        </div>
      </header>

      <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
      <p v-if="noticeMsg" role="status" class="banner info">{{ noticeMsg }}</p>

      <div v-if="loading && !rules.length" class="oma-empty">正在读取规则逻辑目录…</div>
      <div v-else-if="!filteredRules.length" class="oma-empty">
        <strong>{{ rules.length ? '没有匹配筛选条件的规则逻辑' : '当前工作区尚未配置规则逻辑' }}</strong>
        <span>围绕本体对象属性构建嵌套条件组与表达式，支持实时对象命中预览与版本快照提案。</span>
        <button type="button" class="oma-btn primary" @click="showCreateModal = true">＋ 新建第一条规则逻辑</button>
      </div>

      <template v-else>
        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="规则逻辑检索表">
            <thead>
              <tr>
                <th>规则名称</th>
                <th>主评估对象</th>
                <th>规则分类</th>
                <th>编译条件摘要</th>
                <th>样例命中</th>
                <th>状态与版本</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in rulePage.items"
                :key="item.id"
                :data-rule-id="item.id"
                @click="selectRule(item.id)"
              >
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge :kind="item.hostObject || 'Organization'" :size="22" />
                    <div class="oma-name-stack">
                      <strong>{{ item.name }}</strong>
                      <code>{{ item.id }}</code>
                    </div>
                  </div>
                </td>
                <td>
                  <span class="host-pill" :style="{ '--hue': objectTone(item.hostObject || 'Organization') }">
                    {{ entityLabel(item.hostObject) }}
                  </span>
                </td>
                <td>
                  <span class="cat-tag" :class="item.logicType">{{ logicTypeLabel(item.logicType) }}</span>
                </td>
                <td>
                  <code class="oma-mono expr-cell">{{ compileGroupExpr(item.rootGroup) }}</code>
                </td>
                <td>
                  <span class="rc-summary">{{ cardSummary(item) }}</span>
                </td>
                <td>
                  <span class="oma-badge" :class="item.activeVersion ? 'ok' : 'pending'">
                    {{ item.activeVersion ? `已生效 v${item.activeVersion}` : `草稿 r${item.revision || 0}` }}
                  </span>
                </td>
                <td class="col-right" @click.stop>
                  <button type="button" class="oma-btn" @click="selectRule(item.id)">打开 →</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <ListPagination v-bind="rulePage.controls" label="规则逻辑目录分页" count-suffix="条规则" />
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA CLOSED-LOOP RULE WORKBENCH (Contract+Cond | Test) -->
    <!-- ======================================================================= -->
    <template v-else-if="current">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ current.name }}</h1>
          <code class="oma-mono">{{ current.id }}</code>
          <router-link
            v-if="current.hostObject"
            class="host-link"
            :style="{ '--hue': objectTone(current.hostObject) }"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: current.hostObject } }"
          >
            <OntologyBadge :kind="current.hostObject" :size="15" />
            <span>{{ entityLabel(current.hostObject) }}</span>
          </router-link>
          <span class="oma-badge" :class="current.activeVersion && !dirty ? 'ok' : 'pending'">
            {{ dirty ? '未保存改动' : current.activeVersion ? `v${current.activeVersion} 已生效` : `草稿 r${current.revision || 0}` }}
          </span>
        </div>

        <div class="oma-tools">
          <button type="button" class="oma-btn" @click="toggleVersionsPanel">
            {{ showVersions ? '收起版本历史' : `版本快照${versions.length ? ` (${versions.length})` : ''}` }}
          </button>
          <button type="button" class="oma-btn" :disabled="saving" @click="saveDraft">
            {{ saving ? '保存中…' : '保存草稿' }}
          </button>
          <button type="button" class="oma-btn primary" :disabled="saving || dirty || !current.revision" @click="openProposalModal">
            提交版本快照 (Proposal)
          </button>
        </div>
      </header>

      <p v-if="errorMsg" role="alert" class="banner err">{{ errorMsg }}</p>
      <p v-if="noticeMsg" role="status" class="banner info">{{ noticeMsg }}</p>

      <!-- Collapsible Version Snapshots & Proposal Diff Strip -->
      <section v-if="showVersions" class="rule-versions-band" aria-label="版本快照与提案对比">
        <div class="vd-head">
          <strong>版本快照与提案对比 (Rule Proposals)</strong>
          <span class="muted">每次变更先保存草稿，再固化为不可变版本快照并对比差异后激活生效</span>
        </div>

        <div v-if="versions.length" class="oma-table-wrap">
          <table class="oma-table" aria-label="规则版本列表">
            <thead>
              <tr>
                <th>版本号</th>
                <th>基线修订</th>
                <th>创建时间</th>
                <th>状态</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="v in versions" :key="v.version">
                <td><code>v{{ v.version }}</code></td>
                <td>r{{ v.revision }}</td>
                <td>{{ formatTime(v.created_at) }}</td>
                <td>
                  <span v-if="current.activeVersion === v.version" class="oma-badge ok">当前生效</span>
                  <span v-else class="oma-badge">历史快照</span>
                </td>
                <td class="col-right">
                  <div class="vd-btns">
                    <button type="button" class="oma-btn" @click="compareWithDraft(v.version)">与当前草稿对比 Diff</button>
                    <button
                      v-if="current.activeVersion !== v.version"
                      type="button"
                      class="oma-btn primary"
                      :disabled="activating"
                      @click="activateVersion(v.version)"
                    >设为生效版本</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="muted">当前规则尚无版本快照。保存草稿后可点击右上角「提交版本快照 (Proposal)」生成 v1.0.0。</p>

        <div v-if="diffReport" class="diff-box" data-proposal-diff>
          <div class="diff-title">
            <strong>Proposal Diff · <code>v{{ diffReport.version }}</code> → 当前已保存草稿</strong>
            <button type="button" class="text-btn" @click="diffReport = null">关闭</button>
          </div>
          <p v-if="!diffReport.changes.length" class="muted">当前已保存草稿与 v{{ diffReport.version }} 内容完全一致，无差异。</p>
          <div v-else class="diff-rows">
            <div v-for="(ch, idx) in diffReport.changes.slice(0, 12)" :key="idx" class="diff-row">
              <span class="op-tag" :class="ch.operation">{{ ch.operation }}</span>
              <code>{{ ch.path }}</code>
              <span class="diff-val">{{ formatDiffVal(ch.before) }} → <b>{{ formatDiffVal(ch.after) }}</b></span>
            </div>
          </div>
        </div>
      </section>

      <div class="oma-closed-loop">
        <!-- Left Pane: Rule Contract + Guardrails + Nested Condition Expression Builder -->
        <div class="oma-loop-main">
          <section class="oma-loop-block" aria-label="概览与业务红线">
            <div class="oma-loop-head">
              <strong>契约意图与治理红线</strong>
              <span class="cat-tag" :class="current.logicType">{{ logicTypeLabel(current.logicType) }}</span>
            </div>

            <div class="meta-edit-row">
              <label class="inline-field">
                <span>规则名称</span>
                <input v-model="current.name" type="text" aria-label="规则名称" @input="markDirty" />
              </label>
              <label class="inline-field">
                <span>规则分类</span>
                <select v-model="current.logicType" aria-label="规则分类" class="oma-select" @change="markDirty">
                  <option value="validation">准入校验 (Validation)</option>
                  <option value="risk">风险预警 (Risk)</option>
                  <option value="trigger">触发行动 (Trigger)</option>
                  <option value="constraint">治理约束 (Constraint)</option>
                  <option value="inference">分类判定 (Inference)</option>
                </select>
              </label>
            </div>

            <label class="intent-box">
              <div class="intent-label">
                <strong>业务意图 (Intent)</strong>
                <small>规则逻辑的自然语言业务真相源，条件组与表达式为其确定性可执行形态</small>
              </div>
              <textarea
                v-model="current.purpose"
                rows="2"
                aria-label="业务意图"
                placeholder="描述该规则要判断的业务条件、适用边界与触发后果…"
                @input="markDirty"
              />
            </label>

            <div class="guardrail-box">
              <label class="guard-line">
                <span class="guard-tag">禁止推理红线 (P1)</span>
                <input
                  v-model="current.prohibition"
                  type="text"
                  aria-label="禁止推理红线"
                  placeholder="声明严禁跨越的业务逻辑红线（如：不得仅凭单一持股比例替代实控权穿透核查）"
                  @input="markDirty"
                />
              </label>
              <label class="guard-line">
                <span class="guard-tag">转人工条件 (R1)</span>
                <input
                  v-model="current.reviewWhen"
                  type="text"
                  aria-label="转人工条件"
                  placeholder="声明缺证或边界异常时转人工复核的触发条件"
                  @input="markDirty"
                />
              </label>
            </div>
          </section>

          <section class="oma-loop-block" aria-label="嵌套条件与表达式求值">
            <div class="oma-loop-head">
              <strong>本体对象输入与嵌套条件求值</strong>
              <label class="host-picker">
                <span>主评估对象</span>
                <select v-model="current.hostObject" aria-label="主评估对象" class="oma-select" @change="onHostObjectChange">
                  <option v-for="e in entities" :key="e.key" :value="e.key">{{ e.label }} ({{ e.key }})</option>
                </select>
              </label>
            </div>

            <div class="inputs-canvas">
              <div class="input-node primary">
                <i class="node-dot" :style="{ background: objectTone(current.hostObject) }" aria-hidden="true" />
                <strong>{{ current.hostObject }}（{{ entityLabel(current.hostObject) }}）</strong>
                <span class="role-badge">Primary</span>
              </div>

              <template v-if="availableHostRelations.length">
                <span class="join-arrow" aria-hidden="true">→</span>
                <div class="joined-pills" role="group" aria-label="跨关系关联对象">
                  <button
                    v-for="rel in availableHostRelations"
                    :key="rel.key"
                    type="button"
                    class="join-pill"
                    :class="{ selected: current.joinedRelations.includes(rel.key) }"
                    @click="toggleJoinedRelation(rel.key)"
                  >
                    <i class="node-dot" :style="{ background: objectTone(peerEntityKey(rel, current.hostObject)) }" aria-hidden="true" />
                    <code>{{ rel.key }}</code>
                    <span>→ {{ entityLabel(peerEntityKey(rel, current.hostObject)) }}（{{ rel.label }}）</span>
                  </button>
                </div>
              </template>
            </div>

            <div class="filter-group" :class="current.rootGroup.combinator">
              <div class="fg-bar">
                <div class="fg-mode">
                  <i class="fg-dot" aria-hidden="true" />
                  <select
                    v-model="current.rootGroup.combinator"
                    aria-label="根条件组逻辑"
                    class="fg-select"
                    @change="markDirty"
                  >
                    <option value="all">All of the following is true（全部满足 · AND）</option>
                    <option value="any">Any of the following is true（任一满足 · OR）</option>
                    <option value="not">None of the following is true（全部不满足 · NOT）</option>
                  </select>
                </div>
                <div class="fg-actions">
                  <button type="button" class="mini-btn" @click="addCondition(current.rootGroup)">＋ 添加条件</button>
                  <button type="button" class="mini-btn" @click="addSubGroup(current.rootGroup)">＋ 嵌套条件组</button>
                </div>
              </div>

              <div class="fg-children">
                <template v-for="(item, idx) in current.rootGroup.items" :key="item.id">
                  <div v-if="item.kind === 'condition'" class="cond-row">
                    <span class="cond-join" :class="current.rootGroup.combinator">{{ combinatorBadge(current.rootGroup.combinator, idx) }}</span>
                    <button
                      type="button"
                      class="mode-chip"
                      :class="{ expr: item.mode === 'expression' }"
                      :title="item.mode === 'property' ? '点击切换为公式表达式' : '点击切换为对象属性选择'"
                      @click="toggleCondMode(item)"
                    >
                      {{ item.mode === 'property' ? 'VALUE OF' : 'EXPRESSION' }}
                    </button>

                    <select
                      v-if="item.mode === 'property'"
                      v-model="item.field"
                      class="prop-select"
                      :aria-label="`条件 ${idx + 1} 属性`"
                      @change="markDirty"
                    >
                      <option v-for="opt in availableProperties" :key="opt.field" :value="opt.field">
                        {{ opt.display }}
                      </option>
                    </select>
                    <input
                      v-else
                      v-model="item.lhsExpr"
                      type="text"
                      class="expr-input"
                      :aria-label="`条件 ${idx + 1} 表达式`"
                      placeholder="如 exposure_amount_fen / max(1, appraised_value_fen)"
                      @input="markDirty"
                    />

                    <select
                      v-model="item.operator"
                      class="op-select"
                      :aria-label="`条件 ${idx + 1} 运算符`"
                      @change="markDirty"
                    >
                      <option v-for="op in operatorOptions" :key="op.value" :value="op.value">{{ op.label }}</option>
                    </select>

                    <template v-if="item.operator !== 'non_empty'">
                      <select
                        v-if="item.mode === 'property' && isBooleanField(item.field)"
                        v-model="item.value"
                        class="val-input bool"
                        :aria-label="`条件 ${idx + 1} 比较值`"
                        @change="markDirty"
                      >
                        <option value="true">true</option>
                        <option value="false">false</option>
                      </select>
                      <input
                        v-else
                        v-model="item.value"
                        type="text"
                        class="val-input"
                        :aria-label="`条件 ${idx + 1} 比较值`"
                        placeholder="阈值或字面量"
                        @input="markDirty"
                      />
                    </template>

                    <button
                      v-if="current.rootGroup.items.length > 1"
                      type="button"
                      class="del-btn"
                      :aria-label="`删除条件 ${idx + 1}`"
                      @click="removeGroupItem(current.rootGroup, idx)"
                    >×</button>
                  </div>

                  <div v-else class="filter-group nested" :class="item.combinator">
                    <div class="fg-bar">
                      <div class="fg-mode">
                        <span class="cond-join" :class="current.rootGroup.combinator">{{ combinatorBadge(current.rootGroup.combinator, idx) }}</span>
                        <i class="fg-dot" aria-hidden="true" />
                        <select
                          v-model="item.combinator"
                          aria-label="嵌套条件组逻辑"
                          class="fg-select"
                          @change="markDirty"
                        >
                          <option value="any">Any of the following is true（任一满足 · OR）</option>
                          <option value="all">All of the following is true（全部满足 · AND）</option>
                          <option value="not">None of the following is true（全部不满足 · NOT）</option>
                        </select>
                      </div>
                      <div class="fg-actions">
                        <button type="button" class="mini-btn" @click="addCondition(item)">＋ 添加子条件</button>
                        <button type="button" class="del-btn" aria-label="删除嵌套条件组" @click="removeGroupItem(current.rootGroup, idx)">×</button>
                      </div>
                    </div>

                    <div class="fg-children">
                      <div v-for="(sub, sIdx) in item.items" :key="sub.id" class="cond-row">
                        <template v-if="sub.kind === 'condition'">
                          <span class="cond-join" :class="item.combinator">{{ combinatorBadge(item.combinator, sIdx) }}</span>
                          <button
                            type="button"
                            class="mode-chip"
                            :class="{ expr: sub.mode === 'expression' }"
                            @click="toggleCondMode(sub)"
                          >
                            {{ sub.mode === 'property' ? 'VALUE OF' : 'EXPRESSION' }}
                          </button>
                          <select
                            v-if="sub.mode === 'property'"
                            v-model="sub.field"
                            class="prop-select"
                            :aria-label="`子条件 ${sIdx + 1} 属性`"
                            @change="markDirty"
                          >
                            <option v-for="opt in availableProperties" :key="opt.field" :value="opt.field">
                              {{ opt.display }}
                            </option>
                          </select>
                          <input
                            v-else
                            v-model="sub.lhsExpr"
                            type="text"
                            class="expr-input"
                            :aria-label="`子条件 ${sIdx + 1} 表达式`"
                            placeholder="算术或比值表达式"
                            @input="markDirty"
                          />
                          <select v-model="sub.operator" class="op-select" :aria-label="`子条件 ${sIdx + 1} 运算符`" @change="markDirty">
                            <option v-for="op in operatorOptions" :key="op.value" :value="op.value">{{ op.label }}</option>
                          </select>
                          <template v-if="sub.operator !== 'non_empty'">
                            <select
                              v-if="sub.mode === 'property' && isBooleanField(sub.field)"
                              v-model="sub.value"
                              class="val-input bool"
                              :aria-label="`子条件 ${sIdx + 1} 比较值`"
                              @change="markDirty"
                            >
                              <option value="true">true</option>
                              <option value="false">false</option>
                            </select>
                            <input
                              v-else
                              v-model="sub.value"
                              type="text"
                              class="val-input"
                              :aria-label="`子条件 ${sIdx + 1} 比较值`"
                              placeholder="阈值或字面量"
                              @input="markDirty"
                            />
                          </template>
                          <button
                            v-if="item.items.length > 1"
                            type="button"
                            class="del-btn"
                            :aria-label="`删除子条件 ${sIdx + 1}`"
                            @click="removeGroupItem(item, sIdx)"
                          >×</button>
                        </template>
                      </div>
                    </div>
                  </div>
                </template>
              </div>

              <div class="compiled-strip">
                <span>编译求值式</span>
                <code>{{ compiledExpression }}</code>
              </div>
            </div>
          </section>
        </div>

        <!-- Right Pane: Persistent Rule Output + Live Sample Instance Hit Preview + Dry-Run -->
        <aside class="oma-loop-bench" aria-label="规则输出与实时命中预览">
          <div class="oma-loop-head">
            <strong>规则输出与实时命中验证</strong>
            <span class="oma-badge ok">
              命中 {{ matchedPreviewCount }} / {{ previewRows.length }} 样例
            </span>
          </div>

          <div class="output-schema-stack">
            <label class="schema-select">
              <span>严重级别</span>
              <select v-model="current.severity" aria-label="输出严重级别" class="oma-select" @change="markDirty">
                <option v-for="sev in severityOptions" :key="sev" :value="sev">{{ sev }}</option>
                <option v-if="current.severity && !severityOptions.includes(current.severity)" :value="current.severity">{{ current.severity }}</option>
              </select>
            </label>
            <label class="schema-select">
              <span>触发动作</span>
              <select v-model="current.actionRef" aria-label="触发下游行动" class="oma-select" @change="markDirty">
                <option v-if="current.actionRef && !presetActionRefs.includes(current.actionRef) && !actions.some(a => a.key === current?.actionRef)" :value="current.actionRef">{{ current.actionRef }}</option>
                <option v-for="preset in presetActionRefs" :key="preset" :value="preset">{{ preset }}</option>
                <option v-for="act in actions" :key="act.key" :value="act.key">{{ act.label }} ({{ act.key }})</option>
              </select>
            </label>
          </div>

          <div class="preview-table-wrap">
            <table class="oma-table" aria-label="实时样例对象命中预览">
              <thead>
                <tr>
                  <th>样例对象</th>
                  <th>关键输入值</th>
                  <th>求值结果</th>
                  <th class="col-right">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in previewRows" :key="row.id">
                  <td>
                    <div class="inst-cell">
                      <OntologyBadge :kind="row.entityType" :size="16" />
                      <strong>{{ row.label }}</strong>
                      <code>({{ row.id }})</code>
                    </div>
                  </td>
                  <td><code class="fact-summary">{{ row.factSummary }}</code></td>
                  <td>
                    <span class="eval-pill" :class="row.status">
                      {{ row.verdictText }}
                    </span>
                  </td>
                  <td class="col-right">
                    <router-link
                      class="inspect-link"
                      :to="{ name: 'CognitiveObjectExplorer', query: { ...context, type: row.entityType, instance: row.id } }"
                    >查看 ↗</router-link>
                  </td>
                </tr>
                <tr v-if="!previewRows.length">
                  <td colspan="4" class="empty-td">当前样例库暂无 {{ entityLabel(current.hostObject) }} 实例，可在下方输入 JSON 参数试算。</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="dryrun-box" aria-label="JSON 试算台">
            <div class="dr-head">
              <strong>单次参数 JSON 试算 {{ current.activeVersion && !dirty ? `（服务端 v${current.activeVersion}）` : '（草稿实时求值）' }}</strong>
              <button type="button" class="oma-btn primary" :disabled="runningDryRun" @click="executeDryRun">
                {{ runningDryRun ? '求值中…' : '▷ 执行求值' }}
              </button>
            </div>
            <textarea v-model="dryRunInput" rows="3" class="code-area" aria-label="试算输入 JSON" />
            <div v-if="dryRunResult" class="dr-result" data-dryrun-result>
              <span class="eval-pill" :class="dryRunResult.tone">{{ dryRunResult.badge }}</span>
              <code>{{ dryRunResult.detail }}</code>
            </div>
          </div>
        </aside>
      </div>
    </template>

    <!-- Create Rule Logic Modal (Teleported to body) -->
    <Teleport to="body">
      <div v-if="showCreateModal" class="modal-backdrop" role="dialog" aria-modal="true" aria-label="新建规则逻辑" @click.self="showCreateModal = false">
        <form class="modal-card" @submit.prevent="confirmCreate">
          <h3>新建规则逻辑 (Rule logic)</h3>
          <p class="muted">围绕本体对象定义确定性筛选条件组与阈值表达式，保存至共享规则资产库。</p>
          <label class="modal-field">
            <span>规则名称</span>
            <input v-model="newForm.name" type="text" required aria-label="新规则名称" placeholder="如：授信敞口资产负债率预警" />
          </label>
          <div class="modal-two">
            <label class="modal-field">
              <span>主评估对象</span>
              <select v-model="newForm.hostObject" aria-label="新规则主评估对象">
                <option v-for="e in entities" :key="e.key" :value="e.key">{{ e.label }} ({{ e.key }})</option>
              </select>
            </label>
            <label class="modal-field">
              <span>规则分类</span>
              <select v-model="newForm.logicType" aria-label="新规则分类">
                <option value="validation">准入校验 (Validation)</option>
                <option value="risk">风险预警 (Risk)</option>
                <option value="trigger">触发行动 (Trigger)</option>
                <option value="constraint">治理约束 (Constraint)</option>
              </select>
            </label>
          </div>
          <label class="modal-field">
            <span>业务意图 (Intent)</span>
            <textarea v-model="newForm.purpose" rows="2" aria-label="新规则业务意图" placeholder="简述该规则的业务判断目的与触发动作…" />
          </label>
          <div class="auto-id-bar" aria-label="系统自动分配规则标识">
            <span>系统自动分配标识</span>
            <code data-generated-rule-id>{{ previewGeneratedId }}</code>
          </div>
          <footer class="modal-foot">
            <button type="button" class="ghost-btn" @click="showCreateModal = false">取消</button>
            <button type="submit" class="primary-btn">创建并配置条件组</button>
          </footer>
        </form>
      </div>
    </Teleport>

    <!-- Submit Version Snapshot (Proposal) Modal (Teleported to body) -->
    <Teleport to="body">
      <div v-if="showProposalModal" class="modal-backdrop" role="dialog" aria-modal="true" aria-label="提交版本快照" @click.self="showProposalModal = false">
        <form class="modal-card" @submit.prevent="submitProposalVersion">
          <h3>提交版本快照 (Rule Proposal)</h3>
          <p class="muted">基于当前已保存草稿（修订 r{{ current?.revision }}）固化不可变版本快照，并可立即激活为线上生效规则。</p>
          <label class="modal-field">
            <span>语义化版本号</span>
            <input v-model="proposalVersionInput" type="text" required pattern="^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?$" aria-label="快照版本号" placeholder="如 1.0.0" />
          </label>
          <label class="check-row">
            <input v-model="activateImmediately" type="checkbox" />
            <span>保存快照后立即设为当前生效版本</span>
          </label>
          <footer class="modal-foot">
            <button type="button" class="ghost-btn" @click="showProposalModal = false">取消</button>
            <button type="submit" class="primary-btn" :disabled="submittingVersion">
              {{ submittingVersion ? '提交中…' : '确认提交快照' }}
            </button>
          </footer>
        </form>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { getOntologyDraft, type DesignAction, type DesignEntity, type DesignRelation } from '../api/ontologyDesign.api'
import { objectTone } from '../composables/objectTone'
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import OntologyBadge from './OntologyBadge.vue'

type Combinator = 'all' | 'any' | 'not'
type Operator = 'eq' | 'neq' | 'gt' | 'gte' | 'lt' | 'lte' | 'contains' | 'non_empty'
type RuleCategory = 'validation' | 'risk' | 'trigger' | 'constraint' | 'inference'

export interface FilterCondition {
  id: string
  kind: 'condition'
  mode: 'property' | 'expression'
  field: string
  lhsExpr: string
  operator: Operator
  value: string
}

export interface FilterGroup {
  id: string
  kind: 'group'
  combinator: Combinator
  items: Array<FilterCondition | FilterGroup>
}

interface RuleLogicModel {
  id: string
  name: string
  purpose: string
  logicType: RuleCategory
  hostObject: string
  joinedRelations: string[]
  rootGroup: FilterGroup
  prohibition: string
  reviewWhen: string
  requiredFields: string[]
  severity: string
  actionRef: string
  revision: number
  activeVersion: string
}

interface VersionEntry {
  version: string
  revision: number
  created_at: string
  created_by: string
}

interface DiffChange {
  path: string
  operation: string
  before: unknown
  after: unknown
}

interface GraphInstance {
  id: string
  entityType: string
  label: string
  props: Record<string, unknown>
}

interface GraphEdge {
  relationType: string
  source: string
  target: string
}

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const resourceCounts = inject(resourceCountsKey, {})

const entities = ref<DesignEntity[]>([])
const relations = ref<DesignRelation[]>([])
const actions = ref<DesignAction[]>([])
const instances = ref<GraphInstance[]>([])
const instanceEdges = ref<GraphEdge[]>([])

const rules = ref<RuleLogicModel[]>([])
const current = ref<RuleLogicModel | null>(null)
const loading = ref(false)
const saving = ref(false)
const dirty = ref(false)
const errorMsg = ref('')
const noticeMsg = ref('')

const categoryFilter = ref<'all' | RuleCategory>('all')
const keyword = ref('')

const inDetail = computed(() => Boolean(route.query.logic_id) && Boolean(current.value))

function backToRuleCatalog() {
  if (dirty.value && !window.confirm('当前规则有未保存修改，确定放弃修改并返回目录？')) return
  dirty.value = false
  const nextQuery: Record<string, any> = { ...route.query }
  delete nextQuery.logic_id
  void router.replace({ query: nextQuery })
}

function toggleVersionsPanel() {
  showVersions.value = !showVersions.value
  if (showVersions.value) {
    void loadVersions()
  }
}

useOntologyDetailNav(() => {
  if (!inDetail.value || !current.value) return null
  return {
    backLabel: '返回规则逻辑',
    title: current.value.name,
    subtitle: current.value.id,
    badgeKind: current.value.hostObject || current.value.id,
    badgeResource: 'object',
    statusLabel: dirty.value
      ? '未保存'
      : current.value.activeVersion
        ? `v${current.value.activeVersion}`
        : `草稿 r${current.value.revision || 0}`,
    statusTone: current.value.activeVersion && !dirty.value ? 'ok' : 'pending',
    summary: [
      { label: '主评估对象', value: entityLabel(current.value.hostObject) },
      { label: '条件与关联', value: `${current.value.rootGroup.items.length} 项条件 · ${current.value.joinedRelations.length} 项关联` },
      { label: '实时样例命中', value: `${matchedPreviewCount.value} / ${previewRows.value.length} 命中` },
      { label: '输出严重级别', value: current.value.severity },
    ],
    tabs: [],
    activeTab: 'closed-loop',
    onBack: backToRuleCatalog,
    onSelectTab: () => {},
  }
})

const showVersions = ref(false)
const versions = ref<VersionEntry[]>([])
const activating = ref(false)
const diffReport = ref<{ version: string; changes: DiffChange[] } | null>(null)

const dryRunInput = ref('{}')
const runningDryRun = ref(false)
const dryRunResult = ref<{ badge: string; tone: string; detail: string } | null>(null)

const showCreateModal = ref(false)
const newForm = reactive({
  name: '',
  hostObject: 'Organization',
  logicType: 'risk' as RuleCategory,
  purpose: '',
})

function generateSystemRuleId(hostObject: string, logicType: RuleCategory, rawName: string): string {
  const hostAliases: Record<string, string> = {
    Organization: 'ORG',
    NaturalPerson: 'PERSON',
    CreditFacility: 'FACILITY',
    CollateralAsset: 'COLLATERAL',
    BusinessContract: 'CONTRACT',
  }
  const catAliases: Record<RuleCategory, string> = {
    risk: 'RISK',
    validation: 'GATE',
    trigger: 'TRIGGER',
    constraint: 'POLICY',
    inference: 'INFER',
  }
  const hostToken =
    hostAliases[hostObject] ||
    hostObject
      .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
      .replace(/[^A-Za-z0-9]+/g, '_')
      .replace(/^_+|_+$/g, '')
      .toUpperCase()
      .slice(0, 14) ||
    'OBJECT'
  const catToken = catAliases[logicType] || 'RULE'
  const existingIds = new Set(rules.value.map(r => r.id.toUpperCase()))

  const alphaTokens = (rawName.match(/[A-Za-z][A-Za-z0-9]*/g) || [])
    .join('_')
    .toUpperCase()
    .slice(0, 18)

  if (alphaTokens.length >= 2) {
    const base = `RULE_${hostToken}_${catToken}_${alphaTokens}`
    if (!existingIds.has(base)) return base
    let seq = 2
    while (existingIds.has(`${base}_${String(seq).padStart(2, '0')}`)) seq++
    return `${base}_${String(seq).padStart(2, '0')}`
  }

  const prefix = `RULE_${hostToken}_${catToken}_`
  let seq = 1
  while (existingIds.has(`${prefix}${String(seq).padStart(3, '0')}`)) seq++
  return `${prefix}${String(seq).padStart(3, '0')}`
}

const previewGeneratedId = computed(() =>
  generateSystemRuleId(newForm.hostObject || 'Organization', newForm.logicType, newForm.name),
)

const showProposalModal = ref(false)
const proposalVersionInput = ref('1.0.0')
const activateImmediately = ref(true)
const submittingVersion = ref(false)

const severityOptions = [
  'HIGH_REDLINE',
  'BLOCK_APPROVAL',
  'TRIGGER_ACTION',
  'MANUAL_REVIEW',
  'MEDIUM_WARN',
  'LOW_NOTICE',
  'PASS_GATE',
]

const presetActionRefs = [
  '冻结自动批复 · 触发总行授信合规双签复核',
  '阻断放款出账 · 要求追加保证金或补充合格押品',
  '派发尽调补件任务 · 核收承租方放弃优先购买权及破租承诺函(M78)',
  '转人工审查 · 强制绑定实际控制人及配偶连带责任保证担保',
  '触发人工双签复核 / 冻结自动批复',
  '生成尽调风险预警单 (IssueAlert)',
  '派发材料补件行动请求',
]

const operatorOptions: Array<{ value: Operator; label: string }> = [
  { value: 'eq', label: '等于 is (==)' },
  { value: 'neq', label: '不等于 (!=)' },
  { value: 'gt', label: '大于 (>)' },
  { value: 'gte', label: '大于等于 (>=)' },
  { value: 'lt', label: '小于 (<)' },
  { value: 'lte', label: '小于等于 (<=)' },
  { value: 'contains', label: '包含 contains' },
  { value: 'non_empty', label: '已填写 non_empty' },
]

function uid(prefix = 'n') {
  return `${prefix}_${Math.random().toString(36).slice(2, 9)}`
}

function entityLabel(key?: string) {
  if (!key) return '未绑定对象'
  return entities.value.find(e => e.key === key)?.label || key
}

function logicTypeLabel(t: RuleCategory) {
  const map: Record<RuleCategory, string> = {
    validation: '准入校验',
    risk: '风险预警',
    trigger: '触发行动',
    constraint: '治理约束',
    inference: '分类判定',
  }
  return map[t] || '规则逻辑'
}

const activeCount = computed(() => rules.value.filter(r => Boolean(r.activeVersion)).length)

const categoryTabs = computed(() => {
  const countOf = (k: RuleCategory) => rules.value.filter(r => r.logicType === k).length
  return [
    { key: 'all' as const, label: '全部', count: rules.value.length },
    { key: 'validation' as const, label: '准入校验', count: countOf('validation') },
    { key: 'risk' as const, label: '风险预警', count: countOf('risk') },
    { key: 'trigger' as const, label: '触发行动', count: countOf('trigger') },
    { key: 'constraint' as const, label: '治理约束', count: countOf('constraint') },
  ]
})

const filteredRules = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return rules.value.filter(r => {
    if (categoryFilter.value !== 'all' && r.logicType !== categoryFilter.value) return false
    if (!q) return true
    return [r.name, r.id, r.purpose, r.hostObject, entityLabel(r.hostObject)].some(v => v?.toLowerCase().includes(q))
  })
})

const rulePage = useLocalList(
  () => filteredRules.value,
  () => [categoryFilter.value, keyword.value]
)

function sourceEndpoints(rel: DesignRelation): string[] {
  return Array.from(new Set([
    ...(rel.source_types ?? []),
    ...rel.source.split(' / ').map(s => s.trim()),
  ].filter(Boolean)))
}

function targetEndpoints(rel: DesignRelation): string[] {
  return Array.from(new Set([
    ...(rel.target_types ?? []),
    ...rel.target.split(' / ').map(s => s.trim()),
  ].filter(Boolean)))
}

function endpointSet(rel: DesignRelation): string[] {
  return Array.from(new Set([...sourceEndpoints(rel), ...targetEndpoints(rel)]))
}

function peerEntityKey(rel: DesignRelation, hostKey: string): string {
  const srcs = sourceEndpoints(rel)
  const tgts = targetEndpoints(rel)
  if (srcs.includes(hostKey) && !tgts.includes(hostKey)) {
    return tgts[0] || hostKey
  }
  if (tgts.includes(hostKey) && !srcs.includes(hostKey)) {
    return srcs[0] || hostKey
  }
  return tgts.find(k => k === hostKey) || tgts[0] || srcs[0] || hostKey
}

const availableHostRelations = computed(() => {
  const host = current.value?.hostObject
  if (!host) return []
  return relations.value.filter(r => endpointSet(r).includes(host))
})

interface PropOption {
  field: string
  bareKey: string
  ownerKey: string
  type: string
  display: string
}

const availableProperties = computed<PropOption[]>(() => {
  const cur = current.value
  if (!cur) return []
  const out: PropOption[] = []
  const seen = new Set<string>()
  const pushEntity = (entKey: string, prefixOwner: boolean) => {
    const ent = entities.value.find(e => e.key === entKey)
    if (!ent) return
    for (const p of ent.properties) {
      const field = prefixOwner ? `${ent.key}.${p.key}` : p.key
      if (seen.has(field)) continue
      seen.add(field)
      out.push({
        field,
        bareKey: p.key,
        ownerKey: ent.key,
        type: p.type,
        display: `${ent.key}.${p.key} ${p.label}`,
      })
    }
  }
  pushEntity(cur.hostObject, false)
  for (const relKey of cur.joinedRelations) {
    const rel = relations.value.find(r => r.key === relKey)
    if (rel) pushEntity(peerEntityKey(rel, cur.hostObject), true)
  }
  if (!out.length) {
    out.push({ field: 'value', bareKey: 'value', ownerKey: cur.hostObject, type: 'string', display: `${cur.hostObject}.value` })
  }
  return out
})

function propTypeOf(field: string): string {
  const found = availableProperties.value.find(p => p.field === field || p.bareKey === field)
  return found?.type || 'string'
}

function isBooleanField(field: string): boolean {
  const t = propTypeOf(field).toLowerCase()
  return t === 'bool' || t === 'boolean'
}

function isNumericField(field: string): boolean {
  const t = propTypeOf(field).toLowerCase()
  return ['int', 'integer', 'long', 'float', 'double', 'number', 'decimal', 'money_fen', 'rate_bps'].includes(t)
}

function scalarPortType(ontoType: string): string {
  const t = ontoType.toLowerCase()
  if (t === 'bool' || t === 'boolean') return 'Boolean'
  if (['int', 'integer', 'long', 'money_fen', 'rate_bps'].includes(t)) return 'Number'
  if (['float', 'double', 'number', 'decimal'].includes(t)) return 'Number'
  return 'String'
}

function sanitizeVar(field: string): string {
  return field.includes('.') ? field.split('.').pop()! : field
}

function formatLiteral(cond: FilterCondition): string {
  const raw = String(cond.value ?? '').trim()
  if (raw === 'true' || raw === 'false') return raw
  if (raw !== '' && !Number.isNaN(Number(raw)) && (cond.mode === 'expression' || isNumericField(cond.field) || ['gt', 'gte', 'lt', 'lte'].includes(cond.operator))) {
    return String(Number(raw))
  }
  return `'${raw.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

function compileConditionExpr(cond: FilterCondition): string {
  const lhs = cond.mode === 'expression'
    ? (cond.lhsExpr.trim() || '0').replace(/\b[A-Z][A-Za-z0-9_]*\.([a-zA-Z_][a-zA-Z0-9_]*)\b/g, '$1')
    : sanitizeVar(cond.field || 'value')
  if (cond.operator === 'non_empty') return `${lhs} != ''`
  if (cond.operator === 'contains') return `${lhs} == ${formatLiteral(cond)}`
  const opMap: Record<Exclude<Operator, 'contains' | 'non_empty'>, string> = {
    eq: '==',
    neq: '!=',
    gt: '>',
    gte: '>=',
    lt: '<',
    lte: '<=',
  }
  return `${lhs} ${opMap[cond.operator]} ${formatLiteral(cond)}`
}

function compileGroupExpr(group: FilterGroup): string {
  if (!group.items.length) return 'true'
  const parts = group.items.map(item =>
    item.kind === 'condition' ? compileConditionExpr(item) : `(${compileGroupExpr(item)})`,
  )
  if (group.combinator === 'not') {
    return `!(${parts.join(' || ')})`
  }
  const joiner = group.combinator === 'all' ? ' && ' : ' || '
  return parts.join(joiner)
}

const compiledExpression = computed(() =>
  current.value ? compileGroupExpr(current.value.rootGroup) : 'true',
)

function extractReferencedVars(expr: string): string[] {
  const reserved = new Set(['true', 'false', 'null', 'min', 'max', 'abs', 'round', 'len', 'date_diff'])
  const tokens = expr.match(/\b[a-zA-Z_][a-zA-Z0-9_]*\b/g) ?? []
  return Array.from(new Set(tokens.filter(t => !reserved.has(t))))
}

function buildDraftPayload(rule: RuleLogicModel) {
  const expr = compileGroupExpr(rule.rootGroup)
  const vars = extractReferencedVars(expr)
  const inputs = vars.map(name => {
    const opt = availableProperties.value.find(p => p.bareKey === name || p.field === name)
    let inferred = opt ? scalarPortType(opt.type) : 'String'
    if (!opt) {
      if (new RegExp(`\\b${name}\\s*(?:==|!=)\\s*(?:true|false)\\b`).test(expr)) inferred = 'Boolean'
      else if (new RegExp(`\\b${name}\\s*(?:>|>=|<|<=|\\+|\\-|\\*|\\/)`).test(expr) || new RegExp(`max\\([^)]*\\b${name}\\b`).test(expr)) inferred = 'Number'
    }
    return { name, type: inferred, required: true }
  })
  return {
    id: rule.id,
    name: rule.name,
    purpose: rule.purpose,
    revision: rule.revision,
    contract: {
      inputs,
      output: { name: 'matched', type: 'Boolean', description: `${rule.severity} · ${rule.actionRef}` },
    },
    implementation: {
      kind: 'rule',
      config: {
        editor: {
          ruleMode: 'expression',
          expression: expr,
          rules: [],
          complexCondition: false,
          evidence: [],
        },
        ruleLogic: {
          logicType: rule.logicType,
          hostObject: rule.hostObject,
          joinedRelations: rule.joinedRelations,
          rootGroup: rule.rootGroup,
          prohibition: rule.prohibition,
          reviewWhen: rule.reviewWhen,
          requiredFields: rule.requiredFields,
          severity: rule.severity,
          actionRef: rule.actionRef,
        },
      },
    },
    tests: { cases: [] },
  }
}

function parseDraftToRule(raw: Record<string, any>, activeVersion = ''): RuleLogicModel {
  const impl = raw.implementation || {}
  const cfg = impl.config || {}
  const rl = cfg.ruleLogic || {}
  const ed = cfg.editor || {}

  let rootGroup: FilterGroup | undefined = rl.rootGroup
  if (!rootGroup || !Array.isArray(rootGroup.items)) {
    const legacyRules = Array.isArray(ed.rules) ? ed.rules : []
    const items: FilterCondition[] = legacyRules.length
      ? legacyRules.map((r: any) => ({
          id: uid('c'),
          kind: 'condition',
          mode: 'property',
          field: String(r.fact || 'value'),
          lhsExpr: '',
          operator: (['eq', 'neq', 'gt', 'gte', 'lt', 'lte', 'contains', 'non_empty'].includes(r.operator) ? r.operator : 'eq') as Operator,
          value: String(r.value ?? ''),
        }))
      : [{
          id: uid('c'),
          kind: 'condition',
          mode: ed.expression ? 'expression' : 'property',
          field: 'credit_code',
          lhsExpr: String(ed.expression || '1'),
          operator: ed.expression ? 'eq' : 'non_empty',
          value: ed.expression ? 'true' : '',
        }]
    rootGroup = { id: uid('g'), kind: 'group', combinator: 'all', items }
  }

  return {
    id: String(raw.id),
    name: String(raw.name || raw.id),
    purpose: String(raw.purpose || raw.intent || ''),
    logicType: (rl.logicType || 'risk') as RuleCategory,
    hostObject: String(rl.hostObject || entities.value[0]?.key || 'Organization'),
    joinedRelations: Array.isArray(rl.joinedRelations) ? [...rl.joinedRelations] : [],
    rootGroup: JSON.parse(JSON.stringify(rootGroup)),
    prohibition: String(rl.prohibition || (Array.isArray(ed.prohibitions) ? ed.prohibitions[0] || '' : '')),
    reviewWhen: String(rl.reviewWhen || (Array.isArray(ed.reviewWhen) ? ed.reviewWhen[0] || '' : '')),
    requiredFields: Array.isArray(rl.requiredFields) ? [...rl.requiredFields] : [],
    severity: String(rl.severity || 'HIGH_REDLINE'),
    actionRef: String(rl.actionRef || '触发人工双签复核 / 冻结自动批复'),
    revision: Number(raw.revision || 0),
    activeVersion,
  }
}

// Safe client-side evaluator for Live Object Instance Preview
function evalArithmeticExpr(expr: string, facts: Record<string, unknown>): number | boolean | string | undefined {
  const normalized = expr.replace(/\b[A-Z][A-Za-z0-9_]*\.([a-zA-Z_][a-zA-Z0-9_]*)\b/g, '$1')
  const vars = extractReferencedVars(normalized)
  for (const v of vars) {
    if (!(v in facts) || facts[v] === undefined || facts[v] === null || facts[v] === '') return undefined
  }
  try {
    const fn = new Function(
      'facts',
      'min',
      'max',
      'abs',
      'round',
      `const { ${vars.join(', ')} } = facts; return (${normalized});`,
    )
    return fn(
      facts,
      Math.min,
      Math.max,
      Math.abs,
      (v: number, d = 0) => Number(Math.round(Number(v + 'e' + d)) + 'e-' + d),
    )
  } catch {
    return undefined
  }
}

function evalLeaf(cond: FilterCondition, facts: Record<string, unknown>): boolean | 'missing' {
  let actual: unknown
  if (cond.mode === 'expression') {
    actual = evalArithmeticExpr(cond.lhsExpr, facts)
    if (actual === undefined) return 'missing'
  } else {
    const bare = sanitizeVar(cond.field)
    actual = facts[cond.field] ?? facts[bare]
    if (actual === undefined || actual === null || actual === '') {
      return cond.operator === 'non_empty' ? false : 'missing'
    }
  }

  if (cond.operator === 'non_empty') return String(actual).trim().length > 0
  const targetRaw = String(cond.value ?? '').trim()
  if (cond.operator === 'contains') return String(actual).toLowerCase().includes(targetRaw.toLowerCase())

  if (typeof actual === 'boolean' || targetRaw === 'true' || targetRaw === 'false') {
    const aBool = actual === true || actual === 'true'
    const bBool = targetRaw === 'true'
    return cond.operator === 'neq' ? aBool !== bBool : aBool === bBool
  }

  const aNum = Number(actual)
  const bNum = Number(targetRaw)
  if (!Number.isNaN(aNum) && !Number.isNaN(bNum) && targetRaw !== '') {
    if (cond.operator === 'eq') return aNum === bNum
    if (cond.operator === 'neq') return aNum !== bNum
    if (cond.operator === 'gt') return aNum > bNum
    if (cond.operator === 'gte') return aNum >= bNum
    if (cond.operator === 'lt') return aNum < bNum
    if (cond.operator === 'lte') return aNum <= bNum
  }

  const aStr = String(actual)
  if (cond.operator === 'eq') return aStr === targetRaw
  if (cond.operator === 'neq') return aStr !== targetRaw
  return false
}

function evalFilterGroup(group: FilterGroup, facts: Record<string, unknown>): boolean | 'missing' {
  if (!group.items.length) return false
  let sawMissing = false
  if (group.combinator === 'all') {
    for (const item of group.items) {
      const r = item.kind === 'condition' ? evalLeaf(item, facts) : evalFilterGroup(item, facts)
      if (r === false) return false
      if (r === 'missing') sawMissing = true
    }
    return sawMissing ? 'missing' : true
  }
  if (group.combinator === 'any') {
    for (const item of group.items) {
      const r = item.kind === 'condition' ? evalLeaf(item, facts) : evalFilterGroup(item, facts)
      if (r === true) return true
      if (r === 'missing') sawMissing = true
    }
    return sawMissing ? 'missing' : false
  }
  // NOT group
  for (const item of group.items) {
    const r = item.kind === 'condition' ? evalLeaf(item, facts) : evalFilterGroup(item, facts)
    if (r === true) return false
    if (r === 'missing') sawMissing = true
  }
  return sawMissing ? 'missing' : true
}

function mergedFactsForInstance(inst: GraphInstance, rule: RuleLogicModel): Record<string, unknown> {
  const merged: Record<string, unknown> = { ...inst.props }
  for (const [k, v] of Object.entries(inst.props)) {
    merged[`${inst.entityType}.${k}`] = v
  }
  if (rule.joinedRelations.length) {
    for (const relKey of rule.joinedRelations) {
      const neighborIds = instanceEdges.value
        .filter(e => e.relationType === relKey && (e.source === inst.id || e.target === inst.id))
        .map(e => (e.source === inst.id ? e.target : e.source))
      for (const nId of neighborIds) {
        const neighbor = instances.value.find(n => n.id === nId)
        if (!neighbor) continue
        for (const [k, v] of Object.entries(neighbor.props)) {
          if (!(k in merged)) merged[k] = v
          merged[`${neighbor.entityType}.${k}`] = v
        }
      }
    }
  }
  return merged
}

function collectRuleFields(group: FilterGroup): string[] {
  const out: string[] = []
  for (const item of group.items) {
    if (item.kind === 'condition') {
      if (item.mode === 'property') out.push(sanitizeVar(item.field))
      else out.push(...extractReferencedVars(item.lhsExpr))
    } else {
      out.push(...collectRuleFields(item))
    }
  }
  return Array.from(new Set(out))
}

const previewRows = computed(() => {
  const cur = current.value
  if (!cur) return []
  const candidates = instances.value.filter(i => i.entityType === cur.hostObject)
  const watchedFields = collectRuleFields(cur.rootGroup)

  return candidates.map(inst => {
    const facts = mergedFactsForInstance(inst, cur)
    const missingReq = cur.requiredFields.find(f => facts[f] === undefined || facts[f] === null || facts[f] === '')
    const outcome = missingReq ? 'missing' : evalFilterGroup(cur.rootGroup, facts)

    const summaryPairs = watchedFields.slice(0, 3).map(f => {
      const val = facts[f]
      if (val === undefined || val === null || val === '') return `${f}=未采集`
      return `${f}=${typeof val === 'string' ? `'${val}'` : String(val)}`
    })

    const status = outcome === true ? 'matched' : outcome === 'missing' ? 'review' : 'pass'
    const verdictText = outcome === true
      ? `命中 · ${cur.severity}`
      : outcome === 'missing'
        ? `待补证复核 · 缺 ${missingReq || '关键指标'}`
        : '未命中 Pass'

    return {
      id: inst.id,
      entityType: inst.entityType,
      label: inst.label,
      factSummary: summaryPairs.join(', ') || '已载入实例属性',
      status,
      verdictText,
    }
  })
})

const matchedPreviewCount = computed(() => previewRows.value.filter(r => r.status === 'matched').length)

function cardSummary(rule: RuleLogicModel): string {
  const hostInsts = instances.value.filter(i => i.entityType === rule.hostObject)
  if (!hostInsts.length) return `${rule.rootGroup.items.length} 项条件块`
  const hits = hostInsts.filter(inst => evalFilterGroup(rule.rootGroup, mergedFactsForInstance(inst, rule)) === true).length
  return `命中 ${hits} / ${hostInsts.length} 样例`
}

function combinatorBadge(comb: Combinator, index: number): string {
  if (comb === 'not') return 'NOT'
  if (index === 0) return comb === 'all' ? 'AND' : 'OR'
  return comb === 'all' ? 'AND' : 'OR'
}

function markDirty() {
  dirty.value = true
  noticeMsg.value = ''
}

function onHostObjectChange() {
  if (!current.value) return
  current.value.joinedRelations = []
  const firstProp = availableProperties.value[0]?.field || 'value'
  for (const item of current.value.rootGroup.items) {
    if (item.kind === 'condition' && item.mode === 'property') item.field = firstProp
  }
  markDirty()
}

function toggleJoinedRelation(relKey: string) {
  if (!current.value) return
  const idx = current.value.joinedRelations.indexOf(relKey)
  if (idx >= 0) current.value.joinedRelations.splice(idx, 1)
  else current.value.joinedRelations.push(relKey)
  markDirty()
}

function toggleCondMode(cond: FilterCondition) {
  cond.mode = cond.mode === 'property' ? 'expression' : 'property'
  if (cond.mode === 'expression' && !cond.lhsExpr) {
    cond.lhsExpr = sanitizeVar(cond.field || 'value')
  }
  markDirty()
}

function addCondition(group: FilterGroup) {
  const defaultField = availableProperties.value[0]?.field || 'credit_code'
  group.items.push({
    id: uid('c'),
    kind: 'condition',
    mode: 'property',
    field: defaultField,
    lhsExpr: '',
    operator: isBooleanField(defaultField) ? 'eq' : 'non_empty',
    value: isBooleanField(defaultField) ? 'true' : '',
  })
  markDirty()
}

function addSubGroup(group: FilterGroup) {
  const defaultField = availableProperties.value[0]?.field || 'credit_code'
  group.items.push({
    id: uid('g'),
    kind: 'group',
    combinator: group.combinator === 'all' ? 'any' : 'all',
    items: [{
      id: uid('c'),
      kind: 'condition',
      mode: 'property',
      field: defaultField,
      lhsExpr: '',
      operator: 'non_empty',
      value: '',
    }],
  })
  markDirty()
}

function removeGroupItem(group: FilterGroup, idx: number) {
  group.items.splice(idx, 1)
  markDirty()
}

function syncDryRunSample() {
  if (!current.value) return
  const hostInst = instances.value.find(i => i.entityType === current.value!.hostObject)
  const facts = hostInst ? mergedFactsForInstance(hostInst, current.value) : {}
  const sample: Record<string, unknown> = {}
  for (const v of extractReferencedVars(compiledExpression.value)) {
    sample[v] = v in facts ? facts[v] : (isBooleanField(v) ? true : isNumericField(v) ? 100 : 'sample')
  }
  dryRunInput.value = JSON.stringify(sample, null, 2)
  dryRunResult.value = null
}

function selectRule(id: string) {
  if (current.value?.id !== id) {
    if (dirty.value && !window.confirm('当前规则有未保存修改，确定放弃修改并切换？')) return
    const found = rules.value.find(r => r.id === id)
    if (!found) return
    current.value = JSON.parse(JSON.stringify(found))
    dirty.value = false
    showVersions.value = false
    diffReport.value = null
    errorMsg.value = ''
    noticeMsg.value = ''
    syncDryRunSample()
    void loadVersions()
  }
  void router.replace({ query: { ...route.query, logic_id: id } })
}

async function fetchJson(url: string, init?: RequestInit) {
  const res = await cognitiveFetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers || {}),
    },
  })
  if (!res.ok) {
    let detail = ''
    try {
      const body = await res.json()
      detail = body.message || ''
    } catch {
      detail = await res.text()
    }
    const err = new Error(detail || `请求失败 (${res.status})`) as Error & { status?: number }
    err.status = res.status
    throw err
  }
  return res.json()
}

async function loadAll() {
  loading.value = true
  errorMsg.value = ''
  try {
    const [ontRes, draftsRes, graphRes] = await Promise.allSettled([
      getOntologyDraft(),
      fetchJson('/api/cognitive/logic-assets/drafts'),
      fetchJson('/api/cognitive/instance-graph?depth=1'),
    ])

    if (ontRes.status === 'fulfilled') {
      entities.value = ontRes.value.entities || []
      relations.value = ontRes.value.relations || []
      actions.value = ontRes.value.actions || []
      const firstEntity = entities.value[0]
      if (firstEntity && !entities.value.some(e => e.key === newForm.hostObject)) {
        newForm.hostObject = firstEntity.key
      }
    }

    if (graphRes.status === 'fulfilled') {
      const coercePropVal = (raw: unknown, propType?: string): unknown => {
        if (typeof raw === 'boolean' || typeof raw === 'number') return raw
        const str = String(raw ?? '').trim()
        if (str === 'true') return true
        if (str === 'false') return false
        const t = (propType || '').toLowerCase()
        const numericHint = ['int', 'integer', 'long', 'float', 'double', 'number', 'decimal', 'money_fen', 'rate_bps'].includes(t)
        if (str !== '' && !Number.isNaN(Number(str)) && (numericHint || /^-?\d+(\.\d+)?$/.test(str))) {
          return Number(str)
        }
        return raw
      }
      const rawNodes = Array.isArray(graphRes.value?.nodes) ? graphRes.value.nodes : []
      instances.value = rawNodes
        .filter((n: any) => n && (n.type === 'inst' || (!['onto', 'prop', 'asset'].includes(String(n.type || '')) && Boolean(n.entity_type_key || n.instance_id || n.entity_id))))
        .map((n: any) => {
          const entityType = String(n.entity_type_key || n.entity_type || n.type)
          const entDef = entities.value.find(e => e.key === entityType)
          const propsMap: Record<string, unknown> = {}
          if (Array.isArray(n.properties)) {
            for (const item of n.properties) {
              if (!item || item.key === undefined) continue
              const rawKey = String(item.key)
              const matchedProp = entDef?.properties.find(p => p.key === rawKey || p.label === rawKey)
              const coerced = coercePropVal(item.value, matchedProp?.type)
              propsMap[rawKey] = coerced
              if (matchedProp) propsMap[matchedProp.key] = coerced
            }
          } else if (n.properties && typeof n.properties === 'object') {
            for (const [rawKey, val] of Object.entries(n.properties)) {
              const matchedProp = entDef?.properties.find(p => p.key === rawKey || p.label === rawKey)
              const coerced = coercePropVal(val, matchedProp?.type)
              propsMap[rawKey] = coerced
              if (matchedProp) propsMap[matchedProp.key] = coerced
            }
          }
          return {
            id: String(n.instance_id || n.entity_id || String(n.id || '').replace(/^I:/, '')),
            entityType,
            label: String(n.full_name || n.label || n.name || n.id),
            props: propsMap,
          }
        })
      const rawEdges = Array.isArray(graphRes.value?.links)
        ? graphRes.value.links
        : Array.isArray(graphRes.value?.edges)
          ? graphRes.value.edges
          : []
      instanceEdges.value = rawEdges
        .filter((e: any) => e && (!e.kind || e.kind === 'relation'))
        .map((e: any) => {
          const rawRel = String(e.relation_type || e.label || '')
          const matchedRel = relations.value.find(r => r.key === rawRel || r.label === rawRel)
          return {
            relationType: matchedRel ? matchedRel.key : rawRel,
            source: String(e.source || e.from || '').replace(/^I:/, ''),
            target: String(e.target || e.to || '').replace(/^I:/, ''),
          }
        })
    }

    if (draftsRes.status === 'fulfilled') {
      const items = Array.isArray(draftsRes.value?.items) ? draftsRes.value.items : []
      const activeChecks = await Promise.all(
        items.map(async (d: any) => {
          try {
            const act = await fetchJson(`/api/cognitive/logic-assets/active/${encodeURIComponent(d.id)}`)
            return String(act?.version || '')
          } catch {
            return ''
          }
        }),
      )
      const parsed = items.map((d: any, idx: number) => parseDraftToRule(d, activeChecks[idx]))
      rules.value = parsed
      resourceCounts.logic = parsed.length

      const requestedId = String(route.query.logic_id || current.value?.id || '')
      const target = parsed.find((r: RuleLogicModel) => r.id === requestedId) || parsed[0] || null
      current.value = target ? JSON.parse(JSON.stringify(target)) : null
      dirty.value = false
      syncDryRunSample()
      if (current.value && inDetail.value) {
        void loadVersions()
      }
    } else {
      errorMsg.value = draftsRes.reason instanceof Error ? draftsRes.reason.message : '读取规则逻辑失败'
    }
  } finally {
    loading.value = false
  }
}

async function saveDraft() {
  if (!current.value || saving.value) return
  if (!current.value.name.trim()) {
    errorMsg.value = '请填写规则名称'
    return
  }
  saving.value = true
  errorMsg.value = ''
  noticeMsg.value = ''
  try {
    const payload = buildDraftPayload(current.value)
    const saved = await fetchJson(`/api/cognitive/logic-assets/drafts/${encodeURIComponent(current.value.id)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
    const updated = parseDraftToRule(saved, current.value.activeVersion)
    const idx = rules.value.findIndex(r => r.id === updated.id)
    if (idx >= 0) rules.value[idx] = updated
    else rules.value.unshift(updated)
    resourceCounts.logic = rules.value.length
    current.value = JSON.parse(JSON.stringify(updated))
    dirty.value = false
    noticeMsg.value = `规则草稿已保存 · 修订 r${updated.revision}`
    syncDryRunSample()
  } catch (e) {
    errorMsg.value = e instanceof Error ? `保存失败：${e.message}` : '保存失败'
  } finally {
    saving.value = false
  }
}

function confirmCreate() {
  const cleanName = newForm.name.trim()
  if (!cleanName) return
  const cleanId = previewGeneratedId.value
  const hostEnt = entities.value.find(e => e.key === newForm.hostObject) || entities.value[0]
  const firstProp = hostEnt?.properties[0]?.key || 'credit_code'
  const created: RuleLogicModel = {
    id: cleanId,
    name: cleanName,
    purpose: newForm.purpose.trim() || `围绕 ${hostEnt?.label || newForm.hostObject} 执行确定性规则判定。`,
    logicType: newForm.logicType,
    hostObject: hostEnt?.key || 'Organization',
    joinedRelations: [],
    rootGroup: {
      id: uid('g'),
      kind: 'group',
      combinator: 'all',
      items: [{
        id: uid('c'),
        kind: 'condition',
        mode: 'property',
        field: firstProp,
        lhsExpr: '',
        operator: 'non_empty',
        value: '',
      }],
    },
    prohibition: '不得在缺少权威主数据或底稿锚点时跳过人工复核直接放行',
    reviewWhen: '核心评估属性缺失或跨源口径冲突时自动转人工复核',
    requiredFields: [],
    severity: newForm.logicType === 'validation' ? 'PASS_GATE' : 'HIGH_REDLINE',
    actionRef: '触发人工双签复核 / 冻结自动批复',
    revision: 0,
    activeVersion: '',
  }
  showCreateModal.value = false
  newForm.name = ''
  newForm.purpose = ''
  current.value = created
  dirty.value = true
  syncDryRunSample()
  void router.replace({ query: { ...route.query, logic_id: created.id } })
  void saveDraft()
}

async function loadVersions() {
  if (!current.value?.revision) {
    versions.value = []
    return
  }
  try {
    const data = await fetchJson(`/api/cognitive/logic-assets/versions/${encodeURIComponent(current.value.id)}`)
    versions.value = Array.isArray(data?.items) ? data.items : []
  } catch {
    versions.value = []
  }
}

async function openProposalModal() {
  await loadVersions()
  const latest = versions.value[0]?.version
  if (latest && /^\d+\.\d+\.\d+$/.test(latest)) {
    const [maj = 1, min = 0, pat = 0] = latest.split('.').map(Number)
    proposalVersionInput.value = `${maj}.${min}.${pat + 1}`
  } else {
    proposalVersionInput.value = '1.0.0'
  }
  showProposalModal.value = true
}

async function submitProposalVersion() {
  if (!current.value || submittingVersion.value) return
  submittingVersion.value = true
  errorMsg.value = ''
  try {
    const ver = proposalVersionInput.value.trim()
    await fetchJson(`/api/cognitive/logic-assets/versions/${encodeURIComponent(current.value.id)}`, {
      method: 'POST',
      body: JSON.stringify({ version: ver, revision: current.value.revision }),
    })
    if (activateImmediately.value) {
      await activateVersion(ver)
    } else {
      noticeMsg.value = `版本快照 v${ver} 已保存`
    }
    showProposalModal.value = false
    showVersions.value = true
    await loadVersions()
  } catch (e) {
    errorMsg.value = e instanceof Error ? `提交快照失败：${e.message}` : '提交快照失败'
  } finally {
    submittingVersion.value = false
  }
}

async function activateVersion(ver: string) {
  if (!current.value || activating.value) return
  activating.value = true
  errorMsg.value = ''
  try {
    let activeRev = 0
    try {
      const curAct = await fetchJson(`/api/cognitive/logic-assets/active/${encodeURIComponent(current.value.id)}`)
      activeRev = Number(curAct?.revision || 0)
    } catch {
      activeRev = 0
    }
    const res = await fetchJson(`/api/cognitive/logic-assets/active/${encodeURIComponent(current.value.id)}`, {
      method: 'POST',
      body: JSON.stringify({ version: ver, revision: activeRev }),
    })
    const activeVer = String(res?.version || ver)
    current.value.activeVersion = activeVer
    const matchedRule = rules.value.find(r => r.id === current.value!.id)
    if (matchedRule) matchedRule.activeVersion = activeVer
    noticeMsg.value = `规则逻辑已切换至生效版本 v${activeVer}`
  } catch (e) {
    errorMsg.value = e instanceof Error ? `激活版本失败：${e.message}` : '激活版本失败'
  } finally {
    activating.value = false
  }
}

async function compareWithDraft(ver: string) {
  if (!current.value) return
  errorMsg.value = ''
  try {
    const data = await fetchJson(
      `/api/cognitive/logic-assets/compare/${encodeURIComponent(current.value.id)}?before=${encodeURIComponent(ver)}&after=draft`,
    )
    diffReport.value = { version: ver, changes: Array.isArray(data?.changes) ? data.changes : [] }
  } catch (e) {
    errorMsg.value = e instanceof Error ? `对比失败：${e.message}` : '对比失败'
  }
}

async function executeDryRun() {
  if (!current.value || runningDryRun.value) return
  let parsed: Record<string, unknown>
  try {
    parsed = JSON.parse(dryRunInput.value)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error('输入须为 JSON 对象')
  } catch {
    dryRunResult.value = { badge: '输入错误', tone: 'review', detail: '请输入合法的 JSON 对象参数' }
    return
  }

  runningDryRun.value = true
  try {
    if (current.value.activeVersion && !dirty.value) {
      const run = await fetchJson(`/api/cognitive/logic-assets/run/${encodeURIComponent(current.value.id)}`, {
        method: 'POST',
        body: JSON.stringify({ inputs: parsed }),
      })
      const hit = run.output === true
      dryRunResult.value = {
        badge: run.status === 'completed' ? (hit ? `服务端命中 · ${current.value.severity}` : '服务端未命中 Pass') : '服务端执行异常',
        tone: run.status !== 'completed' ? 'review' : hit ? 'matched' : 'pass',
        detail: `v${run.version} · 运行单 ${run.id} · output=${JSON.stringify(run.output)}`,
      }
    } else {
      const local = evalFilterGroup(current.value.rootGroup, parsed)
      dryRunResult.value = {
        badge: local === true ? `草稿命中 · ${current.value.severity}` : local === 'missing' ? '参数缺失 · 转人工' : '草稿未命中 Pass',
        tone: local === true ? 'matched' : local === 'missing' ? 'review' : 'pass',
        detail: `本地草稿求值 · 表达式 ${compiledExpression.value}`,
      }
    }
  } catch (e) {
    dryRunResult.value = {
      badge: '执行失败',
      tone: 'review',
      detail: e instanceof Error ? e.message : '未知错误',
    }
  } finally {
    runningDryRun.value = false
  }
}

function formatTime(iso?: string) {
  if (!iso) return ''
  return iso.slice(0, 19).replace('T', ' ')
}

function formatDiffVal(val: unknown): string {
  if (val === undefined) return '∅'
  const s = typeof val === 'string' ? val : JSON.stringify(val)
  return s.length > 48 ? s.slice(0, 48) + '…' : s
}

onBeforeRouteLeave(() => !dirty.value || window.confirm('当前规则逻辑有未保存的修改，确定放弃修改并离开？'))

watch(() => route.query.logic_id, (nextId) => {
  if (!nextId) return
  const id = String(nextId)
  if (current.value?.id === id) return
  const found = rules.value.find(r => r.id === id)
  if (found) {
    current.value = JSON.parse(JSON.stringify(found))
    dirty.value = false
    syncDryRunSample()
  }
})

watch(() => [route.query.workspace_id, route.query.scope], () => {
  void loadAll()
})

onMounted(() => {
  void loadAll()
})
</script>

<style scoped>
.rule-logic-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-subtle: #f8f9fd;
  --ink: #182234;
  --muted: #5a697e;
  --line: #dfe5ef;
  --blue: #225bda;
  --accent-soft: color-mix(in srgb, var(--blue) 10%, var(--surface));
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .rule-logic-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-subtle: #151d2a;
  --ink: #e6edf6;
  --muted: #9fb0c6;
  --line: #313e52;
  --blue: #7daeff;
}
* { box-sizing: border-box; }
h1, h2, h3, p { margin: 0; }
code {
  font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace;
}

/* Top Hero Card */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.bar, .title-group, .toolbar, .filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.bar, .filter-bar { justify-content: space-between; }
h1 { font-size: 20px; font-weight: 720; letter-spacing: -0.2px; }
.subtitle-chip {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--muted);
  font-size: 12px;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 620;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--muted);
}
.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .status-pill.ok { color: #34d399; }
.status-dot {
  width: 6.5px;
  height: 6.5px;
  border-radius: 999px;
  background: currentColor;
}

.ghost-btn, .primary-btn, .mini-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 8px;
  padding: 6px 12px;
  font: 600 12.5px/1.25 inherit;
  text-decoration: none;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, color 0.14s ease;
}
.ghost-btn {
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--ink);
}
.ghost-btn:hover:not(:disabled) {
  border-color: var(--blue);
  color: var(--blue);
  background: var(--accent-soft);
}
.aip-link { color: #6d28d9; border-color: color-mix(in srgb, #7c3aed 26%, var(--line)); }
html[data-theme='dark'] .aip-link { color: #c4b5fd; }
.aip-link svg { width: 13.5px; height: 13.5px; fill: currentColor; }
.primary-btn {
  border: 1px solid var(--blue);
  background: var(--blue);
  color: #fff;
}
.primary-btn:hover:not(:disabled) { filter: brightness(0.94); }
.ghost-btn:disabled, .primary-btn:disabled { opacity: 0.55; cursor: default; }
.small { padding: 4px 10px; font-size: 11.5px; border-radius: 7px; }
.push-right { margin-left: auto; }
.text-btn { border: 0; background: none; color: var(--blue); cursor: pointer; font: 560 12px inherit; }

.type-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.type-pills button {
  border: 1px solid transparent;
  background: var(--surface-subtle);
  color: var(--muted);
  border-radius: 8px;
  padding: 5px 11px;
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.type-pills button small { margin-left: 3px; opacity: 0.85; }
.type-pills button.active {
  background: var(--accent-soft);
  color: var(--blue);
  border-color: color-mix(in srgb, var(--blue) 26%, transparent);
  font-weight: 650;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  width: min(290px, 100%);
}
.search-box svg {
  position: absolute;
  left: 10px;
  width: 14.5px;
  height: 14.5px;
  fill: none;
  stroke: var(--muted);
  stroke-width: 1.85;
  pointer-events: none;
}
.search-box input {
  width: 100%;
  height: 34px;
  padding: 0 10px 0 31px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface-subtle);
  color: var(--ink);
  font: 12.5px inherit;
}
.search-box input:focus { border-color: var(--blue); outline: 0; background: var(--surface); }

.banner {
  margin: 0;
  padding: 9px 20px;
  border-bottom: 1px solid var(--line);
  background: var(--surface);
  font-size: 12.5px;
}
.expr-cell {
  display: inline-block;
  max-width: 340px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
}
.col-right { text-align: right; white-space: nowrap; }
.banner.err { color: #b91c1c; border-color: rgba(239, 68, 68, 0.35); background: rgba(254, 242, 242, 0.85); }
html[data-theme='dark'] .banner.err { color: #fca5a5; background: rgba(127, 29, 29, 0.3); }
.banner.info { color: var(--blue); border-color: color-mix(in srgb, var(--blue) 30%, var(--line)); }

/* One-Screen Balanced Workspace (No vertical overflow, no artificial filler voids) */
.workspace-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.04fr) minmax(440px, 1.06fr);
  align-items: start;
  gap: 12px;
  margin-top: 12px;
}
@media (max-width: 1160px) {
  .workspace-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
.rule-left-col {
  display: grid;
  gap: 12px;
  min-width: 0;
}
.rule-table-panel,
.rule-preview-panel {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 10px;
  min-width: 0;
  overflow: hidden;
}
.rule-table-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--line);
  background: var(--surface-subtle);
  font-size: 12px;
}
.rule-table-scroll {
  width: 100%;
  max-height: 256px;
  overflow: auto;
}
.rule-catalog-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12.5px;
}
.rule-catalog-table th {
  padding: 6px 8px;
  border-bottom: 1px solid var(--line);
  background: var(--surface);
  color: var(--muted);
  font-size: 11.5px;
  font-weight: 650;
  white-space: nowrap;
}
.rule-catalog-table td {
  padding: 6px 8px;
  border-bottom: 1px solid var(--line);
  vertical-align: middle;
}
.rule-table-row {
  display: table-row !important;
  border: 0 !important;
  border-radius: 0 !important;
  padding: 0 !important;
  background: transparent;
  cursor: pointer;
  transition: background-color 0.12s ease;
}
.rule-table-row:hover { background: var(--surface-subtle); box-shadow: none !important; }
.rule-table-row.active {
  background: color-mix(in srgb, var(--blue) 7%, var(--surface));
  box-shadow: none !important;
}
.rule-cell-id { display: grid; gap: 1px; }
.rule-pager-pin { border-top: 1px solid var(--line); background: var(--surface-subtle); }
.empty-card {
  display: grid;
  gap: 10px;
  justify-items: start;
  padding: 18px;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: var(--surface);
  color: var(--muted);
}
.empty-card strong { color: var(--ink); }

.rule-card {
  display: grid;
  gap: 5px;
  width: 100%;
  padding: 13px 15px;
  text-align: left;
  border: 1.5px solid var(--line);
  border-radius: 13px;
  background: var(--surface);
  color: var(--ink);
  font: inherit;
  cursor: pointer;
  transition: border-color 0.14s ease, box-shadow 0.14s ease;
}
.rule-card:hover {
  border-color: color-mix(in srgb, var(--blue) 55%, var(--line));
}
.rule-card.active {
  border-color: var(--blue);
  box-shadow: 0 6px 18px rgba(34, 91, 218, 0.09);
}
.rc-top, .rc-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  flex-wrap: wrap;
}
.host-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 7px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--hue, var(--blue)) 12%, var(--surface));
  color: var(--hue, var(--blue));
  font-size: 11px;
  font-weight: 630;
  white-space: nowrap;
}
.host-pill code { font-size: 10.5px; color: inherit; opacity: 0.9; }
html[data-theme='dark'] .host-pill { color: color-mix(in srgb, var(--hue, var(--blue)) 65%, #fff); }
.pub-pill {
  display: inline-flex;
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 620;
  white-space: nowrap;
}
.pub-pill.active {
  color: #059669;
  background: rgba(16, 185, 129, 0.12);
}
html[data-theme='dark'] .pub-pill.active { color: #34d399; }
.pub-pill.draft {
  color: #6d28d9;
  background: rgba(124, 58, 237, 0.11);
}
html[data-theme='dark'] .pub-pill.draft { color: #c4b5fd; }

.rc-name { font-size: 13px; font-weight: 660; line-height: 1.3; }
.rc-id { color: var(--muted); font-size: 10.5px; }
.rc-foot { margin-top: 4px; padding-top: 6px; border-top: 1px solid var(--line); }
.cat-tag {
  display: inline-flex;
  padding: 1px 7px;
  border-radius: 5px;
  font-size: 11px;
  font-weight: 620;
  background: var(--surface-subtle);
  color: var(--muted);
  white-space: nowrap;
}
.cat-tag.risk { color: #be123c; background: rgba(244, 63, 94, 0.11); }
.cat-tag.validation { color: #1d4ed8; background: rgba(37, 99, 235, 0.11); }
.cat-tag.trigger { color: #6d28d9; background: rgba(124, 58, 237, 0.11); }
.cat-tag.constraint { color: #0f766e; background: rgba(13, 148, 136, 0.11); }
html[data-theme='dark'] .cat-tag.risk { color: #fda4af; }
html[data-theme='dark'] .cat-tag.validation { color: #93c5fd; }
html[data-theme='dark'] .cat-tag.trigger { color: #c4b5fd; }
html[data-theme='dark'] .cat-tag.constraint { color: #5eead4; }
.rc-summary { font-size: 11.5px; color: var(--muted); white-space: nowrap; }

/* Right Builder Panel */
.builder-panel {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.03);
  min-width: 0;
  overflow: hidden;
}
.contract-head {
  padding: 12px 16px;
  border-bottom: 1px solid var(--line);
  display: grid;
  gap: 8px;
}
.ch-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}
.ch-identity {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 10px;
}
h2 { font-size: 19px; font-weight: 720; }
.id-chip {
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--muted);
}
.host-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 7px;
  background: color-mix(in srgb, var(--hue, var(--blue)) 10%, var(--surface));
  color: var(--hue, var(--blue));
  text-decoration: none;
  font-size: 12px;
  font-weight: 620;
}
.host-link code { color: inherit; }
.ch-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }

.meta-edit-row {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(180px, 0.8fr);
  gap: 10px;
}
.inline-field {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.inline-field span { font-size: 12px; color: var(--muted); white-space: nowrap; }
.inline-field input, .inline-field select {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 0 10px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--surface-subtle);
  color: var(--ink);
  font: 12.5px inherit;
}

.intent-box {
  display: grid;
  gap: 6px;
  padding: 11px 14px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--surface-subtle);
}
.intent-label {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 10px;
  font-size: 12.5px;
}
.intent-label svg { width: 14px; height: 14px; fill: var(--blue); flex: none; }
.intent-label small { color: var(--muted); font-size: 11.5px; }
.intent-box textarea {
  width: 100%;
  border: 1px solid var(--line);
  border-radius: 7px;
  padding: 7px 10px;
  background: var(--surface);
  color: var(--ink);
  font: 12.5px/1.5 inherit;
  resize: vertical;
}

/* Version Proposal Drawer */
.rule-versions-band {
  display: grid;
  gap: 10px;
  padding: 14px 20px;
  border-bottom: 1px solid var(--line);
  background: var(--surface-subtle);
}
.output-schema-stack {
  display: grid;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--line);
  background: var(--surface);
}
.output-schema-stack .schema-select {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr);
  align-items: center;
  gap: 8px;
}
.output-schema-stack .schema-select select {
  width: 100%;
  min-width: 0;
}
.version-drawer {
  display: grid;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid color-mix(in srgb, var(--blue) 28%, var(--line));
  border-radius: 10px;
  background: var(--surface-subtle);
}
.vd-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.vd-list { display: grid; gap: 7px; }
.vd-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--surface);
}
.vd-info, .vd-btns { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.diff-box {
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--surface);
  display: grid;
  gap: 7px;
}
.diff-title { display: flex; align-items: center; justify-content: space-between; }
.diff-rows { display: grid; gap: 5px; }
.diff-row { display: flex; align-items: baseline; flex-wrap: wrap; gap: 8px; font-size: 12px; }
.op-tag {
  padding: 1px 6px;
  border-radius: 4px;
  font: 600 10.5px ui-monospace, monospace;
  background: var(--surface-subtle);
}
.op-tag.replace { color: #b45309; background: rgba(245, 158, 11, 0.14); }
.op-tag.add { color: #059669; background: rgba(16, 185, 129, 0.14); }
.op-tag.remove { color: #b91c1c; background: rgba(239, 68, 68, 0.14); }

/* Three Stages */
.stage-section {
  padding: 11px 16px;
  border-bottom: 1px solid var(--line);
  display: grid;
  gap: 8px;
}
.stage-section:last-child { border-bottom: 0; }
.stage-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
}
.stage-num {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--blue);
  font-size: 12px;
  font-weight: 700;
  flex: none;
}
.stage-head strong { font-size: 14px; font-weight: 680; }
.stage-tools { margin-left: auto; }
.host-picker { display: inline-flex; align-items: center; gap: 7px; font-size: 12px; color: var(--muted); }
.host-picker select {
  height: 30px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--ink);
  font: 12px inherit;
}

.inputs-canvas {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
  padding: 8px 11px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--surface-subtle);
}
.input-node {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1.25px solid color-mix(in srgb, var(--blue) 42%, var(--line));
  background: var(--surface);
  font-size: 12.5px;
}
.node-dot { width: 8px; height: 8px; border-radius: 999px; flex: none; }
.role-badge {
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--blue);
  font-size: 11px;
  font-weight: 650;
}
.join-arrow { color: var(--muted); font-weight: 600; }
.joined-pills { display: flex; align-items: center; flex-wrap: wrap; gap: 7px; }
.join-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px dashed var(--line);
  background: var(--surface);
  color: var(--muted);
  font: 12px inherit;
  cursor: pointer;
}
.join-pill.selected {
  border-style: solid;
  border-color: var(--blue);
  color: var(--ink);
  background: var(--accent-soft);
  font-weight: 560;
}

/* Foundry Rules Filter Group */
.filter-group {
  border: 1.5px solid rgba(16, 185, 129, 0.35);
  background: color-mix(in srgb, #10b981 5%, var(--surface));
  border-radius: 10px;
  padding: 9px 11px;
  display: grid;
  gap: 7px;
}
.filter-group.any {
  border-color: rgba(124, 58, 237, 0.32);
  background: color-mix(in srgb, #7c3aed 5%, var(--surface));
}
.filter-group.not {
  border-color: rgba(244, 63, 94, 0.35);
  background: color-mix(in srgb, #f43f5e 5%, var(--surface));
}
.filter-group.nested {
  margin-left: 16px;
  background: var(--surface);
}
.fg-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.fg-mode { display: inline-flex; align-items: center; gap: 7px; min-width: 0; flex-wrap: wrap; }
.fg-dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: #059669;
  flex: none;
}
.filter-group.any > .fg-bar .fg-dot { background: #7c3aed; }
.filter-group.not > .fg-bar .fg-dot { background: #e11d48; }
.fg-select {
  max-width: 100%;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid rgba(16, 185, 129, 0.32);
  background: rgba(16, 185, 129, 0.12);
  color: #065f46;
  font: 640 12px inherit;
}
.filter-group.any > .fg-bar .fg-select {
  border-color: rgba(124, 58, 237, 0.3);
  background: rgba(124, 58, 237, 0.11);
  color: #5b21b6;
}
.filter-group.not > .fg-bar .fg-select {
  border-color: rgba(244, 63, 94, 0.32);
  background: rgba(244, 63, 94, 0.11);
  color: #9f1239;
}
html[data-theme='dark'] .fg-select { color: #6ee7b7; }
html[data-theme='dark'] .filter-group.any > .fg-bar .fg-select { color: #ddd6fe; }
html[data-theme='dark'] .filter-group.not > .fg-bar .fg-select { color: #fda4af; }

.fg-actions { display: flex; align-items: center; gap: 6px; }
.mini-btn {
  padding: 4px 10px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--ink);
  font-size: 11.5px;
}
.mini-btn:hover { border-color: var(--blue); color: var(--blue); }

.fg-children {
  display: grid;
  gap: 8px;
}
.cond-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  padding: 8px 10px;
  border-radius: 9px;
  border: 1px solid var(--line);
  background: var(--surface);
}
.cond-join {
  padding: 2px 7px;
  border-radius: 5px;
  font: 700 10.5px ui-monospace, monospace;
  background: rgba(16, 185, 129, 0.13);
  color: #047857;
}
.cond-join.any { background: rgba(124, 58, 237, 0.13); color: #6d28d9; }
.cond-join.not { background: rgba(244, 63, 94, 0.13); color: #be123c; }
html[data-theme='dark'] .cond-join { color: #6ee7b7; }
html[data-theme='dark'] .cond-join.any { color: #c4b5fd; }
html[data-theme='dark'] .cond-join.not { color: #fda4af; }

.mode-chip {
  padding: 3px 8px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--muted);
  font: 650 10.5px ui-monospace, monospace;
  cursor: pointer;
}
.mode-chip.expr {
  color: #6d28d9;
  background: rgba(124, 58, 237, 0.1);
  border-color: rgba(124, 58, 237, 0.25);
}
.prop-select, .expr-input, .op-select, .val-input {
  height: 31px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--ink);
  font: 12px ui-monospace, SFMono-Regular, Consolas, monospace;
}
.prop-select {
  color: var(--blue);
  background: var(--accent-soft);
  border-color: color-mix(in srgb, var(--blue) 28%, var(--line));
  font-weight: 600;
  max-width: 100%;
}
.expr-input { flex: 1 1 230px; min-width: 150px; }
.op-select { font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif; font-weight: 560; }
.val-input { width: 145px; font-weight: 600; }
.val-input.bool { width: 92px; color: var(--blue); }
.del-btn {
  margin-left: auto;
  border: 0;
  background: none;
  color: var(--muted);
  font-size: 16px;
  line-height: 1;
  padding: 2px 6px;
  cursor: pointer;
}
.del-btn:hover { color: #dc2626; }

.compiled-strip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px dashed var(--line);
  font-size: 11.5px;
  color: var(--muted);
}
.compiled-strip code { color: var(--ink); font-weight: 560; overflow-wrap: anywhere; }

/* Guardrail Box */
.guardrail-box {
  display: grid;
  gap: 7px;
  padding: 10px 13px;
  border-radius: 10px;
  border: 1px solid rgba(244, 63, 94, 0.28);
  background: color-mix(in srgb, #f43f5e 5%, var(--surface));
}
.guard-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.guard-tag {
  font-size: 12px;
  font-weight: 650;
  color: #be123c;
  white-space: nowrap;
}
html[data-theme='dark'] .guard-tag { color: #fda4af; }
.guard-line input {
  flex: 1 1 240px;
  min-width: 0;
  height: 29px;
  padding: 0 9px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--ink);
  font: 12.5px inherit;
}
.guard-line input:hover, .guard-line input:focus {
  border-color: var(--line);
  background: var(--surface);
  outline: 0;
}

/* Stage 3: Output & Preview Table */
.preview-summary-pill {
  padding: 2px 10px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--muted);
  font-size: 11.5px;
}
.preview-summary-pill b { color: var(--blue); }

.output-schema-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
}
.schema-select {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font: 12px ui-monospace, SFMono-Regular, monospace;
}
.schema-select select {
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--ink);
  font: 600 12px ui-monospace, SFMono-Regular, monospace;
}

.dryrun-box {
  display: grid;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
}
.dr-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 12.5px; }
.code-area {
  width: 100%;
  padding: 8px 10px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--ink);
  font: 12px/1.45 ui-monospace, SFMono-Regular, monospace;
}
.dr-result { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }

.preview-table-wrap {
  border: 1px solid var(--line);
  border-radius: 11px;
  overflow-x: auto;
}
table { width: 100%; border-collapse: collapse; text-align: left; font-size: 12.5px; }
th, td { padding: 10px 14px; border-top: 1px solid var(--line); vertical-align: middle; }
thead th { border-top: 0; background: var(--surface-subtle); color: var(--muted); font-size: 11.5px; font-weight: 600; }
.inst-cell { display: inline-flex; align-items: center; gap: 7px; flex-wrap: wrap; }
.inst-cell code, .fact-summary { color: var(--muted); }
.eval-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 630;
}
.eval-pill.matched { color: #be123c; background: rgba(244, 63, 94, 0.12); }
.eval-pill.pass { color: #059669; background: rgba(16, 185, 129, 0.12); }
.eval-pill.review { color: #b45309; background: rgba(245, 158, 11, 0.14); }
html[data-theme='dark'] .eval-pill.matched { color: #fda4af; }
html[data-theme='dark'] .eval-pill.pass { color: #34d399; }
html[data-theme='dark'] .eval-pill.review { color: #fcd34d; }
.inspect-link { color: var(--blue); text-decoration: none; font-weight: 560; white-space: nowrap; }
.inspect-link:hover { text-decoration: underline; }
.empty-td { text-align: center; color: var(--muted); padding: 20px; }
.muted { color: var(--muted); font-size: 12px; }

/* Modals (Teleported to body with self-contained theme tokens) */
.modal-backdrop {
  --surface: #ffffff;
  --surface-subtle: #f8f9fd;
  --ink: #182234;
  --muted: #5a697e;
  --line: #dfe5ef;
  --blue: #225bda;
  position: fixed;
  inset: 0;
  z-index: 2400;
  width: 100%;
  height: 100%;
  margin: 0;
  padding: 16px;
  border: 0;
  background: rgba(15, 23, 42, 0.45);
  display: grid;
  place-items: center;
  box-sizing: border-box;
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
}
:global(html[data-theme='dark']) .modal-backdrop {
  --surface: #1b2433;
  --surface-subtle: #151d2a;
  --ink: #e6edf6;
  --muted: #9fb0c6;
  --line: #313e52;
  --blue: #7daeff;
}
.modal-card {
  width: min(500px, 100%);
  padding: 20px 22px;
  border-radius: 14px;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--ink);
  display: grid;
  gap: 12px;
  box-shadow: 0 20px 50px rgba(15, 23, 42, 0.24);
}
.modal-field { display: grid; gap: 5px; font-size: 12.5px; }
.modal-field span { color: var(--muted); font-weight: 560; }
.modal-field input, .modal-field select, .modal-field textarea {
  width: 100%;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--surface-subtle);
  color: var(--ink);
  font: 13px inherit;
}
.modal-two { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.auto-id-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px dashed var(--line);
  background: var(--surface-subtle);
  font-size: 12px;
  color: var(--muted);
}
.auto-id-bar code {
  color: var(--blue);
  font-weight: 650;
}
.check-row { display: flex; align-items: center; gap: 8px; font-size: 12.5px; }
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }

@media (max-width: 1120px) {
  .workspace-grid { grid-template-columns: minmax(0, 1fr); }
  .meta-edit-row, .modal-two { grid-template-columns: minmax(0, 1fr); }
  .filter-group.nested { margin-left: 6px; }
}
@media (max-width: 600px) {
  .hero-card, .contract-head, .stage-section { padding: 14px; }
  .search-box { width: 100%; }
  .val-input, .prop-select, .op-select { width: 100%; }
}
</style>
