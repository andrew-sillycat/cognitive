<template>
  <section class="actions-workbench oma-page" aria-label="行动类型">
    <!-- ======================================================================= -->
    <!-- STATE 1: PALANTIR OMA FULL-WIDTH BORDERLESS CATALOG TABLE               -->
    <!-- ======================================================================= -->
    <template v-if="!inDetail">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>行动类型</h1>
          <span class="oma-count">({{ visibleActions.length }})</span>
          <span v-if="draft" class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
            {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
          </span>
        </div>

        <div class="oma-tools">
          <select v-if="draft && orderedEntities.length" v-model="targetFilter" class="oma-select" aria-label="按目标对象筛选">
            <option value="">全部目标对象 ({{ (draft.actions ?? []).length }})</option>
            <option v-for="e in orderedEntities" :key="e.key" :value="e.key">
              {{ e.label }} ({{ actionCountForEntity(e.key) }})
            </option>
          </select>

          <label class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model="keyword"
              type="search"
              aria-label="搜索行动类型"
              placeholder="搜索行动名称、标识或写回属性…"
            />
          </label>

          <button v-if="draft?.can_write && draft.dirty" type="button" class="oma-btn" @click="publishingDraft = true">
            预检并发布
          </button>
          <button type="button" class="oma-btn" :disabled="loading" @click="load">刷新</button>
          <button v-if="draft?.can_write" type="button" class="oma-btn primary" :disabled="!draft.entities.length" @click="openCreate">
            ＋ 新建行动类型
          </button>
        </div>
      </header>

      <p v-if="error" role="alert" class="notice-banner err">{{ error }}</p>
      <div v-else-if="loading && !draft" role="status" class="oma-empty">正在读取本体行动契约…</div>

      <template v-else-if="draft">
        <div v-if="!visibleActions.length" class="oma-empty" role="status">
          <OntologyBadge resource="action" :size="32" />
          <strong>{{ (draft.actions ?? []).length ? '没有符合筛选条件的行动类型' : '当前本体草稿尚未定义行动类型' }}</strong>
          <span>{{ (draft.actions ?? []).length ? '请调整搜索词或目标对象筛选。' : '点击右上角「＋ 新建行动类型」，配置动作入参、准入门禁、对象属性写回与状态流转契约。' }}</span>
        </div>

        <template v-else>
          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="行动类型检索表">
              <thead>
                <tr>
                  <th>行动名称</th>
                  <th>目标对象</th>
                  <th>授权主体</th>
                  <th>动作入参与门禁</th>
                  <th>写回与状态流转</th>
                  <th>审批策略</th>
                  <th class="col-right">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="act in actionPage.items"
                  :key="act.key"
                  :data-action-key="act.key"
                  @click="selectAction(act.key)"
                >
                  <td>
                    <div class="oma-name-cell">
                      <OntologyBadge :kind="act.key" resource="action" :size="22" />
                      <div class="oma-name-stack">
                        <strong>{{ act.label }}</strong>
                        <code>{{ act.key }}</code>
                      </div>
                    </div>
                  </td>
                  <td>
                    <span class="host-pill" :style="{ '--hue': objectTone(act.target_entity || 'Organization') }">
                      {{ entityLabel(act.target_entity) }}
                    </span>
                  </td>
                  <td>
                    <span class="ac-stat">{{ (act.allowed_actor_kinds || ['human']).map(actorLabel).join(' / ') }}</span>
                  </td>
                  <td>
                    <span class="ac-stat">{{ act.parameters.length }} 项入参 · {{ act.preconditions.length }} 项条件</span>
                  </td>
                  <td>
                    <span class="ac-stat">{{ act.effects.length }} 项写回 · {{ act.state_transitions.length }} 项流转</span>
                  </td>
                  <td>
                    <span v-if="act.changed" class="oma-badge pending">草稿已改动</span>
                    <span v-else class="oma-badge" :class="act.requires_approval ? 'pending' : 'ok'">
                      {{ act.requires_approval ? '需人工审批' : '规则免批派发' }}
                    </span>
                  </td>
                  <td class="col-right" @click.stop>
                    <div class="row-actions">
                      <button
                        v-if="draft.can_write"
                        type="button"
                        class="oma-btn"
                        :aria-label="'编辑行动 ' + act.key"
                        @click="openEdit(act)"
                      >
                        编辑
                      </button>
                      <button type="button" class="oma-btn" @click="selectAction(act.key)">打开 →</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <ListPagination v-bind="actionPage.controls" label="行动类型分页" />
        </template>
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA CLOSED-LOOP ACTION WORKBENCH (Contract | Sandbox) -->
    <!-- ======================================================================= -->
    <template v-else-if="draft && selectedAction">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ selectedAction.label }}</h1>
          <code class="oma-mono">{{ selectedAction.key }}</code>
          <router-link
            v-if="selectedAction.target_entity"
            class="host-link"
            :style="{ '--hue': objectTone(selectedAction.target_entity) }"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: selectedAction.target_entity } }"
          >
            <OntologyBadge :kind="selectedAction.target_entity" :size="15" />
            <span>{{ entityLabel(selectedAction.target_entity) }}</span>
          </router-link>
          <span class="oma-badge" :class="selectedAction.requires_approval ? 'pending' : 'ok'">
            {{ selectedAction.requires_approval ? '需人工审批' : '免批执行' }}
          </span>
        </div>

        <div class="oma-tools">
          <button v-if="draft.can_write && draft.dirty" type="button" class="oma-btn" @click="publishingDraft = true">
            预检并发布
          </button>
          <button
            v-if="draft.can_write"
            type="button"
            class="oma-btn"
            :aria-label="'编辑行动 ' + selectedAction.key"
            @click="openEdit(selectedAction)"
          >
            编辑契约
          </button>
          <button
            v-if="draft.can_write"
            type="button"
            class="oma-btn danger"
            :disabled="selectedAction.references.length > 0"
            :title="selectedAction.references.length ? `仍被 ${selectedAction.references[0]} 引用` : '删除此行动类型'"
            :aria-label="'删除行动 ' + selectedAction.key"
            @click="confirmDelete(selectedAction)"
          >
            删除
          </button>
        </div>
      </header>

      <div class="oma-closed-loop">
        <!-- Left Pane: Action Contract (Parameters + Submission Criteria + Writeback Edits) -->
        <div class="oma-loop-main">
          <section class="oma-loop-block" aria-label="概览与动作入参">
            <div class="oma-kv-table">
              <div class="oma-kv-cell">
                <span>行动唯一标识</span>
                <code>{{ selectedAction.key }}</code>
              </div>
              <div class="oma-kv-cell">
                <span>目标对象</span>
                <b>{{ entityLabel(selectedAction.target_entity) }} ({{ selectedAction.target_entity }})</b>
              </div>
              <div class="oma-kv-cell">
                <span>授权触发主体</span>
                <b>{{ (selectedAction.allowed_actor_kinds || ['human']).map(actorLabel).join(' · ') }}</b>
              </div>
              <div class="oma-kv-cell">
                <span>绑定技能标识</span>
                <code>{{ selectedAction.skill_id || '—' }}</code>
              </div>
            </div>

            <p v-if="selectedAction.description" class="desc-banner">{{ selectedAction.description }}</p>

            <div class="oma-loop-head">
              <strong>动作入参 (Parameters)</strong>
              <span class="oma-badge">{{ selectedAction.parameters.length }} 项入参定义</span>
            </div>

            <div v-if="selectedAction.parameters.length" class="oma-table-wrap">
              <table class="oma-table" aria-label="动作入参表">
                <thead>
                  <tr>
                    <th>参数标识</th>
                    <th>数据类型</th>
                    <th>必填约束</th>
                    <th>默认读取来源</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="p in selectedAction.parameters" :key="p.name">
                    <td><code class="oma-mono">{{ p.name }}</code></td>
                    <td><span class="type-badge">{{ p.type }}</span></td>
                    <td>{{ p.required ? '必填' : '选填' }}</td>
                    <td><code v-if="p.source" class="oma-mono">{{ p.source }}</code><span v-else class="muted">调用方传入</span></td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-else class="muted">此行动无需额外业务入参，直接作用于目标对象标识。</p>
          </section>

          <section class="oma-loop-block" aria-label="准入条件与规则逻辑门禁">
            <div class="oma-loop-head">
              <strong>准入条件与规则逻辑门禁 (Submission Criteria)</strong>
              <span class="oma-badge">{{ selectedAction.preconditions.length ? 'AND 全部满足可提交' : '无附加准入限制' }}</span>
            </div>

            <div v-if="selectedAction.preconditions.length" class="criteria-list">
              <div v-for="(cond, idx) in selectedAction.preconditions" :key="idx" class="criterion-row">
                <span class="crit-icon" aria-hidden="true">✓</span>
                <code class="cond-chip">{{ cond }}</code>
                <router-link
                  v-if="extractRuleId(cond)"
                  class="rule-jump"
                  :to="{ name: 'CognitiveBusinessMap', query: { ...context, page: 'logic', logic_id: extractRuleId(cond) } }"
                >
                  查看规则逻辑 {{ extractRuleId(cond) }} ↗
                </router-link>
              </div>
            </div>
            <p v-else class="muted">未配置显式准入条件，由角色权限与审批流控制执行边界。</p>
          </section>

          <section class="oma-loop-block" aria-label="属性写回与状态流转">
            <div class="oma-loop-head">
              <strong>属性写回与状态流转 (Rules &amp; Object Edits)</strong>
              <span class="oma-badge ok">受控原子事务写回</span>
            </div>

            <div v-if="selectedAction.effects.length || selectedAction.state_transitions.length" class="edits-list">
              <div v-for="(ef, idx) in selectedAction.effects" :key="'ef:' + idx" class="edit-row effect-chip">
                <span class="edit-verb modify">{{ effectTypeLabel(ef.effect_type) }}</span>
                <code>{{ ef.target }}</code>
                <span v-if="ef.expression" class="expr-arrow">← <code>{{ ef.expression }}</code></span>
              </div>
              <div v-for="(st, idx) in selectedAction.state_transitions" :key="'st:' + idx" class="edit-row state-chip">
                <span class="edit-verb transition">状态流转</span>
                <code>{{ st.object_type }}.{{ st.property }}</code>
                <span class="expr-arrow">: <code>{{ st.from }}</code> → <strong class="to-state">{{ st.to }}</strong></span>
              </div>
            </div>
            <p v-else class="muted">当前行动尚未声明对象属性写回或状态流转契约。</p>

            <div v-if="selectedAction.references.length" class="refs-wrap">
              <router-link
                v-for="ref in selectedAction.references"
                :key="ref"
                class="ref-card"
                :to="{ name: 'CognitiveJourneyDefinitions', query: context }"
              >
                <OntologyBadge resource="journey" :size="18" />
                <span>{{ ref }}</span>
                <small>查看旅程阶段 ↗</small>
              </router-link>
            </div>
          </section>
        </div>

        <!-- Right Pane: Persistent Action Sandbox Dry-Run Simulator -->
        <aside class="oma-loop-bench" aria-label="行动沙箱模拟与下游旅程引用">
          <div class="oma-loop-head">
            <strong>行动沙箱模拟试运行</strong>
            <button type="button" class="oma-btn primary" @click="runDrySimulation">▷ 执行沙箱预演</button>
          </div>

          <p class="muted">不改写线上事实库，实时预演准入门禁校验与原子属性变更计划。</p>

          <div class="sim-stack">
            <label class="sim-field">
              <span>目标实例 ({{ entityLabel(selectedAction.target_entity) }})</span>
              <select v-model="simInstanceId" aria-label="模拟目标实例" class="oma-select" @change="hydrateSimParams">
                <option v-if="!targetInstances.length" value="">无已加载实例（按默认值预演）</option>
                <option v-for="inst in targetInstances" :key="inst.id" :value="inst.id">
                  {{ inst.label }} ({{ inst.id }})
                </option>
              </select>
            </label>
            <label v-for="p in selectedAction.parameters" :key="p.name" class="sim-field">
              <span>入参 <code>{{ p.name }}</code> ({{ p.type }}){{ p.required ? ' *' : '' }}</span>
              <input
                v-model="simParams[p.name]"
                type="text"
                :aria-label="'模拟入参 ' + p.name"
                :placeholder="p.source || p.type"
                @keydown.enter.prevent="runDrySimulation"
              />
            </label>
          </div>

          <div v-if="simResult" class="sim-result-card" :class="simResult.ok ? 'ok' : 'pending'" data-action-sim-result>
            <div class="sim-head">
              <span class="oma-badge" :class="simResult.ok ? 'ok' : 'pending'">{{ simResult.verdict }}</span>
              <small class="muted">0 次落库写回</small>
            </div>
            <code>{{ simResult.summary }}</code>
          </div>
        </aside>
      </div>
    </template>

    <!-- Visual Action Contract Editor Modal -->
    <dialog v-if="editorOpen && draft" ref="modal" class="action-dialog" aria-labelledby="action-modal-title" @cancel.prevent="closeModal">
      <form :inert="saving" :aria-busy="saving" @submit.prevent="submitForm">
        <header class="modal-head">
          <div class="modal-title-inline">
            <h2 id="action-modal-title">{{ form.action === 'update' ? `编辑行动契约 · ${form.key}` : '新建行动类型契约' }}</h2>
            <span class="actor-pill">共享草稿 · 修订 {{ draft.revision }}</span>
          </div>
          <button type="button" class="close-btn" aria-label="关闭" :disabled="saving" @click="closeModal">×</button>
        </header>

        <div class="modal-body">
          <div class="pair">
            <label>
              行动名称
              <input
                v-model.trim="form.label"
                aria-label="行动名称"
                required
                maxlength="256"
                placeholder="例如，批复融资额度"
                @input="syncAutoActionKey"
              />
            </label>
            <label>
              唯一标识
              <input
                v-model.trim="form.key"
                aria-label="行动唯一标识"
                required
                maxlength="128"
                pattern="[A-Za-z_][A-Za-z0-9_]*"
                :disabled="form.action === 'update'"
                placeholder="approve_credit_facility"
                @input="manualKeyEdited = true"
              />
            </label>
          </div>

          <div class="pair">
            <label>
              目标对象 / 接口
              <select v-model="form.target_entity" aria-label="目标对象" required @change="syncAutoActionKey">
                <option value="" disabled>选择行动作用的目标对象</option>
                <optgroup label="对象类型">
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </optgroup>
                <optgroup v-if="(draft.interfaces ?? []).length" label="接口类型">
                  <option v-for="iface in draft.interfaces ?? []" :key="iface.key" :value="iface.key">{{ iface.label }} · {{ iface.key }}</option>
                </optgroup>
              </select>
            </label>
            <label>
              绑定技能标识（选填）
              <input v-model.trim="form.skill_id" aria-label="绑定技能标识" maxlength="128" :placeholder="form.key ? 'action.' + form.key : 'credit.approve_facility'" />
            </label>
          </div>

          <label>
            业务说明（选填）
            <textarea v-model.trim="form.description" aria-label="行动业务说明" rows="2" maxlength="4096" placeholder="描述该行动的业务意图、触发时机与审计要求" />
          </label>

          <section class="sub-card" aria-label="安全与治理门禁">
            <div class="sub-head">
              <strong>治理与授权主体</strong>
              <label class="inline-check">
                <input v-model="form.requires_approval" type="checkbox" @change="onApprovalToggle" />
                执行前需人工审批
              </label>
            </div>
            <div class="actor-checks">
              <label v-for="opt in actorOptions" :key="opt.key" class="inline-check">
                <input
                  type="checkbox"
                  :checked="form.allowed_actor_kinds.includes(opt.key)"
                  :disabled="opt.key === 'agent' && isHighRisk && !form.requires_approval"
                  @change="toggleActor(opt.key)"
                />
                {{ opt.label }}
              </label>
            </div>
            <small v-if="isHighRisk && !form.requires_approval" class="muted">
              当前模型处于 L3 高风险决策域，未开启人工审批时禁止 AI Agent 直接触发写回行动。
            </small>
          </section>

          <!-- Parameters -->
          <section class="sub-card" aria-label="动作入参配置">
            <div class="sub-head">
              <strong>动作入参 · {{ form.parameters.length }}</strong>
              <button type="button" class="btn small" @click="addParameter">＋ 新增入参</button>
            </div>
            <div v-for="(param, idx) in form.parameters" :key="idx" class="row-grid param-grid">
              <label>
                参数标识
                <input v-model.trim="param.name" :aria-label="'参数标识 ' + (idx + 1)" required pattern="[A-Za-z_][A-Za-z0-9_]*" placeholder="approved_amount" />
              </label>
              <label>
                类型
                <select v-model="param.type" :aria-label="'参数类型 ' + (idx + 1)">
                  <option v-for="t in scalarTypes" :key="t" :value="t">{{ t }}</option>
                </select>
              </label>
              <label>
                默认来源属性（选填）
                <select v-model="param.source" :aria-label="'参数来源属性 ' + (idx + 1)">
                  <option value="">用户输入</option>
                  <option v-for="opt in targetPropertyOptions" :key="opt.qualified" :value="opt.qualified">
                    {{ opt.label }}
                  </option>
                </select>
              </label>
              <label class="inline-check">
                <input v-model="param.required" type="checkbox" />必填
              </label>
              <button type="button" class="btn small danger-text" @click="form.parameters.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- Preconditions & Rule Logic Quick Bind -->
          <section class="sub-card" aria-label="前置条件配置">
            <div class="sub-head">
              <strong>准入条件与规则逻辑门禁 · {{ form.preconditions.length }}</strong>
              <div class="sub-tools">
                <select v-if="ruleLogicIds.length" class="quick-rule-select" aria-label="快速插入规则逻辑门禁" @change="insertRuleGate($event)">
                  <option value="">＋ 关联规则逻辑门禁…</option>
                  <option v-for="rl in ruleLogicIds" :key="rl.id" :value="rl.id">{{ rl.name }} ({{ rl.id }})</option>
                </select>
                <button type="button" class="btn small" @click="form.preconditions.push('')">＋ 新增条件</button>
              </div>
            </div>
            <div v-for="(_, idx) in form.preconditions" :key="idx" class="cond-row">
              <input
                v-model="form.preconditions[idx]"
                :aria-label="'前置条件 ' + (idx + 1)"
                placeholder="例如，!RULE_CORP_LGFV_REDLINE 或 exposure_amount_fen >= 0"
              />
              <button type="button" class="btn small danger-text" @click="form.preconditions.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- Property Writeback Effects -->
          <section class="sub-card" aria-label="属性写回效果配置">
            <div class="sub-head">
              <strong>属性写回与副作用 · {{ form.effects.length }}</strong>
              <button type="button" class="btn small" @click="addEffect">＋ 新增写回效果</button>
            </div>
            <div v-for="(ef, idx) in form.effects" :key="idx" class="row-grid effect-grid">
              <label>
                变更类型
                <select v-model="ef.effect_type" :aria-label="'变更类型 ' + (idx + 1)" @change="onEffectTypeChange(ef)">
                  <option value="update_property">修改对象属性</option>
                  <option value="create_object">创建对象实例</option>
                  <option value="link_objects">建立对象关系</option>
                  <option value="delete_object">归档/删除实例</option>
                </select>
              </label>
              <label v-if="ef.effect_type === 'update_property'">
                写回对象属性
                <select v-model="ef.target" :aria-label="'写回对象属性 ' + (idx + 1)" required>
                  <option value="" disabled>选择非主键对象属性</option>
                  <option v-for="opt in writablePropertyOptions" :key="opt.qualified" :value="opt.qualified">
                    {{ opt.label }}
                  </option>
                </select>
              </label>
              <label v-else-if="ef.effect_type === 'link_objects'">
                目标关系类型
                <select v-model="ef.target" :aria-label="'目标关系类型 ' + (idx + 1)" required>
                  <option value="" disabled>选择关系类型</option>
                  <option v-for="r in draft.relations" :key="r.key" :value="r.key">{{ r.label }} · {{ r.key }}</option>
                </select>
              </label>
              <label v-else>
                目标对象
                <select v-model="ef.target" :aria-label="'变更目标对象 ' + (idx + 1)" required>
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </select>
              </label>
              <label>
                赋值 / 表达式（选填）
                <input v-model.trim="ef.expression" :aria-label="'写回表达式 ' + (idx + 1)" placeholder="如 params.approved_amount" />
              </label>
              <button type="button" class="btn small danger-text" @click="form.effects.splice(idx, 1)">移除</button>
            </div>
          </section>

          <!-- State Transitions -->
          <section class="sub-card" aria-label="状态流转配置">
            <div class="sub-head">
              <strong>状态流转契约 · {{ form.state_transitions.length }}</strong>
              <button type="button" class="btn small" @click="addTransition">＋ 新增状态流转</button>
            </div>
            <div v-for="(st, idx) in form.state_transitions" :key="idx" class="row-grid state-grid">
              <label>
                对象类型
                <select v-model="st.object_type" :aria-label="'状态对象 ' + (idx + 1)" @change="onTransitionObjectChange(st)">
                  <option v-for="e in orderedEntities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </select>
              </label>
              <label>
                状态属性
                <select v-model="st.property" :aria-label="'状态属性 ' + (idx + 1)" required>
                  <option value="" disabled>选择状态字段</option>
                  <option v-for="p in propertiesOf(st.object_type)" :key="p.key" :value="p.key">{{ p.label }} · {{ p.key }}</option>
                </select>
              </label>
              <label>
                原状态
                <input v-model.trim="st.from" :aria-label="'原状态 ' + (idx + 1)" required placeholder="请输入起始状态" />
              </label>
              <label>
                目标状态
                <input v-model.trim="st.to" :aria-label="'目标状态 ' + (idx + 1)" required placeholder="approved" />
              </label>
              <button type="button" class="btn small danger-text" @click="form.state_transitions.splice(idx, 1)">移除</button>
            </div>
          </section>
        </div>

        <p v-if="formError" role="alert" class="modal-err">{{ formError }}</p>

        <footer class="modal-foot">
          <button type="button" class="btn" :disabled="saving" @click="closeModal">取消</button>
          <button type="submit" class="btn primary" :disabled="saving || !form.key.trim() || !form.label.trim() || !form.target_entity">
            {{ saving ? '正在保存…' : '保存行动草稿' }}
          </button>
        </footer>
      </form>
    </dialog>

    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupScope } from '../api/groups.api'
