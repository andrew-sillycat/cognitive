<template>
  <div class="design-mode">
    <CollectorConfigSection num="0" title="分类树绑定" tag="状态树骨架来源" tagStyle="auto">
      <p class="sec-hint">选择术语库中哪棵分类树作为状态树骨架。节点默认全量选入，不需手动勾选。</p>
      <div class="fld">
        <div class="fld-label">主分类树<span class="fld-hint">执行态状态树的钻取维度</span></div>
        <select class="inp" v-model="localConfig.taxonomyTree">
          <option>领域树（百千万工程 / 经济运行 / 海洋金融 …）</option>
          <option>部门树（区教育局 / 区金融工作局 / 福田街道 …）</option>
          <option>文件类型树（政策文件 / 报表 / 调研材料 …）</option>
        </select>
      </div>
      <div class="gloss-row">
        <span class="gloss-bind">← 术语库定义</span>
        <span class="gloss-link">管理分类树 ↗</span>
        <span class="gloss-ok">✓ 全量节点默认选入</span>
      </div>
    </CollectorConfigSection>

    <CollectorConfigSection num="A" title="类型路由" tag="按扩展名自动分流" tagStyle="auto">
      <p class="sec-hint">{{ localConfig.typeRoutes.length ? `文件按扩展名自动路由到不同处理路径。` : '' }}</p>
      <table class="route-tbl">
        <thead><tr><th>扩展名</th><th>处理路径</th><th>是否 LLM</th><th>说明</th></tr></thead>
        <tbody>
          <tr v-for="r in localConfig.typeRoutes" :key="r.extensions">
            <td class="ext">{{ r.extensions }}</td>
            <td>{{ r.path }}</td>
            <td><span :class="['badge', r.isLlm ? 'llm' : 'struct']">{{ r.isLlm ? '是' : '否' }}</span></td>
            <td>{{ r.note }}</td>
          </tr>
        </tbody>
      </table>
    </CollectorConfigSection>

    <CollectorConfigSection num="B" title="文件名提取规则" tag="正则抽标签" tagStyle="rule">
      <p class="sec-hint">从文件名抽元数据标签，不用读正文就能先分类。规则匹配 → 打标签 → 进状态树聚合。</p>
      <div v-for="rule in localConfig.filenameRules" :key="rule.tag" class="rule">
        <div class="rule-h">
          <span class="rule-tag">{{ rule.tag }}</span>
          <span class="rule-pat">{{ rule.pattern }}</span>
          <span v-if="rule.glossaryBind" class="gloss-bind">{{ rule.glossaryBind }}</span>
        </div>
        <div class="rule-ex">{{ rule.examples }}</div>
      </div>
      <button class="btn-sm">+ 加规则</button>
    </CollectorConfigSection>

    <CollectorConfigSection num="C" title="重要性 & 优先级" tag="可编辑规则" tagStyle="rule">
      <p class="sec-hint">重要文件优先 profile；低价值靠后或跳过。从上往下匹配，命中即止。<br><b>发文层级自动加权</b>：省 > 市 > 区 > 局/处 > 街道。</p>
      <div v-for="rule in localConfig.importanceRules" :key="rule.pattern" class="rule" style="cursor:grab">
        <div class="rule-h">
          <span :class="['imp-lvl', rule.level]">{{ impLabel(rule.level) }}</span>
          <span class="rule-pat" style="color: var(--ink)">{{ rule.pattern }}</span>
          <span class="drag-hint">⋮⋮ 拖拽排序</span>
        </div>
        <div class="rule-ex">{{ rule.note }}</div>
      </div>
      <button class="btn-sm">+ 加规则</button>
    </CollectorConfigSection>

    <CollectorConfigSection num="D" title="排除规则" tag="跳过垃圾文件" tagStyle="rule">
      <p class="sec-hint">命中排除规则的文件直接跳过，不入队、不占灯位、不计入统计。</p>
      <div v-for="rule in localConfig.excludeRules" :key="rule.pattern" class="rule">
        <div class="rule-h">
          <span class="rule-tag">{{ rule.kind }}</span>
          <span class="rule-pat">{{ rule.pattern }}</span>
        </div>
        <div v-if="rule.note" class="rule-ex">{{ rule.note }}</div>
      </div>
      <button class="btn-sm">+ 加排除规则</button>
    </CollectorConfigSection>

    <CollectorConfigSection num="E" title="LLM 画像配置" tag="非结构化文件画像" tagStyle="rule">
      <p class="sec-hint">类型路由为"LLM 抽取"的文件经此配置做语义画像。结构化文件不走 LLM。</p>
      <div class="fld">
        <div class="fld-label">提示词<span class="fld-hint">指导 LLM 怎么画像</span></div>
        <textarea class="inp" v-model="localConfig.llmPrompt" rows="3"></textarea>
      </div>
      <div class="fld">
        <div class="fld-label">处理范围</div>
        <label class="chk"><input type="checkbox" v-model="localConfig.llmScope.metadata"><span>字段元数据（文件名+属性，轻量）</span></label>
        <label class="chk"><input type="checkbox" v-model="localConfig.llmScope.content"><span>文档正文（读内容做语义理解）</span></label>
        <label class="chk"><input type="checkbox" v-model="localConfig.llmScope.chunking"><span>结构切分（按章节/页/表格拆 chunk）</span></label>
      </div>
      <div class="fld">
        <div class="fld-label">置信度阈值<span class="fld-hint">低于此值进盲区</span></div>
        <input class="inp" type="number" v-model.number="localConfig.confidenceThreshold" min="0" max="1" step="0.05" style="max-width: 120px">
      </div>
    </CollectorConfigSection>

    <CollectorConfigSection num="F" title="用途路由" tag="LLM 推导 + 硬规则" tagStyle="rule">
      <p class="sec-hint">用途标签由 LLM 画像时推导。下方定义可选用途 + 硬规则覆盖（短路 LLM）。</p>
      <div class="purpose-labels">
        <span v-for="p in localConfig.purposeLabels" :key="p.id" class="purpose-chip" :style="{ color: p.color, background: `color-mix(in srgb, ${p.color} 12%, transparent)` }">
          {{ p.label }}<span class="purpose-ds">{{ p.downstream }}</span>
        </span>
      </div>
      <div class="fld">
        <div class="fld-label">LLM 推导指令</div>
        <textarea class="inp" v-model="localConfig.purposeLlmInstruction" rows="3"></textarea>
      </div>
      <div class="fld">
        <div class="fld-label">硬规则覆盖<span class="fld-hint">短路 LLM，命中即打标</span></div>
        <div v-for="rule in localConfig.purposeHardRules" :key="rule.condition" class="rule">
          <div class="rule-h">
            <span class="rule-tag">{{ rule.purpose }}</span>
            <span class="rule-pat" style="color: var(--ink)">{{ rule.condition }}</span>
          </div>
          <div class="rule-ex">{{ rule.note }}</div>
        </div>
        <button class="btn-sm">+ 加硬规则</button>
      </div>
    </CollectorConfigSection>

    <CollectorConfigSection num="G" title="增量策略" tag="目录是活的" tagStyle="auto">
      <p class="sec-hint">目录持续有新增/修改/删除，采集器按策略处理增量。</p>
      <div class="fld">
        <div class="fld-label">新文件</div>
        <select class="inp" v-model="localConfig.incrementStrategy.newFile">
          <option>自动入队，按规则分类+排优先级，夜间窗口跑</option>
          <option>仅标记，手动确认后入队</option>
        </select>
      </div>
      <div class="fld">
        <div class="fld-label">修改文件（mtime 变化）</div>
        <select class="inp" v-model="localConfig.incrementStrategy.modifiedFile">
          <option>重新 profile（覆盖旧 Dataset）</option>
          <option>忽略变化，保留旧 profile</option>
          <option>标记待确认，人工决定</option>
        </select>
      </div>
      <div class="fld">
        <div class="fld-label">删除文件（源端消失）</div>
        <select class="inp" v-model="localConfig.incrementStrategy.deletedFile">
          <option>Dataset 标记"源已删除"，保留历史 profile</option>
          <option>同步删除 Dataset 记录</option>
          <option>忽略，不处理</option>
        </select>
      </div>
    </CollectorConfigSection>

    <CollectorConfigSection num="H" title="夜间调度窗口" tag="不占白天算力" tagStyle="sched">
      <div class="sched-box">
        <div class="sched-time">{{ localConfig.schedule.startHour }}:00 <span>→</span> {{ String(localConfig.schedule.endHour).padStart(2, '0') }}:00</div>
        <div class="sched-desc">夜间批处理窗口。文件 + LLM 抽取耗算力，只在夜间跑；白天只读不跑。按重要性排队。</div>
      </div>
      <div class="fld">
        <div class="fld-label">每夜算力配额<span class="fld-hint">超出则次日续跑</span></div>
        <input class="inp" type="number" v-model.number="localConfig.schedule.quotaPerNight" style="max-width: 120px">
      </div>
      <div class="fld">
        <div class="fld-label">失败重试<span class="fld-hint">🔴失败文件次夜重试次数</span></div>
        <input class="inp" type="number" v-model.number="localConfig.schedule.retryCount" style="max-width: 120px">
      </div>
    </CollectorConfigSection>

    <div class="design-foot">
      <span class="df-note">规则配好后保存任务。首次保存 → 自动进执行态，等夜间窗口跑（或立即触发）。</span>
      <button class="btn-sm">预览效果</button>
      <button class="btn-sm" @click="$emit('save')">保存任务</button>
      <button class="btn-primary" @click="$emit('save-and-run')">保存并进入执行态 →</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import type { CollectorConfigContract, FileImportance } from '../../types'
