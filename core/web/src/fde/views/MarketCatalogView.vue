<template>
  <section class="market-page">
    <header class="page-head">
      <div class="page-head-title">
        <h1>资产市场</h1>
        <span class="page-hint">外部提供商资产目录；导入前对企业一律未验证</span>
      </div>
      <div class="head-actions">
        <router-link class="ghost-button" :to="{ name: 'CognitiveModelPackLoading', query: workspaceQuery(route.query) }">模型包</router-link>
        <button class="ghost-button" type="button" :disabled="loading" @click="load">{{ loading ? '读取中…' : '刷新' }}</button>
      </div>
    </header>

    <p v-if="catalog?.provider" class="provider-line">目录源：{{ catalog.provider }}</p>

    <div v-if="loading" class="state-block">正在读取外部目录…</div>
    <div v-else-if="errorMessage" class="state-block error">
      <strong>外部目录暂时不可用</strong>
      <span>{{ errorMessage }}</span>
      <button type="button" @click="load">重试</button>
    </div>
    <div v-else-if="catalog && !catalog.configured" class="state-block">
      <strong>未配置外部目录源</strong>
      <span>在系统设置中配置提供商目录（如 仓库内的 solutions 目录）后，这里会列出可导入的资产包。</span>
    </div>
    <div v-else-if="!packages.length" class="state-block">
      <strong>目录里没有可展示的包</strong>
      <span>外部目录源为空，或所有包的清单元数据都解析失败。</span>
    </div>

    <section v-else class="package-grid" aria-label="外部资产包">
      <article v-for="pkg in packagePage.items" :key="pkg.id" class="package-card">
        <div class="card-head">
          <strong class="pkg-name">{{ pkg.name }}</strong>
          <span :class="['pkg-status', statusClass(pkg.status)]">{{ statusLabel(pkg.status) }}</span>
        </div>
        <p class="pkg-summary">{{ pkg.summary || '提供方未填写简介。' }}</p>
        <dl class="pkg-meta">
          <div v-if="pkg.version"><dt>版本</dt><dd>{{ pkg.version }}</dd></div>
          <div v-if="pkg.industry"><dt>行业</dt><dd>{{ pkg.industry }}</dd></div>
          <div v-if="pkg.domains?.length"><dt>领域</dt><dd>{{ pkg.domains.join('、') }}</dd></div>
        </dl>
        <div v-if="pkg.scenarios?.length" class="pkg-tags">
          <span v-for="s in pkg.scenarios" :key="s" class="tag">{{ s }}</span>
        </div>
        <footer class="card-foot">
          <small>{{ pkg.id }}</small>
          <button type="button" class="import-button" disabled title="导入流水线尚未接入">导入（未接入）</button>
        </footer>
      </article>
      <ListPagination v-bind="packagePage.controls" label="外部资产包分页" />
    </section>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { listMarketPackages, type MarketCatalogResponse, type MarketPackage } from '../api/market.api'
import { workspaceQuery } from '../composables/workspaceQuery'
import { ServiceStateEnum } from '../types'

const route = useRoute()
const loading = ref(false)
const errorMessage = ref('')
const catalog = ref<MarketCatalogResponse | null>(null)

const packages = computed<MarketPackage[]>(() => catalog.value?.packages ?? [])
const packagePage = useLocalList(() => packages.value, () => catalog.value?.provider)

function statusLabel(status: string): string {
  if (status === 'stable' || status === 'released') return '已发布'
  if (status === 'preview') return '预览'
  if (status === 'deprecated') return '已弃用'
  return status || '未知状态'
}

function statusClass(status: string): string {
  if (status === 'stable' || status === 'released') return 'ok'
  if (status === 'preview') return 'preview'
  if (status === 'deprecated') return 'deprecated'
  return ''
}