import {
  getOntologyDraft,
  saveOntologyDraft,
  type ActionEffect,
  type ActionParameter,
  type ActionStateTransition,
  type DesignAction,
  type OntologyDraft,
  type PublishOntologyResponse,
} from '../api/ontologyDesign.api'
import { knownObjectKinds, objectTone } from '../composables/objectTone'
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import OntologyBadge from './OntologyBadge.vue'
import OntologyPublishModal from './OntologyPublishModal.vue'

interface SimInstance {
  id: string
  entityType: string
  label: string
  props: Record<string, string>
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const defCounts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey, {})

const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')
const keyword = ref('')
const targetFilter = ref(String(route.query.object_type || ''))
const focusedAction = computed(() => String(route.query.action || ''))
const selectedKey = ref(String(route.query.action || ''))
const publishingDraft = ref(false)

const ruleLogicIds = ref<Array<{ id: string; name: string }>>([])
const graphInstances = ref<SimInstance[]>([])
const simInstanceId = ref('')
const simParams = reactive<Record<string, string>>({})
const simResult = ref<{ ok: boolean; verdict: string; summary: string } | null>(null)

const modal = ref<HTMLDialogElement>()
const editorOpen = ref(false)
const saving = ref(false)
const formError = ref('')
const manualKeyEdited = ref(false)