import { FileImportanceEnum } from '../../types'
import CollectorConfigSection from './CollectorConfigSection.vue'

const props = defineProps<{ config: CollectorConfigContract }>()
defineEmits<{ save: []; 'save-and-run': [] }>()

const localConfig = reactive({ ...props.config, llmScope: { ...props.config.llmScope }, incrementStrategy: { ...props.config.incrementStrategy }, schedule: { ...props.config.schedule } })

function impLabel(level: FileImportance) {
  return { [FileImportanceEnum.High]: '高', [FileImportanceEnum.Medium]: '中', [FileImportanceEnum.Low]: '低' }[level]
}
</script>

<style lang="scss" scoped>
.sec-hint {
  margin-bottom: var(--spacing-12);
  font-size: var(--font-size-10);
  color: var(--faint);
  line-height: 1.6;
}

.fld {
  margin-bottom: var(--spacing-14);

  &:last-child {
    margin-bottom: 0;
  }
}

.fld-label {
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  color: var(--ink);
  margin-bottom: var(--spacing-6);
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
}

.fld-hint {
  font-size: var(--font-size-10);
  color: var(--faint);
  font-weight: var(--font-weight-regular);
}

.inp,
select,
textarea {
  width: 100%;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  color: var(--ink);
  font-size: var(--font-size-12);
  padding: 9px 11px;
  font-family: inherit;

  &:focus {
    outline: none;
    border-color: var(--graph);
  }
}

