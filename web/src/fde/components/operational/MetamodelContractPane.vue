<template>
  <div v-if="overview" class="mm-pane">
    <!-- 1. 作业空间与商业图谱物理隔离拓扑 -->
    <section class="mm-isolation-banner">
      <div class="iso-zone operational-zone">
        <div class="zone-kicker">OPERATIONAL NAMESPACE · 平台独立作业空间</div>
        <div class="zone-title">四大保留一等作业对象（物理禁入客户商业图谱）</div>
        <div class="reserved-pills">
          <span v-for="tName in overview.reserved_operational_types" :key="tName" class="reserved-pill">
            <b>{{ tName }}</b>
            <small>op_{{ toSnake(tName) }}</small>
          </span>
        </div>
      </div>

      <div class="iso-bridge">
        <span class="bridge-tag">单向只读引用 ⟶</span>
        <span class="bridge-gate" :class="{ locked: overview.requires_proposal_write_gate }">
          {{ overview.requires_proposal_write_gate ? '🔒 唯一写门禁：ChangeProposalGrant' : '开放网关直写' }}
        </span>
        <span class="bridge-forbid">✕ 物理阻断投影 onto_graph</span>
      </div>

      <div class="iso-zone domain-zone">
        <div class="zone-kicker">CUSTOMER BUSINESS GRAPH · 客户商业领域事实空间</div>
        <div class="zone-title">
          {{ overview.entity_types.length }} 个领域对象 · {{ overview.relations.length }} 类商业关系
        </div>
        <div class="domain-pills">
          <span v-for="et in overview.entity_types" :key="et.name" class="domain-pill">
            <strong>{{ et.alias }}</strong>
            <code>{{ et.name }}</code>
            <em v-if="et.conflict_strategy">{{ et.conflict_strategy }}</em>
          </span>
        </div>
      </div>
    </section>

    <!-- 2. 复合值结构体 StructTypes（内建 5 大 + 自定义） -->
    <div class="mm-grid-two">
      <section class="mm-card">
        <header class="mm-card-head">
          <div>
            <span class="mm-tag">PHASE 1 · STRUCT TYPES</span>
            <h3>强类型复合值结构体（零图节点膨胀）</h3>
          </div>
          <span class="mm-count">{{ overview.struct_types.length }}</span>
        </header>
        <div class="struct-list">
          <article v-for="st in overview.struct_types" :key="st.name" class="struct-item">
            <div class="struct-top">
              <strong>{{ st.name }}</strong>
              <span class="struct-alias">{{ st.alias }}</span>
              <span :class="['struct-badge', st.builtin ? 'builtin' : 'custom']">
                {{ st.builtin ? '平台内建锁定' : '领域声明' }}
              </span>
            </div>
            <div class="struct-fields">
              <code v-for="f in st.field_names" :key="f">{{ f }}</code>
            </div>
          </article>
        </div>
      </section>

      <!-- 3. 领域关系与 Human-Only 裁量权边界 -->
      <section class="mm-card">
        <header class="mm-card-head">
          <div>
            <span class="mm-tag">POLYMORPHIC LINKS & ADJUDICATION</span>
            <h3>多态商业关系与真人裁量权隔离</h3>
          </div>
          <span class="mm-count">{{ overview.relations.length }}</span>
        </header>
        <div v-if="overview.relations.length" class="rel-list">
          <article v-for="rel in overview.relations" :key="rel.type" class="rel-item">
            <div class="rel-top">
              <strong>{{ rel.alias }}</strong>
              <code>{{ rel.type }}</code>
              <span v-if="rel.human_only" class="badge-human-only">真人专属确权 human_only</span>
              <span v-if="rel.link_kind === 'derived_clue'" class="badge-clue">规则派生线索 derived_clue</span>
            </div>
            <div class="rel-endpoints">
              <span>{{ formatEndpoints(rel.source_entity, rel.source_types) }}</span>
              <i>⟶</i>
              <span>{{ formatEndpoints(rel.target_entity, rel.target_types) }}</span>
              <small v-if="rel.identity_props?.length">
                多边区分键: {{ rel.identity_props.join(', ') }}
              </small>
            </div>
          </article>
        </div>
        <div v-else class="mm-empty">当前模型未声明关系定义</div>
      </section>
    </div>

    <!-- 4. 标准收件材料目录 MaterialCatalog 与 SlotProfiles -->
    <div class="mm-grid-two">
      <section class="mm-card">
        <header class="mm-card-head">
          <div>
            <span class="mm-tag">MATERIAL CATALOG</span>
            <h3>标准收件材料与新鲜度时效上限</h3>
          </div>
          <span class="mm-count">{{ overview.material_catalog?.length || 0 }}</span>
        </header>
        <div v-if="overview.material_catalog?.length" class="mat-table-wrap">
          <table class="mat-table">
            <thead>
              <tr>
                <th>编码</th>
                <th>标准材料名称</th>
                <th>权威分级</th>
                <th>时效封顶</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="m in overview.material_catalog" :key="m.code">
                <td><code>{{ m.code }}</code></td>
                <td>{{ m.name }}</td>
                <td>{{ m.authority_level || 'standard' }}</td>
                <td>{{ m.max_age_days ? `${m.max_age_days} 天` : '长期有效' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="mm-empty">
          当前激活包（{{ overview.domain }}）未声明 MaterialCatalog，收件登记处于开放材料编码模式。
        </div>
      </section>

      <section class="mm-card">
        <header class="mm-card-head">
          <div>
            <span class="mm-tag">OPERATIONAL GOVERNANCE SPEC</span>
            <h3>生效作业治理契约（Fail-Closed）</h3>
          </div>
          <span class="mm-count">{{ overview.operational_spec_active ? 'ACTIVE' : 'DEFAULT' }}</span>
        </header>
        <dl class="policy-dl">
          <div>
            <dt>案卷物理隔离域</dt>
            <dd><code>{{ overview.operational_spec.case_policy?.isolation_scope || 'tenant' }}</code></dd>
          </div>
          <div>
            <dt>异人职责分离（SoD）</dt>
            <dd>{{ overview.operational_spec.case_policy?.require_sod_reviewer ? '强制开启（主管指派 + 独立复核）' : '可选' }}</dd>
          </div>
          <div>
            <dt>高风险/阻断单三层缓释</dt>
            <dd>{{ overview.operational_spec.issue_policy?.require_three_layer_mitigation_on_high_risk ? '强制防范/控制/化解 1:1 齐备' : '可选' }}</dd>
          </div>
          <div>
            <dt>特批豁免角色白名单</dt>
            <dd>{{ overview.operational_spec.issue_policy?.waiver_approver_roles?.join(', ') || '任意已认证真人角色' }}</dd>
          </div>
          <div>
            <dt>制度复核豁免率警戒线</dt>
            <dd><code>{{ overview.operational_spec.issue_policy?.high_waiver_rate_threshold || '0.20' }}</code></dd>
          </div>
          <div>
            <dt>跨案原件复用授权</dt>
            <dd>{{ overview.operational_spec.artifact_policy?.allow_cross_case_reuse_auth ? '允许同租户同支行显式授权复用' : '严禁跨案复用' }}</dd>
          </div>
        </dl>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { OperationalOverviewResponse } from '../../api/operational.api'

defineProps<{
  overview: OperationalOverviewResponse | null
}>()

function toSnake(name: string): string {
  return name
    .replace(/([A-Z]+)([A-Z][a-z])/g, '$1_$2')
    .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
    .toLowerCase()
}

function formatEndpoints(single?: string, multi?: string[]): string {
  if (multi?.length) return multi.join(' | ')
  return single || '*'
}
</script>

<style scoped lang="scss">
.mm-pane {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.mm-isolation-banner {
  display: grid;
  grid-template-columns: 1fr auto 1.15fr;
  gap: 14px;
  align-items: stretch;
  padding: 16px;
  border: 1px solid #d9d2c7;
  background: linear-gradient(135deg, #f7f4ee 0%, #f1ede4 100%);
  border-radius: 6px;
}

.iso-zone {
  padding: 14px;
  border-radius: 5px;
  background: #ffffff;
  border: 1px solid #e2dbd0;
}

.operational-zone {
  border-left: 3px solid #1b365d;
}

.domain-zone {
  border-left: 3px solid #0f5132;
}

.zone-kicker {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.1em;
  color: #7c7469;
}

.zone-title {
  margin: 4px 0 10px;
  font-size: 13px;
  font-weight: 700;
  color: #181816;
}

.reserved-pills,
.domain-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.reserved-pill {
  display: inline-flex;
  flex-direction: column;
  padding: 5px 9px;
  border: 1px solid #cbd5e1;
  background: #f8fafc;
  border-radius: 4px;
  font-family: ui-monospace, 'SFMono-Regular', Menlo, monospace;

  b {
    font-size: 12px;
    color: #1b365d;
  }
  small {
    font-size: 10px;
    color: #64748b;
  }
}

.domain-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border: 1px solid #d1fae5;
  background: #f0fdf4;
  border-radius: 4px;
  font-size: 12px;

  strong {
    color: #064e3b;
  }
  code {
    font-size: 11px;
    color: #047857;
  }
  em {
    font-style: normal;
    font-size: 10px;
    padding: 1px 5px;
    background: #dcfce7;
    color: #166534;
    border-radius: 3px;
  }
}

.iso-bridge {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  gap: 6px;
  padding: 0 8px;
  font-size: 11px;
  white-space: nowrap;
}

.bridge-tag {
  color: #475569;
  font-weight: 600;
}

.bridge-gate {
  padding: 4px 9px;
  border-radius: 4px;
  background: #e2e8f0;
  color: #334155;
  font-weight: 700;

  &.locked {
    background: #1b365d;
    color: #f8fafc;
  }
}

.bridge-forbid {
  color: #9b1c1c;
  font-weight: 700;
  font-size: 10.5px;
}

.mm-grid-two {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.mm-card {
  border: 1px solid #ded8cf;
  background: #ffffff;
  border-radius: 6px;
  padding: 15px 16px;
}

.mm-card-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding-bottom: 10px;
  margin-bottom: 12px;
  border-bottom: 1px solid #ece7df;

  h3 {
    margin: 2px 0 0;
    font-size: 14px;
    font-weight: 700;
    color: #181816;
  }
}

.mm-tag {
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.09em;
  color: #847b70;
}

.mm-count {
  font-family: ui-monospace, 'SFMono-Regular', monospace;
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 3px;
  background: #f3efe9;
  color: #4a453e;
}

.struct-list,
.rel-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
  max-height: 300px;
  overflow-y: auto;
}

.struct-item,
.rel-item {
  padding: 9px 11px;
  border: 1px solid #ebe6de;
  border-radius: 4px;
  background: #fcfbf9;
}

.struct-top,
.rel-top {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  font-size: 12.5px;
}

.struct-alias {
  color: #6b645b;
  font-size: 12px;
}

.struct-badge {
  margin-left: auto;
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 3px;

  &.builtin {
    background: #e0e7ff;
    color: #1e3a8a;
  }
  &.custom {
    background: #fef3c7;
    color: #92400e;
  }
}

.struct-fields {
  margin-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 5px;

  code {
    font-size: 11px;
    padding: 1px 6px;
    background: #f1ede6;
    border-radius: 3px;
    color: #3a3630;
  }
}

.badge-human-only {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 3px;
  background: #fee2e2;
  color: #991b1b;
}

.badge-clue {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 3px;
  background: #fef3c7;
  color: #92400e;
}

.rel-endpoints {
  margin-top: 5px;
  font-size: 11.5px;
  color: #57524a;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;

  small {
    margin-left: auto;
    color: #7c7469;
    font-family: ui-monospace, 'SFMono-Regular', monospace;
  }
}

.mat-table-wrap {
  max-height: 280px;
  overflow-y: auto;
}

.mat-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;

  th,
  td {
    text-align: left;
    padding: 7px 8px;
    border-bottom: 1px solid #efeae2;
  }
  th {
    font-size: 11px;
    color: #7c7469;
    font-weight: 700;
  }
}

.policy-dl {
  margin: 0;
  display: grid;
  grid-template-columns: 1fr;
  gap: 8px;

  div {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    padding-bottom: 7px;
    border-bottom: 1px dashed #ebe6de;
    font-size: 12.5px;
  }
  dt {
    color: #6b645b;
  }
  dd {
    margin: 0;
    font-weight: 600;
    color: #181816;
    text-align: right;
  }
}

.mm-empty {
  padding: 20px;
  text-align: center;
  font-size: 12.5px;
  color: #847b70;
  background: #faf8f5;
  border-radius: 4px;
}

@media (max-width: 1080px) {
  .mm-isolation-banner,
  .mm-grid-two {
    grid-template-columns: 1fr;
  }
}

:global([data-theme='dark']) .mm-pane,
:global(.dark) .mm-pane {
  .mm-isolation-banner {
    background: linear-gradient(135deg, #1b1e24 0%, #171a1f 100%);
    border-color: #2f343d;
  }
  .iso-zone,
  .mm-card {
    background: #1e2228;
    border-color: #323842;
    color: #e7e4de;
  }
  .zone-title,
  .mm-card-head h3,
  .policy-dl dd {
    color: #f3f1ec;
  }
  .zone-kicker,
  .mm-tag,
  .policy-dl dt,
  .struct-alias,
  .rel-endpoints {
    color: #a8a299;
  }
  .mm-card-head,
  .mat-table th,
  .mat-table td,
  .policy-dl div {
    border-color: #2f343d;
  }
  .struct-item,
  .rel-item,
  .mm-empty {
    background: #171a1f;
    border-color: #2c313a;
    color: #dad6ce;
  }
  .struct-fields code,
  .mm-count {
    background: #282d36;
    color: #e2e8f0;
  }
  .reserved-pill {
    background: #161b22;
    border-color: #334155;
    b {
      color: #93c5fd;
    }
    small {
      color: #94a3b8;
    }
  }
  .domain-pill {
    background: #0d281e;
    border-color: #14532d;
    strong {
      color: #a7f3d0;
    }
    code {
      color: #6ee7b7;
    }
  }
}
</style>
