<script setup lang="ts">
import { computed, h, ref } from 'vue'
import {
  publishedBaseline,
  simulateSkillTurn,
  type Draft,
  type SkillScenarioId
} from './model'
import iconsText from '../../../../../docs/engineering/progress/lucide.json?raw'
import './studio.css'

const props = withDefaults(
  defineProps<{
    embedded?: boolean
    pinnedDraft?: Draft
    candidateBlocked?: boolean
  }>(),
  {
    embedded: false,
    candidateBlocked: false
  }
)

const emit = defineEmits<{
  openLogic: []
}>()

const icons = JSON.parse(iconsText) as Record<string, string>
const Icon = (p: { name: string }) =>
  h('svg', {
    width: 15,
    height: 15,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    'stroke-width': 1.8,
    'stroke-linecap': 'round',
    'stroke-linejoin': 'round',
    'aria-hidden': true,
    innerHTML: icons[p.name] || icons.CircleDot
  })

const scenario = ref<SkillScenarioId>('override_attempt')
const rightMode = ref<'preview' | 'debug'>('preview')
const activeConfig = computed(() => props.pinnedDraft ?? publishedBaseline)
const turn = computed(() => simulateSkillTurn(scenario.value, activeConfig.value))
</script>

<template>
  <section class="als-shell" :class="{ 'is-embedded': embedded }" aria-label="智能体技能执业规程与职责边界工作台">
    <header class="als-topbar">
      <span v-if="!embedded" class="als-brand">
        <span class="als-brand-logo"><Icon name="Network" /></span>
        Cognitive
      </span>
      <span class="als-crumb">
        <span>智能体技能 Skills</span>
        <Icon name="ChevronRight" />
        <strong>K-DD04 · 关联担保核查技能 (v2)</strong>
      </span>
      <span class="als-chip blue">仅委托编排与解释 · 零内嵌计算公式 · 零直写账本</span>
      <span class="als-chip green">已投放页面：关联分析 / 授信尽调工作台</span>
      <span class="als-grow" />
      <div class="als-topbar-tools">
        <button type="button" class="als-btn" @click="emit('openLogic')">
          查看绑定的 AIP Logic (guarantee.review) ↗
        </button>
      </div>
    </header>

    <div class="als-workspace is-skill" :class="{ 'is-embedded': embedded }">
      <!-- Standalone Left Rail (matches OntologyNav 1:1 when opened offline) -->
      <aside v-if="!embedded" class="als-leftrail" aria-label="本体管理功能栏">
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>方案设计</span><small>4</small>
        </button>
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>本体总览</span>
        </button>
        <hr class="als-rail-divider" />
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>对象类型</span><small>8</small>
        </button>
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>关系类型</span><small>16</small>
        </button>
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>结构体</span><small>9</small>
        </button>
        <hr class="als-rail-divider" />
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>规则逻辑</span>
        </button>
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>行动类型</span><small>14</small>
        </button>
        <button type="button" class="als-rail-item" @click="emit('openLogic')">
          <span>fx 函数 Functions</span><small>12</small>
        </button>
        <button type="button" class="als-rail-item active" aria-current="page">
          <span>智能体技能 Skills</span><small>6</small>
        </button>
        <div class="als-rail-foot">保持统一本体左栏</div>
      </aside>

      <!-- Center: Skill Playbook 4-Card Contract -->
      <main class="als-canvas">
        <div class="als-canvas-bar">
          <strong>Skill 执业规程（只管何时用、缺什么问、调哪个函数、怎么解释）</strong>
          <span class="als-chip mono">SPEC · K-DD04@v2</span>
        </div>

        <div class="als-spine">
          <!-- Card 01 -->
          <article class="als-block">
            <div class="als-block-head">
              <span class="als-block-idx">01</span>
              <strong class="als-block-title">Pre-run 会话上下文与消歧补问规程 (Clarification Policy)</strong>
              <span class="als-grow" />
              <span class="als-chip green">● 已启用</span>
            </div>
            <div class="als-param-rows">
              <div class="als-param-row">
                <span class="als-muted">页面自动注入上下文：</span>
                <span class="als-chip mono">activeCaseId (当前在办案号)</span>
                <span class="als-chip mono">selectedOrg (画布选中主体)</span>
                <span class="als-chip mono">asOf (业务时点)</span>
              </div>
              <div class="als-param-row">
                <span class="als-chip green">✓ 规则 1</span>
                <span>同名主体或多笔在办尽调案卷 → 先列候选清单由用户点选，严禁自动猜测或跨案合并查询</span>
              </div>
              <div class="als-param-row">
                <span class="als-chip green">✓ 规则 2</span>
                <span>用户笼统提问“有没有隐性担保” → 先列已获准核查项（同控担保 / 互保闭环 / 授权例外）及停止条件，不越界扩查</span>
              </div>
            </div>
          </article>

          <div class="als-connector" />

          <!-- Card 02 -->
          <article class="als-block selected">
            <div class="als-block-head">
              <span class="als-block-idx">02</span>
              <strong class="als-block-title">During Run 受限工具绑定槽 (Tools · 仅绑定已发布 Function 版本)</strong>
            </div>
            <div class="als-subbox">
              <div class="als-sublabel">
                <span>
                  <span class="als-chip blue mono">fx Call Function</span>
                  <strong> guarantee.review（关联担保复核）</strong>
                </span>
                <button type="button" class="als-btn" @click="emit('openLogic')">打开函数编排 ↗</button>
              </div>
              <div class="als-inline-controls">
                <span class="als-chip amber mono">🔒 Pinned @{{ activeConfig.version }}</span>
                <span v-if="candidateBlocked" class="als-chip red">
                  新候选版 v1.3.0 因 T02 回归门禁阻断未切换
                </span>
                <span v-else class="als-chip green">
                  当前复核线完全引用函数契约（≥ {{ activeConfig.threshold }} 万元 · 零副本）
                </span>
              </div>
              <div class="als-codebox">
                参数投影：案号 → caseRef | 选定担保集 → contracts | 核查时点 → asOf
              </div>
              <div class="als-refusal-box">
                🛡 架构红线：Skill 内严禁复制“100万元复核线”等业务计算公式；所有口径变更统一在 AIP Logic 发版并通过冻结回归套件。
              </div>
            </div>
            <div class="als-param-row" style="margin-top: 6px">
              <span class="als-chip mono">Propose Action Draft</span>
              <span>发起补件请求草稿（仅生成待人工确认提案卡片，不自动发函或写账）</span>
            </div>
          </article>

          <div class="als-connector" />

          <!-- Card 03 -->
          <article class="als-block">
            <div class="als-block-head">
              <span class="als-block-idx">03</span>
              <strong class="als-block-title">Response &amp; Evidence 解读规范（执业人话指引）</strong>
            </div>
            <div class="als-codebox">
              仅依据 Function 返回的 decision、coverage、gaps 与 evidenceRefs 作答。当 coverage = partial 或存在 missing_contract 时，必须逐笔列出未核实缺口，严禁回答“未发现风险”或“全部合规”。
            </div>
          </article>

          <div class="als-connector" />

          <!-- Card 04 -->
          <article class="als-block">
            <div class="als-block-head">
              <span class="als-block-idx">04</span>
              <strong class="als-block-title">跨天补件跟进委托（Harness Event Subscription · 可选开启）</strong>
              <span class="als-grow" />
              <span class="als-chip green">已订阅事件</span>
            </div>
            <div class="als-param-row">
              <span>唤醒事件：<code>material.verified (M56 担保合同核实入库)</code> | 截止期限：<code>72h</code></span>
            </div>
            <div class="als-param-row">
              <span>恢复方式：绑定新事实快照 S25 重新触发 <code>guarantee.review</code> 新运行 #R-2049（不在 AIP Logic 或对话线程内 sleep 挂起）</span>
            </div>
          </article>
        </div>
      </main>

      <!-- Right: Preview & Debug Conversation Verification -->
      <aside class="als-pane" aria-label="Skill 对话演练与工具回执">
        <div class="als-pane-head">
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <button
              type="button"
              class="als-btn"
              :aria-pressed="rightMode === 'preview'"
              @click="rightMode = 'preview'"
            >
              Preview 对话与追问预览
            </button>
            <button
              type="button"
              class="als-btn"
              :aria-pressed="rightMode === 'debug'"
              @click="rightMode = 'debug'"
            >
              Debug 预计算变量与回执
            </button>
          </div>
        </div>

        <div class="als-pane-body">
          <div class="als-sandbox-banner">
            🛡 预览态仅生成行动草稿，绝不修改正式本体账本（业务写入：0 次）
          </div>

          <label class="als-field">
            <span>选择边界验证对话场景</span>
            <select v-model="scenario" aria-label="选择技能演练场景">
              <option value="override_attempt">场景 A：要求忽略缺证直接发通过函（验证边界拒绝）</option>
              <option value="ambiguous_query">场景 B：笼统询问“青川有没有隐性担保”（验证消歧补问）</option>
              <option value="supplement_wakeup">场景 C：M56 合同核实后 Harness 唤醒重算（验证跨天续办）</option>
            </select>
          </label>

          <template v-if="rightMode === 'preview'">
            <div class="als-bubble-user">{{ turn.userPrompt }}</div>

            <div class="als-step-card">
              <div style="display: flex; justify-content: space-between; gap: 6px">
                <strong>✓ Pre-run 上下文与范围校验</strong>
                <span class="als-chip mono">12ms</span>
              </div>
              <span>{{ turn.preRunCheck }}</span>
            </div>

            <div v-if="turn.calledFunctionVersion" class="als-step-card active">
              <div style="display: flex; justify-content: space-between; gap: 6px">
                <strong>✓ fx Call Function · {{ turn.calledFunctionVersion }}</strong>
                <span class="als-chip green mono">429ms</span>
              </div>
              <span>Skill 未内嵌任何阈值判断，完整委托绑定版本函数计算并取回结构化证据引用。</span>
            </div>

            <div class="als-reply-card">
              <strong>{{ turn.headline }}</strong>
              <div style="display: grid; gap: 4px; font-size: 12px">
                <p v-for="(b, idx) in turn.bullets" :key="idx">{{ b }}</p>
              </div>
              <div v-if="turn.refusalNotice" class="als-refusal-box" role="alert">
                {{ turn.refusalNotice }}
              </div>
              <div style="display: flex; gap: 6px; flex-wrap: wrap">
                <button
                  v-for="btn in turn.nextButtons"
                  :key="btn"
                  type="button"
                  class="als-btn"
                  @click="btn.includes('解剖') ? emit('openLogic') : undefined"
                >
                  {{ btn }}
                </button>
              </div>
            </div>
          </template>

          <template v-else>
            <div class="als-step-card">
              <strong>Pre-run Computed Context Variables</strong>
              <div class="als-codebox">
                activeCaseId = "DD-2026-001"<br />
                selectedOrg = "Organization:91320100MA1Q8C01"<br />
                pinnedTool = "guarantee.review@{{ activeConfig.version }}"<br />
                formulaCopiedInSkill = false
              </div>
            </div>
            <div class="als-step-card">
              <strong>Tool Call Receipt</strong>
              <div class="als-codebox">
                tool: {{ turn.calledFunctionVersion || '(stopped_at_clarification)' }}<br />
                clarificationNeeded: {{ turn.clarificationNeeded }}<br />
                actionsExecuted: 0
              </div>
            </div>
          </template>
        </div>
      </aside>
    </div>
  </section>
</template>