.route-tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-12);

  th {
    text-align: left;
    padding: var(--spacing-8) var(--spacing-10);
    color: var(--faint);
    font-weight: var(--font-weight-bold);
    font-size: var(--font-size-10);
    text-transform: uppercase;
    letter-spacing: 0.04em;
    border-bottom: 1px solid var(--line);
  }

  td {
    padding: 9px var(--spacing-10);
    border-bottom: 1px solid rgba(216, 225, 220, 0.4);
    color: var(--ink);
  }
}

.ext {
  font-family: 'SF Mono', Menlo, monospace;
  font-weight: var(--font-weight-bold);
  color: var(--graph);
}

.badge {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 2px 7px;
  border-radius: 5px;

  &.struct {
    color: var(--good);
    background: rgba(181, 122, 78, 0.1);
  }

  &.llm {
    color: var(--gap);
    background: rgba(166, 106, 46, 0.1);
  }
}

.rule {
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 9px;
  padding: 11px 13px;
  margin-bottom: var(--spacing-10);
}

.rule-h {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-6);
}

.rule-tag {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: var(--graph);
  background: rgba(181, 122, 78, 0.12);
  padding: 2px 8px;
  border-radius: 5px;
}

.rule-pat {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-10);
  color: var(--gap);
  flex: 1;
}

