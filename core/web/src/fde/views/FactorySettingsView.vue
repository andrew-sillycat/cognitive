<template>
  <section class="settings-page">
    <header class="page-hero"><div><h1>设置</h1><p>模型、权限、工具连接和外部 Harness 接入属于后台配置，不打扰日常项目工作。</p></div></header>
    <section class="settings-grid" aria-label="系统设置">
      <article v-for="item in settings" :key="item.key" class="setting-card">
        <div class="setting-icon">{{ item.icon }}</div><div class="setting-copy"><h2>{{ item.title }}</h2><p>{{ item.description }}</p><span :class="['setting-state', item.stateTone]">{{ item.state }}</span></div><button type="button" @click="open(item.route)">管理 <span>→</span></button>
      </article>
    </section>
    <section class="health-panel"><div><h2>当前运行环境</h2><p>版本、模型包和外部连接的健康状态。</p></div><div class="health-list"><div><i class="good" />本地认知工程服务<span>正常</span></div><div><i class="good" />模型包与运行版本<span>已绑定</span></div><div><i class="waiting" />外部连接同步<span>按项目配置</span></div></div></section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { getFactoryRepositoryStatus, type FactoryRepositoryStatus } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'
import { workspaceQuery } from '../composables/workspaceQuery'
const router = useRouter()
const route = useRoute()
const repositoryStatus = ref<FactoryRepositoryStatus | null>(null)
const settings = computed<Array<{ key: string; icon: string; title: string; description: string; state: string; stateTone: string; route: RouteLocationRaw }>>(() => [
  { key: 'groups', icon: '组', title: '分组管理', description: '统一组织 Terminology、Value Types、Object Types 等定义。', state: 'Groups', stateTone: 'good', route: { name: 'CognitiveGroups', query: route.query } },
  { key: 'permission', icon: '盾', title: '用户与权限', description: '角色、项目范围、资产编辑权限和高风险行动审批。', state: '正常', stateTone: 'good', route: { name: 'CognitivePermissionGovernance' } },
  { key: 'resource', icon: '链', title: '工具与数据连接', description: '管理 API、MCP、文件库和数据源的绑定与访问范围。', state: '18 个已登记', stateTone: 'good', route: { name: 'CognitiveResourceCatalog' } },
  { key: 'ai', icon: '模', title: '模型与 AI 基础', description: '查看模型注册、能力绑定和推理调用。', state: '模型服务', stateTone: 'draft', route: { name: 'CognitiveAiFoundation', query: workspaceQuery(route.query) } },
  { key: 'model', icon: '包', title: '模型包', description: '查看模型包版本和发布环境。', state: '已绑定', stateTone: 'good', route: { name: 'CognitiveModelPackLoading', query: workspaceQuery(route.query) } },
  { key: 'repository', icon: '仓', title: '代码仓库与发布', description: repositoryStatus.value?.configured ? `已绑定 ${repositoryStatus.value.owner}/${repositoryStatus.value.repository} · ${repositoryStatus.value.branch}` : '未配置 Gitea；发布仍保留本地不可变 manifest。', state: repositoryStatus.value?.configured ? '已连接' : '未配置', stateTone: repositoryStatus.value?.configured ? 'good' : 'waiting', route: { name: 'CognitiveEnterpriseOntologyLibrary' } },
  { key: 'governance', icon: '检', title: '质量与发布规则', description: '定义草稿、审核、验证、发布和回滚的门禁。', state: '维护中', stateTone: 'waiting', route: { name: 'CognitiveRuleCenter' } }
])
onMounted(async () => {
  const result = await getFactoryRepositoryStatus()
  if (result.state === ServiceStateEnum.Ready && result.data) repositoryStatus.value = result.data
})
function open(route: RouteLocationRaw): void { void router.push(route) }
</script>

<style lang="scss" scoped>
.settings-page { min-height:100vh; padding:34px clamp(22px,4vw,58px) 58px; color:#111827; }.page-hero { padding:29px 31px; border:1px solid #E5E7EB; border-radius:12px; background:linear-gradient(115deg,#FFFFFF,#F9FAFB); }.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.14em; }.page-hero h1 { margin:9px 0 8px; font:700 clamp(29px,3vw,40px)/1.1 system-ui,sans-serif; }.page-hero p { margin:0; color:#6B7280; font-size:13px; }.settings-grid { display:grid; grid-template-columns:repeat(2,1fr); gap:13px; margin:22px 0; }.setting-card { display:flex; align-items:flex-start; gap:13px; padding:18px; border:1px solid #E5E7EB; border-radius:10px; background:#FFFFFF; }.setting-icon { display:grid; place-items:center; width:36px; height:36px; flex:0 0 36px; border-radius:9px; background:#EFF6FF; color:#2563EB; font-size:13px; font-weight:700; }.setting-copy { flex:1; min-width:0; }.setting-copy h2 { margin:1px 0 6px; font-size:14px; }.setting-copy p { min-height:34px; margin:0 0 9px; color:#6B7280; font-size:11px; line-height:1.55; }.setting-state { font-size:10px; font-weight:700; }.setting-state.good { color:#16A34A; }.setting-state.waiting { color:#D97706; }.setting-card button { border:0; background:transparent; color:#2563EB; font-size:11px; font-weight:700; cursor:pointer; }.health-panel { display:flex; justify-content:space-between; gap:28px; padding:20px; border:1px solid #d8e5dc; border-radius:10px; background:#f4f9f5; }.health-panel h2 { margin:7px 0 5px; font:700 20px system-ui,sans-serif; }.health-panel p { margin:0; color:#6B7280; font-size:11px; }.health-list { min-width:340px; }.health-list div { display:flex; align-items:center; gap:8px; padding:8px 0; border-bottom:1px solid #dce9e0; color:#6B7280; font-size:11px; }.health-list div:last-child { border-bottom:0; }.health-list i { width:7px; height:7px; border-radius:50%; background:#16A34A; }.health-list i.waiting { background:#D97706; }.health-list span { margin-left:auto; color:#16A34A; font-weight:700; }.health-list div:last-child span { color:#D97706; }
@media (max-width:700px) { .settings-grid { grid-template-columns:1fr; }.health-panel { display:block; }.health-list { min-width:0; margin-top:17px; } }
</style>