const scalarTypes = ['string', 'text', 'int', 'int64', 'float', 'decimal', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp']
const actorOptions = [
  { key: 'human', label: '业务人员（Human）' },
  { key: 'deterministic_pipeline', label: '确定性管线（Pipeline）' },
  { key: 'agent', label: 'AI 智能体（Agent）' },
]

const form = reactive<{
  action: 'create' | 'update'
  key: string
  label: string
  description: string
  target_entity: string
  skill_id: string
  requires_approval: boolean
  allowed_actor_kinds: string[]
  parameters: ActionParameter[]
  preconditions: string[]
  effects: ActionEffect[]
  state_transitions: ActionStateTransition[]
}>({
  action: 'create',
  key: '',
  label: '',
  description: '',
  target_entity: '',
  skill_id: '',
  requires_approval: true,
  allowed_actor_kinds: ['human'],
  parameters: [],
  preconditions: [],
  effects: [],
  state_transitions: [],
})

const isHighRisk = computed(() => !!draft.value?.relation_policy_enabled)
const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedEntities = computed(() => [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)))
const entityLabelMap = computed(() => {
  const m = new Map<string, string>()
  for (const e of draft.value?.entities ?? []) m.set(e.key, e.label)
  for (const i of draft.value?.interfaces ?? []) m.set(i.key, i.label)
  return m
})
const entityLabel = (key: string) => entityLabelMap.value.get(key) || key

