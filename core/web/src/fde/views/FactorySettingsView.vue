<template>
  <section class="settings-page">
    <header class="page-hero"><div><h1>设置</h1><p>管理权限、工具连接、模型包与发布规则。</p></div></header>
    <section class="settings-grid" aria-label="系统设置">
      <article v-for="item in settings" :key="item.key" class="setting-card">
        <div class="setting-icon">{{ item.icon }}</div><div class="setting-copy"><h2>{{ item.title }}</h2><p>{{ item.description }}</p></div><button type="button" @click="open(item.route)">管理 <span>→</span></button>
      </article>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { getFactoryRepositoryStatus } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'
import { workspaceQuery } from '../composables/workspaceQuery'
const router = useRouter()
const route = useRoute()
const repositoryLabel = ref('正在读取仓库配置…')
const settings = computed<Array<{ key: string; icon: string; title: string; description: string; route: RouteLocationRaw }>>(() => [
  { key: 'groups', icon: '组', title: '分组管理', description: '统一组织 Terminology、Value Types、Object Types 等定义。', route: { name: 'CognitiveGroups', query: route.query } },
  { key: 'permission', icon: '盾', title: '用户与权限', description: '角色、项目范围、资产编辑权限和高风险行动审批。', route: { name: 'CognitivePermissionGovernance' } },
  { key: 'resource', icon: '链', title: '工具与数据连接', description: '管理 API、MCP、文件库和数据源的绑定与访问范围。', route: { name: 'CognitiveResourceCatalog' } },
  { key: 'ai', icon: '模', title: '模型与 AI 基础', description: '查看模型注册、能力绑定和推理调用。', route: { name: 'CognitiveAiFoundation', query: workspaceQuery(route.query) } },
  { key: 'model', icon: '包', title: '模型包', description: '查看模型包版本和发布环境。', route: { name: 'CognitiveModelPackLoading', query: workspaceQuery(route.query) } },
  { key: 'repository', icon: '仓', title: '代码仓库与发布', description: repositoryLabel.value, route: { name: 'CognitiveEnterpriseOntologyLibrary' } },
  { key: 'governance', icon: '检', title: '质量与发布规则', description: '定义草稿、审核、验证、发布和回滚的门禁。', route: { name: 'CognitiveRuleCenter' } }
])
onMounted(async () => {
  const result = await getFactoryRepositoryStatus()
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    repositoryLabel.value = '无法读取仓库配置'
    return
  }
  const { configured, owner, repository, branch } = result.data
  repositoryLabel.value = configured
    ? ['已配置', [owner, repository].filter(Boolean).join('/'), branch].filter(Boolean).join(' · ')
    : '未配置代码仓库'
})
function open(route: RouteLocationRaw): void { void router.push(route) }
</script>

<style lang="scss" scoped>
.settings-page { min-height:100vh; padding:34px clamp(22px,4vw,58px) 58px; color:#111827; }.page-hero { padding:29px 31px; border:1px solid #E5E7EB; border-radius:12px; background:linear-gradient(115deg,#FFFFFF,#F9FAFB); }.eyebrow { color:#2563EB; font-size:10px; font-weight:700; letter-spacing:.14em; }.page-hero h1 { margin:9px 0 8px; font:700 clamp(29px,3vw,40px)/1.1 system-ui,sans-serif; }.page-hero p { margin:0; color:#6B7280; font-size:13px; }.settings-grid { display:grid; grid-template-columns:repeat(2,1fr); gap:13px; margin:22px 0; }.setting-card { display:flex; align-items:flex-start; gap:13px; padding:18px; border:1px solid #E5E7EB; border-radius:10px; background:#FFFFFF; }.setting-icon { display:grid; place-items:center; width:36px; height:36px; flex:0 0 36px; border-radius:9px; background:#EFF6FF; color:#2563EB; font-size:13px; font-weight:700; }.setting-copy { flex:1; min-width:0; }.setting-copy h2 { margin:1px 0 6px; font-size:14px; }.setting-copy p { min-height:34px; margin:0 0 9px; color:#6B7280; font-size:11px; line-height:1.55; }.setting-card button { border:0; background:transparent; color:#2563EB; font-size:11px; font-weight:700; cursor:pointer; }
@media (max-width:700px) { .settings-grid { grid-template-columns:1fr; } }
</style>