async function load(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  const result = await listMarketPackages()
  if (result.state === ServiceStateEnum.Ready && result.data) {
    catalog.value = result.data
    if (result.data.error) errorMessage.value = result.data.error
  } else {
    errorMessage.value = result.message || '读取外部目录失败'
  }
  loading.value = false
}

onMounted(load)
</script>

<style scoped>
.market-page { min-height: 100vh; padding: 16px var(--content-x, 24px) 52px; color: var(--ink); }
.page-head { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding-bottom: 12px; border-bottom: 1px solid var(--line); }
.page-head, .page-head-title { flex-wrap: wrap; }
.page-head-title { display: flex; align-items: baseline; gap: 6px 12px; min-width: 0; }
.head-actions { display: flex; gap: 8px; }
.head-actions a { display: inline-flex; align-items: center; text-decoration: none; }
.page-head-title h1 { margin: 0; font-size: var(--fs-page-title, 16px); font-weight: var(--fw-bold, 700); }
.page-hint { color: var(--faint); font-size: var(--fs-meta, 11px); }
.ghost-button { padding: 6px 11px; border: 1px solid var(--line); border-radius: 6px; background: var(--panel); color: var(--muted); font-size: var(--fs-meta, 11px); font-weight: 650; cursor: pointer; }
.ghost-button:hover { border-color: var(--graph); color: var(--graph); }
.ghost-button:disabled { opacity: 0.5; cursor: not-allowed; }
.provider-line { margin: 10px 0 0; color: var(--muted); font-size: var(--fs-meta, 11px); }

.state-block { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; margin-top: 24px; padding: 18px 0; color: var(--faint); font-size: var(--fs-body, 12.5px); }
.state-block strong { color: var(--muted); font-weight: 650; }
.state-block button { margin-top: 6px; padding: 5px 10px; border: 1px solid var(--line); border-radius: 5px; background: var(--panel); color: var(--graph); font-size: var(--fs-meta, 11px); cursor: pointer; }
.state-block.error strong { color: var(--danger); }

.package-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 14px; margin-top: 14px; }
.package-card { display: flex; flex-direction: column; gap: 8px; padding: 14px; border: 1px solid var(--line); border-radius: 8px; background: var(--panel); }
.card-head { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.pkg-name { color: var(--ink); font-size: var(--fs-body, 12.5px); font-weight: 650; }
.pkg-status { flex: 0 0 auto; padding: 2px 7px; border-radius: 4px; background: var(--line-soft); color: var(--muted); font-size: var(--fs-meta, 11px); font-weight: 500; }
.pkg-status.ok { background: rgba(22, 163, 74, 0.1); color: var(--diff-add); }
.pkg-status.preview { background: rgba(217, 119, 6, 0.12); color: var(--diff-pending); }
.pkg-status.deprecated { background: rgba(220, 38, 38, 0.1); color: var(--diff-delete); }
.pkg-summary { margin: 0; color: var(--muted); font-size: var(--fs-body, 12.5px); line-height: 1.55; }
.pkg-meta { display: flex; flex-wrap: wrap; gap: 4px 16px; margin: 0; }
.pkg-meta div { display: flex; gap: 5px; }
.pkg-meta dt { color: var(--faint); font-size: var(--fs-meta, 11px); }
.pkg-meta dd { margin: 0; color: var(--muted); font-size: var(--fs-meta, 11px); }
.pkg-tags { display: flex; flex-wrap: wrap; gap: 5px; }
.tag { padding: 2px 7px; border-radius: 4px; background: var(--accent-soft); color: var(--graph); font-size: var(--fs-meta, 11px); }
.card-foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: auto; padding-top: 9px; border-top: 1px solid var(--line-soft); }
.card-foot small { color: var(--faint); font-size: var(--fs-meta, 11px); }
.import-button { padding: 5px 10px; border: 1px solid var(--line); border-radius: 5px; background: transparent; color: var(--faint); font-size: var(--fs-meta, 11px); cursor: not-allowed; }
</style>