function actionCountForEntity(entityKey: string): number {
  return (draft.value?.actions ?? []).filter(a => a.target_entity === entityKey).length
}

function actorLabel(k: string) {
  return k === 'human' ? '人工触发' : k === 'agent' ? 'AI Agent' : k === 'deterministic_pipeline' ? '确定性管线' : k
}

function effectTypeLabel(t: string) {
  switch (t) {
    case 'update_property': return 'Modify'
    case 'create_object': return 'Create'
    case 'link_objects': return 'Create Link'
    case 'delete_object': return 'Archive'
    default: return t
  }
}

function extractRuleId(cond: string): string {
  const m = cond.match(/\b(RULE_[A-Z0-9_]+)\b/)
  return m?.[1] || ''
}

const visibleActions = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return (draft.value?.actions ?? []).filter(a => {
    if (targetFilter.value && a.target_entity !== targetFilter.value) return false
    if (!q) return true
    const hay = [
      a.label, a.key, a.description, a.target_entity, entityLabel(a.target_entity), a.skill_id,
      ...a.parameters.map(p => `${p.name} ${p.source || ''}`),
      ...a.effects.map(ef => `${ef.target} ${ef.expression || ''}`),
      ...a.state_transitions.map(st => `${st.object_type}.${st.property} ${st.from} ${st.to}`),
    ].join(' ').toLowerCase()
    return hay.includes(q)
  })
})