.rule-ex {
  font-size: var(--font-size-10);
  color: var(--muted);
  line-height: 1.6;
}

.imp-lvl {
  font-weight: var(--font-weight-bold);
  font-size: var(--font-size-10);
  padding: 2px 8px;
  border-radius: 5px;

  &.h {
    color: var(--danger);
    background: rgba(199, 107, 91, 0.1);
  }

  &.m {
    color: var(--gap);
    background: rgba(166, 106, 46, 0.1);
  }

  &.l {
    color: var(--faint);
    background: rgba(127, 140, 141, 0.1);
  }
}

.drag-hint {
  margin-left: auto;
  font-size: var(--font-size-10);
  color: var(--faint);
}

.gloss-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  margin-top: var(--spacing-10);
}

.gloss-bind {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  color: #a78bfa;
  background: rgba(167, 139, 250, 0.1);
  border: 1px solid rgba(167, 139, 250, 0.25);
  padding: 2px 7px;
  border-radius: 5px;
}

.gloss-link {
  font-size: var(--font-size-10);
  color: #a78bfa;
  font-weight: var(--font-weight-bold);
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.gloss-ok {
  margin-left: auto;
  font-size: var(--font-size-10);
  color: var(--good);
  font-weight: var(--font-weight-bold);
}

.chk {
  display: flex;
  align-items: center;
  gap: var(--spacing-8);
  font-size: var(--font-size-12);
  cursor: pointer;
  margin-bottom: var(--spacing-6);
}

.purpose-labels {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-8);
  margin-bottom: var(--spacing-14);
}

.purpose-chip {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 4px 10px;
  border-radius: 6px;
}

.purpose-ds {
  font-weight: var(--font-weight-regular);
  margin-left: 4px;
  opacity: 0.7;
}

.sched-box {
  display: flex;
  align-items: center;
  gap: var(--spacing-14);
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: var(--spacing-14) var(--spacing-16);
  margin-bottom: var(--spacing-12);
}

.sched-time {
  font-family: 'SF Mono', Menlo, monospace;
  font-size: 20px;
  font-weight: var(--font-weight-bold);
  color: #a78bfa;

  span {
    color: var(--faint);
    font-size: var(--font-size-12);
  }
}

.sched-desc {
  flex: 1;
  font-size: var(--font-size-10);
  color: var(--muted);
  line-height: 1.5;
}

.design-foot {
  display: flex;
  align-items: center;
  gap: var(--spacing-12);
  padding: var(--spacing-16) 0 var(--spacing-4);
}

.df-note {
  margin-right: auto;
  font-size: var(--font-size-10);
  color: var(--faint);
  line-height: 1.5;
  max-width: 520px;
}

.btn-sm {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  background: none;
  border: 1px dashed var(--line);
  border-radius: 7px;
  color: var(--graph);
  padding: 6px 12px;
  cursor: pointer;

  &:hover {
    border-color: var(--graph);
  }
}

.btn-primary {
  background: linear-gradient(135deg, #2563EB, #2563EB);
  border: 1px solid #2563EB;
  color: #F9FAFB;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  padding: var(--spacing-8) var(--spacing-16);
  border-radius: var(--radius-md);
  cursor: pointer;

  &:hover {
    opacity: 0.9;
  }
}
</style>
