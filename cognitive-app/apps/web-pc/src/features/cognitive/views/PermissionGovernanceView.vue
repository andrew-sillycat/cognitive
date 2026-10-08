<template>
  <section class="permission-page">
    <header class="page-head">
      <div>

        <h1>权限治理</h1>
        <p>按主体、对象、属性、事实行与行动声明授权边界，查询和执行统一受授权快照约束。</p>
      </div>
      <n-button type="primary" disabled title="权限策略 Repository 尚未接入">新建授权修订</n-button>
    </header>

    <div class="scope-bar">
      <span><b>治理范围</b> 当前企业本体</span>
      <span><b>授权快照</b> 尚未生成</span>
      <span><b>策略修订</b> 尚未接入</span>
    </div>

    <div class="capability-truth" aria-label="授权能力现状">
      <div class="cap ready">
        <span class="cap-tag">已就绪</span>
        <b>认证层 · Keycloak OIDC</b>
        <p>JWKS 验签(issuer/audience/expiry)+ 租户隔离(TenantID)。已验签主体投影为 UserID/OrgID/TenantID。</p>
      </div>
      <div class="cap ready">
        <span class="cap-tag">已就绪 · 仅到数据源级</span>
        <b>数据源级权限</b>
        <p>GET /datasources/{id}/permissions 可用。权限裁剪目前仅到数据源粒度,未下沉到对象/属性/事实行。</p>
      </div>
      <div class="cap gap">
        <span class="cap-tag">未落地</span>
        <b>本体级 RBAC · Authorization Snapshot · Policy Revision</b>
        <p>本体级角色门禁、不可变授权快照与策略修订均无后端实现。本页不呈现任何合成的角色矩阵、生效策略或拒绝计数。</p>
      </div>
    </div>

    <div class="workspace">
      <section class="matrix-surface" aria-label="本体授权矩阵">
        <header><h2>本体授权矩阵</h2><span>对象 · 属性 · 事实行 · 行动</span></header>
        <BackendGapState :state="BackendStateEnum.Gap" message="本体级 RBAC / Authorization Snapshot / Policy Revision 未落地 —— 无合成矩阵数据" />
      </section>
      <aside class="gate-rail">
        <span class="rail-kicker">Authorization gate</span>
        <h2>发布门禁</h2>
        <ol>
          <li><b>主体范围</b><span>用户、组织、角色与任务目的</span></li>
          <li><b>对象范围</b><span>类型、领域与生命周期</span></li>
          <li><b>属性与行</b><span>字段隐藏、脱敏与事实过滤</span></li>
          <li><b>行动授权</b><span>生产副作用独立审批</span></li>
        </ol>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { NButton } from 'naive-ui'
import BackendGapState from '../components/BackendGapState.vue'
import { BackendStateEnum } from '../types'
</script>

<style lang="scss" scoped>
.permission-page {
  min-height: 100vh;
  padding: 24px clamp(18px, 3vw, 34px) 48px;
  color: var(--ink);
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;

  h1 {
    margin: 3px 0 6px;
    font-family: system-ui, sans-serif;
    font-size: 28px;
    line-height: 1.2;
  }

  p {
    max-width: 780px;
    margin: 0;
    color: var(--muted);
    font-size: 12px;
    line-height: 1.7;
  }
}

.eyebrow,
.rail-kicker {
  color: var(--graph);
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 0;
  text-transform: uppercase;
}

.scope-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 24px;
  padding: 10px 0;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
  color: var(--muted);
  font-size: 11px;

  b { margin-right: 6px; color: var(--ink); }
}

.capability-truth {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin: 16px 0;

  .cap {
    padding: 13px 15px;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: rgba(255, 255, 255, 0.6);

    &.gap { border-style: dashed; background: rgba(255, 255, 255, 0.32); }
    b { display: block; margin: 8px 0 5px; font-size: 12px; }
    p { margin: 0; color: var(--muted); font-size: 10px; line-height: 1.6; }
  }

  .cap-tag {
    display: inline-block;
    padding: 2px 7px;
    border-radius: 4px;
    background: #e6eee8;
    color: #526f5d;
    font-size: 9px;
    font-weight: 900;
    text-transform: uppercase;
  }

  .cap.gap .cap-tag { background: #f0e5da; color: var(--graph); }
}

.workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 260px;
  min-height: 440px;
  border-bottom: 1px solid var(--line);
}

@media (max-width: 760px) {
  .capability-truth { grid-template-columns: 1fr; }
}

.matrix-surface {
  min-width: 0;
  border-right: 1px solid var(--line);

  > header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    padding: 18px 0 12px;
    border-bottom: 1px solid var(--line-soft);
  }

  h2 { margin: 0; font-size: 14px; }
  header span { color: var(--faint); font-size: 10px; }
}

.gate-rail {
  padding: 22px 20px;
  background: rgba(255, 255, 255, 0.42);

  h2 { margin: 5px 0 18px; font-size: 15px; }
  ol { display: grid; gap: 0; margin: 0; padding: 0; list-style: none; counter-reset: gate; }

  li {
    position: relative;
    padding: 10px 0 10px 32px;
    border-bottom: 1px solid var(--line-soft);
    counter-increment: gate;

    &::before {
      position: absolute;
      top: 9px;
      left: 0;
      width: 22px;
      height: 22px;
      display: grid;
      place-items: center;
      border: 1px solid var(--line);
      border-radius: 50%;
      color: var(--graph);
      font-size: 9px;
      font-weight: 900;
      content: counter(gate, decimal-leading-zero);
    }
  }

  li b { display: block; font-size: 11px; }
  li span { display: block; margin-top: 3px; color: var(--muted); font-size: 10px; line-height: 1.5; }
}

@media (max-width: 760px) {
  .permission-page { padding: 18px 14px 36px; }
  .page-head { flex-direction: column; }
  .workspace { grid-template-columns: 1fr; }
  .matrix-surface { min-height: 340px; border-right: 0; border-bottom: 1px solid var(--line); }
}
</style>