const actionPage = useLocalList(() => visibleActions.value, () => [keyword.value, targetFilter.value])

const selectedAction = computed<DesignAction | undefined>(() => {
  const all = draft.value?.actions ?? []
  if (!all.length) return undefined
  return all.find(a => a.key === focusedAction.value) || all.find(a => a.key === selectedKey.value) || visibleActions.value[0]
})

const inDetail = computed(() => Boolean(route.query.action) && Boolean(selectedAction.value))

function backToActionCatalog() {
  const nextQuery: Record<string, any> = { ...route.query }
  delete nextQuery.action
  void router.replace({ query: nextQuery })
}

useOntologyDetailNav(() => {
  if (!inDetail.value || !selectedAction.value) return null
  const act = selectedAction.value
  return {
    backLabel: '返回行动类型',
    title: act.label,
    subtitle: act.key,
    badgeKind: act.key,
    badgeResource: 'action',
    statusLabel: act.requires_approval ? '需人工审批' : '免批派发',
    statusTone: act.changed ? 'pending' : 'ok',
    summary: [
      { label: '目标对象', value: entityLabel(act.target_entity) },
      { label: '入参与门禁', value: `${act.parameters.length} 入参 · ${act.preconditions.length} 门禁` },
      { label: '原子写回', value: `${act.effects.length} 写回 · ${act.state_transitions.length} 流转` },
      { label: '旅程挂载', value: `${act.references.length} 处阶段引用` },
    ],
    tabs: [],
    activeTab: 'closed-loop',
    onBack: backToActionCatalog,
    onSelectTab: () => {},
  }
})

function selectAction(key: string) {
  selectedKey.value = key
  simResult.value = null
  void router.replace({ query: { ...route.query, action: key } })
  nextTick(() => {
    simInstanceId.value = targetInstances.value[0]?.id || ''
    hydrateSimParams()
    runDrySimulation()
  })
}

const targetInstances = computed(() => {
  const target = selectedAction.value?.target_entity
  if (!target) return []
  return graphInstances.value.filter(i => i.entityType === target)
})

function hydrateSimParams() {
  const act = selectedAction.value
  if (!act) return
  for (const k of Object.keys(simParams)) delete simParams[k]
  const inst = targetInstances.value.find(i => i.id === simInstanceId.value)
  for (const p of act.parameters) {
    const bareProp = p.source?.split('.').pop() || ''
    simParams[p.name] = (bareProp && inst?.props[bareProp]) || (p.type === 'money_fen' ? '5000000000' : p.type === 'rate_bps' ? '2500' : '模拟输入值')
  }
  simResult.value = null
}

function runDrySimulation() {
  const act = selectedAction.value
  if (!act) return
  const missing = act.parameters.find(p => p.required && !String(simParams[p.name] ?? '').trim())
  if (missing) {
    simResult.value = {
      ok: false,
      verdict: '准入拦截',
      summary: `缺少必填参数 ${missing.name} (${missing.type})`,
    }
    return
  }
  const inst = targetInstances.value.find(i => i.id === simInstanceId.value)
  const targetDesc = inst ? `${inst.label} (${inst.id})` : `${act.target_entity} 沙箱实例`
  const edits: string[] = []
  for (const ef of act.effects) {
    const paramMatch = ef.expression?.match(/^params\.([A-Za-z0-9_]+)$/)
    const val = paramMatch?.[1] ? simParams[paramMatch[1]] : ef.expression || '已计算值'
    edits.push(`${ef.target} := ${val}`)
  }
  for (const st of act.state_transitions) {
    edits.push(`${st.object_type}.${st.property}: ${st.from} -> ${st.to}`)
  }
  simResult.value = {
    ok: true,
    verdict: act.requires_approval ? '预检通过 · 待人工审批签发' : '预检通过 · 可直接执行',
    summary: `[${targetDesc}] ${edits.join(' ; ') || '无属性变更'}`,
  }
}

function propertiesOf(entityKey: string) {
  return draft.value?.entities.find(e => e.key === entityKey)?.properties ?? []
}

const targetPropertyOptions = computed(() => {
  const target = draft.value?.entities.find(e => e.key === form.target_entity)
  if (!target) return []
  return target.properties
    .filter(p => p.type !== 'struct' && p.type !== 'struct[]')
    .map(p => ({ qualified: `${target.key}.${p.key}`, label: `${target.label}.${p.label} (${p.key})` }))
})

const writablePropertyOptions = computed(() => {
  const entities = [...orderedEntities.value].sort((a, b) =>
    (a.key === form.target_entity ? -1 : b.key === form.target_entity ? 1 : 0),
  )
  return entities.flatMap(e =>
    e.properties
      .filter(p => !e.primary_keys.includes(p.key))
      .map(p => ({ qualified: `${e.key}.${p.key}`, label: `${e.label}.${p.label} (${e.key}.${p.key})` })),
  )
})

function buildSuggestedActionKey(): string {
  const entitySnake = (form.target_entity || 'object')
    .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
    .replace(/[^A-Za-z0-9]+/g, '_')
    .toLowerCase()
  const asciiWords = (form.label.match(/[A-Za-z][A-Za-z0-9]*/g) || []).join('_').toLowerCase().slice(0, 20)
  const existing = new Set((draft.value?.actions ?? []).map(a => a.key.toLowerCase()))
  if (asciiWords.length >= 2) {
    const candidate = `action_${entitySnake}_${asciiWords}`
    if (!existing.has(candidate)) return candidate
  }
  let seq = 1
  while (existing.has(`action_${entitySnake}_${String(seq).padStart(2, '0')}`)) seq++
  return `action_${entitySnake}_${String(seq).padStart(2, '0')}`
}

function syncAutoActionKey() {
  if (form.action !== 'create' || manualKeyEdited.value) return
  form.key = buildSuggestedActionKey()
}

