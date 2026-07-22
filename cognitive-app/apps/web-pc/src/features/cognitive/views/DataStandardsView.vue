<template>
  <section class="standards-page">
    <header class="page-head">
      <div>
        <div class="eyebrow">企业本体 · Data contract</div>
        <h1>数据标准</h1>
        <p>统一业务字段可复用的数据类型、值域、格式、单位与安全分级，并通过术语引用保持命名一致。</p>
      </div>
      <n-button type="primary" disabled title="数据标准 Repository 尚未接入">新建数据标准</n-button>
    </header>

    <div class="toolbar" aria-label="数据标准筛选">
      <n-input class="search" disabled placeholder="搜索标准编码、名称或关联术语" />
      <n-select class="filter" disabled placeholder="全部状态" :options="[]" />
      <n-select class="filter" disabled placeholder="全部值域" :options="[]" />
    </div>

    <div class="workspace">
      <section class="result-surface" aria-label="数据标准列表">
        <BackendGapState :state="BackendStateEnum.Gap" message="数据标准 Repository 尚未实现" />
      </section>
      <aside class="contract-rail">
        <span class="rail-kicker">DataStandardDef</span>
        <h2>标准契约</h2>
        <dl>
          <div><dt>命名</dt><dd>引用业务术语</dd></div>
          <div><dt>类型</dt><dd>数据类型与精度</dd></div>
          <div><dt>约束</dt><dd>值域、格式、可空</dd></div>
          <div><dt>语义</dt><dd>单位与业务规则</dd></div>
          <div><dt>治理</dt><dd>安全级别与权威来源</dd></div>
        </dl>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { NButton, NInput, NSelect } from 'naive-ui'
import BackendGapState from '../components/BackendGapState.vue'
import { BackendStateEnum } from '../types'
</script>

<style lang="scss" scoped>
.standards-page {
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
    font-family: Georgia, "Songti SC", serif;
    font-size: 28px;
    line-height: 1.2;
  }

  p {
    max-width: 760px;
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

.toolbar {
  display: flex;
  gap: 8px;
  padding: 10px 0;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}

.search { width: min(360px, 100%); }
.filter { width: 150px; }

.workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 240px;
  min-height: 440px;
  border-bottom: 1px solid var(--line);
}

.result-surface {
  min-width: 0;
  display: grid;
  place-items: center;
  border-right: 1px solid var(--line);
}

.contract-rail {
  padding: 22px 20px;
  background: rgba(255, 255, 255, 0.42);

  h2 {
    margin: 5px 0 18px;
    font-size: 15px;
  }

  dl { margin: 0; }

  dl div {
    display: grid;
    grid-template-columns: 48px 1fr;
    gap: 10px;
    padding: 9px 0;
    border-bottom: 1px solid var(--line-soft);
    font-size: 11px;
  }

  dt { color: var(--faint); }
  dd { margin: 0; color: var(--ink); font-weight: 700; }
}

@media (max-width: 760px) {
  .standards-page { padding: 18px 14px 36px; }
  .page-head { flex-direction: column; }
  .toolbar { flex-wrap: wrap; }
  .search, .filter { width: 100%; }
  .workspace { grid-template-columns: 1fr; }
  .result-surface { min-height: 320px; border-right: 0; border-bottom: 1px solid var(--line); }
}
</style>
