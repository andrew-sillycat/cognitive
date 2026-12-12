<template>
  <section class="definition-library-page">
    <header class="overview-head"><div><small>ONTOLOGY / MODELING</small><h1>建模总览</h1></div><router-link :to="{name:'CognitiveGroups',query:groupScope(route.query)}">管理分组 ↗</router-link></header>
    <SchemaGraphPanel />
    <details class="tools"><summary>按类型浏览建模工具</summary><div class="tool-links"><router-link v-for="item in definitionTypes" :key="item.key" :to="scoped(item.to)">{{ item.technicalName }}</router-link></div></details>
  </section>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import SchemaGraphPanel from '../components/SchemaGraphPanel.vue'
import { groupScope } from '../api/groups.api'
import type { RouteLocationRaw } from 'vue-router'
const route=useRoute()
function scoped(to:RouteLocationRaw):RouteLocationRaw {return typeof to==='object'?{...to,query:{...groupScope(route.query),...('query' in to?to.query:{})}}:to}

interface DefinitionTypeItem {
  key: string
  mark: string
  label: string
  technicalName: string
  description: string
  openLabel: string
  tone: 'term' | 'standard' | 'object' | 'relation' | 'logic' | 'action' | 'journey' | 'metric' | 'analysis'
  to: RouteLocationRaw
  countKeys: string[]
}

const definitionTypes: DefinitionTypeItem[] = [
  {
    key: 'term',
    mark: 'T',
    label: '术语管理',
    technicalName: 'Terminology',
    description: '维护标准词、释义、同义归一、领域范围与分类体系。',
    openLabel: '进入术语目录',
    countKeys: ['term','术语','glossary'],
    tone: 'term',
    to: { name: 'CognitiveGlossary' }
  },
  {
    key: 'standard',
    mark: 'S',
    label: '数据标准',
    technicalName: 'Value Types',
    description: '定义数据元素的类型、格式、值域、业务口径与编码码表。',
    openLabel: '进入标准目录',
    countKeys: ['standard','标准','codeset'],
    tone: 'standard',
    to: { name: 'CognitiveDataStandards' }
  },
  {
    key: 'object',
    mark: 'O',
    label: '对象定义',
    technicalName: 'Object Types',
    description: '治理对象身份、属性、生命周期、联邦绑定与 Schema Revision。',
    openLabel: '进入对象目录',
    countKeys: ['entit','对象','object'],
    tone: 'object',
    to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } }
  },
  {
    key: 'relation',
    mark: 'R',
    label: '关系定义',
    technicalName: 'Link Types',
    description: '维护关系端点、方向、基数、时间语义与跨领域契约。',
    openLabel: '进入关系目录',
    countKeys: ['relation','关系'],
    tone: 'relation',
    to: { name: 'CognitiveBusinessMap', query: { page: 'relations' } }
  },
  {
    key: 'logic',
    mark: 'L',
    label: '逻辑定义',
    technicalName: 'Logic',
    description: '治理判断、计算、推断、证据要求、冲突优先级与验证。',
    openLabel: '进入逻辑目录',
    countKeys: ['logic','逻辑','事理'],
    tone: 'logic',
    to: { name: 'CognitiveBusinessMap', query: { page: 'logic' } }
  },
  {
    key: 'action',
    mark: 'A',
    label: '行动定义',
    technicalName: 'Action Types',
    description: '声明行动输入输出、执行边界、生产副作用与授权门禁。',
    openLabel: '进入行动目录',
    countKeys: ['action','行动'],
    tone: 'action',
    to: { name: 'CognitiveBusinessMap', query: { page: 'actions' } }
  },
  {
    key: 'journey',
    mark: 'J',
    label: 'Journey 定义',
    technicalName: 'JourneyDefinition',
    description: '定义长期业务目标、跟踪对象、阶段、证据、动作和完成条件。',
    openLabel: '进入 Journey 目录',
    countKeys: ['journey','场景'],
    tone: 'journey',
    to: { name: 'CognitiveJourneyDefinitions' }
  },
  {
    key: 'metric',
    mark: 'M',
    label: '指标定义',
    technicalName: 'Metric',
    description: '组合属性、Function、口径和证据，形成可复用的业务指标；指标属于方案资产，不扩展底层原语。',
    openLabel: '进入项目构建',
    countKeys: ['metric', '指标'],
    tone: 'metric',
    to: { name: 'CognitiveFactoryWorkbench', query: { focus: 'metric' } }
  },
  {
    key: 'analysis',
    mark: 'Σ',
    label: '分析方案',
    technicalName: 'AnalysisSpec',
    description: '组合指标、分析方法、Logic、Evidence 和报告输出，指导 AI 生成可追溯的分析产物。',
    openLabel: '进入项目构建',
    countKeys: ['analysis_spec', 'analysisspec', '分析方案'],
    tone: 'analysis',
    to: { name: 'CognitiveFactoryWorkbench', query: { focus: 'analysis' } }
  }
]
</script>

<style scoped>
.definition-library-page{padding:20px 24px 35px;min-height:100vh;background:#f5f7fa;color:#263248;min-width:0}.overview-head{display:flex;justify-content:space-between;align-items:center;margin-bottom:18px}.overview-head small{font:9px monospace;letter-spacing:.1em;color:#97a7bd}h1{font-size:22px;font-weight:600;margin:5px 0 0}.overview-head a{font-size:12px;color:#688bbd;text-decoration:none}.tools{margin-top:20px;color:#8b9bb0;font-size:11px}.tools summary{cursor:pointer}.tool-links{display:flex;flex-wrap:wrap;gap:10px 20px;padding:20px 0}.tool-links a{color:#5f84b8;text-decoration:none}@media(max-width:700px){.definition-library-page{padding:14px 12px}.overview-head small{display:none}h1{font-size:19px}}
</style>