function insertRuleGate(ev: Event) {
  const sel = ev.target as HTMLSelectElement
  const ruleId = sel.value
  if (!ruleId) return
  form.preconditions.push(`!${ruleId}`)
  sel.value = ''
}

async function openCreate() {
  if (!draft.value) return
  formError.value = ''
  manualKeyEdited.value = false
  form.action = 'create'
  form.label = ''
  form.description = ''
  form.target_entity = targetFilter.value || orderedEntities.value[0]?.key || ''
  form.key = buildSuggestedActionKey()
  form.skill_id = ''
  form.requires_approval = true
  form.allowed_actor_kinds = ['human']
  form.parameters = []
  form.preconditions = []
  form.effects = []
  form.state_transitions = []
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

async function openEdit(act: DesignAction) {
  formError.value = ''
  manualKeyEdited.value = true
  form.action = 'update'
  form.key = act.key
  form.label = act.label
  form.description = act.description
  form.target_entity = act.target_entity
  form.skill_id = act.skill_id || ''
  form.requires_approval = act.requires_approval
  form.allowed_actor_kinds = act.allowed_actor_kinds?.length ? [...act.allowed_actor_kinds] : ['human']
  form.parameters = act.parameters.map(p => ({ ...p, source: p.source || '' }))
  form.preconditions = [...act.preconditions]
  form.effects = act.effects.map(ef => ({ ...ef, expression: ef.expression || '' }))
  form.state_transitions = act.state_transitions.map(st => ({ ...st }))
  editorOpen.value = true
  await nextTick()
  modal.value?.showModal()
}

function closeModal() {
  if (!saving.value) editorOpen.value = false
}

function onApprovalToggle() {
  if (isHighRisk.value && !form.requires_approval) {
    form.allowed_actor_kinds = form.allowed_actor_kinds.filter(k => k !== 'agent')
    if (!form.allowed_actor_kinds.length) form.allowed_actor_kinds = ['human']
  }
}

function toggleActor(actorKey: string) {
  const idx = form.allowed_actor_kinds.indexOf(actorKey)
  if (idx >= 0) {
    if (form.allowed_actor_kinds.length > 1) form.allowed_actor_kinds.splice(idx, 1)
  } else {
    form.allowed_actor_kinds.push(actorKey)
  }
}

function addParameter() {
  form.parameters.push({ name: '', type: 'string', required: true, source: '' })
}

function addEffect() {
  const firstProp = writablePropertyOptions.value[0]?.qualified || ''
  form.effects.push({ effect_type: 'update_property', target: firstProp, expression: '' })
}

function onEffectTypeChange(ef: ActionEffect) {
  if (ef.effect_type === 'update_property') ef.target = writablePropertyOptions.value[0]?.qualified || ''
  else if (ef.effect_type === 'link_objects') ef.target = draft.value?.relations[0]?.key || ''
  else ef.target = form.target_entity || orderedEntities.value[0]?.key || ''
}

function addTransition() {
  const obj = orderedEntities.value.find(e => e.key === form.target_entity)?.key || orderedEntities.value[0]?.key || ''
  const prop = propertiesOf(obj)[0]?.key || ''
  form.state_transitions.push({ object_type: obj, property: prop, from: '', to: '' })
}

function onTransitionObjectChange(st: ActionStateTransition) {
  st.property = propertiesOf(st.object_type)[0]?.key || ''
}

async function submitForm() {
  if (!draft.value || saving.value) return
  saving.value = true
  formError.value = ''
  try {
    const targetKey = form.key.trim()
    const saved = await saveOntologyDraft(
      draft.value,
      {
        action: form.action,
        kind: 'action',
        key: targetKey,
        label: form.label.trim(),
        description: form.description.trim(),
        target_entity: form.target_entity,
        skill_id: form.skill_id.trim(),
        requires_approval: form.requires_approval,
        allowed_actor_kinds: form.allowed_actor_kinds,
        parameters: form.parameters.map(p => ({
          name: p.name.trim(),
          type: p.type,
          required: p.required,
          ...(p.source ? { source: p.source } : {}),
        })),
        preconditions: form.preconditions.map(c => c.trim()).filter(Boolean),
        effects: form.effects.map(ef => ({
          effect_type: ef.effect_type,
          target: ef.target,
          ...(ef.expression?.trim() ? { expression: ef.expression.trim() } : {}),
        })),
        state_transitions: form.state_transitions.map(st => ({
          object_type: st.object_type,
          property: st.property,
          from: st.from.trim(),
          to: st.to.trim(),
        })),
      },
      groupScope(route.query),
    )
    draft.value = saved
    syncOntologyDraftCounts(saved, defCounts, resourceCounts)
    selectedKey.value = targetKey
    editorOpen.value = false
    void router.replace({ query: { ...route.query, action: targetKey } })
    message.success(`行动契约已保存 · 修订 ${saved.revision}`)
  } catch (reason) {
    formError.value = reason instanceof Error ? reason.message : '保存行动契约失败，请检查后重试。'
  } finally {
    saving.value = false
  }
}

async function confirmDelete(act: DesignAction) {
  if (!draft.value || act.references.length > 0) return
  try {
    const saved = await saveOntologyDraft(
      draft.value,
      { action: 'delete', kind: 'action', key: act.key, label: act.label },
      groupScope(route.query),
    )
    draft.value = saved
    syncOntologyDraftCounts(saved, defCounts, resourceCounts)
    if (route.query.action === act.key) {
      backToActionCatalog()
    }
    message.success(`已从草稿移除行动「${act.label}」 · 修订 ${saved.revision}`)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '移除行动失败。')
  }
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  syncOntologyDraftCounts(next, defCounts, resourceCounts)
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [ontRes, rulesRes, graphRes] = await Promise.allSettled([
      getOntologyDraft(),
      cognitiveFetch('/api/cognitive/logic-assets/drafts').then(r => (r.ok ? r.json() : { items: [] })),
      cognitiveFetch('/api/cognitive/instance-graph?depth=1').then(r => (r.ok ? r.json() : { nodes: [] })),
    ])
    if (ontRes.status === 'fulfilled') {
      draft.value = ontRes.value
      syncOntologyDraftCounts(ontRes.value, defCounts, resourceCounts)
    } else {
      throw ontRes.reason
    }
    if (rulesRes.status === 'fulfilled' && Array.isArray(rulesRes.value?.items)) {
      ruleLogicIds.value = rulesRes.value.items.map((x: any) => ({ id: String(x.id), name: String(x.name || x.id) }))
    }
    if (graphRes.status === 'fulfilled' && Array.isArray(graphRes.value?.nodes)) {
      graphInstances.value = graphRes.value.nodes
        .filter((n: any) => n && n.type === 'inst' && n.entity_type_key)
        .map((n: any) => {
          const entDef = draft.value?.entities.find(e => e.key === n.entity_type_key)
          const propsMap: Record<string, string> = {}
          if (Array.isArray(n.properties)) {
            for (const p of n.properties) {
              if (!p?.key) continue
              propsMap[String(p.key)] = String(p.value ?? '')
              const matched = entDef?.properties.find(ep => ep.key === p.key || ep.label === p.key)
              if (matched) propsMap[matched.key] = String(p.value ?? '')
            }
          }
          return {
            id: String(n.instance_id || String(n.id || '').replace(/^I:/, '')),
            entityType: String(n.entity_type_key),
            label: String(n.full_name || n.label || n.id),
            props: propsMap,
          }
        })
    }
    simInstanceId.value = targetInstances.value[0]?.id || ''
    hydrateSimParams()
    if (inDetail.value) {
      runDrySimulation()
    }
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '无法读取本体草稿。'
  } finally {
    loading.value = false
  }
}

watch(() => route.query.object_type, val => {
  if (typeof val === 'string') targetFilter.value = val
})

watch(() => route.query.action, val => {
  if (typeof val === 'string' && val) selectedKey.value = val
})

onMounted(load)
</script>

<style scoped>
.actions-workbench {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --danger: #dc2626;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .actions-workbench {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
  --danger: #f87171;
}
* { box-sizing: border-box; }
h1, h2, p { margin: 0; }
code { font: 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }

/* Hero Card */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.bar, .title-group, .bar-tools, .filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.page-title { font-size: 20px; font-weight: 720; letter-spacing: -0.2px; }
.subtitle-chip {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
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
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
}
.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .status-pill.ok { color: #34d399; }
.status-pill.dirty {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
}
.status-dot { width: 6.5px; height: 6.5px; border-radius: 999px; background: currentColor; }

.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-main);
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, color 0.14s ease;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); background: var(--wash); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #ffffff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #ffffff; background: var(--accent); }
html[data-theme='dark'] .btn.primary { color: #0f172a; }
.btn.publish-btn { border-color: color-mix(in srgb, var(--accent) 40%, var(--border)); color: var(--accent); background: var(--wash); }
.btn.small { padding: 5px 10px; font-size: 12px; border-radius: 7px; }
.btn:disabled { opacity: 0.52; cursor: not-allowed; }
.danger-text { color: var(--danger); }

.filters { display: flex; flex-wrap: wrap; gap: 6px; }
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.filters button small { opacity: 0.85; }
.filters button.active {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}
.obj-dot { width: 7.5px; height: 7.5px; border-radius: 999px; flex: none; }

.search {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  width: min(310px, 100%);
  height: 35px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); background: var(--surface); }
.search svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: 12.5px inherit;
}
.clear-btn { border: 0; background: none; color: var(--accent); cursor: pointer; font: 600 12px/1 inherit; }

.muted, small { color: var(--ink-sub); font-size: 12px; }
.notice-banner {
  margin: 0;
  padding: 10px 20px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  font-size: 12.5px;
}
.notice-banner.err { color: var(--danger); }
.col-right { text-align: right; white-space: nowrap; }
.row-actions { display: inline-flex; align-items: center; gap: 6px; }

/* One-Screen Balanced Workspace (No vertical overflow, no artificial filler voids) */
.catalog { margin-top: 12px; display: flex; flex-direction: column; }
.empty-box { flex: 1; align-content: center; }
.workspace-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(400px, 1fr);
  align-items: start;
  gap: 12px;
}
@media (max-width: 1120px) {
  .workspace-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
.act-left-col {
  display: grid;
  gap: 12px;
  min-width: 0;
}
.act-table-panel,
.act-sandbox-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  min-width: 0;
  overflow: hidden;
}
.act-sandbox-card {
  padding: 12px 16px;
  display: grid;
  gap: 10px;
}
.act-table-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12px;
}
.act-table-scroll { width: 100%; max-height: 256px; overflow: auto; }
.act-catalog-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12.5px;
}
.act-catalog-table th {
  padding: 7px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 650;
  white-space: nowrap;
}
.act-catalog-table td {
  padding: 7px 10px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.act-table-row {
  display: table-row !important;
  border: 0 !important;
  border-radius: 0 !important;
  padding: 0 !important;
  background: transparent;
  cursor: pointer;
  transition: background-color 0.12s ease;
}
.act-table-row:hover { background: var(--surface-2); box-shadow: none !important; }
.act-table-row.active, .act-table-row.focused {
  background: color-mix(in srgb, var(--accent) 7%, var(--surface));
  box-shadow: none !important;
}
.act-cell-id { display: grid; gap: 1px; }
.act-pager-pin { border-top: 1px solid var(--border); background: var(--surface-2); }
.detail-panel { display: flex; flex-direction: column; }
.stage-section:last-child { flex: 1; align-content: start; }
.modal-title-inline { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.action-card {
  display: grid;
  gap: 5px;
  width: 100%;
  padding: 13px 15px;
  text-align: left;
  border: 1.5px solid var(--border);
  border-radius: 13px;
  background: var(--surface);
  color: var(--ink-main);
  font: inherit;
  cursor: pointer;
  transition: border-color 0.14s ease, box-shadow 0.14s ease;
}
.action-card:hover { border-color: color-mix(in srgb, var(--accent) 55%, var(--border)); }
.action-card.active, .action-card.focused {
  border-color: var(--accent);
  box-shadow: 0 6px 18px rgba(34, 91, 218, 0.09);
}
.ac-top, .ac-foot {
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
  padding: 2px 8px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 12%, var(--surface));
  color: var(--hue, var(--accent));
  font-size: 11px;
  font-weight: 630;
}
.host-pill code { font-size: 10.5px; color: inherit; opacity: 0.9; }
html[data-theme='dark'] .host-pill { color: color-mix(in srgb, var(--hue, var(--accent)) 65%, #fff); }

.gov-badge {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 630;
}
.gov-badge.approval { color: #b45309; background: rgba(245, 158, 11, 0.14); }
.gov-badge.auto { color: #059669; background: rgba(16, 185, 129, 0.13); }
.gov-badge.dirty { color: var(--accent); background: var(--wash); }
html[data-theme='dark'] .gov-badge.approval { color: #fcd34d; }
html[data-theme='dark'] .gov-badge.auto { color: #34d399; }

.ac-name { font-size: 14px; font-weight: 680; line-height: 1.35; margin-top: 2px; }
.ac-key { font-size: 11px; }
.ac-foot { margin-top: 4px; padding-top: 6px; border-top: 1px solid var(--border); }
.skill-mini { font-size: 11px; }
.ac-stat { font-size: 11.5px; }

/* Right 4-Stage Detail Panel */
.detail-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.03);
  min-width: 0;
  overflow: hidden;
}
.detail-head {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 8px;
}
.dh-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
}
.dh-identity {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 10px;
}
.dh-identity h2 { font-size: 19px; font-weight: 720; }
.id-chip, .actor-pill, .skill-code {
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
  color: var(--ink-sub);
}
.host-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 7px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 10%, var(--surface));
  color: var(--hue, var(--accent));
  text-decoration: none;
  font-size: 12px;
  font-weight: 620;
}
.host-link code { color: inherit; }
.dh-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.desc-banner {
  padding: 10px 13px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12.5px;
}

/* Simulator Drawer */
.sim-drawer {
  display: grid;
  gap: 10px;
  padding: 13px 15px;
  border-radius: 10px;
  border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
  background: var(--surface-2);
}
.sim-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.sim-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); gap: 10px; }
.sim-stack { display: grid; gap: 10px; }
.sim-field { display: grid; gap: 4px; font-size: 12px; }
.sim-field input, .sim-field select {
  width: 100%;
  min-width: 0;
  height: 32px;
  padding: 0 9px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  font: 12.5px inherit;
}
.sim-foot { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
.sim-output { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.sim-result-card {
  display: grid;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
}
.sim-result-card.ok {
  border-color: rgba(16, 185, 129, 0.34);
}
.sim-result-card code {
  color: var(--ink-main);
  overflow-wrap: anywhere;
}

/* Four Stages */
.stage-section {
  padding: 11px 16px;
  border-bottom: 1px solid var(--border);
  display: grid;
  gap: 8px;
}
.stage-section:last-child { border-bottom: 0; }
.stage-head { display: flex; align-items: center; flex-wrap: wrap; gap: 9px; }
.stage-num {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: var(--wash);
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
  flex: none;
}
.stage-head strong { font-size: 14px; font-weight: 680; }
.stage-meta {
  margin-left: auto;
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
}

.param-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 10px;
}
.param-card {
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  display: grid;
  gap: 4px;
}
.pc-main { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.pc-main code { color: var(--ink-main); font-weight: 650; }
.type-badge {
  font-style: normal;
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--wash);
  color: var(--accent);
  font: 600 11px ui-monospace, monospace;
}

.criteria-list, .edits-list { display: grid; gap: 8px; }
.criterion-row, .edit-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 9px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.crit-icon {
  display: inline-grid;
  place-items: center;
  width: 18px;
  height: 18px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.14);
  color: #059669;
  font-size: 11px;
  font-weight: 700;
}
.cond-chip { color: var(--ink-main); font-weight: 560; }
.rule-jump {
  margin-left: auto;
  color: var(--accent);
  text-decoration: none;
  font-size: 12px;
  font-weight: 600;
}
.rule-jump:hover { text-decoration: underline; }

.edit-verb {
  padding: 2px 8px;
  border-radius: 5px;
  font: 650 11px ui-monospace, monospace;
}
.edit-verb.modify { color: var(--accent); background: var(--wash); }
.edit-verb.transition { color: #6d28d9; background: rgba(124, 58, 237, 0.12); }
html[data-theme='dark'] .edit-verb.transition { color: #c4b5fd; }
.edit-row > code { color: var(--ink-main); font-weight: 620; }
.to-state { color: #059669; font-family: ui-monospace, monospace; }
html[data-theme='dark'] .to-state { color: #34d399; }

.refs-wrap { display: flex; flex-wrap: wrap; gap: 8px; }
.ref-card {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 13px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  text-decoration: none;
  font-weight: 560;
}
.ref-card:hover { border-color: var(--accent); color: var(--accent); }

/* Modal */
.action-dialog {
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: min(760px, 95vw);
  max-height: 90dvh;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
  color: var(--ink-main);
  box-shadow: 0 24px 80px rgba(15, 23, 42, 0.25);
}
.action-dialog::backdrop { background: rgba(15, 23, 42, 0.45); }
.action-dialog form { display: flex; flex-direction: column; max-height: 90dvh; }
.modal-head, .modal-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 15px 20px;
  border-bottom: 1px solid var(--border);
}
.modal-foot { border-bottom: 0; border-top: 1px solid var(--border); justify-content: flex-end; }
.kicker { font-size: 12px; color: var(--ink-sub); }
.modal-head h2 { font-size: 17px; font-weight: 680; margin-top: 2px; }
.close-btn {
  width: 30px;
  height: 30px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 18px;
  cursor: pointer;
}
.modal-body {
  padding: 16px 20px;
  overflow-y: auto;
  display: grid;
  gap: 12px;
}
.pair { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.modal-body label { display: grid; gap: 4px; font-size: 12.5px; font-weight: 560; min-width: 0; }
.modal-body input:not([type='checkbox']), .modal-body select, .modal-body textarea {
  width: 100%;
  min-width: 0;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface);
  color: var(--ink-main);
  font: 13px/1.4 inherit;
}
.sub-card {
  padding: 11px 13px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
  display: grid;
  gap: 9px;
}
.sub-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.sub-tools { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.quick-rule-select { max-width: 220px; font-size: 12px !important; padding: 4px 8px !important; }
.actor-checks { display: flex; flex-wrap: wrap; gap: 14px; }
.inline-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
  white-space: nowrap;
}
.row-grid { display: grid; gap: 8px; align-items: end; padding-top: 6px; border-top: 1px dashed var(--border); }
.param-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 0.8fr) minmax(0, 1.3fr) auto auto; }
.effect-grid { grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.4fr) minmax(0, 1.1fr) auto; }
.state-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 0.8fr) minmax(0, 0.8fr) auto; }
.cond-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 8px; }
.modal-err {
  margin: 0 20px 8px;
  padding: 8px 12px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--danger) 10%, var(--surface));
  border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--border));
  color: var(--danger);
  font-size: 12.5px;
}
@media (max-width: 1120px) {
  .workspace-grid { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 680px) {
  .hero-card, .detail-head, .stage-section { padding: 14px; }
  .search { width: 100%; }
  .pair, .param-grid, .effect-grid, .state-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
